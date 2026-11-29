package evalharness

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// loadDetectionFixtures reads the cached fixtures under root. A root that is not there is an empty cache unless it was named.
func loadDetectionFixtures(root, repo string, named bool) ([]detectionFixture, error) {
	entries, err := os.ReadDir(root)
	if os.IsNotExist(err) && !named {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("the fixtures directory %s cannot be read: %v", root, err)
	}
	var fixtures []detectionFixture
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		fixture, err := loadDetectionFixture(filepath.Join(root, entry.Name()), repo)
		if err != nil {
			return nil, err
		}
		fixtures = append(fixtures, fixture)
	}
	sort.Slice(fixtures, func(i, j int) bool { return fixtures[i].id < fixtures[j].id })
	return fixtures, nil
}

// loadDetectionFixture reads and checks the manifest of the fixture in dir, and finds its two trees.
func loadDetectionFixture(dir, repo string) (detectionFixture, error) {
	name := filepath.Base(dir)
	data, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		return detectionFixture{}, fmt.Errorf("fixture %s: no manifest.json: %v", name, err)
	}
	fixture, err := parseDetectionManifest(name, data)
	if err != nil {
		return detectionFixture{}, err
	}
	fixture.base, fixture.mutated = filepath.Join(dir, "base"), filepath.Join(dir, "mutated")
	if err := requireTrees(name, fixture.base, fixture.mutated); err != nil {
		return detectionFixture{}, err
	}
	if problem := fixture.basisProblem(repo); problem != "" {
		return detectionFixture{}, fmt.Errorf("fixture %s: %s", name, problem)
	}
	return fixture, nil
}

func requireTrees(name string, trees ...string) error {
	for _, tree := range trees {
		if info, err := os.Stat(tree); err != nil || !info.IsDir() {
			return fmt.Errorf("fixture %s: no %s tree", name, filepath.Base(tree))
		}
	}
	return nil
}
