"""CLI integration tests use an isolated file-backed SQLite database.

These executable examples document the exact output and verify a reset from
a fresh connection. No queries or commits are mocked.

>>> with cli_database() as (runner, sessions):
...     result = runner.invoke(cli, ['stats', '--id', '1'])
...     print(result.output, end='')
--- Machine Statistics: Press (ID: 1) ---
Current Status: Error
Total Simulated Runs: 42
Last Run Time: 2026-01-02 03:04:05
Configuration: {"cycles": 100}

>>> with cli_database() as (runner, sessions):
...     print(runner.invoke(cli, ['reset-error', '--id', '1']).output, end='')
...     with sessions() as db:
...         print(db.get(Machine, 1).status)
Success: Machine 1 'Press' status reset to 'Idle'.
Idle

>>> with cli_database() as (runner, sessions):
...     print(runner.invoke(cli, ['stats', '--id', '99']).output, end='')
Error: Machine with ID 99 not found.
"""

from contextlib import contextmanager
from datetime import datetime
from importlib import import_module
from pathlib import Path
from tempfile import TemporaryDirectory
from unittest.mock import patch

import pytest
from click.testing import CliRunner
from sqlalchemy import create_engine
from sqlalchemy.orm import sessionmaker

from .cli import cli
from .database import Base
from .models import Machine


@contextmanager
def cli_database():
    """Replace only the session factory; all SQL uses real temporary SQLite."""
    with TemporaryDirectory() as directory:
        engine = create_engine('sqlite:///' + (Path(directory) / 'test.db').as_posix())
        sessions = sessionmaker(bind=engine)
        try:
            Base.metadata.create_all(engine)
            with sessions.begin() as db:
                db.add(Machine(id=1, name='Press', status='Error', simulated_runs=42,
                               last_simulated=datetime(2026, 1, 2, 3, 4, 5),
                               config_json='{"cycles": 100}'))
                db.add(Machine(id=2, name='Other', status='Running', simulated_runs=7))
            module = import_module('.cli', __package__)
            with patch.object(module, 'SessionLocal', sessions):
                yield CliRunner(), sessions
        finally:
            engine.dispose()


@pytest.fixture
def database_cli():
    with cli_database() as database:
        yield database


def test_stats_reads_database_without_modifying_it(database_cli):
    runner, sessions = database_cli
    result = runner.invoke(cli, ['stats', '--id', '1'])
    assert result.exit_code == 0, result.exception
    assert 'Current Status: Error' in result.output
    assert 'Total Simulated Runs: 42' in result.output
    assert 'Configuration: {"cycles": 100}' in result.output
    with sessions() as db:
        machine = db.get(Machine, 1)
        assert machine.status == 'Error'
        assert machine.simulated_runs == 42


def test_reset_persists_and_preserves_statistics(database_cli):
    runner, sessions = database_cli
    result = runner.invoke(cli, ['reset-error', '--id', '1'])
    assert result.exit_code == 0, result.exception
    assert result.output == "Success: Machine 1 'Press' status reset to 'Idle'.\n"
    with sessions() as db:
        machine = db.get(Machine, 1)
        assert machine.status == 'Idle'
        assert machine.simulated_runs == 42
        assert machine.last_simulated == datetime(2026, 1, 2, 3, 4, 5)
        assert machine.config_json == '{"cycles": 100}'
        assert db.get(Machine, 2).status == 'Running'
    stats = runner.invoke(cli, ['stats', '--id', '1'])
    assert stats.exit_code == 0
    assert 'Current Status: Idle' in stats.output
    again = runner.invoke(cli, ['reset-error', '--id', '1'])
    assert again.exit_code == 0
    assert again.output == "Machine 1 is currently 'Idle'. No error reset needed.\n"


@pytest.mark.parametrize('command', ['stats', 'reset-error'])
def test_missing_machine_leaves_database_unchanged(database_cli, command):
    runner, sessions = database_cli
    result = runner.invoke(cli, [command, '--id', '99'])
    assert result.exit_code == 0
    assert result.output == 'Error: Machine with ID 99 not found.\n'
    with sessions() as db:
        assert db.query(Machine).count() == 2
        assert db.get(Machine, 1).status == 'Error'


def test_reset_does_not_change_healthy_machine(database_cli):
    runner, sessions = database_cli
    result = runner.invoke(cli, ['reset-error', '--id', '2'])
    assert result.exit_code == 0
    assert result.output == "Machine 2 is currently 'Running'. No error reset needed.\n"
    with sessions() as db:
        assert db.get(Machine, 2).status == 'Running'
        assert db.get(Machine, 2).simulated_runs == 7


@pytest.mark.parametrize('arguments', [['stats'], ['reset-error'], ['stats', '--id', 'bad']])
def test_cli_rejects_invalid_arguments(database_cli, arguments):
    runner, _ = database_cli
    result = runner.invoke(cli, arguments)
    assert result.exit_code == 2
    assert 'Error:' in result.output
