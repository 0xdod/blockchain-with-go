package main

import (
	"errors"

	"github.com/boltdb/bolt"
)

const (
	dbFile       = "blockchain.db"
	blocksBucket = "blocks"
	chainTipKey  = "l"
)

type Blockchain struct {
	tip []byte
	db  *bolt.DB
}

func (bc *Blockchain) AddBlock(d string) {
	var lastHash []byte

	if err := bc.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(blocksBucket))
		lastHash = b.Get([]byte(chainTipKey))

		return nil
	}); err != nil {
		panic(err)
	}

	newBlock := NewBlock(d, lastHash)

	if err := bc.db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(blocksBucket))
		if err := b.Put(newBlock.Hash, newBlock.Serialize()); err != nil {
			return err
		}
		if err := b.Put([]byte(chainTipKey), newBlock.Hash); err != nil {
			return err
		}
		bc.tip = newBlock.Hash

		return nil
	}); err != nil {
		panic(err)
	}

}

func (bc *Blockchain) Load() error {
	var tip []byte
	db, err := bolt.Open(dbFile, 0600, nil)

	if err != nil {
		return err
	}

	if err = db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(blocksBucket))

		if b == nil {
			genesis := NewGenesisBlock()
			if b, err = tx.CreateBucket([]byte(blocksBucket)); err != nil {
				return err
			}

			if err = b.Put(genesis.Hash, genesis.Serialize()); err != nil {
				return err
			}
			if err = b.Put([]byte(chainTipKey), genesis.Hash); err != nil {
				return err
			}

			tip = genesis.Hash

			return nil
		}

		tip = b.Get([]byte(chainTipKey))

		if tip == nil {
			return errors.New("No tip found in database")
		}

		return nil
	}); err != nil {
		return err
	}

	*bc = Blockchain{tip, db}

	return nil
}

type BlockchainIterator struct {
	currentHash []byte
	db          *bolt.DB
}

func (bc *Blockchain) Iterator() *BlockchainIterator {
	return &BlockchainIterator{bc.tip, bc.db}
}

func (bci *BlockchainIterator) Next() *Block {
	var block *Block

	if err := bci.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(blocksBucket))

		encodedBlock := b.Get(bci.currentHash)
		block = DeserializeBlock(encodedBlock)

		return nil
	}); err != nil {
		panic(err)
	}

	bci.currentHash = block.PrevBlockHash

	return block
}
