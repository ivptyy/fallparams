# Changelog

Local changes on top of upstream fallparams v1.0.12 (commit `27e0adc`).
These changes are not part of any upstream release.

## v1.0.12 + local fixes — 2026-12-24

Replaces the 2026-12-18 build, which only stopped the update-check panic.

### Fixed: crashes

- `ShowBanner` no longer panics when the update check finds no release name
  ([issue #9](https://github.com/ImAyrix/fallparams/issues/9)). Previously
  every run without `-duc` or `-silent` crashed with
  `index out of range [1] with length 0`.
- A URL list (`-u file`) with CRLF line endings or a malformed line no longer
  crashes with a nil pointer dereference. Such lines are trimmed or skipped.
- A header without a colon (`-H NoColon`) no longer crashes; it is rejected
  with an error message, as is a header with an invalid name.
- An invalid HTTP method (`-X`) no longer crashes; it is rejected with an
  error message.
- An empty raw-request file (`-r`) no longer crashes; it is reported.
- Offline mode (`-dir`) no longer crashes when the directory cannot be read.

### Fixed: wrong results

- Header values containing a colon were cut at the colon, so
  `Origin: https://a.example` was sent as `Origin: https`. Headers are now
  split at the first colon only. This also applies to headers taken from a
  raw-request file and to headless mode.
- A custom `Host` header was silently ignored. It is now sent.
- With several threads in crawl mode and `-silent`, a few result lines per run
  were written to the null device instead of stdout. Results are now always
  printed.
- Crawl mode collected parameters from many goroutines without locking, and
  the HTTP transport was reconfigured on every request while other requests
  were in flight. Both data races are gone.

### Fixed: one bad input ended the whole run

- A response cut off mid-body is scanned as far as it was received.
- In headless mode, a page that fails to load is reported and skipped, and a
  page that never finishes loading is abandoned after 60 seconds.
- In offline mode, an unreadable file or subdirectory is reported and skipped,
  and a file whose name is not a valid URL (for example `100%_done.txt`) is
  processed normally.

### Changed: update check

- The latest version is now read from the redirect GitHub sends for
  `/releases/latest`. The previous check scraped the repository page, which no
  longer contains the release name.
- The check has a 10 second timeout and can no longer stop the scan. If it
  fails, one line is printed (`Update check skipped: <reason>`) and the scan
  continues.
- Versions are compared numerically. The banner reads
  `Installed fallparams is the latest version` or
  `Installed fallparams is an outdated version (latest: vX.Y.Z)`.

### Changed: less noise

- Headless mode no longer prints `ERROR: could not unmarshal event: ...` for
  browser events the bundled chromedp version cannot decode.

### Known limitations (unchanged upstream behaviour)

- The update check does not go through the `-x` proxy. Pass `-duc` if no
  direct connection to github.com should be made.
- A raw request (`-r`) is always sent over plain `http://`.
- A request that fails in normal mode (DNS error, refused connection,
  timeout) is skipped without a message.

### Tests

- Unit tests added for URL-list cleaning, header parsing, query-string keys,
  release-tag parsing and version comparison. Run with `go test ./...`.

### Build

- Binary: `fallparams` in the repository root, linux/amd64, Go 1.23.4,
  cgo enabled.
- SHA-256: `d91186f8b229d0eedbb1c95fd4d92ef748d49c46c361a5d3d9ce5dad56ce5402`
- `go.mod` and `go.sum` are unchanged. The `VERSION` constant is still
  `1.0.12`.
