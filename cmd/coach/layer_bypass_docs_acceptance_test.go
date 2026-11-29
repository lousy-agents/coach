package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/internal/codesignalcli/tstoolchain"
)

var (
	goSinkPatternLiteral     = regexp.MustCompile(`"\(\*database/sql\.DB\)\.[A-Za-z]+"`)
	prismaMethodsBlock       = regexp.MustCompile(`(?s)className: "PrismaClient".*?new Set\(\[(.*?)\]\)`)
	quotedNameLiteral        = regexp.MustCompile(`"([$A-Za-z]+)"`)
	routeVerbsBlock          = regexp.MustCompile(`ROUTE_REGISTRATION_METHODS[^=]*= new Set\(\[([^\]]*)\]\)`)
	quotedVerbLiteral        = regexp.MustCompile(`"([a-z]+)"`)
	prismaModuleSpecifier    = regexp.MustCompile(`moduleSpecifier: "([^"]+)"`)
	sourceSinkPackLiteral    = regexp.MustCompile(`SourceSinkPack != "([^"]+)"`)
	typescriptVersionMention = regexp.MustCompile(`TypeScript (\d+\.\d+\.\d+)`)
	expectedVersionMention   = regexp.MustCompile(`expected_version=(\d+\.\d+\.\d+)`)
	nodeMajorsMention        = regexp.MustCompile(`Node (\d+(?: or \d+)*)`)
	readmeAnchorLink         = regexp.MustCompile(`\]\(\.\./README\.md#([^)\s]+)\)`)
	goSinkNameInSection      = regexp.MustCompile(`\(\*database/sql\.DB\)\.[A-Za-z]+`)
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
	_, list, found := strings.Cut(section, "in `node_modules`:")
	Expect(found).To(BeTrue(), "the TypeScript sink list is not where the spec expects it")
	list, _, _ = strings.Cut(list, "\n\n")
	var methods []string
	for _, match := range backtickedNameLiteral.FindAllStringSubmatch(list, -1) {
		methods = append(methods, match[1])
	}
	return methods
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

var _ = Describe("the layer-bypass sources and sinks are documented from the registries (#959)", func() {
	It("names each Go sink pattern the registry pins, and only those", func() {
		patterns := goSinkPatterns()
		Expect(patterns).To(HaveLen(4), "the Go sink registry is not where the spec expects it")

		doc := documentText("docs/cli-codesignal.md")
		for _, pattern := range patterns {
			Expect(doc).To(ContainSubstring("`"+pattern+"`"), "the docs do not name the sink %s", pattern)
		}
	})

	It("names each PrismaClient method the TypeScript registry pins", func() {
		methods := prismaClientMethods()
		Expect(methods).To(HaveLen(21), "the PrismaClient method set is not where the spec expects it")

		doc := documentText("docs/cli-codesignal.md")
		for _, method := range methods {
			Expect(doc).To(ContainSubstring("`"+method+"`"), "the docs do not name the PrismaClient method %s", method)
		}
	})

	It("lists no Go sink the registry does not pin, so the subsection names exactly the registry's sinks", func() {
		pinned := setOf(goSinkPatterns())
		for _, named := range goSinkNameInSection.FindAllString(layerBypassSubsection(), -1) {
			Expect(pinned).To(HaveKey(named), "the docs name a Go sink the registry does not pin")
		}
	})

	It("lists no PrismaClient method the registry does not pin, so the subsection names exactly the registry's methods", func() {
		pinned := setOf(prismaClientMethods())
		for _, named := range tsSinkMethodsListed(layerBypassSubsection()) {
			Expect(pinned).To(HaveKey(named), "the docs name a PrismaClient method the registry does not pin")
		}
	})

	It("says what a Go source is, what a Go sink is, and that no other sink counts", func() {
		doc := documentText("docs/cli-codesignal.md")

		Expect(doc).To(ContainSubstring("a local function with the `net/http.HandlerFunc` signature"))
		Expect(doc).To(ContainSubstring("or `(*database/sql.DB).QueryContext`, and nothing else"))
		Expect(doc).To(ContainSubstring("no `sql.Tx`, ORM, or other driver"))
	})

	It("says what a TypeScript source is, with the route verbs the TypeScript registry declares", func() {
		doc := documentText("docs/cli-codesignal.md")

		Expect(doc).To(ContainSubstring("a handler passed to a route-registration call, " + listedInProse(routeRegistrationVerbs()) + ","))
	})

	It("says a sink counts only when its class resolves through the module the TypeScript registry names", func() {
		section := layerBypassSubsection()

		Expect(section).To(ContainSubstring("only when the class resolves through `" + prismaModuleSpecifierValue() + "` in `node_modules`"))
	})

	It("says the registry is fixed, with the one source_sink_pack value the validator accepts", func() {
		doc := documentText("docs/cli-codesignal.md")

		Expect(doc).To(ContainSubstring("`source_sink_pack` accepts only `" + sourceSinkPackValue() + "`"))
		Expect(doc).To(ContainSubstring("No finding means no path between these sources and sinks was found, not that the layer is respected"))
	})
})

var _ = Describe("the README names the TypeScript versions and Node majors the toolchain accepts (#959)", func() {
	It("names every supported TypeScript version and Node major, and the --check-project command", func() {
		readme := documentText("README.md")

		for _, version := range tstoolchain.SupportedTypescriptVersionsCopy() {
			Expect(readme).To(ContainSubstring("TypeScript "+version), "the README does not name TypeScript %s", version)
		}
		Expect(readme).To(ContainSubstring("Node "+naturalOr(tstoolchain.SupportedNodeMajorsCopy())), "the README does not name the Node majors the toolchain accepts")
		Expect(readme).To(ContainSubstring("`coach codesignal --baseline --check-project --project-language typescript`"))
	})

	It("names no TypeScript version and no Node major the toolchain does not accept, in every occurrence", func() {
		readme := repositoryText("README.md")
		supportedVersions := setOf(tstoolchain.SupportedTypescriptVersionsCopy())
		supportedMajors := setOf(tstoolchain.SupportedNodeMajorsCopy())

		versions := append(typescriptVersionMention.FindAllStringSubmatch(readme, -1), expectedVersionMention.FindAllStringSubmatch(readme, -1)...)
		Expect(versions).NotTo(BeEmpty(), "the README names no TypeScript version")
		for _, match := range versions {
			Expect(supportedVersions).To(HaveKey(match[1]), "the README names TypeScript %s, which the toolchain does not accept", match[1])
		}

		majors := nodeMajorsMention.FindAllStringSubmatch(readme, -1)
		Expect(majors).NotTo(BeEmpty(), "the README names no Node major")
		for _, match := range majors {
			for _, major := range strings.Split(strings.ReplaceAll(match[1], " or ", " "), " ") {
				_, err := strconv.Atoi(major)
				Expect(err).NotTo(HaveOccurred())
				Expect(supportedMajors).To(HaveKey(major), "the README names Node %s, which the toolchain does not accept", major)
			}
		}
	})
})

var _ = Describe("the docs' links into the README point at headings that exist (#959)", func() {
	It("resolves every ../README.md#anchor in docs/ to a README heading", func() {
		headings := readmeHeadingAnchors()
		links := 0

		Expect(filepath.WalkDir(filepath.Join("..", "..", "docs"), func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".md") {
				return err
			}
			raw, readErr := os.ReadFile(path)
			if readErr != nil {
				return readErr
			}
			for _, match := range readmeAnchorLink.FindAllStringSubmatch(string(raw), -1) {
				links++
				Expect(headings).To(HaveKey(match[1]), "%s links to README.md#%s, which is not a heading", path, match[1])
			}
			return nil
		})).To(Succeed())

		Expect(links).To(BeNumerically(">", 0), "the spec found no README links, so it checked nothing")
	})
})
