#!/usr/bin/env bash
# SEERCAT-CUSTOM(fork-update) — local release gate, no network requests to providers.
set -euo pipefail
cd "$(dirname "$0")/.."
# SEERCAT-CUSTOM(oauth-env) — do not publish upstream OAuth credentials.
if git grep -lE 'GOCSPX-[a-zA-Z0-9_-]{24,}|[0-9]{6,}-[a-zA-Z0-9_-]+\.apps\.googleusercontent\.com' -- backend frontend deploy; then
  echo "Review embedded Google OAuth credentials before publishing" >&2
  exit 1
fi
grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+-seerCat\.[1-9][0-9]*$' backend/cmd/server/VERSION
for file in backend/internal/service/update_service.go backend/internal/repository/update_cache.go frontend/src/components/common/VersionBadge.vue deploy/install.sh; do
  grep -Fq 'gokele/sub2api' "$file" || { echo "Check update source in $file" >&2; exit 1; }
done
for file in backend/internal/service/{openai_reasoning_effort_policy,openai_ws_forwarder_ingress,openai_ws_http_bridge,openai_ws_v2_passthrough_adapter}.go; do
  grep -Fq 'rewriteGPT63PersistentForAccount(' "$file" || { echo "Review compatibility hook in $file" >&2; exit 1; }
done
bash -n deploy/install.sh
bash -n tools/seercat-package.sh
(
  cd backend
  go test -mod=readonly -tags=unit ./internal/pkg/antigravity ./internal/pkg/geminicli
  # SEERCAT-CUSTOM(model-quality) — isolate probes, admin metadata and user previews.
  go test -mod=readonly -tags=unit -count=1 ./internal/service ./internal/handler/admin ./internal/repository -run '^Test(ModelQuality|AccountReadableSnapshot)'
  # SEERCAT-CUSTOM(gpt63-persistent) — keep the account flag in scheduler snapshots.
  go test -mod=readonly -tags=unit ./internal/repository -run '^TestSchedulerCacheGPT63PersistentCompat$'
  go test -mod=readonly -tags=unit -count=1 ./internal/service -run '^Test(GPT63|UpdateService|[A-Za-z0-9_]*ReasoningEffort|WSPassthroughUsageMeta)'
)
(
  cd frontend
  # SEERCAT-CUSTOM(model-quality) — include the admin, user and shared preview flows.
  ./node_modules/.bin/vitest run --maxWorkers=4 --minWorkers=1 Quality
  ./node_modules/.bin/vitest run --maxWorkers=4 --minWorkers=1 \
    src/components/common/__tests__/VersionBadge.restart.spec.ts \
    src/components/common/__tests__/VersionBadge.spec.ts \
    src/api/__tests__/admin.system.rollback.spec.ts \
    src/i18n/__tests__/localeKeyCompleteness.spec.ts \
    src/views/admin/__tests__/groupsReasoningEffort.spec.ts \
    src/components/keys/__tests__/UseKeyModal.spec.ts \
    src/components/account/__tests__/{openaiServiceTierBilling,BulkEditAccountModal,CreateAccountModal,EditAccountModal}.spec.ts \
    src/views/admin/__tests__/SettingsView.spec.ts
)
