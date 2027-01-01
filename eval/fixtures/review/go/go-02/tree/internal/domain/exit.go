package domain

import "fmt"

// Exit is what a program left behind when it ended.
type Exit struct {
	Code   int
	Output []byte
}

func (e Exit) Describe() string {
	if e.Code == 0 {
		return "ok"
	}
	return fmt.Sprintf("failed (exit %d)", e.Code)
}
