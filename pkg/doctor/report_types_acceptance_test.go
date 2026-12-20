package doctor_test

import (
	"io/fs"
	"reflect"
	"time"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// hostCarriers walks the type graph below t and names each field whose type could carry host data an FS handed out:
// an interface such as error or any, a func, a chan, a time.Time, or any type from io/fs (consensus panel Q18b).
func hostCarriers(t reflect.Type) []string {
	var found []string
	seen := map[reflect.Type]bool{}
	var visit func(t reflect.Type, at string)
	visit = func(t reflect.Type, at string) {
		if seen[t] {
			return
		}
		seen[t] = true
		if carriesHostData(t) {
			found = append(found, at)
			return
		}
		for _, next := range typesBelow(t) {
			visit(next.typ, at+next.name)
		}
	}
	visit(t, t.Name())
	return found
}

func carriesHostData(t reflect.Type) bool {
	switch t.Kind() {
	case reflect.Interface, reflect.Func, reflect.Chan, reflect.UnsafePointer:
		return true
	}
	return t == reflect.TypeFor[time.Time]() || t.PkgPath() == reflect.TypeFor[fs.FileMode]().PkgPath()
}

type typeStep struct {
	name string
	typ  reflect.Type
}

func typesBelow(t reflect.Type) []typeStep {
	switch t.Kind() {
	case reflect.Struct:
		steps := make([]typeStep, 0, t.NumField())
		for i := range t.NumField() {
			steps = append(steps, typeStep{name: "." + t.Field(i).Name, typ: t.Field(i).Type})
		}
		return steps
	case reflect.Slice, reflect.Array, reflect.Pointer:
		return []typeStep{{name: "[]", typ: t.Elem()}}
	case reflect.Map:
		return []typeStep{{name: "[key]", typ: t.Key()}, {name: "[value]", typ: t.Elem()}}
	}
	return nil
}

type reportWithError struct {
	Facts struct{ Err error }
}

type reportWithTime struct {
	Notices []struct{ At time.Time }
}

type reportWithMode struct {
	Files map[string]fs.FileMode
}

var _ = Describe("doctor.Report's types can hold no host data (consensus panel Q18b)", func() {
	It("has no field of interface, func or chan kind, no time.Time and no io/fs type anywhere below it", func() {
		Expect(hostCarriers(reflect.TypeFor[doctor.Report]())).To(BeEmpty())
	})

	DescribeTable("finds such a field wherever it is",
		func(t reflect.Type, want string) {
			Expect(hostCarriers(t)).To(Equal([]string{want}))
		},
		Entry("an error in a nested struct", reflect.TypeFor[reportWithError](), "reportWithError.Facts.Err"),
		Entry("a time.Time in a slice of structs", reflect.TypeFor[reportWithTime](), "reportWithTime.Notices[].At"),
		Entry("an io/fs type as a map's value", reflect.TypeFor[reportWithMode](), "reportWithMode.Files[value]"),
	)
})
