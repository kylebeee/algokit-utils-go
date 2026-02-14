package algokit

import (
	"context"
	"encoding/base64"
	"fmt"

	"github.com/algorand/go-algorand-sdk/v2/client/v2/algod"
	"github.com/algorand/go-algorand-sdk/v2/crypto"
	"github.com/algorand/go-algorand-sdk/v2/types"
)

// AppManager provides methods for querying application information.
type AppManager struct {
	algod *algod.Client
}

// NewAppManager creates a new AppManager.
func NewAppManager(algod *algod.Client) *AppManager {
	return &AppManager{algod: algod}
}

// AppInfo contains information about an application.
type AppInfo struct {
	AppID                 uint64
	AppAddress            types.Address
	ApprovalProgram       []byte
	ClearStateProgram     []byte
	Creator               string
	GlobalState           map[string]TealValue
	GlobalStateSchema     types.StateSchema
	LocalStateSchema      types.StateSchema
	ExtraProgramPages     uint64
}

// TealValue represents a TEAL key-value pair value.
type TealValue struct {
	Type  uint64
	Uint  uint64
	Bytes []byte
}

// GetByID fetches application information by app ID.
func (am *AppManager) GetByID(ctx context.Context, appID uint64) (*AppInfo, error) {
	result, err := am.algod.GetApplicationByID(appID).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w: %d: %v", ErrAppNotFound, appID, err)
	}

	appAddress := GetAppAddress(appID)

	globalState := make(map[string]TealValue)
	for _, kv := range result.Params.GlobalState {
		key, _ := base64.StdEncoding.DecodeString(kv.Key)
		tv := TealValue{
			Type: kv.Value.Type,
			Uint: kv.Value.Uint,
		}
		if kv.Value.Bytes != "" {
			tv.Bytes, _ = base64.StdEncoding.DecodeString(kv.Value.Bytes)
		}
		globalState[string(key)] = tv
	}

	return &AppInfo{
		AppID:      appID,
		AppAddress: appAddress,
		ApprovalProgram:   result.Params.ApprovalProgram,
		ClearStateProgram: result.Params.ClearStateProgram,
		Creator:           result.Params.Creator,
		GlobalState:       globalState,
		GlobalStateSchema: types.StateSchema{
			NumUint:      result.Params.GlobalStateSchema.NumUint,
			NumByteSlice: result.Params.GlobalStateSchema.NumByteSlice,
		},
		LocalStateSchema: types.StateSchema{
			NumUint:      result.Params.LocalStateSchema.NumUint,
			NumByteSlice: result.Params.LocalStateSchema.NumByteSlice,
		},
		ExtraProgramPages: result.Params.ExtraProgramPages,
	}, nil
}

// GetBoxValue fetches the value of a box by name.
func (am *AppManager) GetBoxValue(ctx context.Context, appID uint64, name []byte) ([]byte, error) {
	result, err := am.algod.GetApplicationBoxByName(appID, name).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get box value: %w", err)
	}
	return result.Value, nil
}

// GetBoxNames fetches the names of all boxes for an application.
func (am *AppManager) GetBoxNames(ctx context.Context, appID uint64) ([][]byte, error) {
	result, err := am.algod.GetApplicationBoxes(appID).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get box names: %w", err)
	}

	names := make([][]byte, len(result.Boxes))
	for i, box := range result.Boxes {
		names[i] = box.Name
	}
	return names, nil
}

// CompileTeal compiles TEAL source code.
func (am *AppManager) CompileTeal(ctx context.Context, source string) (*CompiledTeal, error) {
	result, err := am.algod.TealCompile([]byte(source)).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to compile TEAL: %w", err)
	}

	compiled, err := base64.StdEncoding.DecodeString(result.Result)
	if err != nil {
		return nil, fmt.Errorf("failed to decode compiled TEAL: %w", err)
	}

	return &CompiledTeal{
		Teal:         source,
		Compiled:     compiled,
		CompiledHash: result.Hash,
	}, nil
}

// GetAppAddress returns the address for the given application ID.
func GetAppAddress(appID uint64) types.Address {
	return crypto.GetApplicationAddress(appID)
}
