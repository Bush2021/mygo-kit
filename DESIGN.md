# Design

How the apps built on this kit look and behave. The kit holds what code can
hold; this file holds the rest. A page follows both.

Behavior follows the system where it has a convention: windows, menus,
keys, dialogs, choosing several items. What belongs to an app's own domain
follows the best app of its kind, which the app's AGENTS.md names.
Windows, materials, colors and the look of controls follow each system;
an app's layout, icons and behavior are the same everywhere. Windows 11 came
first, so its conventions decide where a rule needs one and the system has
none.

## Window

- A main window has no title bar: `kit.Window` hides it, keeps the
  system's window buttons over the page and puts the system's material
  behind the window: Mica on Windows; on macOS the sidebar floats as a
  pane of Liquid Glass with the window buttons on it.
- `kit.Shell` lays it out: the sidebar and the page side by side, nothing
  between them, below the band of the window buttons. On Windows both are
  on Mica, and the app's name and the page's title share a line. On macOS
  the sidebar floats as a pane of Liquid Glass over the window's color, the
  window buttons on it, and the page's first row sits beside them. The
  band, the sidebar and the page's first row move the window.
- `kit.Apply` comes first in the view. Colors come from the theme it sets,
  never from a hex value in a page.
- A main window keeps its size and place (`StateKey`), and the app runs one
  instance; a second one shows the first one's window, and so does a
  click on the Dock icon (macOS), unless it was started at login or by the
  app restarting into the tray (`desk.WantsWindow`, `desk.Hidden`).
  `desk.Main` opens it or brings it forward, restored if it was minimized.
- Closing the main window of an app with a tray icon leaves the app in the
  tray; Quit is in the tray's menu. An app without one quits. The first
  run says so once, with start at login and the app's shortcut, if any.
- An app that restarts itself, as to update, comes back as it was: in the
  tray if the window was closed, else on the page it showed.

## Sidebar

- `kit.SidebarHeader` names the app, with one muted line below when there
  is something worth it, as a version. On macOS the menu bar names it, and
  the header is empty.
- Items are `kit.NavItem`: icon and label. On Windows the chosen one is
  tinted with the accent and marked with a pill; on macOS, as in Finder,
  every icon is in the accent and the chosen item sits on a gray fill. A count goes at an item's end as a badge.
- What the app is doing (running, stopped, failed) goes at the sidebar's
  foot: a dot and a muted word.

## Pages

- Every page starts with `kit.Title` at `kit.Top` from the top and
  `kit.PageSide` from the side, in the same place on every page. A page
  opened from another uses `kit.PageTitle` with a `kit.Back`: the parent's
  title before its own leads back.
- A page that scrolls is `kit.Page`, or `kit.NarrowPage` when it holds
  only settings, whose labels and controls should not drift apart on a
  wide window. Content scrolls below the band of the window buttons, never
  under it. A page with a table or an editor lays out its own, with its
  header row padded `kit.TopPadding`.
- Settings are `kit.SettingRow`s in a `kit.Panel`: label left, control
  right, a sentence below the label only when the label alone would
  mislead. A `kit.Heading` names each panel after the first.
- A setting that matters only while a switch is on is hidden while it is
  off, and comes with `kit.Flow`. One that does not apply for now, for a
  reason elsewhere, dims but can still be changed, with a line saying why.
- A search of settings matches every word typed, in a row's label, its
  sentence or its panel's heading, ignoring spaces inside labels; a
  heading alone shows its whole panel.
- Settings are kept with `settings.Store`: only what differs from the
  defaults, written whole. A file another program holds at start is
  waited for, then left alone for that run, and Settings says so.
- Where the app keeps what grows (models, a cache, history) is shown in
  Settings with Open, and with Change where it can move: the move copies
  first and deletes the old folder only once the copy and the setting are
  saved, and says what it could not delete.
- Anything else raised is a `kit.Card`, or `kit.Surface` on a box of its
  own layout. No box in a box: inside a card, rows are separated by space
  or hairlines.
- Settings has the theme (System, Light, Dark, a `kit.Segmented` shown
  with `desk.ShowTheme`) and the language (System and each translation),
  first under a heading of their own. Both apply at once.
- Nothing jumps. A count, a status or a button that changes keeps its
  place and width (`kit.Figure` for numbers); what comes and goes moves
  the rest with `kit.Flow`. A table keeps its columns' order and widths.

## States

- Empty: a page or list with nothing to show has `kit.Empty` where the
  content would be: an icon, a title saying what is missing, a sentence on
  what brings it when that is not plain, and the action that does, if the
  page has one. Empty because a filter matched nothing, it says so.
