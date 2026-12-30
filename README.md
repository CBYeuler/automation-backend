# automation-backend



> High-performance Go backend for orchestrating and managing Python-based automation and simulation tasks.

##  Status Badges


<img width="1920" height="982" alt="Screenshot from 2025-11-21 14-38-48" src="https://github.com/user-attachments/assets/a328023a-6c2d-4dc7-b54e-58462ee90847" />

| Build/Test | Coverage | Go Version |
| :---: | :---: | :---: |
| [![Build Status](https://img.shields.io/badge/build-passing-brightgreen)](https://github.com/CBYeuler/automation-backend/actions) | [![Coverage](https://img.shields.io/badge/coverage-85%25-yellowgreen)](YOUR_COVERAGE_REPORT_LINK) | [![Go Version](https://img.shields.io/badge/Go-1.21+-blue)](https://go.dev/) |

##  GitHub Topics/Tags

`Go`, `Gin`, `Gorm`, `Python`, `Simulation`, `REST-API`, `Automation`

##  Project Overview

### What is this project?

This project, `automation-backend`, is a high-performance orchestration system designed to manage and execute complex automation and simulation workflows. It functions as a robust **REST-API** gateway, enabling external systems (like web frontends or scheduling services) to trigger, monitor, and retrieve results from computationally intensive tasks.

### Where can it be used?

It is ideally suited for:
* **Continuous Integration/Deployment (CI/CD):** Running automated performance, load, or functional tests as part of a pipeline.
* **Financial Modeling/Scientific Computing:** Managing batches of complex simulations where coordination and data logging are critical.
* **Digital Twin Systems:** Orchestrating simulations that model real-world processes or physical infrastructure.

### What problem does it solve?

The primary problem it solves is the need for a reliable, scalable, and concurrent platform to run long-running, resource-heavy automation or simulation tasks. This backend provides essential services like state persistence, request queuing, concurrent task handling, and standardized result reporting, ensuring stability and continuous operation without manual oversight.

## Tech & Design Decisions

### Why Go for concurrency?

Go was selected specifically for its superior **concurrency model** using goroutines. This is vital for a backend that must handle many simultaneous incoming requests, efficiently manage long-running background tasks, and maintain high throughput without heavy system resource consumption. Gin provides a fast API framework, and Gorm handles reliable, structured database interaction and state persistence.

### Why Python for the CLI?

The simulation engine runs in Go alongside the API. Python provides command-line tools for inspecting simulation statistics and resetting machine errors through the shared SQLite database.

## Installation

### Prerequisites

- Go 1.23 or later (see `backend/go.mod`).
- Python 3.10 or later for the documented test setup.
- A C compiler (GCC or Clang) with CGO enabled for Go's SQLite driver.

SQLite uses `data/automation.db`; no separate database server is required.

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
press Ctrl+C to stop the server. Stored machines remain in SQLite between runs.
Start the server once before using the Python CLI so the database schema exists.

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

Updates preserve simulation counters and timestamps. The current simulator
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

Malformed JSON, missing required names, and invalid numeric IDs return 400.
Reading a missing machine returns 404. The current handlers return 500 for a
duplicate name, database failures during create/list/update/delete, or an
update to a missing machine. Error responses contain an `error` message.

## Tests

Run the Go unit and integration tests from `backend`:

```bash
cd backend
go test ./...
```

SQLite's Go driver requires CGO and a C compiler (GCC or Clang). On Windows,
ensure the compiler is on PATH and set `CGO_ENABLED=1` before running Go tests.

Run Python tests from the repository root:

```bash
python -m pip install -r requirements-test.txt
python -m pytest -q
```

Pytest also runs the doctest examples documenting CLI output in
`scripts/cli/test_cli_integration.py`. Integration tests use temporary SQLite
files and never modify `data/automation.db`.

Coverage includes service-to-database CRUD and validation, HTTP handlers with
both fake dependencies and a real service/repository/database stack, simulation
cycles with unit fakes and SQLite, and CLI reads and persisted error resets.
Simulator tests control cycle timing and error decisions so they run without
random sleeps. Existing repository integration tests are retained unchanged.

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



