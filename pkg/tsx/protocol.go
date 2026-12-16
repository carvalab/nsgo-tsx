package tsx

import (
	"slices"

	"github.com/nsgo-dev/nsgo-tsx/internal/js"

	"github.com/nsgo-dev/nsgo/core"
)

// Props and style objects decoded into core's values (NSH's protocol.rs):
// each NSH prop sets the field of core's element that means the same.

// stateProps are the props styling a view in a state (NSH's activeStyle,
// ...), as core's Style fields of the states.
var stateProps = map[string]func(s *core.Style) **core.Style{
	"activeStyle":        func(s *core.Style) **core.Style { return &s.Active },
	"hoverStyle":         func(s *core.Style) **core.Style { return &s.Hover },
	"focusStyle":         func(s *core.Style) **core.Style { return &s.Focus },
	"disabledStyle":      func(s *core.Style) **core.Style { return &s.Disabled },
	"checkedStyle":       func(s *core.Style) **core.Style { return &s.Checked },
	"indeterminateStyle": func(s *core.Style) **core.Style { return &s.Indeterminate },
	"selectedStyle":      func(s *core.Style) **core.Style { return &s.Selected },
	"focusWithinStyle":   func(s *core.Style) **core.Style { return &s.FocusWithin },
	"focusVisibleStyle":  func(s *core.Style) **core.Style { return &s.FocusVisible },
	"expandedStyle":      func(s *core.Style) **core.Style { return &s.Expanded },
	"pressedStyle":       func(s *core.Style) **core.Style { return &s.Pressed },
}

// setProp sets prop name of n to v and gives n its props again.
func (r *runtime) setProp(n *node, name string, v js.Value) {
	switch {
	case n.kind == kindRaw || n.kind == kindRegion:
		panic(r.vm.NewTypeError("nsgo: a text node has no props"))
	case name == "children":
		return // a host element's children are nodes
	case name == "ref":
		r.applyRef(v, n, "")
		return
	case n.kind == kindFace:
		n.signal(name).Set(v)
		return
	case isPlatformProp(name):
		r.platformProp(n, name, v)
		return
	}
	s := n.sp()
	if !defined(v) {
		// Unset: the props are made again from the others.
		if _, ok := s.values[name]; !ok {
			return
		}
		delete(s.values, name)
		n.clearProps()
		for k, v := range s.values {
			r.decodeProp(n, k, v)
		}
		r.apply(n)
		return
	}
	if s.values == nil {
		s.values = map[string]js.Value{}
	}
	s.values[name] = v
	if r.decodeProp(n, name, v) {
		r.apply(n)
	}
}

// platformProp sets the keys of a platform's object (ios={{…}}) as props
// where it applies, clearing those it no longer has.
func (r *runtime) platformProp(n *node, name string, v js.Value) {
	if !slices.Contains(r.platformKeys(), name) {
		return
	}
	s := n.sp()
	var keys []string
	if o, ok := v.(*js.Object); ok {
		keys = o.Keys()
		for _, k := range keys {
			r.setProp(n, k, o.Get(k))
		}
	}
	for _, k := range s.platform[name] {
		if !slices.Contains(keys, k) {
			r.setProp(n, k, js.Undefined())
		}
	}
	if s.platform == nil {
		s.platform = map[string][]string{}
	}
	s.platform[name] = keys
}

// clearProps makes n's props again from the others when one is unset: the
// kind's props, its style and its classes; its ref, a scroll view's content
// and the host props set stay.
func (n *node) clearProps() {
	s := n.sp()
	s.states, s.class, s.classList = nil, "", ""
	switch p := n.props.(type) {
	case *viewNode:
		p.view = core.View{}
	case *textNode:
		p.text = core.Text{}
	case *scrollNode:
		p.scroll = core.Scroll{}
		n.horizontal = false
	case *inputNode:
		p.input = core.Input{}
	case *imageNode:
		p.image = core.Image{}
	}
}

// decodeProp decodes prop name into n's props, reporting whether n has it.
func (r *runtime) decodeProp(n *node, name string, v js.Value) bool {
	s := n.sp()
	switch name {
	case "style":
		*n.style() = r.style(v)
		return true
	case "class":
		s.class = stringOf(v)
		return true
	case "classList":
		s.classList = r.classList(v)
		return true
	}
	if _, ok := stateProps[name]; ok {
		if s.states == nil {
			s.states = map[string]*core.Style{}
		}
		st := r.style(v)
		s.states[name] = &st
		return true
	}
	var known bool
	switch p := n.props.(type) {
	case *viewNode:
		known = r.viewProp(&p.view, name, v)
	case *textNode:
		known = r.textProp(&p.text, name, v)
	case *scrollNode:
		if name == "contentStyle" || name == "contentClass" {
			r.scrollContent(n, p, name, v)
			return true
		}
		known = r.scrollProp(&p.scroll, name, v)
		n.horizontal = p.scroll.Horizontal
	case *inputNode:
		known = r.inputProp(&p.input, name, v)
	case *imageNode:
		known = r.imageProp(&p.image, name, v)
	}
	if !known {
		r.warn("<%s> has no prop %q yet", kindNames[n.kind], name)
	}
	return known
}

// scrollContent sets a scroll view's contentStyle or contentClass: a view
// around its content, which scrolls with it and holds its children. The
// first one makes the view, moving the children made already into it.
func (r *runtime) scrollContent(n *node, p *scrollNode, name string, v js.Value) {
	if p.content == nil {
		p.content = r.newCoreElement(r.cx, core.View{})
		for c := n.first; c != nil; c = c.next {
			if c.kind != kindRaw {
				n.elem.Remove(c.elem)
				p.content.Insert(c.elem, nil)
			}
		}
		n.elem.Insert(p.content, nil)
	}
	if name == "contentStyle" {
		p.contentStyle = r.style(v)
	} else {
		p.contentClass = stringOf(v)
	}
	p.content.Set(core.View{Style: p.contentStyle, Class: p.contentClass})
}

// style is n's inline style: the Style field of its core props.
func (n *node) style() *core.Style {
	switch p := n.props.(type) {
	case *viewNode:
		return &p.view.Style
	case *textNode:
		return &p.text.Style
	case *scrollNode:
		return &p.scroll.Style
	case *inputNode:
		return &p.input.Style
	case *imageNode:
		return &p.image.Style
	}
	return nil
}

// applyStates sets n's state styles over dst.
func (n *node) applyStates(dst *core.Style) {
	for name, st := range n.sp().states {
		*stateProps[name](dst) = st
	}
}

var kindNames = map[kind]string{kindView: "View", kindText: "Text", kindScroll: "Scroll", kindInput: "Input",
	kindImage: "Image"}

// apply gives n's element its props.
func (r *runtime) apply(n *node) {
	switch p := n.props.(type) {
	case *viewNode:
		v := p.view
		n.applyStates(&v.Style)
		v.Class, v.Ref = n.classes(), p.ref
		r.touches(&p.styleProps, &v)
		r.gestures(&p.styleProps, &v)
		n.elem.Set(v)
	case *textNode:
		r.textChanged(n)
	case *scrollNode:
		v := p.scroll
		n.applyStates(&v.Style)
		v.Class, v.Ref = n.classes(), p.ref
		n.elem.Set(v)
	case *inputNode:
		v := p.input
		n.applyStates(&v.Style)
		v.Class, v.Ref = n.classes(), p.ref
		n.elem.Set(v)
	case *imageNode:
		v := p.image
		n.applyStates(&v.Style)
		v.Class, v.Ref = n.classes(), p.ref
		n.elem.Set(v)
	}
}
