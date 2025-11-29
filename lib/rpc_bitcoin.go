package lib

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// BitcoinRPCHandler provides bitcoind-compatible JSON-RPC interface
type BitcoinRPCHandler struct {
	node *P2PBlockchainNode
}

// JSONRPCRequest represents a JSON-RPC 2.0 request
type JSONRPCRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
	ID      interface{}     `json:"id"`
}

// JSONRPCResponse represents a JSON-RPC 2.0 response
type JSONRPCResponse struct {
	JSONRPC string      `json:"jsonrpc"`
	Result  interface{} `json:"result,omitempty"`
	Error   *RPCError   `json:"error,omitempty"`
	ID      interface{} `json:"id"`
}

// RPCError represents a JSON-RPC error
type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// NewBitcoinRPCHandler creates a new Bitcoin RPC handler
func NewBitcoinRPCHandler(node *P2PBlockchainNode) *BitcoinRPCHandler {
	return &BitcoinRPCHandler{node: node}
}

// HandleJSONRPC processes JSON-RPC 2.0 requests
func (h *BitcoinRPCHandler) HandleJSONRPC(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req JSONRPCRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, nil, -32700, "Parse error")
		return
	}

	// Log RPC call with redaction for sensitive methods
	timestamp := time.Now().Format("15:04:05.000")

	// Redact parameters for sensitive methods that could expose wallet data
	sensitiveMethods := map[string]bool{
		"sendtoaddress":         true, // Exposes addresses and amounts
		"sendmany":              true, // Exposes addresses and amounts
		"sendrawtransaction":    true, // Exposes transaction data
		"importprivkey":         true, // CRITICAL: exposes private keys
		"dumpprivkey":           true, // CRITICAL: exposes private keys
		"signrawtransaction":    true, // May expose keys
		"signmessage":           true, // May expose keys
		"getaddressinfo":        true, // Exposes wallet addresses
		"listunspent":           true, // Exposes UTXOs and amounts
		"getnewaddress":         true, // Exposes addresses
		"getbalance":            true, // Exposes balance
		"listtransactions":      true, // Exposes transaction history
		"listreceivedbyaddress": true, // Exposes addresses and amounts
		"gettransaction":        true, // Exposes transaction details
	}

	var paramsStr string
	if sensitiveMethods[req.Method] {
		paramsStr = "<REDACTED>"
	} else {
		paramsStr = string(req.Params)
		if len(paramsStr) > 200 {
			paramsStr = paramsStr[:200] + "..."
		}
	}

	fmt.Printf("[%s] [Bitcoin RPC] %s(%s) id=%v\n", timestamp, req.Method, paramsStr, req.ID)

	// Route to appropriate handler
	h.routeMethod(w, &req)
}

// routeMethod routes RPC calls to stub implementations
func (h *BitcoinRPCHandler) routeMethod(w http.ResponseWriter, req *JSONRPCRequest) {
	switch req.Method {
	// === Blockchain queries ===
	case "getblockchaininfo":
		h.stubGetBlockchainInfo(w, req)
	case "getblockcount":
		h.stubGetBlockCount(w, req)
	case "getbestblockhash":
		h.stubGetBestBlockHash(w, req)
	case "getblockhash":
		h.stubGetBlockHash(w, req)
	case "getblock":
		h.stubGetBlock(w, req)
	case "getblockheader":
		h.stubGetBlockHeader(w, req)
	case "getchaintips":
		h.stubGetChainTips(w, req)
	case "getdifficulty":
		h.stubGetDifficulty(w, req)
	case "getblockstats":
		h.stubGetBlockStats(w, req)
	case "getchaintxstats":
		h.stubGetChainTxStats(w, req)

	// === Transaction queries ===
	case "getrawtransaction":
		h.stubGetRawTransaction(w, req)
	case "gettransaction":
		h.stubGetTransaction(w, req)
	case "decoderawtransaction":
		h.stubDecodeRawTransaction(w, req)
	case "sendrawtransaction":
		h.stubSendRawTransaction(w, req)
	case "gettxout":
		h.stubGetTxOut(w, req)
	case "gettxoutsetinfo":
		h.stubGetTxOutSetInfo(w, req)

	// === Wallet operations ===
	case "listwallets":
		h.stubListWallets(w, req)
	case "loadwallet":
		h.stubLoadWallet(w, req)
	case "createwallet":
		h.stubCreateWallet(w, req)
	case "getwalletinfo":
		h.stubGetWalletInfo(w, req)
	case "getbalance":
		h.stubGetBalance(w, req)
	case "getnewaddress":
		h.stubGetNewAddress(w, req)
	case "getaddressinfo":
		h.stubGetAddressInfo(w, req)
	case "listunspent":
		h.stubListUnspent(w, req)
	case "sendtoaddress":
		h.stubSendToAddress(w, req)
	case "sendmany":
		h.stubSendMany(w, req)
	case "signrawtransactionwithwallet":
		h.stubSignRawTransactionWithWallet(w, req)
	case "listtransactions":
		h.stubListTransactions(w, req)
	case "listsinceblock":
		h.stubListSinceBlock(w, req)
	case "listreceivedbyaddress":
		h.stubListReceivedByAddress(w, req)
	case "listaccounts":
		h.stubListAccounts(w, req)

	// === Mempool ===
	case "getrawmempool":
		h.stubGetRawMempool(w, req)
	case "getmempoolinfo":
		h.stubGetMempoolInfo(w, req)
	case "getmempoolentry":
		h.stubGetMempoolEntry(w, req)

	// === Network ===
	case "getnetworkinfo":
		h.stubGetNetworkInfo(w, req)
	case "getpeerinfo":
		h.stubGetPeerInfo(w, req)
	case "getconnectioncount":
		h.stubGetConnectionCount(w, req)
	case "ping":
		h.stubPing(w, req)
	case "getnettotals":
		h.stubGetNetTotals(w, req)

	// === Mining (for compatibility) ===
	case "getmininginfo":
		h.stubGetMiningInfo(w, req)
	case "getblocktemplate":
		h.stubGetBlockTemplate(w, req)
	case "submitblock":
		h.stubSubmitBlock(w, req)

	// === Utility ===
	case "estimatesmartfee":
		h.stubEstimateSmartFee(w, req)
	case "validateaddress":
		h.stubValidateAddress(w, req)
	case "verifymessage":
		h.stubVerifyMessage(w, req)
	case "getmemoryinfo":
		h.stubGetMemoryInfo(w, req)

	// === Server control ===
	case "stop":
		h.stubStop(w, req)
	case "uptime":
		h.stubUptime(w, req)
	case "help":
		h.stubHelp(w, req)

	default:
		fmt.Printf("[Bitcoin RPC] ⚠️  Unknown method: %s\n", req.Method)
		h.respondError(w, req.ID, -32601, fmt.Sprintf("Method not found: %s", req.Method))
	}
}

// === Blockchain query implementations ===

