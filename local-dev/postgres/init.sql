-- Additional local database representing the shared non-prod Cloud SQL instance.
-- Individual tenant/app environments create databases and users on this same Postgres server.
SELECT 'CREATE DATABASE shared_nonprod'
WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'shared_nonprod')\gexec
