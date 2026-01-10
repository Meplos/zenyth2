# Zenyth

Zenyth est orchestrateur local de processus, agnostique du langage, piloté par événements.
Zenyth permet de : 
- référencer des processus
- les lancer avec paramètres
- planifier (cron)
- observer (état, durée, cpu/mem, logs)
- exposer tous les changements par événements
- permettre à chaque process de dialoguer via GooseMQ ou autre systeme de Pub/Sub

## Architecture
┌────────────┐
│   CLI / UI │
└─────┬──────┘
      │
┌─────▼─────────────────────────┐
│        Zenith Core            │
│                               │
│ ┌──────────────┐              │
│ │ Process Repo │              │
│ └──────────────┘              │
│                               │
│ ┌──────────────┐              │
│ │ Scheduler    │◄──cron      │
│ └──────────────┘              │
│                               │
│ ┌──────────────┐              │
│ │ Executor     │─── OS proc   │
│ └──────────────┘              │
│                               │
│ ┌──────────────┐              │
│ │ Observer     │── cpu/mem    │
│ └──────────────┘              │
│                               │
│ ┌──────────────┐              │
│ │ Log Collector│              │
│ └──────────────┘              │
│                               │
│ ┌──────────────┐              │
│ │ Event Bus    │── GooseMQ    │
│ └──────────────┘              │
└───────────────────────────────┘


## Event

| Event                              | Quand             |
| ---------------------------------- | ----------------- |
| `zenith.system.process.registered` | process ajouté    |
| `zenith.system.process.started`    | instance lancée   |
| `zenith.system.process.running`    | heartbeat         |
| `zenith.system.process.finished`   | fin normale       |
| `zenith.system.process.failed`     | erreur            |
| `zenith.system.process.logs`       | log stdout/stderr |
| `zenith.system.process.metrics`    | cpu / mem         |
|------------------------------------| ------------------|
| `appname.id.log`                   | log du process    |
| `appname.id.*`                     | event metier      |



## Process environment variable
BUS_HOST=localhost
BUS_PORT=7456
ZID=abc123
ZAPPNAME=app
OUTPUT=app.abc123.out
INPUT=app.abc123.out
CUSTOM1=example
CUSTOM2=example2

## Roadmap V1 

### Phase 0 – Fondations (bloquante)
- EventBus abstraction (Go interface) Done.
- GooseMQ adapter Done.
- ProcessRepository repository (in-memory) 

### Phase 1 – Exécution simple
- Lancer un process OS
- Passer env + args
- Capturer stdout / stderr
- Publier events start / end / logs
**👉 Objectif : zenith run process-name --param=value**

### Phase 2 – Observation
- Observer CPU / mémoire
- Heartbeat event
- Temps d’exécution

### Phase 3 – Scheduler
- Cron parser
- Tick scheduler
- Rejouer un job

### Phase 4 – UX minimale
- CLI read-only
- Historique d’exécution
- Re-run manuel
