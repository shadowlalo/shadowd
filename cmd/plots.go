package cmd

import (
	"fmt"
	"shadowy/lib"

	"github.com/spf13/cobra"
)

var (
	plotK       int
	plotDir     string
	plotVerbose bool
)

var plotsCmd = &cobra.Command{
	Use:   "plots",
	Short: "Manage farming plots",
	Long: `Create and manage proof-of-space plots for farming.

Plots are pre-computed data structures that allow you to participate
in the proof-of-space consensus mechanism.`,
}

var plotsCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create new farming plots",
	Long: `Generate new proof-of-space plots for farming.

Each plot is approximately 100MB and contains pre-computed proof data.
Creating plots is a one-time operation - they can be used indefinitely.`,
	Example: `  # Create 10 plots (1GB)
  shadowy plots create --count 10

  # Create 100 plots (10GB) in custom directory
  shadowy plots create --count 100 --dir /mnt/storage/plots

  # Create with verbose output
  shadowy plots create --count 50 --verbose`,
	RunE: runPlotsCreate,
}

var plotsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List available plots",
	Long:  "Show all plots in the configured directories",
	RunE:  runPlotsList,
}

func init() {
	rootCmd.AddCommand(plotsCmd)
	plotsCmd.AddCommand(plotsCreateCmd)
	plotsCmd.AddCommand(plotsListCmd)

	// Flags for plot creation
	plotsCreateCmd.Flags().IntVarP(&plotK, "count", "n", 10, "number of plots to create (each ~100MB)")
	plotsCreateCmd.Flags().StringVarP(&plotDir, "dir", "d", "./plots", "output directory for plots")
	plotsCreateCmd.Flags().BoolVarP(&plotVerbose, "verbose", "v", false, "verbose output during creation")
}

func runPlotsCreate(cmd *cobra.Command, args []string) error {
	// Create plot config
	plotConfig := &lib.CLIConfig{
		PlotMode:    true,
		PlotKValue:  plotK,
		PlotDir:     plotDir,
		PlotVerbose: plotVerbose,
	}

	fmt.Printf("Creating %d plots in %s...\n", plotK, plotDir)
	fmt.Printf("This will take approximately %d minutes\n", plotK/2)

	if err := lib.RunPlotGeneration(plotConfig); err != nil {
		return fmt.Errorf("plot creation failed: %w", err)
	}

	fmt.Printf("✓ Successfully created %d plots\n", plotK)
	fmt.Printf("  Total size: ~%dMB\n", plotK*100)
	fmt.Printf("  Location: %s\n", plotDir)

	return nil
}

func runPlotsList(cmd *cobra.Command, args []string) error {
	// Get plot count
	count := lib.GetPlotCount()

	fmt.Printf("Available plots: %d\n", count)

	if count == 0 {
		fmt.Println("\nNo plots found. Create plots with:")
		fmt.Println("  shadowy plots create --count 10")
	} else {
		fmt.Printf("\nTo use these plots, run a node with:\n")
		fmt.Println("  shadowy node")
	}

	return nil
}
