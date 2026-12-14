# Appearance

Settings → Appearance controls how the dashboard looks and which language it
speaks. Settings are stored on the server, so every browser you sign in
with looks the same.

## Language

Waylight speaks English and German. By default it follows the language of
your browser; you can fix one under *Language*. Dates, times and numbers
follow the chosen language. Messages from the server, such as validation
errors, are translated too.

## Light, dark and accent colour

*Theme* switches between light, dark and *Automatic*, which follows your
operating system and changes with it in the evening. New accounts start
with Automatic, and a member who has not chosen light or dark yet follows
the system even when the administrator picked a dark theme. The *Accent color*
tints buttons, links and highlights. Both built-in colour schemes meet WCAG
AA contrast; a very light or very dark accent colour can lower it, so check
that text on buttons stays readable.

### Switch by sunset and sunrise

With *Automatic* selected and at least one saved place, the
setting *Switch by sunset and sunrise* appears. Choose a place and the page is
dark between sunset and sunrise there and light otherwise, whatever the
operating system says. The browser works the times out from the date and the
place's coordinates, so nothing is sent anywhere and it works offline; it
checks once a minute. The place is stored with your account, together with its
coordinates, so the schedule keeps working if you delete the place. Choose
*Follow the system setting* to turn it off. The schedule is not applied when a
theme made for only light or dark is in use, or when you pick light or dark
yourself.

## Theme gallery

The gallery offers ready-made themes: Amber (light and dark), Nord, Catppuccin Latte and Mocha,
Gruvbox Dark, Solarized Light and Dark, Dracula, Tokyo Night, One Dark, a
high-contrast theme and a classic portal look. Each card shows the theme in its own
colours; a click on a card switches to it at once. The filter above the cards
shows all themes, light ones, dark ones or your own. Under the cards you find
the author of the selected theme, its download and, for your own themes, the
delete button. The first-start setup offers the same cards in its look step.

Applying a theme replaces your accent colour and custom CSS. A theme made
for light or for dark also switches to that scheme; a theme that shows a light and a dark
preview brings both and follows your choice, including *System*. Your own
settings are kept, and **Restore my own style** brings them back.

### Default theme for everyone

