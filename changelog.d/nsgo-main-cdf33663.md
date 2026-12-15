### Fixed

- Build against NSGo main at cdf33663: `onCaretMove` reads `core.CaretEvent`'s `Frame` and `Page`, and a style's `currentColor` and `color-mix()` expressions go to `core.Style.DeferredColors`. (#69 by @carvalab)

### Added

- Register `ListRow` and `Masonry` of `nsgo/ui`. (#69 by @carvalab)
- Add `ui.SidebarItem`'s optional `leadingWidth`. (#69 by @carvalab)

### Removed

- Breaking: `Button` and `AlertAction` in `nsgo/ui` take no `color` prop; choose `variant` or set the subtree's theme accent. (#69 by @carvalab)

### Changed

- Draw text on iPhone at the font sizes the app sets, without the 17/13 scaling of earlier NSGo. (#69 by @carvalab)
