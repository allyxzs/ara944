package main

import (
	"fmt"
	"html"
	"strings"
)

// GraficoSVG desenha, de forma determinística (byte a byte igual a cada
// execução), o escore das três amostras da demo com a quebra por sinal —
// como as marcações numeradas numa foto sobre a mesa de luz.
func GraficoSVG() string {
	resultado, err := Demo()
	if err != nil {
		return ""
	}
	const (
		largura  = 920
		margemX  = 300
		barraMax = 520
	)
	altura := 120 + len(resultado.Relatorios)*150 + 70
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n",
		largura, altura, largura, altura)
	b.WriteString(`<rect width="100%" height="100%" fill="#17211d"/>` + "\n")
	fmt.Fprintf(&b, `<text x="36" y="48" font-family="Georgia,serif" font-size="26" fill="#f4ead2">ARA 944 — sinais por amostra (demo %s)</text>`+"\n", dataReferencia)
	b.WriteString(`<text x="36" y="76" font-family="monospace" font-size="13" fill="#b9c7b4">escore 0–100 · média ponderada das evidências · NÃO prova autenticidade</text>` + "\n")

	// Linhas de limiar 25/50/75.
	for _, limiar := range []int{25, 50, 75} {
		x := margemX + barraMax*limiar/100
		fmt.Fprintf(&b, `<line x1="%d" y1="96" x2="%d" y2="%d" stroke="#c9a45c" stroke-dasharray="5 5" stroke-width="1"/>`+"\n",
			x, x, altura-70)
		fmt.Fprintf(&b, `<text x="%d" y="92" font-family="monospace" font-size="12" fill="#c9a45c" text-anchor="middle">%d</text>`+"\n", x, limiar)
	}

	cores := map[string]string{
		"alto": "#d14b3f", "moderado": "#e8b93c", "baixo": "#57c46a", "nao_aplicavel": "#5a6b60",
	}
	y := 116
	for _, r := range resultado.Relatorios {
		fmt.Fprintf(&b, `<text x="36" y="%d" font-family="Georgia,serif" font-size="16" fill="#f4ead2">%s</text>`+"\n",
			y+18, html.EscapeString(r.Nome))
		fmt.Fprintf(&b, `<text x="36" y="%d" font-family="monospace" font-size="12" fill="#b9c7b4">%s</text>`+"\n",
			y+38, html.EscapeString(r.Classificacao))
		// Barra do escore total.
		larguraBarra := int(r.Escore / 100 * barraMax)
		corTotal := cores[nivelDe(r.Escore)]
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="26" rx="4" fill="#24332b"/>`+"\n", margemX, y, barraMax)
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="26" rx="4" fill="%s"/>`+"\n", margemX, y, larguraBarra, corTotal)
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="monospace" font-size="15" fill="#f4ead2">%.1f</text>`+"\n",
			margemX+barraMax+14, y+19, r.Escore)
		// Mini-barras por evidência, numeradas como marcações de caneta.
		for i, ev := range r.Evidencias {
			ey := y + 40 + i*17
			fmt.Fprintf(&b, `<circle cx="%d" cy="%d" r="8" fill="none" stroke="#d14b3f" stroke-width="1.6"/>`+"\n",
				margemX+10, ey+5)
			fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="monospace" font-size="11" fill="#f4ead2" text-anchor="middle">%d</text>`+"\n",
				margemX+10, ey+9, i+1)
			fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="monospace" font-size="12" fill="#d8e6cf">%s</text>`+"\n",
				margemX+28, ey+9, html.EscapeString(ev.Rotulo))
			mini := int(ev.Subescore / 100 * 180)
			fmt.Fprintf(&b, `<rect x="%d" y="%d" width="180" height="10" rx="3" fill="#24332b"/>`+"\n", margemX+250, ey)
			fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="10" rx="3" fill="%s"/>`+"\n",
				margemX+250, ey, mini, cores[ev.Nivel])
			fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="monospace" font-size="12" fill="#b9c7b4">%.1f</text>`+"\n",
				margemX+438, ey+10, ev.Subescore)
		}
		y += 150
	}
	fmt.Fprintf(&b, `<text x="36" y="%d" font-family="monospace" font-size="12" fill="#e8cf9a">mídia procedural de brinquedo · dados fictícios · sinal não é veredito</text>`+"\n", altura-28)
	b.WriteString("</svg>\n")
	return b.String()
}
