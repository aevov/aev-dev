# AevQoin Phase 3 deploy runbook

Status: deployed and verified 2026-12-18. Steps 1-4 are local and run without
approval. Steps 5-8 write to shared systems (the Fly organization, the gateway
Caddyfile, the public site) and ran under the owner's approval of 2026-12-17
("go ahead run them in order").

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

## 4. The gateway block (applied 2026-12-18T01:21:59Z)

The door block for `/aevqoin.q` was applied to the live Caddyfile on the
cr8-node3 machine (`/etc/caddy/Caddyfile`), in the position right after the
drive.q block. The applied form:

```
	@host_archive1_aevqoin_bare {
		host archive1.web5-q.com
		path /aevqoin.q
	}
	handle @host_archive1_aevqoin_bare {
		header Location "/aevqoin.q/"
		respond "" 308
	}
	@host_archive1_aevqoin_node {
		host archive1.web5-q.com
		path_regexp aevqoin_node_label ^/aevqoin\.q(/|$)
	}
	handle @host_archive1_aevqoin_node {
		uri strip_prefix /aevqoin.q
		header X-Q3-Orbital "q3-arch-01"
		header X-Q3-Aevqoin "aevqoin-node:8090"
		reverse_proxy http://aevqoin-node.internal:8090
	}
```

Two differences from the first draft, both measured:

- `handle_path @host_archive1_aevqoin_node` was rejected by `caddy adapt`
  ("path matcher must begin with '/', got @host_archive1_aevqoin_node"):
  `handle_path` takes a literal path matcher, which would drop the host
  scoping every other label block carries. The applied form uses `handle`
  with `uri strip_prefix` inside, keeping the host matcher.
- A bare `/aevqoin.q` ask is redirected 308 to `/aevqoin.q/` first, so the
  strip block always sees a path with a tail.

Difference from the drive.q block, and why: drive.q uses `handle` with no
strip because the Next app is compiled with basePath /drive.q and expects the
label in the path. The AevQoin node serves pb_public and its API at root
paths, so the prefix is stripped at the door — the app then sees `/`,
`/explorer.html` and `/api/aevovop/...` exactly as it does locally. No
app-side base-path baking is needed, but the frontend must use relative URLs
(see the 6f2b812 fix below): root-relative references resolve against the
origin root, so behind a prefix the browser never sends the label.

Apply mechanism (digest-guarded, same pattern as the drive.q application):
fetch the running file, verify its digest, back it up, splice the block with
awk after the drive.q handle's closing brace, require the spliced digest to
equal the locally `caddy adapt`-validated candidate, write, verify, update
`/etc/caddy/CADDYFILE_SHA256`, restart the door caddy from `/var/lib/cr8/door.pid`.
Running digest 012f5889ff49... → written cac7aea4fa23...; backup
`/etc/caddy/Caddyfile.bak-aevqoin-2026-12-18T01:21:59Z` (64,730 B); door pid
26184 → 30993.

## 5. DONE (owner-approved 2026-12-18) — create the Fly app

```sh
fly apps create aevqoin-node
```

Created under the personal org (Jesse Afolabi).

## 6. DONE (owner-approved 2026-12-18) — deploy

```sh
cd aev-dev
fly deploy -c fly.aevqoin.toml --remote-only
```

Deployed 2026-12-18T01:14Z, machine 286565d4a460e8 (iad). Fly created two
machines for HA; scaled to one (`fly scale count 1 --yes`) because the node
is stateful — each machine holds its own SQLite `pb_data` and the P2P
listeners are loopback-bound, so two machines would be two divergent chains
behind a round-robin proxy. Redeployed 2026-12-18T01:34Z with the
relative-URL frontend fix (6f2b812); image
`aevqoin-node:deployment-01MA3CF0BQM4XNHPAHM51ZEKP3`.

State note: `pb_data` lives on the machine's filesystem, which is ephemeral
across redeploy and machine replacement (confirmed: the 01:34Z redeploy reset
the chain to genesis and removed the wallet created before it). For durable
chain state, attach a volume (`fly volumes create aevqoin_data --size 1 -a
aevqoin-node`, then a `[[mounts]]` entry at `/app/pb_data`). A genesis-only
node with a fresh wallet database is the current deploy; the choice to add a
volume is the owner's.

## 7. DONE (2026-12-18T01:21:59Z) — register the label

The step-4 block is applied to the live door config; see the apply mechanism
and digests there.

## 8. DONE (2026-12-18T01:3xZ) — verify through the door

```sh
curl -s https://archive1.web5-q.com/aevqoin.q/api/health
curl -s -o /dev/null -w '%{http_code}\n' https://archive1.web5-q.com/aevqoin.q/
curl -s -o /dev/null -w '%{http_code}\n' https://archive1.web5-q.com/aevqoin.q/explorer.html
curl -s https://archive1.web5-q.com/aevqoin.q/api/aevovop/chain/tip
```

