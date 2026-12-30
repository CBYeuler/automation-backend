package simulation

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/CBYeuler/automation-backend/backend/internal/testutil"
	"github.com/CBYeuler/automation-backend/backend/models"
	"github.com/CBYeuler/automation-backend/backend/repository"
	"github.com/stretchr/testify/require"
)

func TestMachineSimulationIntegration(t *testing.T) {
	db := testutil.Database(t)
	repo := repository.NewMachineRepository(db)
	m := models.Machine{Name: "Press", Status: "Idle", ConfigJSON: `{"speed":2}`, SimulatedRuns: 10}
	untouched := models.Machine{Name: "Offline", Status: "Offline"}
	require.NoError(t, repo.Create(context.Background(), &m))
	require.NoError(t, repo.Create(context.Background(), &untouched))
	s := NewMachineSimulator(repo)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ticks := make(chan time.Time, 2)
	ticks <- time.Now()
	ticks <- time.Now()
	step := 0
	before := time.Now()
	s.hasError = func() bool { return step == 1 }
	// Each call happens between completed cycles. Read SQLite independently
	// to verify the writes made by the actual simulation loop.
	s.nextCycle = func() <-chan time.Time {
		var stored models.Machine
		require.NoError(t, db.First(&stored, m.ID).Error)
		require.Equal(t, 10+step, stored.SimulatedRuns)
		want := models.StatusRunning
		if step == 1 {
			want = "Error"
		}
		require.Equal(t, want, stored.Status)
		if step > 0 {
			require.False(t, stored.LastSimulated.Before(before))
		}
		step++
		if step == 3 {
			cancel()
			return nil
		}
		return ticks
	}
	s.runMachineSimulation(ctx, m.ID, m.Status)
	stored, err := repo.FindByID(context.Background(), m.ID)
	require.NoError(t, err)
	require.Equal(t, models.StatusRunning, stored.Status)
	require.Equal(t, 12, stored.SimulatedRuns)
	require.Equal(t, m.ConfigJSON, stored.ConfigJSON)
	other, err := repo.FindByID(context.Background(), untouched.ID)
	require.NoError(t, err)
	require.Equal(t, models.StatusOffline, other.Status)
	require.Zero(t, other.SimulatedRuns)
}

func TestConcurrentMachineUpdates(t *testing.T) {
	repo := repository.NewMachineRepository(testutil.Database(t))
	ctx := context.Background()
	m := models.Machine{Name: "Press", Status: models.StatusRunning}
	require.NoError(t, repo.Create(ctx, &m))
	const runs = 12
	results := make(chan error, runs+1)
	for i := 0; i < runs; i++ {
		go func() {
			ok, err := repo.RecordCycle(ctx, m.ID, models.StatusRunning, models.StatusRunning)
			if err == nil && !ok {
				err = errors.New("cycle skipped")
			}
			results <- err
		}()
	}
	go func() {
		edit := models.Machine{Model: models.Model{ID: m.ID}, Name: "Renamed", ConfigJSON: "{}"}
		results <- repo.Update(ctx, &edit)
	}()
	for i := 0; i <= runs; i++ {
		require.NoError(t, <-results)
	}
	stored, err := repo.FindByID(ctx, m.ID)
	require.NoError(t, err)
	require.Equal(t, runs, stored.SimulatedRuns)
	require.Equal(t, "Renamed", stored.Name)
	require.Equal(t, "{}", stored.ConfigJSON)
	require.False(t, stored.LastSimulated.IsZero())
	stored.Status = models.StatusOffline
	require.NoError(t, repo.Update(ctx, stored))
	ok, err := repo.StartSimulation(ctx, m.ID)
	require.NoError(t, err)
	require.False(t, ok)
	ok, err = repo.RecordCycle(ctx, m.ID, models.StatusRunning, models.StatusError)
	require.NoError(t, err)
	require.False(t, ok)
	stored, err = repo.FindByID(ctx, m.ID)
	require.NoError(t, err)
	require.Equal(t, models.StatusOffline, stored.Status)
	require.Equal(t, runs, stored.SimulatedRuns)
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	_, err = repo.FindAll(cancelled)
	require.ErrorIs(t, err, context.Canceled)
}
