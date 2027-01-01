package main_test

import (
	"encoding/json"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const requiredLayerKey = "required_layer"

// generatedPolicy is the policy of a program with the given entry kind, by key, so that an absent key differs from an
// empty one.
func generatedPolicy(entry string, languageFlags ...string) map[string]any {
	cell := baseCell
	cell.entry = entry
	args := append(languageFlags, cell.flags()...)
	program := generateOne(GinkgoT().TempDir(), append(args, "--seed", "4", "--no-mutation")...)

	var policy map[string]any
	ExpectWithOffset(1, json.Unmarshal(readTree(program.Path)[".lousy-agents/coach.json"], &policy)).To(Succeed())
	ExpectWithOffset(1, policy).To(HaveKey("forbidden_imports"))
	return policy
}

// Coach reports a review as incomplete when a policy sets required_layer and it recognises no route handler, so a
// program without one could never pass its own hook.
var _ = Describe("the required layer of a generated policy", func() {
	It("is the layer below the entry layer in a Go program with an HTTP handler (R3)", func() {
		policy := generatedPolicy("http_handler")

		second := policy["layers"].([]any)[1].(map[string]any)["name"]
		Expect(policy).To(HaveKeyWithValue(requiredLayerKey, second))
	})

	DescribeTable("is not set in a Go program without an HTTP handler (R3)",
		func(entry string) {
			Expect(generatedPolicy(entry)).NotTo(HaveKey(requiredLayerKey))
		},
		Entry("a function", "function"),
		Entry("a method", "method"),
		Entry("a command", "command"),
	)

	DescribeTable("is not set in a TypeScript program, whatever its entry (R3)", Label(typeScriptLabel),
		func(entry string) {
			Expect(generatedPolicy(entry, "--language", "typescript")).NotTo(HaveKey(requiredLayerKey))
		},
		Entry("a function", "function"),
		Entry("a method", "method"),
		Entry("a handler that no framework registers", "http_handler"),
		Entry("a command", "command"),
	)
})
