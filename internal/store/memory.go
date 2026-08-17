package store

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"lighthouse-service/internal/domain"
)

var (
	ErrNotFound          = errors.New("not found")
	ErrWindowOverlap     = errors.New("window overlap")
	ErrInvalidState      = errors.New("invalid state")
	ErrWrongItemOrder    = errors.New("wrong item order")
	ErrReplaceNotAllowed = errors.New("replace not allowed")
	ErrInvalidWindow     = errors.New("window end must be after start")
	ErrInvalidInspection = errors.New("invalid inspection result")
)

type MemoryStore struct {
	mu          sync.RWMutex
	lighthouses map[string]domain.Lighthouse
	components  map[string]domain.LensComponent
	plans       map[string]domain.MaintenancePlan
	windows     map[string]domain.DutyWindow
	nextID      int64
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		lighthouses: make(map[string]domain.Lighthouse),
		components:  make(map[string]domain.LensComponent),
		plans:       make(map[string]domain.MaintenancePlan),
		windows:     make(map[string]domain.DutyWindow),
	}
}

func (s *MemoryStore) genID(prefix string) string {
	s.nextID++
	return fmt.Sprintf("%s-%d", prefix, s.nextID)
}

func (s *MemoryStore) CreateLighthouse(l domain.Lighthouse) (domain.Lighthouse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	l.ID = s.genID("lh")
	s.lighthouses[l.ID] = l
	return l, nil
}

func (s *MemoryStore) GetLighthouse(id string) (domain.Lighthouse, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	lh, ok := s.lighthouses[id]
	if !ok {
		return domain.Lighthouse{}, ErrNotFound
	}
	return lh, nil
}

func (s *MemoryStore) CreateComponent(c domain.LensComponent) (domain.LensComponent, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.lighthouses[c.LighthouseID]; !ok {
		return domain.LensComponent{}, ErrNotFound
	}
	c.ID = s.genID("comp")
	s.components[c.ID] = c
	return c, nil
}

func (s *MemoryStore) CreatePlan(p domain.MaintenancePlan) (domain.MaintenancePlan, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.lighthouses[p.LighthouseID]; !ok {
		return domain.MaintenancePlan{}, ErrNotFound
	}
	p.ID = s.genID("plan")
	p.Status = domain.PlanStatusDraft
	p.Items = []domain.MaintenanceItem{
		{Type: domain.ItemTypeCheck, Status: domain.ItemStatusPending},
		{Type: domain.ItemTypeClean, Status: domain.ItemStatusPending},
		{Type: domain.ItemTypeCalibrate, Status: domain.ItemStatusPending},
	}
	s.plans[p.ID] = p
	return p, nil
}

func (s *MemoryStore) GetPlan(id string) (domain.MaintenancePlan, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.plans[id]
	if !ok {
		return domain.MaintenancePlan{}, ErrNotFound
	}
	return clonePlan(p), nil
}

func clonePlan(p domain.MaintenancePlan) domain.MaintenancePlan {
	p.Items = append([]domain.MaintenanceItem(nil), p.Items...)
	p.Inspections = append([]domain.CompletionInspection(nil), p.Inspections...)
	return p
}

func (s *MemoryStore) ListPlans(lighthouseID string) []domain.MaintenancePlan {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]domain.MaintenancePlan, 0, len(s.plans))
	for _, p := range s.plans {
		if lighthouseID == "" || p.LighthouseID == lighthouseID {
			result = append(result, clonePlan(p))
		}
	}
	return result
}

func (s *MemoryStore) ListWindowsByLighthouse(lighthouseID string) []domain.DutyWindow {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]domain.DutyWindow, 0)
	for _, w := range s.windows {
		if w.LighthouseID == lighthouseID {
			result = append(result, w)
		}
	}
	return result
}

func (s *MemoryStore) OccupyWindow(planID string, start, end time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !start.Before(end) {
		return ErrInvalidWindow
	}
	plan, ok := s.plans[planID]
	if !ok {
		return ErrNotFound
	}
	if plan.Status != domain.PlanStatusDraft {
		return ErrInvalidState
	}
	if plan.WindowID != "" {
		return ErrInvalidState
	}
	// 检查窗口重叠
	windows := make([]domain.DutyWindow, 0)
	for _, w := range s.windows {
		if w.LighthouseID == plan.LighthouseID {
			windows = append(windows, w)
		}
	}
	newWindow := domain.DutyWindow{LighthouseID: plan.LighthouseID, Start: start, End: end}
	if domain.IsOverlappingAny(newWindow, windows) {
		return ErrWindowOverlap
	}
	// 创建窗口
	newWindow.ID = s.genID("win")
	newWindow.PlanID = plan.ID
	s.windows[newWindow.ID] = newWindow
	// 更新计划
	plan.WindowID = newWindow.ID
	plan.Status = domain.PlanStatusScheduled
	s.plans[plan.ID] = plan
	return nil
}

