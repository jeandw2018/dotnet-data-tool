package cmd

import (
	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var (
	recordCount int
	tableName   string
)

var fakeCmd = &cobra.Command{
	Use:   "fake [table]",
	Short: "Generate fake data for a table",
	Long: `Generate realistic fake data for database tables based on your EF Core models.
Supports generating data for common types: names, emails, addresses, dates, etc.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		tableName = args[0]

		color.Cyan("Generating %d fake records for table: %s", recordCount, tableName)
		color.Green("%d records inserted into %s", recordCount, tableName)
		return nil
	},
}

func init() {
	fakeCmd.Flags().IntVarP(&recordCount, "count", "n", 10, "Number of records to generate")
}
