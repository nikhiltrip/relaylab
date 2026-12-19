# RelayLab

A webhook delivery service in Go and PostgreSQL, under construction.

A report generator finishes report 42. A second service needs to hear about it, but its server is down. RelayLab will save the notification, return a tracking ID and let a worker try delivery later. The interesting case is when the recipient saves the event and its response gets lost. How can a retry avoid processing the same report twice?

## Try the first Milestone 0 experiment

The API currently serves two health checks. Submission, storage and outbound delivery are still planned.

With Docker running, Compose v2, Make and curl installed, run these commands from the repository root. Go runs inside Docker.

```sh
make dev
curl -i http://127.0.0.1:8080/livez
curl -i http://127.0.0.1:8080/readyz
```

Stop PostgreSQL with `docker compose stop db` and repeat both requests. Expect 200 from the Go process and 503 from the database check. Run `docker compose start db` and watch readiness recover. Run `make down` to stop the demo. The API binds to localhost and the demo database stays inside the Docker network.

[Walk through one request in Go](docs/first-request.md) · [Read the tests](internal/httpapi/health_test.go)

Run `make verify` for formatting, vet, race-enabled tests, the container build and an outage/recovery test with a separate disposable PostgreSQL database. Use `make test` or `make test-integration` to run each part individually.

## Roadmap

| Stage | Question to answer | Evidence planned |
| --- | --- | --- |
| [0 · Local intake](https://github.com/nikhiltrip/relaylab/issues/1) | Can a client safely repeat a request after losing its response? | Race 20 submissions, restart the API and inspect the stored row. |
| [1 · Delivery](https://github.com/nikhiltrip/relaylab/issues/2) | What happens when workers crash or receivers time out? | Kill workers at controlled points, measure duplicate attempts, test receiver deduplication and compare queue delays under load. |
| [2 · Cloud demo](https://github.com/nikhiltrip/relaylab/issues/3) | How does the same design behave on Google Cloud? | Run a bounded batch on Cloud Run, inspect logs, document costs and tear down the demo. |

[Proposed API and delivery guarantees](docs/contract.md)
