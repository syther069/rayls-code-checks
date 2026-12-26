# What are the alternatives to Hyperledger Besu for banks?

The main alternatives to Hyperledger Besu for banks are ZKsync Prividium, Canton Network, Hyperledger Fabric and R3 Corda, plus newer EVM stacks such as Polygon CDK Besu, Linea Enterprise and Rayls. Polygon CDK Besu, Linea Enterprise and Rayls still run or recommend Besu for part of the system, so for a bank the real choice is often what to add around Besu.

Facts checked against each project's own documentation on 20 December 2026. Full article: [Medium](https://medium.com/@syther257/what-are-the-alternatives-to-hyperledger-besu-for-banks-211663c9d3f6)

## Three groups

| Group | Options | What changes |
|---|---|---|
| Keep Besu, change who runs it | [Kaleido](https://www.kaleido.io/product/permissioned-chains), [Oracle OBP EE for Besu](https://docs.oracle.com/en/database/other-databases/blockchain-enterprise/26.2/besuobpee/overview.html) | Operations |
| Keep Besu inside, add a layer | [Polygon CDK Besu](https://docs.polygon.technology/chain-development/cdk/get-started/overview), [Linea Enterprise / Lineth](https://www.lfdecentralizedtrust.org/blog/announcing-lineth-a-production-grade-zk-rollup-stack-joins-linux-foundation-decentralized-trust), [Rayls](https://docs.rayls.com/docs/private-network-hub?utm_source=github&utm_medium=community&utm_campaign=the_rail&utm_content=syther257) | Interop, ZK proofs, or private bank-to-bank transfers with an auditor |
| Replace Besu | [ZKsync Prividium](https://docs.prividium.com/), [Canton](https://docs.canton.network/overview/learn/privacy-model), Fabric, Corda | The whole stack |

## What Besu removed for private networks

| Release | Change | Source |
|---|---|---|
| 23.x | GoQuorum-compatible permissioning and privacy removed | [Hyperledger TOC](https://github.com/hyperledger/toc/pull/133/files) |
| 24.12.0 | Tessera private transactions deprecated | [Besu docs](https://besu.hyperledger.org/private-networks/concepts/privacy/private-transactions/processing) |
| 25.6.0 | Tessera and native private transactions removed | [Besu roadmap](https://lf-hyperledger.atlassian.net/wiki/spaces/BESU/pages/22154278) |
| 2025 | Smart-contract permissioning removed; local permissioning and plugin remain | [LFDT](https://www.lfdecentralizedtrust.org/blog/a-deep-dive-into-besu-milestones-2025-highlights-and-2026-goals) |

## Own check: which client do public RPCs report?

`check/client-version.js` sends `web3_clientVersion` to five public endpoints. Output from 20 Dec 2026, 12:40 UTC: `check/result-2026-12-20.json`.

| Endpoint | Chain ID | Reported client |
|---|---|---|
| Ethereum (publicnode) | 1 | reth v2.12.1 |
| Linea | 59144 | Geth v1.17.4 |
| ZKsync Era | 324 | zkSync v2.0 |
| Rayls Mainnet | 72957 | 1.5.3 (version and commit only) |
| Rayls Public Chain testnet | 7295799 | 1.6.0 (version and commit only) |

Linea's public RPC answered as Geth although Lineth's execution is built on Besu; Linea's docs say only sequencer and tracing nodes need Linea Besu ([Linea docs](https://docs.linea.build/stack/deployment/core-components)).

Not legal or investment advice. Descriptions of each product come from its own documentation.
