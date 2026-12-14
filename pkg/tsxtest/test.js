// nsgo/test's registry and expectations (NSH's nsh/test module): test
// files declare tests, Go runs them one by one, and expect throws what
// failed. Called with the natives tsxtest.go gives it.
(function (native) {
  "use strict";
  const tests = [];
  const stack = [{ name: "", before: [], after: [], beforeAll: [], afterAll: [], skip: false }];
  let only = false;
  const top = () => stack[stack.length - 1];
  const add = (name, body, mode) => {
    if (mode === "only") only = true;
    tests.push({ name: stack.slice(1).map((s) => s.name).concat(name).join(" › "), body, mode,
      suites: stack.slice(), skip: mode === "skip" || mode === "todo" || stack.some((s) => s.skip) });
  };
  const test = (name, body) => add(name, body, "");
  test.skip = (name, body) => add(name, body, "skip");
  test.only = (name, body) => add(name, body, "only");
  test.todo = (name) => add(name, null, "todo");
  const describe = (name, body, skip, solo) => {
    stack.push({ name, before: [], after: [], beforeAll: [], afterAll: [], skip: !!skip, only: !!solo });
    try {
      body();
    } finally {
      stack.pop();
    }
  };
  describe.skip = (name, body) => describe(name, body, true);
  describe.only = (name, body) => {
    only = true;
    describe(name, body, false, true);
  };

  const show = (v) => {
    try {
      if (v instanceof Error) return `${v.name}(${JSON.stringify(v.message)})`;
      return typeof v === "string" ? JSON.stringify(v) : JSON.stringify(v) ?? String(v);
    } catch {
      return String(v);
    }
  };
  // tag names what a value is, as NSH's values.rs tells a Date from a Map and an Error.
  const tag = (v) => Object.prototype.toString.call(v).slice(8, -1);
  // pair finds an entry of ys for xs[i], unpairing an earlier one when a later one needs it (NSH's pair_entry,
  // values.rs:214), so a greedy choice never spoils a one-to-one match.
  const pair = (i, xs, ys, same, matched, seen) => {
    for (const reassign of [false, true]) {
      for (let step = 0; step < ys.length; step++) {
        const j = (i + step) % ys.length;
        if (seen[j] || (matched[j] !== -1) !== reassign || !same(xs[i], ys[j])) continue;
        seen[j] = true;
        if (matched[j] !== -1 && !pair(matched[j], xs, ys, same, matched, seen)) continue;
        matched[j] = i;
        return true;
      }
    }
    return false;
  };
  // oneToOne matches two lists of entries one to one (NSH's eq_entries, values.rs:196).
  const oneToOne = (xs, ys, same) => {
    const matched = ys.map(() => -1);
    return xs.every((_, i) => pair(i, xs, ys, same, matched, ys.map(() => false)));
  };
  // equal is both checks (NSH's Equality, values.rs:112): with subset, only the expected object's keys, the value
  // holding them; else every key. A Date by its time, a RegExp by its source and flags, a Map and a Set by their
  // entries one to one, an Error by its name and message, an Array and a typed array by their items.
  const equal = (a, b, subset = false, stack = []) => {
    if (Object.is(a, b)) return true;
    if (typeof a !== "object" || typeof b !== "object" || a === null || b === null) return false;
    const t = tag(a);
    // An expected plain object's keys are read off its own class or an Error: stricter than NSH, which reads them
    // off a value of any class.
    const keysOf = subset && t === "Object" && (tag(b) === "Object" || tag(b) === "Error");
    if (!keysOf && t !== tag(b)) return false;
    // A value that holds itself compares with what the other holds there (NSH's stack, values.rs:120).
    const seen = stack.find(([x]) => x === a);
    if (seen) return seen[1] === b;
    const same = (x, y) => equal(x, y, subset, [...stack, [a, b]]);
    if (t === "Date") return Object.is(a.getTime(), b.getTime());
    if (t === "RegExp") return a.source === b.source && a.flags === b.flags;
    if (t === "Map" || t === "Set") return a.size === b.size && oneToOne([...a], [...b], same);
    if (t === "Error") {
      return a.name === b.name && a.message === b.message && equal({ ...a }, { ...b }, false, [...stack, [a, b]]);
    }
    // An ArrayBuffer and a DataView compare by their bytes (NSH's as_buffer, values.rs:167).
    if (t === "ArrayBuffer" || t === "DataView") {
      const bytes = (v) => new Uint8Array(t === "ArrayBuffer" ? v : v.buffer, v.byteOffset || 0, v.byteLength);
      const [x, y] = [bytes(a), bytes(b)];
      return x.length === y.length && x.every((byte, i) => byte === y[i]);
    }
    if (t === "Array" || ArrayBuffer.isView(a)) {
      if (a.length !== b.length) return false;
      for (let i = 0; i < a.length; i++) {
        if ((i in a) !== (i in b) || !same(a[i], b[i])) return false;
      }
      return true;
    }
    const ka = Object.keys(a), kb = Object.keys(b);
    if (subset) return ka.every((k) => k in b && same(a[k], b[k]));
    return ka.length === kb.length && ka.every((k) => Object.prototype.hasOwnProperty.call(b, k) && same(a[k], b[k]));
  };
  // settle awaits what expect was given, a promise or the function that returns one, and says whether it rejected.
  const settle = async (p) => {
    try {
      return { ok: true, value: await (typeof p === "function" ? p() : p) };
    } catch (error) {
      return { ok: false, error };
    }
  };
  // wanted fails unless want is what toMatchObject takes: an object (NSH's module.rs:3695).
  const wanted = (want) => {
    if (want !== null && typeof want === "object") return;
    throw new Error(`\`toMatchObject\` takes an object of the properties to match, not ${show(want)}`);
  };
  const messageMatches = (message, pattern) =>
    pattern == null || (pattern instanceof RegExp ? pattern.test(message) : message.includes(String(pattern)));
  const expect = (value, negate = false) => {
    const check = (ok, what) => {
      if (ok === negate) throw new Error(`expected ${show(value)} ${negate ? "not " : ""}${what}`);
    };
    return {
      get not() {
        return expect(value, !negate);
      },
      get rejects() {
        return {
          get not() {
            return expect(value, !negate).rejects;
          },
          async toThrow(pattern) {
            const { ok, error } = await settle(value);
            if (!ok) {
              const msg = String(error?.message ?? error);
              if (messageMatches(msg, pattern) !== negate) return;
              throw new Error(`expected a rejection ${negate ? "not " : ""}matching ${show(pattern)}, got ${show(msg)}`);
            }
            throw new Error("expected a rejection");
          },
          async toMatchObject(want) {
            wanted(want);
            const { ok, error } = await settle(value);
            // A promise that resolved rejects with nothing, under not too (NSH's Rejection::to_match_object,
            // module.rs:3610-3620).
            if (ok) throw new Error(`expected the promise ${negate ? "not " : ""}to reject with a value matching ${show(want)}; it resolved`);
            if (equal(want, error, true) !== negate) return;
            throw new Error(`expected the promise ${negate ? "not " : ""}to reject with a value matching ${show(want)}; it rejected with ${show(error)}`);
          },
        };
      },
      get resolves() {
        return {
          get not() {
            return expect(value, !negate).resolves;
          },
          async toMatchObject(want) {
            wanted(want);
            const { ok, value: resolved, error } = await settle(value);
            if (!ok) throw new Error(`expected the promise to resolve; it rejected with ${show(error)}`);
            if (equal(want, resolved, true) !== negate) return;
            throw new Error(`expected ${show(resolved)} ${negate ? "not " : ""}to match object ${show(want)}`);
          },
        };
      },
      toBe: (x) => check(Object.is(value, x), `to be ${show(x)}`),
      toEqual: (x) => check(equal(value, x), `to equal ${show(x)}`),
      toMatchObject: (want) => {
        wanted(want);
        check(equal(want, value, true), `to match object ${show(want)}`);
      },
      toContain: (x) => check(typeof value === "string" ? value.includes(x) : [...value].some((v) => equal(v, x)), `to contain ${show(x)}`),
      toMatch: (p) => check(p instanceof RegExp ? p.test(value) : String(value).includes(p), `to match ${show(String(p))}`),
      toHaveLength: (n) => check(value?.length === n, `to have length ${n}`),
      toBeNull: () => check(value === null, "to be null"),
      toBeUndefined: () => check(value === undefined, "to be undefined"),
      toBeDefined: () => check(value !== undefined, "to be defined"),
      toBeTruthy: () => check(!!value, "to be truthy"),
      toBeFalsy: () => check(!value, "to be falsy"),
      toBeGreaterThan: (n) => check(value > n, `to be greater than ${n}`),
      toBeGreaterThanOrEqual: (n) => check(value >= n, `to be at least ${n}`),
      toBeLessThan: (n) => check(value < n, `to be less than ${n}`),
      toBeLessThanOrEqual: (n) => check(value <= n, `to be at most ${n}`),
      toThrow: (pattern) => {
        let thrown = false, message = "";
        try {
          value();
        } catch (e) {
          thrown = true;
          message = String(e?.message ?? e);
        }
        check(thrown && messageMatches(message, pattern), `to throw${pattern == null ? "" : " " + show(String(pattern))}`);
      },
    };
  };

  return {
    module: {
      test, describe, expect, open: native.open,
      beforeAll: (f) => top().beforeAll.push(f),
      afterAll: (f) => top().afterAll.push(f),
      beforeEach: (f) => top().before.push(f),
      afterEach: (f) => top().after.push(f),
    },
    // The tests, with whether each runs, for Go.
    tests: () => tests.map((t) => ({ name: t.name,
      run: !t.skip && (!only || t.mode === "only" || t.suites.some((s) => s.only)) })),
    // run(i) runs test i with its suites' hooks: a promise.
    run: async (i) => {
      const t = tests[i];
      for (const s of t.suites) for (const f of s.beforeAll.splice(0)) await f();
      for (const s of t.suites) for (const f of s.before) await f();
      try {
        await t.body();
      } finally {
        for (const s of [...t.suites].reverse()) for (const f of s.after) await f();
      }
    },
  };
});
