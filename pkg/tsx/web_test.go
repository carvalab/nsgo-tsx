package tsx

import (
	"testing"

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
