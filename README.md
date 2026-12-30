# goblade-basecoat

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/goblade-basecoat/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/goblade-basecoat/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/goblade-basecoat) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/goblade-basecoat/) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT AND ISC](https://img.shields.io/badge/licence-MIT%20AND%20ISC-blue?style=flat)](#status-and-licence) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

Blade components for Basecoat UI on goblade and Laravel for Go. Community package, not affiliated with Laravel.

Use 77 UI components and three asset helpers. Render data as escaped text, compose markup with slots, and serve pinned Basecoat 1.3.0 files with SHA-384 integrity hashes.

## Quick start

```sh
go get github.com/bowerbird-si/goblade-basecoat
```

```go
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
```

The same code is in [`example_test.go`](example_test.go); CI compiles it, and runs it when it has an `// Output:` line.

## Installation and configuration

Use `basecoat.DefaultOptions()` and `basecoat.RegisterWith(options)` to change the prefix, asset URLs,
integrity settings or nonce resolver. Laravel applications can install the `laravel.Package` adapter
and run `basecoat:publish`. See [Getting started](docs/getting-started.md), the [component reference](docs/components.md)
and [Assets and theming](docs/assets-and-theming.md).

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/goblade-basecoat` | `go.laravel.com` v0.7.0 | v0.7.0 | v0.7.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
13 tests · 2 fuzz targets (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`oxblade-basecoat`](https://github.com/bowerbird-si/oxblade-basecoat): the Rust version of this package.
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Based on [Basecoat UI 1.3.0](https://github.com/hunvreus/basecoat/tree/1.3.0) and
[oxblade-basecoat 0.6.0](https://github.com/bowerbird-si/oxblade-basecoat/tree/ce6d91398950be2d591ff00767debed3b83558a9).
The Go code is MIT licensed. Bundled assets include MIT and ISC material. See [NOTICE](NOTICE).

## Status and licence

Maintenance status: active.

<!-- kit:licence -->
Licence: `MIT AND ISC`. See the [MIT licence](LICENSE). See [NOTICE](NOTICE) and [LICENSES/](LICENSES/) for third-party licences.
<!-- /kit:licence -->
