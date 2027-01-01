# Fastify reference application

A small Fastify 5 application written from the Fastify getting-started and routing guides. It exercises `coach codesignal` on the framework's common shapes: shorthand route methods (`fastify.get`, `fastify.post`, `app.get`), full `app.route({ ... })` declarations, and a plugin registered with `register` and a `prefix`. It is a fixture, not a runnable service.

It carries one planted layer bypass. See `expected.json`.

## Files

Every file ends in `.fixture` so that the repository does not treat it as a live project. Remove the suffix to materialize it.

- `package.json.fixture`, `tsconfig.json.fixture`: dependencies and compiler settings.
- `.lousy-agents/coach.json.fixture`: the layer policy. `required_layer` is `services`.
- `src/app/app.ts`: registers the Prisma plugin and the `usersRoutes` plugin under `/users`, an inline `/health` handler, and two `app.route({ ... })` declarations.
- `src/app/server.ts`: starts the server.
- `src/routes/users.ts`: the `usersRoutes` plugin, with three shorthand handlers and the planted bypass at `GET /users/export`.
- `src/services/users.ts`: the required layer.
- `src/data/prisma.ts`, `src/data/prisma-plugin.ts`: the data layer, and a `fastify-plugin` that decorates the instance with the client.
- `vendor/prisma-client/`: a stand-in for `@prisma/client` (see Caveats).

## Materialize

Coach reads the repository's git history, so the copy must be a repository.

```sh
find . -name '*.fixture' -exec sh -c 'mv "$1" "${1%.fixture}"' _ {} \;
git init -q && git add -A && git -c user.name=fixture -c user.email=fixture@example.invalid commit -q -m baseline
```

The measured state needs no install of the app's dependencies. Coach skips every `node_modules` directory; the sidecar serves the committed `vendor/prisma-client` at a virtual `node_modules/@prisma/client` from its own `package.json`, so the sink resolves with or without an install, and the only installed package the measurement depends on is the TypeScript compiler. `package-lock.json.fixture` is kept so a reader can install the app and run `tsc` on it; the measurement does not depend on that install.

## Run

```sh
coach codesignal --baseline --project-config .lousy-agents/coach.json --project-language typescript --fail-on-incomplete-coverage
```

## Expected finding

`GET /users/export` reaches `prisma.user.findMany()` from the routes layer and does not pass through `services`. The expected finding is `architecture.layer_bypass` in `src/routes/users.ts`, with the handler at line 22, the registration at line 19, and the sink at line 23. The `usersRoutes` plugin is registered at `src/app/app.ts` line 8 with prefix `/users`.

`expected.json` records the comparable identity as the `semantic_key`: `architecture.layer_bypass:services:file:src/routes/users.ts#exportUsersHandler->(PrismaClient).findMany`. The anchors are zero-width, so the line fields are informative only.

## Measured on main (2960327e)

Measured 2026-12-07 against the fixture as committed, materialized as above, with this repository's TypeScript compiler as the only package beside it. `cmd/coach/reference_apps_acceptance_test.go` holds each scan to `expected.json`'s `measured_on_main`, and fails when a key there is missing.

| Measure | Result |
| --- | --- |
| Project coverage | incomplete |
| Causes | `ts_reachability_framework_types_unavailable` (once, naming `src/app/app.ts`), `ts_reachability_no_route_sources` (once) |
| `route_registrations` | 7 |
| `route_registrations_searched` | absent (0) |
| `architecture.layer_bypass` findings | 0 |
| Exit, default and with `--fail-on-incomplete-coverage` | 0 |
| Strict-flag exemption line | printed |
| Unqualified "No active CodeSignal findings." | not printed |

### Known miss

The planted bypass is not reported. Route handlers on Fastify apps are not read in this release, because the framework's types are not visible to the analysis, and Coach says so: it reports the layer-bypass search incomplete and prints no all-clear. `--fail-on-incomplete-coverage` exits 0 for that cause and prints a line saying the flag did not fail on it. Coach skips every `node_modules` directory; the sidecar serves the committed `vendor/prisma-client` at a virtual `node_modules/@prisma/client` from its own `package.json`, so the sink resolves with or without an install, and the only installed package the measurement depends on is the TypeScript compiler.

### History: before #1192

Before #1192, #1226 and #1265, main reported coverage complete with 5 route registrations and no cause, so the miss was silent. `expected.json` keeps those numbers in `measured_before_1192`; no spec reads that block.

## Caveats

- `vendor/prisma-client/` stands in for `@prisma/client`, because the real client needs generated code. `package.json` declares it as `"@prisma/client": "file:./vendor/prisma-client"`. `npm install` links it at `node_modules/@prisma/client`, so `tsc -p tsconfig.json` resolves the import with no `paths` alias and exits 0. It sits outside every declared layer, so no layer rule applies to it. Coach's sidecar resolves the same package from the stand-in's own `package.json` (`name: "@prisma/client"`), which is what the sink matcher requires. A `paths` alias to `vendor/` also makes `tsc` pass, but it stops the sidecar from recognizing `PrismaClient` as the sink, so a local-receiver sanity variant is not reported.
- The count of 7 is the five shorthand calls in the source (four on the `usersRoutes` plugin: `GET /`, `GET /:id`, `POST /`, `GET /export`, and one on `app`: `GET /health`) plus the two `app.route({ ... })` declarations (`/status` and `/version`), which are options-object registrations. `register` is not counted.
