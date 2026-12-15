package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Orquestrador Multiagente — núcleo determinístico e local.
// Os "agentes" aqui são registros simulados (nome + capacidades +
// velocidade): não há IA, rede nem execução real de tarefas. O que o
// programa faz de verdade é o escalonamento: DAG de dependências,
// atribuição por capacidade, caminho crítico e utilização.

type Tarefa struct {
	ID         string   `json:"id"`
	Titulo     string   `json:"titulo"`
	Capacidade string   `json:"capacidade"`
	DuracaoMin int      `json:"duracao_min"`
	DependeDe  []string `json:"depende_de"`
}

type Agente struct {
	Nome        string   `json:"nome"`
	Capacidades []string `json:"capacidades"`
	// Velocidade relativa: 1.0 = ritmo nominal; 1.2 = 20% mais rápido.
	// Zero é tratado como 1.0.
	Velocidade float64 `json:"velocidade"`
}

type PlanoEntrada struct {
	Agentes []Agente `json:"agentes"`
	Tarefas []Tarefa `json:"tarefas"`
}

type Atribuicao struct {
	Tarefa            string   `json:"tarefa"`
	Titulo            string   `json:"titulo"`
	Agente            string   `json:"agente"`
	Capacidade        string   `json:"capacidade"`
	InicioMin         int      `json:"inicio_min"`
	FimMin            int      `json:"fim_min"`
	DuracaoEfetivaMin int      `json:"duracao_efetiva_min"`
	DependeDe         []string `json:"depende_de"`
	NoCaminhoCritico  bool     `json:"no_caminho_critico"`
}

type UtilizacaoAgente struct {
	Agente       string  `json:"agente"`
	OcupadoMin   int     `json:"ocupado_min"`
	UtilizacaoPc float64 `json:"utilizacao_pct"`
	Tarefas      int     `json:"tarefas"`
}

type Resultado struct {
	Atribuicoes              []Atribuicao       `json:"atribuicoes"`
	MakespanMin              int                `json:"makespan_min"`
	CaminhoCritico           []string           `json:"caminho_critico"`
	DuracaoCaminhoCriticoMin int                `json:"duracao_caminho_critico_min"`
	Utilizacao               []UtilizacaoAgente `json:"utilizacao"`
	Aviso                    string             `json:"aviso"`
}

const avisoSimulacao = "Simulação local com agentes simulados (sem IA): o escalonamento é calculado de verdade, mas nenhuma tarefa é executada."

func velocidadeDe(a Agente) float64 {
	if a.Velocidade == 0 {
		return 1.0
	}
	return a.Velocidade
}

func temCapacidade(a Agente, cap string) bool {
	for _, c := range a.Capacidades {
		if strings.EqualFold(strings.TrimSpace(c), strings.TrimSpace(cap)) {
			return true
		}
	}
	return false
}

