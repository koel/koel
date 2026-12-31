---
description: Setting up SFTP, Amazon S3, DigitalOcean Spaces, Cloudflare R2, Dropbox, and WebDAV (NextCloud, Owncloud) as Koel storage drivers.
---

# Cloud Storage Support

Besides local storage, Koel Plus can store media on SFTP, Amazon S3 and S3-compatible services, Dropbox, and WebDAV.

:::warning Warning
Changing storage drivers _after_ storing files may break links to the existing media.
:::

:::tip Service UI may change
The screenshots and steps for third-party services may be out of date.
:::

## Local Storage

The default driver stores media on Koel's server. `koel:init` sets it up. To set it up again:

```bash
./koel koel:storage:local
```

It asks for the absolute path to the media, which must exist and be readable and writable by Koel's user. It then
writes `STORAGE_DRIVER=local` to `.env` and offers to run [`koel:scan`](../cli-commands#koel-scan).

## SFTP

With a running SFTP server, add to `.env`:

```
STORAGE_DRIVER=sftp

SFTP_HOST=
SFTP_PORT=

# The absolute path of the directory to store the media files on the SFTP server.
# Make sure the directory exists and is writable by the SFTP user.
SFTP_ROOT=

SFTP_USERNAME=

# Log in with either a password…
SFTP_PASSWORD=

# …or a private key:
SFTP_PRIVATE_KEY=
SFTP_PASSPHRASE=
```

Restart Koel. Uploads then go to the SFTP server.

## Amazon S3 and Compatible Services

Amazon S3 and S3-compatible services share one configuration (`AWS_*`). Koel is tested with Amazon S3,
[DigitalOcean Spaces](https://www.digitalocean.com/products/spaces), and
[Cloudflare R2](https://www.cloudflare.com/developer-platform/r2/).

### Interactive setup

From Koel's folder, run:

```bash
./koel koel:storage:s3
```

It asks for the access key ID, secret access key, region, endpoint, and bucket name, writes them to `.env`, and uploads
a test file. On a re-run, leave the secret access key blank to keep it.

If the test fails, `.env` stays as it was. Fix the credentials and run the command again.

### Amazon S3

Create an S3 bucket, get the access key ID and secret key from the AWS console, and add them to `.env`:

```
STORAGE_DRIVER=s3

AWS_ACCESS_KEY_ID=
AWS_SECRET_ACCESS_KEY=
AWS_REGION=
AWS_ENDPOINT=
AWS_BUCKET=
```

Restart Koel. Uploads then go to the bucket.

For streaming, set a cross-origin resource sharing (CORS) configuration on the bucket's Permissions tab. This sample
policy allows streaming from any origin:

```json
[
    {
        "AllowedHeaders": [],
        "AllowedMethods": [
            "GET"
        ],
        "AllowedOrigins": [
            "*"
        ],
        "ExposeHeaders": []
    }
]
```

#### Cleaning up unfinished uploads

Uploads stay under the bucket's `pending/` prefix until they finish, so an unfinished upload (e.g., from a closed tab)
stays there. Add a lifecycle rule that deletes objects under `pending/` after a day, under the bucket's Management tab
→ Create lifecycle rule, or with this configuration:

```json
{
  "Rules": [
    {
      "ID": "delete-unfinished-uploads",
      "Status": "Enabled",
      "Filter": { "Prefix": "pending/" },
      "Expiration": { "Days": 1 }
    }
  ]
}
```

To apply it with the AWS CLI, save it as `lifecycle.json` and run the command below. It replaces the bucket's lifecycle
rules, so add any existing ones to `lifecycle.json` first. List them with
`aws s3api get-bucket-lifecycle-configuration --bucket <your-bucket>`.

```bash
aws s3api put-bucket-lifecycle-configuration --bucket <your-bucket> --lifecycle-configuration file://lifecycle.json
```

DigitalOcean Spaces accepts the same configuration through its S3-compatible API. On Cloudflare R2, go to the bucket's
Settings → Object lifecycle rules → Add rule, set the prefix to `pending/`, and delete objects 1 day after upload.

### DigitalOcean Spaces

[DigitalOcean Spaces](https://www.digitalocean.com/products/spaces) takes the same steps as Amazon S3.

<CaptionedImage :src="doCreateBucket" alt="Create DO Spaces bucket screen">Create a DigitalOcean Spaces bucket</CaptionedImage>

<CaptionedImage :src="doBucketSettings" alt="DO Spaces bucket settings">DigitalOcean Spaces bucket settings with CORS Configurations</CaptionedImage>

Generate the access key ID and secret key under API → Space Keys in the DigitalOcean control panel:

![DigitalOcean Spaces keys](../assets/img/plus/storage/do-keys.webp)

A sample `.env`:

```
STORAGE_DRIVER=s3

AWS_ACCESS_KEY_ID=DO000000000000000000
AWS_SECRET_ACCESS_KEY=TheSecretKeyObtainedFromDO
AWS_REGION=fra1
AWS_ENDPOINT=https://fra1.digitaloceanspaces.com
AWS_BUCKET=koel
```

### Cloudflare R2

[Cloudflare R2](https://www.cloudflare.com/developer-platform/r2/) takes the same steps too:

<CaptionedImage :src="r2CreateBucket" alt="Create CF R2 bucket screen">Create a Cloudflare R2 bucket</CaptionedImage>

<CaptionedImage :src="r2BucketSettings" alt="CF R2 bucket settings">Cloudflare R2 bucket settings with CORS Policy</CaptionedImage>

A sample `.env`:

```
STORAGE_DRIVER=s3

AWS_ACCESS_KEY_ID=c50000000000000000
AWS_SECRET_ACCESS_KEY=TheSecretKeyObtainedFromR2
AWS_REGION=auto # Cloudflare R2 explicitly uses the `auto` region
AWS_ENDPOINT=https://fa37a667b0038bbb7054133627ce74b4.r2.cloudflarestorage.com
AWS_BUCKET=koel
```

## Dropbox

1. [Create a Dropbox app](https://www.dropbox.com/developers/apps/create) with the "App folder" access type and
   permissions to read and write files.
    <CaptionedImage :src="dropboxCreateApp" alt="Create a Dropbox app">Create a Dropbox app</CaptionedImage>
    <CaptionedImage :src="dropboxAppSettings" alt="Dropbox app permissions">Set sufficient app permissions</CaptionedImage>
2. Note the "App key" and "App secret" on the app's Settings tab. From Koel's folder, run:
    ```bash
    ./koel koel:storage:dropbox
    ```
    and enter the app key and app secret.
3. Open the URL Koel prints and authorize the app to get an access code.
4. Enter the access code at the prompt. Koel then switches to Dropbox.

Uploads then go to the Dropbox app's folder.

:::warning Two-way sync not supported
Changes made in the Dropbox folder don't show in Koel.
:::

## WebDAV (NextCloud, Owncloud, …)

Koel Plus can store media on any WebDAV server, such as [NextCloud](https://nextcloud.com/) or
[Owncloud](https://owncloud.com/).

### Interactive setup

From Koel's folder, run:

```bash
./koel koel:storage:webdav
```

It asks for the base URL, username, password, and optional path prefix, writes them to `.env`, and uploads a test file.
For NextCloud, the base URL looks like `https://your-nextcloud.example/remote.php/dav/files/<username>/`.

If the test fails, `.env` stays as it was. Fix the credentials and run the command again.

### Manual setup

Or add to `.env`:

```dotenv
STORAGE_DRIVER=webdav

# For NextCloud, the base URL looks like:
#   https://your-nextcloud.example/remote.php/dav/files/<username>/
WEBDAV_BASE_URL=
WEBDAV_USERNAME=
WEBDAV_PASSWORD=

# Optional path prefix beneath the base URL where Koel stores its media (no leading or trailing slash).
# For example: Music
WEBDAV_PATH_PREFIX=
```

:::warning Use an app password
For NextCloud, use a dedicated
[app password](https://docs.nextcloud.com/server/latest/user_manual/en/session_management.html#managing-devices), not
the account password, so Koel's access can be revoked alone.
:::

<script lang="ts" setup>
import doCreateBucket from '../assets/img/plus/storage/do-create-bucket.webp'
import doBucketSettings from '../assets/img/plus/storage/do-bucket-settings.webp'
import r2CreateBucket from '../assets/img/plus/storage/r2-create-bucket.webp'
import r2BucketSettings from '../assets/img/plus/storage/r2-bucket-settings.webp'
import dropboxCreateApp from '../assets/img/plus/storage/dropbox-create-app.webp'
import dropboxAppSettings from '../assets/img/plus/storage/dropbox-app-permissions.webp'
</script>
