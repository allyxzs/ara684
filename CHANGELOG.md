# Changelog

## 1.0.0 — 2026-12-15

- Primeira versão do ARA 684 Gravador de Fluxos: ações locais gravadas
  como fita (abrir, clicar, digitar, enviar tecla, selecionar, rolar,
  conferir, extrair, esperar) e repetidas como automação simulada.
- Variáveis {{assim}} com validação de definição (iniciais ou
  extraídas por passos anteriores), condições por passo
  (var, var==valor, var!=valor), conferência de valores, extração
  para variável e relatório de repetição passo a passo com durações
  simuladas determinísticas.
- Edição da fita: remover, duplicar, mover e inserir passos (CLI e
  API), sempre sem mexer no fluxo original.
- Gravador cassete em 127.0.0.1:6840: carretéis que giram, contador,
  botões REC/PLAY/STOP e lista de faixas. A repetição é simulada —
  nenhum aplicativo é controlado de verdade; segredos mascarados.
