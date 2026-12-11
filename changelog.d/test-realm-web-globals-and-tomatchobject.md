### Added

- Give a test file's realm the web APIs' globals the app's has (URL, URLSearchParams, TextEncoder), so a suite can check pure code that uses them without opening the app.
- Add `toMatchObject` to `nsgo/test`, which matches the expected object's keys deep, an array element by element, and names the key that differs.
