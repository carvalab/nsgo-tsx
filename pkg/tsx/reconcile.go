package tsx

import (
	"slices"

	"github.com/nsgo-dev/nsgo/core"
)

// reconcile is Solid's reconcileArrays: it changes p's children from a to
// b (the nodes of one insert, before marker) with few moves.
func (r *runtime) reconcile(p *node, old, b []*node, marker *node) {
	a := slices.Clone(old)
	aStart, bStart := 0, 0
	aEnd, bEnd := len(a), len(b)
	after := marker
	if len(a) > 0 {
		if s := nextSibling(a[len(a)-1]); s != nil {
			after = s
		}
	}
	var index map[*node]int
	for aStart < aEnd || bStart < bEnd {
		if aStart < aEnd && bStart < bEnd && a[aStart] == b[bStart] {
			aStart++
			bStart++
			continue
		}
		for aEnd > aStart && bEnd > bStart && a[aEnd-1] == b[bEnd-1] {
			aEnd--
			bEnd--
		}
		switch {
		case aEnd == aStart:
			// Appends, before the first node of the placed tail.
			at := after
			if bEnd < len(b) {
				at = b[bEnd]
			}
			for ; bStart < bEnd; bStart++ {
				r.insertBefore(p, b[bStart], at)
			}
		case bEnd == bStart:
			// Removals.
			for ; aStart < aEnd; aStart++ {
				if _, again := index[a[aStart]]; !again {
					r.removeChild(p, a[aStart])
				}
			}
		case a[aStart] == b[bEnd-1] && b[bStart] == a[aEnd-1]:
			// A swap.
			aEnd--
			at := nextSibling(a[aEnd])
			firstNext := nextSibling(a[aStart])
			r.insertBefore(p, b[bStart], firstNext)
			bStart++
			aStart++
			bEnd--
			r.insertBefore(p, b[bEnd], at)
			a[aEnd] = b[bEnd]
		default:
			if index == nil {
				index = make(map[*node]int, bEnd-bStart)
				for i := bStart; i < bEnd; i++ {
					index[b[i]] = i
				}
			}
			i, ok := index[a[aStart]]
			switch {
			case ok && bStart < i && i < bEnd:
				k, sequence := aStart, 1
				for k++; k < aEnd && k < bEnd; k++ {
					if t, ok := index[a[k]]; !ok || t != i+sequence {
						break
					}
					sequence++
				}
				if sequence > i-bStart {
					at := a[aStart]
					for ; bStart < i; bStart++ {
						r.insertBefore(p, b[bStart], at)
					}
				} else {
					// A node that comes again later stays, to be moved
					// then rather than removed and inserted.
					r.insertBefore(p, b[bStart], a[aStart])
					if _, again := index[a[aStart]]; !again {
						r.removeChild(p, a[aStart])
					}
					bStart++
					aStart++
				}
			case ok:
				aStart++
			default:
				r.removeChild(p, a[aStart])
				aStart++
			}
		}
	}
}

// replaceChildren shows items in p where old was, in one pass, when both
// are element nodes and nothing else of p's children lies between old's: the
// shape an <Each> gives on a reorder, a filter or a new list. It sets p's
// children and their core elements at once (Element.SetChildren), as NSH's
// renderer queues its moves as ops for the core and NSGo's Each sets its
// region's children, so a moved, added or removed row costs a place among
// the list and not a scan of it.
func (r *runtime) replaceChildren(p, marker *node, old []*node, items []item) ([]*node, bool) {
	if p.kind == kindText {
		return nil, false
	}
	if len(old) == 0 && len(items) == 0 {
		return nil, true
	}
	nodes := make([]*node, len(items))
	for i, it := range items {
		if it.node == nil || it.node.kind == kindRaw {
			return nil, false
		}
		nodes[i] = it.node
	}
	oldSet := make(map[*node]struct{}, len(old))
	for _, o := range old {
		if o == nil || o.kind == kindRaw {
			return nil, false
		}
		oldSet[o] = struct{}{}
	}
	newSet := make(map[*node]struct{}, len(nodes))
	for _, n := range nodes {
		if n == p {
			return nil, false
		}
		if _, dup := newSet[n]; dup {
			return nil, false
		}
		newSet[n] = struct{}{}
		_, was := oldSet[n]
		if n.parent != nil && (n.parent != p || !was) {
			return nil, false
		}
	}
	children := p.children
	start := len(children)
	if len(old) > 0 {
		start = slices.Index(children, old[0])
		if start < 0 || start+len(old) > len(children) {
			return nil, false
		}
		for i, o := range old {
			if children[start+i] != o {
				return nil, false
			}
		}
	} else if marker != nil {
		if j := slices.Index(children, marker); j >= 0 {
			start = j
		}
	}
	same := len(nodes) == len(old)
	for i, n := range nodes {
		if same && old[i] != n {
			same = false
		}
		if _, was := oldSet[n]; !was && n.kind == kindFace {
			r.mountFace(n)
		}
	}
	if same {
		return nodes, true
	}
	for _, o := range old {
		if _, stays := newSet[o]; !stays {
			o.parent = nil
		}
	}
	for _, n := range nodes {
		if _, was := oldSet[n]; !was {
			n.parent = p
		}
	}
	next := make([]*node, 0, len(children)-len(old)+len(nodes))
	next = append(next, children[:start]...)
	next = append(next, nodes...)
	next = append(next, children[start+len(old):]...)
	p.children = next
	elems := make([]*core.Element, 0, len(next))
	for _, c := range next {
		if c.elem != nil {
			elems = append(elems, c.elem)
		}
	}
	p.box().SetChildren(elems)
	for _, n := range nodes {
		if _, was := oldSet[n]; !was && n.kind == kindText {
			r.textChanged(n)
		}
	}
	return nodes, true
}

// showEach shows each e's rows in p before marker: its output is the rows'
// nodes themselves, without a JS array holding them and read back, as NSH's
// show_each does when every row's output is a node. A row that rendered
// something else goes through the general path with the rows' outputs as JS
// values.
func (r *runtime) showEach(p, marker *node, e *each, shown *[]*node) {
	rows := e.rows.Get()
	e.version.Get()
	nodes := make([]*node, len(rows))
	all := true
	for i, w := range rows {
		n := w.node
		if w.waiting != nil {
			n = w.waiting.placeholder
		}
		if n == nil {
			all = false
			break
		}
		nodes[i] = n
	}
	if !all {
		outputs := make([]any, len(rows))
		for i, w := range rows {
			outputs[i] = w.outputOf(r)
		}
		r.show(p, marker, r.vm.NewArray(outputs...), shown)
		return
	}
	items := make([]item, len(nodes))
	for i, n := range nodes {
		items[i] = item{node: n}
	}
	if out, ok := r.replaceChildren(p, marker, *shown, items); ok {
		*shown = out
		return
	}
	r.reconcile(p, *shown, nodes, marker)
	*shown = nodes
}

// resolveEach appends the rows of each e as resolve does their outputs, read
// from the rows themselves: an <Each> among other children shows without
// its outputs gathered in a JS array and read back, as NSH's other_items
// reads its rows natively.
func (r *runtime) resolveEach(e *each, out []item, depth int) []item {
	rows := e.rows.Get()
	e.version.Get()
	for _, w := range rows {
		n := w.node
		if w.waiting != nil {
			n = w.waiting.placeholder
		}
		if n != nil {
			out = append(out, item{node: n})
			continue
		}
		out = r.resolve(w.output, out, depth+1)
	}
	return out
}