Measured: bare `/aevqoin.q` 308 → `/aevqoin.q/` 200 (wallet page, 10,396 B);
`/aevqoin.q/explorer.html` 200; `/aevqoin.q/assets/style.css` 200;
`/aevqoin.q/api/health` 200 with `x-q3-aevqoin: aevqoin-node:8090` and
`x-q3-orbital: q3-arch-01`; chain tip rising (height 152 minutes after first
deploy, 30 after the redeploy). Browser run through the door: wallet
generated (AEV4ab1585e48f168eec76b9c0a2470f6df65e2be16), funded 10 AQ through
the UI, AVAILABLE and TOTAL rendered 10.000000; explorer rendered tip 30 /
finalized 24 with the boundary at tip − 6; zero console errors beyond the
expected no-wallet 404 on a fresh node. `/drive.q/` probed unchanged (308,
the app's own canonical redirect). Money check: the pages print counts of
base units and AQ and emission progress against the 21,000,000 AQ cap —
never a price per AQ. Capability claim: prototype depth, not network.

Frontend fix required by this verification (6f2b812): the pages referenced
`/assets/...`, `/api/aevovop` and `/explorer.html` root-relative; behind the
prefix the browser resolved them against the origin root and the wallet page
rendered with an empty main. All references are now relative
(`assets/...`, `api/aevovop`, `index.html`, `explorer.html`), which resolves
against the page directory and works both at the root (local node) and under
the prefix.

Rollback: `fly releases undo -a aevqoin-node` reverts the app; restoring
`/etc/caddy/Caddyfile.bak-aevqoin-2026-12-18T01:21:59Z` and restarting the
door reverts the label.

End-to-end send through the door, 2026-12-18T07:33Z (the step the browser run
did not cover): registered a recipient wallet via `POST /wallets/create` with
a CLI-generated public key (address AEVea5074e0725b2310fae20c20d605069f16c1d61a),
then `POST /wallets/send` 2,500,000 base units from the node's custodial wallet
AEV4ab1585e48f168eec76b9c0a2470f6df65e2be16. Result: tx tx_43d04c3021c5fb02
status confirmed, fee 100,000 enforced server-side (the request passes 0;
`calculateFee` sets it), sender balance 10,000,000 → 7,400,000, recipient
0 → 2,500,000, mempool empty immediately after, history shows the confirmed
row. Two findings recorded from this run:

- The credit path requires a wallet row for the receiver: the first attempt
  (recipient unregistered) was stored with status failed and
  "failed to credit receiver: wallet not found", and the sender's balance was
  untouched. A send to an unregistered address fails cleanly rather than
  half-executing.
- A wallet-signed send confirms at the ledger level immediately and is not
  included in any block: blocks 3580-3600 all carry `tx_count` 0 while the
  tip ran 3589 → 3613. `SubmitWalletTransfer` verifies the signature and
  nonce, applies the balances via `ConfirmTransaction` and marks the tx
  confirmed; it does not enter the mempool or the block-inclusion path. The
  P2P gossip path is what carries wallet transactions into blocks (unit 7's
  integration test). The explorer therefore shows chain blocks without
  user sends; the wallet history is the ledger view. This is prototype-depth
  behavior consistent with the recorded acceptance criteria ("visible in
  balance"), not a regression introduced by the deploy.

## 9. DONE (2026-12-18) — GitHub publish

The aev-dev working clone's origin is a local checkout that rejects pushes to
main. Publishing went to `https://github.com/aevov/aev-dev` by URL under the
owner's approval: bdf3b68..6f2b812 (23 commits, all lane-owned, fast-forward
verified with `git merge-base --is-ancestor` against the fetched tip) plus the
record commits 2f664c3 and this one; read-back 2f664c3b4ac8 for the first
push.

## 10. Block-inclusion fix (2026-12-18) — landed, not redeployed

The wallet-send block-inclusion gap recorded in section 8 is fixed in commit
e599b72 ("Include confirmed wallet transfers in chain blocks"), published to
`https://github.com/aevov/aev-dev` (fast-forward 17c0bd3..e599b72, read-back
e599b727faacf05bc5346611c7008b372e68f1c1). This section names and supersedes
the section-8 sentence "is not included in any block"; the section-8 text is a
frozen deploy-verification record and is not rewritten.

The fix commits the ledger hash directly rather than re-signing as a p2p.Tx,
because the two signing domains are incompatible (`AEVQOIN_WALLET_TX_V1` over
from/to/amount/nonce/timestamp vs `AEVQOIN_P2P_TX_V1` over
from/to/amount/fee/nonce/memo). `p2p.Node` holds a ledger inclusion queue:
`AddLedgerTx` pushes a confirmed transfer's 32-byte hash with a mark callback;
`ProduceBlock` drains the queue into the block's `TxHashes` after the mempool
hashes, restores the queue on a build or append failure, and marks each entry
with the new height once the block is appended; `appendRemoteBlock` marks the
queue entries a peer's block carries. The rewards `TransactionManager` calls an
inclusion sink after confirmation, and `MarkTransactionIncluded` records the
carrying height on the transaction row (`block_height`). `RegisterCustomRoutes`
takes the chain node and wires the sink; `main.go` passes `chainService.Node()`
when the chain service is available. The wallet history table shows the block
height so the inclusion is visible in the UI.

`TestWalletSendIsIncludedInBlock` (cmd/aevqoin-wallet) boots a real node on a
reserved port, sends from the CLI keystore, polls the sender's history until the
transfer records a block height, then reads that block from the explorer API and
asserts its `tx_hashes` carry the transfer hash. A mutation read that disables
the queue drain fails the test (block 1's `tx_hashes` are empty). Build, vet and
the p2p, rewards, handlers and cmd test packages are green.

The fix is committed and published, but the live fly node `aevqoin-node` has NOT
been redeployed: that redeploy is owner-gated and not authorized. The deployed
node still runs the pre-fix image, so wallet sends there still show `tx_count` 0
in blocks until a redeploy lands e599b72. A redeploy also resets `pb_data`
(ephemeral across redeploys), so the chain returns to genesis and the wallets
and balances on the live node are removed unless a persistent volume is attached
first.

## 11. Redeploy of the block-inclusion fix (2026-12-18T08:3xZ) — done, door hanging

The owner authorized the redeploy ("Redeploy now", accepting the `pb_data`
reset). The fix at e599b72 was deployed to the live fly app.

Build and deploy:

```sh
cd aev-dev
docker build -f aevovop/deploy/Dockerfile -t aevqoin-node:local .   # local smoke
fly deploy -c fly.aevqoin.toml --remote-only                        # live
```

The local image (sha256 dfe22c31475a...) passed a full end-to-end check before
the deploy: a custodial wallet was generated, dev-funded 10 AQ, a CLI recipient
registered, 1.5 AQ sent, the transfer recorded `block_height` 13 within about
4 s, and block 13 carried the transfer hash with `tx_count` 1. The health JSON
200, `/` 200 (10,545 B — larger than the pre-fix 10,396 B because of the new
Block column) and `/explorer.html` 200 (12,972 B).

The remote deploy produced image
`aevqoin-node:deployment-01MA44BTRS5V3265PM7S2E6RH9` (17 MB); machine
286565d4a460e8 (iad) advanced to version 3, reached started state and passed
the fly machine checks.

Live verification, through `fly ssh console` (the door was hanging — see below):
the chain tip ran (height 62 then 84, `tx_count` 0 on the empty blocks), a
custodial wallet AEV7e69db2a61ca8e958bc5009b9ba8f454633bb5f6 was generated and
funded 10 AQ, recipient AEV33780a2cffcc3cdab358651c88ef23074775f2ed registered,
1.5 AQ sent (tx hash
7eeff68fd69e09018b6748bcf4831c762a91af0abbdb47f1aa8a78943167d7f0), and the
transfer recorded `block_height` 84 — block 84 carries that hash. The block
inclusion fix is live and working on the production machine.

Door outage observed during verification, not caused by this deploy: the door
host archive1.web5-q.com (152.53.168.39) answers ICMP and completes a TLS 1.3
handshake (certificate CN=archive1.web5-q.com), but every HTTP request then
hangs with no response — `/drive.q/` as well as `/aevqoin.q/`. TCP 443 is open;
the hang is after the handshake. Both labels are fly apps behind the door, so
the symptom points at the door's caddy or its 6PN path to fly, not at the
aevqoin machine, which fly ssh reaches and which serves correctly. The door was
not modified in this run; restoring it is a separate door-side action. The fix
is reachable through the door once the door stops hanging.

Rollback: `fly releases undo -a aevqoin-node` reverts to the pre-fix image
(deployment-01MA3CF0BQM4XNHPAHM51ZEKP3). The door rollback in section 8 is
unrelated and was not touched.

## 12. Phase 4 — API auth gate and persistent volume (2026-12-18, owner-approved)

The owner approved the Phase 4 plan ("go with your defaults, implement it",
then "finalize phase 4 asap"): a bearer-token gate on the spend-capable
endpoints and a persistent volume for the wallet database. Both are deployed
and verified on the live node.

### Auth gate

`internal/server/auth_middleware.go` adds `tokenGate` to the `/api/aevovop`
group in `RegisterCustomRoutes`. When env `AEVQOIN_API_TOKEN` is non-empty it
requires `Authorization: Bearer <token>` (constant-time compare) on the route
prefixes `wallets/custodial`, `wallets/send`, `wallets/transfer`,
`wallets/create`, `wallets/dev`, `validators` (every method, both the
registration route and the `validators/import` and `validators/export` transfer
routes added with the validator-set convergence work), and non-GET
`rewards`/`stakes`. Chain reads, balance, transaction history,
`transactions/:id` and the explorer stay public.
An unset or empty token leaves the gate off, so local development and the test
suite are unaffected. Unit tests in `auth_middleware_test.go` cover the off
case, missing/wrong/bare-token 401s, correct and lowercase-scheme 200s, and
the public-read pass-throughs.

Recorded, not fixed: the `analytics` prefix is not in `gatedPrefixes`, so
`POST /api/aevovop/analytics/record` (`internal/server/routes.go:142`) accepts a
write from anyone who reaches the node. Measured against the live door on
2026-12-18T21:13:09Z with a body that cannot bind, so no row is written either
way: `POST /api/aevovop/analytics/record` answers 400
`{"code":400,"message":"Invalid request.","data":{}}`, which is the handler's
bind failure and not the gate, while `POST /api/aevovop/wallets/send` on the
same request answers 401 `{"code":401,"message":"Missing or invalid API
token.","data":{}}`. The same read found `POST /api/aevovop/validators/import`
at 404, because the transfer routes were not deployed yet; they sit under a
gated prefix, so they answer 401 once the build carrying them is on the
machine.

Frontend: `pb_public/index.html` carries a "Node API token" card (password
input, Save/Clear); `pb_public/assets/app.js` stores the token in
localStorage under `aevqoin_api_token` and attaches the header in both fetch
wrappers. The token is never embedded in the served page. Browser-verified
against a local node with the token set: no token -> the 401 notice "The node
requires an API token..."; wrong token -> the same notice with the field
prefilled; Save (JS-dispatched click) -> "Token saved in this browser.";
correct token -> the API answers and the page shows "No wallet on this node
yet."

Local curl verification with `AEVQOIN_API_TOKEN` set: `POST /wallets/send`
401 without and with a wrong token, 400 with the correct one (gate passed; the
fresh node had no custodial wallet); `GET /wallets/custodial` 401 without, 404
with; `GET /chain/tip` 200; balance read 404 (reachable); `POST
/rewards/calculate` 401; `GET /rewards/history/:nodeID` reachable.

### Token handling

The token is a 64-hex-char random value set via `fly secrets set
AEVQOIN_API_TOKEN=...` on app `aevqoin-node`. The canonical copy lives at
`/home/baba/Documents/Qoder/2026-12-17/67fcb325/aevqoin-api-token.txt`
(mode 600), outside the repo. It was rotated once on 2026-12-18 because
`fly ssh console` echoes the received command lines into the session
transcript, so a token passed through ssh for verification lands in the
session log; the file is re-generated and the secret re-set whenever that
matters. Rotation is `openssl rand -hex 32` into the file, `fly secrets set`,
then a machine restart to pick the new value up.

### Persistent volume

Volume `aevqoin_data` (1 GB, iad, encrypted, `vol_vld516125modmxm4`) created
with `fly volumes create aevqoin_data --size 1 -a aevqoin-node --region iad
--yes`.

The first attempt wrote the mount as `[[services.mounts]]` with `mount_point`
inside `[[services]]`. The deploy accepted the config, rebuilt the image and
started, but no mount was applied: `fly volumes list` showed the volume
unattached and a machine restart reset both the wallet (404) and the chain
(height 1). The fly.toml form is a top-level `[[mounts]]` array with `source`
and `destination` (docs.fly.io/reference/configuration; the volumes quick
start shows `[mounts] source = "myapp_data" destination = "/data"`). After the
correction the deploy created machine `784e2930f11668` with the volume
attached (the old machine `286565d4a460e8` was replaced; the trailing "lease
not found" on lease clearing is benign).

### Persistence proof

Custodial wallet `AEVc4a838071d8ee911441ca1aa3a6c884622447113` generated on
the volume-attached machine and funded 10 AQ (10,000,000 base units) through
the token-gated `dev/fund`. After two machine restarts (one for the mount
test, one for the token rotation) the balance still reads 10,000,000 with
`last_updated` unchanged at 2026-12-18T11:28:54.393Z, and
`GET /wallets/custodial` with the token returns the same address. The wallet
database survives restarts now; before the volume it did not.

Limitation recorded, not fixed: `chain.Chain` is in-memory
(`internal/chain/chain.go:10` states it). Block history resets to genesis on
every restart — the tip read right after a restart shows a fresh chain
(finalized height -5 at height 1). The volume persists the wallet and ledger
database, not the block history. Persisting the chain is a separate change.

### Live gate verification on the deployed machine

On `784e2930f11668` via `fly ssh console` (busybox wget): `POST
/wallets/send` without a token -> 401; with the token -> the gate passes (400
on an empty body, i.e. handler-level validation); `GET /wallets/custodial`
with the token -> 200 with the persisted wallet; `GET /chain/tip` and the
balance read are public. The 401 body is the PocketBase-shaped
`{"code":401,"message":"Missing or invalid API token.","data":{}}`.

Money check: the UI prints base-unit counts and AQ amounts only; no surface
carries a price per AQ.

Door state during this work (measured, not assumed): the door was hanging for
every label at the start of the session (section 11) and recovered partway
through it, slowly. The root `https://archive1.web5-q.com/` answered 200
immediately; `/aevqoin.q/api/health` needed a 60 s timeout where 15 s probes
had timed out, and `/drive.q/api/empress/ping` still read 000 at 15 s from
this host while another lane's board row at 11:24:55Z recorded it 200 — the
door's 6PN path to fly is slow or intermittent, which is door-side and was not
introduced or changed by this deploy. Through-door verification with generous
timeouts then passed in full: `/aevqoin.q/` 200 at 12,014 B (the wallet page
now carries the token card; section 8 measured 10,396 B before it),
`/aevqoin.q/explorer.html` 200 at 12,972 B, `/aevqoin.q/api/aevovop/chain/tip`
200 with finalized height 46, health headers `x-q3-aevqoin: aevqoin-node:8090`
and `x-q3-orbital: q3-arch-01`, `POST /aevqoin.q/api/aevovop/wallets/send`
401 without a token and 400 "To and a positive amount_base are required." with
the token (gate passed, handler validation reached). The auth gate therefore
applies through the door exactly as it does on the machine.

Rollback: `fly releases undo -a aevqoin-node` reverts the app release; deleting
the `[[mounts]]` block from `fly.aevqoin.toml` and redeploying returns pb_data
to ephemeral; `fly secrets` has no read-back, so a lost token means generating
a new one and re-setting it.

## 13. Phase 5 — chain persistence across restarts (2026-12-18, owner-approved)

The owner approved the Phase 5 plan ("start phase 5 chain persistence", then
"go ahead implement it"). Blocks are now written to the database before the
in-memory chain advances, a restart replays the stored rows through the same
validation the producer applies, and confirmed wallet transfers without an
inclusion height are re-queued onto the next block. Commit `c879089`
("Persist the AevQoin chain across restarts"), pushed to
https://github.com/aevov/aev-dev main as
`c879089c906d5ec4da01e9a272b08713135d51be`.

### What the code adds

`migrations/1700000008_chain_blocks.go` creates the `chain_blocks`
collection: `height` and `hash` as unique indexed columns, the whole block as
JSON in `block`, and nil rules on every operation so no REST surface can read
or write it. PocketBase v0.22 does not enforce the unique flag on the
`dao.SaveRecord` path (measured: a second row at the same height saved
without error), so `internal/chainstore` checks height existence before every
write and refuses a duplicate.

`internal/chain` gains the `BlockStore` interface (Append, LoadAll) and
`Chain.UseStore`: replay loads every row, refuses a set that does not start at
height 0 or that breaks a height, parent or timestamp link, recovers genesis
time from the height-0 row so cadence reads identically after a restart, and
leaves the chain at genesis if any row fails validation. `Chain.Append`
persists first and advances memory second; a store failure refuses the block
with memory untouched. `internal/server` and `main.go` attach the store in the
chain-service hook before `node.Start()`, which runs after the migrations
(apis/serve.go:66 applies them before the OnBeforeServe trigger at line 170),
so the collection exists when the store loads.

The wallet inclusion queue is in-memory, so a restart loses it.
`RewardsHandlers.RequeueUnincludedTransfers` re-queues every confirmed
transfer whose `block_height` is 0 or null at startup; the next produced block
carries the hash and `MarkTransactionIncluded` writes the height back.

### Tests

Nine tests in `internal/chain/store_test.go` cover replay identity,
write-ahead ordering, store-failure refusal, and rejection of a corrupt row,
a set not starting at height 0, and a height skip. Three tests in
`internal/chainstore/pocketbase_test.go` run the store and a full chain replay
against a temporary PocketBase database with the real migrations. Three tests
in `internal/handlers/requeue_test.go` cover the selection query, the
re-queue-carry-mark loop, and the nil-node no-op. Full suite green:
`go test ./...` with `GOTOOLCHAIN=local GOPROXY=off`.

A local restart run in `scratch-phase5/` (outside the repo): one process
produced blocks to height 27 with every block persisted, was stopped, and a
fresh process replayed the rows and served tip 27 with finalized 21; blocks 2
and 3 fetched before and after the restart were byte-identical; production
continued from the replayed chain to height 30 with 31 rows stored. A first
attempt at this run measured a false restart: the kill hit the nohup wrapper
pid while the server process lived on, and the second process exited on
"address already in use", so the "restarted" node was the original one. The
redo killed the server pid and re-ran.

### Live deploy and verification

Deployed 2026-12-18 around 14:17Z with `fly deploy -c fly.aevqoin.toml
--remote-only`; machine `784e2930f11668` reached started state and smoke
checks passed. Before the deploy a test wallet was created on the node
(`AEV4e8b5fe6cc180446d98fbba2c393f1e6643e0172`) and funded with 10,000,000
base units through the gated dev-fund endpoint; the API token reached the
machine through ssh stdin into `/app/.p5tok` and both temporary files were
removed after the check, so no command line in the transcript carries the
token.

The migration ran on the live volume: `1700000008_chain_blocks` and the
collection name appear in `data.db-wal` after the deploy. The chain the node
ran before this deploy was in-memory only, so this deploy starts a new chain
at genesis by design; persistence begins with this deploy.

Machine restart at 14:19Z: the tip before the restart was height 6 with hash
`78823012078783cf0b696a348b9093344cb8024c63d9c31d45ea19d5a1e24ffb` and
timestamp 14:18:53Z. After the restart the tip was height 14 with finalized
8, block 6 returned the same hash and the same 14:18:53Z timestamp, and the
test wallet balance was still 10,000,000 base units. A chain rebuilt from a
fresh genesis could not reproduce a block 6 timestamped before the restart,
so the read shows replay, not re-production.

Money check: the explorer and wallet pages and the chain API carry unit
counts, balances and per-block emission only; every price-related string in
`pb_public` is a statement that no price per AQ is shown.

### Known bounds

Replay loads every stored block into memory at startup: about 14,400 blocks a
day at the 6-second cadence and about 10-15 MB of JSON a day. The 1 GB volume
holds months; an on-demand `Get` that reads one row is a later step. The
producer address is generated per start when `AEVQOIN_PRODUCER_ADDRESS` is
unset, so blocks produced before and after a restart carry different
addresses; the chain validates the address format only, which predates this
phase and is unchanged by it.

### Rollback

Remove the store wiring in `main.go` (the `chainstore.NewPocketBaseStore`
lines). The collection is additive: rows stay in the database unused and the
node runs ledger-only with an in-memory chain, the state before this phase.

## 14. Phase 6 — validator runtime (2026-12-18, owner-approved)

The owner approved the Phase 6 plan ("proceed to phase 6", then "implement
it"). Blocks now carry signed validator approvals. Commit `a0aa804`
("Add the AevQoin validator runtime: keys, registry, votes"), pushed to
https://github.com/aevov/aev-dev main as
`a0aa804d544ac0879a080b6d14d1660072535832`, read back with `git ls-remote`.

### What the code adds

`migrations/1700000009_validator_keys.go` creates the `validator_keys`
collection. `internal/validatorstore` holds one BIP-340 keypair per validator
as a 0600 JSON file under `AEVQOIN_VALIDATOR_KEYSTORE_DIR` (default
`pb_data/validators`, resolved against the process working directory), with
the validator id derived as `val_` plus the first 32 hex characters of the
sha256 of the public key. The secret stays in the file: `Register` returns
public material only, and the handler test reads the response body and fails if
it carries the secret value or the word "secret".

`internal/validators` builds the validator set by reading `validator_keys`
intersected with the active stakes (`wallet_address = {:addr} && unstaked_at =
'' && slashed = false`) and the `neurosymbolic_nodes` row that supplies
reputation and online status. Eligibility applies registered, online,
reputation at or above 30, and stake at or above the minimum, in that order,
and names the first part that fails. Quorum is `(2n)/3 + 1`, so three
validators need three approvals.

`chain.AddVotes(hash, votes)` verifies every vote with `VerifyVote` and refuses
a validator id the registry does not hold. The block digest excludes votes, so
attaching them does not change the block hash, and the call replaces the
height entry with a copy so a held pointer stays immutable. `BlockStore` gains
`UpdateVotes(height, votes)`, which `PocketBaseStore` writes ahead of the
memory update, so approvals are in the database before the block that carries
them is readable.

On the wire, `MsgVote` carries one vote over a named block hash. The producing
node casts one approve vote per key it holds that the registry admits. A vote
that arrives before its block is held behind a bounded wait and attached when
the block appends. A block whose producer sits outside the selected set is
refused before it touches the chain and carries a reject vote; that is the only
path that produces `VoteReject`. With an empty registry every one of these
paths is inert, which is why the pre-phase suite passes untouched.

The block detail carries `votes`, `approval_count`, `quorum` and
`quorum_reached`, and `GET /api/aevovop/chain/validators` lists the registered
set with reputation, stake, online state and the eligibility reason. Finality
stays depth-based at tip minus 6; approvals are reported, not substituted for
it.

### Deviations from the plan

Keystore files instead of a database column. The plan put the voting key in the
`validator_keys` collection. The implementation writes the key to a 0600 file
under the data directory and keeps only the public key and the derived id in
the database. The reason is that the custodial wallet already uses file
custody, and a column would place three voting secrets in the database the REST
surface reads. The keystore directory sits on the `aevqoin_data` volume, so the
keys survive a restart, and `fly.aevqoin.toml` now sets
`AEVQOIN_VALIDATOR_KEYSTORE_DIR = '/app/pb_data/validators'` so the path does
not depend on the process working directory.

`validator_keys` is the authoritative set. The plan read the network registry
for the validator set. `network.Registry.generateNodeID` derives a node id from
the clock, so a node id written there is not reproducible from a key. The
registry reads `validator_keys` for identity and reads `neurosymbolic_nodes`
only for reputation and status; `Register` writes both rows.

A registration endpoint was added. The plan did not name one.
`POST /api/aevovop/validators/register` generates the key on the node and
writes the three rows. It sits behind the token gate, and `gatedPrefixes`
carries `/api/aevovop/validators`. A nil keystore store disables the route
rather than letting it pick a directory of its own.

Two gossip delivery fixes were needed to reach three approvals. The wire block
originally left the producer's own vote off it, because the vote attaches after
the block was read, so `ProduceBlock` re-reads the chain entry after
`castVote`. And a vote that arrived before its block was refused and dropped,
so a bounded hold keeps it and `flushPendingVotes` attaches it when the block
appends.

The race fix routes reads through locked readers. `Node.Chain()` returns the
raw `*chain.Chain` with no lock, and reading `byHeight` from a test goroutine
while `AddVotes` wrote it under `chainMu` is a data race that `-race`
reported. Every test read now goes through `Node.BlockAtHeight`, `TipBlock`,
`TipAndFinalized` or `TipHeight`.

### Tests

Twenty-three tests over six files, all green with
`GOTOOLCHAIN=local GOPROXY=off`. `internal/validators/registry_test.go`
(6): eligibility requires every condition, a validator without a network node
is refused, Select and Quorum, AuthorizeVote refuses a foreign and an
ineligible vote, ProducerAllowed is open with no validators, Create refuses a
duplicate identity. `internal/chain/votes_test.go` (7): refuses an
unauthenticated vote, refuses a missing height, keeps one vote per validator,
persists and survives replay, replay rejects a tampered vote row, refuses when
the store fails, replaces the tip pointer. `internal/chainstore/votes_test.go`
(4): UpdateVotes round trip, refuses a missing height, refuses a hash mismatch,
and a chain whose AddVotes survives a PocketBase replay.
`internal/p2p/voting_test.go` (3): three nodes reach three verified approvals
at heights 1..7 on all three with finality still depth-based, gossip refuses a
foreign vote and a vote for an unknown block, and a producer outside the
eligible set is refused. `internal/handlers/validator_handlers_test.go` (2) and
`internal/server/validator_routes_test.go` (1) cover registration and the gate.
`internal/p2p` is clean under `-race`.

Five mutations were run, each with the digest of the file recorded before and
after and the restore verified by `sha256sum -c` and `diff -q`: the gate prefix
(one row fails, reading 201 where 401 is required), the eligibility filter (one
row fails, `eligible_count` reading 4), the `VerifyVote` gate in `AddVotes`,
`VerifyAllVotes` in `validateHeader`, and the `UpdateVotes` row rewrite in
`PocketBaseStore`.

### Live deploy and verification

Deployed 2026-12-18 in the window between the 15:45:07Z board read and the
15:50:13Z first registration, with `fly deploy -c fly.aevqoin.toml
--remote-only`: image `deployment-01MA4X8BGJGP3WDSEEGG03VSR0`, machine
`784e2930f11668` reached started state and smoke checks passed. The reads ran
inside the machine with busybox wget, because the image carries neither curl nor
jq. The API token was read from the machine environment inside the script, so no
command line in any transcript carries its value, and the three scripts were
removed from `/app` after the run.

Reads, in order:

- `POST /validators/register` with no token: `401 Unauthorized`.
- Three registrations, each returning a `validator_id`, a `public_key`, a
  `wallet_address` and `eligible` false with the reason "active stake 0 base
  units is below the minimum 100000000", which is the state before the stake.
- Each wallet funded 200000000 base units and staked 100000000 with
  `lock_days` 30. The stake rows returned ids `stake_d718c4cdd02d39fc`,
  `stake_bc64b3f1ca17687c` and `stake_c4166384a3417b00`, each with
  `locked_until` 2027-01-17.
- `GET /chain/validators`: `validator_count` 3, `eligible_count` 3, `quorum` 3,
  `selected` the three ids, `min_stake` 100000000 with `min_stake_aev`
  "100.000000", `min_reputation` 30, `finality_depth` 6, and neither `note`
  nor `quorum_error` present.
- `/app/pb_data/validators` holds three 271-byte files at mode 0600.
- Block 918, hash
  `a384423d6f974d496df70aa7b86fb9590042419d15c3d7ad3bd75d8acc1909fc`,
  timestamp 2026-12-18T15:50:19Z, carries three approve votes each `verified`
  true, with `approval_count` 3, `quorum` 3 and `quorum_reached` true.

Machine restart at 15:50:42Z. After it the tip read 928 with finalized 922;
block 918 returned the same hash, the same 15:50:19Z timestamp and the same
pre-restart producer address `AEVbbc9c7fc17a02f4343ee06012e21ffe2dcb1cca9`
with the same three verified votes; the validator set and the three keystore
files were unchanged; the Phase 5 test wallet
`AEV4e8b5fe6cc180446d98fbba2c393f1e6643e0172` still read 10,000,000 base units
with `last_updated` unchanged at 2026-12-18T14:16:38.709Z; and block 928,
produced after the restart, carried three verified approvals. A chain rebuilt
from genesis could not reproduce a block 918 timestamped before the restart, so
the read shows replay rather than re-production.

Money check: the pattern `price|usd|dollar|worth|exchange|value per|rate per`
and a bracketed dollar sign fired on 3 of 3 control lines, and matched 0 of the
wallet page, the tip, the validator set, block 918 and the balance read. The
explorer page matched 2 lines, both statements that no price per AQ is shown:
line 48 "Issuance is a count of AQ base units against the fixed cap. No price
per AQ is shown." and line 175 "Counts of units, never a price." The dollar
sign was written as `[$]` because an earlier read of the same check used `\$`
inside nested quotes, which reached grep as an end-of-line anchor and matched
every line of both pages.

The producer address after the restart is
`AEVded5f9dc5b4507ed495be1c8756837895facb7bb`, a different generated address,
which is the bound section 13 already records. It is not one of the three
validator addresses. The producer-admission refusal in `appendRemoteBlock`
applies to blocks received from peers, and this node has no peers, so its own
blocks are appended and voted on regardless.

### Door state during this work

`archive1.web5-q.com` answered 520 at 15:44Z and again at 15:52:32Z on the
root, on `/aevqoin.q/api/health` and on `/aevqoin.q/api/aevovop/chain/tip`,
each after about 15 s. The 520 body is QUIC.cloud's "The QUIC.cloud server
NA-US-IAD-32 was not able to connect to the site's origin server." Another
lane's board row already records the same host answering 520 with cr8-node3
reading `services: null` and `AppURL: ""`. This lane did not touch the door.
Every read above ran inside the machine over loopback, and the node's own
production is not in question: the tip read 937 at 15:52:18Z. Through-door
verification of `/aevqoin.q/` stays blocked until the door-side condition is
resolved by its owner.

### Known bounds

One machine holds three validator keys, so the live run is one process casting
three votes and is not three independent machines. Genuine cross-node voting is
graded by the three-node test in `internal/p2p/voting_test.go`.

Finality stays depth-based. Approvals appear on the block detail and on the
validator surface; they do not advance finality and are not a substitute for
it.

The producer address is generated per start and is not a registered validator's
address, so a multi-node set would refuse this node's blocks at the
producer-admission check. Setting `AEVQOIN_PRODUCER_ADDRESS` to a registered
validator's address is the step a federation needs, and the address cannot be
pinned in `fly.aevqoin.toml` before registration because registration generates
it.

Replay loads every stored block at startup. At height 937 that is well inside
the 1 GB volume; the on-demand read is a later step.

Not in this phase: the reward-runtime schema defect, multi-machine federation,
on-demand `Get` and pruning, vote-driven finality, and a stake-weighted
reputation curve.

### Rollback

The `validator_keys` collection is additive: rows stay in the database unused.
Removing the `UseVoting` wiring in `main.go` and the `validatorstore` wiring
returns the node to producing blocks with no votes, and an empty registry
leaves every vote path inert. The keystore files can be deleted and the node
runs without them; a validator whose file is gone simply casts no vote.

## 15. Reward runtime against the published schema (2026-12-18, owner-approved)

Section 14 closed by naming the reward-runtime schema defect as not in that
phase. The owner took it up: "continue", then "go with the distributor/
calculator rewrite" after this lane recommended it, then "go ahead" on the plan
that follows. Two commits, both pushed to https://github.com/aevov/aev-dev
main: `af816040006680346d20157fb432a6654896c53d` ("Add the base-unit columns
reward_distributions was missing") and
`e36fa4b302095a9adc528b0e4f2a8e8a767cdd66` ("Read the reward runtime against
the schema the node publishes").

### The defect, measured before the fix

Three separate breaks, each read against the live database and not inferred.

The calculator read a collection named `network_nodes`. No migration ever
created it; the registry collection is `neurosymbolic_nodes`, published by
`1700000000_initial_collections.go:261`. PocketBase's `FindFirstRecordByFilter`
resolves the filter against the collection schema before any SQL runs, so a
name the database does not hold returns `invalid or empty filter expression`.
Every calculation came back `eligible: false` with a reason naming a collection
that does not exist, and the characterization test in `internal/rewards`
recorded that read before any code changed.

The distributor keyed rewards on `reward_id`. That is not a column of
`reward_distributions`. `Record.Set` stores any key, but `ColumnValueMap`
(`models/record.go:491-512`) exports only schema fields, so a key outside the
schema is dropped on write with no validation and `Dao.SaveRecord`
(`daos/record.go:586-610`) never checks a base collection. The row was written
and then could not be found by the id the response carried.

`reward_distributions` held neither the base-unit columns the runtime writes
nor the status the pending reads select on. A row written with `node_id`,
`amount`, `base_amount`, `bonus_amount`, `multiplier`, `currency`,
`calculated_at`, `distributed_at` and `transaction_id` kept none of them.

### What the code adds

`migrations/1700000010_reward_distributions_base_units.go` adds those nine
fields when `GetFieldByName` returns nil, widens the `reward_type` select to
the union of the six values the published schema holds and the five the runtime
writes, and calls `SaveCollection`. Down removes the nine fields by id and
restores the six values. Additive rather than a rename or a drop because
`amount_aev` and `recipient_node` stay in the published schema, and a
`DROP COLUMN` on a relation column can fail when an index references it, which
would stop the deploy. No row is converted: `ConvertAmountsToBaseUnits` in
`internal/rewards/amount.go` already multiplies the amount columns, and rows
written after that migration hold base units.

`internal/rewards/calculator.go` reads the registry row once and carries both
readings the calculation needs. A node with no row is a refusal that names the
missing row, `no network registry node <id>: sql: no rows in result set`, not a
node invented at a default reputation. Status must be `online`; a refusal names
both the status the row holds and the status the rule wants, so a refusal that
covers every node cannot read as one that names a single status. Stakes are read
with `unstaked_at = '' && slashed = false`, because `SlashStake` reduces the
amount and leaves `UnstakedAt` nil, so the unstaked filter alone would pay a
rate on an amount that was taken. `getLastReward` sorts `-calculated_at`, which
is what makes "most recent" a reading rather than whichever row the database
hands back first. Writes use `distribution_id` as the key and `status` pending,
with the factors in `metadata`. `getNodeReputation` and `isNodeSuspended` are
gone.

`internal/rewards/distributor.go` keys every read and write on
`distribution_id`, drives state from the `status` column with `distributed_at`
as the timestamp, and reads history on `node_id` plus the `distributed_at`
range sorted `-distributed_at`. A reward whose amount is not positive is
refused. A credit that lands and a row that cannot be marked counts as a
failure and reports the money already moved, because a later distribution would
credit the wallet a second time.

`internal/rewards/record.go` holds the helpers both files share. `dbTime`
formats UTC RFC3339 because the date column stores text and every read orders
or ranges on that string, so a stored value and a comparison value must share
layout and offset; a local-offset stored value would sort against a differently
offset comparison. `recordToReward` decodes a row and `rewardMetadataJSON`
marshals the factors and the request metadata.

The published API JSON is unchanged: `Reward` carries no `Status` field, and
`recipient_node` and `amount_aev` are not written, with `amount_aev` pinned at 0
by an assertion in two tests so the redundancy is graded rather than described.

### Tests

`internal/rewards/rewards_test.go` is in package `rewards_test` because
`migrations/1700000005_base_units.go` imports `internal/rewards`, so an internal
test package would close an import cycle. Twelve tests cover the migration's
columns and the widened select list, a calculation for an online node at
reputation 80 with and without a stake, a slashed stake earning no bonus, a
refusal that names a non-online status, a cooldown measured against the most
recent row, a distribution that credits the wallet and marks the row, a
distribution that refuses a non-positive amount, and a distribution with nothing
pending. `internal/server/rewards_routes_test.go` registers the four reward
routes under `tokenGate()` and reads 401 without a token, then calculate,
distribute, a second distribute counting nothing, and a public history read.

The full suite is green under `-race`: `go test -race ./...` returns rc 0 with 13
packages `ok`, recorded in `build/reward-fix/deploy-race-full.log`.

Five mutation reads, each recorded in `build/reward-fix/mutation-reads.sh` with
the digest of the file before and after and the restore verified by digest. Each
produces an assertion failure and not a compile error: the registry collection
name (`TestCalculateRewardsARegisteredNode` fails reading "no network registry
node"), the slashed filter (`TestSlashedStakeAddsNoBonus` fails reading 15750000
where 15000000 is required), the cooldown sort
(`TestCooldownReadsTheMostRecentReward` fails allowing a calculation inside the
window), an uncounted distribution failure
(`TestDistributeRefusesANonPositiveAmount` fails reading failed = 0), and a mark
that writes no status (`TestDistributeCreditsTheWalletAndMarksTheRow` fails
reading status "pending").

The plan's fourth mutation, "ignore the mark error", is not gradeable: no test
can make `markDistributed` fail without a fault-injection seam, and adding one
would be more machinery than the gap warrants. It is recorded here as a known
gap rather than dropped silently.

### Live deploy and verification

`fly deploy -c fly.aevqoin.toml --remote-only` from the `e36fa4b` tree: image
`deployment-01MA51WRTTEQFC5P2REVHQ7J7T`, machine `784e2930f11668` reached
started state and smoke checks passed. The chain carried across the redeploy:
the tip read 1718 with finalized 1712 at 17:10:29Z and 2026 with finalized 2020
at 17:41:17Z, and the validator rows written at 15:50:13Z plus the wallet's
`last_updated` of 15:50:13.609Z were still present after it.

The reads ran inside the machine, because the image carries busybox wget only.
`fly ssh console -C` splits its command on whitespace and execs without a shell,
so `;`, `|` and `>` arrive as literal arguments; the scripts were pushed as
`sh -c "echo <base64> | base64 -d > /tmp/<name>.sh"` and read back by digest
(`6ceecdd475b049820a4bd2b5161cf1080f4573673e4f4db2ccf7edc431116e10` for
`live-reward-check.sh`, `e89259bc5865d04d56ec273f5a1802dc30b745cd1ff893790815498845e2aa21`
for `live-money-check.sh`). The API token was read from the machine environment
inside the script, so no command line in any transcript carries its value.

Reads, in order, all against node
`val_bfecb5e41878dd9a4afaac1a0fb58e48` and wallet
`AEVac1c4894378672674df1caacb94c8e3d11c9cd79`:

- Control, a node with no registry row: `eligible` false with the reason
  "no network registry node node-live-check-absent: sql: no rows in result set".
- Control, `POST /rewards/calculate` with no token: refused, the request never
  reaching the handler.
- `POST /rewards/calculate` with type `validation`: `eligible` true,
  `reward_eac3773b85b8cdf7`, `base_amount` 10000000, `bonus_amount` 100000,
  `amount` 10100000, `multiplier` 1, factors reputation 1 and stake_bonus 0.01.
  The rates follow from the state: reputation 50 sits in the 40-79 band, and the
  node holds one unslashed stake of 100000000 base units, which reaches the
  minimum stake and earns `(100/1000) * 0.1`.
- `POST /rewards/distribute` on that id: `total_rewards` 1,
  `successful_rewards` 1, `failed_rewards` 0, `total_amount` 10100000, and one
  confirmed transaction `tx_3c009f4989f9df0f` with hash
  `2296fda7a70d67b96098560a660e0f2d785562a4193b80a415718a5c9d42e130`.
- Wallet balance 200000000 before and 210100000 after, `available_balance`
  100000000 before and 110100000 after, so the credit is exactly the amount the
  distribution reported.
- The same id distributed again: `total_rewards` 0, `successful_rewards` 0,
  `total_amount` 0 and an empty `transactions` array. The row left pending, so
  the credit cannot be repeated.
- `GET /rewards/history/<node>`: `reward_count` 1, `total_rewards` 10100000,
  `rewards_by_type` `{"validation":10100000}`, and `last_reward` carrying
  `transaction_id` `tx_3c009f4989f9df0f`.

The run leaves one distributed reward row, one confirmed transaction and a
wallet credited 10100000 base units on the live node. That is a state change on
`aevqoin-node`, which is this lane's machine, and not on the door.

Money check: the pattern
`price|usd|dollar|worth|exchange|value per|rate per` and a bracketed dollar sign
fired on 3 of 3 control lines and on 0 of a negative control line, and matched 0
of the wallet page, the tip, the validator set, the node list, the balance read,
the reward history read and the stake read. The explorer page matched the same 2
lines section 14 recorded, both statements that no price per AQ is shown. The
dollar sign is written as `[$]` because an earlier read of the same check used
`\$` inside nested quotes, which reached grep as an end-of-line anchor.

`factors.stake_bonus` prints as `0.010000000000000002` in the JSON. That is the
float64 representation of the rate; the stored amounts are integers, because
`ScaleRound` rounds each application to the nearest base unit.

### Known bounds

`internal/analytics/collector.go` reads `network_nodes` at :156 and :537 and
stays broken. It is outside this unit and was recorded, not fixed. Its reward
total starts working once the columns exist, but its node reads still name a
collection the database does not hold.

`GET /api/aevovop/network/nodes` with no `filter` parameter returns 400, because
the handler passes the empty string to `FindRecordsByFilter` and the DAO refuses
an empty filter expression. Pre-existing and outside this unit; the reads above
pass a non-empty filter.

The mark-failure path has no test, for the reason recorded under Tests.

Vote-driven finality, multi-machine federation, on-demand block reads and a
stake-weighted reputation curve remain the bounds section 14 records.

### Rollback

The migration is additive and its Down removes the nine fields and restores the
six `reward_type` values. The runtime before the rewrite is recoverable from the
parent of `af81604`. A rollback leaves the one distributed row and the one
confirmed transaction in the database; they are rows, not schema.

## 16. Analytics getters against the state the node writes (2026-12-18, owner-approved)

Section 15 closed by naming the analytics collector as broken and outside that
unit. The owner took it up: "go on", then "go on" again on the plan for units
(A) through (F) that follows. Five commits, all pushed to
https://github.com/aevov/aev-dev main: `6d1afed` ("Pin the analytics
collector's four defects before changing it"), `47b57a4` ("Read the analytics
collector against the collections the node writes"), `603b36b` ("Read recorded
metrics back instead of returning zero"), `f6f4967` ("Read the analytics
getters against the state the node writes") and `d4be6bd` ("Derive published
uptime from stored blocks instead of a constant").

### Correction to section 15

Section 15's Known bounds records the collector as reading `network_nodes` "at
:156 and :537". That figure is incomplete: the read of the same collection in
the top-node list is a third site, at `:476`, in the tree at `6d1afed`. This
row names the line it corrects and section 15 is left as published.

### The defect, measured before the fix

The reads below ran against the live deployment before any code changed, and
the before-state is a reading and not an inference from source.

`GET /api/aevovop/analytics/metrics` returned `uptime` 99.5, `active_nodes` 0
while `GET /api/aevovop/network/nodes?filter=id != ''` returned a node with
`status` "online", and `total_rewards_issued` 0 while a 10.1 AQ reward had been
distributed by section 15's run. `active_stakes` 3 was the only field reading
state. `GET /api/aevovop/analytics/nodes/<id>/metrics` returned 404 and
`GET /api/aevovop/analytics/top-performers?limit=3` returned 400.

Four separate breaks, each read against the database and not assumed.

The collector read a collection named `network_nodes` at three sites. No
migration creates it; the registry collection is `neurosymbolic_nodes`, and the
two per-node reads and the node count therefore refused every read. It read the
column `last_seen`, which the registry does not write; the column is
`last_heartbeat`. It passed an empty filter to `FindRecordsByFilter`, which
refuses an empty filter expression (`daos/record.go:296-298`), and there is no
`Dao.CountRecords` in v0.22, so a count is a record scan.

The three metric helpers returned constants: `getMetricValue` and
`getMetricValueWithLabel` returned 0.0 and `getRecentRate` returned 0.0, so
every field that read a recorded metric published zero whatever was stored.

Both uptime fields were constants: 99.5 for the system and 98.0 for every node.

Two stored forms were measured rather than read from library source, and both
produced a failing test before the correction. `record.Get("labels")` on a JSON
field returns `types.JsonRaw` (`type JsonRaw []byte`,
`tools/types/json_raw.go:10`), not a string, so a `.(string)` assertion matches
no row. The `timestamp` column holds `types.DefaultDateLayout`,
`"2006-01-02 15:04:05.000Z"` in UTC (`tools/types/datetime.go:12`), and the
filter compares it as text, so a param formatted with `time.RFC3339` matches
zero rows: `'T'` is 0x54 and `' '` is 0x20, so every stored row sorts below the
param.

### What the code adds

Unit A corrects the collection name at the three sites, the column name, and
each empty filter with a predicate that holds for every row.

Unit B implements the three helpers as reads over `system_analytics` on its
`name`, `category`, `value` and `timestamp` columns. The aggregation is not
written twice: `applyAggregation` (`query_engine.go:330-382`) already handles
all eight names, so an unsupported one is refused with
`unknown aggregation function: median` rather than published as zero. An empty
set returns 0 with no error before that switch, which is why the test for a
refused aggregation records a row first.

Unit C points the getters at the collections the node writes. Six read helpers
carry them: `readRows` replaces an empty filter with one that holds for every
row, `countRows`, `sumFloatColumn`, `avgFloatColumn` and `sumBaseUnitsColumn`
sit on it, and `maxReadRows` bounds a single read. Node counts, average
reputation and the top-node list read `neurosymbolic_nodes`; rewards and stakes
read `reward_distributions` and `stakes` through the base-unit conversion,
because the analytics types carry AEV while the stored rows hold base units;
consensus rounds and average votes read `consensus_validations`; chunks and
bytes read `storage_chunks`; sessions, execution time and confidence read
`inference_sessions`; pattern count and average quality read `patterns`.

Fields no column holds, and no code measures, stay on the recorded-metric path
and read 0: API request counts and latency, requests per second, message
traffic, round duration, failed uploads and downloads, compression ratio,
validated and rejected patterns, and inference tokens and model count. The
runbook says so rather than printing a number that looks measured.

Two derived fields change with their inputs. `InferenceMetrics` no longer
subtracts completed sessions from the total, because `inference_sessions` holds
no status column and the subtraction would have published every session as
failed once the total was real. `AverageRewardAmount` divides by the count of
distributed rows it now reads.

Unit D replaces both constants. System uptime is the share of the trailing
block slots the chain filled: `chain_blocks` holds one row per appended block
and PocketBase stamps each row with `created` on insert, so the rows in the
window are the blocks produced in it and the slots they should have filled are
the window divided by the cadence. The cadence comes from
`chain.DefaultConfig().BlockInterval` rather than being repeated here. The
window is the trailing hour, bounded by the chain's first stored block so a node
deployed ten minutes ago is measured from its first block rather than from an
hour ago. A chain with no stored block is refused with `no stored block to
measure uptime from`. Per-node uptime reads the `node_uptime` metric recorded
for that node.

The published JSON shape is unchanged: `Uptime` keeps its `json:"uptime"` tag on
both types and `LastSeen` keeps `json:"last_seen"` while the database column it
reads is `last_heartbeat`.

### Tests

`internal/analytics/collector_test.go` is the package's first test file. Thirteen
tests cover a registered node's metrics, the node count over five status values,
the DAO's refusal of an empty filter with a control that `id != ''` is accepted,
the top-node order, the two uptime reads, a seeded system and network read, a
recorded metric read back, aggregation over three rows, an unrecorded metric, a
refused aggregation, label matching across three rows, and the rate window with
an older row as the control that including it would read 18.65 instead of 2.

The acceptance read seeds three online registry nodes, one confirmed
10100000-base-unit reward and one open 100000000-base-unit stake, and reads
`active_nodes` 3, `total_rewards_issued` 10.1, `active_stakes` 1,
`network_health` 100, `average_reputation` 45, `total_rewards_distributed`
10.1, `average_reward_amount` 10.1 and `total_staked` 100.

The full suite is green under `-race`: `go test -race -count=1 ./...` returns rc
0 with 14 packages `ok`, recorded in `build/analytics-fix/unit-d-full.log`.

Five mutation reads, each recorded in `build/analytics-fix/mutation-sweep.sh`
with the file's digest before and after and the restore verified by digest: the
registry collection name (`TestNodeCountCountsRegistryNodes` fails), the
all-row predicate (`TestNodeCountCountsRegistryNodes` and
`TestTopNodesListsRegistryNodesByReputation` fail), the timestamp param layout
(`TestRecentRateDividesByTheWindow` fails reading 0), the base-unit conversion
(`TestSystemMetricsReadSeededState` fails reading 10100000 where 10.1 is
required) and the slot cap (`TestUptimeReadsStoredBlocksAndNoConstant` fails
reading 120).

The first run of that harness graded nothing and exited 0. `go test
--no-fail-fast` is not a flag of go1.22.12 on this host, and with it the run
graded the module root, which holds no test files, instead of the package named
on the command line. Go has no fail-fast to disable, `-failfast` is opt-in and
off by default, so the flag was removed and the harness now refuses a run whose
output does not name `github.com/aevov/aevovop/internal/analytics`.

### Live deploy and verification

`fly deploy -c fly.aevqoin.toml --remote-only` from the `d4be6bd` tree: image
`deployment-01MA567T48BRX2RSE6PZVSPXCP`, machine `784e2930f11668` reached
started state and smoke checks passed.

The chain carried across the redeploy. Block 918, written at 15:50:19Z before
the deploy, still returns hash `a384423d6f974d496df70aa7b86fb9590042419d15c3d7ad3bd75d8acc1909fc`
with timestamp `2026-12-18T15:50:19Z` and producer
`AEVbbc9c7fc17a02f4343ee06012e21ffe2dcb1cca9`. The tip read 2474 with finalized
2468 at 18:26:10Z and 2476 with finalized 2470 at 18:26:22Z, two blocks in
twelve seconds at the 6-second cadence.

The reads ran inside the machine over loopback with busybox wget, because the
image carries neither curl nor jq. The scripts were pushed as
`sh -c "echo <base64> | base64 -d > /tmp/<name>.sh"` and read back by digest:
`f5066c75fb32e4a42e19600bb28b1a1c8860f5a6b2a954353b86c98da4aa6532` for
`an-probe.sh`, `88bfaf351b6c1384b527b360b26629d901b0d7f6f8353682f989b7d113484e33`
for `an-probe2.sh`, `db16159f62d52667b028ef2070b59d02bb7f8612f976d9cbd1883619cab4c8a9`
for `an-money-check.sh`.

`GET /api/aevovop/analytics/metrics` after the fix: `uptime` 99.83333333333333,
`active_nodes` 3, `total_rewards_issued` 10.1, `active_stakes` 3,
`consensus_rounds_total` 0, and the five request fields 0.

`GET /api/aevovop/analytics/dashboard` after the fix, section by section:
system `active_nodes` 3, `total_rewards_issued` 10.1, `active_stakes` 3,
`uptime` 100; rewards `total_rewards_distributed` 10.1, `pending_rewards` 0,
`average_reward_amount` 10.1, `total_staked` 300, `total_slashed` 0,
`transaction_count` 4; network `total_nodes` 3, `online_nodes` 3,
`average_reputation` 50, `network_health` 100; consensus, storage, inference
and patterns all 0 because those collections hold no rows on this node.

`GET /api/aevovop/analytics/nodes/val_bfecb5e41878dd9a4afaac1a0fb58e48/metrics`
returned 200 where it returned 404 before: `reputation_score` 50,
`total_rewards_earned` 10.1, `last_seen` `2026-12-18T15:50:13.596Z` read from
`last_heartbeat`, and `uptime` 0 because nothing records `node_uptime`.
`GET /api/aevovop/analytics/top-performers?limit=3` returned 200 where it
returned 400 before, listing the three validators by descending reputation.

Money check: the pattern
`price|usd|dollar|worth|exchange|value per|rate per` and the bracketed dollar
sign fired on 3 of 3 control lines and on 0 of a negative control line, and
matched 0 of the analytics metrics read, the dashboard read, the top-performers
read, the per-node metrics read, the tip, the validator set, the node list and
the wallet page at 12014 bytes. The explorer page matched 2 lines, both
statements that no price per AQ is shown: line 48, "Issuance is a count of AQ
base units against the fixed cap. No price per AQ is shown.", and line 175,
"Counts of units, never a price."

### Known bounds

`query_engine.go:143` formats the time-range param with `time.RFC3339` while the
stored `timestamp` column holds `types.DefaultDateLayout`, so
`POST /api/aevovop/analytics/query` with a time range matches zero rows and
returns 0. Measured, recorded and not fixed: it is outside the units the owner
approved, and the correction is the one line unit B applied to its own helper.

The getters discard every read error with `_`, so a read that fails publishes
zero rather than an error. Changing a public endpoint's failure mode was not in
the approved plan.

`system_analytics` has no writer in the product. Only
`POST /api/aevovop/analytics/record` writes it and nothing calls that on a
schedule, so the fields that read recorded metrics stay 0 until something
records them. That is why unit C reads the state collections for the fields
whose state exists there.

No code records `node_uptime`, so per-node uptime reads 0 for every node.

`GET /api/aevovop/network/nodes` with no `filter` parameter still returns 400,
for the reason section 15 records: the handler passes the empty string and the
DAO refuses it. The reads above pass a non-empty filter.

`consensus_validations` holds no rows on this node, so the consensus getters
read 0. The engine writes a row per recorded round
(`internal/consensus/engine.go:379-388`); no round has been recorded here.

Vote-driven finality, multi-machine federation, on-demand block reads and a
stake-weighted reputation curve remain the bounds section 14 records.

### Rollback

The change is inside `internal/analytics` only: no migration, no schema change
and no published JSON shape change. The collector before the fix is recoverable
from the parent of `6d1afed`.

## 17. The analytics query window and the discarded read errors (2026-12-18, owner-approved)

Section 16 closed by naming two bounds it recorded and did not fix: the query
engine's time-window parameter format, and the getters discarding every read
error. The owner took both up with "go on". Two commits, pushed to
https://github.com/aevov/aev-dev main: `d357749` ("Match the analytics query
window to the stored date layout") and `3b8ac9a` ("Return a failed analytics read
instead of a zero"). The deployed node carries both, image
`deployment-01MA59S3F3X5YQZNA999ZT5B95` on machine `784e2930f11668`.

### The query window

`queryMetricForTimeRange` built its filter at `query_engine.go:128` and
formatted both bounds with `time.RFC3339`. The `system_analytics.timestamp`
column holds PocketBase's date layout, `"2006-01-02 15:04:05.000Z"` in UTC
(`tools/types/datetime.go:12`), and the DAO compares a date column as text, so
the `'T'` at index 10 (0x54) sorts above the space (0x20) the stored value
carries there and `timestamp >= start` was false for every row. Every read that
passed a time range returned 0 whatever was stored: `POST /analytics/query`, the
node performance series and the system trends. Both bounds now format in UTC with
`types.DefaultDateLayout` at `:134` and `:135`.

Two candidate mutations of this fix measured as equivalent and were dropped
rather than reported as survivors. A layout that only drops the milliseconds and
the `Z` keeps the space separator and still brackets the row. A `T` separator on
the upper bound makes that bound looser rather than wrong. Both are recorded in
the header of `build/analytics-fix/mutation-sweep-g.sh`.

### The discarded reads

Every getter in `internal/analytics/collector.go` discarded the error from a read
with `_`, so a collection that could not be read published a zero that a caller
cannot distinguish from a measured one. The eight getters, `storeMetric` (`:626`),
`getTopNodes` (`:941`) and four query paths now return the failure, naming the
collection or the metric it came from. `readRows` (`:671`) is the single leaf
every collection read in the collector passes through, and the metric reads pass
through it too, so a read that fails there reaches a getter's check.

Two decisions are written into the code rather than left to the reader. An
unrecorded metric is not a failure and still reads 0. A chain with no stored block
reports a measured 0 rather than a refusal, because with propagation in place a
refusal would make `GET /api/aevovop/analytics/metrics` an error response for
every node that has not produced a block yet. The two `json.Marshal` discards for
`labels` and `metadata` are left: those types cannot fail to marshal.

The handlers already turned a getter error into an error response
(`internal/handlers/analytics_handlers.go:58-60`, `:68-70`, `:87-90`, `:100-102`
and `:229`), so the change is "200 with zeros" becoming an error response on a
genuine read failure, and nothing else. Every collection the analytics package
reads has a migration, read collection by collection: `neurosymbolic_nodes`,
`consensus_validations`, `storage_chunks`, `reward_distributions`, `stakes`,
`inference_sessions`, `system_analytics`, `patterns`, `chain_blocks` and
`transactions`. `RecordMetric` has one caller outside the package,
`POST /analytics/record`, so propagating the write path's collection-lookup error
touches one route.

### Verification

Five tests grade the two fixes. In `query_engine_test.go`,
`TestTimeRangeQueryMatchesTheStoredDateLayout` reads a metric recorded inside the
queried window as 40 and the same metric in a window a day earlier as 0, which is
the control proving the window is still applied, and
`TestTimeSeriesBucketsMatchTheStoredDateLayout` reads four hourly buckets across a
recorded 12:30 as four points with the value 7 in exactly the 12:00 bucket.
`TestAQueryPathReportsAFailedReadInsteadOfAnEmptySet` deletes `system_analytics`
and asserts each of the four query paths returns an error, one assertion per path
so a mutation at one site does not hide the others. In `collector_test.go`,
`TestAGetterReportsAFailedReadInsteadOfZero` deletes `storage_chunks` and
`reward_distributions` and asserts the getters return an error naming the
collection, and `TestARecordedMetricReportsAFailedWriteInsteadOfSuccess` deletes
`system_analytics` and asserts `RecordMetric` returns an error instead of nil.

Nine mutation reads grade them. Three in `build/analytics-fix/mutation-sweep-g.sh`
over `query_engine.go` and six in `build/analytics-fix/mutation-sweep-h.sh` over
`collector.go` and `query_engine.go`: the `readRows` leaf swallowing its error,
`getTopNodes` skipping a node whose metrics could not be read, `storeMetric`
returning nil for a missing collection, the time-series bucket loop continuing,
the two trend loops continuing and the comparison loop continuing. Each block
proves its edit landed by the absence of the original text, runs the package,
records which named row fails, restores the file and verifies the restore by
digest against `d40250b88c72e398682dec10f0442b8162a0f8a6bd641d55a6f1d6e9d30e0f96`
and `4317b8557a1cddc69e602dce1bb891075bb8abd6d6d3154059a8e3b1bb8f6359`. Logs:
`build/analytics-fix/unit-g-sweep.log` and `unit-h-sweep.log`.

One measurement about the instrument rather than the tests: the comparison site
did not fail under the bucket mutation, because `QueryComparison` already returns
the error from `executeSingleValueQuery`'s own check. It got its own mutation block
and its own assertion line. The comparison assertion is the only one of the four
that the bucket mutation could not reach.

Both harnesses carry the guard added in unit E: a `go test` run that grades no
package exits 0, so a verdict is read only from a log that names
`github.com/aevov/aevovop/internal/analytics`. The unit H harness also reports a
panic separately from a failed row.

`go test -count=1 ./...` reads rc 0 with 14 packages ok
(`build/analytics-fix/unit-h-full.log`), `go vet ./internal/analytics/` is clean,
and the package holds 18 passing tests. `gofmt -l` on the package lists only
`types.go`, which is unformatted at HEAD and outside this lane.

### Deploy and live reads

`fly deploy -c fly.aevqoin.toml --remote-only` from the repository root reads rc 0
(`build/analytics-fix/unit-i-deploy.log`); machine `784e2930f11668` reached started
state, the deploy's own machine checks passed and the lease was cleared. The
deployed binary is `/app/aevovop`, 44,900,504 bytes, mtime 2026-12-18 19:25 UTC,
sha256 `884a5f0a2c108f0587cc4a7d9769a87d4d957bbadfae5eca0a1a10fda12f8433`.

The probe is `build/analytics-fix/live-probe-unit-i.sh`, sha256
`a7a918ad0b1b5e2e5fe15aef1b0288f69123e407ad3145ccede13f5f346e0561`, pushed into the
machine as `/tmp/unit-i-probe.sh` and read back with the same digest. It runs over
loopback because the machine publishes no port and no Fly proxy sits in front of
it, and it uses busybox wget because the image has no curl, jq or python3. It ran
at 2026-12-18T19:26:40Z and every one of its ten reads returned rc 0, which is the
evidence that no endpoint turned into an error response
(`build/analytics-fix/live-probe-unit-i.log`).

The readings that carry the two fixes:

- `POST /analytics/query` with the window 18:26:40Z to 20:26:40Z over a metric
  recorded at 19:26:40Z returned `result` 42. Before the fix this read 0 for any
  window.
- The same metric over the window 17:26:40Z to 18:26:40Z returned `result` 0. That
  is the control proving the window is applied on the deployed node and not
  dropped.
- `GET /analytics/time-series` over the same in-window range with `interval=1h`
  returned two points, both value 42: 18:26:40Z and 19:26:40Z.
- `POST /analytics/compare` returned `{"val_bfecb5e41878dd9a4afaac1a0fb58e48": 42}`.

The remaining reads are the section 16 surfaces plus the trends path:
`GET /analytics/metrics` 200 with `uptime` 99.66666666666667, `active_nodes` 3,
`total_rewards_issued` 10.1 and `active_stakes` 3; `GET /analytics/dashboard` 200;
`GET /analytics/trends` 200 with five series of 24 hourly points, all 0 because no
row is recorded under those names; `GET /analytics/top-performers` 200 with three
nodes; `GET /analytics/nodes/<id>/metrics` 200; `POST /analytics/record` 201.
`uptime` reads 99.66666666666667 against the 99.83333333333333 section 16 read at
18:24:45Z. The figure is derived from stored blocks against the slots due in the
window, so it moves as the chain grows and is not a constant.

The time-series reading also reproduces live the bound section 16 recorded and did
not fix. The probe row sits at 19:26:40Z, exactly the boundary between the two
hourly buckets, and both ends of a bucket are inclusive, so the series reads it in
both. A row recorded exactly at a boundary is counted twice by a bucketed series.

One field in the responses carries no information and should not be read as a
row count: `query_engine.go:53` sets `resp.Count = 1` for every single-value
query, so the control's `count: 1` says a value query ran. The control's reading
is `result: 0`.

### The probe row left in the database

The live read of the query fix needs a row to read, and `system_analytics` has no
writer in the product other than `POST /analytics/record`, so the probe wrote one:
name `unit_i_live_probe`, category `system`, type `counter`, value 42, timestamp
2026-12-18T19:26:40Z, record id `metric_338e985f05ee350f`. It is still in the
volume. No getter reads that name, so no published figure changes, and it cannot
be removed through the API without superuser credentials, which this node does not
hold. A later read of `system_analytics` will find one row that is not node state.

### Money check

The analytics responses carry counts, shares and base-unit totals. A grep over the
captured probe log for price, usd, per_aev, per_aq, valuation, market, worth and
exchange matched one line: line 43 of the log, the probe script's own closing
sentence, which names the check. No response field states a value per AQ, and the
unit added no published surface.

### Chain state across the redeploy

`GET /api/aevovop/chain/tip` at 2026-12-18T19:27:30Z reads height 3086 and
finalized_height 3080, against height 2474 at 18:26:10Z in section 16's read.
`GET /api/aevovop/chain/blocks/918` still returns hash
`a384423d6f974d496df70aa7b86fb9590042419d15c3d7ad3bd75d8acc1909fc`, the hash
section 16 recorded for the block written at 15:50:19Z, so the volume
`aevqoin_data` survived this redeploy (`build/analytics-fix/live-chain-unit-i.log`).

The ten reads ran without a credential and returned 200 or 201, so the token gate
is not refusing these routes on this node.

### Known bounds, recorded and not fixed

Both ends of a time-series bucket are inclusive, so a row exactly at a boundary is
read by the two buckets that meet there and a bucketed series double-counts it.
`system_analytics` has no writer in the product beyond `POST /analytics/record`,
so the fields that read recorded metrics stay 0 on a node nobody has written to.
Nothing records `node_uptime`, so per-node uptime reads 0.
`GET /api/aevovop/network/nodes` with no filter parameter still returns 400
because the handler passes the empty string and the DAO refuses an empty filter.
`internal/analytics/types.go` is unformatted and predates this lane. Vote-driven
finality, multi-machine federation, on-demand block reads and a stake-weighted
reputation curve remain the bounds section 14 records.

### Rollback

Both changes are inside `internal/analytics`: no migration, no schema change and
no published JSON shape change. The tree before the two commits is the parent of
`d357749`. The only data this unit wrote is the one probe row named above.
