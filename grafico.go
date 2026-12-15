package main

import (
	"fmt"
	"strings"
)

// GraficoSVG desenha, de forma determinística, a régua das 40 semanas, o
// varal do enxoval por categoria e os registros de mamadas/sono da demo.
func GraficoSVG() string {
	r, _ := Organizar(CadernoDemo(), DataDemo)
	g := r.Gestacao
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="820" height="470" viewBox="0 0 820 470" role="img" aria-label="Gestação, enxoval e registros da demo do ARA 509">` + "\n")
	b.WriteString(`<rect width="820" height="470" fill="#fdf6ec"/>` + "\n")
	// bolinhas de papel de parede
	for x := 30; x < 820; x += 56 {
		for y := 26; y < 470; y += 56 {
			fmt.Fprintf(&b, `<circle cx="%d" cy="%d" r="3" fill="#f3dfc2"/>`+"\n", x, y)
		}
	}
	b.WriteString(`<text x="40" y="50" font-family="Georgia,serif" font-size="27" fill="#7a4a2b">ARA 509 — Maternidade &amp; Bebês</text>` + "\n")
	fmt.Fprintf(&b, `<text x="40" y="76" font-family="Georgia,serif" font-size="14" fill="#9a7a5c">Álbum da demo · referência %s · dados fictícios</text>`+"\n", DataDemo)
	// régua das 40 semanas
	y := 116
	fmt.Fprintf(&b, `<text x="40" y="%d" font-family="Georgia,serif" font-size="16" fill="#7a4a2b">Gestação: %d semanas e %d dias · DPP estimada %s</text>`+"\n",
		y, g.Semanas, g.DiasNaSemana, g.DPP)
	y += 14
	b.WriteString(`<rect x="40" y="` + fmt.Sprint(y) + `" width="680" height="20" rx="10" fill="#f0e2cc"/>` + "\n")
	largura := int(g.Percentual40 / 100 * 680)
	fmt.Fprintf(&b, `<rect x="40" y="%d" width="%d" height="20" rx="10" fill="#e08a5a"/>`+"\n", y, largura)
	for semana := 0; semana <= 40; semana += 10 {
		x := 40 + semana*680/40
		fmt.Fprintf(&b, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#b98d5f" stroke-width="2"/>`+"\n", x, y+20, x, y+28)
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="Georgia,serif" font-size="12" fill="#9a7a5c" text-anchor="middle">%ds</text>`+"\n", x, y+44, semana)
	}
	fmt.Fprintf(&b, `<text x="735" y="%d" font-family="Georgia,serif" font-size="14" fill="#7a4a2b">%.1f%%</text>`+"\n", y+15, g.Percentual40)
	// varal do enxoval por categoria
	y += 82
	fmt.Fprintf(&b, `<text x="40" y="%d" font-family="Georgia,serif" font-size="17" fill="#7a4a2b">Varal do enxoval — %d de %d prontos (%.1f%%)</text>`+"\n",
		y, r.Enxoval.Prontos, r.Enxoval.Total, r.Enxoval.Percentual)
	y += 16
	cores := []string{"#7fb069", "#e0b458", "#7aa5c4", "#d97b8f", "#9a86c8"}
	for i, c := range r.Enxoval.Categorias {
		largura := int(c.Percentual / 100 * 430)
		fmt.Fprintf(&b, `<text x="40" y="%d" font-family="Georgia,serif" font-size="15" fill="#7a4a2b">%s</text>`+"\n", y+14, c.Categoria)
		fmt.Fprintf(&b, `<rect x="190" y="%d" width="430" height="16" rx="4" fill="#f0e2cc"/>`+"\n", y)
		if largura > 0 {
			fmt.Fprintf(&b, `<rect x="190" y="%d" width="%d" height="16" rx="4" fill="%s"/>`+"\n", y, largura, cores[i%len(cores)])
		}
		fmt.Fprintf(&b, `<text x="635" y="%d" font-family="Georgia,serif" font-size="13" fill="#7a4a2b">%d/%d · %.1f%%</text>`+"\n",
			y+14, c.Prontos, c.Total, c.Percentual)
		y += 32
	}
	y += 8
	fmt.Fprintf(&b, `<text x="40" y="%d" font-family="Georgia,serif" font-size="15" fill="#7a4a2b">Mamadas no dia: %d · total %s · intervalo médio %.0f min</text>`+"\n",
		y, r.Mamadas.Quantidade, FormatarDuracaoMin(r.Mamadas.TotalMin), r.Mamadas.IntervaloMedioMin)
	y += 26
	fmt.Fprintf(&b, `<text x="40" y="%d" font-family="Georgia,serif" font-size="15" fill="#7a4a2b">Sono registrado: %d trechos · total %s · maior trecho %s</text>`+"\n",
		y, r.Sono.Quantidade, FormatarDuracaoMin(r.Sono.TotalMin), FormatarDuracaoMin(r.Sono.MaiorTrechoMin))
	b.WriteString(`<text x="40" y="448" font-family="Georgia,serif" font-size="12" fill="#b98d5f">Não substitui pré-natal nem pediatra. Gráfico gerado pelo próprio ARA 509 (comando grafico).</text>` + "\n")
	b.WriteString("</svg>\n")
	return b.String()
}
