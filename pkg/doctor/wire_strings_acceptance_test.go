package doctor_test

import (
	"go/ast"
	"go/token"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// wireStrings maps every exported string constant to the exact text an agent reads in a report. The policy makes
// these a spec_version-major surface, so a changed spelling has to change this table too.
var wireStrings = map[string][2]string{
	"NoticeCancelled":                 {string(doctor.NoticeCancelled), "cancelled"},
	"NoticeUnreadableDirectory":       {string(doctor.NoticeUnreadableDirectory), "unreadable-directory"},
	"NoticeCheckFailed":               {string(doctor.NoticeCheckFailed), "check-failed"},
	"NoticeUnreadableFile":            {string(doctor.NoticeUnreadableFile), "unreadable-file"},
	"NoticeSymlinkOutsideRoot":        {string(doctor.NoticeSymlinkOutsideRoot), "symlink-outside-root"},
	"NoticeSymlinkUnresolved":         {string(doctor.NoticeSymlinkUnresolved), "symlink-unresolved"},
	"NoticeLimitReached":              {string(doctor.NoticeLimitReached), "limit-reached"},
	"NoticeSymlinkCycle":              {string(doctor.NoticeSymlinkCycle), "symlink-cycle"},
	"NoticeSymlinkDangling":           {string(doctor.NoticeSymlinkDangling), "symlink-dangling"},
	"NoticeSpecialFile":               {string(doctor.NoticeSpecialFile), "special-file"},
	"NoticeNameNotUTF8":               {string(doctor.NoticeNameNotUTF8), "name-not-utf8"},
	"NoticeIgnoredAgentFile":          {string(doctor.NoticeIgnoredAgentFile), "ignored-agent-file"},
	"NoticePathNotChecked":            {string(doctor.NoticePathNotChecked), "path-not-checked"},
	"NoticeScopeUndecided":            {string(doctor.NoticeScopeUndecided), "scope-undecided"},
	"NoticeExcludedAgentFile":         {string(doctor.NoticeExcludedAgentFile), "excluded-agent-file"},
	"NoticeImportOutsideRoot":         {string(doctor.NoticeImportOutsideRoot), "import-outside-root"},
	"NoticeIgnoreFileNotApplied":      {string(doctor.NoticeIgnoreFileNotApplied), "ignore-file-not-applied"},
	"ReasonHome":                      {string(doctor.ReasonHome), "home"},
	"ReasonUnsupportedPattern":        {string(doctor.ReasonUnsupportedPattern), "unsupported_pattern"},
	"ReasonSymlink":                   {string(doctor.ReasonSymlink), "symlink"},
	"ReasonCanceled":                  {string(doctor.ReasonCanceled), "canceled"},
	"ReasonDeadlineExceeded":          {string(doctor.ReasonDeadlineExceeded), "deadline_exceeded"},
	"ReasonPermission":                {string(doctor.ReasonPermission), "permission"},
	"ReasonNotExist":                  {string(doctor.ReasonNotExist), "not_exist"},
	"ReasonInvalid":                   {string(doctor.ReasonInvalid), "invalid"},
	"ReasonRuleError":                 {string(doctor.ReasonRuleError), "rule_error"},
	"ReasonInvalidFinding":            {string(doctor.ReasonInvalidFinding), "invalid_finding"},
	"ReasonRulePanicked":              {string(doctor.ReasonRulePanicked), "rule_panicked"},
	"ReasonClosed":                    {string(doctor.ReasonClosed), "closed"},
	"ReasonOther":                     {string(doctor.ReasonOther), "other"},
	"ReasonNoLinkFacts":               {string(doctor.ReasonNoLinkFacts), "no_link_facts"},
	"ReasonLoop":                      {string(doctor.ReasonLoop), "loop"},
	"ReasonAbsolute":                  {string(doctor.ReasonAbsolute), "absolute"},
	"ReasonAboveRoot":                 {string(doctor.ReasonAboveRoot), "above_root"},
	"ReasonNotRegular":                {string(doctor.ReasonNotRegular), "not_regular"},
	"ReasonSkipped":                   {string(doctor.ReasonSkipped), "skipped"},
	"ReasonLoadStatus":                {string(doctor.ReasonLoadStatus), "load_status"},
	"ReasonOutOfScope":                {string(doctor.ReasonOutOfScope), "out_of_scope"},
	"ReasonPathAlias":                 {string(doctor.ReasonPathAlias), "path_alias"},
	"ReasonNamedPipe":                 {string(doctor.ReasonNamedPipe), "named_pipe"},
	"ReasonSocket":                    {string(doctor.ReasonSocket), "socket"},
	"ReasonDevice":                    {string(doctor.ReasonDevice), "device"},
	"ReasonIrregular":                 {string(doctor.ReasonIrregular), "irregular"},
	"ReasonNonUTF8Name":               {string(doctor.ReasonNonUTF8Name), "non_utf8_name"},
	"ReasonTooLong":                   {string(doctor.ReasonTooLong), "too_long"},
	"SeverityCritical":                {string(doctor.SeverityCritical), "critical"},
	"SeverityHigh":                    {string(doctor.SeverityHigh), "high"},
	"SeverityMedium":                  {string(doctor.SeverityMedium), "medium"},
	"SeverityLow":                     {string(doctor.SeverityLow), "low"},
	"SeverityInfo":                    {string(doctor.SeverityInfo), "info"},
	"ConfidenceHigh":                  {string(doctor.ConfidenceHigh), "high"},
	"ConfidenceMedium":                {string(doctor.ConfidenceMedium), "medium"},
	"ConfidenceLow":                   {string(doctor.ConfidenceLow), "low"},
	"BasisDeterministic":              {string(doctor.BasisDeterministic), "deterministic"},
	"BasisHeuristic":                  {string(doctor.BasisHeuristic), "heuristic"},
	"EdgeOK":                          {string(doctor.EdgeOK), "ok"},
	"EdgeMissingTarget":               {string(doctor.EdgeMissingTarget), "missing-target"},
	"EdgeNotRegular":                  {string(doctor.EdgeNotRegular), "not-regular"},
	"EdgeNotText":                     {string(doctor.EdgeNotText), "not-text"},
	"EdgeTooLarge":                    {string(doctor.EdgeTooLarge), "too-large"},
	"EdgeUnreadable":                  {string(doctor.EdgeUnreadable), "unreadable"},
	"EdgeHome":                        {string(doctor.EdgeHome), "home"},
	"EdgeAbsolute":                    {string(doctor.EdgeAbsolute), "absolute"},
	"EdgePathTraversal":               {string(doctor.EdgePathTraversal), "path-traversal"},
	"EdgeExcluded":                    {string(doctor.EdgeExcluded), "excluded"},
	"EdgeAlreadyRead":                 {string(doctor.EdgeAlreadyRead), "already-read"},
	"EdgeGlued":                       {string(doctor.EdgeGlued), "glued"},
	"EdgeInHTML":                      {string(doctor.EdgeInHTML), "in-html"},
	"NoticeHarnessBehaviorUnverified": {string(doctor.NoticeHarnessBehaviorUnverified), "harness-behavior-unverified"},
	"EdgeSymlinkOutside":              {string(doctor.EdgeSymlinkOutside), "symlink-outside"},
	"EdgeTooDeep":                     {string(doctor.EdgeTooDeep), "too-deep"},
	"NoticeInvalidUTF8":               {string(doctor.NoticeInvalidUTF8), "invalid-utf8"},
	"NoticeFrontmatterUnparsed":       {string(doctor.NoticeFrontmatterUnparsed), "frontmatter-unparsed"},
	"ReasonNotAMapping":               {string(doctor.ReasonNotAMapping), "not_a_mapping"},
	"ReasonInvalidYAML":               {string(doctor.ReasonInvalidYAML), "invalid_yaml"},
	"ReasonTooManyAliases":            {string(doctor.ReasonTooManyAliases), "too_many_aliases"},
	"ReasonTooDeep":                   {string(doctor.ReasonTooDeep), "too_deep"},
	"ReasonLeadingComma":              {string(doctor.ReasonLeadingComma), "leading_comma"},
	"ReasonUnsupportedYAML":           {string(doctor.ReasonUnsupportedYAML), "unsupported_yaml"},
	"ScopeFull":                       {string(doctor.ScopeFull), "full"},
	"ScopePaths":                      {string(doctor.ScopePaths), "paths"},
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
