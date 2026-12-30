package basecoat_test

import (
	"strings"
	"testing"

	"github.com/bowerbird-si/goblade"
	"github.com/bowerbird-si/goblade-basecoat"
)

func FuzzComponent(f *testing.F) {
	e := goblade.New(basecoat.Register()...)
	f.Add("/test", `"><b>&`)
	f.Add("javascript:alert(1)", "title")
	f.Fuzz(func(t *testing.T, url, label string) {
		got, err := e.RenderString(`<x-bc-dropdown-menu id="list" :items="items" />`,
			map[string]any{"items": []any{map[string]any{"url": url, "label": label}}})
		if err == nil && strings.Contains(got, "<b>") {
			t.Fatal("unexpected markup")
		}
	})
}

func FuzzAttributes(f *testing.F) {
	f.Add("data-x", `a"b<`)
	f.Add("href", "//example.org")
	f.Fuzz(func(t *testing.T, k, v string) {
		got, err := basecoat.RenderSecondaryAttrs(map[string]any{k: v})
		if err == nil && (strings.ContainsAny(got, "<>") || strings.Count(got, `"`) != 2) {
			t.Fatalf("invalid attribute %q", got)
		}
	})
}
