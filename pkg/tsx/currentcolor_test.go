package tsx_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
)

// TestCurrentColorStylesResolveToTheTextColor checks that currentColor and
// a color-mix() of it in a TSX style draw in the text color the view
// inherits.
func TestCurrentColorStylesResolveToTheTextColor(t *testing.T) {
	app := run(t, `import { mount, View, Text } from "nsgo";
mount(() => <View testID="outer" style={{ color: "#ff0000" }}>
	<View testID="inherits" style={{ backgroundColor: "currentColor", color: "currentColor" }}>
		<Text testID="t">hi</Text>
	</View>
	<View testID="mixed" style={{ color: "#ff0000", backgroundColor: "color-mix(in srgb, currentColor 50%, white)",
		borderWidth: 1, borderColor: "currentColor", boxShadow: "0 1px 2px currentColor" }} />
	<View testID="shadow" style={{ width: 10, height: 10, color: "#ff0000", shadowColor: "currentColor", shadowOpacity: 0.5,
		boxShadow: [{ y: 1, blur: 2, color: "currentColor" }, { y: 3 }] }} />
</View>);`)
	red := core.RGB(0xff0000)
	if v := app.Find("id:inherits"); v.Style.Background != red {
		t.Errorf("currentColor background is %#x, want %#x", v.Style.Background, red)
	}
	if got := app.Find("id:t").TextStyle.Color; got != red {
		t.Errorf("currentColor text is %#x, want %#x", got, red)
	}
	mixed, err := core.ParseColor("color-mix(in srgb, #ff0000 50%, white)")
	if err != nil {
		t.Fatal(err)
	}
	if v := app.Find("id:mixed"); v.Style.Background != mixed || v.Style.BorderColor != red {
		t.Errorf("mixed background is %#x, bordered %#x; want %#x and %#x", v.Style.Background, v.Style.BorderColor, mixed, red)
	}
	if v := app.Find("id:mixed"); v.Style.Effects == nil || len(v.Style.Effects.Shadows) != 1 || v.Style.Effects.Shadows[0].Color != red {
		t.Errorf("currentColor box shadow %+v", v.Style.Effects)
	}
	if got := app.Find("id:shadow").Style.ShadowColor; got != red.Faded(0.5) {
		t.Errorf("currentColor shadow is %#x, want %#x", got, red.Faded(0.5))
	}
	if fx := app.Find("id:shadow").Style.Effects; fx == nil || len(fx.Shadows) != 2 ||
		fx.Shadows[0].Color != red || fx.Shadows[1].Color != red {
		t.Errorf("currentColor shadow layers %+v", fx)
	}
}
