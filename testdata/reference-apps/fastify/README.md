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
npm ci --ignore-scripts
git init -q && git add -A && git -c user.name=fixture -c user.email=fixture@example.invalid commit -q -m baseline
```

The measured state is `npm ci --ignore-scripts` from the committed `package-lock.json.fixture` (materialized as `package-lock.json`). The lockfile pins the `@prisma/client` file dependency and the framework packages, so the install is reproducible.

## Run

```sh
coach codesignal --baseline --project-config .lousy-agents/coach.json --project-language typescript --fail-on-incomplete-coverage
```

## Expected finding

`GET /users/export` reaches `prisma.user.findMany()` from the routes layer and does not pass through `services`. The expected finding is `architecture.layer_bypass` in `src/routes/users.ts`, with the handler at line 22, the registration at line 19, and the sink at line 23. The `usersRoutes` plugin is registered at `src/app/app.ts` line 8 with prefix `/users`.

`expected.json` records the comparable identity as the `semantic_key`: `architecture.layer_bypass:services:file:src/routes/users.ts#exportUsersHandler->(PrismaClient).findMany`. The anchors are zero-width, so the line fields are informative only.

## Measured on main (9ea6c36d)

Measured 2026-12-05 against the fixture as committed, materialized as above, with the `@prisma/client` file dependency in place.

| Measure | Result |
| --- | --- |
| Project coverage | complete |
| `route_registrations` | 5 |
| `route_registrations_searched` | absent (0) |
| Entered / N | 0 / 5 |
| `architecture.layer_bypass` findings | 0 |
| Exit with `--fail-on-incomplete-coverage` | 0 |

### Known miss

The planted bypass is not reported. The project reports complete, and no diagnostic names the handler or the sink. The two `app.route({ ... })` declarations are not counted as registrations, so N covers only the shorthand calls.

## Expected after #1192

After #1192, Coach names the cause for this app: route handlers on Fastify apps are not read in this release, because the framework's types are not visible to the analysis. Coach reports the layer-bypass search incomplete and names the unread registrations. `--fail-on-incomplete-coverage` exits 0 for that cause and prints a line saying the flag did not fail on it. The planted bypass stays a known miss. `expected.json` holds the measured state on main and the target state after the next-release items, which is not yet measured.

## Caveats

- `vendor/prisma-client/` stands in for `@prisma/client`, because the real client needs generated code. `package.json` declares it as `"@prisma/client": "file:./vendor/prisma-client"`. `npm install` links it at `node_modules/@prisma/client`, so `tsc -p tsconfig.json` resolves the import with no `paths` alias and exits 0. It sits outside every declared layer, so no layer rule applies to it. Coach's sidecar resolves the same package from the stand-in's own `package.json` (`name: "@prisma/client"`), which is what the sink matcher requires. A `paths` alias to `vendor/` also makes `tsc` pass, but it stops the sidecar from recognizing `PrismaClient` as the sink, so a local-receiver sanity variant is not reported.
- The count of 5 matches the five shorthand calls in the source: four on the `usersRoutes` plugin (`GET /`, `GET /:id`, `POST /`, `GET /export`) and one on `app` (`GET /health`).
- `app.route({ ... })` and `register` are not counted. N therefore covers only the shorthand routes, and it is lower than the number of routes the app serves (seven, counting `/status` and `/version`).
