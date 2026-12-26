### Added

- Expose `BackHandler.onBackPress(listener, { ignoreEscape })`, `BackHandler.onForwardPress(listener)`, and `BackHandler.onSwipeNav(listener)` in `nsgo/mobile` (#99 by @rxliuli).
- Expose `text`, the trigger and the query, on a rich editor's `suggestion(key)` (#99 by @rxliuli).

### Changed

- Breaking: Replace `captureKeys`, `lastKey` and `keyCount` of a rich editor's `Mention` with `Mention({ onKey })`, which hears each key pressed while a mention is typed and returns true for those the app's list takes (#99 by @rxliuli).
