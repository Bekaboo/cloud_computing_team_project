// Package chain implements the client for the CloudCoin blockchain.
//
// It exposes the /blockchain endpoint for
//
//  1. Blockchain & transactions validation
//  2. Mining and appending new blocks to the chain
package chain

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"time"
)

const (
	InitialReward = 500000000
	// BlockTimeNS represents the time incrementation between two
	// consecutive blocks.
	//
	// In this assignment we assume each block is created exactly 10
	// minutes after the previous block.
	BlockTimeNS     = 600000000000
	GenesisPrevHash = "00000000"
)

// RSA holds RSA key pair numbers
type RSA struct {
	N int64 // Number n in public key pair (n, e)
	E int64 // Number e in public key pair (n, e)
	D int64 // Number d in private key pair (n, d)
}

// AccountBalances tracks each account's balance
type AccountBalances map[int64]int64

// Transaction represents a transaction in the blockchain
type Transaction struct {
	Time string `json:"time"`
	Send int64  `json:"send,omitempty"`
	Recv int64  `json:"recv"`
	Amt  int64  `json:"amt"`
	Fee  int64  `json:"fee,omitempty"`
	Hash string `json:"hash,omitempty"`
	Sig  int64  `json:"sig,omitempty"`
}

// Block represents a block in the blockchain
type Block struct {
	ID     int           `json:"id"`
	AllTx  []Transaction `json:"all_tx"`
	PoW    string        `json:"pow"`
	Hash   string        `json:"hash"`
	Target string        `json:"target"`
}

// Request represents the incoming blockchain request
type Request struct {
	Chain     []Block       `json:"chain"`
	NewTx     []Transaction `json:"new_tx,omitempty"`
	NewTarget string        `json:"new_target,omitempty"`
}

// GetGenesisBlock returns the fake block at index -1 (before the first block)
func GetGenesisBlock() *Block {
	return &Block{
		ID:    -1,
		AllTx: []Transaction{{Time: "0"}},
		Hash:  GenesisPrevHash,
	}
}

// CCHash returns first 8 characters of SHA-256 hash
func CCHash(data string) string {
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:])[:8]
}

// FullSHA256 returns full SHA-256 hash as hex string
func FullSHA256(data string) string {
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:])
}

// ComputeTransactionHash computes hash for a transaction
func ComputeTransactionHash(tx *Transaction) string {
	var parts []string
	parts = append(parts, tx.Time)

	if tx.Send != 0 {
		parts = append(parts, strconv.FormatInt(tx.Send, 10))
	} else {
		parts = append(parts, "")
	}

	parts = append(parts, strconv.FormatInt(tx.Recv, 10))
	parts = append(parts, strconv.FormatInt(tx.Amt, 10))

	if tx.Send != 0 { // Not a reward transaction
		parts = append(parts, strconv.FormatInt(tx.Fee, 10))
	} else {
		parts = append(parts, "")
	}

	return CCHash(strings.Join(parts, "|"))
}

// VerifySignature verifies RSA signature
// Decrypt signature: hash = sig^e mod n
func VerifySignature(signature int64, hash int64, rsa *RSA) bool {
	return new(big.Int).Exp(
		big.NewInt(signature),
		big.NewInt(rsa.E),
		big.NewInt(rsa.N),
	).Cmp(big.NewInt(hash)) == 0
}

// SignTransaction return the signature for a transaction hash with private key
// Sign: sig = hash^d mod n
func SignTransaction(hash int64, rsa *RSA) int64 {
	return new(big.Int).Exp(
		big.NewInt(hash),
		big.NewInt(rsa.D),
		big.NewInt(rsa.N),
	).Int64()
}

// ComputeBlockHash computes hash for a block
func ComputeBlockHash(block *Block, prevHash string) string {
	parts := []string{strconv.Itoa(block.ID), prevHash}

	for _, tx := range block.AllTx {
		parts = append(parts, tx.Hash)
	}

	baseStr := strings.Join(parts, "|")
	fullHash := FullSHA256(baseStr)
	return CCHash(fullHash + block.PoW)
}

// GetMiningReward calculates mining reward for a block
func GetMiningReward(blockID int) int64 {
	halvings := blockID / 2
	reward := int64(InitialReward)
	for range halvings {
		reward /= 2
	}
	return reward
}

