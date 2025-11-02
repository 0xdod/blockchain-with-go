package main

func main() {
	bc := new(Blockchain)

	cli := CLI{bc}

	cli.Run()
}
