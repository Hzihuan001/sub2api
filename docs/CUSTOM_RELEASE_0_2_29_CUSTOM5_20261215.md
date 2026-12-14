# Custom release 0.2.29-custom.5 deployed

## Release coordinates

- Source version `0.2.29-custom.5`
- Runtime tag `custom-0.2.29.5`
- Runtime source commit `c2791a94967bc252b811dad37e289d3b493bd0e3`
- Published image `ghcr.io/hzihuan001/sub2api@sha256:f5aa8346c05fc3766062690f1cfd67373f0900efd12bb624444a6d0cdc748d94`
- Active targets main `ai.moshu.cloud` and L1 `api.tokenpulse.top`
- COS remains stopped and excluded

## Scope

This release completes video-platform model catalog synchronization.

- OpenAI-compatible video accounts query the account upstream `/v1/models` endpoint with Bearer authentication.
- The returned model IDs are preserved in video account mappings and exposed to clients through the video group's `/v1/models` endpoint using the OpenAI model-list schema.
- Video account creation previews pass the video provider and protocol fields through to catalog synchronization.
- Ark and other native protocols do not call `/v1/models` until their provider-specific catalog adapters exist.
- A video catalog does not fall back to the text or Claude catalog.

## Verification

Local verification was completed before publication. Go tests, targeted backend tests, frontend type checking, related frontend tests, production frontend build and `git diff --check` passed. Existing Browserslist freshness and large-chunk warnings remain informational.

After deployment, both application containers reported healthy with restart count zero. Public checks returned HTTP 200 for the following endpoints.

- `https://ai.moshu.cloud/health` returned `{"status":"ok"}`
- `https://ai.moshu.cloud/`
- `https://ai.moshu.cloud/api-docs`
- `https://api.tokenpulse.top/health` returned `{"status":"ok"}`
- `https://api.tokenpulse.top/`
- `https://api.tokenpulse.top/api-docs`

Unauthenticated video route smoke checks returned the expected `401 API_KEY_REQUIRED` for `POST /v1/videos`, `POST /v1/videos/generations` and `POST /api/v3/contents/generations/tasks`. No paid upstream video request was issued during deployment acceptance.

## Production rollout

The rollout completed on 2026-12-15. The owner explicitly requested use of the already verified rollback baseline, so no new checkpoint was created for this rollout.

- Existing rollback baseline `/opt/sub2api-backups/rollback-baseline-0.2.29-custom.3-to-custom.4-20261214T102039Z`
- Previous image `sha256:926174f9302c5123713c5dba03acb7f3feb9626a7860815871ea8baaf071f71e`
- New image `sha256:f5aa8346c05fc3766062690f1cfd67373f0900efd12bb624444a6d0cdc748d94`
- Main application container recreated first and passed health checks before L1 was changed.
- L1 application container was then recreated with the same immutable digest.
- PostgreSQL, Redis, data volumes, networks and OpenResty were not recreated.
- COS remained stopped. No 503 maintenance rule or inference-route pause was added.

The existing rollback scripts remain the recovery path.

```bash
bash /opt/sub2api-backups/rollback-baseline-0.2.29-custom.3-to-custom.4-20261214T102039Z/rollback/verify-only.sh
bash /opt/sub2api-backups/rollback-baseline-0.2.29-custom.3-to-custom.4-20261214T102039Z/rollback/rollback-main.sh
bash /opt/sub2api-backups/rollback-baseline-0.2.29-custom.3-to-custom.4-20261214T102039Z/rollback/rollback-l1.sh
```

Run the main rollback first, verify its health, then run the L1 rollback if required. Do not restore an older database dump for an ordinary application rollback.

## Known boundary

The catalog now accepts upstream model IDs without a provider-specific adapter. Seedance remains the implemented asynchronous task adapter. Wan, MiniMax and other video providers remain extension points until their request and task adapters are implemented.
