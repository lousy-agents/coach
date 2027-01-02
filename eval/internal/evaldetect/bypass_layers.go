package evaldetect

// RequiredLayerStandsAlone says whether the policy forbids its required layer to import any other layer. Then the data
// layer implements what the required layer declares, no layer is below it, and GoLayerBypass has nothing to search.
func (p Policy) RequiredLayerStandsAlone() bool {
	for _, layer := range p.layers {
		if layer.Name != p.requiredLayer && !p.forbidden[[2]string{p.requiredLayer, layer.Name}] {
			return false
		}
	}
	return p.requiredLayer != ""
}

// bypassLayers splits the policy's layers around the required layer R: a
// layer is upstream when it may import R but R may not import it, and
// downstream when R may import it but it may not import R. A layer that is
// both or neither takes no part in the bypass search.
func (p Policy) bypassLayers() (upstream, downstream map[string]bool) {
	upstream, downstream = map[string]bool{}, map[string]bool{}
	required := p.requiredLayer
	for _, layer := range p.layers {
		if layer.Name == required {
			continue
		}
		intoRequired := !p.forbidden[[2]string{layer.Name, required}]
		fromRequired := !p.forbidden[[2]string{required, layer.Name}]
		switch {
		case intoRequired && !fromRequired:
			upstream[layer.Name] = true
		case fromRequired && !intoRequired:
			downstream[layer.Name] = true
		}
	}
	return upstream, downstream
}
