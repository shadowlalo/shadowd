package lib

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/spf13/viper"
)

// CLIConfig holds the parsed command line configuration
type CLIConfig struct {
	Quiet                 bool     `mapstructure:"quiet" json:"quiet"`                                       // Suppress verbose output
	QuietFarming          bool     `mapstructure:"quiet_farming" json:"quiet_farming"`                       // Suppress verbose farming proof generation logs
	NetworkID             string   `mapstructure:"network_id" json:"network_id"`                             // Network ID for topic isolation (default: current date YYYYMMDD)
	Seeds                 []string `mapstructure:"seeds" json:"seeds"`                                       // List of seed nodes (IP:PORT or PEERID@IP:PORT format)
	Dirs                  []string `mapstructure:"dirs" json:"dirs"`                                         // Directories containing plot/proof files
	NodeMode              bool     `mapstructure:"node_mode" json:"node_mode"`                               // Run in node mode (P2P + consensus + API)
	BlockchainDir         string   `mapstructure:"blockchain_dir" json:"blockchain_dir"`                     // Directory for blockchain data storage
	P2PPort               int      `mapstructure:"p2p_port" json:"p2p_port"`                                 // P2P listen port
	APIPort               int      `mapstructure:"api_port" json:"api_port"`                                 // API/HTTP listen port
	MempoolTxExpiryBlocks int      `mapstructure:"mempool_tx_expiry_blocks" json:"mempool_tx_expiry_blocks"` // Blocks before tx expires from mempool (default: 2048)
	MempoolMaxSizeMB      int      `mapstructure:"mempool_max_size_mb" json:"mempool_max_size_mb"`           // Maximum mempool size in MB (default: 300)
	APIKey                string   `mapstructure:"api_key" json:"api_key"`                                   // Optional API key for write endpoints (env: SHADOWY_API_KEY)
	ProofPruningDepth     int      `mapstructure:"proof_pruning_depth" json:"proof_pruning_depth"`           // Keep proofs for last N blocks, 0 = keep all (museum mode), default: 10000
	EnableBitcoinRPC      bool     `mapstructure:"enable_bitcoin_rpc" json:"enable_bitcoin_rpc"`             // Enable Bitcoin JSON-RPC compatibility endpoint

	// Plot generation mode
	PlotMode    bool   `mapstructure:"plot_mode" json:"plot_mode"`       // Generate plot file instead of running node
	PlotKValue  int    `mapstructure:"plot_k" json:"plot_k"`             // K value for plot (keys in thousands)
	PlotDir     string `mapstructure:"plot_dir" json:"plot_dir"`         // Output directory for plot file
	PlotVerbose bool   `mapstructure:"plot_verbose" json:"plot_verbose"` // Verbose output during plotting

	// Wallet encryption
	WalletPassword string `mapstructure:"wallet_password" json:"-"`       // Wallet encryption passphrase (not saved to config, env: SHADOWY_WALLET_PASSWORD)
	WalletPath     string `mapstructure:"wallet_path" json:"wallet_path"` // Path to wallet file (default: ./wallet.json)

	// Wallet subcommand mode
	WalletMode    bool     // Run wallet command
	WalletCommand string   // Subcommand: balance, send, mint-token, info
	WalletArgs    []string // Arguments for wallet command
}

// SeedNode represents a parsed seed node
type SeedNode struct {
	NodeID    string // libp2p peer ID (base58-encoded)
	IPAddress string // IP address or hostname
	Port      string // Port (defaults to 9000 if not specified)
}

// String returns the seed node in standard format
func (sn SeedNode) String() string {
	if sn.Port != "" && sn.Port != "9000" {
		return fmt.Sprintf("%s@%s:%s", sn.NodeID, sn.IPAddress, sn.Port)
	}
	return fmt.Sprintf("%s@%s", sn.NodeID, sn.IPAddress)
}

