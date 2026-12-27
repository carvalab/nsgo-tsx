package tsx_test

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/nsgo-dev/nsgo-tsx/pkg/compiler"
	"github.com/nsgo-dev/nsgo-tsx/pkg/nsgopkg"
	"github.com/nsgo-dev/nsgo-tsx/pkg/tsx"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// dialogApp shows what each named attempt gave after a press of "go", a line each.
func dialogApp(attempts string) string {
	return `import { mount, signal, Text, View } from "nsgo";
import { FileDialog, openPath, revealPath } from "nsgo/desktop";
const log = signal([]);
const how = (e) => e.code ? e.code + " " + (e.permission ?? "") : e.name + " " + e.message;
const attempts = {` + attempts + `};
async function run() {
	for (const [name, fn] of Object.entries(attempts)) {
		let v;
		try { v = JSON.stringify(await fn()) ?? "ok"; } catch (e) { v = how(e); }
		log.set([...log(), name + ": " + v]);
	}
	log.set([...log(), "done: 1"]);
}
mount(() => <View testID="go" style={{ flex: 1 }} onPress={run}><Text testID="log">{() => log().join("\n")}</Text></View>);
`
}

// pressed runs app's attempts and returns what each gave.
func pressed(app *nsgotest.App) map[string]string {
	app.Press("id:go")
	app.WaitUntil(10*time.Second, func() bool { return strings.Contains(app.Find("id:log").Text, "done: 1") })
	out := map[string]string{}
	for line := range strings.SplitSeq(app.Find("id:log").Text, "\n") {
		k, v, _ := strings.Cut(line, ": ")
		out[k] = v
	}
	return out
}

func jsonPaths(paths ...string) string {
	quoted := make([]string, len(paths))
	for i, p := range paths {
		quoted[i] = strconv.Quote(p)
	}
	return "[" + strings.Join(quoted, ",") + "]"
}

// hasDesktopFiles skips a test which needs the desktop's dialogs where a target runs it on another system.
func hasDesktopFiles(t *testing.T) {
	t.Helper()
	switch nsgotest.Target() {
	case "", "macos", "windows", "linux":
	default:
		t.Skip("file dialogs and local paths are desktop only")
	}
}

// dialogDir is an absolute directory: a fresh one, or on the web, which has no files, a path only the fake dialogs see.
func dialogDir(t *testing.T) string {
	if runtime.GOOS == "js" {
		return "/tmp/dialogs"
	}
	return t.TempDir()
}

// Each FileDialog method asks NSGo's picker for what its options say and resolves with the paths picked.
func TestFileDialogResolvesWithThePickedPaths(t *testing.T) {
	hasDesktopFiles(t)
	dir := dialogDir(t)
	one, two := filepath.Join(dir, "a.md"), filepath.Join(dir, "b.png")
	saved := filepath.Join(dir, "Report.md")
	q := strconv.Quote
	app := run(t, dialogApp(`
	file: () => FileDialog.openFile({ title: "Open", buttonLabel: "Use", directory: `+q(dir)+`,
		filters: [{ name: "Markdown", extensions: ["MD", "*.markdown", ".md"] }] }),
	files: () => FileDialog.openFiles({ filters: [{ name: "Markdown", extensions: ["md"] }, { name: "Images", extensions: ["png", "tar.gz"] }] }),
	folder: () => FileDialog.openFolder({ title: "Workspace", buttonLabel: "Open", directory: `+q(dir)+` }),
	folders: () => FileDialog.openFolders(),
	save: () => FileDialog.saveFile({ title: "Export", buttonLabel: "Save", directory: `+q(dir)+`, fileName: "Report.md",
		filters: [{ name: "Markdown", extensions: ["md"] }, { name: "Text", extensions: ["txt"] }] }),
	`), desktopLinux)
	app.PickFiles = func(r nsgotest.FilePick) []core.File {
		if r.Limit > 1 {
			return []core.File{{Path: one}, {Path: two}}
		}
		return []core.File{{Path: one}}
	}
	app.PickDirectories = func(r nsgotest.DirectoryPick) []core.Directory {
		if r.Limit > 1 {
			return []core.Directory{{Path: dir}, {Path: one}}
		}
		return []core.Directory{{Path: dir}}
	}
	app.SaveFile = func(nsgotest.FileSave) string { return saved }

	got := pressed(app)
	for name, want := range map[string]string{
		"file": q(one), "files": jsonPaths(one, two), "folder": q(dir), "folders": jsonPaths(dir, one), "save": q(saved),
	} {
		if got[name] != want {
			t.Errorf("%s = %s, want %s", name, got[name], want)
		}
	}

	if len(app.FilePicks) != 2 || len(app.DirectoryPicks) != 2 || len(app.Saves) != 1 {
		t.Fatalf("%d file picks, %d folder picks, %d saves, want 2, 2, 1", len(app.FilePicks), len(app.DirectoryPicks), len(app.Saves))
	}
	if p := app.FilePicks[0]; p.Limit != 1 || p.Title != "Open" || p.Button != "Use" || p.Start != dir || p.TypesName != "Markdown" ||
		!slices.Equal(p.Types, []string{".md", ".markdown"}) {
		t.Errorf("openFile asked for %+v", p)
	}
	// NSGo's open picker has one group of types: the filters' extensions merge into it.
	if p := app.FilePicks[1]; p.Limit != core.MaxPicked || p.TypesName != "Markdown, Images" || !slices.Equal(p.Types, []string{".md", ".png", ".tar.gz"}) {
		t.Errorf("openFiles asked for %+v", p)
	}
	if p := app.DirectoryPicks[0]; p.Limit != 1 || p.Title != "Workspace" || p.Button != "Open" || p.Start != dir || p.Write {
		t.Errorf("openFolder asked for %+v", p)
	}
	if p := app.DirectoryPicks[1]; p.Limit != core.MaxPicked {
		t.Errorf("openFolders asked for %+v", p)
	}
	s := app.Saves[0]
	if s.Name != "Report.md" || s.Title != "Export" || s.Button != "Save" || s.Start != dir || s.Path != "" || len(s.Data) != 0 {
		t.Errorf("saveFile asked for %+v", s)
	}
	if len(s.Filters) != 2 || s.Filters[0].Name != "Markdown" || !slices.Equal(s.Filters[0].Types, []string{".md"}) ||
		s.Filters[1].Name != "Text" || !slices.Equal(s.Filters[1].Types, []string{".txt"}) {
		t.Errorf("saveFile's filters are %+v", s.Filters)
	}
	if _, err := os.Stat(saved); err == nil {
		t.Error("saveFile wrote the file, want the path only")
	}
}

