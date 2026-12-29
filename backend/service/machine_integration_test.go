package service_test

import (
	"testing"
	"time"

	"github.com/CBYeuler/automation-backend/backend/internal/testutil"
	"github.com/CBYeuler/automation-backend/backend/models"
	"github.com/CBYeuler/automation-backend/backend/repository"
	"github.com/CBYeuler/automation-backend/backend/service"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestMachineServiceIntegration(t *testing.T) {
	db := testutil.Database(t)
	s := service.NewMachineService(repository.NewMachineRepository(db))
	_, err := s.CreateMachine(models.Machine{})
	require.EqualError(t, err, "machine name cannot be empty")
	list, err := s.GetAllMachines()
	require.NoError(t, err)
	require.Empty(t, list)
	stamp := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	created, err := s.CreateMachine(models.Machine{Name: "Press", ConfigJSON: `{"cycles":2}`, SimulatedRuns: 7, LastSimulated: stamp})
	require.NoError(t, err)
	require.NotZero(t, created.ID)
	require.Equal(t, "Offline", created.Status)
	_, err = s.CreateMachine(models.Machine{Name: "Press"})
	require.Error(t, err, "unique name must be enforced by SQLite")
	fetched, err := s.GetMachineByID(created.ID)
	require.NoError(t, err)
	require.Equal(t, created.ConfigJSON, fetched.ConfigJSON)
	updated, err := s.UpdateMachine(created.ID, models.Machine{Model: models.Model{ID: 999}, Name: "Renamed", Status: "Idle", ConfigJSON: "{}", SimulatedRuns: 99})
	require.NoError(t, err)
	require.Equal(t, created.ID, updated.ID)
	fetched, err = s.GetMachineByID(created.ID)
	require.NoError(t, err)
	require.Equal(t, "Renamed", fetched.Name)
	require.Equal(t, "Idle", fetched.Status)
	require.Equal(t, "{}", fetched.ConfigJSON)
	require.Equal(t, 7, fetched.SimulatedRuns)
	require.True(t, stamp.Equal(fetched.LastSimulated))
	list, err = s.GetAllMachines()
	require.NoError(t, err)
	require.Len(t, list, 1)
	require.NoError(t, s.DeleteMachine(created.ID))
	_, err = s.GetMachineByID(created.ID)
	require.ErrorIs(t, err, gorm.ErrRecordNotFound)
	_, err = s.UpdateMachine(created.ID, models.Machine{Name: "Missing"})
	require.EqualError(t, err, "machine not found")
	list, err = s.GetAllMachines()
	require.NoError(t, err)
	require.Empty(t, list)
}

func TestMachineServiceIntegrationDatabaseFailure(t *testing.T) {
	db := testutil.Database(t)
	s := service.NewMachineService(repository.NewMachineRepository(db))
	require.NoError(t, db.Migrator().DropTable(&models.Machine{}))
	_, err := s.CreateMachine(models.Machine{Name: "Press"})
	require.Error(t, err)
	_, err = s.GetAllMachines()
	require.Error(t, err)
	_, err = s.GetMachineByID(1)
	require.Error(t, err)
	require.Error(t, s.DeleteMachine(1))
}
