package algokit

import (
	"github.com/algorand/go-algorand-sdk/v2/client/v2/algod"
)

// AlgorandClient is the main entry point for interacting with Algorand.
type AlgorandClient struct {
	client  *ClientManager
	account *AccountManager
	app     *AppManager
}

// NewAlgorandClient creates a new AlgorandClient with the given network configuration.
func NewAlgorandClient(config NetworkConfig) (*AlgorandClient, error) {
	cm, err := NewClientManager(config)
	if err != nil {
		return nil, err
	}

	ac := &AlgorandClient{
		client:  cm,
		account: NewAccountManager(),
	}
	ac.app = NewAppManager(cm.Algod())

	return ac, nil
}

// MainNet creates an AlgorandClient configured for MainNet.
func MainNet() (*AlgorandClient, error) {
	return NewAlgorandClient(MainNetConfig())
}

// TestNet creates an AlgorandClient configured for TestNet.
func TestNet() (*AlgorandClient, error) {
	return NewAlgorandClient(TestNetConfig())
}

// LocalNet creates an AlgorandClient configured for LocalNet.
func LocalNet() (*AlgorandClient, error) {
	return NewAlgorandClient(LocalNetConfig())
}

// Client returns the ClientManager.
func (ac *AlgorandClient) Client() *ClientManager {
	return ac.client
}

// Account returns the AccountManager.
func (ac *AlgorandClient) Account() *AccountManager {
	return ac.account
}

// App returns the AppManager.
func (ac *AlgorandClient) App() *AppManager {
	return ac.app
}

// Algod returns the underlying algod client.
func (ac *AlgorandClient) Algod() *algod.Client {
	return ac.client.Algod()
}
