# Tech-Combine fork of ledongthuc/pdf

Recruit100 reads candidates' CVs with this library. This fork carries the
fixes we need until upstream ships them. The module path is unchanged, so
the backend uses it through a `replace` directive:

```
replace github.com/ledongthuc/pdf => github.com/Tech-Combine/pdf <pseudo-version>
```

## Branches

| Branch | Holds |
| --- | --- |
| `master` | Upstream, unchanged. Sync it with GitHub's "Sync fork". |
| `techcombine` | Upstream plus the patches below. Point the backend's `replace` at a commit here. |

To take a newer upstream: sync `master`, merge it into `techcombine`, run
`go test ./...`, and pin the backend to the new commit.

## Patches

| Commit | Fix | Upstream |
| --- | --- | --- |
| `eb5eb81` | Read `/ToUnicode` before `/Encoding`; apply `/BaseEncoding` under `/Differences`; a malformed CMap falls back instead of panicking. | [ledongthuc/pdf#61](https://github.com/ledongthuc/pdf/pull/61), open |
| `d357a58` | A code `/ToUnicode` does not list is read from `/Encoding`, only where that names a letter outright. | Asked for in the review of [#61](https://github.com/ledongthuc/pdf/pull/61) |
| `f8a98ad` | Honor `/ActualText` in marked content. | None yet |

The first and last fix CVs saved with Chrome's "Print to PDF", which embeds Type 3 fonts
and came back as symbols (RECRUIT-681).

## Retiring the fork

Once upstream ships both fixes, drop the `replace` from the backend's
`go.mod` and archive this repository.
