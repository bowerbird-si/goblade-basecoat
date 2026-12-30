// HTML rules adapted from oxblade-basecoat 0.6.0 (MIT).
package basecoat

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/bowerbird-si/goblade"
)

// MaxItems bounds collections and attribute maps.
const MaxItems = 2000

// MaxDepth bounds recursive item trees.
const MaxDepth = 16

var escapes = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\"", "&quot;", "'", "&#039;")

func esc(v string) string { return escapes.Replace(v) }

func control(c rune) bool { return c < 32 || c == 127 }

// ValidateID checks an HTML identifier such as menu-1.
func ValidateID(s string) error {
	if s == "" || len(s) > 256 || strings.IndexFunc(s, control) >= 0 || strings.Contains(s, " ") {
		return fmt.Errorf("invalid ID")
	}
	return nil
}

func requireID(s string) string { return must(s, ValidateID(s)) }

// ValidateURL trims a local, HTTP(S), mailto or tel URL.
func ValidateURL(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	head := s
	if i := strings.IndexAny(s, "/?#"); i >= 0 {
		head = s[:i]
	}
	scheme, _, has := strings.Cut(head, ":")
	if s == "" || strings.HasPrefix(s, "//") || strings.Contains(s, "\\") || strings.IndexFunc(raw,
		control) >= 0 || has && !in(strings.ToLower(scheme), "http https mailto tel") {
		return "", fmt.Errorf("invalid URL")
	}
	return s, nil
}

// ValidateAttrName checks a template attribute name such as wire:click.
func ValidateAttrName(s string) error {
	if s == "" || strings.ContainsAny(s, " /=\"'<>") || strings.IndexFunc(s, control) >= 0 {
		return fmt.Errorf("invalid attribute name")
	}
	return nil
}

// IsAllowedSecondaryAttr reports whether a data map may set a named attribute.
func IsAllowedSecondaryAttr(s string) bool {
	k := strings.ToLower(s)
	if ValidateAttrName(s) != nil || strings.HasPrefix(k, "data-hx-") || strings.HasPrefix(k,
		"data-bc-") || k == "data-basecoat-component" || strings.HasPrefix(k, "data-") && strings.HasSuffix(k, "-initialized") {
		return false
	}
	return strings.HasPrefix(k, "aria-") || strings.HasPrefix(k, "data-") || in(k, "id class style role title tabindex name value type placeholder disabled readonly required checked selected open hidden dir lang target rel href src alt width height autocomplete autocorrect spellcheck min max step pattern rows cols for multiple accept autofocus novalidate method enctype maxlength minlength size list inputmode enterkeyhint capture colspan rowspan scope headers abbr download referrerpolicy loading decoding crossorigin cite datetime label span start reversed wrap popover popovertarget popovertargetaction inert")
}

func pairs(a ...any) goblade.Attributes {
	var result goblade.Attributes
	for i := 0; i < len(a); i += 2 {
		if a[i+1] != nil {
			result = append(result, goblade.Attribute{Name: a[i].(string), Value: a[i+1]})
		}
	}
	return result
}

// MergeAttributes merges a template bag over defaults and escapes every scalar.
func MergeAttributes(b goblade.AttributeBag, defaults goblade.Attributes) (html string, err error) {
	defer func() {
		if v := recover(); v != nil {
			if e, ok := v.(invalid); ok {
				err = e.error
				return
			}
			panic(v)
		}
	}()
	return merge(b.All(), defaults), nil
}

func merge(attrs, defaults goblade.Attributes) string {
	names := map[string]string{}
	normalize := func(entries goblade.Attributes) goblade.Attributes {
		check(len(entries) <= MaxItems, "too many attributes")
		var out goblade.Attributes
		for _, a := range entries {
			must(0, ValidateAttrName(a.Name))
			k := strings.ToLower(a.Name)
			names[k] = a.Name
			v := a.Value
			switch x := v.(type) {
			case goblade.EscapableAttribute:
				v = x.Text
			case goblade.HTML:
				v = x.String()
			case goblade.StringableAttribute:
				v = string(x)
			case bool:
				if strings.HasPrefix(k, "aria-") {
					v = fmt.Sprint(x)
				} else if in(k, "class style") && x {
					v = k
				}
			case string, nil:
			default:
				v = decimal(number(v))
			}
			if in(k, "class style") && (v == nil || v == false) {
				continue
			}
			out = append(out, goblade.Attribute{Name: k, Value: v})
		}
		return out
	}
	d := normalize(defaults)
	b := must(goblade.NewAttributeBag(normalize(attrs)...))
	merged := must(b.Merge(d, false))
	var result []string
	for _, a := range merged.All() {
		if a.Value == nil || a.Value == false {
			continue
		}
		name := first(names[a.Name], a.Name)
		v := fmt.Sprint(a.Value)
		if a.Value == true {
			v = name
		}
		if in(a.Name, "href src action formaction poster xlink:href") {
			v = must(ValidateURL(v))
		}
		result = append(result, name+`="`+esc(v)+`"`)
	}
	return strings.Join(result, " ")
}

