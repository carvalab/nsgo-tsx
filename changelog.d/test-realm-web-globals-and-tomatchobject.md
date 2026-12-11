### Added

- Give a test file's realm the web APIs' globals the app's has (URL, URLSearchParams, TextEncoder), so a suite can check pure code that uses them without opening the app. Its requests fail, as a test app's request with no route: `fetch` rejects with a `TypeError`.
- Add `toMatchObject` to `nsgo/test`, with `rejects.toMatchObject` and `resolves.toMatchObject`: it matches the expected object's keys deep, an array item by item, all of them, a key the value holds as `undefined`, and a `Date`, a `Map`, a `Set` and an `Error` one of their own class.
