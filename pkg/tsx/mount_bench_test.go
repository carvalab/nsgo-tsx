package tsx_test

import (
	"testing"
	"testing/fstest"

	"github.com/nsgo-dev/nsgo-tsx/pkg/bundler"
	"github.com/nsgo-dev/nsgo-tsx/pkg/tsx"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// mountRowsSource is 1,000 rows shaped like the gui-bench orders: a row view
// with a hover style, nested views and texts.
const mountRowsSource = `import { mount, Text, View } from "nsgo";
const rows = Array.from({ length: 1000 }, (_, i) => ({ id: i, name: "Customer " + i, amount: "$" + i }));
function Row(props: { row: { id: number; name: string; amount: string } }) {
	return <View style={{ height: 52, flexDirection: "row", paddingHorizontal: 24, backgroundColor: "#ffffff" }} hoverStyle={{ backgroundColor: "#f3f4f6" }}>
		<Text style={{ width: 116, fontSize: 14, color: "#6b7280" }}>{props.row.name}</Text>
		<View style={{ width: 300, flexDirection: "row", alignItems: "center", gap: 12 }}>
			<View style={{ width: 28, height: 28, borderRadius: 14, backgroundColor: "#4f46e5" }} />
			<Text style={{ fontSize: 14, color: "#111827" }}>{props.row.name}</Text>
		</View>
		<View style={{ width: 160, flexDirection: "row" }}>
			<View style={{ height: 22, borderRadius: 11, paddingHorizontal: 10, justifyContent: "center", backgroundColor: "#dcfce7" }}>
				<Text style={{ fontSize: 12, fontWeight: "600", color: "#166534" }}>Paid</Text>
			</View>
		</View>
		<Text style={{ width: 120, textAlign: "right", fontSize: 14, fontWeight: "600", color: "#111827" }}>{props.row.amount}</Text>
	</View>;
}
function App() {
	return <View style={{ flex: 1 }}>
		<Each of={rows} key={(r) => r.id}>{(r) => <Row row={r()} />}</Each>
	</View>;
}
mount(App);`

// BenchmarkMountRows reports the bytes and allocations to mount 1,000 rows.
func BenchmarkMountRows(b *testing.B) {
	code, err := bundler.Compile(fstest.MapFS{"App.tsx": {Data: []byte(mountRowsSource)}}, "App.tsx")
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		nsgotest.Start(b, tsx.App("App.js", string(code)))
	}
}
