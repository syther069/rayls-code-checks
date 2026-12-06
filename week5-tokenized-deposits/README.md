# Week 5 check: 1,000 blocks on the Rayls testnet

Goes with the Medium post "Which blockchains do financial institutions use for tokenized deposits?"

## What I ran

`block-sample.js`, pasted into the browser console on https://testnet-explorer.rayls.com on 6 December 2026 at 10:36 UTC. It makes read-only JSON-RPC calls to `https://testnet-rpc.rayls.com/` (`eth_chainId`, `eth_blockNumber`, `eth_getBlockByNumber`). It sends no transactions.

## What came back (`result-2026-12-06.json`)

| Measure | Result |
|---|---|
| Chain ID | 7295799 (0x6f5337), the Rayls testnet |
| Blocks read | 1,000 (27,200,608 to 27,201,607) |
| Time from first to last block | 548 seconds |
| Average time per block | 0.55 seconds |
| Longest gap between blocks | 1 second |
| Base fee | 48 gwei (0.000000048 USDr per gas) in all 1,000 blocks, as the explorer shows it |
| Transactions in the window | 0 |

Check the end blocks yourself:
- https://testnet-explorer.rayls.com/block/27200608
- https://testnet-explorer.rayls.com/block/27201607

## My own transfer (`my-transfer-2026-12-06.json`)

I sent 9 USDr from my Enygma testnet wallet: [0xbc7d…2169](https://testnet-explorer.rayls.com/tx/0xbc7d5d5d3b3bb9f05baa25237c536ce831e28d40c9255978c5e38a1422c52169), block 27,220,976, 6 Dec 2026 13:33:33 UTC, success. The Enygma relayer submitted it and paid the network fee of 0.011432736 USDr (238,182 gas at 48 gwei). My wallet paid 11.4627216 RLS for gas through the RlsGasForwarder (19.32 RLS in, 7.8572784 RLS back).

## Second check: one token transfer and the gas ceiling (`tx-and-gas-ceiling-2026-12-06.json`)

- A public USDr transfer on Rayls Testnet (not mine): [0xb78f…4290](https://testnet-explorer.rayls.com/tx/0xb78f3f4756a5b8e180021dd6f80007bc8b7fe689d2e0b566a5c90bf9ce614290), block 27,203,794, 6 Dec 2026 10:56:36 UTC. 0.01 USDr moved, 30,620 gas used, fee 0.00146976 USDr, status success.
- Every one of the 1,000 sampled blocks has a gas limit of 500,000,000.
- Ceiling from the gas limit alone: 16329 transfers like this per block, about 29768 per second at the measured 0.55 s average. For plain 21,000-gas transfers: 23809 per block, about 43404 per second.
- This is arithmetic, not a load test.

## Limits

- Testnet, not mainnet.
- No transactions landed in this window, so this shows how steadily blocks are made, not how much the chain can carry.
- Block timestamps are whole seconds, so single gaps under one second cannot be measured; the average comes from 1,000 blocks over 548 seconds.

## Images

`images/` holds the six charts used in the post, made by me, not by Rayls.
