package handler

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/CBYeuler/automation-backend/backend/models"
	"github.com/CBYeuler/automation-backend/backend/service"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// MachineHandler contains the service interface for dependency injection
type MachineHandler struct {
	Service service.MachineService
}

// NewMachineHandler creates a new handler instance
func NewMachineHandler(s service.MachineService) *MachineHandler {
	return &MachineHandler{Service: s}
}

// CreateMachine handles POST /api/v1/machines
func (h *MachineHandler) CreateMachine(c *gin.Context) {
	var machine MachineRequest
	if err := c.ShouldBindJSON(&machine); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	createdMachine, err := h.Service.CreateMachine(c.Request.Context(), machine.model())
	if err != nil {
		machineError(c, err, "Failed to create machine")
		return
	}

	c.JSON(http.StatusCreated, response(createdMachine))
}

// GetMachines handles GET /api/v1/machines
func (h *MachineHandler) GetMachines(c *gin.Context) {
	machines, err := h.Service.GetAllMachines(c.Request.Context())
	if err != nil {
		machineError(c, err, "Failed to retrieve machines")
		return
	}
	out := make([]MachineResponse, len(machines))
	for i, m := range machines {
		out[i] = response(m)
	}
	c.JSON(http.StatusOK, out)
}

// GetMachineByID handles GET /api/v1/machines/:id
func (h *MachineHandler) GetMachineByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid machine ID"})
		return
	}

	machine, err := h.Service.GetMachineByID(c.Request.Context(), uint(id))
	if err != nil {
		machineError(c, err, "Failed to retrieve machine")
		return
	}

	c.JSON(http.StatusOK, response(machine))
}

// UpdateMachine handles PUT /api/v1/machines/:id
func (h *MachineHandler) UpdateMachine(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid machine ID"})
		return
	}

	var machine MachineRequest
	if err := c.ShouldBindJSON(&machine); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updatedMachine, err := h.Service.UpdateMachine(c.Request.Context(), uint(id), machine.model())
	if err != nil {
		machineError(c, err, "Failed to update machine")
		return
	}

	c.JSON(http.StatusOK, response(updatedMachine))
}

// DeleteMachine handles DELETE /api/v1/machines/:id
func (h *MachineHandler) DeleteMachine(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid machine ID"})
		return
	}

	err = h.Service.DeleteMachine(c.Request.Context(), uint(id))
	if err != nil {
		machineError(c, err, "Failed to delete machine")
		return
	}

	// Use StatusNoContent for a successful DELETE operation with no body
	c.JSON(http.StatusNoContent, nil)
}

type MachineRequest struct {
	Name       string               `json:"name" binding:"required"`
	Status     models.MachineStatus `json:"status"`
	ConfigJSON string               `json:"config_json"`
}

func (r MachineRequest) model() models.Machine {
	return models.Machine{Name: r.Name, Status: r.Status, ConfigJSON: r.ConfigJSON}
}

type MachineResponse struct {
	ID            uint
	CreatedAt     time.Time
	UpdatedAt     time.Time
	Name          string               `json:"name"`
	Status        models.MachineStatus `json:"status"`
	ConfigJSON    string               `json:"config_json"`
	LastSimulated time.Time            `json:"last_simulated"`
	SimulatedRuns int                  `json:"simulated_runs"`
}

func response(m models.Machine) MachineResponse {
	return MachineResponse{ID: m.ID, CreatedAt: m.CreatedAt, UpdatedAt: m.UpdatedAt, Name: m.Name, Status: m.Status, ConfigJSON: m.ConfigJSON, LastSimulated: m.LastSimulated, SimulatedRuns: m.SimulatedRuns}
}

func machineError(c *gin.Context, err error, message string) {
	code := http.StatusInternalServerError
	switch {
	case errors.Is(err, gorm.ErrDuplicatedKey):
		code, message = http.StatusConflict, "Machine name already exists"
	case errors.Is(err, gorm.ErrRecordNotFound):
		code, message = http.StatusNotFound, "Machine not found"
	default:
		log.Printf("%s: %v", message, err)
	}
	c.JSON(code, gin.H{"error": message})
}
