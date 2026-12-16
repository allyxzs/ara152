package main

import (
	"math"
	"testing"
)

func TestLuzDemo(t *testing.T) {
	luz, err := EstudarLuz(45, 35)
	if err != nil {
		t.Fatal(err)
	}
	if luz.SombraRaios != 1.43 {
		t.Errorf("sombra = %.2f raios, esperado 1.43", luz.SombraRaios)
	}
	if luz.SombraDirecao != 225 {
		t.Errorf("direção da sombra = %.0f, esperado 225", luz.SombraDirecao)
	}
	if luz.DestaqueX <= 0 || luz.DestaqueY >= 0 {
		t.Errorf("destaque deveria estar no quadrante superior direito: (%.2f, %.2f)", luz.DestaqueX, luz.DestaqueY)
	}
	if len(luz.Valores) != 5 {
		t.Errorf("escala deveria ter 5 valores")
	}
}

func TestLuzBaixaSombraLonga(t *testing.T) {
	baixa, _ := EstudarLuz(0, 10)
	alta, _ := EstudarLuz(0, 80)
	if baixa.SombraRaios <= alta.SombraRaios {
		t.Errorf("luz baixa deveria projetar sombra mais longa: %.2f vs %.2f", baixa.SombraRaios, alta.SombraRaios)
	}
	if baixa.Contraste == alta.Contraste {
		t.Errorf("contrastes deveriam diferir")
	}
	if _, err := EstudarLuz(400, 35); err == nil {
		t.Error("ângulo inválido deveria falhar")
	}
	if _, err := EstudarLuz(45, 2); err == nil {
		t.Error("elevação inválida deveria falhar")
	}
}

func TestEscalaValores(t *testing.T) {
	tons, err := EscalaValores(5)
	if err != nil || tons[0] != "#f2f2f2" || tons[4] != "#121212" {
		t.Errorf("tons inesperados: %v (%v)", tons, err)
	}
	if _, err := EscalaValores(2); err == nil {
		t.Error("escala com 2 tons deveria falhar")
	}
}

func TestPerspectivaEProporcao(t *testing.T) {
	x, y, err := Projetar(10, 5, 10, 10)
	if err != nil || x != 5 || y != 2.5 {
		t.Errorf("projeção = (%.2f, %.2f), esperado (5, 2.5)", x, y)
	}
	cabecas, err := ProporcaoCabecas(175, 25)
	if err != nil || math.Abs(cabecas-7) > 0.01 {
		t.Errorf("proporção = %.2f cabeças, esperado 7", cabecas)
	}
	if _, err := ProporcaoCabecas(100, 100); err == nil {
		t.Error("cabeça do tamanho da altura deveria falhar")
	}
}

func TestPlanoExercicios(t *testing.T) {
	plano, err := PlanoExercicios(30, "iniciante")
	if err != nil {
		t.Fatal(err)
	}
	total := 0
	for _, e := range plano {
		total += e.Minutos
		if e.Minutos < 2 {
			t.Errorf("exercício %s com só %d min", e.Nome, e.Minutos)
		}
	}
	if total != 30 {
		t.Errorf("plano soma %d min, esperado 30", total)
	}
	if _, err := PlanoExercicios(30, "mestre"); err == nil {
		t.Error("nível inválido deveria falhar")
	}
	if _, err := PlanoExercicios(5, "iniciante"); err == nil {
		t.Error("tempo curto demais deveria falhar")
	}
}

func TestDemoEGraficoDeterministicos(t *testing.T) {
	if Demo().Luz.SombraRaios != Demo().Luz.SombraRaios || Demo().Total != 30 {
		t.Error("demo não determinística")
	}
	if GraficoSVG() != GraficoSVG() {
		t.Error("gráfico não determinístico")
	}
}
