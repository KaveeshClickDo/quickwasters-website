package htmlscan

import (
	"bytes"
	"sort"
)

// Edit replaces src[Start:End] with New. Start == End inserts New.
type Edit struct {
	Start, End int
	New        string
}

// Apply returns a copy of src with the edits made. Edits can be given in any order. Where two edits overlap, the
// one that starts first (or, at the same start, the longer one) wins and the other is dropped, so removing an element
// also drops any smaller edit inside it.
func Apply(src []byte, edits []Edit) []byte {
	sorted := make([]Edit, len(edits))
	copy(sorted, edits)
	sort.SliceStable(sorted, func(i, j int) bool {
		if sorted[i].Start != sorted[j].Start {
			return sorted[i].Start < sorted[j].Start
		}
		return sorted[i].End > sorted[j].End
	})
	var out bytes.Buffer
	out.Grow(len(src))
	pos := 0
	for _, e := range sorted {
		if e.Start < pos {
			continue // inside or overlapping an edit already made
		}
		out.Write(src[pos:e.Start])
		out.WriteString(e.New)
		pos = e.End
	}
	out.Write(src[pos:])
	return out.Bytes()
}
