package main

import (
	"fmt"
	mc "go-mcprotocol/internal/mcprotocol"
)

func main() {
	host := "192.168.100.145"
	port := 5017
	mode := mc.ModeBinary

	client, err := mc.NewClient3E(host, port, mode)
	if err != nil {
		panic(err)
	}

	if err := client.Connect(); err != nil {
		panic(err)
	}
	defer client.Close()

	// Write word
	writeVals := []int16{100, 200, 300, 400, 32765}
	if err := client.Write("W", "100", writeVals); err != nil {
		panic(err)
	}

	// Read word
	words, err := client.Read("W", "100", 10)
	if err != nil {
		panic(err)
	}

	fmt.Println("raw: ", words.Words)

	// write bits
	writeBits := []bool{true, false, true, false, true}
	if err := client.Write("X", "0", writeBits); err != nil {
		panic(err)
	}

	// Read bit
	bits, err := client.Read("X", "0", 10)
	if err != nil {
		panic(err)
	}

	fmt.Println("bits: ", bits.Bits)
}
