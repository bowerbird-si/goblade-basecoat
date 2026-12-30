// Navigation and feedback adapted from oxblade-basecoat 0.6.0 (MIT).
package basecoat

import (
	"fmt"
	"strconv"
	"strings"
)

func (r *renderer) navigation() string {
	p, n, b := r.p, r.name, r.slot["slot"]
	id := p.str("id")
	switch n {
	case "breadcrumb", "pagination":
		return r.links()
	case "toast":
		return r.toast()
	case "toaster":
		for k, v := range obj(p["attrs"]) {
			if strings.EqualFold(k, "data-align") && p["align"] == nil {
				p["align"] = v
			}
		}
		out := r.main("ol", "attrs", "id", p.str("id", "toaster"), "class", "toaster", "role", "list",
			"aria-label", "Notifications", "data-align", p.choice("align", "start center end"))
		var items strings.Builder
		for _, v := range list(p["toasts"]) {
			m := obj(v)
			check(m != nil, "invalid toast")
			child := renderer{component: &component{name: "toast", values: m}}
			items.WriteString(must(child.execute()).String())
		}
		return out + items.String() + b + "</ol>"
	case "sidebar.group":
		return r.overlay()
	case "sidebar.item":
		tag := pick(p["href"] != nil, "a", "button")
		return "<li>" + r.main(tag, "", "href", p["href"], "type", when(tag == "button", "button"),
			"aria-current", when(p.flag("current"), "page")) + r.slot["icon"] + "<span>" + b + "</span></" + tag + "></li>"
	case "dropdown-menu.item":
		tag := pick(p["href"] != nil, "a", "div")
		return r.main(tag, "", "role", "menuitem", "href", p["href"], "aria-disabled", when(p.flag("disabled"), "true")) + b + "</" + tag + ">"
	case "tabs":
		return r.tabs()
	case "tabs.tab":
		if p["controls"] != nil {
			requireID(p.str("controls"))
		}
		return r.main("button", "", "type", "button", "role", "tab", "id", id, "aria-controls", p["controls"],
			"aria-selected", p.flag("selected"), "tabindex", pick(p.flag("selected") && !p.flag("disabled"), "0",
				"-1"), "disabled", p.flag("disabled")) + b + "</button>"
	case "tabs.panel":
		return r.main("div", "", "role", "tabpanel", "id", id, "aria-labelledby",
			requireID(p.str("labelled_by")), "tabindex", "-1", "hidden", p.flag("hidden")) + b + "</div>"
	case "sidebar":
		p.choice("side", "left right")
		show := p.flag("open", p.flag("initial_open", true))
		initial := p["initial_open"]
		if initial == nil && !show {
			initial = false
		}
		out := r.main("aside", "main_attrs", "id", id, "class", "sidebar", "data-side", p.str("side", "left"),
			"aria-hidden", !show, "inert", !show, "data-breakpoint", p["breakpoint"], "data-initial-open",
			when(initial != nil, fmt.Sprint(initial)), "data-initial-mobile-open",
			when(p["initial_mobile_open"] != nil, fmt.Sprint(p["initial_mobile_open"]))) + open("nav", nil,
			"aria-label", p.str("label", "Sidebar navigation"))
		part := func(k string) string {
			if r.content(k) == "" {
				return ""
			}
			return sub(k, p.attrs(k)) + r.content(k) + "</" + k + ">"
		}
		return out + part("header") + sub("section", p.attrs("content")) + r.menu("menu", id+"-content") + "</section>" + part("footer") + "</nav></aside>"
	case "dropdown-menu":
		return r.main("div", "main_attrs", "id", id, "class", n) + sub("button", p.attrs("trigger"), "type",
			"button", "id", id+"-trigger", "aria-haspopup", "menu", "aria-controls", id+"-menu", "aria-expanded",
			"false") + r.content("trigger") + "</button>" + sub("div", p.attrs("popover"), "id", id+"-popover",
			"data-popover", true, "aria-hidden", "true") + sub("div", p.attrs("menu"), "role", "menu", "id",
			id+"-menu", "aria-labelledby", id+"-trigger") + r.menu("items", id+"-items") + "</div></div></div>"
	default:
		var start, end string
		if n == "command-dialog" {
			start = r.main("dialog", "dialog_attrs", "id", id, "class", n, "aria-label", "Command menu", "open",
				p.flag("open"), "data-bc-backdrop-close", when(p.flag("close_on_overlay_click", true), "true")) +
				open("div", nil, "class", "command", "data-filter", when(p.flag("manual_filter"), "manual"))
			end = "</dialog>"
		} else {
			start = r.main("div", "main_attrs", "id", id, "class", "command", "aria-label", "Command menu")
		}
		return start + "<header>" + IconSearch + sub("input", p.attrs("input"), "type", "text", "id",
			id+"-input", "placeholder", p.str("placeholder", "Type a command or search..."), "autocomplete", "off",
			"autocorrect", "off", "spellcheck", "false", "aria-autocomplete", "list", "role", "combobox",
			"aria-expanded", "true", "aria-controls", id+"-menu") + "</header>" + sub("div", p.attrs("menu"),
			"role", "menu", "id", id+"-menu", "aria-orientation", "vertical", "data-empty", p.str("empty_text",
				"No results found."), "class", "") + r.menu("items", id+"-items") + "</div></div>" + end
	}
}

