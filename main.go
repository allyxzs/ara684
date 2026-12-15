package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

const ajuda = `ARA 684 — Gravador de Fluxos
Ações gravadas e repetidas como automação, num gravador cassete local.

Uso:
  ara684 demo                          toca a fita de demonstração (simulação)
  ara684 validar <fluxo.json>          confere a fita: ids, ações, variáveis
  ara684 repetir <fluxo.json>          repete em simulação, com relatório
  ara684 editar <fluxo.json> --remover ID
  ara684 editar <fluxo.json> --duplicar ID
  ara684 editar <fluxo.json> --mover ID:POSICAO
                                       edita a fita e imprime o JSON novo
  ara684 serve [porta]                 gravador cassete web em http://127.0.0.1:6840
  ara684 grafico [arquivo]             fita SVG da demo (padrão: assets/grafico.svg)
  ara684 versao                        mostra a versão
  ara684 help                          esta ajuda

A repetição é sempre SIMULADA: nenhum aplicativo é controlado de
verdade, nenhum clique ou tecla sai desta máquina. Segredos (senha,
token...) aparecem sempre mascarados (••••) na saída, na UI e nos logs.
`

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		io.WriteString(os.Stdout, ajuda)
		return
	}
	switch args[0] {
	case "help", "-h", "--help", "ajuda":
		io.WriteString(os.Stdout, ajuda)
	case "versao", "--version", "-v":
		fmt.Printf("ARA 684 Gravador de Fluxos %s\n", versao)
	case "demo":
		f, v := demoFluxo()
		imprimirJSON(map[string]any{"validacao": v, "relatorio": repetir(f)})
	case "validar":
		f, v := lerFluxoArquivo(args[1:])
		_ = f
		imprimirJSON(v)
	case "repetir":
		f, _ := lerFluxoArquivo(args[1:])
		r := repetir(f)
		imprimirJSON(r)
		if !r.Sucesso {
			os.Exit(3) // a fita tocou, mas nem todos os passos passaram
		}
	case "editar":
		if err := comandoEditar(args[1:]); err != nil {
			falhar(err)
		}
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err := os.WriteFile(destino, []byte(graficoSVG()), 0o644); err != nil {
			falhar(err)
		}
		fmt.Printf("gráfico gravado em %s\n", destino)
	case "serve", "servir":
		porta := portaPadrao
		if len(args) > 1 {
			p, err := strconv.Atoi(args[1])
			if err != nil || p < 1 || p > 65535 {
				fmt.Fprintln(os.Stderr, "erro: porta inválida:", args[1])
				os.Exit(2)
			}
			porta = p
		}
		if err := servir(porta); err != nil {
			falhar(err)
		}
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n\n%s", args[0], ajuda)
		os.Exit(2)
	}
}

func falhar(err error) {
	fmt.Fprintln(os.Stderr, "erro:", err)
	os.Exit(1)
}

func imprimirJSON(valor any) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(valor)
}

func lerFluxoArquivo(args []string) (*Fluxo, Validacao) {
	if len(args) == 0 || strings.HasPrefix(args[0], "--") {
		falhar(fmt.Errorf("informe o arquivo do fluxo (ex.: exemplo/fluxo-exemplo.json)"))
	}
	dados, err := os.ReadFile(args[0])
	if err != nil {
		falhar(err)
	}
	f, v, err := analisarFluxo(dados)
	if err != nil {
		imprimirJSON(v)
		falhar(err)
	}
	return f, v
}

func comandoEditar(args []string) error {
	if len(args) < 3 {
		return fmt.Errorf("uso: ara684 editar <fluxo.json> --remover ID | --duplicar ID | --mover ID:POSICAO")
	}
	dados, err := os.ReadFile(args[0])
	if err != nil {
		return err
	}
	f, _, err := analisarFluxo(dados)
	if err != nil {
		return err
	}
	var editado *Fluxo
	switch args[1] {
	case "--remover":
		editado, err = removerPasso(f, args[2])
	case "--duplicar":
		editado, err = duplicarPasso(f, args[2])
	case "--mover":
		id, posTexto, ok := strings.Cut(args[2], ":")
		if !ok {
			return fmt.Errorf("--mover espera ID:POSICAO (ex.: exportar-pdf:1)")
		}
		posicao, convErr := strconv.Atoi(posTexto)
		if convErr != nil {
			return fmt.Errorf("posição inválida: %q", posTexto)
		}
		editado, err = moverPasso(f, id, posicao)
	default:
		return fmt.Errorf("operação desconhecida %q (--remover, --duplicar, --mover)", args[1])
	}
	if err != nil {
		return err
	}
	if v := validarFluxo(editado); !v.Valido {
		return fmt.Errorf("a edição deixaria a fita inválida: %s", strings.Join(v.Erros, "; "))
	}
	imprimirJSON(editado)
	return nil
}
