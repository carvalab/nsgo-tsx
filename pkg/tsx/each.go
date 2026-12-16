package tsx

import (
	"reflect"

	"github.com/nsgo-dev/nsgo-tsx/internal/js"

	"github.com/nsgo-dev/nsgo/core"
)

// eagerRows is how many rows an <Each> builds at once wherever they are: a
// short one is never lazy, and a long one's first rows need no request (NSH's
// EAGER_ROWS).
const eagerRows = 32

// each is one <Each>: its render function, the version signal a row built
// after it waited as a placeholder bumps to show itself, and the key buckets
// and row buffer kept from one run of the list to the next.
type each struct {
	render  js.Value
	version *core.Signal[int]
	// buckets maps a key to the rows that had it last run, earliest first
	// through row.next; each run clears and fills it again, so matching a
	// list allocates nothing for a key.
	buckets map[any]*row
	// spare is the row slice of the run before last, used as the next run's
	// buffer so each update allocates no row list.
	spare []*row
	// rows are the rows of the list as last read, the memo the parent reads
	// through the handle.
	rows *core.Memo[[]*row]
}

// eachKey tags the function each returns, so an insert shows its rows
// without building and reading back a JS array, as NSH's show_each does.
var eachKey = js.NewSymbol("nsgo.each")

type eachTarget struct{ e *each }

func (r *runtime) eachOf(v js.Value) *each {
	if o, ok := v.(*js.Object); ok {
		if t := o.GetSymbol(eachKey); t != nil {
			if et, ok := t.Export().(*eachTarget); ok {
				return et.e
			}
		}
	}
	return nil
}

// waiting is a row of each that is not built yet: the item and index it was
// given, and the placeholder node standing in for it until culling asks for
// the row.
type waiting struct {
	each        *each
	item        js.Value
	index       int
	placeholder *node
	// uncount takes the placeholder's node quota count back once the row is
	// built and the placeholder is released; the row's scope's cleanup takes
	// it back if the row leaves the list while it waits.
	uncount func()
}

// row is a row of each.
type row struct {
	key         any
	next        *row
	item, index *core.Signal[js.Value]
	// curItem and curIndex are what the row last gave its signals, so a row
	// whose item and index did not change sets nothing (NSH's
	// update_reused_row).
	curItem  js.Value
	curIndex int
	scope    *core.Scope
	output   js.Value
	// node is the node output is, when it is one: the row shows without a
	// look at the JS value, and a placeholder row has it from its start.
	node *node
	// built says render ran and output is its result.
	built bool
	// waiting is set while the row is a placeholder, and nil once built.
	waiting *waiting
}

// outputOf is the row's output as JS: its rendered value, or the placeholder
// node of a row not built yet.
func (w *row) outputOf(r *runtime) js.Value {
	if !w.built {
		return w.waiting.placeholder.value()
	}
	return w.output
}

// indexValue is the JS number i of a row index, made once and kept: every
// list change reads each row's index into JS, and a fresh number for each
// row of each run is allocation the bridge does not need.
func (r *runtime) indexValue(i int) js.Value {
	for len(r.indexVals) <= i {
		r.indexVals = append(r.indexVals, r.vm.ToValue(len(r.indexVals)))
	}
	return r.indexVals[i]
}

