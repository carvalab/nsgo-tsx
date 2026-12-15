package tsx_test

import (
	"fmt"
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
