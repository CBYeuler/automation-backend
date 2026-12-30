package simulation

import (
	"context"
	"log"
	"math/rand"
	"sync"
	"time"

	"github.com/CBYeuler/automation-backend/backend/models"
)

// MachineSimulator defines the structure to hold dependencies
type MachineSimulator struct {
	Repo      SimulationRepository
	nextCycle func() <-chan time.Time
	hasError  func() bool
}

// NewMachineSimulator creates a new instance
func NewMachineSimulator(repo SimulationRepository) *MachineSimulator {
	return &MachineSimulator{
		Repo:      repo,
		nextCycle: func() <-chan time.Time { return time.After(time.Duration(rand.Intn(4)+1) * time.Second) },
		hasError:  func() bool { return rand.Intn(100) < 2 },
	}
}

type SimulationRepository interface {
	FindAll(context.Context) ([]models.Machine, error)
	StartSimulation(context.Context, uint) (bool, error)
	RecordCycle(context.Context, uint, models.MachineStatus, models.MachineStatus) (bool, error)
}

// StartGlobalSimulation closes the returned channel once all workers have exited.
func (s *MachineSimulator) StartGlobalSimulation(ctx context.Context) <-chan struct{} {
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		s.monitor(ctx, ticker.C)
	}()
	return done
}

func (s *MachineSimulator) monitor(ctx context.Context, ticks <-chan time.Time) {
	var workers sync.WaitGroup
	defer workers.Wait()
	running := make(map[uint]bool)
	finished := make(chan uint)
	for {
		select {
		case <-ctx.Done():
			return
		case id := <-finished:
			delete(running, id)
		case <-ticks:
			machines, err := s.Repo.FindAll(ctx)
			if err != nil {
				log.Printf("Error fetching machines: %v", err)
				continue
			}
			for _, m := range machines {
				if ctx.Err() != nil {
					return
				}
				if running[m.ID] || (m.Status != models.StatusIdle && m.Status != models.StatusRunning) {
					continue
				}
				running[m.ID] = true
				workers.Add(1)
				go func() {
					defer workers.Done()
					s.runMachineSimulation(ctx, m.ID, m.Status)
					select {
					case finished <- m.ID:
					case <-ctx.Done():
					}
				}()
			}
		}
	}
}

func (s *MachineSimulator) runMachineSimulation(ctx context.Context, id uint, status models.MachineStatus) {
	if status == models.StatusIdle {
		started, err := s.Repo.StartSimulation(ctx, id)
		if err != nil {
			log.Printf("Starting machine %d: %v", id, err)
			return
		}
		if !started {
			return
		}
		status = models.StatusRunning
	}
	for {
		select {
		case <-ctx.Done():
			return
		case <-s.nextCycle():
			next := models.StatusRunning
			if s.hasError() {
				next = models.StatusError
			}
			applied, err := s.Repo.RecordCycle(ctx, id, status, next)
			if err != nil {
				log.Printf("Recording machine %d cycle: %v", id, err)
				continue
			}
			if !applied {
				return
			}
			status = next
		}
	}
}
