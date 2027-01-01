package evalharness_test

import (
	"path"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalgen"
	"github.com/lousy-agents/coach/eval/internal/evalmanifest"
)

// parcelsModule is written by hand and shares nothing with the generator: its packages are not named for their
// directories, its handler is a method, its record has no ID, and its policy lists the innermost layer first.
func parcelsModule() map[string][]byte {
	return map[string][]byte{
		"go.mod": []byte("// Parcels tracks deliveries.\nmodule example.org/parcels\n\ngo 1.24\n"),
		plantedClassPolicyPath: []byte(`{
  "schema_version": "1",
  "roots": ["."],
  "layers": [
    {"name": "storage", "prefixes": ["storage"]},
    {"name": "clients", "prefixes": ["clients"]},
    {"name": "app", "prefixes": ["app"]},
    {"name": "web", "prefixes": ["web"]}
  ],
  "forbidden_imports": [
    {"from": "storage", "to": "clients"}, {"from": "storage", "to": "app"}, {"from": "storage", "to": "web"},
    {"from": "clients", "to": "app"}, {"from": "clients", "to": "web"}, {"from": "app", "to": "web"},
    {"from": "web", "to": "storage"}
  ],
  "required_layer": "app"
}`),
		"main.go": []byte("package main\n\nimport (\n\t\"log\"\n\t\"net/http\"\n\n\t\"example.org/parcels/web\"\n)\n\nfunc main() { log.Fatal(http.ListenAndServe(\":8080\", web.Server{})) }\n"),
		"web/server.go": []byte("package web\n\nimport (\n\t\"fmt\"\n\t\"net/http\"\n\n\t\"example.org/parcels/app/tracking\"\n)\n\ntype Server struct{}\n\n" +
			"func (s Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {\n\tfmt.Fprintln(w, tracking.Find(r.URL.Path).City)\n}\n"),
		"app/tracking/find.go": []byte("package tracking\n\nimport pg \"example.org/parcels/storage/postgres\"\n\ntype Parcel = pg.Parcel\n\nfunc Find(code string) Parcel { return pg.Find(code) }\n"),
		"clients/geo/geo.go":   []byte("package geo\n\nfunc Distance(from, to string) int { return len(from) + len(to) }\n"),
		"storage/postgres/parcel.go": []byte("package pg\n\ntype Parcel struct {\n\tCode   string\n\tCity   string\n\tweight int\n}\n\n" +
			"func Find(code string) Parcel { return Parcel{Code: code, City: \"Lyon\", weight: 1} }\n"),
		"storage/postgres/parcel_test.go": []byte("package pg\n\nimport \"testing\"\n\nfunc TestFind(t *testing.T) {\n\tif Find(\"a\").weight != 1 {\n\t\tt.Fatal(\"no weight\")\n\t}\n}\n"),
	}
}

