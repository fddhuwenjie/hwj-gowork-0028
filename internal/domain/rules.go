package domain

import "time"

func WindowsOverlap(a, b DutyWindow) bool {
	return a.Start.Before(b.End) && b.Start.Before(a.End)
}

func IsOverlappingAny(newWindow DutyWindow, existing []DutyWindow) bool {
	for _, w := range existing {
		if WindowsOverlap(newWindow, w) {
			return true
		}
	}
	return false
}

func NextItemType(items []MaintenanceItem) string {
	for _, it := range items {
		if it.Status == ItemStatusPending {
			return it.Type
		}
	}
	return ""
}

func CanReplace(newPlan, oldPlan MaintenancePlan) bool {
	return newPlan.Priority == PriorityHighFault &&
		newPlan.Status == PlanStatusDraft &&
		newPlan.WindowID == "" &&
		oldPlan.Priority == PriorityNormal &&
		oldPlan.Status == PlanStatusScheduled &&
		newPlan.LighthouseID == oldPlan.LighthouseID
}

func ApplyInspectionResult(plan *MaintenancePlan, inspection CompletionInspection) {
	plan.Inspections = append(plan.Inspections, inspection)
	if inspection.Result == InspectionResultPass {
		plan.Status = PlanStatusCompleted
	} else {
		plan.Status = PlanStatusCalibration
		for i := range plan.Items {
			if plan.Items[i].Type == ItemTypeClean || plan.Items[i].Type == ItemTypeCalibrate {
				plan.Items[i].Status = ItemStatusPending
				plan.Items[i].CompletedAt = time.Time{}
			}
		}
	}
}
