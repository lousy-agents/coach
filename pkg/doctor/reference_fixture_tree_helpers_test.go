package doctor_test

import "io/fs"

// Why a reference in the fixture repository is fine. Each of naiveFalseAlarms is a reason AC-10.2 leaves a target out,
// or a way to write a path, that a checker asking only whether the written path exists would report.
const (
	fineExists       = "exists"
	fineCodeSpan     = "in a code span"
	fineFenced       = "in a fenced block"
	fineIndented     = "in an indented block"
	finePre          = "in a <pre> block"
	fineComment      = "in a comment"
	fineFragment     = "a fragment"
	fineIgnored      = "git-ignored"
	fineSubmodule    = "in a submodule"
	fineAbsolute     = "an absolute path"
	fineHome         = "a home path"
	fineWeb          = "a web address"
	fineOutside      = "outside the repository"
	fineEncoded      = "written as an address"
	fineSkipped      = "below a folder the walk skips"
	finePlaceholder  = "a template placeholder"
	fineNotPath      = "a value that reads as no path"
	fineLine         = "with a line number"
	fineUnreadable   = "in a folder that cannot be read"
	fineNotInstructs = "not in an instruction file"
)

var naiveFalseAlarms = []string{
	fineCodeSpan, fineFenced, fineIndented, finePre, fineComment, fineFragment, fineIgnored, fineSubmodule, fineAbsolute, fineHome,
	fineWeb, fineOutside, fineEncoded, fineSkipped, finePlaceholder, fineLine, fineUnreadable,
}

// storefrontSubmodule is the folder the fixture repository's .gitmodules names, which a plain clone leaves empty.
const storefrontSubmodule = "vendor/ui-kit"

// storefrontUnread are the notices the fixture repository gives for the agent files that Claude Code's import checks do
// not read, though the rule reads all but the skill (#1427's placeholder).
var storefrontUnread = []checkedNotice{
	{Code: "check-failed", Path: "AGENTS.md", Incomplete: true},
	{Code: "check-failed", Path: ".claude/skills/release/SKILL.md", Incomplete: true},
	{Code: "check-failed", Path: ".github/copilot-instructions.md", Incomplete: true},
	{Code: "check-failed", Path: ".github/instructions/web.instructions.md", Incomplete: true},
	{Code: "check-failed", Path: "services/api/AGENTS.md", Incomplete: true},
}

// The fixture repository has two folders that the user who runs doctor may not read: storefrontSecrets, which is
// git-ignored, so a link into it is fine whatever is there, and storefrontPrivate, which is not, so doctor cannot tell.
const (
	storefrontSecrets = "secrets"
	storefrontPrivate = "ops/private"
)

// storefrontUnreadable are the notices for storefrontPrivate, the walk's and the rule's, and none is for
// storefrontSecrets.
var storefrontUnreadable = []checkedNotice{
	{Code: "unreadable-directory", Path: storefrontPrivate, Incomplete: true},
	{Code: "unreadable-file", Path: storefrontPrivate + "/phones.md", Incomplete: true},
}

// storefrontAsReader is fsys as a user sees it who may not read the two folders. The specs may run as root, whom no
// file mode stops.
func storefrontAsReader(fsys linkReadingFS) failingPathsFS {
	failing := map[string]error{}
	for _, denied := range []string{
		"readdir:" + storefrontSecrets, "open:" + storefrontSecrets, "lstat:" + storefrontSecrets + "/README.md",
		"readdir:" + storefrontPrivate, "open:" + storefrontPrivate, "lstat:" + storefrontPrivate + "/phones.md",
	} {
		failing[denied] = fs.ErrPermission
	}
	return failingPathsFS{tree: fsys, failing: failing}
}

