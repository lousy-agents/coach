# Why did Go use more tokens than TypeScript?

Exploratory: this was worked out after the results were known. `node eval/review-study/exploratory/tokens-per-line.mjs` prints these numbers from the published records.

Means per task, for the 22 tasks that count. "Changed lines" are the lines added or taken away in the change that a review gets: our unfinished start and the coding agent's work together, tests and documentation included. "New tokens" are those that an arm added, without tokens read from the cache.

| Tasks | Number | Changed lines | Blind review | Coach as a tool | Coach's hook | Blind, per line | Tool, per line | Hook, per line |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Go, all | 11 | 634 | 54.6k | 21.2k | 2.3k | 86.0 | 33.4 | 3.6 |
| Go, small programs | 7 | 654 | 47.4k | 19.0k | 1.8k | 72.6 | 29.0 | 2.8 |
| Go, in the expr project | 4 | 601 | 67.1k | 25.1k | 3.0k | 111.7 | 41.7 | 5.0 |
| TypeScript, all | 11 | 325 | 30.6k | 15.5k | 0.2k | 94.3 | 47.8 | 0.6 |

- **The Go changes are twice as large.** Per changed line, a blind review used about as many new tokens in Go as in TypeScript: 86 and 94.
- **Four Go tasks sit in a large project.** They change [expr](https://github.com/expr-lang/expr), which has about 24,000 to 32,000 lines of Go outside its `_test.go` files. A blind review used more there, 67.1k against 47.4k new tokens, although the changes are no larger.
- **The small programs differ as well.** Without tests, the seven Go programs start at about 500 to 620 lines and the TypeScript ones at about 40 to 100, so in Go there is more old code to read.
- **The hook said something in all 11 Go sessions and in 1 of the 11 TypeScript sessions.** Each time, the coding agent had to answer. Otherwise the hook uses no tokens.

This does not show what the language itself costs. The tasks were never matched: the Go and the TypeScript programs differ in size, in the request and in the planted problems. Within TypeScript alone, larger changes did not go with more tokens (correlation 0.04; in Go it is 0.64), so size may not be the whole reason. To separate the language from the task, a study needs the same program and the same request in both languages.
