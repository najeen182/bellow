# bellow

Tells you how your Docker Compose deployments went, on Slack or by email,
the way Argo CD notifications do for Kubernetes.

Male koalas bellow to let everyone know where they are. bellow does the same
for your deploys.

## Why

I deploy with Portainer and [gumleaf](https://github.com/najeen182/gumleaf)
from Git. A commit lands, Portainer redeploys, and then nobody knows whether
the new containers came up. Argo CD tells you when a sync starts, when it's
healthy and when it's degraded. I wanted the same for plain Docker, without
caring which tool did the deploy.

bellow watches the Docker event stream. It doesn't deploy anything and only
reads from Docker, through a socket proxy.

## What you get

When a service comes up with a new image or a changed definition:

```
shop deployed on prod-1 in 18s
  web: web:1.4.1 → web:1.4.2 (ready)
  worker: worker:1.4.1 → worker:1.4.2 (ready)
```

```
shop is degraded on prod-1: api exited with code 1
  web: web:1.4.2 → web:1.4.3 (ready)
  api: api:1.4.3, config changed (exited with code 1)
```

| Status | When |
|---|---|
| `progressing` | The rollout is still going after `announce_after` (10s). Quick ones skip this and only send the result. |
| `healthy` | Every changed service is up: its health check passed, or it has none and kept running for `settle` (30s), or it was a one-off job that exited 0. |
| `degraded` | A changed service exited with an error or its health check failed, or the rollout wasn't done within `progress_deadline` (10m). |

Services recreated together in one project share one message. Recreating a
service with the same image and definition, or a container restarting on its
own, isn't a rollout and sends nothing.

## Running it

```yaml
services:
  socket-proxy:
    image: lscr.io/linuxserver/socket-proxy:3.4.9-r0-ls109
    restart: unless-stopped
    environment:
      CONTAINERS: 1
      EVENTS: 1
    volumes:
      - /var/run/docker.sock:/var/run/docker.sock:ro
    read_only: true
    tmpfs:
      - /run
    networks:
      - docker-api

  bellow:
    image: ghcr.io/najeen182/bellow:0.1.0
    restart: unless-stopped
    environment:
      SLACK_WEBHOOK_URL: ${SLACK_WEBHOOK_URL}
      BELLOW_CONFIG: |
        server: prod-1
        docker_host: tcp://socket-proxy:2375
        notifiers:
          - slack:
              webhook_url_env: SLACK_WEBHOOK_URL
    read_only: true
    networks:
      - default
      - docker-api

networks:
  docker-api:
    internal: true
```

Check the setup without waiting for a deploy:

```sh
docker compose exec bellow bellow test
```

That sends a sample message to every notifier and says which ones failed.
Add `-dry-run` to `run` to log messages instead of sending them.

The config can also be a file: mount it at `/etc/bellow/bellow.yml`, or pass
`-config`. `BELLOW_CONFIG` wins when it's set; setting both is an error.

[examples/compose](examples/compose) has a setup with Slack and email.

## Config

```yaml
server: prod-1                    # name shown in messages
docker_host: tcp://socket-proxy:2375
projects: ["cms-*"]               # only these compose projects, default all
exclude: ["*-test"]
settle: 30s
progress_deadline: 10m
announce_after: 10s
log_level: info

notifiers:
  - name: team                    # shown in logs, default slack-1, email-2, ...
    slack:
      webhook_url_env: SLACK_WEBHOOK_URL

  - name: on-call
    on: [degraded]                # default: all statuses
    projects: ["shop", "cms-*"]   # default: every project bellow watches
    email:
      host: smtp.example.com
      port: 587
      tls: starttls
      username: bellow@example.com
      password_env: SMTP_PASSWORD
      from: bellow@example.com
      to: [ops@example.com, dev@example.com]
```

Global

| Key | Default | Meaning |
|---|---|---|
| `server` | hostname | Name of this Docker host in messages. In a container the hostname is a container ID, so set it. |
| `docker_host` | `DOCKER_HOST`, then `unix:///var/run/docker.sock` | Docker API. `unix://`, `tcp://`, `http://` or `https://`. |
| `projects` | all | Glob patterns for compose project names to watch. |
| `exclude` | none | Glob patterns to skip, applied after `projects`. |
| `settle` | `30s` | How long a service without a health check must keep running to count as ready. |
| `progress_deadline` | `10m` | How long a rollout may take before it's reported as degraded. |
| `announce_after` | `10s` | When to send the `progressing` message. `0s` sends it straight away. |
| `log_level` | `info` | `debug`, `info`, `warn` or `error`. |

Per notifier, under `notifiers:`. Each has either `slack` or `email`.

| Key | Default | Meaning |
|---|---|---|
| `name` | `slack-1`, `email-2`, ... | Shown in logs. |
| `on` | all | Statuses to send: `progressing`, `healthy`, `degraded`. |
| `projects` | all | Glob patterns, on top of the global filter. |
| `slack.webhook_url_env` | | Environment variable holding an incoming webhook URL. |
| `slack.webhook_url_file` | | File holding it, e.g. a Docker secret. |
| `email.host` | required | SMTP server. |
| `email.port` | `587` | |
| `email.tls` | `starttls`, `tls` on port 465 | `starttls` refuses servers that don't offer it. `none` is only allowed without a login, for a relay on a private network. |
| `email.username` | | Leave out for a server that doesn't need a login. |
| `email.password_env`, `email.password_file` | | Required with `username`. |
| `email.from` | required | A plain address, no display name. |
| `email.to` | required | One or more plain addresses. |

Webhook URLs and passwords only come from environment variables or files,
never from the config itself, and they never show up in logs. Unknown keys
are an error, so a typo doesn't fall back to a default.

Set `TZ` (e.g. `Europe/Berlin`) for local times in emails; the default is UTC.

## How it works

On start, bellow lists every compose container so it knows what's already
running. Then it follows Docker's events. When Compose creates a container
whose image or config hash differs from the last one for that service, a
rollout starts for the project. bellow follows the new containers until they
are ready or fail, then sends the result. If the event stream drops (Docker
restart, proxy restart), bellow reconnects and picks up where it left off.

Messages go out from a small queue in the background, with three tries each.
A notifier that's down doesn't hold up the others.

## Limitations

- Only containers started by Docker Compose are watched, which includes
  Portainer stacks. Plain `docker run` containers are ignored.
- Crashes outside a rollout aren't reported. bellow follows deploys; it isn't
  a monitoring tool.
- A rollout that finishes while bellow is down is missed.
- Messages can't be edited in place, so `progressing` and the result are two
  messages. Slack webhooks don't allow updating a message.

## Planned

- Microsoft Teams, Google Chat and a generic webhook
- The Git commit behind a deploy, for stacks Portainer deploys from Git

## License

MIT
