package food

import "slices"

// Ingredient is an amount of something.
type Ingredient struct {
	Name   string
	Amount Amount
}

// Recipe is a dish.
type Recipe struct {
	Title       string
	Serves      int64
	Allergens   []string
	Ingredients []Ingredient
}

// For returns the recipe with the ingredients for other portions.
func (r Recipe) For(portions int64) Recipe {
	scaled := r
	scaled.Serves = portions
	scaled.Ingredients = make([]Ingredient, 0, len(r.Ingredients))
	for _, i := range r.Ingredients {
		i.Amount = i.Amount.Scale(portions, r.Serves)
		scaled.Ingredients = append(scaled.Ingredients, i)
	}
	return scaled
}

// ContainsAny tells whether one of the allergens is in the dish.
func (r Recipe) ContainsAny(allergens []string) bool {
	return slices.ContainsFunc(allergens, func(a string) bool { return slices.Contains(r.Allergens, a) })
}

// Book is recipes by their names.
type Book map[string]Recipe