// A cancelled dialog resolves with null, or [] for the multi-selection ones.
func TestFileDialogCancelled(t *testing.T) {
	hasDesktopFiles(t)
	app := run(t, dialogApp(`
	file: () => FileDialog.openFile(),
	files: () => FileDialog.openFiles(),
	folder: () => FileDialog.openFolder(),
	folders: () => FileDialog.openFolders(),
	save: () => FileDialog.saveFile(),
	`), desktopLinux)
	got := pressed(app)
	for name, want := range map[string]string{"file": "null", "files": "[]", "folder": "null", "folders": "[]", "save": "null"} {
		if got[name] != want {
			t.Errorf("%s = %s, want %s", name, got[name], want)
		}
	}
}

// Options the dialogs do not take reject before any dialog shows.
func TestFileDialogRejectsBadOptions(t *testing.T) {
	hasDesktopFiles(t)
	app := run(t, dialogApp(`
	relative: () => FileDialog.openFile({ directory: "docs" }),
	empty: () => FileDialog.saveFile({ directory: "" }),
	folder: () => FileDialog.openFolders({ directory: "./docs" }),
	noExtensions: () => FileDialog.openFiles({ filters: [{ name: "All", extensions: ["*"] }] }),
	noList: () => FileDialog.saveFile({ filters: [{ name: "All" }] }),
	notList: () => FileDialog.openFile({ filters: { name: "Markdown", extensions: ["md"] } }),
	saveNotList: () => FileDialog.saveFile({ filters: "md" }),
	open: () => openPath("notes.txt"),
	reveal: () => revealPath(),
	`), desktopLinux)
	got := pressed(app)
	for name, want := range map[string]string{
		"relative": "TypeError", "empty": "TypeError", "folder": "TypeError", "noExtensions": "RangeError",
		"noList": "RangeError", "notList": "TypeError", "saveNotList": "TypeError", "open": "TypeError", "reveal": "TypeError",
	} {
		if !strings.HasPrefix(got[name], want+" ") {
			t.Errorf("%s = %s, want a %s", name, got[name], want)
		}
	}
	if n := len(app.FilePicks) + len(app.DirectoryPicks) + len(app.Saves) + len(app.OpenedFiles) + len(app.RevealedFiles); n != 0 {
		t.Errorf("%d requests reached the platform, want none", n)
	}
}

