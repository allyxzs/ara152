package main

// ARA 152 — Desenho Essencial: núcleo (luz, sombra, valores, formas).
import (
	"fmt"
	"math"
	"sort"
)

// EstudoLuz descreve como a luz modela uma esfera — o exercício nº 1 do desenho.
type EstudoLuz struct {
	AnguloGraus   float64  `json:"angulo_graus"`   // direção de onde a luz vem (0=direita, 90=topo)
	ElevacaoGraus float64  `json:"elevacao_graus"` // altura da luz sobre o horizonte
	DestaqueX     float64  `json:"destaque_x"`     // posição do brilho máximo, -1..1
	DestaqueY     float64  `json:"destaque_y"`
	SombraRaios   float64  `json:"sombra_raios"` // comprimento da sombra projetada, em raios da esfera
	SombraDirecao float64  `json:"sombra_direcao_graus"`
	Contraste     string   `json:"contraste"`
	Valores       []string `json:"valores"` // escala de cinzas do claro ao escuro
	Leitura       string   `json:"leitura"`
}

func arredonda(v float64, casas int) float64 {
	p := math.Pow(10, float64(casas))
	return math.Round(v*p) / p
}

// EscalaValores devolve n tons de cinza equidistantes (hex), do claro ao escuro.
func EscalaValores(n int) ([]string, error) {
	if n < 3 || n > 9 {
		return nil, fmt.Errorf("a escala de valores deve ter de 3 a 9 tons")
	}
	tons := make([]string, n)
	for i := 0; i < n; i++ {
		v := 242 - int(math.Round(float64(i)*224/float64(n-1)))
		tons[i] = fmt.Sprintf("#%02x%02x%02x", v, v, v)
	}
	return tons, nil
}

func EstudarLuz(angulo, elevacao float64) (EstudoLuz, error) {
	if angulo < 0 || angulo > 360 {
		return EstudoLuz{}, fmt.Errorf("angulo deve estar entre 0 e 360 graus")
	}
	if elevacao < 5 || elevacao > 85 {
		return EstudoLuz{}, fmt.Errorf("elevacao deve estar entre 5 e 85 graus")
	}
	rad := angulo * math.Pi / 180
	// Brilho máximo: deslocado na direção da luz, mais perto da borda com luz baixa.
	alcance := 0.35 + 0.5*(1-elevacao/90)
	valores, _ := EscalaValores(5)
	contraste, leitura := "médio", "Luz equilibrada: terminador suave, ótima para estudar a forma."
	switch {
	case elevacao < 25:
		contraste = "alto (dramático)"
		leitura = "Luz baixa e rasante: sombras longas e textura em evidência — clima de fim de tarde."
	case elevacao > 60:
		contraste = "baixo (suave)"
		leitura = "Luz alta, quase de meio-dia: sombra curta embaixo, forma mais plana."
	}
	return EstudoLuz{
		AnguloGraus:   angulo,
		ElevacaoGraus: elevacao,
		DestaqueX:     arredonda(math.Cos(rad)*alcance, 2),
		DestaqueY:     arredonda(-math.Sin(rad)*alcance, 2),
		SombraRaios:   arredonda(1/math.Tan(elevacao*math.Pi/180), 2),
		SombraDirecao: math.Mod(angulo+180, 360),
		Contraste:     contraste,
		Valores:       valores,
		Leitura:       leitura,
	}, nil
}

// Projetar aplica perspectiva de um ponto: (x,y) num plano a profundidade z,
// com distância focal f. Quanto maior z, mais perto do ponto de fuga (0,0).
func Projetar(x, y, z, f float64) (float64, float64, error) {
	if z < 0 || f <= 0 {
		return 0, 0, fmt.Errorf("z deve ser >= 0 e a distância focal > 0")
	}
	escala := f / (f + z)
	return arredonda(x*escala, 3), arredonda(y*escala, 3), nil
}

// ProporcaoCabecas: quantas "cabeças" cabem numa altura (método clássico de proporção).
func ProporcaoCabecas(alturaCm, cabecaCm float64) (float64, error) {
	if alturaCm <= 0 || cabecaCm <= 0 || cabecaCm >= alturaCm {
		return 0, fmt.Errorf("informe altura e tamanho de cabeça válidos (cabeça menor que a altura)")
	}
	return arredonda(alturaCm/cabecaCm, 2), nil
}

