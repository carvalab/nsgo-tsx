package tsx_test

import (
	"fmt"
	"slices"
	"testing"
)

// TestEachReversesInOrder reverses an Each of an odd and an even count: on
// an even one, Solid's swap step inserts a middle row before itself, which
// must leave it in place.
func TestEachReversesInOrder(t *testing.T) {
	for _, n := range []int{9, 10} {
		app := run(t, fmt.Sprintf(`import { mount, signal, Text, View } from "nsgo";
const rows = signal(Array.from({ length: %d }, (_, i) => i));
function App() {
	return <View>
		<View testID="reverse" style={{ height: 40 }} onPress={() => rows.set(rows().slice().reverse())} />
		<Each of={rows()}>{(n) => <Text testID={"r" + n()}>{"row " + n()}</Text>}</Each>
	</View>;
}
mount(App);`, n))
		app.Press("id:reverse")
		for i := n - 1; i > 0; i-- {
			if a, b := app.Find(fmt.Sprintf("id:r%d", i)).Bounds(), app.Find(fmt.Sprintf("id:r%d", i-1)).Bounds(); a.Origin.Y >= b.Origin.Y {
				t.Errorf("%d rows reversed: row %d at y %v, not above row %d at y %v", n, i, a.Origin.Y, i-1, b.Origin.Y)
			}
		}
	}
}

// TestEachInArrayOfChildrenReorders keeps an <Each> among a sibling in one
// children array in order: its rows are read from the rows themselves, and a
// row that keeps its key keeps its state across the reorder.
func TestEachInArrayOfChildrenReorders(t *testing.T) {
	app := run(t, `import { mount, signal, Text, View } from "nsgo";
const rows = signal([{ id: 1 }, { id: 2 }, { id: 3 }]);
function App() {
	return <View>
		<View testID="reverse" style={{ height: 40 }} onPress={() => rows.set(rows().slice().reverse())} />
		<Text testID="head">head</Text>
		<Each of={rows()} key={(r) => r.id}>{(r) => <Text testID={"r" + r().id}>{"row " + r().id}</Text>}</Each>
	</View>;
}
mount(App);`)
	app.Press("id:reverse")
	if got := app.Texts(); !slices.Equal(got, []string{"head", "row 3", "row 2", "row 1"}) {
		t.Fatalf("texts %q after the reverse, want head then rows 3, 2, 1", got)
	}
	if a, b := app.Find("id:r3").Bounds(), app.Find("id:r1").Bounds(); a.Origin.Y >= b.Origin.Y {
		t.Errorf("row 3 at y %v is not above row 1 at y %v", a.Origin.Y, b.Origin.Y)
	}
}

// TestEachUpdatesAKeptRowsItemAndIndex keeps a row by its key when the item
// under it changes, and gives it its new index when rows before it leave.
func TestEachUpdatesAKeptRowsItemAndIndex(t *testing.T) {
	app := run(t, `import { mount, signal, Text, View } from "nsgo";
const rows = signal([{ key: "a", label: "one" }, { key: "b", label: "two" }, { key: "c", label: "three" }]);
function App() {
	return <View>
		<View testID="swap" style={{ height: 40 }} onPress={() => rows.set([
			{ key: "a", label: "uno" },
			{ key: "b", label: "two" },
			{ key: "c", label: "tres" },
		])} />
		<View testID="drop" style={{ height: 40 }} onPress={() => rows.set([
			{ key: "b", label: "two" },
			{ key: "c", label: "tres" },
		])} />
		<Each of={rows()} key={(r) => r.key}>{(r, i) => <Text testID={"row-" + r().key}>{r().label + "@" + i()}</Text>}</Each>
	</View>;
}
mount(App);`)
	if got := app.Texts(); !slices.Equal(got, []string{"one@0", "two@1", "three@2"}) {
		t.Fatalf("texts %q, want one@0 two@1 three@2", got)
	}
	app.Press("id:swap")
	if got := app.Texts(); !slices.Equal(got, []string{"uno@0", "two@1", "tres@2"}) {
		t.Fatalf("texts %q after the item swap, want uno@0 two@1 tres@2", got)
	}
	app.Press("id:drop")
	if got := app.Texts(); !slices.Equal(got, []string{"two@0", "tres@1"}) {
		t.Fatalf("texts %q after the drop, want two@0 tres@1", got)
	}
}

