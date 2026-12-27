# Changelog

## [0.1.0] - 2026-12-27

Initial public release, published 2026-12-27.

Repository created: 2026-08-02. First commit committer date: 2026-05-27, which predates repository creation and is labelled here for honesty, not as the release date.

### Added

- Structured JSON access log middleware in Go: ResponseWriter wrapper capturing status and size, eight log fields, latency in milliseconds
- One unit test covering the 201 happy path
- Professional README and community files, with verified limitations including the standard logger prefix, double WriteHeader status overwrite, hidden optional interfaces, and raw query string logging
