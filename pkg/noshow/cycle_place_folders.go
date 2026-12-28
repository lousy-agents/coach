package noshow

import "slices"

// goOnBelow returns the places whose patterns go on below folder. It works them out from those of the folder above, which it
// keeps, so that many links in one folder cost little each.
func (c *cyclePlaces) goOnBelow(folder string) []placeBelow {
	if known, found := c.goingOn[folder]; found {
		return known
	}
	above := []placeBelow{}
	if up := folderOf(folder); up != "." {
		above = c.goOnBelow(up)
		c.goingOn[up] = above
	} else {
		places := c.spec.linkPlaces()
		for i := range places {
			above = append(above, placeBelow{linkPlace: &places[i], rests: []string{places[i].Pattern}})
		}
	}
	goesOn := []placeBelow{}
	for _, place := range above {
		if !c.tick() {
			return nil
		}
		if rests := place.restsAfter(baseName(folder)); len(rests) > 0 {
			goesOn = append(goesOn, placeBelow{linkPlace: place.linkPlace, rests: rests})
		}
	}
	return goesOn
}

func (p placeBelow) restsAfter(folder string) []string {
	rests := []string{}
	for _, rest := range p.rests {
		rests = append(rests, restsAfter(rest, folder)...)
	}
	slices.Sort(rests)
	return slices.Compact(rests)
}
