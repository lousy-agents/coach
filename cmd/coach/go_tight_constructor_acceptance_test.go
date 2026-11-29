package main

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/pkg/codesignal"
)

const tightConstructorRuleID = "coupling.tight_constructor_init"

const (
	goStoreThreeCalls = `package store

import (
	"database/sql"
	"os"
)

type Store struct{ db *sql.DB }

func NewStore() (*Store, error) {
	home := os.Getenv("HOME")
	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		return nil, err
	}
	_ = home
	return &Store{db: db}, nil
}
`
	goStoreFourCalls = `package store

import (
	"database/sql"
	"os"
)

type Store struct{ db *sql.DB }

func NewStore() (*Store, error) {
	home := os.Getenv("HOME")
	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		return nil, err
	}
	_ = home
	_, _ = os.ReadFile("schema.sql")
	return &Store{db: db}, nil
}
`
	goNonTableCalls = `package store

import (
	"database/sql"
	"net"
	"net/http"
	"os"
)

type A struct{ Pid int }
type B struct{ Addr net.IP }
type C struct{ Request *http.Request }
type D struct{ Drivers []string }
type E struct{ Home string }

func NewA() *A { return &A{Pid: os.Getpid()} }

func NewB() *B { return &B{Addr: net.ParseIP("10.0.0.1")} }

func NewC() *C {
	request, _ := http.NewRequest("GET", "/", nil)
	return &C{Request: request}
}

func NewD() *D { return &D{Drivers: sql.Drivers()} }

func NewE() *E { return &E{Home: os.Getenv("HOME")} }
`
	goTypeParameterResults = `package store

import "os"

type Box[K any] struct{ home string }

func NewValue[T any]() T {
	var zero T
	_ = os.Getenv("HOME")
	return zero
}

func NewPointer[T any]() *T {
	_ = os.Getenv("HOME")
	return new(T)
}

func NewBox[T any]() *Box[T] {
	return &Box[T]{home: os.Getenv("HOME")}
}
`
	goTwoWorkingConstructors = `package store

import "os"

type A struct{ Home string }
type B struct{ Host string }

func NewA() *A { return &A{Home: os.Getenv("HOME")} }

func NewB() *B { return &B{Host: os.Getenv("HOST")} }
`
	goConstructorThroughHelper = `package store

import "os"

type Store struct{ dsn string }

func readDSN() string { return os.Getenv("DATABASE_URL") }

func NewStore() *Store { return &Store{dsn: readDSN()} }
`
	tsConstructorWithCollaborator = `export class Service {
  private client: HttpClient;
  constructor() {
    this.client = new HttpClient();
  }
}
`
)

func tightSignals(report *codesignal.Report, path string) []codesignal.Signal {
	var found []codesignal.Signal
	for _, signal := range signalsForPath(report, path) {
		if signal.RuleID == tightConstructorRuleID {
			found = append(found, signal)
		}
	}
	return found
}

func baselineTightSignals(path, source string) []codesignal.Signal {
	repo := newTempGitRepo()
	commitFile(repo, path, source)
	report, _ := runCoachCodesignalBaseline(repo)
	return tightSignals(report, path)
}

// issue1005Lab is the lab #1005 and #876 describe: store.go holding NewStore() (*Store, error), which calls
// sql.Open("postgres", os.Getenv("DATABASE_URL")) on one line.
const issue1005Lab = `package store

import (
	"database/sql"
	"os"
)

type Store struct{ db *sql.DB }

func NewStore() (*Store, error) {
	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		return nil, err
	}
	return &Store{db: db}, nil
}
`

