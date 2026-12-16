### Changed

- A native app makes the web APIs (`fetch`, `URL`, `Blob` and the rest) on its first read of one, not at start, so an app that uses none compiles and runs no `web.js` and holds none of its classes (by @carvalab).
