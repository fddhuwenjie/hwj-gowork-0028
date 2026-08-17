package httpapi_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"lighthouse-service/internal/clock"
	"lighthouse-service/internal/domain"
	"lighthouse-service/internal/httpapi"
	"lighthouse-service/internal/service"
	"lighthouse-service/internal/store"
)

func TestCompleteItemAndListPlansRoutes(t *testing.T) {
	st := store.NewMemoryStore()
	svc := service.NewService(st, clock.RealClock{})
	h := httpapi.NewHandler(svc)
	lighthouse, err := svc.RegisterLighthouse("测试灯塔", 1, 30)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := svc.CreatePlan(lighthouse.ID, domain.PriorityNormal, time.Now().Add(24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now().Add(time.Hour)
	if err := svc.OccupyWindow(plan.ID, start, start.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := svc.StartPlan(plan.ID); err != nil {
		t.Fatal(err)
	}

	complete := httptest.NewRequest(http.MethodPost, "/plans/"+plan.ID+"/items/check/complete", bytes.NewReader(nil))
	completeResult := httptest.NewRecorder()
	h.ServeHTTP(completeResult, complete)
	if completeResult.Code != http.StatusOK {
		t.Fatalf("complete item status = %d, body = %s", completeResult.Code, completeResult.Body.String())
	}

	list := httptest.NewRequest(http.MethodGet, "/plans?lighthouse_id="+lighthouse.ID, nil)
	listResult := httptest.NewRecorder()
	h.ServeHTTP(listResult, list)
	if listResult.Code != http.StatusOK {
		t.Fatalf("list plans status = %d, body = %s", listResult.Code, listResult.Body.String())
	}
	var plans []domain.MaintenancePlan
	if err := json.NewDecoder(listResult.Body).Decode(&plans); err != nil {
		t.Fatal(err)
	}
	if len(plans) != 1 || plans[0].ID != plan.ID || plans[0].Items[0].Status != domain.ItemStatusDone {
		t.Fatalf("unexpected plan list: %+v", plans)
	}
}
