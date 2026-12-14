# Custom release 0.2.29-custom.4 candidate

## Release coordinates

- Source version: `0.2.29-custom.4`
- Runtime tag: `custom-0.2.29.4` (to be created after final release approval)
- Current source commit: `d4c87c1f9` plus release metadata and test documentation
- Published image: none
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

## Production safety gate

This document is a candidate record. No production service has been changed and
no image has been published. Before rollout, create a new timestamped checkpoint
from the healthy `0.2.29-custom.3` state for both main and L1. Verify the exact
old image digest, Compose definitions, environment/configuration, data archive,
database dump, OpenResty archive, checksums and site-specific rollback scripts.

Keep inference ingress enabled during the application-only rollout. Do not add a
503 maintenance rule, pause routing, recreate PostgreSQL or Redis, or restore an
old database as an ordinary application rollback. COS remains stopped.

After the image is built and verified by immutable digest, update main first and
L1 second. Record container health, restart counts, public page/API documentation
checks, anonymous API authorization checks and the exact checkpoint commands
before marking this candidate deployed.

## Known boundary

The VPS can avoid carrying video bytes only when the upstream content endpoint
returns a client-accessible signed URL or redirect. A supplier that requires an
authenticated proxy download needs a separate provider-specific relay policy.
