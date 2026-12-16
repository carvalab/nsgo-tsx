### Changed

- Match an `<Each>`'s rows through a key map reused from one run to the next, set a kept row's item and index signals only when they changed, and keep the JS numbers of row indexes, as NSH's `each_run` does.
