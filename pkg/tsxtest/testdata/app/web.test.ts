// A test file's realm has the web APIs' globals, as the app's has them: a suite checks what its app's pure code
// builds with them (URL among them) without opening the app, and its requests fail as a test app's do.
import { expect, test } from "nsgo/test";

test("URL resolves against a base, as the app's does", () => {
  const url = new URL("../touch.png?x=1&y=2", "https://radio.com.ar/inicio/");
  expect(url.href).toBe("https://radio.com.ar/touch.png?x=1&y=2");
  expect(url.protocol).toBe("https:");
  expect(url.hostname).toBe("radio.com.ar");
  url.protocol = "http:";
  expect(url.href.startsWith("http://radio.com.ar/touch.png")).toBe(true);
  expect(new URL("/icon.png", "https://fm.com.ar/a/b").pathname).toBe("/icon.png");
  expect(URL.canParse("no es una url")).toBe(false);
});

test("URLSearchParams and TextEncoder are there too", () => {
  const params = new URLSearchParams("a=1&b=2");
  expect(params.get("b")).toBe("2");
  params.set("c", "3 4");
  expect(params.toString()).toBe("a=1&b=2&c=3+4");
  expect(new TextDecoder().decode(new TextEncoder().encode("ñ"))).toBe("ñ");
});

test("fetch fails, as a test app's request with no route", async () => {
  // Not pending: a suite that awaits a request ends, and reads why it failed.
  const failure = await fetch("https://radio.com.ar/x").then((r) => r.status, (e: Error) => e);
  expect(failure instanceof TypeError).toBe(true);
  expect((failure as Error).message).toBe("nsgo/test: a test file's realm has no network: GET https://radio.com.ar/x");
  expect(await fetch("data:text/plain,hi").then(() => false, () => true)).toBe(true);
});

test("performance.now measures realm elapsed time and atob/btoa follow web.js", () => {
  expect(performance.now()).toBeGreaterThanOrEqual(0);
  expect(performance.now()).toBeLessThan(60000);
  expect(performance.timeOrigin).toBeGreaterThan(0);
  expect(atob(btoa("hello"))).toBe("hello");
  let err: unknown;
  try {
    btoa("€");
  } catch (e) {
    err = e;
  }
  expect(err instanceof DOMException).toBe(true);
  expect((err as DOMException).name).toBe("InvalidCharacterError");
});
