//go:build !js

package tsx

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestWebApisAreLazy checks that a runtime makes no web API until JS or Go
// reads one, and that a read of any global web.js assigns makes all of them.
func TestWebApisAreLazy(t *testing.T) {
	nsgotest.Start(t, func(cx *core.Scope) core.Node {
		for _, name := range webGlobals {
			r := newRuntime(cx)
			if r.web != nil {
				t.Fatal("the web APIs were made before any read")
			}
			if v := r.vm.Get(name); !defined(v) {
				t.Errorf("global %s is %v after its first read", name, v)
			}
			if r.web == nil {
				t.Errorf("reading %s made no web APIs", name)
			}
			// web.js assigns every name in webGlobals.
			if v := r.vm.Get(name); !defined(v) {
				t.Errorf("global %s is %v after web.js ran", name, v)
			}
		}
		return core.View{}
	})
}
