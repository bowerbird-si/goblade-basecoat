// Forms adapted from oxblade-basecoat 0.6.0 (MIT).
package basecoat

import (
	"strconv"
	"strings"
)

func (r *renderer) form() string {
	p, s, n := r.p, r.slot, r.name
	b := s["slot"]
	bad := when(p.flag("invalid"), "true")
	switch n {
	case "label":
		if p["for"] != nil {
			p["for_id"] = p["for"]
		}
		if p["for_id"] != nil {
			requireID(p.str("for_id"))
		}
		return r.element("label", b, "class", "label", "for", p["for_id"])
	case "textarea":
		if p["value"] != nil {
			b = esc(p.str("value"))
		}
		return r.element("textarea", b, "class", "textarea", "aria-invalid", bad)
	case "native-select":
		return r.element("select", b, "class", "select", "aria-invalid", bad)
	case "radio-group":
		return r.element("fieldset", wrap("legend", esc(p.str("legend", p.str("label"))))+b, "role",
			"radiogroup", "class", "grid gap-3", "data-slot", "radio-group", "aria-orientation",
			p.choice("orientation", "horizontal vertical"))
	case "input-group":
		addon := func(k string) string {
			if s[k] == "" {
				return ""
			}
			return `<span role="group" data-align="inline-` + k + `">` + s[k] + "</span>"
		}
		return r.element("div", addon("start")+b+addon("end"), "class", "input-group", "data-orientation", p.choice("orientation", "horizontal vertical"))
	case "input-otp":
		length := int(max(1, min(16, p.num("length", 6))))
		out := r.root("div", "class", "input-otp", "id", p["id"]) +
			`<input class="input" type="text" name="` + esc(p.str("name", "code")) +
			`" aria-label="Verification code" inputmode="numeric" autocomplete="one-time-code" spellcheck="false" maxlength="` +
			strconv.Itoa(length) + `" value="" dir="ltr"` + pick(bad != nil, ` aria-invalid="true"`, "") + `><div aria-hidden="true"><div>`
		for i := 0; i < length; i++ {
			if i > 0 && float64(i) == p.num("separator_after", 0) {
				out += `</div><svg aria-hidden="true" xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M5 12h14"/></svg><div>`
			}
			out += "<span></span>"
		}
		return out + "</div></div></div>"
	case "field":
		id := p.str("id")
		label, desc, msg := r.content("label"), r.content("description"), r.content("error")
		var ids []string
		part := func(k, v string) string {
			if v == "" {
				return ""
			}
			var key any
			if id != "" {
				key = requireID(id + "-" + k)
				ids = append(ids, key.(string))
			}
			return open("p", nil, "role", when(k == "error", "alert"), "id", key) + v + "</p>"
		}
		messages := part("description", desc) + part("error", msg)
		if label != "" {
			label = open("label", nil, "for", p["id"]) + label + pick(p.flag("required"), ` <span aria-hidden="true">*</span>`, "") + "</label>"
		}
		if in(p.str("orientation"), "horizontal responsive") && label != "" && messages != "" {
			b = "<section>" + label + messages + "</section>" + b
		} else {
			b = label + b + messages
		}
		return r.element("div", b, "role", "group", "class", "field", "data-orientation",
			p.choice("orientation", "vertical horizontal responsive"), "data-invalid", bad != nil || msg != "",
			"data-required", p.flag("required"), "aria-describedby", when(len(ids) > 0, strings.Join(ids, " ")))
	}
	kind := map[string]string{"switch": "checkbox", "radio": "radio", "checkbox": "checkbox", "input": "text", "slider": "range"}[n]
	input := r.root("input", "type", kind, "role", when(n == "switch", "switch"), "class", "input", "aria-invalid", bad)
	label := first(b, r.content("label"))
	if label == "" || n == "input" || n == "slider" {
		return input
	}
	prefix := map[string]string{"checkbox": `<label class="label gap-3">`,
		"radio": `<label class="flex items-center gap-3">`, "switch": `<label class="field" data-orientation="horizontal">`}[n]
	return prefix + input + "<span>" + label + "</span></label>"
}
