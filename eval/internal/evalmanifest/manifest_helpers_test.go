package evalmanifest_test

import (
	"errors"
	"fmt"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalmanifest"
)

// row renders one manifest row. extra is raw JSON members added after the required ones.
func row(id, expect string, extra ...string) string {
	members := []string{
		fmt.Sprintf(`"row_id":%q`, id), `"rule_id":"state.hidden_input_mutation"`,
		fmt.Sprintf(`"expect":%q`, expect), fmt.Sprintf(`"path":"src/%s.ts"`, id),
	}
	return "{" + strings.Join(append(members, extra...), ",") + "}"
}

func manifestOf(languages string, rows ...string) string {
	return fmt.Sprintf(`{"schema_version":"1","language":%s,"rows":[%s]}`, languages, strings.Join(rows, ","))
}

func parseRows(rows ...string) (evalmanifest.Manifest, error) {
	return evalmanifest.Parse([]byte(manifestOf(`["typescript"]`, rows...)))
}

func problemsOf(err error) []evalmanifest.Problem {
	GinkgoHelper()
	var invalid *evalmanifest.ValidationError
	Expect(errors.As(err, &invalid)).To(BeTrue(), "expected a ValidationError, got %v", err)
	return invalid.Problems
}

func haveProblem(rowID, field string) OmegaMatcher {
	return And(HaveField("Row", rowID), HaveField("Field", field))
}
