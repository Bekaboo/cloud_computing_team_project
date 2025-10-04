package chain

import (
	"strconv"
	"testing"
)

var testRSA = &RSA{N: 91, E: 5, D: 29}

func rewardOnlyBlock(t *testing.T, id int, prevHash string, recv int64, ts string, target string) Block {
	t.Helper()
	reward := Transaction{Time: ts, Recv: recv, Amt: GetMiningReward(id)}
	reward.Hash = ComputeTransactionHash(&reward)
	all := []Transaction{reward}
	pow := FindPoW(id, prevHash, all, target)
	block := Block{ID: id, AllTx: all, PoW: pow, Target: target}
	block.Hash = ComputeBlockHash(&block, prevHash)
	return block
}

func TestCCHash(t *testing.T) {
	got := CCHash("ccisawesome!")
	want := "c6718349"
	if got != want {
		t.Fatalf("CCHash mismatch: got %s want %s", got, want)
	}
}

func TestComputeTransactionHash(t *testing.T) {
	tx := Transaction{
		Time: "1552533255926535897",
		Send: 15213,
		Recv: 15619,
		Amt:  528491,
		Fee:  24601,
	}
	got := ComputeTransactionHash(&tx)
	want := "0884c25f"
	if got != want {
		t.Fatalf("Transaction hash mismatch: got %s want %s", got, want)
	}
}

func TestRSASignVerify(t *testing.T) {
	// Example from spec: public (n=91,e=5), private (n=91,d=29), M=23
	hash := int64(23)
	sig := SignTransaction(hash, testRSA)
	if sig != 4 { // (23^29) % 91 = 4
		t.Fatalf("Unexpected signature: got %d want 4", sig)
	}
	if ok := VerifySignature(sig, hash, testRSA); !ok {
		t.Fatalf("Signature failed to verify")
	}
}

func TestComputeBlockHashFromSpec(t *testing.T) {
	// id=0, prev=00000000, tx hashes=[4b277860], pow=0 -> hash 07c98747
	block := Block{ID: 0, AllTx: []Transaction{{Hash: "4b277860"}}, PoW: "0"}
	got := ComputeBlockHash(&block, GenesisPrevHash)
	want := "07c98747"
	if got != want {
		t.Fatalf("Block hash mismatch: got %s want %s", got, want)
	}
}

func TestGetMiningReward(t *testing.T) {
	cases := []struct {
		id   int
		want int64
	}{
		{0, 500000000},
		{1, 500000000},
		{2, 250000000},
		{3, 250000000},
		{4, 125000000},
	}
	for _, c := range cases {
		if got := GetMiningReward(c.id); got != c.want {
			t.Fatalf(
				"Reward wrong for id=%d: got %d want %d",
				c.id,
				got,
				c.want,
			)
		}
	}
}

func TestFindPoW(t *testing.T) {
	id := 0
	prev := GenesisPrevHash
	all := []Transaction{{Hash: "4b277860"}}
	target := "1" // easy target
	pow := FindPoW(id, prev, all, target)
	block := Block{ID: id, AllTx: all, PoW: pow}
	h := ComputeBlockHash(&block, prev)
	if h >= target {
		t.Fatalf(
			"PoW does not meet target: hash=%s target=%s",
			h,
			target,
		)
	}
}

func TestValidateBlock_RewardOnly_Valid(t *testing.T) {
	balances := AccountBalances{}
	prevBlock := Block{
		ID:    -1,
		Hash:  GenesisPrevHash,
		AllTx: []Transaction{{Time: "0"}},
	}
	block := rewardOnlyBlock(t, 0, prevBlock.Hash, testRSA.E, "1582520400000000000", "1")
	if err := ValidateBlock(&block, &prevBlock, &balances, testRSA); err != nil {
		t.Fatalf("Block 0 should be valid, got error: %v", err)
	}
	// Reward credited
	if balances[testRSA.E] != GetMiningReward(0) {
		t.Fatalf(
			"Reward not credited: got %d want %d",
			balances[testRSA.E],
			GetMiningReward(0),
		)
	}
}

func TestValidateChain_RewardOnlyBlocks(t *testing.T) {
	balances := AccountBalances{}
	// Build a short chain of reward-only blocks
	block0 := rewardOnlyBlock(t, 0, GenesisPrevHash, 895456882897, "1582520400000000000", "1")
	block1 := rewardOnlyBlock(t, 1, block0.Hash, 621452032379, strconv.FormatInt(1582520400000000000+BlockTimeNS, 10), "01")
	block2 := rewardOnlyBlock(t, 2, block1.Hash, 905790126919, strconv.FormatInt(1582520400000000000+2*BlockTimeNS, 10), "0a")
	chain := []Block{block0, block1, block2}
	if err := ValidateChain(&chain, &balances, testRSA); err != nil {
		t.Fatalf("Reward-only chain should be valid, got error: %v", err)
	}
}

func TestMine_AppendsRewardOnlyBlock(t *testing.T) {
	// Prepare a request with one valid block and no new tx
	block := rewardOnlyBlock(t, 0, GenesisPrevHash, 895456882897, "1582520400000000000", "1")
	req := &Request{Chain: []Block{block}, NewTx: nil, NewTarget: "1"}
	balances := AccountBalances{}
	if err := ValidateChain(&req.Chain, &balances, testRSA); err != nil {
		t.Fatalf("Precondition chain invalid: %v", err)
	}
	newBlock, err := Mine(req, &balances, testRSA)
	if err != nil {
		t.Fatalf("Mine returned error: %v", err)
	}
	if newBlock.ID != 1 {
		t.Fatalf("New block id wrong: got %d want 1", newBlock.ID)
	}
	if len(newBlock.AllTx) != 1 { // only reward since no new tx
		t.Fatalf(
			"Expected only reward tx, got %d",
			len(newBlock.AllTx),
		)
	}
	if newBlock.Hash >= req.NewTarget {
		t.Fatalf(
			"Mined block hash does not meet target: %s < %s",
			newBlock.Hash,
			req.NewTarget,
		)
	}
	// Validate new block
	if err := ValidateBlock(
		newBlock,
		&req.Chain[len(req.Chain)-1],
		&balances,
		testRSA,
	); err != nil {
		t.Fatalf("Mined block should validate, got error: %v", err)
	}
}

func TestHandle_AppendsBlock(t *testing.T) {
	block := rewardOnlyBlock(t, 0, GenesisPrevHash, 895456882897, "1582520400000000000", "1")
	req := &Request{Chain: []Block{block}, NewTx: nil, NewTarget: "1"}
	updated, err := Handle(req, testRSA)
	if err != nil {
		t.Fatalf("Handle returned error: %v", err)
	}
	if len(updated.Chain) != 2 {
		t.Fatalf("Expected chain length 2, got %d", len(updated.Chain))
	}
	last := updated.Chain[len(updated.Chain)-1]
	if last.ID != 1 {
		t.Fatalf("Appended block id wrong: got %d want 1", last.ID)
	}
	if last.Hash >= last.Target {
		t.Fatalf("Appended block hash does not meet target")
	}
}
