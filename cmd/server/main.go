package main

import (
	"log"
	"net/http"
	"os"

	"lighthouse-service/internal/clock"
	"lighthouse-service/internal/httpapi"
	"lighthouse-service/internal/service"
	"lighthouse-service/internal/store"
)

func main() {
	st := store.NewMemoryStore()
	clk := clock.RealClock{}
	svc := service.NewService(st, clk)
	handler := httpapi.NewHandler(svc)

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}
	log.Printf("灯塔透镜保养排程服务监听 %s", addr)
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatal(err)
	}
}
