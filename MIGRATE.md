# Moving from PHP Koel

Koel in Go uses PHP Koel's database, media and `.env`.

## Moving over

Run every step as the user that runs PHP Koel, in PHP Koel's folder.

1. Update PHP Koel to v10.0.0 and run `php artisan migrate`.
2. Back up the database and `.env`.
3. Stop PHP Koel: its queue worker, PHP-FPM and any `inotifywait` script.
4. Put the `koel` binary in PHP Koel's folder.
5. Run `./koel koel:migrate-go`.
6. Run `./koel serve`, `./koel queue:work` and `./koel koel:watch` as services: see [Running Koel as a Service](https://docs.koel.dev/guide/getting-started#running-koel-as-a-service).

Then point nginx at Koel:

```nginx
location / {
    proxy_pass http://127.0.0.1:8000;
    proxy_http_version 1.1;
    proxy_set_header Host $http_host;
    proxy_set_header Connection "";
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_set_header X-Forwarded-Proto $scheme;
    client_max_body_size 0;
}
```

Koel needs its own domain or subdomain, not a folder like `example.com/koel`. `php artisan <command>` becomes
`./koel <command>`.

## Updating

Replace the binary with `mv`, run `./koel koel:init` and restart Koel.