type Exercicio struct {
	Nome     string `json:"nome"`
	Forma    string `json:"forma"`
	Minutos  int    `json:"minutos"`
	Objetivo string `json:"objetivo"`
	Dica     string `json:"dica"`
}

var catalogo = []struct {
	nome, forma, objetivo, dica string
	peso                        int
	niveis                      []string
}{
	{"Esfera com luz lateral", "esfera", "valores e terminador", "Marque o destaque, o terminador e a luz refletida antes de sombrear.", 3, []string{"iniciante", "intermediario", "avancado"}},
	{"Cubo em dois pontos de fuga", "cubo", "perspectiva", "Todas as arestas paralelas correm para o mesmo ponto de fuga.", 3, []string{"iniciante", "intermediario", "avancado"}},
	{"Cilindro deitado e em pé", "cilindro", "elipses", "A elipse abre conforme o cilindro se aproxima da linha do olhar.", 2, []string{"iniciante", "intermediario"}},
	{"Cone e sombra projetada", "cone", "sombra projetada", "A sombra sai da base e foge na direção oposta à luz.", 2, []string{"iniciante", "intermediario"}},
	{"Escala de 5 valores", "valores", "controle de tom", "Preencha 5 caixinhas do branco ao preto sem pular degrau.", 2, []string{"iniciante"}},
	{"Natureza-morta de 3 objetos", "composição", "observação", "Desenhe primeiro as formas grandes; detalhe só no fim.", 4, []string{"intermediario", "avancado"}},
	{"Desenho de gesto (30s cada)", "figura", "soltura", "Capture a linha de ação, não o contorno.", 2, []string{"intermediario", "avancado"}},
	{"Contorno cego", "observação", "olho-mão", "Olhe só para o objeto, nunca para o papel.", 2, []string{"iniciante", "intermediario", "avancado"}},
	{"Copia de mestre em valores", "valores", "leitura de luz", "Reduza a obra a 3 valores: claro, meio e escuro.", 3, []string{"avancado"}},
}

// PlanoExercicios distribui os minutos entre exercícios do nível, proporcional ao peso.
func PlanoExercicios(minutos int, nivel string) ([]Exercicio, error) {
	if minutos < 10 || minutos > 240 {
		return nil, fmt.Errorf("minutos deve estar entre 10 e 240")
	}
	if nivel != "iniciante" && nivel != "intermediario" && nivel != "avancado" {
		return nil, fmt.Errorf("nivel deve ser iniciante, intermediario ou avancado")
	}
	type item = struct {
		nome, forma, objetivo, dica string
		peso                        int
		niveis                      []string
	}
	var escolhidos []item
	pesoTotal := 0
	for _, c := range catalogo {
		for _, n := range c.niveis {
			if n == nivel {
				escolhidos = append(escolhidos, c)
				pesoTotal += c.peso
			}
		}
	}
	plano := make([]Exercicio, 0, len(escolhidos))
	restante := minutos
	for i, c := range escolhidos {
		m := minutos * c.peso / pesoTotal
		if i == len(escolhidos)-1 {
			m = restante
		}
		if m < 2 {
			m = 2
		}
		restante -= m
		plano = append(plano, Exercicio{c.nome, c.forma, m, c.objetivo, c.dica})
	}
	sort.SliceStable(plano, func(i, j int) bool { return plano[i].Minutos > plano[j].Minutos })
	return plano, nil
}

type Estudo struct {
	Agente string      `json:"agente"`
	Nome   string      `json:"nome"`
	Data   string      `json:"data_referencia"`
	Luz    EstudoLuz   `json:"luz"`
	Plano  []Exercicio `json:"plano"`
	Total  int         `json:"total_minutos"`
}

func MontarEstudo(angulo, elevacao float64, minutos int, nivel string) (Estudo, error) {
	luz, err := EstudarLuz(angulo, elevacao)
	if err != nil {
		return Estudo{}, err
	}
	plano, err := PlanoExercicios(minutos, nivel)
	if err != nil {
		return Estudo{}, err
	}
	total := 0
	for _, e := range plano {
		total += e.Minutos
	}
	return Estudo{"ara152", "Desenho Essencial", "2026-12-16", luz, plano, total}, nil
}

func Demo() Estudo {
	e, err := MontarEstudo(45, 35, 30, "iniciante")
	if err != nil {
		panic(err)
	}
	return e
}
