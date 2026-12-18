# ARA 1524 — Family Mediation Planner

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1524 logo" width="124">

> Everyone at the round table — topics, priorities and minutes, planned with care.

Local, private and trilingual (EN/PT/ES). The server binds only to `127.0.0.1:15240`, uses only the standard library, and sends nothing anywhere.

## What it does

A round-table planner for family mediation sessions: topics by priority, agreement levels, time per topic and ground rules — organized before anyone sits down. Private and offline.

- Family mediation session planner, not legal advice.
- Score, indicators, item-by-item status, warnings and next steps — computed locally from your JSON.
- Interface: round table planner (dark premium dashboard, accent `#f9a8d4`), complete in EN/PT/ES.

## Demo (deterministic, offline)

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

## Screenshot

![print](assets/print.png)

## Chart

![grafico](assets/grafico.svg)

## How to run

```sh
./bin/ara1524 demo
./bin/ara1524 plan exemplo/familia.json
./bin/ara1524 grafico assets/grafico.svg   # TypeScript: grafico prints to stdout
./bin/ara1524 serve   # http://127.0.0.1:15240
make check
```

The web interface is complete in English, Portuguese and Spanish: visible EN/PT/ES selector, preference saved in `localStorage`, English by default. CLI accepts `--lang en|pt|es`.

## API

- `GET /api/health` → `{"ok":true,"agente":"ara1524","porta":15240}`
- `GET /api/demo` → deterministic demo result as JSON
- `POST /api/plan` → analyze your JSON (same shape as `exemplo/familia.json`)

## Tests

```sh
make check   # tests + deterministic chart diff + demo + example
```

Tests cover the core logic, the three i18n dictionaries (same key set), the selector/localStorage/English default, the three READMEs linking to each other, and the HTTP API.

## Privacy

Everything runs on your machine. No accounts, no telemetry, no CDN, no external network calls. Your data never leaves `127.0.0.1`.

## Honest limits

Honest limits: a session organizer, not legal advice and not mediation itself. Family agreements — especially involving children, support or property — may need a qualified mediator, a lawyer and, in many cases, court approval to be valid. If there is violence or coercion, seek specialized help and local authorities first.

## License

MIT — see [LICENSE](LICENSE). Part of the ARA family (15xx Justice, Rights & Society).
