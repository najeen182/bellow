<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/wordmark-dark.svg">
    <img src="assets/wordmark-light.svg" alt="bellow" width="280">
  </picture>
</p>

Tells you how your Docker Compose deployments went, on Slack, by email or
to a webhook, the way Argo CD notifications do for Kubernetes.

Male koalas bellow to let everyone know where they are. bellow does the same
for your deploys.

<p align="center">
  <img src="assets/demo.gif" alt="bellow logging two deploys of a demo stack, each going from Deploying to Deployed" width="800">
</p>

<sub>A dry run, with `settle: 5s` so it's quick: bellow logs what it would
post. With Slack set up, the same updates go to `#deploys`.</sub>

## Why

I deploy with Portainer and [gumleaf](https://github.com/najeen182/gumleaf)
from Git. A commit lands, Portainer redeploys, and then nobody knows whether
the new containers came up. Argo CD tells you when a sync starts, when it's
healthy and when it's degraded. I wanted the same for plain Docker, without
caring which tool did the deploy.

bellow watches the Docker event stream. It doesn't deploy anything and only
reads from Docker, through a socket proxy. It reports deploys, not crashes:
it isn't a monitoring tool. See [Limitations](#limitations) for what it
doesn't cover.

## Quick start

About five minutes, if you can add an app to a Slack workspace.

1. Create a Slack app with the `chat:write` bot scope, install it and copy
   the `xoxb-...` token ([steps](#slack)). Invite it to a channel, say
   `#deploys`.

2. Save this as `bellow/docker-compose.yml` and start it with
   `SLACK_BOT_TOKEN=xoxb-... docker compose up -d`:

   ```yaml
   services:
     socket-proxy:
       image: lscr.io/linuxserver/socket-proxy:3.4.9-r0-ls109
       environment:
         CONTAINERS: 1
         EVENTS: 1
       volumes:
         - /var/run/docker.sock:/var/run/docker.sock:ro

     bellow:
       image: ghcr.io/najeen182/bellow:0.7.1
       environment:
         SLACK_BOT_TOKEN: ${SLACK_BOT_TOKEN}
         BELLOW_CONFIG: |
           server: my-host
           docker_host: tcp://socket-proxy:2375
           slack:
             token_env: SLACK_BOT_TOKEN
   ```

3. Check that bellow can post:

   ```sh
   docker compose exec bellow bellow test -slack deploys
   ```

4. Deploy something that opts in, from another folder:

   ```yaml
   # demo/docker-compose.yml
   services:
     web:
       image: nginx:1.27-alpine
       labels:
         bellow.enabled: "true"
         bellow.slack: deploys
   ```

   `docker compose up -d` there, and about 30 seconds later `#deploys` says
   `Deployed demo`. Change the tag to `1.28-alpine` and run it again to see
   a version move.

[Running it](#running-it) has the full setup, with a locked-down proxy and
email.

## How it looks

Stacks opt in with labels, the way Argo CD apps subscribe with annotations.
Without `bellow.enabled: "true"` nothing is sent.

```yaml
services:
  web:
    image: registry.example.com/shop/web:1.4.2
    labels:
      bellow.enabled: "true"
      bellow.slack: shop-deploys
      bellow.email: team@example.com
  api:
    image: registry.example.com/shop/api:1.4.2
    labels:
      bellow.email: oncall@example.com
      bellow.email.on: degraded
```

A deploy of that stack posts to `#shop-deploys`:

```
⏳ Deploying shop
prod-1 · running 12s · 1 of 2 ready

web                       🟢 healthy
1.4.1 → 1.4.2
api                       ⏳ health check
1.4.1 → 1.4.2

Started 14:02:11
```

and when it's done, the same message changes to:

```
✅ Deployed shop
prod-1 · took 38s · 2 services

web                       🟢 healthy
1.4.1 → 1.4.2
api                       🟢 healthy
1.4.1 → 1.4.2

Started 14:02:11 · finished 14:02:49
```

or, when something fails:

```
❌ Degraded: shop
prod-1 · after 21s

> api exited with code 1

web                       🟢 healthy
1.4.1 → 1.4.2
api                       🔴 exit 1
1.4.1 → 1.4.2

Logs: docker logs shop-api-1
```

Versions show only the tag when the image stays in the same repository.
Mail gets the same layout in plain text, with a subject like
`[bellow] Degraded: shop on prod-1`.

`team@example.com` gets a mail for each update, `oncall@example.com` only
when it's degraded.

| Status | When |
|---|---|
| `progressing` | The rollout is still going after `announce_after` (10s). Quick ones skip this and only send the result. |
| `healthy` | Every changed service is up: its health check passed, or it has none and kept running for `settle` (30s), or it was a one-off job that exited 0. |
| `degraded` | A changed service exited with an error or its health check failed, or the rollout wasn't done within `progress_deadline` (10m). It's sent once the other changed services are up or failed too, so the message shows how each one ended. |

Services recreated together in one project share one rollout. A forced
redeploy with nothing changed (Portainer's redeploy, `up --force-recreate`)
counts too, and its services show as `redeployed`. A container restarting or
crashing on its own isn't a rollout and sends nothing, and neither are
one-off `docker compose run` containers.

### Docker Swarm

Swarm stacks work too. A stack is the project, and the labels can go under
the service's `labels` or `deploy.labels`:

```yaml
services:
  api:
    image: registry.example.com/shop/api:1.4.2
    labels:
      bellow.enabled: "true"
      bellow.slack: shop-deploys
```

Here bellow follows Swarm's rolling update instead of the containers: a
service is ready when Swarm completes its update, and degraded when the
update pauses or rolls back, with the exit code of the task that failed.
How long Swarm watches each new task before moving on is the service's
`update_config.monitor` (5s by default), so raise that for services that
take a while to fail. A `stack deploy` that changes nothing sends nothing;
`docker service update --force` shows as a redeploy.

When an update pauses (Swarm's default `failure_action`), the new version
stays in place and Swarm keeps restarting its task, so the service often
comes up a moment later. bellow keeps checking it, and once every task runs
the new version for `settle` it sends `Recovered shop` as a `healthy`
update. That also goes to targets that only asked for `degraded`, since
they heard about the failure. It gives up after `progress_deadline`, or
when the stack is deployed again. A rolled-back update stays degraded. The
update itself stays paused in Swarm until the next deploy.

A one-off job, like a migration, belongs in `deploy.mode: replicated-job`.
As a normal service it exits during the update, which Swarm counts as a
failure even with exit 0. When that only pauses the update, bellow reports
the service as `ready`, since the job is done; any other exit code is still
a failure. With `failure_action: rollback` Swarm undoes the update, so that
stays `degraded`. Swarm also restarts the job each time it exits, unless its
`restart_policy.condition` is `on-failure` or `none`.

## Labels

| Label | Meaning |
|---|---|
| `bellow.enabled` | `"true"` turns notifications on for the whole compose project. Without it nothing is sent, whatever else is set. |
| `bellow.slack` | Slack channels, comma-separated: `shop-deploys`, `#ops`, or a channel ID. |
| `bellow.slack.on` | Statuses to send to those channels: `progressing`, `healthy`, `degraded`. Default all. |
| `bellow.email` | Email addresses, comma-separated. Each gets their own mail. |
| `bellow.email.on` | Same as `bellow.slack.on`, for those addresses. |
| `bellow.webhook` | [Webhooks](#webhooks) by their name in the config, comma-separated: `ops`. Never a URL. |
| `bellow.webhook.on` | Same as `bellow.slack.on`, for those webhooks. |

Labels on any service count for the whole project, so one service can carry
them for the stack. Each service's `.on` applies to the targets on that same
service, so the example above can mail the team on every deploy and on-call
only for failures. A bad value, like an address with a display name, is
logged and skipped; the rest still go out.

## Running it

```yaml
services:
  socket-proxy:
    image: lscr.io/linuxserver/socket-proxy:3.4.9-r0-ls109
    restart: unless-stopped
    environment:
      CONTAINERS: 1
      EVENTS: 1
      INFO: 1        # tells bellow whether the host runs Swarm
      SERVICES: 1    # Swarm only
      TASKS: 1       # Swarm only
    volumes:
      - /var/run/docker.sock:/var/run/docker.sock:ro
    read_only: true
    tmpfs:
      - /run
    networks:
      - docker-api

  bellow:
    image: ghcr.io/najeen182/bellow:0.7.1
    restart: unless-stopped
    environment:
      SLACK_BOT_TOKEN: ${SLACK_BOT_TOKEN}
      SMTP_PASSWORD: ${SMTP_PASSWORD}
      BELLOW_CONFIG: |
        server: prod-1
        docker_host: tcp://socket-proxy:2375
        slack:
          token_env: SLACK_BOT_TOKEN
          allowed_channels: [shop-deploys]
        email:
          host: smtp.example.com
          username: bellow@example.com
          password_env: SMTP_PASSWORD
          from: bellow@example.com
          allowed_domains: [example.com]
    read_only: true
    networks:
      - default
      - docker-api

networks:
  docker-api:
    internal: true
```

The config only says how to reach Slack, the mail server and any webhooks.
Which stacks are notified, and where, lives in their labels. Leave out what
you don't use.

Check the setup without waiting for a deploy:

```sh
docker compose exec bellow bellow test -slack shop-deploys -email you@example.com
```

That sends a sample message to each target and says what failed. `-webhook
ops` does the same for a webhook. Add
`-dry-run` to `run` to log messages instead of sending them.

The config can also be a file: mount it at `/etc/bellow/bellow.yml`, or pass
`-config`. `BELLOW_CONFIG` wins when it's set; setting both is an error.

[examples/compose](examples/compose) has the whole setup.

### Slack

bellow posts as a bot, so labels can pick any channel and the result can
replace the "deploying" message.

1. Create an app at https://api.slack.com/apps ("From scratch").
2. Under **OAuth & Permissions**, add the bot scope `chat:write`.
3. Install it to the workspace and copy the **Bot User OAuth Token**
   (`xoxb-...`).
4. Invite the bot to each channel a label names: `/invite @your-app`.

### Webhooks

For anything that isn't Slack or email, bellow can POST each update as JSON.
Name the webhook in the config and keep its URL in an environment variable
or a file, since URLs often carry a token:

```yaml
webhooks:
  ops:
    url_env: OPS_WEBHOOK_URL
    secret_env: OPS_WEBHOOK_SECRET
```

Labels then send to it by name, `bellow.webhook: ops`. A label can only
pick from the webhooks in the config, so whoever deploys a stack can't point
bellow at a URL of their own.

The URL must be `https`, and redirects are refused. Anything other than a
2xx answer counts as a failure and is tried again, three times in all. A
deploy of `shop` that fails posts:

```json
{
  "version": 1,
  "id": "shop@2026-12-06T14:02:11Z",
  "server": "prod-1",
  "project": "shop",
  "status": "degraded",
  "summary": "Degraded: shop · prod-1 · after 21s · api exited with code 1",
  "reason": "api exited with code 1",
  "timed_out": false,
  "started": "2026-12-06T14:02:11Z",
  "finished": "2026-12-06T14:02:32Z",
  "logs": "docker logs shop-api-1",
  "services": [
    {
      "name": "web",
      "from": "registry.example.com/shop/web:1.4.1",
      "to": "registry.example.com/shop/web:1.4.2",
      "phase": "ready",
      "state": "healthy",
      "redeploy": false
    },
    {
      "name": "api",
      "from": "registry.example.com/shop/api:1.4.1",
      "to": "registry.example.com/shop/api:1.4.2",
      "phase": "failed",
      "state": "exit 1",
      "redeploy": false
    }
  ]
}
```

Each update is a new request: a `progressing` one and then the result.
`id` is the same for both, so a receiver can match them up. `finished` is
left out while the rollout is still going, and `from` for a new service.
`version` goes up if the format changes in a way that breaks receivers.

Every request has an `X-Bellow-Timestamp` header with the Unix time it was
sent. With a secret set, `X-Bellow-Signature` is `sha256=` and the hex
HMAC-SHA256 of the timestamp, a `.`, and the raw body, keyed with the
secret. To check it, compute the same and compare in constant time, and
turn away timestamps more than a few minutes old so a captured request
can't be replayed later. In Python:

```python
expected = "sha256=" + hmac.new(secret, f"{timestamp}.".encode() + body, hashlib.sha256).hexdigest()
ok = hmac.compare_digest(expected, signature) and abs(time.time() - int(timestamp)) < 300
```

## Config

| Key | Default | Meaning |
|---|---|---|
| `server` | hostname | Name of this Docker host in messages. In a container the hostname is a container ID, so set it. |
| `docker_host` | `DOCKER_HOST`, then `unix:///var/run/docker.sock` | Docker API. `unix://`, `tcp://`, `http://` or `https://`. |
| `settle` | `30s` | How long a service without a health check must keep running to count as ready. |
| `progress_deadline` | `10m` | How long a rollout may take before it's reported as degraded. |
| `announce_after` | `10s` | When to send the `progressing` message. `0s` sends it straight away. |
| `log_level` | `info` | `debug`, `info`, `warn` or `error`. |
| `rate_limit.per_target` | `10` | Rollouts each Slack channel, email address or webhook hears about per `window`. A rollout's `progressing` message and its result count once. Over the limit, messages are skipped with a warning. |
| `rate_limit.window` | `1h` | |
| `slack.token_env` | | Environment variable holding the bot token. |
| `slack.token_file` | | File holding it, e.g. a Docker secret. |
| `slack.allowed_channels` | any | Channels labels may name, written the way labels write them (`deploys`, or an ID like `C0123456789`). Others are skipped with a warning. |
| `email.host` | required | SMTP server. |
| `email.port` | `587` | |
| `email.tls` | `starttls`, `tls` on port 465 | `starttls` refuses servers that don't offer it. `none` is only allowed without a login, for a relay on a private network. |
| `email.username` | | Leave out for a server that doesn't need a login. |
| `email.password_env`, `email.password_file` | | Required with `username`. |
| `email.from` | required | A plain address, no display name. |
| `email.allowed_domains` | any | Domains labels may send mail to, e.g. `[example.com]`. Exact match, so subdomains need their own entry. Others are skipped with a warning. |
| `webhooks.<name>.url_env`, `webhooks.<name>.url_file` | | Where the webhook's `https` URL is. The name is what `bellow.webhook` labels use: lowercase letters, digits, `-` and `_`. |
| `webhooks.<name>.secret_env`, `webhooks.<name>.secret_file` | | Key to [sign](#webhooks) requests with. Leave out to send them unsigned. |
| `projects.<name>.slack`, `projects.<name>.email`, `projects.<name>.webhook` | | Pins a compose project or Swarm stack to exact channels, addresses and webhooks. See [shared hosts](#shared-hosts). |

You need at least one of `slack`, `email` or `webhooks`. Tokens, passwords
and webhook URLs only come from environment variables or files, never from
the config itself, and they never show up in logs or errors. Unknown keys are an error, so a typo doesn't fall back to a
default.

### Shared hosts

bellow can't tell a real compose container from one that only carries
compose labels: anyone who can create a container can give it
`com.docker.compose.project: shop`, and its `bellow.*` labels then count
for `shop`. When several teams deploy to one host, pin each project to its
targets so a forged container can't add its own:

```yaml
projects:
  shop:
    slack: [shop-deploys]
    email: [team@example.com, oncall@example.com]
    webhook: [ops]
```

A listed project sends only to those targets, and only on the channels it
lists. Its labels still choose among them and set `.on`. Projects that
aren't listed follow `allowed_channels` and `allowed_domains` alone.

Slack shows times in each reader's own time zone. For emails, set `TZ`
(e.g. `Europe/Berlin`); the default is UTC.

## How it works

```mermaid
flowchart LR
  subgraph bellow
    stream[event stream] --> tracker[rollout tracker]
    tracker -->|progressing, healthy, degraded| dispatch[dispatcher<br/>labels, allow lists, rate limit]
  end
  docker[Docker Engine] -->|events, inspect| proxy[socket proxy<br/>read-only]
  proxy --> stream
  dispatch --> slack[Slack]
  dispatch --> smtp[SMTP server]
  dispatch --> hook[webhooks]
```

On start, bellow lists every compose container so it knows what's already
running. Then it follows Docker's events. When Compose creates a container
whose image or config hash differs from the last one for that service, a
rollout starts for the project. bellow follows the new containers until they
are ready or fail, then reads the project's labels and sends the result. If the event stream drops (Docker
restart, proxy restart), bellow reconnects and picks up where it left off.

Messages go out from a small queue in the background, with three tries each.
A channel that's down doesn't hold up the others.

## Limitations

- Only containers with Compose labels and Swarm services are watched,
  which includes Portainer stacks. Plain `docker run` containers are
  ignored, unless someone adds Compose labels to them by hand.
- Anyone who can create containers can make one claim to be part of any
  project. Pinning [projects](#shared-hosts) stops it from adding targets,
  but it can still start a fake rollout that goes to that project's real
  targets. Only the Docker access you hand out can prevent that.
- On Swarm, only updates of existing services are reported, not services
  created by a stack's first deploy. Run bellow on a manager node.
- Scaling a service up with `--scale` shows as a redeploy of that service.
- Crashes outside a rollout aren't reported. bellow follows deploys; it isn't
  a monitoring tool.
- A rollout that finishes while bellow is down is missed.
- The result replaces the `progressing` Slack message only if bellow posted
  it since it last started. Email always sends a new mail, and a webhook
  gets a new request.
- Anyone who can deploy a stack can point its labels at any channel the bot
  is in, or any address, unless `slack.allowed_channels` and
  `email.allowed_domains` say otherwise. Set them on shared hosts.
  Redeploying in a loop is capped by `rate_limit`.

## Planned

- Microsoft Teams and Google Chat
- The Git commit behind a deploy, for stacks Portainer deploys from Git

## License

MIT