- Loading: the page keeps its layout and shows what it has. What is still
  coming is a muted word or a `ui.Spinner` in its place, never one over
  the whole page. A value that stops updating dims rather than going
  blank or 0; one not known is "—".
- Filtered: a list a search or a filter narrows shows it, its search field
  tinted with the accent and its count saying how many are hidden. Empty
  that way, it quotes the search and offers Clear search.
- Failed: the error is said where the thing failed, in the theme's
  `Danger`, with what to do when there is something. A failure no page
  shows is a toast. Errors are selectable, so that they can be copied.
  They are in the app's language, never a library's English; the log
  keeps them in English.
- A result of several items gives both counts and why: "Deleted 3; 1
  couldn't be deleted (in use)". A failure among several names the item
  that failed.

## Lists and tables

- A list sorted by values that change keeps its rows in place while the
  pointer rests on it or one of its menus or dialogs is open; the values
  go on changing, the sort column's arrow shows the order is held, and it
  sorts again once the pointer leaves.
- Sorting compares values as they are shown, so that two rows reading
  the same never swap; ties go by name, A to Z whatever the direction;
  names sort in the language's order, numbers in them by value; what has
  no value goes last.
- Several items are chosen as in File Explorer. Rows a search or a fold
  hides leave the choice, so that an action reaches only what shows
  chosen. A right click on a row not chosen chooses it alone; a menu for
  several says how many ("Delete 3 messages") and leaves out what fits
  only one.
- A menu item shows its shortcut at its end.
- Columns keep their widths through searches, filters and folds: a text
  column as wide as 95% of its rows need, a number column wide enough
  for its usual largest and never narrower. Double-clicking a divider
  makes the column fit again.

## Color

- Two layers: the window's material, and surfaces on it, a step lighter
  with a faint dark ring and no shadow, as Settings' cards.
- Shadows are for what floats: menus, popups, dialogs, toasts.
- Toasts show three at a time, the others waiting; the pointer resting on
  one holds it (MyGo). A toast that can be undone carries Undo.
- Tooltips and toasts float in the theme's colors, as the system's flyouts:
  light in the light. A toast sits at the window's foot, its action a
  button; on macOS it is a pane of Liquid Glass, as the popovers.
- The accent is the desktop's, in the shades Windows 11's own controls
  use: the deeper one in the light, the lighter one, with black text on
  it, in the dark (`kit.Apply`).
- The accent marks what is chosen or on, and the one action that matters
  on a screen (`ui.PrimaryButton`). Not headings, not icons, not borders.
- Red, amber and green mean failed, in progress and fine. Nothing else uses
  them: a star or a flag the user sets is in the text's color.
- An item not yet read, as a message, is marked with a dot in the accent,
  as Mail and Outlook mark it.

## Shape

- A panel's corners are `kit.PanelRadius`; controls take the theme's
  radius. A box inside another rounds by the outer radius less the space
  between them, so that the two curves run side by side.

## Text

- Text is in Segoe UI Variable on Windows 11. The theme's size for text,
  12 for `kit.Muted` details, 18 for the app's
  name, `kit.TitleSize` for a page's title. Weight 600 for titles and
  headings only, and for an item not yet read, beside its dot.
- A number that changes in place is a `kit.Figure`, so it keeps its width.
- Sizes are `kit.Size` and rates `kit.Rate`: counted in 1024s, written as
  Windows writes them, in the next unit once they would read 1024. A rate
  above nothing never reads 0; an idle one in a table is a bare "0", so
  that busy rows stand out.
- Code, paths and identifiers are in a monospaced face.
- Links are `kit.Link`, which keeps the accent legible on the dark.

## Controls

- Use MyGo's controls. The kit draws only those it draws differently:
  `kit.Segmented` for two to four choices that all fit, `kit.IconButton`
  for an action an icon names clearly, with its label as the tooltip,
  `kit.SearchField` for a search, `kit.SuggestField` for one that offers
  what to search for, `kit.Button`, `kit.Checkbox` and
  `kit.CheckboxState`, which macOS draws without a border, `kit.Select`,
  a pop-up button with the system's menu on macOS, and `kit.Popover`, a
  pane of Liquid Glass on macOS. Dialogs and
  primary actions keep text.
- Icons are Lucide's shapes through `kit.Icon`.
- A switch applies at once. A choice asks first when it cannot be undone,
  or when its cost is not plain from its label: battery, network data, a
  third party seeing the user's data. One that can be undone gives a
  toast with Undo instead.
- A question names its target ("Delete Lesson 3?"); its sentence says
  what happens and, for a deletion, what stays; its button is the verb.
  Several targets: the first three, then "and N more".
