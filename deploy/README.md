# deploy

Docker Compose files for Coach's optional platform lab and its offline tests. You do not need any of this to use the `coach` CLI. For the CLI, see the [project README](../README.md).

| Folder | What it is |
| --- | --- |
| [`compose/platform/`](./compose/platform/) | Dockerfiles, model gateway configuration, and GitHub App setup files for the platform lab stack. The stack itself is defined in the repository-root [`compose.yaml`](../compose.yaml): API, worker, database, queue, and a model gateway. Start with the [local quickstart](../docs/pilot-local-quickstart.md). The [local platform stack](../docs/development/local-platform.md) page is the operator reference. |
| [`compose/thinproof/`](./compose/thinproof/) | An offline proof that runs a scan against a fake GitHub with no network access. See the [acceptance harness](../docs/architecture/acceptance-harness.md). |
