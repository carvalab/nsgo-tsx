// A test file's realm has the web APIs' globals, as the app's has them: a suite checks what its app's pure code
// builds with them (URL among them) without opening the app.
import { expect, test } from "nsgo/test";

test("URL resolves against a base, as the app's does", () => {
  const url = new URL("../touch.png?x=1&amp;y=2", "https://radio.com.ar/inicio/");
  expect(url.href).toBe("https://radio.com.ar/touch.png?x=1&amp;y=2");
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
