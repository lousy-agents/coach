# Claude Code cloud development

Claude Code cloud sessions use a repository `SessionStart` hook to prepare the
toolchain declared in `mise.toml`.

There is a single bootstrap layer by design:

1. **Repository `SessionStart` hook** — runs on every session start and resume
   after Claude Code launches. When `CLAUDE_CODE_REMOTE=true`, it ensures `mise`
   is installed at the `min_version` pinned in `mise.toml` (via npm into
   `~/.local`), best-effort trusts the project config, installs every tool in
   `[tools]`, and persists active tool paths through `CLAUDE_ENV_FILE` so later
   Bash calls can run `go`, `node`, and `mise run`.

The hook only runs when `CLAUDE_CODE_REMOTE=true`, leaving local sessions
unchanged. Local developers manage their own mise install; the hook does not
rewrite PATH on a laptop.

### What this trades away

A previous design also pasted a setup script into the cloud environment
settings, so `mise`, Go, and Node landed in the environment's **cached**
filesystem before Claude Code launched. Collapsing to one layer removed a second
place for version pins to drift, at a real cost: the first session in a fresh
environment now downloads the whole toolchain inside the hook, against the
`timeout` in `.claude/settings.json` (currently 300s). Later sessions in the
same environment are fast, because `~/.local` and the mise tool cache survive.

This also makes `npm` (and therefore Node) a **runtime prerequisite of the base
image** — the hook installs `mise` with `npm install --global`, and cannot
bootstrap at all without it. That used to be satisfied at cache-build time.

## No cloud environment paste script

Do **not** paste a custom environment setup script that installs mise, Go, or
Node pins. Version pins live only in `mise.toml`. If an older coach cloud
environment still has a pasted setup script (for example a former
`cloud-env-setup.sh`), clear it in the Claude Code cloud environment settings
so it does not keep installing stale or duplicate pins beside the SessionStart
hook. Clearing it rebuilds the environment cache.

Until it is cleared, sessions still work but drift silently: the stale paste
installs its own hardcoded pins, then the hook installs the current ones on top,
so the environment carries an unused toolchain and `mise --version` may report a
version `mise.toml` no longer pins. Nothing detects this — the parity test that
used to catch it was deleted along with the script.

The hook needs the npm registry and the host mise downloads Node from. Unlike
the old design, where that mattered once during cache build, **every** fresh
environment now depends on it. Where the network also refuses mise's hosts for
Go, pnpm and bun, the hook falls back as described in
[Restricted networks](#restricted-networks); if the npm registry is refused too,
the hook fails as described below.

## Repository `SessionStart` hook

The hook at `.claude/hooks/setup-mise.sh` is triggered by `.claude/settings.json`.
It handles:

- walking away cleanly when `CLAUDE_CODE_REMOTE` is not `true`;
- parsing `min_version` from `mise.toml` and installing or upgrading `mise`
  through npm (`npm install --global --prefix ~/.local mise@…`) when the
  version on PATH is missing or too old;
- best-effort `mise trust` (a trust failure does not abort bootstrap);
- when `mise.toml` pins pnpm, pointing mise's pnpm at its npm backend (see
  below);
- `mise install`; when it does not complete, linking the tools whose usual
  download hosts a restricted network refuses (see below), retrying, and then
  falling back to `mise install go node`;
- appending `export PATH=...` into `CLAUDE_ENV_FILE`, when that variable is set,
  so later Bash calls use the pinned tools by default. The append is idempotent,
  because the hook also runs on resume.

Everything after the `mise.toml` lookup is best-effort by design: a failing
trust, install, fallback install, or `mise bin-paths` warns on stderr and
continues, so the hook still persists a PATH the session can work from. The one
hard failure is a missing or malformed `mise.toml` — the hook exits 1 with a
message naming the directory it searched, because there is nothing to reconcile
against.

Install noise is redirected so that the hook produces empty stdout on success.
SessionStart stdout is otherwise injected into the conversation context.

### Restricted networks

Some cloud sessions refuse the hosts mise downloads from: `dl.google.com` for
Go, the GitHub release API for `pnpm` and `bun`, and `mise-versions.jdx.dev`.
Before `mise install`, the hook points pnpm at mise's npm backend. When
`mise install` fails, it gives mise Go and bun another way and retries. If the retry still fails, it falls back to `mise install go node`; the
output of the latest start's `mise install` runs is in
`~/.local/state/coach/setup-mise-install.log`.

- **Go:** `GOTOOLCHAIN=go<pin> go env GOROOT` resolves the exact pinned release:
  the image's own Go when it is that release, otherwise a download from
  `proxy.golang.org`, checked against `sum.golang.org` unless the session's
  environment turns that check off (`GOSUMDB=off`, or a `GONOSUMDB` or
  `GOPRIVATE` pattern covering `golang.org/toolchain`). The hook links that tree
  with `mise link` only after its `go` reports the pinned version, with `GOROOT`
  unset. When the release cannot be resolved (for example a partial pin such as
  `1.27`, which names no release), the hook links nothing and says on stderr
  that the Go on `PATH` is not the pinned one, so a session that goes on to use
  it does so knowingly.
