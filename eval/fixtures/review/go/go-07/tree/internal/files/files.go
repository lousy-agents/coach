// Package files reads the folder of a kitchen.
package files

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strconv"
	"strings"
	"time"

	"example.com/canteen/internal/food"
	"example.com/canteen/internal/plan"
)

// readLines calls use with every line of a file that isn't empty.
func readLines(kitchen fs.FS, name string, use func(line string) error) error {
	text, err := fs.ReadFile(kitchen, name)
	if err != nil {
		return err
	}
	number := 0
	for line := range strings.Lines(string(text)) {
		number++
		line = strings.Join(strings.Fields(line), " ")
		if line == "" {
			continue
		}
		if err := use(line); err != nil {
			return fmt.Errorf("%s, line %d: %w", name, number, err)
		}
	}
	return nil
}

// splitList reads words with commas in between, in lower case.
func splitList(s string) []string {
	var words []string
	for word := range strings.SplitSeq(strings.ToLower(s), ",") {
		if word = strings.TrimSpace(word); word != "" {
			words = append(words, word)
		}
	}
	return words
}

// Recipes reads all recipes.
func Recipes(kitchen fs.FS) (food.Book, error) {
	names, err := fs.Glob(kitchen, "recipes/*.txt")
	if err != nil {
		return nil, err
	}
	if len(names) == 0 {
		return nil, errors.New("the folder recipes has no recipes")
	}
	book := food.Book{}
	for _, name := range names {
		recipe, err := readRecipe(kitchen, name)
		if err != nil {
			return nil, err
		}
		book[strings.TrimSuffix(path.Base(name), ".txt")] = recipe
	}
	return book, nil
}

func readRecipe(kitchen fs.FS, name string) (food.Recipe, error) {
	var r food.Recipe
	err := readLines(kitchen, name, func(line string) error {
		first, rest, _ := strings.Cut(line, " ")
		switch {
		case r.Title == "":
			r.Title = line
		case first == "serves":
			n, err := strconv.ParseInt(rest, 10, 64)
			if err != nil || n < 1 || n > 1000 {
				return fmt.Errorf("%q is not a number of portions", rest)
			}
			r.Serves = n
		case first == "contains":
			r.Allergens = splitList(rest)
		default:
			i, err := parseIngredient(line)
			if err != nil {
				return err
			}
			r.Ingredients = append(r.Ingredients, i)
		}
		return nil
	})
	if err == nil && (r.Serves == 0 || len(r.Ingredients) == 0) {
		err = fmt.Errorf("%s: the portions or the ingredients are missing", name)
	}
	return r, err
}

// parseIngredient reads a line like "2.5 kg carrots".
func parseIngredient(line string) (food.Ingredient, error) {
	parts := strings.SplitN(line, " ", 3)
	if len(parts) != 3 {
		return food.Ingredient{}, fmt.Errorf("%q has no amount, unit and name", line)
	}
	amount, err := food.ParseAmount(parts[0], parts[1])
	return food.Ingredient{Name: strings.ToLower(parts[2]), Amount: amount}, err
}

// Menu reads the dishes of all days.
func Menu(kitchen fs.FS) ([]plan.Dish, error) {
	var menu []plan.Dish
	seen := map[time.Time]bool{}
	err := readLines(kitchen, "menu.txt", func(line string) error {
		date, recipe, _ := strings.Cut(line, " ")
		day, err := time.Parse(time.DateOnly, date)
		if err != nil || recipe == "" {
			return fmt.Errorf("%q is not a date and a recipe", line)
		}
		if seen[day] {
			return fmt.Errorf("%s has a dish already", date)
		}
		seen[day] = true
		menu = append(menu, plan.Dish{Day: day, Recipe: recipe})
		return nil
	})
	return menu, err
}

// Guests reads who eats at the school.
func Guests(kitchen fs.FS) (plan.Guests, error) {
	var guests plan.Guests
	err := readLines(kitchen, "guests.txt", func(line string) error {
		fields := strings.SplitN(line, " ", 3)
		if len(fields) != 3 {
			return fmt.Errorf("%q is neither a class nor an allergy", line)
		}
		switch fields[0] {
		case "class":
			n, err := strconv.ParseInt(fields[2], 10, 64)
			if err != nil || n < 1 || n > 1000 {
				return fmt.Errorf("%q is not a number of children", fields[2])
			}
			guests.Number += n
		case "allergy":
			guests.Allergies = append(guests.Allergies, plan.Guest{Name: fields[1], Allergens: splitList(fields[2])})
		default:
			return fmt.Errorf("%q is neither a class nor an allergy", line)
		}
		return nil
	})
	if err == nil && guests.Number < int64(len(guests.Allergies)) {
		err = errors.New("guests.txt: there are more allergies than children")
	}
	return guests, err
}
