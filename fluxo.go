package main

// Núcleo do ARA 684 — Gravador de Fluxos.
//
// Um fluxo é uma sequência gravada de ações locais (abrir, clicar,
// digitar, conferir, extrair...) com parâmetros e variáveis {{assim}}.
// O gravador edita a fita (inserir, remover, mover, duplicar passos) e
// repete em SIMULAÇÃO, com relatório passo a passo. Ele NÃO controla
// outros aplicativos de verdade: nenhum clique, tecla ou rede acontece
// fora desta máquina — é o ensaio da automação, não a automação.

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

const versao = "1.0.0"
const portaPadrao = 6840

// Ações que a fita sabe gravar, com a duração simulada base (ms).
var acoesValidas = map[string]struct {
	descricao   string
	duracaoBase int
	exigeAlvo   bool
}{
	"abrir":        {"abrir uma página ou tela", 800, true},
	"clicar":       {"clicar num elemento", 250, true},
	"digitar":      {"digitar um texto num campo", 300, true},
	"enviar_tecla": {"pressionar uma tecla (Enter, Tab...)", 120, true},
	"selecionar":   {"escolher uma opção numa lista", 350, true},
	"rolar":        {"rolar a tela até um ponto", 300, true},
	"conferir":     {"conferir se um valor é o esperado", 180, true},
	"extrair":      {"ler um valor da tela e guardar numa variável", 220, true},
	"esperar":      {"esperar um tempo (espera_ms)", 0, false},
}

// Passo é uma ação gravada na fita.
type Passo struct {
	ID            string         `json:"id"`
	Acao          string         `json:"acao"`
	Alvo          string         `json:"alvo,omitempty"`
	Parametros    map[string]any `json:"parametros,omitempty"`
	EsperaMs      int            `json:"espera_ms,omitempty"`
	Se            string         `json:"se,omitempty"` // condição: "var", "var==valor", "var!=valor"
	FalhaSimulada bool           `json:"falha_simulada,omitempty"`
}

// Fluxo é a fita inteira: nome, variáveis e passos em ordem.
type Fluxo struct {
	Nome        string            `json:"nome"`
	Variaveis   map[string]string `json:"variaveis,omitempty"`
	PararNoErro *bool             `json:"parar_no_erro,omitempty"`
	Passos      []Passo           `json:"passos"`
}

func (f *Fluxo) pararNoErro() bool {
	return f.PararNoErro == nil || *f.PararNoErro
}

