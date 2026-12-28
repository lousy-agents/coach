package noshow

import (
	"maps"
	"path"
	"slices"
	"strings"
)

// noteLinkableMentions notes the named files that are no command or skill where they lie, but look like one, as a repository
// that shares its skills between agents keeps them: a link that the run did not see may lead there.
func (w *walker) noteLinkableMentions(files []walkedFile) {
	folders, found := w.spec.mentionFolders()
	if !found {
		return
	}
	w.mentions.maybe = map[string]string{}
	for _, file := range slices.Concat(files, w.scope.unwalked) {
		isNoted := w.mentions.firstPaths[file.real] != "" || w.mentions.maybe[file.real] != ""
		if !isNoted && folders.looksLinkable(file.path) {
			w.mentions.maybe[file.real] = file.path
		}
	}
}

// looksLinkable reports a SKILL.md, or a Markdown file in a folder with the name of the one for commands.
func (f mentionFolders) looksLinkable(name string) bool {
	return baseName(name) == skillFileName || isMarkdownPath(name) && slices.Contains(strings.Split(folderOf(name), "/"), path.Base(f.Commands))
}

// leaveLinkableMentionsOpen names the rule on mentions for each of those files in which it would find something.
func (w *walker) leaveLinkableMentionsOpen() {
	rules := slices.DeleteFunc(slices.Clone(w.spec.Criteria), func(c criterion) bool { return c.args.brokenMention == nil })
	for _, real := range slices.Sorted(maps.Keys(w.mentions.maybe)) {
		text, ok := w.agentText(real)
		if !ok {
			return
		}
		if len(text.mentions.broken) == 0 {
			continue
		}
		for _, c := range rules {
			w.leaveOpen(openPlace{path: w.mentions.maybe[real], reason: ReasonLoadStatus}, c.ID, Range{})
		}
	}
}
