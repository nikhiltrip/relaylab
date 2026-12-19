# Follow one request through RelayLab

A webhook is a message that one program sends to another over HTTP when an event happens. For example, when a report is ready, the report generator can POST a small JSON message to a notification service. That saves the notification service from asking for updates every few seconds.

What if the notification service is offline? The goal of RelayLab is to keep the message in PostgreSQL until a worker can try to send it. A worker is a separate program that handles the slow delivery part. The first step is to check that the API can actually reach PostgreSQL.

## Run the first experiment

Start Docker Desktop. Open a terminal in the repository and run `make dev`. The first build downloads Go, PostgreSQL and the Go dependencies. Later builds reuse cached layers. Open [liveness](http://127.0.0.1:8080/livez) and [readiness](http://127.0.0.1:8080/readyz) in two tabs or use the commands below.

```sh
curl -i http://127.0.0.1:8080/livez
curl -i http://127.0.0.1:8080/readyz
```

The `-i` flag shows the HTTP status above the response text. A 200 means this check passed. A 503 means the service is temporarily unavailable.

```mermaid
sequenceDiagram
    participant C as curl
    participant A as Go API
    participant P as PostgreSQL
    C->>A: GET /livez
    A-->>C: 200 alive
    C->>A: GET /readyz
    A->>P: Ping with a one-second deadline
    alt Database responds
        P-->>A: OK
        A-->>C: 200 ready
    else Database unreachable
        A-->>C: 503 database unavailable
    end
```

Before the next command, predict which tab will still work. Then stop just this project's database and refresh both tabs.

```sh
docker compose stop db
```

The Go process can still answer /livez. Restarting the API would do nothing to repair an unavailable database. The readiness check gives a traffic router a separate signal it could use to pause new work. The local demo has no router and checks connectivity only. A successful ping cannot guarantee that a future write will succeed.

```sh
docker compose start db
curl -i http://127.0.0.1:8080/readyz
```

PostgreSQL may take a moment to start. Retry the request once it is ready. The API can recover without restarting. Run `make down` when finished. It keeps the local database volume.

## Read the Go in this order

### 1. Start at the two routes in [health.go](../internal/httpapi/health.go)

- A **package** groups Go files that work together. The folder under `internal/` is private to this module's directory tree. A capitalized name like `New` is visible to other packages allowed to import it.
- `New(ping func(context.Context) error) *http.ServeMux` takes a function as an argument and returns a handler. The function accepts one context and returns either `nil` for success or an error. In production the argument is the database pool's Ping method. A test can pass a tiny function that always fails.
- `mux := http.NewServeMux()` creates a router. The `:=` operator declares a local variable and lets Go infer its type. The router looks up the handler using the request's method and path.
- `w http.ResponseWriter` is where you write the reply. `r *http.Request` is a pointer to the incoming request. The short functions passed to HandleFunc run when a matching request arrives. They can still use the outer function's ping argument. This is a closure.
- `context.WithTimeout(r.Context(), time.Second)` gives the database check a time limit and also respects the caller disconnecting. It returns two values, the new context and a cleanup function. `defer cancel()` runs cleanup when the handler returns, including an early return.
- `if err := ping(ctx); err != nil` runs the check once and inspects the result. The error variable only exists within this conditional. The failure path writes 503 and returns immediately so no success text gets appended. On success the first write defaults to 200.

### 2. See who supplies ping in [main.go](../cmd/api/main.go)

Go starts the executable at `main` in package `main`. It sets up structured logs, then calls `run`. Doing the work in run lets deferred cleanup happen before main exits on an error.

The pool manages a small number of reusable PostgreSQL connections. `pool.Ping` passes a function that remembers its pool. Adding parentheses and a context would call it right away. Every incoming readiness check needs a fresh answer.

`ListenAndServe` waits for connections and handles requests concurrently. The `go` keyword starts it in a goroutine, a unit of work Go can schedule while the main function waits. The channel called `done` carries one result back. The `select` waits for either a server error or an operating system stop signal. On a stop signal the server stops accepting requests and gives active handlers up to five seconds to finish. The database pool closes afterward. A fresh timeout is needed because the signal has already canceled the original context.

### 3. Break it locally in [health_test.go](../internal/httpapi/health_test.go)

Run `make test`. These tests pass a request directly to the handler and record its response in memory. Find the line that sends a 503. Predict which test would fail if you changed it to 200, try the edit, run the tests again and undo just that edit. Explain why a test that only checks the body would miss the bug.

Run `make test-integration` to repeat the outage experiment in isolated containers. The script checks that the same API container survives, recovers and exits cleanly. It removes only its temporary Compose project and volume.

## Where the cloud fits

[Dockerfile](../Dockerfile) describes how to compile the Go program and package just the binary into an image. A container is a running instance of an image. [Compose](../compose.yaml) starts two containers on your computer. Your browser uses the loopback address 127.0.0.1 and port 8080. Inside the Docker network the API reaches PostgreSQL by its service name, db, on port 5432. The database has no published host port.

[GitHub Actions](../.github/workflows/ci.yml) runs the checks on a temporary machine after a push or pull request. This is continuous integration (CI). It checks that someone else can build the same code. It does not keep the API running for visitors.

Later we plan to upload an image to Artifact Registry, Google's storage for container images, and use Cloud Run to run it on machines Google manages. PostgreSQL needs its own durable storage because those machines can disappear. A queued database row alone cannot start a worker scaled down to zero. The first cloud demo will explicitly start a bounded worker job. No Google Cloud account is needed for the current exercise.
