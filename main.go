// ARA 509 — Maternidade & Bebês: gestação, enxoval, amamentação e primeiros
// meses, organizados localmente (família ARA 5xx).
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

const Versao = "1.0.0"

func uso() {
	fmt.Print(`ARA 509 — Maternidade & Bebês (local e privado)
Uso:
  ara509 demo                     demonstração determinística offline
  ara509 organizar arquivo.json [AAAA-MM-DD]
                                  resume o caderno JSON (exemplo/maternidade.json)
  ara509 gestacao <DUM> [AAAA-MM-DD]
                                  semanas/dias a partir da DUM informada
  ara509 grafico [arquivo.svg]    gera o gráfico SVG (padrão: stdout)
  ara509 serve                    interface web em http://127.0.0.1:5090
  ara509 --version | --help
Ressalva: não substitui acompanhamento pré-natal nem pediátrico, não
diagnostica e não orienta conduta.
`)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		uso()
		return
	}
	switch args[0] {
	case "--version", "version":
		fmt.Println("ara509", Versao)
	case "--help", "-h", "help":
		uso()
	case "demo":
		fmt.Print(RodarDemo())
	case "grafico":
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(GraficoSVG()), 0o644); err != nil {
				falhar(err)
			}
			fmt.Println("gráfico escrito em", args[1])
		} else {
			fmt.Print(GraficoSVG())
		}
	case "gestacao":
		if len(args) < 2 {
			falhar(fmt.Errorf("uso: ara509 gestacao <DUM AAAA-MM-DD> [referência AAAA-MM-DD]"))
		}
		ref := DataDemo
		if len(args) > 2 {
			ref = args[2]
		}
		g, err := CalcularGestacao(args[1], "", ref)
		if err != nil {
			falhar(err)
		}
		fmt.Printf("%d semanas e %d dias em %s · DPP estimada %s (daqui a %d dias) · %dº trimestre de calendário\n",
			g.Semanas, g.DiasNaSemana, ref, g.DPP, g.DiasAteDPP, g.Trimestre)
		fmt.Println("Conta de calendário a partir da DUM informada — não substitui o pré-natal.")
	case "organizar":
		if len(args) < 2 {
			falhar(fmt.Errorf("uso: ara509 organizar arquivo.json [AAAA-MM-DD]"))
		}
		dados, err := os.ReadFile(args[1])
		if err != nil {
			falhar(err)
		}
		c, err := LerCaderno(dados)
		if err != nil {
			falhar(err)
		}
		ref := DataDemo
		if len(args) > 2 {
			ref = args[2]
		}
		resumo, err := Organizar(c, ref)
		if err != nil {
			falhar(err)
		}
		saida, _ := json.MarshalIndent(resumo, "", "  ")
		fmt.Println(string(saida))
	case "serve":
		endereco := fmt.Sprintf("127.0.0.1:%d", Porta)
		fmt.Println("ARA 509 em http://" + endereco + " (só localhost; Ctrl+C para parar)")
		if err := http.ListenAndServe(endereco, NovoServidor()); err != nil {
			falhar(err)
		}
	default:
		uso()
		os.Exit(2)
	}
}

func falhar(err error) {
	fmt.Fprintln(os.Stderr, "erro:", err)
	os.Exit(1)
}