var reVariavel = regexp.MustCompile(`\{\{\s*([A-Za-z_][A-Za-z0-9_]*)\s*\}\}`)
var reID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`)

// variaveisReferenciadas lista os {{nomes}} usados num texto, em ordem.
func variaveisReferenciadas(texto string) []string {
	var nomes []string
	vistos := map[string]bool{}
	for _, m := range reVariavel.FindAllStringSubmatch(texto, -1) {
		if !vistos[m[1]] {
			vistos[m[1]] = true
			nomes = append(nomes, m[1])
		}
	}
	return nomes
}

// substituir troca {{variavel}} pelos valores; devolve os nomes que
// faltaram (sem valor conhecido).
func substituir(texto string, vars map[string]string) (string, []string) {
	var faltando []string
	saida := reVariavel.ReplaceAllStringFunc(texto, func(trecho string) string {
		nome := reVariavel.FindStringSubmatch(trecho)[1]
		if valor, ok := vars[nome]; ok {
			return valor
		}
		faltando = append(faltando, nome)
		return trecho
	})
	return saida, faltando
}

func ehSegredo(chave string) bool {
	c := strings.ToLower(chave)
	for _, marca := range []string{"senha", "token", "segredo", "chave", "password", "secret"} {
		if strings.Contains(c, marca) {
			return true
		}
	}
	return false
}

// mascararValor esconde segredos: •••• (sem nem os últimos caracteres,
// porque aqui o valor pode ser a senha digitada no ensaio).
func mascararValor(chave, valor string) string {
	if ehSegredo(chave) && valor != "" {
		return "••••"
	}
	return valor
}

func textoParam(p Passo, chave string) (string, bool) {
	if p.Parametros == nil {
		return "", false
	}
	v, ok := p.Parametros[chave]
	if !ok {
		return "", false
	}
	s, ok := v.(string)
	return s, ok
}

// analisarCondicao quebra "var", "var==valor" ou "var!=valor".
func analisarCondicao(cond string) (variavel, operador, esperado string, err error) {
	cond = strings.TrimSpace(cond)
	if cond == "" {
		return "", "", "", fmt.Errorf("condição vazia")
	}
	for _, op := range []string{"==", "!="} {
		if i := strings.Index(cond, op); i >= 0 {
			variavel = strings.TrimSpace(cond[:i])
			esperado = strings.TrimSpace(cond[i+len(op):])
			if !reID.MatchString(variavel) {
				return "", "", "", fmt.Errorf("condição %q: variável inválida %q", cond, variavel)
			}
			if esperado == "" || strings.HasPrefix(esperado, "=") || strings.HasPrefix(esperado, "!") {
				return "", "", "", fmt.Errorf("condição %q: valor esperado inválido %q", cond, esperado)
			}
			return variavel, op, esperado, nil
		}
	}
	if !reID.MatchString(cond) {
		return "", "", "", fmt.Errorf("condição %q inválida (use var, var==valor ou var!=valor)", cond)
	}
	return cond, "", "", nil
}

func avaliarCondicao(cond string, vars map[string]string) (bool, string) {
	variavel, operador, esperado, err := analisarCondicao(cond)
	if err != nil {
		return false, err.Error()
	}
	atual, existe := vars[variavel]
	switch operador {
	case "==":
		return existe && atual == esperado,
			fmt.Sprintf("%s=%q, esperado %q", variavel, mascararValor(variavel, atual), esperado)
	case "!=":
		return !existe || atual != esperado,
			fmt.Sprintf("%s=%q, diferente de %q", variavel, mascararValor(variavel, atual), esperado)
	default:
		return existe && atual != "" && atual != "false" && atual != "0",
			fmt.Sprintf("%s=%q", variavel, mascararValor(variavel, atual))
	}
}

// Validacao é o relatório de conferência da fita antes de repetir.
type Validacao struct {
	Nome         string   `json:"nome"`
	Valido       bool     `json:"valido"`
	TotalPassos  int      `json:"total_passos"`
	Variaveis    []string `json:"variaveis"`
	AcoesUsadas  []string `json:"acoes_usadas"`
	DuracaoEstMs int      `json:"duracao_estimada_ms"`
	Erros        []string `json:"erros,omitempty"`
	Avisos       []string `json:"avisos,omitempty"`
}

// duracaoPasso estima a duração simulada de um passo (ms), já com o
// texto resolvido quando é digitar (40ms por caractere, teto de 3s).
func duracaoPasso(p Passo, vars map[string]string) int {
	base := acoesValidas[p.Acao].duracaoBase
	if p.Acao == "digitar" {
		if texto, ok := textoParam(p, "texto"); ok {
			resolvido, _ := substituir(texto, vars)
			extra := 40 * len([]rune(resolvido))
			if extra > 3000 {
				extra = 3000
			}
			base += extra
		}
	}
	return base + p.EsperaMs
}

// validarFluxo confere a fita inteira sem repetir nada: ids, ações,
// alvos, parâmetros obrigatórios, variáveis definidas (iniciais ou
// extraídas por passos anteriores) e condições bem formadas.
func validarFluxo(f *Fluxo) Validacao {
	v := Validacao{Nome: f.Nome, TotalPassos: len(f.Passos)}
	erro := func(formato string, args ...any) {
		v.Erros = append(v.Erros, fmt.Sprintf(formato, args...))
	}
	if strings.TrimSpace(f.Nome) == "" {
		erro("fluxo sem nome")
	}
	if len(f.Passos) == 0 {
		erro("fita vazia: grave ao menos um passo")
	}
	definidas := map[string]bool{}
	for nome := range f.Variaveis {
		definidas[nome] = true
		v.Variaveis = append(v.Variaveis, nome)
	}
	ids := map[string]bool{}
	acoes := map[string]bool{}
	varsSimuladas := map[string]string{}
	for nome, valor := range f.Variaveis {
		varsSimuladas[nome] = valor
	}
	for i, p := range f.Passos {
		rotulo := fmt.Sprintf("passo %d (%s)", i+1, p.ID)
		if !reID.MatchString(p.ID) {
			erro("%s: id inválido (letras, números, - e _)", rotulo)
		}
		if ids[p.ID] {
			erro("%s: id repetido na fita", rotulo)
		}
		ids[p.ID] = true
		def, conhecida := acoesValidas[p.Acao]
		if !conhecida {
			nomes := make([]string, 0, len(acoesValidas))
			for nome := range acoesValidas {
				nomes = append(nomes, nome)
			}
			sort.Strings(nomes)
			erro("%s: ação desconhecida %q (válidas: %s)", rotulo, p.Acao, strings.Join(nomes, ", "))
			continue
		}
		acoes[p.Acao] = true
		if def.exigeAlvo && strings.TrimSpace(p.Alvo) == "" {
			erro("%s: ação %s exige alvo", rotulo, p.Acao)
		}
		if p.EsperaMs < 0 {
			erro("%s: espera_ms negativa", rotulo)
		}
		switch p.Acao {
		case "digitar":
			if _, ok := textoParam(p, "texto"); !ok {
				erro("%s: digitar exige parametros.texto", rotulo)
			}
		case "esperar":
			if p.EsperaMs <= 0 {
				erro("%s: esperar exige espera_ms maior que zero", rotulo)
			}
		case "conferir":
			if _, ok := textoParam(p, "esperado"); !ok {
				erro("%s: conferir exige parametros.esperado", rotulo)
			}
		case "extrair":
			salvar, ok := textoParam(p, "salvar_como")
			if !ok || !reID.MatchString(salvar) {
				erro("%s: extrair exige parametros.salvar_como (nome de variável)", rotulo)
			}
			if _, ok := textoParam(p, "valor_simulado"); !ok {
				erro("%s: extrair exige parametros.valor_simulado (o que a tela mostraria no ensaio)", rotulo)
			}
		case "enviar_tecla":
			if _, ok := textoParam(p, "tecla"); !ok {
				erro("%s: enviar_tecla exige parametros.tecla", rotulo)
			}
		case "selecionar":
			if _, ok := textoParam(p, "opcao"); !ok {
				erro("%s: selecionar exige parametros.opcao", rotulo)
			}
		}
		// Variáveis referenciadas precisam já existir neste ponto da fita.
		textos := []string{p.Alvo}
		for _, valor := range p.Parametros {
			if s, ok := valor.(string); ok {
				textos = append(textos, s)
			}
		}
		for _, texto := range textos {
			for _, nome := range variaveisReferenciadas(texto) {
				if !definidas[nome] {
					erro("%s: variável {{%s}} não definida (nem nas variáveis, nem extraída antes)", rotulo, nome)
				}
			}
		}
		if p.Se != "" {
			variavel, _, _, err := analisarCondicao(p.Se)
			if err != nil {
				erro("%s: %s", rotulo, err)
			} else if !definidas[variavel] {
				erro("%s: condição usa variável %q não definida neste ponto", rotulo, variavel)
			}
		}
		if p.FalhaSimulada {
			v.Avisos = append(v.Avisos, rotulo+": falha simulada declarada (o ensaio vai falhar aqui)")
		}
		v.DuracaoEstMs += duracaoPasso(p, varsSimuladas)
		// Extrair define a variável para os passos seguintes.
		if p.Acao == "extrair" {
			if salvar, ok := textoParam(p, "salvar_como"); ok {
				if !definidas[salvar] {
					v.Variaveis = append(v.Variaveis, salvar)
				}
				definidas[salvar] = true
				if valor, ok := textoParam(p, "valor_simulado"); ok {
					resolvido, _ := substituir(valor, varsSimuladas)
					varsSimuladas[salvar] = resolvido
				}
			}
		}
	}
	for acao := range acoes {
		v.AcoesUsadas = append(v.AcoesUsadas, acao)
	}
	sort.Strings(v.Variaveis)
	sort.Strings(v.AcoesUsadas)
	v.Valido = len(v.Erros) == 0
	return v
}

func analisarFluxo(dados []byte) (*Fluxo, Validacao, error) {
	var f Fluxo
	dec := json.NewDecoder(strings.NewReader(string(dados)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&f); err != nil {
		return nil, Validacao{}, fmt.Errorf("JSON do fluxo inválido: %w", err)
	}
	v := validarFluxo(&f)
	if !v.Valido {
		return &f, v, fmt.Errorf("fluxo inválido: %s", strings.Join(v.Erros, "; "))
	}
	return &f, v, nil
}

// ------------------------------------------------------------- repetição

type PassoRelatorio struct {
	ID            string            `json:"id"`
	Acao          string            `json:"acao"`
	Alvo          string            `json:"alvo,omitempty"`
	Parametros    map[string]string `json:"parametros,omitempty"`
	Status        string            `json:"status"` // ok | falha | pulado
	DuracaoMs     int               `json:"duracao_ms"`
	RelogioMs     int               `json:"relogio_ms"`
	Detalhe       string            `json:"detalhe"`
	VariavelSalva string            `json:"variavel_salva,omitempty"`
}

type Relatorio struct {
	Nome            string            `json:"nome"`
	SimulacaoLocal  bool              `json:"simulacao_local"`
	Aviso           string            `json:"aviso"`
	Sucesso         bool              `json:"sucesso"`
	TotalPassos     int               `json:"total_passos"`
	Ok              int               `json:"ok"`
	Falhas          int               `json:"falhas"`
	Pulados         int               `json:"pulados"`
	DuracaoTotalMs  int               `json:"duracao_total_ms"`
	VariaveisFinais map[string]string `json:"variaveis_finais"`
	Passos          []PassoRelatorio  `json:"passos"`
}

// repetir toca a fita em simulação: resolve variáveis, avalia
// condições, confere valores, extrai variáveis e monta o relatório.
// Nenhum aplicativo real é controlado.
func repetir(f *Fluxo) Relatorio {
	vars := map[string]string{}
	for nome, valor := range f.Variaveis {
		vars[nome] = valor
	}
	r := Relatorio{
		Nome:           f.Nome,
		SimulacaoLocal: true,
		Aviso:          "repetição simulada: nenhum aplicativo foi controlado de verdade",
		TotalPassos:    len(f.Passos),
	}
	relogio := 0
	parou := false
	for _, p := range f.Passos {
		pr := PassoRelatorio{ID: p.ID, Acao: p.Acao}
		alvoResolvido, _ := substituir(p.Alvo, vars)
		pr.Alvo = alvoResolvido
		if len(p.Parametros) > 0 {
			pr.Parametros = map[string]string{}
			chaves := make([]string, 0, len(p.Parametros))
			for chave := range p.Parametros {
				chaves = append(chaves, chave)
			}
			sort.Strings(chaves)
			for _, chave := range chaves {
				bruto := fmt.Sprintf("%v", p.Parametros[chave])
				resolvido, _ := substituir(bruto, vars)
				pr.Parametros[chave] = mascararValor(chave, resolvido)
				// Texto digitado que veio de variável de senha também mascara.
				if chave == "texto" {
					for _, nome := range variaveisReferenciadas(bruto) {
						if ehSegredo(nome) {
							pr.Parametros[chave] = "••••"
						}
					}
				}
			}
		}
		switch {
		case parou:
			pr.Status = "pulado"
			pr.Detalhe = "não tocou: a fita parou num erro anterior (parar_no_erro)"
		case p.Se != "" && !func() bool { ok, _ := avaliarCondicao(p.Se, vars); return ok }():
			_, detalhe := avaliarCondicao(p.Se, vars)
			pr.Status = "pulado"
			pr.Detalhe = fmt.Sprintf("condição %q falsa (%s)", p.Se, detalhe)
		case p.FalhaSimulada:
			pr.Status = "falha"
			pr.DuracaoMs = duracaoPasso(p, vars)
			pr.Detalhe = "falha simulada declarada na gravação"
			if f.pararNoErro() {
				parou = true
			}
		default:
			pr.Status = "ok"
			pr.DuracaoMs = duracaoPasso(p, vars)
			pr.Detalhe = detalhePasso(p, vars, alvoResolvido)
			if p.Acao == "conferir" {
				esperado, _ := textoParam(p, "esperado")
				esperado, _ = substituir(esperado, vars)
				encontrado, tem := textoParam(p, "encontrado_simulado")
				if !tem {
					encontrado = esperado
				}
				encontrado, _ = substituir(encontrado, vars)
				if encontrado != esperado {
					pr.Status = "falha"
					pr.Detalhe = fmt.Sprintf("conferência falhou: esperado %q, tela simulada mostra %q",
						esperado, encontrado)
					if f.pararNoErro() {
						parou = true
					}
				}
			}
			if p.Acao == "extrair" && pr.Status == "ok" {
				salvar, _ := textoParam(p, "salvar_como")
				valor, _ := textoParam(p, "valor_simulado")
				valor, _ = substituir(valor, vars)
				vars[salvar] = valor
				pr.VariavelSalva = salvar
				pr.Detalhe = fmt.Sprintf("extraiu %s=%q de %s", salvar, mascararValor(salvar, valor), alvoResolvido)
			}
		}
		relogio += pr.DuracaoMs
		pr.RelogioMs = relogio
		switch pr.Status {
		case "ok":
			r.Ok++
		case "falha":
			r.Falhas++
		case "pulado":
			r.Pulados++
		}
		r.Passos = append(r.Passos, pr)
	}
	r.DuracaoTotalMs = relogio
	r.Sucesso = r.Falhas == 0
	r.VariaveisFinais = map[string]string{}
	for nome, valor := range vars {
		r.VariaveisFinais[nome] = mascararValor(nome, valor)
	}
	return r
}

func detalhePasso(p Passo, vars map[string]string, alvo string) string {
	resolver := func(chave string) string {
		bruto, _ := textoParam(p, chave)
		resolvido, _ := substituir(bruto, vars)
		return resolvido
	}
	switch p.Acao {
	case "abrir":
		return "abriria " + alvo
	case "clicar":
		return "clicaria em " + alvo
	case "digitar":
		texto := resolver("texto")
		for _, nome := range variaveisReferenciadas(mustTexto(p, "texto")) {
			if ehSegredo(nome) {
				texto = "••••"
			}
		}
		return fmt.Sprintf("digitaria %q em %s", texto, alvo)
	case "enviar_tecla":
		return fmt.Sprintf("pressionaria %s em %s", resolver("tecla"), alvo)
	case "selecionar":
		return fmt.Sprintf("selecionaria %q em %s", resolver("opcao"), alvo)
	case "rolar":
		return "rolaria até " + alvo
	case "conferir":
		return fmt.Sprintf("conferiu %s: %q", alvo, resolver("esperado"))
	case "esperar":
		return fmt.Sprintf("esperaria %dms", p.EsperaMs)
	default:
		return p.Acao + " em " + alvo
	}
}

func mustTexto(p Passo, chave string) string {
	s, _ := textoParam(p, chave)
	return s
}

// ------------------------------------------------------------- edição

func copiarFluxo(f *Fluxo) *Fluxo {
	dados, _ := json.Marshal(f)
	var copia Fluxo
	_ = json.Unmarshal(dados, &copia)
	return &copia
}

func indicePasso(f *Fluxo, id string) int {
	for i, p := range f.Passos {
		if p.ID == id {
			return i
		}
	}
	return -1
}

// removerPasso corta um passo da fita.
func removerPasso(f *Fluxo, id string) (*Fluxo, error) {
	i := indicePasso(f, id)
	if i < 0 {
		return nil, fmt.Errorf("passo %q não está na fita", id)
	}
	copia := copiarFluxo(f)
	copia.Passos = append(copia.Passos[:i], copia.Passos[i+1:]...)
	return copia, nil
}

// duplicarPasso copia um passo logo depois do original, com id novo
// (id-copia, id-copia2, ...).
func duplicarPasso(f *Fluxo, id string) (*Fluxo, error) {
	i := indicePasso(f, id)
	if i < 0 {
		return nil, fmt.Errorf("passo %q não está na fita", id)
	}
	copia := copiarFluxo(f)
	novo := copia.Passos[i]
	novoID := id + "-copia"
	for n := 2; indicePasso(copia, novoID) >= 0; n++ {
		novoID = fmt.Sprintf("%s-copia%d", id, n)
	}
	novo.ID = novoID
	copia.Passos = append(copia.Passos, Passo{})
	copy(copia.Passos[i+2:], copia.Passos[i+1:])
	copia.Passos[i+1] = novo
	return copia, nil
}

// moverPasso muda um passo para a posição dada (1 = começo da fita).
func moverPasso(f *Fluxo, id string, posicao int) (*Fluxo, error) {
	i := indicePasso(f, id)
	if i < 0 {
		return nil, fmt.Errorf("passo %q não está na fita", id)
	}
	if posicao < 1 || posicao > len(f.Passos) {
		return nil, fmt.Errorf("posição %d fora da fita (1..%d)", posicao, len(f.Passos))
	}
	copia := copiarFluxo(f)
	passo := copia.Passos[i]
	copia.Passos = append(copia.Passos[:i], copia.Passos[i+1:]...)
	destino := posicao - 1
	copia.Passos = append(copia.Passos, Passo{})
	copy(copia.Passos[destino+1:], copia.Passos[destino:])
	copia.Passos[destino] = passo
	return copia, nil
}

// inserirPasso grava um passo novo na posição dada (1..len+1).
func inserirPasso(f *Fluxo, posicao int, passo Passo) (*Fluxo, error) {
	if posicao < 1 || posicao > len(f.Passos)+1 {
		return nil, fmt.Errorf("posição %d fora da fita (1..%d)", posicao, len(f.Passos)+1)
	}
	if indicePasso(f, passo.ID) >= 0 {
		return nil, fmt.Errorf("já existe um passo com id %q", passo.ID)
	}
	copia := copiarFluxo(f)
	destino := posicao - 1
	copia.Passos = append(copia.Passos, Passo{})
	copy(copia.Passos[destino+1:], copia.Passos[destino:])
	copia.Passos[destino] = passo
	return copia, nil
}
