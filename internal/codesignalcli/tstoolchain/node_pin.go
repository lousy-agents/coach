package tstoolchain

import (
	"bufio"
	"bytes"
	"strings"

	"github.com/lousy-agents/coach/internal/codesignalcli/boundedfs"
)

// nodePinFiles are the files of a repository in which a version manager reads which node the repository wants, in the order that
// they are looked at, with the reader of each: whether its contents pin node.
var nodePinFiles = []struct {
	name string
	pins func(contents string) bool
}{
	{"mise.toml", miseTomlPinsNode},
	{".tool-versions", toolVersionsPinsNode},
	{".nvmrc", hasVersionLine},
	{".node-version", hasVersionLine},
}

// repositoryNodePin is the name of the first file of the repository at root that pins a node, or "" when none does. Coach starts
// node outside the repository, so what these files say is not applied to the node it checks.
func repositoryNodePin(root string) string {
	for _, file := range nodePinFiles {
		data, err := boundedfs.ReadFile(root, file.name, boundedfs.MaxConfigBytes)
		if err == nil && file.pins(string(data)) {
			return file.name
		}
	}
	return ""
}

func miseTomlPinsNode(contents string) bool {
	inTools := false
	for _, line := range lines(contents) {
		if strings.HasPrefix(line, "[") {
			inTools = line == "[tools]"
			continue
		}
		if key, _, found := strings.Cut(line, "="); inTools && found && strings.Trim(strings.TrimSpace(key), `"'`) == "node" {
			return true
		}
	}
	return false
}

func toolVersionsPinsNode(contents string) bool {
	for _, line := range lines(contents) {
		if fields := strings.Fields(line); len(fields) > 1 && (fields[0] == "nodejs" || fields[0] == "node") {
			return true
		}
	}
	return false
}

func hasVersionLine(contents string) bool {
	return len(lines(contents)) > 0
}

// lines are the lines of a configuration file that say something: trimmed, without comments and without blank ones.
func lines(contents string) []string {
	var kept []string
	scanner := bufio.NewScanner(bytes.NewBufferString(contents))
	for scanner.Scan() {
		line, _, _ := strings.Cut(scanner.Text(), "#")
		if line = strings.TrimSpace(line); line != "" {
			kept = append(kept, line)
		}
	}
	return kept
}
