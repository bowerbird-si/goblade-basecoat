package laravel_test

import (
	"bytes"
	"io"
	"log/slog"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	basecoat "github.com/bowerbird-si/goblade-basecoat/laravel"
	blade "github.com/bowerbird-si/goblade/laravel"
	framework "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/vite"
	"go.laravel.com/web"
)

func TestApplication(t *testing.T) {
	files := fstest.MapFS{"page.blade.html": {Data: []byte(`@basecoatStyles <x-bc-button>Save</x-bc-button>`)}}
	app, err := framework.New(framework.Options{
		Env: config.NewEnv(map[string]string{"APP_BASE_PATH": t.TempDir(), "APP_ENV": "production",
			"APP_URL": "http://localhost", "SESSION_DRIVER": "memory"}),
		Logger:     slog.New(slog.NewTextHandler(io.Discard, nil)),
		Packages:   []framework.Package{basecoat.Package(blade.WithFS(files))},
		Middleware: func(m *framework.Middleware, _ *config.Config) { m.Remove(middleware.EncryptCookies{}) },
		Routes: framework.Routes{Web: func(rt *routing.Router, _ *config.Config) {
			rt.Get("/example", func(r *web.Request) *web.Response {
				return blade.View(vite.WithCSPNonce(r, "abc"), "page", nil).ToResponse()
			})
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	var log bytes.Buffer
	dest := filepath.Join(t.TempDir(), "published")
	if err := app.Call(t.Context(), console.New(nil, &log, &log), "basecoat:publish", "--path", dest); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dest, "js", "tabs.min.js")); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(log.String(), "22 written") {
		t.Error(log.String())
	}
	for path, parts := range map[string][]string{"/example": {`nonce="abc"`,
		"/vendor/basecoat/css/basecoat.cdn.min.css", "sha384-", "Save</button>"}, "/vendor/basecoat/js/oxblade-basecoat.js": {"data-bc-dialog-open"}} {
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, httptest.NewRequest("GET", "http://localhost"+path, nil))
		for _, part := range parts {
			if rec.Code != 200 || !strings.Contains(rec.Body.String(), part) {
				t.Errorf("%s returned %d, missing %q", path, rec.Code, part)
			}
		}
	}
}
