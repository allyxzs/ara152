package main

// CLI do ARA 152 — Desenho Essencial.
import (
	"encoding/json"
	"fmt"
	"os"
)

const versao = "1.0.0"

const ajuda = `ARA 152 — Desenho Essencial (observação, formas e sombra para começar)

Uso:
  ara152 demo                  estudo demo determinístico (luz 45°/35°, plano 30 min)
  ara152 estudo <pedido.json>  estudo a partir de {angulo, elevacao, minutos, nivel}
  ara152 grafico [arquivo]     gera o gráfico SVG (padrão: assets/grafico.svg)
  ara152 serve                 interface web em http://127.0.0.1:1520
  ara152 --version             versão`

func imprimir(e Estudo) {
	fmt.Printf("Luz a %.0f° (elevação %.0f°): destaque em (%.2f, %.2f), sombra projetada de %.2f raios para %.0f°, contraste %s\n",
		e.Luz.AnguloGraus, e.Luz.ElevacaoGraus, e.Luz.DestaqueX, e.Luz.DestaqueY,
		e.Luz.SombraRaios, e.Luz.SombraDirecao, e.Luz.Contraste)
	fmt.Println(e.Luz.Leitura)
	fmt.Printf("Escala de valores: %v\n", e.Luz.Valores)
	fmt.Printf("Plano de %d min:\n", e.Total)
	for i, ex := range e.Plano {
		fmt.Printf("  %d. %s (%s) — %d min · %s\n     %s\n", i+1, ex.Nome, ex.Forma, ex.Minutos, ex.Objetivo, ex.Dica)
	}
}

func main() {
	args := os.Args[1:]
	cmd := ""
	if len(args) > 0 {
		cmd = args[0]
	}
	var err error
	switch cmd {
	case "", "-h", "--help", "ajuda":
		fmt.Println(ajuda)
	case "--version":
		fmt.Println("ara152", versao)
	case "demo":
		fmt.Println("ARA 152 · Desenho Essencial · demo 2026-12-16")
		imprimir(Demo())
	case "estudo":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "uso: ara152 estudo <pedido.json>")
			os.Exit(2)
		}
		var dados []byte
		dados, err = os.ReadFile(args[1])
		if err == nil {
			p := pedidoEstudo{Angulo: 45, Elevacao: 35, Minutos: 30, Nivel: "iniciante"}
			if err = json.Unmarshal(dados, &p); err == nil {
				var estudo Estudo
				estudo, err = MontarEstudo(p.Angulo, p.Elevacao, p.Minutos, p.Nivel)
				if err == nil {
					imprimir(estudo)
				}
			}
		}
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		err = os.WriteFile(destino, []byte(GraficoSVG()), 0o644)
		if err == nil {
			fmt.Println("gráfico escrito em", destino)
		}
	case "serve":
		err = serve()
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n\n%s\n", cmd, ajuda)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}
