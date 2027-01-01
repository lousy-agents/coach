package service

import "example.com/desk/internal/store"

// Find reads one line for a caller that may see it.
func Find(id string) string { return store.Load(id) }
