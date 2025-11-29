package lib

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
)

// RunWalletCommand executes wallet CLI commands
func RunWalletCommand(config *CLIConfig) error {
	// Load wallet
	wallet, _, err := LoadWalletData(config.WalletPath, config.WalletPassword)
	if err != nil {
		return fmt.Errorf("failed to load wallet from %s: %w", config.WalletPath, err)
	}

	// Construct API base URL
	apiURL := fmt.Sprintf("http://localhost:%d/api", config.APIPort)

	switch config.WalletCommand {
	case "info":
		return walletInfo(wallet)
	case "balance":
		return walletBalance(wallet, apiURL)
	case "send":
		return walletSend(wallet, apiURL, config.WalletArgs)
	case "mint-token":
		return walletMintToken(wallet, apiURL, config.WalletArgs)
	default:
		return fmt.Errorf("unknown wallet command: %s (available: info, balance, send, mint-token)", config.WalletCommand)
	}
}

// walletInfo displays wallet information
func walletInfo(wallet *WalletData) error {
	fmt.Printf("💼 Wallet Information\n")
	fmt.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
	fmt.Printf("Address: %s\n", wallet.Address)
	fmt.Printf("Version: %d\n", wallet.Version)
	if wallet.Version == 2 {
		fmt.Printf("Encryption: AES-256-GCM (encrypted)\n")
	} else {
		fmt.Printf("Encryption: None (plaintext v1 wallet)\n")
	}
	fmt.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
	return nil
}

// walletBalance fetches and displays wallet balance
func walletBalance(wallet *WalletData, apiURL string) error {
	resp, err := http.Get(fmt.Sprintf("%s/balance?address=%s", apiURL, wallet.Address))
	if err != nil {
		return fmt.Errorf("failed to fetch balance: %w (is the node running on API port?)", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("API error: %s", string(body))
	}

	var balanceResp map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&balanceResp); err != nil {
		return fmt.Errorf("failed to decode response: %w", err)
	}

	fmt.Printf("💰 Balance for %s\n", wallet.Address[:20]+"...")
	fmt.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")

	balances, ok := balanceResp["balances"].(map[string]interface{})
	if !ok {
		fmt.Printf("No balances found\n")
		return nil
	}

	for tokenID, balance := range balances {
		// Try to get token info for prettier display
		tokenName := tokenID[:16] + "..."
		if tokenID == GetGenesisToken().TokenID {
			tokenName = "SHADOW (native)"
		}
		fmt.Printf("%-30s %v\n", tokenName, balance)
	}
	fmt.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
	return nil
}

// walletSend sends tokens to an address
func walletSend(wallet *WalletData, apiURL string, args []string) error {
	if len(args) < 3 {
		return fmt.Errorf("usage: wallet send <to_address> <amount> <token_id> [fee]")
	}

	toAddress := args[0]
	amount, err := strconv.ParseUint(args[1], 10, 64)
	if err != nil {
		return fmt.Errorf("invalid amount: %w", err)
	}

	tokenID := args[2]
	// Allow "shadow" as shorthand for genesis token
	if strings.ToLower(tokenID) == "shadow" {
		tokenID = GetGenesisToken().TokenID
	}

	fee := uint64(0)
	if len(args) > 3 {
		fee, err = strconv.ParseUint(args[3], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid fee: %w", err)
		}
	}

	// Create request body
	reqBody := map[string]interface{}{
		"to_address": toAddress,
		"amount":     amount,
		"token_id":   tokenID,
	}
	if fee > 0 {
		reqBody["fee"] = fee
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	// Send request
	resp, err := http.Post(
		fmt.Sprintf("%s/transactions/send", apiURL),
		"application/json",
		strings.NewReader(string(jsonData)),
	)
	if err != nil {
		return fmt.Errorf("failed to send transaction: %w (is the node running?)", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("transaction failed: %s", string(body))
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return fmt.Errorf("failed to decode response: %w", err)
	}

	fmt.Printf("✅ Transaction sent successfully!\n")
	fmt.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
	fmt.Printf("TX ID: %v\n", result["tx_id"])
	fmt.Printf("To: %s\n", toAddress)
	fmt.Printf("Amount: %d\n", amount)
	fmt.Printf("Token: %s\n", tokenID[:16]+"...")
	fmt.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
	return nil
}

// walletMintToken mints a new token
func walletMintToken(wallet *WalletData, apiURL string, args []string) error {
	if len(args) < 4 {
		return fmt.Errorf("usage: wallet mint-token <ticker> <description> <max_mint> <max_decimals>")
	}

	ticker := args[0]
	description := args[1]
	maxMint, err := strconv.ParseUint(args[2], 10, 64)
	if err != nil {
		return fmt.Errorf("invalid max_mint: %w", err)
	}
	maxDecimals, err := strconv.ParseUint(args[3], 10, 8)
	if err != nil {
		return fmt.Errorf("invalid max_decimals: %w", err)
	}

	// Create request body
	reqBody := map[string]interface{}{
		"ticker":       ticker,
		"description":  description,
		"max_mint":     maxMint,
		"max_decimals": uint8(maxDecimals),
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	// Send request
	resp, err := http.Post(
		fmt.Sprintf("%s/token/mint", apiURL),
		"application/json",
		strings.NewReader(string(jsonData)),
	)
	if err != nil {
		return fmt.Errorf("failed to mint token: %w (is the node running?)", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("mint failed: %s", string(body))
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return fmt.Errorf("failed to decode response: %w", err)
	}

	fmt.Printf("✅ Token minted successfully!\n")
	fmt.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
	fmt.Printf("Ticker: %s\n", ticker)
	fmt.Printf("Token ID: %v\n", result["token_id"])
	fmt.Printf("Max Mint: %d\n", maxMint)
	fmt.Printf("Decimals: %d\n", maxDecimals)
	fmt.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n")
	return nil
}
