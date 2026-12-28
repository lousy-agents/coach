package overlay

import "path"

// makeFolder makes the folders above real, and notes in each what the edits put there.
func (t *tree) makeFolder(real string) bool {
	for at := path.Dir(real); at != "."; at = path.Dir(at) {
		if info, err := t.look(at); err == nil && !info.IsDir() {
			return false
		}
	}
	for at := real; at != "."; at = path.Dir(at) {
		folder := path.Dir(at)
		if t.made == nil {
			t.made = map[string]map[string]bool{}
		}
		if t.made[folder] == nil {
			t.made[folder] = map[string]bool{}
		}
		t.made[folder][path.Base(at)] = true
	}
	return true
}

func (t *tree) isFolder(real string) bool {
	info, err := t.look(real)
	return err == nil && info.IsDir()
}
