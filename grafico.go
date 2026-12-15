package main

import (
	"fmt"
	"sort"
	"strings"
)

// GraficoSVG desenha o Gantt do plano da demo: um trilho por agente,
// blocos posicionados pelo início/fim calculados. Determinístico.
func GraficoSVG() string {
	r, err := Planejar(PlanoDemo())
	if err != nil {
		panic(err)
	}
	agentes := []string{}
	vistos := map[string]bool{}
	for _, u := range r.Utilizacao {
		if !vistos[u.Agente] {
			vistos[u.Agente] = true
			agentes = append(agentes, u.Agente)
		}
	}
	sort.Strings(agentes)
	cores := map[string]string{"Alfa": "#c8433c", "Bravo": "#2e6f8e", "Charlie": "#3f7d4e", "Delta": "#b07d2b"}
	const largura, margemEsq, margemDir, topo, alturaTrilho = 820, 110, 30, 64, 44
	altura := topo + len(agentes)*alturaTrilho + 56
	escala := float64(largura-margemEsq-margemDir) / float64(r.MakespanMin)
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", largura, altura, largura, altura)
	b.WriteString(`<rect width="100%" height="100%" fill="#17231d"/>` + "\n")
	fmt.Fprintf(&b, `<text x="24" y="34" font-family="Georgia,serif" font-size="21" fill="#f2e4c4">ARA 900 · Gantt da equipe simulada</text>`+"\n")
	fmt.Fprintf(&b, `<text x="24" y="54" font-family="monospace" font-size="12" fill="#b9c7b4">makespan %d min · caminho crítico %s · agentes simulados, sem IA</text>`+"\n",
		r.MakespanMin, juntar(r.CaminhoCritico, "→"))
	// grade de tempo a cada 30 min
	for t := 0; t <= r.MakespanMin; t += 30 {
		x := float64(margemEsq) + float64(t)*escala
		fmt.Fprintf(&b, `<line x1="%.1f" y1="%d" x2="%.1f" y2="%d" stroke="#33473a" stroke-width="1"/>`+"\n", x, topo-6, x, topo+len(agentes)*alturaTrilho)
		fmt.Fprintf(&b, `<text x="%.1f" y="%d" font-family="monospace" font-size="10" fill="#8fa793" text-anchor="middle">%d</text>`+"\n", x, topo+len(agentes)*alturaTrilho+18, t)
	}
	for i, nome := range agentes {
		y := topo + i*alturaTrilho
		fmt.Fprintf(&b, `<text x="24" y="%d" font-family="Georgia,serif" font-size="15" fill="#f2e4c4">%s</text>`+"\n", y+24, nome)
		// trilho: dois trilhos + dormentes
		fmt.Fprintf(&b, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#6b7d6e" stroke-width="2"/>`+"\n", margemEsq, y+14, largura-margemDir, y+14)
		fmt.Fprintf(&b, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#6b7d6e" stroke-width="2"/>`+"\n", margemEsq, y+30, largura-margemDir, y+30)
		for x := margemEsq; x < largura-margemDir; x += 18 {
			fmt.Fprintf(&b, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#3d2c1c" stroke-width="4"/>`+"\n", x, y+11, x, y+33)
		}
	}
	linha := map[string]int{}
	for i, nome := range agentes {
		linha[nome] = i
	}
	for _, a := range r.Atribuicoes {
		y := topo + linha[a.Agente]*alturaTrilho
		x := float64(margemEsq) + float64(a.InicioMin)*escala
		w := float64(a.DuracaoEfetivaMin) * escala
		borda := "#17231d"
		larguraBorda := 1
		if a.NoCaminhoCritico {
			borda, larguraBorda = "#f2e4c4", 2
		}
		fmt.Fprintf(&b, `<rect x="%.1f" y="%d" width="%.1f" height="24" rx="4" fill="%s" stroke="%s" stroke-width="%d"/>`+"\n",
			x, y+10, w, cores[a.Agente], borda, larguraBorda)
		fmt.Fprintf(&b, `<text x="%.1f" y="%d" font-family="monospace" font-size="11" fill="#fff8e7" text-anchor="middle">%s</text>`+"\n", x+w/2, y+26, a.Tarefa)
	}
	fmt.Fprintf(&b, `<text x="24" y="%d" font-family="monospace" font-size="11" fill="#8fa793">borda clara = caminho crítico · eixo em minutos desde o início</text>`+"\n", altura-14)
	b.WriteString("</svg>\n")
	return b.String()
}
