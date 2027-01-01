package domain

import "bytes"

// LastLines returns at most n lines from the end of output, without line ends.
func LastLines(output []byte, n int) []string {
	trimmed := bytes.TrimRight(output, "\r\n")
	if len(trimmed) == 0 || n <= 0 {
		return nil
	}
	start := len(trimmed)
	for range n {
		start = bytes.LastIndexByte(trimmed[:start], '\n')
		if start < 0 {
			break
		}
	}
	var lines []string
	for line := range bytes.SplitSeq(trimmed[start+1:], []byte("\n")) {
		lines = append(lines, string(bytes.TrimSuffix(line, []byte("\r"))))
	}
	return lines
}
