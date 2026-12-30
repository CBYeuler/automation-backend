package repository

import (
	"context"
	"time"

	"github.com/CBYeuler/automation-backend/backend/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// MachineRepository defines the interface for machine data operations
type MachineRepository interface {
	Create(ctx context.Context, machine *models.Machine) error
	FindAll(ctx context.Context) ([]models.Machine, error)
	FindByID(ctx context.Context, id uint) (*models.Machine, error)
	Update(ctx context.Context, machine *models.Machine) error
	Delete(ctx context.Context, id uint) error
}

// MachineRepositoryImpl is the concrete implementation of MachineRepository
type MachineRepositoryImpl struct {
	DB *gorm.DB
}

// NewMachineRepository creates a new instance of MachineRepository
func NewMachineRepository(db *gorm.DB) *MachineRepositoryImpl {
	return &MachineRepositoryImpl{DB: db}
}

// --- Implementation of the Interface Methods ---
func (r *MachineRepositoryImpl) Create(ctx context.Context, machine *models.Machine) error {
	return r.DB.WithContext(ctx).Create(machine).Error
}

func (r *MachineRepositoryImpl) FindAll(ctx context.Context) ([]models.Machine, error) {
	var machines []models.Machine
	err := r.DB.WithContext(ctx).Find(&machines).Error
	return machines, err
}

func (r *MachineRepositoryImpl) FindByID(ctx context.Context, id uint) (*models.Machine, error) {
	var machine models.Machine
	err := r.DB.WithContext(ctx).First(&machine, id).Error
	if err != nil {
		return nil, err
	}
	return &machine, nil
}

func (r *MachineRepositoryImpl) Update(ctx context.Context, machine *models.Machine) error {
	fields := map[string]any{"name": machine.Name, "config_json": machine.ConfigJSON}
	if machine.Status != "" {
		fields["status"] = machine.Status
	}
	result := r.DB.WithContext(ctx).Model(machine).Where("id = ?", machine.ID).Clauses(clause.Returning{}).Updates(fields)
	if result.Error == nil && result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return result.Error
}

func (r *MachineRepositoryImpl) Delete(ctx context.Context, id uint) error {
	return r.DB.WithContext(ctx).Delete(&models.Machine{}, id).Error
}

// StartSimulation only promotes machines that are still idle.
func (r *MachineRepositoryImpl) StartSimulation(ctx context.Context, id uint) (bool, error) {
	result := r.DB.WithContext(ctx).Model(&models.Machine{}).Where("id = ? AND status = ?", id, models.StatusIdle).Update("status", models.StatusRunning)
	return result.RowsAffected > 0, result.Error
}

// RecordCycle discards work if another writer changed the status during the cycle.
func (r *MachineRepositoryImpl) RecordCycle(ctx context.Context, id uint, expected, next models.MachineStatus) (bool, error) {
	if (expected != models.StatusRunning && expected != models.StatusError) || (next != models.StatusRunning && next != models.StatusError) {
		return false, nil
	}
	result := r.DB.WithContext(ctx).Model(&models.Machine{}).Where("id = ? AND status = ?", id, expected).Updates(map[string]any{
		"simulated_runs": gorm.Expr("simulated_runs + 1"), "last_simulated": time.Now(), "status": next,
	})
	return result.RowsAffected > 0, result.Error
}
