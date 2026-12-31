package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var (
	goSinkPatternLiteral     = regexp.MustCompile(`"\(\*database/sql\.[A-Z][A-Za-z]*\)\.[A-Za-z]+"`)
	prismaMethodsBlock       = regexp.MustCompile(`(?s)className: "PrismaClient".*?new Set\(\[(.*?)\]\)`)
	quotedNameLiteral        = regexp.MustCompile(`"([$A-Za-z]+)"`)
	routeVerbsBlock          = regexp.MustCompile(`ROUTE_REGISTRATION_METHODS[^=]*= new Set\(\[([^\]]*)\]\)`)
	quotedVerbLiteral        = regexp.MustCompile(`"([a-z]+)"`)
	prismaModuleSpecifier    = regexp.MustCompile(`moduleSpecifier: "([^"]+)"`)
	sourceSinkPackLiteral    = regexp.MustCompile(`SourceSinkPack != "([^"]+)"`)
	typescriptVersionMention = regexp.MustCompile(`TypeScript (\d+\.\d+\.\d+)`)
	expectedVersionMention   = regexp.MustCompile(`expected_version=(\d+\.\d+\.\d+)`)
	nodeMajorsMention        = regexp.MustCompile(`Node (\d+(?: or \d+)*)`)
	npmLauncherEngines       = regexp.MustCompile(`engines: \{ node: ">=(\d+)" \}`)
	readmeAnchorLink         = regexp.MustCompile(`\]\(\.\./README\.md#([^)\s]+)\)`)
	goSinkNameInSection      = regexp.MustCompile(`\(\*database/sql\.[A-Z][A-Za-z]*\)\.[A-Za-z]+`)
	backtickedNameLiteral    = regexp.MustCompile("`([$A-Za-z]+)`")
)

func repositoryText(relative string) string {
	GinkgoHelper()
	raw, err := os.ReadFile(filepath.Join("..", "..", relative))
	Expect(err).NotTo(HaveOccurred())
	return string(raw)
}

func goSinkPatterns() []string {
	var patterns []string
	for _, literal := range goSinkPatternLiteral.FindAllString(repositoryText("pkg/projectmodel/go_reachability.go"), -1) {
		patterns = append(patterns, strings.Trim(literal, `"`))
	}
	return patterns
}

func prismaClientMethods() []string {
	block := prismaMethodsBlock.FindStringSubmatch(repositoryText("js/semantics/src/project-sidecar/reachability-registry.ts"))
	Expect(block).To(HaveLen(2), "the PrismaClient method set is not where the spec expects it")
	var methods []string
	for _, match := range quotedNameLiteral.FindAllStringSubmatch(block[1], -1) {
		methods = append(methods, match[1])
	}
	return methods
}

// routeRegistrationVerbs is ROUTE_REGISTRATION_METHODS in the order the TypeScript registry declares it.
func routeRegistrationVerbs() []string {
	GinkgoHelper()
	block := routeVerbsBlock.FindStringSubmatch(repositoryText("js/semantics/src/project-sidecar/reachability-registry.ts"))
	Expect(block).To(HaveLen(2), "ROUTE_REGISTRATION_METHODS is not where the spec expects it")
	var verbs []string
	for _, match := range quotedVerbLiteral.FindAllStringSubmatch(block[1], -1) {
		verbs = append(verbs, match[1])
	}
	Expect(verbs).NotTo(BeEmpty())
	return verbs
}

func prismaModuleSpecifierValue() string {
	GinkgoHelper()
	match := prismaModuleSpecifier.FindStringSubmatch(repositoryText("js/semantics/src/project-sidecar/reachability-registry.ts"))
	Expect(match).To(HaveLen(2), "the PrismaClient moduleSpecifier is not where the spec expects it")
	return match[1]
}

func sourceSinkPackValue() string {
	GinkgoHelper()
	match := sourceSinkPackLiteral.FindStringSubmatch(repositoryText("internal/codesignalcli/projectconfig/validate_layer_references.go"))
	Expect(match).To(HaveLen(2), "the source_sink_pack check is not where the spec expects it")
	return match[1]
}

// listedInProse renders names the way the docs list a set: each backticked, comma-separated, with "or" before the last.
func listedInProse(names []string) string {
	ticked := make([]string, len(names))
	for i, name := range names {
		ticked[i] = "`" + name + "`"
	}
	return naturalOr(ticked)
}

func naturalOr(items []string) string {
	switch len(items) {
	case 0:
		return ""
	case 1:
		return items[0]
	case 2:
		return items[0] + " or " + items[1]
	default:
		return strings.Join(items[:len(items)-1], ", ") + ", or " + items[len(items)-1]
	}
}

// layerBypassSubsection is the raw text of the CLI contract's layer-bypass sources and sinks subsection: from its heading
// to the next level-2 heading.
func layerBypassSubsection() string {
	GinkgoHelper()
	doc := repositoryText("docs/cli-codesignal.md")
	_, afterHeading, found := strings.Cut(doc, "### Layer-bypass sources and sinks\n")
	Expect(found).To(BeTrue(), "the layer-bypass subsection heading is missing")
	section, _, _ := strings.Cut(afterHeading, "\n## ")
	return section
}

// tsSinkMethodsListed is the backticked method list after a sink sentence's colon, up to the end of its paragraph.
func tsSinkMethodsListed(section string) []string {
	GinkgoHelper()
	_, list, found := strings.Cut(section, "outside `node_modules`:")
	Expect(found).To(BeTrue(), "the TypeScript sink list is not where the spec expects it")
	list, _, _ = strings.Cut(list, "\n\n")
	var methods []string
	for _, match := range backtickedNameLiteral.FindAllStringSubmatch(list, -1) {
		methods = append(methods, match[1])
	}
	return methods
}

// npmLauncherNodeMinimum is the Node major in the engines field of the npm package.
func npmLauncherNodeMinimum() string {
	GinkgoHelper()
	match := npmLauncherEngines.FindStringSubmatch(repositoryText("js/coach/scripts/manifests.mjs"))
	Expect(match).NotTo(BeNil(), "the npm package's engines field is not where the spec expects it")
	return match[1]
}

func setOf(names []string) map[string]bool {
	set := map[string]bool{}
	for _, name := range names {
		set[name] = true
	}
	return set
}

// githubHeadingSlug is the anchor GitHub gives a heading: lowercase, letters and digits kept, spaces and hyphens kept
// as hyphens, everything else dropped.
func githubHeadingSlug(heading string) string {
	var slug strings.Builder
	for _, r := range strings.ToLower(heading) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-':
			slug.WriteRune(r)
		case r == ' ':
			slug.WriteRune('-')
		}
	}
	return slug.String()
}

func readmeHeadingAnchors() map[string]bool {
	anchors := map[string]bool{}
	for _, line := range strings.Split(repositoryText("README.md"), "\n") {
		if !strings.HasPrefix(line, "#") {
			continue
		}
		anchors[githubHeadingSlug(strings.TrimSpace(strings.TrimLeft(line, "#")))] = true
	}
	return anchors
}
