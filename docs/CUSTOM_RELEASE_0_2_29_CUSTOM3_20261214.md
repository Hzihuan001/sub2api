# Custom release 0.2.29-custom.3

## Release coordinates

- Source version: `0.2.29-custom.3`
- Runtime tag: `custom-0.2.29.3`
- Release commit: recorded after the final pre-release checks
- Published image digest: recorded after the GitHub Actions publish job completes
- Active targets: main (`ai.moshu.cloud`) and L1 (`api.tokenpulse.top` / `api.moshu.cloud`)
- COS remains stopped and is excluded from this release

## Scope

This release combines the custom `0.2.29` integration with the channel scheduled-test repair and the Seedance video API work.

- Adds OpenAI-compatible Seedance video task creation, status, deletion and content redirect routes.
- Keeps generated video bytes off the VPS. The gateway forwards task JSON and redirects the client to the upstream content URL.
- Binds asynchronous tasks to the creating account and charges only once after a successful completion observation.
- Supports composite-group lookup by the account platform that created the task.
- Preserves Seedance request media references and audits image references without treating audio/video references as images.
- Preserves thinking-effort values when creating and editing scheduled channel tests, and makes Channel Showcase use the channel test path.
- Restores composite-pool Chat Completions delegation to the OpenAI-compatible gateway, including native usage accounting and failover behavior.

## Pre-release verification

- Seedance service, handler and route tests passed.
- The five previously failing composite Chat Completions tests passed after restoring the missing delegation branch.
- Channel scheduled-test frontend test passed with 9 tests.
- Frontend production build passed.
- `git diff --check` passed.
- Backend build and the broader service/routes test gates were previously passed in the release workspace. The full CI quality job remains the authoritative gate because this workstation does not have a running Docker daemon.

## Production safety baseline

Before changing production, the healthy `0.2.28-custom.2` application state was snapshotted without stopping containers or changing ingress:

```text
/opt/sub2api-backups/rollback-baseline-0.2.28-custom.2-20261214T033202Z
```

The snapshot contains the application Compose definitions, environment/configuration archives, persistent application data archive, PostgreSQL dumps and restore lists, migration snapshots, OpenResty archive, checksums and site-specific rollback scripts. Ordinary rollback must recreate only the application container and must retain live PostgreSQL, Redis, volumes and routes.

```bash
bash /opt/sub2api-backups/rollback-baseline-0.2.28-custom.2-20261214T033202Z/rollback-site.sh main --verify-only
bash /opt/sub2api-backups/rollback-baseline-0.2.28-custom.2-20261214T033202Z/rollback-site.sh l1 --verify-only

# Run only for an application rollback, after checking the release evidence.
bash /opt/sub2api-backups/rollback-baseline-0.2.28-custom.2-20261214T033202Z/rollback-site.sh main
bash /opt/sub2api-backups/rollback-baseline-0.2.28-custom.2-20261214T033202Z/rollback-site.sh l1
```

The rollout sequence is main first, then L1 after main health checks pass. PostgreSQL, Redis, data volumes, OpenResty, COS and inference ingress remain untouched.

## Post-publish evidence

The immutable GHCR digest, workflow run, production rollout timestamps, health/page checks and final migration-ledger comparison are appended here after the tag publish and sequential deployment complete.
