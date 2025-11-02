package main

import (
	"bytes"
	"encoding/gob"
	"time"
)

type Block struct {
	Nonce         int64
	Timestamp     int64
	Data          []byte
	PrevBlockHash []byte
	Hash          []byte
}

func NewBlock(data string, prevBlockHash []byte) *Block {
	block := &Block{0, time.Now().Unix(), []byte(data), prevBlockHash, []byte{}}

	pow := NewProofOfWork(block)
	nonce, hash := pow.Run()
	block.Hash = hash[:]
	block.Nonce = nonce

	return block
}

func NewGenesisBlock() *Block {
	return NewBlock("Genesis Block", []byte{})
}

func (b *Block) Serialize() []byte {
	var result bytes.Buffer
	enc := gob.NewEncoder(&result)

	if err := enc.Encode(b); err != nil {
		panic(err)
	}

	return result.Bytes()
}

func DeserializeBlock(d []byte) *Block {
	var b Block

	dec := gob.NewDecoder(bytes.NewReader(d))

	if err := dec.Decode(&b); err != nil {
		panic(err)
	}

	return &b
}
