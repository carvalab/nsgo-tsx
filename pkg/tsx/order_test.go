package tsx_test

import (
	"strconv"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// checkRowsAboveTail checks that rows appear once each, in the given order
// top to bottom, and all above the node tail.
func checkRowsAboveTail(t *testing.T, app *nsgotest.App, prefix string, keys []int, tail string) {
	t.Helper()
	var prev core.Points
	for _, k := range keys {
		id := "r" + strconv.Itoa(k)
		if got := len(app.QueryMounted("id:" + id)); got != 1 {
			t.Fatalf("%s%s has %d nodes, want 1\n%s", prefix, id, got, app.Dump())
		}
		y := app.Find("id:" + id).Bounds().Origin.Y
		if y <= prev {
			t.Fatalf("row %s at y %v, not below %v\n%s", id, y, prev, app.Dump())
		}
		prev = y
	}
	if y := app.Find("id:" + tail).Bounds().Origin.Y; y <= prev {
		t.Fatalf("%s at y %v, not below the rows (%v)\n%s", tail, y, prev, app.Dump())
	}
}

// TestEachInIfKeepsTailSibling sorts an Each inside an If with a tail sibling
// and a static sibling before it, then toggles the If: the tail stays after
// the rows and the rows stay once each in order.
func TestEachInIfKeepsTailSibling(t *testing.T) {
	app := run(t, `import { mount, signal, Text, View } from "nsgo";
const rows = signal(Array.from({ length: 10 }, (_, i) => i));
const show = signal(true);
function App() {
	return <View style={{ width: 300, height: 600 }}>
		<Text testID="sort" onPress={() => rows.set(rows().slice().reverse())}>sort</Text>
		<Text testID="toggle" onPress={() => show.set(!show())}>toggle</Text>
		<If when={show()}>
			<Each of={rows()}>{(n) => <Text testID={"r" + n()}>{"row " + n()}</Text>}</Each>
		</If>
		<Text testID="tail">tail</Text>
	</View>;
}
mount(App);`, nsgotest.Size(1280, 800))
	checkRowsAboveTail(t, app, "", []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}, "tail")
	app.Press("id:sort")
	checkRowsAboveTail(t, app, "sorted: ", []int{9, 8, 7, 6, 5, 4, 3, 2, 1, 0}, "tail")
	app.Press("id:toggle")
	for _, k := range []int{0, 9} {
		if got := len(app.QueryMounted("id:r" + itoa(k))); got != 0 {
			t.Fatalf("hidden: row %d has %d nodes, want 0", k, got)
		}
	}
	if !app.Exists("id:tail") {
		t.Fatal("the tail went with the hidden Each")
	}
	app.Press("id:toggle")
	checkRowsAboveTail(t, app, "shown again: ", []int{9, 8, 7, 6, 5, 4, 3, 2, 1, 0}, "tail")
}

// TestEachInScrollWithTooltipRows sorts rows carrying a tooltip inside a
// Scroll with contentStyle: the rows stay once each in order.
func TestEachInScrollWithTooltipRows(t *testing.T) {
	app := run(t, `import { mount, signal, Scroll, Text, View } from "nsgo";
const rows = signal(Array.from({ length: 12 }, (_, i) => i));
function App() {
	return <Scroll testID="scroll" style={{ width: 300, height: 300 }} contentStyle={{ padding: 4 }}>
		<Text testID="sort" onPress={() => rows.set(rows().slice().reverse())}>sort</Text>
		<Each of={rows()}>{(n) => <View testID={"r" + n()} tooltip={<Text>{"tip " + n()}</Text>} style={{ height: 20 }}>
			<Text>{"row " + n()}</Text>
		</View>}</Each>
		<Text testID="tail">tail</Text>
	</Scroll>;
}
mount(App);`, nsgotest.Size(1280, 800))
	checkRowsAboveTail(t, app, "", []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}, "tail")
	app.Press("id:sort")
	checkRowsAboveTail(t, app, "sorted: ", []int{11, 10, 9, 8, 7, 6, 5, 4, 3, 2, 1, 0}, "tail")
}
