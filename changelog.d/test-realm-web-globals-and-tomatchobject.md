### Added

- Give a test file's realm the web APIs' globals the app's has (URL, URLSearchParams, TextEncoder), with `fetch` rejecting with a `TypeError` (#62 by @carvalab).
- Add `toMatchObject`, `rejects.toMatchObject`, and `resolves.toMatchObject` to `nsgo/test` (#62 by @carvalab).
