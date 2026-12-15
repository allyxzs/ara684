package main

import (
	"fmt"
	"html"
	"strings"
)

// graficoSVG desenha a fita cassete da demo: carretéis, janela da fita
// e a lista de faixas (passos) com a duração simulada de cada um.
// Determinístico byte a byte (sem relógio, sem aleatório).
func graficoSVG() string {
	r := demoRelatorio()
	const (
		largura = 820
		altura  = 545
	)
	maior := 1
	for _, p := range r.Passos {
		if p.DuracaoMs > maior {
			maior = p.DuracaoMs
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-label="Fita cassete do fluxo %s">`+"\n",
		largura, altura, largura, altura, html.EscapeString(r.Nome))
	b.WriteString(`<rect width="820" height="545" fill="#241d18"/>` + "\n")
	// Corpo da fita.
	b.WriteString(`<rect x="40" y="34" width="740" height="300" rx="26" fill="#3a2f28" stroke="#171210" stroke-width="4"/>` + "\n")
	// Etiqueta de papel.
	b.WriteString(`<rect x="76" y="62" width="668" height="196" rx="12" fill="#f2e4c4"/>` + "\n")
	b.WriteString(`<rect x="76" y="62" width="668" height="40" rx="12" fill="#b3402e"/>` + "\n")
	fmt.Fprintf(&b, `<text x="410" y="89" text-anchor="middle" font-family="Georgia,serif" font-size="21" fill="#fff3e0">ARA 684 · %s</text>`+"\n",
		html.EscapeString(r.Nome))
	// Janela da fita com os dois carretéis.
	b.WriteString(`<rect x="196" y="122" width="428" height="104" rx="52" fill="#241d18"/>` + "\n")
	for _, cx := range []int{268, 552} {
		fmt.Fprintf(&b, `<circle cx="%d" cy="174" r="40" fill="#171210"/>`+"\n", cx)
		for i := 0; i < 6; i++ {
			ang := float64(i) * 60
			fmt.Fprintf(&b, `<rect x="%d" y="140" width="11" height="68" rx="5" fill="#f2e4c4" transform="rotate(%.0f %d 174)"/>`+"\n",
				cx-5, ang, cx)
		}
		fmt.Fprintf(&b, `<circle cx="%d" cy="174" r="13" fill="#b3402e"/>`+"\n", cx)
	}
	b.WriteString(`<rect x="308" y="166" width="204" height="16" fill="#0f0c0a"/>` + "\n")
	fmt.Fprintf(&b, `<text x="410" y="250" text-anchor="middle" font-family="monospace" font-size="14" fill="#5d4a33">%d passos · %d ok · %d falhas · %d pulados · %dms simulados</text>`+"\n",
		r.TotalPassos, r.Ok, r.Falhas, r.Pulados, r.DuracaoTotalMs)
	// Trapézio inferior da fita + parafusos.
	b.WriteString(`<path d="M190 334 L630 334 L588 262 L232 262 Z" fill="#2e251f" stroke="#171210" stroke-width="3"/>` + "\n")
	for _, p := range [][2]int{{66, 60}, {754, 60}, {66, 308}, {754, 308}} {
		fmt.Fprintf(&b, `<circle cx="%d" cy="%d" r="8" fill="#171210"/><line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#8a7a63" stroke-width="3"/>`+"\n",
			p[0], p[1], p[0]-5, p[1], p[0]+5, p[1])
	}
	// Lista de faixas com duração (barras).
	y := 368
	for i, p := range r.Passos {
		barra := 300 * p.DuracaoMs / maior
		cor := "#c96f4a"
		if p.Status == "falha" {
			cor = "#b3402e"
		} else if p.Status == "pulado" {
			cor = "#6d5c43"
		}
		fmt.Fprintf(&b, `<text x="52" y="%d" font-family="monospace" font-size="12" fill="#e8dcc0">%d. %s · %s</text>`+"\n",
			y, i+1, html.EscapeString(p.ID), html.EscapeString(p.Acao))
		fmt.Fprintf(&b, `<rect x="400" y="%d" width="%d" height="11" rx="5" fill="%s"/>`+"\n",
			y-10, barra, cor)
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="monospace" font-size="12" fill="#e8dcc0">%dms</text>`+"\n",
			408+barra, y, p.DuracaoMs)
		y += 15
	}
	b.WriteString(`<text x="52" y="532" font-family="monospace" font-size="12" fill="#a08b6d">repetição simulada — nenhum aplicativo foi controlado · segredos mascarados (••••)</text>` + "\n")
	b.WriteString("</svg>\n")
	return b.String()
}
