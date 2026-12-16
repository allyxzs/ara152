package main

// Gráfico SVG determinístico: esfera sombreada + escala de 5 valores.
import (
	"fmt"
	"strings"
)

func GraficoSVG() string {
	d := Demo()
	// destaque da demo (45°/35°) convertido para % do gradiente
	cx := 50 + d.Luz.DestaqueX*38
	cy := 50 + d.Luz.DestaqueY*38
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="920" height="520" viewBox="0 0 920 520">`)
	b.WriteString(`<rect width="920" height="520" fill="#171512"/>`)
	b.WriteString(`<text x="40" y="50" fill="#ffffff" font-size="26" font-weight="bold">ARA 152 · luz a 45°, elevação 35°</text>`)
	b.WriteString(`<text x="40" y="78" fill="#b8ab94" font-size="15">esfera sombreada e escala de 5 valores da demo</text>`)
	fmt.Fprintf(&b, `<defs><radialGradient id="esfera" cx="%.1f%%" cy="%.1f%%" r="75%%">`+
		`<stop offset="0%%" stop-color="#fdf6e3"/><stop offset="35%%" stop-color="#d9c9a3"/>`+
		`<stop offset="70%%" stop-color="#6b5d43"/><stop offset="100%%" stop-color="#241d12"/>`+
		`</radialGradient></defs>`, cx, cy)
	// sombra projetada (elipse deslocada na direção oposta à luz)
	fmt.Fprintf(&b, `<ellipse cx="330" cy="428" rx="190" ry="30" fill="#000000" opacity="0.55"/>`)
	b.WriteString(`<circle cx="270" cy="268" r="150" fill="url(#esfera)"/>`)
	// escala de valores
	for i, tom := range d.Luz.Valores {
		x := 540 + i*68
		fmt.Fprintf(&b, `<rect x="%d" y="150" width="60" height="180" rx="10" fill="%s"/>`, x, tom)
		fmt.Fprintf(&b, `<text x="%d" y="356" fill="#e8dcc4" font-size="14" text-anchor="middle">%d</text>`, x+30, i+1)
	}
	b.WriteString(`<text x="540" y="392" fill="#b8ab94" font-size="15">1 = luz · 3 = meio-tom · 5 = sombra</text>`)
	fmt.Fprintf(&b, `<text x="540" y="440" fill="#f5b942" font-size="19">sombra projetada: %.2f raios · contraste %s</text>`,
		d.Luz.SombraRaios, d.Luz.Contraste)
	b.WriteString(`</svg>` + "\n")
	return b.String()
}
