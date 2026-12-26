# How can two banks settle tokenized assets on-chain without revealing their balances to each other?

Two banks can settle tokenized assets on-chain without revealing their balances by swapping both legs in one atomic transaction, where each bank proves it can pay but shows only the trade. As of December 2026 the main designs are zero-knowledge notes (Rayls Enygma), need-to-know contracts (Canton Network), encrypted balances (Zama's ERC-7984 tokens, and Solana once its confidential cash leg is deployed) and separate bank ledgers joined by proofs (EthSystems' reference design).

This folder holds the test behind that answer: one bond trade, settled three ways, and what Bank B could work out about Bank A's balance.

## Result

Bank A holds 5,000 of tokenized cash, pays 300 for one bond, and has 4,700 left.

| Way | What Bank B worked out | How |
|---|---|---|
| 1. Plain ERC-20 and ERC-721 | 4,700, exact | one `balanceOf` call |
| 2. Rayls DvP code, after a public ERC-20 deposit | 4,700, by subtraction | the 5,000 deposit is public, minus the 300 trade |
| 3. Rayls DvP code, cash issued with `privateMint` | no balance | nothing on the chain gave one |

- In ways 2 and 3, Bank B's view key opened none of the encrypted notes on the chain, and 120,012 guesses opened only its own 300 cash, its spent bond and the bond it sold to Bank A.
- **Control:** the same guess, given Bank A's own salt, found the 4,700 note both times.
- The plain numbers 300, 4,700 and 5,000 don't appear in the input or logs of either settlement transaction.
- **One private payment later:** Bank A pays 1,000 to a third bank. Bank B's subtraction still says 4,700. The truth is 3,700.
- **Bluff:** a bank holding a 200 note could prove an offer of 200. The proof server refused 300.

All of this matched the table in [PLAN.md](PLAN.md), which was pushed before the first run (commit `8328ad1`).

## What it doesn't prove

- It ran on a local Hardhat chain (chain ID 1337) with proving keys I generated. It didn't touch a Rayls network: not Rayls Mainnet (chain ID 72957), not the testnet (7295799).
- Way 2 uses the plain ERC-20 vault in the open code. Rayls' [private DvP docs](https://docs.rayls.com/docs/enygma-private-dvp?utm_source=github&utm_medium=community&utm_campaign=the_rail&utm_content=syther257) describe deposits of Enygma tokens, whose amount stays hidden. I tested the open code, not that product.
- Way 1 uses two plain transfers, not an atomic swap contract. The balance is public either way.
- It tests what one counterparty can read. It doesn't test timing, network traffic or a supervisor's access.

## Files

- [`PLAN.md`](PLAN.md): the plan and expected results, pushed first
- [`check/two_banks_balance_test.go`](check/two_banks_balance_test.go): the test
- [`result-2026-12-24.json`](result-2026-12-24.json): raw result of the run on a fresh chain
- [`logs/`](logs): that run, and Rayls' own DvP tests, unchanged, on the same chain
- [`images/`](images): charts used in the article

## Run it

1. Clone [raylsnetwork/Enygma](https://github.com/raylsnetwork/Enygma) at commit `a2f3930b574609e384463b1510ef6755fcc4de03`. It needs Go 1.26 and Node.
2. Bring up the `enygma_dvp` local stack as its README describes: a Hardhat node, deploy, init and the proof server.
3. Copy `check/two_banks_balance_test.go` into `enygma_dvp/test/`.
4. `cd enygma_dvp/test && go test -run TestTwoBanks -v -count=1 -timeout 600s`

My setup differed in three ways: the retail and DvP proving keys were generated locally instead of fetched from Git LFS, so `PrivateMintVerifier.sol` was patched to match with the repo's own `patch_verifier`; the Solidity compiler came from the official npm package; and the `hardhat-tracer` debug plugin was off, to save memory.

After the first attempt I added one missing setup call for way 3, where the operator approves which vaults may settle against each other (`registerVaultSwapPair`). Ways 1 and 2 were not changed.

No Rayls code is copied here. The Enygma repo has its own license and usage policy.

Not legal or investment advice.
