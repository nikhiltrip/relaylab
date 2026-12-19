# Delivery contract

## Milestone 0

A tenant is one client application. Each tenant has registered destinations. Clients supply a destination ID so a request cannot turn the service into a proxy to an arbitrary URL. The first demo runs locally. A tenant ID in a path does not authenticate anyone.

A client submits a JSON object up to 64 KiB with one Idempotency-Key header (1–128 bytes). The payload must be an object. Reuse the key if the response is lost.

```http
POST /v1/tenants/{tenant_id}/deliveries
Idempotency-Key: report-ready-42
Content-Type: application/json

{"destination_id":"<registered UUID>","payload":{"event":"report.ready","report_id":42}}
```

| Case | Response |
| --- | --- |
| First submission | 202 with delivery ID after PostgreSQL commits the queued row |
| Same tenant, same key, same destination and equivalent JSON payload | 200 with the original ID |
| Same tenant and key, different destination or payload | 409 conflict |
| Database unavailable or commit outcome unknown | No success acknowledgement. Retry with the same key. |

Use the tenant and key together as a unique database constraint. Compare payloads as PostgreSQL JSONB. Keep keys for the life of the delivery in this version. Scope status reads at `GET /v1/tenants/{tenant_id}/deliveries/{id}` by both IDs. Test that a second tenant cannot read the first tenant's records or reference its destinations.

## Milestone 1 (planned)

A worker claims a queued row for a limited time, commits the claim, then sends the HTTP request. Holding database locks while waiting for a remote server would tie up connections and block other workers. An expiring claim lets another worker take over after a crash. A version check prevents an old worker from overwriting a newer result.

A worker can still send the same event twice. If the receiver saves the event but the response gets lost, RelayLab cannot tell whether the receiver processed it. Retries reuse the logical event ID. The demo receiver will store just one receipt per tenant and event ID. After a finite retry budget, failed work will be available for inspection and explicit replay.
