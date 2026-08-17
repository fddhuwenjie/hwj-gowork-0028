package service

import (
	"sort"
	"time"

	"lighthouse-service/internal/clock"
	"lighthouse-service/internal/domain"
	"lighthouse-service/internal/store"
)

type OverdueSummaryGroup struct {
	Level               int   `json:"level"`
	Count               int   `json:"count"`
	TotalOverdueSeconds int64 `json:"total_overdue_seconds"`
	MaxOverdueSeconds   int64 `json:"max_overdue_seconds"`
}

type Service struct {
	store *store.MemoryStore
	clock clock.Clock
}

func NewService(st *store.MemoryStore, clk clock.Clock) *Service {
	return &Service{store: st, clock: clk}
}

func (s *Service) RegisterLighthouse(name string, level, intervalDays int) (domain.Lighthouse, error) {
	return s.store.CreateLighthouse(domain.Lighthouse{
		Name:                    name,
		Level:                   level,
		MaintenanceIntervalDays: intervalDays,
	})
}

func (s *Service) RegisterComponent(lighthouseID, name, status string, lastMaintainedAt time.Time) (domain.LensComponent, error) {
	return s.store.CreateComponent(domain.LensComponent{
		LighthouseID:      lighthouseID,
		Name:              name,
		Status:            status,
		LastMaintainedAt:  lastMaintainedAt,
	})
}

func (s *Service) CreatePlan(lighthouseID, priority string, dueDate time.Time) (domain.MaintenancePlan, error) {
	return s.store.CreatePlan(domain.MaintenancePlan{
		LighthouseID: lighthouseID,
		Priority:     priority,
		DueDate:      dueDate,
	})
}

func (s *Service) OccupyWindow(planID string, start, end time.Time) error {
	return s.store.OccupyWindow(planID, start, end)
}

func (s *Service) StartPlan(planID string) error {
	return s.store.StartPlan(planID)
}

func (s *Service) CompleteItem(planID, itemType string) error {
	return s.store.CompleteItem(planID, itemType, s.clock.Now())
}

func (s *Service) Inspect(planID, result, note string) error {
	return s.store.Inspect(planID, result, note, s.clock.Now())
}

func (s *Service) ReplaceWithHighPriority(newPlanID, oldPlanID string, start, end time.Time) error {
	return s.store.ReplaceWithHighPriority(newPlanID, oldPlanID, start, end)
}

func (s *Service) GetPlan(id string) (domain.MaintenancePlan, error) {
	return s.store.GetPlan(id)
}

func (s *Service) ListPlans(lighthouseID string) ([]domain.MaintenancePlan, error) {
	return s.store.ListPlans(lighthouseID), nil
}

func (s *Service) GetImpactingPlans() ([]domain.MaintenancePlan, error) {
	return s.store.ListImpactingPlans(), nil
}

func (s *Service) GetOverdueSummary() ([]OverdueSummaryGroup, error) {
	now := s.clock.Now()
	overduePlans := s.store.ListOverduePlans(now)
	summaryMap := make(map[int]*OverdueSummaryGroup)
	for _, plan := range overduePlans {
		lh, err := s.store.GetLighthouse(plan.LighthouseID)
		if err != nil {
			continue
		}
		seconds := int64(now.Sub(plan.DueDate).Seconds())
		group, exists := summaryMap[lh.Level]
		if !exists {
			group = &OverdueSummaryGroup{Level: lh.Level}
			summaryMap[lh.Level] = group
		}
		group.Count++
		group.TotalOverdueSeconds += seconds
		if group.TotalOverdueSeconds > group.MaxOverdueSeconds {
			group.MaxOverdueSeconds = group.TotalOverdueSeconds
		}
	}
	levels := make([]int, 0, len(summaryMap))
	for lv := range summaryMap {
		levels = append(levels, lv)
	}
	sort.Ints(levels)
	result := make([]OverdueSummaryGroup, 0, len(levels))
	for _, lv := range levels {
		result = append(result, *summaryMap[lv])
	}
	return result, nil
}
