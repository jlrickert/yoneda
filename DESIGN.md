# DESIGN.md

How yoneda's web interface is built: the structure every page shares, the parts a page is made from, and the rules for the stylesheet and the templates. It is binding for every change under `internal/ui`, and for the markup an extension's page returns.

This file holds conventions only. It says nothing about what a particular page shows. Why the interface is built this way is a design decision, and those are kept outside the repository (see [AGENTS.md](AGENTS.md)).

The live reference is the component gallery at `/admin/components`, which a server shows when `YONEDA_DEV_GALLERY=1` (`mise run stack` sets it). It shows every component in each of its states. When this file and the gallery disagree, fix whichever is wrong in the same change.

## Principles

1. **The server renders the page.** Every page is whole HTML from `html/template`, and works with scripts off. A script may make a page faster or more convenient. It never makes it possible.
2. **The address is the truth.** Which page, which tab, and anything a person chose on the page is in the address. Loading an address again shows the same page.
3. **Nothing is inline.** The Content-Security-Policy is `default-src 'self'`. There is no script body, no `<style>`, no `style` attribute and no event attribute, in a template or in markup an extension returns. Nothing is loaded from another site.
4. **The left rail belongs to the workflow, the right rail to the page.** A person learns once where to look.
5. **A page shows only what is true.** A page that is not built says so. It never shows made-up rows, a table or a form.
6. **A page uses only the components here.** A new need is a new component, added by the steps at the end of this file, not a one-off rule.

## Workflows

The interface has five workflows. Every page belongs to exactly one.

| Workflow       | For                                                              | Reached from                          | Pages are            |
| -------------- | ---------------------------------------------------------------- | ------------------------------------- | -------------------- |
| Workspace      | Working with one workspace's memory.                             | `/`, the switcher, the bottom bar     | Tabs                 |
| Library        | Everything a person has across namespaces, and an organization. | The switcher's menu, the bottom bar   | Tabs, and rail rows  |
| Explore        | What is public.                                                  | The switcher's menu, the bottom bar   | Tabs                 |
| Account        | The person themselves.                                           | The menu at the header's end          | Rail rows            |
| Administration | The server.                                                      | The menu at the header's end          | Rail rows            |

A workspace belongs to one person. It sets that person's defaults, flights and KEGs across the namespaces they belong to. The switcher in the header names the current workspace.

## The shell

Every page is drawn inside the same shell.

```
┌ header ──────────────────────────────────────────────────┐
│ mark  [workspace ▾]  tab  tab  tab                 [Menu] │
├────────────┬───────────────────────────┬─────────────────┤
│ left rail  │ location                  │ right rail      │
│ (workflow) │ heading, then units       │ (page, optional)│
└────────────┴───────────────────────────┴─────────────────┘
```

| Part       | Holds                                                                                                             |
| ---------- | ----------------------------------------------------------------------------------------------------------------- |
| Header     | The mark, the workspace switcher, the current workflow's tabs, and the menu (appearance, theme, Account, Administration). |
| Left rail  | The current workflow's own navigation, in titled sections. It is the same on every page of the workflow.          |
| Location   | Where the page is: the workflow, then the page.                                                                   |
| Main       | The page's heading (`page-head`), then a stack of units.                                                          |
| Right rail | What the page has to say beside itself: the thing selected, its facts. Absent when the page has nothing there.    |
| Bottom bar | Workspace, Library and Explore, on a narrow screen only.                                                          |

### Where a new thing goes

- A page that is one of a few peers in a workflow is a **tab**. A workflow has at most about six.
- A page that is one of a longer or grouped list is a **row of the left rail**, under a section heading.
- A control that changes what the page lists (a filter, a sort) goes in the page, above the list. It never goes in the header.
- The one main action of a page goes in the `page-head`, beside the heading.
- Detail about one selected thing goes in the right rail, so the list stays in place.
- Something about the person or the server, not the workspace, goes under Account or Administration.
- Every page is added to the one list in `internal/ui/pages.go`. The routes, the tabs, the rails and the tests are all made from that list, so a page cannot be served and missing from the navigation, or the other way round.

### Planned pages

A page that has its place and is not built is a planned page: its heading, the line "Planned. This page is not built yet.", and one unit that says what the page will hold. Its rail row or tab is marked `planned`.

## Building blocks

Each component is one class. The gallery shows them all.

