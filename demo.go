package main

// Fita de demonstração determinística (offline, dados fictícios):
// "Fechar o relatório da manhã" — o mesmo fluxo de
// exemplo/fluxo-exemplo.json, embutido para a demo e o gráfico.

const demoJSON = `{
  "nome": "Fechar o relatório da manhã",
  "variaveis": {
    "usuario": "marina.exemplo",
    "senha_demo": "demo-nao-usar",
    "mes": "dezembro/2026"
  },
  "parar_no_erro": true,
  "passos": [
    {"id": "abrir-sistema", "acao": "abrir", "alvo": "relatorios.local/entrar"},
    {"id": "digitar-usuario", "acao": "digitar", "alvo": "#usuario",
     "parametros": {"texto": "{{usuario}}"}},
    {"id": "digitar-senha", "acao": "digitar", "alvo": "#senha",
     "parametros": {"texto": "{{senha_demo}}"}},
    {"id": "clicar-entrar", "acao": "clicar", "alvo": "botão Entrar"},
    {"id": "esperar-carregar", "acao": "esperar", "espera_ms": 600},
    {"id": "selecionar-mes", "acao": "selecionar", "alvo": "#mes",
     "parametros": {"opcao": "{{mes}}"}},
    {"id": "conferir-total", "acao": "conferir", "alvo": "#total-geral",
     "parametros": {"esperado": "R$ 12.480,00", "encontrado_simulado": "R$ 12.480,00"}},
    {"id": "extrair-protocolo", "acao": "extrair", "alvo": "#protocolo",
     "parametros": {"salvar_como": "protocolo", "valor_simulado": "REL-2026-1215"}},
    {"id": "exportar-pdf", "acao": "clicar", "alvo": "botão Exportar PDF",
     "se": "protocolo"}
  ]
}`

func demoFluxo() (*Fluxo, Validacao) {
	f, v, err := analisarFluxo([]byte(demoJSON))
	if err != nil {
		panic("demo inválida: " + err.Error())
	}
	return f, v
}

func demoRelatorio() Relatorio {
	f, _ := demoFluxo()
	return repetir(f)
}
