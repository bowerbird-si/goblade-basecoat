// Component contract adapted from oxblade-basecoat 0.6.0 (MIT).
package basecoat

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/bowerbird-si/goblade"
)

// Options configures names and request-aware asset helpers. Start with DefaultOptions().
type Options struct {
	Namespace, Prefix, TagNamespace string
	AssetBaseURL                    string
	Typeset, Integrity              bool
	Resolver                        AssetResolver
	Nonce                           func(context.Context) *string
}

// DefaultOptions enables bc aliases and subresource integrity.
func DefaultOptions() Options {
	return Options{Namespace: "basecoat", Prefix: "bc", AssetBaseURL: "/vendor/basecoat", Integrity: true}
}

// Components returns canonical names, for example basecoat::button.
func Components() []string {
	names := slices.Sorted(maps.Keys(registry))
	for i := range names {
		names[i] = "basecoat::" + names[i]
	}
	return names
}

// Register supplies the options for goblade.New(basecoat.Register()...).
func Register() []goblade.Option { o, _ := RegisterWith(DefaultOptions()); return o }

// RegisterWith installs configured aliases alongside the canonical components.
func RegisterWith(o Options) ([]goblade.Option, error) {
	opts := assetDirectives(o)
	if o.TagNamespace != "" {
		if o.Prefix == "" {
			return nil, fmt.Errorf("basecoat: bare tags require a prefix")
		}
		opts = append(opts, goblade.WithTagNamespace(o.TagNamespace, o.Prefix))
	}
	for name, sig := range registry {
		names := []string{"basecoat::" + name}
		if o.Namespace != "" && o.Namespace != "basecoat" {
			names = append(names, o.Namespace+"::"+name)
		}
		if o.Prefix != "" {
			names = append(names, o.Prefix+"-"+name)
		}
		slots := strings.Fields("slot " + sig.slots)
		args := "component, slot"
		for _, s := range slots[1:] {
			args += ", " + s + " ?? nil"
		}
		tmpl := "@basecoatRender(" + args + ")"
		for _, alias := range names {
			if err := goblade.ValidateComponentName(alias); err != nil {
				return nil, err
			}
			opts = append(opts, goblade.WithComponent(alias, func(ctx *goblade.ComponentContext) (goblade.Component, error) {
				return &component{name: name, options: o, template: tmpl, slots: slots, values: ctx.Props}, nil
			}))
		}
	}
	return append(opts, goblade.WithDirectiveFunc("basecoatRender", renderComponent)), nil
}

type component struct {
	name, template string
	options        Options
	slots          []string
	values         map[string]any
	attrs          goblade.Attributes
}

func (c *component) ShouldRender() bool { return true }

func (c *component) Template() string { return c.template }

func (c *component) Props() []string {
	var keys []string
	for k := range registry[c.name].fields {
		keys = append(keys, k, strings.ReplaceAll(k, "_", "-"))
	}
	return keys
}

func (c *component) WithAttributes(b goblade.AttributeBag) { c.attrs = b.All() }

func renderComponent(d *goblade.DirectiveContext) (goblade.HTML, error) {
	if len(d.Args) == 0 {
		return goblade.HTML{}, fmt.Errorf("missing component")
	}
	c, ok := d.Args[0].Value.(*component)
	if !ok || len(d.Args) != len(c.slots)+1 {
		return goblade.HTML{}, fmt.Errorf("invalid component")
	}
	r := &renderer{component: c, slot: map[string]string{}, ctx: d.Context}
	for i, s := range c.slots {
		if v, ok := d.Args[i+1].Value.(goblade.Slot); ok {
			r.slot[s] = v.String()
		}
	}
	return r.execute()
}

type renderer struct {
	*component
	ctx  context.Context
	p    object
	slot map[string]string
}
type object map[string]any

// Abort the current render on invalid data. Only our private validation errors are caught.
type invalid struct{ error }

func check(ok bool, reason string) {
	if !ok {
		panic(invalid{fmt.Errorf("basecoat: %s", reason)})
	}
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(invalid{err})
	}
	return v
}

