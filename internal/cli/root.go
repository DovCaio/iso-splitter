package cli

import "github.com/spf13/cobra"




func NewRootCommand() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "iso-splitter",
		Short: "A PS2 ISO splitter for Open PS2 Loader",
		Long:  "A command-line utility to split and manage PlayStation 2 ISO files for Open PS2 Loader.",
	}

	return rootCmd
}