package doctor_test

import "regexp"

// Why an @ in the import fixture is fine. Each of naiveImportAlarms is a way to write one that a checker would report
// that only asks whether what follows an @ exists.
const (
	fineLoaded      = "loads"
	fineMention     = "a person or a team"
	finePackage     = "a package"
	finePinned      = "a package with a version"
	fineDecorator   = "a decorator"
	fineAtRule      = "a CSS at-rule"
	fineAlias       = "a path alias"
	fineHandle      = "a name with a dot"
	fineDomain      = "a domain, or an address on one"
	fineLineNumber  = "a file and a line number"
	fineCall        = "a decorator or a call that ends like a file"
	fineMaybe       = "maybe a package or code, with a finding that does not block"
	fineEscaped     = "written with a backslash before the @"
	fineHTML        = "in HTML"
	fineAttribute   = "in a tag's attribute"
	fineLinkTitle   = "in a link's address or title"
	fineDefinition  = "in a link definition"
	fineFrontmatter = "in frontmatter"
	fineItemCode    = "in a list item's code span"
	fineItemComment = "in a list item's comment"
	fineEmail       = "an email address"
	fineQuoted      = "in quotes or brackets"
	fineOutsideRepo = "outside the repository, with its own finding"
	fineNotLoaded   = "in a file Claude Code does not load"
)

var naiveImportAlarms = []string{
	fineMention, finePackage, finePinned, fineDecorator, fineAtRule, fineAlias, fineHandle, fineDomain, fineLineNumber, fineCall, fineMaybe, fineCodeSpan, fineFenced,
	fineIndented, fineComment, fineHTML, fineAttribute, fineLinkTitle, fineDefinition, fineFrontmatter, fineItemCode, fineItemComment,
	fineOutsideRepo,
}

var importLinePattern = regexp.MustCompile(`@`)

// harborsideOutside are the imports of the fixture that lead out of the repository, which doctor/external-claude-import
// reports and which never block.
var harborsideOutside = []string{"~/.harborside/notes.md", "/etc/harborside/rules.md", "../platform/CLAUDE.md"}

// harborsideMaybe are the names in the fixture that no file has and that may be a file's or a package's. Each gets a
// finding of low severity, which never blocks.
var harborsideMaybe = []string{"harborside/chart.js", "app/prices.ts", "seed.py", "tsconfig/strictest/tsconfig.json", "services/openapi.yaml"}

