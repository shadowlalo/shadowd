package lib

import (
	"fmt"
	"os"
)

// RunNode is a wrapper for StartNode to provide a cleaner API
func RunNode(config *CLIConfig) error {
	return StartNode(config)
}

// RunPlotGeneration generates plots based on configuration
func RunPlotGeneration(config *CLIConfig) error {
	if config.PlotKValue <= 0 {
		return fmt.Errorf("plot count must be positive")
	}

	// Generate plots one by one
	for i := 0; i < config.PlotKValue; i++ {
		if config.PlotVerbose {
			fmt.Printf("Generating plot %d/%d...\n", i+1, config.PlotKValue)
		}

		err := GeneratePlot(config.PlotDir, 1000, config.PlotVerbose) // 1000 keys per plot
		if err != nil {
			return fmt.Errorf("failed to generate plot %d: %w", i+1, err)
		}
	}

	return nil
}

// LoadWallet loads a wallet from disk
func LoadWallet(path string, password string) (*WalletData, *KeyPair, error) {
	// Check if file exists
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil, nil, fmt.Errorf("wallet file not found: %s", path)
	}

	// Load wallet data
	return LoadWalletData(path, password)
}