// openPath and revealPath settle with what the system answers.
func TestOpenAndRevealPath(t *testing.T) {
	hasDesktopFiles(t)
	if runtime.GOOS == "js" {
		t.Skip("the web has no files to open")
	}
	dir := t.TempDir()
	file, odd := filepath.Join(dir, "a.txt"), filepath.Join(dir, "a.nothing")
	for _, f := range []string{file, odd} {
		if err := os.WriteFile(f, []byte("a"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	missing := filepath.Join(dir, "missing")
	q := strconv.Quote
	app := run(t, dialogApp(`
	file: () => openPath(`+q(file)+`),
	folder: () => openPath(`+q(dir)+`),
	reveal: () => revealPath(`+q(file)+`),
	noApp: () => openPath(`+q(odd)+`).catch((e) => { throw new Error(e.path) }),
	missing: () => openPath(`+q(missing)+`),
	missingReveal: () => revealPath(`+q(missing)+`).catch((e) => { throw new Error(e.path) }),
	`), desktopLinux)
	var opened []string
	app.OpenFile = func(f core.SharedFile) bool { opened = append(opened, f.Path); return f.Path != odd }
	got := pressed(app)
	for _, name := range []string{"file", "folder", "reveal"} {
		if got[name] != "ok" {
			t.Errorf("%s = %s, want ok", name, got[name])
		}
	}
	if got["noApp"] != "Error "+odd || got["missingReveal"] != "Error "+missing || got["missing"] != "ENOENT " {
		t.Errorf("noApp = %s, missing = %s, missingReveal = %s, want ENOENT and the paths", got["noApp"], got["missing"], got["missingReveal"])
	}
	if !slices.Equal(opened, []string{file, dir, odd}) || !slices.Equal(app.RevealedFiles, []string{file}) {
		t.Errorf("opened %q and revealed %q", opened, app.RevealedFiles)
	}
}

// As on NSH, phones and the web have no file dialogs and no local paths, nor does a build that only imitates a desktop.
func TestFileDialogIsDesktopOnly(t *testing.T) {
	dir := strconv.Quote(dialogDir(t))
	attempts := dialogApp(`
	file: () => FileDialog.openFile(),
	files: () => FileDialog.openFiles(),
	folder: () => FileDialog.openFolder(),
	folders: () => FileDialog.openFolders(),
	save: () => FileDialog.saveFile(),
	open: () => openPath(` + dir + `),
	reveal: () => revealPath(` + dir + `),
	`)
	for name, env := range map[string]core.Environment{
		"ios":       {OS: core.OSIOS, Idiom: core.IdiomPhone},
		"android":   {OS: core.OSAndroid, Idiom: core.IdiomPhone},
		"web":       {OS: core.OSWeb, Idiom: core.IdiomDesktop},
		"simulated": {OS: core.OSMacOS, Idiom: core.IdiomDesktop, Simulated: true},
	} {
		t.Run(name, func(t *testing.T) {
			if nsgotest.Target() != "" {
				t.Skip("a target has its own system, which no environment changes")
			}
			app := run(t, attempts, nsgotest.Environment(env))
			got := pressed(app)
			for _, call := range []string{"file", "files", "folder", "folders", "save", "open", "reveal"} {
				if got[call] != core.CodeUnavailable+" " {
					t.Errorf("%s = %s, want %s", call, got[call], core.CodeUnavailable)
				}
			}
			if n := len(app.FilePicks) + len(app.DirectoryPicks) + len(app.Saves) + len(app.OpenedFiles) + len(app.RevealedFiles); n != 0 {
				t.Errorf("%d requests reached the platform, want none", n)
			}
		})
	}
}

type noAccess struct{}

func (noAccess) Allows(core.AccessRequest) bool { return false }
func (noAccess) WebHosts() []string             { return nil }

// An Access the host's own Go code provides refuses too, outside any sandbox.
func TestFileDialogRejectsUnderTheHostsAccess(t *testing.T) {
	hasDesktopFiles(t)
	dir := dialogDir(t)
	root := compiler.App(fstest.MapFS{"App.tsx": {Data: []byte(dialogApp(`
	file: () => FileDialog.openFile(),
	folder: () => FileDialog.openFolder(),
	save: () => FileDialog.saveFile(),
	open: () => openPath(` + strconv.Quote(dir) + `),
	`))}}, "App.tsx")
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		inner := cx.Child()
		inner.ProvideAccess(noAccess{})
		var node core.Node
		inner.Run(func() { node = root(inner) })
		return node
	}, desktopLinux)
	got := pressed(app)
	for name, want := range map[string]string{"file": "picker", "folder": "picker", "save": "picker", "open": "fs"} {
		if got[name] != core.CodeAccessDenied+" "+want {
			t.Errorf("%s = %s, want %s %s", name, got[name], core.CodeAccessDenied, want)
		}
	}
}

// A sandbox reaches the dialogs only when Sandbox.Modules gives it nsgo/desktop, needs "picker" for them under capabilities, and no capability lets it open or reveal a path.
func TestSandboxFileDialog(t *testing.T) {
	hasDesktopFiles(t)
	dir := dialogDir(t)
	q := strconv.Quote(dir)
	source := `import { mount, signal, Text, View } from "nsgo";
const log = signal([]);
const how = (e) => e.code ? e.code + " " + (e.permission ?? "") : e.name + " " + e.message;
async function run() {
	const calls = {
		file: (d) => d.FileDialog.openFile(),
		open: (d) => d.openPath(` + q + `),
		reveal: (d) => d.revealPath(` + q + `),
	};
	for (const [name, fn] of Object.entries(calls)) {
		let v;
		try { v = JSON.stringify(await fn(await import("nsgo/desktop"))) ?? "ok"; } catch (e) { v = how(e); }
		log.set([...log(), name + ": " + v]);
	}
	log.set([...log(), "done: 1"]);
}
mount(() => <View testID="go" style={{ flex: 1 }} onPress={run}><Text testID="log">{() => log().join("\n")}</Text></View>);
`
	given := tsx.Sandbox{Modules: []string{"nsgo/desktop"}}
	denied := core.CodeAccessDenied + " "
	granted := nsgopkg.Capabilities{Picker: true, FS: &nsgopkg.FS{Read: []string{dir}}}
	for _, c := range []struct {
		name    string
		caps    nsgopkg.Capabilities
		sandbox tsx.Sandbox
		want    map[string]string
	}{
		{"no picker", nsgopkg.Capabilities{}, given, map[string]string{"file": denied + "picker", "open": denied + "fs", "reveal": denied + "fs"}},
		{"picker and fs.read", granted, given, map[string]string{"file": "null", "open": denied + "fs", "reveal": denied + "fs"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := verified(t, source, c.caps)
			app := nsgotest.Start(t, func(*core.Scope) core.Node { return tsx.View{Package: p, Sandbox: c.sandbox} }, desktopLinux)
			got := pressed(app)
			for name, want := range c.want {
				if got[name] != want {
					t.Errorf("%s = %s, want %s", name, got[name], want)
				}
			}
			if len(app.OpenedFiles)+len(app.RevealedFiles) != 0 {
				t.Errorf("opened %v and revealed %v, want nothing", app.OpenedFiles, app.RevealedFiles)
			}
		})
	}
	t.Run("not given", func(t *testing.T) {
		p := verified(t, source, granted)
		app := nsgotest.Start(t, func(*core.Scope) core.Node { return tsx.View{Package: p} }, desktopLinux)
		if got := pressed(app); !strings.Contains(got["file"], "not given to this sandbox") {
			t.Errorf("file = %s, want nsgo/desktop withheld", got["file"])
		}
	})
}

// keptByHost is the function a bundle gave the host through host/keep.
var keptByHost func()

func init() {
	tsx.RegisterFunctions("host/keep", map[string]any{"keep": func(f func()) { keptByHost = f }})
}

// A function the bundle gave the host stays held to the bundle's capabilities when the host runs it under an owner of its own.
func TestSandboxHoldsFunctionsTheHostRuns(t *testing.T) {
	hasDesktopFiles(t)
	if runtime.GOOS == "js" {
		t.Skip("the web runs a bundle with capabilities in a frame of its own")
	}
	q := strconv.Quote(t.TempDir())
	source := `import { Clipboard, mount, signal, Text, View } from "nsgo";
import { FileDialog, openPath, revealPath } from "nsgo/desktop";
import { keep } from "host/keep";
const log = signal([]);
const calls = {
	file: () => FileDialog.openFile(),
	folder: () => FileDialog.openFolder(),
	save: () => FileDialog.saveFile(),
	open: () => openPath(` + q + `),
	reveal: () => revealPath(` + q + `),
	clipboard: () => Clipboard.readText(),
};
keep(() => {
	for (const [name, fn] of Object.entries(calls)) {
		fn().then((v) => log.set([...log(), name + ": " + JSON.stringify(v)]), (e) => log.set([...log(), name + ": " + e.code]));
	}
});
mount(() => <View><Text testID="log">{() => log().join("\n")}</Text></View>);
`
	p := verified(t, source, nsgopkg.Capabilities{})
	var host *core.Scope
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		host = cx
		return tsx.View{Package: p, Sandbox: tsx.Sandbox{Modules: []string{"nsgo/desktop", "host/keep"}}}
	}, desktopLinux)
	host.Run(keptByHost)
	app.Settle()
	got := app.Find("id:log").Text
	for _, name := range []string{"file", "folder", "save", "open", "reveal", "clipboard"} {
		if !strings.Contains(got, name+": "+core.CodeAccessDenied) {
			t.Errorf("%s was not refused: %s", name, got)
		}
	}
	if n := len(app.FilePicks) + len(app.DirectoryPicks) + len(app.Saves) + len(app.OpenedFiles) + len(app.RevealedFiles); n != 0 {
		t.Errorf("%d requests reached the platform, want none", n)
	}
}
