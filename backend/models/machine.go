package models

import (
	"encoding/json"
	"errors"
	"time"

	"gorm.io/gorm"
)

// Model is an exported struct that embeds gorm.Model.
// This ensures gorm.Model fields (ID, CreatedAt, etc.) are visible outside the models package.
type Model gorm.Model

// Machine represents a single piece of equipment/machine configuration.
type Machine struct {
	Model
	Name       string        `gorm:"unique;not null" json:"name"`
	Status     MachineStatus `gorm:"default:'Offline'" json:"status"`
	ConfigJSON string        `gorm:"type:jsonb" json:"config_json"`

	// Simulation-specific fields
	LastSimulated time.Time `json:"last_simulated"`
	SimulatedRuns int       `json:"simulated_runs"`
}

// TableName overrides the default table name for better organization
func (Machine) TableName() string {
	return "machines"
}

type MachineStatus string

const (
	StatusOffline MachineStatus = "Offline"
	StatusIdle    MachineStatus = "Idle"
	StatusRunning MachineStatus = "Running"
	StatusError   MachineStatus = "Error"
)

func (s MachineStatus) Valid() bool {
	switch s {
	case StatusOffline, StatusIdle, StatusRunning, StatusError:
		return true
	}
	return false
}

// UnmarshalJSON distinguishes omitted status from an explicit empty or null value.
func (s *MachineStatus) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	status := MachineStatus(value)
	if !status.Valid() {
		return errors.New("invalid machine status")
	}
	*s = status
	return nil
}
