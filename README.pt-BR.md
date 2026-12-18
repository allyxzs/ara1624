<p align="center"><img src="assets/demo.gif" alt="ARA 1624 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1624 logo" width="120"></p>

# ARA 1624 — Laboratório de Fotossíntese

**Luz, CO2, temperatura e água puxam uma folha — descubra qual fator a limita.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1624/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1624 estima a fotossíntese de uma folha a partir de luz, CO2, temperatura e água com curvas de resposta saturantes e ótimo de temperatura: mostra a taxa de assimilação, oxigênio e glicose diários por metro quadrado, a eficiência de cada fator e nomeia o fator limitante.

- Câmara de luz da folha com raios de sol sobre a lâmina
- Fator limitante nomeado, com a eficiência de cada fator
- Interface trilíngue EN (padrão) / PT / ES com preferência salva

## Interface

![ARA 1624](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Como rodar localmente

Sem dependências externas. Só biblioteca padrão. (Go)

```bash
./bin/ara1624 demo
./bin/ara1624 analyze exemplo/folha.json
./bin/ara1624 grafico assets/grafico.svg
./bin/ara1624 serve   # http://127.0.0.1:16240
make check
```

Campos de entrada: `light_umol, co2_ppm, temp_c, water_percent`. CLI accepts `--lang en|pt|es`.

## Demo determinística

```text
ARA 1624 — Photosynthesis Lab (demo, 2026-12-18)
- Assimilation rate            14.49 umol/m2/s
- Oxygen per day               30.67 L/m2
- Glucose per day              37.56 g/m2
- Limiting factor efficiency   73.68 %
  Light efficiency             80 %
  CO2 efficiency               73.68 %
  Temperature efficiency       99.5 %
  Water efficiency             88.24 %
  Limiting factor              CO2
```

## Entrada de exemplo

See [`exemplo/`](exemplo/) — dados fictícios e fixos (data de referência 2026-12-18), totalmente offline.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1624","porta":16240}` |
| GET | `/api/demo` | resumo determinístico da demo |
| POST | `/api/analyze` | analisa a entrada JSON |

## Testes

```bash
make test
make check   # testes + diff byte a byte do gráfico + demo + exemplo
```

## Privacidade

Roda só em `127.0.0.1`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

Modelo de ensino com curvas genéricas: espécie, idade da folha, nutrientes e aclimatação mudam muito as taxas reais, e a respiração noturna é ignorada. Não é previsão de produtividade nem conselho agronômico; para decisões de produção consulte um agrônomo.

## Licença

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
