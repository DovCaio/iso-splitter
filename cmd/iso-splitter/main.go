package main

import (
	"fmt"
	"os"

	"github.com/DovCaio/iso-splitter/internal/cli"
)

var (
	inputFile  string
	outputDir  string
	chunkSize  int64
)

func main() {
	cmd := cli.NewRootCommand()

	if err := cmd.Execute(); err != nil {
		panic(err)
	}
	
	cmd.Flags().StringVarP(&inputFile, "input", "i", "", "Path to the input ISO file")
	cmd.Flags().StringVarP(&outputDir, "output", "o", "", "Directory to save the split chunks")
	cmd.Flags().Int64VarP(&chunkSize, "size", "s", 0, "Size of each chunk in bytes")

	if err := cmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}