// ParseCLI parses command line arguments and configuration file, returns configuration
func ParseCLI() (*CLIConfig, error) {
	config := &CLIConfig{}

	// Define config flag early (before flag.Parse)
	configFlag := flag.String("config", "", "Path to configuration file (default: ./shadow.json)")

	// Initialize viper
	viper.SetConfigName("shadow")
	viper.SetConfigType("json")
	viper.AddConfigPath(".") // Look for config file in current directory

	// Enable environment variable support
	viper.SetEnvPrefix("SHADOWY")
	viper.AutomaticEnv()

	// Set defaults
	viper.SetDefault("quiet", false)
	viper.SetDefault("network_id", DefaultNetworkID) // Default to current testnet date
	viper.SetDefault("seeds", []string{})            // Empty by default - bootstrap node doesn't need seeds
	viper.SetDefault("dirs", []string{})
	viper.SetDefault("node_mode", false)
	viper.SetDefault("blockchain_dir", "./blockchain")
	viper.SetDefault("p2p_port", 9000)
	viper.SetDefault("api_port", 8080)
	viper.SetDefault("mempool_tx_expiry_blocks", 2048)
	viper.SetDefault("mempool_max_size_mb", 300)
	viper.SetDefault("api_key", "")                // No API key by default
	viper.SetDefault("proof_pruning_depth", 10000) // Keep last 10k blocks of proofs by default

	// Define command line flags
	quietFlag := flag.Bool("quiet", false, "Suppress verbose output")
	quietFarmingFlag := flag.Bool("quiet-farming", false, "Suppress verbose farming proof generation logs (every 2 seconds)")
	networkIDFlag := flag.String("network-id", DefaultNetworkID, fmt.Sprintf("Network ID for topic isolation - change date to reset testnet (default: %s)", DefaultNetworkID))
	seedsFlag := flag.String("seeds", "", "Comma-delimited list of bootstrap seed nodes (IP:PORT or PEERID@IP:PORT format). Defaults to public bootstrap nodes if not specified.")
	dirsFlag := flag.String("dirs", "", "Comma-delimited list of directories containing plot/proof files for farming")
	nodeFlag := flag.Bool("node", false, "Run in node mode (starts P2P networking, consensus, and HTTP API server)")
	blockchainDirFlag := flag.String("blockchain-dir", "", "Directory for blockchain data storage, defaults to ./blockchain")
	p2pPortFlag := flag.Int("p2p-port", 9000, "P2P listen port (default: 9000)")
	apiPortFlag := flag.Int("api-port", 8080, "API/HTTP listen port (default: 8080)")
	apiKeyFlag := flag.String("api-key", "", "API key for write endpoints (or set SHADOWY_API_KEY env var)")
	proofPruningDepthFlag := flag.Int("proof-pruning-depth", -1, "Keep proofs for last N blocks (0 = museum mode, keep all, default: 10000)")
	enableBitcoinRPCFlag := flag.Bool("enable-bitcoin-rpc", false, "Enable Bitcoin JSON-RPC compatibility endpoint (logs all calls)")

	// Plot generation flags
	plotFlag := flag.Bool("plot", false, "Generate a new plot file for farming")
	plotKValueFlag := flag.Int("plot-k", 1000, "K value for plot generation (number of keys in thousands, default: 1000)")
	plotDirFlag := flag.String("plot-dir", "./plots", "Output directory for generated plot file (default: ./plots)")
	plotVerboseFlag := flag.Bool("plot-verbose", false, "Enable verbose output during plot generation")

	// Wallet encryption flag
	walletPasswordFlag := flag.String("wallet-password", "", "Wallet encryption passphrase (or set SHADOWY_WALLET_PASSWORD env var)")
	walletPathFlag := flag.String("wallet-path", "./wallet.json", "Path to wallet file (default: ./wallet.json)")

	// Parse command line
	flag.Parse()

	// Check for wallet subcommand (first non-flag argument)
	args := flag.Args()
	isWalletCommand := len(args) > 0 && args[0] == "wallet"

	// If custom config file specified, use it
	if *configFlag != "" {
		viper.SetConfigFile(*configFlag)
	}

	// Try to read config file
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			// Config file not found, create default one
			if err := createDefaultConfig(); err != nil {
				return nil, fmt.Errorf("failed to create default config: %w", err)
			}
		} else {
			// Config file was found but another error was produced
			return nil, fmt.Errorf("failed to read config file: %w", err)
		}
	}

	// Command line flags override config file values
	if *quietFlag {
		viper.Set("quiet", true)
	}

	if *quietFarmingFlag {
		viper.Set("quiet_farming", true)
	}

	if *networkIDFlag != DefaultNetworkID {
		viper.Set("network_id", *networkIDFlag)
	}

	if *nodeFlag {
		viper.Set("node_mode", true)
	}

	if *seedsFlag != "" {
		seeds, err := parseSeeds(*seedsFlag)
		if err != nil {
			return nil, fmt.Errorf("failed to parse seeds: %w", err)
		}
		viper.Set("seeds", seeds)
	}

	if *dirsFlag != "" {
		dirs, err := parseDirs(*dirsFlag)
		if err != nil {
			return nil, fmt.Errorf("failed to parse dirs: %w", err)
		}
		viper.Set("dirs", dirs)
	}

	if *blockchainDirFlag != "" {
		viper.Set("blockchain_dir", *blockchainDirFlag)
	}

	if *p2pPortFlag != 9000 {
		viper.Set("p2p_port", *p2pPortFlag)
	}

	if *apiPortFlag != 8080 {
		viper.Set("api_port", *apiPortFlag)
	}

	if *apiKeyFlag != "" {
		viper.Set("api_key", *apiKeyFlag)
	}

	// Set proof pruning depth if flag was provided (sentinel value is -1)
	if *proofPruningDepthFlag >= 0 {
		viper.Set("proof_pruning_depth", *proofPruningDepthFlag)
	}

	if *enableBitcoinRPCFlag {
		viper.Set("enable_bitcoin_rpc", true)
	}

	// Wallet password from flag or environment variable
	walletPassword := *walletPasswordFlag
	if walletPassword == "" {
		walletPassword = os.Getenv("SHADOWY_WALLET_PASSWORD")
	}

	// Check for wallet subcommand (early return, don't need full node config)
	if isWalletCommand {
		if len(args) < 2 {
			return nil, fmt.Errorf("wallet command requires a subcommand (balance, send, mint-token, info)")
		}

		// Manually parse wallet flags from remaining args (flag.Parse() stops at first non-flag arg)
		walletPath := *walletPathFlag
		apiPort := *apiPortFlag
		var walletArgs []string

		for i := 2; i < len(args); i++ {
			arg := args[i]
			if arg == "--wallet-path" && i+1 < len(args) {
				walletPath = args[i+1]
				i++ // Skip next arg (the value)
			} else if arg == "--api-port" && i+1 < len(args) {
				// Parse API port
				port, err := strconv.Atoi(args[i+1])
				if err == nil {
					apiPort = port
				}
				i++ // Skip next arg (the value)
			} else if strings.HasPrefix(arg, "--wallet-path=") {
				walletPath = strings.TrimPrefix(arg, "--wallet-path=")
			} else if strings.HasPrefix(arg, "--api-port=") {
				port, err := strconv.Atoi(strings.TrimPrefix(arg, "--api-port="))
				if err == nil {
					apiPort = port
				}
			} else {
				// Regular argument
				walletArgs = append(walletArgs, arg)
			}
		}

		return &CLIConfig{
			WalletMode:     true,
			WalletCommand:  args[1],
			WalletArgs:     walletArgs,
			WalletPath:     walletPath,
			WalletPassword: walletPassword,
			APIPort:        apiPort,
		}, nil
	}

	// Check if plot mode was requested (early return, don't need full node config)
	if *plotFlag {
		return &CLIConfig{
			PlotMode:    true,
			PlotKValue:  *plotKValueFlag,
			PlotDir:     *plotDirFlag,
			PlotVerbose: *plotVerboseFlag,
		}, nil
	}

	// Unmarshal config into struct
	if err := viper.Unmarshal(config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	// Set default seed nodes if none were provided
	// These are public bootstrap nodes that help new users connect to the network
	if len(config.Seeds) == 0 && config.NodeMode {
		config.Seeds = []string{
			"12D3KooWDWAvTjrsLmLH1DwhJFw6VW742NTGyAeNU8CyrzaB8gcn@69.48.206.20:80",     // Primary seed (Germany)
			"12D3KooWKwWejkYyj2AmjtYU3pYN9sfwWiCxKRYzUgoenKwUgivK@217.154.189.132:80",  // Secondary seed
		}
		fmt.Println("[Node] No seeds configured, using default bootstrap nodes")
	}

	// Set wallet password (not persisted to config file)
	config.WalletPassword = walletPassword

	return config, nil
}

