package tsxtest

import (
	"math"
	"time"

	"github.com/nsgo-dev/nsgo-tsx/internal/js"
	"github.com/nsgo-dev/nsgo-tsx/pkg/tsx"
)

// installWeb defines the web APIs' globals in vm as an app's realm has them, without the app's network: a test
// file's realm has the same globals (URL, URLSearchParams, Intl among them).
func installWeb(vm *js.Runtime) error {
	origin := time.Now()
	return tsx.InstallWeb(vm, func() float64 {
		return math.Round(float64(time.Since(origin))/float64(time.Millisecond)*1024) / 1024
	})
}