Amber is the default theme. The server operator can choose another
built-in theme, such as Dark Amber, with `DEFAULT_THEME`
([configuration](configuration.md#look)), or `none` for the plain look. The sign-in page
uses it, and so does every account until it chooses its own appearance.
Changing one setting, such as the accent colour, keeps the theme as it was
shown; from then on the account's own choice counts. An organisation's
branding still sets the scheme and accent colour on top.

The sign-in page shows the gallery theme of the account that last signed in
on the same browser, so you see your own look before you sign in. The
browser keeps only the theme and the light/dark choice, nothing about the
account, and never your own custom CSS. Without such a theme the sign-in
page uses the default theme above.

Every theme can be downloaded as a small JSON file, and **Import theme…**
adds one somebody shared with you. Themes set colours, corner radii, shadows
and one of the fonts that come with the app, each in a fixed format. They
cannot load fonts, images or scripts, so a theme file from a stranger cannot
track you or hide parts of the page. The
[theme format](https://github.com/Waylight-App/waylight/blob/main/themes/README.md)
explains how to write one and how to contribute it.

## Background image

The background picker opens from **Settings → Appearance → Background** and,
in edit mode, from the **Background** button in the action bar or the tab's
menu. It offers three kinds of backgrounds and shows a live preview before
you save:

- **Built in:** a few gradients, plain colours, a dot grid and three scenes.
  They are drawn with CSS, so they cost nothing and work offline. Three of
  them are scenes: *Horizon* (a glow along the top edge), *Lamp light* (a
  cone of light from the top centre) and *Starry sky*. A scene covers the top
  of the page and fades into the background colour of your theme, so it
  follows light and dark and your accent colour. Scenes are tinted only
  lightly, so text on them keeps its contrast.
- **Animated scenes:** eight more scenes move slowly: *Lighthouse*, *Torch
  light*, *Runway*, *Sun and moon*, *Northern lights*, *Fireflies*, *City at
  night* and *Constellation*. They are drawn on a canvas from your theme
  colours and dissolve into the page colour below the header. *Torch light*
  follows the mouse pointer, *Sun and moon* follows the local time and
  *City at night* lights more windows in the evening. They stop while the tab
  is hidden, and with reduced motion in your system settings they show one
  still frame. They load only when you choose one. The dot grid uses the
  accent colour and gets stronger from morning to evening to night; the phase
  is taken from the local time when the page loads, so it does not change
  while the page stays open. High contrast turns every background off.
- **Your pictures:** upload a JPEG, PNG or GIF of up to 25 MB. Waylight
  turns it upright, scales it to at most 2560 pixels and stores it as JPEG
  without EXIF data, so the location where a photo was taken is not kept.
  Up to 30 pictures are stored in the database, which means backups contain
  them; the JSON data export does not. Deleting a picture that is in use
  brings back the default background.
- **Image from the web:** any http(s) address of a picture, as before. The
  Astronomy Picture of the Day from the [space module](modules/space.md) works
  here too.

Opened from the dashboard, the picker asks whether the background is for
**all tabs** or **only this tab**. A tab's own background always wins over the
one for all tabs; the picker says so and offers to remove the tab's own
background when you change the one for all tabs. **Default background**
(or, for a tab, **Use the background of all tabs**) resets the choice.

## Accessibility

Text size, high contrast and a simple view for people with low vision or
who find the full dashboard too busy are under *Accessibility* on the same
page. [Accessibility](accessibility.md#options-for-each-account) describes
what each option does.

## Quiet mode

*Quiet mode* switches off animation and softens the numbers of some widgets
during night hours you choose. It is off by default.
[Accessibility](accessibility.md#quiet-mode) lists what it changes.

### The first-use question

The first time you enter edit mode, Waylight asks once whether to switch the
quiet mode on. *Apply* saves your answer, *Skip* (or `Esc`) leaves the setting
as it is. Either way the question does not come back. You can change the
setting at any time under **Settings → Appearance & language → Appearance →
Quiet mode**.

Which questions were answered is stored in this browser, per account, not on
the server. In another browser, or after clearing the site data of this one,
the question appears once more. A browser that blocks local storage shows it
on every visit. Guests do not see it, and the question does not open while
the setup wizard or the tour is running.

## Greeting and top bar

Below the top bar you can show a greeting that changes with the time of day
("Good morning, Alex"), today's date and the weather from your first weather
widget. Enter your name under *Your name in the greeting*, or leave it empty
for a greeting without a name. *Add a line that fits the time of day* puts a
short line under it, such as "Enjoy your weekend." or "Still up?". It comes
from the weekday and the hour on your device only and is off unless you
switch it on.

A widget that needs setting up before it can show anything, such as the
calendar without a calendar, shows a symbol, one short sentence and a
**Connect** or **Set up** button that opens the guided setup
([setting up a widget](dashboard.md#setting-up-a-widget-in-place)).

The launcher, the grid icon in the top bar, opens a quick list of your
service tiles, your bookmarks or both; choose which under *Appearance*.
Bookmarks show their favicon when the site has one. The status pill next to
it only shows the state of your services: it opens a list with what is down
first and what is fine below.

## Custom CSS

The field appears once **Show advanced settings** is on (at the bottom of
the settings overview), or when you already have custom CSS. For changes
the settings do not cover, *Custom CSS* applies your own styles
on top of the theme. The dashboard's design tokens are CSS variables such as
`--color-accent` and `--radius`; overriding them survives updates better than styling
individual elements, whose class names can change between releases.

```css
:root {
  --radius: 4px;
}
```

Custom CSS is not checked for contrast. If you rely on a screen reader or
high contrast, prefer the built-in themes.

### Design tokens

These are the variables themes and custom CSS can set. Components use
nothing else, so changing a token changes every place that uses it.

| Token | What it is for |
|---|---|
| `--color-bg` | Page background behind the widgets |
| `--color-surface`, `--color-surface-2` | Widget cards; inputs and nested areas inside them |
| `--color-border` | Lines and outlines |
| `--color-text`, `--color-text-muted`, `--color-text-subtle` | Body text; secondary text; meta text, hints and the values on the right of a row (follows `--color-text-muted` in a theme that does not set it) |
| `--color-accent` | Fill of buttons, the active tab and toggles |
| `--color-accent-contrast` | Text on the accent fill |
| `--color-accent-text` | The accent as text or icon colour on surfaces: links, highlighted values, the current day. Follows `--color-accent` unless set. Set it when the accent is light, such as yellow or amber, which reads well as a fill but not as text on a light card |
| `--color-danger`, `--color-success`, `--color-warning` | Status colours, also used as text |
| `--color-ok` | Marks for a healthy state, such as the dot of a service that runs. Green by default (`#8fd6a8` on night, `#1f7a45` on paper); set your own here |
| `--color-widget-border` | Outline of widget cards, a 1 px line in `--color-border` by default; the high-contrast theme draws a stronger one |
| `--radius`, `--radius-small` | Corner radius of cards, buttons and dialogs (12 px); of fields and blocks inside cards (8 px). Components read them as `--radius-md` and `--radius-sm` |
| `--fs-xs`, `--fs-sm`, `--fs-md`, `--fs-lg` | The four font sizes: 13, 15, 21 and 32 px. They follow the text size option |
| `--shadow`, `--shadow-pop` | Shadow of cards, `none` by default; of menus and panels that float above the page |
| `--glow` | A soft light around the widget area, `none` by default |
| `--page-gradient` | A gradient behind the page when no background picture is chosen, `none` by default |
| `--font-sans` | Body text |
| `--font-display` | Headings and large numerals. Follows `--font-sans` unless set |
| `--font-mono` | Code and keyboard hints |

Two typefaces come with the app and can be used in these font tokens without
any request to another server: `'Figtree Variable'`, a sans serif, and
`'Fraunces Variable'`, a serif for display text. The browser downloads a font
file only when text on the page uses it.

```css
:root {
  --font-display: 'Fraunces Variable', Georgia, serif;
}
```

Every built-in theme keeps text colours, including `--color-accent-text`, at
a contrast of at least 4.5:1 to the surfaces they appear on (WCAG AA); a test
checks this.
