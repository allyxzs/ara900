package main

import (
	"strings"
	"testing"
)

func TestDemoValoresFixos(t *testing.T) {
	r, err := Planejar(PlanoDemo())
	if err != nil {
		t.Fatal(err)
	}
	if r.MakespanMin != 187 {
		t.Errorf("makespan = %d, esperado 187", r.MakespanMin)
	}
	if got := juntar(r.CaminhoCritico, ","); got != "T1,T3,T4,T7,T8" {
		t.Errorf("caminho crítico = %s", got)
	}
	if r.DuracaoCaminhoCriticoMin != 195 {
		t.Errorf("duração crítica = %d, esperado 195", r.DuracaoCaminhoCriticoMin)
	}
	if len(r.Atribuicoes) != 8 || len(r.Utilizacao) != 4 {
		t.Errorf("atribuições=%d utilização=%d", len(r.Atribuicoes), len(r.Utilizacao))
	}
}

func TestDependenciasRespeitadas(t *testing.T) {
	r, _ := Planejar(PlanoDemo())
	fim := map[string]int{}
	for _, a := range r.Atribuicoes {
		fim[a.Tarefa] = a.FimMin
	}
	for _, a := range r.Atribuicoes {
		for _, dep := range a.DependeDe {
			if a.InicioMin < fim[dep] {
				t.Errorf("%s começa em %d antes de %s terminar (%d)", a.Tarefa, a.InicioMin, dep, fim[dep])
			}
		}
		if a.FimMin-a.InicioMin != a.DuracaoEfetivaMin {
			t.Errorf("%s: fim-início != duração efetiva", a.Tarefa)
		}
	}
}

func TestSemSobreposicaoPorAgente(t *testing.T) {
	r, _ := Planejar(PlanoDemo())
	porAgente := map[string][]Atribuicao{}
	for _, a := range r.Atribuicoes {
		porAgente[a.Agente] = append(porAgente[a.Agente], a)
	}
	for agente, lista := range porAgente {
		for i := 0; i < len(lista); i++ {
			for j := i + 1; j < len(lista); j++ {
				a, b := lista[i], lista[j]
				if a.InicioMin < b.FimMin && b.InicioMin < a.FimMin {
					t.Errorf("agente %s com tarefas sobrepostas %s e %s", agente, a.Tarefa, b.Tarefa)
				}
			}
		}
	}
}

func TestDeterministico(t *testing.T) {
	a, _ := Planejar(PlanoDemo())
	b, _ := Planejar(PlanoDemo())
	if a.MakespanMin != b.MakespanMin || len(a.Atribuicoes) != len(b.Atribuicoes) {
		t.Fatal("resultados diferem entre execuções")
	}
	for i := range a.Atribuicoes {
		x, y := a.Atribuicoes[i], b.Atribuicoes[i]
		if x.Tarefa != y.Tarefa || x.Agente != y.Agente || x.InicioMin != y.InicioMin || x.FimMin != y.FimMin {
			t.Errorf("atribuição %d difere: %+v vs %+v", i, x, y)
		}
	}
}

func TestCicloDetectado(t *testing.T) {
	_, err := Planejar(PlanoEntrada{
		Agentes: []Agente{{Nome: "A", Capacidades: []string{"x"}}},
		Tarefas: []Tarefa{
			{ID: "T1", Capacidade: "x", DuracaoMin: 10, DependeDe: []string{"T2"}},
			{ID: "T2", Capacidade: "x", DuracaoMin: 10, DependeDe: []string{"T1"}},
		},
	})
	if err == nil || !strings.Contains(err.Error(), "ciclo") {
		t.Errorf("esperado erro de ciclo, veio %v", err)
	}
}

func TestDependenciaDesconhecida(t *testing.T) {
	_, err := Planejar(PlanoEntrada{
		Agentes: []Agente{{Nome: "A", Capacidades: []string{"x"}}},
		Tarefas: []Tarefa{{ID: "T1", Capacidade: "x", DuracaoMin: 10, DependeDe: []string{"TX"}}},
	})
	if err == nil || !strings.Contains(err.Error(), "desconhecida") {
		t.Errorf("esperado erro de dependência, veio %v", err)
	}
}

func TestSemAgenteCapaz(t *testing.T) {
	_, err := Planejar(PlanoEntrada{
		Agentes: []Agente{{Nome: "A", Capacidades: []string{"x"}}},
		Tarefas: []Tarefa{{ID: "T1", Capacidade: "y", DuracaoMin: 10}},
	})
	if err == nil || !strings.Contains(err.Error(), "nenhum agente") {
		t.Errorf("esperado erro de capacidade, veio %v", err)
	}
}

func TestVelocidadeAfetaDuracao(t *testing.T) {
	r, err := Planejar(PlanoEntrada{
		Agentes: []Agente{{Nome: "Rápido", Capacidades: []string{"x"}, Velocidade: 2}},
		Tarefas: []Tarefa{{ID: "T1", Titulo: "t", Capacidade: "x", DuracaoMin: 30}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if r.MakespanMin != 15 {
		t.Errorf("makespan = %d, esperado 15", r.MakespanMin)
	}
}

func TestGraficoDeterministico(t *testing.T) {
	a, b := GraficoSVG(), GraficoSVG()
	if a != b {
		t.Error("grafico não é determinístico")
	}
	for _, trecho := range []string{"<svg", "187", "T1→T3→T4→T7→T8", "Alfa", "Delta"} {
		if !strings.Contains(a, trecho) {
			t.Errorf("grafico sem %q", trecho)
		}
	}
}
