---
version: alpha
name: zlib
description: A bilingual, self-hosted library. Readers find an edition by its cover, save it, and choose where the file goes.
colors:
  primary: "#076c5e"
  indigo: "#5148bc"
  amber: "#944509"
  rose: "#a53056"
  light:
    canvas: "#faf9f6"
    panel: "#ffffff"
    text: "color-mix(in srgb, #076c5e 10%, #232a30)"
    banner: "#dff3eb"
    banner-indigo: "#eceaff"
    banner-amber: "#fbeacc"
    banner-rose: "#fae5ec"
    success: "#087455"
    warning: "#90470b"
    danger: "#b4232f"
  dark:
    canvas: "#141618"
    panel: "color-mix(in srgb, #076c5e 5%, #1d2023)"
    text: "color-mix(in srgb, #076c5e 10%, #f6f7fa)"
    primary: "#71e1c7"
    indigo: "#bbb5ff"
    amber: "#f8c875"
    rose: "#ffabc2"
    banner: "#163c36"
    banner-indigo: "#2a2851"
    banner-amber: "#49321e"
    banner-rose: "#492331"
    success: "#51dbae"
    warning: "#fbbf24"
    danger: "#ff9b9b"
typography:
  display: { fontFamily: system-ui, fontSize: 2.125rem, fontWeight: 650, lineHeight: 1.22, letterSpacing: -0.04em }
  heading: { fontFamily: system-ui, fontSize: 1.875rem, fontWeight: 650, lineHeight: 1.2, letterSpacing: -0.035em }
  shelf: { fontFamily: system-ui, fontSize: 1.375rem, fontWeight: 650, lineHeight: 1.3, letterSpacing: -0.025em }
  section: { fontFamily: system-ui, fontSize: 18px, fontWeight: 650, lineHeight: 1.3, letterSpacing: -0.025em }
  body: { fontFamily: system-ui, fontSize: 15px, fontWeight: 400, lineHeight: 1.5 }
  title: { fontFamily: system-ui, fontSize: 1rem, fontWeight: 650, lineHeight: 1.4 }
  author: { fontFamily: system-ui, fontSize: 14px, fontWeight: 400, lineHeight: 1.5 }
  metadata: { fontFamily: system-ui, fontSize: 13px, fontWeight: 400, lineHeight: 1.5 }
rounded:
  spine: 4px
  fore-edge: 8px
  navigation: 9px
  control: 10px
  picker: 12px
  panel: 14px
  banner: 16px
spacing:
  inline: 10px
  gutter: 16px
  section: 24px
  shelf: 32px
  rail: 222px
  rail-compact: 76px
motion:
  control: { duration: 150ms, timingFunction: ease }
  cover-lift: { duration: 180ms, timingFunction: ease }
  cover-shimmer: { duration: 1650ms, delay: 180ms, timingFunction: ease-in-out }
  cover-reveal: { duration: 190ms, timingFunction: ease-out }
  dialog-enter: { duration: 175ms, timingFunction: "cubic-bezier(0.2, 0.7, 0.25, 1)" }
  drawer-enter: { duration: 210ms, timingFunction: "cubic-bezier(0.2, 0.7, 0.25, 1)" }
  progress: { duration: 180ms, timingFunction: ease-out }
  count: { duration: 380ms, timingFunction: ease-out }
