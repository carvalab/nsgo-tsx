package tsx

import (
	"github.com/nsgo-dev/nsgo-tsx/internal/js"

	"github.com/nsgo-dev/nsgo/core"
)

// A style's colors: literal ones, and currentColor and color-mix() of it,
// which NSGo's Style carries apart from literal colors in DeferredColors,
// BoxShadow.DeferredColor and ColorStop.DeferredColor.

func (r *runtime) color(key string, v js.Value) core.Color {
	c, err := core.ParseColor(v.String())
	if err != nil {
		r.warn("style key %q: %v", key, err)
	}
	return c
}

// colorValue reads a CSS color that may be currentColor or a mix of it.
func (r *runtime) colorValue(key string, v js.Value) core.ColorValue {
	c, err := core.ParseColorValue(v.String())
	if err != nil {
		r.warn("style key %q: %v", key, err)
	}
	return c
}

// borderColor reads a color a border sets, where transparent is set apart
// from an unset color, which draws in the text color.
func (r *runtime) borderColor(key string, v js.Value) core.ColorValue {
	c := r.colorValue(key, v)
	if !c.Deferred.IsSet() {
		c.Color = core.SetColor(c.Color)
	}
	return c
}

// deferred is s's DeferredColors, made when s has none yet.
func deferred(s *core.Style) *core.DeferredColors {
	if s.DeferredColors == nil {
		s.DeferredColors = &core.DeferredColors{}
	}
	return s.DeferredColors
}

// setDeferred sets the DeferredColors field def names to d, clearing it
// when d is not set.
func setDeferred(s *core.Style, def func(*core.DeferredColors) *core.DeferredColor, d core.DeferredColor) {
	if d.IsSet() {
		*def(deferred(s)) = d
	} else if s.DeferredColors != nil {
		*def(s.DeferredColors) = core.DeferredColor{}
	}
}

// setColor sets the style color field lit and its deferred expression in
// the DeferredColors field def names to c.
func setColor(s *core.Style, lit *core.Color, def func(*core.DeferredColors) *core.DeferredColor, c core.ColorValue) {
	if c.Deferred.IsSet() {
		*lit = 0
	} else {
		*lit = c.Color
	}
	setDeferred(s, def, c.Deferred)
}

// setBorderColors sets borderColor: every side and BorderColor itself.
func setBorderColors(s *core.Style, c core.ColorValue) {
	setColor(s, &s.BorderColor, func(d *core.DeferredColors) *core.DeferredColor { return &d.BorderColor }, c)
	s.BorderColors = core.AllColors(s.BorderColor)
	setDeferred(s, func(d *core.DeferredColors) *core.DeferredColor { return &d.BorderColors.Top }, c.Deferred)
	setDeferred(s, func(d *core.DeferredColors) *core.DeferredColor { return &d.BorderColors.Right }, c.Deferred)
	setDeferred(s, func(d *core.DeferredColors) *core.DeferredColor { return &d.BorderColors.Bottom }, c.Deferred)
	setDeferred(s, func(d *core.DeferredColors) *core.DeferredColor { return &d.BorderColors.Left }, c.Deferred)
}

// fadeShadow applies shadowOpacity to s's shadow color, black when it is
// unset.
func fadeShadow(s *core.Style, alpha float32) {
	if dc := s.DeferredColors; dc != nil && dc.ShadowColor.IsSet() {
		dc.ShadowColor = dc.ShadowColor.WithAlpha(alpha)
		return
	}
	if s.ShadowColor == 0 {
		s.ShadowColor = core.RGB(0)
	}
	s.ShadowColor = s.ShadowColor.Faded(alpha)
}

// textShadow reads textShadow: of several layers, the widest draws.
func (r *runtime) textShadow(s *core.Style, key string, v js.Value) {
	s.TextShadowColor, s.TextShadowOffset, s.TextShadowRadius = 0, core.Point{}, 0
	setDeferred(s, func(d *core.DeferredColors) *core.DeferredColor { return &d.TextShadowColor }, core.DeferredColor{})
	for i, sh := range r.shadows(key, v) {
		if i == 0 || sh.Blur >= s.TextShadowRadius {
			s.TextShadowColor, s.TextShadowOffset, s.TextShadowRadius = sh.Color, sh.Offset, sh.Blur
			setDeferred(s, func(d *core.DeferredColors) *core.DeferredColor { return &d.TextShadowColor }, sh.DeferredColor)
		}
	}
}

// paint reads none, currentColor or a color.
func (r *runtime) paint(key string, v js.Value) core.Paint {
	if v.String() == "none" {
		return core.PaintNone
	}
	c := r.colorValue(key, v)
	if !c.Deferred.IsSet() {
		return core.PaintColor(c.Color)
	}
	if c.Deferred.IsCurrentColor() {
		return core.PaintCurrentColor
	}
	return core.PaintDeferred(c.Deferred)
}

// shadows reads a CSS list of shadows or a list of layers, { x, y, blur,
// spread, color, inset }.
func (r *runtime) shadows(key string, v js.Value) []core.BoxShadow {
	items := r.arrayItems(v)
	if items == nil {
		sh, ok := cssShadows(v.String())
		r.check(key, v, ok)
		return sh
	}
	out := make([]core.BoxShadow, 0, len(items))
	for _, it := range items {
		o := r.options(it)
		sh := core.BoxShadow{DeferredColor: core.CurrentColor, Inset: o.bool("inset", false), Spread: core.Points(o.float("spread", 0)),
			Blur: core.Points(o.float("blur", 0)), Offset: core.Point{X: core.Points(o.float("x", 0)), Y: core.Points(o.float("y", 0))}}
		if c := o.get("color"); defined(c) {
			cv := r.colorValue(key, c)
			sh.Color, sh.DeferredColor = cv.Color, cv.Deferred
		}
		out = append(out, sh)
	}
	return out
}