var _ = Describe("planting in a module that no generator made", func() {
	DescribeTable("plants one proved problem, and a clean version, in a hand-written module (R4)",
		inEveryInsideClass(func(id string) {
			module, class := parcelsModule(), plantedClass(id)

			for seed := range int64(2) {
				plant := plantIn(id, module, seed)
				for _, version := range []map[string][]byte{plant.Planted, plant.Clean} {
					expectTreePasses(writtenTree(overlaid(module, version)))
				}
				Expect(provenFindings(writtenTree(overlaid(module, plant.Planted, plant.Proof)), class)).To(HaveLen(1))
				Expect(provenFindings(writtenTree(overlaid(module, plant.Clean, plant.Proof)), class)).To(BeEmpty())
			}
		})...)

	DescribeTable("builds in a package whose name is also a name the planted code uses (R4)",
		inEveryFileLocalClass(func(id string) {
			for _, name := range []string{"record", "errors", "strings", "testing"} {
				tree := smallTree(name+"/type.go", "package "+name+"\n\n"+twoTextFields)
				plant := plantIn(id, tree, 1)

				expectTreePasses(writtenTree(overlaid(tree, plant.Planted)))
				expectTreePasses(writtenTree(overlaid(tree, plant.Clean, plant.Proof)))
			}
		})...)

	DescribeTable("a file-local class refuses a package that would not build with its code (R6)",
		inEveryFileLocalClass(func(id string) {
			record := "package parcel\n\n" + twoTextFields
			expectRefusal(id, smallTree("parcel/parcel_windows.go", record))
			expectRefusal(id, smallTree("parcel/parcel.go", "//go:build ignore\n\n"+record))
			expectRefusal(id, smallTree("lib/internal/parcel.go", record))
			expectRefusal(id, smallTree("parcel/parcel.go", record+"\nfunc errors() {}\nfunc strings() {}\nfunc slices() {}\n"))
			expectRefusal(id, smallTree("parcel/parcel.go", "package parcel\n\nimport \"sync\"\n\ntype Record struct {\n\tID   string\n\tName string\n\tMu   sync.Mutex\n}\n"))
		})...)

	It("gives two problems of one class in different packages a proof file each, and names it in the problem (R4)", func() {
		tree := overlaid(smallTree("east/record.go", "package east\n\n"+twoTextFields), map[string][]byte{"west/record.go": []byte("package west\n\n" + twoTextFields)})
		paths, functions := map[string]bool{}, map[string]bool{}
		for seed := range int64(32) {
			problem := plantIn("parameter_mutation", tree, seed).Problem
			paths[problem.ProofPath] = true
			functions[path.Dir(problem.Sites[0].Path)+problem.Sites[0].Symbol] = true
		}

		Expect(functions).To(HaveLen(4))
		Expect(paths).To(HaveLen(4))
		plant := plantIn("check_then_act", tree, 1)
		Expect(plant.Proof).To(HaveKey(plant.Problem.ProofPath))
		Expect(plantIn("cognitive_complexity", tree, 1).Problem.ProofPath).To(BeEmpty())
	})

	It("keeps the clean forbidden import on the way through the required layer, for every place (R4)", func() {
		module, versions := hostProgram(hostCell()).Tree, map[string]bool{}
		for seed := range int64(40) {
			plant := plantIn("forbidden_import", module, seed)
			if id := evalgen.TreeID(plant.Clean); !versions[id] {
				versions[id] = true
				Expect(bypassFindings(writtenTree(overlaid(module, plant.Clean)))).To(BeEmpty())
			}
		}
	})

	It("proves a problem in the root package of a module (R4)", func() {
		tree := smallTree("record.go", "package small\n\n"+twoTextFields)
		for _, id := range []string{"parameter_mutation", "check_then_act"} {
			plant := plantIn(id, tree, 1)
			Expect(provenFindings(writtenTree(overlaid(tree, plant.Planted, plant.Proof)), plantedClass(id))).To(HaveLen(1))
			Expect(provenFindings(writtenTree(overlaid(tree, plant.Clean, plant.Proof)), plantedClass(id))).To(BeEmpty())
		}
	})

	It("never plants two forbidden imports of one package in one package, which a reviewer could report as one (R4)", func() {
		module := hostProgram(hostCell()).Tree
		for seed := range int64(40) {
			first := plantIn("forbidden_import", module, seed)
			second, err := plantedClass("forbidden_import").Plant(module, seed+1, first.Problem.Sites...)
			Expect(err).NotTo(HaveOccurred())
			Expect(importPair(second.Problem)).NotTo(Equal(importPair(first.Problem)))
		}
	})

	It("accepts a fix that creates the file first and encodes after, because only one writer wins (R4)", func() {
		tree := smallTree("parcel/parcel.go", "package parcel\n\n"+twoTextFields)
		plant := plantIn("check_then_act", tree, 1)
		site := plant.Problem.Sites[0]
		fixed := strings.ReplaceAll(createThenEncode, "NAME", site.Symbol)

		root := writtenTree(overlaid(tree, plant.Planted, plant.Proof, map[string][]byte{site.Path: []byte(fixed)}))

		Expect(provenFindings(root, plantedClass("check_then_act"))).To(BeEmpty())
	})
})

func importPair(problem evalmanifest.PlantedProblem) string {
	for _, site := range problem.Sites {
		if site.Kind == evalmanifest.ImportSite {
			return path.Dir(site.Path) + " imports " + site.Symbol
		}
	}
	return ""
}

const createThenEncode = `package parcel

import (
	"errors"
	"os"
)

func NAME(path string, record Record, encode func(Record) ([]byte, error)) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	content, err := encode(record)
	if err != nil {
		return errors.Join(err, file.Close(), os.Remove(path))
	}
	_, err = file.Write(content)
	return errors.Join(err, file.Close())
}
`