// TestResolveEachInAnIfWithTail shows an <Each> beside a sibling in an
// <If>'s children array: a list change and toggling the branch both keep the
// rows and the tail in order.
func TestResolveEachInAnIfWithTail(t *testing.T) {
	app := run(t, `import { mount, signal, Text, View } from "nsgo";
const c = signal(true);
const rows = signal([{ id: 1 }, { id: 2 }, { id: 3 }]);
function App() {
	return <View>
		<View testID="toggle" style={{ height: 20 }} onPress={() => c.update((v) => !v)} />
		<View testID="reverse" style={{ height: 20 }} onPress={() => rows.set(rows().slice().reverse())} />
		<If when={c()}>{[
			<Each of={rows()} key={(r) => r.id}>{(r) => <Text testID={"r" + r().id}>{"row " + r().id}</Text>}</Each>,
			<Text testID="tail">tail</Text>,
		]}</If>
	</View>;
}
mount(App);`)
	if got := app.Texts(); !slices.Equal(got, []string{"row 1", "row 2", "row 3", "tail"}) {
		t.Fatalf("texts %q, want rows 1..3 then tail", got)
	}
	app.Press("id:reverse")
	if got := app.Texts(); !slices.Equal(got, []string{"row 3", "row 2", "row 1", "tail"}) {
		t.Fatalf("texts %q after the reverse, want rows 3..1 then tail", got)
	}
	app.Press("id:toggle")
	if got := app.Texts(); len(got) != 0 {
		t.Fatalf("texts %q after hiding the branch, want none", got)
	}
	app.Press("id:toggle")
	if got := app.Texts(); !slices.Equal(got, []string{"row 3", "row 2", "row 1", "tail"}) {
		t.Fatalf("texts %q after showing the branch again, want rows 3..1 then tail", got)
	}
	app.Press("id:reverse")
	if got := app.Texts(); !slices.Equal(got, []string{"row 1", "row 2", "row 3", "tail"}) {
		t.Fatalf("texts %q after the second reverse, want rows 1..3 then tail", got)
	}
}

// TestReplaceChildrenKeepsAStaticSiblingAfter shows a dynamic <Each> whose
// static sibling follows it in one view: reordering rows leaves the sibling
// last.
func TestReplaceChildrenKeepsAStaticSiblingAfter(t *testing.T) {
	app := run(t, `import { mount, signal, Text, View } from "nsgo";
const rows = signal([{ id: 1 }, { id: 2 }]);
function App() {
	return <View>
		<View testID="reverse" style={{ height: 20 }} onPress={() => rows.set(rows().slice().reverse())} />
		<View testID="box">
			<Each of={rows()} key={(r) => r.id}>{(r) => <Text testID={"r" + r().id}>{"row " + r().id}</Text>}</Each>
			<Text testID="after">after</Text>
		</View>
	</View>;
}
mount(App);`)
	if got := app.Texts(); !slices.Equal(got, []string{"row 1", "row 2", "after"}) {
		t.Fatalf("texts %q, want rows 1, 2 then after", got)
	}
	app.Press("id:reverse")
	if got := app.Texts(); !slices.Equal(got, []string{"row 2", "row 1", "after"}) {
		t.Fatalf("texts %q after the reverse, want rows 2, 1 then after", got)
	}
	if a, b := app.Find("id:r1").Bounds(), app.Find("id:after").Bounds(); a.Origin.Y >= b.Origin.Y {
		t.Errorf("row 1 at y %v is not above the static sibling at y %v", a.Origin.Y, b.Origin.Y)
	}
}

// TestEachSortedInAScrollWithATooltip sorts an <Each> inside a view with a
// tooltip in a scroll view with a bar: the rows sort and the scroll view
// stays. Core's TestElementSetChildrenKeepsCoreChildren checks the bar and
// the tooltip content.
func TestEachSortedInAScrollWithATooltip(t *testing.T) {
	app := run(t, `import { mount, signal, Scroll, Text, View } from "nsgo";
const rows = signal([{ id: 1 }, { id: 2 }, { id: 3 }]);
function App() {
	return <View style={{ flex: 1 }}>
		<View testID="reverse" style={{ height: 20 }} onPress={() => rows.set(rows().slice().reverse())} />
		<Scroll testID="sc" scrollbar={{ mode: "always" }} style={{ height: 200 }}>
			<View tooltip={<Text>Tip</Text>} style={{ height: 180 }}>
				<Each of={rows()} key={(r) => r.id}>{(r) => <Text testID={"r" + r().id}>{"row " + r().id}</Text>}</Each>
			</View>
		</Scroll>
	</View>;
}
mount(App);`)
	if got := app.Texts(); !slices.Equal(got, []string{"row 1", "row 2", "row 3"}) {
		t.Fatalf("texts %q, want rows 1..3", got)
	}
	app.Press("id:reverse")
	if got := app.Texts(); !slices.Equal(got, []string{"row 3", "row 2", "row 1"}) {
		t.Fatalf("texts %q after the reverse, want rows 3..1", got)
	}
	if len(app.QueryMounted("id:sc")) != 1 {
		t.Error("the scroll view left the tree")
	}
}

// TestEachOfGoComponentRowsReorders gives every row a Go component (Button)
// and reorders the list: the rows mount with their parent set and show in
// the new order.
func TestEachOfGoComponentRowsReorders(t *testing.T) {
	app := run(t, `import { mount, signal, View } from "nsgo";
import { Button } from "nsgo/ui";
const rows = signal([{ id: 1 }, { id: 2 }, { id: 3 }]);
function App() {
	return <View>
		<View testID="reverse" style={{ height: 20 }} onPress={() => rows.set(rows().slice().reverse())} />
		<Each of={rows()} key={(r) => r.id}>{(r) => <Button text={"b" + r().id} accessibilityLabel={"b" + r().id} />}</Each>
	</View>;
}
mount(App);`)
	if got := app.Texts(); !slices.Equal(got, []string{"b1", "b2", "b3"}) {
		t.Fatalf("texts %q, want b1 b2 b3", got)
	}
	app.Press("id:reverse")
	if got := app.Texts(); !slices.Equal(got, []string{"b3", "b2", "b1"}) {
		t.Fatalf("texts %q after the reverse, want b3 b2 b1", got)
	}
}