components:
  page: { backgroundColor: "{colors.light.canvas}", textColor: "{colors.light.text}", typography: "{typography.body}" }
  page-dark: { backgroundColor: "{colors.dark.canvas}", textColor: "{colors.dark.text}" }
  page-heading: { typography: "{typography.heading}" }
  navigation: { width: "{spacing.rail}", rounded: "{rounded.navigation}" }
  navigation-compact: { width: "{spacing.rail-compact}" }
  panel: { backgroundColor: "{colors.light.panel}", textColor: "{colors.light.text}", rounded: "{rounded.panel}" }
  panel-dark: { backgroundColor: "{colors.dark.panel}", textColor: "{colors.dark.text}" }
  panel-heading: { typography: "{typography.section}" }
  button-primary: { backgroundColor: "{colors.primary}", textColor: "{colors.light.panel}", rounded: "{rounded.control}" }
  input: { height: 40px, rounded: "{rounded.control}" }
  picker: { rounded: "{rounded.picker}", padding: 4px }
  discovery: { backgroundColor: "{colors.light.banner}", rounded: "{rounded.banner}", typography: "{typography.display}" }
  greeting-accent: { textColor: "{colors.primary}", backgroundColor: "{colors.light.banner}" }
  greeting-accent-dark: { textColor: "{colors.dark.primary}", backgroundColor: "{colors.dark.banner}" }
  greeting-indigo: { textColor: "{colors.indigo}", backgroundColor: "{colors.light.banner-indigo}" }
  greeting-indigo-dark: { textColor: "{colors.dark.indigo}", backgroundColor: "{colors.dark.banner-indigo}" }
  greeting-amber: { textColor: "{colors.amber}", backgroundColor: "{colors.light.banner-amber}" }
  greeting-amber-dark: { textColor: "{colors.dark.amber}", backgroundColor: "{colors.dark.banner-amber}" }
  greeting-rose: { textColor: "{colors.rose}", backgroundColor: "{colors.light.banner-rose}" }
  greeting-rose-dark: { textColor: "{colors.dark.rose}", backgroundColor: "{colors.dark.banner-rose}" }
  shelf-heading: { typography: "{typography.shelf}" }
  book-title: { typography: "{typography.title}" }
  book-author: { typography: "{typography.author}" }
  book-metadata: { typography: "{typography.metadata}" }
  probe-available: { textColor: "{colors.light.success}" }
  probe-available-dark: { textColor: "{colors.dark.success}" }
  probe-unavailable: { textColor: "{colors.light.warning}" }
  probe-unavailable-dark: { textColor: "{colors.dark.warning}" }
  alert: { textColor: "{colors.light.danger}" }
  alert-dark: { textColor: "{colors.dark.danger}" }
---

# zlib Web UI

## Overview

A reader should be able to find a book, recognize the right edition and tell where a download will go. Give search the clearest position on Discover. Let the covers carry the color and the captions carry the facts. Once a reader opens a book, give the destination and quota cost priority over the illustration or synopsis.

| Reader's task | What leads | What stays secondary |
| --- | --- | --- |
| [Find a book](web/screenshots/discover-en-light.jpg) | One search field, then the first shelf | Greeting, reading scene and recent queries |
| Compare editions | Cover, title, author, format and size | Favorite and history controls |
| [Get a copy](docs/web-book-mobile.jpg) | Device and server destinations, cost or saved path | Kindle and WeRead delivery |
| [Review the library](docs/web-dashboard.jpg) | Counts, their scope and the books behind them | Format bars and animation |
| Configure or troubleshoot | The setting or check, its state and the next action | Explanatory text and artwork |

This guide covers the Web UI embedded in the Go service. Use the [stylesheet](web/src/style.css) and [shared controls](web/src/components/ui) when implementing a screen. Update the tokens above with any change to those defaults. The [user guide](docs/web.md) explains the effects of each action.

### References

