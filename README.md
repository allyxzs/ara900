<p align="center">
  <img src="assets/demo.gif" width="820" alt="Central de despacho: os vagões-tarefa entram nos trilhos de cada agente até o sinal ficar verde">
</p>

<p align="center">
  <img src="assets/logo.svg" width="96" alt="Sinal ferroviário sobre trilhos com vagões coloridos">
</p>

<h1 align="center">ARA 900 — Orquestrador Multiagente</h1>

<p align="center"><em>Cada agente no seu trilho, nenhuma tarefa fora do horário.</em></p>

<p align="center">
  <img src="assets/print.png" width="820" alt="Quadro da central de despacho com um trilho por agente e o caminho crítico em borda clara">
</p>

O **Orquestrador Multiagente** monta equipes de agentes trabalhando
juntas: você descreve os agentes (capacidades e velocidade) e as tarefas
(duração, capacidade exigida e dependências), e ele calcula o
**escalonamento completo** — quem faz o quê, quando começa, quando
termina, qual é o **caminho crítico** e a **utilização** de cada agente.
Tudo **100% na sua máquina**, em Go só com a biblioteca padrão: sem rede,
sem nuvem, sem conta, sem telemetria.

> **Honestidade científica:** é uma **simulação local com agentes
> simulados (sem IA)**. O escalonamento é calculado de verdade
> (DAG + list scheduling determinístico), mas nenhuma tarefa é executada
> e nenhum "agente" pensa — são registros de nome, capacidade e
> velocidade. Serve para planejar e comparar planos, não para fingir
> uma equipe autônoma.

É o agente **900** da família ARA (9xx — Inteligência & Pesquisa).

## A demonstração

`./bin/ara900 demo` despacha uma equipe fictícia de 4 agentes
(Alfa, Bravo, Charlie, Delta) num relatório de 8 tarefas, sempre com os
mesmos valores, em qualquer máquina ou clone:

| ID | Tarefa | Agente | Início | Fim | Crítica? |
|---|---|---|---|---|---|
| T1 | Coletar fontes | Alfa | 0 min | 34 min | * |
| T2 | Inventariar dados | Delta | 0 min | 23 min | |
| T3 | Analisar dados | Delta | 34 min | 80 min | * |
| T6 | Escrever o texto | Alfa | 80 min | 118 min | |
| T4 | Protótipo do painel | Bravo | 80 min | 140 min | * |
| T5 | Gráficos do relatório | Delta | 80 min | 112 min | |
| T7 | Revisar tudo | Charlie | 140 min | 174 min | * |
| T8 | Publicar | Alfa | 174 min | 187 min | * |

- **Makespan: 187 min** (do primeiro início ao último fim).
- **Caminho crítico: T1 → T3 → T4 → T7 → T8** (195 min nominais) — é
  ele que manda no prazo; atrasar fora dele não muda a entrega.
- Utilização: Delta 54,0% (101 min), Alfa 45,5% (85 min),
  Bravo 32,1% (60 min), Charlie 18,2% (34 min).

<p align="center">
  <img src="assets/grafico.svg" width="820" alt="Gantt da equipe simulada: um trilho por agente, blocos por tarefa, borda clara no caminho crítico">
</p>

## Como o despacho decide

1. Valida o plano: agentes/tarefas duplicados, dependência desconhecida,
   ciclo no DAG e tarefa sem agente capaz são erros claros.
2. Calcula o **caminho crítico** (maior caminho por duração nominal).
3. Escalonamento por **list scheduling determinístico**: entre as
   tarefas prontas (dependências cumpridas), entra primeiro a de maior
   caminho restante até o fim; cada tarefa vai para o agente capaz que a
   **termina mais cedo** (velocidade conta: duração efetiva =
   teto(duração ÷ velocidade)), desempates sempre pelo nome/ID — mesmo
   plano, mesmo resultado, byte a byte.

## Como rodar

Pré-requisito: Go 1.22+ (só a biblioteca padrão, nada para baixar).

```sh
./bin/ara900 demo                       # equipe fictícia da demonstração
./bin/ara900 planejar exemplo/plano.json  # escalona o seu plano (JSON)
./bin/ara900 grafico assets/grafico.svg # Gantt SVG da demo
./bin/ara900 serve                      # central web em http://127.0.0.1:9000
./bin/ara900 --help                     # ajuda completa
```

O lançador `bin/ara900` compila o binário na primeira chamada (e quando
o código muda). Também dá para usar o `Makefile`: `make demo`,
`make serve`, `make test`, `make check`.

Formato do plano (veja `exemplo/plano.json`):

```json
{"agentes": [{"nome": "Alfa", "capacidades": ["dados"], "velocidade": 1.2}],
 "tarefas": [{"id": "T1", "titulo": "Analisar", "capacidade": "dados",
              "duracao_min": 50, "depende_de": []}]}
```

## A central de despacho web

`./bin/ara900 serve` abre a central em **http://127.0.0.1:9000** — só
nesta máquina, nunca na rede. A interface é o quadro de uma central de
despacho ferroviário: moldura de madeira e latão, um **trilho com
dormentes por agente**, vagões-tarefa posicionados pelo horário,
**sinais luminosos** pela utilização (verde/amarelo/vermelho) e a tabela
de horários. Dá para editar o JSON do plano na própria página e "puxar a
alavanca" para redespachar. Tudo desenhado à mão em CSS/SVG, fontes do
sistema, zero CDN — funciona offline.

### API JSON

| Rota | Método | O que faz |
|---|---|---|
| `/` | GET | a central de despacho (HTML) |
| `/api/health` | GET | `{"status":"ok", ...}` |
| `/api/demo` | GET | o plano da demo já escalonado |
| `/api/planejar` | POST | plano JSON → atribuições, makespan, caminho crítico, utilização |

Respostas: `200` sucesso, `400` plano inválido (ciclo, dependência
desconhecida, sem agente capaz…), `404` rota desconhecida, `405` método
errado. Corpo do POST limitado a 64 KB, `Cache-Control: no-store`.

```sh
curl -s -X POST http://127.0.0.1:9000/api/planejar \
  -H 'Content-Type: application/json' \
  -d @exemplo/plano.json
```

## Testes

```sh
make test    # go vet + go test ./... -count=1
make check   # testes + grafico byte a byte + demo + plano de exemplo
```

Os testes cobrem os valores fixos da demo (makespan 187, caminho
crítico), respeito às dependências, ausência de sobreposição por agente,
determinismo, detecção de ciclo, dependência desconhecida, falta de
agente capaz, efeito da velocidade, gráfico determinístico e o servidor
(health, página, demo e planejar via API).

## Privacidade

Local e privado por construção: o servidor escuta só em `127.0.0.1`,
não há chamadas de rede, CDN, fonte externa, conta ou telemetria. Seus
planos não saem da máquina.

## Licença

MIT — veja [LICENSE](LICENSE). Copyright (c) 2026 allyxzs.
