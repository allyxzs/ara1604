# ARA 1604 — Chemical Reaction Balancer

[English](README.md) · [Português](README.pt-BR.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

> Una balanza para ecuaciones: coeficientes exactos, con comprobación de átomos.

## Qué hace

Balancea ecuaciones químicas resolviendo el sistema lineal de conservación de átomos con aritmética racional exacta (sin punto flotante, sin adivinar). Acepta paréntesis como Ca(OH)2 y Fe2(SO4)3, ignora los coeficientes escritos y devuelve los menores coeficientes enteros positivos con comprobación átomo a átomo (p. ej. C 3=3, H 8=8, O 10=10). Las ecuaciones sin balanceo único se rechazan con explicación, en vez de una respuesta errónea.

![Captura de la interfaz](assets/print.png)

![Gráfico generado por el propio código](assets/grafico.svg)

## Demo

```sh
./bin/ara1604 demo
./bin/ara1604 balance exemplo/equacao.json
```

La demo balancea la combustión del propano: C3H8 + 5 O2 -> 3 CO2 + 4 H2O, con la comprobación C 3=3, H 8=8, O 10=10.

## Cómo ejecutarlo

```sh
make test
make demo
make serve   # http://127.0.0.1:16040
```

The web interface is fully trilingual (English by default, Português and
Español in the EN/PT/ES selector; the choice is saved in localStorage).
A interface web é trilíngue completa (inglês padrão, português e espanhol no
seletor EN/PT/ES, preferência salva). La interfaz web es trilingüe completa
(inglés por defecto, portugués y español en el selector EN/PT/ES).

## API (solo local)

| Route | Description |
|---|---|
| `GET /` | Trilingual web interface |
| `GET /api/health` | `{"ok":true,"agente":"ara1604","porta":16040}` |
| `GET /api/demo` | Deterministic offline demo (JSON) |
| `POST /api/balance` | Main analysis (JSON in, JSON out) |

## Pruebas

```sh
make check
```

Tests cover the domain core, the three interface languages (same i18n keys in
EN/PT/ES, selector, linked READMEs) and the deterministic chart.

## Privacidad

Local-first: binds only to `127.0.0.1:16040`, standard library only, zero
dependencies, no external network, no CDN, no telemetry, no account.

## Límites honestos

Balancear solo garantiza la conservación de átomos: no verifica si la reacción realmente ocurre, sus condiciones, cargas/iones, estados físicos o energía. Las ecuaciones iónicas con cargas y las semirreacciones redox están fuera del alcance.

Herramienta educativa: una ecuación balanceada no es una receta. Nunca mezcles químicos según esta salida; sigue las normas de seguridad del docente/laboratorio.

## Licencia

MIT — Copyright (c) 2026 allyxzs. See [LICENSE](LICENSE).
