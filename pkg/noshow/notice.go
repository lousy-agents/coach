package noshow

import "slices"

// Notice reports a path the run could not read, chose not to read, or cut off. It is never a finding. Its Detail holds
// a slice, so == cannot compare two notices: compare them with reflect.DeepEqual or slices.ContainsFunc, and do not use
// one as a map key.
type Notice struct {
	// Code names what happened. Read Incomplete rather than infer it from the code: symlink-outside-root,
	// harness-behavior-unverified and path-not-checked have both values, and a later version can decide another code case by case too.
	Code NoticeCode `json:"code"`
	// Path is repo-relative, or the folder where the run stopped.
	Path string `json:"path"`
	// Incomplete is whether this notice marks the run incomplete.
	Incomplete bool `json:"incomplete"`
	// Detail holds structured fields for the code. It never holds error text from the file system, the operating
	// system or the caller, which differs between machines, and never a symbolic link's text, which can name a host
	// path.
	Detail NoticeDetail `json:"detail,omitzero"`
}

// NoticeDetail holds a notice's structured fields. A field a code does not use is empty and left out of the JSON.
type NoticeDetail struct {
	Reason NoticeReason `json:"reason,omitempty"`
	// Limit names the limit that cut the run, by its field name in inputs.limits, on a limit-reached notice.
	Limit string `json:"limit,omitempty"`
	// Value is that limit's value.
	Value int64 `json:"value,omitempty"`
	// IgnoreSource names, on a limit-reached notice for max_ignore_steps, the ignore file whose patterns took the most steps:
	// the path of a .gitignore, or info_exclude or global_excludes for content that the caller passed.
	IgnoreSource string `json:"ignore_source,omitempty"`
	// Count is how many entries a name-not-utf8 notice stands for, or how many of a rule's findings were left out, on a
	// custom rule's check-failed notice with reason invalid_finding or any rule's max_findings_per_rule limit-reached notice.
	Count int `json:"count,omitempty"`
	// Line and Column place an invalid-utf8, frontmatter-unparsed, import-outside-root or scope-undecided notice in its file:
	// the 1-based line, and the 1-based byte column within it, counted after a leading UTF-8 BOM is dropped
	// (docs/noshow/spec.md, "Text").
	Line   int `json:"line,omitempty"`
	Column int `json:"column,omitempty"`
	// RuleID names the custom rule a check-failed notice is about, or the rule a max_findings_per_rule limit-reached one
	// is, under the key a finding uses, rule_id, so a caller can join the two.
	RuleID string `json:"rule_id,omitempty"`
	// RuleIDs names, in byte order, the rules that a scope-undecided notice is about.
	RuleIDs []string `json:"rule_ids,omitempty"`
	// Fields names, in byte order, the finding fields whose clause of the custom-finding contract a custom rule's
	// left-out findings broke, on a check-failed notice with reason invalid_finding: basis, confidence, path,
	// problem, range, related_locations, related_locations_left_out, remediation, rule_id, rule_version or severity.
	// The slice makes Notice a type == cannot compare.
	Fields []string `json:"fields,omitempty"`
	// Fix says, in fixed words, how to fix the file, on a frontmatter-unparsed notice, or what makes the run able to tell, on
	// a harness-behavior-unverified or scope-undecided one.
	Fix string `json:"fix,omitempty"`
	// HarnessLoads marks a notice about a file that a coding agent loads all the same. On a symlink-outside-root notice
	// it makes the run incomplete, since the run cannot read what the agent does. On an ignored-agent-file notice the
	// run read and checked the file too.
	HarnessLoads bool `json:"harness_loads,omitempty"`
	// NeedsApproval marks what Claude Code loads from outside the repository only once someone has approved the
	// project's external imports: a rule that is a link out of it, and an import that leads there.
	NeedsApproval bool `json:"needs_approval,omitempty"`
	// Assumption names, on a harness-behavior-unverified notice, the entry of inputs.harness_assumptions that says what the
	// run takes for granted. Harness is the coding agent it is about, and HarnessVersion the version it was checked against.
	Assumption     string `json:"assumption,omitempty"`
	Harness        string `json:"harness,omitempty"`
	HarnessVersion string `json:"harness_version,omitempty"`
}

