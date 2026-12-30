package service_test

import (
	"context"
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
	_, err := s.CreateMachine(context.Background(), models.Machine{})
	require.EqualError(t, err, "machine name cannot be empty")
	list, err := s.GetAllMachines(context.Background())
	require.NoError(t, err)
	require.Empty(t, list)
	stamp := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	created, err := s.CreateMachine(context.Background(), models.Machine{Name: "Press", ConfigJSON: `{"cycles":2}`, SimulatedRuns: 7, LastSimulated: stamp})
	require.NoError(t, err)
	require.NotZero(t, created.ID)
	require.Equal(t, models.StatusOffline, created.Status)
	_, err = s.CreateMachine(context.Background(), models.Machine{Name: "Press"})
	require.Error(t, err, "unique name must be enforced by SQLite")
	fetched, err := s.GetMachineByID(context.Background(), created.ID)
	require.NoError(t, err)
	require.Equal(t, created.ConfigJSON, fetched.ConfigJSON)
	updated, err := s.UpdateMachine(context.Background(), created.ID, models.Machine{Model: models.Model{ID: 999}, Name: "Renamed", Status: "Idle", ConfigJSON: "{}", SimulatedRuns: 99})
	require.NoError(t, err)
	require.Equal(t, created.ID, updated.ID)
	fetched, err = s.GetMachineByID(context.Background(), created.ID)
	require.NoError(t, err)
	require.Equal(t, "Renamed", fetched.Name)
	require.Equal(t, models.StatusIdle, fetched.Status)
	require.Equal(t, "{}", fetched.ConfigJSON)
	require.Equal(t, 7, fetched.SimulatedRuns)
	require.True(t, stamp.Equal(fetched.LastSimulated))
	list, err = s.GetAllMachines(context.Background())
	require.NoError(t, err)
	require.Len(t, list, 1)
	require.NoError(t, s.DeleteMachine(context.Background(), created.ID))
	_, err = s.GetMachineByID(context.Background(), created.ID)
	require.ErrorIs(t, err, gorm.ErrRecordNotFound)
	_, err = s.UpdateMachine(context.Background(), created.ID, models.Machine{Name: "Missing"})
	require.ErrorIs(t, err, gorm.ErrRecordNotFound)
	list, err = s.GetAllMachines(context.Background())
	require.NoError(t, err)
	require.Empty(t, list)
}

func TestMachineServiceIntegrationDatabaseFailure(t *testing.T) {
	db := testutil.Database(t)
	s := service.NewMachineService(repository.NewMachineRepository(db))
	require.NoError(t, db.Migrator().DropTable(&models.Machine{}))
	_, err := s.CreateMachine(context.Background(), models.Machine{Name: "Press"})
	require.Error(t, err)
	_, err = s.GetAllMachines(context.Background())
	require.Error(t, err)
	_, err = s.GetMachineByID(context.Background(), 1)
	require.Error(t, err)
	require.Error(t, s.DeleteMachine(context.Background(), 1))
}
