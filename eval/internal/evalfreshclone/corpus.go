package evalfreshclone

// Corpus is the fixed list of small public external repositories, pinned to
// commits so a rerun measures the same trees. Changing the list changes what
// the ratio means, so a change belongs in its own PR.
var Corpus = []Repo{
	{Name: "pflag", URL: "https://github.com/spf13/pflag", SHA: "f046c9c1eac1eb9eef807a7ff4a1b052da2eaec9", Language: Go},
	{Name: "go-isatty", URL: "https://github.com/mattn/go-isatty", SHA: "c44dc0b9c702c76577fdb7898032969e0611efc2", Language: Go},
	{Name: "commander", URL: "https://github.com/tj/commander.js", SHA: "6d7d1143f1a681dae2116f216cf255212a6208f8", Language: TypeScript},
	{Name: "is", URL: "https://github.com/sindresorhus/is", SHA: "e9c026c611c1160eaad50da00be4e676b626018f", Language: TypeScript},
}
