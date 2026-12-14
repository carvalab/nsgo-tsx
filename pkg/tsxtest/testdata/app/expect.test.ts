// `expect` tells undefined, null and a value apart (NSH's Expect test):
// one case per matcher, the failure's message checked too.
import { expect, test } from "nsgo/test";

/** What f throws, its message; fails when it throws nothing. */
function thrown(f: () => void): string {
  try {
    f();
  } catch (e) {
    return (e as Error).message;
  }
  throw new Error(`${f} threw nothing`);
}

/** What f rejects with, its message; fails when it rejects nothing. */
async function failed(f: Promise<unknown>): Promise<string> {
  try {
    await f;
  } catch (e) {
    return (e as Error).message;
  }
  throw new Error(`${f} rejected nothing`);
}

test("toBeNull, toBeUndefined and toBeDefined tell null, undefined and a value apart", () => {
  expect(null).toBeNull();
  expect(undefined).not.toBeNull();
  expect(undefined).toBeUndefined();
  expect(null).not.toBeUndefined();
  expect(null).toBeDefined();
  expect(undefined).not.toBeDefined();
  expect(0).toBeDefined();
  expect(thrown(() => expect(undefined).toBeNull())).toBe("expected undefined to be null");
  expect(thrown(() => expect(null).toBeUndefined())).toBe("expected null to be undefined");
  expect(thrown(() => expect(null).not.toBeDefined())).toBe("expected null not to be defined");
});

test("toMatchObject checks the object's keys deep, and arrays element by element", () => {
  const song = { id: "x", name: "La 2x4", tags: ["tango"], album: { title: "A", year: "2001" } };
  // The object may hold more keys than the expected one; an array matches element by element, all of them.
  expect(song).toMatchObject({ id: "x", tags: ["tango"], album: { year: "2001" } });
  expect({ songs: [song] }).toMatchObject({ songs: [{ name: "La 2x4" }] });
  expect(song).not.toMatchObject({ id: "y" });
  expect({ id: "x" }).not.toMatchObject({ tags: [] });
  expect({ tags: ["tango"] }).not.toMatchObject({ tags: [] });
});

test("toMatchObject takes a key the object has as undefined, and a Date, a Map, a Set and an Error by class", () => {
  expect({ a: undefined }).toMatchObject({ a: undefined });
  expect({}).not.toMatchObject({ a: undefined });
  const when = new Date(5);
  expect({ when, tags: new Set(["x"]), ids: new Map([["a", 1]]) })
    .toMatchObject({ when: new Date(5), tags: new Set(["x"]), ids: new Map([["a", 1]]) });
  // Another time of the same day, or its string, is not the Date.
  expect({ when }).not.toMatchObject({ when: new Date(6) });
  expect({ when }).not.toMatchObject({ when: "1970-01-01T00:00:00.005Z" });
  expect({ when }).not.toMatchObject({ when: {} });
  expect({ tags: new Set(["x"]) }).not.toMatchObject({ tags: ["x"] });
  expect({ tags: new Set(["x"]) }).not.toMatchObject({ tags: {} });
  expect({ ids: new Map([["a", 1]]) }).not.toMatchObject({ ids: {} });
  expect([1, 2]).not.toMatchObject({ 0: 1 });
  expect({ a: undefined }).not.toEqual({ b: undefined });
  // An error's name is its own, as an error's is.
  expect(new TypeError("x")).toMatchObject({ name: "TypeError", message: "x" });
  expect(1).not.toMatchObject({ a: 1 });
  // The message is NSH's, and so is the refusal of an expected value that is not an object.
  expect(thrown(() => expect({ a: 1 }).toMatchObject({ a: 2 }))).toBe('expected {"a":1} to match object {"a":2}');
  expect(thrown(() => expect({ a: 1 }).toMatchObject("a")))
    .toBe('`toMatchObject` takes an object of the properties to match, not "a"');
});

test("rejects.toMatchObject and resolves.toMatchObject check what the promise gave", async () => {
  const refused = () => Promise.reject(Object.assign(new Error("no route"), { code: "ERR" }));
  await expect(refused()).rejects.toMatchObject({ name: "Error", message: "no route", code: "ERR" });
  await expect(refused()).rejects.not.toMatchObject({ code: "other" });
  await expect(Promise.resolve({ id: 1, extra: true })).resolves.toMatchObject({ id: 1 });
  await expect(Promise.resolve({ id: 1 })).resolves.not.toMatchObject({ id: 2 });
  expect(await failed(expect(refused()).rejects.toMatchObject({ code: "other" }))).toBe(
    'expected the promise to reject with a value matching {"code":"other"}; it rejected with Error("no route")');
  expect(await failed(expect(refused()).rejects.not.toMatchObject({ code: "ERR" }))).toBe(
    'expected the promise not to reject with a value matching {"code":"ERR"}; it rejected with Error("no route")');
  expect(await failed(expect(Promise.resolve(1)).rejects.toMatchObject({ id: 1 }))).toBe(
    'expected the promise to reject with a value matching {"id":1}; it resolved');
  expect(await failed(expect(Promise.resolve(1)).rejects.not.toMatchObject({ id: 1 }))).toBe(
    'expected the promise not to reject with a value matching {"id":1}; it resolved');
  expect(await failed(expect(Promise.resolve({ id: 1 })).resolves.toMatchObject({ id: 2 })))
    .toBe('expected {"id":1} to match object {"id":2}');
  expect(await failed(expect(refused()).resolves.toMatchObject({ id: 1 })))
    .toBe('expected the promise to resolve; it rejected with Error("no route")');
});