// NoticeCode names the kind of a notice. docs/noshow/spec.md lists each code with its Incomplete value in this version.
type NoticeCode string

const (
	// NoticeCancelled marks a run whose context ended. Reasons: canceled, deadline_exceeded, other.
	NoticeCancelled NoticeCode = "cancelled"
	// NoticeUnreadableDirectory marks a directory that could not be listed, whose listing was malformed (a name that
	// is not one path segment, a name twice, or a nil entry), or that lists a name that is not UTF-8 where a check
	// applies. Reasons: permission, not_exist, invalid, closed, other, non_utf8_name. An FS whose root listing fails
	// with fs.ErrInvalid is refused instead, but a malformed root listing gives invalid at ".".
	NoticeUnreadableDirectory NoticeCode = "unreadable-directory"
	// NoticeUnreadableFile marks a file a check needs, such as an agent file, that could not be opened, or whose path holds no regular file.
	// Reasons: permission, not_exist, invalid, closed, other, not_regular.
	NoticeUnreadableFile NoticeCode = "unreadable-file"
	// NoticeSymlinkOutsideRoot marks a symbolic link whose target is outside the tree. The run never reads the
	// target. Where a coding agent loads what is there, at an agent file's path or at or above an agent location, the
	// detail's harness_loads is true and the notice marks the run incomplete; anywhere else, or where claudeMdExcludes
	// keeps the file from loading, it does not. Reasons: absolute, above_root.
	NoticeSymlinkOutsideRoot NoticeCode = "symlink-outside-root"
	// NoticeSymlinkUnresolved marks a symbolic link the run could not follow where that leaves a check undecided: at
	// an agent file's path, at or above a catalog path or a harness's directory indicator, or at a subdirectory's own
	// .claude or .claude/rules, or anywhere for reasons other than not_exist and loop. One that leads to nothing where
	// noshow/dangling-agent-link reports it is not among them. Reasons: no_link_facts,
	// not_exist, loop, permission, invalid, closed, other, too_long, non_utf8_name.
	NoticeSymlinkUnresolved NoticeCode = "symlink-unresolved"
	// NoticeSymlinkDangling marks a symbolic link at any other path whose target is missing or loops. No check
	// applies there, or noshow/dangling-agent-link decides it, so it does not mark the run incomplete. Reasons: not_exist, loop.
	NoticeSymlinkDangling NoticeCode = "symlink-dangling"
	// NoticeSymlinkCycle marks a symbolic link to a directory that holds it or to the root, or, inside a copy through
	// a link, to a folder the copy is already inside. The walk does not enter it; what a harness would load behind it
	// it also loads by a shorter path, or the import checks follow it there, so it does not mark the run incomplete.
	NoticeSymlinkCycle NoticeCode = "symlink-cycle"
	// NoticeSpecialFile marks a named pipe, socket, device or other irregular file, or a link to one, at a path no
	// check applies to. The run never opens it, and the notice does not mark the run incomplete. Reasons:
	// named_pipe, socket, device, irregular.
	NoticeSpecialFile NoticeCode = "special-file"
	// NoticeNameNotUTF8 marks a directory that lists files whose names are not valid UTF-8, at a path no check applies
	// to. The walk admits none of them, and the notice gives their count, never their bytes. It does not mark the run
	// incomplete.
	NoticeNameNotUTF8 NoticeCode = "name-not-utf8"
	// NoticeIgnoredAgentFile marks an agent file, or a folder at or above an agent location, that an ignore rule
	// skips. A file that an agent loads by its name is read and checked all the same, and the detail's harness_loads is
	// true; anything else is left out on purpose. The notice does not mark the run incomplete.
	NoticeIgnoredAgentFile NoticeCode = "ignored-agent-file"
	// NoticeExcludedAgentFile marks a file that Claude Code would load, but for claudeMdExcludes in the repository's own
	// .claude/settings.json. The run follows no import in it, as Claude Code does not, so the notice does not mark the run
	// incomplete.
	NoticeExcludedAgentFile NoticeCode = "excluded-agent-file"
	// NoticeImportOutsideRoot marks a Claude @import that Claude Code may load from outside the tree, where the run never
	// looks, so nothing checks what it says or imports. Its detail places the import. Reasons: home, absolute, above_root,
	// symlink.
	NoticeImportOutsideRoot NoticeCode = "import-outside-root"
	// NoticeIgnoreFileNotApplied marks a .gitignore, or a .gitmodules a missing target made the run read, that applies
	// nothing, as in git: reason symlink for a symbolic link of that name, which git 2.32 and later refuse to follow. Every clone of the
	// repository applies nothing from it too, so the notice does not mark the run incomplete.
	NoticeIgnoreFileNotApplied NoticeCode = "ignore-file-not-applied"
	// NoticeLimitReached marks where a limit cut the run off. Its detail names the limit and its value; for
	// max_findings_per_rule, at ".", it also names the rule and counts the findings left out.
	NoticeLimitReached NoticeCode = "limit-reached"
	// NoticeCheckFailed marks a check that could not decide its result. Reasons unsupported_pattern and too_long: the
	// path is .claude/settings.json, whose claudeMdExcludes the run could not apply, in part or at all, and detail.count
	// is how many patterns it does not know, or how many there are. Reasons rule_error, rule_panicked and
	// invalid_finding: the path is ".", and detail.rule_id names the custom rule whose Check returned an error, panicked,
	// or returned findings that break the finding contract, which detail.count counts and detail.fields names and the
	// report leaves out.
	NoticeCheckFailed NoticeCode = "check-failed"
	// NoticeInvalidUTF8 marks an agent file whose content is not valid UTF-8. The run still reads it, and replaces
	// each invalid byte with U+FFFD only in the strings it copies into the report, so the notice does not mark the run
	// incomplete. Its detail places the first invalid byte.
	NoticeInvalidUTF8 NoticeCode = "invalid-utf8"
	// NoticeFrontmatterUnparsed marks an agent file whose frontmatter holds a key that the run looks for, and from which
	// it could not read any (docs/noshow/spec.md, "Frontmatter"), so the notice marks the run incomplete. Its detail
	// places the first such key and says how to fix the file. Reasons: invalid_yaml, not_a_mapping, too_long,
	// too_many_aliases, too_deep, leading_comma, unsupported_yaml. Where the agent is known to read no key either, a rule
	// or a Copilot instruction file gets a finding instead.
	NoticeFrontmatterUnparsed NoticeCode = "frontmatter-unparsed"
	// NoticeHarnessBehaviorUnverified marks a place in this repository where what a coding agent does is not known, and the
	// run goes by an assumption, which the detail names. The run also works out what follows if the assumption is wrong, and
	// the notice marks it incomplete only when that would change a blocking finding, or when it cannot tell.
	NoticeHarnessBehaviorUnverified NoticeCode = "harness-behavior-unverified"
	// NoticePathNotChecked marks one of Input.Paths that a scoped run has nothing to check at: no file is there, it lies in
	// a folder that the walk skips by name, or it is a folder, whose files the run does not look for. Only the last marks the
	// run incomplete, since the caller likely meant what is in it. Reasons: not_exist, skipped, not_regular.
	NoticePathNotChecked NoticeCode = "path-not-checked"
	// NoticeScopeUndecided marks a file of a scoped run where the rules in detail.rule_ids would need more of the tree than
	// the run reads, or "." for a custom rule. It gives no finding of theirs there, but for path_alias on an import, where a
	// full run may only word the finding in another way, and detail.fix says what decides the rules, or what to do there. It never
	// marks the run incomplete, and Scope.FullScanAdvised is true beside it. Reasons: load_status, with the line and column of
	// the first text that names a file and loads nothing for it where one is why; path_alias, with those of the first such
	// path; and out_of_scope, for a custom rule that returned ErrOutOfScope.
	NoticeScopeUndecided NoticeCode = "scope-undecided"
)

