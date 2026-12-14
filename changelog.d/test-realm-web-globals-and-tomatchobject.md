### Added

- Give a test file's realm the web APIs' globals the app's has (URL, URLSearchParams, TextEncoder), with `fetch` rejecting with a `TypeError` (#62 by @carvalab).
- Add `toMatchObject`, `rejects.toMatchObject`, and `resolves.toMatchObject` to `nsgo/test` (#62 by @carvalab).

### Changed

- `Breaking:` `toEqual` needs the same class on both sides: two `Date`s at different times, two `Map`s or `Set`s with different entries and two `Error`s with different names or messages no longer pass. Compare the time, the entries or the message instead.
- `Breaking:` `atob` and `btoa` throw a `DOMException` (`InvalidCharacterError`) for a character outside Latin-1, as the web's do, where they threw a `TypeError`. Catch `DOMException` instead.
