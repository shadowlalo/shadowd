package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	cfgFile string
	config  Config
)

// Config holds global configuration
type Config struct {
	WalletPath     string
	WalletPassword string
	APIPort        int
}

// rootCmd represents the base command
var rootCmd = &cobra.Command{
	Use:   "shadowy",
	Short: "Shadowy - Post-quantum proof-of-space blockchain",
	Long: `🌑 Shadowy Blockchain

A post-quantum secure blockchain using ML-DSA87 (FIPS 204) digital signatures
and proof-of-space consensus.

Features:
  • Post-quantum cryptography (ML-DSA87)
  • Proof-of-space consensus (disk-based mining)
  • Bitcoin RPC compatible
  • 21 million token supply, 20-year emission`,
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	cobra.OnInitialize(initConfig)

	// Global persistent flags (available to all subcommands)
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default: ./shadow.json)")
	rootCmd.PersistentFlags().StringVar(&config.WalletPath, "wallet-path", "", "path to wallet file (default: ~/.sn/default.json)")
	rootCmd.PersistentFlags().StringVar(&config.WalletPassword, "wallet-password", "", "wallet encryption password (or use SHADOWY_WALLET_PASSWORD env)")
	rootCmd.PersistentFlags().IntVar(&config.APIPort, "api-port", 8080, "API/HTTP listen port")

	// Bind to viper for config file support
	viper.BindPFlag("wallet_path", rootCmd.PersistentFlags().Lookup("wallet-path"))
	viper.BindPFlag("wallet_password", rootCmd.PersistentFlags().Lookup("wallet-password"))
	viper.BindPFlag("api_port", rootCmd.PersistentFlags().Lookup("api-port"))
}

// initConfig reads in config file and ENV variables if set
func initConfig() {
	if cfgFile != "" {
		// Use config file from the flag
		viper.SetConfigFile(cfgFile)
	} else {
		// Search for config in current directory
		viper.AddConfigPath(".")
		viper.SetConfigType("json")
		viper.SetConfigName("shadow")
	}

	// Read in environment variables that match
	viper.SetEnvPrefix("SHADOWY")
	viper.AutomaticEnv()

	// If a config file is found, read it in
	if err := viper.ReadInConfig(); err == nil {
		// Silently use config file
	}

	// Override config struct with viper values
	if viper.IsSet("wallet_path") && config.WalletPath == "" {
		config.WalletPath = viper.GetString("wallet_path")
	}
	if viper.IsSet("wallet_password") && config.WalletPassword == "" {
		config.WalletPassword = viper.GetString("wallet_password")
	}

	// Get password from env if not set
	if config.WalletPassword == "" {
		config.WalletPassword = os.Getenv("SHADOWY_WALLET_PASSWORD")
	}

	// Set default wallet path if not specified
	if config.WalletPath == "" {
		home, err := os.UserHomeDir()
		if err == nil {
			config.WalletPath = fmt.Sprintf("%s/.sn/default.json", home)
		} else {
			config.WalletPath = "./wallet.json"
		}
	}
}
