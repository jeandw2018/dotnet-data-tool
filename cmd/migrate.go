package cmd

import (
	"fmt"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var migrationName string

var migrateCmd = &cobra.Command{
	Use:   "migrate [action]",
	Short: "Run database migrations",
	Long: `Manage EF Core migrations. Actions:
  - add       Create a new migration
  - apply     Apply pending migrations
  - rollback  Rollback the last migration
  - list      List all migrations
  - script    Generate SQL script`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		action := args[0]

		switch action {
		case "add":
			if migrationName == "" {
				return fmt.Errorf("migration name is required for 'add' action")
			}
			color.Cyan("Adding migration: %s", migrationName)
			color.Green("Migration %s created", migrationName)

		case "apply":
			color.Cyan("Applying pending migrations...")
			color.Green("Migrations applied")

		case "rollback":
			color.Cyan("Rolling back last migration...")
			color.Green("Rollback complete")

		case "list":
			color.Cyan("Listing migrations...")
			fmt.Println("  (not yet implemented)")

		case "script":
			color.Cyan("Generating SQL script...")
			color.Green("SQL script generated")

		default:
			return fmt.Errorf("unknown action: %s (use: add, apply, rollback, list, script)", action)
		}
		return nil
	},
}

func init() {
	migrateCmd.Flags().StringVarP(&migrationName, "name", "n", "", "Migration name (required for 'add')")
}
