---
description: Configuring reverse proxy authentication via headers and IP allow-lists for Koel Plus.
---

# Proxy Authentication

Koel can log in users already authenticated by a reverse proxy.

:::danger Caution
Proxy authentication bypasses Koel's own login and trusts the proxy. The proxy must remove any `PROXY_AUTH_USER_HEADER`
header the client sends and set it itself. Otherwise, anyone can log in as anyone.
:::

Set `PROXY_AUTH_ENABLED` in `.env` to `true`, along with:

* `PROXY_AUTH_USER_HEADER`: Header with the user's unique identifier, e.g., `remote-user`.
* `PROXY_AUTH_PREFERRED_NAME_HEADER`: Header with the user's display name, e.g., `remote-preferred-name`.
* `PROXY_AUTH_ALLOW_LIST`: Comma-separated proxy IPs or CIDRs, e.g., `10.10.1.0/24` or `2001:db8::/32`. When empty, no
  request is allowed.

Then restart Koel.

Koel then logs in the user named by the headers, creating the user with the identifier and the display name if it
doesn't exist.

## Troubleshooting

If users land on Koel's login screen, check that:

* `PROXY_AUTH_ALLOW_LIST` covers the address the proxy connects to Koel from. Koel checks the connection itself, not
  `X-Forwarded-For`, so with another layer in between, such as a Docker network, the address may differ.
* The proxy passes the `PROXY_AUTH_USER_HEADER` header on to Koel, once. Caddy: check the `copy_headers` directive in
  the `forward_auth` block. Traefik and nginx: make sure the header is in the forward-auth response and isn't stripped
  before the request reaches Koel.
