package tsx

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/nsgo-dev/nsgo-tsx/internal/js"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
)

// nsgo/desktop's file dialogs and local paths (NSH's desktop_files.rs): FileDialog, openPath and revealPath, each on core's API of the same meaning.

// dialogOptions is what a FileDialog call's options say.
type dialogOptions struct {
	title, button, directory, fileName string
	filters                            []core.SaveFilter
}

// types are the filters' file types and names as the one group NSGo's open picker takes.
func (o dialogOptions) types() (types []string, name string) {
	var names []string
	for _, f := range o.filters {
		for _, t := range f.Types {
			if !slices.Contains(types, t) {
				types = append(types, t)
			}
		}
		if f.Name != "" {
			names = append(names, f.Name)
		}
	}
	return types, strings.Join(names, ", ")
}

// desktopFiles refuses what off macOS, Windows and Linux, a build that only imitates one of them included.
func (r *runtime) desktopFiles(what string) error {
	env := r.cx.Env()
	switch env.OS() {
	case core.OSMacOS, core.OSWindows, core.OSLinux:
		if !env.Simulated() {
			return nil
		}
	}
	return core.Unavailable(what + " is only available on macOS, Windows and Linux")
}

// dialogOptions reads the options of a dialog, with its filters where it takes them.
func (r *runtime) dialogOptions(v js.Value, filters bool) (dialogOptions, error) {
	p := r.options(v)
	o := dialogOptions{title: p.str("title", ""), button: p.str("buttonLabel", ""),
		directory: p.str("directory", ""), fileName: p.str("fileName", "")}
	if defined(p.get("directory")) && !filepath.IsAbs(o.directory) {
		return o, &JSError{Name: "TypeError", Message: fmt.Sprintf("`directory` %q is not an absolute path", o.directory)}
	}
	if !filters {
		return o, nil
	}
	list := p.get("filters")
	if defined(list) && !r.isArray(list) {
		return o, &JSError{Name: "TypeError", Message: "`filters` must be an array"}
	}
	for _, item := range r.arrayItems(list) {
		f := r.options(item)
		filter := core.SaveFilter{Name: f.str("name", "")}
		for _, v := range r.arrayItems(f.get("extensions")) {
			// "md", ".md" and "*.md" name the same files, as on NSH.
			ext := strings.ToLower(strings.TrimLeft(strings.TrimLeft(strings.TrimSpace(v.String()), "*"), "."))
			if ext != "" && !slices.Contains(filter.Types, "."+ext) {
				filter.Types = append(filter.Types, "."+ext)
			}
		}
		if len(filter.Types) == 0 {
			return o, &JSError{Name: "RangeError", Message: "a filter's `extensions` must name at least one extension"}
		}
		o.filters = append(o.filters, filter)
	}
	return o, nil
}

// fileDialog is FileDialog, an object of its functions.
func (r *runtime) fileDialog() js.Value {
	o := r.vm.NewObject()
	// set adds the method name: a promise that show settles through done.
	set := func(name string, filters bool, show func(o dialogOptions, done func(value func() js.Value, err error))) {
		_ = o.Set(name, r.function(func(call js.FunctionCall) js.Value {
			p, resolve, reject := r.newPromise()
			err := r.desktopFiles("FileDialog." + name)
			if err == nil {
				// core leaves the picker's permission to the runtime, the host's own Access included.
				err = r.cx.CheckAccess(core.AccessRequest{Permission: core.AccessPicker})
			}
			var options dialogOptions
			if err == nil {
				options, err = r.dialogOptions(arg(call, 0), filters)
			}
			if err != nil {
				_ = reject(r.goError(err))
				return r.vm.ToValue(p)
			}
			show(options, func(value func() js.Value, err error) {
				r.inJS(func() {
					if err != nil {
						_ = reject(r.goError(err))
						return
					}
					_ = resolve(value())
				})
			})
			return r.vm.ToValue(p)
		}))
	}
	openFiles := func(name string, multiple bool) {
		set(name, true, func(o dialogOptions, done func(func() js.Value, error)) {
			types, typesName := o.types()
			r.cx.PickFiles(core.PickFilesOptions{Multiple: multiple, Types: types, TypesName: typesName,
				Title: o.title, Button: o.button, Start: o.directory}, func(files []core.File, err error) {
				paths := make([]string, len(files))
				for i, f := range files {
					paths[i] = f.Path
				}
				done(func() js.Value { return r.pickedPaths(paths, multiple) }, err)
			})
		})
	}
	openFolders := func(name string, multiple bool) {
		set(name, false, func(o dialogOptions, done func(func() js.Value, error)) {
			r.cx.PickDirectories(core.PickDirectoriesOptions{Multiple: multiple,
				Title: o.title, Button: o.button, Start: o.directory}, func(dirs []core.Directory, err error) {
				paths := make([]string, len(dirs))
				for i, d := range dirs {
					paths[i] = d.Path
				}
				done(func() js.Value { return r.pickedPaths(paths, multiple) }, err)
			})
		})
	}
	openFiles("openFile", false)
	openFiles("openFiles", true)
	openFolders("openFolder", false)
	openFolders("openFolders", true)
	set("saveFile", true, func(o dialogOptions, done func(func() js.Value, error)) {
		r.cx.ChooseSaveDestination(core.SaveOptions{Name: o.fileName, Filters: o.filters,
			Title: o.title, Button: o.button, Start: o.directory}, func(path string, err error) {
			var paths []string
			if path != "" {
				paths = []string{path}
			}
			done(func() js.Value { return r.pickedPaths(paths, false) }, err)
		})
	})
	return o
}

// pickedPaths is what a dialog resolves with: every path when it picks several, else the one or null when cancelled.
func (r *runtime) pickedPaths(paths []string, multiple bool) js.Value {
	if multiple {
		out := make([]any, len(paths))
		for i, p := range paths {
			out[i] = p
		}
		return r.vm.NewArray(out...)
	}
	if len(paths) == 0 {
		return js.Null()
	}
	return r.vm.ToValue(paths[0])
}

// localPath is openPath or revealPath: a promise settled by what open answers for the absolute path, its rejection naming it. core refuses code held to an Access that grants no "open".
func localPath(name string, open func(r *runtime, path string, done func(error))) export {
	return fn(name, func(r *runtime, call js.FunctionCall) js.Value {
		p, resolve, reject := r.newPromise()
		path := arg(call, 0).String()
		settle := func(err error) {
			if err == nil {
				_ = resolve(js.Undefined())
				return
			}
			o := r.goError(err)
			_ = o.Set("path", path)
			_ = reject(o)
		}
		err := r.desktopFiles(name)
		if err == nil && !filepath.IsAbs(path) {
			err = &JSError{Name: "TypeError", Message: fmt.Sprintf("%q is not an absolute path", path)}
		}
		if err != nil {
			settle(err)
		} else {
			open(r, path, func(err error) { r.inJS(func() { settle(err) }) })
		}
		return r.vm.ToValue(p)
	})
}

func openPath(r *runtime, path string, done func(error)) {
	r.cx.OpenFile(core.SharedFile{Path: path}, func(opened bool, err error) {
		if err == nil && !opened {
			err = fmt.Errorf("openPath: no app opens %s", path)
		}
		done(err)
	})
}

func revealPath(r *runtime, path string, done func(error)) { desktop.RevealFile(r.cx, path, done) }