// Planejar valida o DAG e escalona as tarefas por list scheduling
// determinístico: entre as tarefas prontas (dependências já escalonadas),
// entra primeiro a de maior caminho restante até o fim (prioridade do
// caminho crítico), desempate pelo ID. Cada tarefa vai para o agente
// capaz que a termina mais cedo (desempate pelo nome do agente).
func Planejar(entrada PlanoEntrada) (Resultado, error) {
	if len(entrada.Agentes) == 0 {
		return Resultado{}, fmt.Errorf("nenhum agente informado")
	}
	if len(entrada.Tarefas) == 0 {
		return Resultado{}, fmt.Errorf("nenhuma tarefa informada")
	}
	agentes := map[string]Agente{}
	for _, a := range entrada.Agentes {
		if strings.TrimSpace(a.Nome) == "" {
			return Resultado{}, fmt.Errorf("agente sem nome")
		}
		if _, dup := agentes[a.Nome]; dup {
			return Resultado{}, fmt.Errorf("agente duplicado: %s", a.Nome)
		}
		if a.Velocidade < 0 {
			return Resultado{}, fmt.Errorf("agente %s com velocidade negativa", a.Nome)
		}
		if len(a.Capacidades) == 0 {
			return Resultado{}, fmt.Errorf("agente %s sem capacidades", a.Nome)
		}
		agentes[a.Nome] = a
	}
	tarefas := map[string]Tarefa{}
	for _, t := range entrada.Tarefas {
		if strings.TrimSpace(t.ID) == "" {
			return Resultado{}, fmt.Errorf("tarefa sem id")
		}
		if _, dup := tarefas[t.ID]; dup {
			return Resultado{}, fmt.Errorf("tarefa duplicada: %s", t.ID)
		}
		if t.DuracaoMin <= 0 {
			return Resultado{}, fmt.Errorf("tarefa %s com duração inválida: %d", t.ID, t.DuracaoMin)
		}
		if strings.TrimSpace(t.Capacidade) == "" {
			return Resultado{}, fmt.Errorf("tarefa %s sem capacidade exigida", t.ID)
		}
		tarefas[t.ID] = t
	}
	sucessoras := map[string][]string{}
	for _, t := range entrada.Tarefas {
		for _, dep := range t.DependeDe {
			if dep == t.ID {
				return Resultado{}, fmt.Errorf("tarefa %s depende de si mesma", t.ID)
			}
			if _, ok := tarefas[dep]; !ok {
				return Resultado{}, fmt.Errorf("tarefa %s depende de tarefa desconhecida: %s", t.ID, dep)
			}
			sucessoras[dep] = append(sucessoras[dep], t.ID)
		}
		// precisa existir ao menos um agente capaz
		capaz := false
		for _, a := range entrada.Agentes {
			if temCapacidade(a, t.Capacidade) {
				capaz = true
				break
			}
		}
		if !capaz {
			return Resultado{}, fmt.Errorf("nenhum agente tem a capacidade %q exigida por %s", t.Capacidade, t.ID)
		}
	}

	// Ordem topológica (Kahn determinístico) — também detecta ciclo.
	grau := map[string]int{}
	for _, t := range entrada.Tarefas {
		grau[t.ID] = len(t.DependeDe)
	}
	var fila []string
	for id, g := range grau {
		if g == 0 {
			fila = append(fila, id)
		}
	}
	sort.Strings(fila)
	var topo []string
	for len(fila) > 0 {
		id := fila[0]
		fila = fila[1:]
		topo = append(topo, id)
		prox := append([]string{}, sucessoras[id]...)
		sort.Strings(prox)
		for _, s := range prox {
			grau[s]--
			if grau[s] == 0 {
				fila = append(fila, s)
				sort.Strings(fila)
			}
		}
	}
	if len(topo) != len(entrada.Tarefas) {
		var presas []string
		for id, g := range grau {
			if g > 0 {
				presas = append(presas, id)
			}
		}
		sort.Strings(presas)
		return Resultado{}, fmt.Errorf("ciclo de dependências envolvendo: %s", strings.Join(presas, ", "))
	}

	// Caminho crítico (maior caminho por duração nominal) via DP na ordem topo.
	melhorAte := map[string]int{}
	anterior := map[string]string{}
	fimCritico, durCritica := "", 0
	for _, id := range topo {
		t := tarefas[id]
		melhor, ant := 0, ""
		deps := append([]string{}, t.DependeDe...)
		sort.Strings(deps)
		for _, dep := range deps {
			if melhorAte[dep] > melhor {
				melhor, ant = melhorAte[dep], dep
			}
		}
		melhorAte[id] = melhor + t.DuracaoMin
		anterior[id] = ant
		if melhorAte[id] > durCritica {
			durCritica, fimCritico = melhorAte[id], id
		}
	}
	var critico []string
	for id := fimCritico; id != ""; id = anterior[id] {
		critico = append([]string{id}, critico...)
	}
	noCritico := map[string]bool{}
	for _, id := range critico {
		noCritico[id] = true
	}

	// Prioridade: maior caminho restante (duração própria + sucessoras).
	restante := map[string]int{}
	for i := len(topo) - 1; i >= 0; i-- {
		id := topo[i]
		maior := 0
		for _, s := range sucessoras[id] {
			if restante[s] > maior {
				maior = restante[s]
			}
		}
		restante[id] = tarefas[id].DuracaoMin + maior
	}

	// List scheduling determinístico.
	nomesAgentes := make([]string, 0, len(agentes))
	for nome := range agentes {
		nomesAgentes = append(nomesAgentes, nome)
	}
	sort.Strings(nomesAgentes)
	livreEm := map[string]int{}
	ocupado := map[string]int{}
	contagem := map[string]int{}
	fimDe := map[string]int{}
	pendentes := map[string]int{}
	for _, t := range entrada.Tarefas {
		pendentes[t.ID] = len(t.DependeDe)
	}
	var atribuicoes []Atribuicao
	escalonadas := 0
	for escalonadas < len(entrada.Tarefas) {
		var prontas []string
		for id, p := range pendentes {
			if p == 0 {
				prontas = append(prontas, id)
			}
		}
		if len(prontas) == 0 {
			return Resultado{}, fmt.Errorf("ciclo de dependências (escalonamento travado)")
		}
		sort.Slice(prontas, func(i, j int) bool {
			if restante[prontas[i]] != restante[prontas[j]] {
				return restante[prontas[i]] > restante[prontas[j]]
			}
			return prontas[i] < prontas[j]
		})
		id := prontas[0]
		t := tarefas[id]
		prontoEm := 0
		for _, dep := range t.DependeDe {
			if fimDe[dep] > prontoEm {
				prontoEm = fimDe[dep]
			}
		}
		melhorAgente, melhorInicio, melhorFim, melhorDur := "", 0, math.MaxInt, 0
		for _, nome := range nomesAgentes {
			a := agentes[nome]
			if !temCapacidade(a, t.Capacidade) {
				continue
			}
			dur := int(math.Ceil(float64(t.DuracaoMin) / velocidadeDe(a)))
			inicio := prontoEm
			if livreEm[nome] > inicio {
				inicio = livreEm[nome]
			}
			fim := inicio + dur
			if fim < melhorFim {
				melhorAgente, melhorInicio, melhorFim, melhorDur = nome, inicio, fim, dur
			}
		}
		deps := append([]string{}, t.DependeDe...)
		if deps == nil {
			deps = []string{}
		}
		sort.Strings(deps)
		atribuicoes = append(atribuicoes, Atribuicao{
			Tarefa: id, Titulo: t.Titulo, Agente: melhorAgente,
			Capacidade: t.Capacidade, InicioMin: melhorInicio, FimMin: melhorFim,
			DuracaoEfetivaMin: melhorDur, DependeDe: deps,
			NoCaminhoCritico: noCritico[id],
		})
		fimDe[id] = melhorFim
		livreEm[melhorAgente] = melhorFim
		ocupado[melhorAgente] += melhorDur
		contagem[melhorAgente]++
		pendentes[id] = -1
		for _, s := range sucessoras[id] {
			pendentes[s]--
		}
		escalonadas++
	}

	makespan := 0
	for _, a := range atribuicoes {
		if a.FimMin > makespan {
			makespan = a.FimMin
		}
	}
	// Saída ordenada por início, depois agente, depois tarefa.
	sort.Slice(atribuicoes, func(i, j int) bool {
		if atribuicoes[i].InicioMin != atribuicoes[j].InicioMin {
			return atribuicoes[i].InicioMin < atribuicoes[j].InicioMin
		}
		if atribuicoes[i].Agente != atribuicoes[j].Agente {
			return atribuicoes[i].Agente < atribuicoes[j].Agente
		}
		return atribuicoes[i].Tarefa < atribuicoes[j].Tarefa
	})
	var utilizacao []UtilizacaoAgente
	for _, nome := range nomesAgentes {
		pct := 0.0
		if makespan > 0 {
			pct = math.Round(float64(ocupado[nome])/float64(makespan)*1000) / 10
		}
		utilizacao = append(utilizacao, UtilizacaoAgente{
			Agente: nome, OcupadoMin: ocupado[nome], UtilizacaoPc: pct, Tarefas: contagem[nome],
		})
	}
	return Resultado{
		Atribuicoes: atribuicoes, MakespanMin: makespan,
		CaminhoCritico: critico, DuracaoCaminhoCriticoMin: durCritica,
		Utilizacao: utilizacao, Aviso: avisoSimulacao,
	}, nil
}