// FindPoW finds a proof of work that meets the target
func FindPoW(blockID int, prevHash string, transactions []Transaction, target string) string {
	parts := []string{strconv.Itoa(blockID), prevHash}

	for _, tx := range transactions {
		parts = append(parts, tx.Hash)
	}

	baseStr := strings.Join(parts, "|")
	fullHashBase := FullSHA256(baseStr)

	// Try different PoW values
	for i := 0; ; i++ {
		pow := strconv.Itoa(i)
		hash := CCHash(fullHashBase + pow)

		if hash < target {
			return pow
		}

		// Try with more complex strings if simple numbers don't work
		if i > 100000 {
			pow = fmt.Sprintf("%d_%d", i, time.Now().UnixNano())
			hash = CCHash(fullHashBase + pow)
			if hash < target {
				return pow
			}
		}
	}
}

func ValidateBlock(block *Block, prevBlock *Block, balances *AccountBalances, rsa *RSA) error {
	if len(block.AllTx) == 0 {
		return fmt.Errorf("block has no transaction, should at least have one reward transaction")
	}

	if block.ID != prevBlock.ID+1 {
		return fmt.Errorf("invalid block ID: expected %d, got %d", prevBlock.ID+1, block.ID)
	}

	if expectedBlockHash := ComputeBlockHash(block, prevBlock.Hash); expectedBlockHash != block.Hash {
		return fmt.Errorf(
			"invalid block hash: expected %v, got %v",
			expectedBlockHash,
			block.Hash,
		)
	}

	// Verify PoW meets target
	// block.Hash is computed with CCHash(SHA-256("block_id|previous_block_hash|tx1_hash|tx2_hash|tx3_hash...") + PoW)
	// PoW is set s.t. block.Hash < block.Target (lexicographically)
	if block.Hash >= block.Target {
		return fmt.Errorf("block hash doesn't meet target")
	}

	// Validate each regular transaction
	totalTxFee := int64(0)
	prevTxTime, err := strconv.ParseInt(prevBlock.AllTx[len(prevBlock.AllTx)-1].Time, 10, 64)
	if err != nil {
		return fmt.Errorf(
			"error parsing prev transaction time: %v",
			err,
		)
	}
	for txIdx, tx := range block.AllTx[:max(len(block.AllTx)-1, 0)] {
		if expectedTxHash := ComputeTransactionHash(&tx); expectedTxHash != tx.Hash {
			return fmt.Errorf(
				"invalid transaction hash in transaction %v: expected %v, got %v",
				txIdx,
				expectedTxHash,
				tx.Hash,
			)
		}

		txTime, err := strconv.ParseInt(tx.Time, 10, 64)
		if err != nil {
			return fmt.Errorf(
				"error parsing transaction time in transaction %d: %v",
				txIdx,
				err,
			)
		}
		if txTime <= prevTxTime {
			return fmt.Errorf(
				"non-increasing timestamp in transaction %v",
				txIdx,
			)
		}
		prevTxTime = txTime

		hashInt, err := strconv.ParseInt(tx.Hash, 16, 64)
		if err != nil {
			return fmt.Errorf(
				"error parsing transaction hash in transaction %d: %v",
				txIdx,
				err,
			)
		}
		// In theory each RSA key pair uses different N number, but in
		// this assignment we set the value of n as a constant number
		if !VerifySignature(tx.Sig, hashInt, &RSA{N: rsa.N, E: tx.Send}) {
			return fmt.Errorf(
				"invalid signature in transaction %v",
				txIdx,
			)
		}

		// Check balances: ensure sufficient funds
		if tx.Amt < 0 || tx.Fee < 0 {
			return fmt.Errorf(
				"negative amount or fee in transaction %v",
				txIdx,
			)
		}
		total := tx.Amt + tx.Fee
		senderBal := (*balances)[tx.Send]
		if senderBal < total {
			return fmt.Errorf(
				"insufficient balance in transaction %v: account %v has %v, needs %v",
				txIdx,
				tx.Send,
				senderBal,
				total,
			)
		}
		totalTxFee = totalTxFee + tx.Fee
		(*balances)[tx.Send] = senderBal - total
		(*balances)[tx.Recv] = (*balances)[tx.Recv] + tx.Amt
	}

	// Validate rewarding transaction for the miner
	// Notice: The rewarding transaction DOES NOT include previous
	// transactions' fee to the miner
	rewardTxIdx := len(block.AllTx) - 1
	rewardTx := block.AllTx[rewardTxIdx]

	if rewardTx.Send != 0 {
		return fmt.Errorf(
			"reward transaction %v must not have Send field",
			rewardTxIdx,
		)
	}
	if rewardTx.Sig != 0 {
		return fmt.Errorf(
			"reward transaction %v must not have Sig field",
			rewardTxIdx,
		)
	}
	if rewardTx.Fee != 0 {
		return fmt.Errorf(
			"reward transaction %v must not have Fee field",
			rewardTxIdx,
		)
	}

	reward := rewardTx.Amt + rewardTx.Fee
	expectedReward := GetMiningReward(block.ID)
	if reward != expectedReward {
		return fmt.Errorf(
			"wrong reward in reward transaction %v: expected %v, got %v",
			rewardTxIdx,
			expectedReward,
			reward,
		)
	}
	(*balances)[rewardTx.Recv] = (*balances)[rewardTx.Recv] + reward + totalTxFee

	return nil
}

