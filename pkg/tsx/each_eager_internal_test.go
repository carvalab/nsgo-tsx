//go:build !js

package tsx

import (
	"testing"

	"github.com/nsgo-dev/nsgo-tsx/internal/js"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestEachLeavesRowsPastEagerRowsWaiting checks that an <Each> of many rows
// renders only its first eagerRows rows as it is made: the rest are one
// placeholder view each, which core sizes and asks for when culling brings
// them near the viewport, as NSH's Each leaves rows past EAGER_ROWS.
func TestEachLeavesRowsPastEagerRowsWaiting(t *testing.T) {
	const count, wantEager = 1000, 32
	var built, outputs, placeholders int
	nsgotest.Start(t, func(cx *core.Scope) core.Node {
		r := newRuntime(cx)
		r.sandbox = &sandboxed{}
		v, err := r.vm.RunString(`
			const { element } = require("nsgo:rt");
			let built = 0;
			const rows = Array.from({ length: 1000 }, (_, i) => i);
			const out = Each({ of: rows, key: (i) => i, children: (i) => { built++; return element("view") } });
			({ built, outputs: out() })
		`)
		if err != nil {
			t.Fatalf("each: %v", err)
		}
		o := v.(*js.Object)
		built = int(o.Get("built").ToInteger())
		items := r.arrayItems(o.Get("outputs"))
		outputs = len(items)
		for _, it := range items {
			if n := r.nodeOf(it); n != nil && n.kind == kindPlaceholder {
				placeholders++
			}
		}
		return core.View{}
	})
	if outputs != count {
		t.Fatalf("the each shows %d rows, want %d", outputs, count)
	}
	if built != wantEager {
		t.Errorf("the each rendered %d rows as it was made, want %d", built, wantEager)
	}
	if want := count - wantEager; placeholders != want {
		t.Errorf("%d rows are placeholders, want %d", placeholders, want)
	}
}
