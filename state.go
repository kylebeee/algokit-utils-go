package algokit

import (
	"context"
	"encoding/base64"
	"fmt"

	"github.com/algorand/go-algorand-sdk/v2/client/v2/algod"
	"github.com/algorand/go-algorand-sdk/v2/types"
)

// GlobalStateAccessor provides typed access to an application's global state.
type GlobalStateAccessor struct {
	algod *algod.Client
	appID uint64
	spec  *Arc56Contract
}

// NewGlobalStateAccessor creates a GlobalStateAccessor for the given app.
func NewGlobalStateAccessor(algod *algod.Client, appID uint64, spec *Arc56Contract) *GlobalStateAccessor {
	return &GlobalStateAccessor{algod: algod, appID: appID, spec: spec}
}

// GetAll fetches all global state values.
func (g *GlobalStateAccessor) GetAll(ctx context.Context) (map[string]TealValue, error) {
	result, err := g.algod.GetApplicationByID(g.appID).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get application: %w", err)
	}

	state := make(map[string]TealValue)
	for _, kv := range result.Params.GlobalState {
		key, _ := base64.StdEncoding.DecodeString(kv.Key)
		tv := TealValue{
			Type: kv.Value.Type,
			Uint: kv.Value.Uint,
		}
		if kv.Value.Bytes != "" {
			tv.Bytes, _ = base64.StdEncoding.DecodeString(kv.Value.Bytes)
		}
		state[string(key)] = tv
	}
	return state, nil
}

// LocalStateAccessor provides typed access to an application's local state.
type LocalStateAccessor struct {
	algod   *algod.Client
	appID   uint64
	address types.Address
	spec    *Arc56Contract
}

// NewLocalStateAccessor creates a LocalStateAccessor for the given app and account.
func NewLocalStateAccessor(algod *algod.Client, appID uint64, address types.Address, spec *Arc56Contract) *LocalStateAccessor {
	return &LocalStateAccessor{algod: algod, appID: appID, address: address, spec: spec}
}

// GetAll fetches all local state values for the account.
func (l *LocalStateAccessor) GetAll(ctx context.Context) (map[string]TealValue, error) {
	result, err := l.algod.AccountApplicationInformation(l.address.String(), l.appID).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get local state: %w", err)
	}

	state := make(map[string]TealValue)
	for _, kv := range result.AppLocalState.KeyValue {
		key, _ := base64.StdEncoding.DecodeString(kv.Key)
		tv := TealValue{
			Type: kv.Value.Type,
			Uint: kv.Value.Uint,
		}
		if kv.Value.Bytes != "" {
			tv.Bytes, _ = base64.StdEncoding.DecodeString(kv.Value.Bytes)
		}
		state[string(key)] = tv
	}
	return state, nil
}

// BoxStateAccessor provides access to an application's box storage.
type BoxStateAccessor struct {
	algod *algod.Client
	appID uint64
	spec  *Arc56Contract
}

// NewBoxStateAccessor creates a BoxStateAccessor for the given app.
func NewBoxStateAccessor(algod *algod.Client, appID uint64, spec *Arc56Contract) *BoxStateAccessor {
	return &BoxStateAccessor{algod: algod, appID: appID, spec: spec}
}

// Get fetches a box value by name.
func (b *BoxStateAccessor) Get(ctx context.Context, name []byte) ([]byte, error) {
	result, err := b.algod.GetApplicationBoxByName(b.appID, name).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get box: %w", err)
	}
	return result.Value, nil
}

// GetAll fetches all box names for the application.
func (b *BoxStateAccessor) GetAll(ctx context.Context) ([][]byte, error) {
	result, err := b.algod.GetApplicationBoxes(b.appID).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get boxes: %w", err)
	}

	names := make([][]byte, len(result.Boxes))
	for i, box := range result.Boxes {
		names[i] = box.Name
	}
	return names, nil
}
