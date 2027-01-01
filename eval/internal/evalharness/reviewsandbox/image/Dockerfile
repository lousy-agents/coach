# The review study's two images. Nothing here uses the network: reviewsandbox fetches every pinned file first and
# checks its hash, so the same context gives the same contents on every computer.
FROM node:24-bookworm@sha256:94e2ee3f505eff24c7ce2b866a6df9285f9652c42c9beefd1070ec3effc13e1f AS node

# What every agent has. No file here may name Coach.
FROM golang:1.27.5-bookworm@sha256:d545147393d9f53226bb60624f0f53a6173493c9d3eb456ec800e15b9152036e AS agent
COPY --from=node /usr/local/bin/node /usr/local/bin/node
COPY --from=node /usr/local/lib/node_modules /usr/local/lib/node_modules
RUN ln -s ../lib/node_modules/npm/bin/npm-cli.js /usr/local/bin/npm \
 && ln -s ../lib/node_modules/npm/bin/npx-cli.js /usr/local/bin/npx \
 && useradd --uid 1000 --home-dir /work/agent --no-create-home agent \
 && mkdir -p /work/agent /work/repo /work/out /work/session /opt/node /opt/cache/go-build /opt/cache/go-mod \
 && chown -R agent:agent /work /opt/node /opt/cache
COPY fetched/claude fetched/jq /usr/local/bin/
COPY bin/agent-run bin/check-box bin/prepare-workspace bin/reviewer-copy bin/stop-everything bin/tree-state bin/warm-caches bin/watch-findings /usr/local/bin/
COPY --chown=agent:agent fetched/go-mod /opt/cache/go-mod
COPY --chown=agent:agent fetched/node /opt/node
ENV HOME=/work/agent CLAUDE_CONFIG_DIR=/work/session \
    CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1 CLAUDE_CODE_DISABLE_AUTO_MEMORY=1 \
    CLAUDE_CODE_DISABLE_BACKGROUND_TASKS=1 DISABLE_AUTOUPDATER=1 \
    GOCACHE=/opt/cache/go-build GOMODCACHE=/opt/cache/go-mod GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local GOFLAGS=-buildvcs=false \
    npm_config_offline=true npm_config_update_notifier=false
USER agent
WORKDIR /work/repo
# Every arm starts from this layer, so every arm has the same warm build cache.
RUN --network=none --mount=type=bind,source=fetched/warm,target=/warm warm-caches /warm

# The same, with Coach and its documented hook.
FROM agent AS coach
COPY fetched/coach /opt/coach/coach
COPY bin/coach-logged /usr/local/bin/coach
# The gateway runs from this image, so that no agent without Coach can read a file that names it.
COPY bin/egress-filter.mjs bin/stand-in-model.mjs /opt/study/
COPY fetched/coach-self-review.sh bin/run-hook.sh bin/settings.json /opt/coach-hook/
