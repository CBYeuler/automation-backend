package simulation

import (
	"errors"
	"testing"
	"time"

	"github.com/CBYeuler/automation-backend/backend/models"
	"github.com/stretchr/testify/require"
)

// Copies on read/write model a real repository; sharing pointers would hide
// stale writes that overwrite a newly persisted Error or recovery status.
type simulatorRepo struct {
	machine            models.Machine
	findErr, updateErr error
	reads, writes      int
	onUpdate           func(models.Machine)
}

func (r *simulatorRepo) Create(*models.Machine) error       { panic("unexpected Create") }
func (r *simulatorRepo) FindAll() ([]models.Machine, error) { panic("unexpected FindAll") }
func (r *simulatorRepo) Delete(uint) error                  { panic("unexpected Delete") }
func (r *simulatorRepo) FindByID(uint) (*models.Machine, error) {
	r.reads++
	copy := r.machine
	return &copy, r.findErr
}
func (r *simulatorRepo) Update(m *models.Machine) error {
	r.writes++
	if r.updateErr != nil {
		return r.updateErr
	}
	r.machine = *m
	if r.onUpdate != nil {
		r.onUpdate(*m)
	}
	return nil
}

func TestUpdateMachineStatus(t *testing.T) {
	for _, tc := range []struct {
		name               string
		findErr, updateErr error
		want               string
		writes             int
	}{
		{"success", nil, nil, "Running", 1},
		{"missing", errors.New("missing"), nil, "Idle", 0},
		{"write failure", nil, errors.New("write failed"), "Idle", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := &simulatorRepo{machine: models.Machine{Status: "Idle", SimulatedRuns: 7}, findErr: tc.findErr, updateErr: tc.updateErr}
			NewMachineSimulator(r).updateMachineStatus(1, "Running")
			require.Equal(t, tc.want, r.machine.Status)
			require.Equal(t, tc.writes, r.writes)
			require.Equal(t, 7, r.machine.SimulatedRuns)
		})
	}
}

func TestMachineSimulationCycles(t *testing.T) {
	r := &simulatorRepo{machine: models.Machine{Model: models.Model{ID: 1}, Name: "Press", Status: "Idle", SimulatedRuns: 3}}
	s := NewMachineSimulator(r)
	cycles := make(chan time.Time, 2)
	cycles <- time.Now()
	cycles <- time.Now()
	s.nextCycle = func() <-chan time.Time { return cycles }
	failures := 0
	s.hasError = func() bool { failures++; return failures == 1 }
	stop := make(chan struct{})
	var states []models.Machine
	r.onUpdate = func(m models.Machine) {
		states = append(states, m)
		if m.SimulatedRuns == 5 && m.Status == "Running" {
			close(stop)
		}
	}
	before := time.Now()
	s.runMachineSimulation(1, stop)
	require.Len(t, states, 4)
	require.Equal(t, "Running", states[0].Status)
	require.Equal(t, "Error", states[1].Status)
	require.Equal(t, 4, states[1].SimulatedRuns)
	require.False(t, states[1].LastSimulated.Before(before))
	require.Equal(t, "Running", states[2].Status)
	require.Equal(t, 5, states[2].SimulatedRuns)
	require.Equal(t, "Idle", states[3].Status)
}

func TestMachineSimulationStopsWhenDeleted(t *testing.T) {
	r := &simulatorRepo{findErr: errors.New("deleted")}
	s := NewMachineSimulator(r)
	tick := make(chan time.Time, 1)
	tick <- time.Now()
	s.nextCycle = func() <-chan time.Time { return tick }
	s.runMachineSimulation(1, make(chan struct{}))
	require.Equal(t, 2, r.reads)
	require.Zero(t, r.writes)
}

func TestMachineSimulationContinuesAfterWriteFailure(t *testing.T) {
	r := &simulatorRepo{machine: models.Machine{Status: "Running"}, updateErr: errors.New("write failed")}
	s := NewMachineSimulator(r)
	stop := make(chan struct{})
	tick := make(chan time.Time, 1)
	tick <- time.Now()
	calls := 0
	s.nextCycle = func() <-chan time.Time {
		calls++
		if calls == 2 {
			close(stop)
			return nil
		}
		return tick
	}
	s.hasError = func() bool { return false }
	s.runMachineSimulation(1, stop)
	require.Equal(t, 3, r.writes, "start, failed cycle, stop")
	require.Equal(t, 2, calls, "loop continues after the failed cycle")
}
