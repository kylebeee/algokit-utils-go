package algokit

import (
	"fmt"

	"github.com/algorand/go-algorand-sdk/v2/crypto"
	"github.com/algorand/go-algorand-sdk/v2/transaction"
	"github.com/algorand/go-algorand-sdk/v2/types"
)

// AccountManager manages accounts and their signers.
type AccountManager struct {
	signers map[types.Address]transaction.TransactionSigner
}

// NewAccountManager creates a new AccountManager.
func NewAccountManager() *AccountManager {
	return &AccountManager{
		signers: make(map[types.Address]transaction.TransactionSigner),
	}
}

// SetSigner associates a signer with an address.
func (am *AccountManager) SetSigner(address types.Address, signer transaction.TransactionSigner) {
	am.signers[address] = signer
}

// GetSigner returns the signer for the given address.
func (am *AccountManager) GetSigner(address types.Address) (transaction.TransactionSigner, error) {
	signer, ok := am.signers[address]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrNoSigner, address.String())
	}
	return signer, nil
}

// HasSigner returns true if a signer exists for the given address.
func (am *AccountManager) HasSigner(address types.Address) bool {
	_, ok := am.signers[address]
	return ok
}

// SetSignerFromAccount registers an account's private key as a signer.
func (am *AccountManager) SetSignerFromAccount(account crypto.Account) {
	signer := transaction.BasicAccountTransactionSigner{Account: account}
	am.signers[types.Address(account.Address)] = signer
}

// Random generates a new random account and registers it.
func (am *AccountManager) Random() (crypto.Account, error) {
	account := crypto.GenerateAccount()
	am.SetSignerFromAccount(account)
	return account, nil
}
