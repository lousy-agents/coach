package main

import (
	"path/filepath"

	"github.com/lousy-agents/coach/internal/codesignalcli/boundedfs"
	"github.com/lousy-agents/coach/internal/codesignalcli/gitrepo"
	"github.com/lousy-agents/coach/internal/codesignalcli/projectconfig"
)

func copyWorktreeProjectConfig(dir string) error {
	root, err := gitrepo.RepositoryRoot(dir)
	if err != nil {
		return err
	}
	data, err := boundedfs.ReadFile(root, projectconfig.DefaultPath, boundedfs.MaxConfigBytes)
	if err != nil {
		return err
	}
	destDir := filepath.Join(root, filepath.Dir(projectconfig.CanonicalPath))
	dest := filepath.Join(root, projectconfig.CanonicalPath)
	createdDir, err := prepareMigrationDirectory(destDir)
	if err != nil {
		return err
	}
	if err := writeMigrationFile(dest, data); err != nil {
		removeFailedMigration(destDir, createdDir)
		return err
	}
	return nil
}
