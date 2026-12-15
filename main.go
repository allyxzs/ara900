package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

const versao = "1.0.0"

const ajuda = `ARA 900 — Orquestrador Multiagente (central de despacho ferroviário)
Equipes de agentes simulados trabalhando juntas: DAG de tarefas,
atribuição por capacidade, escalonamento determinístico e caminho
crítico. Simulação local rotulada — sem IA, sem rede, nada sai da máquina.

Uso:
  ./bin/ara900 demo                  equipe fictícia (4 agentes, 8 tarefas)
  ./bin/ara900 planejar arquivo.json escalona o plano do arquivo (JSON)
  ./bin/ara900 grafico [arquivo]     Gantt SVG da demo (padrão: stdout)
  ./bin/ara900 serve [--porta N]     central web em 127.0.0.1:9000
  ./bin/ara900 --version             versão
  ./bin/ara900 --help                esta ajuda

Formato do plano (veja exemplo/plano.json):
  {"agentes":[{"nome":"Alfa","capacidades":["dados"],"velocidade":1.2}],
   "tarefas":[{"id":"T1","titulo":"...","capacidade":"dados",
               "duracao_min":30,"depende_de":[]}]}
`

func main() {
	if err := executar(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

func executar(args []string) error {
	if len(args) == 0 {
		fmt.Print(ajuda)
		return nil
	}
	switch args[0] {
	case "--version", "-version", "version":
		fmt.Println("ara900", versao)
		return nil
	case "--help", "-h", "help", "ajuda":
		fmt.Print(ajuda)
		return nil
	case "demo":
		return rodarDemo()
	case "planejar":
		if len(args) < 2 {
			return fmt.Errorf("uso: planejar arquivo.json")
		}
		dados, err := os.ReadFile(args[1])
		if err != nil {
			return err
		}
		var entrada PlanoEntrada
		if err := json.Unmarshal(dados, &entrada); err != nil {
			return fmt.Errorf("JSON inválido em %s: %w", args[1], err)
		}
		resultado, err := Planejar(entrada)
		if err != nil {
			return err
		}
		imprimirResultado(resultado)
		return nil
	case "grafico":
		svg := GraficoSVG()
		if len(args) >= 2 {
			return os.WriteFile(args[1], []byte(svg), 0o644)
		}
		fmt.Print(svg)
		return nil
	case "serve":
		porta := portaPadrao
		for i := 1; i < len(args); i++ {
			if args[i] == "--porta" && i+1 < len(args) {
				p, err := strconv.Atoi(args[i+1])
				if err != nil {
					return fmt.Errorf("porta inválida: %s", args[i+1])
				}
				porta = p
				i++
			} else {
				return fmt.Errorf("argumento desconhecido: %s", args[i])
			}
		}
		return servir(porta)
	default:
		return fmt.Errorf("comando desconhecido: %s (tente --help)", args[0])
	}
}
