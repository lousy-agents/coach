package verifiedcompiler

import "fmt"

type pin struct {
	packageJSON     []byte
	packageLockJSON []byte
}

func loadPin(version string) (pin, error) {
	packageJSON, err := pinsFS.ReadFile("pins/" + version + "/package.json")
	if err != nil {
		return pin{}, fmt.Errorf("%w: %s", ErrUnsupportedVersion, version)
	}
	lock, err := pinsFS.ReadFile("pins/" + version + "/package-lock.json")
	if err != nil {
		return pin{}, fmt.Errorf("%w: %s", ErrUnsupportedVersion, version)
	}
	return pin{packageJSON: packageJSON, packageLockJSON: lock}, nil
}
