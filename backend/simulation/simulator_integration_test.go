package simulation

import (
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
	require.NoError(t, repo.Create(&m))
	require.NoError(t, repo.Create(&untouched))
	s := NewMachineSimulator(repo)
	stop := make(chan struct{})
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
		want := "Running"
		if step == 1 {
			want = "Error"
		}
		require.Equal(t, want, stored.Status)
		if step > 0 {
			require.False(t, stored.LastSimulated.Before(before))
		}
		step++
		if step == 3 {
			close(stop)
			return nil
		}
		return ticks
	}
	s.runMachineSimulation(m.ID, stop)
	stored, err := repo.FindByID(m.ID)
	require.NoError(t, err)
	require.Equal(t, "Idle", stored.Status)
	require.Equal(t, 12, stored.SimulatedRuns)
	require.Equal(t, m.ConfigJSON, stored.ConfigJSON)
	other, err := repo.FindByID(untouched.ID)
	require.NoError(t, err)
	require.Equal(t, "Offline", other.Status)
	require.Zero(t, other.SimulatedRuns)
}
