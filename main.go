package main

import (
	"ascii-art-output/ascii"
	"fmt"
	"os"
	"strings"
)

func main() {

	/*
		Valid usages:

		go run . --output=<output.txt> "text" banner
	*/

	// Confirm 
	if len(os.Args) != 4 {
		fmt.Println("Usage: go run . [OPTION] [STRING] [BANNER]")
		fmt.Println()
		fmt.Println("EX: go run . --output=<filename.txt> something standard")
		return
	}

	output := os.Args[1]
	input := os.Args[2]
	bannerFile := os.Args[3] + ".txt"

	if !strings.HasPrefix(output, "--output=") {
		fmt.Println("Usage: go run . [OPTION] [STRING]")
		fmt.Println()
		fmt.Println("EX: go run . --output=<filename.txt> something standard")
		return
	}

	// extract the output file name
	outputFile := strings.TrimPrefix(output, "--output=")
	
	// read banner
	bannerLines, err := ascii.ReadBanner(bannerFile)
	if err != nil {
		fmt.Println(err)
		return
	}

	asciiMap := ascii.BuildAsciiMap(bannerLines)

	result := ascii.PrintAscii(input, asciiMap)

	// fmt.Print(result) - NOt needed anymore we are writing to a file

	err = os.WriteFile(outputFile, []byte(result), 0644)
	if err != nil {
		fmt.Println(err)
	}
}
