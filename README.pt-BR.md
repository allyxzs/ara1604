# ARA 1604 — Chemical Reaction Balancer

[English](README.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

> Uma balança para equações: coeficientes exatos, com conferência de átomos.

## O que faz

Balanceia equações químicas resolvendo o sistema linear de conservação de átomos com aritmética racional exata (sem ponto flutuante, sem chute). Aceita parênteses como Ca(OH)2 e Fe2(SO4)3, ignora coeficientes digitados e devolve os menores coeficientes inteiros positivos com conferência átomo a átomo (ex.: C 3=3, H 8=8, O 10=10). Equações sem balanceamento único são recusadas com explicação, em vez de resposta errada.

![Print da interface](assets/print.png)

![Gráfico gerado pelo próprio código](assets/grafico.svg)

## Demo

```sh
./bin/ara1604 demo
./bin/ara1604 balance exemplo/equacao.json
```

A demo balanceia a combustão do propano: C3H8 + 5 O2 -> 3 CO2 + 4 H2O, com a conferência C 3=3, H 8=8, O 10=10.

## Como rodar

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

## API (somente local)

| Route | Description |
|---|---|
| `GET /` | Trilingual web interface |
| `GET /api/health` | `{"ok":true,"agente":"ara1604","porta":16040}` |
| `GET /api/demo` | Deterministic offline demo (JSON) |
| `POST /api/balance` | Main analysis (JSON in, JSON out) |

## Testes

```sh
make check
```

Tests cover the domain core, the three interface languages (same i18n keys in
EN/PT/ES, selector, linked READMEs) and the deterministic chart.

## Privacidade

Local-first: binds only to `127.0.0.1:16040`, standard library only, zero
dependencies, no external network, no CDN, no telemetry, no account.

## Limites honestos

Balancear só garante conservação de átomos: não verifica se a reação realmente acontece, suas condições, cargas/íons, estados físicos ou energia. Equações iônicas com cargas e semirreações redox estão fora do escopo.

Ferramenta educacional: equação balanceada não é receita. Nunca misture químicos com base nesta saída; siga as regras de segurança do professor/laboratório.

## Licença

MIT — Copyright (c) 2026 allyxzs. See [LICENSE](LICENSE).