func (r *renderer) tabs() string {
	p := r.p
	id := p.str("id")
	sets := list(p["tabsets"])
	out := r.main("div", "main_attrs", "class", "tabs", "id", id)
	if len(sets) == 0 && r.slot["tablist"] == "" {
		return out + r.slot["slot"] + "</div>"
	}
	out += sub("nav", p.attrs("tablist"), "role", "tablist", "aria-orientation", "horizontal")
	if len(sets) == 0 {
		return out + r.slot["tablist"] + "</nav>" + r.slot["slot"] + "</div>"
	}
	selected := -1
	for i, v := range sets {
		m := obj(v)
		check(m != nil, "invalid tab")
		off := false
		for k, x := range m.attrs("tab") {
			if strings.EqualFold(k, "disabled") && x != nil && x != false || strings.EqualFold(k, "aria-disabled") && (x == true || x == "true") {
				off = true
			}
		}
		if !off && (selected < 0 || float64(i+1) == p.num("default_tab_index", 1)) {
			selected = i
		}
	}
	var tabs, panels strings.Builder
	for i, v := range sets {
		m := obj(v)
		key := strconv.Itoa(i + 1)
		tab, panel := id+"-tab-"+key, id+"-panel-"+key
		active := selected == i
		text := m.str("panel")
		tabs.WriteString(sub("button", m.attrs("tab"), "type", "button", "role", "tab", "id", tab,
			"aria-controls", when(text != "", panel), "aria-selected", active, "tabindex", pick(active, "0",
				"-1")) + esc(m.str("tab")) + "</button>")
		if text != "" {
			panels.WriteString(sub("div", m.attrs("panel"), "role", "tabpanel", "id", panel, "aria-labelledby",
				tab, "tabindex", "-1", "hidden", !active) + esc(text) + "</div>")
		}
	}
	return out + tabs.String() + "</nav>" + panels.String() + "</div>"
}

func link(m object, preferred, other string) any {
	var result any
	for _, k := range []string{other, preferred} {
		if m[k] != nil {
			result = must(ValidateURL(m.str(k)))
		}
	}
	return result
}

