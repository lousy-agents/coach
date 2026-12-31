package reviewgrade

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/lousy-agents/coach/eval/internal/evaldetect"
)

// staticImport starts on a line of its own, so an import inside a string or after // is not one.
var (
	staticImport  = regexp.MustCompile(`(?m)^[ \t]*(?:import|export)\b(?:[^;'"]*?\bfrom)?\s*["']([^"'\n]+)["']`)
	dynamicImport = regexp.MustCompile(`(?m)^(?:[^/\n]|/[^/\n])*?\bimport\s*\(\s*["']([^"'\n]+)["']`)
	blockComment  = regexp.MustCompile(`(?ms)^[ \t]*/\*.*?\*/`)
)

// typeScriptLayerViolations finds the imports that a policy forbids. evaldetect's reader refuses a file whose slashes
// it cannot classify, such as one with a regular expression. Agents write those, so a tree would often stay ungraded.
// This one reads import statements by their shape. It can miss an import in an unusual place and never refuses a file.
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
		findings = append(findings, policy.violations(filepath.ToSlash(relative), string(source))...)
		return nil
	})
	return resultOf(findings, err)
}

func isTypeScript(name string) bool {
	extension := filepath.Ext(name)
	return extension == ".ts" || extension == ".mts" || extension == ".cts" || extension == ".tsx"
}

func (p layerPolicy) violations(file, source string) []evaldetect.Finding {
	source = blockComment.ReplaceAllStringFunc(source, func(comment string) string { return strings.Repeat("\n", strings.Count(comment, "\n")) })
	findings := []evaldetect.Finding{}
	from := path.Dir(file)
	for _, shape := range []*regexp.Regexp{staticImport, dynamicImport} {
		for _, found := range shape.FindAllStringSubmatchIndex(source, -1) {
			specifier := source[found[2]:found[3]]
			if !strings.HasPrefix(specifier, ".") {
				continue
			}
			to := path.Dir(path.Join(from, specifier))
			if p.forbids(from, to) {
				findings = append(findings, evaldetect.Finding{
					RuleID: "architecture.layer_violation", Path: file, Subject: from + "->" + to, Line: 1 + strings.Count(source[:found[2]], "\n"),
				})
			}
		}
	}
	return findings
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