| Component         | What it is                                                              | Parts                          | Variants                     | Properties                                                          |
| ----------------- | ----------------------------------------------------------------------- | ------------------------------ | ---------------------------- | ------------------------------------------------------------------- |
| `unit`            | One card of a page. A page's content is a stack of units.               | `unit-label`, `unit-body`      | `warn`                       | `--unit-edge`                                                       |
| `page-head`       | The page's heading and its one action.                                  | `h1`, a `button`               |                              |                                                                     |
| `location`        | Where the page is.                                                      | An ordered list                |                              |                                                                     |
| `tabs`            | A workflow's pages, in the header.                                      | A list of links                |                              |                                                                     |
| `rail`            | A column beside the page. It is a drawer on a narrow screen.            | `rail-section`, `rail-foot`, `rail-close` | `detail` (the right one) | `--rail-surface`                                              |
| `menu`            | A short list that opens over the page from a button, as a popover.      | A `nav`, an `hr`, a `hint`     | `end`                        | `--menu-edge`                                                       |
| `switcher`        | The button that names the workspace and opens its menu.                 |                                |                              |                                                                     |
| `bottom-bar`      | The workflows, along the bottom of a narrow screen.                     | Links                          |                              |                                                                     |
| `facts`           | Names and their values, as a `dl`.                                      | `dt`, `dd`                     |                              |                                                                     |
| `table`           | Rows with columns.                                                      | `caption`, `th`, `td`          | `collapse`, `nowrap`         |                                                                     |
| `scroll`          | A region that scrolls inside itself, so the page never scrolls sideways. |                               |                              |                                                                     |
| `state`           | A short word for how something is.                                      |                                | `ok`, `warn`, `err`          | `--state-color`, `--state-line`                                     |
| `flash`           | A note about what just happened.                                        |                                | `ok`, `warn`, `err`          | `--flash-edge`                                                      |
| `count`           | A small label beside a heading: a number or a few words.                |                                |                              |                                                                     |
| `planned`         | Marks a page or a row that is not built.                                |                                |                              |                                                                     |
| `empty`           | Says a list has nothing in it.                                          |                                |                              |                                                                     |
| `hint`            | A short explanation under content or a field.                           |                                |                              |                                                                     |
| `button`          | An action. A link may be styled as one.                                 |                                | `quiet`, `danger`            | `--button-fill`, `--button-ink`, `--button-line`, `--button-weight` |
| `link`            | A button styled as a link, for a small action in a line of text.        |                                | `danger`                     |                                                                     |
| `field`           | A label, its control and its hint.                                      | `label`, a control, a `hint`   | `check`                      |                                                                     |
| `stack`           | A form of one column.                                                   | Fields and rows                |                              |                                                                     |
| `row`             | Fields or buttons side by side, wrapping.                               |                                |                              |                                                                     |
| `skip`            | The link to the content, the keyboard's first stop.                     |                                |                              |                                                                     |
| `visually-hidden` | Words only a screen reader needs.                                       |                                |                              |                                                                     |

The shell's own classes (`shell`, `header`, `header-tabs`, `header-toggle`, `brand`) belong to the layout. A page does not use them.

Rules of use:

- A page has one primary `button`. Other actions are `quiet`. An action that destroys something is `danger`.
- A `table` that fits a narrow screen as labelled lines is marked `collapse`, and each `td` carries `data-label` with its column's heading. A table that needs its columns is marked `nowrap` and sits in a `scroll` region with `role="region"`, an `aria-label` and `tabindex="0"`.
- A `state` says the state in a word. Color never carries the meaning alone.
- A `flash` that reports a failure has `role="alert"`. One that reports success has `role="status"`.

## CSS conventions

There is one hand-written stylesheet, `internal/ui/static/app.css`, and no build step.

### Layers

The cascade order is declared once, at the top:

```css
@layer tokens, base, layout, components, overrides;
```

| Layer        | Holds                                                               |
| ------------ | ------------------------------------------------------------------- |
| `tokens`     | Custom properties only: sizes in `:root`, colors once per theme.    |
| `base`       | Element defaults: `body`, headings, links, form controls, focus, `[hidden]`. |
| `layout`     | The shell.                                                          |
| `components` | The components, in alphabetical order.                              |
| `overrides`  | Rules that must win over a component. Empty today; keep it nearly so. |

Every rule is in a layer. A rule's layer decides what it wins against, not its place in the file and not its specificity. Never use `!important` to win.

### Names

- **A component is one class**: a short noun, lowercase, words joined by hyphens (`unit`, `page-head`).
- **A part** is `<component>-<part>` (`unit-label`) when a template or a test needs to name it, and otherwise a plain element inside the component (`.facts dt`). Parts are written nested inside the component's block.
- **A variant is a second class**, styled only together with its component: `.state.ok`, written `&.ok` inside `.state`. A variant class alone does nothing, so `ok` can mean one thing on a `state` and another on a `flash`.
- **State is an attribute, never a class.** Use what the platform or the server already sets: `aria-current`, `aria-expanded`, `aria-pressed`, `[open]`, `:disabled`, `:popover-open`, `[hidden]`. Use a `data-*` attribute only when none of those says it. There is no `is-open` and no `active`: a class has to be kept true by a script, and tells a screen reader nothing.
- No BEM double underscores or double hyphens. Layers and nesting already do what they were for.
- No utility classes, except `visually-hidden`.

