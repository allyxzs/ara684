package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func pedir(t *testing.T, metodo, rota, corpo string) *httptest.ResponseRecorder {
	t.Helper()
	var leitor *strings.Reader
	if corpo != "" {
		leitor = strings.NewReader(corpo)
	} else {
		leitor = strings.NewReader("")
	}
	req := httptest.NewRequest(metodo, rota, leitor)
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, req)
	return rec
}

func TestHealthEDemo(t *testing.T) {
	rec := pedir(t, http.MethodGet, "/api/health", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("health: %d", rec.Code)
	}
	var health map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &health); err != nil {
		t.Fatal(err)
	}
	if health["ok"] != true || health["agente"] != "ara684" || health["porta"] != float64(6840) {
		t.Fatalf("health inesperado: %v", health)
	}
	rec = pedir(t, http.MethodGet, "/api/demo", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Fechar o relatório") {
		t.Fatalf("demo: %d %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "demo-nao-usar") {
		t.Fatal("demo vazou a senha (nem no fluxo devolvido à UI)")
	}
}

func TestPaginaCassete(t *testing.T) {
	rec := pedir(t, http.MethodGet, "/", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("página: %d", rec.Code)
	}
	corpo := rec.Body.String()
	for _, trecho := range []string{"Gravador de Fluxos", "REC", "PLAY", "carretel", "contador"} {
		if !strings.Contains(corpo, trecho) {
			t.Errorf("página sem %q", trecho)
		}
	}
}

func TestRepetirEValidarViaAPI(t *testing.T) {
	rec := pedir(t, http.MethodPost, "/api/repetir", demoJSON)
	if rec.Code != http.StatusOK {
		t.Fatalf("repetir: %d %s", rec.Code, rec.Body.String())
	}
	var r Relatorio
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if !r.Sucesso || r.Ok != 9 {
		t.Fatalf("relatório inesperado: %+v", r)
	}
	rec = pedir(t, http.MethodPost, "/api/validar", `{"nome":"x","passos":[]}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("validar inválido deveria dar 400: %d", rec.Code)
	}
	rec = pedir(t, http.MethodGet, "/api/repetir", "")
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET em /api/repetir deveria dar 405: %d", rec.Code)
	}
	rec = pedir(t, http.MethodGet, "/nada", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("rota desconhecida deveria dar 404: %d", rec.Code)
	}
}

func TestEditarViaAPI(t *testing.T) {
	corpo := `{"fluxo":` + demoJSON + `,"operacao":"remover","passo_id":"esperar-carregar"}`
	rec := pedir(t, http.MethodPost, "/api/editar", corpo)
	if rec.Code != http.StatusOK {
		t.Fatalf("editar: %d %s", rec.Code, rec.Body.String())
	}
	var resposta struct {
		Fluxo     Fluxo     `json:"fluxo"`
		Validacao Validacao `json:"validacao"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resposta); err != nil {
		t.Fatal(err)
	}
	if len(resposta.Fluxo.Passos) != 8 || !resposta.Validacao.Valido {
		t.Fatalf("edição inesperada: %d passos, válido=%v",
			len(resposta.Fluxo.Passos), resposta.Validacao.Valido)
	}
	corpo = `{"fluxo":` + demoJSON + `,"operacao":"rebobinar"}`
	rec = pedir(t, http.MethodPost, "/api/editar", corpo)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("operação desconhecida deveria dar 400: %d", rec.Code)
	}
}
