package doctor_test

import (
	"fmt"
	"io/fs"
)

func (c canaryFS) Lstat(name string) (fs.FileInfo, error) {
	if err := c.fail("lstat", name); err != nil {
		return nil, err
	}
	info, err := c.base.Lstat(name)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", canary, err)
	}
	return canaryInfo{FileInfo: info}, nil
}

func (c canaryFS) Stat(name string) (fs.FileInfo, error) {
	if err := c.fail("stat", name); err != nil {
		return nil, err
	}
	info, err := fs.Stat(c.base, name)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", canary, err)
	}
	return canaryInfo{FileInfo: info}, nil
}