### A component's properties

What can vary about a component is a custom property of that component.

- It is named `--<component>-<what>`: `--state-color`, `--unit-edge`.
- It is given its default **first thing on the component's root**, so a component nested in another of the same kind starts from the default, not from its parent's value.
- The component's rules read the property. A variant or a state **sets the property and nothing else**:

  ```css
  .state {
    --state-color: transparent;
    --state-line: var(--ink-dim);

    border: 1px solid var(--state-line);
    background: var(--state-color);

    &.ok {
      --state-line: var(--ok);
    }
  }
  ```

- Properties are set only from the stylesheet. The `style` attribute is refused by the Content-Security-Policy, so a value never comes from a template. When a value is known only at run time, the stylesheet has a small fixed set of them and a `data-*` attribute picks one.
- A component's properties are part of its contract. They are listed in the table above.

### Tokens

- A color is always a token, and a token's two values are written once, as `light-dark(light, dark)`. No color appears outside the token blocks.
- A size, a space or a time is a token (`--s1` to `--s6`, `--t-small` to `--t-display`, `--radius`, `--quick`), or is computed from tokens.
- Every theme sets every color token. Text has a contrast of at least 4.5:1 on each surface it is written on, in every theme, light and dark.
- The appearance (light, dark, or the system's) is `data-scheme` on `<html>`, and the theme is `data-theme`. Both are kept by the browser until accounts exist.

### Responsive rules

- A component adapts to **the room it is given**, with a container query, not to the window. `unit-body` is a container, so a table inside a narrow unit stacks even on a wide screen.
- Media queries are for the shell only: the one breakpoint at `48rem`, and `pointer: coarse` for touch.
- Use logical properties (`inline-size`, `padding-block`, `margin-inline-start`), not left and right.
- No `*` reset. Set what an element needs.

Everything the stylesheet uses is widely available in current browsers. A newer feature needs a fallback and a reason.

## Narrow screens

Under `48rem` the shell is one column.

- The header keeps the mark, the switcher and the menu on one row. The workflow's tabs take a row of their own, which scrolls sideways inside itself.
- The two rails become **drawers**, opened by Sections and Details in the header. An open drawer is a dialog: the page behind is inert, and Escape, a press outside it, Close, or choosing a page closes it. The focus returns to the control that opened it.
- With scripts off the rails follow the page instead, and Sections and Details are links to them.
- The bottom bar holds the three everyday workflows. It is fixed, and padded by the device's safe area.
- A control is at least 24px high, and 44px where the pointer is a finger.
- **No page scrolls sideways at 320px.** A wide table collapses or scrolls inside a `scroll` region.

## Templates

- `templates/layout.html` defines the shell (`layout`), the parts of it that change with the page (`tabs`, `rail`, `detail`, `bar`), and `partial`. A page's template defines only `content`.
- A browser is sent the whole page. htmx, once the shell is loaded, is sent `partial`: the title, the page for `#main`, and the tabs, rails and bottom bar, which it swaps in by their ids. Both are rendered from the same data, so they cannot differ. Such a response carries `Vary: HX-Request`.
- The right rail is **exactly empty** when the page has nothing for it, with not even a space. The stylesheet gives the room to the page by that.
- All text from outside the program goes through `html/template`'s escaping. An extension's page body is the one exception: it is trusted markup the extension builds, from these components.
- A page that needs no sign-in shows a state and never the cause of a failure. The cause goes to the log.

## Accessibility

- Every page has one `h1`, the landmarks the shell gives it, and a skip link.
- Every `nav` and `aside` has an `aria-label`. The current page's link has `aria-current="page"`.
- Everything works from the keyboard, and focus is always visible. After htmx changes the page, focus moves to `main`.
- Pages are checked against WCAG 2.2 A and AA by the browser tests, in every theme, light and dark. A finding is fixed in the page, never excluded.

## Adding a component

1. Check that no component here already does the job, perhaps with a new variant.
2. Add its rules to the `components` layer, in alphabetical order, following the conventions above.
3. Show it in `templates/gallery.html`, in each variant and state.
4. Add it to the table in this file.
5. Look at it in the gallery as you go: with `mise run stack` or `mise run ui`, a change to a template or the stylesheet shows when the page is loaded again.
6. Run `mise run check` and `mise run test:e2e`. The tests fail when a template uses a class the stylesheet lacks, when the stylesheet has a class the gallery does not show, when a color is not a token, when a property is read that its component does not declare, when anything is inline, or when a theme's contrast is too low.
