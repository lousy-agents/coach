package conformance

import (
	"encoding/base64"
	"fmt"
)

func declaredContent(file declaredFile) ([]byte, error) {
	switch {
	case file.Content != nil && file.ContentBase64 != nil:
		return nil, fmt.Errorf("file %q sets both content and content_base64", file.Path)
	case file.Content != nil:
		return []byte(*file.Content), nil
	case file.ContentBase64 == nil:
		return nil, fmt.Errorf("file %q sets neither content nor content_base64", file.Path)
	}
	data, err := base64.StdEncoding.DecodeString(*file.ContentBase64)
	if err != nil {
		return nil, fmt.Errorf("file %q has content_base64 that is not base64: %w", file.Path, err)
	}
	return data, nil
}
