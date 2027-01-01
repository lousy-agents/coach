# canteen

canteen helps the cook of a school kitchen: how much goes into the pot today, and
who can't eat it?

    canteen recipes DIR               all recipes with their allergens
    canteen cook DIR RECIPE PORTIONS  a recipe for that many portions
    canteen menu DIR FROM TO          dishes and portions between two dates

DIR is the folder of the kitchen:

- `recipes/` has a file for each recipe. The name of `carrot-soup.txt` without the
  ending is the name of the recipe:

      Carrot soup
      serves 10
      contains celery, milk
      2.5 kg carrots
      1 l milk
      10 pc rolls

- `menu.txt` has a line for each day, such as `2026-05-04 carrot-soup`.
- `guests.txt` says who eats: `class 1a 24` for the 24 children of a class, and
  `allergy Mia milk, nuts` for a child among them.

Amounts are in g, kg, ml, l or pc, for pieces. They are rounded up to full grams,
millilitres and pieces. A child who can't eat the dish of the day gets something
else and isn't counted in the portions of that day.

The exit code is 0 on success, 1 on failure and 2 if the command line is wrong.
