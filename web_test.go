package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	novoHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("health = %d", rec.Code)
	}
	var corpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if corpo["status"] != "ok" || corpo["agente"] != "ara900" {
		t.Errorf("health inesperado: %v", corpo)
	}
}

func TestPaginaEDemo(t *testing.T) {
	rec := httptest.NewRecorder()
	novoHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Central de Despacho") {
		t.Errorf("página = %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "agentes simulados") {
		t.Error("página sem o rótulo de simulação")
	}
	rec = httptest.NewRecorder()
	novoHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/demo", nil))
	var r Resultado
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if r.MakespanMin != 187 {
		t.Errorf("demo makespan = %d", r.MakespanMin)
	}
}

func TestPlanejarViaAPI(t *testing.T) {
	corpo := `{"agentes":[{"nome":"A","capacidades":["x"],"velocidade":1}],
		"tarefas":[{"id":"T1","titulo":"um","capacidade":"x","duracao_min":20,"depende_de":[]},
		           {"id":"T2","titulo":"dois","capacidade":"x","duracao_min":10,"depende_de":["T1"]}]}`
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/planejar", strings.NewReader(corpo))
	novoHandler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("planejar = %d: %s", rec.Code, rec.Body.String())
	}
	var r Resultado
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if r.MakespanMin != 30 {
		t.Errorf("makespan = %d, esperado 30", r.MakespanMin)
	}
}

func TestPlanejarInvalido(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/planejar", strings.NewReader(`{"agentes":[],"tarefas":[]}`))
	novoHandler().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("esperado 400, veio %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	novoHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/nada", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("esperado 404, veio %d", rec.Code)
	}
}
