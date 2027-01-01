// Package output writes recipes and plans as text.
package output

import (
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"

	"example.com/canteen/internal/food"
	"example.com/canteen/internal/plan"
)

// Recipes lists the recipes of a book by name.
func Recipes(w io.Writer, book food.Book) error {
	var b strings.Builder
	for _, name := range slices.Sorted(maps.Keys(book)) {
		r := book[name]
		fmt.Fprintf(&b, "%s: %s", name, r.Title)
		if len(r.Allergens) > 0 {
			fmt.Fprintf(&b, " (%s)", strings.Join(r.Allergens, ", "))
		}
		b.WriteByte('\n')
	}
	_, err := io.WriteString(w, b.String())
	return err
}

// Recipe writes a recipe for some portions.
func Recipe(w io.Writer, r food.Recipe, portions int64) error {
	var b strings.Builder
	fmt.Fprintf(&b, "%s for %d\n", r.Title, portions)
	for _, i := range r.Ingredients {
		fmt.Fprintf(&b, "  %s %s\n", i.Amount, i.Name)
	}
	_, err := io.WriteString(w, b.String())
	return err
}

// Menu lists meals with their portions and with the children who can't eat them.
func Menu(w io.Writer, meals []plan.Meal) error {
	var b strings.Builder
	for _, m := range meals {
		fmt.Fprintf(&b, "%s  %s, %d portions", m.Day.Format("Mon 2006-01-02"), m.Recipe.Title, m.Portions)
		if len(m.NotFor) > 0 {
			fmt.Fprintf(&b, ", not for %s", strings.Join(m.NotFor, ", "))
		}
		b.WriteByte('\n')
	}
	_, err := io.WriteString(w, b.String())
	return err
}
