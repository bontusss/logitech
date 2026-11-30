# bolapp.ng: Server Cheat Sheet

Go + Nuxt monolith running in Docker on the VPS, behind nginx and Cloudflare.

```
Browser -> Cloudflare (proxy, HTTPS) -> nginx :443 -> 127.0.0.1:8081 -> app container :8080
                                                                        |-> db (Postgres)
                                                                        `-> redis
```

| Thing | Where |
|---|---|
| Project folder | `/home/bolapp/app` (user `bolapp`) |
| Compose file | `docker-compose.prod.yml` |
| Secrets / config | `/home/bolapp/app/.env` (never commit) |
| Uploaded assets | Cloudflare R2 bucket, served from `assets.bolapp.ng` |
| Database data | Docker volume `bolapp_pgdata` |
| nginx site config | `/etc/nginx/sites-available/bolapp.ng` |
| Cloudflare origin cert | `/etc/ssl/cloudflare/bolapp.ng.{pem,key}` |
| Local app port | `127.0.0.1:8081` |

## One-time shortcut

Add this to `~/.bashrc` (as `bolapp`), then run `source ~/.bashrc`:

```bash
alias bol='docker compose -f ~/app/docker-compose.prod.yml'
```

Every `bol ...` command below works from any folder.

## Deploy new code

```bash
cd ~/app
git pull
bol up -d --build
bol logs app --tail 30
curl http://127.0.0.1:8081/health      # expect {"database":"up","redis":"up","status":"ok"}
```

Database migrations run automatically when the container starts.

If `git pull` complains about local changes, run `git status`. Untracked files such as `.env` and `docker-compose.prod.yml` are fine. Make sure `.env` is listed in `.gitignore`.

## Changed `.env`?

It depends on which variable you changed.

**Backend variables** (everything except `NUXT_PUBLIC_*`: `DATABASE_URL`, `JWT_SECRET`, `GOOGLE_*`, `PLUNK_*`, `WHATSAPP_*`, `SUPER_ADMIN_*`, etc.):

```bash
bol up -d --force-recreate app
```

A plain `bol restart` does **not** re-read `.env`.

**Frontend variables** (`NUXT_PUBLIC_*`) are baked into the site when it is built, so they need a rebuild:

```bash
bol up -d --build
```

**`POSTGRES_PASSWORD`:** changing it in `.env` does **not** change the password inside an existing database. Avoid changing it after first start.

**Super admin:** the account is created only if it doesn't exist and is never overwritten. Changing `SUPER_ADMIN_EMAIL` or `SUPER_ADMIN_PASSWORD` later has no effect on an existing account.

Avoid `$`, `#`, quotes and spaces in `.env` values.

## Everyday commands

```bash
bol ps                          # status of all containers
bol logs app -f                 # follow app logs (Ctrl+C to stop)
bol logs db --tail 50           # database logs
bol restart app                 # restart without re-reading .env
bol down                        # stop everything (data is kept)
bol up -d                       # start everything again
bol exec db psql -U bol boldb   # open a database shell (\q to quit)
```

## Roll back a bad deploy

```bash
cd ~/app
git log --oneline -10                 # find the last good commit
git checkout <good-commit-hash>
bol up -d --build
```

When fixed, return to the branch with `git checkout main` (or your branch name) and `git pull`.

Migrations are not reverted automatically. If the bad deploy added one, undo it first with `bol exec app ./migrate down 1`, and do that **before** checking out the older code.

## Object storage (Cloudflare R2)

Logos, banners, favicons, company photos and booking package photos are uploaded straight from the
browser to R2. Create a bucket (for example `bol-assets`) and an R2 API token with Object Read &
Write access, attach a custom domain such as `assets.bolapp.ng`, then set `R2_ACCOUNT_ID`,
`R2_ACCESS_KEY_ID`, `R2_SECRET_ACCESS_KEY`, `R2_BUCKET` and `R2_PUBLIC_BASE_URL` in `.env`.

The bucket must allow browser uploads from the site origin (R2 dashboard → bucket → Settings →
CORS policy):

