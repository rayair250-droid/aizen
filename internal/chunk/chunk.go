package chunk

import "strings"

// Split breaks text into overlapping chunks of `size` words, advancing by
// (size-overlap) words each step. Returns nil for blank input. Panics-free:
// callers may pass any size>0, overlap>=0 and overlap<size.
func Split(text string, size, overlap int) []string {
	fields := strings.Fields(text)
	if len(fields) == 0 {
		return nil
	}
	if size <= 0 {
		size = 1
	}
	if overlap < 0 || overlap >= size {
		overlap = 0
	}
	step := size - overlap
	var out []string
	for start := 0; start < len(fields); start += step {
		end := start + size
		if end > len(fields) {
			end = len(fields)
		}
		out = append(out, strings.Join(fields[start:end], " "))
		// Break when the next window would start at or past the end of text.
		// (start+step>=len, not end==len, which fires one iteration early and
		// would drop the final overlap chunk.)
		if start+step >= len(fields) {
			break
		}
	}
	return out
}
