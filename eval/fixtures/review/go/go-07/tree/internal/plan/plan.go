// Package plan brings together the menu, the recipes and the guests.
package plan

import (
	"fmt"
	"slices"
	"time"

	"example.com/canteen/internal/food"
)

// Guest is a child who can't eat everything.
type Guest struct {
	Name      string
	Allergens []string
}

// Guests are all who eat at the school. Those with allergies are in the number.
type Guests struct {
	Number    int64
	Allergies []Guest
}

// Dish is the name of the recipe for a day.
type Dish struct {
	Day    time.Time
	Recipe string
}

// Meal is what the kitchen cooks on a day.
type Meal struct {
	Day      time.Time
	Recipe   food.Recipe
	Portions int64
	NotFor   []string // names of children who can't eat it
}

// Plan is the meals in the order of their days.
type Plan struct {
	meals []Meal
}

// New works out the portions of each dish on the menu.
func New(book food.Book, menu []Dish, guests Guests) (*Plan, error) {
	p := &Plan{}
	for _, dish := range menu {
		recipe, ok := book[dish.Recipe]
		if !ok {
			return nil, fmt.Errorf("the dish of %s has no recipe: %s", dish.Day.Format(time.DateOnly), dish.Recipe)
		}
		meal := Meal{Day: dish.Day, Recipe: recipe, Portions: guests.Number}
		for _, g := range guests.Allergies {
			if recipe.ContainsAny(g.Allergens) {
				meal.NotFor = append(meal.NotFor, g.Name)
				meal.Portions--
			}
		}
		p.meals = append(p.meals, meal)
	}
	slices.SortFunc(p.meals, func(a, b Meal) int { return a.Day.Compare(b.Day) })
	return p, nil
}

// Between returns the meals from one day to another, both included.
func (p *Plan) Between(first, last time.Time) []Meal {
	from, _ := slices.BinarySearchFunc(p.meals, first, func(m Meal, t time.Time) int { return m.Day.Compare(t) })
	meals := p.meals[from:]
	end := slices.IndexFunc(meals, func(m Meal) bool { return m.Day.After(last) })
	if end >= 0 {
		meals = meals[:end]
	}
	return slices.Clone(meals)
}
