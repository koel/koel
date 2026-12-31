---
description: Log in to Koel with a passkey — a fingerprint, face, screen lock, or security key — instead of a password.
---

# Passkeys

A passkey logs you in with a fingerprint, face, screen lock, or security key instead of a password. Passkeys can't be
phished or reused on another site.

## Add a Passkey

1. Go to **Settings**.
2. Open the **Security** section.
3. Under **Passkeys**, click **Add a Passkey**.
4. Name it, like "MacBook" or "YubiKey".
5. If asked, confirm it's you, with an existing passkey or with your password (and your
   [two-factor](./two-factor-authentication) code, if 2FA is on).
6. Click **Add** and follow the browser's prompt.

Add as many as you like, for example one per device.

## Log In With a Passkey

On the login screen, click the fingerprint button (**Log in with a passkey**) and follow the browser's prompt. Koel asks
for no email, password, or two-factor code.

The password keeps working.

## Remove a Passkey

In the **Security** section, find the passkey under **Passkeys** and click **Remove**. It stops working right away.

## For Admins

Passkeys are tied to the domain in `APP_URL` and work at that domain and its subdomains, on any port. To serve Koel at
several subdomains, such as `music.example.com` and `koel.example.com`, set
[`PASSKEYS_DOMAIN`](../environment-variables#passkeys) to their shared domain, `example.com`. After moving Koel to
another domain or changing `PASSKEYS_DOMAIN`, existing passkeys stop working, and users need to add new ones. If
passkeys don't work at all, see [Troubleshooting](../troubleshooting).
