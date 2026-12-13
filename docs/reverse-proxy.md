# Running behind a reverse proxy

By default Waylight is reached directly via `http://<server-ip>:8090` and
protected by the IP allowlist. To serve it under a domain with HTTPS, put it
behind a reverse proxy. The example uses
[nginx-proxy](https://github.com/nginx-proxy/nginx-proxy) with
[acme-companion](https://github.com/nginx-proxy/acme-companion), but any
proxy that sets `X-Forwarded-For` works.

## 1. Join the proxy network

Copy [`compose.proxy.example.yaml`](https://github.com/Waylight-App/waylight/blob/main/compose.proxy.example.yaml) to
`compose.override.yaml`, set your domain and the name of the network the
proxy container is attached to. Compose merges the override automatically.

## 2. Adjust `.env`

```dotenv
# HTTPS is terminated by the proxy: mark the session cookie Secure and use
# the __Host- prefix.
COOKIE_SECURE=true

# Requests now come from the proxy. Trust its X-Forwarded-For header so the
# allowlist and rate limiting see the real client IP. Use the subnet of the
# proxy network (docker network inspect <network>).
TRUSTED_PROXIES=172.30.0.0/24

# Keep the allowlist restricted to networks that may use the app.
ALLOWED_CIDRS=192.168.178.0/24,10.13.13.0/24
```

The proxy's own address must **not** be in `ALLOWED_CIDRS` unless every
client behind the proxy should be allowed.

## 3. Optionally stop publishing the port

Once the proxy works, remove the `ports:` mapping (or bind it to
`127.0.0.1`) so the app is only reachable through the proxy.

## Notes

- The `Host` header is forwarded by nginx-proxy; the OpenSearch description
  uses it together with `X-Forwarded-Proto` to build absolute URLs.
- Go's cross-origin protection compares `Origin` with the request host, so
  the proxy must not rewrite the `Host` header.
- Sessions created over plain HTTP are not valid after switching
  `COOKIE_SECURE` because the cookie name changes; simply log in again.

## Single sign-on (optional)

### OpenID Connect (Authelia, Authentik, Keycloak, Pocket ID, …)

Register a confidential client with the redirect URI
`https://home.example.org/api/auth/oidc/callback`, then add to `.env`:

```sh
OIDC_ISSUER=https://auth.example.org
OIDC_CLIENT_ID=waylight
OIDC_CLIENT_SECRET=…
OIDC_REDIRECT_URL=https://home.example.org/api/auth/oidc/callback
OIDC_ALLOWED_EMAILS=me@example.org        # or OIDC_ALLOWED_SUBJECTS=<sub>
# PASSWORD_LOGIN=false                    # once SSO works
# SSO_REQUIRE_2FA=true                    # also ask for the local TOTP code
```

The login page then shows **Sign in with single sign-on**. To name the
provider on the button and to skip the page when there is nothing else on
it:

```sh
OIDC_BUTTON_LABEL=Microsoft     # the button says "Sign in with Microsoft"
OIDC_BUTTON_ICON=microsoft      # microsoft or key; empty for none
OIDC_AUTO_REDIRECT=true         # with PASSWORD_LOGIN=false only
```

With `OIDC_AUTO_REDIRECT=true` and the password sign-in turned off, opening
Waylight goes straight to the provider; someone already signed in there
(for example with their Microsoft account in the browser) is back on the
dashboard without typing anything. After an error from the provider the page
stays, so nothing loops. `https://home.example.org/?local=1` always shows the
sign-in page, for guests or when the provider is down.

With the password sign-in turned off, logging out continues to the
provider's end-session page, so the redirect does not sign you straight back
in. If the provider does not advertise an `end_session_endpoint`, you return
to the sign-in page, which then waits for a click. `OIDC_LOGOUT=false` leaves
the provider session alone, and `OIDC_LOGOUT_URL` names another page, for
example `https://auth.example.org/flows/-/default/invalidation/` for
authentik, whose end-session page can stay empty while another sign-in is
still pending in the browser.

Instead of the address lists, you can link an account at the provider to
your account here while signed in: *Settings → Account → Sign in with …*.
That is the way for personal Microsoft accounts, whose address Microsoft
does not mark as verified; see
[sign in with a personal Microsoft account](sign-in-with-microsoft.md).

Authelia example (`configuration.yml`):

```yaml
identity_providers:
  oidc:
    clients:
      - client_id: waylight
        client_secret: '$pbkdf2-sha512$…'   # hashed secret
        authorization_policy: two_factor
        redirect_uris: [https://home.example.org/api/auth/oidc/callback]
        scopes: [openid, email, profile]
        token_endpoint_auth_method: client_secret_basic
```

In Authentik create an *OAuth2/OpenID Provider* (confidential, the same
redirect URI, signing key RS256) and an application; the issuer is
`https://auth.example.org/application/o/waylight/`.

### Forward auth with a trusted header

If the proxy already authenticates every request (Authelia/Authentik
forward auth), Waylight can trust the user name it passes on:

```sh
TRUSTED_PROXIES=172.20.0.0/16     # the proxy network - required
AUTH_PROXY_HEADER=Remote-User
AUTH_PROXY_USERS=me
```

The header is **only** believed when the request comes directly from an
address in `TRUSTED_PROXIES`; the proxy must remove the header from client
requests (Authelia and Authentik do). Traefik example:

```yaml
http:
  middlewares:
    authelia:
      forwardAuth:
        address: http://authelia:9091/api/authz/forward-auth
        authResponseHeaders: [Remote-User, Remote-Email]
```

Recovery: if the identity provider is down and the password login is
disabled, run `docker compose exec waylight /waylight reset-account`
and set a new password with the setup token from the log.

## Passkeys

Passkeys (Settings → Account) need a secure context and a fixed origin. Set
the address users open:

```sh
PUBLIC_URL=https://home.example.org
```

Then add a passkey in Settings → Account; the next login asks for it after
the password. TOTP and recovery codes keep working as alternatives.