- **pnpm:** whenever `mise.toml` pins pnpm, the hook writes
  `[tool_alias] pnpm = "npm:pnpm"` to `coach-cloud-pnpm.toml` in mise's global
  `conf.d` (under `MISE_CONFIG_DIR`, else `$XDG_CONFIG_HOME/mise` or
  `~/.config/mise`) on every start, before `mise install`. mise then installs
  the pinned pnpm itself, through its npm backend, which skips install
  scripts. Writing it on every start keeps pnpm on `PATH` when mise's installs
  outlive its config folder. The alias is global, so every project that uses
  that mise config folder gets pnpm from npm too; deleting the file stops
  that. Links to `pnpm@10` and `bun@1` that an earlier version of the hook
  made stay in mise's installs folder unused.
- **bun:** mise has no bun backend that avoids GitHub, and its npm backend skips
  the `bun` package's install script, which leaves a placeholder that cannot
  run. So the hook installs exactly the pinned version of bun's platform
  package (`@oven/bun-linux-x64` or `@oven/bun-linux-aarch64`), which ships the
  binary, into `~/.local/share/mise-npm-fallback/bun/<version>` with
  `--ignore-scripts`, and links it with `mise link` once it reports the pinned
  version. A version already in its folder is linked again without
  reinstalling.

Every tool in `[tools]` is pinned to an exact version, so the fallback installs
the same version a laptop or CI does. On every start, a link that now reports a
version outside its pin is replaced. A tool that mise installed itself is left
to mise, whatever its layout. A pin that is not a plain version number is never
passed to npm or to the toolchain switch. pnpm and bun from npm are trusted on
different terms from mise's usual installs: npm checks each tarball against the
registry's integrity hash, but not against the release checksums mise would
use, so the fallback trusts the npm publisher accounts for them.

### Sessions that start above the repository

A session that checks out several repositories side by side starts in their
parent directory, so Claude Code never loads this repository's
`.claude/settings.json`. None of its hooks run in such a session:

- `setup-mise.sh` and `coach-path.sh` (SessionStart);
- `self-review.sh` (Stop);
- `verify-review-verdict.sh` (SubagentStop) and `verify-context-relay.sh`
  (PreToolUse), the review-fidelity checks that `/implement-issue` depends on.

The toolchain can be prepared by hand; the others are event hooks that cannot.
Do not run `/implement-issue` from such a session: start a session in the coach
checkout instead, so its review loop keeps its checks.

To prepare the toolchain in a cloud session (never on a laptop, where it would
install a second mise into `~/.local`), run this as the first Bash call, with a
timeout of at least 300 seconds, since a cold run downloads the toolchain:

```bash
mkdir -p "$HOME/.local/state/coach" &&
  CLAUDE_CODE_REMOTE=true CLAUDE_PROJECT_DIR=/path/to/coach \
  CLAUDE_ENV_FILE="$HOME/.local/state/coach/session-env" \
  bash /path/to/coach/.claude/hooks/setup-mise.sh
```

Bash calls do not share shell state, so start every later call with
`source "$HOME/.local/state/coach/session-env" &&`, or run the command through
`mise -C /path/to/coach exec -- <command>`.

## When the hook fails

A failed hook does not block the session — it degrades it. Because stdout is
kept empty by design, the symptom is usually a later `go: command not found`
rather than a visible error, so check here first.

Re-run it by hand in the session to see the real output:

```bash
CLAUDE_CODE_REMOTE=true bash .claude/hooks/setup-mise.sh
```

- **Hook timed out** (fresh environment, cold toolchain download): re-run it.
  `~/.local` and the mise cache persist, so a second attempt resumes rather
  than restarting. The command above writes no `CLAUDE_ENV_FILE`, so in a
  session that starts above the repository use the
  [manual run](#sessions-that-start-above-the-repository) instead.
- **`npm: command not found`**: the base image has no Node. The hook cannot
  bootstrap; the environment image needs fixing.
- **Network errors**: check the environment's network policy against the note
  above.
- **`mise.toml not found in <dir>`**: the hook resolved the wrong project
  directory — check `CLAUDE_PROJECT_DIR`.

## Verification

Start a new cloud session and ask Claude to run:

```bash
mise --version
go version
node --version
mise run ci
```

The expected `mise`, Go, and Node versions are defined only in `mise.toml`. If
any verification shows a different version, update `mise.toml` and start or
resume a session so the hook reconciles. Two limits on that reconciliation:

- It only runs on the `startup` and `resume` SessionStart events, so `/clear`
  and auto-compact do not re-trigger it.
- `mise` itself is only reinstalled when the version on PATH is **older** than
  `min_version`. Pinning `min_version` back down leaves a newer cached `mise` in
  place; remove `~/.local/bin/mise` if you need that rollback to take effect.

## Upgrading mise by hand

`min_version` in `mise.toml` is the oldest mise the repository's tasks run on
(last verified against 2026.9.5), not the version CI uses; CI pins newer
`jdx/mise-action` versions that Renovate bumps. Cloud containers ship mise
2026.11.15 or newer, so they satisfy it. Raise `min_version` only when a task
needs a newer feature, and keep it at or below the oldest cloud-container mise.

If `mise run` reports `mise version X is required, but you are using Y`, upgrade
with the same npm install the hook uses. `mise self-update` does not apply to an
npm-installed mise, and `apt` needs root:

```bash
npm install --global --prefix ~/.local --no-audit --no-fund "mise@X"
export PATH="$HOME/.local/bin:$PATH"
mise --version
```
