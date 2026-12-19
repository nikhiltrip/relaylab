# RelayLab

A webhook delivery service in Go and PostgreSQL, under construction.

A report generator finishes report 42. A second service needs to hear about it, but its server is down. RelayLab will save the notification, return a tracking ID and let a worker try delivery later. The interesting case is when the recipient saves the event and its response gets lost. How can a retry avoid processing the same report twice?

## Roadmap

| Stage | Question to answer | Evidence planned |
| --- | --- | --- |
| 0 · Local intake | Can a client safely repeat a request after losing its response? | Race 20 submissions, restart the API and inspect the stored row. |
| 1 · Delivery | What happens when workers crash or receivers time out? | Kill workers at controlled points, measure duplicate attempts, test receiver deduplication and compare queue delays under load. |
| 2 · Cloud demo | How does the same design behave on Google Cloud? | Run a bounded batch on Cloud Run, inspect logs, document costs and tear down the demo. |

[Proposed API and delivery guarantees](docs/contract.md)
