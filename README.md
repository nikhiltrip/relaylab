# RelayLab

A webhook delivery service in Go and PostgreSQL, under construction.

A report generator finishes report 42. A second service needs to hear about it, but its server is down. RelayLab saves the notification and returns a tracking ID. A future worker will try delivery later. The interesting case is when the recipient saves the event and its response gets lost. How can a retry avoid processing the same report twice?

## Queue a notification locally

Milestone 0 supports local submissions, retries of the same submission, status reads and health checks. Deliveries stay queued. There is no outbound worker or authentication yet. Use synthetic data only.

With Docker running, Compose v2, Make and curl installed, run these commands from the repository root. Go runs inside Docker.

```sh
make dev
url=http://127.0.0.1:8080/v1/tenants/10000000-0000-4000-8000-000000000001/deliveries
curl -i "$url" \
  -H 'Content-Type: application/json' \
  -H 'Idempotency-Key: report-ready-42' \
  -d '{"destination_id":"20000000-0000-4000-8000-000000000001","payload":{"report":42}}'
```

On a fresh demo the first request returns 202 and a tracking ID. Repeat it unchanged for 200 and the same ID. Change the report number while keeping the key for 409. Use `curl "$url/<id>"` with the returned ID to look up the queued delivery.

## Test a database outage

```sh
curl -i http://127.0.0.1:8080/livez
curl -i http://127.0.0.1:8080/readyz
```

Stop PostgreSQL with `docker compose stop db` and repeat both requests. Expect 200 from the Go process and 503 from the database check. Run `docker compose start db` and watch readiness recover. Run `make down` to stop the demo. The API binds to localhost and the demo database stays inside the Docker network.

[Walk through one request in Go](docs/first-request.md) · [Read the tests](internal/httpapi/health_test.go)

Run `make verify` for formatting, vet, race-enabled tests, the container build and concurrent submissions, isolation, restart and outage tests with a separate disposable PostgreSQL database. Use `make test` or `make test-integration` to run each part individually.

## Roadmap

| Stage | Question to answer | Evidence planned |
| --- | --- | --- |
| [0 · Local intake](https://github.com/nikhiltrip/relaylab/issues/1) | Can a client safely repeat a request after losing its response? | Race 20 submissions, restart the API and inspect the stored row. |
| [1 · Delivery](https://github.com/nikhiltrip/relaylab/issues/2) | What happens when workers crash or receivers time out? | Kill workers at controlled points, measure duplicate attempts, test receiver deduplication and compare queue delays under load. |
| [2 · Cloud demo](https://github.com/nikhiltrip/relaylab/issues/3) | How does the same design behave on Google Cloud? | Run a bounded batch on Cloud Run, inspect logs, document costs and tear down the demo. |

[API contract](docs/contract.md) · [Why retries share a key](docs/0001-idempotency.md) · [Contributing](CONTRIBUTING.md)
