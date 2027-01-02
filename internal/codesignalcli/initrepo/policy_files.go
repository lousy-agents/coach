package initrepo

import (
	"errors"
	"fmt"

	"github.com/lousy-agents/coach/internal/codesignalcli/gitrepo"
	"github.com/lousy-agents/coach/internal/codesignalcli/projectconfig"
	"github.com/lousy-agents/coach/internal/policyproposal"
)

// CheckPolicy holds a policy to the size and schema a scan reads.
func (r *Repository) CheckPolicy(content []byte) error {
	if len(content) > projectconfig.MaxBytes {
		return fmt.Errorf("it is larger than %d bytes", projectconfig.MaxBytes)
	}
	_, err := projectconfig.Parse(content)
	return err
}

// Policy reads the file on disk, and the committed one where nothing is on disk.
func (r *Repository) Policy(repoPath string) (policyproposal.ExistingPolicy, error) {
	existing, err := r.policy(repoPath)
	if err == nil {
		return existing, nil
	}
	if repoPath == projectconfig.DefaultPath && !errors.As(err, new(*gitrepo.OperationalError)) {
		return policyproposal.ExistingPolicy{}, nil
	}
	return policyproposal.ExistingPolicy{}, refusedPolicy(err)
}

func (r *Repository) policy(repoPath string) (policyproposal.ExistingPolicy, error) {
	onDisk, err := projectconfig.SelectOnDisk(r.root, repoPath)
	if err != nil {
		return policyproposal.ExistingPolicy{}, err
	}
	if onDisk.Path != "" {
		config, err := projectconfig.Parse(onDisk.Content)
		if err != nil {
			return policyproposal.ExistingPolicy{}, &invalidPolicy{path: repoPath, cause: err}
		}
		return existingPolicy(config, true), nil
	}
	committed, err := gitrepo.FileExistsAtRevision(projectconfig.NewGitRunner(), r.root, r.revision, repoPath)
	if err != nil || !committed {
		return policyproposal.ExistingPolicy{}, err
	}
	config, err := projectconfig.LoadForReadiness(r.root, r.revision, repoPath)
	if err != nil {
		return policyproposal.ExistingPolicy{}, err
	}
	return existingPolicy(config, false), nil
}

func existingPolicy(config projectconfig.Config, onDisk bool) policyproposal.ExistingPolicy {
	language := config.Language
	if language == "" {
		language = projectconfig.LanguageGo
	}
	return policyproposal.ExistingPolicy{Found: true, OnDisk: onDisk, Language: string(language)}
}

type invalidPolicy struct {
	path  string
	cause error
}

func (e *invalidPolicy) Error() string {
	return "the policy at " + e.path + " is invalid: " + e.cause.Error()
}

// refusedPolicy keeps a failure to ask git apart from a verdict on the file.
func refusedPolicy(err error) error {
	if errors.As(err, new(*gitrepo.OperationalError)) {
		return err
	}
	return &policyproposal.UsageError{Message: err.Error()}
}