// ValidateChain validates the entire blockchain
func ValidateChain(chain *[]Block, balances *AccountBalances, rsa *RSA) error {
	prevBlock := *GetGenesisBlock()

	for blockIdx, block := range *chain {
		if err := ValidateBlock(&block, &prevBlock, balances, rsa); err != nil {
			return fmt.Errorf("block %v invalid: %v", blockIdx, err)
		}
		prevBlock = block
	}

	return nil
}

func Mine(req *Request, balances *AccountBalances, rsa *RSA) (*Block, error) {
	// For new transactions that only have the timestamp, recipient and
	// amount provided, your team will be the sender of those transactions.
	// You need to fill in the other required fields to make this
	// transaction valid.
	for txIdx := range req.NewTx {
		tx := &req.NewTx[txIdx]
		if tx.Time != "" && tx.Recv != 0 && tx.Amt != 0 && tx.Send == 0 && tx.Fee == 0 && tx.Hash == "" && tx.Sig == 0 {
			tx.Send = rsa.E
			tx.Hash = ComputeTransactionHash(tx)
			txHashInt, err := strconv.ParseInt(tx.Hash, 16, 64)
			if err != nil {
				return nil, fmt.Errorf(
					"error filling incomplete new transaction %d: %v",
					txIdx,
					err,
				)
			}
			tx.Sig = SignTransaction(txHashInt, rsa)
		}
	}

	var lastBlock Block
	if len(req.Chain) == 0 {
		lastBlock = *GetGenesisBlock()
	} else {
		lastBlock = req.Chain[len(req.Chain)-1]
	}
	lastTx := lastBlock.AllTx[len(lastBlock.AllTx)-1]
	lastTxTime, err := strconv.ParseInt(lastTx.Time, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("error parsing last transaction time: %v", err)
	}

	newBlockID := lastBlock.ID + 1

	rewardTx := Transaction{
		Time: strconv.FormatInt(lastTxTime+BlockTimeNS, 10),
		Recv: rsa.E,
		Amt:  GetMiningReward(newBlockID),
	}
	rewardTx.Hash = ComputeTransactionHash(&rewardTx)
	newAllTx := append(req.NewTx, rewardTx)

	newBlock := Block{
		ID:     newBlockID,
		AllTx:  newAllTx,
		PoW:    FindPoW(newBlockID, lastBlock.Hash, newAllTx, req.NewTarget),
		Target: req.NewTarget,
	}
	newBlock.Hash = ComputeBlockHash(&newBlock, lastBlock.Hash)

	return &newBlock, nil
}

// Handle handles, i.e. validate and process a blockchain request
//
//   - First validates the blockchain in the request
//   - If the blockchain is valid, act as a miner that creates a new block that
//     contains all the new transactions and a reward transaction.
func Handle(req *Request, rsa *RSA) (*Request, error) {
	// Account balances
	balances := AccountBalances{}

	if err := ValidateChain(&req.Chain, &balances, rsa); err != nil {
		return nil, fmt.Errorf("blockchain invalid: %v", err)
	}

	newBlock, err := Mine(req, &balances, rsa)
	if err != nil {
		return nil, fmt.Errorf("error mining: %v", err)
	}
	if err := ValidateBlock(newBlock, &req.Chain[len(req.Chain)-1], &balances, rsa); err != nil {
		return nil, fmt.Errorf("invalid new block: %v", err)
	}
	req.Chain = append(req.Chain, *newBlock)

	return req, nil
}