// createDefaultConfig creates a default shadow.json configuration file
func createDefaultConfig() error {
	defaultConfig := &CLIConfig{
		Quiet:                 false,
		Seeds:                 []string{}, // Empty - will be populated by user or environment
		Dirs:                  []string{"./plots"},
		NodeMode:              false,
		BlockchainDir:         "./blockchain",
		P2PPort:               9000,
		APIPort:               8080,
		MempoolTxExpiryBlocks: 2048,
		MempoolMaxSizeMB:      300,
		APIKey:                "",
		ProofPruningDepth:     10000,
	}

	// Set all config values in viper
	viper.Set("quiet", defaultConfig.Quiet)
	// Don't set seeds - let hardcoded defaults be used
	// viper.Set("seeds", defaultConfig.Seeds)
	viper.Set("dirs", defaultConfig.Dirs)
	viper.Set("node_mode", defaultConfig.NodeMode)
	viper.Set("blockchain_dir", defaultConfig.BlockchainDir)
	viper.Set("p2p_port", defaultConfig.P2PPort)
	viper.Set("api_port", defaultConfig.APIPort)
	viper.Set("mempool_tx_expiry_blocks", defaultConfig.MempoolTxExpiryBlocks)
	viper.Set("mempool_max_size_mb", defaultConfig.MempoolMaxSizeMB)
	viper.Set("api_key", defaultConfig.APIKey)
	viper.Set("proof_pruning_depth", defaultConfig.ProofPruningDepth)

	// Write config file
	if err := viper.WriteConfigAs("shadow.json"); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	fmt.Printf("✅ Created default config file: shadow.json\n")
	fmt.Printf("   Edit this file to customize your node configuration.\n")
	fmt.Printf("   Note: Will use default public bootstrap seeds (override in config if needed)\n")

	return nil
}

