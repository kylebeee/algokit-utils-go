package algokit

import (
	"context"
	"encoding/base64"
	"fmt"

	"github.com/algorand/go-algorand-sdk/v2/client/v2/algod"
	"github.com/algorand/go-algorand-sdk/v2/transaction"
	"github.com/algorand/go-algorand-sdk/v2/types"
)

// AppFactory creates and deploys application instances.
type AppFactory struct {
	appSpec       *Arc56Contract
	algod         *algod.Client
	algorand      *AlgorandClient
	defaultSender types.Address
	defaultSigner transaction.TransactionSigner
	appName       string
	version       string
	updatable     *bool
	deletable     *bool
}

// NewAppFactory creates a new AppFactory.
func NewAppFactory(params AppFactoryParams) (*AppFactory, error) {
	if params.AppSpec == nil {
		return nil, ErrInvalidAppSpec
	}

	algodClient := params.Algorand.Algod()

	appName := params.AppName
	if appName == "" {
		appName = params.AppSpec.Name
	}

	version := params.Version
	if version == "" {
		version = "1.0"
	}

	return &AppFactory{
		appSpec:       params.AppSpec,
		algod:         algodClient,
		algorand:      params.Algorand,
		defaultSender: params.DefaultSender,
		defaultSigner: params.DefaultSigner,
		appName:       appName,
		version:       version,
		updatable:     params.Updatable,
		deletable:     params.Deletable,
	}, nil
}

// Algod returns the underlying algod client.
func (f *AppFactory) Algod() *algod.Client {
	return f.algod
}

// Create deploys a new application instance.
func (f *AppFactory) Create(ctx context.Context, params AppFactoryCreateParams) (*AppClient, *SendAppTransactionResult, error) {
	approvalProgram, clearProgram, err := f.getPrograms(ctx)
	if err != nil {
		return nil, nil, err
	}

	sender := params.Sender
	if sender.IsZero() {
		sender = f.defaultSender
	}
	if sender.IsZero() {
		return nil, nil, ErrNoSender
	}

	signer := params.Signer
	if signer == nil {
		signer = f.defaultSigner
	}
	if signer == nil {
		var signerErr error
		signer, signerErr = f.algorand.Account().GetSigner(sender)
		if signerErr != nil {
			return nil, nil, ErrNoSigner
		}
	}

	onComplete := params.OnComplete
	if onComplete == 0 {
		onComplete = types.NoOpOC
	}

	callParams := AppCallSendParams{
		MethodName:        params.MethodName,
		MethodArgs:        params.MethodArgs,
		Sender:            sender,
		Signer:            signer,
		OnComplete:        onComplete,
		Note:              params.Note,
		BoxReferences:     params.BoxReferences,
		AccountReferences: params.AccountReferences,
		AppReferences:     params.AppReferences,
		AssetReferences:   params.AssetReferences,
		ApprovalProgram:   approvalProgram,
		ClearProgram:      clearProgram,
		GlobalSchema: types.StateSchema{
			NumUint:      f.appSpec.State.Schema.Global.Ints,
			NumByteSlice: f.appSpec.State.Schema.Global.Bytes,
		},
		LocalSchema: types.StateSchema{
			NumUint:      f.appSpec.State.Schema.Local.Ints,
			NumByteSlice: f.appSpec.State.Schema.Local.Bytes,
		},
		ExtraPages: params.ExtraPages,
		SendParams: params.SendParams,
	}

	// For bare calls (no method), use a simpler path
	if params.MethodName == "" {
		return f.createBare(ctx, sender, signer, approvalProgram, clearProgram, params)
	}

	// Create a temporary client with appID 0 for creation
	tempClient := &AppClient{
		appID:         0,
		appSpec:       f.appSpec,
		algod:         f.algod,
		algorand:      f.algorand,
		defaultSender: sender,
		defaultSigner: signer,
	}

	result, err := tempClient.Send(ctx, callParams)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create application: %w", err)
	}

	appID := result.Confirmation.ApplicationIndex
	client, err := NewAppClient(AppClientParams{
		AppID:         appID,
		AppSpec:       f.appSpec,
		Algorand:      f.algorand,
		DefaultSender: sender,
		DefaultSigner: signer,
		AppName:       f.appName,
	})
	if err != nil {
		return nil, nil, err
	}

	return client, result, nil
}