func (h *BitcoinRPCHandler) stubGetBlockchainInfo(w http.ResponseWriter, req *JSONRPCRequest) {
	height := h.node.Chain.GetHeight()

	// Handle empty chain
	if height == 0 {
		info := map[string]interface{}{
			"chain":         "main",
			"blocks":        0,
			"headers":       0,
			"bestblockhash": "",
			"difficulty":    1.0,
			"mediantime":    time.Now().Unix(),
			"chainwork":     "0000000000000000000000000000000000000000000000000000000000000000",
			"pruned":        false,
			"softforks":     map[string]interface{}{},
			"warnings":      "Chain is empty (no blocks yet)",
		}
		h.respond(w, req.ID, info)
		return
	}

	// GetHeight returns length, so latest block is at height-1
	bestBlock := h.node.Chain.GetBlock(height - 1)
	if bestBlock == nil {
		// Shouldn't happen, but handle gracefully
		info := map[string]interface{}{
			"chain":         "main",
			"blocks":        height,
			"headers":       height,
			"bestblockhash": "",
			"difficulty":    1.0,
			"mediantime":    time.Now().Unix(),
			"chainwork":     fmt.Sprintf("%064x", height),
			"pruned":        false,
			"softforks":     map[string]interface{}{},
			"warnings":      "Unable to fetch latest block",
		}
		h.respond(w, req.ID, info)
		return
	}

	info := map[string]interface{}{
		"chain":         "main",
		"blocks":        height,
		"headers":       height,
		"bestblockhash": bestBlock.Hash,
		"difficulty":    1.0, // Proof-of-space doesn't use PoW difficulty
		"mediantime":    bestBlock.Timestamp,
		"chainwork":     fmt.Sprintf("%064x", height), // Fake chainwork
		"pruned":        false,
		"softforks":     map[string]interface{}{},
		"warnings":      "",
	}

	h.respond(w, req.ID, info)
}

func (h *BitcoinRPCHandler) stubGetBlockCount(w http.ResponseWriter, req *JSONRPCRequest) {
	height := h.node.Chain.GetHeight()
	// GetHeight returns length (count), which is what getblockcount expects
	// But the latest block index is height-1
	h.respond(w, req.ID, height)
}

func (h *BitcoinRPCHandler) stubGetBestBlockHash(w http.ResponseWriter, req *JSONRPCRequest) {
	height := h.node.Chain.GetHeight()

	// If chain is empty (height 0 and no genesis), return empty string
	if height == 0 {
		h.respond(w, req.ID, "")
		return
	}

	// GetHeight returns length, so latest block is at height-1
	block := h.node.Chain.GetBlock(height - 1)
	if block == nil {
		h.respond(w, req.ID, "")
		return
	}
	h.respond(w, req.ID, block.Hash)
}

func (h *BitcoinRPCHandler) stubGetBlockHash(w http.ResponseWriter, req *JSONRPCRequest) {
	// Parse params: [height]
	var params []interface{}
	if err := json.Unmarshal(req.Params, &params); err != nil || len(params) < 1 {
		h.respondError(w, req.ID, -1, "Invalid params: expected [height]")
		return
	}

	// Height can be int or float64 from JSON
	var height uint64
	switch v := params[0].(type) {
	case float64:
		height = uint64(v)
	case int:
		height = uint64(v)
	default:
		h.respondError(w, req.ID, -1, "Invalid height type")
		return
	}

	block := h.node.Chain.GetBlock(height)
	if block == nil {
		h.respondError(w, req.ID, -5, fmt.Sprintf("Block height out of range: %d", height))
		return
	}

	h.respond(w, req.ID, block.Hash)
}

