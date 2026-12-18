---
description: Configuring reverse proxy authentication via headers and IP allow-lists for Koel Plus.
---

# Proxy Authentication

Koel can be configured to authenticate users via a reverse proxy.
Proxy authentication is useful in environments where users are already authenticated by a proxy server.

:::danger Caution
Proxy authentication bypasses Koel's built-in authentication system and relies on the proxy server to authenticate users.
Make sure your proxy server is secure and properly configured. In particular, the proxy must remove any
`PROXY_AUTH_USER_HEADER` header that the client sends and set it itself. Otherwise, anyone can log in as anyone.
:::

To enable proxy authentication, set `PROXY_AUTH_ENABLED` in `.env` to `true` and provide the necessary configuration:

* `PROXY_AUTH_USER_HEADER`: The header name that contains the unique identifier for the user, e.g., `remote-user`.
* `PROXY_AUTH_PREFERRED_NAME_HEADER`: The header name that contains the user's preferred, humanly-readable name, e.g., `remote-preferred-name`.
* `PROXY_AUTH_ALLOW_LIST`: A comma-separated list of allowed proxy IPs or Classless Inter-Domain Routing (CIDRs), e.g., `10.10.1.0/24` or `2001:db8::/32`. If this value is empty, NO requests will be allowed (which essentially means proxy authentication is disabled).

Then restart Koel.

Now when a request comes in, Koel will look for specific headers to determine the user's identity.
If the headers are found, Koel will attempt to log the user in automatically using the unique identifier.
If the user is not found, Koel will create a new user with the unique identifier and the preferred name.

## Troubleshooting

If proxy authentication isn't logging users in (you keep landing on Koel's login screen), check that:

* `PROXY_AUTH_ALLOW_LIST` covers the address the proxy connects to Koel from. Koel checks the connection itself, not
  `X-Forwarded-For`, so with another layer in between, such as a Docker network, the address may not be the one you
  expect.
* The proxy passes the `PROXY_AUTH_USER_HEADER` header on to Koel, once. Caddy users: double-check the `copy_headers`
  directive in your `forward_auth` block. Traefik and nginx users: make sure the header is in the forward-auth
  response and isn't stripped before the request reaches Koel.
