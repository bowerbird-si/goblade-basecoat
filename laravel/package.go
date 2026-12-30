// Package laravel installs Basecoat in Laravel for Go. Community package, not affiliated with Laravel.
package laravel

import (
	"context"
	"flag"
	"os"
	"path/filepath"
	"slices"

	"github.com/bowerbird-si/goblade-basecoat"
	blade "github.com/bowerbird-si/goblade/laravel"
	framework "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/view"
	"go.laravel.com/vite"
)

// Package installs Blade, the embedded vendor routes and basecoat:publish.
// Pass blade.WithFS(views) to attach application templates.
func Package(opts ...blade.Option) framework.Package {
	return PackageWith(basecoat.DefaultOptions(), opts...)
}

// PackageWith accepts custom aliases, asset URLs, nonce and resolver settings.
func PackageWith(o basecoat.Options, opts ...blade.Option) framework.Package {
	return registration{o, slices.Clone(opts)}
}

type registration struct {
	o    basecoat.Options
	opts []blade.Option
}

func (reg registration) Register(app *framework.Registrar) error {
	dir := app.Config().App.PublicPath("vendor", "basecoat")
	o := reg.o
	if o.Nonce == nil {
		o.Nonce = func(ctx context.Context) *string {
			n := vite.CSPNonce(ctx)
			if n == "" {
				return nil
			}
			return &n
		}
	}
	if o.Resolver == nil {
		o.Resolver = func(ctx context.Context, file basecoat.AssetFile, url string, integrity bool) (basecoat.ResolvedAsset, error) {
			if o.AssetBaseURL == "/vendor/basecoat" {
				url = view.VendorAsset(ctx, "basecoat", file.Path)
			}
			var data []byte
			if integrity {
				data, _ = os.ReadFile(filepath.Join(dir, file.Path))
			}
			return basecoat.ResolvedAsset{URL: url, OverrideBytes: data}, nil
		}
	}
	options, err := basecoat.RegisterWith(o)
	if err != nil {
		return err
	}
	app.Packages(blade.Package(append(slices.Clone(reg.opts), blade.WithExtensions(options...))...))
	app.Assets("basecoat", basecoat.Assets())
	app.Commands(&publish{path: dir})
	return nil
}

type publish struct {
	path  string
	force bool
}

func (*publish) Name() string { return "basecoat:publish" }

func (*publish) Description() string { return "Publish Basecoat CSS and JavaScript" }

func (p *publish) Flags(f *flag.FlagSet) {
	f.StringVar(&p.path, "path", p.path, "Destination directory")
	f.BoolVar(&p.force, "force", false, "Replace existing files")
}

func (p *publish) Run(_ context.Context, c *console.Console) error {
	report, err := basecoat.Publish(p.path, p.force)
	if err == nil {
		c.Linef("Basecoat assets: %d written, %d skipped", report.Written, report.Skipped)
	}
	return err
}
