package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestDemoPlacarConferido(t *testing.T) {
	f, v := demoFluxo()
	if !v.Valido {
		t.Fatalf("demo inválida: %v", v.Erros)
	}
	r := repetir(f)
	if r.TotalPassos != 9 || r.Ok != 9 || r.Falhas != 0 || r.Pulados != 0 {
		t.Fatalf("placar inesperado: %+v", r)
	}
	if !r.Sucesso || !r.SimulacaoLocal {
		t.Fatalf("demo deveria ter sucesso simulado: %+v", r)
	}
	if r.VariaveisFinais["protocolo"] != "REL-2026-1215" {
		t.Fatalf("protocolo extraído errado: %v", r.VariaveisFinais)
	}
	if r.DuracaoTotalMs != v.DuracaoEstMs {
		t.Fatalf("duração %d != estimada %d", r.DuracaoTotalMs, v.DuracaoEstMs)
	}
}

func TestSegredoMascaradoNaDemo(t *testing.T) {
	dados, _ := json.Marshal(demoRelatorio())
	if strings.Contains(string(dados), "demo-nao-usar") {
		t.Fatalf("senha vazou no relatório: %s", dados)
	}
	if !strings.Contains(string(dados), "••••") {
		t.Fatalf("esperava máscara ••••: %s", dados)
	}
}

func TestValidacaoErros(t *testing.T) {
	casos := map[string]string{
		"acao desconhecida": `{"nome":"x","passos":[{"id":"a","acao":"voar","alvo":"#x"}]}`,
		"id repetido":       `{"nome":"x","passos":[{"id":"a","acao":"clicar","alvo":"#x"},{"id":"a","acao":"clicar","alvo":"#y"}]}`,
		"variavel fantasma": `{"nome":"x","passos":[{"id":"a","acao":"digitar","alvo":"#x","parametros":{"texto":"{{fantasma}}"}}]}`,
		"digitar sem texto": `{"nome":"x","passos":[{"id":"a","acao":"digitar","alvo":"#x"}]}`,
		"fita vazia":        `{"nome":"x","passos":[]}`,
		"condicao torta":    `{"nome":"x","variaveis":{"ok":"1"},"passos":[{"id":"a","acao":"clicar","alvo":"#x","se":"ok === 1"}]}`,
	}
	for nome, entrada := range casos {
		if _, _, err := analisarFluxo([]byte(entrada)); err == nil {
			t.Errorf("%s: esperava erro de validação", nome)
		}
	}
}

func TestVariavelExtraidaValeDepois(t *testing.T) {
	entrada := `{"nome":"x","passos":[
		{"id":"ler","acao":"extrair","alvo":"#codigo","parametros":{"salvar_como":"codigo","valor_simulado":"ABC-1"}},
		{"id":"usar","acao":"digitar","alvo":"#busca","parametros":{"texto":"{{codigo}}"},"se":"codigo==ABC-1"}
	]}`
	f, _, err := analisarFluxo([]byte(entrada))
	if err != nil {
		t.Fatal(err)
	}
	r := repetir(f)
	if r.Ok != 2 || r.VariaveisFinais["codigo"] != "ABC-1" {
		t.Fatalf("extrair/usar falhou: %+v", r)
	}
	// Usar antes de extrair é erro de validação.
	antes := `{"nome":"x","passos":[
		{"id":"usar","acao":"digitar","alvo":"#busca","parametros":{"texto":"{{codigo}}"}},
		{"id":"ler","acao":"extrair","alvo":"#codigo","parametros":{"salvar_como":"codigo","valor_simulado":"ABC-1"}}
	]}`
	if _, _, err := analisarFluxo([]byte(antes)); err == nil {
		t.Fatal("usar variável antes de extrair deveria falhar")
	}
}

func TestCondicaoPulaPasso(t *testing.T) {
	entrada := `{"nome":"x","variaveis":{"plano":"gratuito"},"passos":[
		{"id":"exportar","acao":"clicar","alvo":"#exportar","se":"plano==pro"},
		{"id":"fim","acao":"clicar","alvo":"#fim"}
	]}`
	f, _, err := analisarFluxo([]byte(entrada))
	if err != nil {
		t.Fatal(err)
	}
	r := repetir(f)
	if r.Pulados != 1 || r.Ok != 1 || !r.Sucesso {
		t.Fatalf("condição falsa deveria pular sem falhar: %+v", r)
	}
}

