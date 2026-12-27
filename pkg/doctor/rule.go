package doctor

import "context"

// Rule is a check a caller adds to a run. Run asks each rule for its ID once, before the walk, and calls Check once,
// after the built-in checks, in the order of Input.Rules. Run refuses at the first rule, in index order, it cannot
// run, and asks no later rule its id; for two rules with one id it names the first such pair. Rule never gains a method: a new ability arrives as a new
// RuleInput field or as an optional interface Run looks for, as it looks for FileLocal, so a rule written today keeps
// compiling.
//
// A rule is the caller's own code, run in the caller's process: the library hands it only RuleInput, but
// does not stop it reading anything else, os.ReadFile included. A rule that panics in Check gets a check-failed notice
// with reason rule_panicked, its findings are left out, and every other finding stays; so does one that panics in
// FileLocal, which a scoped run asks. A panic in ID, which Run asks before the walk, ends the run with ErrInvalidInput. A
// nil Rule in Input.Rules is refused with ErrInvalidInput. A nil value of a rule type whose
// Check dereferences it reports rule_panicked; one whose ID dereferences it ends the run with ErrInvalidInput, as any
// panic in ID does. A panic in a goroutine the rule starts cannot be recovered and ends the caller's process, as in any
// Go program.
type Rule interface {
	// ID returns the rule's id: two or more segments joined by "/", such as "acme/no-secrets", each made of ASCII
	// letters, digits, ".", "_" and "-" and starting with a letter or digit, 128 bytes at most. The first segment is
	// the rule's namespace; "doctor", in any case, belongs to the built-in rules. Run refuses an id outside this form,
	// one in the doctor namespace, and two rules with one id, compared as bytes, each with ErrInvalidInput. The error
	// names the rule by its 0-based index in Input.Rules, in one of these forms, which are not API:
	//
	//	doctor: invalid input: Input.Rules[3] is nil
	//	doctor: invalid input: Input.Rules[3]: its id is not namespace/name
	//	doctor: invalid input: Input.Rules[3]: its id is in the doctor namespace
	//	doctor: invalid input: Input.Rules[1] and Input.Rules[3] have one id
	//	doctor: invalid input: Input.Rules[3] panicked in ID
	ID() string
	// Check returns the rule's findings. An error other than ErrOutOfScope makes the run incomplete, with a check-failed
	// notice with reason rule_error that names the rule, and the findings returned with it are left out, as go/analysis leaves out an
	// analyzer's diagnostics when it fails. Once the caller's context has ended, what a rule returned without an
	// error is kept; one that returns an error then gets no notice, its findings are left out, and the run's
	// cancelled notice says why, while one that panics then keeps its rule_panicked notice beside cancelled. The
	// error itself never reaches the report or Run's error, since its text may name host paths; to see it, log it
	// inside the rule or a wrapper of it.
	//
	// Each finding must meet the custom-finding contract. The rule sets:
	//   - RuleVersion, 1 or more;
	//   - Severity, Confidence and Basis, each one of the values this package defines; none may be empty;
	//   - Blocking;
	//   - Path, a repo-relative path in fs.ValidPath form, valid UTF-8 and at most 4,096 bytes, or "." for a finding
	//     about the whole tree; it may name a path the walk did not admit, as a finding about a missing file does;
	//   - Range, nil for a whole file and always nil at ".", or 1-based lines that do not end before they start, with
	//     both columns or neither, none negative, and on one line an EndColumn no smaller than its StartColumn;
	//   - Problem and Remediation, each holding text other than white space in the part the report keeps; the library
	//     replaces their invalid UTF-8 and then, when one is longer than 4,096 bytes, cuts it at a character boundary
	//     and ends it with "…", the whole within 4,096 bytes, so a rule's own trailing "…" reads the same as a cut.
	//     White space is what unicode.IsSpace reports, so a zero-width character such as U+200B counts as text. The
	//     part the report keeps is the whole text up to 4,096 bytes and its first 4,093 bytes beyond that, so text
	//     that starts after that part is refused. The report carries both as the rule wrote
	//     them, so do not echo file content in them;
	//   - Subject and Evidence, which the library cuts to 1,024 bytes and whose invalid UTF-8 it replaces, keeping a
	//     Truncated the rule set;
	//   - RelatedLocations, each with a Path and Range valid as above, one at "." with no range, which the library cuts to
	//     Limits.MaxRelatedLocations, adding the number it cut to the rule's own RelatedLocationsLeftOut, which must
	//     not be negative and stops at the largest int.
	//
	// The library sets ID and Fingerprint, replacing whatever the rule put there, and sets RuleID to the rule's id;
	// RuleID may be left empty or set to the rule's own id. A finding that breaks the contract, including one whose
	// RuleID names another rule, is left out of the report, and the rule gets one check-failed notice with reason
	// invalid_finding, counting what was left out in detail.count and naming the fields at fault in detail.fields. Of
	// the findings that meet it, the first Limits.MaxFindingsPerRule in the report's order are kept, and the rest are
	// counted in a limit-reached notice; findings that tie on every key of that order keep the order Check returned
	// them in. When a rule's findings both break the contract and pass the limit, its check-failed notice comes before
	// its limit-reached notice.
	//
	// Check must not call runtime.Goexit, as t.FailNow and t.Fatal do: Run cannot recover from it and may not return.
	//
	// A finding's Fingerprint is computed from the rule's id, Path, Subject and Evidence (Evidence left out when Range
	// is nil), and how many of the rule's findings that meet the contract and share all four come before it, ordered
	// by Path, then Range (none first, then by start line, start column, end line and end column), then the order
	// Check returned them; a rule that leaves Subject and Evidence
	// empty gets fingerprints that depend only on the path and that count. Its priority, the other findings' priority,
	// the Limits.MaxFindingsPerRule cut and the order of findings at other locations never change it; RuleVersion is
	// left out on purpose. So return findings at one location in a deterministic order, and change a rule's id when its
	// condition changes enough that baselines should start again. docs/doctor/spec.md ("Custom rules") gives the
	// contract in full.
	Check(ctx context.Context, in RuleInput) ([]Finding, error)
}

