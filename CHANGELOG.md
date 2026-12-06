# Changelog

All notable changes to this package are documented in this file. The format
follows Keep a Changelog, and the project uses semantic versioning.

## [0.3.0] - 2026-12-06

### Added

- `localize diff` reports every translation that a workbook would add, change
  or delete. It supports the JSON store and the PostgreSQL adapter, prints
  text or JSON, rejects a stale revision or a mismatched key/locale set, and
  exits with code 1 when the workbook differs.
- `localize stats` reports per-locale coverage: total keys, translated keys,
  missing keys, missing required keys and a complete flag. Text and JSON
  output are available.
- `store.Compare` and `store.Coverage` expose both reports to embedders.

## [0.2.0] - 2026-10-13

### Added

- `postgres` adapter for the shop localization schema: `Open`, `Export`,
  `Apply`, and a `Store` that implements the `store.Store` interface. It reads
  all locales and keys, including product variant translations, and applies a
  workbook in one serializable, revision-checked transaction. A stale
  revision wraps `store.ErrStale`; dry runs and failures roll back cleanly; an
  unchanged workbook is an idempotent no-op that keeps the revision.
- `localize export --database-url URL` and
  `localize import --database-url URL`; when the flag is absent, the
  file-based commands are unchanged.
- Integration tests for the adapter, gated by
  `LOCALIZE_TEST_DATABASE_URL`.
