# watersystem-agent (Saó)

Saó explica què ha passat amb el reg dels bonsais de les zones Big i Small. Només llegeix dades d'InfluxDB i
PostgreSQL: no rega mai, no es connecta a NATS i no crida el controlador de reg.

De moment inclou les consultes sense IA i l'ordre `consulta`, que mostra el resum d'un període:

```text
Bonsai small, del 29/12 19:59 al 30/12 19:59
  Humitat: 69 % (30/12 19:45), mínim 39 % (30/12 07:45), màxim 88 % (30/12 08:00)
  Sensor sense lectures vàlides: del 30/12 14:00 al 30/12 15:45
  Reg: 30/12 07:59, 20 s, humitat abans 39 %, origen no registrat
  Reg descartat: raining, 4 vegades
```

## Arquitectura

Arquitectura hexagonal, amb DDD i CQS:

```text
cmd/consulta/       Ordre de terminal
cmd/demo/           Omple les bases de dades locals amb dades inventades
internal/domain/    Regles de negoci, sense entrada ni sortida
internal/app/       Consultes (queries) i ports
internal/infra/     Adaptadors: InfluxDB, PostgreSQL i terminal
internal/config/    Variables d'entorn i fitxer de zones
internal/fixtures/  Dades del domini per als tests
test/functional/    Tests de l'ordre compilada
```

Només hi ha queries, sense commands ni events, perquè Saó no canvia res.

## Entorn local

Cal Docker amb Compose, Go i [Task](https://taskfile.dev).

```bash
task demo
```

Arrenca InfluxDB i PostgreSQL, hi posa dades inventades i mostra el resum de les dues zones.

| Ordre | Què fa |
|---|---|
| `task check` | Formata, revisa vulnerabilitats, passa el linter i els tests unitaris |
| `task test-infra` | Tests contra InfluxDB i PostgreSQL locals |
| `task test-functional` | Tests de l'ordre `consulta` compilada |
| `task generate` | Torna a generar els mocks |
| `task docker-down` | Atura els serveis locals i n'esborra les dades |

`task demo`, `task test-infra` i `task test-functional` comencen sempre amb bases de dades buides.

## Ús amb dades reals

Copia `.env.example` a `.env`, omple'l i executa:

```bash
task consulta -- -zona "Bonsai big" -hores 24
```

| Variable | Descripció |
|---|---|
| `INFLUXDB_URL`, `INFLUXDB_TOKEN`, `INFLUXDB_ORG`, `INFLUXDB_BUCKET` | Connexió a InfluxDB. El token només ha de poder llegir el bucket |
| `POSTGRES_HOST`, `POSTGRES_PORT`, `POSTGRES_DATABASE`, `POSTGRES_USER`, `POSTGRES_PASSWORD` | Connexió a PostgreSQL. L'usuari només necessita `SELECT` sobre `model_predictions` |
| `POSTGRES_SSLMODE` | Opcional, `disable` per defecte |
| `ZONES_FILE` | Opcional, `config/zones.json` per defecte |
| `TIME_ZONE` | Opcional, `Europe/Madrid` per defecte |

`config/zones.json` és una còpia del de waterSystem-ml. Si recalibres un sensor, cal actualitzar-la.

## Límits coneguts

- Només consta l'origen dels regs que decideix el model. Els de llindar, de seguretat, programats, manuals i amb adob
  surten com a «origen no registrat».
- L'històric disponible depèn de la retenció del bucket d'InfluxDB.
