package cli

import (
	"fmt"

	"github.com/DovCaio/iso-splitter/internal/iso"
	"github.com/spf13/cobra"
)

var inspectCmd = &cobra.Command{
    Use:   "inspect [arquivo.iso]",
    Short: "Display information about an ISO image",
    Args:  cobra.ExactArgs(1),

    RunE: func(cmd *cobra.Command, args []string) error {
        path := args[0]

        image, err := iso.Open(path)
        if err != nil {
            return err
        }

        fmt.Printf("Path: %s\n", image.Path)
        fmt.Printf("Size: %d bytes\n", image.Size)
        fmt.Printf("Volume ID: %s\n", image.VolumeID)
        fmt.Printf("Logical Block Size: %d\n", image.LogicalBlockSize)
        fmt.Printf("Total Blocks: %d\n", image.TotalBlocks)

        return nil
    },
}

func init() {
    rootCmd.AddCommand(inspectCmd)
}