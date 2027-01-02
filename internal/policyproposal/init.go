package policyproposal

const (
	languageGo         = "go"
	languageTypeScript = "typescript"
)

// UsageError is a refusal the person running the command can act on.
type UsageError struct{ Message string }

func (e *UsageError) Error() string { return e.Message }

// Request is what the command was asked for.
type Request struct {
	// Language is "" where the command line did not say, and the repository then decides.
	Language string
	// Output is the file to create, "" to write nothing.
	Output string
}

// Statuses of an Outcome.
const (
	StatusProposed          = "proposed"
	StatusNoRules           = "no_rules"
	StatusAlreadyConfigured = "already_configured"
	StatusNeedsPrerequisite = "needs_prerequisite"
)

// Kinds of NextAction.
const (
	ActionReviewAndAdopt = "review_and_adopt"
	ActionCommit         = "commit"
	ActionScan           = "scan"
	ActionRestorePolicy  = "restore_policy"
	ActionFixAndRerun    = "fix_and_rerun"
	ActionInstallNode    = "install_node"
	ActionAddCompiler    = "add_compiler"
	ActionAddTSConfig    = "add_tsconfig"
	ActionFetchCompiler  = "fetch_compiler"
)

// NextAction is the one thing to do after the command.
type NextAction struct {
	Kind           string
	RequiresPerson bool
	// Words is the command to run, nil where a person has to decide first.
	Words []string
}

// Outcome is what Init found.
type Outcome struct {
	Status     string
	Revision   string
	Language   string
	PolicyPath string
	// Written is the file Init created, "" if none.
	Written string
	// Policy is nil unless the status is proposed.
	Policy *Policy
	Rules  []Rule
	// Reason says why there is no rule.
	Reason string
	// FileRules are the rules that need no policy.
	FileRules []string
	Cycles    Pairs
	Unrelated Pairs
	// Verification is nil where nothing was proposed, so nothing was checked.
	Verification *Verification
	// OtherLanguages are the languages this proposal does not read.
	OtherLanguages []OtherLanguage
	// UnfollowedPackages are the packages that imports by name were not followed to, so no rule forbids importing them.
	UnfollowedPackages []string
	// NotFollowed are the pairs of packages with an import between them that was not followed, or may be one.
	NotFollowed Pairs
	// UntracedImports are specifiers that reach no file and that no manifest accounts for.
	UntracedImports []string
	// Missing is nil unless the status is needs_prerequisite.
	Missing *Prerequisite
	// InitWords is the command that reruns this proposal.
	InitWords  []string
	NextAction NextAction
}

// Init proposes a policy for repository, and writes it only where request names an output path.
func Init(repository Repository, request Request) (Outcome, error) {
	counts, err := repository.SourceCounts()
	if err != nil {
		return Outcome{}, err
	}
	language := request.Language
	if language == "" {
		language = counts.primary()
	}
	outcome := newOutcome(repository, request, language, counts)
	path, existing, err := policyPathFor(repository, language)
	if err != nil {
		return Outcome{}, err
	}
	outcome.PolicyPath = path
	if existing.Found {
		return alreadyConfigured(outcome, existing), nil
	}
	if language == languageTypeScript {
		return proposeTypeScript(repository, request, outcome)
	}
	return proposeGo(repository, request, counts, outcome)
}

func newOutcome(repository Repository, request Request, language string, counts SourceCounts) Outcome {
	outcome := Outcome{
		Revision:       repository.Revision(),
		Language:       language,
		FileRules:      fileRulesFor(language),
		OtherLanguages: counts.besides(language),
		InitWords:      []string{"coach", "codesignal", "--init"},
	}
	if request.Language != "" {
		outcome.InitWords = append(outcome.InitWords, "--project-language", request.Language)
	}
	return outcome
}
