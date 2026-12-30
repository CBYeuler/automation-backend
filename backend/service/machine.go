package service

import (
	"context"
	"errors"

	"github.com/CBYeuler/automation-backend/backend/models"
	"github.com/CBYeuler/automation-backend/backend/repository"
)

type MachineService interface {
	CreateMachine(ctx context.Context, machine models.Machine) (models.Machine, error)
	GetAllMachines(ctx context.Context) ([]models.Machine, error)
	GetMachineByID(ctx context.Context, id uint) (models.Machine, error)
	UpdateMachine(ctx context.Context, id uint, updatedData models.Machine) (models.Machine, error)
	DeleteMachine(ctx context.Context, id uint) error
}

type MachineServiceImpl struct {
	Repo repository.MachineRepository
}

func NewMachineService(repo repository.MachineRepository) MachineService {
	return &MachineServiceImpl{Repo: repo}
}

// --- Implementation of the Interface Methods ---
func (s *MachineServiceImpl) CreateMachine(ctx context.Context, machine models.Machine) (models.Machine, error) {
	if err := validateMachine(machine); err != nil {
		return models.Machine{}, err
	}
	if machine.Status == "" {
		machine.Status = models.StatusOffline
	}
	err := s.Repo.Create(ctx, &machine)
	return machine, err
}

func (s *MachineServiceImpl) GetAllMachines(ctx context.Context) ([]models.Machine, error) {
	return s.Repo.FindAll(ctx)
}

func (s *MachineServiceImpl) GetMachineByID(ctx context.Context, id uint) (models.Machine, error) {
	machine, err := s.Repo.FindByID(ctx, id)
	if err != nil {
		return models.Machine{}, err
	}
	return *machine, nil
}

// UpdateMachine handles updates, ensuring the ID is correct and exists.
func (s *MachineServiceImpl) UpdateMachine(ctx context.Context, id uint, updatedMachine models.Machine) (models.Machine, error) {
	if err := validateMachine(updatedMachine); err != nil {
		return models.Machine{}, err
	}
	updatedMachine.ID = id
	err := s.Repo.Update(ctx, &updatedMachine)
	return updatedMachine, err
}

func (s *MachineServiceImpl) DeleteMachine(ctx context.Context, id uint) error {
	return s.Repo.Delete(ctx, id)
}

func validateMachine(m models.Machine) error {
	if m.Name == "" {
		return errors.New("machine name cannot be empty")
	}
	if m.Status != "" && !m.Status.Valid() {
		return errors.New("invalid machine status")
	}
	return nil
}