The structure follows the [Google DESIGN.md specification](https://github.com/google-labs-code/design.md/blob/main/docs/spec.md). The task table and review checks adapt [Vercel's approach to hierarchy and evidence](https://vercel.com/design.md) to a library. For visual references, see the warm search surface in [Perplexity](https://styles.refero.design/style/81afaa5c-73ac-4ef4-9a99-296da325ea6c), dark separators in [Linear](https://styles.refero.design/style/90ce5883-bb24-4466-93f7-801cd617b0d1) and the quiet frame around colorful work in [Figma](https://styles.refero.design/style/5fd3b3b4-02ab-456a-87aa-e4395636b671).

## Colors

Choose the palette and display mode independently. Teal is the default. System mode follows the device. Compare [English light](web/screenshots/discover-en-light.jpg), [English dark](web/screenshots/discover-en-dark.jpg), [Chinese light](web/screenshots/discover-zh-light.jpg) and [Chinese dark](web/screenshots/discover-zh-dark.jpg) at the same width.

| Role | Runtime variable | How to use it |
| --- | --- | --- |
| Page and panel | `--bg`, `--panel` | Warm paper and white in light mode. Charcoal and a gently tinted surface in dark mode. |
| Reading order | `--text-strong`, `--text`, `--muted` | Titles first, then body copy, then authors and supporting information. |
| Primary action | `--accent-solid`, `--accent-hover` | Use the palette's brand color with white text in both modes. Darken on hover. |
| Selection and focus | `--accent`, `--tint` | Use the brand in light mode and the highlight in dark mode. Pair selected text with a tinted background. |
| Discovery | `--banner` | Pair the reader's name with its own palette's banner. Keep the search field on a panel surface. |
| Boundaries | `--line`, `--line-strong` | Mix 12% text into the panel for separators and 24% for control edges. |
| Outcomes | `--success`, `--warning`, `--danger` | Pair an icon or explicit label with each outcome. Reserve danger for failures and destructive actions. |

In the tokens, `colors.primary` is teal. Indigo, amber and rose replace it when selected. The matching `colors.dark` entries are highlights. The panel and text mixes show teal as an example. At runtime substitute the chosen `--brand` in both mixes. Keep status colors independent of the palette. Use the same variables in dialogs, menus and the main page. Check normal text against its rendered background at a minimum contrast of 4.5:1, including selected labels and secondary text.

## Typography

Use the system sans stack with Segoe UI, PingFang SC, Hiragino Sans GB and Microsoft YaHei fallbacks. The root size is 15px. Keep Chinese headings at normal tracking. Use tabular figures for quota, page numbers, dashboard totals and mirror progress so changing digits stay aligned.

| Role | Wide layout | At 680px and below |
| --- | --- | --- |
| Discover greeting | 2.125rem, then 1.8rem at 1050px | 23px, line height 1.4, up to 70% width |
| Page heading | 1.875rem | 1.5rem |
| Shelf heading | 1.375rem | 1.25rem |
| Book caption | 1rem title, 14px author, 13px metadata | Keep the same sizes and allow two title lines |

Give each page one descriptive `h1`. Use section headings for shelves and form groups. Wrap unbroken titles within their column. Truncate secondary lines only where the reader can open the full record. Let long domains and saved paths wrap.

## Layout

Center content within 1580px. Use `clamp(16px, 2.8vw, 40px)` side padding above 860px and 16px otherwise. Reserve the scrollbar gutter across routes. Switching between short and long pages must leave the rail, toolbar and settings index in place.

| Viewport | Full collection grid | Discover preview |
| --- | --- | --- |
| Above 1280px | 6 columns | 6 visible covers |
| 1081–1280px | 5 columns | 5 visible covers |
| 681–1080px | 4 columns | 4 visible covers |
| 481–680px | 3 columns | Horizontal scroll, each cover `clamp(135px, 38vw, 186px)` |
| Up to 480px | 2 columns | Same scrolling shelf with a 16px gap |

Use 24px between grid rows and `clamp(14px, 1.8vw, 24px)` between columns above 680px. On smaller screens use 18px between rows and 12px between columns, increasing the column gap to 14px at 480px and below. Separate collections by 32px above 680px and 22px otherwise. Keep horizontal scrolling within the preview shelf so the page stays still.

- **Desktop.** The rail occupies 222px or 76px when collapsed. Keep Settings and Diagnostics together below the library. Let browsing links scroll on short screens. Settings uses a sticky 200px index, a 28px gap and a form up to 680px wide.
- **At 860px and below.** Open the rail in a drawer up to `min(310px, 90vw)`. Replace the settings index with a section selector. Allow 44px touch targets for toolbar, book and navigation actions.
- **At 680px and below.** Stack dashboard summaries. Place both download destinations below the cover and title. Move the discovery scene beside the greeting so the search field gets the full row. Use eight quick format columns from 550px to 680px and four below 550px. Allow extra rows for selected formats beyond the defaults.

## Elevation & Depth

Use a separator for neighboring rows and a single bordered panel for a group of settings. Keep book captions on the page background. A jacket casts two shadows, `0 3px 8px -3px rgb(17 26 32 / 24%)` and `0 1px 2px rgb(17 26 32 / 14%)`. Reserve the scrim and `--shadow-dialog` for overlays. A focus ring stays visible even when the shadow disappears.

## Shapes

Keep a grid jacket at 2:3 with 4px corners along the spine and 8px at the outer edge. List rows use a 52px jacket with 5px spine corners. Match the placeholder to the final silhouette. Use 9px corners on rail links, 10px on fields and primary buttons, 12px on picker menus, 14px on panels and 16px on the discovery banner. Give standard panels 18px vertical and 20px horizontal padding.

Use the supplied [zlib mark](web/src/mark.svg) at its square aspect ratio. Its white diagonal stays legible across palettes. Use Lucide icons for controls and keep their size and stroke consistent within a row.

## Motion & Micro-interaction

| Trigger | Visible response | What must remain stable |
| --- | --- | --- |
| A shelf starts loading | Reserve jacket and caption space. Delay the moving highlight by 180ms. | The first row of the next shelf |
| Metadata arrives before a cover | Show the caption immediately. Fade in the image over 190ms when ready. | The 2:3 frame and action targets |
| A cover fails | Draw a local jacket with the title, author when known and a motif. | The book stays selectable |
| Hover or focus on a grid book | Lift the jacket 3px over 180ms. | Caption, adjacent books and focus outline |
| A dialog or drawer opens | Bring the surface in over 175ms or 210ms respectively. | The underlying page and return focus target |
| A count or check changes | Ease the dashboard count over 380ms. Advance mirror progress over 180ms per update. | Exact values, row order during checks and the space below the progress bar |

Honor reduced motion. Skip shimmer, smooth scrolling, cover travel and animated counting. Expose the final count to assistive technology once. A pending operation always has a text label. Never delay a completed result to finish an animation.

## Voice & Content Strategy

Write for a reader who may be using a phone while the server runs on another machine. Name the destination, object and consequence wherever a choice could cost quota or delete data. Keep both languages equally specific. Translate complete messages and preserve identifiers, file extensions and URLs verbatim.

| Situation | Preferred wording | Reason |
| --- | --- | --- |
| Initial setup | **Create admin password** | Distinguishes server access from the later Z-Library sign-in. |
| Choose a file destination | **Download to device** or **Download to server** | The word “local” can refer to either machine. |
| Browser accepts a transfer | **Download started** | The browser may still ask where to save it. Use **Saved to this device** only after a confirmed write. |
| Some pages remain | **Load more favorites** | Readers can see how to complete the collection before comparing totals. |
| Checks stop early | **Mirror checks were interrupted. Run the check again.** | The unfinished check says nothing about the remaining mirrors. |

In **Settings → About**, place a single **Star on GitHub** link beside the mark and version. Skip the pitch. The link opens the repository in a new tab.

## Components

### Entry, navigation and search

Keep language and display mode available on the [sign-in screen](web/src/main.tsx). After sign-in give each destination one navigation entry. Keep the [toolbar theme shortcut](web/src/components/ThemeButton.tsx) and [Commands](web/src/components/CommandPalette.tsx) available without duplicating the navigation in page headers. The toolbar saves the new mode immediately and preserves unrelated drafts. Use **Appearance** to change palette, language or return to System mode.

[Discover](web/src/pages/Discover.tsx) opens with search. Give each overflowing shelf its own scroll position, directional controls on wide screens and a **See all** link. Show errors and retries in the affected shelf. Keep other shelves usable.

On [Search](web/src/pages/SearchPage.tsx), a quick format or sort change submits the visible query. While Filters is open, collect edits until **Apply filters** or **Search**. Browser Back restores the applied query and filters. Keep shortcuts out of text entry and respect input method composition.

### Books and delivery

Make the [cover and caption](web/src/components/BookCard.tsx) a single target. Keep favorite and delete actions separate and reachable without hover. In [details](web/src/components/BookDetailModal.tsx), place the heart beside Close. Reuse the [cover fallback](web/src/components/BookCover.tsx) in history, favorites and dashboard previews.

[Book actions](web/src/components/BookActions.tsx) put the device download first and the outlined server action beside it. Suggest the CLI filename for a new device download. Keep reader actions below. Show the quota cost before transfer. After a server download, replace the server action and cost warning with the saved path. Reuse the file for downloads and sends while that path is shown. After reload, direct readers to **Downloads → Saved copies** to avoid a second quota charge.

[Reader setup](web/src/components/DeliveryButtons.tsx) opens settings and preserves a way back to the book. Explain unsupported formats before transfer. Block duplicate submissions, including after reopening details. A failed transfer may already have consumed quota, so leave retries to the reader.

### Library and dashboard

Keep the scope of each action visible. A heart updates this server's Web and OPDS favorites. Removing a download history entry leaves the file intact. Deleting a saved file leaves history intact. The `/files` command opens the same saved copies view.

The [dashboard](web/src/pages/Dashboard.tsx) counts distinct book IDs across loaded pages. Show exact counts beside format bars. Label incomplete results and offer the relevant load or retry action. Compare favorites with download history only after both collections finish. A missing history entry cannot establish whether a file exists on disk.

### Settings, dialogs and diagnostics

In [Settings](web/src/pages/Preferences.tsx), use a select for one choice and checkboxes for independent choices. Align the checkbox summary with adjacent fields. Give selects, text fields and multi-select summaries a 44px minimum height. Use 18px checkboxes in rows at least 40px high. Allow a custom value where supported. Indicate which Kindle values come from the server environment and keep secrets out of the page.

Preserve native select behavior in forced colors and in browsers without enhanced pickers. In enhanced menus, mark the current option, wrap long values and cap scrolling at `min(21rem, 44dvh)`. Keep **Save** and **Discard changes** near their own form and protect pending edits when switching sections.

Give each form one primary action and give icon buttons accessible names. Use a 2px accent focus ring with a 2px default offset. Start [destructive confirmations](web/src/components/ConfirmDialog.tsx) on **Cancel**. Escape dismisses the active dialog and restores focus to the initiating control.

[Diagnostics](web/src/pages/Doctor.tsx) shows completed checks and verified mirrors separately. Update each row in place. Once all checks finish, place verified mirrors first and retain candidate order within both groups. Only verified origins get **Use mirror**. An HTTP 200 alone is insufficient. Show proxy guidance only after a completed check finds no usable candidate.

### Illustration

Use the original [window and lamp scenes](web/src/components/Artwork.tsx) on sign-in and Discover. Keep the silhouettes simple and let the active palette tint the scene. Use the [smaller drawings](web/src/components/Illustration.tsx) for setup, empty shelves and diagnostics. Keep the explanation and next action in text outside the SVG. Hide decorative art from assistive technology.

## Do's and Don'ts

| Check | Do | Don't |
| --- | --- | --- |
| [Navigation](web/tests/navigation.spec.ts) | Switch Download → Metadata and back on a short desktop. Check the rail, index and scrollbar. | Let navigation jump when a scrollbar appears. |
| [Settings](web/tests/routes.spec.ts) | Open each picker at 320px, reach the last choice and press Escape. Check both languages and long values. | Clip the final option or lose an unsaved edit. |
| [Appearance](web/tests/web.spec.ts) | Check all four palettes in light and dark, then change the device theme in System mode. | Assume a light-mode accent will work on a dark panel. |
| [Books](web/tests/product.spec.ts) | Test delayed covers, failed images, empty shelves, partial data and keyboard focus. | Show a blank jacket or treat a failed request as an empty library. |
| [Search](web/tests/search-intent.spec.ts) | Edit the query, change a format and use Back. Test a format outside the defaults. | Submit stale text or hide a selected format. |
| [Transfer](web/tests/transfer.spec.ts) | Check the suggested filename and reuse of a saved copy. Try canceling and reopening details. | Start a second transfer or report an unconfirmed save. |
| [Diagnostics](web/tests/diagnostics.spec.ts) | Return results out of order, interrupt one run and retry. | Sort a running list or count a pending check as a failure. |

For a design change, compare the affected screen with its linked example and inspect keyboard, touch, forced colors and reduced motion. Use the [Web Interface Guidelines](https://github.com/vercel-labs/web-interface-guidelines) for interaction review. Validate this document with `npx @google/design.md lint DESIGN.md`. Follow the [browser test instructions](docs/web.md#build-and-test) for UI changes.