func (s *MemoryStore) StartPlan(planID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	plan, ok := s.plans[planID]
	if !ok {
		return ErrNotFound
	}
	if plan.Status != domain.PlanStatusScheduled {
		return ErrInvalidState
	}
	plan.Status = domain.PlanStatusInProgress
	s.plans[plan.ID] = plan
	return nil
}

func (s *MemoryStore) CompleteItem(planID, itemType string, now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	plan, ok := s.plans[planID]
	if !ok {
		return ErrNotFound
	}
	if plan.Status != domain.PlanStatusInProgress && plan.Status != domain.PlanStatusCalibration {
		return ErrInvalidState
	}
	next := domain.NextItemType(plan.Items)
	if next == "" {
		return ErrInvalidState
	}
	// 校验作业顺序：请求的作业类型必须与当前待完成的下一项一致。
	// 顺序不符时直接拒绝，绝不能先推进作业状态再报错，否则失败请求会留下副作用。
	if next != itemType {
		return ErrWrongItemOrder
	}
	for i := range plan.Items {
		if plan.Items[i].Status == domain.ItemStatusPending {
			plan.Items[i].Status = domain.ItemStatusDone
			plan.Items[i].CompletedAt = now
			break
		}
	}
	if itemType == domain.ItemTypeCalibrate {
		plan.Status = domain.PlanStatusReadyForInspection
	}
	s.plans[plan.ID] = plan
	return nil
}

func (s *MemoryStore) Inspect(planID, result, note string, now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if result != domain.InspectionResultPass && result != domain.InspectionResultReject {
		return ErrInvalidInspection
	}
	plan, ok := s.plans[planID]
	if !ok {
		return ErrNotFound
	}
	if plan.Status != domain.PlanStatusReadyForInspection {
		return ErrInvalidState
	}
	inspection := domain.CompletionInspection{
		ID:          s.genID("insp"),
		PlanID:      plan.ID,
		Result:      result,
		InspectedAt: now,
		Note:        note,
	}
	domain.ApplyInspectionResult(&plan, inspection)
	s.plans[plan.ID] = plan
	return nil
}

func (s *MemoryStore) ReplaceWithHighPriority(newPlanID, oldPlanID string, start, end time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !start.Before(end) {
		return ErrInvalidWindow
	}
	newPlan, ok := s.plans[newPlanID]
	if !ok {
		return ErrNotFound
	}
	oldPlan, ok := s.plans[oldPlanID]
	if !ok {
		return ErrNotFound
	}
	if !domain.CanReplace(newPlan, oldPlan) {
		return ErrReplaceNotAllowed
	}
	// 获取旧窗口
	oldWindow, ok := s.windows[oldPlan.WindowID]
	if !ok {
		return ErrInvalidState
	}
	// 删除旧窗口（暂存以便回滚）
	delete(s.windows, oldWindow.ID)
	// 检查新窗口与剩余窗口是否重叠
	remainingWindows := make([]domain.DutyWindow, 0)
	for _, w := range s.windows {
		if w.LighthouseID == newPlan.LighthouseID {
			remainingWindows = append(remainingWindows, w)
		}
	}
	newWindow := domain.DutyWindow{LighthouseID: newPlan.LighthouseID, Start: start, End: end}
	if domain.IsOverlappingAny(newWindow, remainingWindows) {
		// 回滚
		s.windows[oldWindow.ID] = oldWindow
		return ErrWindowOverlap
	}
	// 创建新窗口
	newWindow.ID = s.genID("win")
	newWindow.PlanID = newPlan.ID
	s.windows[newWindow.ID] = newWindow
	// 更新旧计划
	oldPlan.WindowID = ""
	oldPlan.Status = domain.PlanStatusDraft
	s.plans[oldPlan.ID] = oldPlan
	// 更新新计划
	newPlan.WindowID = newWindow.ID
	newPlan.Status = domain.PlanStatusScheduled
	s.plans[newPlan.ID] = newPlan
	return nil
}

func (s *MemoryStore) ListOverduePlans(now time.Time) []domain.MaintenancePlan {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]domain.MaintenancePlan, 0)
	for _, p := range s.plans {
		if p.Status != domain.PlanStatusCompleted && p.DueDate.Before(now) {
			result = append(result, clonePlan(p))
		}
	}
	return result
}

func (s *MemoryStore) ListImpactingPlans() []domain.MaintenancePlan {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]domain.MaintenancePlan, 0)
	for _, p := range s.plans {
		switch p.Status {
		case domain.PlanStatusScheduled, domain.PlanStatusInProgress,
			domain.PlanStatusReadyForInspection, domain.PlanStatusCalibration:
			result = append(result, clonePlan(p))
		}
	}
	return result
}
