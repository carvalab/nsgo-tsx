### Changed

- An `<Each>` renders its first 32 rows at once and leaves each later row as a one-view placeholder that the core builds when culling brings it near the viewport, as NSH does (#72 by @carvalab).
