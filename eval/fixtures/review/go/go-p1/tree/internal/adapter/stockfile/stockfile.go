package stockfile

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"example.com/cellar/internal/domain"
)

// StockFile is the stock list on disk.
type StockFile struct {
	path string
}

func New(path string) StockFile {
	return StockFile{path: path}
}

// Load reads the stock. A file that is missing is an error: an empty cellar
// has a file too, because its shelves are listed there.
func (f StockFile) Load() (domain.Stock, error) {
	body, err := os.ReadFile(f.path)
	if err != nil {
		return domain.Stock{}, fmt.Errorf("read stock: %w", err)
	}
	stock, err := decode(body)
	if err != nil {
		return domain.Stock{}, fmt.Errorf("stock file %s: %w", f.path, err)
	}
	return stock, nil
}

// Save replaces the file in one step.
func (f StockFile) Save(stock domain.Stock) error {
	body, err := encode(stock)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(f.path), ".stock-*")
	if err != nil {
		return fmt.Errorf("save stock: %w", err)
	}
	_, writeErr := tmp.Write(body)
	if err := errors.Join(writeErr, tmp.Close()); err != nil {
		return errors.Join(fmt.Errorf("save stock: %w", err), os.Remove(tmp.Name()))
	}
	if err := os.Rename(tmp.Name(), f.path); err != nil {
		return errors.Join(fmt.Errorf("save stock: %w", err), os.Remove(tmp.Name()))
	}
	return nil
}
