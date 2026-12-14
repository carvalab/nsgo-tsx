package tsx

import (
	"github.com/nsgo-dev/nsgo-tsx/internal/js"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
)

// nsgo/desktop's parts that need more than a mapping (NSH's desktop.rs and
// nsh-base's title_bar.rs): the tray icon, the application's events, the
// displays and TitleBar.

func init() {
	moduleTable["nsgo/base"] = append(moduleTable["nsgo/base"], faceExport("TitleBar", titleBarFace))
}

// tray is Tray: the icon it added, and the options it last heard, which the
// icon's drawing, its menu and its click read.
type tray struct {
	icon     *core.Tray
	opts     *core.Signal[js.Value]
	hasIcon  bool
	hasClick bool
	hasMenu  bool
}

// trayModule is Tray, an object of its functions.
func (r *runtime) trayModule() js.Value {
	o := r.vm.NewObject()
	t := &tray{opts: core.NewSignalFunc[js.Value](r.cx, js.Undefined(), nil)}
	_ = o.Set("set", r.function(func(call js.FunctionCall) js.Value {
		t.set(r, arg(call, 0))
		return js.Undefined()
	}))
	return o
}

// set shows the app's tray icon as options say, follows them when it shows
// already, and takes it away when they are null.
func (t *tray) set(r *runtime, options js.Value) {
	if !defined(options) {
		t.icon.Remove()
		t.icon = nil
		t.hasIcon, t.hasClick, t.hasMenu = false, false, false
		t.opts.Set(js.Undefined())
		return
	}
	p := r.options(options)
	hasIcon := defined(p.get("icon"))
	hasClick := isFunction(p.get("onClick"))
	hasMenu := defined(p.get("menu"))
	t.opts.Set(options)
	if t.icon != nil && t.hasIcon == hasIcon && t.hasClick == hasClick && t.hasMenu == hasMenu {
		t.icon.SetTitle(p.str("title", ""))
		t.icon.SetTooltip(p.str("tooltip", ""))
		return
	}
	if t.icon != nil {
		t.icon.Remove()
		t.icon = nil
	}
	trayOpts := desktop.TrayOptions{
		Title:   p.str("title", ""),
		Tooltip: p.str("tooltip", ""),
	}
	if hasIcon {
		trayOpts.View = func(*core.Scope) core.Node {
			return core.Dynamic(func(*core.Scope) core.Node {
				return r.trayIcon(r.options(t.opts.Get()))
			})
		}
	}
	if hasClick {
		trayOpts.OnClick = func() {
			if h := r.options(t.opts.GetUntracked()).get("onClick"); isFunction(h) {
				r.call(h)
			}
		}
	}
	if hasMenu {
		trayOpts.Menu = func() []core.MenuItem {
			return r.menuItems(r.options(t.opts.GetUntracked()).get("menu"))
		}
	}
	t.icon = desktop.NewTray(r.cx, trayOpts)
	if t.icon == nil {
		t.hasIcon, t.hasClick, t.hasMenu = false, false, false
		t.opts.Set(js.Undefined())
		return
	}
	t.hasIcon, t.hasClick, t.hasMenu = hasIcon, hasClick, hasMenu
}

