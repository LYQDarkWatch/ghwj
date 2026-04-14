# Backend

Backend workspace for the questionnaire system.

Planned responsibility:

- survey domain and lifecycle
- submissions and drafts
- notifications
- statistics and exports
- audit logs

## Organization Directory

When `STORE_DRIVER=mysql`, named-survey audience expansion and user visibility are resolved from MySQL directory tables:

- `org_directory_users`
- `org_directory_memberships`

Initialize them with migration `db/migrations/002_org_directory.sql`.
