//go:build !js

package tsx

// lazyWeb makes the web APIs lazily on moejs: each of webGlobals is a
// property of the realm's global object whose value web.js makes on its
// first read.
func (r *runtime) lazyWeb() bool {
	for _, name := range webGlobals {
		r.vm.DefineLazyGlobal(name, func() any { return r.webGlobal(name) })
	}
	return true
}
