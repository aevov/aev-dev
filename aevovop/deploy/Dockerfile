# syntax=docker/dockerfile:1
# AevQoin node image: the aevovop PocketBase server (chain node, wallet API,
# explorer API) serving pb_public static files at the site root.
#
# Build context MUST be the aev-dev repo root, not aevovop/: aevovop/go.mod
# carries `replace github.com/Jesse-wakandaisland/aev-dev => ..`, and the
# replaced module (package aevip/) lives one directory above aevovop.
#
#   cd aev-dev
#   docker build -f aevovop/deploy/Dockerfile -t aevqoin-node:local .
#
# The legacy aevovop/Dockerfile and docker-compose.yml at the module root
# predate that replace directive and cannot build with context=aevovop.
FROM golang:1.22-alpine AS builder

WORKDIR /src

# Root module first so the replace target resolves during download.
COPY go.mod go.sum ./
COPY aevip/ ./aevip/
COPY aevovop/go.mod aevovop/go.sum ./aevovop/
RUN cd aevovop && go mod download

COPY aevovop/ ./aevovop/
RUN cd aevovop && CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /aevovop .

FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app
COPY --from=builder /aevovop .
COPY aevovop/pb_public ./pb_public
RUN mkdir -p /app/pb_data

EXPOSE 8090

# Bind [::], not 0.0.0.0. The Fly gateway reaches machines over the 6PN
# private IPv6 network; an IPv4-only bind leaves it connection-refused
# (measured on the drive.q web app, recorded in fly.web.toml's Reachability
# paragraph). [::] is dual-stack on Linux, so an IPv4 localhost smoke test
# also answers.
CMD ["./aevovop", "serve", "--http=[::]:8090"]