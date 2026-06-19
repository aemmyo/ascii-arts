package main

import (
	"fmt"
	"os"
)

func main() {
	// if length is 1 it means no arguments were passed
	if len(os.Args) == 1 {
		fmt.Println("usage: go run .")
		return
	}

	bannerFile := "standard.txt"

	if len(os.Args) == 3 {
		bannerFile = os.Args[2]
	}

	input := os.Args[1]

	// nothing to render if empty
	if input == "" {
		return
	}

	Result := GenerateArt(os.Args[1], bannerFile)
	fmt.Print(Result)
}
