package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func requisitar(t *testing.T, metodo, caminho, corpo string) *httptest.ResponseRecorder {
	t.Helper()
	var leitor *strings.Reader
	if corpo != "" {
		leitor = strings.NewReader(corpo)
	} else {
		leitor = strings.NewReader("")
	}
	req := httptest.NewRequest(metodo, caminho, leitor)
	rec := httptest.NewRecorder()
	novoHandler().ServeHTTP(rec, req)
	return rec
}

func TestHealth(t *testing.T) {
	rec := requisitar(t, http.MethodGet, "/api/health", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("health: status %d", rec.Code)
	}
	var corpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if corpo["ok"] != true || corpo["agente"] != "ara944" || corpo["porta"] != float64(9440) {
		t.Errorf("health inesperado: %v", corpo)
	}
}

func TestDemoAPI(t *testing.T) {
	rec := requisitar(t, http.MethodGet, "/api/demo", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("demo: status %d", rec.Code)
	}
	var resultado ResultadoDemo
	if err := json.Unmarshal(rec.Body.Bytes(), &resultado); err != nil {
		t.Fatal(err)
	}
	if len(resultado.Relatorios) != 3 {
		t.Fatalf("esperava 3 relatórios, veio %d", len(resultado.Relatorios))
	}
	if !strings.Contains(resultado.Ressalva, "NÃO prova autenticidade") {
		t.Error("demo sem ressalva")
	}
}

func TestAnalisarAPI(t *testing.T) {
	dados, err := json.Marshal(AmostrasDemo()[1]) // com artefatos
	if err != nil {
		t.Fatal(err)
	}
	rec := requisitar(t, http.MethodPost, "/api/analisar", string(dados))
	if rec.Code != http.StatusOK {
		t.Fatalf("analisar: status %d corpo %s", rec.Code, rec.Body.String())
	}
	var resposta struct {
		Relatorios []Relatorio `json:"relatorios"`
		Ressalva   string      `json:"ressalva"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resposta); err != nil {
		t.Fatal(err)
	}
	if len(resposta.Relatorios) != 1 || resposta.Relatorios[0].Escore < 60 {
		t.Errorf("resposta inesperada: %+v", resposta.Relatorios)
	}
	if !strings.Contains(resposta.Ressalva, "NÃO prova autenticidade") {
		t.Error("analisar sem ressalva")
	}
}

func TestAnalisarAPIErros(t *testing.T) {
	if rec := requisitar(t, http.MethodGet, "/api/analisar", ""); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET /api/analisar: status %d", rec.Code)
	}
	if rec := requisitar(t, http.MethodPost, "/api/analisar", "{quebrado"); rec.Code != http.StatusBadRequest {
		t.Errorf("JSON quebrado: status %d", rec.Code)
	}
	invalida := `{"nome":"X","tipo":"video","quadros":[],"metadados":{}}`
	if rec := requisitar(t, http.MethodPost, "/api/analisar", invalida); rec.Code != http.StatusBadRequest {
		t.Errorf("amostra inválida: status %d", rec.Code)
	}
}

func TestPagina(t *testing.T) {
	rec := requisitar(t, http.MethodGet, "/", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("página: status %d", rec.Code)
	}
	corpo := rec.Body.String()
	for _, trecho := range []string{
		"Laboratório Forense", "mesa-de-luz", "NÃO PROVA AUTENTICIDADE",
		"/api/demo", "/api/analisar", "prancheta",
	} {
		if !strings.Contains(corpo, trecho) {
			t.Errorf("página sem %q", trecho)
		}
	}
	if rec := requisitar(t, http.MethodGet, "/nada", ""); rec.Code != http.StatusNotFound {
		t.Errorf("rota desconhecida: status %d", rec.Code)
	}
}
