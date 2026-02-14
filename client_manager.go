package algokit

import (
	"fmt"

	"github.com/algorand/go-algorand-sdk/v2/client/v2/algod"
	"github.com/algorand/go-algorand-sdk/v2/client/v2/indexer"
)

// ClientManager manages algod and indexer client connections.
type ClientManager struct {
	algod   *algod.Client
	indexer *indexer.Client
}

// AlgodConfig holds configuration for connecting to an algod node.
type AlgodConfig struct {
	Server string
	Token  string
}

// IndexerConfig holds configuration for connecting to an indexer node.
type IndexerConfig struct {
	Server string
	Token  string
}

// NetworkConfig holds configuration for connecting to Algorand network nodes.
type NetworkConfig struct {
	Algod   AlgodConfig
	Indexer *IndexerConfig
}

// NewClientManager creates a new ClientManager with the given configuration.
func NewClientManager(config NetworkConfig) (*ClientManager, error) {
	algodClient, err := algod.MakeClient(config.Algod.Server, config.Algod.Token)
	if err != nil {
		return nil, fmt.Errorf("failed to create algod client: %w", err)
	}

	cm := &ClientManager{
		algod: algodClient,
	}

	if config.Indexer != nil {
		indexerClient, err := indexer.MakeClient(config.Indexer.Server, config.Indexer.Token)
		if err != nil {
			return nil, fmt.Errorf("failed to create indexer client: %w", err)
		}
		cm.indexer = indexerClient
	}

	return cm, nil
}

// Algod returns the algod client.
func (cm *ClientManager) Algod() *algod.Client {
	return cm.algod
}

// Indexer returns the indexer client, or nil if not configured.
func (cm *ClientManager) Indexer() *indexer.Client {
	return cm.indexer
}

// MainNetConfig returns the default configuration for MainNet.
func MainNetConfig() NetworkConfig {
	return NetworkConfig{
		Algod: AlgodConfig{
			Server: "https://mainnet-api.algonode.cloud",
			Token:  "",
		},
		Indexer: &IndexerConfig{
			Server: "https://mainnet-idx.algonode.cloud",
			Token:  "",
		},
	}
}

// TestNetConfig returns the default configuration for TestNet.
func TestNetConfig() NetworkConfig {
	return NetworkConfig{
		Algod: AlgodConfig{
			Server: "https://testnet-api.algonode.cloud",
			Token:  "",
		},
		Indexer: &IndexerConfig{
			Server: "https://testnet-idx.algonode.cloud",
			Token:  "",
		},
	}
}

// LocalNetConfig returns the default configuration for LocalNet.
func LocalNetConfig() NetworkConfig {
	return NetworkConfig{
		Algod: AlgodConfig{
			Server: "http://localhost:4001",
			Token:  "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		},
		Indexer: &IndexerConfig{
			Server: "http://localhost:8980",
			Token:  "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		},
	}
}