// parseDirs parses a comma-delimited list of directories
func parseDirs(dirsStr string) ([]string, error) {
	if dirsStr == "" {
		return nil, nil
	}

	// Split by comma and trim whitespace
	rawDirs := strings.Split(dirsStr, ",")
	var dirs []string

	for i, rawDir := range rawDirs {
		dir := strings.TrimSpace(rawDir)
		if dir == "" {
			continue
		}

		// Validate directory path
		if err := validateDirectoryPath(dir); err != nil {
			return nil, fmt.Errorf("invalid directory %d (%s): %w", i+1, dir, err)
		}

		// Convert to absolute path
		absDir, err := filepath.Abs(dir)
		if err != nil {
			return nil, fmt.Errorf("failed to get absolute path for %s: %w", dir, err)
		}

		dirs = append(dirs, absDir)
	}

	return dirs, nil
}

// validateDirectoryPath validates a directory path
func validateDirectoryPath(dir string) error {
	// Check for invalid characters
	if strings.Contains(dir, "\x00") {
		return fmt.Errorf("directory path contains null character")
	}

	// Check if path is too long (reasonable limit)
	if len(dir) > 4096 {
		return fmt.Errorf("directory path too long (max 4096 characters)")
	}

	// Check if directory exists or can be created
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		// Try to create directory
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("cannot create directory: %w", err)
		}
	} else if err != nil {
		return fmt.Errorf("cannot access directory: %w", err)
	}

	return nil
}

// parseSeeds parses a comma-delimited list of seed nodes
func parseSeeds(seedsStr string) ([]string, error) {
	if seedsStr == "" {
		return nil, nil
	}

	// Split by comma and trim whitespace
	rawSeeds := strings.Split(seedsStr, ",")
	var seeds []string

	for i, rawSeed := range rawSeeds {
		seed := strings.TrimSpace(rawSeed)
		if seed == "" {
			continue
		}

		// Validate seed format
		if err := ValidateSeedFormat(seed); err != nil {
			return nil, fmt.Errorf("invalid seed %d (%s): %w", i+1, seed, err)
		}

		seeds = append(seeds, seed)
	}

	return seeds, nil
}

