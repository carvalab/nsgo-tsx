//go:build js

package tsx

// lazyWeb leaves the web APIs as the page's engine makes them: defined when
// the runtime is made.
func (r *runtime) lazyWeb() bool { return false }
