// Markup adapted from oxblade-basecoat 0.6.0 (MIT).
package basecoat

import (
	"math"
	"strconv"
	"strings"
)

func styled(icon, class string) string {
	return strings.Replace(icon, "<svg", `<svg class="`+class+`"`, 1)
}

func (r *renderer) render() string {
	p, s, n := r.p, r.slot, r.name
	b := s["slot"]
	el := r.element
	c := r.content
	switch n {
	case "styles", "scripts", "theme-script":
		return r.assets()
	case "button", "toggle", "toggle-group", "button-group":
		vertical := when(p.choice("orientation", "horizontal vertical") == "vertical", "vertical")
		size := p.choice("size", "xs sm default lg icon icon-xs icon-sm icon-lg sm-icon lg-icon")
		if size == "sm-icon" {
			size = "icon-sm"
		} else if size == "lg-icon" {
			size = "icon-lg"
		}
		if n == "button-group" {
			return el("div", b, "role", "group", "class", "button-group", "data-orientation", vertical)
		}
		if n == "button" {
			tag, k, v := "button", "type", "button"
			if p["href"] != nil {
				tag, k, v = "a", "href", p.str("href")
			}
			return el(tag, s["icon"]+b, k, v, "class", "btn", "data-variant", p.choice("variant",
				"primary secondary outline ghost link destructive"), "data-size", size)
		}
		v := p.choice("variant", "ghost outline")
		if n == "toggle-group" {
			return el("fieldset", b, "class", "button-group", "role", "group", "data-variant", v, "data-size", size, "data-orientation", vertical)
		}
		return el("button", s["icon"]+b, "type", "button", "class", "btn", "data-variant", p.str("variant",
			"ghost"), "data-size", size, "aria-pressed", p.flag("pressed"))
	case "theme-switcher":
		label := p.str("label", "Toggle dark mode")
		p.choice("side", "top right bottom left")
		return el("button", `<span class="hidden dark:block">`+first(s["light"],
			IconSun)+`</span><span class="block dark:hidden">`+first(s["dark"], IconMoon)+"</span>", "type",
			"button", "class", "btn size-8", "data-variant", "outline", "data-size", "icon", "aria-label", label,
			"data-tooltip", label, "data-side", p.str("side", "bottom"), "data-bc-theme-toggle", true)
	case "tooltip":
		check(strings.TrimSpace(p.str("text")) != "", "empty tooltip")
		p.choice("tag", "span div a button")
		return el(p.str("tag", "span"), b, "type", when(p["tag"] == "button", "button"), "data-tooltip",
			p["text"], "data-side", p.choice("side", "top bottom left right inline-start inline-end"), "data-align",
			p.choice("align", "start center end"))
	case "alert":
		danger := p.choice("variant", "default destructive") == "destructive"
		return el("div", s["icon"]+wrap("h2", c("title"))+wrap("section", first(b,
			c("description")))+wrap("footer", s["actions"]), "class", "alert", "role", pick(danger, "alert",
			"status"), "data-variant", when(danger, "destructive"))
	case "badge":
		return el(pick(p["href"] != nil, "a", "span"), s["icon"]+b, "class", "badge", "href", p["href"],
			"data-variant", p.choice("variant", "primary secondary outline destructive"))
	case "progress":
		lo, hi := p.num("min", 0), p.num("max", 100)
		check(hi > lo && !math.IsInf(hi-lo, 0), "invalid progress range")
		v := max(lo, min(hi, p.num("value", 0)))
		return el("div", `<span style="width: `+decimal((v-lo)/(hi-lo)*100)+`%"></span>`, "class", "progress",
			"role", "progressbar", "aria-label", p["label"], "aria-valuenow", v, "aria-valuemin", lo,
			"aria-valuemax", hi)
	case "skeleton":
		return el("div", b, "class", "skeleton", "aria-hidden", "true")
	case "spinner":
		return el("svg", `<path d="M12 4a8 8 0 1 1-8 8"/>`+b, "role", "status", "aria-label", p.str("label",
			"Loading"), "class", "animate-spin", "xmlns", "http://www.w3.org/2000/svg", "width", "24", "height",
			"24", "viewBox", "0 0 24 24", "fill", "none", "stroke", "currentColor", "stroke-width", "2",
			"stroke-linecap", "round", "stroke-linejoin", "round")
	case "empty":
		return el("section", "<header>"+wrap("figure", first(s["media"], s["icon"]))+wrap("h3",
			c("title"))+wrap("p", c("description"))+"</header>"+wrap("section", first(s["body"], b)+s["actions"]),
			"class", "empty")
	case "marker":
		return el("div", s["icon"]+wrap("span", first(b, c("label"))), "class", "marker", "role", "status",
			"data-variant", when(p.choice("variant", "default separator border") != "default", p["variant"]))
	case "card", "card.header":
		header := first(pick(n == "card", s["header"], b), wrap("h2", c("title"))+wrap("p", c("description")))
		if s["action"] != "" {
			header += `<div class="card-action">` + s["action"] + "</div>"
		}
		if n == "card.header" {
			return el("header", header)
		}
		if !p.flag("raw") && (header != "" || s["footer"] != "") {
			b = wrap("section", b)
		}
		return el("div", wrap("header", header)+b+wrap("footer", s["footer"]), "class", "card")
	case "card.content":
		return el("section", b)
	case "card.footer":
		return el("footer", b)
	case "accordion":
		return el("section", b, "class", "accordion", "data-multiple", p.flag("multiple"))
	case "accordion.item":
		return el("details",
			"<summary><h2>"+c("title")+"</h2>"+IconChevronDown+"</summary><section>"+b+"</section>", "class",
			"group border-b last:border-b-0", "open", p.flag("open") && !p.flag("disabled"), "aria-disabled",
			when(p.flag("disabled"), "true"))
	case "collapsible":
		return el("details", "<summary>"+first(s["trigger"], c("title"))+"</summary>"+b, "open", p.flag("open"))
	case "separator":
		return r.root("hr", "role", pick(p.flag("decorative"), "none", "separator"), "aria-orientation",
			when(p.choice("orientation", "horizontal vertical") == "vertical" && !p.flag("decorative"), "vertical"))
	case "scroll-area":
		return el("div", b, "class", "scrollbar", "role", "region", "tabindex", "0", "aria-label", p["label"])
	case "aspect-ratio":
		if p["ratio"] == nil {
			return el("div", b)
		}
		ratio := strings.TrimSpace(p.str("ratio"))
		if in(ratio, "video square") {
			return el("div", b, "class", "aspect-"+ratio)
		}
		parts := strings.Split(ratio, "/")
		check(len(parts) <= 2, "invalid ratio")
		for i, v := range parts {
			v = strings.TrimSpace(v)
			check(strings.Trim(v, "0123456789.") == "" && !strings.HasSuffix(v, ".") && must(strconv.ParseFloat(v, 64)) > 0, "invalid ratio")
			parts[i] = v
		}
		return el("div", b, "style", "aspect-ratio: "+strings.Join(parts, " / "))
	case "direction":
		p.choice("dir", "rtl ltr auto")
		return el("div", b, "dir", p.str("dir", "rtl"), "lang", p["lang"])
	case "item":
		return el("article", wrap("figure", s["media"])+"<section>"+wrap("h3", c("title"))+wrap("p",
			c("description"))+b+"</section>"+wrap("aside", s["actions"]), "class", "item", "data-variant",
			p.choice("variant", "default outline muted"), "data-size", p.choice("size", "default sm"))
	case "label", "input", "textarea", "checkbox", "radio", "switch", "radio-group", "slider", "native-select", "input-group", "input-otp", "field":
		return r.form()
	case "select", "select.option", "select.group", "combobox", "popover", "dialog", "alert-dialog", "drawer", "sheet":
		return r.overlay()
	case "table", "table.head", "table.body", "table.foot", "table.row", "table.th", "table.td", "avatar",
		"avatar-group", "kbd", "carousel", "code-block", "chart", "attachment", "bubble", "message", "trace":
		return r.data()
	default:
		return r.navigation()
	}
}
