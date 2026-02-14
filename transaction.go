package algokit

import (
	"context"
	"fmt"

	"github.com/algorand/go-algorand-sdk/v2/client/v2/algod"
	sdkTransaction "github.com/algorand/go-algorand-sdk/v2/transaction"
	"github.com/algorand/go-algorand-sdk/v2/types"
)

// MakePaymentTxn creates a payment transaction.
func MakePaymentTxn(ctx context.Context, algod *algod.Client, params PaymentParams) (types.Transaction, error) {
	sp, err := algod.SuggestedParams().Do(ctx)
	if err != nil {
		return types.Transaction{}, fmt.Errorf("failed to get suggested params: %w", err)
	}

	txn, err := sdkTransaction.MakePaymentTxn(
		params.Sender.String(),
		params.Receiver.String(),
		params.Amount.MicroAlgos(),
		params.Note,
		params.CloseRemainderTo.String(),
		sp,
	)
	if err != nil {
		return types.Transaction{}, fmt.Errorf("failed to make payment txn: %w", err)
	}

	if params.Lease != [32]byte{} {
		txn.AddLease(params.Lease, 0)
	}

	return txn, nil
}

// SendPayment creates, signs, and sends a payment transaction.
func SendPayment(ctx context.Context, algod *algod.Client, params PaymentParams) (*SendTransactionResult, error) {
	txn, err := MakePaymentTxn(ctx, algod, params)
	if err != nil {
		return nil, err
	}

	return SendTransaction(ctx, algod, txn, params.Signer, params.SendParams)
}

// SendTransaction signs and sends a transaction.
func SendTransaction(ctx context.Context, algod *algod.Client, txn types.Transaction, signer sdkTransaction.TransactionSigner, sendParams SendParams) (*SendTransactionResult, error) {
	if signer == nil {
		return nil, ErrNoSigner
	}

	// Sign
	txGroup := []types.Transaction{txn}
	signedTxns, err := signer.SignTransactions(txGroup, []int{0})
	if err != nil {
		return nil, fmt.Errorf("failed to sign transaction: %w", err)
	}

	// Send
	txID, err := algod.SendRawTransaction(signedTxns[0]).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrTransactionFailed, err)
	}

	// Wait for confirmation
	waitRounds := sendParams.MaxRoundsToWaitForConfirmation
	if waitRounds == 0 {
		waitRounds = 5
	}

	confirmation, err := sdkTransaction.WaitForConfirmation(algod, txID, waitRounds, ctx)
	if err != nil {
		return nil, fmt.Errorf("failed waiting for confirmation: %w", err)
	}

	return &SendTransactionResult{
		TxID:           txID,
		ConfirmedRound: confirmation.ConfirmedRound,
		Transaction:    txn,
		Confirmation:   confirmation,
	}, nil
}

// GetSuggestedParams fetches the current suggested transaction parameters.
func GetSuggestedParams(ctx context.Context, algod *algod.Client) (types.SuggestedParams, error) {
	return algod.SuggestedParams().Do(ctx)
}
