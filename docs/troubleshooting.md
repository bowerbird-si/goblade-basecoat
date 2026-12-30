# Troubleshooting

## Unknown component

Pass `basecoat.Register()...` to the engine that renders the view. In Laravel use the
[adapter](getting-started.md). Check that short aliases are enabled or use the canonical name.

## The template fails during rendering

Check that linked controls have a nonempty ID without whitespace, up to 256 bytes.
Bind numeric and Boolean values as expressions, such as `:length="6"` and `:open="true"`.
Use strings for picker values and unique IDs for repeated widgets. Validate links
with `basecoat.ValidateURL`. Secondary attributes accept only scalar values.

## Controls do not open

Include `@basecoatScripts` once. When selecting modules, include the matching controller.
For instance, tabs need `tabs`. Unknown modules return an error. Check the browser console
for integrity errors and publish matching bytes with `basecoat:publish --force` when upgrading.

## Theme changes on load

If the server sets the initial theme, omit the theme script. Otherwise put it in the
head before the stylesheet and supply the request nonce. See [Assets and theming](assets-and-theming.md).
