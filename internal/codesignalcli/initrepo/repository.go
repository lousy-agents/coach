// Package initrepo is the repository that coach codesignal --init reads and adds a policy to.
package initrepo

import (
	"fmt"
	"os"
	"path"
	"path/filepath"

	"github.com/lousy-agents/coach/internal/codesignalcli/configauthoring"
	"github.com/lousy-agents/coach/internal/codesignalcli/gitrepo"
	"github.com/lousy-agents/coach/internal/codesignalcli/projectconfig"
	"github.com/lousy-agents/coach/internal/policyproposal"
)

// Repository is one Git repository at its HEAD.
type Repository struct {
	root     string
	revision string
}

var _ policyproposal.Repository = (*Repository)(nil)

// Open resolves the repository that holds dir, and its HEAD.
func Open(dir string) (*Repository, error) {
	revision, err := gitrepo.ResolveBaselineRevision(dir)
	if err != nil {
		return nil, err
	}
	root, err := gitrepo.RepositoryRoot(dir)
	if err != nil {
		return nil, err
	}
	return &Repository{root: root, revision: revision}, nil
}

// Revision is HEAD's commit.
func (r *Repository) Revision() string { return r.revision }

// EntryExists is whether anything, a symbolic link included, is at outputPath on disk or at HEAD.
func (r *Repository) EntryExists(outputPath string) (bool, error) {
	clean, err := configauthoring.ValidateOutputShape(outputPath)
	if err != nil {
		return false, refusedOutput(outputPath, err)
	}
	_, err = os.Lstat(filepath.Join(r.root, filepath.FromSlash(clean)))
	if os.IsNotExist(err) {
		return gitrepo.FileExistsAtRevision(projectconfig.NewGitRunner(), r.root, r.revision, clean)
	}
	if err != nil {
		return false, refusedOutput(outputPath, err)
	}
	return true, nil
}

// Create writes content to a new file. It makes .lousy-agents when that is the missing parent, and no other directory.
func (r *Repository) Create(outputPath string, content []byte) error {
	if path.Dir(outputPath) == path.Dir(configauthoring.DefaultSuggestConfigRel) {
		if err := configauthoring.EnsureDefaultSuggestConfigDir(r.root); err != nil {
			return refusedOutput(outputPath, err)
		}
	}
	clean, err := configauthoring.ValidateAuthoringOutputPath(r.root, outputPath)
	if err != nil {
		return refusedOutput(outputPath, err)
	}
	exists, err := configauthoring.CreateOnly(r.root, clean, content)
	if err != nil {
		return fmt.Errorf("writing %s: %w", outputPath, err)
	}
	if exists {
		return refusedOutput(outputPath, fmt.Errorf("already exists, and --init never replaces a file"))
	}
	return nil
}

func refusedOutput(outputPath string, err error) error {
	return &policyproposal.UsageError{Message: fmt.Sprintf("--output %s: %s", outputPath, err)}
}
