package noshow_test

import (
	"go/ast"
	"go/token"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// wireStrings maps every exported string constant to the exact text an agent reads in a report. The policy makes
// these a spec_version-major surface, so a changed spelling has to change this table too.
var wireStrings = map[string][2]string{
	"NoticeCancelled":                 {string(noshow.NoticeCancelled), "cancelled"},
	"NoticeUnreadableDirectory":       {string(noshow.NoticeUnreadableDirectory), "unreadable-directory"},
	"NoticeCheckFailed":               {string(noshow.NoticeCheckFailed), "check-failed"},
	"NoticeUnreadableFile":            {string(noshow.NoticeUnreadableFile), "unreadable-file"},
	"NoticeSymlinkOutsideRoot":        {string(noshow.NoticeSymlinkOutsideRoot), "symlink-outside-root"},
	"NoticeSymlinkUnresolved":         {string(noshow.NoticeSymlinkUnresolved), "symlink-unresolved"},
	"NoticeLimitReached":              {string(noshow.NoticeLimitReached), "limit-reached"},
	"NoticeSymlinkCycle":              {string(noshow.NoticeSymlinkCycle), "symlink-cycle"},
	"NoticeSymlinkDangling":           {string(noshow.NoticeSymlinkDangling), "symlink-dangling"},
	"NoticeSpecialFile":               {string(noshow.NoticeSpecialFile), "special-file"},
	"NoticeNameNotUTF8":               {string(noshow.NoticeNameNotUTF8), "name-not-utf8"},
	"NoticeIgnoredAgentFile":          {string(noshow.NoticeIgnoredAgentFile), "ignored-agent-file"},
	"NoticePathNotChecked":            {string(noshow.NoticePathNotChecked), "path-not-checked"},
	"NoticeScopeUndecided":            {string(noshow.NoticeScopeUndecided), "scope-undecided"},
	"NoticeExcludedAgentFile":         {string(noshow.NoticeExcludedAgentFile), "excluded-agent-file"},
	"NoticeImportOutsideRoot":         {string(noshow.NoticeImportOutsideRoot), "import-outside-root"},
	"NoticeIgnoreFileNotApplied":      {string(noshow.NoticeIgnoreFileNotApplied), "ignore-file-not-applied"},
	"ReasonHome":                      {string(noshow.ReasonHome), "home"},
	"ReasonUnsupportedPattern":        {string(noshow.ReasonUnsupportedPattern), "unsupported_pattern"},
	"ReasonSymlink":                   {string(noshow.ReasonSymlink), "symlink"},
	"ReasonCanceled":                  {string(noshow.ReasonCanceled), "canceled"},
	"ReasonDeadlineExceeded":          {string(noshow.ReasonDeadlineExceeded), "deadline_exceeded"},
	"ReasonPermission":                {string(noshow.ReasonPermission), "permission"},
	"ReasonNotExist":                  {string(noshow.ReasonNotExist), "not_exist"},
	"ReasonInvalid":                   {string(noshow.ReasonInvalid), "invalid"},
	"ReasonRuleError":                 {string(noshow.ReasonRuleError), "rule_error"},
	"ReasonInvalidFinding":            {string(noshow.ReasonInvalidFinding), "invalid_finding"},
	"ReasonRulePanicked":              {string(noshow.ReasonRulePanicked), "rule_panicked"},
	"ReasonClosed":                    {string(noshow.ReasonClosed), "closed"},
	"ReasonOther":                     {string(noshow.ReasonOther), "other"},
	"ReasonNoLinkFacts":               {string(noshow.ReasonNoLinkFacts), "no_link_facts"},
	"ReasonLoop":                      {string(noshow.ReasonLoop), "loop"},
	"ReasonAbsolute":                  {string(noshow.ReasonAbsolute), "absolute"},
	"ReasonAboveRoot":                 {string(noshow.ReasonAboveRoot), "above_root"},
	"ReasonNotRegular":                {string(noshow.ReasonNotRegular), "not_regular"},
	"ReasonSkipped":                   {string(noshow.ReasonSkipped), "skipped"},
	"ReasonLoadStatus":                {string(noshow.ReasonLoadStatus), "load_status"},
	"ReasonOutOfScope":                {string(noshow.ReasonOutOfScope), "out_of_scope"},
	"ReasonPathAlias":                 {string(noshow.ReasonPathAlias), "path_alias"},
	"ReasonNamedPipe":                 {string(noshow.ReasonNamedPipe), "named_pipe"},
	"ReasonSocket":                    {string(noshow.ReasonSocket), "socket"},
	"ReasonDevice":                    {string(noshow.ReasonDevice), "device"},
	"ReasonIrregular":                 {string(noshow.ReasonIrregular), "irregular"},
	"ReasonNonUTF8Name":               {string(noshow.ReasonNonUTF8Name), "non_utf8_name"},
	"ReasonTooLong":                   {string(noshow.ReasonTooLong), "too_long"},
	"SeverityCritical":                {string(noshow.SeverityCritical), "critical"},
	"SeverityHigh":                    {string(noshow.SeverityHigh), "high"},
	"SeverityMedium":                  {string(noshow.SeverityMedium), "medium"},
	"SeverityLow":                     {string(noshow.SeverityLow), "low"},
	"SeverityInfo":                    {string(noshow.SeverityInfo), "info"},
	"ConfidenceHigh":                  {string(noshow.ConfidenceHigh), "high"},
	"ConfidenceMedium":                {string(noshow.ConfidenceMedium), "medium"},
	"ConfidenceLow":                   {string(noshow.ConfidenceLow), "low"},
	"BasisDeterministic":              {string(noshow.BasisDeterministic), "deterministic"},
	"BasisHeuristic":                  {string(noshow.BasisHeuristic), "heuristic"},
	"EdgeOK":                          {string(noshow.EdgeOK), "ok"},
	"EdgeMissingTarget":               {string(noshow.EdgeMissingTarget), "missing-target"},
	"EdgeNotRegular":                  {string(noshow.EdgeNotRegular), "not-regular"},
	"EdgeNotText":                     {string(noshow.EdgeNotText), "not-text"},
	"EdgeTooLarge":                    {string(noshow.EdgeTooLarge), "too-large"},
	"EdgeUnreadable":                  {string(noshow.EdgeUnreadable), "unreadable"},
	"EdgeHome":                        {string(noshow.EdgeHome), "home"},
	"EdgeAbsolute":                    {string(noshow.EdgeAbsolute), "absolute"},
	"EdgePathTraversal":               {string(noshow.EdgePathTraversal), "path-traversal"},
	"EdgeExcluded":                    {string(noshow.EdgeExcluded), "excluded"},
	"EdgeAlreadyRead":                 {string(noshow.EdgeAlreadyRead), "already-read"},
	"EdgeGlued":                       {string(noshow.EdgeGlued), "glued"},
	"EdgeInHTML":                      {string(noshow.EdgeInHTML), "in-html"},
	"NoticeHarnessBehaviorUnverified": {string(noshow.NoticeHarnessBehaviorUnverified), "harness-behavior-unverified"},
	"EdgeSymlinkOutside":              {string(noshow.EdgeSymlinkOutside), "symlink-outside"},
	"EdgeTooDeep":                     {string(noshow.EdgeTooDeep), "too-deep"},
	"NoticeInvalidUTF8":               {string(noshow.NoticeInvalidUTF8), "invalid-utf8"},
	"NoticeFrontmatterUnparsed":       {string(noshow.NoticeFrontmatterUnparsed), "frontmatter-unparsed"},
	"ReasonNotAMapping":               {string(noshow.ReasonNotAMapping), "not_a_mapping"},
	"ReasonInvalidYAML":               {string(noshow.ReasonInvalidYAML), "invalid_yaml"},
	"ReasonTooManyAliases":            {string(noshow.ReasonTooManyAliases), "too_many_aliases"},
	"ReasonTooDeep":                   {string(noshow.ReasonTooDeep), "too_deep"},
	"ReasonLeadingComma":              {string(noshow.ReasonLeadingComma), "leading_comma"},
	"ReasonUnsupportedYAML":           {string(noshow.ReasonUnsupportedYAML), "unsupported_yaml"},
	"ScopeFull":                       {string(noshow.ScopeFull), "full"},
	"ScopePaths":                      {string(noshow.ScopePaths), "paths"},
}

// exportedConstants returns the exported constant names declared in the package files directly under root.
func exportedConstants(root string) []string {
	var names []string
	for _, source := range goSources(root, false) {
		if packageDir(source) == "." {
			names = append(names, exportedConstantsIn(source.file)...)
		}
	}
	return names
}

func exportedConstantsIn(file *ast.File) []string {
	var names []string
	for _, decl := range file.Decls {
		if gen, ok := decl.(*ast.GenDecl); ok && gen.Tok == token.CONST {
			names = append(names, exportedNamesIn(&ast.File{Decls: []ast.Decl{gen}})...)
		}
	}
	return names
}

var _ = Describe("the report's wire strings", func() {
	It("spell every exported string constant exactly as the report contract does (D-4, AC-8.5)", func() {
		for name, pair := range wireStrings {
			Expect(pair[0]).To(Equal(pair[1]), name)
		}
	})

	It("cover every exported constant, so a new code or enum value is pinned when it is added", func() {
		var unpinned []string
		for _, name := range exportedConstants(libraryRoot) {
			if _, pinned := wireStrings[name]; !pinned {
				unpinned = append(unpinned, name)
			}
		}

		Expect(unpinned).To(BeEmpty())
	})
})
