### Added

- `FileDialog` (`openFile`, `openFiles`, `openFolder`, `openFolders`, `saveFile`), `openPath` and `revealPath` in `nsgo/desktop`, on macOS, Windows and Linux (#88, #104 by @carvalab).

### Security

- A sandboxed bundle's function that the host calls stays held to the bundle's capabilities for the clipboard, pickers, `fetch` and the other services the runtime checks (#104).
