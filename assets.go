// Asset names, order and tags follow oxblade-basecoat 0.6.0 (MIT).
package basecoat

import (
	"context"
	"crypto/sha512"
	"embed"
	"encoding/base64"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/bowerbird-si/goblade"
)

//go:embed resources/assets
var resources embed.FS

// Assets exposes the embedded css and js directories for http.FileServerFS.
func Assets() fs.FS { return must(fs.Sub(resources, "resources/assets")) }

// AssetFile describes a pinned file. Bytes belongs to the caller.
type AssetFile struct {
	Path, ContentType string
	Bytes             []byte
}

// ResolvedAsset lets a resolver override the URL and bytes used for SRI.
type ResolvedAsset struct {
	URL           string
	OverrideBytes []byte
}

// AssetResolver receives a request context, file, default URL and integrity flag.
type AssetResolver func(context.Context, AssetFile, string, bool) (ResolvedAsset, error)

var modules = strings.Fields("accordion carousel code-block combobox command drawer dropdown-menu input-otp popover range select sidebar tabs toast")
var paths = func() []string {
	a := strings.Fields("css/basecoat.cdn.min.css css/typeset.cdn.min.css css/basecoat.bundle.css js/all.min.js js/basecoat.min.js js/oxblade-basecoat.min.js js/oxblade-basecoat.js js/chart.min.js")
	for _, m := range modules {
		a = append(a, "js/"+m+".min.js")
	}
	return a
}()

// Get returns the pinned file for an exact relative path, such as js/tabs.min.js.
func Get(path string) (AssetFile, bool) {
	if !slices.Contains(paths, path) {
		return AssetFile{}, false
	}
	return AssetFile{path, pick(strings.HasPrefix(path, "css/"), "text/css", "text/javascript"), must(fs.ReadFile(Assets(), path))}, true
}

// All returns fresh copies of the 22 assets in publication order.
func All() []AssetFile {
	var files []AssetFile
	for _, p := range paths {
		f, _ := Get(p)
		files = append(files, f)
	}
	return files
}

// SRISHA384 returns a sha384 integrity attribute value for the served bytes.
func SRISHA384(data []byte) string {
	hash := sha512.Sum384(data)
	return "sha384-" + base64.StdEncoding.EncodeToString(hash[:])
}

// PublishReport counts files written or left in place.
type PublishReport struct{ Written, Skipped int }

// Publish installs assets into a trusted directory such as public/vendor/basecoat.
// Existing regular files are skipped unless force is true.
func Publish(dir string, force bool) (report PublishReport, err error) {
	if dir == "" || slices.Contains(strings.Split(filepath.ToSlash(dir), "/"), "..") {
		return report, fmt.Errorf("invalid destination")
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return report, err
	}
	var parents []string
	for d := abs; d != filepath.Dir(d); d = filepath.Dir(d) {
		parents = append(parents, d)
	}
	slices.Reverse(parents)
	for _, d := range append(parents, filepath.Join(abs, "css"), filepath.Join(abs, "js")) {
		if err := os.Mkdir(d, 0755); err != nil && !os.IsExist(err) {
			return report, err
		}
		info, err := os.Lstat(d)
		if err != nil {
			return report, err
		}
		if !info.IsDir() {
			return report, fmt.Errorf("invalid directory %s", d)
		}
	}
	for _, file := range All() {
		path := filepath.Join(abs, file.Path)
		info, err := os.Lstat(path)
		if err == nil {
			if !info.Mode().IsRegular() {
				return report, fmt.Errorf("invalid asset path %s", path)
			}
			if !force {
				report.Skipped++
				continue
			}
		} else if !os.IsNotExist(err) {
			return report, err
		}
		if err = install(path, file.Bytes, force); err != nil {
			if !force && os.IsExist(err) {
				report.Skipped++
				continue
			}
			return report, err
		}
		report.Written++
	}
	return report, nil
}

func install(path string, data []byte, force bool) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".basecoat-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	if err == nil {
		err = f.Chmod(0644)
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if force {
		return os.Rename(f.Name(), path)
	}
	return os.Link(f.Name(), path)
}

func nonceAttr(n *string) string {
	if n == nil {
		return ""
	}
	return ` nonce="` + esc(*n) + `"`
}

// ThemeScriptHTML returns the optional head script. Pass nil to omit the nonce.
func ThemeScriptHTML(n *string) string {
	return "<script" + nonceAttr(n) + `>(()=>{try{const m=localStorage.getItem('themeMode');if(m?m==='dark':matchMedia('(prefers-color-scheme:dark)').matches)document.documentElement.classList.add('dark');else document.documentElement.classList.remove('dark')}catch(_){}})();</script>`
}

