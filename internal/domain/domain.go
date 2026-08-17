package domain

import "time"

type Lighthouse struct {
	ID                      string `json:"id"`
	Name                    string `json:"name"`
	Level                   int    `json:"level"`
	MaintenanceIntervalDays int    `json:"maintenance_interval_days"`
}

type LensComponent struct {
	ID                string    `json:"id"`
	LighthouseID      string    `json:"lighthouse_id"`
	Name              string    `json:"name"`
	Status            string    `json:"status"`
	LastMaintainedAt  time.Time `json:"last_maintained_at"`
}

type DutyWindow struct {
	ID           string    `json:"id"`
	LighthouseID string    `json:"lighthouse_id"`
	Start        time.Time `json:"start"`
	End          time.Time `json:"end"`
	PlanID       string    `json:"plan_id"`
}

type MaintenancePlan struct {
	ID           string                `json:"id"`
	LighthouseID string                `json:"lighthouse_id"`
	Priority     string                `json:"priority"`
	Status       string                `json:"status"`
	DueDate      time.Time             `json:"due_date"`
	WindowID     string                `json:"window_id,omitempty"`
	Items        []MaintenanceItem     `json:"items"`
	Inspections  []CompletionInspection `json:"inspections"`
}

type MaintenanceItem struct {
	Type        string    `json:"type"`
	Status      string    `json:"status"`
	CompletedAt time.Time `json:"completed_at,omitempty"`
}

type CompletionInspection struct {
	ID          string    `json:"id"`
	PlanID      string    `json:"plan_id"`
	Result      string    `json:"result"`
	InspectedAt time.Time `json:"inspected_at"`
	Note        string    `json:"note,omitempty"`
}

const (
	PriorityNormal    = "normal"
	PriorityHighFault = "high_fault"

	PlanStatusDraft              = "draft"
	PlanStatusScheduled         = "scheduled"
	PlanStatusInProgress        = "in_progress"
	PlanStatusReadyForInspection = "ready_for_inspection"
	PlanStatusCalibration       = "calibration"
	PlanStatusCompleted         = "completed"

	ItemTypeCheck     = "check"
	ItemTypeClean     = "clean"
	ItemTypeCalibrate = "calibrate"
	ItemStatusPending = "pending"
	ItemStatusDone    = "done"

	InspectionResultPass   = "pass"
	InspectionResultReject = "reject"

	ComponentStatusNormal = "normal"
	ComponentStatusFaulty = "faulty"
)
