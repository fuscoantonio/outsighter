# Outsighter

A map of what is happening in a town.

Live at **[outsighter.it](https://outsighter.it)**, currently covering Trieste.

Local events are announced in in a variety of places. Outsighter collects
those, works out what is an event, when and where it happens, and puts it on a map.

## How it works

```mermaid
flowchart LR
    A[collector] -->|documents| N((broker))
    N --> B[analysis]
    B -->|extracted events| N
    N -->|extracted events| C[event]
    C -->|writes geocoded events| D[(PostGIS)]
    E[ui] -->|reads| D
```

### Microservices
**collector** polls sources on a schedule and emits documents. It decides nothing about what an event is: it gathers
text that might describe one and leaves that judgement downstream.

**analysis** reads a document using LLMs and emits the events it contains.

**event** is where extracted events are geocoded and stored.

**ui** serves the page and the API.

## Tech

Postgres with PostGIS, NATS JetStream, React.js, MapLibre, Docker, Grafana + Loki. Deployed to a single VPS behind a Cloudflare tunnel.
