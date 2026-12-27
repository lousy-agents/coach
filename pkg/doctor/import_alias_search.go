package doctor

import "strings"

// aliasSearch looks for wanted, paths of longest bytes at most, among the ends of the tree's paths.
type aliasSearch struct {
	wanted, found map[string]bool
	longest       int
}

// aliasesAmong returns those of names, each the path after an @/, that are there in the repository, from the root or, with
// a folder in it, from any folder, such as src (consensus panel round 23, Q6). It goes through the tree's files once,
// however many names there are.
func (w *walker) aliasesAmong(names []string) map[string]bool {
	search := aliasSearch{wanted: map[string]bool{}, found: map[string]bool{}}
	for _, name := range names {
		if !w.tick() {
			return nil
		}
		if search.found[name] || search.wanted[name] {
			continue
		}
		target, ok := w.resolveImportTarget(".", name)
		switch {
		case !ok:
			return nil
		case target.status == EdgeOK:
			search.found[name] = true
		case strings.Contains(name, "/"):
			search.wanted[name] = true
			search.longest = max(search.longest, len(name))
		}
	}
	for i := 0; i < len(w.files) && len(search.wanted) > 0; i++ {
		if !search.look(w.files[i].path, w.tick) {
			return nil
		}
	}
	return search.found
}

// look finds those wanted that the end of a file's path is. It returns false once tick does.
func (s *aliasSearch) look(path string, tick func() bool) bool {
	meter := workMeter{tick: tick}
	for at := len(path) - 1; at >= 0 && len(path)-at-1 <= s.longest; at-- {
		if path[at] != '/' {
			continue
		}
		if !meter.charge(len(path) - at) {
			return false
		}
		if name := path[at+1:]; s.wanted[name] {
			s.found[name] = true
		}
	}
	return tick()
}
