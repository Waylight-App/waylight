# Phones, offline use and the browser extension

Waylight is a web page, but it can behave like an app: installed on your
phone's home screen, readable without a connection and opened on every new
browser tab. This page explains what each of these needs.

## Install it as an app

On Android (Chrome), iOS (Safari, *Share → Add to Home Screen*) and desktop
browsers with app support you can install Waylight. It then opens in its
own window without the browser's address bar, and on Android it appears in
the share menu for [quick capture](search.md#saving-from-other-pages).

Browsers only allow installation from a **secure context**: an `https://`
address or `localhost`. On a plain `http://192.168.x.x:8090` address the
dashboard works normally, but the browser will not offer to install it and
there is no offline mode. Put Waylight behind a
[reverse proxy](reverse-proxy.md) with a certificate to get both.

## Offline use

Once installed, or once the page has been opened over HTTPS, Waylight
keeps the app itself and the last loaded data of most widgets on the device.
When the server cannot be reached, the dashboard still opens and shows that
data, and each widget's status badge tells you how old it is. Data stored
more than a day ago is no longer shown.

To-dos are the exception that also works the other way: you can add, tick off
and edit to-dos while offline. The changes are kept in the browser and sent
to the server when the connection is back. If a to-do was changed elsewhere
in the meantime, Waylight does not overwrite it silently; it lists the
conflicting changes under *Resolve* and lets you decide.

What is never stored on the device: the login, settings, exports, backups,
logs and every request that changes data, apart from the to-do queue above.
Signing out deletes the stored data, and so does the server's answer that
the session has ended.

## Browser extension

The extension makes Waylight the page you see on every new tab, with the
cursor already in the search field. It also adds *Save page to Waylight*
to the toolbar and to the context menu, which opens the quick capture dialog
with the current page, the link you right-clicked or the selected text.

It works in Chrome, Edge and Firefox:

1. Install it from the store of your browser once it is listed there:
   [addons.mozilla.org](https://addons.mozilla.org/) for Firefox, the
   [Chrome Web Store](https://chrome.google.com/webstore) for Chrome and
   Microsoft Edge Add-ons for Edge. Search for *Waylight*. A store install
   updates itself. The listings are being set up (#290); until a store
   lists it, use the zip below.
2. Or install the zip: download `waylight-extension-<version>.zip` from the
   [latest release](https://github.com/Waylight-App/waylight/releases/latest)
   and unzip it, then
   - **Chrome and Edge:** open `chrome://extensions`, switch on
     *Developer mode*, choose *Load unpacked* and select the unzipped folder.
   - **Firefox:** open `about:debugging#/runtime/this-firefox`, choose *Load
     Temporary Add-on* and select `manifest.json`; Firefox removes temporary
     add-ons on restart.
3. Open a new tab. The setup page offers two ways to start: *Start in this
   browser*, or enter the address of your dashboard, for example
   `http://homeserver:8090`, and choose *Connect*. The same page opens later
   from the extension's options.

### Without a server

Without a server the extension runs Waylight itself, in the browser:
bookmarks, notes, to-dos, countdowns, the focus timer, habits, the clock and
the weather. Everything that needs a machine running in the background stays
out, such as service checks, Docker, parcels and notifications. Your data is
stored in this browser profile only; it is not synced to other devices and
is lost when you remove the extension.

To move to a server later, open the extension's options, choose *Download my
data*, and import the file on the server under *Settings → Transfer*. The
import replaces the server's dashboard and appearance with what you made in
the browser. Then enter the server's address in the options and choose *Connect*.

The extension asks for three permissions: `storage` for the address and the mode,
`contextMenus` for the menu entry and `activeTab` to read the URL and title
of the tab you save, only at the moment you click. It has no access to other
sites, injects no scripts into pages and sends nothing to anyone but your own
dashboard ([privacy of the extension](extension-privacy.md)). Its only
request of its own checks whether your dashboard is reachable; if it is
not, the new tab says so. The extension declares its own content security
policy so that Firefox does not rewrite this check to https for a server
that only speaks http.

Chrome keeps the cursor in the address bar on a new tab. Click into the page
or press `/` to search there.
