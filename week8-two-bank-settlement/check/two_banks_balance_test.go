package tests

// Two banks, one trade, three ways to settle it: what can Bank B work out
// about Bank A's balance? See ../PLAN.md (pushed before the first run).
//
// Runs inside raylsnetwork/Enygma, module enygma_dvp, commit a2f3930: copy this
// file into enygma_dvp/test/ and use the helpers of Rayls' own tests there.
//
//	cd enygma_dvp/test && go test -run TestTwoBanks -v -count=1 -timeout 600s

import (
	"context"
	"crypto/ecdsa"
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"sort"
	"testing"
	"time"

	"github.com/raylsnetwork/enygma_dvp/src/core"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

const (
	startCash = int64(5000)
	tradeCash = int64(300)
	leftCash  = startCash - tradeCash
	guessMax  = int64(10000)
)

var cashId, oneBond = big.NewInt(0), big.NewInt(1)

// party is a bank: an account on the chain and the two private-layer key pairs.
type party struct {
	auth  *bind.TransactOpts
	spend *core.SpendKeyPair
	view  *core.ViewKeyPair
}

func (p *party) pair() core.KeyPair {
	return core.KeyPair{PrivateKey: p.spend.PrivateKey, PublicKey: p.spend.PublicKey}
}

type note struct{ amount, salt, commitment *big.Int }

// view is what one side could read. It is written to the result file.
type view struct {
	Way                 string   `json:"way"`
	BalanceOf           *int64   `json:"a_balanceOf_bank_a,omitempty"`
	DepositsToBankA     []int64  `json:"b_public_deposits_to_bank_a"`
	EncryptedNotes      int      `json:"c_encrypted_notes_on_chain"`
	OpenedByViewKey     []int64  `json:"c_amounts_opened_with_bank_b_view_key"`
	TermsBankBReceived  []int64  `json:"trade_amount_bank_b_decrypted"`
	CommitmentsOnChain  int      `json:"d_commitments_on_chain"`
	GuessesTried        int      `json:"d_guesses_tried"`
	OpenedByGuess       []string `json:"d_notes_opened_by_guessing"`
	ControlFinds        []string `json:"control_same_guess_with_bank_a_salt"`
	PlainNumbersInSwap  []string `json:"e_plain_numbers_in_settlement_txs"`
	OutsiderOpened      int      `json:"outsider_notes_opened_with_view_key"`
	BankBBestAnswer     *int64   `json:"bank_b_best_answer_for_balance_left"`
	HowBankBGotIt       string   `json:"how"`
	TrueBalanceLeft     int64    `json:"true_balance_left"`
	SettlementTxs       []string `json:"settlement_txs,omitempty"`
	TermsMatchCommitted bool     `json:"bank_b_checked_terms_against_commitments"`
}

type lab struct {
	t   *testing.T
	tc  *dvpTestContext
	dvp common.Address
	out map[string]any
}

func must[T any](t *testing.T, what string) func(T, error) T {
	return func(v T, err error) T {
		t.Helper()
		if err != nil {
			t.Fatalf("%s: %v", what, err)
		}
		return v
	}
}

func (l *lab) newBank() *party {
	l.t.Helper()
	k := must[*ecdsa.PrivateKey](l.t, "key")(crypto.GenerateKey())
	auth := must[*bind.TransactOpts](l.t, "transactor")(bind.NewKeyedTransactorWithChainID(k, big.NewInt(hardhatChainID)))
	auth.GasLimit = 6_000_000
	var r any
	if err := l.tc.client.Client().Call(&r, "hardhat_setBalance", auth.From, "0x56BC75E2D63100000"); err != nil {
		l.t.Fatal(err)
	}
	return &party{auth, must[*core.SpendKeyPair](l.t, "spend key")(core.NewSpendKeyPair()), must[*core.ViewKeyPair](l.t, "view key")(core.NewViewKeyPair())}
}

func (l *lab) send(c *bind.BoundContract, from *bind.TransactOpts, method string, args ...any) *types.Receipt {
	l.t.Helper()
	tx, err := c.Transact(from, method, args...)
	if err != nil {
		l.t.Fatalf("%s: %v", method, err)
	}
	r, err := bind.WaitMined(context.Background(), l.tc.client, tx)
	if err != nil || r.Status != types.ReceiptStatusSuccessful {
		l.t.Fatalf("%s: mined status %v err %v", method, r, err)
	}
	return r
}

func (l *lab) callBig(c *bind.BoundContract, method string, args ...any) *big.Int {
	l.t.Helper()
	var out []any
	if err := c.Call(nil, &out, method, args...); err != nil {
		l.t.Fatalf("%s: %v", method, err)
	}
	return out[0].(*big.Int)
}

func (l *lab) block() uint64 {
	return must[uint64](l.t, "block number")(l.tc.client.BlockNumber(context.Background()))
}

// split pays `amt` of n to `to` and keeps the change, inside a vault.
func (l *lab) split(vault common.Address, vaultId *big.Int, from *party, n note, to *party, amt int64) (paid, change note) {
	l.t.Helper()
	t, tc := l.t, l.tc
	rest := new(big.Int).Sub(n.amount, big.NewInt(amt))
	proof := must[*core.MerkleProof](t, "merkle proof")(loadVaultMerkleTree(t, tc.client, vault, tc.merkleDepth).GenerateProof(n.commitment))
	pay := must[*core.PaymentResult](t, "payment proof")(tc.gnarkClient.BoundPaymentProof(vaultInt(vault), big.NewInt(0),
		[]*big.Int{n.amount}, []core.KeyPair{from.pair()}, []*big.Int{n.salt},
		[]*big.Int{big.NewInt(amt), rest}, []*big.Int{to.spend.PublicKey, from.spend.PublicKey},
		[][]byte{to.view.EncapsKey, from.view.EncapsKey}, tc.merkleDepth, []*core.MerkleProof{proof},
		[]*big.Int{big.NewInt(int64(proof.TreeNumber))}, cashId))
	l.send(tc.dvp, from.auth, "payment", onchainProofReceipt{
		Proof: proofStringsToOnchain(t, pay.Proof), Statement: pay.ContractStatement(),
		NumberOfInputs: big.NewInt(1), NumberOfOutputs: big.NewInt(2),
	}, vaultId, pay.CipherText, pay.EncTxData)

	// The payee finds its note the way a wallet does: by scanning.
	got := must[[]core.OwnedErc20Note](t, "scan")(core.ScanForErc20Notes(to.view.DecapsKey, to.spend.PublicKey,
		[]core.OnChainErc20Event{{Commitment: pay.CommitmentsOut()[0], CipherText: pay.CipherText, EncTxData: pay.EncTxData}}))
	if len(got) != 1 || got[0].Amount.Int64() != amt {
		t.Fatalf("payee did not find its %d note: %v", amt, got)
	}
	salt, cmt, err := core.WithdrawChangeNote(from.spend.PrivateKey, pay.Nullifiers()[0], rest, cashId)
	if err != nil || cmt.Cmp(pay.CommitmentsOut()[1]) != 0 {
		t.Fatalf("change note does not match the chain (err %v)", err)
	}
	return note{got[0].Amount, got[0].SaltBField, got[0].Commitment}, note{rest, salt, cmt}
}

// depositCash is way 2: the ERC-20 vault takes the deposit in public.
func (l *lab) depositCash(a *party) (common.Address, *big.Int, note) {
	t, tc := l.t, l.tc
	amt := big.NewInt(startCash)
	l.send(tc.erc20Token, tc.auth, "mint", a.auth.From, amt)
	l.send(tc.erc20Token, a.auth, "approve", tc.erc20VaultAddr, amt)
	ss, capsule, err := core.Encapsulate(a.view.EncapsKey)
	if err != nil {
		t.Fatal(err)
	}
	salt := core.SaltBToField(must[[]byte](t, "salt")(core.DerivePaymentSalt(ss)))
	enc := must[[]byte](t, "encrypt")(core.EncryptPayload(must[[]byte](t, "key")(core.DerivePaymentKey(ss)), cashId, amt))
	l.send(tc.erc20Vault, a.auth, "depositV2", []*big.Int{amt, a.spend.PublicKey, salt, cashId}, capsule, enc)
	return tc.erc20VaultAddr, big.NewInt(0), note{amt, salt, must[*big.Int](t, "commitment")(core.Erc20CommitmentV2(a.spend.PublicKey, salt, amt, cashId))}
}

// mintCash is way 3: the issuer mints the note without showing the amount.
func (l *lab) mintCash(a *party) (common.Address, *big.Int, note) {
	t, tc := l.t, l.tc
	vaultId := registerMintOnlyVault(t, tc.client, tc.auth, tc.dvp, l.dvp)
	l.send(tc.dvp, tc.auth, "addVaultToGroup", vaultId, big.NewInt(0))
	// The operator approves which vaults may settle against each other.
	l.send(tc.dvp, tc.auth, "registerVaultSwapPair", vaultId, big.NewInt(1))
	var out []any
	if err := tc.dvp.Call(nil, &out, "vaultById", vaultId); err != nil {
		t.Fatal(err)
	}
	amt, salt := big.NewInt(startCash), must[*big.Int](t, "salt")(core.RandomInField())
	m, err := tc.gnarkClient.Erc20PrivateMintProof(a.spend.PublicKey, salt, amt, cashId, vaultInt(l.dvp))
	if err != nil {
		t.Fatal(err)
	}
	l.send(tc.dvp, tc.auth, "privateMint", vaultId, m.Commitment(), proofStringsToPrivateMint(t, m.Proof, m.ContractStatement()))
	return out[0].(common.Address), vaultId, note{amt, salt, m.Commitment()}
}

// raylsWay runs one trade through EnygmaDvp and then lets Bank B's side look.
func (l *lab) raylsWay(way string, bondId int64, fund func(*party) (common.Address, *big.Int, note)) (view, *party, *party, common.Address, *big.Int, note, uint64) {
	t, tc := l.t, l.tc
	from := l.block() + 1
	a, b := l.newBank(), l.newBank()
	vault, vaultId, cash := fund(a)
	trade, rest := l.split(vault, vaultId, a, cash, a, tradeCash)

	bond := big.NewInt(bondId)
	bondSalt := must[*big.Int](t, "salt")(core.RandomInField())
	l.send(tc.erc721Token, tc.auth, "mint", b.auth.From, bond)
	l.send(tc.erc721Token, b.auth, "approve", tc.erc721VaultAddr, bond)
	l.send(tc.erc721Vault, b.auth, "deposit", []*big.Int{bond, b.spend.PublicKey, bondSalt})
	bondCmt := must[*big.Int](t, "bond commitment")(core.Erc721Commitment(bond, b.spend.PublicKey, bondSalt))

	aProof := must[*core.MerkleProof](t, "A proof")(loadVaultMerkleTree(t, tc.client, vault, tc.merkleDepth).GenerateProof(trade.commitment))
	bProof := must[*core.MerkleProof](t, "B proof")(loadVaultMerkleTree(t, tc.client, tc.erc721VaultAddr, tc.merkleDepth).GenerateProof(bondCmt))
	deadline := new(big.Int).Add(currentBlockTimestamp(t, tc.client), big.NewInt(3600))

	// Bank A's leg.
	al := must[*core.DvPInitiatorResult](t, "Bank A leg")(tc.gnarkClient.DvPInitiatorProof(a.pair(), trade.salt, trade.amount, cashId,
		b.spend.PublicKey, b.view.EncapsKey, oneBond, bond, big.NewInt(int64(aProof.TreeNumber)), aProof, tc.merkleDepth,
		vaultInt(vault), vaultInt(tc.erc721VaultAddr), core.DvPLegTerms{Deadline: deadline.Uint64()}))

	// Bank B opens the terms with its view key and checks them against the commitments.
	ss := must[[]byte](t, "decapsulate")(core.Decapsulate(b.view.DecapsKey, al.CipherText))
	saltB := core.SaltBToField(must[[]byte](t, "salt B")(core.DerivePaymentSalt(ss)))
	saltA := core.SaltBToField(must[[]byte](t, "salt A")(core.DeriveDvpSaltInit(ss)))
	gotId, gotAmt, err := core.DecryptPayload(must[[]byte](t, "key")(core.DerivePaymentKey(ss)), al.EncTxData)
	if err != nil {
		t.Fatal(err)
	}
	cB := must[*big.Int](t, "commit B")(core.Erc20CommitmentV2(b.spend.PublicKey, saltB, gotAmt, gotId))
	cA := must[*big.Int](t, "commit A")(core.Erc20CommitmentV2(a.spend.PublicKey, saltA, oneBond, bond))
	termsOK := cB.Cmp(al.CommitB()) == 0 && cA.Cmp(al.CommitA()) == 0

	// Bank B's leg.
	bl := must[*core.DvPDestinationResult](t, "Bank B leg")(tc.gnarkClient.DvPDestinationProof(b.pair(), bondSalt, oneBond, bond,
		a.spend.PublicKey, saltA, saltB, gotAmt, gotId, al.CommitA(), big.NewInt(int64(bProof.TreeNumber)), bProof, tc.merkleDepth,
		vaultInt(tc.erc721VaultAddr), vaultInt(vault), core.DvPLegTerms{Deadline: deadline.Uint64(), GroupID: 1}))
	rec := func(st []*big.Int, p []string, in, out int) onchainProofReceipt {
		return onchainProofReceipt{proofStringsToOnchain(t, p), st, big.NewInt(int64(in)), big.NewInt(int64(out))}
	}
	r1 := l.send(tc.dvp, a.auth, "submitPartialSettlement", rec(al.Statement, al.Proof, al.NumberOfInputs, al.NumberOfOutputs), vaultId, big.NewInt(0), deadline)
	r2 := l.send(tc.dvp, b.auth, "submitPartialSettlement", rec(bl.Statement, bl.Proof, bl.NumberOfInputs, bl.NumberOfOutputs), big.NewInt(1), big.NewInt(1), deadline)
	settled := crypto.Keccak256Hash([]byte("Settled(uint256,uint256)"))
	ok := false
	for _, lg := range r2.Logs {
		ok = ok || lg.Topics[0] == settled
	}
	if !ok {
		t.Fatal("no Settled event: the swap did not complete")
	}

	v := l.bankBLooks(way, from, a, b, vault, bond, []*big.Int{saltA, saltB, bondSalt}, rest)
	v.TermsBankBReceived, v.TermsMatchCommitted, v.TrueBalanceLeft = []int64{gotAmt.Int64()}, termsOK, rest.amount.Int64()
	v.SettlementTxs = []string{r1.TxHash.Hex(), r2.TxHash.Hex()}
	v.PlainNumbersInSwap = l.plainNumbers(r1.TxHash, r2.TxHash)
	if s := sum(v.DepositsToBankA); s > 0 {
		best := s - tradeCash
		v.BankBBestAnswer, v.HowBankBGotIt = &best, "public deposit minus the trade"
	} else {
		v.HowBankBGotIt = "nothing on the chain gives Bank B a balance"
	}
	return v, a, b, vault, vaultId, rest, from
}

func sum(xs []int64) (s int64) {
	for _, x := range xs {
		s += x
	}
	return
}

// bankBLooks runs steps b, c, d of the plan over every block since `from`.
func (l *lab) bankBLooks(way string, from uint64, a, b *party, vault common.Address, bond *big.Int, saltsBKnows []*big.Int, aRest note) view {
	t, tc := l.t, l.tc
	ctx := context.Background()
	v := view{Way: way, DepositsToBankA: []int64{}, OpenedByViewKey: []int64{}, OpenedByGuess: []string{}, ControlFinds: []string{}}

	// b. every deposit call, decoded from its public input.
	vaultABI := loadOnchainABI(t, "core/contracts/vaults/Erc20CoinVault.sol/Erc20CoinVault.json")
	last := l.block()
	for n := from; n <= last; n++ {
		blk := must[*types.Block](t, "block")(tc.client.BlockByNumber(ctx, new(big.Int).SetUint64(n)))
		for _, tx := range blk.Transactions() {
			if tx.To() == nil || (*tx.To() != tc.erc20VaultAddr && *tx.To() != vault) || len(tx.Data()) < 4 {
				continue
			}
			m, err := vaultABI.MethodById(tx.Data()[:4])
			if err != nil || (m.Name != "depositV2" && m.Name != "deposit") {
				continue
			}
			p := must[[]any](t, "unpack deposit")(m.Inputs.Unpack(tx.Data()[4:]))[0].([]*big.Int)
			if p[1].Cmp(a.spend.PublicKey) == 0 {
				v.DepositsToBankA = append(v.DepositsToBankA, p[0].Int64())
			}
		}
	}

	// c. every encrypted note, scanned with Bank B's view key, then an outsider's.
	bytesTy := must[abi.Type](t, "abi type")(abi.NewType("bytes", "", nil))
	two := abi.Arguments{{Type: bytesTy}, {Type: bytesTy}}
	payment := crypto.Keccak256Hash([]byte("Payment(uint256,uint256,bytes,bytes)"))
	encNote := crypto.Keccak256Hash([]byte("EncryptedNote(uint256,uint256,bytes,bytes)"))
	leaf := crypto.Keccak256Hash([]byte("LeafInserted(uint256,uint256,uint256,uint256)"))
	logs := must[[]types.Log](t, "logs")(tc.client.FilterLogs(ctx, ethereum.FilterQuery{FromBlock: new(big.Int).SetUint64(from), Topics: [][]common.Hash{{payment, encNote, leaf}}}))
	var notes []core.OnChainErc20Event
	onChain := map[string]bool{}
	for _, lg := range logs {
		if lg.Topics[0] == leaf {
			onChain[lg.Topics[2].Big().String()] = true
			continue
		}
		d := must[[]any](t, "unpack note")(two.Unpack(lg.Data))
		notes = append(notes, core.OnChainErc20Event{Commitment: lg.Topics[2].Big(), CipherText: d[0].([]byte), EncTxData: d[1].([]byte)})
	}
	v.EncryptedNotes, v.CommitmentsOnChain = len(notes), len(onChain)
	for _, n := range must[[]core.OwnedErc20Note](t, "scan B")(core.ScanForErc20Notes(b.view.DecapsKey, b.spend.PublicKey, notes)) {
		v.OpenedByViewKey = append(v.OpenedByViewKey, n.Amount.Int64())
	}
	x := l.newBank()
	v.OutsiderOpened = len(must[[]core.OwnedErc20Note](t, "scan outsider")(core.ScanForErc20Notes(x.view.DecapsKey, x.spend.PublicKey, notes)))

	// d. guess every amount against every commitment, with the salts Bank B holds.
	guess := func(salts []*big.Int, owners map[string]*big.Int) (hits []string, tried int) {
		for who, pk := range owners {
			for _, s := range salts {
				for tok, id := range map[string]*big.Int{"cash": cashId, "bond": bond} {
					for amt := int64(0); amt <= guessMax; amt++ {
						c := must[*big.Int](t, "hash")(core.Erc20CommitmentV2(pk, s, big.NewInt(amt), id))
						tried++
						if onChain[c.String()] {
							hits = append(hits, fmt.Sprintf("%s: %d %s", who, amt, tok))
						}
					}
				}
			}
		}
		sort.Strings(hits)
		return
	}
	v.OpenedByGuess, v.GuessesTried = guess(saltsBKnows, map[string]*big.Int{"Bank A": a.spend.PublicKey, "Bank B": b.spend.PublicKey})
	v.ControlFinds, _ = guess([]*big.Int{aRest.salt}, map[string]*big.Int{"Bank A": a.spend.PublicKey})
	return v
}

// plainNumbers is step e: does 300, 4,700 or 5,000 appear as a 32-byte word in
// the input or logs of these transactions?
func (l *lab) plainNumbers(txs ...common.Hash) []string {
	found := []string{}
	for _, h := range txs {
		tx, _, err := l.tc.client.TransactionByHash(context.Background(), h)
		if err != nil {
			l.t.Fatal(err)
		}
		rc := must[*types.Receipt](l.t, "receipt")(l.tc.client.TransactionReceipt(context.Background(), h))
		words := map[common.Hash]bool{}
		add := func(b []byte) {
			for i := 0; i+32 <= len(b); i += 32 {
				words[common.BytesToHash(b[i:i+32])] = true
			}
		}
		add(tx.Data()[4:])
		for _, lg := range rc.Logs {
			add(lg.Data)
			for _, tp := range lg.Topics {
				words[tp] = true
			}
		}
		for _, n := range []int64{tradeCash, leftCash, startCash} {
			if words[common.BigToHash(big.NewInt(n))] {
				found = append(found, fmt.Sprintf("%d in %s", n, h.Hex()))
			}
		}
	}
	return found
}

func TestTwoBanks(t *testing.T) {
	if !chainAvailable() || !serverAvailable("localhost:8081") {
		t.Fatal("start the local chain and the proof server first")
	}
	tc := newDvpTestContext(t)
	defer tc.client.Close()
	l := &lab{t: t, tc: tc, dvp: common.HexToAddress(loadOnchainReceipts(t)["EnygmaDvp"].ContractAddress), out: map[string]any{}}
	bondId := time.Now().Unix()
	started := time.Now().UTC()

	// Way 1. Plain tokens.
	a, b := l.newBank(), l.newBank()
	l.send(tc.erc20Token, tc.auth, "mint", a.auth.From, big.NewInt(startCash))
	l.send(tc.erc721Token, tc.auth, "mint", b.auth.From, big.NewInt(bondId))
	l.send(tc.erc20Token, a.auth, "transfer", b.auth.From, big.NewInt(tradeCash))
	l.send(tc.erc721Token, b.auth, "transferFrom", b.auth.From, a.auth.From, big.NewInt(bondId))
	bal := l.callBig(tc.erc20Token, "balanceOf", a.auth.From).Int64()
	w1 := view{Way: "1. plain tokens", BalanceOf: &bal, TermsBankBReceived: []int64{tradeCash}, BankBBestAnswer: &bal,
		HowBankBGotIt: "one balanceOf call", TrueBalanceLeft: leftCash}

	// Way 2. Rayls DvP, public deposit.
	w2, a2, b2, vault2, vid2, rest2, from2 := l.raylsWay("2. Rayls DvP, cash deposited in public", bondId+1, l.depositCash)
	w2bal := l.callBig(tc.erc20Token, "balanceOf", a2.auth.From).Int64()
	w2.BalanceOf = &w2bal

	// Way 3. Rayls DvP, private issuance.
	w3, a3, _, _, _, _, _ := l.raylsWay("3. Rayls DvP, cash issued privately", bondId+2, l.mintCash)
	w3bal := l.callBig(tc.erc20Token, "balanceOf", a3.auth.From).Int64()
	w3.BalanceOf = &w3bal

	// One private payment later, in way 2.
	c := l.newBank()
	_, rest := l.split(vault2, vid2, a2, rest2, c, 1000)
	after := l.bankBLooks("2, after a private payment of 1,000 to Bank C", from2, a2, b2, vault2, big.NewInt(bondId+1), nil, rest)
	wrong := sum(after.DepositsToBankA) - tradeCash
	later := map[string]any{"bank_b_subtraction_still_says": wrong, "true_balance_left": rest.amount.Int64(),
		"notes_bank_b_view_key_opens": len(after.OpenedByViewKey), "encrypted_notes_on_chain": after.EncryptedNotes}

	// Bluff: a 200 note cannot back a 300 offer.
	d := l.newBank()
	l.send(tc.erc20Token, tc.auth, "mint", d.auth.From, big.NewInt(startCash))
	vb, vbid, cash := l.depositCash(d)
	small, _ := l.split(vb, vbid, d, cash, d, 200)
	mp := must[*core.MerkleProof](t, "proof")(loadVaultMerkleTree(t, tc.client, vb, tc.merkleDepth).GenerateProof(small.commitment))
	offer := func(amt int64) error {
		_, err := tc.gnarkClient.DvPInitiatorProof(d.pair(), small.salt, big.NewInt(amt), cashId, b2.spend.PublicKey, b2.view.EncapsKey,
			oneBond, big.NewInt(1), big.NewInt(int64(mp.TreeNumber)), mp, tc.merkleDepth, vaultInt(vb), vaultInt(tc.erc721VaultAddr),
			core.DvPLegTerms{Deadline: currentBlockTimestamp(t, tc.client).Uint64() + 3600})
		return err
	}
	e200, e300 := offer(200), offer(300)
	bluff := map[string]any{"note_held": 200, "offer_200_proves": e200 == nil, "offer_300_proves": e300 == nil}
	if e300 != nil {
		bluff["offer_300_error"] = e300.Error()
	}

	l.out = map[string]any{"run_started_utc": started.Format(time.RFC3339), "code": "raylsnetwork/Enygma a2f3930b574609e384463b1510ef6755fcc4de03, module enygma_dvp",
		"chain": "local Hardhat, chain ID 1337", "ways": []view{w1, w2, w3}, "one_private_payment_later": later, "bluff": bluff}
	js, _ := json.MarshalIndent(l.out, "", "  ")
	if p := os.Getenv("TWO_BANKS_OUT"); p != "" {
		if err := os.WriteFile(p, append(js, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Logf("RESULT\n%s", js)

	// The controls have to hold, or the negatives mean nothing.
	for _, v := range []view{w2, w3} {
		if len(v.ControlFinds) != 1 || v.ControlFinds[0] != fmt.Sprintf("Bank A: %d cash", leftCash) {
			t.Errorf("%s: control did not find the %d note: %v", v.Way, leftCash, v.ControlFinds)
		}
		if !v.TermsMatchCommitted {
			t.Errorf("%s: Bank B could not match the terms to the commitments", v.Way)
		}
	}
}