test("a Set's and a Map's entries match as subsets, one to one (NSH's values.rs:576)", () => {
  // The entries are subsets: { a: 1 } matches { a: 1, b: 2 }.
  expect({ s: new Set([{ a: 1, b: 2 }]) }).toMatchObject({ s: new Set([{ a: 1 }]) });
  expect({ m: new Map([[{ a: 1, b: 2 }, 1]]) }).toMatchObject({ m: new Map([[{ a: 1 }, 1]]) });
  // NSH's own cases, a pairing a greedy match would spoil.
  expect({ s: new Set([{ a: 1, b: 1 }, { a: 1, b: 2 }]) }).not.toMatchObject({
    s: new Set([{ a: 1 }, { a: 1, b: 3 }]),
  });
  expect({ s: new Set([{ a: 1 }, { a: 1 }]) }).not.toMatchObject({ s: new Set([{ a: 1 }, { a: 1, b: 2 }]) });
  expect({ s: new Set([{ a: 1, b: 2 }, { a: 1 }]) }).toMatchObject({ s: new Set([{ a: 1 }, { a: 1, b: 2 }]) });
  expect({ m: new Map([[{ a: 1, b: 2 }, 1], [{ a: 1 }, 1]]) }).toMatchObject({
    m: new Map([[{ a: 1 }, 1], [{ a: 1, b: 2 }, 1]]),
  });
});

test("a plain object matches a plain object only: an array, a Date, a Map, a Set and a typed array are not ones", () => {
  expect({ bytes: new Uint8Array([1]) }).not.toMatchObject({ bytes: { 0: 1 } });
  expect(new Uint8Array([1])).not.toMatchObject({ 0: 1 });
  expect({ when: new Date(5) }).not.toMatchObject({ when: {} });
  expect({ tags: new Set(["x"]) }).not.toMatchObject({ tags: {} });
  expect({ ids: new Map([["a", 1]]) }).not.toMatchObject({ ids: {} });
  expect([1, 2]).not.toMatchObject({ 0: 1 });
});

test("toEqual and toMatchObject compare values that hold themselves", () => {
  const a: any = { id: 1 }, b: any = { id: 1 };
  a.self = a;
  b.self = b;
  expect(a).toEqual(b);
  expect(a).toMatchObject(b);
  const c: any = { id: 1 }, d: any = { id: 2 };
  c.self = c;
  d.self = d;
  expect(c).not.toEqual(d);
  expect(c).not.toMatchObject(d);
});

test("toEqual and toMatchObject tell an error's name apart", () => {
  expect(new TypeError("x")).not.toEqual(new Error("x"));
  expect(new TypeError("x")).not.toMatchObject(new Error("x"));
});

test("toEqual and toMatchObject compare an error that holds itself", () => {
  const a: any = new Error("x"), b: any = new Error("x");
  a.self = a;
  b.self = b;
  expect(a).toEqual(b);
  expect(a).toMatchObject(b);
});

test("toEqual compares an ArrayBuffer and a DataView by their bytes", () => {
  expect(new Uint8Array([1, 2]).buffer).toEqual(new Uint8Array([1, 2]).buffer);
  expect(new Uint8Array([1, 2]).buffer).not.toEqual(new Uint8Array([1, 3]).buffer);
  expect(new DataView(new Uint8Array([1, 2]).buffer)).toEqual(new DataView(new Uint8Array([1, 2]).buffer));
  expect(new DataView(new Uint8Array([1, 2]).buffer)).not.toEqual(new DataView(new Uint8Array([1, 3]).buffer));
  // A view compares the bytes it shows, not its whole buffer.
  expect(new DataView(new Uint8Array([9, 1, 2, 9]).buffer, 1, 2)).toEqual(new DataView(new Uint8Array([1, 2]).buffer));
  expect(new DataView(new Uint8Array([9, 1, 2, 9]).buffer, 1, 2)).not.toEqual(new DataView(new Uint8Array([9, 1]).buffer));
});

test("a Set and a Map match as many entries as they have, a subset of them or not", () => {
  expect({ s: new Set([1, 2]) }).not.toMatchObject({ s: new Set([1]) });
  expect({ m: new Map([[1, 1], [2, 2]]) }).not.toMatchObject({ m: new Map([[1, 1]]) });
});
