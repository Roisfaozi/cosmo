package main

import (
	"github.com/Roisfaozi/cosmo/cmd"
	_ "github.com/joho/godotenv/autoload"
	"github.com/spf13/cobra"
	"log"
	"os"
)

func main() {
	rootCmd := &cobra.Command{Use: "cosmo"}

	rootCmd.AddCommand(cmd.RenameCommand())
	rootCmd.AddCommand(cmd.UpdateMetadataCommand())
	rootCmd.AddCommand(cmd.GenerateMetadataCommand())

	if err := rootCmd.Execute(); err != nil {
		log.Fatalf("Error executing command: %v", err)
		os.Exit(1)
	}
}
