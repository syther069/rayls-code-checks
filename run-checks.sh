#!/usr/bin/env bash
# Re-runs the seven code checks from the Rayls "private EVM blockchain" post.
# Usage: ./run-checks.sh   (clones into ./repos if missing)
set -u
AX=d640af279ed0a1e53422f040aee1a4efbacdf428
CLI=c356f9211b168c643d8f25d26df709af7dc4dd92
mkdir -p repos && cd repos
[ -d axyl ] || git clone -q https://github.com/raylsnetwork/axyl.git
[ -d rayls-sovereign-cli ] || git clone -q https://github.com/raylsnetwork/rayls-sovereign-cli.git
git -C axyl checkout -q $AX; git -C rayls-sovereign-cli checkout -q $CLI
echo "date (UTC): $(date -u +%F\ %T)"
echo "axyl commit: $(git -C axyl rev-parse HEAD)"
echo "sovereign-cli commit: $(git -C rayls-sovereign-cli rev-parse HEAD)"
echo; echo "[1] genesis is created with base fee 0 (gasless)"
grep -n -- "--base-fee 0 --min-base-fee 0" rayls-sovereign-cli/internal/docker/docker_config.go
echo; echo "[2] testnet preset chain ID 7295799"
grep -n "ChainID:  7295799" rayls-sovereign-cli/internal/docker/docker_config.go
echo; echo "[3] no-hub mode: HUB_ENABLED=false, public chain is the only path"
grep -n 'HUB_ENABLED=false\|PUBLIC_CHAIN_ENABLED=true' rayls-sovereign-cli/internal/docker/docker_config_nohub_test.go
echo; echo "[4] node refuses mainnet/testnet chain IDs for custom subnets (docs)"
grep -n "must not be mainnet" axyl/docs/config-file/README.md
echo; echo "[5] chain IDs in code"
grep -n "72957\|7295799" axyl/crates/infrastructure/types/src/network.rs | head -4
echo; echo "[6] audits README table (3 Halborn reports)"
grep -n "^| \[" axyl/audits/README.md | cut -c1-60
grep -o "[0-9]* (1 critical[^)]*)" axyl/audits/README.md
grep -o "[0-9]* solved[^|]*" axyl/audits/README.md; grep -o "All findings solved" axyl/audits/README.md
python3 - <<'PY'
tot=5+22+15; solved=5+20+14; acc=2+1
print(f"totals: findings={tot} solved={solved} risk-accepted={acc}")
PY
echo; echo "[7] README: throughput target and licence"
grep -n -o "The protocol targets 10,000+ TPS" axyl/README.md
grep -n -o "Business Source License 1.1 (BUSL-1.1)\|four years after each version's first public release\|Apache License, Version 2.0" axyl/README.md
