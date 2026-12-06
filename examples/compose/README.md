# bellow with a socket proxy

Run it next to your other stacks:

```sh
export SLACK_WEBHOOK_URL=https://hooks.slack.com/services/...
export SMTP_PASSWORD=...
docker compose up -d
docker compose exec bellow bellow test   # sends a sample message
```

The proxy only answers `GET` requests for containers and events, and it sits
on an internal network that bellow alone can reach. bellow can see what's
running but can't start, stop or change anything.

Then deploy anything with Compose (or redeploy a Portainer stack) and watch
the messages come in.
