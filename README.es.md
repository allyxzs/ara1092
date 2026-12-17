<p align="center"><img src="assets/demo.gif" alt="ARA 1092 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1092 logo" width="120"></p>

# ARA 1092 — Atlas de Saneamiento

**Mapea datos y lugares de saneamiento — cobertura de agua y alcantarillado, pérdidas y los hogares aún excluidos, barrio a barrio, solo en tu máquina.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1092/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1092 convierte las cifras de saneamiento por barrio que aportas en un atlas local: cada lugar obtiene cobertura de agua/alcantarillado, pérdidas en la distribución, proporción con fosa séptica, el número de hogares aún sin agua o sin alcantarillado y un índice de prioridad (vacío de alcantarillado 45% · vacío de agua 35% · pérdidas 20%) clasificado como consolidado / mejorando / atención / crítico. La cobertura de la ciudad se pondera por hogares y los mayores vacíos van primero.

- Mapa en bloques por barrio, recoloreable por prioridad, agua, alcantarillado o pérdidas; haz clic en un bloque para ver detalles
- Tarjetas de indicadores: cobertura ponderada de agua/alcantarillado, pérdidas medias, hogares sin agua/alcantarillado
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG generado por el propio código

## Interfaz

![ARA 1092](assets/print.png)

## Gráfico generado por el propio código

![gráfico](assets/grafico.svg)

## Cómo ejecutar

Sin dependencias externas. Solo biblioteca estándar. (Go, solo biblioteca estándar)

```bash
./bin/ara1092 demo
./bin/ara1092 map exemplo/bairros.json
./bin/ara1092 grafico assets/grafico.svg
./bin/ara1092 serve   # http://127.0.0.1:10920
make check
```

La CLI también acepta `--lang en|pt|es` y `--version`.

## Demo determinista

```text
ARA 1092 — Atlas de Saneamiento (demo, 2026-12-17)
- Lagoa Seca     water  63.0%  sewage  29.0%  loss  44.0%  priority 53.70  critical     gaps 414/795 homes
- Porto Velho    water  74.0%  sewage  41.0%  loss  38.0%  priority 43.25  critical     gaps 515/1168 homes
- Vila Ribeira   water  86.0%  sewage  58.0%  loss  31.0%  priority 30.00  attention    gaps 434/1302 homes
weighted coverage water 87.36% · sewage 68.13% · mean loss 25.42% · 1844 homes without water · 4651 without sewage · worst Lagoa Seca
```

## Ejemplo de entrada

Mira [`exemplo/`](exemplo/) — datos ficticios y fijos (fecha de referencia 2026-12-17), totalmente sin conexión. Cada barrio: `name`, `households`, `water_coverage_pct`, `sewage_coverage_pct`, `loss_pct`, `septic_tank_pct`.

## API local

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1092","porta":10920}` |
| GET | `/api/demo` | resumen de la demo determinista |
| POST | `/api/map` | mapea `{"neighborhoods":[...]}` |

## Pruebas

```bash
make test
make check   # pruebas + diff del gráfico byte a byte + demo + ejemplo
```

## Privacidad

Funciona solo en `127.0.0.1:10920`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN predeterminado, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Los datos de la demo son **ficticios**. Es un organizador local de las cifras que aportas; **no** sustituye a la empresa de saneamiento, al regulador ni a la autoridad de salud pública, y el índice de prioridad es una clasificación ilustrativa — no un plan oficial de inversión, un proyecto de ingeniería ni una evaluación de calidad del agua.

## Licencia

MIT © 2026 allyxzs. Mira [LICENSE](LICENSE).
