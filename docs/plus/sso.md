---
description: Configure Google or generic OpenID Connect SSO for Koel Plus, including environment variables and user management.
---

# Single Sign-On

Besides email and password, Koel Plus users can log in via Single Sign-On (SSO), with Google or any OpenID
Connect–compliant identity provider (Authentik, Authelia, Keycloak, Zitadel, …).

## Google

Create an OAuth client ID in the [Google Cloud Console](https://console.cloud.google.com/apis/credentials). Pick
"Web application" as the application type, and set "Authorized redirect URIs" to
`https://<your-koel-domain>/auth/google/callback`.

<CaptionedImage :src="googleOauth" alt="Google OAuth">Create a new Google OAuth client ID</CaptionedImage>

Add the client ID and client secret to `.env`:

```
SSO_GOOGLE_CLIENT_ID=<your-client-id>
SSO_GOOGLE_CLIENT_SECRET=<your-client-secret>
```

Then set the Google-hosted domain to accept logins from, e.g., `your-koel.com`:

```
SSO_GOOGLE_HOSTED_DOMAIN=your-koel.com
```

Restart Koel. The login page shows a "Log in with Google" button:

<img src="../assets/img/plus/login-form-google.webp" loading="lazy" style="width: 324px" alt="Google login button">

It opens Google's login in a pop-up window, so allow pop-ups.

## OpenID Connect

Set the issuer URL (the one that exposes `/.well-known/openid-configuration`), the client ID, and the client secret:

```
SSO_OIDC_ISSUER=https://your-idp.example.com
SSO_OIDC_CLIENT_ID=<your-client-id>
SSO_OIDC_CLIENT_SECRET=<your-client-secret>
```

Set the redirect URI in the identity provider to `https://<your-koel-domain>/auth/oidc/callback`. Koel asks for the
`openid`, `email`, and `profile` scopes.

Optionally, set the login button's label (defaults to "OpenID Connect"):

```
SSO_OIDC_BUTTON_LABEL=Authentik
```

Restart Koel. The button appears on the login page.

## User Management

On a user's first SSO login, Koel creates an account with the email address, name, avatar, and SSO ID from the
provider. If a user with the same email address exists, Koel merges the two accounts.

New SSO users get the **User** role. To give them the **Guest** role instead, set `SSO_DEFAULT_ROLE=guest` in `.env`.

SSO users can change their name and avatar, but not their email address. A new SSO user has no password, but can set
one on their [profile](../usage/profile-preferences) to also log in with email and password.

<script lang="ts" setup>
import googleOauth from '../assets/img/plus/google-oauth.webp'
</script>
