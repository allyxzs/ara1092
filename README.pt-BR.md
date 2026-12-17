<p align="center"><img src="assets/demo.gif" alt="ARA 1092 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1092 logo" width="120"></p>

# ARA 1092 — Atlas de Saneamento

**Mapeia dados e lugares de saneamento — cobertura de água e esgoto, perdas e os domicílios ainda de fora, bairro a bairro, só na sua máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1092/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1092 transforma os números de saneamento por bairro que você fornece num atlas local: cada lugar ganha cobertura de água/esgoto, perdas na distribuição, parcela com fossa séptica, o número de domicílios ainda sem água ou sem esgoto e um índice de prioridade (vazio de esgoto 45% · vazio de água 35% · perdas 20%) classificado como consolidado / melhorando / atenção / crítico. A cobertura da cidade é ponderada por domicílios e os maiores vazios vêm primeiro.

- Mapa em blocos por bairro, recolorível por prioridade, água, esgoto ou perdas; clique num bloco para detalhes
- Cartões de indicadores: cobertura ponderada de água/esgoto, perdas médias, domicílios sem água/esgoto
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline, gráfico SVG gerado pelo próprio código

## Interface

![ARA 1092](assets/print.png)

## Gráfico gerado pelo próprio código

![gráfico](assets/grafico.svg)

## Como rodar

Sem dependências externas. Só biblioteca padrão. (Go, só biblioteca padrão)

```bash
./bin/ara1092 demo
./bin/ara1092 map exemplo/bairros.json
./bin/ara1092 grafico assets/grafico.svg
./bin/ara1092 serve   # http://127.0.0.1:10920
make check
```

A CLI também aceita `--lang en|pt|es` e `--version`.

## Demo determinística

```text
ARA 1092 — Atlas de Saneamento (demo, 2026-12-17)
- Lagoa Seca     water  63.0%  sewage  29.0%  loss  44.0%  priority 53.70  critical     gaps 414/795 homes
- Porto Velho    water  74.0%  sewage  41.0%  loss  38.0%  priority 43.25  critical     gaps 515/1168 homes
- Vila Ribeira   water  86.0%  sewage  58.0%  loss  31.0%  priority 30.00  attention    gaps 434/1302 homes
weighted coverage water 87.36% · sewage 68.13% · mean loss 25.42% · 1844 homes without water · 4651 without sewage · worst Lagoa Seca
```

## Exemplo de entrada

Veja [`exemplo/`](exemplo/) — dados fictícios e fixos (data de referência 2026-12-17), totalmente offline. Cada bairro: `name`, `households`, `water_coverage_pct`, `sewage_coverage_pct`, `loss_pct`, `septic_tank_pct`.

## API local

| Método | Rota | Descrição |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1092","porta":10920}` |
| GET | `/api/demo` | resumo da demo determinística |
| POST | `/api/map` | mapeia `{"neighborhoods":[...]}` |

## Testes

```bash
make test
make check   # testes + diff do gráfico byte a byte + demo + exemplo
```

## Privacidade

Roda só em `127.0.0.1:10920`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

Os dados da demo são **fictícios**. É um organizador local dos números que você fornece; **não** substitui a concessionária de saneamento, o regulador nem a autoridade de saúde pública, e o índice de prioridade é um ranking ilustrativo — não um plano oficial de investimento, projeto de engenharia ou avaliação de qualidade da água.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
