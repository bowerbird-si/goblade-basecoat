package basecoat_test

import (
	"fmt"

	"github.com/bowerbird-si/goblade"
	"github.com/bowerbird-si/goblade-basecoat"
)

func Example() {
	engine := goblade.New(basecoat.Register()...)
	html, err := engine.RenderString(`<x-bc-button variant="outline">{{ label }}</x-bc-button>`, map[string]any{"label": "Save & close"})
	if err != nil {
		panic(err)
	}
	fmt.Println(html)
	// Output: <button type="button" class="btn" data-variant="outline">Save &amp; close</button>
}
