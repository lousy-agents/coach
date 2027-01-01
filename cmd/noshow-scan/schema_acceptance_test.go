package main

import (
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type objectSchema struct {
	AdditionalProperties *bool                      `json:"additionalProperties"`
	Required             []string                   `json:"required"`
	Properties           map[string]json.RawMessage `json:"properties"`
}

func schemaFile(name string) objectSchema {
	GinkgoHelper()
	body, err := os.ReadFile("schemas/1/" + name)
	Expect(err).NotTo(HaveOccurred())
	return objectIn(body)
}

func objectIn(body []byte) objectSchema {
	GinkgoHelper()
	var schema objectSchema
	Expect(json.Unmarshal(body, &schema)).To(Succeed())
	Expect(schema.AdditionalProperties).To(HaveValue(BeFalse()))
	return schema
}

func names(schema objectSchema) []string {
	var found []string
	for name := range schema.Properties {
		found = append(found, name)
	}
	slices.Sort(found)
	return found
}

var _ = Describe("the schemas of version 1", func() {
	It("name every request field the command accepts, and no other", func() {
		schema := schemaFile("request.schema.json")
		request := requestFor(GinkgoT().TempDir())
		request["ignored"], request["disable_ignore"], request["limits"] = []string{}, false, map[string]any{}

		Expect(names(schema)).To(ConsistOf("schema_version", "root", "ignored", "disable_ignore", "limits", "deadline"))
		Expect(schema.Required).To(ConsistOf("schema_version", "root", "deadline"))
		Expect(string(schema.Properties["schema_version"])).To(MatchJSON(`{"const":"1"}`))
		for name := range request {
			Expect(schema.Properties).To(HaveKey(name))
		}
		scanned(request)
	})

	It("name every limit of noshow, and no other", func() {
		var limits []string
		for i := range reflect.TypeFor[noshow.Limits]().NumField() {
			name, _, _ := strings.Cut(reflect.TypeFor[noshow.Limits]().Field(i).Tag.Get("json"), ",")
			limits = append(limits, name)
		}

		schema := objectIn(schemaFile("request.schema.json").Properties["limits"])

		Expect(names(schema)).To(ConsistOf(limits))
	})

	It("give the answer a version and a report, and nothing else", func() {
		schema := schemaFile("response.schema.json")

		Expect(names(schema)).To(ConsistOf("schema_version", "report"))
		Expect(schema.Required).To(ConsistOf("schema_version", "report"))
		Expect(string(schema.Properties["schema_version"])).To(MatchJSON(`{"const":"1"}`))
	})
})