// each is `each(list, render, key)`: render(item, index) for each item of
// list() (both accessors), one row per key (key(item, index), the index
// for key "index", or the item itself) kept while the key stays.
func (r *runtime) each(call js.FunctionCall) js.Value {
	list, render, keyFn := arg(call, 0), arg(call, 1), arg(call, 2)
	keyed := isFunction(keyFn)
	byIndex := !keyed && keyFn.ExportType() != nil && keyFn.ExportType().Kind() == reflect.String &&
		keyFn.String() == "index"
	// The rows go with the owner each is called under, not the memo.
	home := r.cx.Child()
	e := &each{render: render, version: core.NewSignal(r.cx, 0)}
	var rows []*row
	// The rows follow the list alone: a row built late bumps the version, which shows its output without reading the list again, as a list of new objects on every read would match no row and rebuild them all.
	matched := eager(core.NewMemoFunc(r.cx, func() []*row {
		items := r.arrayItems(r.call(list))
		home.Run(func() {
			old := rows
			buckets := e.buckets
			if buckets == nil {
				buckets = make(map[any]*row, len(items))
				e.buckets = buckets
			} else {
				clear(buckets)
			}
			// Chain last run's rows by key, earliest first, as NSH's flat
			// key buckets do.
			for i := len(old) - 1; i >= 0; i-- {
				w := old[i]
				w.next = buckets[w.key]
				buckets[w.key] = w
			}
			next := e.spare[:0]
			if cap(next) < len(items) {
				next = make([]*row, 0, len(items))
			}
			for i, it := range items {
				var kv js.Value
				switch {
				case byIndex:
					kv = r.indexValue(i)
				case keyed:
					kv = r.call(keyFn, it, r.indexValue(i))
				default:
					kv = it
				}
				k := keyOf(kv)
				if w := buckets[k]; w != nil {
					buckets[k] = w.next
					w.next = nil
					r.updateRow(w, it, i)
					next = append(next, w)
					continue
				}
				w := &row{key: k, scope: home.Child()}
				if i >= eagerRows {
					w.waiting = &waiting{each: e, item: it, index: i}
					w.scope.Run(func() { w.waiting.placeholder = r.newPlaceholder(w) })
					next = append(next, w)
					continue
				}
				w.curItem, w.curIndex = it, i
				w.item = core.NewSignalFunc(r.cx, it, strictEquals)
				w.index = core.NewSignalFunc(r.cx, r.indexValue(i), strictEquals)
				w.scope.Run(func() {
					w.output = r.call(render, r.accessor(w.item.Get), r.accessor(w.index.Get))
				})
				w.built = true
				w.node = r.nodeOf(w.output)
				next = append(next, w)
			}
			// What is left in the buckets is no longer in the list.
			for _, head := range buckets {
				for w := head; w != nil; {
					nxt := w.next
					r.disposeRow(w)
					w = nxt
				}
			}
			e.spare = old
			rows = next
		})
		return rows
	}, nil))
	e.rows = matched
	m := core.NewMemoFunc(r.cx, func() js.Value {
		shown := matched.Get()
		e.version.Get()
		outputs := make([]any, len(shown))
		for i, w := range shown {
			outputs[i] = w.outputOf(r)
		}
		return r.vm.NewArray(outputs...)
	}, nil)
	get := r.accessor(m.Get)
	_ = get.DefineDataPropertySymbol(eachKey, r.vm.ToValue(&eachTarget{e: e}), js.FLAG_FALSE, js.FLAG_FALSE, js.FLAG_FALSE)
	return get
}

// updateRow gives a kept row its new item and index, setting a signal only
// when its value changed, as NSH's update_reused_row does.
func (r *runtime) updateRow(w *row, it js.Value, i int) {
	if w.waiting != nil {
		if !w.waiting.item.StrictEquals(it) {
			w.waiting.item = it
		}
		w.waiting.index = i
		return
	}
	if !w.curItem.StrictEquals(it) {
		w.item.Set(it)
		w.curItem = it
	}
	if w.curIndex != i {
		w.index.Set(r.indexValue(i))
		w.curIndex = i
	}
}

// newPlaceholder makes the node standing in for row w until culling asks for
// the row: core sizes it by the rows built beside it and calls ask when it
// comes near the viewport, or at once where nothing culls it.
func (r *runtime) newPlaceholder(w *row) *node {
	w.waiting.uncount = r.countNode(r.cx)
	n := &node{r: r, kind: kindPlaceholder, props: w}
	n.elem = core.NewPlaceholder(r.cx, func() {
		r.buildRow(w)
	})
	w.node = n
	return n
}

// buildRow builds a waiting row: it renders the row in the row's scope, takes
// the placeholder out and releases it, and bumps the each's version so the
// parent reconciles the row in its place and its shown nodes track it, as
// NSH does. A render that throws is reported by the scope's guard and leaves
// the row empty.
func (r *runtime) buildRow(w *row) {
	wt := w.waiting
	if wt == nil {
		return
	}
	w.curItem, w.curIndex = wt.item, wt.index
	w.item = core.NewSignalFunc(r.cx, wt.item, strictEquals)
	w.index = core.NewSignalFunc(r.cx, r.indexValue(wt.index), strictEquals)
	// The placeholder's count goes before the row's nodes come, so a quota the live nodes fill holds the row that replaces it.
	wt.uncount()
	w.scope.Run(func() {
		w.output = r.call(wt.each.render, r.accessor(w.item.Get), r.accessor(w.index.Get))
	})
	w.built = true
	w.node = r.nodeOf(w.output)
	r.dropPlaceholder(w)
	wt.each.version.Update(func(n int) int { return n + 1 })
}

// disposeRow frees a row left out of an Each. A waiting row's node count
// returns through its scope's cleanup, as countNode registered it there.
func (r *runtime) disposeRow(w *row) {
	r.dropPlaceholder(w)
	w.scope.Dispose()
}

// dropPlaceholder takes a waiting row's placeholder out and releases it.
func (r *runtime) dropPlaceholder(w *row) {
	wt := w.waiting
	if wt == nil {
		return
	}
	w.waiting = nil
	if p := wt.placeholder.parent; p != nil {
		r.removeChild(p, wt.placeholder)
	}
	wt.placeholder.elem.Release()
}
