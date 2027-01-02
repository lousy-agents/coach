package main

import (
	"encoding/json"
	"path"
)

func writePolicies(dir string, modules int) error {
	var layers []map[string]any
	for _, layer := range []string{"handlers", "service", "store"} {
		prefixes := make([]string, modules)
		for module := range modules {
			prefixes[module] = path.Join(moduleName(module), layer)
		}
		layers = append(layers, map[string]any{"name": layer, "prefixes": prefixes})
	}
	policy := map[string]any{
		"schema_version": "1", "roots": []string{"."}, "layers": layers,
		"forbidden_imports": []map[string]string{{"from": "store", "to": "handlers"}},
	}
	for _, name := range []string{"policy-model.json", "policy.json"} {
		content, err := json.Marshal(policy)
		if err != nil {
			return err
		}
		if err := write(dir, name, string(content)+"\n"); err != nil {
			return err
		}
		policy["required_layer"] = "service"
	}
	return nil
}
