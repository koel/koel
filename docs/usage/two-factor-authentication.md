---
description: Set up two-factor authentication on a Koel account to add a one-time code to every login.
---

# Two-Factor Authentication

::: warning Mobile app compatibility
Older versions of [Koel Player](../mobile-apps) may not support two-factor authentication. Update it before enabling
2FA on an account used from mobile.
:::

Two-factor authentication (2FA) asks for a one-time code from an authenticator app after the email and password.
Without that code or a recovery code, nobody can log in, even with the password. Logging in with a
[passkey](./passkeys) or a [QR code](./profile-preferences#qr-code-authentication) doesn't ask for the code.

## Enable Two-Factor Authentication

1. Open **Settings**, then **Security**.
2. Click **Enable Two-Factor Authentication**.
3. Scan the QR code with an authenticator app (1Password, Authy, Google Authenticator, Microsoft Authenticator, etc.).
4. Enter the 6-digit code from the app and click **Confirm**.
5. Save the recovery codes Koel shows next.

## Save Your Recovery Codes

Enabling 2FA shows eight recovery codes. **Save them somewhere safe**, such as a password manager. They aren't shown
again.

Each code works once, in place of the authenticator app.

To get new codes, open the **Security** tab, click **Regenerate Recovery Codes**, and confirm with a code from the app
or an existing recovery code. The old codes stop working right away.

## Logging In With Two-Factor Authentication

1. Enter your email and password.
2. Enter the 6-digit code from the authenticator app, or a recovery code.
3. Click **Verify**.

[Single sign-on](../plus/sso) (Google or OpenID Connect) asks for the code too.

After 5 wrong codes, Koel makes you wait, then allows one try every 12 minutes. A right code clears the count.

## Disable Two-Factor Authentication

1. Go to the **Security** tab.
2. Click **Disable**.
3. Confirm, then enter a code from the authenticator app or a recovery code.

This clears the 2FA secret and recovery codes. Enabling it again starts the setup from scratch.

## Email Notices

With a [mailer](../guide/getting-started#configure-a-mailer) set up, Koel emails you whenever 2FA is turned on or off
for your account.
