-- Only the local Compose demo and its isolated integration tests use these fixtures.
BEGIN;
SELECT pg_advisory_xact_lock(7634291);
CREATE TABLE IF NOT EXISTS schema_migrations (
    version integer PRIMARY KEY,
    applied_at timestamptz NOT NULL DEFAULT now()
);
SELECT NOT EXISTS (SELECT FROM schema_migrations WHERE version = 1) AS install_intake \gset
\if :install_intake
    \ir 001_intake.sql
    INSERT INTO schema_migrations (version) VALUES (1);
\endif

INSERT INTO tenants (id, name) VALUES
    ('10000000-0000-4000-8000-000000000001', 'Reports'),
    ('10000000-0000-4000-8000-000000000002', 'Invoices')
ON CONFLICT (id) DO NOTHING;

INSERT INTO destinations (id, tenant_id, url) VALUES
    ('20000000-0000-4000-8000-000000000001', '10000000-0000-4000-8000-000000000001', 'http://receiver:8081/reports'),
    ('20000000-0000-4000-8000-000000000002', '10000000-0000-4000-8000-000000000002', 'http://receiver:8081/invoices')
ON CONFLICT (id) DO NOTHING;
-- Fail early if a recorded migration is missing its conflict target or columns.
EXPLAIN (COSTS OFF)
INSERT INTO deliveries (tenant_id, destination_id, idempotency_key, payload)
SELECT tenant_id, id, 'schema-check', '{}'::jsonb FROM destinations WHERE enabled
ON CONFLICT (tenant_id, idempotency_key) DO NOTHING
RETURNING id, event_id, state, created_at, updated_at;
COMMIT;
