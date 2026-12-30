# Changelog

## Unreleased

### Database migrations

- Replaced GORM AutoMigrate with versioned SQLite migrations through golang-migrate.
  The executable embeds the SQL and applies pending changes before startup.
- Added standalone upgrade, single-step rollback and version commands. Failed
  migrations block startup until the database is recovered.
- **Schema 1** creates the machine table or adopts an existing GORM database
  without replacing records. Rollback stops here to protect machine data.
- **Schema 2** indexes status for machines that have not been soft-deleted.
  Rolling back removes only this index.

### Machine CRUD and simulation (#2)

- Added request and response DTOs and validation for Offline, Idle, Running and Error.
- Duplicate machine names return HTTP 409. Updates to missing machines return HTTP 404.
- Propagated cancellation through database operations and separated API writes
  from atomic simulator updates to preserve counters and status changes.
