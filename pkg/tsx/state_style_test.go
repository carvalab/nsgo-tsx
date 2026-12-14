package tsx_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
)

// TestStateStylesStayWithTheirView checks that each view's hoverStyle and
// activeStyle are its own: each view sends its own state styles, and a
// change to one view's state style leaves the other's alone.
func TestStateStylesStayWithTheirView(t *testing.T) {
	app := run(t, `import { mount, signal, View } from "nsgo";
function App() {
	const hoverA = signal("#000011"), activeA = signal("#000021");
	const hoverB = signal("#000012"), activeB = signal("#000022");
	return <View>
		<View testID="a" style={{ width: 20, height: 20, backgroundColor: "#000001" }} onPress={() => {}}
			hoverStyle={{ backgroundColor: hoverA() }} activeStyle={{ backgroundColor: activeA() }} />
		<View testID="b" style={{ width: 20, height: 20, backgroundColor: "#000001" }} onPress={() => {}}
			hoverStyle={{ backgroundColor: hoverB() }} activeStyle={{ backgroundColor: activeB() }} />
		<View testID="change" style={{ width: 20, height: 20 }} onPress={() => hoverA.set("#000031")} />
	</View>;
}
mount(App);`)
	base := core.RGB(0x000001)
	bg := func(sel string) core.Color { return app.Find(sel).Style.Background }
	app.Hover("id:a")
	if got := bg("id:a"); got != core.RGB(0x000011) {
		t.Fatalf("hovered a is %#x, want its hoverStyle #000011", got)
	}
	if got := bg("id:b"); got != base {
		t.Fatalf("hovering a changed b to %#x, want #000001", got)
	}
	app.HoverOut()
	app.Hover("id:b")
	if got := bg("id:b"); got != core.RGB(0x000012) {
		t.Fatalf("hovered b is %#x, want its hoverStyle #000012", got)
	}
	if got := bg("id:a"); got != base {
		t.Fatalf("hovering b changed a to %#x, want #000001", got)
	}
	app.HoverOut()
	app.PressDown("id:a")
	if got := bg("id:a"); got != core.RGB(0x000021) {
		t.Fatalf("pressed a is %#x, want its activeStyle #000021", got)
	}
	if got := bg("id:b"); got != base {
		t.Fatalf("pressing a changed b to %#x, want #000001", got)
	}
	app.PressUp("id:a")
	app.Press("id:change")
	app.Hover("id:b")
	if got := bg("id:b"); got != core.RGB(0x000012) {
		t.Fatalf("after changing a, hovered b is %#x, want #000012", got)
	}
	app.Hover("id:a")
	if got := bg("id:a"); got != core.RGB(0x000031) {
		t.Fatalf("after changing its hoverStyle, hovered a is %#x, want #000031", got)
	}
	if got := bg("id:b"); got != base {
		t.Fatalf("changing a changed b to %#x, want #000001", got)
	}
}
