# Custom release 0.2.29-custom.4 deployed

## Release coordinates

- Source version: `0.2.29-custom.4`
- Runtime tag: `custom-0.2.29.4`
- Current source commit: `049d3303639a020203653b0356b284fd9aecc3e8`
- Published image: `ghcr.io/hzihuan001/sub2api@sha256:926174f9302c5123713c5dba03acb7f3feb9626a7860815871ea8baaf071f71e`
- Active targets: main (`ai.moshu.cloud`) and L1 (`api.tokenpulse.top`)
- COS remains stopped and is excluded

## Scope

This candidate adds an independent `video` account platform while preserving the
legacy OpenAI Seedance account path.

- Adds video provider and protocol fields to account credentials.
- Enables Seedance through OpenAI-compatible video routes and Ark task routes.
- Keeps Wan, MiniMax and provider-native protocols registered as disabled
  extension points until their adapters are implemented.
- Adds video account creation/editing, platform catalog exposure and group video
  pricing support.
- Binds asynchronous tasks to the creating account and charges once after a
  successful completion observation.
- Returns the upstream content redirect without downloading or storing video
  bytes on the VPS.
- Rejects text endpoints for the independent video platform.

## Local verification

- `go test ./... -count=1` passed with the Go 1.27.4 toolchain.
- `go build ./cmd/server` passed.
- Frontend account and group pricing tests passed, 187/187.
- `pnpm run typecheck` passed.
- `pnpm run build` passed, including i18n checks.
- `git diff --check` passed.

The build emitted existing Browserslist freshness and large-chunk warnings. No
new warning was introduced by this candidate.

## Production rollout

The rollout completed on 2026-12-14. A new checkpoint was created from the
healthy `0.2.29-custom.3` state before any service mutation.

- Checkpoint: `/opt/sub2api-backups/rollback-baseline-0.2.29-custom.3-to-custom.4-20261214T102039Z`
- Previous image: `sha256:1872fd0f8ab5a3cfd00d352be932eb8332b83a15b9b8ae6af35a760f84e1eafc`
- New image: `sha256:926174f9302c5123713c5dba03acb7f3feb9626a7860815871ea8baaf071f71e`
- Main application recreation: `2026-12-14T10:35:41Z`
- L1 application recreation: `2026-12-14T10:37:57Z`
- PostgreSQL, Redis, volumes, networks and OpenResty were not recreated.
- COS remained stopped. No 503 maintenance rule or inference route pause was added.

The checkpoint's `meta/SHA256SUMS` verification passed. Both PostgreSQL custom
dumps were readable by the database containers' `pg_restore --list`, with 1,450
main entries and 1,477 L1 entries. The site-specific rollback scripts recreate
only the application service.

Public checks passed after rollout. `ai.moshu.cloud` and `api.tokenpulse.top`
returned HTTP 200 for `/health`, `/` and `/api-docs`, and both health payloads
were `{"status":"ok"}`. Main and L1 were healthy with restart count zero and
both referenced the exact new immutable digest.

Manual rollback commands are documented in
[`deploy/CUSTOM_RELEASE_RUNBOOK.md`](../deploy/CUSTOM_RELEASE_RUNBOOK.md). The
short form is:

```bash
bash /opt/sub2api-backups/rollback-baseline-0.2.29-custom.3-to-custom.4-20261214T102039Z/rollback/verify-only.sh
bash /opt/sub2api-backups/rollback-baseline-0.2.29-custom.3-to-custom.4-20261214T102039Z/rollback/rollback-main.sh
bash /opt/sub2api-backups/rollback-baseline-0.2.29-custom.3-to-custom.4-20261214T102039Z/rollback/rollback-l1.sh
```

Run the main rollback first and verify its health before rolling back L1. Do not
restore an older database dump for an ordinary application rollback.

## Known boundary

The VPS can avoid carrying video bytes only when the upstream content endpoint
returns a client-accessible signed URL or redirect. A supplier that requires an
authenticated proxy download needs a separate provider-specific relay policy.
