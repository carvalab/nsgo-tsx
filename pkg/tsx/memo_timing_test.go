package tsx_test

import (
	"testing"
)

// TestComputedAndEachRunAtCreation checks that a computed and an Each
// closure run when they are made, before any reader reads what they hold:
// NSGo computes memos lazily, and TSX's eager() keeps the guest code out of
// the reader's call slice.
func TestComputedAndEachRunAtCreation(t *testing.T) {
	app := run(t, `import { computed, mount, signal, Text, View } from "nsgo";
let computedRuns = 0, eachRuns = 0;
const doubled = computed(() => { computedRuns++; return 42; });
const rows = signal([1, 2, 3]);
function App() {
	const unused = <Each of={rows()}>{(n) => { eachRuns++; return <Text>{n()}</Text>; }}</Each>;
	return <View><Text testID="counts">{() => computedRuns + " " + eachRuns}</Text></View>;
}
mount(App);`)
	if got := app.Find("id:counts").Text; got != "1 3" {
		t.Errorf("before any read: computed ran %q, want \"1 3\"", got)
	}
}