- A global shortcut the user sets (`desk.Hotkey`) has Ctrl, Alt or Win
  (`desk.CheckHotkey`). One that another program holds says so where it
  is set, with Retry; it is tried again whenever the window shows.
  Recording suspends the current one, so that it can be pressed again.
  Turning it off keeps the keys for when it is turned on.

## Keyboard

- Everything a click does, the keyboard does: Tab reaches it, Enter or
  Space presses it. MyGo's controls do; a box made clickable by hand needs
  `Focusable` and the keys.
- Escape closes the topmost thing: a menu, a popup, a dialog, then empties
  a search, then clears the choice of rows, then leaves the page opened
  from another (`kit.PageTitle` with a `kit.Back`), which Alt+Left
  leaves too.
- A dialog's primary button takes Enter. Shortcuts follow the system's
  names (Ctrl+S here, Cmd+S on macOS) and are in the tooltip of what they
  press.

## Motion

- `kit.Flow`, `kit.RowMotion`, `kit.Tint` and `kit.PageEnter` are the
  only transitions, and their durations (`kit.TintDuration`,
  `kit.EnterDuration`, `kit.ResizeDuration`) the only ones. An app
  checks this in a test with `kittest.Motion`.
- A size moves on a curve, never a spring: a spring's long tail moves an
  edge one pixel at a time. A marker moving between items (the sidebar's
  pill, a segmented thumb) springs, to keep its speed when the choice
  changes on the way.
- Menus, popups, dialogs and toasts move as MyGo moves them.
- Motion says where something came from or that a state changed. A page
  comes in; the one before it goes at once.
- With Windows' animation effects off, every transition jumps to its end
  (MyGo's ReduceMotion); nothing is built to need one.
- A tester's clock stands still: advance it before taking a picture.

## Tray

- Left click toggles the main window (`desk.Main.Toggle`): it closes the
  window the user can see, and otherwise shows it, opening it if it is
  closed. Seen is shown, not minimized, on this virtual desktop, and not
  covered over its center by another program's window hiding a third of
  it; the active window tells nothing, as the click makes the taskbar
  active. Right click opens the menu. Nothing waits for a double click.
  `desk.Tray` does this and takes the icon away when the app quits. An
  app with no main window opens the menu on either click.
- The icon has an ID (`TrayOptions.ID`), so that Windows keeps it where
  the user put it.
- An app with no main window in that mode (a background task that asks
  something) shows a flyout on a left click instead (`mygo.NewFlyout`),
  with a button that opens the app's window.
- The menu leads with what the app does (start, stop, the current mode),
  then the choices, then **Update to x.y.z…** while one is ready, then
  **Open** and **Quit**. Items have no subtitles: the status is in the
  tooltip and the icon.

## Updates

- `update.Start` checks a minute after the app starts and daily, and
  downloads a new version as soon as it finds one; on a metered network
  it waits for the user. The new version runs after the restart the user
  chooses, or at the next launch. No window opens about it.
- Each version is told once with `desk.Tell`: a toast when the window is
  in front, a notification otherwise. About's version row
  (`update.Control`) and the tray's menu (`Updater.TrayItem`) then offer
  the restart.
- A new version that ends before it shows a window or has run a minute is
  undone at the next start, which tells of it the same way. An app that
  opens its data before `App.Run` calls `mygo.Updater.JudgeStart` first,
  after the single-instance lock.

## Diagnostics

- About has Copy diagnostic information (`diag.Report`) and Open log
  folder, which a bug report asks for.
- Logs keep what went wrong, never what the user wrote, read or is: no
  text, mail, addresses, names, passwords, command lines or URLs. The
  log is written through `diag.Scrub`, which hides the profile folder
  and email addresses.
  An error repeating is logged once, then counted.
- An uninstaller asks whether to remove the user's data, unticked, and
  lists what it could not remove.
- A tray icon is a template: black shapes the system tints for the taskbar.

## Words

- Say what happens; no "please", "successfully" or "are you sure".
- One verb for one action across the app, and one word for one thing, as
  Settings names it.
- Chinese is written, not spoken: no 你 or 您; 单击, 可, 仅, 暂无 rather
  than 点击, 可以, 只, 还没有; no 搞定, 其实 or adjectives a number could
  replace.
- An ellipsis is one character: …

## Other platforms

What the system owns changes with it: the window's material
(`c.Vibrancy()`), where the window buttons are (`c.TitleBar()`), colors,
the look of controls, shortcuts and their names, the tray (a menu bar item
on macOS) and the app menu on macOS. Code for one platform goes in files
named for it.
