package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"

	"shadowy/lib"
)

func main() {
	// Parse command line flags
	from := flag.String("from", "http://localhost:8080", "Source node API URL")
	to := flag.String("to", "", "Recipient address (required)")
	amount := flag.String("amount", "", "Amount to send in SHADOW (required)")
	flag.Parse()

	if *to == "" || *amount == "" {
		fmt.Fprintf(os.Stderr, "Usage: send_tx -to <address> -amount <SHADOW> [-from <node-url>]\n")
		fmt.Fprintf(os.Stderr, "\nExample:\n")
		fmt.Fprintf(os.Stderr, "  send_tx -to S123abc... -amount 10.5\n")
		os.Exit(1)
	}

	// Parse amount (convert SHADOW to base units)
	amountFloat, err := strconv.ParseFloat(*amount, 64)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: Invalid amount: %v\n", err)
		os.Exit(1)
	}
	amountBaseUnits := uint64(amountFloat * 100_000_000) // Convert to base units

	// Get our balance first to show before/after
	balanceURL := *from + "/api/balance"
	fmt.Printf("DEBUG: Fetching balance from %s\n", balanceURL)
	resp, err := http.Get(balanceURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: Cannot connect to node at %s: %v\n", *from, err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	fmt.Printf("DEBUG: Balance API HTTP status = %d\n", resp.StatusCode)
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		fmt.Fprintf(os.Stderr, "Error: Failed to get balance: %s\n", string(body))
		os.Exit(1)
	}

	// Read body once
	balanceBody, _ := io.ReadAll(resp.Body)
	fmt.Printf("DEBUG: Balance response body: %s\n", string(balanceBody))

	var balanceResp map[string]interface{}
	if err := json.Unmarshal(balanceBody, &balanceResp); err != nil {
		fmt.Fprintf(os.Stderr, "Error: Failed to parse balance response: %v\n", err)
		os.Exit(1)
	}

	// Extract SHADOW balance
	balances := balanceResp["balances"].(map[string]interface{})
	shadowBalance := uint64(0)
	for tokenID, bal := range balances {
		if tokenID == lib.GetGenesisToken().TokenID {
			shadowBalance = uint64(bal.(float64))
			break
		}
	}

	fromAddr := balanceResp["address"].(string)
	fmt.Printf("Sending transaction:\n")
	fmt.Printf("  From:   %s\n", fromAddr[:40]+"...")
	fmt.Printf("  To:     %s\n", (*to)[:40]+"...")
	fmt.Printf("  Amount: %s SHADOW\n", *amount)
	fmt.Printf("  Balance before: %s SHADOW\n", lib.FormatAmount(shadowBalance))

	if amountBaseUnits > shadowBalance {
		fmt.Fprintf(os.Stderr, "\nError: Insufficient balance (have %s, need %s)\n",
			lib.FormatAmount(shadowBalance), *amount)
		os.Exit(1)
	}

	// Create transaction request
	txReq := map[string]interface{}{
		"to_address": *to,
		"amount":     amountBaseUnits,
		"token":      lib.GetGenesisToken().TokenID,
	}
	txData, _ := json.Marshal(txReq)

	// Submit transaction
	sendURL := *from + "/api/tx/send"
	resp, err = http.Post(sendURL, "application/json", bytes.NewReader(txData))
	if err != nil {
		fmt.Fprintf(os.Stderr, "\nError: Failed to send transaction: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		fmt.Fprintf(os.Stderr, "\nError: Transaction failed (HTTP %d)\n", resp.StatusCode)
		fmt.Fprintf(os.Stderr, "Response body: %s\n", string(body))
		os.Exit(1)
	}

	var txResp map[string]interface{}
	if err := json.Unmarshal(body, &txResp); err != nil {
		fmt.Fprintf(os.Stderr, "\nError: Failed to parse response: %v\n", err)
		fmt.Fprintf(os.Stderr, "Response body: %s\n", string(body))
		os.Exit(1)
	}

	fmt.Printf("\n✓ Transaction submitted successfully!\n")
	if txID, ok := txResp["tx_id"].(string); ok {
		fmt.Printf("  TX ID: %s\n", txID[:32]+"...")
	}

	// Show new balance
	resp, _ = http.Get(balanceURL)
	if resp != nil {
		defer resp.Body.Close()
		var newBalanceResp map[string]interface{}
		if json.NewDecoder(resp.Body).Decode(&newBalanceResp) == nil {
			newBalances := newBalanceResp["balances"].(map[string]interface{})
			newShadowBalance := uint64(0)
			for tokenID, bal := range newBalances {
				if tokenID == lib.GetGenesisToken().TokenID {
					newShadowBalance = uint64(bal.(float64))
					break
				}
			}
			fmt.Printf("  Balance after: %s SHADOW\n", lib.FormatAmount(newShadowBalance))
		}
	}
}
