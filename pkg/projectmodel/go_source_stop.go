package projectmodel

import (
	"fmt"
	"io/fs"
)

// sourceStop describes a source read that a file or byte limit ended.
type sourceStop struct {
	snapshot fs.FS
	budgets  GoBudgets
	// moduleFiles lists the Go files of each module the policy's roots select.
	moduleFiles      map[string][]string
	hasRequiredLayer bool
}

func (s sourceStop) message(total, read int) string {
	var reached string
	if s.budgets.MaxInputFiles > 0 && read >= s.budgets.MaxInputFiles {
		reached = fmt.Sprintf("the analysed modules hold %s Go source files and Coach reads at most %s", grouped(int64(total)), grouped(int64(s.budgets.MaxInputFiles)))
	} else {
		reached = fmt.Sprintf("the analysed modules hold more than %s of Go source", byteSize(s.budgets.MaxInputBytes))
	}
	advice := noSettingRaisesTheLimit
	if root, ok := s.rootThatFits(); ok && !s.hasRequiredLayer {
		advice = fmt.Sprintf("To fit, narrow the policy's roots, for example to %q; modules outside the roots are not analysed.", root)
	}
	return fmt.Sprintf("the Go source limit was reached: %s, so imports from the remaining files are missing. %s", reached, advice)
}

// rootThatFits is the module directory that, as the only root, leaves at least one module out and keeps the most Go
// files that both limits admit.
func (s sourceStop) rootThatFits() (root string, found bool) {
	most := 0
	for _, dir := range mapKeysSorted(s.moduleFiles) {
		files, modules := s.filesUnder(dir)
		if modules < len(s.moduleFiles) && len(files) > most && s.admits(files) {
			root, most, found = dir, len(files), true
		}
	}
	return root, found
}

func (s sourceStop) filesUnder(root string) (files []string, modules int) {
	for dir, moduleFiles := range s.moduleFiles {
		if rootAllowsDir([]string{root}, dir) {
			files = append(files, moduleFiles...)
			modules++
		}
	}
	return files, modules
}

func (s sourceStop) admits(files []string) bool {
	if s.budgets.MaxInputFiles > 0 && len(files) > s.budgets.MaxInputFiles {
		return false
	}
	if s.budgets.MaxInputBytes <= 0 {
		return true
	}
	var total int64
	for _, file := range files {
		if info, err := fs.Stat(s.snapshot, file); err == nil {
			total += info.Size()
		}
		if total > s.budgets.MaxInputBytes {
			return false
		}
	}
	return true
}