func (r *renderer) execute() (out goblade.HTML, err error) {
	defer func() {
		if v := recover(); v != nil {
			if e, ok := v.(invalid); ok {
				err = e.error
				return
			}
			panic(v)
		}
	}()
	r.p = object{}
	for k, t := range registry[r.name].fields {
		v, found := r.values[k]
		if !found {
			parts := strings.Split(k, "_")
			for i := 1; i < len(parts); i++ {
				parts[i] = strings.ToUpper(parts[i][:1]) + parts[i][1:]
			}
			v, found = r.values[strings.Join(parts, "")]
		}
		if v == nil {
			check(t != "string" && (!found || strings.HasSuffix(t, "?")), "missing or null "+k)
			continue
		}
		switch {
		case t == "list?":
			v = list(v)
		case t == "attrs":
			v = obj(v)
		case strings.Contains(t, "bool"):
			_, ok := v.(bool)
			check(ok, "expected boolean "+k)
		case t == "any?":
		case t == "string" || t == "string?":
			_, ok := v.(string)
			check(ok, "expected string "+k)
		case t == "ratio?":
			if _, ok := v.(string); !ok {
				v = decimal(number(v))
			}
		default:
			x := number(v)
			if !strings.HasPrefix(t, "number") {
				check(x >= 0 && math.Trunc(x) == x && x < math.Exp2(64), "invalid integer")
				if t == "uint32?" {
					check(x <= math.MaxUint32, "invalid breakpoint")
				}
			}
			v = x
		}
		r.p[k] = v
	}
	if id := r.p["id"]; id != nil {
		requireID(id.(string))
	}
	return goblade.TrustedHTML(r.render()), nil
}

func number(v any) float64 {
	switch v.(type) {
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64, json.Number:
	default:
		check(false, "expected number")
	}
	x := must(strconv.ParseFloat(fmt.Sprint(v), 64))
	check(!math.IsNaN(x) && !math.IsInf(x, 0), "expected finite number")
	return x
}

func decimal(x float64) string { return strconv.FormatFloat(x, 'f', -1, 64) }

func obj(v any) object {
	if v == nil {
		return nil
	}
	if o, ok := v.(object); ok {
		return o
	}
	if m, ok := v.(map[string]any); ok {
		return m
	}
	var o object
	must(0, json.Unmarshal(must(json.Marshal(v)), &o))
	return o
}

func list(v any) []any {
	if v == nil {
		return nil
	}
	a, ok := v.([]any)
	if !ok {
		must(0, json.Unmarshal(must(json.Marshal(v)), &a))
	}
	check(len(a) <= MaxItems, "too many entries")
	return a
}

func (p object) str(k string, fallback ...string) string {
	if p[k] == nil {
		if len(fallback) > 0 {
			return fallback[0]
		}
		return ""
	}
	s, ok := p[k].(string)
	check(ok, "expected string "+k)
	return s
}

func (p object) flag(k string, fallback ...bool) bool {
	if p[k] == nil {
		return len(fallback) > 0 && fallback[0]
	}
	b, ok := p[k].(bool)
	check(ok, "expected boolean "+k)
	return b
}

func (p object) num(k string, d float64) float64 {
	if p[k] == nil {
		return d
	}
	return number(p[k])
}

func (p object) choice(k, options string) any {
	if p[k] != nil {
		check(in(p.str(k), options), "invalid "+k)
	}
	return p[k]
}

func in(s, words string) bool { return slices.Contains(strings.Fields(words), s) }

func when(b bool, v any) any {
	if b {
		return v
	}
	return nil
}

func pick(b bool, a, c string) string {
	if b {
		return a
	}
	return c
}

func first(a, b string) string { return pick(a != "", a, b) }

func (r *renderer) content(k string) string { return first(r.slot[k], esc(r.p.str(k))) }

func wrap(tag, s string) string {
	if s == "" {
		return ""
	}
	return "<" + tag + ">" + s + "</" + tag + ">"
}

func (r *renderer) root(tag string, a ...any) string { return open(tag, r.attrs, a...) }

func (r *renderer) element(tag, body string, a ...any) string {
	return r.root(tag, a...) + body + "</" + tag + ">"
}
