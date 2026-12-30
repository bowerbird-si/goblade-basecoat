package basecoat_test

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bowerbird-si/goblade"
	"github.com/bowerbird-si/goblade-basecoat"
)

func TestPinnedFiles(t *testing.T) {
	data, err := os.ReadFile("testdata/assets.json")
	if err != nil {
		t.Fatal(err)
	}
	var hashes map[string][2]string
	if err = json.Unmarshal(data, &hashes); err != nil {
		t.Fatal(err)
	}
	if len(hashes) != 22 || len(basecoat.All()) != 22 {
		t.Fatal("asset count")
	}
	for _, f := range basecoat.All() {
		if hashes[f.Path] != [2]string{fmt.Sprintf("%x", sha256.Sum256(f.Bytes)), basecoat.SRISHA384(f.Bytes)} {
			t.Error(f.Path)
		}
	}
	if _, ok := basecoat.Get("../js/all.min.js"); ok {
		t.Fatal("unexpected path")
	}
}

func TestPublish(t *testing.T) {
	dir := t.TempDir()
	for _, want := range []basecoat.PublishReport{{Written: 22}, {Skipped: 22}, {Written: 22}} {
		force := false
		if _, err := os.Stat(filepath.Join(dir, "replace")); err == nil {
			force = true
		}
		report, err := basecoat.Publish(dir, force)
		if err != nil || report != want {
			t.Fatalf("%+v %v", report, err)
		}
		if report.Skipped > 0 {
			if err := os.WriteFile(filepath.Join(dir, "replace"), nil, 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, path := range []string{"", dir + "/../dir", dir + "/bad\x00"} {
		if _, err := basecoat.Publish(path, true); err == nil {
			t.Error(path)
		}
	}
	if err := os.Symlink(dir, filepath.Join(dir, "link")); err == nil {
		if _, err := basecoat.Publish(filepath.Join(dir, "link"), true); err == nil {
			t.Fatal("expected symlink error")
		}
	}
}

func TestAssetOptions(t *testing.T) {
	o := basecoat.DefaultOptions()
	o.Typeset = true
	o.AssetBaseURL = "/static"
	o.Nonce = func(context.Context) *string { n := `a"b`; return &n }
	o.Resolver = func(_ context.Context, _ basecoat.AssetFile, url string, _ bool) (basecoat.ResolvedAsset, error) {
		return basecoat.ResolvedAsset{URL: url + "?v=1&x", OverrideBytes: []byte("override")}, nil
	}
	opts, err := basecoat.RegisterWith(o)
	if err != nil {
		t.Fatal(err)
	}
	e := goblade.New(opts...)
	got, err := e.RenderString(`@basecoatStyles @basecoatScripts @basecoatThemeScript`, nil)
	for _, part := range []string{`nonce="a&quot;b"`, "/static/css/typeset.cdn.min.css?v=1&amp;x", basecoat.SRISHA384([]byte("override"))} {
		if err != nil || !strings.Contains(got, part) {
			t.Fatalf("%q %v", got, err)
		}
	}
	if _, err := o.ScriptsHTML(t.Context(), []string{"missing"}, false, nil); err == nil {
		t.Fatal("expected module error")
	}
}

func TestDirectives(t *testing.T) {
	e := goblade.New(basecoat.Register()...)
	for _, pair := range [][2]string{
		{`@basecoatStyles(true, false, 'x')`, `<x-bc-styles typeset :integrity="false" nonce="x" />`},
		{`@basecoatScripts(mods, true, false, 'x')`, `<x-bc-scripts :modules="mods" chart :integrity="false" nonce="x" />`},
		{`@basecoatThemeScript('x')`, `<x-bc-theme-script nonce="x" />`},
	} {
		data := map[string]any{"mods": []string{"tabs", "tabs"}}
		a, err := e.RenderString(pair[0], data)
		if err != nil {
			t.Fatal(err)
		}
		b, err := e.RenderString(pair[1], data)
		if err != nil || a != b {
			t.Errorf("%s: %q %q %v", pair[0], a, b, err)
		}
	}
}