// storefront is a small web shop's repository whose instruction files grew with it: some links broke when documents
// moved, and others only look broken. Every reference is labelled where it stands, with «broken TARGET» or «fine WHY»,
// and labelledTree takes the labels out before git commits the files. The code fences are written as ”' because a Go
// raw string cannot hold a backtick, code spans as ”, and two backticks as %%.
var storefront = map[string]string{
	"AGENTS.md": `---
see: docs/architecture.md «fine exists»
references:
  - docs/testing.md «fine exists»
  - docs/deploy-runbook.md «broken docs/deploy-runbook.md»
  - "https://example.com/style-guide" «fine a web address»
  - build/coverage/index.html «fine git-ignored»
requires: ['services/api/openapi.yaml', "services/api/schema.graphql", docker] «fine exists» «broken services/api/schema.graphql» «fine a value that reads as no path»
---

# Storefront

Start with [the architecture overview](docs/architecture.md#services). «fine written as an address»
Tests are described in [Testing](docs/testing.md "How we test"). «fine exists»
The on-call steps are in [the runbook](docs/runbook.md). «broken docs/runbook.md»

## Layout

- [services/](services/) holds one folder per service. «fine exists»
- [packages/web](packages/web/README.md) is the shop's front end. «broken packages/web/README.md»
- [The UI kit](vendor/ui-kit/README.md) is a submodule. «fine in a submodule»
- [Design notes](<docs/Design Notes.md>) explain the checkout page. «fine exists»
- [Checkout flow](docs/Design%20Notes.md) covers the same page. «fine written as an address»
- [Windows setup](docs\setup.md) was written on Windows. «broken docs\setup.md»
- [The old share](docs\legacy.md) kept its Windows name as a file name. «fine exists»

![Services](docs/images/services.svg) «broken docs/images/services.svg»

## Conventions

See [Layout](#layout) before adding a folder. «fine a fragment»
Write links as ''[text](path/to/file.md)'', relative to the file. «fine in a code span»

'''md
[Decision record](docs/adr/0001-title.md) «fine in a fenced block»
'''

To add a service:

1. Copy one that is there, and list it above:

    ~~~md
    - [services/new](services/new/README.md) does something new. «fine in a fenced block»
    ~~~

    The port numbers are in [the port list](docs/ports.md). «broken docs/ports.md»
2. Name its owner, which %% ''[Owner](owners/new.md)'' %% shows how to write. «fine in a code span»

> The first step may also read
>
> '''md
> [services/new](services/new/) is new. «fine in a fenced block»
> '''

An entry with no link text looks like this:

    [](services/new/) «fine in an indented block»

<pre>
[services/new](services/new/) «fine in a <pre> block»
</pre>

<!-- [Old guide](docs/guide.md) moves to the wiki in March. --> «fine in a comment»

The checkout starts at [the handler](services/api/openapi.yaml:12). «fine with a line number»
The front end's types come from [its packages](node_modules/@storefront/types/README.md). «fine below a folder the walk skips»
A new page starts as [its template](packages/web/${PAGE}/index.html). «fine a template placeholder»

After a run, open [the coverage report](build/coverage/index.html). «fine git-ignored»
Local settings live in [.env.local](.env.local). «fine git-ignored»
Logs land in [the log folder](logs/), and nothing in it is committed. «fine git-ignored»
Keys are listed in [the secrets folder](secrets/README.md). «fine git-ignored»
Your own notes go in [your home folder](~/.storefront/notes.md). «fine a home path»
The site serves [the health page](/healthz) itself. «fine an absolute path»
The company's shared rules are [beside this repository](../platform/AGENTS.md). «fine outside the repository»
Questions go to [the team](mailto:storefront@example.com). «fine a web address»
`,
	"CLAUDE.md": `@AGENTS.md

Claude's own rules are in [.claude/rules](.claude/rules). «fine exists»
Ask before you change [the release script](scripts/release.sh). «broken scripts/release.sh»
`,
	".claude/rules/api.md": `---
paths:
  - "services/api/**"
see:
  - ../../services/api/openapi.yaml «fine exists»
  - services/api/openapi.yaml «broken services/api/openapi.yaml»
---
The API is described in [the schema](../../services/api/openapi.yaml). «fine exists»
The error codes are in [errors.md](../../services/api/errors.md). «broken ../../services/api/errors.md»
`,
	".claude/skills/release/SKILL.md": `---
name: release
description: Cut a release
---
Follow [the checklist](references/checklist.md). «fine not in an instruction file»
`,
	".github/copilot-instructions.md": `Read [AGENTS.md](../AGENTS.md) first. «fine exists»
The phone list is in [the private folder](../ops/private/phones.md). «fine in a folder that cannot be read»
Then read [the contribution guide](CONTRIBUTING.md), which moved to the root. «broken CONTRIBUTING.md»
`,
	".github/instructions/web.instructions.md": `---
applyTo: "packages/web/**"
requires: ../../packages/web/package.json «fine exists»
---
Follow [the component guide](../../packages/web/docs/components.md). «broken ../../packages/web/docs/components.md»
`,
	"services/api/AGENTS.md": `The contract is [openapi.yaml](openapi.yaml), beside this file. «fine exists»
Generated clients land in [gen/client.go](gen/client.go). «fine git-ignored»
The whole-repository rules are in [AGENTS.md](../../AGENTS.md). «fine exists»
[Testing](docs/testing.md) is at the root, not here. «broken docs/testing.md»
`,
	"ops/README.md":             "# Operations\n",
	"README.md":                 "Run the shop with [the quick start](docs/quick-start.md). «fine not in an instruction file»\n",
	"CONTRIBUTING.md":           "Send a pull request.\n",
	"docs/architecture.md":      "# Architecture\n\n## Services\n",
	"docs/testing.md":           "# Testing\n",
	"docs/setup.md":             "# Setup\n",
	`docs\legacy.md`:            "Copied from the old share.\n",
	"docs/Design Notes.md":      "# Design notes\n",
	"services/api/openapi.yaml": "openapi: 3.1.0\n",
	"services/api/.gitignore":   "/gen/\n",
	"packages/web/package.json": "{\"name\": \"web\"}\n",
	".gitignore":                "build/\n*.local\nlogs/*\nsecrets/\n",
	".gitmodules":               "[submodule \"ui-kit\"]\n\tpath = vendor/ui-kit\n\turl = https://example.com/ui-kit.git\n",
}