// harborside is a small booking service's repository, whose Claude Code files hold imports among everything else people
// write with an @. Each is labelled where it stands, as storefront's references are.
var harborside = map[string]string{
	"CLAUDE.md": `---
description: Rules the @docs/owners.md team keeps «fine in frontmatter»
---

# Harborside

@docs/architecture.md «fine loads»
@docs/style.md «broken docs/style.md»

Read @docs/testing.md, then @docs/release.md. «fine loads» «broken docs/release.md»
The commands are in @package.json for all apps (see @docs/architecture.md). «fine loads»
The scripts are listed in @package.json, by name. «broken package.json,»
The service limits are in @services/limits.yaml and @services/limits.ts here. «broken services/limits.yaml» «broken services/limits.ts»
On Windows, read @docs\windows.md first, then @docs\setup.json, and go on. «broken docs\windows.md» «broken docs\setup.json»
Follow **@docs/naming.md** and [the checklist in @docs/checklist.md](https://example.com/checklist). «broken docs/naming.md» «broken docs/checklist.md»
Start at @docs/architecture.md#services for the map. «fine loads»

- git workflow @docs/git.md «broken docs/git.md»
- @./docs/testing.md covers the test layout. «fine loads»
  It goes on in @./docs/testing-ui.md for the front end. «broken ./docs/testing-ui.md»
- Database

    @docs/database.md «broken docs/database.md»

> @docs/quotes.md has the words we use with guests. «broken docs/quotes.md»

| Area | Rules |
| --- | --- |
| Billing | @docs/billing.md | «broken docs/billing.md»

## People

Ask @maria or @harborside/billing before you change prices. «fine a person or a team»
@ops is on call at night, and @sam.lee by day. «fine a name with a dot» «fine a person or a team»
Mail goes to help@harborside.md or billing@example.com. «fine an email address»
Only accounts of @harborside.org can sign in. «fine a domain, or an address on one»
Follow @harborside@hachyderm.org for news, and @ops:harborside.org for alarms. «fine a domain, or an address on one»
Or follow @harborside@social.harborside.md there, and @ops:harborside.md here. «fine a domain, or an address on one»
The rule starts at @docs/style.md:12 and @services/limits.yaml:4 has an example. «fine a file and a line number»

## Packages

Install @types/node, @harborside/ui and @angular/core here. «fine a package»
Pin @angular/core@17.0.0 and @types/react@18 for now. «fine a package with a version»
Our own code is imported from @/components and @app/models. «fine a path alias»
Our compiler settings extend @tsconfig/strictest/tsconfig.json as they are. «fine maybe a package or code, with a finding that does not block»
The bot runs on @slack/bolt and @socket.io/component-emitter. «fine a package»
Graphs come from @harborside/chart.js and the prices from @app/prices.ts here. «fine maybe a package or code, with a finding that does not block»
Run @seed.py once on a new machine. «fine maybe a package or code, with a finding that does not block»

## Code words

Mark a slow test with @pytest.fixture or @Slow. «fine a decorator»
@Component({selector}) and @app.route("/health") are only names here. «fine a decorator»
@Import(app.config.json) loads a config class. «fine a decorator»
Routes are written @app.get, @app.post and @app.patch in the API. «fine a decorator or a call that ends like a file»
Fake the clock with @mock.patch and no other way. «fine a decorator or a call that ends like a file»
@CsvFileSource(prices.csv, seasons.csv) feeds the price tests. «fine a decorator or a call that ends like a file»
@media and @tailwind go in the theme file alone. «fine a CSS at-rule»
Write \@docs/style.md when you mean the words. «fine written with a backslash before the @»
The text (@docs/style.md) and "@docs/style.md" stay as they are. «fine in quotes or brackets»

Use ''@docs/style.md'' to import a file, or %% ''@docs/style.md'' %% to show how. «fine in a code span»
Run ''cat @docs/gone-one.md | less'' to read it. «fine in a code span»

'''md
@docs/example.md «fine in a fenced block»
'''

1. Add the import:

   ~~~md
   See @docs/example.md «fine in a fenced block»
   ~~~

An example with no fence:

    @./docs/example.md «fine in an indented block»

<!-- @docs/old-style.md moves to the wiki in March. --> «fine in a comment»
<!--
@docs/older-style.md «fine in a comment»
-->
The guide <!-- was @docs/guide.md once --> is gone. «fine in a comment»

<details>
@docs/details.md «fine in HTML»
</details>

<template>
  <button @click="save.js">Save</button> «fine in HTML»
</template>

See <a title="open @docs/title.md now" href="https://example.com">the help</a>. «fine in a tag's attribute»
And [the plan](https://example.com "open @docs/plan.md now") for spring. «fine in a link's address or title»

[plan]: https://example.com "open @docs/plan.md now" «fine in a link definition»

- To read one, run ''cat @docs/gone-two.md | less'' first. «fine in a list item's code span»
- Prices <!-- see @docs/prices.md --> change in May. «fine in a list item's comment»

@~/.harborside/notes.md «fine outside the repository, with its own finding»
Shared rules: @/etc/harborside/rules.md and @../platform/CLAUDE.md «fine outside the repository, with its own finding»
`,
	".claude/rules/api.md": `---
paths: "services/**"
---
The contract is @../../services/openapi.yaml «fine loads»
The error codes are in @../../services/errors.yaml «broken ../../services/errors.yaml»
A path is read from this file's folder, so @services/openapi.yaml is not there. «fine maybe a package or code, with a finding that does not block»
`,
	"docs/architecture.md": `# Architecture

Each service has a page: @services/booking.md and @services/pricing.md «fine loads» «broken services/pricing.md»
`,
	"docs/services/booking.md": "# Booking\n\nTimes are kept as @../times.md says. «broken ../times.md»\n",
	"docs/testing.md":          "# Testing\n",
	"docs/owners.txt":          "maria\n",
	"README.md":                "Start with @docs/quick-start.md «fine in a file Claude Code does not load»\n",
	"package.json":             "{\"name\": \"harborside\"}\n",
	"services/openapi.yaml":    "openapi: 3.1.0\n",
}
