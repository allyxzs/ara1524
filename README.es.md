# ARA 1524 — Planificador de Mediación Familiar

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" alt="ARA 1524 logo" width="124">

> Everyone at the round table — topics, priorities and minutes, planned with care.

Local, privado y trilingüe (EN/PT/ES). El servidor escucha solo en `127.0.0.1:15240`, usa solo la biblioteca estándar y no envía nada fuera.

## Qué hace

Un planificador de mesa redonda para sesiones de mediación familiar: temas por prioridad, niveles de acuerdo, tiempo por tema y reglas básicas — organizado antes de sentarse. Privado y sin conexión.

- Family mediation session planner, not legal advice.
- Score, indicators, item-by-item status, warnings and next steps — computed locally from your JSON.
- Interface: round table planner (dark premium dashboard, accent `#f9a8d4`), complete in EN/PT/ES.

## Demostración (determinista, sin conexión)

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

## Captura de pantalla

![print](assets/print.png)

## Gráfico

![grafico](assets/grafico.svg)

## Cómo ejecutar

```sh
./bin/ara1524 demo
./bin/ara1524 plan exemplo/familia.json
./bin/ara1524 grafico assets/grafico.svg   # TypeScript: grafico imprime en stdout
./bin/ara1524 serve   # http://127.0.0.1:15240
make check
```

La interfaz web es completa en inglés, portugués y español: selector EN/PT/ES visible, preferencia guardada en `localStorage`, inglés por defecto. La CLI acepta `--lang en|pt|es`.

## API

- `GET /api/health` → `{"ok":true,"agente":"ara1524","porta":15240}`
- `GET /api/demo` → resultado determinista de la demo en JSON
- `POST /api/plan` → analiza tu JSON (mismo formato que `exemplo/familia.json`)

## Pruebas

```sh
make check   # pruebas + diff del gráfico determinista + demo + ejemplo
```

Las pruebas cubren el núcleo, los tres diccionarios i18n (mismo conjunto de claves), selector/localStorage/inglés por defecto, los tres README enlazándose y la API HTTP.

## Privacidad

Todo se ejecuta en tu máquina. Sin cuentas, sin telemetría, sin CDN, sin llamadas de red externas. Tus datos nunca salen de `127.0.0.1`.

## Límites honestos

Límites honestos: organizador de sesiones, no es asesoramiento jurídico ni la mediación en sí. Los acuerdos familiares — especialmente con hijos, manutención o bienes — pueden necesitar un mediador cualificado, un abogado y, en muchos casos, aprobación judicial para ser válidos. Si hay violencia o coerción, busca ayuda especializada y a las autoridades locales primero.

## Licencia

MIT — ver [LICENSE](LICENSE). Parte de la familia ARA (15xx Justicia, Derechos y Sociedad).
