---
description: Set up two-factor authentication on a Koel account to add a one-time code to password logins.
---

# Two-Factor Authentication

::: warning Mobile app compatibility
Older versions of [Koel Player](../mobile-apps) may not support two-factor authentication. Update to the latest
version before enabling 2FA on an account you sign in to from mobile.
:::

Two-factor authentication (2FA) adds a second step to logging in. After your email and password, Koel asks for a
one-time code from your authenticator app. Without that code (or one of your recovery codes), nobody can sign in to
your account, even with your password. Logging in with a [passkey](./passkeys) or a
[QR code](./profile-preferences#qr-code-authentication) doesn't ask for the code.

## Enable Two-Factor Authentication

1. Open **Settings**, then **Security**.
2. Click **Enable Two-Factor Authentication**.
3. Scan the QR code with your authenticator app (1Password, Authy, Google Authenticator, Microsoft Authenticator,
   etc.).
4. Enter the 6-digit code your app shows you and click **Confirm**.
5. Save the recovery codes Koel reveals next.

## Save Your Recovery Codes

When you enable 2FA, Koel shows you eight recovery codes. **Save them somewhere safe**: a password manager, a printout
in a drawer, an encrypted note. You won't be able to see them again.

Each recovery code can be used once if you ever lose access to your authenticator app. After a code is used, it
disappears.

If you run out (or just want fresh ones), open the **Security** tab and click **Regenerate Recovery Codes**. You'll
need to confirm with a code from your authenticator app or one of your existing recovery codes. The old codes stop
working as soon as new ones are generated.

## Logging In With Two-Factor Authentication

1. Enter your email and password as usual.
2. Koel asks for a code.
3. Enter the 6-digit code from your authenticator app, or a recovery code if you don't have your phone.
4. Click **Verify**.

You're in! Logging in with [single sign-on](../plus/sso) (Google or OpenID Connect) asks for the code too.

After 5 wrong codes, Koel makes you wait, then allows one try every 12 minutes. A right code clears the count.

## Disable Two-Factor Authentication

1. Go to the **Security** tab.
2. Click **Disable**.
3. Confirm, then enter a code from your authenticator app or a recovery code.

Your account is back to email-and-password only. The 2FA secret and recovery codes are cleared, so re-enabling later
starts the setup from scratch.

## Email Notices

If Koel has been [configured](../guide/getting-started#configure-a-mailer) with a mailer, it emails you whenever
two-factor authentication is turned on or off for your account, so you notice if it wasn't you.
