package algokit

import (
	"github.com/algorand/go-algorand-sdk/v2/client/v2/common/models"
	"github.com/algorand/go-algorand-sdk/v2/transaction"
	"github.com/algorand/go-algorand-sdk/v2/types"
)

// CallParams holds typed parameters for a smart contract method call.
// T is the type of the method arguments struct.
type CallParams[T any] struct {
	Args              T
	Sender            types.Address
	Signer            transaction.TransactionSigner
	Note              []byte
	Lease             [32]byte
	BoxReferences     []types.AppBoxReference
	AccountReferences []string
	AppReferences     []uint64
	AssetReferences   []uint64
	ExtraFee          uint64 // Extra fee in microAlgos to cover inner transactions
	StaticFee         uint64 // Static fee in microAlgos (overrides computed fee)
	SendParams        SendParams
	OnComplete        types.OnCompletion
}

// FactoryCreateCallParams holds typed parameters for creating a contract instance via a factory method.
// T is the type of the method arguments struct.
type FactoryCreateCallParams[T any] struct {
	Args              T
	Sender            types.Address
	Signer            transaction.TransactionSigner
	OnComplete        types.OnCompletion
	Note              []byte
	Lease             [32]byte
	BoxReferences     []types.AppBoxReference
	AccountReferences []string
	AppReferences     []uint64
	AssetReferences   []uint64
	ExtraPages        uint32
	ExtraFee          uint64
	StaticFee         uint64
	SendParams        SendParams
}

// CreateParams holds parameters for creating a new application.
type CreateParams struct {
	Sender            types.Address
	Signer            transaction.TransactionSigner
	ApprovalProgram   []byte
	ClearProgram      []byte
	GlobalSchema      types.StateSchema
	LocalSchema       types.StateSchema
	ExtraPages        uint32
	Note              []byte
	Lease             [32]byte
	BoxReferences     []types.AppBoxReference
	AccountReferences []string
	AppReferences     []uint64
	AssetReferences   []uint64
	SendParams        SendParams
	OnComplete        types.OnCompletion
}

// UpdateParams holds parameters for updating an application.
type UpdateParams struct {
	Sender          types.Address
	Signer          transaction.TransactionSigner
	ApprovalProgram []byte
	ClearProgram    []byte
	Note            []byte
	Lease           [32]byte
	BoxReferences   []types.AppBoxReference
	SendParams      SendParams
}

// DeleteParams holds parameters for deleting an application.
type DeleteParams struct {
	Sender     types.Address
	Signer     transaction.TransactionSigner
	Note       []byte
	Lease      [32]byte
	SendParams SendParams
}

// SendParams controls how transactions are sent to the network.
type SendParams struct {
	MaxFee                         *uint64
	PopulateAppCallResources       bool
	MaxRoundsToWaitForConfirmation uint64
	SuppressLog                    bool
}

// SendAppTransactionResult contains the result of sending an application transaction.
type SendAppTransactionResult struct {
	TxID            string
	ConfirmedRound  uint64
	Transaction     types.Transaction
	Confirmation    models.PendingTransactionInfoResponse
	ABIReturn       interface{}
	RawReturnValue  []byte
	GroupID         string
}

// SendTransactionResult contains the result of sending any transaction.
type SendTransactionResult struct {
	TxID           string
	ConfirmedRound uint64
	Transaction    types.Transaction
	Confirmation   models.PendingTransactionInfoResponse
}

// AppClientParams holds parameters for creating an AppClient.
type AppClientParams struct {
	AppID         uint64
	AppSpec       *Arc56Contract
	Algorand      *AlgorandClient
	DefaultSender types.Address
	DefaultSigner transaction.TransactionSigner
	AppName       string
}

// AppFactoryParams holds parameters for creating an AppFactory.
type AppFactoryParams struct {
	AppSpec       *Arc56Contract
	Algorand      *AlgorandClient
	DefaultSender types.Address
	DefaultSigner transaction.TransactionSigner
	AppName       string
	Version       string
	Updatable     *bool
	Deletable     *bool
}

// DeployParams holds parameters for deploying an application.
type DeployParams struct {
	Sender            types.Address
	Signer            transaction.TransactionSigner
	CreateParams      *CreateParams
	UpdateParams      *UpdateParams
	DeleteParams      *DeleteParams
	OnSchemaBreak     OnSchemaBreak
	OnUpdate          OnUpdate
	ExistingDeployments *AppLookup
	PopulateAppCallResources bool
}

// OnSchemaBreak defines the action to take when the schema breaks.
type OnSchemaBreak int

const (
	OnSchemaBreakFail    OnSchemaBreak = iota
	OnSchemaBreakReplace
	OnSchemaBreakAppend
)

// OnUpdate defines the action to take when the app needs updating.
type OnUpdate int

const (
	OnUpdateFail    OnUpdate = iota
	OnUpdateUpdate
	OnUpdateReplace
	OnUpdateAppend
)

// DeployResult contains the result of a deployment.
type DeployResult struct {
	AppID           uint64
	AppAddress      types.Address
	Confirmation    models.PendingTransactionInfoResponse
	OperationPerformed string
	Transaction     types.Transaction
	TxID            string
	CompiledApproval *CompiledTeal
	CompiledClear   *CompiledTeal
}

// CompiledTeal represents compiled TEAL code.
type CompiledTeal struct {
	Teal       string
	Compiled   []byte
	CompiledHash string
	SourceMap  interface{}
}

// AppLookup holds deployed app information.
type AppLookup struct {
	Creator types.Address
	Apps    map[string]AppMetadata
}

// AppMetadata holds metadata about a deployed app.
type AppMetadata struct {
	AppID         uint64
	AppAddress    types.Address
	Name          string
	Version       string
	Updatable     bool
	Deletable     bool
	CreatedRound  uint64
	UpdatedRound  uint64
	Deleted       bool
}

// PaymentParams holds parameters for a payment transaction.
type PaymentParams struct {
	Sender     types.Address
	Signer     transaction.TransactionSigner
	Receiver   types.Address
	Amount     AlgoAmount
	Note       []byte
	Lease      [32]byte
	CloseRemainderTo types.Address
	SendParams SendParams
}

// AssetCreateParams holds parameters for creating an asset.
type AssetCreateParams struct {
	Sender         types.Address
	Signer         transaction.TransactionSigner
	Total          uint64
	Decimals       uint32
	DefaultFrozen  bool
	UnitName       string
	AssetName      string
	URL            string
	MetadataHash   [32]byte
	Manager        types.Address
	Reserve        types.Address
	Freeze         types.Address
	Clawback       types.Address
	Note           []byte
	Lease          [32]byte
	SendParams     SendParams
}

// AssetOptInParams holds parameters for opting into an asset.
type AssetOptInParams struct {
	Sender     types.Address
	Signer     transaction.TransactionSigner
	AssetID    uint64
	Note       []byte
	Lease      [32]byte
	SendParams SendParams
}

// AssetTransferParams holds parameters for transferring an asset.
type AssetTransferParams struct {
	Sender     types.Address
	Signer     transaction.TransactionSigner
	AssetID    uint64
	Receiver   types.Address
	Amount     uint64
	CloseRemainderTo types.Address
	Note       []byte
	Lease      [32]byte
	SendParams SendParams
}
