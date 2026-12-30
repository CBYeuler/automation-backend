package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/CBYeuler/automation-backend/backend/handler"
	"github.com/CBYeuler/automation-backend/backend/models"
	"github.com/CBYeuler/automation-backend/backend/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// MockMachineRepository is a simple mock for testing the handler/service interaction
type MockMachineRepository struct{}

func (m *MockMachineRepository) Create(ctx context.Context, machine *models.Machine) error {
	machine.ID = 1
	return nil
}
func (m *MockMachineRepository) FindAll(ctx context.Context) ([]models.Machine, error) {
	return []models.Machine{
		{Model: models.Model{ID: 1}, Name: "TestMachine", Status: "Idle"},
	}, nil
}
func (m *MockMachineRepository) FindByID(ctx context.Context, id uint) (*models.Machine, error) {
	if id == 99 {
		return nil, gorm.ErrRecordNotFound // Use gorm error for not found check
	}
	return &models.Machine{Model: models.Model{ID: id}, Name: "TestMachine", Status: "Idle"}, nil
}
func (m *MockMachineRepository) Update(ctx context.Context, machine *models.Machine) error {
	return nil
}
func (m *MockMachineRepository) Delete(ctx context.Context, id uint) error { return nil }

// setupRouter creates a test router with the handler initialized
func setupRouter() (*gin.Engine, *handler.MachineHandler) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	mockRepo := &MockMachineRepository{}
	machineService := service.NewMachineService(mockRepo)
	machineHandler := handler.NewMachineHandler(machineService)

	// Set up the routes the handler tests will hit
	api := router.Group("/api/v1")
	{
		api.POST("/machines", machineHandler.CreateMachine)
		api.GET("/machines", machineHandler.GetMachines)
		api.GET("/machines/:id", machineHandler.GetMachineByID)
		api.PUT("/machines/:id", machineHandler.UpdateMachine)
		api.DELETE("/machines/:id", machineHandler.DeleteMachine)
	}
	return router, machineHandler
}

func TestCreateMachineHandler(t *testing.T) {
	router, _ := setupRouter()

	// 1. Successful creation
	t.Run("Success", func(t *testing.T) {
		body := `{"name": "New Machine", "status": "Offline", "config_json": "{}"}`
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/api/v1/machines", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusCreated, w.Code, "Expected HTTP 201 Created")
		var responseMachine models.Machine
		err := json.Unmarshal(w.Body.Bytes(), &responseMachine)
		assert.Nil(t, err)
		assert.Equal(t, "New Machine", responseMachine.Name)
	})

	// 2. Invalid JSON binding
	t.Run("InvalidInput", func(t *testing.T) {
		body := `{"name": 123, "status": "Offline"}` // Name should be a string
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/api/v1/machines", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code, "Expected HTTP 400 Bad Request")
	})
}

func TestGetMachineByIDHandler(t *testing.T) {
	router, _ := setupRouter()

	// 1. Successful retrieval
	t.Run("Success", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/api/v1/machines/1", nil)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code, "Expected HTTP 200 OK")
	})

	// 2. Not Found
	t.Run("NotFound", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/api/v1/machines/99", nil)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code, "Expected HTTP 404 Not Found")
	})

	// 3. Invalid ID
	t.Run("InvalidID", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/api/v1/machines/abc", nil)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code, "Expected HTTP 400 Bad Request")
	})
}

func TestRemainingMachineHandlers(t *testing.T) {
	r, _ := setupRouter()
	w := request(t, r, "GET", "/api/v1/machines", "", 200)
	var machines []models.Machine
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &machines))
	require.Len(t, machines, 1)
	require.Equal(t, "TestMachine", machines[0].Name)
	w = request(t, r, "PUT", "/api/v1/machines/1", `{"name":"Updated","status":"Running"}`, 200)
	var machine models.Machine
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &machine))
	require.Equal(t, uint(1), machine.ID)
	require.Equal(t, "Updated", machine.Name)
	require.Equal(t, models.StatusRunning, machine.Status)
	w = request(t, r, "DELETE", "/api/v1/machines/1", "", 204)
	require.Empty(t, w.Body.String())
	request(t, r, "PUT", "/api/v1/machines/bad", `{}`, 400)
	request(t, r, "PUT", "/api/v1/machines/1", `{`, 400)
	request(t, r, "DELETE", "/api/v1/machines/bad", "", 400)
}

type failingRepository struct{ MockMachineRepository }

func (*failingRepository) Create(context.Context, *models.Machine) error {
	return errors.New("database unavailable")
}
func (*failingRepository) FindAll(ctx context.Context) ([]models.Machine, error) {
	return nil, errors.New("database unavailable")
}
func (*failingRepository) Update(context.Context, *models.Machine) error {
	return errors.New("database unavailable")
}
func (*failingRepository) Delete(context.Context, uint) error {
	return errors.New("database unavailable")
}

func TestMachineHandlerRepositoryFailures(t *testing.T) {
	r, h := setupRouter()
	h.Service = service.NewMachineService(&failingRepository{})
	for _, tc := range []struct{ method, path, body, message string }{
		{"POST", "/api/v1/machines", `{"name":"Press"}`, "Failed to create machine"},
		{"GET", "/api/v1/machines", "", "Failed to retrieve machines"},
		{"PUT", "/api/v1/machines/1", `{"name":"Press"}`, "Failed to update machine"},
		{"DELETE", "/api/v1/machines/1", "", "Failed to delete machine"},
	} {
		t.Run(tc.method, func(t *testing.T) {
			w := request(t, r, tc.method, tc.path, tc.body, 500)
			var body map[string]string
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
			require.Equal(t, tc.message, body["error"])
		})
	}
}
