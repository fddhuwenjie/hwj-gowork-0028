package service_test

import (
	"errors"
	"testing"
	"time"

	"lighthouse-service/internal/domain"
	"lighthouse-service/internal/service"
	"lighthouse-service/internal/store"
)

type fakeClock struct {
	t time.Time
}

func (f *fakeClock) Now() time.Time { return f.t }

func newTestService() (*service.Service, *store.MemoryStore, *fakeClock) {
	st := store.NewMemoryStore()
	clk := &fakeClock{t: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)}
	svc := service.NewService(st, clk)
	return svc, st, clk
}

func TestNormalChain(t *testing.T) {
	svc, _, _ := newTestService()
	lh, err := svc.RegisterLighthouse("灯塔一号", 1, 30)
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.RegisterComponent(lh.ID, "主透镜", domain.ComponentStatusNormal, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	plan, err := svc.CreatePlan(lh.ID, domain.PriorityNormal, time.Now().Add(24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if plan.Status != domain.PlanStatusDraft {
		t.Fatalf("expected draft, got %s", plan.Status)
	}
	start := time.Now().Add(1 * time.Hour)
	end := start.Add(2 * time.Hour)
	if err := svc.OccupyWindow(plan.ID, start, end); err != nil {
		t.Fatal(err)
	}
	got, _ := svc.GetPlan(plan.ID)
	if got.Status != domain.PlanStatusScheduled {
		t.Fatalf("expected scheduled, got %s", got.Status)
	}
	if err := svc.StartPlan(plan.ID); err != nil {
		t.Fatal(err)
	}
	if err := svc.CompleteItem(plan.ID, domain.ItemTypeCheck); err != nil {
		t.Fatal(err)
	}
	if err := svc.CompleteItem(plan.ID, domain.ItemTypeClean); err != nil {
		t.Fatal(err)
	}
	if err := svc.CompleteItem(plan.ID, domain.ItemTypeCalibrate); err != nil {
		t.Fatal(err)
	}
	got, _ = svc.GetPlan(plan.ID)
	if got.Status != domain.PlanStatusReadyForInspection {
		t.Fatalf("expected ready_for_inspection, got %s", got.Status)
	}
	if err := svc.Inspect(plan.ID, domain.InspectionResultPass, "通过"); err != nil {
		t.Fatal(err)
	}
	got, _ = svc.GetPlan(plan.ID)
	if got.Status != domain.PlanStatusCompleted {
		t.Fatalf("expected completed, got %s", got.Status)
	}
}

func TestOccupyOverlapFailsStateUnchanged(t *testing.T) {
	svc, st, _ := newTestService()
	lh, _ := svc.RegisterLighthouse("灯塔一号", 1, 30)
	plan1, _ := svc.CreatePlan(lh.ID, domain.PriorityNormal, time.Now().Add(24*time.Hour))
	start := time.Now().Add(1 * time.Hour)
	end := start.Add(2 * time.Hour)
	if err := svc.OccupyWindow(plan1.ID, start, end); err != nil {
		t.Fatal(err)
	}
	plan2, _ := svc.CreatePlan(lh.ID, domain.PriorityNormal, time.Now().Add(25*time.Hour))
	err := svc.OccupyWindow(plan2.ID, start.Add(1*time.Hour), end.Add(1*time.Hour))
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, store.ErrWindowOverlap) {
		t.Fatalf("expected ErrWindowOverlap, got %v", err)
	}
	got, _ := svc.GetPlan(plan2.ID)
	if got.Status != domain.PlanStatusDraft {
		t.Fatalf("expected draft after failure, got %s", got.Status)
	}
	windows := st.ListWindowsByLighthouse(lh.ID)
	if len(windows) != 1 {
		t.Fatalf("expected 1 window, got %d", len(windows))
	}
}

func TestInvalidWindowAndInspectionLeavePlanUnchanged(t *testing.T) {
	svc, _, _ := newTestService()
	lh, _ := svc.RegisterLighthouse("灯塔一号", 1, 30)
	plan, _ := svc.CreatePlan(lh.ID, domain.PriorityNormal, time.Now().Add(24*time.Hour))
	start := time.Now().Add(time.Hour)
	if err := svc.OccupyWindow(plan.ID, start, start); !errors.Is(err, store.ErrInvalidWindow) {
		t.Fatalf("expected ErrInvalidWindow, got %v", err)
	}
	got, _ := svc.GetPlan(plan.ID)
	if got.Status != domain.PlanStatusDraft || got.WindowID != "" {
		t.Fatal("invalid window must not schedule the plan")
	}

	if err := svc.OccupyWindow(plan.ID, start, start.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := svc.StartPlan(plan.ID); err != nil {
		t.Fatal(err)
	}
	for _, itemType := range []string{domain.ItemTypeCheck, domain.ItemTypeClean, domain.ItemTypeCalibrate} {
		if err := svc.CompleteItem(plan.ID, itemType); err != nil {
			t.Fatal(err)
		}
	}
	if err := svc.Inspect(plan.ID, "unknown", "不应写入"); !errors.Is(err, store.ErrInvalidInspection) {
		t.Fatalf("expected ErrInvalidInspection, got %v", err)
	}
	got, _ = svc.GetPlan(plan.ID)
	if got.Status != domain.PlanStatusReadyForInspection || len(got.Inspections) != 0 {
		t.Fatal("invalid inspection must leave plan and history unchanged")
	}
}

func TestWrongItemOrderLeavesPlanUnchanged(t *testing.T) {
	svc, _, _ := newTestService()
	lh, _ := svc.RegisterLighthouse("灯塔一号", 1, 30)
	plan, _ := svc.CreatePlan(lh.ID, domain.PriorityNormal, time.Now().Add(24*time.Hour))
	start := time.Now().Add(1 * time.Hour)
	end := start.Add(2 * time.Hour)
	if err := svc.OccupyWindow(plan.ID, start, end); err != nil {
		t.Fatal(err)
	}
	if err := svc.StartPlan(plan.ID); err != nil {
		t.Fatal(err)
	}

	// 计划刚启动，检查尚未完成时误提交清洁：接口返回作业顺序错误，
	// 但失败请求不得偷偷推进任何作业状态。
	err := svc.CompleteItem(plan.ID, domain.ItemTypeClean)
	if !errors.Is(err, store.ErrWrongItemOrder) {
		t.Fatalf("expected ErrWrongItemOrder, got %v", err)
	}
	got, _ := svc.GetPlan(plan.ID)
	if got.Status != domain.PlanStatusInProgress {
		t.Fatalf("expected in_progress after failure, got %s", got.Status)
	}
	for _, it := range got.Items {
		if it.Status != domain.ItemStatusPending || !it.CompletedAt.IsZero() {
			t.Fatalf("failed complete must not advance any item, got %+v", it)
		}
	}

	// 失败后正常的检查、清洁、校准顺序仍可继续完成。
	if err := svc.CompleteItem(plan.ID, domain.ItemTypeCheck); err != nil {
		t.Fatal(err)
	}
	if err := svc.CompleteItem(plan.ID, domain.ItemTypeClean); err != nil {
		t.Fatal(err)
	}
	if err := svc.CompleteItem(plan.ID, domain.ItemTypeCalibrate); err != nil {
		t.Fatal(err)
	}
	got, _ = svc.GetPlan(plan.ID)
	if got.Status != domain.PlanStatusReadyForInspection {
		t.Fatalf("expected ready_for_inspection, got %s", got.Status)
	}
	for _, it := range got.Items {
		if it.Status != domain.ItemStatusDone || it.CompletedAt.IsZero() {
			t.Fatalf("expected all items done, got %+v", it)
		}
	}
}

func TestReplaceAtomicity(t *testing.T) {
	svc, st, _ := newTestService()
	lh, _ := svc.RegisterLighthouse("灯塔一号", 1, 30)
	normalPlan, _ := svc.CreatePlan(lh.ID, domain.PriorityNormal, time.Now().Add(24*time.Hour))
	start1 := time.Now().Add(1 * time.Hour)
	end1 := start1.Add(2 * time.Hour)
	if err := svc.OccupyWindow(normalPlan.ID, start1, end1); err != nil {
		t.Fatal(err)
	}
	otherPlan, _ := svc.CreatePlan(lh.ID, domain.PriorityNormal, time.Now().Add(26*time.Hour))
	start2 := time.Now().Add(5 * time.Hour)
	end2 := start2.Add(1 * time.Hour)
	if err := svc.OccupyWindow(otherPlan.ID, start2, end2); err != nil {
		t.Fatal(err)
	}
	highPlan, _ := svc.CreatePlan(lh.ID, domain.PriorityHighFault, time.Now().Add(12*time.Hour))
	// 失败场景：新窗口与 otherPlan 窗口重叠
	newStart := time.Now().Add(4 * time.Hour)
	newEnd := newStart.Add(2 * time.Hour)
	err := svc.ReplaceWithHighPriority(highPlan.ID, normalPlan.ID, newStart, newEnd)
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, store.ErrWindowOverlap) {
		t.Fatalf("expected ErrWindowOverlap, got %v", err)
	}
	gotNormal, _ := svc.GetPlan(normalPlan.ID)
	if gotNormal.Status != domain.PlanStatusScheduled || gotNormal.WindowID == "" {
		t.Fatal("old plan should remain scheduled")
	}
	gotHigh, _ := svc.GetPlan(highPlan.ID)
	if gotHigh.Status != domain.PlanStatusDraft {
		t.Fatal("high plan should remain draft")
	}
	windows := st.ListWindowsByLighthouse(lh.ID)
	if len(windows) != 2 {
		t.Fatalf("expected 2 windows, got %d", len(windows))
	}

	// 成功场景：新窗口不与 otherPlan 重叠
	newStart2 := time.Now().Add(3 * time.Hour)
	newEnd2 := newStart2.Add(1 * time.Hour)
	if err := svc.ReplaceWithHighPriority(highPlan.ID, normalPlan.ID, newStart2, newEnd2); err != nil {
		t.Fatalf("replace failed: %v", err)
	}
	gotNormal, _ = svc.GetPlan(normalPlan.ID)
	if gotNormal.Status != domain.PlanStatusDraft || gotNormal.WindowID != "" {
		t.Fatal("old plan should be released")
	}
	gotHigh, _ = svc.GetPlan(highPlan.ID)
	if gotHigh.Status != domain.PlanStatusScheduled || gotHigh.WindowID == "" {
		t.Fatal("high plan should be scheduled")
	}
	windows = st.ListWindowsByLighthouse(lh.ID)
	if len(windows) != 2 {
		t.Fatalf("expected 2 windows after replace, got %d", len(windows))
	}
	foundOld := false
	foundNew := false
	for _, w := range windows {
		if w.ID == gotNormal.WindowID {
			foundOld = true
		}
		if w.ID == gotHigh.WindowID {
			foundNew = true
		}
	}
	if foundOld {
		t.Fatal("old window should be removed")
	}
	if !foundNew {
		t.Fatal("new window should exist")
	}
}

func TestRejectInspectionReturnsToCalibration(t *testing.T) {
	svc, _, _ := newTestService()
	lh, _ := svc.RegisterLighthouse("灯塔一号", 1, 30)
	plan, _ := svc.CreatePlan(lh.ID, domain.PriorityNormal, time.Now().Add(24*time.Hour))
	start := time.Now().Add(1 * time.Hour)
	end := start.Add(2 * time.Hour)
	if err := svc.OccupyWindow(plan.ID, start, end); err != nil {
		t.Fatal(err)
	}
	if err := svc.StartPlan(plan.ID); err != nil {
		t.Fatal(err)
	}
	for _, itemType := range []string{domain.ItemTypeCheck, domain.ItemTypeClean, domain.ItemTypeCalibrate} {
		if err := svc.CompleteItem(plan.ID, itemType); err != nil {
			t.Fatal(err)
		}
	}
	// 检查不合格
	if err := svc.Inspect(plan.ID, domain.InspectionResultReject, "透镜有污渍"); err != nil {
		t.Fatal(err)
	}
	got, _ := svc.GetPlan(plan.ID)
	if got.Status != domain.PlanStatusCalibration {
		t.Fatalf("expected calibration, got %s", got.Status)
	}
	if len(got.Inspections) != 1 {
		t.Fatalf("expected 1 inspection, got %d", len(got.Inspections))
	}
	for _, it := range got.Items {
		if it.Type == domain.ItemTypeCalibrate && it.Status != domain.ItemStatusPending {
			t.Fatalf("calibrate should be pending, got %s", it.Status)
		}
	}
	// 再次完成校准
	if err := svc.CompleteItem(plan.ID, domain.ItemTypeCalibrate); err != nil {
		t.Fatal(err)
	}
	got, _ = svc.GetPlan(plan.ID)
	if got.Status != domain.PlanStatusReadyForInspection {
		t.Fatalf("expected ready_for_inspection after recalibration, got %s", got.Status)
	}
	// 再次检查通过
	if err := svc.Inspect(plan.ID, domain.InspectionResultPass, "通过"); err != nil {
		t.Fatal(err)
	}
	got, _ = svc.GetPlan(plan.ID)
	if got.Status != domain.PlanStatusCompleted {
		t.Fatalf("expected completed, got %s", got.Status)
	}
	if len(got.Inspections) != 2 {
		t.Fatalf("expected 2 inspections, got %d", len(got.Inspections))
	}
}

func TestOverdueSummary(t *testing.T) {
	svc, _, clk := newTestService()
	now := clk.Now()
	lh1, _ := svc.RegisterLighthouse("灯塔1", 2, 30)
	lh2, _ := svc.RegisterLighthouse("灯塔2", 3, 30)
	lh3, _ := svc.RegisterLighthouse("灯塔3", 2, 30)
	_, _ = svc.CreatePlan(lh1.ID, domain.PriorityNormal, now.Add(-10*time.Hour))
	_, _ = svc.CreatePlan(lh2.ID, domain.PriorityNormal, now.Add(-5*time.Hour))
	_, _ = svc.CreatePlan(lh3.ID, domain.PriorityNormal, now.Add(-20*time.Hour))
	_, _ = svc.CreatePlan(lh1.ID, domain.PriorityNormal, now.Add(5*time.Hour))

	summary, err := svc.GetOverdueSummary()
	if err != nil {
		t.Fatal(err)
	}
	if len(summary) != 2 {
		t.Fatalf("expected 2 groups, got %d", len(summary))
	}
	// 等级2在前
	if summary[0].Level != 2 {
		t.Fatalf("expected level 2 first, got %d", summary[0].Level)
	}
	if summary[0].Count != 2 {
		t.Fatalf("expected count 2, got %d", summary[0].Count)
	}
	expectedTotal := int64((10 * time.Hour).Seconds()) + int64((20 * time.Hour).Seconds())
	if summary[0].TotalOverdueSeconds != expectedTotal {
		t.Fatalf("expected total %d, got %d", expectedTotal, summary[0].TotalOverdueSeconds)
	}
	if summary[0].MaxOverdueSeconds != int64((20 * time.Hour).Seconds()) {
		t.Fatalf("expected max %d, got %d", int64((20 * time.Hour).Seconds()), summary[0].MaxOverdueSeconds)
	}
	if summary[1].Level != 3 {
		t.Fatalf("expected level 3 second, got %d", summary[1].Level)
	}
	if summary[1].Count != 1 {
		t.Fatalf("expected count 1, got %d", summary[1].Count)
	}
	if summary[1].TotalOverdueSeconds != int64((5 * time.Hour).Seconds()) {
		t.Fatalf("expected total %d, got %d", int64((5 * time.Hour).Seconds()), summary[1].TotalOverdueSeconds)
	}
}