// Facts is what a run learned about the tree, which rules check.
type Facts struct {
	// AgentFiles lists the admitted files a built-in check applies to, in UTF-8 byte order.
	AgentFiles []string `json:"agent_files"`
	// FileCount is how many files the walk admitted, links to files included.
	FileCount int `json:"file_count"`
	// Files lists every file the walk admitted, in UTF-8 byte order, when Input.ListFiles is set, and is nil
	// otherwise; the copy a custom rule gets in RuleInput always lists them. It is empty, not nil, when the caller
	// asked and the walk admitted none, so its JSON reads [] then and is left out only when it was not asked for.
	Files []string `json:"files,omitzero"`
	// ApplyTo records, in path order, what VS Code reads as the applyTo of each GitHub Copilot instruction file that
	// gives one it can read: the text that says which files the instructions are for. The values are repository data,
	// cut to documented lengths, and the whole list is bounded by Limits.MaxApplyToBytes (docs/doctor/spec.md,
	// "Frontmatter").
	ApplyTo []PathPatterns `json:"apply_to"`
	// RulePaths records, in path order, the patterns that the paths of each .claude/rules file gives, as Claude Code reads
	// them: split at commas, with braces written out. A rule with no entry here is loaded for every file, or is not
	// loaded. It is bounded by Limits.MaxRulePathsBytes, as ApplyTo is by its limit.
	RulePaths []PathPatterns `json:"rule_paths"`
	// Edges lists the Claude @imports the run followed, in the order it followed them: the import roots, Claude
	// Code's memory files and the AGENTS.md files it reads by default, in path order, then each hop's imported files. It holds at most
	// Limits.MaxEdges entries, and as many again that are no import, such as those of status glued (docs/doctor/spec.md, "Imports").
	Edges []Edge `json:"edges"`
}

