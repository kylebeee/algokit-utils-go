package algokit

import (
	"context"
	"fmt"
	"strings"

	"github.com/algorand/go-algorand-sdk/v2/client/v2/algod"
	sdkTransaction "github.com/algorand/go-algorand-sdk/v2/transaction"
)

// AssetManager provides asset-related operations.
type AssetManager struct {
	algod *algod.Client
}

// NewAssetManager creates a new AssetManager.
func NewAssetManager(algod *algod.Client) *AssetManager {
	return &AssetManager{algod: algod}
}

// OptIn opts an account into an asset.
func (am *AssetManager) OptIn(ctx context.Context, params AssetOptInParams) (*SendTransactionResult, error) {
	sp, err := am.algod.SuggestedParams().Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get suggested params: %w", err)
	}

	txn, err := sdkTransaction.MakeAssetTransferTxn(
		params.Sender.String(),
		params.Sender.String(),
		0,
		params.Note,
		sp,
		"",
		params.AssetID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create opt-in txn: %w", err)
	}

	return SendTransaction(ctx, am.algod, txn, params.Signer, params.SendParams)
}

// Transfer transfers an asset between accounts.
func (am *AssetManager) Transfer(ctx context.Context, params AssetTransferParams) (*SendTransactionResult, error) {
	sp, err := am.algod.SuggestedParams().Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get suggested params: %w", err)
	}

	closeRemainderTo := ""
	if !params.CloseRemainderTo.IsZero() {
		closeRemainderTo = params.CloseRemainderTo.String()
	}

	txn, err := sdkTransaction.MakeAssetTransferTxn(
		params.Sender.String(),
		params.Receiver.String(),
		params.Amount,
		params.Note,
		sp,
		closeRemainderTo,
		params.AssetID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create transfer txn: %w", err)
	}

	return SendTransaction(ctx, am.algod, txn, params.Signer, params.SendParams)
}

// Create creates a new asset.
func (am *AssetManager) Create(ctx context.Context, params AssetCreateParams) (*SendTransactionResult, error) {
	sp, err := am.algod.SuggestedParams().Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get suggested params: %w", err)
	}

	manager := ""
	reserve := ""
	freeze := ""
	clawback := ""

	if !params.Manager.IsZero() {
		manager = params.Manager.String()
	}
	if !params.Reserve.IsZero() {
		reserve = params.Reserve.String()
	}
	if !params.Freeze.IsZero() {
		freeze = params.Freeze.String()
	}
	if !params.Clawback.IsZero() {
		clawback = params.Clawback.String()
	}

	// MakeAssetCreateTxn expects metadataHash as a string
	metadataHash := string(params.MetadataHash[:])
	metadataHash = strings.TrimRight(metadataHash, "\x00")

	txn, err := sdkTransaction.MakeAssetCreateTxn(
		params.Sender.String(),
		params.Note,
		sp,
		params.Total,
		params.Decimals,
		params.DefaultFrozen,
		manager,
		reserve,
		freeze,
		clawback,
		params.UnitName,
		params.AssetName,
		params.URL,
		metadataHash,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create asset txn: %w", err)
	}

	return SendTransaction(ctx, am.algod, txn, params.Signer, params.SendParams)
}

// AssetInfo contains information about an asset.
type AssetInfo struct {
	AssetID       uint64
	Total         uint64
	Decimals      uint64
	DefaultFrozen bool
	UnitName      string
	AssetName     string
	URL           string
	Manager       string
	Reserve       string
	Freeze        string
	Clawback      string
	Creator       string
}

// GetInfo fetches asset information by ID.
func (am *AssetManager) GetInfo(ctx context.Context, assetID uint64) (*AssetInfo, error) {
	result, err := am.algod.GetAssetByID(assetID).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get asset info: %w", err)
	}

	return &AssetInfo{
		AssetID:       assetID,
		Total:         result.Params.Total,
		Decimals:      result.Params.Decimals,
		DefaultFrozen: result.Params.DefaultFrozen,
		UnitName:      result.Params.UnitName,
		AssetName:     result.Params.Name,
		URL:           result.Params.Url,
		Manager:       result.Params.Manager,
		Reserve:       result.Params.Reserve,
		Freeze:        result.Params.Freeze,
		Clawback:      result.Params.Clawback,
		Creator:       result.Params.Creator,
	}, nil
}
