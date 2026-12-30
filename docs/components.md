# Component reference

Use the qualified names below or replace `x-basecoat::` with `x-bc-`.
Bind lists, maps, numbers and booleans with a leading colon. Both snake_case and kebab-case
work for multiword props. Every example uses the default configuration.
Named slots contain rendered Blade markup. Use escaped echoes for data inside slots.

| Example | Props | Named slots |
| --- | --- | --- |
| `<x-basecoat::accordion />` | `multiple` | — |
| `<x-basecoat::accordion.item />` | `title`, `open`, `disabled` | `title` |
| `<x-basecoat::alert title="Saved" />` | `variant`, `title`, `description` | `icon`, `title`, `description`, `actions` |
| `<x-basecoat::alert-dialog id="demo" />` | `id`, `trigger`, `title`, `description`, `open`, `dialog_attrs`, `trigger_attrs`, `header_attrs`, `footer_attrs` | `trigger`, `header`, `title`, `description`, `footer` |
| `<x-basecoat::aspect-ratio />` | `ratio` | — |
| `<x-basecoat::attachment name="Report" />` | `href`, `name`, `meta`, `size` | `icon`, `name`, `meta`, `actions` |
| `<x-basecoat::avatar fallback="JP" />` | `size`, `src`, `alt`, `fallback` | `fallback`, `badge` |
| `<x-basecoat::avatar-group />` | — | — |
| `<x-basecoat::badge variant="secondary">New</x-basecoat::badge>` | `variant`, `href` | `icon` |
| `<x-basecoat::breadcrumb />` | `items`, `separator` | — |
| `<x-basecoat::bubble>Hello</x-basecoat::bubble>` | `align`, `variant` | — |
| `<x-basecoat::button variant="outline">Save</x-basecoat::button>` | `variant`, `size`, `href` | `icon` |
| `<x-basecoat::button-group />` | `orientation` | — |
| `<x-basecoat::card>Order details</x-basecoat::card>` | `title`, `description`, `raw` | `header`, `title`, `description`, `action`, `footer` |
| `<x-basecoat::card.content />` | — | — |
| `<x-basecoat::card.footer />` | — | — |
| `<x-basecoat::card.header />` | `title`, `description` | `title`, `description`, `action` |
| `<x-basecoat::carousel label="Photos" />` | `label`, `controls` | — |
| `<x-basecoat::chart />` | `id`, `label` | — |
| `<x-basecoat::checkbox />` | `label`, `invalid` | — |
| `<x-basecoat::code-block>go test ./...</x-basecoat::code-block>` | `filename`, `title`, `language`, `copy`, `code` | `title` |
| `<x-basecoat::collapsible />` | `title`, `open` | `trigger` |
| `<x-basecoat::combobox id="demo" />` | `id`, `selected`, `name`, `multiple`, `placeholder`, `close_on_select`, `clear`, `auto_highlight`, `format`, `main_attrs`, `input_attrs`, `popover_attrs`, `listbox_attrs`, `hidden_input_attrs` | — |
| `<x-basecoat::command id="demo" />` | `id`, `items`, `placeholder`, `empty_text`, `main_attrs`, `input_attrs`, `menu_attrs` | — |
| `<x-basecoat::command-dialog id="demo" />` | `id`, `items`, `placeholder`, `empty_text`, `open`, `close_on_overlay_click`, `manual_filter`, `dialog_attrs`, `input_attrs`, `menu_attrs` | — |
| `<x-basecoat::dialog id="demo" trigger="Review" />` | `id`, `trigger`, `title`, `description`, `footer`, `open`, `close_button`, `close_on_overlay_click`, `dialog_attrs`, `trigger_attrs`, `header_attrs`, `body_attrs`, `footer_attrs` | `trigger`, `header`, `title`, `description`, `footer` |
| `<x-basecoat::direction />` | `dir`, `lang` | — |
| `<x-basecoat::drawer id="demo" />` | `id`, `trigger`, `title`, `description`, `open`, `close_on_overlay_click`, `dialog_attrs`, `trigger_attrs`, `side` | `trigger`, `header`, `title`, `description`, `footer` |
| `<x-basecoat::dropdown-menu id="demo" />` | `id`, `trigger`, `items`, `main_attrs`, `trigger_attrs`, `popover_attrs`, `menu_attrs` | `trigger` |
| `<x-basecoat::dropdown-menu.item>Open</x-basecoat::dropdown-menu.item>` | `href`, `disabled` | — |
| `<x-basecoat::empty />` | `title`, `description` | `media`, `icon`, `title`, `description`, `body`, `actions` |
| `<x-basecoat::field label="Name" />` | `id`, `label`, `description`, `error`, `required`, `invalid`, `orientation` | `label`, `description`, `error` |
| `<x-basecoat::input />` | `invalid` | — |
| `<x-basecoat::input-group />` | `orientation` | `start`, `end` |
| `<x-basecoat::input-otp id="demo" />` | `id`, `length`, `name`, `separator_after`, `invalid` | — |
| `<x-basecoat::item title="Details" />` | `variant`, `size`, `title`, `description` | `media`, `title`, `description`, `actions` |
| `<x-basecoat::kbd>Enter</x-basecoat::kbd>` | — | — |
| `<x-basecoat::label for="name">Name</x-basecoat::label>` | `for_id`, `for` | — |
| `<x-basecoat::marker label="Today" />` | `label`, `variant` | `icon` |
| `<x-basecoat::message>Sent</x-basecoat::message>` | `align` | `avatar`, `header`, `footer` |
| `<x-basecoat::native-select />` | `invalid` | — |
| `<x-basecoat::pagination />` | `current`, `total`, `base_url`, `previous_url`, `next_url`, `previous_label`, `next_label` | — |
| `<x-basecoat::popover id="demo" />` | `id`, `trigger`, `side`, `align`, `main_attrs`, `trigger_attrs`, `popover_attrs` | `trigger` |
| `<x-basecoat::progress :value="50" />` | `value`, `min`, `max`, `label` | — |
| `<x-basecoat::radio />` | `label`, `invalid` | — |
| `<x-basecoat::radio-group />` | `label`, `legend`, `orientation` | — |
| `<x-basecoat::scripts />` | `modules`, `chart`, `integrity`, `nonce` | — |
| `<x-basecoat::scroll-area />` | `label` | — |
| `<x-basecoat::select id="demo" />` | `id`, `selected`, `name`, `items`, `multiple`, `placeholder`, `close_on_select`, `format`, `main_attrs`, `trigger_attrs`, `popover_attrs`, `listbox_attrs`, `input_attrs` | — |
| `<x-basecoat::select.group />` | `id`, `label` | — |
| `<x-basecoat::select.option value="value">Option</x-basecoat::select.option>` | `value`, `selected`, `disabled` | — |
| `<x-basecoat::separator />` | `orientation`, `decorative` | — |
| `<x-basecoat::sheet id="demo" />` | `id`, `trigger`, `title`, `description`, `open`, `close_button`, `close_on_overlay_click`, `dialog_attrs`, `trigger_attrs`, `side` | `trigger`, `header`, `title`, `description`, `footer` |
| `<x-basecoat::sidebar id="demo" />` | `id`, `label`, `open`, `side`, `header`, `footer`, `menu`, `breakpoint`, `initial_open`, `initial_mobile_open`, `main_attrs`, `header_attrs`, `content_attrs`, `footer_attrs` | `header`, `footer` |
| `<x-basecoat::sidebar.group />` | `id`, `label` | — |
| `<x-basecoat::sidebar.item>Home</x-basecoat::sidebar.item>` | `href`, `current` | `icon` |
| `<x-basecoat::skeleton />` | — | — |
| `<x-basecoat::slider />` | `invalid` | — |
| `<x-basecoat::spinner />` | `label` | — |
| `<x-basecoat::styles />` | `typeset`, `integrity`, `nonce` | — |
| `<x-basecoat::switch />` | `label`, `invalid` | — |
| `<x-basecoat::table />` | `caption` | `toolbar`, `caption`, `head`, `foot`, `pagination` |
| `<x-basecoat::table.body />` | — | — |
| `<x-basecoat::table.foot />` | — | — |
| `<x-basecoat::table.head />` | — | — |
| `<x-basecoat::table.row />` | — | — |
| `<x-basecoat::table.td>10</x-basecoat::table.td>` | — | — |
| `<x-basecoat::table.th>Amount</x-basecoat::table.th>` | `scope` | — |
| `<x-basecoat::tabs id="demo" />` | `id`, `tabsets`, `default_tab_index`, `main_attrs`, `tablist_attrs` | `tablist` |
| `<x-basecoat::tabs.panel id="demo" labelled_by="tab" />` | `id`, `labelled_by`, `hidden` | — |
| `<x-basecoat::tabs.tab id="demo">Home</x-basecoat::tabs.tab>` | `id`, `controls`, `selected`, `disabled` | — |
| `<x-basecoat::textarea />` | `invalid`, `value` | — |
| `<x-basecoat::theme-script />` | `nonce` | — |
| `<x-basecoat::theme-switcher />` | `label`, `side` | `light`, `dark` |
| `<x-basecoat::toast title="Saved" />` | `category`, `title`, `description`, `action`, `cancel`, `duration`, `close_button`, `attrs` | `icon`, `title`, `description`, `action`, `cancel` |
| `<x-basecoat::toaster />` | `id`, `toasts`, `align`, `attrs` | — |
| `<x-basecoat::toggle>Pin</x-basecoat::toggle>` | `pressed`, `variant`, `size` | `icon` |
| `<x-basecoat::toggle-group />` | `variant`, `size`, `orientation` | — |
| `<x-basecoat::tooltip text="Copy">Copy</x-basecoat::tooltip>` | `text`, `side`, `align`, `tag` | — |
| `<x-basecoat::trace />` | `label` | — |
