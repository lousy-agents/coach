# birdcount

birdcount sums up the winter counts of water birds. Each observer writes a text
file for each visit to a site; birdcount reads a folder with all of them.

    birdcount species [-site SITE] DIR   species with their highest counts
    birdcount sites DIR                  sites with their visits
    birdcount export DIR FILE            all counts as CSV

`export` never replaces a file that exists.

A list is a file that ends in `.txt`, at any depth below DIR:

    site: Long Marsh
    date: 2026-01-05
    observer: Ada
    Mallard 12
    Grey heron 2   # both on the island

A species that appears twice in a list is added up. Upper and lower case don't
matter in the names of sites and species. The same birds are often counted again
on the next visit, so birdcount never adds counts of different days: a site has
as many birds of a species as on its best day.

If a list can't be read, birdcount names the file and stops. The exit code is 0
on success, 1 on failure and 2 if the command line is wrong.
