package evalharness

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// loadDetectionFixtures reads the cached fixtures under root, and counts the entries of another kind that it left alone.
// A root that is not there is an empty cache unless it was named.
func loadDetectionFixtures(root, repo string, named bool) ([]detectionFixture, int, error) {
	entries, err := os.ReadDir(root)
	if os.IsNotExist(err) && !named {
		return nil, 0, nil
	}
	if err != nil {
		return nil, 0, fmt.Errorf("the fixtures directory %s cannot be read: %v", root, err)
	}
	var fixtures []detectionFixture
	skipped := 0
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		fixture, err := loadDetectionFixture(filepath.Join(root, entry.Name()), repo)
		if errors.Is(err, errOtherKind) {
			skipped++
			continue
		}
		if err != nil {
			return nil, 0, err
		}
		fixtures = append(fixtures, fixture)
	}
	sort.Slice(fixtures, func(i, j int) bool { return fixtures[i].id < fixtures[j].id })
	return fixtures, skipped, nil
}
