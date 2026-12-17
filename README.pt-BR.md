<p align="center"><img src="assets/demo.gif" alt="ARA 1156 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1156 logo" width="120"></p>

# ARA 1156 — Guia de Crianças

**Orientação em linguagem simples sobre crianças, por idade e tema — só na sua máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1156/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1156 responde perguntas de quem cuida (`idade_meses`, `tema`, `urgencia` 1-5) com orientação em linguagem simples. Cada pergunta é mapeada para uma faixa etária — bebê (0-11 meses), primeira infância (12-35), pré-escola (36-71), escolar (72-143) ou adolescente (144-215) — e para a orientação do seu tema: sono, alimentação, brincar, escola, segurança ou emoções. As respostas voltam ordenadas por prioridade (maior urgência primeiro, depois a criança mais nova), com a contagem de perguntas urgentes (urgência 4-5). Idades, temas ou urgências inválidos são rejeitados com erro claro.

- Herói de ondas turquesa com um cartão-boia por tema, sobre ondas SVG em camadas
- Orientação para as 30 combinações tema × faixa etária, em linguagem simples
- Interface trilíngue EN (padrão) / PT / ES com preferência salva; CLI `--lang en|pt|es`
- CLI + API JSON local, demo determinística offline, gráfico SVG do próprio código

## Interface

![ARA 1156](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Como rodar

Sem dependências externas. Go, só biblioteca padrão; o lançador `bin/ara1156` compila.

```bash
./bin/ara1156 demo
./bin/ara1156 demo --lang pt
./bin/ara1156 guide exemplo/perguntas.json
./bin/ara1156 grafico assets/grafico.svg
./bin/ara1156 serve   # http://127.0.0.1:11560
make check
```

## Demo determinística

```text
ARA 1156 — Guia de Crianças (demo, 2026-12-17)
1. [Segurança · 20 meses · urgência 5/5] Portõezinhos nas escadas, remédios e produtos de limpeza trancados, mão dada perto da rua e capacete nos brinquedos de rodinha.
2. [Emoções · 54 meses · urgência 5/5] Nomeie os sentimentos em voz alta, ofereça um cantinho da calma, elogie a gentileza e mantenha limites consistentes.
3. [Sono · 8 meses · urgência 4/5] Mantenha a mesma rotina calma de dormir e coloque o bebê sempre de barriga para cima, em berço vazio.
Perguntas: 7 · Urgentes (4-5): 4
```

## Exemplo de entrada

Veja [`exemplo/perguntas.json`](exemplo/perguntas.json) — dados fictícios e fixos (data de referência 2026-12-17), totalmente offline. Temas: `sleep|food|play|school|safety|emotions`.

```json
{"perguntas": [{"idade_meses": 8, "tema": "sleep", "urgencia": 4}]}
```

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1156","porta":11560}` |
| GET | `/api/demo` | resumo da demo determinística |
| POST | `/api/guide` | orienta `{"perguntas":[{"idade_meses":8,"tema":"sleep","urgencia":4}]}` |

## Testes

```bash
make test
make check   # testes + diff do gráfico byte a byte + demo + exemplo
```

## Privacidade

Roda só em `127.0.0.1:11560`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage` (`ara1156-lang`).

## Limites honestos

Apenas informação geral em linguagem simples. **Não** substitui pediatra nem outro profissional qualificado, e não diagnostica nem trata nada. Se a criança parecer doente, se machucar ou você estiver preocupado, procure atendimento profissional sem demora.

## Licença

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
