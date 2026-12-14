# Claude Code cloud development

Claude Code cloud sessions use a repository `SessionStart` hook to prepare the
toolchain declared in `mise.toml`.

There is a single bootstrap layer by design:

1. **Repository `SessionStart` hook** — runs on every session start and resume
   after Claude Code launches. When `CLAUDE_CODE_REMOTE=true`, it ensures `mise`
   is installed at the `min_version` pinned in `mise.toml` (via npm into
   `~/.local`), best-effort trusts the project config, installs the pinned tools
   (`go`, `node`), and persists active tool paths through `CLAUDE_ENV_FILE` so
   later Bash calls can run `go`, `node`, and `mise run`.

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

The default Trusted network policy is expected to permit npm registry access and
the hosts mise uses for Go and Node downloads. Unlike the old design, where that
mattered once during cache build, **every** fresh environment now depends on it.
If that policy is tightened, the hook fails as described below.

## Repository `SessionStart` hook

The hook at `.claude/hooks/setup-mise.sh` is triggered by `.claude/settings.json`.
It handles:

- walking away cleanly when `CLAUDE_CODE_REMOTE` is not `true`;
- parsing `min_version` from `mise.toml` and installing or upgrading `mise`
  through npm (`npm install --global --prefix ~/.local mise@…`) when the
  version on PATH is missing or too old;
- best-effort `mise trust` (a trust failure does not abort bootstrap);
- `mise install`, with a fallback to `mise install go node` if the full
  install does not complete;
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

## When the hook fails

A failed hook does not block the session — it degrades it. Because stdout is
kept empty by design, the symptom is usually a later `go: command not found`
rather than a visible error, so check here first.

Re-run it by hand in the session to see the real output:

```bash
CLAUDE_CODE_REMOTE=true bash .claude/hooks/setup-mise.sh
```

- **Hook timed out** (fresh environment, cold toolchain download): re-run the
  command above. `~/.local` and the mise cache persist, so a second attempt
  resumes rather than restarting.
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
