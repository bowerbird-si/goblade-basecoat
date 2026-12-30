# Basecoat for Go

Implement the component and asset contract of oxblade-basecoat 0.6.0 for goblade 0.10.
Basecoat CSS and JavaScript stay at 1.3.0. Chart.js and Tailwind compilation belong to the application.
The component reference in docs defines props and slots. Register() installs canonical and short names.
RegisterWith(DefaultOptions()) has the same defaults. No global mutable render state.
Reject malformed props, unsupported choices and unsafe URLs. Escape data and preserve rendered slots.
Limit collections to 2,000 entries and recursive items to 16 levels.
Publish(dir, false) leaves existing files alone. Serve the embedded files or publish them under public/vendor/basecoat.

## Rendering details

Component fields are listed in [the reference](../docs/components.md).
Both snake_case and kebab-case prop names bind to the same field.
The three asset directives accept positional or named arguments in the order documented in
[Assets and theming](../docs/assets-and-theming.md). Unset options use the registration defaults.
A nil module list loads the bundle. An empty list loads only the core and companion.
Maps use a deterministic order, with data-side before data-align on positioned panels.
A Go map does not preserve insertion order. Use template attributes when author order matters.
Slot whitespace follows goblade. Rendering errors use Go errors and goblade source locations.

## Verification

The fixture suite compares HTML bytes for successful renders and checks rejection for invalid inputs.
It includes the pinned Basecoat macro examples, each registered component, each prop and named slot,
and cases combining structured items, slots and attributes. The asset manifest pins SHA-256 and SRI
for all published files. The Laravel integration test exercises a view, a vendor route and the CLI.
