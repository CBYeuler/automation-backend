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

type blockingRepo struct {
	SimulationRepository
	started chan struct{}
	stopped chan struct{}
}

func (r *blockingRepo) FindAll(context.Context) ([]models.Machine, error) {
	return []models.Machine{{Model: models.Model{ID: 1}, Status: models.StatusIdle}}, nil
}

func (r *blockingRepo) StartSimulation(ctx context.Context, id uint) (bool, error) {
	close(r.started)
	<-ctx.Done()
	close(r.stopped)
	return false, nil
}

func TestMonitorWaitsForWorkerCancellation(t *testing.T) {
	repo := &blockingRepo{started: make(chan struct{}), stopped: make(chan struct{})}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	tick := make(chan time.Time, 1)
	tick <- time.Now()
	done := make(chan struct{})
	go func() { defer close(done); NewMachineSimulator(repo).monitor(ctx, tick) }()
	select {
	case <-repo.started:
	case <-time.After(time.Second):
		t.Fatal("worker never started")
	}
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("monitor did not stop")
	}
	select {
	case <-repo.stopped:
	default:
		t.Fatal("worker still active")
	}
}
