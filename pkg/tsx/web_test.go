package tsx

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo-tsx/internal/js"
)

// TestABlobURLReachesItsBytesAsAnImageSource is the app's path for <Image src={URL.createObjectURL(blob)}>: web.js makes
// the URL through this native, and hostprops reads the bytes of the URL from the runtime's own map.
func TestABlobURLReachesItsBytesAsAnImageSource(t *testing.T) {
	r := decoding()
	blobURL, ok := js.AssertFunction(r.webNatives().Get("blobURL"))
	if !ok {
		t.Fatal("web.js's natives have no blobURL")
	}
	v, err := blobURL(js.Undefined(), r.vm.ToValue(r.vm.NewArrayBuffer([]byte("png"))), r.vm.ToValue("image/png"))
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
}

// TestWebNativesNowKeepsSubMillisecondPrecision verifies that webNatives's now callback
// preserves r.millis's fractional milliseconds rather than truncating to an integer.
func TestWebNativesNowKeepsSubMillisecondPrecision(t *testing.T) {
	vm := js.New()
	t.Cleanup(vm.Close)
	origin := time.Unix(1000, 0)
	r := &runtime{vm: vm, origin: origin}
	want := r.millis(origin.Add(16_500 * time.Microsecond))
	nowFn, ok := js.AssertFunction(WebNatives(vm, func() float64 { return want }).Get("now"))
	if !ok {
		t.Fatal("WebNatives has no now")
	}
	v, err := nowFn(js.Undefined())
	if err != nil {
		t.Fatal(err)
	}
	if got := v.ToFloat(); got != want {
		t.Errorf("now() = %v, want %v", got, want)
	}
}
