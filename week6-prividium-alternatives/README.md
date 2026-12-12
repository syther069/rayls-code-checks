# What are the alternatives to ZKsync Prividium?

The main alternatives to ZKsync Prividium are Polygon CDK Enterprise, Linea Enterprise, Canton Network, a permissioned Hyperledger Besu network, and Rayls. Polygon CDK and Linea Enterprise are the closest matches, because they also keep data with the institution and prove the chain to Ethereum.

Facts checked against each project's own documentation on 12 December 2026. Vendor performance numbers are labelled as claims.

Full article: [Medium](https://medium.com/@syther257/what-are-the-alternatives-to-zksync-prividium-711796f2fede)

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

On 12 Dec 2026 I made three Enygma Public transactions on the Rayls Public Chain testnet from fresh accounts, then read them over the public RPC with `check/outsider-view.js`. Decoded output: `check/result-2026-12-12.json`.

| | Shield | Shielded payment | Unshield |
|---|---|---|---|
| Tx | [0x2cb5…fe38](https://testnet-explorer.rayls.com/tx/0x2cb5200b72783ff1e834c1fa3af5658c32258c9f7ade8451f059f7b10915fe38) | [0x2e50…4822](https://testnet-explorer.rayls.com/tx/0x2e50bdefbb77d61746ca0afcaa2060d1455f69388db107003c32c3fca4744822) | [0x701a…8b36](https://testnet-explorer.rayls.com/tx/0x701ad20ce60f4c56140fe8c9046c3496f2a19b832a5727c0b371e10b70518b36) |
| Sent on-chain by | Enygma relayer | Enygma relayer | Enygma relayer |
| Wallet visible | Yes (sender) | No | Yes (receiver) |
| USDr amount visible | 4.9775 into the vault | No USDr transfer event | 2.4887 out of the vault |
| Other data | Fee | 2 nullifiers, 3 commitments, 3 encrypted notes, 154.56 RLS fee | Fee |
| Gas used | 1,959,265 | 2,101,717 | 1,263,011 |

Finding: the shielded payment carried no USDr transfer and no wallet address. Shielding and unshielding show wallet and amount, which matches [docs.rayls.com](https://docs.rayls.com/docs/enygma-public-who-sees-what?utm_source=github&utm_medium=community&utm_campaign=the_rail). Enygma Public is a testnet pilot with test tokens that have no value.

## Images

All in `images/`: hero, comparison table, who-sees-what matrix, status ledger, decision guide, own testnet check.

Not financial or legal advice. Descriptions of each product come from its own documentation.
