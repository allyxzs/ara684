# ARA 684 — Gravador de Fluxos

![Demonstração do ARA 684](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="Logo: fita cassete com carretéis e botões REC, PLAY e STOP">

**Ações gravadas e repetidas como automação — num gravador cassete que ensaia a fita sem controlar aplicativo nenhum de verdade.**

Automatizar uma sequência de cliques e digitações direto no sistema
real é receita para estrago: um campo mudou de lugar e o robô digita a
senha no lugar errado. O ARA 684 é o ensaio antes da estreia: você
**grava a sequência** como uma fita de passos com parâmetros e
variáveis, **edita** a fita (cortar, duplicar, mover, inserir) e
**repete em simulação**, com relatório passo a passo do que
aconteceria — incluindo onde a conferência falharia e qual variável
seria extraída da tela.

É o agente **684** da família ARA **6xx de Automação & Integrações**:
Go só com a biblioteca padrão, local e privado, sem nuvem, sem conta,
sem telemetria. **Ele não controla outros aplicativos de verdade**:
nenhum clique, tecla ou conexão sai desta máquina.

## O que ele faz

- **Grava passos** de 9 ações: `abrir`, `clicar`, `digitar`,
  `enviar_tecla`, `selecionar`, `rolar`, `conferir`, `extrair` e
  `esperar`, cada um com alvo, parâmetros e espera opcional.
- **Variáveis** `{{assim}}` no alvo e nos parâmetros, resolvidas na
  repetição. A validação confere que toda variável usada já existe
  naquele ponto da fita — definida nas `variaveis` iniciais ou
  extraída por um passo anterior.
- **Condições por passo** — `"se": "protocolo"`, `"se": "plano==pro"`,
  `"se": "plano!=gratuito"`. Condição falsa pula o passo sem falhar a
  fita.
- **Conferência de valores** — `conferir` compara o `esperado` com o
  `encontrado_simulado` (o que a tela mostraria no ensaio) e falha se
  divergir.
- **Extração** — `extrair` guarda o `valor_simulado` numa variável
  (`salvar_como`) para os passos seguintes usarem.
- **Falha simulada e `parar_no_erro`** — declare `falha_simulada: true`
  num passo para ensaiar o pior caso; por padrão a fita para no erro
  (os restantes são pulados), ou segue com `"parar_no_erro": false`.
- **Edição da fita** — remover, duplicar (id novo `-copia`, `-copia2`…),
  mover e inserir passos, pela CLI ou pela API, sempre sem mexer no
  fluxo original e recusando edição que deixaria a fita inválida.
- **Relatório de repetição** — status (ok/falha/pulado), duração
  simulada determinística por ação (digitar custa 40ms por caractere),
  relógio acumulado, detalhe do que aconteceria e variáveis finais.
- **Segredos mascarados** — parâmetros e variáveis de senha/token
  aparecem como `••••` no relatório, na UI e nos logs.

## Demonstração (valores conferidos)

```console
$ ./bin/ara684 demo
```

A fita de demonstração, **"Fechar o relatório da manhã"** (a mesma de
[`exemplo/fluxo-exemplo.json`](exemplo/fluxo-exemplo.json)), toca
inteira na simulação:

| # | Passo | Ação | Duração | O que aconteceria |
|---|---|---|---|---|
| 1 | abrir-sistema | abrir | 800ms | abriria relatorios.local/entrar |
| 2 | digitar-usuario | digitar | 860ms | digitaria "marina.exemplo" em #usuario |
| 3 | digitar-senha | digitar | 820ms | digitaria "••••" em #senha |
| 4 | clicar-entrar | clicar | 250ms | clicaria em botão Entrar |
| 5 | esperar-carregar | esperar | 600ms | esperaria 600ms |
| 6 | selecionar-mes | selecionar | 350ms | selecionaria "dezembro/2026" em #mes |
| 7 | conferir-total | conferir | 180ms | conferiu #total-geral: "R$ 12.480,00" |
| 8 | extrair-protocolo | extrair | 220ms | extraiu protocolo="REL-2026-1215" |
| 9 | exportar-pdf | clicar | 250ms | clicaria em botão Exportar PDF (se: protocolo) |

Placar: **9 passos · 9 ok · 0 falhas · 0 pulados · 4330ms simulados**,
e a duração estimada na validação bate com a do relatório (4330ms).

![Interface: gravador cassete tocando a fita da demo](assets/print.png)

![Gráfico da demo: fita cassete e duração de cada faixa](assets/grafico.svg)

## Formato do fluxo

```json
{
  "nome": "Fechar o relatório da manhã",
  "variaveis": {"usuario": "marina.exemplo", "mes": "dezembro/2026"},
  "parar_no_erro": true,
  "passos": [
    {"id": "abrir-sistema", "acao": "abrir", "alvo": "relatorios.local/entrar"},
    {"id": "digitar-usuario", "acao": "digitar", "alvo": "#usuario",
     "parametros": {"texto": "{{usuario}}"}},
    {"id": "extrair-protocolo", "acao": "extrair", "alvo": "#protocolo",
     "parametros": {"salvar_como": "protocolo", "valor_simulado": "REL-2026-1215"}},
    {"id": "exportar-pdf", "acao": "clicar", "alvo": "botão Exportar PDF",
     "se": "protocolo"}
  ]
}
```

## Como rodar

Pré-requisito: Go 1.22+. Sem dependências externas.

```bash
./bin/ara684 demo                                        # toca a fita de demonstração
./bin/ara684 validar exemplo/fluxo-exemplo.json          # confere a fita
./bin/ara684 repetir exemplo/fluxo-exemplo.json          # repete em simulação
./bin/ara684 editar exemplo/fluxo-exemplo.json --duplicar clicar-entrar
./bin/ara684 editar exemplo/fluxo-exemplo.json --remover esperar-carregar
./bin/ara684 editar exemplo/fluxo-exemplo.json --mover esperar-carregar:2
./bin/ara684 grafico                                     # regenera assets/grafico.svg
./bin/ara684 serve                                       # http://127.0.0.1:6840
./bin/ara684 versao
```

`repetir` sai com código 3 quando a fita toca mas algum passo falha —
útil para encadear em script. `editar` imprime o JSON novo da fita e
recusa edição que a deixaria inválida (por exemplo, mover um passo
condicional para antes da extração da variável que ele usa).

## Interface web

`./bin/ara684 serve` sobe o gravador cassete em
**http://127.0.0.1:6840** (somente localhost): corpo de plástico
marrom, fita com etiqueta de papel, carretéis que giram, contador
mecânico e botões grandes **REC** (grava o passo do formulário no fim
da fita), **PLAY** (repete em simulação) e **STOP**. A lista de
faixas ao lado mostra o relatório passo a passo, e o JSON da fita fica
editável para conferir e tocar de novo.

## API

| Rota | O que faz |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara684","porta":6840}` |
| `GET /api/demo` | fluxo da demo (segredos mascarados), validação e relatório |
| `POST /api/validar` | corpo = fluxo JSON; devolve a validação |
| `POST /api/repetir` | corpo = fluxo JSON; devolve o relatório de repetição |
| `POST /api/editar` | corpo = `{fluxo, operacao, passo_id, posicao, passo}`; devolve a fita editada |

## Testes

```bash
make check   # go vet + go test + gráfico byte a byte + demo/validar/repetir/editar
```

14 testes cobrem o placar e as durações da demo, segredo mascarado,
erros de validação (ação desconhecida, id repetido, variável fantasma,
condição torta), variável extraída valendo só depois, condição que
pula, falha simulada parando (ou não) a fita, conferência divergente,
edição completa da fita, gráfico determinístico e a API
(health/demo/página/repetir/validar/editar, 400/404/405).

## Privacidade

Tudo roda na sua máquina: servidor só em `127.0.0.1:6840`, sem CDN,
sem telemetria, sem rede externa. A repetição é **sempre simulada** —
o gravador não clica, não digita e não controla aplicativo nenhum.
Segredos aparecem sempre mascarados (`••••`). Demo, testes e CI são
100% offline e determinísticos.

## Licença

MIT — veja [LICENSE](LICENSE). Copyright (c) 2026 allyxzs.
