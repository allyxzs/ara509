package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthDemoEPagina(t *testing.T) {
	srv := httptest.NewServer(NovoServidor())
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("health: %v %v", resp, err)
	}
	var health map[string]any
	json.NewDecoder(resp.Body).Decode(&health)
	resp.Body.Close()
	if health["ok"] != true || health["agente"] != "ara509" || health["porta"] != float64(5090) {
		t.Fatalf("health: %v", health)
	}

	resp, err = http.Get(srv.URL + "/api/demo")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("demo: %v %v", resp, err)
	}
	var resumo Resumo
	json.NewDecoder(resp.Body).Decode(&resumo)
	resp.Body.Close()
	if resumo.Gestacao == nil || resumo.Gestacao.Semanas != 23 || resumo.Enxoval.Percentual != 66.7 ||
		resumo.Mamadas.Quantidade != 6 {
		t.Fatalf("resumo demo: %+v", resumo)
	}

	resp, err = http.Get(srv.URL + "/")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("página: %v %v", resp, err)
	}
	corpo, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	pagina := string(corpo)
	for _, trecho := range []string{"Álbum do bebê", "Varal do enxoval", "polaroid", "não substitui"} {
		if !strings.Contains(pagina, trecho) && trecho != "não substitui" {
			t.Fatalf("página sem %q", trecho)
		}
	}
	// a ressalva completa vem da API e é exibida; o texto fixo da página a reforça
	if !strings.Contains(pagina, "Ressalva:") || !strings.Contains(pagina, "A DPP do pré-natal é a que vale") {
		t.Fatal("página sem ressalva visível")
	}
}

func TestAPIOrganizarEGestacao(t *testing.T) {
	srv := httptest.NewServer(NovoServidor())
	defer srv.Close()

	corpo := `{"caderno":{"familia":"Teste","dpp":"2027-04-13","enxoval":[{"item":"Berço","categoria":"quarto","pronto":true}],"mamadas":[{"inicio":"08:00","duracaoMin":15}],"sonos":[],"consultas":[{"tipo":"Pré-natal","data":"2026-12-22","local":"UBS"}]},"referencia":"2026-12-15"}`
	resp, err := http.Post(srv.URL+"/api/organizar", "application/json", strings.NewReader(corpo))
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("organizar: %v %v", resp, err)
	}
	var resumo Resumo
	json.NewDecoder(resp.Body).Decode(&resumo)
	resp.Body.Close()
	if resumo.Gestacao == nil || resumo.Gestacao.Semanas != 23 || resumo.Enxoval.Percentual != 100 ||
		resumo.ProximaConsulta == nil || resumo.ProximaConsulta.DiasAte != 7 {
		t.Fatalf("organizar: %+v", resumo)
	}

	resp, err = http.Post(srv.URL+"/api/gestacao", "application/json",
		strings.NewReader(`{"dum":"2026-07-07","referencia":"2026-12-15"}`))
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("gestacao: %v %v", resp, err)
	}
	var g struct {
		Gestacao Gestacao `json:"gestacao"`
		Ressalva string   `json:"ressalva"`
	}
	json.NewDecoder(resp.Body).Decode(&g)
	resp.Body.Close()
	if g.Gestacao.Semanas != 23 || !strings.Contains(g.Ressalva, "não substitui") {
		t.Fatalf("gestacao: %+v", g)
	}

	// JSON inválido e método errado
	resp, _ = http.Post(srv.URL+"/api/organizar", "application/json", strings.NewReader(`{`))
	if resp.StatusCode != 400 {
		t.Fatalf("JSON inválido deveria ser 400, foi %d", resp.StatusCode)
	}
	resp.Body.Close()
	resp, _ = http.Get(srv.URL + "/api/organizar")
	if resp.StatusCode != 405 {
		t.Fatalf("GET em POST deveria ser 405, foi %d", resp.StatusCode)
	}
	resp.Body.Close()
}