// NoticeReason is a fixed, machine-readable reason, derived with errors.Is and never copied from an error's text.
type NoticeReason string

const (
	ReasonCanceled         NoticeReason = "canceled"
	ReasonDeadlineExceeded NoticeReason = "deadline_exceeded"
	ReasonPermission       NoticeReason = "permission"
	ReasonNotExist         NoticeReason = "not_exist"
	ReasonInvalid          NoticeReason = "invalid"
	// ReasonRuleError: a custom rule's Check returned an error, so the report has none of its findings.
	ReasonRuleError NoticeReason = "rule_error"
	// ReasonInvalidFinding: a custom rule returned findings that break the finding contract (docs/noshow/spec.md,
	// "Custom rules"); the report leaves those out and keeps the rule's other findings.
	ReasonInvalidFinding NoticeReason = "invalid_finding"
	// ReasonRulePanicked: a custom rule's Check panicked, so the report has none of its findings; the panic's value
	// is never copied.
	ReasonRulePanicked NoticeReason = "rule_panicked"
	ReasonClosed       NoticeReason = "closed"
	ReasonOther        NoticeReason = "other"
	// ReasonNoLinkFacts: the FS does not implement fs.ReadLinkFS, so the run cannot tell where a link leads.
	ReasonNoLinkFacts NoticeReason = "no_link_facts"
	// ReasonLoop: following the link took more than 40 links, as a loop of links does.
	ReasonLoop NoticeReason = "loop"
	// ReasonAbsolute: the link's text is an absolute path, which the library never resolves; a relative link works
	// on every clone.
	ReasonAbsolute NoticeReason = "absolute"
	// ReasonAboveRoot: the link's text climbs above the root.
	ReasonAboveRoot NoticeReason = "above_root"
	// ReasonHome: the import's path starts with ~/, the home folder.
	ReasonHome NoticeReason = "home"
	// ReasonUnsupportedPattern: a pattern in claudeMdExcludes uses glob syntax the library does not read, such as !(a|b),
	// so it cannot tell which files the pattern excludes.
	ReasonUnsupportedPattern NoticeReason = "unsupported_pattern"
	// ReasonNotRegular: an agent file's path holds a named pipe, socket, device or other irregular file.
	ReasonNotRegular NoticeReason = "not_regular"
	ReasonNamedPipe  NoticeReason = "named_pipe"
	ReasonSocket     NoticeReason = "socket"
	ReasonDevice     NoticeReason = "device"
	ReasonIrregular  NoticeReason = "irregular"
	// ReasonNonUTF8Name: the directory lists a directory, or a name at an agent file's path, that is not valid UTF-8.
	ReasonNonUTF8Name NoticeReason = "non_utf8_name"
	// ReasonSymlink: the .gitignore or .gitmodules is a symbolic link, which git does not follow, or an import leads out of
	// the tree through one.
	ReasonSymlink NoticeReason = "symlink"
	// ReasonTooLong: following the link would read more than 4096 bytes of link text, as Linux's PATH_MAX bounds, or, on a
	// check-failed notice, claudeMdExcludes holds more patterns than the run applies, or, on a frontmatter-unparsed one, the
	// frontmatter is longer than Claude Code reads.
	ReasonTooLong NoticeReason = "too_long"
	// ReasonNotAMapping: the frontmatter is valid YAML but not one mapping: a list, text, or several documents.
	ReasonNotAMapping NoticeReason = "not_a_mapping"
	// ReasonInvalidYAML: the frontmatter is not valid YAML, nor is it with quotes put around the values that need them.
	ReasonInvalidYAML NoticeReason = "invalid_yaml"
	// ReasonTooManyAliases: the frontmatter holds more YAML aliases, or aliases in longer text, than Claude Code is known
	// to read.
	ReasonTooManyAliases NoticeReason = "too_many_aliases"
	// ReasonTooDeep: the frontmatter nests lists or mappings more than 1,000 deep, or, in what the YAML parser reads, more than
	// 16 deep where the innermost is in brackets or braces.
	ReasonTooDeep NoticeReason = "too_deep"
	// ReasonLeadingComma: a value in the frontmatter starts with a comma, which Claude Code takes for text and YAML for a
	// mistake.
	ReasonLeadingComma NoticeReason = "leading_comma"
	// ReasonUnsupportedYAML: the frontmatter holds something that the library cannot read, such as a character from U+10F700
	// to U+10F804, which it needs for its own ends.
	ReasonUnsupportedYAML NoticeReason = "unsupported_yaml"
	// ReasonSkipped: the path lies in a folder that the walk skips by name, such as node_modules.
	ReasonSkipped NoticeReason = "skipped"
	// ReasonLoadStatus: whether Claude Code loads the file, or how many imports lead to it, depends on files that a scoped
	// run does not read.
	ReasonLoadStatus NoticeReason = "load_status"
	// ReasonPathAlias: an @ path that starts with / may be a path alias of a web project, which only the whole tree tells.
	ReasonPathAlias NoticeReason = "path_alias"
	// ReasonOutOfScope: a custom rule needs a file that a scoped run was not given.
	ReasonOutOfScope NoticeReason = "out_of_scope"
)

