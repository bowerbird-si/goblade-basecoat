// Picker and dialog markup adapted from oxblade-basecoat 0.6.0 (MIT).
package basecoat

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"strings"
)

func (p object) attrs(k string) object { return obj(p[k+"_attrs"]) }

func (r *renderer) overlay() string {
	p, n, b := r.p, r.name, r.slot["slot"]
	id := p.str("id")
	switch n {
	case "select.option":
		return r.element("div", b, "role", "option", "data-value", p["value"], "aria-selected",
			when(p.flag("selected"), "true"), "aria-disabled", when(p.flag("disabled"), "true"))
	case "select.group", "sidebar.group":
		label := p.str("label")
		if n == "sidebar.group" {
			b = "<ul>" + b + "</ul>"
		}
		if label != "" {
			if n == "sidebar.group" {
				b = open("h3", nil, "id", p["id"]) + esc(label) + "</h3>" + b
			} else {
				b = open("div", nil, "role", "heading", "id", p["id"]) + esc(label) + "</div>" + b
			}
		}
		return r.element("div", b, "role", "group", "id", when(label == "", p["id"]), "aria-labelledby", when(label != "", p["id"]))
	case "popover":
		return r.main("div", "main_attrs", "id", id, "class", n) + sub("button", p.attrs("trigger"), "id",
			id+"-trigger", "type", "button", "aria-expanded", "false", "aria-controls", id+"-popover") +
			r.content("trigger") + "</button>" + sub("div", p.attrs("popover"), "id", id+"-popover", "data-popover",
			true, "aria-hidden", "true", "data-side", p.choice("side",
				"bottom top left right inline-start inline-end"), "data-align", p.choice("align", "start center end")) +
			b + "</div></div>"
	case "select", "combobox":
		return r.picker()
	}
	alert, slide := n == "alert-dialog", n == "sheet" || n == "drawer"
	backdrop := !alert && p.flag("close_on_overlay_click", true)
	side := p.choice("side", "top bottom left right")
	if n == "sheet" && side == nil {
		side = "right"
	}
	out := ""
	trigger := sub("button", p.attrs("trigger"), "type", "button", "data-bc-dialog-open", id)
	if text := r.content("trigger"); text != "" {
		out = trigger + text + "</button>"
	}
	title, desc := r.content("title"), r.content("description")
	out += r.main("dialog", "dialog_attrs", "id", id, "class", pick(slide, n, "dialog"), "role",
		when(alert, "alertdialog"), "data-side", side, "aria-labelledby", when(title != "", id+"-title"),
		"aria-describedby", when(desc != "", id+"-description"), "open", p.flag("open"),
		"data-bc-backdrop-close", when(backdrop, "true"), "data-drawer-initialized", when(slide && !backdrop, "true"))
	tag := pick(slide, "article", "div")
	out += "<" + tag + ">"
	header := r.slot["header"]
	if title != "" {
		header += open("h2", nil, "id", id+"-title") + title + "</h2>"
	}
	if desc != "" {
		header += open("p", nil, "id", id+"-description") + desc + "</p>"
	}
	for _, part := range [][3]string{{"header", "header", header}, {"section", "body", b}, {"footer", "footer", r.content("footer")}} {
		start := open(part[0], secondary(p.attrs(part[1]), pick(part[0] == "header", "id", "")))
		if part[2] != "" {
			out += start + part[2] + "</" + part[0] + ">"
		}
	}
	if !alert && n != "drawer" && p.flag("close_button", true) {
		out += `<button type="button" class="btn" data-variant="ghost" data-size="icon-sm" aria-label="Close ` +
			n + `" data-bc-dialog-close="true">` + IconClose + "</button>"
	}
	return out + "</" + tag + "></dialog>"
}

type entry struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

func selection(v any) []entry {
	var result []entry
	if v == nil {
		return result
	}
	var values []any
	switch v.(type) {
	case string, map[string]any:
		values = []any{v}
	default:
		values = list(v)
	}
	for _, item := range values {
		if s, ok := item.(string); ok {
			result = append(result, entry{s, s})
			continue
		}
		m := obj(item)
		check(m["value"] != nil, "missing selection value")
		value := m.str("value")
		result = append(result, entry{value, m.str("label", value)})
	}
	return result
}

