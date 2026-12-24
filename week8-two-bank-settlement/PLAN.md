# Plan, written before the first run

Question: if two banks swap a tokenized bond for tokenized cash, what can Bank B
work out about Bank A's balance?

Written and pushed on 24 December 2026, before any run of `check/two_banks_balance_test.go`.
Rayls' own DvP tests had already been run unchanged on the same local chain, and passed.

## Setup

- Code under test: `raylsnetwork/Enygma`, module `enygma_dvp`, commit
  `a2f3930b574609e384463b1510ef6755fcc4de03` (5 December 2026).
- A local Hardhat chain (chain ID 1337), Rayls' own deploy and init tools, Rayls' own proof server.
- Proving keys generated locally with the repo's key generator. Not a Rayls network.

## The same trade, three ways

Bank A starts with 5,000 of tokenized cash. It buys one tokenized bond (an ERC-721) from
Bank B for 300. The true balance left is 4,700.

1. **Plain tokens.** Ordinary ERC-20 and ERC-721 transfers.
2. **Rayls DvP, cash deposited in public.** Bank A deposits 5,000 into the ERC-20 vault,
   splits off a 300 note with a private payment to itself, then swaps that note.
3. **Rayls DvP, cash issued privately.** The same, but the 5,000 arrives through `privateMint`.

## What Bank B's side is given

Every key and salt Bank B holds after the trade, Bank A's public spend key, and the whole
chain: every block, transaction, input and event.

## What Bank B's side tries

- a. Read `balanceOf` on Bank A's address.
- b. Read every deposit into the vaults and add up the ones made to Bank A's key.
- c. Scan every encrypted note on the chain with Bank B's view key.
- d. Guess: for every salt it knows, both public keys, both token ids and every amount from
  0 to 10,000, recompute the commitment and look for it on the chain.
- e. Search the input and logs of the two settlement transactions for the plain numbers
  300, 4,700 and 5,000.

Control: the same guess, given Bank A's own salt for its 4,700 note, must find it. If the
control fails, the guess proves nothing.

## What I expect

| | Way 1 | Way 2 | Way 3 |
|---|---|---|---|
| Bank B learns the trade (300) | yes | yes | yes |
| Bank B can state the balance left (4,700) | yes, one call | not from the swap, but by subtracting from the public deposit | no |

Two more checks:

- **One private payment later.** In way 2, Bank A privately pays 1,000 to a third bank. The
  subtraction should then give the wrong answer.
- **Bluff.** Bank A holds a 200 note and tries to offer 300. The proof should be refused, so
  Bank B never needs to see a balance to know the cash is there.

If a result differs from this table, the README will say so.