// noticeMarksIncomplete gives, per code, whether a notice marks the run incomplete (DR-8): only a notice that can
// leave a path some check applies to undecided does. A path no check applies to, or one deliberately not read,
// gets a code of its own that does not. A symlink-outside-root notice does where a coding agent loads what the link
// leads to, which its harness_loads says.
var noticeMarksIncomplete = map[NoticeCode]bool{
	NoticeCancelled:            true,
	NoticeUnreadableDirectory:  true,
	NoticeUnreadableFile:       true,
	NoticeSymlinkOutsideRoot:   false,
	NoticeSymlinkUnresolved:    true,
	NoticeSymlinkDangling:      false,
	NoticeSymlinkCycle:         false,
	NoticeSpecialFile:          false,
	NoticeNameNotUTF8:          false,
	NoticeIgnoredAgentFile:     false,
	NoticeExcludedAgentFile:    false,
	NoticeImportOutsideRoot:    true,
	NoticeIgnoreFileNotApplied: false,
	NoticeLimitReached:         true,
	NoticeCheckFailed:          true,
	NoticeInvalidUTF8:          false,
	NoticeFrontmatterUnparsed:  true,
	// The run decides this one case by case (noticeUnverified).
	NoticeHarnessBehaviorUnverified: false,
	// A scoped run decides these two case by case (notChecked, openRules.notices).
	NoticePathNotChecked: false,
	NoticeScopeUndecided: false,
}