// PathPatterns is what the frontmatter of the agent file at Path gives to say which files it is for. A link that leads to
// the same file gives it an entry of its own.
type PathPatterns struct {
	Path string `json:"path"`
	// Values holds the strings in order: the one that applyTo gives, or each pattern of a rule's paths. Each invalid
	// UTF-8 byte is replaced with U+FFFD, and each is cut to 1,024 bytes, which its Truncated marks.
	Values []RepositoryText `json:"values"`
	// ValuesLeftOut counts the values after the 100th, which the report leaves out.
	ValuesLeftOut int `json:"values_left_out"`
	// LeftOut is true when the entry would take its list past its limit, Limits.MaxApplyToBytes or
	// Limits.MaxRulePathsBytes: Values is then empty, and the run is incomplete.
	LeftOut bool `json:"left_out"`
}

// RuleInput is everything a custom rule is given: what the run learned, and a way to read the files it admitted. New
// fields may be added, so a rule that builds one for its own tests should use a keyed literal.
type RuleInput struct {
	// Facts are the run's facts once the built-in checks have run. Facts.Files lists every admitted file, whether or
	// not Input.ListFiles is set. Each rule gets its own copy, so a change to it reaches neither the report nor
	// another rule.
	Facts Facts
	// Reader reads the files the walk admitted, by the paths Facts.Files lists. An Edge's To can name a file the walk
	// did not admit, such as an import of a git-ignored file, which Claude Code still loads: Reader refuses it, so a
	// rule that checks imports decides whether one is broken by its Status, never by whether Reader can read its To.
	Reader FileReader
}

// FileReader reads files by repo-relative path. fstest.MapFS, *osfs.FS and any fs.ReadFileFS implement it, so a
// rule's own tests can pass one, for example os.DirFS(dir).(fs.ReadFileFS), and it never gains a method, so neither
// they nor a hand-written fake stop satisfying it.
//
// The one Run gives a rule reads exactly the paths in Facts.Files, compared as bytes, at most Limits.MaxFileBytes of
// each. At a link's path it reads the file the walk found the link leads to, even one the ignore rules leave out at
// its own path, as a harness loads it there. A clone holds the link but not an ignored target, so there the link
// dangles and the walk does not admit it (it gets a symlink-dangling notice): a rule that reads a path it expects,
// such as an Edge's To or a fixed name, should report the failed read as could-not-read, never as clean. For any
// other name it
// makes no FS call and returns an error that errors.Is fs.ErrNotExist, whether or not the FS holds that name, an
// Edge's To the walk did not admit included. Its errors hold only constant text: an FS error of kind fs.ErrNotExist,
// fs.ErrPermission, fs.ErrInvalid or fs.ErrClosed keeps that kind for errors.Is and none of its text, while one of
// any other kind, and a file over the limit, give an error of no kind. RuleInput carries no limits, so treat an error
// of no kind as could-not-read.
//
// While Check runs, once the caller's context has ended a read returns the context's error, and a read in which the
// caller's FS panics returns an error that wraps ErrInvalidInput and ends the run. Once Check has returned, every
// read, one that starts then and one still in flight, returns an error that errors.Is fs.ErrClosed, whether or not
// the context has ended, as a closed os.File does; only a read in which the FS panics returns the ErrInvalidInput
// error instead, and the run, which no longer waits on that rule, is not changed.
//
// Reads are neither budgeted nor cached: each opens the file again, bounded in size by MaxFileBytes and in time by the
// context. The reader is safe for concurrent use but serializes nothing, so a rule that reads from several goroutines
// needs a caller's FS that is safe for concurrent reads. Closing it when Check returns does not wait for reads in
// flight, so that a blocked FS cannot hold Run past the caller's deadline: a rule that leaves reads running can make
// calls into the caller's FS that finish after Run has returned.
type FileReader interface {
	ReadFile(name string) ([]byte, error)
}

// FileLocal is an optional method of a Rule. A rule whose FileLocal returns true needs only the files that a run names, so
// it also runs in a scoped run (Input.Paths); any other rule does not, and a scoped run lists it in scope.rules_skipped.
// In a scoped run, RuleInput.Facts.Files holds the files that were named, and the path of a link to one where a full run
// reports it there. RuleInput.Reader reads those, and no others, not even one that a named file links to: for a file that
// was not named it returns ErrOutOfScope. A rule that needs such a file returns
// that error, and must not report the file as missing.
type FileLocal interface {
	FileLocal() bool
}
