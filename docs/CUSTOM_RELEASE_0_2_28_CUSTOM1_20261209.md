# 0.2.28-custom.1 production release (2026-12-09)

| Item | Verified value |
| --- | --- |
| Sites | Main `ai.moshu.cloud` and L1 `api.tokenpulse.top`; COS remains stopped |
| Upstream baseline | `v0.2.28` / `aa5d53fe8` |
| Runtime commit | `49432ac28b8e08b1e9b37a78806caa0b430610da` |
| GHCR image | `ghcr.io/hzihuan001/sub2api:0.2.28-custom.1`, `linux/amd64` |
| Deployed digest | `sha256:f814032f47ab4a6a5c839082f5c46c0f2f26acae182d171bfc80570cd68ff70e` |
| Verified pre-release backup | `/opt/sub2api-backups/v0.2.28-custom.1-20261208T201355Z` |

## Merge and tests

- Upstream v0.2.28 was merged with the existing custom changes. The operator settings fix removes permission errors when operators visit settings they cannot access, and prevents successful settings saves from showing an error. Isolated browser acceptance confirmed that only permitted settings are visible, changes persist after saving, no denied settings requests are made, and there are no JavaScript exceptions.
- Upstream v0.2.28 adds cross-platform composite account pools and Ollama Cloud as a platform, and updates Codex compression, upstream gzip, Gemini Responses, and GPT Image 2.6 support. See the [upstream v0.2.28 release notes](https://github.com/Wei-Shaw/sub2api/releases/tag/v0.2.28).
- Frontend regression passed all 453 test files and 3,969 tests. Full Go tests and focused permission/settings tests passed. The isolated operator browser acceptance passed.

## Production rollout and verification

- Main and L1 run the same image digest and runtime commit. The pre-release backup and PostgreSQL restore manifest were verified. Deployment proceeded Main then L1 after requests drained. Original OpenResty configuration was restored and checked on both sites. COS containers and data were untouched.
- Local and public checks on both sites returned HTTP 200 for `/health`, `/keys`, `/image-studio`, `/docs/tools/codex`, and `/pelican-showcase`. The health endpoint returned `{"status":"ok"}`. Anonymous requests to system settings, group failure policy, and API key endpoints returned HTTP 401 as expected.
- The only new migrations were `242z_preserve_custom_monitor_providers.sql`, `243_ollama_cloud_channel_monitor_provider.sql`, and `9010_custom_reconcile_platform_constraints.sql`. Every previous migration ledger entry was preserved. The total migration rows changed from 342 to 345 on Main, and from 351 to 354 on L1. New migration checksums matched the candidate source.
- A live 2K `gpt-image-2` request through the L1 public API completed successfully. The same operation was recovered through its operation URL and returned byte-identical image data (952,115 bytes, SHA-256 `5b0a9aa3860461ff28a262d32ccf500d0535290ca2728af3474836822841345c`). The response did not expose internal relay headers. Billing reconciliation found one deduplicated usage record per site: Main group 8/account 62 charged `$0.03`, and L1 group 9/account 5 charged `$0.035`, for `$0.065` total. The temporary L1 test user/key was deactivated after the check; usage records were retained.
- Startup logs on both sites contained no panic, fatal error, or migration error. Deployed image and commit metadata matched. The primary Main and L1 domains passed. L1's alternate `api.moshu.cloud` hostname still fails its public TLS handshake, while `api.tokenpulse.top` and the Main domain pass.
