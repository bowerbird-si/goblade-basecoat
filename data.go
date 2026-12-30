// Data components adapted from oxblade-basecoat 0.6.0 (MIT).
package basecoat

func (r *renderer) data() string {
	n, s, p := r.name, r.slot, r.p
	b := s["slot"]
	el := r.element
	for _, a := range r.attrs {
		if a.Name == "id" {
			if id, ok := a.Value.(string); ok {
				requireID(id)
			}
		}
	}
	switch n {
	case "table":
		caption := ""
		if p["caption"] != nil || s["caption"] != "" {
			caption = "<caption>" + r.content("caption") + "</caption>"
		}
		return s["toolbar"] + `<div class="table-container">` + el("table", caption+wrap("thead",
			s["head"])+b+wrap("tfoot", s["foot"]), "class", "table") + "</div>" + s["pagination"]
	case "table.th":
		p.choice("scope", "col row colgroup rowgroup")
		return el("th", b, "scope", p.str("scope", "col"))
	case "avatar-group", "kbd":
		return el(pick(n == "kbd", "kbd", "div"), b, "class", n)
	case "avatar":
		img := ""
		if p["src"] != nil {
			img = `<img src="` + esc(must(ValidateURL(p.str("src")))) + `" alt="` + esc(p.str("alt")) + `" />`
		}
		if p["fallback"] != nil || s["fallback"] != "" {
			img += "<span>" + r.content("fallback") + "</span>"
		}
		if s["badge"] != "" {
			b += `<span class="avatar-badge">` + s["badge"] + "</span>"
		}
		return el("span", img+b, "class", "avatar", "data-size", p.choice("size", "sm lg"))
	case "carousel":
		out := `<ul role="list" class="scrollbar" tabindex="0" aria-label="Slides">` + b + "</ul>"
		if p.flag("controls") {
			for _, prev := range []bool{true, false} {
				out += `<button type="button" class="btn absolute inset-y-0 -` + pick(prev, "start", "end") +
					`-12 my-auto" data-variant="outline" data-size="icon-sm" aria-label="` + pick(prev, "Previous",
					"Next") + ` slide" hidden>` + styled(pick(prev, IconChevronLeft, IconChevronRight), "rtl:rotate-180") + "</button>"
			}
		}
		return el("div", out, "class", "carousel", "role", "region", "aria-roledescription", "carousel", "aria-label", p["label"])
	case "code-block":
		title := p.str("title", p.str("filename", "Code"))
		head := ""
		if p.flag("copy", true) {
			head = `<div><button type="button" class="btn" data-variant="ghost" data-size="icon-xs" data-copy aria-label="Copy code" title="Copy code">` +
				IconCopy + IconCheck + "</button></div>"
		}
		if p["title"] != nil || p["filename"] != nil || s["title"] != "" {
			head = "<header><span>" + first(s["title"], esc(title)) + "</span>" + head + "</header>"
		}
		return el("div", head+`<pre class="scrollbar" tabindex="0" aria-label="`+esc(title)+`">`+open("code",
			nil, "class", when(p.str("language") != "", "language-"+p.str("language")))+first(b,
			r.content("code"))+"</code></pre>", "class", "code-block")
	case "chart":
		return el("canvas", b, "id", p["id"], "role", "img", "aria-label", p["label"])
	case "attachment":
		out := ""
		if s["icon"] != "" {
			out = `<figure aria-hidden="true">` + s["icon"] + "</figure>"
		}
		name, meta := r.content("name"), first(s["meta"], esc(p.str("meta", p.str("size"))))
		if name != "" || p["name"] != nil {
			name = `<p dir="auto">` + name + "</p>"
		}
		out += wrap("section", name+wrap("p", meta)+b)
		if p["href"] != nil {
			out += open("a", nil, "href", p["href"], "aria-label", "Open "+first(p.str("name"), "attachment")) + "</a>"
		}
		return el("div", out+wrap("div", s["actions"]), "class", "attachment")
	case "bubble", "message":
		align := when(p.choice("align", "start end") == "end", "end")
		if n == "bubble" {
			return el("div", b, "class", n, "data-align", align, "data-variant", p.choice("variant", "default secondary muted tinted outline destructive ghost"))
		}
		return el("li", s["avatar"]+"<div>"+wrap("header", s["header"])+b+wrap("footer", s["footer"])+"</div>", "class", n, "data-align", align)
	case "trace":
		return el("ol", b, "class", "trace", "role", "list", "aria-label", p["label"])
	default:
		return el(map[string]string{"table.head": "thead", "table.body": "tbody", "table.foot": "tfoot", "table.row": "tr", "table.td": "td"}[n], b)
	}
}
