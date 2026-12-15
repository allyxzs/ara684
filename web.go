package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Servidor do gravador cassete: só 127.0.0.1, corpo limitado,
// Cache-Control: no-store. A API web NUNCA controla aplicativo nenhum:
// validar/repetir/editar aqui são sempre simulação local.

const maxCorpo = 1 << 20 // 1 MiB

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", paginaInicial)
	mux.HandleFunc("/api/health", apiHealth)
	mux.HandleFunc("/api/demo", apiDemo)
	mux.HandleFunc("/api/validar", apiValidar)
	mux.HandleFunc("/api/repetir", apiRepetir)
	mux.HandleFunc("/api/editar", apiEditar)
	return cabecalhosSeguros(mux)
}

func cabecalhosSeguros(proximo http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Cache-Control", "no-store")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy",
			"default-src 'self'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; base-uri 'none'; form-action 'self'")
		proximo.ServeHTTP(w, r)
	})
}

func servir(porta int) error {
	srv := &http.Server{
		Addr:              fmt.Sprintf("127.0.0.1:%d", porta),
		Handler:           novoMux(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	fmt.Printf("ARA 684 — gravador cassete ligado em http://127.0.0.1:%d (só nesta máquina; Ctrl+C desliga)\n", porta)
	return srv.ListenAndServe()
}

func escreverJSON(w http.ResponseWriter, status int, valor any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(valor)
}

func erroJSON(w http.ResponseWriter, status int, msg string) {
	escreverJSON(w, status, map[string]string{"erro": msg})
}

func metodo(w http.ResponseWriter, r *http.Request, permitido string) bool {
	if r.Method == permitido {
		return true
	}
	w.Header().Set("Allow", permitido)
	erroJSON(w, http.StatusMethodNotAllowed, "use "+permitido+" nesta rota")
	return false
}

func paginaInicial(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		erroJSON(w, http.StatusNotFound, "rota não encontrada nesta fita")
		return
	}
	if !metodo(w, r, http.MethodGet) {
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(paginaHTML()))
}

func apiHealth(w http.ResponseWriter, r *http.Request) {
	if !metodo(w, r, http.MethodGet) {
		return
	}
	escreverJSON(w, http.StatusOK, map[string]any{
		"ok": true, "agente": "ara684", "porta": portaPadrao,
	})
}

func apiDemo(w http.ResponseWriter, r *http.Request) {
	if !metodo(w, r, http.MethodGet) {
		return
	}
	f, v := demoFluxo()
	relatorio := repetir(f)
	// A fita devolvida à UI vai com segredos mascarados; o PLAY com a
	// máscara continua válido (é simulação).
	mascarado := copiarFluxo(f)
	for nome, valor := range mascarado.Variaveis {
		mascarado.Variaveis[nome] = mascararValor(nome, valor)
	}
	escreverJSON(w, http.StatusOK, map[string]any{
		"fluxo": mascarado, "validacao": v, "relatorio": relatorio,
	})
}

// lerFluxoDoCorpo lê e valida o JSON postado (sem controlar nada).
func lerFluxoDoCorpo(w http.ResponseWriter, r *http.Request) (*Fluxo, Validacao, bool) {
	dados, err := io.ReadAll(io.LimitReader(r.Body, maxCorpo+1))
	if err != nil || len(dados) > maxCorpo {
		erroJSON(w, http.StatusBadRequest, "corpo inválido ou maior que 1 MiB")
		return nil, Validacao{}, false
	}
	f, v, err := analisarFluxo(dados)
	if err != nil {
		escreverJSON(w, http.StatusBadRequest, map[string]any{
			"erro": err.Error(), "validacao": v,
		})
		return nil, v, false
	}
	return f, v, true
}

func apiValidar(w http.ResponseWriter, r *http.Request) {
	if !metodo(w, r, http.MethodPost) {
		return
	}
	_, v, ok := lerFluxoDoCorpo(w, r)
	if !ok {
		return
	}
	escreverJSON(w, http.StatusOK, v)
}

func apiRepetir(w http.ResponseWriter, r *http.Request) {
	if !metodo(w, r, http.MethodPost) {
		return
	}
	f, _, ok := lerFluxoDoCorpo(w, r)
	if !ok {
		return
	}
	escreverJSON(w, http.StatusOK, repetir(f))
}

type pedidoEdicao struct {
	Fluxo    json.RawMessage `json:"fluxo"`
	Operacao string          `json:"operacao"` // remover | duplicar | mover | inserir
	PassoID  string          `json:"passo_id"`
	Posicao  int             `json:"posicao"`
	Passo    *Passo          `json:"passo"`
}

func apiEditar(w http.ResponseWriter, r *http.Request) {
	if !metodo(w, r, http.MethodPost) {
		return
	}
	dados, err := io.ReadAll(io.LimitReader(r.Body, maxCorpo+1))
	if err != nil || len(dados) > maxCorpo {
		erroJSON(w, http.StatusBadRequest, "corpo inválido ou maior que 1 MiB")
		return
	}
	var pedido pedidoEdicao
	if err := json.Unmarshal(dados, &pedido); err != nil {
		erroJSON(w, http.StatusBadRequest, "JSON da edição inválido: "+err.Error())
		return
	}
	f, _, err := analisarFluxo(pedido.Fluxo)
	if err != nil {
		erroJSON(w, http.StatusBadRequest, err.Error())
		return
	}
	var editado *Fluxo
	switch pedido.Operacao {
	case "remover":
		editado, err = removerPasso(f, pedido.PassoID)
	case "duplicar":
		editado, err = duplicarPasso(f, pedido.PassoID)
	case "mover":
		editado, err = moverPasso(f, pedido.PassoID, pedido.Posicao)
	case "inserir":
		if pedido.Passo == nil {
			err = fmt.Errorf("inserir exige o campo passo")
		} else {
			editado, err = inserirPasso(f, pedido.Posicao, *pedido.Passo)
		}
	default:
		err = fmt.Errorf("operação desconhecida %q (remover, duplicar, mover, inserir)", pedido.Operacao)
	}
	if err != nil {
		erroJSON(w, http.StatusBadRequest, err.Error())
		return
	}
	v := validarFluxo(editado)
	escreverJSON(w, http.StatusOK, map[string]any{
		"fluxo": editado, "validacao": v,
	})
}
