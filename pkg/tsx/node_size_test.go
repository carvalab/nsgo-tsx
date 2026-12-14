package tsx

import (
	"testing"
	"unsafe"
)

// TestNodeIsSmall guards the renderer node's size: a node holds one kind's
// props behind a pointer, not every kind's, so 1,000 rows stay small in the
// heap.
func TestNodeIsSmall(t *testing.T) {
	const max = 96
	got := unsafe.Sizeof(node{})
	t.Logf("node is %d bytes", got)
	if got > max {
		t.Errorf("node is %d bytes, want at most %d", got, max)
	}
}
