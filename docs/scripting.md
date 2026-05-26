# Scripting examples

## Trigger a workflow from a CI job

```yaml
# .github/workflows/nightly-report.yml
- name: Trigger nightly report
  env:
    ACME_API_KEY: ${{ secrets.ACME_API_KEY }}
  run: |
    acme login --api-key "$ACME_API_KEY"
    acme run wf_nightly_report --input "$(jq -n --arg date "$(date -u +%Y-%m-%d)" '{date: $date}')"
```

## Bulk-trigger workflows from a CSV

```bash
#!/usr/bin/env bash
set -euo pipefail

while IFS=, read -r workflow_id user_id; do
  echo "Triggering $workflow_id for $user_id"
  acme run "$workflow_id" --input "$(jq -n --arg uid "$user_id" '{userId: $uid}')" \
    | jq -r .id
done < user-runs.csv
```

## Poll for completion (workflows are async)

```bash
#!/usr/bin/env bash
RUN_ID=$(acme run wf_abc123 --input '{}' | jq -r .id)

while true; do
  STATUS=$(acme workflows get-run "$RUN_ID" | jq -r .status)
  echo "status: $STATUS"
  case "$STATUS" in
    succeeded|failed|cancelled) break ;;
  esac
  sleep 5
done

echo "Final: $STATUS"
exit $([ "$STATUS" = "succeeded" ] && echo 0 || echo 1)
```

Note: `acme workflows get-run` is in the next release; until then poll via `curl` against the gateway directly.

## Compose with the SDKs

For complex logic, the SDK gives you typed objects. The CLI is best for one-off operations + scripts where shell is the natural fit.
