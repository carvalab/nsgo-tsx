// Package templatetest writes this module's templates as nsgo init -template github.com/nsgo-dev/nsgo-tsx#<name> does, and checks and tests the apps they make against this checkout.
package templatetest

import (
	"bytes"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"text/template"
)

// data is what nsgo init renders a template with: its initData.
var data = struct{ Name, ID, Module, Slug string }{"My App", "com.example.myapp", "example.com/myapp", "myapp"}

func TestTemplates(t *testing.T) {
	if testing.Short() {
		t.Skip("builds an app for each template")
	}
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "..", "..")
	for _, name := range []string{"tsx", "mixed"} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, filepath.Join(root, "template", name), dir)
			run := func(args ...string) {
				t.Helper()
				cmd := exec.Command("go", args...)
				cmd.Dir = dir
				// Out of this module and any workspace, and with the module proxy on, as an app nsgo init writes is.
				cmd.Env = append(os.Environ(), "GOFLAGS=-mod=mod", "GOWORK=off")
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("go %s: %v\n%s", strings.Join(args, " "), err, out)
				}
			}
			run("mod", "init", data.Module)
			run("mod", "edit", "-require=github.com/nsgo-dev/nsgo-tsx@v0.0.0", "-replace=github.com/nsgo-dev/nsgo-tsx="+root,
				"-tool=github.com/nsgo-dev/nsgo/cmd/nsgo", "-tool=github.com/nsgo-dev/nsgo-tsx/cmd/nsgo-tsx")
			// The app takes the NSGo this module pins, as go get of a release of this module gives it.
			run("get", "github.com/nsgo-dev/nsgo@"+nsgoVersion(t, root))
			run("mod", "tidy")
			run("tool", "nsgo", "check")
			run("tool", "nsgo", "test")
		})
	}
}

// write renders the template in src into dir as nsgo init does: main.go, nsgo.yaml and *.tmpl with data, *.tmpl losing the suffix, and the rest copied.
func write(t *testing.T, src, dir string) {
	t.Helper()
	err := filepath.WalkDir(src, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		target, marked := strings.CutSuffix(rel, ".tmpl")
		if marked || target == "main.go" || target == "nsgo.yaml" {
			tmpl, err := template.New(rel).Parse(string(content))
			if err != nil {
				return err
			}
			var b bytes.Buffer
			if err := tmpl.Execute(&b, data); err != nil {
				return err
			}
			content = b.Bytes()
		}
		out := filepath.Join(dir, target)
		if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
			return err
		}
		return os.WriteFile(out, content, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
}

// nsgoVersion is the version of NSGo this module's go.mod requires.
func nsgoVersion(t *testing.T, root string) string {
	t.Helper()
	cmd := exec.Command("go", "list", "-m", "-f", "{{.Version}}", "github.com/nsgo-dev/nsgo")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(out))
}