func (h *BitcoinRPCHandler) stubGetBlock(w http.ResponseWriter, req *JSONRPCRequest) {
	// Parse params: [blockhash, verbosity]
	// verbosity: 0=hex, 1=json, 2=json with tx details
	var params []interface{}
	if err := json.Unmarshal(req.Params, &params); err != nil || len(params) < 1 {
		h.respondError(w, req.ID, -1, "Invalid params: expected [blockhash, verbosity?]")
		return
	}

	blockHash, ok := params[0].(string)
	if !ok {
		h.respondError(w, req.ID, -1, "Invalid blockhash type")
		return
	}

	verbosity := 1 // Default to JSON
	if len(params) > 1 {
		if v, ok := params[1].(float64); ok {
			verbosity = int(v)
		}
	}

	// Find block by hash (linear scan, TODO: add hash index)
	var block *Block
	currentHeight := h.node.Chain.GetHeight()

	// Handle empty chain
	if currentHeight == 0 {
		h.respondError(w, req.ID, -5, "Block not found")
		return
	}

	// Scan from newest to oldest (most queries are for recent blocks)
	// GetHeight returns length, so scan from height-1 down to 0
	for i := currentHeight - 1; i < currentHeight; i-- {
		b := h.node.Chain.GetBlock(i)
		if b != nil && b.Hash == blockHash {
			block = b
			break
		}
		if i == 0 {
			break
		}
	}

	if block == nil {
		h.respondError(w, req.ID, -5, "Block not found")
		return
	}

	if verbosity == 0 {
		// Return hex-encoded block (we'll fake this)
		h.respond(w, req.ID, fmt.Sprintf("%x", blockHash))
		return
	}

	// Build transaction ID list (transactions are already stored as strings)
	txIDs := block.Transactions
	if txIDs == nil {
		txIDs = []string{}
	}

	// Return JSON
	blockInfo := map[string]interface{}{
		"hash":              block.Hash,
		"confirmations":     currentHeight - block.Index + 1,
		"height":            block.Index,
		"version":           1,
		"merkleroot":        block.Hash[:min(len(block.Hash), 64)], // Use block hash prefix as fake merkle root
		"time":              block.Timestamp,
		"mediantime":        block.Timestamp,
		"nonce":             0,
		"bits":              "00000000",
		"difficulty":        1.0,
		"chainwork":         fmt.Sprintf("%064x", block.Index),
		"nTx":               len(txIDs),
		"previousblockhash": block.PreviousHash,
		"tx":                txIDs,
	}

	h.respond(w, req.ID, blockInfo)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func (h *BitcoinRPCHandler) stubGetBlockHeader(w http.ResponseWriter, req *JSONRPCRequest) {
	// Parse params: [blockhash, verbose]
	var params []interface{}
	if err := json.Unmarshal(req.Params, &params); err != nil || len(params) < 1 {
		h.respondError(w, req.ID, -1, "Invalid params: expected [blockhash, verbose?]")
		return
	}

	blockHash, ok := params[0].(string)
	if !ok {
		h.respondError(w, req.ID, -1, "Invalid blockhash type")
		return
	}

	verbose := true // Default to JSON
	if len(params) > 1 {
		if v, ok := params[1].(bool); ok {
			verbose = v
		}
	}

	// Handle empty string - return latest block header
	var block *Block
	if blockHash == "" {
		height := h.node.Chain.GetHeight()
		if height == 0 {
			h.respondError(w, req.ID, -5, "No blocks in chain")
			return
		}
		// GetHeight returns length, so latest block is at height-1
		block = h.node.Chain.GetBlock(height - 1)
		if block == nil {
			h.respondError(w, req.ID, -5, "No blocks in chain")
			return
		}
		blockHash = block.Hash
	} else {
		// Find block by hash (reuse same logic as getblock)
		currentHeight := h.node.Chain.GetHeight()

		// Handle empty chain
		if currentHeight == 0 {
			genesis := h.node.Chain.GetBlock(0)
			if genesis == nil || genesis.Hash != blockHash {
				h.respondError(w, req.ID, -5, "Block not found")
				return
			}
			block = genesis
		} else {
			// Scan from newest to oldest
			for i := currentHeight; i <= currentHeight; i-- {
				b := h.node.Chain.GetBlock(i)
				if b != nil && b.Hash == blockHash {
					block = b
					break
				}
				if i == 0 {
					break
				}
			}
		}

		if block == nil {
			h.respondError(w, req.ID, -5, "Block not found")
			return
		}
	}

	// Get current height for confirmations
	currentHeight := h.node.Chain.GetHeight()

	if !verbose {
		// Return hex-encoded header
		h.respond(w, req.ID, fmt.Sprintf("%x", blockHash))
		return
	}

	// Return JSON header
	header := map[string]interface{}{
		"hash":              block.Hash,
		"confirmations":     currentHeight - block.Index + 1,
		"height":            block.Index,
		"version":           1,
		"merkleroot":        block.Hash[:min(len(block.Hash), 64)],
		"time":              block.Timestamp,
		"mediantime":        block.Timestamp,
		"nonce":             0,
		"bits":              "00000000",
		"difficulty":        1.0,
		"chainwork":         fmt.Sprintf("%064x", block.Index),
		"previousblockhash": block.PreviousHash,
	}

	h.respond(w, req.ID, header)
}

func (h *BitcoinRPCHandler) stubGetChainTips(w http.ResponseWriter, req *JSONRPCRequest) {
	height := h.node.Chain.GetHeight()

	// Handle empty chain
	if height == 0 {
		h.respond(w, req.ID, []map[string]interface{}{})
		return
	}

	// GetHeight returns length, so latest block is at height-1
	block := h.node.Chain.GetBlock(height - 1)
	if block == nil {
		h.respond(w, req.ID, []map[string]interface{}{})
		return
	}

	tips := []map[string]interface{}{
		{
			"height":    height - 1, // Report the actual block index, not length
			"hash":      block.Hash,
			"branchlen": 0,
			"status":    "active",
		},
	}

	h.respond(w, req.ID, tips)
}

func (h *BitcoinRPCHandler) stubGetDifficulty(w http.ResponseWriter, req *JSONRPCRequest) {
	// Proof-of-space doesn't use PoW difficulty, return 1.0
	h.respond(w, req.ID, 1.0)
}

func (h *BitcoinRPCHandler) stubGetBlockStats(w http.ResponseWriter, req *JSONRPCRequest) {
	// Parse params: [hash_or_height, stats]
	var params []interface{}
	if err := json.Unmarshal(req.Params, &params); err != nil || len(params) < 1 {
		h.respondError(w, req.ID, -1, "Invalid params: expected [hash_or_height, stats?]")
		return
	}

	// Get the block
	var block *Block
	switch v := params[0].(type) {
	case float64:
		block = h.node.Chain.GetBlock(uint64(v))
	case string:
		// Would need to look up by hash, skip for now
		h.respondError(w, req.ID, -1, "Block lookup by hash not yet implemented")
		return
	default:
		h.respondError(w, req.ID, -1, "Invalid height/hash type")
		return
	}

	if block == nil {
		h.respondError(w, req.ID, -5, "Block not found")
		return
	}

	// Return basic stats
	stats := map[string]interface{}{
		"avgfee":        0,
		"avgfeerate":    0,
		"avgtxsize":     0,
		"blockhash":     block.Hash,
		"height":        block.Index,
		"ins":           0,
		"maxfee":        0,
		"maxfeerate":    0,
		"maxtxsize":     0,
		"medianfee":     0,
		"medianfeerate": 0,
		"mediantxsize":  0,
		"minfee":        0,
		"minfeerate":    0,
		"mintxsize":     0,
		"outs":          0,
		"subsidy":       int64(5000000000), // 50 SHADOW per block (explicit int64 for 32-bit builds)
		"time":          block.Timestamp,
		"total_out":     0,
		"total_size":    0,
		"totalfee":      0,
		"txs":           len(block.Transactions),
		"utxo_increase": 0,
		"utxo_size_inc": 0,
	}

	h.respond(w, req.ID, stats)
}

func (h *BitcoinRPCHandler) stubGetChainTxStats(w http.ResponseWriter, req *JSONRPCRequest) {
	height := h.node.Chain.GetHeight()
	block := h.node.Chain.GetBlock(height)

	if block == nil {
		stats := map[string]interface{}{
			"time":                      time.Now().Unix(),
			"txcount":                   0,
			"window_final_block_hash":   "",
			"window_final_block_height": 0,
			"window_block_count":        0,
			"window_tx_count":           0,
			"window_interval":           0,
			"txrate":                    0.0,
		}
		h.respond(w, req.ID, stats)
		return
	}

	// Calculate stats for last 1000 blocks or total chain
	windowSize := uint64(1000)
	if height < windowSize {
		windowSize = height + 1
	}

	totalTxs := 0
	startHeight := height - windowSize + 1
	if startHeight > height {
		startHeight = 0
	}

	firstBlock := h.node.Chain.GetBlock(startHeight)
	timespan := block.Timestamp - firstBlock.Timestamp
	if timespan == 0 {
		timespan = 1
	}

	for i := startHeight; i <= height; i++ {
		b := h.node.Chain.GetBlock(i)
		if b != nil {
			totalTxs += len(b.Transactions)
		}
	}

	stats := map[string]interface{}{
		"time":                      block.Timestamp,
		"txcount":                   totalTxs,
		"window_final_block_hash":   block.Hash,
		"window_final_block_height": height,
		"window_block_count":        windowSize,
		"window_tx_count":           totalTxs,
		"window_interval":           timespan,
		"txrate":                    float64(totalTxs) / float64(timespan),
	}

	h.respond(w, req.ID, stats)
}

// === Transaction query implementations ===

func (h *BitcoinRPCHandler) stubGetRawTransaction(w http.ResponseWriter, req *JSONRPCRequest) {
	// Parse params: [txid, verbose, blockhash]
	var params []interface{}
	if err := json.Unmarshal(req.Params, &params); err != nil || len(params) < 1 {
		h.respondError(w, req.ID, -1, "Invalid params: expected [txid, verbose?, blockhash?]")
		return
	}

	txID, ok := params[0].(string)
	if !ok {
		h.respondError(w, req.ID, -1, "Invalid txid type")
		return
	}

	verbose := false
	if len(params) > 1 {
		if v, ok := params[1].(bool); ok {
			verbose = v
		} else if v, ok := params[1].(float64); ok {
			verbose = v != 0
		}
	}

	// Get transaction from UTXO store
	utxoStore := h.node.Chain.GetUTXOStore()
	tx, err := utxoStore.GetTransaction(txID)
	if err != nil || tx == nil {
		h.respondError(w, req.ID, -5, "No such mempool or blockchain transaction")
		return
	}

	if !verbose {
		// Return hex-encoded transaction (fake it)
		h.respond(w, req.ID, fmt.Sprintf("%x", txID))
		return
	}

	// Return verbose JSON
	txInfo := h.buildTransactionInfo(tx, txID)
	h.respond(w, req.ID, txInfo)
}

func (h *BitcoinRPCHandler) stubGetTransaction(w http.ResponseWriter, req *JSONRPCRequest) {
	// Similar to getrawtransaction but wallet-specific
	var params []interface{}
	if err := json.Unmarshal(req.Params, &params); err != nil || len(params) < 1 {
		h.respondError(w, req.ID, -1, "Invalid params: expected [txid, include_watchonly?]")
		return
	}

	txID, ok := params[0].(string)
	if !ok {
		h.respondError(w, req.ID, -1, "Invalid txid type")
		return
	}

	// Get transaction
	utxoStore := h.node.Chain.GetUTXOStore()
	tx, err := utxoStore.GetTransaction(txID)
	if err != nil || tx == nil {
		h.respondError(w, req.ID, -5, "Invalid or non-wallet transaction id")
		return
	}

	// Build wallet transaction info
	txInfo := h.buildTransactionInfo(tx, txID)
	h.respond(w, req.ID, txInfo)
}

func (h *BitcoinRPCHandler) stubDecodeRawTransaction(w http.ResponseWriter, req *JSONRPCRequest) {
	// Would decode a hex transaction string
	h.respondError(w, req.ID, -1, "decoderawtransaction not needed - use getrawtransaction with verbose=true")
}

func (h *BitcoinRPCHandler) stubSendRawTransaction(w http.ResponseWriter, req *JSONRPCRequest) {
	// Would broadcast a signed transaction
	h.respondError(w, req.ID, -1, "sendrawtransaction not implemented - use /api/tx/submit endpoint")
}

func (h *BitcoinRPCHandler) stubGetTxOut(w http.ResponseWriter, req *JSONRPCRequest) {
	// Parse params: [txid, n, include_mempool]
	var params []interface{}
	if err := json.Unmarshal(req.Params, &params); err != nil || len(params) < 2 {
		h.respondError(w, req.ID, -1, "Invalid params: expected [txid, n, include_mempool?]")
		return
	}

	txID, ok := params[0].(string)
	if !ok {
		h.respondError(w, req.ID, -1, "Invalid txid type")
		return
	}

	var outputIndex uint32
	switch v := params[1].(type) {
	case float64:
		outputIndex = uint32(v)
	case int:
		outputIndex = uint32(v)
	default:
		h.respondError(w, req.ID, -1, "Invalid output index type")
		return
	}

	// Get UTXO from store
	utxoStore := h.node.Chain.GetUTXOStore()
	utxo, err := utxoStore.GetUTXO(txID, outputIndex)
	if err != nil || utxo == nil || utxo.IsSpent {
		// UTXO not found or spent - return null
		h.respond(w, req.ID, nil)
		return
	}

	// Get current height for confirmations
	height := h.node.Chain.GetHeight()
	block := h.node.Chain.GetBlock(height)

	bestblock := ""
	if block != nil {
		bestblock = block.Hash
	}

	// Check if this is a coinbase output by looking up the transaction
	isCoinbase := false
	if tx, err := utxoStore.GetTransaction(txID); err == nil && tx != nil {
		isCoinbase = (tx.TxType == TxTypeCoinbase)
	}

	// Return UTXO info
	txOut := map[string]interface{}{
		"bestblock":     bestblock,
		"confirmations": height - uint64(utxo.BlockHeight) + 1,
		"value":         float64(utxo.Output.Amount) / 100000000.0, // Convert to BTC units
		"scriptPubKey": map[string]interface{}{
			"asm":     "",
			"hex":     utxo.Output.Address.String(),
			"type":    "pubkeyhash",
			"address": utxo.Output.Address.String(),
		},
		"coinbase": isCoinbase,
	}

	h.respond(w, req.ID, txOut)
}

func (h *BitcoinRPCHandler) stubGetTxOutSetInfo(w http.ResponseWriter, req *JSONRPCRequest) {
	// Parse params: [hash_type, hash_or_height, use_index]
	// For simplicity, we'll return current UTXO set info

	height := h.node.Chain.GetHeight()
	block := h.node.Chain.GetBlock(height)

	bestblock := ""
	if block != nil {
		bestblock = block.Hash
	}

	// Count total UTXOs and value (this is expensive, we'll fake it for now)
	info := map[string]interface{}{
		"height":                   height,
		"bestblock":                bestblock,
		"txouts":                   0,   // Total number of UTXOs
		"bogosize":                 0,   // Bogus size
		"muhash":                   "",  // MuHash not implemented
		"total_amount":             0.0, // Total amount in all UTXOs
		"total_unspendable_amount": 0.0,
		"block_info": map[string]interface{}{
			"prevout_spent":           0,
			"coinbase":                int64(5000000000), // 50 SHADOW (explicit int64 for 32-bit builds)
			"new_outputs_ex_coinbase": 0,
			"unspendable":             0,
		},
	}

	h.respond(w, req.ID, info)
}

// buildTransactionInfo builds a Bitcoin-compatible transaction info object
func (h *BitcoinRPCHandler) buildTransactionInfo(tx *Transaction, txID string) map[string]interface{} {
	// Build inputs
	vins := make([]map[string]interface{}, 0, len(tx.Inputs))
	for i, input := range tx.Inputs {
		vin := map[string]interface{}{
			"txid":     input.PrevTxID,
			"vout":     input.OutputIndex,
			"sequence": uint32(4294967295), // 0xFFFFFFFF (explicit uint32 for 32-bit builds)
		}
		if tx.TxType == TxTypeCoinbase {
			vin["coinbase"] = fmt.Sprintf("%08x", i)
		}
		vins = append(vins, vin)
	}

	// Build outputs
	vouts := make([]map[string]interface{}, 0, len(tx.Outputs))
	for i, output := range tx.Outputs {
		vout := map[string]interface{}{
			"value": float64(output.Amount) / 100000000.0, // Convert to BTC units
			"n":     i,
			"scriptPubKey": map[string]interface{}{
				"asm":     "",
				"hex":     output.Address.String(),
				"type":    "pubkeyhash",
				"address": output.Address.String(),
			},
		}
		vouts = append(vouts, vout)
	}

	// Get block height for confirmations (if available)
	confirmations := 0
	blockhash := ""
	currentHeight := h.node.Chain.GetHeight()

	// Try to find which block this tx is in
	// This is expensive - in production we'd index this
	for i := uint64(0); i <= currentHeight && i <= 100; i++ { // Only check last 100 blocks
		block := h.node.Chain.GetBlock(currentHeight - i)
		if block != nil {
			for _, blockTxID := range block.Transactions {
				if blockTxID == txID {
					confirmations = int(i) + 1
					blockhash = block.Hash
					break
				}
			}
			if confirmations > 0 {
				break
			}
		}
	}

	txInfo := map[string]interface{}{
		"txid":          txID,
		"hash":          txID,
		"version":       1,
		"size":          1000, // Fake size
		"vsize":         1000,
		"weight":        4000,
		"locktime":      0,
		"vin":           vins,
		"vout":          vouts,
		"hex":           fmt.Sprintf("%x", txID),
		"confirmations": confirmations,
	}

	if blockhash != "" {
		txInfo["blockhash"] = blockhash
		txInfo["blocktime"] = time.Now().Unix()
		txInfo["time"] = time.Now().Unix()
	}

	return txInfo
}

// === Wallet operation implementations ===

func (h *BitcoinRPCHandler) stubListWallets(w http.ResponseWriter, req *JSONRPCRequest) {
	// Return a single default wallet (Sparrow uses "cormorant" as default name)
	wallets := []string{""}
	h.respond(w, req.ID, wallets)
}

func (h *BitcoinRPCHandler) stubLoadWallet(w http.ResponseWriter, req *JSONRPCRequest) {
	// Parse params: [filename, load_on_startup]
	var params []interface{}
	if err := json.Unmarshal(req.Params, &params); err != nil || len(params) < 1 {
		h.respondError(w, req.ID, -1, "Invalid params: expected [filename, load_on_startup?]")
		return
	}

	walletName, ok := params[0].(string)
	if !ok {
		h.respondError(w, req.ID, -1, "Invalid wallet name")
		return
	}

	// Accept any wallet name, return success
	result := map[string]interface{}{
		"name":    walletName,
		"warning": "",
	}
	h.respond(w, req.ID, result)
}

func (h *BitcoinRPCHandler) stubCreateWallet(w http.ResponseWriter, req *JSONRPCRequest) {
	// Parse params: [wallet_name, disable_private_keys, blank, passphrase, avoid_reuse, descriptors, load_on_startup]
	var params []interface{}
	if err := json.Unmarshal(req.Params, &params); err != nil || len(params) < 1 {
		h.respondError(w, req.ID, -1, "Invalid params: expected [wallet_name, ...]")
		return
	}

	walletName, ok := params[0].(string)
	if !ok {
		h.respondError(w, req.ID, -1, "Invalid wallet name")
		return
	}

	// Accept any wallet name, return success
	result := map[string]interface{}{
		"name":    walletName,
		"warning": "",
	}
	h.respond(w, req.ID, result)
}

func (h *BitcoinRPCHandler) stubGetWalletInfo(w http.ResponseWriter, req *JSONRPCRequest) {
	// Get wallet balance
	address := h.node.Wallet.Address
	utxoStore := h.node.Chain.GetUTXOStore()
	utxos, err := utxoStore.GetUTXOsByAddress(address)

	genesisToken := GetGenesisToken().TokenID
	totalBalance := uint64(0)
	unconfirmedBalance := uint64(0)
	immatureBalance := uint64(0)
	txCount := 0

	if err == nil {
		for _, utxo := range utxos {
			if !utxo.IsSpent && utxo.Output.TokenID == genesisToken {
				totalBalance += utxo.Output.Amount
				txCount++
			}
		}
	}

	// Convert to BTC units
	balance := float64(totalBalance) / 100000000.0
	unconfirmed := float64(unconfirmedBalance) / 100000000.0
	immature := float64(immatureBalance) / 100000000.0

	info := map[string]interface{}{
		"walletname":              "",
		"walletversion":           169900,
		"format":                  "bdb",
		"balance":                 balance,
		"unconfirmed_balance":     unconfirmed,
		"immature_balance":        immature,
		"txcount":                 txCount,
		"keypoololdest":           time.Now().Unix() - 86400,
		"keypoolsize":             1000,
		"keypoolsize_hd_internal": 1000,
		"paytxfee":                0.0,
		"private_keys_enabled":    true,
		"avoid_reuse":             false,
		"scanning":                false,
		"descriptors":             false,
	}

	h.respond(w, req.ID, info)
}

func (h *BitcoinRPCHandler) stubGetBalance(w http.ResponseWriter, req *JSONRPCRequest) {
	// Parse params: [dummy, minconf, include_watchonly, avoid_reuse]
	// We'll use the node's wallet address
	address := h.node.Wallet.Address

	// Get UTXOs for this address
	utxoStore := h.node.Chain.GetUTXOStore()
	utxos, err := utxoStore.GetUTXOsByAddress(address)
	if err != nil {
		h.respond(w, req.ID, 0.0)
		return
	}

	// Sum up balance (only genesis token for Bitcoin compatibility)
	genesisToken := GetGenesisToken().TokenID
	totalBalance := uint64(0)
	for _, utxo := range utxos {
		if !utxo.IsSpent && utxo.Output.TokenID == genesisToken {
			totalBalance += utxo.Output.Amount
		}
	}

	// Convert to BTC units
	balance := float64(totalBalance) / 100000000.0
	h.respond(w, req.ID, balance)
}

func (h *BitcoinRPCHandler) stubGetNewAddress(w http.ResponseWriter, req *JSONRPCRequest) {
	// Return the node's wallet address (we don't support HD wallets yet)
	h.respond(w, req.ID, h.node.Wallet.Address.String())
}

func (h *BitcoinRPCHandler) stubGetAddressInfo(w http.ResponseWriter, req *JSONRPCRequest) {
	// Parse params: [address]
	var params []interface{}
	if err := json.Unmarshal(req.Params, &params); err != nil || len(params) < 1 {
		h.respondError(w, req.ID, -1, "Invalid params: expected [address]")
		return
	}

	address, ok := params[0].(string)
	if !ok {
		h.respondError(w, req.ID, -1, "Invalid address type")
		return
	}

	// Check if this is our wallet address
	isMine := (address == h.node.Wallet.Address.String())

	info := map[string]interface{}{
		"address":      address,
		"scriptPubKey": address,
		"ismine":       isMine,
		"iswatchonly":  false,
		"solvable":     isMine,
		"isscript":     false,
		"iswitness":    false,
		"ischange":     false,
		"pubkey":       "", // PQC public key is huge, omit for now
		"label":        "",
		"iscompressed": false,
	}

	h.respond(w, req.ID, info)
}

func (h *BitcoinRPCHandler) stubListUnspent(w http.ResponseWriter, req *JSONRPCRequest) {
	// Parse params: [minconf, maxconf, addresses, include_unsafe, query_options]
	// For simplicity, list all UTXOs for the node's wallet
	address := h.node.Wallet.Address

	// Get UTXOs
	utxoStore := h.node.Chain.GetUTXOStore()
	utxos, err := utxoStore.GetUTXOsByAddress(address)
	if err != nil {
		h.respond(w, req.ID, []interface{}{})
		return
	}

	// Build response
	height := h.node.Chain.GetHeight()
	genesisToken := GetGenesisToken().TokenID
	unspentList := make([]map[string]interface{}, 0)

	for _, utxo := range utxos {
		if utxo.IsSpent {
			continue
		}
		// Only show genesis token for Bitcoin compatibility
		if utxo.Output.TokenID != genesisToken {
			continue
		}

		confirmations := height - uint64(utxo.BlockHeight) + 1
		unspent := map[string]interface{}{
			"txid":          utxo.TxID,
			"vout":          utxo.OutputIndex,
			"address":       utxo.Output.Address.String(),
			"scriptPubKey":  utxo.Output.Address.String(),
			"amount":        float64(utxo.Output.Amount) / 100000000.0,
			"confirmations": confirmations,
			"spendable":     true,
			"solvable":      true,
			"safe":          confirmations > 0,
		}
		unspentList = append(unspentList, unspent)
	}

	h.respond(w, req.ID, unspentList)
}

func (h *BitcoinRPCHandler) stubSendToAddress(w http.ResponseWriter, req *JSONRPCRequest) {
	// This would create and send a transaction
	// For now, return error directing to use existing API
	h.respondError(w, req.ID, -1, "Use /api/transactions/send endpoint instead")
}

func (h *BitcoinRPCHandler) stubSendMany(w http.ResponseWriter, req *JSONRPCRequest) {
	h.respondError(w, req.ID, -1, "sendmany not implemented - use /api/transactions/send for multiple outputs")
}

func (h *BitcoinRPCHandler) stubSignRawTransactionWithWallet(w http.ResponseWriter, req *JSONRPCRequest) {
	h.respondError(w, req.ID, -1, "signrawtransactionwithwallet not needed - transactions are signed automatically via /api/transactions/send")
}

func (h *BitcoinRPCHandler) stubListTransactions(w http.ResponseWriter, req *JSONRPCRequest) {
	// Parse params: [label, count, skip, include_watchonly]
	count := 10
	skip := 0
	var params []interface{}
	if err := json.Unmarshal(req.Params, &params); err == nil {
		if len(params) > 1 {
			if c, ok := params[1].(float64); ok {
				count = int(c)
			}
		}
		if len(params) > 2 {
			if s, ok := params[2].(float64); ok {
				skip = int(s)
			}
		}
	}

	// Get transactions for the node's wallet address
	address := h.node.Wallet.Address
	utxoStore := h.node.Chain.GetUTXOStore()

	// Get transaction history (we'll use a simplified approach)
	txs, err := utxoStore.GetTransactionsByAddress(address, count, "")
	if err != nil {
		h.respond(w, req.ID, []interface{}{})
		return
	}

	// Build transaction list
	txList := make([]map[string]interface{}, 0)
	genesisToken := GetGenesisToken().TokenID
	height := h.node.Chain.GetHeight()

	for i, tx := range txs {
		if i < skip {
			continue
		}

		txID, _ := tx.ID()

		// Determine category (send/receive) and amount
		category := "receive"
		amount := 0.0
		for _, output := range tx.Outputs {
			if output.Address.String() == address.String() && output.TokenID == genesisToken {
				amount += float64(output.Amount) / 100000000.0
			}
		}

		// If we're sending (has inputs from our address)
		isSend := false
		for _, input := range tx.Inputs {
			utxo, _ := utxoStore.GetUTXO(input.PrevTxID, input.OutputIndex)
			if utxo != nil && utxo.Output.Address.String() == address.String() {
				isSend = true
				break
			}
		}
		if isSend {
			category = "send"
			// For sends, calculate negative amount (what we sent out)
			amount = -amount
		}

		txEntry := map[string]interface{}{
			"txid":          txID,
			"category":      category,
			"amount":        amount,
			"confirmations": 1, // Simplified - would need block height lookup
			"blockhash":     "",
			"blockheight":   height,
			"blocktime":     time.Now().Unix(),
			"time":          time.Now().Unix(),
			"timereceived":  time.Now().Unix(),
		}
		txList = append(txList, txEntry)
	}

	h.respond(w, req.ID, txList)
}

func (h *BitcoinRPCHandler) stubListSinceBlock(w http.ResponseWriter, req *JSONRPCRequest) {
	// Parse params: [blockhash, target_confirmations, include_watchonly, include_removed]
	// For simplicity, return recent transactions

	// Get recent transactions (similar to listtransactions)
	address := h.node.Wallet.Address
	utxoStore := h.node.Chain.GetUTXOStore()
	txs, err := utxoStore.GetTransactionsByAddress(address, 100, "")
	if err != nil {
		h.respond(w, req.ID, map[string]interface{}{
			"transactions": []interface{}{},
			"lastblock":    "",
		})
		return
	}

	// Build transaction list
	txList := make([]map[string]interface{}, 0)
	genesisToken := GetGenesisToken().TokenID

	for _, tx := range txs {
		txID, _ := tx.ID()

		category := "receive"
		amount := 0.0
		for _, output := range tx.Outputs {
			if output.Address.String() == address.String() && output.TokenID == genesisToken {
				amount += float64(output.Amount) / 100000000.0
			}
		}

		txEntry := map[string]interface{}{
			"txid":          txID,
			"category":      category,
			"amount":        amount,
			"confirmations": 1,
			"time":          time.Now().Unix(),
		}
		txList = append(txList, txEntry)
	}

	height := h.node.Chain.GetHeight()
	lastblock := ""
	if height > 0 {
		block := h.node.Chain.GetBlock(height - 1)
		if block != nil {
			lastblock = block.Hash
		}
	}

	result := map[string]interface{}{
		"transactions": txList,
		"removed":      []interface{}{}, // Transactions removed from mempool (due to reorg)
		"lastblock":    lastblock,
	}

	h.respond(w, req.ID, result)
}

func (h *BitcoinRPCHandler) stubListReceivedByAddress(w http.ResponseWriter, req *JSONRPCRequest) {
	// Parse params: [minconf, include_empty, include_watchonly, address_filter]

	// Get UTXOs for the wallet address
	address := h.node.Wallet.Address
	utxoStore := h.node.Chain.GetUTXOStore()
	utxos, err := utxoStore.GetUTXOsByAddress(address)
	if err != nil {
		h.respond(w, req.ID, []interface{}{})
		return
	}

	// Sum up received amounts by address (we only have one address though)
	genesisToken := GetGenesisToken().TokenID
	totalReceived := uint64(0)
	txCount := 0

	for _, utxo := range utxos {
		if utxo.Output.TokenID == genesisToken {
			totalReceived += utxo.Output.Amount
			txCount++
		}
	}

	received := []map[string]interface{}{
		{
			"address":       address.String(),
			"amount":        float64(totalReceived) / 100000000.0,
			"confirmations": 1,
			"label":         "",
			"txids":         []string{}, // Could populate with actual txids
		},
	}

	h.respond(w, req.ID, received)
}

func (h *BitcoinRPCHandler) stubListAccounts(w http.ResponseWriter, req *JSONRPCRequest) {
	// listaccounts is deprecated in Bitcoin Core, return simple response
	// Parse params: [minconf, include_watchonly]

	// Get balance for the node's wallet
	address := h.node.Wallet.Address
	utxoStore := h.node.Chain.GetUTXOStore()
	utxos, err := utxoStore.GetUTXOsByAddress(address)
	if err != nil {
		h.respond(w, req.ID, map[string]interface{}{})
		return
	}

	// Sum up balance
	genesisToken := GetGenesisToken().TokenID
	totalBalance := uint64(0)
	for _, utxo := range utxos {
		if !utxo.IsSpent && utxo.Output.TokenID == genesisToken {
			totalBalance += utxo.Output.Amount
		}
	}

	// Return account map (empty label = default account)
	accounts := map[string]interface{}{
		"": float64(totalBalance) / 100000000.0,
	}

	h.respond(w, req.ID, accounts)
}

// === Mempool implementations ===

func (h *BitcoinRPCHandler) stubGetRawMempool(w http.ResponseWriter, req *JSONRPCRequest) {
	// Parse params: [verbose]
	verbose := false
	var params []interface{}
	if err := json.Unmarshal(req.Params, &params); err == nil && len(params) > 0 {
		if v, ok := params[0].(bool); ok {
			verbose = v
		}
	}

	txs := h.node.Mempool.GetTransactions()

	if !verbose {
		// Return array of tx IDs
		txIDs := make([]string, 0, len(txs))
		for _, tx := range txs {
			txID, _ := tx.ID()
			txIDs = append(txIDs, txID)
		}
		h.respond(w, req.ID, txIDs)
		return
	}

	// Return verbose map
	txMap := make(map[string]interface{})
	for _, tx := range txs {
		txID, _ := tx.ID()
		txMap[txID] = map[string]interface{}{
			"vsize":  1000, // Fake size
			"weight": 4000,
			"time":   time.Now().Unix(),
			"height": h.node.Chain.GetHeight(),
			"fees": map[string]interface{}{
				"base": 0.00001,
			},
		}
	}
	h.respond(w, req.ID, txMap)
}

func (h *BitcoinRPCHandler) stubGetMempoolInfo(w http.ResponseWriter, req *JSONRPCRequest) {
	count := h.node.Mempool.Count()

	info := map[string]interface{}{
		"loaded":           true,
		"size":             count,
		"bytes":            count * 1000, // Fake: 1KB per tx
		"usage":            count * 1000,
		"total_fee":        0.0,
		"maxmempool":       300000000, // 300 MB
		"mempoolminfee":    0.00001000,
		"minrelaytxfee":    0.00001000,
		"unbroadcastcount": 0,
	}

	h.respond(w, req.ID, info)
}

func (h *BitcoinRPCHandler) stubGetMempoolEntry(w http.ResponseWriter, req *JSONRPCRequest) {
	// Parse params: [txid]
	var params []interface{}
	if err := json.Unmarshal(req.Params, &params); err != nil || len(params) < 1 {
		h.respondError(w, req.ID, -1, "Invalid params: expected [txid]")
		return
	}

	txID, ok := params[0].(string)
	if !ok {
		h.respondError(w, req.ID, -1, "Invalid txid type")
		return
	}

	// Check if transaction is in mempool
	_, exists := h.node.Mempool.GetTransaction(txID)
	if !exists {
		h.respondError(w, req.ID, -5, "Transaction not in mempool")
		return
	}

	// Return mempool entry info
	entry := map[string]interface{}{
		"vsize":   1000, // Fake size
		"weight":  4000,
		"fee":     0.00001,
		"time":    time.Now().Unix(),
		"height":  h.node.Chain.GetHeight(),
		"depends": []string{},
	}

	h.respond(w, req.ID, entry)
}

// === Network implementations ===

func (h *BitcoinRPCHandler) stubGetNetworkInfo(w http.ResponseWriter, req *JSONRPCRequest) {
	peers := h.node.P2P.Host.Network().Peers()
	peerCount := len(peers)

	info := map[string]interface{}{
		"version":            270000, // Bitcoin Core 0.27.0 compatible
		"subversion":         "/Shadowy:0.1.0/",
		"protocolversion":    70016,
		"localservices":      "0000000000000409",
		"localservicesnames": []string{"NETWORK", "WITNESS", "NETWORK_LIMITED"},
		"localrelay":         true,
		"timeoffset":         0,
		"networkactive":      true,
		"connections":        peerCount,
		"connections_in":     0, // All outbound for now
		"connections_out":    peerCount,
		"networks": []map[string]interface{}{
			{
				"name":                        "ipv4",
				"limited":                     false,
				"reachable":                   true,
				"proxy":                       "",
				"proxy_randomize_credentials": false,
			},
			{
				"name":                        "ipv6",
				"limited":                     false,
				"reachable":                   true,
				"proxy":                       "",
				"proxy_randomize_credentials": false,
			},
			{
				"name":                        "onion",
				"limited":                     true,
				"reachable":                   false,
				"proxy":                       "",
				"proxy_randomize_credentials": false,
			},
			{
				"name":                        "i2p",
				"limited":                     true,
				"reachable":                   false,
				"proxy":                       "",
				"proxy_randomize_credentials": false,
			},
		},
		"relayfee":       0.00001000,
		"incrementalfee": 0.00001000,
		"localaddresses": []interface{}{},
		"warnings":       "",
	}

	h.respond(w, req.ID, info)
}

func (h *BitcoinRPCHandler) stubGetPeerInfo(w http.ResponseWriter, req *JSONRPCRequest) {
	peers := h.node.P2P.Host.Network().Peers()
	peerInfo := make([]map[string]interface{}, 0, len(peers))

	for _, peerID := range peers {
		conns := h.node.P2P.Host.Network().ConnsToPeer(peerID)
		if len(conns) > 0 {
			peerInfo = append(peerInfo, map[string]interface{}{
				"id":             len(peerInfo),
				"addr":           conns[0].RemoteMultiaddr().String(),
				"addrbind":       conns[0].LocalMultiaddr().String(),
				"services":       "0000000000000409",
				"lastsend":       time.Now().Unix(),
				"lastrecv":       time.Now().Unix(),
				"bytessent":      0,
				"bytesrecv":      0,
				"conntime":       time.Now().Unix(),
				"timeoffset":     0,
				"pingtime":       0.001,
				"version":        70015,
				"subver":         "/Shadowy:0.1.0/",
				"inbound":        false,
				"startingheight": h.node.Chain.GetHeight(),
				"synced_headers": h.node.Chain.GetHeight(),
				"synced_blocks":  h.node.Chain.GetHeight(),
			})
		}
	}

	h.respond(w, req.ID, peerInfo)
}

func (h *BitcoinRPCHandler) stubGetConnectionCount(w http.ResponseWriter, req *JSONRPCRequest) {
	peers := h.node.P2P.Host.Network().Peers()
	h.respond(w, req.ID, len(peers))
}

func (h *BitcoinRPCHandler) stubPing(w http.ResponseWriter, req *JSONRPCRequest) {
	// Ping just returns null on success
	h.respond(w, req.ID, nil)
}

func (h *BitcoinRPCHandler) stubGetNetTotals(w http.ResponseWriter, req *JSONRPCRequest) {
	// Return fake network statistics
	totals := map[string]interface{}{
		"totalbytesrecv": 0,
		"totalbytessent": 0,
		"timemillis":     time.Now().UnixMilli(),
		"uploadtarget": map[string]interface{}{
			"timeframe":               86400,
			"target":                  0,
			"target_reached":          false,
			"serve_historical_blocks": true,
			"bytes_left_in_cycle":     0,
			"time_left_in_cycle":      0,
		},
	}
	h.respond(w, req.ID, totals)
}

// === Mining implementations ===

func (h *BitcoinRPCHandler) stubGetMiningInfo(w http.ResponseWriter, req *JSONRPCRequest) {
	height := h.node.Chain.GetHeight()

	info := map[string]interface{}{
		"blocks":             height,
		"currentblockweight": 4000,
		"currentblocktx":     0,
		"difficulty":         1.0,
		"networkhashps":      0.0,
		"pooledtx":           h.node.Mempool.Count(),
		"chain":              "main",
		"warnings":           "Shadowy uses Proof-of-Space, not Proof-of-Work",
	}

	h.respond(w, req.ID, info)
}

func (h *BitcoinRPCHandler) stubGetBlockTemplate(w http.ResponseWriter, req *JSONRPCRequest) {
	// Block template for PoW mining - not applicable to Proof-of-Space
	h.respondError(w, req.ID, -1, "getblocktemplate not applicable - Shadowy uses Proof-of-Space, not PoW mining")
}

func (h *BitcoinRPCHandler) stubSubmitBlock(w http.ResponseWriter, req *JSONRPCRequest) {
	// Block submission for PoW - not applicable
	h.respondError(w, req.ID, -1, "submitblock not applicable - blocks are proposed via consensus, not submitted")
}

// === Utility implementations ===

func (h *BitcoinRPCHandler) stubEstimateSmartFee(w http.ResponseWriter, req *JSONRPCRequest) {
	// Parse params: [conf_target, estimate_mode]
	// Return a fixed low fee since we have minimal congestion
	result := map[string]interface{}{
		"feerate": 0.00001000, // 1000 satoshis per KB
		"blocks":  1,
	}
	h.respond(w, req.ID, result)
}

func (h *BitcoinRPCHandler) stubValidateAddress(w http.ResponseWriter, req *JSONRPCRequest) {
	// Parse params: [address]
	var params []interface{}
	if err := json.Unmarshal(req.Params, &params); err != nil || len(params) < 1 {
		h.respondError(w, req.ID, -1, "Invalid params: expected [address]")
		return
	}

	address, ok := params[0].(string)
	if !ok {
		h.respondError(w, req.ID, -1, "Invalid address type")
		return
	}

	// Try to parse as Shadowy address (basic validation)
	isValid := len(address) == 65 && address[0] == 'S'

	result := map[string]interface{}{
		"isvalid":      isValid,
		"address":      address,
		"scriptPubKey": address,
		"isscript":     false,
		"iswitness":    false,
	}

	h.respond(w, req.ID, result)
}

func (h *BitcoinRPCHandler) stubVerifyMessage(w http.ResponseWriter, req *JSONRPCRequest) {
	// Message signing/verification with PQC is different from Bitcoin
	h.respondError(w, req.ID, -1, "verifymessage not implemented - PQC signatures use different format")
}

func (h *BitcoinRPCHandler) stubGetMemoryInfo(w http.ResponseWriter, req *JSONRPCRequest) {
	// Parse params: [mode]
	mode := "stats" // Default mode
	var params []interface{}
	if err := json.Unmarshal(req.Params, &params); err == nil && len(params) > 0 {
		if m, ok := params[0].(string); ok {
			mode = m
		}
	}

	if mode == "mallocinfo" {
		// Return empty string for mallocinfo mode
		h.respond(w, req.ID, "")
		return
	}

	// Return stats mode
	info := map[string]interface{}{
		"locked": map[string]interface{}{
			"used":        0,
			"free":        0,
			"total":       0,
			"locked":      0,
			"chunks_used": 0,
			"chunks_free": 0,
		},
	}
	h.respond(w, req.ID, info)
}

// === Server control implementations ===

var serverStartTime = time.Now()

func (h *BitcoinRPCHandler) stubStop(w http.ResponseWriter, req *JSONRPCRequest) {
	// Don't actually stop the server - just return message
	h.respondError(w, req.ID, -1, "stop disabled - use system shutdown commands instead")
}

func (h *BitcoinRPCHandler) stubUptime(w http.ResponseWriter, req *JSONRPCRequest) {
	uptime := int64(time.Since(serverStartTime).Seconds())
	h.respond(w, req.ID, uptime)
}

func (h *BitcoinRPCHandler) stubHelp(w http.ResponseWriter, req *JSONRPCRequest) {
	// Return list of all methods
	methods := []string{
		"getblockchaininfo", "getblockcount", "getbestblockhash", "getblockhash", "getblock",
		"getblockheader", "getchaintips", "getdifficulty", "getblockstats", "getchaintxstats",
		"getrawtransaction", "gettransaction", "gettxout", "gettxoutsetinfo",
		"decoderawtransaction", "sendrawtransaction",
		"listwallets", "loadwallet", "createwallet", "getwalletinfo", "getbalance", "getnewaddress", "getaddressinfo", "listunspent",
		"listtransactions", "listsinceblock", "listreceivedbyaddress", "listaccounts",
		"sendtoaddress", "sendmany", "signrawtransactionwithwallet",
		"getrawmempool", "getmempoolinfo", "getmempoolentry",
		"getnetworkinfo", "getpeerinfo", "getconnectioncount", "ping", "getnettotals",
		"getmininginfo", "getblocktemplate", "submitblock",
		"estimatesmartfee", "validateaddress", "verifymessage", "getmemoryinfo",
		"stop", "uptime", "help",
	}
	h.respond(w, req.ID, methods)
}

// === Response helpers ===

func (h *BitcoinRPCHandler) respond(w http.ResponseWriter, id interface{}, result interface{}) {
	resp := JSONRPCResponse{
		JSONRPC: "2.0",
		Result:  result,
		ID:      id,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (h *BitcoinRPCHandler) respondError(w http.ResponseWriter, id interface{}, code int, message string) {
	resp := JSONRPCResponse{
		JSONRPC: "2.0",
		Error: &RPCError{
			Code:    code,
			Message: message,
		},
		ID: id,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