var _ = Describe("coupling.tight_constructor_init reports a Go constructor that does real work (#876)", func() {
	It("reports #1005's own lab with advice that fits it and one related line, where a constructor opens a database from the environment on one line", func() {
		repo := newTempGitRepo()
		commitFile(repo, "store.go", issue1005Lab)

		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo)

		Expect(exitCode).To(Equal(0), string(stderr))
		text := string(stdout)
		Expect(strings.Count(text, "rule_id: "+tightConstructorRuleID)).To(Equal(1))
		Expect(text).To(ContainSubstring("machine_evidence.calls: os.Getenv,sql.Open\n"))
		Expect(text).To(ContainSubstring("through its parameters"), "advice that fits a constructor that reads the environment or opens a database")
		Expect(text).NotTo(ContainSubstring("instantiating"), "nothing here instantiates anything")
		Expect(text).To(MatchRegexp(`(?m)^why it matters: .*environment`), "the Go why it matters, about reading the environment or a database")
		Expect(text).NotTo(ContainSubstring("directly instantiates its own collaborators"), "the TypeScript why it matters")
		Expect(strings.Count(text, "related: store.go:")).To(Equal(1), "one related line for each distinct line: both calls are on line 11")
		Expect(text).To(ContainSubstring("related: store.go:11\n"))
	})

	It("reports one finding for a constructor, however many calls it makes, naming each call", func() {
		signals := baselineTightSignals("store.go", goStoreThreeCalls)

		Expect(signals).To(HaveLen(1))
		signal := signals[0]
		Expect(signal.Subject).To(Equal("NewStore"))
		Expect(signal.Evidence).To(Equal("the constructor calls I/O or environment APIs instead of receiving its dependencies"))
		Expect(signal.MachineEvidence).To(Equal(map[string]string{"calls": "os.Getenv,sql.Open"}), "the APIs the constructor calls, once each, in order")
		Expect(signal.RuleVersion).To(Equal("2"))
		Expect(signal.Severity).To(Equal(codesignal.Severity("medium")))
		Expect(signal.Confidence).To(Equal(codesignal.Confidence("medium")))
		var rows []uint
		for _, site := range signal.RelatedLocations {
			rows = append(rows, site.Location.StartRow)
		}
		Expect(rows).To(Equal([]uint{10, 11, 11}), "every call, so a reader can jump to each")
		Expect(signal.Location.StartRow).To(Equal(uint(10)), "the finding is anchored at the first call")
	})

	It("prints the calls and a related line for each distinct line, in the text report", func() {
		repo := newTempGitRepo()
		commitFile(repo, "store.go", goStoreThreeCalls)

		stdout, stderr, exitCode := runCoachCodesignalBaselineRaw(repo)

		Expect(exitCode).To(Equal(0), string(stderr))
		text := string(stdout)
		Expect(strings.Count(text, "rule_id: "+tightConstructorRuleID)).To(Equal(1))
		Expect(text).To(ContainSubstring("machine_evidence.calls: os.Getenv,sql.Open\n"))
		Expect(strings.Count(text, "related: store.go:")).To(Equal(2), "one line for each distinct line: the last two calls are on one")
		Expect(text).To(ContainSubstring("related: store.go:11\nrelated: store.go:12\n"))
	})

	It("gives advice that fits a constructor that reads state, not the TypeScript advice about instantiating collaborators", func() {
		signal := baselineTightSignals("store.go", goStoreThreeCalls)[0]

		Expect(signal.WhyItMatters).To(ContainSubstring("environment"))
		Expect(signal.WhyItMatters).NotTo(ContainSubstring("instantiates"))
		Expect(signal.Recommendation).To(ContainSubstring("through its parameters"))
		Expect(signal.Recommendation).NotTo(ContainSubstring("instantiating"))
	})

	It("reports each constructor of a file on its own", func() {
		signals := baselineTightSignals("store.go", goTwoWorkingConstructors)

		var subjects []string
		for _, signal := range signals {
			subjects = append(subjects, signal.Subject)
		}
		Expect(subjects).To(ConsistOf("NewA", "NewB"))
	})

	It("reports only the constructor that calls a function of the table, not one that calls another function of the same package", func() {
		signals := baselineTightSignals("store.go", goNonTableCalls)

		var subjects []string
		for _, signal := range signals {
			subjects = append(subjects, signal.Subject)
		}
		Expect(subjects).To(Equal([]string{"NewE"}), "os.Getpid, net.ParseIP, http.NewRequest and sql.Drivers are not in the table; os.Getenv is")
	})

	It("does not read a type parameter of the function as a type of the package, and still reports a generic type of the package", func() {
		signals := baselineTightSignals("store.go", goTypeParameterResults)

		var subjects []string
		for _, signal := range signals {
			subjects = append(subjects, signal.Subject)
		}
		Expect(subjects).To(Equal([]string{"NewBox"}), "NewValue and NewPointer return their caller's type; NewBox returns Box, a type of the package")
	})

	It("does not see I/O that a constructor reaches through a helper (a documented miss)", func() {
		Expect(baselineTightSignals("store.go", goConstructorThroughHelper)).To(BeEmpty())
	})

	It("leaves a TypeScript constructor's signal as it was, apart from the version", func() {
		signals := baselineTightSignals("service.ts", tsConstructorWithCollaborator)

		Expect(signals).To(HaveLen(1))
		Expect(signals[0].Subject).To(Equal("HttpClient"))
		Expect(signals[0].Evidence).To(BeEmpty())
		Expect(signals[0].MachineEvidence).To(BeEmpty())
		Expect(signals[0].RelatedLocations).To(BeEmpty())
		Expect(signals[0].RuleVersion).To(Equal("2"))
		Expect(signals[0].WhyItMatters).To(ContainSubstring("instantiates its own collaborators"))
		Expect(signals[0].Recommendation).To(ContainSubstring("instead of instantiating them directly"))
	})

	Describe("in a diff", func() {
		diffTight := func(base, head string) []codesignal.Signal {
			repo := newTempGitRepo()
			baseSHA := commitFile(repo, "store.go", base)
			commitFile(repo, "store.go", head)
			report, _ := runCoachCodesignal(repo, baseSHA)
			return tightSignals(report, "store.go")
		}

		It("keeps a flagged constructor existing, and marks it changed, when it gains a call", func() {
			signals := diffTight(goStoreThreeCalls, goStoreFourCalls)

			Expect(signals).To(HaveLen(1), "an added call is not a resolved finding plus an introduced one")
			Expect(signals[0].Lifecycle).To(Equal(codesignal.Lifecycle("existing")))
			Expect(signals[0].Changed).To(BeTrue(), "the new call is in the diff, though the first is not")
		})

		It("keeps it existing and unchanged when only another part of the file is edited", func() {
			signals := diffTight(goStoreThreeCalls, goStoreThreeCalls+"\nvar unrelated = 1\n")

			Expect(signals).To(HaveLen(1))
			Expect(signals[0].Lifecycle).To(Equal(codesignal.Lifecycle("existing")))
			Expect(signals[0].Changed).To(BeFalse())
		})
	})
})
