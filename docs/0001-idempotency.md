# One delivery per client operation

A caller may lose the response after the database commits. It must choose a stable key before its first request and reuse it on retries. The API returns a separate tracking ID. A fresh per-request trace ID would change on every retry.

Two API processes can both look for an existing row and see nothing. An application check alone would let both insert. PostgreSQL enforces uniqueness on the client and key together, so unrelated clients can use the same key.

Insert first with `ON CONFLICT DO NOTHING`. If the insert loses, read the committed row in a separate statement. At PostgreSQL's default Read Committed isolation, this gives the read a fresh snapshot after a competing insert commits. Compare the destination and JSONB value. Return the original ID on a match or 409 on a mismatch. An unconditional update would write an unnecessary new row version on each retry.

This assumes that rows stay in the database and the original destination and payload are immutable. Revisit these assumptions before adding expiry or deletion. The constraint covers intake only. A worker can still send a webhook more than once.
