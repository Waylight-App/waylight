# Web page widget

The *Web page* widget (`embed`) shows another page inside a tile, for example a
Grafana panel, the page of a camera or a map.

## Add it

1. Add the *Web page* widget to a tab.
2. In its settings enter the address, starting with `http://` or `https://`,
   and optionally a title for the card header.

Use the address a service offers for embedding where there is one, such as the
`d-solo` link of a Grafana panel or the export link of OpenStreetMap.

## Pages that stay empty

The browser, not Waylight, decides whether a page may be framed, and it does
not tell Waylight why a frame is empty. The widget therefore always links to
the page, so you can open it in a new tab.

- The page forbids it with `X-Frame-Options` or `frame-ancestors`. Many public
  sites and sign-in pages do. A service you run often has a setting for this
  (Grafana: `allow_embedding`).
- Waylight is open over https and the page only over http. Browsers block this.
- The page redirects to another host, such as a separate sign-in server. The
  frame is limited to the origin of the configured address.
- The service needs its own sign-in and its cookies are not sent inside a
  frame of another site.

## Limits

- IPv6 addresses and host names with an underscore are not supported; the
  security policy of a frame cannot name them.
- Waylight sends no referrer. Players that require one, such as YouTube's,
  do not play.
- Addresses with a user name or password are refused.
- Waylight itself cannot be embedded. This includes the host of `PUBLIC_URL`,
  and another service on the same host name on port 80 or 443.
- The public demo always shows its example map.
- The browser extension without a server and the mobile app do not show this
  widget.

## Security

The page is loaded by your browser; the Waylight server sends no request to it.
Waylight serves a small document of its own for each widget. Its
Content-Security-Policy allows frames of the configured origin only, and the
frame is sandboxed: the page can run its scripts, send its forms and open
links in new tabs, but it cannot read or navigate the dashboard, and it gets
no access to your session or the API. See the
[security model](../security-model.md#embedded-web-pages).
