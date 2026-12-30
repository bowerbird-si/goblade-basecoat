package basecoat_test

import (
	"bufio"
	"encoding/json"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/bowerbird-si/goblade"
	"github.com/bowerbird-si/goblade-basecoat"
)

func TestRendering(t *testing.T) {
	f, err := os.Open("testdata/render.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	engine := goblade.New(basecoat.Register()...)
	seen := map[string]bool{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var test struct {
			Name, Source string
			Data         map[string]any
			HTML         *string
		}
		if err := json.Unmarshal(sc.Bytes(), &test); err != nil {
			t.Fatal(err)
		}
		t.Run(test.Name, func(t *testing.T) {
			got, err := engine.RenderString(test.Source, test.Data)
			if test.HTML == nil {
				if err == nil {
					t.Errorf("expected error, got %q", got)
				}
				return
			}
			if err != nil || got != *test.HTML {
				t.Errorf("got %q (%v), want %q", got, err, *test.HTML)
			}
			seen["basecoat::"+strings.Fields(test.Name)[0]] = true
		})
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	if len(basecoat.Components()) != 80 {
		t.Fatal("unexpected registry size")
	}
	for _, key := range basecoat.Components() {
		if !seen[key] {
			t.Errorf("missing example for %s", key)
		}
	}
}

func TestNames(t *testing.T) {
	o := basecoat.DefaultOptions()
	o.Namespace = "ui"
	o.Prefix = "kit"
	o.TagNamespace = "ui"
	opts, err := basecoat.RegisterWith(o)
	if err != nil {
		t.Fatal(err)
	}
	engine := goblade.New(opts...)
	var wg sync.WaitGroup
	for _, tag := range []string{"x-basecoat::button", "x-ui::button", "x-kit-button", "ui:button"} {
		wg.Go(func() {
			got, err := engine.RenderString("<"+tag+">OK</"+tag+">", nil)
			if err != nil || got != `<button type="button" class="btn">OK</button>` {
				t.Errorf("%s: %q, %v", tag, got, err)
			}
		})
	}
	wg.Wait()
	o.Prefix = ""
	if _, err := basecoat.RegisterWith(o); err == nil {
		t.Fatal("expected configuration error")
	}
}

func TestNestedSlots(t *testing.T) {
	engine := goblade.New(basecoat.Register()...)
	got,
		err := engine.RenderString(`<x-bc-card :title="name"><x-slot:footer><x-bc-button>Done</x-bc-button></x-slot:footer>{{ name }}</x-bc-card>`, map[string]any{"name": "<b>"})
	if err != nil || got != `<div class="card"><header><h2>&lt;b&gt;</h2></header><section>&lt;b&gt;</section><footer><button type="button" class="btn">Done</button></footer></div>` {
		t.Fatalf("%q %v", got, err)
	}
}

func TestCollections(t *testing.T) {
	e := goblade.New(basecoat.Register()...)
	var tree any = []any{}
	for range basecoat.MaxDepth + 2 {
		tree = []any{map[string]any{"type": "group", "items": tree}}
	}
	for _, data := range []any{tree, make([]string, basecoat.MaxItems+1), []any{map[string]any{"attrs": map[string]any{"onclick": "run()"}}}} {
		if _, err := e.RenderString(`<x-bc-select id="a" :items="rows" />`, map[string]any{"rows": data}); err == nil {
			t.Fatal("expected error")
		}
	}
}

func TestAttributeRules(t *testing.T) {
	if basecoat.ValidateID("a b") == nil || basecoat.ValidateAttrName("bad/") == nil {
		t.Fatal("invalid identifier")
	}
	for _, url := range []string{"javascript:alert(1)", " //example.org", "a\tb", "\\x", "data:,value"} {
		if _, err := basecoat.ValidateURL(url); err == nil {
			t.Error(url)
		}
	}
	bag, err := goblade.NewAttributeBag(goblade.Attribute{Name: "class", Value: "extra"}, goblade.Attribute{Name: "title", Value: `<">`})
	if err != nil {
		t.Fatal(err)
	}
	got, err := basecoat.MergeAttributes(bag, goblade.Attributes{{Name: "class", Value: "btn"}})
	if err != nil || got != `class="btn extra" title="&lt;&quot;&gt;"` {
		t.Errorf("%s %v", got, err)
	}
}

func TestReferenceExamples(t *testing.T) {
	data, err := os.ReadFile("docs/components.md")
	if err != nil {
		t.Fatal(err)
	}
	engine := goblade.New(basecoat.Register()...)
	count := 0
	for line := range strings.SplitSeq(string(data), "\n") {
		if !strings.HasPrefix(line, "| `<x-basecoat::") {
			continue
		}
		source := strings.Split(line, "`")[1]
		count++
		if _, err := engine.RenderString(source, nil); err != nil {
			t.Errorf("%s: %v", source, err)
		}
	}
	if count != 80 {
		t.Errorf("got %d examples", count)
	}
}

func TestCookbook(t *testing.T) {
	data, err := os.ReadFile("docs/cookbook.md")
	if err != nil {
		t.Fatal(err)
	}
	views := strings.Split(string(data), "```blade\n")[1:]
	if len(views) != 3 {
		t.Fatal("expected three recipes")
	}
	engine := goblade.New(basecoat.Register()...)
	inputs := map[string]any{
		"workspace": map[string]any{"name": "Sample", "default_role": "staff", "weekly_digest": true},
		"roles":     []map[string]any{{"value": "staff", "label": "Staff"}}, "name_error": "Required",
		"contacts":    []map[string]any{{"id": 1, "name": "Example", "initials": "EX", "email": "Hidden", "status": "Active"}},
		"row_actions": []any{}, "page": 1, "last_page": 3, "commands": []map[string]any{{"label": "Find"}}, "toasts": []map[string]any{{"title": "Saved"}},
	}
	for i, view := range views {
		src, _, _ := strings.Cut(view, "```")
		html, err := engine.RenderString(src, inputs)
		if err != nil || !strings.Contains(html, []string{"Required", "Active", "Saved"}[i]) {
			t.Errorf("recipe %d: %v, got %.200s", i+1, err, html)
		}
	}
}
