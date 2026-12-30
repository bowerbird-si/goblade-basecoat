// Pagination and breadcrumbs adapted from oxblade-basecoat 0.6.0 (MIT).
package basecoat

import (
	"strconv"
	"strings"
)

func pageURL(base string, i int) string {
	path, fragment, has := strings.Cut(base, "#")
	path, q, _ := strings.Cut(path, "?")
	var query []string
	for _, pair := range strings.Split(q, "&") {
		key, _, _ := strings.Cut(pair, "=")
		if pair != "" && key != "page" {
			query = append(query, pair)
		}
	}
	return path + "?" + strings.Join(append(query, "page="+strconv.Itoa(i)), "&") + pick(has, "#"+fragment, "")
}

func (r *renderer) links() string {
	p, b := r.p, r.slot["slot"]
	var out strings.Builder
	write := out.WriteString
	if r.name == "breadcrumb" {
		slash := p.choice("separator", "chevron slash") == "slash"
		if p["items"] != nil {
			items := list(p["items"])
			current := -1
			for i, v := range items {
				m := obj(v)
				check(m["label"] != nil, "missing label")
				if m.flag("current") {
					check(current < 0, "multiple current items")
					current = i
				}
			}
			if current < 0 {
				current = len(items) - 1
			}
			write("<ol>")
			for i, v := range items {
				m := obj(v)
				label := esc(m.str("label"))
				if i != 0 {
					write(`<li aria-hidden="true">` + pick(slash, "/", strings.Replace(IconChevronRight, "<svg", "<svg data-rtl-flip", 1)) + "</li>")
				}
				write("<li>")
				href := link(m, "href", "href")
				if i == current {
					write(`<span aria-current="page">` + label + "</span>")
				} else if href != nil {
					write(open("a", nil, "href", href) + label + "</a>")
				} else {
					write("<span>" + label + "</span>")
				}
				write("</li>")
			}
			write("</ol>")
			b = out.String()
		}
		return r.element("nav", b, "class", "breadcrumb", "aria-label", "Breadcrumb")
	}
	base := ""
	if p["base_url"] != nil {
		base = must(ValidateURL(p.str("base_url")))
	}
	total := p.num("total", 0)
	current := p.num("current", 1)
	check(total <= MaxItems && current > 0 && (p["total"] == nil || current <= total), "invalid page range")
	if total > 0 || p["previous_url"] != nil || p["next_url"] != nil {
		write(`<ul class="flex flex-row items-center gap-1">`)
		control := func(prev bool) {
			key := pick(prev, "previous", "next")
			i := int(current) + 1
			if prev {
				i -= 2
			}
			if p[key+"_url"] == nil && (i < 1 || i > int(total)) {
				return
			}
			url := p.str(key+"_url", pageURL(base, i))
			write("<li>" + open("a", nil, "href", url, "class", "btn", "data-variant", "ghost"))
			if prev {
				write(styled(IconChevronLeft, "rtl:rotate-180"))
			}
			write("<span>" + esc(p.str(key+"_label", pick(prev, "Previous", "Next"))) + "</span>")
			if !prev {
				write(styled(IconChevronRight, "rtl:rotate-180"))
			}
			write("</a></li>")
		}
		control(true)
		page := func(i int) {
			active := float64(i) == current
			write("<li>" + open("a", nil, "href", pageURL(base, i), "class", "btn", "data-variant", pick(active,
				"outline", "ghost"), "data-size", "icon", "aria-current", when(active, "page")) + strconv.Itoa(i) + "</a></li>")
		}
		last := 0
		for i := 1; i <= int(total); i++ {
			if i != 1 && i != int(total) && (i < int(current)-1 || i > int(current)+1) {
				continue
			}
			if i-last == 2 {
				page(i - 1)
			} else if i-last > 2 {
				write(`<li aria-hidden="true"><div class="size-9 flex items-center justify-center [&>svg]:size-4 [&>svg]:shrink-0">` + IconEllipsis + "</div></li>")
			}
			page(i)
			last = i
		}
		control(false)
		write("</ul>")
		b = out.String()
	}
	return r.element("nav", b, "role", "navigation", "aria-label", "pagination", "class", "mx-auto flex w-full justify-center")
}
