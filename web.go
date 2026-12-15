package main

import (
	"encoding/json"
	"net/http"
)

const Porta = 5090

func NovoServidor() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(PaginaHTML))
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, map[string]any{"ok": true, "agente": "ara509", "porta": Porta})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		resumo, _ := Organizar(CadernoDemo(), DataDemo)
		escreverJSON(w, resumo)
	})
	mux.HandleFunc("/api/organizar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "use POST", http.StatusMethodNotAllowed)
			return
		}
		var corpo struct {
			Caderno    Caderno `json:"caderno"`
			Referencia string  `json:"referencia"`
		}
		if err := json.NewDecoder(r.Body).Decode(&corpo); err != nil {
			escreverJSONStatus(w, http.StatusBadRequest, map[string]any{"erro": "JSON inválido"})
			return
		}
		if corpo.Referencia == "" {
			corpo.Referencia = DataDemo
		}
		resumo, err := Organizar(corpo.Caderno, corpo.Referencia)
		if err != nil {
			escreverJSONStatus(w, http.StatusBadRequest, map[string]any{"erro": err.Error()})
			return
		}
		escreverJSON(w, resumo)
	})
	mux.HandleFunc("/api/gestacao", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "use POST", http.StatusMethodNotAllowed)
			return
		}
		var corpo struct {
			DUM        string `json:"dum"`
			DPP        string `json:"dpp"`
			Referencia string `json:"referencia"`
		}
		if err := json.NewDecoder(r.Body).Decode(&corpo); err != nil {
			escreverJSONStatus(w, http.StatusBadRequest, map[string]any{"erro": "JSON inválido"})
			return
		}
		if corpo.Referencia == "" {
			corpo.Referencia = DataDemo
		}
		g, err := CalcularGestacao(corpo.DUM, corpo.DPP, corpo.Referencia)
		if err != nil {
			escreverJSONStatus(w, http.StatusBadRequest, map[string]any{"erro": err.Error()})
			return
		}
		escreverJSON(w, map[string]any{"gestacao": g, "ressalva": Ressalva})
	})
	return mux
}

func escreverJSON(w http.ResponseWriter, v any) { escreverJSONStatus(w, http.StatusOK, v) }

func escreverJSONStatus(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
