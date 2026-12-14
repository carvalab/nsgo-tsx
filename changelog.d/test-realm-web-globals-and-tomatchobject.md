### Added

- Give a test file's realm the web APIs' globals the app's has (URL, URLSearchParams, TextEncoder, Intl), with `fetch` failing every request but a `data:` URL (#62 by @carvalab).
- Add `toMatchObject`, `rejects.toMatchObject`, `resolves.toMatchObject` and their `not`, to `nsgo/test` (#62 by @carvalab).

### Changed

- `Breaking:` A test file's realm defines `fetch`, `URL`, `URLSearchParams` and `Intl`, so code that reads `typeof fetch` to tell whether it has a network takes the other branch; its requests fail with a `TypeError`.
- `Breaking:` `toEqual` needs the same class on both sides: two `Date`s at different times, two `Map`s or `Set`s with different entries and two `Error`s with different names or messages no longer pass. Compare the time, the entries or the message instead.
- `Breaking:` `atob` and `btoa` throw a `DOMException` (`InvalidCharacterError`) for a character outside Latin-1, as the web's do, where they threw a `TypeError`. Catch `DOMException` instead.
