# Local Coach quickstart

This page is a Docker lab. It is not how you try Coach on a Git checkout already on your machine.

If you want a report on that checkout, stop. Use [`coach codesignal`](../README.md#first-run). File-local analysis covers committed Go, TypeScript, and TSX. [TypeScript project checks](../README.md#typescript-projects) are a separate CLI contract: the policy must be committed at the analyzed revision (the guided `--suggest-project-config` session can draft it), Node must be major version 24 or 26, the compiler must be a supported TypeScript version (7.0.2 today), and a terminal confirm comes before any compiler install. They are not Path A, B, or C. The lab does not read a project policy, does not report layer violations, and does not run your compiler. A report with no findings is not proof the code is correct.

The lab submits a baseline scan, waits for the job to finish, and lets you download a report. The report labels each finding as either **deterministic** (rule-based, same inputs → same result) or **agent** (model judgment).

This guide covers three lab paths:

| Path | What you do | What you need | Status |
| --- | --- | --- | --- |
| **A** | Smoke-test the fixture repo (`coach-smoke` / `fixture-repo`) with a fake model. Not your code. | Docker, mise | **Verified in CI** (`platform-smoke`) |
| **B** | Same fixture job with a real local model (Qwen 3.5 or Gemma 4). Not your code. | Path A plus Ollama or similar | Operator lab (not CI) |
| **C** | Scan a remote GitHub ref. Not your working copy, and not uncommitted files. | Path A plus GitHub OAuth App and GitHub App | Operator lab (not CI) |

Path A takes about 10–15 minutes the first time (image builds dominate). Paths B and C add setup on top. Do not treat any path on this page as the default product.

---

## What you get

- API on `http://127.0.0.1:8080`
- Background worker, Postgres, Redis, and a model gateway
- Job type: `repo_baseline_scan` only. The lab reads Go, TypeScript, and TSX files in the fixture or the remote ref. That is file-local analysis plus optional model judgment. It is not a project check.
- No writes to GitHub (no PR comments, checks, or status updates)
- Paths A and B analyze a small fixture repo (`coach-smoke` / `fixture-repo`), not your code
- Path C reads a remote repo over the GitHub API into the worker on your machine

This stack is for local experiments. It uses fixed lab credentials and test login shortcuts. Do not expose port 8080 on a public network.

---

## Prerequisites

### All paths

- Docker with Compose
- [mise](https://mise.jdx.dev/)
- Free ports: **8080**, **1975**, **1064**, **5432**, **6379**
- A clone of this repository

```sh
git clone https://github.com/lousy-agents/coach.git
cd coach
mise install
cp .env.example .env   # optional for Path A; required knobs for Path B/C
```

Local config lives in a gitignored **`.env`** (Compose loads it automatically for variable interpolation). See [`.env.example`](../.env.example). After editing `.env`, recreate containers (`docker compose … up -d --build`).

Before Path A or B smoke tests, unset GitHub and cloud tokens in that shell (`GITHUB_TOKEN`, `GH_TOKEN`, and similar). The smoke check fails if those are set, so a pass cannot depend on credentials already on your machine.

### Path B only

- Enough RAM for a ~4B–12B chat model (Apple Silicon works well)
- One OpenAI-compatible server on the host:
  - [Ollama](https://ollama.com/) with `qwen3.5:4b` (usual Qwen 3.5 choice)
  - Ollama or another server with `qwen3.5:4b-mlx` on Apple Silicon
  - Ollama (or similar) with a **Gemma 4** id your server exposes (example tag below)
  - llama.cpp with a Qwen- or Gemma-family GGUF, if you already run that

Coach talks to the model only through the compose gateway (`POST /v1/chat/completions`). You do not configure the worker to call Ollama directly.

### Path C only

Two different GitHub apps (both required):

| App | Purpose |
| --- | --- |
| **OAuth App** | Sign you in; Coach issues its own API token |
| **GitHub App** | Lets Coach read repository files and check that you have access |

Also required:

- You have a **role** on the target repo (owner, collaborator, or org/team access). Being able to view a public repo is not enough; you will get `403` `repo_not_authorized`.
- The GitHub App is **installed** on the account or org that owns the repo, with access to that repo.
- You do **not** clone the target repo. You only pass `repo_owner`, `repo_name`, and optional `ref`.

---

## Path A: Smoke test (no GitHub, fake model)

Starts the stack, runs one scan against the fixture repo, and checks that the report has both kinds of findings.

### Start

```sh
mise run platform-up
```

Builds images if needed, starts the default profile, and waits until the API responds.

### Smoke

```sh
mise run platform-smoke
```

You want:

```text
platform-smoke: ok
```

If nothing is listening, the command exits non-zero (connection refused or timeout). That is expected.

### What "ok" means

1. A short-lived lab token was created (`POST /v1/auth/test-mint`; local testing only).
2. A `repo_baseline_scan` for `coach-smoke` / `fixture-repo` was accepted.
3. The job reached `completed`.
4. The report has at least one `source=deterministic` finding and at least one `source=agent` finding.

Containers running without that report is not a pass. The fake model returns fixed, valid agent JSON so you can verify the pipeline without downloading weights. Those agent texts are not real analysis.

### Optional: inspect a report yourself

This mint is the fixture identity only. Do not put a real GitHub login in `test-mint`. GitHub does not check that you are that user. Real repos use the [Path C sign-in](#4-sign-in).

```sh
TOKEN=$(curl -s -X POST http://127.0.0.1:8080/v1/auth/test-mint \
  -H 'Content-Type: application/json' \
  -d '{"subject":"1","login":"platform-smoke"}' | jq -r .token)

JOB=$(curl -s -X POST http://127.0.0.1:8080/v1/jobs \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"kind":"repo_baseline_scan","params":{"repo_owner":"coach-smoke","repo_name":"fixture-repo"}}' \
  | jq -r .id)

curl -s -H "Authorization: Bearer $TOKEN" \
  "http://127.0.0.1:8080/v1/jobs/$JOB/report" | jq .
```

Findings look like:

```json
{ "source": "deterministic", "…": "…" }
{ "source": "agent", "rubric_id": "…", "model_identity": "…", "…": "…" }
```

Agent findings never remove or change deterministic ones. If the model is down or returns invalid JSON, deterministic findings can still appear and the problem is recorded as a diagnostic. The smoke command still requires agent findings, so a broken model path fails smoke.

---

## Path B: Real local model

Same stack and smoke as Path A. Point the gateway at a model on your machine via **`.env`** (not shell `export`s).

**Recreate containers after changing `.env`.** Compose does not hot-reload `AIGW_OPENAI_BASE_URL`, `MODEL_GATEWAY_*`, or worker judgment knobs. After edits: `docker compose --profile llm up -d --build` (or `down` then `up`).

### 1. Start a model server

**Qwen 3.5 via Ollama (`qwen3.5:4b`):**

```sh
ollama pull qwen3.5:4b
ollama serve   # default http://127.0.0.1:11434
curl -s http://127.0.0.1:11434/v1/models | jq .
```

**Qwen 3.5 MLX (`qwen3.5:4b-mlx`):** run any OpenAI-compatible server that serves that id (often still port 11434 with Ollama). Note the exact `model` string the server expects.

**Gemma 4 via Ollama (example id — use the tag your server lists):**

```sh
# Example; confirm the id with: curl -s http://127.0.0.1:11434/v1/models | jq .
ollama pull gemma4:12b
ollama serve
curl -s http://127.0.0.1:11434/v1/models | jq .
```

**llama.cpp:** serve OpenAI-compatible chat on a port you choose (example: 8081).

### 2. Configure `.env` and start compose

```sh
cp .env.example .env   # if you have not already
```

Edit `.env` (uncomment Path B). **Qwen 3.5 via Ollama:**

```dotenv
AIGW_OPENAI_BASE_URL=http://host.docker.internal:11434/v1
MODEL_GATEWAY_MODEL=qwen3.5:4b
MODEL_GATEWAY_TIMEOUT=120s
MODEL_GATEWAY_DISABLE_THINKING=1
```

Other examples (same file):

```dotenv
# Gemma 4 — MODEL_GATEWAY_MODEL must match /v1/models
# MODEL_GATEWAY_MODEL=gemma4:12b

# MLX
# MODEL_GATEWAY_MODEL=qwen3.5:4b-mlx

# llama.cpp
# AIGW_OPENAI_BASE_URL=http://host.docker.internal:8081/v1
# MODEL_GATEWAY_MODEL=local
# MODEL_GATEWAY_DISABLE_THINKING=
```

```sh
mkdir -p secrets
docker compose --profile llm up -d --build
```

Wait for the API:

```sh
curl -s -o /dev/null -w '%{http_code}\n' http://127.0.0.1:8080/v1/me
# 401 or 200 means it is listening
```

`mise run platform-up` uses the **core** profile. With no Path B keys in `.env`, aigw still targets model-stub. For a real model, put Path B keys in `.env` and use `--profile llm` as above.

`mise run platform-smoke` is the stub-model proof (overall deadline `2m`). Path B jobs can exceed that and the default `MODEL_GATEWAY_TIMEOUT` of `120s` while the judgment wall is `10m`. For a real model, poll `GET /v1/jobs/:id` until `completed` instead of relying on smoke, and raise `MODEL_GATEWAY_TIMEOUT` so it is not shorter than a single pack.

On Linux, if the gateway cannot reach the host, run the model in a container on the same compose network and set `AIGW_OPENAI_BASE_URL=http://<service>:<port>/v1` in `.env`.

### Path B env reference

| Variable | Typical Path B | Purpose |
| --- | --- | --- |
| `AIGW_OPENAI_BASE_URL` | `http://host.docker.internal:11434/v1` | aigw upstream (Ollama/llama.cpp) |
| `MODEL_GATEWAY_MODEL` | `qwen3.5:4b` or `gemma4:12b` | Must match the server’s model id |
| `MODEL_GATEWAY_TIMEOUT` | `120s` (try `300s` if slow) | Outbound judgment HTTP timeout |
| `MODEL_GATEWAY_DISABLE_THINKING` | `1` | Adds `think: false` on chat completions (best-effort; ignored if unsupported) |
| `COACH_JUDGMENT_MAX_WALL_TIME` | `10m` (min `5m`) | Judgment-phase wall budget (separate from analyze) |
| `COACH_MAX_HIDDEN_MUTATION_JUDGMENTS` | `16` (`0`→16; negative→unlimited) | Cap on judged hidden-mutation signals |
| `COACH_MAX_FINDINGS_PER_JUDGMENT_PACK` | `4` | Max findings per model call |
| `COACH_MAX_JUDGMENT_PROMPT_TOKENS` | `3500` | Soft pack split (chars/4 estimator) |
| `COACH_JUDGMENT_FILE_AFFINITY_MIN_FINDINGS` | `5` | Dense paths get dedicated packs |
| `COACH_JUDGMENT_EVIDENCE_WINDOW_LINES` | `15` | ±N lines of evidence around the signal |

Full commented list: [`.env.example`](../.env.example). If jobs hit the judgment wall with few agent rows, lower `COACH_MAX_HIDDEN_MUTATION_JUDGMENTS` or raise `COACH_JUDGMENT_MAX_WALL_TIME` / `MODEL_GATEWAY_TIMEOUT`—do not only shrink pack size.

### 3. Poll the fixture job

Do not use `mise run platform-smoke` as the pass signal for a real model. That command is the Path A stub proof. Its deadline is `2m`. A slow local model can fail it while the lab is fine.

Mint a token and submit the fixture job as in [Optional: inspect a report yourself](#optional-inspect-a-report-yourself). Then poll until the job finishes:

```sh
while true; do
  STATUS=$(curl -s -H "Authorization: Bearer $TOKEN" \
    "http://127.0.0.1:8080/v1/jobs/$JOB" | jq -r .status)
  echo "status=$STATUS"
  case "$STATUS" in
    completed|failed) break ;;
  esac
  sleep 2
done
```

The target is still `coach-smoke` / `fixture-repo`, not your code.

| | Path A | Path B |
| --- | --- | --- |
| Agent text | Fixed sample JSON | From your local model |
| `source` labels | `deterministic` / `agent` | Same |
| `MODEL_GATEWAY_MODEL` | `local` (default) | Must match the server’s model id (Qwen 3.5 or Gemma 4 example above) |
| Pass signal | `platform-smoke: ok` | Poll until `completed`. Do not use `platform-smoke`. |

Wrong model id, unreachable URL, or invalid model JSON means no `source=agent` rows. If you still run smoke, it fails.

---

## Path C: Scan a GitHub.com repository

Scan a remote repo (for example `https://github.com/lousy-agents/coach`) without cloning it. Finish Path A first. Do not start here to try Coach on a Go or TypeScript checkout on disk. A remote scan is not a project check. It does not read a local checkout, a committed policy, or your TypeScript compiler.

Coach accepts the job only if:

1. Your GitHub App installation can read the repository.
2. The signed-in user has a role on that repository (`admin`, `maintain`, `write`, `triage`, or `read`).

Missing repo and unauthorized repo both return `403` `repo_not_authorized`. Coach reads files with the App installation, not with your OAuth login token.

### 1. GitHub OAuth App (sign-in)

GitHub → Settings → Developer settings → **OAuth Apps** → New OAuth App:

| Field | Value |
| --- | --- |
| Application name | e.g. `coach-local` |
| Homepage URL | `http://127.0.0.1:8080` |
| Authorization callback URL | `http://127.0.0.1:8080/oauth/github/callback` |

Leave scopes empty. Save the **Client ID** and create a **Client secret**.

### 2. GitHub App (repo read)

Use the manifest in this repo so permissions match what Coach needs.

**Decide install scope before you click Register.** GitHub will later ask whether to grant the App **one repository** or **all repositories** in the account/org. Prefer a single repo. Administration (read) is wider than Contents: it is requested so Coach can call GitHub's collaborators/permission API at submit time. On GitHub's consent screen this may appear as an Admin-related permission, not as "read source files."

| Permission | Why |
| --- | --- |
| Contents (read) | List and read source files |
| Metadata (read) | Basic repo metadata |
| Administration (read) | Check your access level on the repo (`collaborators/{username}/permission`) |

Webhooks are inactive. The App is private to you.

| File | Use |
| --- | --- |
| [`deploy/compose/platform/github-app.manifest.json`](../deploy/compose/platform/github-app.manifest.json) | Permission definition |
| [`deploy/compose/platform/create-github-app.html`](../deploy/compose/platform/create-github-app.html) | Browser button to register the App |
| [`deploy/compose/platform/complete-github-app-manifest.sh`](../deploy/compose/platform/complete-github-app-manifest.sh) | Saves App ID and private key after GitHub redirects |

```sh
cd deploy/compose/platform
python3 -m http.server 8765
```

Open http://127.0.0.1:8765/create-github-app.html

1. Register on your user account, or under an org you admin.
2. Confirm the name on GitHub (change it if taken) and create the App.
3. You return to the local page with `?code=…`. Within one hour, from the **repo root**:

   ```sh
   ./deploy/compose/platform/complete-github-app-manifest.sh <code>
   ```

4. That creates (gitignored contents under `secrets/`):

   - `secrets/github-app.pem`
   - `secrets/github-app.json` (includes App ID)

5. **Install** the App on the owner of the target repo (link is printed by the script). Grant **only that repo** unless you intentionally accept org- or account-wide read.

**Manual fallback:** create a GitHub App in the UI with the same homepage, inactive webhook, Contents / Metadata / Administration read, not public. Download a private key to `secrets/github-app.pem`.

```sh
chmod 600 secrets/github-app.pem
```

**PEM convention:** Compose always bind-mounts host `secrets/` → `/secrets` in `coach-api` and `coach-worker`. Put the private key at `secrets/github-app.pem` and set `COACH_GITHUB_APP_PRIVATE_KEY_PATH=/secrets/github-app.pem` in `.env`.

Do not commit `.env` or `secrets/*.pem`.

### 3. Configure `.env` and start compose

Default compose has no GitHub credentials until you set them in `.env`:

```sh
cp .env.example .env   # if you have not already
```

Uncomment/set Path C keys (values from the OAuth App and `secrets/github-app.json`):

```dotenv
COACH_GITHUB_OAUTH_CLIENT_ID=Iv1.xxxxxxxx
COACH_GITHUB_OAUTH_CLIENT_SECRET=xxxxxxxx
COACH_GITHUB_OAUTH_REDIRECT_URI=http://127.0.0.1:8080/oauth/github/callback
COACH_GITHUB_APP_ID=123456
COACH_GITHUB_APP_PRIVATE_KEY_PATH=/secrets/github-app.pem

# Optional: larger repos (defaults 5000 files / 50 MiB of Go/TS/TSX source)
# COACH_BASELINE_MAX_FILES=20000
# COACH_BASELINE_MAX_TOTAL_BYTES=104857600
```

Fixture authz bypass and test-mint stay enabled in `compose.yaml` so Path A smoke still works alongside Path C. Anyone who can reach `:8080` can mint a lab principal. Use OAuth for real-repo jobs. Do not expose this stack on a public network.

```sh
mkdir -p secrets
docker compose --profile core up -d --build
curl -s -o /dev/null -w '%{http_code}\n' http://127.0.0.1:8080/v1/me
```

Combine with Path B by keeping Path B keys in the same `.env` and using `--profile llm`.

### 4. Sign in

Open http://127.0.0.1:8080/oauth/github/start

After GitHub consent you get JSON (no fancy UI):

```json
{
  "access_token": "<coach-token>",
  "token_type": "bearer"
}
```

Use that `access_token` as `Authorization: Bearer …` on `/v1`. A raw GitHub token will not work.

```sh
export TOKEN='paste-coach-token-here'
curl -s -H "Authorization: Bearer $TOKEN" http://127.0.0.1:8080/v1/me | jq .
```

You should see your GitHub login. Use this OAuth flow for real repos.

Do **not** test-mint a real GitHub `login` against Path C. Test-mint still checks App access for that login string, but GitHub did not verify that you are that user. That shortcut is for the fixture smoke identity only.

### 5. Submit, poll, fetch report

```sh
# Example: https://github.com/lousy-agents/coach
JOB=$(curl -s -X POST http://127.0.0.1:8080/v1/jobs \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{
    "kind": "repo_baseline_scan",
    "params": {
      "repo_owner": "lousy-agents",
      "repo_name": "coach",
      "ref": "main"
    }
  }' | jq -r .id)

echo "job_id=$JOB"

while true; do
  STATUS=$(curl -s -H "Authorization: Bearer $TOKEN" \
    "http://127.0.0.1:8080/v1/jobs/$JOB" | jq -r .status)
  echo "status=$STATUS"
  case "$STATUS" in
    completed|failed) break ;;
  esac
  sleep 2
done

curl -s -H "Authorization: Bearer $TOKEN" \
  "http://127.0.0.1:8080/v1/jobs/$JOB/report" | jq '{
    job_id, kind, commit_sha, summary,
    deterministic: [.findings[] | select(.source=="deterministic")] | length,
    agent: [.findings[] | select(.source=="agent")] | length,
    diagnostics: (.diagnostics|length)
  }'
```

`ref` is optional (default branch if omitted). Do not send `git_url` or `clone_url` (rejected with `400`).

Success: status `completed`, a `commit_sha`, and findings you can read. That is a remote ref, not your working copy, and not uncommitted files. If you did not set Path B model keys, `source=agent` rows come from the stub. They are not analysis from a model that read the repository. Large repos are slow and may hit size limits; raise `COACH_BASELINE_MAX_*` on the worker or pick a smaller repo.

### Path C problems

| Symptom | Likely cause |
| --- | --- |
| `403` `repo_not_authorized` | No role on the repo; App not installed; App cannot see the repo; or repo does not exist |
| `401` on `/v1/jobs` | Missing/expired Coach token, or you used a GitHub token |
| OAuth callback `400` | Wrong callback URL; expired login attempt; you denied access |
| Job failed / no tree source | Worker missing App ID or private key |
| Job failed auth during fetch | App lacks Contents access or is not installed on that repo |
| Job failed budget / too large | Over 5000 files or 50 MiB of supported source; raise limits or use a smaller repo |
| Slow monorepo job | Normal for remote file-by-file fetch; try a smaller repo first |
| Smoke fails credential check | `GITHUB_TOKEN` / `GH_TOKEN` set in your shell; unset them, or skip smoke while using Path C |

---

## Reading the report

- **`source=deterministic`**: rule-based finding. Same commit and same Coach version should reproduce it.
- **`source=agent`**: model judgment for a named rubric. Extra context, not a replacement for deterministic rows.

Paths A and B only touch the fixture repo. Path C fetches the remote tree over GitHub’s API; Coach still does not write to GitHub.

---

## Limits

- Local lab only (test login, fixed signing key, fixture bypass). Keep it on localhost.
- Advisory reports only; not a CI gate or merge blocker.
- No GitHub writes.
- Go, TypeScript, and TSX only, and only as a file filter on the fixture or the remote ref.
- No PR-history scan. That job is not available.
- No web UI. There is no hosted API. The API on this page stays on localhost.
- You cannot scan arbitrary public OSS without a role on the repo and an App install.

---

## Troubleshooting

| Symptom | Fix |
| --- | --- |
| Smoke: connection refused | `mise run platform-up` first |
| Smoke: credential check failed | Unset `GITHUB_*` / `GH_TOKEN` in that shell |
| No `source=agent` | Model URL/id wrong, gateway cannot reach host, bad JSON, or timeout |
| No `source=deterministic` | Fixture pair mismatch (`coach-smoke` / `fixture-repo`) |
| Host model unreachable | Use `host.docker.internal`, not `localhost`, from inside Docker |
| Postgres errors after git pull | `docker compose --profile core --profile llm down -v` then start again |
| Smoke never sees your GitHub repo | Expected for Path A and B. A remote GitHub repo is Path C, and only with a role plus an App install. |
| Smoke never sees the checkout on disk | Expected. That job is [`coach codesignal`](../README.md#first-run), not this lab. |
| Path C `403` on a public repo | Need a role + App install, not just public read |

---

## Tear down

```sh
mise run platform-down
```

Drop database volume too:

```sh
docker compose --profile core --profile llm down -v --remove-orphans
```

---

## FAQ

**Do I need GitHub apps for the first try?**  
No, if the first try is this lab. Paths A and B use the fixture only. Path C needs OAuth App + GitHub App. If the first try is a checkout on your machine, skip this page and use [`coach codesignal`](../README.md#first-run).

**Does Coach comment on PRs?**  
No. You pull the report from the local API.

**Can I scan github.com/lousy-agents/coach without cloning?**  
Yes (Path C). You need a role on that repo and an installed App that can read it.

**Fake model vs Qwen / Gemma?**  
Fake model proves the pipeline. Qwen 3.5 or Gemma 4 produces real agent text. Both stay labeled `source=agent`.

**What languages?**  
Go, TypeScript, and TSX in the fixture or the remote ref. That is a file filter, not a TypeScript project check. Project checks are the CLI. See [Quick start (TypeScript)](../README.md#typescript-projects).

**How do I know it worked?**  
A: `platform-smoke: ok` means the lab pipeline finished on `coach-smoke` / `fixture-repo`. Agent text on that path is not analysis of your code. B: poll until `completed` on that same fixture. Do not treat `platform-smoke` as the pass signal. C: `completed` means a remote ref was read. It is not your local checkout.

**I want to analyze the repo on my laptop.**  
Stop. Use [`coach codesignal`](../README.md#first-run) for committed Go, TypeScript, and TSX. TypeScript project checks are [a separate CLI contract](../README.md#typescript-projects), not Path A, B, or C.

---

## Commands

These commands do not scan the checkout you are working in.

```sh
# Path A
mise run platform-up
mise run platform-smoke
mise run platform-down

# Path B (Qwen 3.5; edit .env — Gemma 4: MODEL_GATEWAY_MODEL=gemma4:12b)
cp .env.example .env
# set AIGW_OPENAI_BASE_URL, MODEL_GATEWAY_MODEL, MODEL_GATEWAY_TIMEOUT,
# MODEL_GATEWAY_DISABLE_THINKING in .env
ollama pull qwen3.5:4b
mkdir -p secrets
docker compose --profile llm up -d --build   # recreate after .env changes
# poll the fixture job until completed; do not use platform-smoke

# Path C (after App registration + Path C keys in .env)
cd deploy/compose/platform && python3 -m http.server 8765
# browser → register App → ./deploy/compose/platform/complete-github-app-manifest.sh <code>
# set COACH_GITHUB_* in .env; PEM at secrets/github-app.pem
docker compose --profile core up -d --build
open http://127.0.0.1:8080/oauth/github/start
export TOKEN='…'
curl -s -X POST http://127.0.0.1:8080/v1/jobs \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"kind":"repo_baseline_scan","params":{"repo_owner":"lousy-agents","repo_name":"coach","ref":"main"}}'
```
