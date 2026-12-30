# Getting started

Use Go 1.27 or newer with goblade v0.10.0. The optional Laravel adapter targets go.laravel.com v0.7.0.

```sh
go get github.com/bowerbird-si/goblade-basecoat
```

## Render a card

```go
package main

import (
    "fmt"
    "github.com/bowerbird-si/goblade"
    "github.com/bowerbird-si/goblade-basecoat"
)

func main() {
    engine := goblade.New(basecoat.Register()...)
    html, err := engine.RenderString(
        `<x-bc-card :title="title"><x-bc-button href="/orders">View orders</x-bc-button></x-bc-card>`,
        map[string]any{"title": "Orders & returns"},
    )
    if err != nil {
        panic(err)
    }
    fmt.Println(html)
}
```

## Laravel for Go

Import `github.com/bowerbird-si/goblade-basecoat/laravel` as `bc` and
`github.com/bowerbird-si/goblade/laravel` as `blade`. Include
`bc.Package(blade.WithFS(views))` in the application's `Packages` list. This installs Blade,
the Basecoat components, the vendor asset routes and the publish command together.
Supply your application's view filesystem as `views`. Use `bc.PackageWith(options, blade.WithFS(views))`
for custom settings. Include `@basecoatStyles` in the head and `@basecoatScripts` before the body closes.

## Configure names and assets

```go
options := basecoat.DefaultOptions()
options.Namespace = "ui"
options.Prefix = "kit"
options.TagNamespace = "ui"
options.AssetBaseURL = "/static/basecoat"
options.Typeset = true
extensions, err := basecoat.RegisterWith(options)
if err != nil {
    panic(err)
}
engine := goblade.New(extensions...)
```

Canonical `<x-basecoat::button>` always works. These options also enable `<x-ui::button>`,
`<x-kit-button>` and `<ui:button>`. The default prefix is `bc`. Set it to the empty string
to disable short aliases. Bare tags require a prefix. No bare tags are enabled by default.

The default asset URL is `/vendor/basecoat`. Integrity is on and typeset is off.
Set `Resolver` to choose a URL and optional replacement bytes at render time. Set `Nonce`
to return a request nonce when the template omits it. Callbacks must be safe for concurrent use.
Use `basecoat.Assets()` with a file server or publish files when using standalone goblade.

## Next steps

Read [Actions](actions.md), [Forms](forms.md), [Assets and theming](assets-and-theming.md)
and the [Cookbook](cookbook.md). The [component reference](components.md) lists all 80 tags.
