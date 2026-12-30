# watersystem-agent (Saó)

Saó explains what happened with the watering of the bonsais in the Big and Small zones. It only reads data from
InfluxDB and PostgreSQL: it never waters, does not connect to NATS and does not call the irrigation controller.

It has three parts:

- a daily report in Catalan, without AI, which a CronJob sends to ntfy
- an MCP server, so that Claude can answer questions about the irrigation
- the `consulta` command, which prints the summary of a period in Catalan, without AI:

```text
Bonsai small, del 29/12 19:59 al 30/12 19:59
  Humitat: 69 % (30/12 19:45), mínim 39 % (30/12 07:45), màxim 88 % (30/12 08:00)
  Sensor sense lectures vàlides: del 30/12 14:00 al 30/12 15:45
  Reg: 30/12 07:59, 20 s, humitat abans 39 %, origen no registrat
  Reg descartat: raining, 4 vegades
```

## Architecture

Hexagonal architecture, with DDD and CQS:

```text
cmd/consulta/       Terminal command
cmd/informe/        Daily report
cmd/mcp/            MCP server, over stdio
cmd/demo/           Fills the local databases with made-up data
internal/domain/    Business rules, without I/O
internal/app/       Queries, the command that sends the report, and ports
internal/infra/     Adapters: InfluxDB, PostgreSQL, ntfy, terminal and MCP
internal/bootstrap/ Connects the queries with their adapters
internal/config/    Environment variables and zones file
internal/fixtures/  Domain data for the tests
test/functional/    Tests of the compiled commands
manifests/          CronJob and secrets for the cluster
```

The only command sends the report. There are no events, because Saó does not change the irrigation data.

## Local environment

You need Docker with Compose, Go and [Task](https://taskfile.dev).

```bash
task demo
```

This starts InfluxDB, PostgreSQL and ntfy, fills them with made-up data and prints the summary of both zones.

| Command | Description |
|---|---|
| `task check` | Format, check vulnerabilities, lint and run the unit tests |
| `task test-infra` | Run the tests against the local InfluxDB and PostgreSQL |
| `task test-functional` | Run the tests of the compiled commands |
| `task docker-build` | Build the image of the daily report |
| `task generate` | Generate the mocks again |
| `task docker-down` | Stop the local services and delete their data |

`task demo`, `task test-infra` and `task test-functional` always start with empty databases.

## Using real data

Copy `.env.example` to `.env`, fill it in and run:

```bash
task consulta -- -zona "Bonsai big" -hores 24
```

`-zona` selects one zone (all of them by default) and `-hores` sets how many hours to look back (24 by default).

| Variable | Description |
|---|---|
| `INFLUXDB_URL`, `INFLUXDB_TOKEN`, `INFLUXDB_ORG`, `INFLUXDB_BUCKET` | InfluxDB connection. The token only needs to read the bucket |
| `POSTGRES_HOST`, `POSTGRES_PORT`, `POSTGRES_DATABASE`, `POSTGRES_USER`, `POSTGRES_PASSWORD` | PostgreSQL connection. The user only needs `SELECT` on `model_predictions` |
| `POSTGRES_SSLMODE` | Optional, `disable` by default |
| `ZONES_FILE` | Optional, `config/zones.json` by default |
| `TIME_ZONE` | Optional, `Europe/Madrid` by default |

`config/zones.json` is a copy of the one in waterSystem-ml. If you recalibrate a sensor, update it here too.

## Daily report

The CronJob in `manifests/` runs every day at 21:00 and sends to ntfy the moisture and the waterings of the last 24 hours,
the rain and the forecast for the next 24 hours. The title says whether there are warnings:

- the data could not be read
- the sensor has no valid readings, is silent for a while, always reads over 100 % or is not credible
- the soil is under 40 %
- the drying model failed

If ntfy does not answer, the job fails and Kubernetes retries it. If the data cannot be read, the report says so.
If no report arrives, look at the job.

`task informe` sends it now, with the data in `.env`. It also needs these variables:

| Variable | Description |
|---|---|
| `NTFY_URL`, `NTFY_TOPIC`, `NTFY_USER`, `NTFY_PASSWORD` | ntfy server, topic and credentials |

When a new version is released, the CI builds the image, pushes it to GHCR and updates its tag in `manifests/cronjob.yaml`.
Argo CD applies the change. The secrets come from HashiCorp Vault:

| Path | Properties |
|---|---|
| `influxdb/watersystem-agent` | `token`, only with read access to the bucket |
| `influxdb/bonsai` | `org`, `bucket` |
| `postgres/watersystem-agent` | `DB_USER`, `DB_PASSWORD`, only with `SELECT` on `model_predictions` |
| `ntfy` | `user`, `password` |
| `ghrc` | `username`, `token` |

## MCP server

With the `.env` ready, open this folder in Claude Code, either in a local session of the Code tab of the desktop app or in
the terminal, and approve the `sao` server. `.mcp.json` already configures it. It needs `task` and `go` in the `PATH`.

Then ask, for example, "Why was Bonsai small watered this morning?".

| Tool | Description |
|---|---|
| `list_zones` | Names of the zones |
| `zone_summary` | Moisture, waterings, skipped waterings and their reasons, predictions, temperature and rain. At most 31 days |
| `soil_moisture_history` | Moisture every 15 minutes. At most 3 days |
| `weather_forecast` | Hourly forecast. At most 48 hours |

All the tools are read only. They warn when data are missing or when a sensor always reads over 100 %.

## Known limitations

- The origin is only known for the waterings that the model decides. Low moisture, safety, scheduled, manual and
  fertilizer waterings are shown as "origen no registrat" (origin not recorded).
- The available history depends on the retention of the InfluxDB bucket.

## License

[Apache 2.0](LICENSE)