func (f *AppFactory) createBare(ctx context.Context, sender types.Address, signer transaction.TransactionSigner, approvalProgram, clearProgram []byte, params AppFactoryCreateParams) (*AppClient, *SendAppTransactionResult, error) {
	sp, err := f.algod.SuggestedParams().Do(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get suggested params: %w", err)
	}

	txn, err := transaction.MakeApplicationCreateTxWithBoxes(
		false,
		approvalProgram,
		clearProgram,
		types.StateSchema{
			NumUint:      f.appSpec.State.Schema.Global.Ints,
			NumByteSlice: f.appSpec.State.Schema.Global.Bytes,
		},
		types.StateSchema{
			NumUint:      f.appSpec.State.Schema.Local.Ints,
			NumByteSlice: f.appSpec.State.Schema.Local.Bytes,
		},
		params.ExtraPages,
		nil, nil, nil, nil, nil,
		sp,
		sender,
		params.Note,
		types.Digest{},
		[32]byte{},
		types.Address{},
	)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create app creation txn: %w", err)
	}

	result, err := SendTransaction(ctx, f.algod, txn, signer, params.SendParams)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to send app creation txn: %w", err)
	}

	appID := result.Confirmation.ApplicationIndex
	client, err := NewAppClient(AppClientParams{
		AppID:         appID,
		AppSpec:       f.appSpec,
		Algorand:      f.algorand,
		DefaultSender: sender,
		DefaultSigner: signer,
		AppName:       f.appName,
	})
	if err != nil {
		return nil, nil, err
	}

	appResult := &SendAppTransactionResult{
		TxID:           result.TxID,
		ConfirmedRound: result.ConfirmedRound,
		Transaction:    result.Transaction,
		Confirmation:   result.Confirmation,
	}

	return client, appResult, nil
}

func (f *AppFactory) getPrograms(ctx context.Context) ([]byte, []byte, error) {
	// Try compiled bytecode first
	if f.appSpec.ByteCode != nil {
		approval, err := f.appSpec.ByteCode.GetApprovalBytes()
		if err != nil {
			return nil, nil, fmt.Errorf("failed to decode approval bytecode: %w", err)
		}
		clear, err := f.appSpec.ByteCode.GetClearBytes()
		if err != nil {
			return nil, nil, fmt.Errorf("failed to decode clear bytecode: %w", err)
		}
		return approval, clear, nil
	}

	// Try compiling source
	if f.appSpec.Source != nil {
		approvalSource, err := base64.StdEncoding.DecodeString(f.appSpec.Source.Approval)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to decode approval source: %w", err)
		}

		clearSource, err := base64.StdEncoding.DecodeString(f.appSpec.Source.Clear)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to decode clear source: %w", err)
		}

		compiledApproval, err := NewAppManager(f.algod).CompileTeal(ctx, string(approvalSource))
		if err != nil {
			return nil, nil, fmt.Errorf("failed to compile approval program: %w", err)
		}

		compiledClear, err := NewAppManager(f.algod).CompileTeal(ctx, string(clearSource))
		if err != nil {
			return nil, nil, fmt.Errorf("failed to compile clear program: %w", err)
		}

		return compiledApproval.Compiled, compiledClear.Compiled, nil
	}

	return nil, nil, fmt.Errorf("no bytecode or source available in app spec")
}

// AppFactoryCreateParams contains parameters for creating an app via factory.
type AppFactoryCreateParams struct {
	MethodName        string
	MethodArgs        []interface{}
	Sender            types.Address
	Signer            transaction.TransactionSigner
	OnComplete        types.OnCompletion
	Note              []byte
	BoxReferences     []types.AppBoxReference
	AccountReferences []string
	AppReferences     []uint64
	AssetReferences   []uint64
	ExtraPages        uint32
	SendParams        SendParams
}
