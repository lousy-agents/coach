package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/internal/codesignalcli/tstoolchain"
	"github.com/lousy-agents/coach/pkg/projectmodel"
)

var _ = Describe("the layer-bypass sources and sinks are documented from the registries (#959)", func() {
	It("names each Go sink pattern the registry pins, and only those", func() {
		patterns := goSinkPatterns()
		Expect(patterns).To(HaveLen(26), "the Go sink registry is not where the spec expects it")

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

	It("lists exactly the sinks projectmodel.ReachabilitySinkPatterns holds", func() {
		listed := setOf(goSinkNameInSection.FindAllString(layerBypassSubsection(), -1))

		Expect(listed).To(Equal(setOf(projectmodel.ReachabilitySinkPatterns)))
	})

	It("lists no PrismaClient method the registry does not pin, so the subsection names exactly the registry's methods", func() {
		pinned := setOf(prismaClientMethods())
		for _, named := range tsSinkMethodsListed(layerBypassSubsection()) {
			Expect(pinned).To(HaveKey(named), "the docs name a PrismaClient method the registry does not pin")
		}
	})

	It("says what a Go source is, what a Go sink is, and that no other sink counts", func() {
		doc := documentText("docs/cli-codesignal.md")

		Expect(doc).To(ContainSubstring("net/http's `func(http.ResponseWriter, *http.Request)`, gin's `func(*gin.Context)` (`github.com/gin-gonic/gin`) or echo's `func(echo.Context) error` (`github.com/labstack/echo/v4`)"))
		Expect(doc).To(ContainSubstring("matched by the import path of the package that declares it"))
		Expect(doc).To(ContainSubstring("A function that net/http, gin or echo declares itself, or that a package under one of them declares, is not a source"))
		Expect(doc).To(ContainSubstring("`(*database/sql.Stmt).QueryRowContext`. The sinks searched are exactly this list:"))
		Expect(doc).To(ContainSubstring("`Tx.Stmt` and `Tx.StmtContext` are not sinks: they run no query, but they can re-prepare a statement on the transaction's connection, so a handler that reaches the database only through one of them is not reported (a named known gap)"))
		Expect(doc).To(ContainSubstring("No ORM or third-party driver, such as `pgx` or `sqlx`, is a sink"))
	})

	It("says a Go search that finds no route handler is a named cause, and names gin and echo", func() {
		section := layerBypassSubsection()

		Expect(section).To(ContainSubstring("`project_layer_bypass_no_sources`"))
		Expect(section).To(ContainSubstring("gin"))
		Expect(section).To(ContainSubstring("echo"))
	})

	It("says what a TypeScript source is, with the route verbs the TypeScript registry declares", func() {
		doc := documentText("docs/cli-codesignal.md")

		Expect(doc).To(ContainSubstring("a handler passed to a route-registration call, " + listedInProse(routeRegistrationVerbs()) + ","))
	})

	It("says a sink counts only when its class is declared under the mirror of the module the TypeScript registry names", func() {
		section := layerBypassSubsection()
		module := prismaModuleSpecifierValue()

		Expect(section).To(ContainSubstring("only when the class is declared under the analysis's in-memory `node_modules/" + module + "/` mirror, which the analysis builds from a committed package named `" + module + "` outside `node_modules`"))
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

	It("names the oldest Node that the npm package accepts", func() {
		Expect(documentText("README.md")).To(ContainSubstring("This way of installing needs Node " + npmLauncherNodeMinimum() + " or later"))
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

		withoutLauncher := strings.Replace(readme, "This way of installing needs Node "+npmLauncherNodeMinimum()+" or later", "", 1)
		majors := nodeMajorsMention.FindAllStringSubmatch(withoutLauncher, -1)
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
