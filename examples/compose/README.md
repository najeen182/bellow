# bellow with a socket proxy

`docker-compose.yml` runs bellow, `app.yml` is a stack that asks for
notifications.

```sh
export SLACK_BOT_TOKEN=xoxb-...
export SMTP_PASSWORD=...
docker compose up -d
docker compose exec bellow bellow test -slack shop-deploys -email oncall@example.com

docker compose -p shop -f app.yml up -d   # deploy, then watch #shop-deploys
```

Change the image tag in `app.yml` and run the last line again for a second
rollout.

The proxy only answers `GET` requests for containers and events, and it sits
on an internal network that bellow alone can reach. bellow can see what's
running but can't start, stop or change anything.
