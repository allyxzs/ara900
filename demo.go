package main

import "fmt"

// PlanoDemo é a equipe fictícia da demonstração: 4 agentes simulados e
// 8 tarefas de um relatório, sempre com o mesmo resultado.
func PlanoDemo() PlanoEntrada {
	return PlanoEntrada{
		Agentes: []Agente{
			{Nome: "Alfa", Capacidades: []string{"pesquisa", "escrita"}, Velocidade: 1.2},
			{Nome: "Bravo", Capacidades: []string{"dados", "codigo"}, Velocidade: 1.0},
			{Nome: "Charlie", Capacidades: []string{"revisao", "escrita"}, Velocidade: 0.9},
			{Nome: "Delta", Capacidades: []string{"dados", "visual"}, Velocidade: 1.1},
		},
		Tarefas: []Tarefa{
			{ID: "T1", Titulo: "Coletar fontes", Capacidade: "pesquisa", DuracaoMin: 40},
			{ID: "T2", Titulo: "Inventariar dados", Capacidade: "dados", DuracaoMin: 25},
			{ID: "T3", Titulo: "Analisar dados", Capacidade: "dados", DuracaoMin: 50, DependeDe: []string{"T1", "T2"}},
			{ID: "T4", Titulo: "Protótipo do painel", Capacidade: "codigo", DuracaoMin: 60, DependeDe: []string{"T3"}},
			{ID: "T5", Titulo: "Gráficos do relatório", Capacidade: "visual", DuracaoMin: 35, DependeDe: []string{"T3"}},
			{ID: "T6", Titulo: "Escrever o texto", Capacidade: "escrita", DuracaoMin: 45, DependeDe: []string{"T3"}},
			{ID: "T7", Titulo: "Revisar tudo", Capacidade: "revisao", DuracaoMin: 30, DependeDe: []string{"T4", "T5", "T6"}},
			{ID: "T8", Titulo: "Publicar", Capacidade: "escrita", DuracaoMin: 15, DependeDe: []string{"T7"}},
		},
	}
}

func imprimirResultado(r Resultado) {
	fmt.Println("ARA 900 — Orquestrador Multiagente (central de despacho)")
	fmt.Println(avisoSimulacao)
	fmt.Println()
	fmt.Printf("%-4s %-24s %-9s %6s %6s %6s  %s\n", "ID", "Tarefa", "Agente", "Início", "Fim", "Dura", "Crítica?")
	for _, a := range r.Atribuicoes {
		marca := ""
		if a.NoCaminhoCritico {
			marca = "*"
		}
		fmt.Printf("%-4s %-24s %-9s %5dmin %5dmin %5dmin  %s\n",
			a.Tarefa, a.Titulo, a.Agente, a.InicioMin, a.FimMin, a.DuracaoEfetivaMin, marca)
	}
	fmt.Println()
	fmt.Printf("makespan_min: %d\n", r.MakespanMin)
	fmt.Printf("caminho_critico: %s (%d min nominais)\n", juntar(r.CaminhoCritico, " -> "), r.DuracaoCaminhoCriticoMin)
	for _, u := range r.Utilizacao {
		fmt.Printf("utilizacao %s: %d min ocupados, %.1f%%, %d tarefa(s)\n",
			u.Agente, u.OcupadoMin, u.UtilizacaoPc, u.Tarefas)
	}
}

func juntar(partes []string, sep string) string {
	s := ""
	for i, p := range partes {
		if i > 0 {
			s += sep
		}
		s += p
	}
	return s
}

func rodarDemo() error {
	r, err := Planejar(PlanoDemo())
	if err != nil {
		return err
	}
	imprimirResultado(r)
	return nil
}
