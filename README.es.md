<p align="center"><img src="assets/demo.gif" alt="ARA 1624 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1624 logo" width="120"></p>

# ARA 1624 — Laboratorio de Fotosíntesis

**Luz, CO2, temperatura y agua tiran de una hoja: descubre qué factor la limita.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1624/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1624 estima la fotosíntesis de una hoja desde luz, CO2, temperatura y agua con curvas de respuesta saturantes y un óptimo de temperatura: muestra la tasa de asimilación, oxígeno y glucosa diarios por metro cuadrado, la eficiencia de cada factor y nombra el factor limitante.

- Cámara de luz de la hoja con rayos de sol sobre la lámina
- Factor limitante nombrado, con la eficiencia de cada factor
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada

## Interfaz

![ARA 1624](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Cómo ejecutarlo localmente

Sin dependencias externas. Solo biblioteca estándar. (Go)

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

## Entrada de ejemplo

See [`exemplo/`](exemplo/) — datos ficticios y fijos (fecha de referencia 2026-12-18), totalmente sin conexión.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1624","porta":16240}` |
| GET | `/api/demo` | resumen determinístico de la demo |
| POST | `/api/analyze` | analiza la entrada JSON |

## Pruebas

```bash
make test
make check   # pruebas + diff byte a byte del gráfico + demo + ejemplo
```

## Privacidad

Se ejecuta solo en `127.0.0.1`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN predeterminado, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Modelo de enseñanza con curvas genéricas: especie, edad de la hoja, nutrientes y aclimatación cambian mucho las tasas reales, y se ignora la respiración nocturna. No es pronóstico de rendimiento ni consejo agronómico; para decisiones de producción consulta a un agrónomo.

## Licencia

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