func (o Options) tags(ctx context.Context, n *string, files []string) (string, error) {
	base, err := ValidateURL(o.AssetBaseURL)
	if err != nil || strings.ContainsAny(base, "?#") {
		return "", fmt.Errorf("invalid asset base URL")
	}
	var out strings.Builder
	for _, path := range files {
		file, _ := Get(path)
		url := strings.TrimRight(base, "/") + "/" + path
		data := file.Bytes
		if o.Resolver != nil {
			resolved, err := o.Resolver(ctx, file, url, o.Integrity)
			if err != nil {
				return "", err
			}
			url = resolved.URL
			if resolved.OverrideBytes != nil {
				data = resolved.OverrideBytes
			}
		}
		url, err = ValidateURL(url)
		if err != nil {
			return "", err
		}
		extra := nonceAttr(n)
		if o.Integrity {
			extra = ` integrity="` + SRISHA384(data) + `" crossorigin="anonymous"` + extra
		}
		if file.ContentType == "text/css" {
			out.WriteString(`<link rel="stylesheet" href="` + esc(url) + `"` + extra + ">")
		} else {
			out.WriteString(`<script src="` + esc(url) + `" defer data-navigate-once` + extra + "></script>")
		}
	}
	return out.String(), nil
}

// StylesHTML emits the pinned stylesheet and optional typeset stylesheet.
func (o Options) StylesHTML(ctx context.Context, nonce *string) (string, error) {
	files := paths[:1]
	if o.Typeset {
		files = paths[:2]
	}
	return o.tags(ctx, nonce, files)
}

// ScriptsHTML emits the bundle for nil or the core plus named modules for a list.
func (o Options) ScriptsHTML(ctx context.Context, names []string, chart bool, nonce *string) (string, error) {
	files := []string{paths[3]}
	if names != nil {
		if len(names) > MaxItems {
			return "", fmt.Errorf("too many modules")
		}
		files[0] = paths[4]
		for _, m := range names {
			if m == "chart" {
				chart = true
				continue
			}
			if !slices.Contains(modules, m) {
				return "", fmt.Errorf("unknown module %q", m)
			}
			path := "js/" + m + ".min.js"
			if !slices.Contains(files, path) {
				files = append(files, path)
			}
		}
	}
	files = append(files, paths[5])
	if chart {
		files = append(files, paths[7])
	}
	return o.tags(ctx, nonce, files)
}

func (r *renderer) assets() string {
	p, o := r.p, r.options
	o.Integrity = p.flag("integrity", o.Integrity)
	o.Typeset = p.flag("typeset", o.Typeset)
	var nonce *string
	if p["nonce"] != nil {
		v := p.str("nonce")
		nonce = &v
	} else if o.Nonce != nil {
		nonce = o.Nonce(r.ctx)
	}
	switch r.name {
	case "styles":
		return must(o.StylesHTML(r.ctx, nonce))
	case "theme-script":
		return ThemeScriptHTML(nonce)
	}
	var names []string
	if p["modules"] != nil {
		names = []string{}
		for _, v := range list(p["modules"]) {
			s, ok := v.(string)
			check(ok, "invalid module name")
			names = append(names, s)
		}
	}
	return must(o.ScriptsHTML(r.ctx, names, p.flag("chart"), nonce))
}

func assetDirectives(o Options) []goblade.Option {
	var opts []goblade.Option
	for _, spec := range [][3]string{{"basecoatStyles", "styles", "typeset integrity nonce"},
		{"basecoatScripts", "scripts", "modules chart integrity nonce"}, {"basecoatThemeScript", "theme-script", "nonce"}} {
		opts = append(opts, goblade.WithDirectiveFunc(spec[0], func(ctx *goblade.DirectiveContext) (goblade.HTML, error) {
			keys := strings.Fields(spec[2])
			values := map[string]any{}
			next := 0
			for _, arg := range ctx.Args {
				k := arg.Label
				if k == "" {
					if next >= len(keys) {
						return goblade.HTML{}, fmt.Errorf("too many arguments")
					}
					k = keys[next]
					next++
				}
				if _, exists := values[k]; exists || !slices.Contains(keys, k) {
					return goblade.HTML{}, fmt.Errorf("invalid argument %s", k)
				}
				values[k] = arg.Value
			}
			if values["chart"] == nil {
				delete(values, "chart")
			}
			r := renderer{component: &component{name: spec[1], values: values, options: o}, ctx: ctx.Context}
			return r.execute()
		}))
	}
	return opts
}
