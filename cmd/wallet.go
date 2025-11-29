package cmd

import (
	"fmt"
	"shadowy/lib"
	"strconv"

	"github.com/spf13/cobra"
)

var walletCmd = &cobra.Command{
	Use:   "wallet",
	Short: "Wallet operations (balance, send, info)",
	Long: `Manage your Shadowy wallet.

Operations:
  • info     - Display wallet address and details
  • balance  - Check wallet balance
  • send     - Send SHADOW tokens
  • utxos    - List unspent transaction outputs
  • transactions - View transaction history`,
}

var walletInfoCmd = &cobra.Command{
	Use:   "info",
	Short: "Display wallet information",
	Long:  "Show wallet address, public key, and other details",
	Example: `  # Display default wallet info
  shadowy wallet info

  # Display specific wallet info
  shadowy wallet info --wallet-path ~/my-wallet.json`,
	RunE: runWalletInfo,
}

var walletBalanceCmd = &cobra.Command{
	Use:   "balance",
	Short: "Check wallet balance",
	Long:  "Query the node API for the wallet's current balance",
	Example: `  # Check default wallet balance
  shadowy wallet balance

  # Check specific wallet balance
  shadowy wallet balance --wallet-path ~/my-wallet.json

  # Use custom API port
  shadowy wallet balance --api-port 8080`,
	RunE: runWalletBalance,
}

var walletSendCmd = &cobra.Command{
	Use:   "send <to_address> <amount> [token_id] [fee]",
	Short: "Send tokens to an address",
	Long: `Send SHADOW tokens or custom tokens to another address.

Arguments:
  to_address - Recipient address (S... format)
  amount     - Amount to send (supports decimals)
  token_id   - Token ID (default: "SHADOW")
  fee        - Transaction fee (default: 0)`,
	Example: `  # Send 10 SHADOW
  shadowy wallet send S9a1b2c3d4e5f6... 10

  # Send with custom fee
  shadowy wallet send S9a1b2c3d4e5f6... 10 SHADOW 0.1

  # Send custom token
  shadowy wallet send S9a1b2c3d4e5f6... 100 MYTOKEN`,
	Args: cobra.RangeArgs(2, 4),
	RunE: runWalletSend,
}

var walletUTXOsCmd = &cobra.Command{
	Use:   "utxos",
	Short: "List unspent transaction outputs",
	Long:  "Show all UTXOs (coins) available in the wallet",
	RunE:  runWalletUTXOs,
}

var walletTxCmd = &cobra.Command{
	Use:   "transactions",
	Short: "View transaction history",
	Long:  "Show all transactions involving this wallet",
	RunE:  runWalletTransactions,
}

func init() {
	rootCmd.AddCommand(walletCmd)
	walletCmd.AddCommand(walletInfoCmd)
	walletCmd.AddCommand(walletBalanceCmd)
	walletCmd.AddCommand(walletSendCmd)
	walletCmd.AddCommand(walletUTXOsCmd)
	walletCmd.AddCommand(walletTxCmd)
}

func runWalletInfo(cmd *cobra.Command, args []string) error {
	// Load wallet
	wallet, _, err := lib.LoadWallet(config.WalletPath, config.WalletPassword)
	if err != nil {
		return fmt.Errorf("failed to load wallet: %w", err)
	}

	fmt.Printf("Wallet: %s\n", wallet.Address)
	fmt.Printf("Path: %s\n", config.WalletPath)

	// Show if encrypted
	if wallet.Encrypted {
		fmt.Printf("Encryption: AES-256-GCM (encrypted)\n")
	} else {
		fmt.Printf("Encryption: None (plaintext - not recommended!)\n")
	}

	return nil
}

func runWalletBalance(cmd *cobra.Command, args []string) error {
	// Create wallet config
	walletConfig := &lib.CLIConfig{
		WalletMode:     true,
		WalletCommand:  "balance",
		WalletPath:     config.WalletPath,
		WalletPassword: config.WalletPassword,
		APIPort:        config.APIPort,
	}

	return lib.RunWalletCommand(walletConfig)
}

func runWalletSend(cmd *cobra.Command, args []string) error {
	toAddress := args[0]
	amount := args[1]

	tokenID := "SHADOW"
	if len(args) >= 3 {
		tokenID = args[2]
	}

	fee := "0"
	if len(args) >= 4 {
		fee = args[3]
	}

	// Validate amount is a number
	if _, err := strconv.ParseFloat(amount, 64); err != nil {
		return fmt.Errorf("invalid amount: %w", err)
	}

	// Validate fee is a number
	if _, err := strconv.ParseFloat(fee, 64); err != nil {
		return fmt.Errorf("invalid fee: %w", err)
	}

	// Create wallet config
	walletConfig := &lib.CLIConfig{
		WalletMode:     true,
		WalletCommand:  "send",
		WalletArgs:     []string{toAddress, amount, tokenID, fee},
		WalletPath:     config.WalletPath,
		WalletPassword: config.WalletPassword,
		APIPort:        config.APIPort,
	}

	return lib.RunWalletCommand(walletConfig)
}

func runWalletUTXOs(cmd *cobra.Command, args []string) error {
	walletConfig := &lib.CLIConfig{
		WalletMode:     true,
		WalletCommand:  "utxos",
		WalletPath:     config.WalletPath,
		WalletPassword: config.WalletPassword,
		APIPort:        config.APIPort,
	}

	return lib.RunWalletCommand(walletConfig)
}

func runWalletTransactions(cmd *cobra.Command, args []string) error {
	walletConfig := &lib.CLIConfig{
		WalletMode:     true,
		WalletCommand:  "transactions",
		WalletPath:     config.WalletPath,
		WalletPassword: config.WalletPassword,
		APIPort:        config.APIPort,
	}

	return lib.RunWalletCommand(walletConfig)
}
