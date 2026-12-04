# Changelog fragments

A pull request with a change users can see records it here, in a file of its own, instead of in `CHANGELOG.md`, so pull requests do not conflict over it. Name the file after the change in kebab case, such as the branch's name (`keep-caret-after-paste.md`), and put each one-clause bullet, with its reference, under the Keep a Changelog type it is:

```markdown
### Fixed

- Keep the caret after a paste on Linux (#12 by @you).
```

The types are `Added`, `Changed`, `Deprecated`, `Removed`, `Fixed` and `Security`; a fragment may hold several, and each bullet stays on one line. A change that makes apps edit their code, `nsgo.yaml` or commands to keep building or behaving as before starts with `Breaking:` and says how to update.

To release `X.Y.Z`, move the fragments' bullets into a `## X.Y.Z` section at the top of `CHANGELOG.md`, grouped under their types, opened by a `### Breaking changes` list of the `Breaking:` bullets with how to update, delete the fragments, merge that, and tag `vX.Y.Z` on the merged commit once CI passed. Once the GitHub Release is published with the section as its notes, remove the section from `CHANGELOG.md`.
