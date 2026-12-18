# ARA 1524 — Planejador de Mediação Familiar

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1524 logo" width="124">

> Everyone at the round table — topics, priorities and minutes, planned with care.

Local, privado e trilíngue (EN/PT/ES). O servidor escuta só em `127.0.0.1:15240`, usa apenas a biblioteca padrão e não envia nada para fora.

## O que faz

Um planejador de mesa redonda para sessões de mediação familiar: temas por prioridade, níveis de acordo, tempo por tema e regras de convivência — organizado antes de sentar. Privado e offline.

- Family mediation session planner, not legal advice.
- Score, indicators, item-by-item status, warnings and next steps — computed locally from your JSON.
- Interface: round table planner (dark premium dashboard, accent `#f9a8d4`), complete in EN/PT/ES.

## Demonstração (determinística, offline)

Input: [`exemplo/familia.json`](exemplo/familia.json) — fixed fictional data, reference date fixed, fully offline.

```json
{
  "agent": "ara1524",
  "score": 57.5,
  "metrics": [
    {
      "label": "topics",
      "value": 4
    },
    {
      "label": "participants",
      "value": 2
    },
    {
      "label": "sessions",
      "value": 3
    },
    {
      "label": "agreement",
      "value": 62.5
    },
    {
      "label": "gaps",
      "value": 1
    },
    {
      "label": "minutes",
      "value": 22.5
    }
  ],
  "items": [
    {
      "title": "Weekly schedule with the children",
      "detail": "priority 5/5 · agreement 40% · ~32 min/session",
      "status": "contested_s",
      "value": 40
    },
    {
      "title": "Holidays and birthdays",
      "detail": "priority 4/5 · agreement 70% · ~26 min/session",
      "status": "partial_s",
      "value": 70
    },
    {
      "title": "Shared expenses",
      "detail": "priority 3/5 · agreement 55% · ~19 min/session",
      "status": "partial_s",
      "value": 55
    },
    {
      "title": "School choices",
      "detail": "priority 2/5 · agreement 85% · ~13 min/session",
      "status": "aligned_s",
      "value": 85
    }
  ],
  "warnings": [
    "low_agreement",
    "children_professional"
  ],
  "steps": [
    "set_ground_rules",
    "agenda_by_priority",
    "write_agreements",
    "review_date"
  ]
}
```

## Captura de tela

![print](assets/print.png)

## Gráfico

![grafico](assets/grafico.svg)

## Como rodar

```sh
./bin/ara1524 demo
./bin/ara1524 plan exemplo/familia.json
./bin/ara1524 grafico assets/grafico.svg   # TypeScript: grafico imprime no stdout
./bin/ara1524 serve   # http://127.0.0.1:15240
make check
```

A interface web é completa em inglês, português e espanhol: seletor EN/PT/ES visível, preferência salva em `localStorage`, inglês como padrão. A CLI aceita `--lang en|pt|es`.

## API

- `GET /api/health` → `{"ok":true,"agente":"ara1524","porta":15240}`
- `GET /api/demo` → resultado determinístico da demo em JSON
- `POST /api/plan` → analisa o seu JSON (mesmo formato de `exemplo/familia.json`)

## Testes

```sh
make check   # testes + diff do gráfico determinístico + demo + exemplo
```

Os testes cobrem o núcleo, os três dicionários i18n (mesmo conjunto de chaves), seletor/localStorage/inglês padrão, os três READMEs se linkando e a API HTTP.

## Privacidade

Tudo roda na sua máquina. Sem contas, sem telemetria, sem CDN, sem chamadas de rede externas. Seus dados nunca saem de `127.0.0.1`.

## Limites honestos

Limites honestos: organizador de sessões, não é aconselhamento jurídico nem a própria mediação. Acordos familiares — especialmente envolvendo filhos, pensão ou bens — podem precisar de mediador qualificado, advogado e, em muitos casos, homologação judicial para valer. Se houver violência ou coerção, procure ajuda especializada e as autoridades locais primeiro.

## Licença

MIT — veja [LICENSE](LICENSE). Parte da família ARA (15xx Justiça, Direitos & Sociedade).
