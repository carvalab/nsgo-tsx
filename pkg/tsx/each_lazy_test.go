package tsx_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/nsgotest"
)

// eachInScrollSource is a 1,000-row <Each> of 30-point rows in a 300-point
// scroll view. Rows near the viewport are built at mount; the rest are
// placeholders core builds when culling asks for them.
const eachInScrollSource = `import { mount, Scroll, Text, View } from "nsgo";
const rows = Array.from({ length: 1000 }, (_, i) => i);
function App() {
	return <Scroll testID="scroll" style={{ height: 300 }}>
		<Each of={rows}>{(i) => <View testID={"row " + i()} style={{ height: 30, flexShrink: 0 }}>
			<Text>{"row " + i()}</Text>
		</View>}</Each>
	</Scroll>;
}
mount(App);`

// TestEachInScrollShowsARowBuiltLater checks a row left as a placeholder: it
// shows in order, with what it rendered, once scrolling brings it near.
func TestEachInScrollShowsARowBuiltLater(t *testing.T) {
	app := run(t, eachInScrollSource, nsgotest.Size(1280, 800))
	if len(app.QueryMounted("id:row 0")) != 1 {
		t.Fatal("row 0 in sight was not built")
	}
	app.Scroll("id:scroll", 30000)
	app.Settle()
	vs := app.QueryMounted("id:row 999")
	if len(vs) != 1 {
		t.Fatalf("row 999 has %d views, want 1", len(vs))
	}
	if got := vs[0].Children[0].Text; got != "row 999" {
		t.Errorf("row 999 shows %q, want \"row 999\"", got)
	}
}
