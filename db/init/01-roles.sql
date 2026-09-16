-- Per-service database roles for schema isolation.
-- Each service connects as its own role, creates+owns its schema, and by default
-- has NO access to any other service's schema. Services never read each other's
-- data over the DB (they use HTTP APIs / the event bus), so own-schema-only is enough.
-- Runs once, as the superuser, on first cluster init (docker-entrypoint-initdb.d).

CREATE ROLE registry_user LOGIN PASSWORD 'registry';
CREATE ROLE oms_user      LOGIN PASSWORD 'oms';
CREATE ROLE webshop_user  LOGIN PASSWORD 'webshop';
CREATE ROLE notify_user   LOGIN PASSWORD 'notify';
CREATE ROLE audit_user    LOGIN PASSWORD 'audit';

-- Allow each role to create (and thereby own) its own schema during migration.
GRANT CREATE ON DATABASE handover TO registry_user, oms_user, webshop_user, notify_user, audit_user;

-- Don't let arbitrary roles scatter objects into the shared public schema.
REVOKE CREATE ON SCHEMA public FROM PUBLIC;
