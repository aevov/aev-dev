# AevQoin Phase 3 deploy runbook

Status: staged locally. Steps 1-4 are local and run without approval. Steps
5-8 write to shared systems (the Fly organization, the gateway Caddyfile, the
public site) and need the owner's explicit go-ahead per `qns-typebot-brief.md`.

What ships: the `aevovop` PocketBase server — chain node, wallet API,
explorer API — with the web wallet and block explorer served from `pb_public`
at the site root. Verified locally against a live node on port 8190
(commits d6eaa77, 05b4b2f, 394ae9b).

Artifacts:

- `aevovop/deploy/Dockerfile` — build context is the aev-dev repo root, because
  `aevovop/go.mod` replaces the aevip module with `..`. The legacy
  `aevovop/Dockerfile` and `docker-compose.yml` predate that directive and do
  not build.
- `fly.aevqoin.toml` (repo root) — Fly app `aevqoin-node`, modeled on the
  drive.q web app (`fly.web.toml.mut-bak`): no published ports, 6PN private
  IPv6, machines stay running.
- `.dockerignore` (repo root) — keeps `pb_data`, other lanes' trees and
  archives out of the build context.

## 1. Build the image locally

```sh
cd aev-dev
docker build -f aevovop/deploy/Dockerfile -t aevqoin-node:local .
```

## 2. Smoke-test the image

```sh
docker run -d --name aevqoin-smoke -p 18190:8090 aevqoin-node:local
sleep 3
curl -s http://127.0.0.1:18190/api/health
curl -s -o /dev/null -w '%{http_code}\n' http://127.0.0.1:18190/
curl -s -o /dev/null -w '%{http_code}\n' http://127.0.0.1:18190/explorer.html
curl -s http://127.0.0.1:18190/api/aevovop/chain/tip
docker rm -f aevqoin-smoke
```

Expected: health JSON 200; `/` and `/explorer.html` 200 (the static handler
serves pb_public); tip JSON with a height that rises over time (the node
produces blocks locally).

Verified 2026-12-18T01:07Z: image `aevqoin-node:local` (sha256
7e36fe418209, 53.5 MB) — health 200, `/` 200 10,396 B, `/explorer.html` 200
12,966 B, tip rose from height 0 with a 6 s interval, server logged
`http://[::]:8090` and `/proc/net/tcp6` shows `:::8090 LISTEN` (the dual-stack
bind the 6PN door needs). One limitation recorded: the aevip P2P listeners
bind 127.0.0.1 inside the container, so this image is a single-node deploy;
peer federation is a separate configuration change, not part of this runbook.

## 3. Verify through the door shape (optional, local)

The gateway reaches Fly machines over 6PN only, so a full door test needs
step 5 deployed. Locally, the closest check is that the image answers on
`[::]`: run with `-p 18190:8090` (IPv4 host mapping) — it answers, proving
the dual-stack bind.

## 4. Stage the gateway block (read-only until approved)

The door block for `/aevqoin.q` goes in the gateway Caddyfile
(`Caddyfile.frontdoor`, ahead of the other archive1 handles, in the position
the drive.q block occupies at :532 of `Caddyfile.candidate-labels`):

```
# ---- the AevQoin node: /aevqoin.q/<anything> on archive1.web5-q.com, over 6PN ----
@host_archive1_aevqoin_node {
    host archive1.web5-q.com
    path_regexp aevqoin_node_label ^/aevqoin\.q(/|$)
}
handle_path @host_archive1_aevqoin_node {
    header X-Q3-Orbital "q3-arch-01"
    header X-Q3-Aevqoin "aevqoin-node:8090"
    reverse_proxy http://aevqoin-node.internal:8090
}
```

Difference from the drive.q block, and why: drive.q uses `handle` with no
strip because the Next app is compiled with basePath /drive.q and expects the
label in the path. The AevQoin node serves pb_public and its API at root
paths, so the prefix is stripped here with `handle_path` — the app then sees
`/`, `/explorer.html` and `/api/aevovop/...` exactly as it does locally. No
app-side base-path baking is needed.

## 5. OWNER GATE — create the Fly app

```sh
fly apps create aevqoin-node --org <org>
```

First write to the Fly organization. Needs the owner's go-ahead.

## 6. OWNER GATE — deploy

```sh
cd aev-dev
fly deploy -c fly.aevqoin.toml
```

State note: `pb_data` lives on the machine's filesystem, which is ephemeral
across redeploy and machine replacement. For a durable chain state, attach a
volume before the first production deploy and mount it at `/app/pb_data`
(`fly volumes create aevqoin_data --size 1 -a aevqoin-node`, then a
`[[mounts]]` entry in fly.aevqoin.toml). A genesis-only node with a fresh
wallet database is also a valid first deploy; the choice is the owner's.

## 7. OWNER GATE — register the label

Apply the step-4 block to the live gateway Caddyfile and reload. This is a
write to the shared front door; it affects every label on archive1.web5-q.com
if the block is misplaced, so it lands with the owner watching the reload.

## 8. Verify through the door

```sh
curl -s https://archive1.web5-q.com/aevqoin.q/api/health
curl -s -o /dev/null -w '%{http_code}\n' https://archive1.web5-q.com/aevqoin.q/
curl -s -o /dev/null -w '%{http_code}\n' https://archive1.web5-q.com/aevqoin.q/explorer.html
curl -s https://archive1.web5-q.com/aevqoin.q/api/aevovop/chain/tip
```

Then open the wallet and explorer in a browser at those URLs. Money check:
the pages print counts of base units and AQ and emission progress against the
21,000,000 AQ cap — never a price per AQ. Capability claim: prototype depth,
not network.

Rollback: `fly releases undo -a aevqoin-node` reverts the app; removing the
gateway block and reloading reverts the label.

## 9. GitHub publish (separate owner gate)

The aev-dev working clone's origin is a local checkout that rejects pushes to
main. Publishing the session's commits to `https://github.com/aevov/aev-dev`
is a separate owner decision, not part of this deploy.