package cmd

import (
	"os"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var (
	cfgFile     string
	verbose     bool
	projectPath string
)

var rootCmd = &cobra.Command{
	Use:   "dotnet-data-tool",
	Short: "Database migration and seed data manager for .NET",
	Long: `dotnet-data-tool manages database migrations and seed data for .NET EF Core projects.
It supports running migrations, seeding data, generating fake data, and more.`,
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		if verbose {
			color.Cyan("Verbose mode enabled")
		}
	},
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		color.Red("Error: %v", err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "verbose output")
	rootCmd.PersistentFlags().StringVarP(&projectPath, "project", "p", ".", "path to .NET project")
	rootCmd.AddCommand(versionCmd)
	rootCmd.AddCommand(migrateCmd)
	rootCmd.AddCommand(seedCmd)
	rootCmd.AddCommand(fakeCmd)
}
