package tsxtest

import (
	"math"
	"time"

	"github.com/nsgo-dev/nsgo-tsx/internal/js"
	"github.com/nsgo-dev/nsgo-tsx/pkg/tsx"
	"github.com/nsgo-dev/nsgo-tsx/pkg/websrc"
)

// webProgram is the web APIs, as the app's realm defines them: a test file's realm has the same globals (URL and
// URLSearchParams among them) without the app's network.
var webProgram = js.MustCompile(websrc.Web.Name, websrc.Web.Source, true)

// installWeb defines the web APIs' globals in vm, as an app's realm has them.
func installWeb(vm *js.Runtime) error {
	v, err := vm.RunProgram(webProgram)
	if err != nil {
		return err
	}
	install, _ := js.AssertFunction(v)
	origin := time.Now()
	natives := tsx.WebNatives(vm, func() float64 {
		return math.Round(float64(time.Since(origin))/float64(time.Millisecond)*1024) / 1024
	})
	_, err = install(js.Undefined(), vm.GlobalObject(), natives)
	return err
}
