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
  // plain is an object whose keys may be a subset of another's: not a Date, a Map, a Set or an Error.
  const plain = (v) => v !== null && typeof v === "object" && tag(v) === "Object";
  // equal is toEqual: every key, deep, and a Date by its time, a RegExp by its source and flags, a Map and a
  // Set by their entries, an Error by its name and message (NSH's values.rs:167).
  const equal = (a, b) => {
    if (Object.is(a, b)) return true;
    if (typeof a !== "object" || typeof b !== "object" || a === null || b === null) return false;
    const t = tag(a);
    if (t !== tag(b)) return false;
    if (t === "Date") return Object.is(a.getTime(), b.getTime());
    if (t === "RegExp") return a.source === b.source && a.flags === b.flags;
    if (t === "Map" || t === "Set") {
      const xs = [...a], ys = [...b], used = ys.map(() => false);
      return xs.length === ys.length && xs.every((x) => {
        const i = ys.findIndex((y, j) => !used[j] && equal(x, y));
        return i >= 0 && (used[i] = true);
      });
    }
    if (a instanceof Error || b instanceof Error) {
      return a instanceof Error && b instanceof Error && a.name === b.name && a.message === b.message && equal({ ...a }, { ...b });
    }
    if (Array.isArray(a)) {
      if (a.length !== b.length) return false;
      for (let i = 0; i < a.length; i++) {
        if ((i in a) !== (i in b) || !equal(a[i], b[i])) return false;
      }
      return true;
    }
    const ka = Object.keys(a), kb = Object.keys(b);
    return ka.length === kb.length && ka.every((k) => Object.prototype.hasOwnProperty.call(b, k) && equal(a[k], b[k]));
  };
  // matches is toMatchObject (NSH's values.rs:105, :246): every key of want is in got, even as undefined, and
  // matches; a plain object matches as a subset in turn, an array item by item all of them, the rest as toEqual says.
  const matches = (want, got) => {
    if (Array.isArray(want)) {
      return Array.isArray(got) && want.length === got.length && want.every((x, i) => matches(x, got[i]));
    }
    if (!plain(want)) return equal(want, got);
    if (got === null || typeof got !== "object") return false;
    const gt = tag(got);
    if (gt === "Array" || gt === "Date" || gt === "RegExp" || gt === "Map" || gt === "Set") return false;
    return Object.keys(want).every((k) => k in got && matches(want[k], got[k]));
  };
  // wanted fails unless want is what toMatchObject takes: an object (NSH's module.rs:3695).
  const wanted = (want) => {
    if (want !== null && typeof want === "object") return;
    throw new Error(`\`toMatchObject\` takes an object of the properties to match, not ${show(want)}`);
  };
  const matched = (message, pattern) =>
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
            try {
              await (typeof value === "function" ? value() : value);
            } catch (e) {
              const msg = String(e?.message ?? e);
              if (matched(msg, pattern) !== negate) return;
              throw new Error(`expected a rejection ${negate ? "not " : ""}matching ${show(pattern)}, got ${show(msg)}`);
            }
            throw new Error("expected a rejection");
          },
          async toMatchObject(want) {
            wanted(want);
            let error, rejected = false;
            try {
              await (typeof value === "function" ? value() : value);
            } catch (e) {
              rejected = true;
              error = e;
            }
            if (rejected && matches(want, error) !== negate) return;
            throw new Error(rejected
              ? `expected the promise ${negate ? "not " : ""}to reject with a value matching ${show(want)}; it rejected with ${show(error)}`
              : `expected the promise ${negate ? "not " : ""}to reject with a value matching ${show(want)}; it resolved`);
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
            let resolved;
            try {
              resolved = await (typeof value === "function" ? value() : value);
            } catch (e) {
              throw new Error(`expected the promise to resolve; it rejected with ${show(e)}`);
            }
            if (matches(want, resolved) !== negate) return;
            throw new Error(`expected ${show(resolved)} ${negate ? "not " : ""}to match object ${show(want)}`);
          },
        };
      },
      toBe: (x) => check(Object.is(value, x), `to be ${show(x)}`),
      toEqual: (x) => check(equal(value, x), `to equal ${show(x)}`),
      toMatchObject: (want) => {
        wanted(want);
        check(matches(want, value), `to match object ${show(want)}`);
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
        check(thrown && matched(message, pattern), `to throw${pattern == null ? "" : " " + show(String(pattern))}`);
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
