package doctor

import "strings"

// cycleRules loads the rules behind links that lead back up. loaded holds the real folders whose every rule is loaded, to
// which another link adds nothing, and seen the files looked at. While claudeMdExcludes names some files of a folder, the
// next link to it may load them, so each look at a file that was seen counts as a copy, against max_link_copies, of which
// left are left.
type cycleRules struct {
	*walker
	loaded, seen map[string]bool
	left         int
}

// loadRulesInCycles queues every Markdown file below each of folders that Claude Code loads at no other path.
func (w *walker) loadRulesInCycles(folders []rulesInCycle) {
	rules := cycleRules{walker: w, loaded: map[string]bool{}, seen: map[string]bool{}, left: w.limits.MaxLinkCopies - w.copies.count}
	for _, folder := range folders {
		if !rules.load(folder) {
			return
		}
	}
}

// load returns false when the run must stop, or there are no copies left.
func (c *cycleRules) load(folder rulesInCycle) bool {
	if c.loaded[folder.real] {
		return true
	}
	c.loaded[folder.real] = true
	for _, file := range c.filesThrough(folder.path, folder.real) {
		if !strings.HasSuffix(file.path, ".md") || c.isLoaded(file.real) {
			continue
		}
		if !c.mayLook(file.real) {
			c.imports.notices = append(c.imports.notices, newNotice(NoticeLimitReached, folder.path, NoticeDetail{Limit: "max_link_copies", Value: int64(c.limits.MaxLinkCopies)}))
			return false
		}
		c.loadByItself(file)
		c.loaded[folder.real] = c.loaded[folder.real] && c.isLoaded(file.real)
	}
	return c.err == nil
}

func (c *cycleRules) isLoaded(real string) bool { return len(c.imports.loadedAt[real]) > 0 }

func (c *cycleRules) mayLook(real string) bool {
	if c.seen[real] {
		c.left--
	}
	c.seen[real] = true
	return c.left >= 0
}
