# internal

The implementation behind the `coach` CLI and the optional platform lab. Go does not let code outside this module import packages under `internal/`, so you cannot use them as a library. To use Coach's analysis from your own code, see [`pkg/`](../pkg/README.md).

## What is here

| Area | Packages |
| --- | --- |
| The `coach codesignal` command | [`codesignalcli`](./codesignalcli/): reads a repository or diff, runs the analysis, and prints the report. [`gitpath`](./gitpath/): which tree paths Git will check out. |
| Bridges to other languages | [`jsbridge`](./jsbridge/): the JSON protocol behind the [Node.js bindings](../js/semantics/README.md). [`projectbridge`](./projectbridge/): the protocol between the Go project model and its TypeScript compiler helper. |
| Optional platform lab | [`coachapi`](./coachapi/): jobs, reports, and the HTTP API contract. [`authn`](./authn/): sign-in and access tokens. [`authz`](./authz/): checks that a user may scan a repository. [`agentloop`](./agentloop/): runs a model's tool calls through a fixed list of allowed tools. [`modelgateway`](./modelgateway/): the one place that sends a request to a model and checks its answer. [`rubrics`](./rubrics/): the versioned instructions a model uses to judge code. See the [local quickstart](../docs/pilot-local-quickstart.md). |
| Tests and repository checks | [`acceptanceharness`](./acceptanceharness/), [`acceptancecienv`](./acceptancecienv/), [`acceptancestyle`](./acceptancestyle/), [`fakegithub`](./fakegithub/), [`sourcelayout`](./sourcelayout/), [`tstestutil`](./tstestutil/), and test-only packages that check the repository's own tooling: [`agentworkflows`](./agentworkflows/) and [`claudehooks`](./claudehooks/) for agent workflows and hooks, and [`validationtasks`](./validationtasks/) for the `mise` tasks and CI configuration. |

Most packages have a package doc. Read it with `go doc ./internal/<name>`. The packages that hold only tests have none. [ADR-007](../docs/architecture/ADR-007-layered-ports-and-adapters.md) describes how the packages are layered.