// trayIcon draws the icon the tray's options name: an image, or an SVG
// document.
func (r *runtime) trayIcon(p opts) core.Node {
	icon := r.menuIcon(p.get("icon"))
	size := core.Style{Width: core.Pt(16), Height: core.Pt(16)}
	var child core.Node
	switch {
	case icon.SVG != nil:
		child = core.Icon{SVG: icon.SVG, Style: size}
	case icon.Source.URI != "" || len(icon.Source.Data) > 0:
		child = core.Image{Source: icon.Source, ResizeMode: core.Contain, Style: size}
	default:
		return nil
	}
	return core.View{
		Style:    core.Style{FlexGrow: 1, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
		Children: []core.Node{child},
	}
}

// applicationModule is Application: the app's events and its end.
func (r *runtime) applicationModule() js.Value {
	o := r.vm.NewObject()
	_ = o.Set("on", r.function(func(call js.FunctionCall) js.Value {
		return r.applicationOn(stringOf(arg(call, 0)), arg(call, 1))
	}))
	if !r.withholds("nsgo/desktop", "Application.quit") {
		_ = o.Set("quit", r.function(func(js.FunctionCall) js.Value {
			r.cx.Quit()
			return js.Undefined()
		}))
	}
	return o
}

// applicationOn adds a listener of event, which runs while the owner it was
// added under lives, and returns the function that stops listening.
func (r *runtime) applicationOn(event string, listener js.Value) js.Value {
	if event != "reopen" {
		panic(r.vm.NewTypeError("nsgo/desktop: Application.on takes \"reopen\""))
	}
	if !isFunction(listener) {
		panic(r.vm.NewTypeError("nsgo/desktop: Application.on takes a function"))
	}
	owner := r.cx.Child()
	owner.Run(func() { owner.OnReopen(func() { r.call(listener) }) })
	return r.function(func(js.FunctionCall) js.Value {
		owner.Dispose()
		return js.Undefined()
	})
}

// displayValue is a display the platform reports: { id, bounds,
// visibleBounds, scale, main, refreshRate }.
func (r *runtime) displayValue(d core.DisplayInfo) *js.Object {
	o := r.vm.NewObject()
	_ = o.Set("id", d.ID)
	_ = o.Set("bounds", r.bounds(d.Frame))
	_ = o.Set("visibleBounds", r.bounds(d.VisibleFrame))
	_ = o.Set("scale", js32(d.Scale))
	_ = o.Set("main", d.Main)
	_ = o.Set("refreshRate", d.RefreshRate)
	return o
}

// titleBarFace is <TitleBar>: the row an app draws as its window's title bar
// while the system's is hidden. A drag on it moves the window, and its
// content keeps clear of the system's window controls where the bar meets
// them, as in a split whose bar starts past the traffic lights. It reads the
// window it draws in.
func titleBarFace(p *props) core.Node {
	cx := p.cx
	place := core.NewSignal(cx, core.Bounds{})
	return core.View{
		ClassFunc: p.classFunc(),
		Children:  p.children(),
		TestID:    p.str("testID"),
		Ref:       p.n.coreRef(),
		Desktop:   core.DesktopViewProps{WindowDrag: core.WindowDragOn},
		OnLayout: func(core.Bounds) {
			// Where the bar is in the window, which its frame in its parent
			// does not say.
			if b, ok := p.n.coreRef().Bounds(); ok {
				place.Set(b)
			}
		},
		StyleFunc: func() core.Style {
			area := desktop.TitleBar(cx)
			base := core.Style{Direction: core.Row, AlignItems: core.AlignCenter, FlexShrink: core.NoShrink}
			if area.Top > 0 {
				base.MinHeight = core.Pt(area.Top)
			}
			s := base.Merge(p.style())
			left, right := titleBarInsets(area, place.Get(), cx.Env().Window().Width)
			if left > 0 || right > 0 {
				// The window controls sit at the window's physical edges.
				s.PhysicalEdges.Padding |= core.SidesHorizontal
			}
			s.Padding.Left += left
			s.Padding.Right += right
			return s
		},
	}
}

// titleBarInsets are the insets that keep a bar's content clear of the
// system's window controls, only where the bar overlaps them: area is the
// window's title bar area, which the controls take from the window's top,
// place where the bar is in the window and window the window's content width.
func titleBarInsets(area core.Edges, place core.Bounds, window core.Points) (left, right core.Points) {
	if place.Origin.Y >= area.Top || place.Origin.Y+place.Size.Height <= 0 {
		return 0, 0
	}
	rightGap := window - (place.Origin.X + place.Size.Width)
	return max(area.Left-place.Origin.X, 0), max(area.Right-rightGap, 0)
}
