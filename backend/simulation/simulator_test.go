package simulation

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/CBYeuler/automation-backend/backend/models"
	"github.com/stretchr/testify/require"
)

type simulatorRepo struct {
	SimulationRepository
	calls int
}

func (r *simulatorRepo) RecordCycle(ctx context.Context, id uint, expected, next models.MachineStatus) (bool, error) {
	r.calls++
	if r.calls == 1 {
		return false, errors.New("write failed")
	}
	return false, nil
}

func TestSimulationRetriesWriteFailureAndStopsOnMissingRow(t *testing.T) {
	r := &simulatorRepo{}
	s := NewMachineSimulator(r)
	ticks := make(chan time.Time)
	close(ticks)
	s.nextCycle = func() <-chan time.Time { require.Less(t, r.calls, 2); return ticks }
	s.runMachineSimulation(context.Background(), 1, models.StatusRunning)
	require.Equal(t, 2, r.calls)
}