// ValidateSeedFormat validates that a seed follows either:
// - Simple: "ip[:port]" or "hostname[:port]" (peer ID discovered on connection)
// - Secure: "peerid@ip[:port]" (verifies peer identity)
func ValidateSeedFormat(seed string) error {
	// Split by @ character
	parts := strings.Split(seed, "@")

	var addressPart string
	if len(parts) == 2 {
		// Secure format with peer ID
		peerID := parts[0]
		addressPart = parts[1]

		// Validate peer ID is not empty and looks like a libp2p peer ID
		// libp2p peer IDs are base58-encoded and typically start with "12D3Koo" for Ed25519
		if len(peerID) < 20 {
			return fmt.Errorf("peer ID too short (expected libp2p peer ID like '12D3KooW...')")
		}

		// Check if it starts with a common libp2p prefix (12D3Koo for Ed25519, Qm for older format)
		if !strings.HasPrefix(peerID, "12D3Koo") && !strings.HasPrefix(peerID, "Qm") {
			return fmt.Errorf("peer ID should be a libp2p peer ID (starting with '12D3Koo' or 'Qm')")
		}
	} else if len(parts) == 1 {
		// Simple format without peer ID (will discover on connection)
		addressPart = parts[0]
	} else {
		return fmt.Errorf("seed must be 'ip[:port]' or 'peerid@ip[:port]'")
	}

	// Validate the address part (same for both formats)
	// Handle IPv6 addresses in brackets [::1]:port
	if strings.HasPrefix(addressPart, "[") {
		closeBracket := strings.Index(addressPart, "]")
		if closeBracket == -1 {
			return fmt.Errorf("IPv6 address missing closing bracket")
		}

		// Check if there's a port after the bracket
		afterBracket := addressPart[closeBracket+1:]
		if afterBracket != "" {
			if !strings.HasPrefix(afterBracket, ":") {
				return fmt.Errorf("invalid IPv6 address format")
			}
			port := afterBracket[1:]
			if port == "0" || len(port) == 0 {
				return fmt.Errorf("port cannot be 0 or empty")
			}
			if len(port) > 5 {
				return fmt.Errorf("port number too long")
			}
		}
	} else if strings.Contains(addressPart, ":") {
		// Regular IPv4 or hostname with port
		lastColon := strings.LastIndex(addressPart, ":")
		port := addressPart[lastColon+1:]
		if port == "0" || len(port) == 0 {
			return fmt.Errorf("port cannot be 0 or empty")
		}
		if len(port) > 5 {
			return fmt.Errorf("port number too long")
		}
	}

	return nil
}

// isHexChar checks if a character is a valid hexadecimal digit
func isHexChar(c rune) bool {
	return (c >= '0' && c <= '9') ||
		(c >= 'a' && c <= 'f') ||
		(c >= 'A' && c <= 'F')
}

// ParseSeedNode parses a seed string into a SeedNode struct
// Supports both "ip:port" and "peerid@ip:port" formats
func ParseSeedNode(seed string) (*SeedNode, error) {
	if err := ValidateSeedFormat(seed); err != nil {
		return nil, err
	}

	parts := strings.Split(seed, "@")
	var nodeID string
	var addressPart string

	if len(parts) == 2 {
		// Secure format: peerid@ip:port
		nodeID = parts[0]
		addressPart = parts[1]
	} else {
		// Simple format: ip:port (peer ID will be empty)
		nodeID = ""
		addressPart = parts[0]
	}

	var ipAddress, port string

	// Handle IPv6 addresses in brackets
	if strings.HasPrefix(addressPart, "[") {
		closeBracket := strings.Index(addressPart, "]")
		ipAddress = addressPart[:closeBracket+1] // Include brackets
		afterBracket := addressPart[closeBracket+1:]
		if afterBracket != "" && strings.HasPrefix(afterBracket, ":") {
			port = afterBracket[1:]
		} else {
			port = "9000"
		}
	} else if strings.Contains(addressPart, ":") {
		// Regular IPv4 or hostname with port
		lastColon := strings.LastIndex(addressPart, ":")
		ipAddress = addressPart[:lastColon]
		port = addressPart[lastColon+1:]
	} else {
		ipAddress = addressPart
		port = "9000" // Default libp2p port
	}

	return &SeedNode{
		NodeID:    nodeID, // May be empty for simple format
		IPAddress: ipAddress,
		Port:      port,
	}, nil
}

