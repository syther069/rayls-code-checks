# Rayls code checks

**Week 5 (6 Dec 2026):** a 1,000-block read of the Rayls testnet for the post "Which blockchains do financial institutions use for tokenized deposits?". See [week5-tokenized-deposits](week5-tokenized-deposits/).

## Week 4

Seven checks behind the post "What is a private EVM blockchain, and who offers one?".
Each check reads a public Rayls repository at a pinned commit. No funds, wallets or keys are involved.

| Repository | Commit |
| --- | --- |
| [raylsnetwork/axyl](https://github.com/raylsnetwork/axyl/tree/d640af279ed0a1e53422f040aee1a4efbacdf428) | `d640af2` |
| [raylsnetwork/rayls-sovereign-cli](https://github.com/raylsnetwork/rayls-sovereign-cli/tree/c356f9211b168c643d8f25d26df709af7dc4dd92) | `c356f92` |

## Run it

```bash
./run-checks.sh
```

The script clones both repositories, checks out the pinned commits and prints the matching lines. Output from the run on 2026-11-29 is in `proof-output.txt`.

## What each check shows

1. `docker_config.go` line 243 creates the dev chain with `--base-fee 0 --min-base-fee 0` (gasless at genesis).
2. `docker_config.go` line 133 sets the testnet preset chain ID to 7295799.
3. `docker_config_nohub_test.go` expects `HUB_ENABLED=false` and `PUBLIC_CHAIN_ENABLED=true`, and its message calls the public chain the only interconnection path.
4. Axyl's config docs say a custom `chain_id` must not be 72957 or 7295799, and the node refuses to start if it is.
5. `network.rs` holds both chain IDs, with unit tests.
6. `audits/README.md` lists three Halborn reports: 5, 22 and 15 findings. Totals: 42 findings, 39 solved, 3 risk-accepted.
7. Axyl's README says the protocol targets 10,000+ TPS (a target, not a measurement) and gives the BUSL-1.1 terms with an Apache 2.0 change licence after four years.

## Not covered

- I did not send a transaction from this repository's scripts. Two testnet transactions from my earlier testing are on the [Rayls testnet explorer](https://testnet-explorer.rayls.com/): [shielding](https://testnet-explorer.rayls.com/tx/0xf56edae8e669fbc0452d0fc3fa0fd1f14b5ce1f1b94d1d39804c02523a75b3c4) and [private swap](https://testnet-explorer.rayls.com/tx/0x701de7f896aa06701ae63707ef1ed9d8aded9b2993f29adbd368be171b06fc59).
- `testnet-rpc-check.txt` records one read-only `eth_chainId` call to the public testnet RPC: it returned 0x6f5337, which is 7295799.
- These checks read code. They say nothing about what is deployed on the live network.
