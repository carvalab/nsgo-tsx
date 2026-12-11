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
  // The object may hold more keys than the expected one; an array matches element by element.
  expect(song).toMatchObject({ id: "x", tags: ["tango"], album: { year: "2001" } });
  expect({ songs: [song] }).toMatchObject({ songs: [{ name: "La 2x4" }] });
  expect(song).not.toMatchObject({ id: "y" });
  expect({ id: "x" }).not.toMatchObject({ tags: [] });
  // The message names the key that differs, the array's index included.
  expect(thrown(() => expect(song).toMatchObject({ album: { year: "2002" } }))).toContain("album.year differs");
  expect(thrown(() => expect(song).toMatchObject({ tags: ["tango", "rock"] }))).toContain("tags differs");
  expect(thrown(() => expect(song).toMatchObject({ tags: ["rock"] }))).toContain("tags[0] differs");
});