// GetSeedNodes parses all seeds into SeedNode structs
func (config *CLIConfig) GetSeedNodes() ([]*SeedNode, error) {
	var seedNodes []*SeedNode

	for _, seed := range config.Seeds {
		node, err := ParseSeedNode(seed)
		if err != nil {
			return nil, fmt.Errorf("failed to parse seed %s: %w", seed, err)
		}
		seedNodes = append(seedNodes, node)
	}

	return seedNodes, nil
}

// PrintUsage prints command line usage information
func PrintUsage() {
	fmt.Fprintf(os.Stderr, "Usage: %s [options]\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "\n🌑 Shadowy - Post-Quantum UTXO Blockchain Node\n")
	fmt.Fprintf(os.Stderr, "============================================\n\n")
	fmt.Fprintf(os.Stderr, "Options:\n")
	flag.PrintDefaults()
	fmt.Fprintf(os.Stderr, "\nWallet Commands:\n")
	fmt.Fprintf(os.Stderr, "  %s wallet info [--wallet-path PATH]\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "  %s wallet balance [--wallet-path PATH] [--api-port PORT]\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "  %s wallet send <to_address> <amount> <token_id> [fee] [--wallet-path PATH]\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "  %s wallet mint-token <ticker> <description> <max_mint> <max_decimals> [--wallet-path PATH]\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "\nNode Examples:\n")
	fmt.Fprintf(os.Stderr, "  %s --node\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "  %s --node --quiet-farming\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "  %s --node --seeds=12D3KooWABC...@192.168.1.100,12D3KooWDEF...@node2.example.com:9000\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "  %s --node --dirs=./plots,./proofs,/mnt/storage/farming\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "\nPlot Generation:\n")
	fmt.Fprintf(os.Stderr, "  %s --plot --plot-k 1000 --plot-dir ./plots\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "\nConfiguration:\n")
	fmt.Fprintf(os.Stderr, "  Config file: shadow.json (created automatically if missing)\n")
	fmt.Fprintf(os.Stderr, "  Command line flags override config file values\n")
	fmt.Fprintf(os.Stderr, "\nSeed Format:\n")
	fmt.Fprintf(os.Stderr, "  Seeds must be in format: peerid@ip_address[:port]\n")
	fmt.Fprintf(os.Stderr, "  - peerid: libp2p peer ID (e.g., '12D3KooW...')\n")
	fmt.Fprintf(os.Stderr, "  - ip_address: IPv4, IPv6, or hostname\n")
	fmt.Fprintf(os.Stderr, "  - port: optional, defaults to 9000\n")
	fmt.Fprintf(os.Stderr, "\nDirectories:\n")
	fmt.Fprintf(os.Stderr, "  Plot/proof directories are created automatically if missing\n")
	fmt.Fprintf(os.Stderr, "  Paths are converted to absolute paths\n")
}

// ValidateConfig performs additional validation on the parsed configuration
func (config *CLIConfig) ValidateConfig() error {
	// Validate seed nodes
	if len(config.Seeds) > 0 {
		_, err := config.GetSeedNodes()
		if err != nil {
			return fmt.Errorf("seed validation failed: %w", err)
		}
	}

	// Validate directories
	for i, dir := range config.Dirs {
		if err := validateDirectoryPath(dir); err != nil {
			return fmt.Errorf("directory validation failed for dir %d (%s): %w", i+1, dir, err)
		}
	}

	return nil
}

// String returns a string representation of the CLI configuration
func (config *CLIConfig) String() string {
	var parts []string

	if config.Quiet {
		parts = append(parts, "quiet=true")
	}

	if len(config.Seeds) > 0 {
		parts = append(parts, fmt.Sprintf("seeds=%d", len(config.Seeds)))
	}

	if len(config.Dirs) > 0 {
		parts = append(parts, fmt.Sprintf("dirs=%d", len(config.Dirs)))
	}

	if config.NodeMode {
		parts = append(parts, "node_mode=true")
	}

	if config.BlockchainDir != "./blockchain" {
		parts = append(parts, fmt.Sprintf("blockchain_dir=%s", config.BlockchainDir))
	}

	if len(parts) == 0 {
		return "default configuration"
	}

	return fmt.Sprintf("config(%s)", strings.Join(parts, ", "))
}
