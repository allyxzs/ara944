package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const portaPadrao = 9440

func escreverJSON(w http.ResponseWriter, status int, valor any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(valor)
}

func novoHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			escreverJSON(w, http.StatusNotFound, map[string]string{"erro": "rota desconhecida"})
			return
		}
		if r.Method != http.MethodGet {
			escreverJSON(w, http.StatusMethodNotAllowed, map[string]string{"erro": "método não permitido"})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = io.WriteString(w, paginaHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			escreverJSON(w, http.StatusMethodNotAllowed, map[string]string{"erro": "método não permitido"})
			return
		}
		escreverJSON(w, http.StatusOK, map[string]any{
			"ok": true, "agente": "ara944", "porta": portaPadrao,
		})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			escreverJSON(w, http.StatusMethodNotAllowed, map[string]string{"erro": "método não permitido"})
			return
		}
		resultado, err := Demo()
		if err != nil {
			escreverJSON(w, http.StatusInternalServerError, map[string]string{"erro": err.Error()})
			return
		}
		escreverJSON(w, http.StatusOK, resultado)
	})
	mux.HandleFunc("/api/analisar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			escreverJSON(w, http.StatusMethodNotAllowed, map[string]string{"erro": "use POST"})
			return
		}
		corpo, err := io.ReadAll(io.LimitReader(r.Body, 256<<10))
		if err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": "não consegui ler o corpo"})
			return
		}
		amostras, err := decodificarAmostras(corpo)
		if err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": err.Error()})
			return
		}
		relatorios, err := AnalisarVarias(amostras)
		if err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": err.Error()})
			return
		}
		escreverJSON(w, http.StatusOK, map[string]any{
			"relatorios": relatorios, "ressalva": ressalva,
		})
	})
	return mux
}

func servir(porta int) error {
	endereco := fmt.Sprintf("127.0.0.1:%d", porta)
	fmt.Printf("ARA 944 — laboratório forense em http://%s (só nesta máquina)\n", endereco)
	fmt.Println(ressalva)
	return http.ListenAndServe(endereco, novoHandler())
}