func open(tag string, attrs goblade.Attributes, a ...any) string {
	s := merge(attrs, pairs(a...))
	if s != "" {
		s = " " + s
	}
	return "<" + tag + s + ">"
}

func secondary(m object, reserved string) goblade.Attributes {
	check(len(m) <= MaxItems, "too many attributes")
	var attrs goblade.Attributes
	keys := slices.Sorted(maps.Keys(m))
	// Basecoat writes side before alignment for positioned panels.
	if side, align := slices.Index(keys, "data-side"), slices.Index(keys, "data-align"); align >= 0 && side > align {
		copy(keys[align+1:side+1], keys[align:side])
		keys[align] = "data-side"
	}
	for _, k := range keys {
		v := m[k]
		key := strings.ToLower(k)
		switch v.(type) {
		case nil, bool, string:
		default:
			number(v)
		}
		if in(key, "href src") && v != nil && v != false {
			must(ValidateURL(m.str(k)))
		}
		if in(key, reserved) {
			continue
		}
		check(IsAllowedSecondaryAttr(k), "unsupported secondary attribute")
		if key == "id" {
			requireID(m.str(k))
		}
		attrs = append(attrs, goblade.Attribute{Name: k, Value: v})
	}
	return attrs
}

// RenderSecondaryAttrs serializes an allowlisted data map such as {"title":"Info"}.
func RenderSecondaryAttrs(m map[string]any) (html string, err error) {
	defer func() {
		if v := recover(); v != nil {
			if e, ok := v.(invalid); ok {
				err = e.error
				return
			}
			panic(v)
		}
	}()
	return merge(secondary(m, ""), nil), nil
}

func sub(tag string, m object, a ...any) string {
	return open(tag, secondary(m, owned(a)), a...)
}

// Relationships and controller state belong to the component. Presentation
// and accessibility labels can be supplied by callers.

func owned(a []any) string {
	var keys []string
	for i := 0; i < len(a); i += 2 {
		k := a[i].(string)
		if in(k, "data-side data-align") && slices.Contains(keys, "data-popover") {
			continue
		}
		if a[i+1] == nil && in(k, "data-shortcut data-keywords aria-disabled") && slices.Contains(keys, "href") {
			continue
		}
		if k == "aria-orientation" && slices.Contains(keys, "aria-multiselectable") {
			keys = append(keys, k)
			continue
		}
		if !in(k, "class aria-label aria-orientation autocomplete autocorrect spellcheck") {
			keys = append(keys, k)
		}
	}
	return strings.Join(keys, " ")
}

func (r *renderer) main(tag, field string, a ...any) string {
	reserved := owned(a)
	data := obj(r.p[field])
	if in(r.name, "tabs sidebar command command-dialog dropdown-menu toaster") {
		for k, v := range data {
			if strings.EqualFold(k, "id") && v != nil {
				check(data.str(k) == r.p.str("id", "toaster"), "conflicting component ID")
			}
		}
	}
	attrs := secondary(data, reserved)
	var template goblade.Attributes
	for _, at := range r.attrs {
		k := strings.ToLower(at.Name)
		if !in(k, reserved) && !(tag == "dialog" && strings.HasPrefix(k, "on")) {
			at.Name = k
			template = append(template, at)
		}
	}
	if len(attrs) == 0 {
		return open(tag, template, a...)
	}
	b := must(goblade.NewAttributeBag(template...))
	return open(tag, must(b.Merge(attrs, false)).All(), a...)
}
