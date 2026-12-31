---
description: Song visibility, sharing, collaborative playlists, and multi-user library management in Koel Plus.
---

# Collaboration

Koel Plus users can share songs and collaborate on playlists.

## Setting Song Visibility

Songs are either private or public:

* _Private_ songs are visible only to their uploader (the "owner").
* _Public_ songs are visible to all users (**not** the whole internet!), but only the owner can edit or delete them.

Uploaded songs are private by default. To change that:

- **Per song**: Right-click the songs and choose "Mark as Public" or "Mark as Private".
- **For future uploads**: Toggle "Make uploaded songs public by default" under
  [Settings → Preferences](../usage/profile-preferences#preferences).

### Scanning Music

[`koel:scan`](../cli-commands#koel-scan) makes new songs public and gives them to the first admin. `--private` makes
them private, and `--owner` sets their owner's user ID:

```bash
./koel koel:scan --private --owner=2
```

### Migrating from Community Edition

On an upgrade from the Community edition to Koel Plus, all existing music becomes public and belongs to the first
admin. To change that, set the songs' visibility and owners in the database:

```sql
--- Mark all songs as private
UPDATE songs SET is_public = FALSE;

--- Assign all songs, albums, and artists to another user
UPDATE songs SET owner_id = 2;
UPDATE albums SET user_id = 2;
UPDATE artists SET user_id = 2;
```

## Playlist Collaboration

In a _collaborative playlist_, several users can add, remove, and reorder songs.

:::tip Songs are marked as public
A song added to a collaborative playlist becomes public. A song in a collaborative playlist can't be made private.
:::

Only the playlist's owner can manage collaboration. In the sidebar, right-click the playlist and choose
"Collaborate…":

![Collaboration modal](../assets/img/plus/collab.webp)

Click "Invite" to copy an invite link, and send it to the collaborators. Opening the link joins the playlist.

To remove a collaborator, click "Remove" next to their name.

When a member adds, removes, or reorders songs, the others see it without reloading.
