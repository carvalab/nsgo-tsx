package tsx

import (
	"math"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo-tsx/internal/js"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// appRealm runs body with a runtime of an app's realm, web APIs installed as the app has them, inside an app.
func appRealm(t *testing.T, body func(r *runtime)) {
	t.Helper()
	nsgotest.Start(t, func(cx *core.Scope) core.Node {
		r := &runtime{vm: js.New(), cx: cx, warned: map[string]bool{}}
		t.Cleanup(r.vm.Close)
		r.base = "asset:/"
		r.installWeb()
		body(r)
		return core.Text{Content: "ok"}
	})
}

// TestABlobURLReachesItsBytesAsAnImageSource is the app's path for <Image src={URL.createObjectURL(blob)}>: web.js
// makes the URL, and hostprops reads the bytes of the URL from the runtime's own map.
func TestABlobURLReachesItsBytesAsAnImageSource(t *testing.T) {
	appRealm(t, func(r *runtime) {
		v, err := r.vm.RunString(`URL.createObjectURL(new Blob(["png"], { type: "image/png" }))`)
		if err != nil {
			t.Fatal(err)
		}
		url := v.String()
		if b, ok := r.blobs[url]; !ok || string(b.bytes) != "png" || b.typ != "image/png" {
			t.Fatalf("runtime holds %q as %+v, want the blob's bytes and type", url, b)
		}
		src := r.imageSource(r.vm.ToValue(url))
		if src.URI != url || string(src.Data) != "png" {
			t.Errorf("image source %q with %q bytes, want the blob's", src.URI, src.Data)
		}
	})
}

// TestPerformanceNowKeepsItsSubMillisecondFraction reads the clock web.js gets with the app's own natives: it is the
// runtime's millis, its fraction kept.
func TestPerformanceNowKeepsItsSubMillisecondFraction(t *testing.T) {
	appRealm(t, func(r *runtime) {
		want := r.millis(r.cx.Now())
		v, err := r.vm.RunString("performance.now()")
		if err != nil {
			t.Fatal(err)
		}
		if got := v.ToFloat(); math.Abs(got-want) > float64(time.Millisecond)/1024 {
			t.Errorf("performance.now() = %v, want %v", got, want)
		}
	})
}
