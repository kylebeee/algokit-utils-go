package algokit

import (
	"context"
	"fmt"

	"github.com/algorand/go-algorand-sdk/v2/client/v2/algod"
	"github.com/algorand/go-algorand-sdk/v2/client/v2/indexer"
	"github.com/algorand/go-algorand-sdk/v2/types"
)

// AppDeployer provides idempotent application deployment.
type AppDeployer struct {
	algod   *algod.Client
	indexer *indexer.Client
}

// NewAppDeployer creates a new AppDeployer.
func NewAppDeployer(algod *algod.Client, indexer *indexer.Client) *AppDeployer {
	return &AppDeployer{algod: algod, indexer: indexer}
}

// GetCreatorApps looks up all applications created by a given creator address.
func (d *AppDeployer) GetCreatorApps(ctx context.Context, creator types.Address) (*AppLookup, error) {
	if d.indexer == nil {
		return nil, fmt.Errorf("indexer client required for app deployment lookup")
	}

	result, err := d.indexer.LookupAccountCreatedApplications(creator.String()).Do(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to look up creator apps: %w", err)
	}

	lookup := &AppLookup{
		Creator: creator,
		Apps:    make(map[string]AppMetadata),
	}

	for _, app := range result.Applications {
		// Try to read the app name from global state
		for _, kv := range app.Params.GlobalState {
			if kv.Key == "TMPL_DEPLOYER_APP_NAME" {
				lookup.Apps[kv.Value.Bytes] = AppMetadata{
					AppID:      app.Id,
					AppAddress: GetAppAddress(app.Id),
					Name:       kv.Value.Bytes,
				}
			}
		}
	}

	return lookup, nil
}

// Deploy performs an idempotent deployment of an application.
func (d *AppDeployer) Deploy(ctx context.Context, factory *AppFactory, params DeployParams) (*DeployResult, error) {
	sender := params.Sender
	if sender.IsZero() {
		return nil, ErrNoSender
	}

	// Look up existing deployments
	existingApps := params.ExistingDeployments
	if existingApps == nil {
		var err error
		existingApps, err = d.GetCreatorApps(ctx, sender)
		if err != nil {
			return nil, err
		}
	}

	appName := factory.appName
	existing, exists := existingApps.Apps[appName]

	if !exists {
		// Fresh deployment
		createParams := AppFactoryCreateParams{
			Sender:     sender,
			Signer:     params.Signer,
			SendParams: SendParams{},
		}
		if params.CreateParams != nil {
			createParams.Note = params.CreateParams.Note
		}

		client, result, err := factory.Create(ctx, createParams)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrDeploymentFailed, err)
		}

		return &DeployResult{
			AppID:              client.AppID(),
			AppAddress:         client.AppAddress(),
			Confirmation:       result.Confirmation,
			OperationPerformed: "create",
			Transaction:        result.Transaction,
			TxID:               result.TxID,
		}, nil
	}

	// App exists - check if update needed
	return &DeployResult{
		AppID:              existing.AppID,
		AppAddress:         existing.AppAddress,
		OperationPerformed: "nothing",
	}, nil
}
