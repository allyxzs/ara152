# ARA 152 — Desenho Essencial

![Demonstração do ARA 152](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="Logo: esfera sombreada com um sol âmbar">

**Observação, formas e sombra para começar — veja a luz antes de desenhar, sem sair da sua máquina.**

O ARA 152 estuda o exercício nº 1 de quem aprende a desenhar: a esfera
iluminada. Você move a direção e a altura da luz e ele mostra onde cai o
destaque, quão longa fica a sombra projetada, qual o contraste da cena e a
escala de 5 valores para sombrear — além de montar um plano de exercícios
de formas (esfera, cubo, cilindro, cone…) para os minutos que você tem.
Em Go, só biblioteca padrão, 100% local.

## O que ele faz

- **Estudo de luz** — direção (0–360°) e elevação (5–85°) viram posição do
  destaque, comprimento da sombra projetada em raios da esfera
  (`1/tan(elevação)`), direção da sombra e leitura do contraste
  (dramático, equilibrado ou suave).
- **Escala de valores** — 3 a 9 tons equidistantes do claro ao escuro.
- **Perspectiva de um ponto** — projeta pontos 3D para a tela e mostra o
  encolhimento rumo ao ponto de fuga.
- **Proporção em cabeças** — o método clássico de medir a figura.
- **Plano de exercícios** — distribui 10–240 minutos entre exercícios do
  seu nível (iniciante, intermediário, avançado), com objetivo e dica de
  cada um; na página, vira checklist com progresso.
- **Esfera herói interativa** — sliders de luz redesenham destaque, sol e
  sombra em tempo real.

## Demonstração (valores conferidos)

```console
$ ./bin/ara152 demo
```

Resultado: luz a **45° com elevação de 35°** — destaque em (0,46; −0,46),
**sombra projetada de 1,43 raios** apontando para 225°, contraste médio
("terminador suave, ótima para estudar a forma") e plano de **30 minutos**
para iniciante: esfera 6 min, cubo 6 min, contorno cego 6 min, cilindro
4 min, cone 4 min e escala de valores 4 min.

![Interface: esfera sombreada em dashboard grafite com neon âmbar](assets/print.png)

![Gráfico da demo: esfera e escala de 5 valores](assets/grafico.svg)

## Como rodar

Requer Go 1.22+ (o lançador compila na primeira chamada).

```console
./bin/ara152 demo                        # estudo demo (luz 45°/35°, plano 30 min)
./bin/ara152 estudo exemplo/pedido.json  # {angulo, elevacao, minutos, nivel}
./bin/ara152 grafico assets/grafico.svg  # regenera o gráfico (determinístico)
./bin/ara152 serve                       # http://127.0.0.1:1520
make check                               # vet + testes + gráfico byte a byte + demo + exemplo
```

## API local (127.0.0.1:1520)

| Rota | O que devolve |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara152","porta":1520}` |
| `GET /api/demo` | estudo demo completo (luz + plano) |
| `POST /api/estudo` | `{angulo, elevacao, minutos, nivel}` → estudo montado |

## Testes

```console
go vet ./... && go test ./... -count=1
```

8 testes cobrindo o estudo de luz (sombra, direção, destaque, validações),
escala de valores, perspectiva, proporção, plano de exercícios,
demo/gráfico determinísticos e o servidor (health, página, demo e POST).

## Privacidade

Servidor só em `127.0.0.1:1520`, zero dependências, zero rede externa.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
