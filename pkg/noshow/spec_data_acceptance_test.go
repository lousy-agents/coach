package noshow_test

import (
	"context"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("the embedded spec data", func() {
	var spec *noshow.SpecData

	BeforeEach(func() {
		var err error
		spec, err = noshow.BuiltinSpec()
		Expect(err).NotTo(HaveOccurred())
	})

	It("decodes every spec file strictly (AC-8.1)", func() {
		_, err := noshow.LoadSpec(noshow.SpecFiles)

		Expect(err).NotTo(HaveOccurred())
	})

	It("is decoded once per process and reused by every later caller (DR-23)", func() {
		again, err := noshow.BuiltinSpec()

		Expect(err).NotTo(HaveOccurred())
		Expect(again).To(BeIdenticalTo(spec))
	})

	It("publishes, for every rule, whether its findings are blocking (AC-2.9)", func() {
		Expect(spec.Criteria).NotTo(BeEmpty())
		for _, criterion := range spec.Criteria {
			Expect(criterion.Blocking).NotTo(BeNil(), criterion.ID)
		}
	})

	It("names every built-in rule in the noshow/ namespace (DR-12)", func() {
		for _, criterion := range spec.Criteria {
			Expect(criterion.ID).To(HavePrefix("noshow/"))
		}
	})

	It("carries a vendor documentation URL and the date it was checked for every rule (AC-8.9, DR-18)", func() {
		for _, criterion := range spec.Criteria {
			Expect(criterion.Source.URL).To(HavePrefix("https://"), criterion.ID)
			Expect(criterion.Source.Checked).To(MatchRegexp(`^\d{4}-\d{2}-\d{2}$`), criterion.ID)
		}
	})

	It("keeps every presence rule non-blocking in Phase 1 (AC-8.9, DR-18)", func() {
		presence := criteriaUsing(spec, presenceMethod)

		Expect(presence).NotTo(BeEmpty())
		Expect(blockingRuleIDs(presence)).To(BeEmpty())
	})

	It("lists exactly the check methods some rule uses (AC-8.4)", func() {
		Expect(listedCheckMethods(spec)).To(ConsistOf(usedCheckMethods(spec)))
	})

	It("stops import expansion after four hops, as Claude Code documents (DR-17)", func() {
		Expect(spec.Limits.MaxImportHops).To(Equal(4))
	})

	It("makes the rules for an import, a mention or a CLAUDE.md that Claude Code never loads the blocking ones", func() {
		var blocking []string
		for _, criterion := range spec.Criteria {
			if *criterion.Blocking {
				blocking = append(blocking, criterion.ID)
			}
		}

		Expect(blocking).To(ConsistOf("noshow/malformed-claude-import", "noshow/too-deep-claude-import", shadowedImport, brokenMention, danglingAgentLink))
	})

	It("carries one semantic spec_version (AC-8.5)", func() {
		_, err := noshow.ParseSpecVersion(spec.Version)

		Expect(err).NotTo(HaveOccurred())
	})

	It("stamps its spec_version on every report", func() {
		report, err := noshow.Run(context.Background(), noshow.Input{FS: fstest.MapFS{}})

		Expect(err).NotTo(HaveOccurred())
		Expect(report.SpecVersion).To(Equal(spec.Version))
	})

	It("supplies the default limits a report states", func() {
		report, err := noshow.Run(context.Background(), noshow.Input{FS: fstest.MapFS{}})

		Expect(err).NotTo(HaveOccurred())
		Expect(report.Inputs.Limits).To(Equal(spec.Limits.Defaults))
	})
})

var _ = Describe("embedding the spec files (AC-8.8)", func() {
	It("embeds every file under spec/ on disk, so a dot- or underscore-prefixed name is not dropped", func() {
		Expect(filesOnDisk(specDir)).To(ConsistOf(mapKeys(embeddedSpecTree())))
	})

	It("embeds exactly the files the decoder reads, so a stray file fails here and not in Run", func() {
		Expect(unreadSpecFiles(embeddedSpecTree())).To(BeEmpty())
		Expect(missingSpecFiles(embeddedSpecTree())).To(BeEmpty())
	})

	It("reports a stray file in spec/ and a spec file that is missing", func() {
		tree := embeddedSpecTree()
		tree["spec/.DS_Store"] = &fstest.MapFile{}
		delete(tree, "spec/limits.json")

		Expect(unreadSpecFiles(tree)).To(ConsistOf("spec/.DS_Store"))
		Expect(missingSpecFiles(tree)).To(ConsistOf("spec/limits.json"))
	})

	It("embeds the spec directory with the all: prefix", func() {
		Expect(embedDirectives(libraryRoot)).To(ConsistOf("//go:embed all:" + specDir))
	})
})