func newNotice(code NoticeCode, path string, detail NoticeDetail) Notice {
	incomplete := noticeMarksIncomplete[code] || code == NoticeSymlinkOutsideRoot && detail.HarnessLoads ||
		code == NoticePathNotChecked && detail.Reason == ReasonNotRegular
	return Notice{Code: code, Path: path, Incomplete: incomplete, Detail: detail}
}

// equal reports whether other is the same notice. Notice holds a slice, detail.fields, so == cannot compare it.
func (n Notice) equal(other Notice) bool {
	return n.Code == other.Code && n.Path == other.Path && n.Incomplete == other.Incomplete && n.Detail.equal(other.Detail)
}

func (d NoticeDetail) equal(other NoticeDetail) bool {
	return d.Reason == other.Reason && d.Limit == other.Limit && d.Value == other.Value && d.IgnoreSource == other.IgnoreSource && d.Count == other.Count &&
		d.Line == other.Line && d.Column == other.Column && d.RuleID == other.RuleID && d.Fix == other.Fix &&
		d.HarnessLoads == other.HarnessLoads && d.NeedsApproval == other.NeedsApproval && d.Assumption == other.Assumption &&
		d.Harness == other.Harness && d.HarnessVersion == other.HarnessVersion && slices.Equal(d.Fields, other.Fields) && slices.Equal(d.RuleIDs, other.RuleIDs)
}

func reasonDetail(reason NoticeReason) NoticeDetail { return NoticeDetail{Reason: reason} }