```json
[
  {
    "AllowedOrigins": ["https://bolapp.ng", "https://www.bolapp.ng"],
    "AllowedMethods": ["GET", "PUT", "HEAD"],
    "AllowedHeaders": ["*"],
    "ExposeHeaders": ["ETag"],
    "MaxAgeSeconds": 3600
  }
]
```

To move existing Cloudinary images into R2 and rewrite the database references, run the migration
once after deploying (it is idempotent):

```bash
bol exec -T app ./r2-migrate -dry-run
bol exec -T app ./r2-migrate
```

## Backups

Two things hold your data: the database and the R2 bucket. The database contains every file's
object key and public URL, so the database backup is the important one; enable R2 versioning or
object lifecycle protection if you need to recover a deleted image.

```bash
mkdir -p ~/backups

# manual database backup
bol exec -T db pg_dump -U bol boldb | gzip > ~/backups/boldb-$(date +%F).sql.gz
```

Automatic nightly backup: run `crontab -e` as `bolapp` and add

```cron
0 3 * * * cd /home/bolapp/app && docker compose -f docker-compose.prod.yml exec -T db pg_dump -U bol boldb | gzip > /home/bolapp/backups/boldb-$(date +\%F).sql.gz
30 3 * * * find /home/bolapp/backups -name '*.gz' -mtime +14 -delete
```

Backups on the same server are lost if the server is lost. Copy them off the VPS regularly (your computer, or cloud storage).

### Restore a database backup

```bash
bol stop app
bol exec -T db dropdb -U bol boldb
bol exec -T db createdb -U bol boldb
gunzip -c ~/backups/boldb-YYYY-MM-DD.sql.gz | bol exec -T db psql -U bol boldb
bol start app
```

## nginx / HTTPS / Cloudflare

Run these as a sudo user or root, not as `bolapp`:

```bash
sudo nginx -t && sudo systemctl reload nginx    # always test before reloading
sudo tail -f /var/log/nginx/error.log           # nginx errors
```

- Cloudflare SSL/TLS mode must be **Full (strict)**.
- The origin certificate is valid for 15 years from the day it was created. Set a reminder.
- DNS: `A @` and `A *` both point at the VPS IP, proxied. A new company subdomain needs no DNS change.

## Cleaning disk space

```bash
docker image prune -f          # removes old unused images after rebuilds
df -h /                        # check free disk
```

Do **not** run `docker system prune --volumes` or `docker volume prune`. They can delete database volumes, including those of your other project.

## Troubleshooting

| Symptom | Check |
|---|---|
| 502 Bad Gateway | `curl http://127.0.0.1:8081/health`, then `bol ps` and `bol logs app --tail 50` |
| Cloudflare 521 / 522 | Server unreachable. Check `sudo ufw status` (80 and 443 open), nginx running |
| Cloudflare 525 / 526 | Origin certificate problem. Check cert files, `sudo nginx -t`, SSL mode is Full (strict) |
| App container keeps restarting | `bol logs app --tail 50`. Usual causes: `JWT_SECRET` under 32 characters, DB password mismatch |
| Site shows old values (URLs, WhatsApp link) | A `NUXT_PUBLIC_*` value changed without a rebuild. Run `bol up -d --build` |
| Login or cookie problems | Confirm `COOKIE_SECURE=true`, you are on `https://`, and `APP_DOMAIN` is `bolapp.ng` |
| Image uploads fail | `R2_*` values are set, the bucket CORS policy allows `PUT` from the site origin, and `R2_PUBLIC_BASE_URL` points at the public bucket domain |
| Wrong company branding on a subdomain | nginx must send `Host $host` and `APP_DOMAIN` / `NUXT_PUBLIC_APP_DOMAIN` must be `bolapp.ng` |

## Still to do

- [ ] Add `https://bolapp.ng/api/v1/auth/google/callback` as an authorized redirect URI in Google Cloud Console
- [ ] Fill in the remaining keys in `.env` (Geoapify, Plunk, WhatsApp, R2), then recreate or rebuild as described above
- [ ] Create the R2 bucket, attach `assets.bolapp.ng`, and add the CORS policy above
- [ ] Run `./r2-migrate` once to move any remaining Cloudinary assets into R2
- [ ] Add email DNS records in Cloudflare (MX, SPF, DKIM, DMARC) if using email on the domain
- [ ] Set up the nightly backup cron and copy backups off the server
