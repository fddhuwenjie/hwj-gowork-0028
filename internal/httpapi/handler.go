package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"lighthouse-service/internal/domain"
	"lighthouse-service/internal/service"
)

type Handler struct {
	svc *service.Service
}

func NewHandler(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	path := strings.TrimPrefix(r.URL.Path, "/")
	parts := strings.Split(path, "/")

	switch {
	case r.Method == http.MethodPost && len(parts) == 1 && parts[0] == "lighthouses":
		h.registerLighthouse(w, r)
	case r.Method == http.MethodPost && len(parts) == 3 && parts[0] == "lighthouses" && parts[2] == "components":
		h.registerComponent(w, r, parts[1])
	case r.Method == http.MethodPost && len(parts) == 1 && parts[0] == "plans":
		h.createPlan(w, r)
	case r.Method == http.MethodPost && len(parts) == 3 && parts[0] == "plans" && parts[2] == "occupy":
		h.occupyWindow(w, r, parts[1])
	case r.Method == http.MethodPost && len(parts) == 3 && parts[0] == "plans" && parts[2] == "start":
		h.startPlan(w, r, parts[1])
	case r.Method == http.MethodPost && len(parts) == 5 && parts[0] == "plans" && parts[2] == "items" && parts[4] == "complete":
		h.completeItem(w, r, parts[1], parts[3])
	case r.Method == http.MethodPost && len(parts) == 3 && parts[0] == "plans" && parts[2] == "inspection":
		h.inspect(w, r, parts[1])
	case r.Method == http.MethodPost && len(parts) == 2 && parts[0] == "plans" && parts[1] == "replace":
		h.replace(w, r)
	case r.Method == http.MethodGet && len(parts) == 2 && parts[0] == "plans" && parts[1] == "impacting":
		h.getImpactingPlans(w, r)
	case r.Method == http.MethodGet && len(parts) == 1 && parts[0] == "overdue-summary":
		h.getOverdueSummary(w, r)
	case r.Method == http.MethodGet && len(parts) == 1 && parts[0] == "plans":
		h.listPlans(w, r, r.URL.Query().Get("lighthouse_id"))
	case r.Method == http.MethodGet && len(parts) == 2 && parts[0] == "plans":
		h.getPlan(w, r, parts[1])
	default:
		writeError(w, http.StatusNotFound, "未找到路径")
	}
}

func decodeBody(r *http.Request, v interface{}) error {
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(v)
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func (h *Handler) registerLighthouse(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name                    string `json:"name"`
		Level                   int    `json:"level"`
		MaintenanceIntervalDays int    `json:"maintenance_interval_days"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	lh, err := h.svc.RegisterLighthouse(req.Name, req.Level, req.MaintenanceIntervalDays)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, lh)
}

func (h *Handler) registerComponent(w http.ResponseWriter, r *http.Request, lighthouseID string) {
	var req struct {
		Name             string    `json:"name"`
		Status           string    `json:"status"`
		LastMaintainedAt time.Time `json:"last_maintained_at"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	comp, err := h.svc.RegisterComponent(lighthouseID, req.Name, req.Status, req.LastMaintainedAt)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, comp)
}

func (h *Handler) createPlan(w http.ResponseWriter, r *http.Request) {
	var req struct {
		LighthouseID string    `json:"lighthouse_id"`
		Priority     string    `json:"priority"`
		DueDate      time.Time `json:"due_date"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	plan, err := h.svc.CreatePlan(req.LighthouseID, req.Priority, req.DueDate)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, plan)
}

func (h *Handler) occupyWindow(w http.ResponseWriter, r *http.Request, planID string) {
	var req struct {
		Start time.Time `json:"start"`
		End   time.Time `json:"end"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.svc.OccupyWindow(planID, req.Start, req.End); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) startPlan(w http.ResponseWriter, r *http.Request, planID string) {
	if err := h.svc.StartPlan(planID); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) completeItem(w http.ResponseWriter, r *http.Request, planID, itemType string) {
	if err := h.svc.CompleteItem(planID, itemType); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) inspect(w http.ResponseWriter, r *http.Request, planID string) {
	var req struct {
		Result string `json:"result"`
		Note   string `json:"note"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.svc.Inspect(planID, req.Result, req.Note); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) replace(w http.ResponseWriter, r *http.Request) {
	var req struct {
		NewPlanID string    `json:"new_plan_id"`
		OldPlanID string    `json:"old_plan_id"`
		Start     time.Time `json:"start"`
		End       time.Time `json:"end"`
	}
	if err := decodeBody(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.svc.ReplaceWithHighPriority(req.NewPlanID, req.OldPlanID, req.Start, req.End); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) getPlan(w http.ResponseWriter, r *http.Request, planID string) {
	plan, err := h.svc.GetPlan(planID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, plan)
}

func (h *Handler) listPlans(w http.ResponseWriter, r *http.Request, lighthouseID string) {
	plans, err := h.svc.ListPlans(lighthouseID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, plans)
}

func (h *Handler) getImpactingPlans(w http.ResponseWriter, r *http.Request) {
	plans, err := h.svc.GetImpactingPlans()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, plans)
}

func (h *Handler) getOverdueSummary(w http.ResponseWriter, r *http.Request) {
	summary, err := h.svc.GetOverdueSummary()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, summary)
}

var _ = domain.MaintenancePlan{}