func (r *renderer) menu(key, prefix string) string {
	items := list(r.p[key])
	if len(items) == 0 {
		return r.slot["slot"]
	}
	remaining := MaxItems
	side := r.name == "sidebar"
	command := strings.HasPrefix(r.name, "command")
	var out strings.Builder
	write := out.WriteString
	var tree func([]any, string, int)
	tree = func(nodes []any, prefix string, depth int) {
		if len(nodes) == 0 {
			return
		}
		remaining -= len(nodes)
		check(remaining >= 0 && depth <= MaxDepth, "too many menu items")
		for i, v := range nodes {
			m := obj(v)
			check(m != nil, "invalid menu item")
			id := prefix + "-" + strconv.Itoa(i+1)
			attrs := obj(m["attrs"])
			label := esc(m.str("label"))
			icon := esc(m.str("icon"))
			switch m.str("type") {
			case "separator":
				write(`<hr role="separator">`)
			case "group":
				key := requireID(m.str("id", "group-label-"+id))
				write(sub("div", attrs, "role", "group", "aria-labelledby", when(!side || label != "", key)))
				if side {
					if label != "" {
						write(open("h3", nil, "id", key) + label + "</h3>")
					}
					write("<ul>")
				} else {
					tag := pick(command, "span", "div")
					write(open(tag, nil, "role", "heading", "id", key) + label + "</" + tag + ">")
				}
				tree(list(m["items"]), id, depth+1)
				if side {
					write("</ul>")
				}
				write("</div>")
			case "submenu":
				if !side {
					continue
				}
				key := "submenu-" + id
				write("<li>" + sub("details", attrs, "id", key, "open", m["open"] == true) + open("summary", nil,
					"aria-controls", key+"-content") + icon + "<span>" + label + "</span></summary>" + open("ul", nil, "id", key+"-content"))
				tree(list(m["items"]), id, depth+1)
				write("</ul></details></li>")
			case "", "item":
				href := link(m, "url", "href")
				if side {
					tag := pick(href != nil, "a", "button")
					write("<li>" + sub(tag, attrs, "href", href, "type", when(href == nil, "button"), "aria-current",
						when(m["current"] == true, "page")) + icon + "<span>" + label + "</span></" + tag + "></li>")
					continue
				}
				tag := pick(href != nil, "a", "div")
				write(sub(tag, attrs, "id", id, "role", "menuitem", "href", href, "data-keywords",
					when(command && m.str("keywords") != "", m["keywords"]), "data-shortcut", when(m.str("shortcut") != "",
						m["shortcut"]), "aria-disabled", when(m["disabled"] == true, "true")) + icon + label + "</" + tag + ">")
			}
		}
	}
	tree(items, prefix, 0)
	return out.String()
}

func (r *renderer) toast() string {
	p := r.p
	category := p.str("category", "success")
	icon := map[string]string{"success": IconSuccess, "error": IconError, "info": IconInfo, "warning": IconWarning, "loading": IconSpinner}[category]
	check(icon != "", "invalid category")
	out := r.main("li", "attrs", "class", "toast", "data-category", category, "data-duration",
		p["duration"]) + open("div", nil, "class", "toast-content", "role", pick(category == "error", "alert",
		"status"), "aria-atomic", "true") + first(r.slot["icon"], icon) + "<section>" + wrap("h2",
		r.content("title")) + wrap("p", r.content("description")) + r.slot["slot"] + "</section>"
	footer := ""
	for _, k := range []string{"action", "cancel"} {
		if r.slot[k] != "" {
			footer += r.slot[k]
		} else if p[k] != nil {
			m := obj(p[k])
			href := link(m, "href", "url")
			tag := pick(href != nil, "a", "button")
			footer += open(tag, nil, "href", href, "type", when(href == nil, "button"), "class", "btn",
				"data-variant", "outline", "data-size", "sm", "data-toast-"+k, true) + esc(m.str("label")) + "</" +
				tag + ">"
		}
	}
	if p.flag("close_button", true) {
		footer += `<button type="button" class="btn" data-variant="ghost" data-size="icon-sm" aria-label="Close toast">` + IconClose + "</button>"
	}
	return out + wrap("footer", footer) + "</div></li>"
}
