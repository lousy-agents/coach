package reviewgrade

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/lousy-agents/coach/eval/internal/evaldetect"
)

// importStatement starts a line or follows a semicolon, so an import inside a string is not one.
var (
	importStatement = regexp.MustCompile(`(?m)(?:^|;)[ \t]*(?:import|export)\b(?:[^;'"]*?\bfrom)?\s*["']([^"'\n]+)["']`)
	importCall      = regexp.MustCompile(`\b(?:import|require)\s*\(\s*["']([^"'\n]+)["']`)
	// comment starts after a space or a mark, which leaves an address or a file pattern in a string alone. One expression
	// finds both kinds, so that neither hides the end of the other.
	comment = regexp.MustCompile(`(?s)(^|[\s,;{}()])(?://[^\n]*|/\*.*?\*/)`)
)

// typeScriptLayerViolations finds the imports that a policy forbids. evaldetect's reader refuses a file whose slashes
// it cannot classify, such as one with a regular expression. Agents write those, so a tree would often stay ungraded.
// This one reads import statements by their shape. It can miss an import in an unusual place. An import by an
// alias cannot be followed, and is an error.
func typeScriptLayerViolations(policyFile, root string) toolResult {
	policy, err := readPolicy(policyFile)
	if err != nil {
		return toolResult{err: err}
	}
	findings := []evaldetect.Finding{}
	err = filepath.WalkDir(root, func(file string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && (entry.Name() == ".git" || entry.Name() == "node_modules") {
			return filepath.SkipDir
		}
		if !entry.Type().IsRegular() || !isTypeScript(entry.Name()) {
			return nil
		}
		relative, err := filepath.Rel(root, file)
		if err != nil {
			return err
		}
		source, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		found, err := policy.violations(filepath.ToSlash(relative), string(source))
		findings = append(findings, found...)
		return err
	})
	return resultOf(findings, err)
}

// withoutComments keeps the lines, so that what follows a comment keeps its line number.
func withoutComments(source string) string {
	return comment.ReplaceAllStringFunc(source, func(found string) string {
		before, text, _ := strings.Cut(found, "/")
		return before + " " + strings.Repeat("\n", strings.Count(text, "\n"))
	})
}

func isTypeScript(name string) bool {
	extension := filepath.Ext(name)
	return extension == ".ts" || extension == ".mts" || extension == ".cts" || extension == ".tsx"
}

func (p layerPolicy) violations(file, source string) ([]evaldetect.Finding, error) {
	source = withoutComments(source)
	findings := []evaldetect.Finding{}
	from := path.Dir(file)
	for _, shape := range []*regexp.Regexp{importStatement, importCall} {
		for _, found := range shape.FindAllStringSubmatchIndex(source, -1) {
			specifier := source[found[2]:found[3]]
			if strings.HasPrefix(specifier, "#") || strings.HasPrefix(specifier, "@/") || strings.HasPrefix(specifier, "~") {
				return nil, fmt.Errorf("%s imports %q by an alias", file, specifier)
			}
			if !strings.HasPrefix(specifier, ".") {
				continue
			}
			to := path.Join(from, specifier)
			if p.forbids(from, to) {
				findings = append(findings, evaldetect.Finding{
					RuleID: "architecture.layer_violation", Path: file, Subject: from + "->" + p.layerOf(to), Line: 1 + strings.Count(source[:found[2]], "\n"),
				})
			}
		}
	}
	return findings, nil
}

func (p layerPolicy) forbids(from, to string) bool {
	for _, pair := range p.ForbiddenImports {
		if pair["from"] == p.layerOf(from) && pair["to"] == p.layerOf(to) {
			return true
		}
	}
	return false
}

func (p layerPolicy) layerOf(dir string) string {
	name, longest := "", 0
	for _, layer := range p.Layers {
		for _, prefix := range layer.Prefixes {
			if (dir == prefix || strings.HasPrefix(dir, prefix+"/")) && len(prefix) > longest {
				name, longest = layer.Name, len(prefix)
			}
		}
	}
	return name
}
