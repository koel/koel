---
description: User roles (admin, user, manager, and guest), creating and inviting users, and managing permissions in Koel.
---

# User Management

Koel has four roles:

* **Admins** can do anything: manage settings, users, and the shared library.
* **Users** can use the shared library and manage their own profile and preferences.
* <PlusBadge /> **Managers** can manage users and the shared library, but not settings.
* <PlusBadge /> **Guests** can only play music others share. They have no library of their own and can't upload, edit,
  or delete songs, subscribe to podcasts, add radio stations, or create embeds.

:::tip Multi-library support
In the Community edition, all users share one library (playlists, favorites, and other stats stay private).
In [Koel Plus](../plus/what-is-koel-plus), each user has their own library, and can share it and collaborate with
others. Only its owner can manage a private library.
:::

## First Admin User
`koel:init` creates a first admin user with these credentials:

```
Email: admin@koel.dev
Password: KoelIsCool
```

<div class="danger custom-block" style="padding-top: 8px">
Change these credentials right after the first login!
</div>

## Changing First Admin Password
To change a forgotten admin password from the command line:

```bash
./koel koel:admin:change-password
```

## Adding More Users

With the `manage users` permission (admins and managers), add users and manage their profiles under Settings → Users.
With a [mailer](../guide/getting-started#configure-a-mailer) set up, invite users by email. Invitations expire after a
week.

* Users with a higher role than yours can't be added, invited, edited, or deleted.
* Names can't contain line breaks or other control characters.
* A changed email address takes effect right away. With a mailer set up, Koel notifies both the old and the new
  address.
* Deleting a user also deletes the songs they uploaded, their playlists, and their radio stations. Songs scanned from
  the media folder stay in the library and pass to another admin.

## Changing User Roles

Change roles on the Users page, with the `manage users` permission, or with
[`koel:admin:set-user-role`](../cli-commands#koel-admin-set-user-role).
