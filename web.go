package main

// Servidor local do ARA 152 — somente 127.0.0.1:1520, só biblioteca padrão.
import (
	"encoding/json"
	"fmt"
	"net/http"
)

const porta = 1520

type pedidoEstudo struct {
	Angulo   float64 `json:"angulo"`
	Elevacao float64 `json:"elevacao"`
	Minutos  int     `json:"minutos"`
	Nivel    string  `json:"nivel"`
}

func escreverJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && r.URL.Path != "/index.html" {
			escreverJSON(w, http.StatusNotFound, map[string]string{"erro": "rota não encontrada"})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, pagina)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, http.StatusOK, map[string]any{"ok": true, "agente": "ara152", "porta": porta})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, http.StatusOK, Demo())
	})
	mux.HandleFunc("/api/estudo", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			escreverJSON(w, http.StatusMethodNotAllowed, map[string]string{"erro": "use POST"})
			return
		}
		p := pedidoEstudo{Angulo: 45, Elevacao: 35, Minutos: 30, Nivel: "iniciante"}
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": "JSON inválido"})
			return
		}
		estudo, err := MontarEstudo(p.Angulo, p.Elevacao, p.Minutos, p.Nivel)
		if err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": err.Error()})
			return
		}
		escreverJSON(w, http.StatusOK, estudo)
	})
	return mux
}

func serve() error {
	fmt.Printf("ARA 152 Desenho Essencial em http://127.0.0.1:%d (Ctrl+C para sair)\n", porta)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", porta), novoMux())
}
