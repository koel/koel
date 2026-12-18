---
description: Configure Google or generic OpenID Connect SSO for Koel Plus, including environment variables and user management.
---

# Single Sign-On

Apart from the default authentication mechanism with email and password, users can also log in to Koel Plus via Single Sign-On (SSO). Koel supports Google and any OpenID Connect–compliant identity provider (Authentik, Authelia, Keycloak, Zitadel, …).

## Google

To enable SSO with Google, you need to create a new OAuth client ID in the [Google Cloud Console](https://console.cloud.google.com/apis/credentials).
Pick "Web application" as the application type, and set the "Authorized redirect URIs" to `https://<your-koel-domain>/auth/google/callback`,
replacing `<your-koel-domain>` with your actual Koel domain.

<CaptionedImage :src="googleOauth" alt="Google OAuth">Create a new Google OAuth client ID</CaptionedImage>

Afterward, take note of the client ID and client secret values. You can then add them to your `.env` file:

```
SSO_GOOGLE_CLIENT_ID=<your-client-id>
SSO_GOOGLE_CLIENT_SECRET=<your-client-secret>
```

Finally, set the Google-hosted domain that you want to restrict logins. For example, if you only accept users from `your-koel.com`:

```
SSO_GOOGLE_HOSTED_DOMAIN=your-koel.com
```

Save the `.env` file and restart Koel. You should now see a "Log in with Google" button on the login page:

<img src="../assets/img/plus/login-form-google.webp" loading="lazy" style="width: 324px" alt="Google login button">

Clicking on the Google button will open a new window where you can log in with your Google account (make sure to allow pop-ups if you have a pop-up blocker enabled).

## OpenID Connect

Koel works with any OIDC-compliant provider. Set the issuer URL (the one that exposes `/.well-known/openid-configuration`), the client ID, and the client secret:

```
SSO_OIDC_ISSUER=https://your-idp.example.com
SSO_OIDC_CLIENT_ID=<your-client-id>
SSO_OIDC_CLIENT_SECRET=<your-client-secret>
```

Set the redirect URI in your IdP to `https://<your-koel-domain>/auth/oidc/callback`. Koel asks for the `openid`, `email`, and `profile` scopes.

Optionally, customize the label shown on the login button (defaults to "OpenID Connect"):

```
SSO_OIDC_BUTTON_LABEL=Authentik
```

Save the `.env` file and restart Koel. A corresponding button appears on the login page.

## User Management

When a user logs in via SSO for the first time, a new user account will be created in Koel with the email address, name, avatar, and the SSO ID obtained from the SSO provider.
If, however, there's already an existing user with the same email address, Koel will merge the two accounts with a sensible merging strategy.

New SSO users are given the **User** role by default. To place them in the **Guest** role instead, set `SSO_DEFAULT_ROLE=guest` in your `.env` file.

SSO users can update their name and avatar, but not their email address. A new user created via SSO has no password at first. They can set one on their [profile](../usage/profile-preferences) and then also log in with their email and password.

<script lang="ts" setup>
import googleOauth from '../assets/img/plus/google-oauth.webp'
</script>
