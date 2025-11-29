package cmd

import (
	"fmt"
	"shadowy/lib"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	nodeConfig = &lib.CLIConfig{}
)

var nodeCmd = &cobra.Command{
	Use:   "node",
	Short: "Run a blockchain node",
	Long: `Start a Shadowy blockchain node with P2P networking, consensus, and API.

The node will:
  • Connect to peers via mDNS (local) or seed nodes (remote)
  • Sync the blockchain from peers
  • Participate in consensus (if plots are available)
  • Serve HTTP API on the specified port`,
	Example: `  # Run with default settings
  shadowy node

  # Run with custom ports
  shadowy node --p2p-port 9000 --api-port 8080

  # Connect to a specific seed node
  shadowy node --seeds "12D3KooWABC...@69.48.206.20:80"

  # Run in museum mode (keep all proofs)
  shadowy node --proof-pruning-depth 0`,
	RunE: runNode,
}

func init() {
	rootCmd.AddCommand(nodeCmd)

	// Node-specific flags
	nodeCmd.Flags().BoolVar(&nodeConfig.Quiet, "quiet", false, "suppress verbose output")
	nodeCmd.Flags().BoolVar(&nodeConfig.QuietFarming, "quiet-farming", false, "suppress farming proof logs")
	nodeCmd.Flags().StringSliceVar(&nodeConfig.Seeds, "seeds", []string{}, "comma-separated seed nodes (peerid@ip:port)")
	nodeCmd.Flags().StringSliceVar(&nodeConfig.Dirs, "dirs", []string{"./plots"}, "plot directories")
	nodeCmd.Flags().StringVar(&nodeConfig.BlockchainDir, "blockchain-dir", "./blockchain", "blockchain data directory")
	nodeCmd.Flags().IntVar(&nodeConfig.P2PPort, "p2p-port", 9000, "P2P listen port")
	nodeCmd.Flags().IntVar(&nodeConfig.MempoolTxExpiryBlocks, "mempool-expiry", 2048, "transaction expiry in blocks")
	nodeCmd.Flags().IntVar(&nodeConfig.MempoolMaxSizeMB, "mempool-max-size", 300, "max mempool size in MB")
	nodeCmd.Flags().StringVar(&nodeConfig.APIKey, "api-key", "", "API key for write endpoints")
	nodeCmd.Flags().IntVar(&nodeConfig.ProofPruningDepth, "proof-pruning-depth", 10000, "keep proofs for last N blocks (0=keep all)")
	nodeCmd.Flags().BoolVar(&nodeConfig.EnableBitcoinRPC, "enable-bitcoin-rpc", false, "enable Bitcoin JSON-RPC compatibility")

	// Bind flags to viper for config file support
	viper.BindPFlag("quiet", nodeCmd.Flags().Lookup("quiet"))
	viper.BindPFlag("quiet_farming", nodeCmd.Flags().Lookup("quiet-farming"))
	viper.BindPFlag("seeds", nodeCmd.Flags().Lookup("seeds"))
	viper.BindPFlag("dirs", nodeCmd.Flags().Lookup("dirs"))
	viper.BindPFlag("blockchain_dir", nodeCmd.Flags().Lookup("blockchain-dir"))
	viper.BindPFlag("p2p_port", nodeCmd.Flags().Lookup("p2p-port"))
	viper.BindPFlag("mempool_tx_expiry_blocks", nodeCmd.Flags().Lookup("mempool-expiry"))
	viper.BindPFlag("mempool_max_size_mb", nodeCmd.Flags().Lookup("mempool-max-size"))
	viper.BindPFlag("api_key", nodeCmd.Flags().Lookup("api-key"))
	viper.BindPFlag("proof_pruning_depth", nodeCmd.Flags().Lookup("proof-pruning-depth"))
	viper.BindPFlag("enable_bitcoin_rpc", nodeCmd.Flags().Lookup("enable-bitcoin-rpc"))
}

func runNode(cmd *cobra.Command, args []string) error {
	// Merge viper config with flag values
	nodeConfig.NodeMode = true
	nodeConfig.WalletPassword = config.WalletPassword
	nodeConfig.WalletPath = config.WalletPath
	nodeConfig.APIPort = config.APIPort

	// Override from viper if not set by flags
	if !cmd.Flags().Changed("quiet") {
		nodeConfig.Quiet = viper.GetBool("quiet")
	}
	if !cmd.Flags().Changed("quiet-farming") {
		nodeConfig.QuietFarming = viper.GetBool("quiet_farming")
	}
	if !cmd.Flags().Changed("seeds") && viper.IsSet("seeds") {
		nodeConfig.Seeds = viper.GetStringSlice("seeds")
	}
	if !cmd.Flags().Changed("dirs") && viper.IsSet("dirs") {
		nodeConfig.Dirs = viper.GetStringSlice("dirs")
	}
	if !cmd.Flags().Changed("blockchain-dir") {
		nodeConfig.BlockchainDir = viper.GetString("blockchain_dir")
	}
	if !cmd.Flags().Changed("p2p-port") {
		nodeConfig.P2PPort = viper.GetInt("p2p_port")
	}
	if !cmd.Flags().Changed("mempool-expiry") {
		nodeConfig.MempoolTxExpiryBlocks = viper.GetInt("mempool_tx_expiry_blocks")
	}
	if !cmd.Flags().Changed("mempool-max-size") {
		nodeConfig.MempoolMaxSizeMB = viper.GetInt("mempool_max_size_mb")
	}
	if !cmd.Flags().Changed("api-key") && viper.IsSet("api_key") {
		nodeConfig.APIKey = viper.GetString("api_key")
	}
	if !cmd.Flags().Changed("proof-pruning-depth") {
		nodeConfig.ProofPruningDepth = viper.GetInt("proof_pruning_depth")
	}
	if !cmd.Flags().Changed("enable-bitcoin-rpc") {
		nodeConfig.EnableBitcoinRPC = viper.GetBool("enable_bitcoin_rpc")
	}

	// Validate seeds
	if len(nodeConfig.Seeds) > 0 {
		for i, seed := range nodeConfig.Seeds {
			if err := lib.ValidateSeedFormat(seed); err != nil {
				return fmt.Errorf("invalid seed %d (%s): %w", i+1, seed, err)
			}
		}
	}

	// Run the node
	return lib.RunNode(nodeConfig)
}
