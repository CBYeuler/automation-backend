
# automation-backend

<img width="1907" height="923" alt="Screenshot from 2026-12-30 15-53-22" src="https://github.com/user-attachments/assets/cafe7cfc-4508-4ae4-966d-2bb118022ea7" />

<img width="1907" height="923" alt="Screenshot from 2026-12-30 15-53-36" src="https://github.com/user-attachments/assets/2159b946-cbe1-4b5b-a8ed-978c10b784d9" />


[![CI](https://github.com/CBYeuler/automation-backend/actions/workflows/ci.yml/badge.svg)](https://github.com/CBYeuler/automation-backend/actions/workflows/ci.yml)

The Go API manages machines in SQLite. A background monitor starts a worker
for each eligible machine. The Python CLI reads statistics and resets errors
in the same database. The [machine control terminal](#machine-control-terminal)
monitors and manages machines over the REST API.

## Installation

### Prerequisites

- Go 1.23 or later (see `backend/go.mod`).
- Python 3.10 or later for the documented test setup.
- A C compiler (GCC or Clang) with CGO enabled for Go's SQLite driver.

SQLite stores local state in `data/automation.db`. Git ignores this file and
its SQLite sidecars. Fresh checkouts include the empty `data/` directory.
If you are upgrading from a branch that tracks the database, stop all writers
and back up the file outside the repository before switching branches or
pulling this change. Git can remove a previously tracked file during checkout.

### Set up the project

```bash
git clone https://github.com/CBYeuler/automation-backend.git
cd automation-backend
python -m venv .venv
```

Activate the environment in PowerShell with `.\.venv\Scripts\Activate.ps1`,
or in Bash with `source .venv/bin/activate`. Then install dependencies:

```bash
python -m pip install -r requirements-test.txt
cd backend
go mod download
```

On Windows, ensure your C compiler is on PATH and run
`$env:CGO_ENABLED = "1"` in PowerShell. On Bash, use `export CGO_ENABLED=1`.

## User manual

### Start the API and simulator

Run from the `backend` directory so the server finds `../data/automation.db`:

```bash
go run .
```

Startup creates or migrates the machine table and starts both the API on
`http://localhost:8080` and the simulation monitor. Keep this terminal open;
press Ctrl+C to stop the server. SIGINT and SIGTERM stop the monitor and its
workers and close the HTTP listener. Active HTTP requests have up to 10 seconds
to finish before connections are forced closed. The server waits for simulator
workers before closing SQLite. Send signals directly to the compiled executable
when running under a process manager.
Start the server once before using the Python CLI so the database schema exists.

### Machine control terminal

The standalone Go client in [tui](tui/) uses Bubble Tea, Bubbles and Lip Gloss.
It connects over HTTP and requires no database access, C compiler or Python
installation. Start the API first, then open a second terminal at the repository
root. Use a UTF-8 terminal with at least 68 columns and 18 rows. For the full
palette, enable true color or 256 colors and leave `NO_COLOR` unset.

**Linux**

```bash
cd tui
go build -o automation-tui .
./automation-tui
```

**Windows PowerShell**

```powershell
cd tui
go build -o automation-tui.exe .
.\automation-tui.exe
```

The default server is `http://localhost:8080`. To run directly from `tui/`
against another server, use `go run . -server http://127.0.0.1:8080`.
Supply the server root without `/api/v1`.

The terminal checks `/health` and refreshes the machine list every three
seconds. The header shows the last successful list sync in local time, total
machines, running machines and machines in the Error state. Inspection uses
the same live snapshot. If a refresh fails, the last list stays visible with a
stale-data warning. Requests time out after five seconds. Health reflects the
API's health endpoint, which does not check the database.

| Key | Action |
| --- | --- |
| ↑ / ↓, PgUp / PgDn, Home / End | Move through machines |
| / or Ctrl+F | Filter by name, ID or status. Enter keeps the filter and Esc clears it |
| Enter | Inspect a machine. Use ↑ / ↓ to scroll its configuration |
| F2 | Create a machine from the list |
| F3 / F4 | Edit or request deletion from the list or inspection screen |
| Tab / Shift+Tab | Move between name, status and configuration |
| ← / → or Space | Cycle the selected status |
| Enter or F2 in a form | Save the machine |
| Y / N | Confirm or cancel deletion |
| F5 | Open or close the theme menu on any screen |
| F6 | Refresh outside text search and the theme menu |
| Esc | Close a menu, discard a form, return to the list or cancel an active request |
| F10 or Ctrl+C | Cancel requests and exit the terminal, leaving the server running |

Click a row to select it or use the mouse wheel to move. Click the search
line or a form field to focus it. Clicking the status field cycles its value.
Deletion requires an explicit confirmation. Cancelling an HTTP write cannot
undo a change the server already accepted. Refresh before retrying.

Enter the configuration as a single line of JSON text, for example
`{"speed":3}`. A new machine defaults to Offline. Editing other fields leaves
the simulator's current status alone.

#### Terminal themes

<img width="1907" height="923" alt="Screenshot from 2026-12-30 15-53-36" src="https://github.com/user-attachments/assets/9af4edab-e7a0-4652-a52b-390aa81b7fb1" />
<img width="1907" height="923" alt="Screenshot from 2026-12-30 15-54-18" src="https://github.com/user-attachments/assets/36ed5dd4-ada6-47e9-80cc-e94ade5b11df" />
<img width="1907" height="923" alt="Screenshot from 2026-12-30 15-54-08" src="https://github.com/user-attachments/assets/7d381933-24ff-44a4-9bd1-23b6ee674634" />



Press **F5** on any screen or click **F5 THEME** in the top-right corner.
An asterisk marks the active theme. Click a theme to apply it, or use ↑ / ↓
and **Enter**. Press **Esc** to close the menu without changing the theme.

| Theme | Background | Text and highlights |
| --- | --- | --- |
| **IBM Green** (default) | Near-black | Green phosphor text with pale green highlights |
| **Amber CRT** | Dark brown-black | Amber text with warm yellow highlights |
| **DOS Blue** | Deep blue | Cyan text with white highlights |

Colors change immediately. The layout, selected machine, scroll position,
search filter and unsaved form edits stay in place.

The terminal saves your choice locally and restores it at the next launch.

- Linux uses `$XDG_CONFIG_HOME/automation-backend/theme`, normally
  `~/.config/automation-backend/theme`.
- Windows uses `%AppData%\automation-backend\theme`.

If all three themes look the same, check that your terminal supports color
and that the `NO_COLOR` environment variable is unset.

#### Terminal tests

From `tui/`, run `go test ./...` to test state transitions, rendering and HTTP
behavior against temporary local servers. Linux CI also runs `go test -race ./...`.

### SQLite migrations

The server applies pending SQL migrations before starting the API and simulator.
Run these commands from `backend` to manage the database without starting either
process. Stop other writers first and back up the database before upgrading.

```bash
go run . -migrate version
go run . -migrate up
go run . -migrate down
```

Use `-db /path/to/file.db` to override `../data/automation.db`. Version 0 means
no migration has run. Version 1 creates or adopts the existing GORM machines
table and cannot be rolled back. Each `down` removes one later migration.
Normal startup reapplies pending migrations.

The `schema_migrations` table records the version and dirty flag. Failed SQL
stops startup with a nonzero exit code. If `dirty=true`, inspect the reported
migration and the database before retrying. Restore a known-good backup and
correct the failure before running `up` again. The server never clears a dirty
flag automatically.

Add numbered SQL files under `backend/database/migrations` and include a
matching `.down.sql` for reversible changes. Keep released migrations unchanged.
Rebuild the binary to embed new SQL files. See the [changelog](CHANGELOG.md).

### Create and manage machines

The following examples use PowerShell in a second terminal. Set the API address
and verify the health endpoint:

```powershell
$base = "http://localhost:8080"
Invoke-RestMethod "$base/health"
```

The health response contains `status: OK`. Create a machine ready to simulate:

```powershell
$body = @{
    name = "Assembly Unit 1"
    status = "Idle"
    config_json = '{"cycles":100}'
} | ConvertTo-Json
$machine = Invoke-RestMethod -Method Post -Uri "$base/api/v1/machines" -ContentType "application/json" -Body $body
$id = $machine.ID
$machine
```

Use a unique, nonempty name. `config_json` is a string containing JSON.
The response includes the generated `ID`; use it for subsequent commands.
Omitting `status` defaults to `Offline`. Machines created as `Idle` or `Running`
are picked up by the monitor within about five seconds. Each simulation cycle
increments `simulated_runs` and updates `last_simulated`; cycles take one to
four seconds and have a 2% chance of setting `Error`. A later successful cycle
can recover the status to `Running`.

List all machines or inspect one:

```powershell
Invoke-RestMethod "$base/api/v1/machines"
Invoke-RestMethod "$base/api/v1/machines/$id"
```

Update a machine by supplying its name, status, and configuration together:

```powershell
$body = @{
    name = "Assembly Unit 1"
    status = "Running"
    config_json = '{"cycles":200}'
} | ConvertTo-Json
Invoke-RestMethod -Method Put -Uri "$base/api/v1/machines/$id" -ContentType "application/json" -Body $body
```

Updates preserve simulation counters and timestamps. Omitting `status` preserves
the current status. Omitting `config_json` clears the configuration. The current simulator
stores configuration but does not use `cycles` to limit its work.

### Inspect statistics and reset errors with Python

From the repository root, with your Python environment active:

```bash
python scripts/main.py --help
python scripts/main.py stats --id 1
python scripts/main.py reset-error --id 1
```

Replace `1` with the machine ID returned by the API. The CLI reads the same
`data/automation.db` directly, so the server does not need to remain running
for these commands after the schema has been created.

`stats` prints the name, status, total runs, last run time, and configuration.
`reset-error` changes an `Error` machine to `Idle` and commits the change. For
example, a machine named `Assembly Unit 1` with ID 1 produces:

```text
Success: Machine 1 'Assembly Unit 1' status reset to 'Idle'.
```

For other statuses, the command reports that no reset is needed. Both commands
print `Error: Machine with ID 99 not found.` when ID 99 does not exist.

### Delete a machine

In the PowerShell terminal where `$base` and `$id` were set:

```powershell
Invoke-RestMethod -Method Delete -Uri "$base/api/v1/machines/$id"
```

Successful deletion returns HTTP 204 with no body. The machine disappears from
API queries, and its simulation exits when it next checks the deleted record.

### HTTP endpoint reference

| Method | Path | Purpose | Success |
| :--- | :--- | :--- | :--- |
| GET | `/health` | Check server health | 200 |
| POST | `/api/v1/machines` | Create a machine | 201 |
| GET | `/api/v1/machines` | List machines | 200 |
| GET | `/api/v1/machines/:id` | Read a machine | 200 |
| PUT | `/api/v1/machines/:id` | Update name, status, and configuration | 200 |
| DELETE | `/api/v1/machines/:id` | Delete a machine | 204 |

Malformed JSON, missing names, invalid IDs and unsupported statuses return 400.
Valid statuses are `Offline`, `Idle`, `Running` and `Error`. Reading or updating
a missing machine returns 404. Duplicate names return 409 on create or update.
Unexpected database failures return 500. Errors include an `error` message.

## Tests

Run the Go unit and integration tests from `backend`:

```bash
cd backend
go vet ./...
go test -race -coverpkg=./... -covermode=atomic -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
go tool cover -html=coverage.out -o coverage.html
```

SQLite's Go driver requires CGO and a C compiler (GCC or Clang). On Windows,
ensure the compiler is on PATH and set `CGO_ENABLED=1` before running Go tests.

Run Python tests from the repository root:

```bash
python -m pip install -r requirements-test.txt
python -m pytest -q --cov=scripts/cli --cov-report=term-missing --cov-report=xml
```

Pytest also runs the doctest examples documenting CLI output in
`scripts/cli/test_cli_integration.py`. Integration tests use temporary SQLite
files and never modify `data/automation.db`.

Coverage includes service-to-database CRUD and validation, HTTP handlers with
both fake dependencies and a real service/repository/database stack, simulation
cycles with unit fakes and SQLite, and CLI reads and persisted error resets.
Simulator tests control cycle timing and error decisions so they run without
random sleeps. Shutdown tests cover worker cancellation, request draining and
forced connection closure.

GitHub Actions runs the backend, terminal and CLI suites on pushes and pull requests. Go data races fail
the backend job. The backend and Python jobs publish coverage in their summaries and attach
the Go profile and HTML report or Python XML report as downloadable artifacts.

## Makefile commands

Run these commands from `backend` if Make is installed:

| Command | Description |
| :---: | :---: |
| `make run` | Starts the Go API and simulation monitor. |
| `make test` | Runs all Go unit and integration tests. |

To run the application:
```bash
make run
```
### TODO List

- Implement a proper job queuing mechanism (e.g., integrating with Redis or Kafka).

- Dockerize the application for easier deployment and portability.

- Add OpenAPI/Swagger documentation for the REST API endpoints.


```text
MIT License

Copyright (c) 2025 CBYeuler
```