func hidden(entries []entry, multiple, objects bool) string {
	var v any
	if !multiple {
		if len(entries) == 0 {
			return pick(objects, "null", "")
		}
		if !objects {
			return entries[0].Value
		}
		v = entries[0]
	} else if objects {
		v = append([]entry{}, entries...)
	} else {
		values := make([]string, len(entries))
		for i, e := range entries {
			values[i] = e.Value
		}
		v = values
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	must(0, enc.Encode(v))
	return strings.TrimSuffix(buf.String(), "\n")
}

type pickerState struct {
	requested      map[string]bool
	first, matched []entry
	count          int
}

func (st *pickerState) items(items []any, prefix string, depth int) string {
	st.count += len(items)
	check(st.count <= MaxItems && depth <= MaxDepth, "too many select items")
	var out strings.Builder
	for i, it := range items {
		m := obj(it)
		check(m != nil, "expected item")
		id := fmt.Sprintf("%s-%d", prefix, i+1)
		attrs := obj(m["attrs"])
		switch m.str("type") {
		case "separator":
			out.WriteString(`<hr role="separator">`)
		case "group":
			key := requireID(first(m.str("id"), "group-label-"+id))
			out.WriteString(sub("div", attrs, "role", "group", "aria-labelledby", key) + open("div", nil, "role",
				"heading", "id", key) + esc(m.str("label")) + "</div>")
			if children := list(m["items"]); len(children) > 0 {
				out.WriteString(st.items(children, id, depth+1))
			}
			out.WriteString("</div>")
		case "", "item":
			label := m.str("label", m.str("value"))
			e := entry{m.str("value", label), label}
			disabled := m["disabled"] == true
			for k, v := range attrs {
				if strings.EqualFold(k, "aria-disabled") && (v == true || v == "true") {
					disabled = true
				}
			}
			selected := !disabled && st.requested[e.Value]
			if !disabled && len(st.first) == 0 {
				st.first = []entry{e}
			}
			if selected {
				st.matched = append(st.matched, e)
			}
			out.WriteString(sub("div", attrs, "id", id, "role", "option", "data-value", m["value"],
				"aria-selected", when(selected, "true"), "aria-disabled", when(disabled, "true")) + esc(label) + "</div>")
		default:
			check(false, "invalid select item type")
		}
	}
	return out.String()
}

func (r *renderer) picker() string {
	p := r.p
	id := p.str("id")
	multi := p.flag("multiple")
	objects := p.choice("format", "object value") == "object"
	chosen := selection(p["selected"])
	entries := chosen
	combo := r.name == "combobox"
	ph := p.str("placeholder")
	listbox := id + "-listbox"
	trigger := id + "-trigger"
	out := r.main("div", "main_attrs", "id", id, "class", r.name, "data-format", when(objects, "object"),
		"data-placeholder", when(!combo && ph != "", ph), "data-close-on-select",
		when(multi && p.flag("close_on_select"), "true"), "data-auto-highlight", when(p.flag("auto_highlight"), "true"))
	b := r.slot["slot"]
	name := p.str("name")
	attrs := p.attrs("hidden_input")
	if combo {
		out += comboInput(p, listbox, multi)
	} else {
		if items := list(p["items"]); len(items) > 0 {
			st := pickerState{requested: map[string]bool{}}
			for _, e := range chosen {
				st.requested[e.Value] = true
			}
			b = st.items(items, id+"-items", 1)
			entries = st.matched
			if len(entries) == 0 && ph == "" {
				entries = st.first
			}
		}
		if !multi && len(entries) > 1 {
			entries = entries[:1]
		}
		labels := []string{}
		for _, e := range entries {
			labels = append(labels, e.Label)
		}
		if len(labels) == 0 {
			labels = append(labels, ph)
		}
		out += sub("button", p.attrs("trigger"), "type", "button", "class", "btn-outline btn", "id", trigger,
			"aria-haspopup", "listbox", "aria-expanded", "false", "aria-controls", listbox, "data-variant",
			"outline") + `<span class="truncate">` + esc(strings.Join(labels, ", ")) + "</span>" +
			styled(IconChevronDown, "text-muted-foreground opacity-50 shrink-0") + "</button>"
		if multi && !objects {
			entries = chosen
		}
		name = first(name, id+"-value")
		attrs = p.attrs("input")
	}
	out += sub("div", p.attrs("popover"), "id", id+"-popover", "data-popover", true, "aria-hidden",
		"true") + sub("div", p.attrs("listbox"), "role", "listbox", "id", listbox, "aria-orientation",
		"vertical", "aria-labelledby", when(!combo, trigger), "aria-multiselectable", when(multi, "true")) + b + "</div></div>"
	return out + sub("input", attrs, "type", "hidden", "name", when(name != "", name), "value", hidden(entries, multi, objects)) + "</div>"
}

func comboInput(p object, id string, multi bool) string {
	attrs := maps.Clone(p.attrs("input"))
	clearable := p.flag("clear") && !multi
	out := ""
	if clearable {
		wrapper := object{}
		for k, v := range attrs {
			if strings.EqualFold(k, "class") {
				wrapper[k] = v
				delete(attrs, k)
			}
		}
		out = sub("div", wrapper, "class", "input-group")
	}
	out += sub("input", attrs, "type", "text", "role", "combobox", "placeholder", p.str("placeholder"),
		"autocomplete", "off", "autocorrect", "off", "spellcheck", "false", "aria-autocomplete", "list",
		"aria-expanded", "false", "aria-controls", id)
	if clearable {
		out += `<span role="group" data-align="inline-end"><button type="button" data-clear aria-label="Clear selection">` +
			styled(IconClose, "size-4") + "</button>" + open("button", nil, "type", "button", "class", "btn",
			"data-variant", "ghost", "data-size", "icon-xs", "aria-label", "Open suggestions", "aria-haspopup",
			"listbox", "aria-expanded", "false", "aria-controls", id) + IconChevronDown + "</button></span></div>"
	} else if !multi {
		out += styled(IconChevronDown, "combobox-trigger-icon")
	}
	return out
}
