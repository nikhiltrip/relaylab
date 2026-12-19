# Working on RelayLab

Use Docker with Compose v2, Make and curl. Start the local demo with `make dev` and run `make verify` before pushing. Keep changes focused, include a regression test for each fixed bug and update the contract when client behavior changes.

## Before committing

Run `git config --local core.hooksPath .githooks` once in a normal checkout to enable the local whitespace check and staged secret scan. This replaces any existing hooks path for this repository. If you already use a hooks manager, add `make scan-staged` to it instead. The scan needs Docker running.

Review `git diff --cached`, including new files. Use synthetic data. Keep private keys, cloud credential files and payload dumps outside the checkout. The Compose demo password is a public placeholder for an isolated local database. Never reuse it elsewhere.

`make scan-history` scans reachable Git history with Gitleaks. CI runs it on pushes and pull requests. Pattern matching can miss secrets. If a real credential is published, revoke or rotate it immediately. Do not paste the value into an issue or test fixture.
