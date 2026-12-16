package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthEDemo(t *testing.T) {
	srv := httptest.NewServer(novoMux())
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var health map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&health); err != nil {
		t.Fatal(err)
	}
	if health["ok"] != true || health["agente"] != "ara152" || health["porta"] != float64(1520) {
		t.Errorf("health inesperado: %v", health)
	}

	resp, err = http.Get(srv.URL + "/api/demo")
	if err != nil {
		t.Fatal(err)
	}
	var demo Estudo
	if err := json.NewDecoder(resp.Body).Decode(&demo); err != nil {
		t.Fatal(err)
	}
	if demo.Agente != "ara152" || demo.Total != 30 || len(demo.Plano) == 0 {
		t.Errorf("demo inesperada: %+v", demo)
	}
}

func TestPaginaEPostEstudo(t *testing.T) {
	srv := httptest.NewServer(novoMux())
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 200000)
	n, _ := resp.Body.Read(buf)
	pagina := string(buf[:n])
	if !strings.Contains(pagina, "Desenho Essencial") || !strings.Contains(pagina, "esfera") {
		t.Error("página sem título ou sem a esfera herói")
	}

	resp, err = http.Post(srv.URL+"/api/estudo", "application/json",
		strings.NewReader(`{"angulo":120,"elevacao":20,"minutos":45,"nivel":"intermediario"}`))
	if err != nil {
		t.Fatal(err)
	}
	var estudo Estudo
	if err := json.NewDecoder(resp.Body).Decode(&estudo); err != nil {
		t.Fatal(err)
	}
	if estudo.Total != 45 || estudo.Luz.AnguloGraus != 120 {
		t.Errorf("estudo inesperado: %+v", estudo.Luz)
	}

	resp, err = http.Post(srv.URL+"/api/estudo", "application/json",
		strings.NewReader(`{"angulo":999,"elevacao":20,"minutos":45,"nivel":"iniciante"}`))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("pedido inválido deveria dar 400, deu %d", resp.StatusCode)
	}
}
