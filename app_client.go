package algokit

import (
	"context"
	"fmt"

	"github.com/algorand/go-algorand-sdk/v2/abi"
	"github.com/algorand/go-algorand-sdk/v2/client/v2/algod"
	"github.com/algorand/go-algorand-sdk/v2/transaction"
	"github.com/algorand/go-algorand-sdk/v2/types"
)

// AppClient provides typed interaction with a deployed application.
type AppClient struct {
	appID         uint64
	appSpec       *Arc56Contract
	algod         *algod.Client
	algorand      *AlgorandClient
	defaultSender types.Address
	defaultSigner transaction.TransactionSigner
	appName       string
}

// NewAppClient creates a new AppClient with the given parameters.
func NewAppClient(params AppClientParams) (*AppClient, error) {
	if params.AppSpec == nil {
		return nil, ErrInvalidAppSpec
	}

	algodClient := params.Algorand.Algod()

	return &AppClient{
		appID:         params.AppID,
		appSpec:       params.AppSpec,
		algod:         algodClient,
		algorand:      params.Algorand,
		defaultSender: params.DefaultSender,
		defaultSigner: params.DefaultSigner,
		appName:       params.AppName,
	}, nil
}

// AppID returns the application ID.
func (c *AppClient) AppID() uint64 {
	return c.appID
}

// AppSpec returns the ARC-56 application specification.
func (c *AppClient) AppSpec() *Arc56Contract {
	return c.appSpec
}

// AppAddress returns the application's escrow address.
func (c *AppClient) AppAddress() types.Address {
	return GetAppAddress(c.appID)
}

// Algod returns the underlying algod client.
func (c *AppClient) Algod() *algod.Client {
	return c.algod
}

// Send calls an ABI method and waits for confirmation.
func (c *AppClient) Send(ctx context.Context, params AppCallSendParams) (*SendAppTransactionResult, error) {
	method, err := c.getABIMethod(params.MethodName)
	if err != nil {
		return nil, err
	}

	sender := params.Sender
	if sender.IsZero() {
		sender = c.defaultSender
	}
	if sender.IsZero() {
		return nil, fmt.Errorf("%w for method %s", ErrNoSender, params.MethodName)
	}

	signer := params.Signer
	if signer == nil {
		signer = c.defaultSigner
	}
	if signer == nil {
		var signerErr error
		signer, signerErr = c.algorand.Account().GetSigner(sender)
		if signerErr != nil {
			return nil, fmt.Errorf("%w for method %s", ErrNoSigner, params.MethodName)
		}
	}

	composer := NewTransactionComposer(c.algod)
	err = composer.AddMethodCall(ctx, MethodCallParams{
		AppID:             c.appID,
		Method:            method,
		MethodArgs:        params.MethodArgs,
		Sender:            sender,
		Signer:            signer,
		OnComplete:        params.OnComplete,
		Note:              params.Note,
		Lease:             params.Lease,
		BoxReferences:     params.BoxReferences,
		AccountReferences: params.AccountReferences,
		AppReferences:     params.AppReferences,
		AssetReferences:   params.AssetReferences,
		ApprovalProgram:   params.ApprovalProgram,
		ClearProgram:      params.ClearProgram,
		GlobalSchema:      params.GlobalSchema,
		LocalSchema:       params.LocalSchema,
		ExtraPages:        params.ExtraPages,
		ExtraFee:          params.ExtraFee,
		StaticFee:         params.StaticFee,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to add method call: %w", err)
	}

	result, err := composer.Execute(ctx, params.SendParams.MaxRoundsToWaitForConfirmation)
	if err != nil {
		return nil, &AppCallError{
			AppID:  c.appID,
			Method: params.MethodName,
			Cause:  err,
		}
	}

	sendResult := &SendAppTransactionResult{
		ConfirmedRound: result.ConfirmedRound,
	}

	if len(result.TxIDs) > 0 {
		sendResult.TxID = result.TxIDs[0]
	}

	if len(result.MethodResults) > 0 {
		mr := result.MethodResults[0]
		sendResult.ABIReturn = mr.ReturnValue
		sendResult.RawReturnValue = mr.RawReturnValue
		sendResult.Confirmation = mr.TransactionInfo
	}

	return sendResult, nil
}

// CreateTransaction creates an unsigned ABI method call transaction.
func (c *AppClient) CreateTransaction(ctx context.Context, params AppCallSendParams) ([]transaction.TransactionWithSigner, error) {
	method, err := c.getABIMethod(params.MethodName)
	if err != nil {
		return nil, err
	}

	sender := params.Sender
	if sender.IsZero() {
		sender = c.defaultSender
	}

	signer := params.Signer
	if signer == nil {
		signer = c.defaultSigner
	}

	composer := NewTransactionComposer(c.algod)
	err = composer.AddMethodCall(ctx, MethodCallParams{
		AppID:             c.appID,
		Method:            method,
		MethodArgs:        params.MethodArgs,
		Sender:            sender,
		Signer:            signer,
		OnComplete:        params.OnComplete,
		Note:              params.Note,
		BoxReferences:     params.BoxReferences,
		AccountReferences: params.AccountReferences,
		AppReferences:     params.AppReferences,
		AssetReferences:   params.AssetReferences,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create transaction: %w", err)
	}

	return composer.BuildGroup()
}

// GlobalState returns a GlobalStateAccessor for this app.
func (c *AppClient) GlobalState() *GlobalStateAccessor {
	return NewGlobalStateAccessor(c.algod, c.appID, c.appSpec)
}

// LocalState returns a LocalStateAccessor for this app and account.
func (c *AppClient) LocalState(address types.Address) *LocalStateAccessor {
	return NewLocalStateAccessor(c.algod, c.appID, address, c.appSpec)
}

// BoxState returns a BoxStateAccessor for this app.
func (c *AppClient) BoxState() *BoxStateAccessor {
	return NewBoxStateAccessor(c.algod, c.appID, c.appSpec)
}

// NewComposer creates a TransactionComposer pre-configured for this app.
func (c *AppClient) NewComposer() *TransactionComposer {
	return NewTransactionComposer(c.algod)
}

func (c *AppClient) getABIMethod(name string) (abi.Method, error) {
	for _, m := range c.appSpec.Methods {
		if m.Name == name {
			return m.ToABIMethod()
		}
	}
	return abi.Method{}, fmt.Errorf("%w: %s", ErrMethodNotFound, name)
}

// AppCallSendParams contains parameters for an app call.
type AppCallSendParams struct {
	MethodName        string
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
	SendParams        SendParams
}
