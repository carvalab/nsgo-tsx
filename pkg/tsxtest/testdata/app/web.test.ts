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
  // A data: URL needs no network, and is answered, as NSH answers one locally.
  expect(await fetch("data:text/plain,hi").then((r) => r.text(), () => "failed")).toBe("hi");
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

test("Intl is there, as it is in the app", () => {
  // intl.js defines it in both realms: the engine has no Intl of its own.
  expect(new Intl.NumberFormat("en-US").format(1234.5)).toBe("1,234.5");
  expect((1234.5).toLocaleString("de-DE")).toBe("1.234,5");
  expect(new Intl.DateTimeFormat("en-US", { timeZone: "UTC" }).format(new Date(0))).toBe("1/1/1970, 12:00:00 AM");
});

test("Intl takes no locale, and reads the realm's own", () => {
  expect(new Intl.NumberFormat().format(1234.5)).toBe("1,234.5");
  expect((1.5).toLocaleString()).toBe("1.5");
  expect(Intl.getCanonicalLocales("en-us")[0]).toBe("en-US");
  expect(new Intl.PluralRules().select(2)).toBe("other");
});

test("a data: URL that is not one says so", async () => {
  const failure = await fetch("data:no-comma").then((r) => r.status, (e: Error) => e.message);
  expect(failure).toBe("nsgo/test: fetch: invalid data: URL");
});