func TestFalhaSimuladaParaFita(t *testing.T) {
	entrada := `{"nome":"x","passos":[
		{"id":"a","acao":"clicar","alvo":"#a","falha_simulada":true},
		{"id":"b","acao":"clicar","alvo":"#b"}
	]}`
	f, _, err := analisarFluxo([]byte(entrada))
	if err != nil {
		t.Fatal(err)
	}
	r := repetir(f)
	if r.Falhas != 1 || r.Pulados != 1 || r.Sucesso {
		t.Fatalf("parar_no_erro padrão deveria parar a fita: %+v", r)
	}
	// Com parar_no_erro=false, a fita segue.
	entrada2 := strings.Replace(entrada, `"nome":"x"`, `"nome":"x","parar_no_erro":false`, 1)
	f2, _, err := analisarFluxo([]byte(entrada2))
	if err != nil {
		t.Fatal(err)
	}
	r2 := repetir(f2)
	if r2.Falhas != 1 || r2.Ok != 1 {
		t.Fatalf("sem parar no erro, o passo seguinte deveria tocar: %+v", r2)
	}
}

func TestConferirDivergenteFalha(t *testing.T) {
	entrada := `{"nome":"x","passos":[
		{"id":"conf","acao":"conferir","alvo":"#total",
		 "parametros":{"esperado":"R$ 10,00","encontrado_simulado":"R$ 9,00"}}
	]}`
	f, _, err := analisarFluxo([]byte(entrada))
	if err != nil {
		t.Fatal(err)
	}
	r := repetir(f)
	if r.Falhas != 1 || !strings.Contains(r.Passos[0].Detalhe, "conferência falhou") {
		t.Fatalf("conferência divergente deveria falhar: %+v", r)
	}
}

func TestEdicaoDaFita(t *testing.T) {
	f, _ := demoFluxo()
	removido, err := removerPasso(f, "esperar-carregar")
	if err != nil || len(removido.Passos) != 8 {
		t.Fatalf("remover falhou: %v %d", err, len(removido.Passos))
	}
	if len(f.Passos) != 9 {
		t.Fatal("edição não deveria mexer no fluxo original")
	}
	duplicado, err := duplicarPasso(f, "clicar-entrar")
	if err != nil || duplicado.Passos[4].ID != "clicar-entrar-copia" {
		t.Fatalf("duplicar falhou: %v %+v", err, duplicado.Passos[4])
	}
	duplicado2, err := duplicarPasso(duplicado, "clicar-entrar")
	if err != nil || indicePasso(duplicado2, "clicar-entrar-copia2") < 0 {
		t.Fatalf("duplicar de novo deveria gerar -copia2: %v", err)
	}
	movido, err := moverPasso(f, "exportar-pdf", 1)
	if err != nil || movido.Passos[0].ID != "exportar-pdf" {
		t.Fatalf("mover falhou: %v", err)
	}
	inserido, err := inserirPasso(f, 10, Passo{ID: "arquivar", Acao: "clicar", Alvo: "#arquivar"})
	if err != nil || inserido.Passos[9].ID != "arquivar" {
		t.Fatalf("inserir falhou: %v", err)
	}
	if _, err := removerPasso(f, "nao-existe"); err == nil {
		t.Fatal("remover passo inexistente deveria falhar")
	}
	if _, err := moverPasso(f, "exportar-pdf", 99); err == nil {
		t.Fatal("mover para fora da fita deveria falhar")
	}
	if _, err := inserirPasso(f, 1, Passo{ID: "abrir-sistema", Acao: "clicar", Alvo: "#x"}); err == nil {
		t.Fatal("inserir id repetido deveria falhar")
	}
}

func TestSubstituirEMascarar(t *testing.T) {
	saida, faltando := substituir("oi {{nome}}, {{sumiu}}", map[string]string{"nome": "Marina"})
	if saida != "oi Marina, {{sumiu}}" || len(faltando) != 1 {
		t.Fatalf("substituir errado: %q %v", saida, faltando)
	}
	if mascararValor("senha", "abc") != "••••" || mascararValor("mes", "dezembro") != "dezembro" {
		t.Fatal("mascararValor errado")
	}
}

func TestGraficoDeterministico(t *testing.T) {
	g := graficoSVG()
	if g != graficoSVG() {
		t.Fatal("gráfico não é determinístico")
	}
	for _, trecho := range []string{"ARA 684", "9 passos", "9 ok", "exportar-pdf"} {
		if !strings.Contains(g, trecho) {
			t.Errorf("gráfico sem %q", trecho)
		}
	}
}
