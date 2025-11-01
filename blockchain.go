package main

type Blockchain struct {
	blocks []*Block
}

func (bc *Blockchain) AddBlock(d string) {
	prevBlock := bc.blocks[len(bc.blocks)-1]
	newBlock := NewBlock(d, prevBlock.Hash)
	bc.blocks = append(bc.blocks, newBlock)
}

func NewBlockchain() *Blockchain {
	return &Blockchain{[]*Block{NewGenesisBlock()}}
}
