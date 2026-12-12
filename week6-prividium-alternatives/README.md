# What are the alternatives to ZKsync Prividium?

The main alternatives to ZKsync Prividium are Polygon CDK Enterprise, Linea Enterprise, Canton Network, a permissioned Hyperledger Besu network, and Rayls. Polygon CDK and Linea Enterprise are the closest matches, because they also keep data with the institution and prove the chain to Ethereum.

Facts checked against each project's own documentation on 13 December 2026. Vendor performance numbers are labelled as claims.

Full article: MEDIUM-LINK

## Comparison

| | Who runs it | Where data lives | Privacy model | Connects to | Contracts |
|---|---|---|---|---|---|
| ZKsync Prividium | The institution | Operator infrastructure; proofs to Ethereum | Role-based access, selective disclosure | Ethereum, ZKsync | Solidity |
| Polygon CDK Enterprise | Institution, with Polygon | Institution-run data layer; proofs to Ethereum | Validium + access lists | Agglayer | Solidity |
| Linea Enterprise | The institution | Validium; proofs to Ethereum | ZK + TEE hybrid (pilots) | Ethereum | Solidity |
| Canton Network | Each party's own node | With the parties to each contract | Each party sees only its part | Canton synchronizers | Daml |
| Permissioned Besu | A member consortium | Every member node | Node and account permissioning | None by default | Solidity |
| Rayls | Each bank its own chain | On-prem, inside each bank | Private ledger per bank; encrypted bank network | Private Network Hub, Rayls Public Chain | Solidity |

## Status of each claim

| Network | Claim | Status | Source |
|---|---|---|---|
| Prividium | Memento ZK Chain with Deutsche Bank | Production | [ZKsync](https://zksync.mirror.xyz/-22Hu5ugeOtchnp1ut44Zehfh5yolKlu9nubFdJLMD0) |
| Prividium | Bundesbank runs it in its own infrastructure | Deployed | [Ledger Insights](https://www.ledgerinsights.com/matter-labs-open-sources-prividium-core-as-bundesbank-tests-it-interoperability-next/) |
| Polygon CDK | Privacy configuration | Announced May 2026 | [Polygon](https://polygon.technology/blog/build-a-private-blockchain-for-your-institution-with-privacy-upgrade-to-polygon-cdk) |
| Polygon CDK | 20,000 TPS | Vendor claim | [Polygon](https://polygon.technology/blog/custom-built-blockchains-for-institutions-where-financial-grade-privacy-meets-global-crypto-liquidity) |
| Besu | Tessera private transactions | Deprecated since v24.12.0 | [Besu docs](https://besu.hyperledger.org/private-networks/concepts/privacy/private-transactions/processing) |
| Rayls | Núclea receivables, ~40,000 a month | Production since June 2024 | [rayls.com](https://www.rayls.com/sovereign?utm_source=github&utm_medium=community&utm_campaign=the_rail) |
| Rayls | Drex, 16 banks | Pilot | [rayls.com](https://www.rayls.com/sovereign?utm_source=github&utm_medium=community&utm_campaign=the_rail) |
| Rayls | 15,000+ TPS | Vendor claim, "proven in testing" | [rayls.com](https://www.rayls.com/sovereign?utm_source=github&utm_medium=community&utm_campaign=the_rail) |
| Rayls | Enygma Public | Testnet pilot | [docs.rayls.com](https://docs.rayls.com/docs/enygma-public-who-sees-what?utm_source=github&utm_medium=community&utm_campaign=the_rail) |

## Own check

Testnet check of what an outsider can read on the Rayls Public Chain: added after the transactions are made.

## Images

All in `images/`: hero, comparison table, who-sees-what matrix, status ledger, decision guide.

Not financial or legal advice. Descriptions of each product come from its own documentation.
