package noshow

// importLoaders is where the import stands that loads each of some files, with no path for one that no import loads.
type importLoaders map[string]Location

// placeLoaders notes where the import stands that loads each file an edge names for nothing: the first of the fewest hops, as
// the edges are sorted.
func (w *walker) placeLoaders() {
	loaders := importLoaders{}
	for _, edge := range w.imports.edges {
		loaders.await(edge)
	}
	if len(loaders) == 0 {
		return
	}
	for _, edge := range w.imports.edges {
		loaders.note(edge)
	}
	for i, edge := range w.imports.edges {
		w.imports.edges[i].anyway.places = loaders.placesFor(edge)
	}
}

func (l importLoaders) await(edge importEdge) {
	if !edge.anyway.is {
		return
	}
	for _, name := range edge.names {
		l[name] = Location{}
	}
}

func (l importLoaders) note(edge importEdge) {
	if known, isNamed := l[edge.fact.To]; isNamed && known.Path == "" && edge.fact.Status == EdgeOK {
		at := edge.fact.Range
		l[edge.fact.To] = Location{Path: edge.fact.From, Range: &at}
	}
}

func (l importLoaders) placesFor(edge importEdge) []Location {
	if !edge.anyway.is {
		return nil
	}
	places := []Location{}
	for _, name := range edge.names {
		if at := l[name]; at.Path != "" {
			places = append(places, at)
		}
	}
	return places
}
