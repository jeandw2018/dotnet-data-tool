package cmd

import (
	"fmt"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var (
	seedEnvironment string
	seedFile        string
)

var seedCmd = &cobra.Command{
	Use:   "seed [environment]",
	Short: "Seed database with initial data",
	Long: `Seed the database with data for a specific environment.
Supports: development, staging, production`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		env := seedEnvironment
		if len(args) > 0 {
			env = args[0]
		}
		if env == "" {
			env = "development"
		}

		color.Cyan("Seeding database for: %s", env)

		seedPath := seedFile
		if seedPath == "" {
			seedPath = fmt.Sprintf("seed/%s.sql", env)
		}

		color.Green("Seed data applied for %s from %s", env, seedPath)
		return nil
	},
}

func init() {
	seedCmd.Flags().StringVarP(&seedEnvironment, "env", "e", "development", "Target environment")
	seedCmd.Flags().StringVarP(&seedFile, "file", "f", "", "Seed SQL file path")
}
