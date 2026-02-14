package algokit

import (
	"context"
	"fmt"

	"github.com/algorand/go-algorand-sdk/v2/abi"
	"github.com/algorand/go-algorand-sdk/v2/client/v2/algod"
	"github.com/algorand/go-algorand-sdk/v2/transaction"
	"github.com/algorand/go-algorand-sdk/v2/types"
)

// TransactionComposer builds and executes atomic transaction groups.
type TransactionComposer struct {
	algod *algod.Client
	atc   transaction.AtomicTransactionComposer
}

// NewTransactionComposer creates a new TransactionComposer.
func NewTransactionComposer(algod *algod.Client) *TransactionComposer {
	return &TransactionComposer{
		algod: algod,
	}
}

// AddTransaction adds a plain transaction to the group.
func (tc *TransactionComposer) AddTransaction(txn types.Transaction, signer transaction.TransactionSigner) *TransactionComposer {
	tc.atc.AddTransaction(transaction.TransactionWithSigner{
		Txn:    txn,
		Signer: signer,
	})
	return tc
}

// AddMethodCall adds an ABI method call to the group.
func (tc *TransactionComposer) AddMethodCall(ctx context.Context, params MethodCallParams) error {
	sp, err := tc.algod.SuggestedParams().Do(ctx)
	if err != nil {
		return fmt.Errorf("failed to get suggested params: %w", err)
	}

	// Apply extra fee for inner transactions
	if params.ExtraFee > 0 {
		sp.Fee = types.MicroAlgos(params.ExtraFee + 1000)
		sp.FlatFee = true
	}
	if params.StaticFee > 0 {
		sp.Fee = types.MicroAlgos(params.StaticFee)
		sp.FlatFee = true
	}

	addParams := transaction.AddMethodCallParams{
		AppID:           params.AppID,
		Method:          params.Method,
		MethodArgs:      params.MethodArgs,
		Sender:          params.Sender,
		SuggestedParams: sp,
		OnComplete:      params.OnComplete,
		Signer:          params.Signer,
		Note:            params.Note,
		Lease:           params.Lease,
		ForeignApps:     params.AppReferences,
		ForeignAssets:   params.AssetReferences,
		ForeignAccounts: params.AccountReferences,
		BoxReferences:   params.BoxReferences,
		ApprovalProgram: params.ApprovalProgram,
		ClearProgram:    params.ClearProgram,
		GlobalSchema:    params.GlobalSchema,
		LocalSchema:     params.LocalSchema,
		ExtraPages:      params.ExtraPages,
	}

	return tc.atc.AddMethodCall(addParams)
}

// BuildGroup builds the transaction group.
func (tc *TransactionComposer) BuildGroup() ([]transaction.TransactionWithSigner, error) {
	return tc.atc.BuildGroup()
}

// Execute signs, sends, and waits for confirmation of the transaction group.
func (tc *TransactionComposer) Execute(ctx context.Context, waitRounds uint64) (*ComposerExecuteResult, error) {
	if waitRounds == 0 {
		waitRounds = 5
	}
	result, err := tc.atc.Execute(tc.algod, ctx, waitRounds)
	if err != nil {
		return nil, fmt.Errorf("failed to execute transaction group: %w", err)
	}

	return &ComposerExecuteResult{
		ConfirmedRound: result.ConfirmedRound,
		TxIDs:          result.TxIDs,
		MethodResults:  result.MethodResults,
	}, nil
}

// MethodCallParams contains parameters for adding a method call to a composer.
type MethodCallParams struct {
	AppID             uint64
	Method            abi.Method
	MethodArgs        []interface{}
	Sender            types.Address
	Signer            transaction.TransactionSigner
	OnComplete        types.OnCompletion
	Note              []byte
	Lease             [32]byte
	BoxReferences     []types.AppBoxReference
	AccountReferences []string
	AppReferences     []uint64
	AssetReferences   []uint64
	ApprovalProgram   []byte
	ClearProgram      []byte
	GlobalSchema      types.StateSchema
	LocalSchema       types.StateSchema
	ExtraPages        uint32
	ExtraFee          uint64 // Extra fee in microAlgos to cover inner transactions
	StaticFee         uint64 // Static fee in microAlgos (overrides computed fee)
}

// ComposerExecuteResult contains the result of executing a transaction group.
type ComposerExecuteResult struct {
	ConfirmedRound uint64
	TxIDs          []string
	MethodResults  []transaction.ABIMethodResult
}
