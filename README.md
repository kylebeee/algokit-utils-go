# algokit-utils-go

High-level Go utilities for building on Algorand, wrapping [go-algorand-sdk/v2](https://github.com/algorand/go-algorand-sdk) with full ARC-56/ARC-32 app spec support.

## Installation

```bash
go get github.com/kylebeee/algokit-utils-go
```

## Quick Start

```go
package main

import (
    "context"
    "fmt"

    algokit "github.com/kylebeee/algokit-utils-go"
)

func main() {
    ctx := context.Background()

    // Connect to LocalNet
    client, err := algokit.LocalNet()
    if err != nil {
        panic(err)
    }

    // Generate an account
    account, err := client.Account().Random()
    if err != nil {
        panic(err)
    }
    client.Account().SetSignerFromAccount(account)

    // Load an ARC-56 app spec and create a factory
    spec, _ := algokit.ParseArc56Contract(specJSON)
    factory, _ := algokit.NewAppFactory(algokit.AppFactoryParams{
        AppSpec:       spec,
        Algorand:      client,
        DefaultSender: account.Address,
        DefaultSigner: algokit.BasicAccountTransactionSigner(account),
    })

    // Deploy a new app instance
    appClient, result, _ := factory.Create(ctx, algokit.AppFactoryCreateParams{
        MethodName: "create",
        MethodArgs: []interface{}{"v1.0"},
    })
    fmt.Printf("App deployed: %d (tx: %s)\n", appClient.AppID(), result.TxID)

    // Call a method
    callResult, _ := appClient.Send(ctx, algokit.AppCallSendParams{
        MethodName: "hello",
        MethodArgs: []interface{}{"world"},
    })
    fmt.Printf("Return: %v\n", callResult.ABIReturn)
}
```

## Core Types

### `AlgorandClient`

Main entry point for interacting with an Algorand network. Provides access to account, app, and client managers.

```go
client, _ := algokit.MainNet()    // Algonode MainNet endpoints
client, _ := algokit.TestNet()    // Algonode TestNet endpoints
client, _ := algokit.LocalNet()   // localhost:4001

// Or with custom config
client, _ := algokit.NewAlgorandClient(algokit.NetworkConfig{
    Algod: algokit.AlgodConfig{Server: "https://...", Token: "..."},
})
```

### `AppClient`

Interact with a deployed smart contract — call ABI methods, read state, compose transactions.

```go
appClient, _ := algokit.NewAppClient(algokit.AppClientParams{
    AppID:         12345,
    AppSpec:       spec,
    Algorand:      client,
    DefaultSender: addr,
    DefaultSigner: signer,
})

// Call a method
result, _ := appClient.Send(ctx, algokit.AppCallSendParams{
    MethodName: "transfer",
    MethodArgs: []interface{}{receiver, amount},
})

// Read state
globalState, _ := appClient.GlobalState().GetAll(ctx)
boxValue, _ := appClient.BoxState().Get(ctx, []byte("key"))
```

### `AppFactory`

Deploy new smart contract instances.

```go
factory, _ := algokit.NewAppFactory(algokit.AppFactoryParams{
    AppSpec:       spec,
    Algorand:      client,
    DefaultSender: addr,
    DefaultSigner: signer,
})

appClient, result, _ := factory.Create(ctx, algokit.AppFactoryCreateParams{
    MethodName: "create",
    MethodArgs: []interface{}{"v1.0"},
    ExtraPages: 3,
})
```

### `AppDeployer`

Idempotent deployment with versioning — handles create, update, and schema break strategies.

```go
deployer := algokit.NewAppDeployer(algodClient, indexerClient)
result, _ := deployer.Deploy(ctx, factory, algokit.DeployParams{
    Sender:        addr,
    Signer:        signer,
    OnSchemaBreak: algokit.OnSchemaBreakReplace,
    OnUpdate:      algokit.OnUpdateUpdate,
})
```

### `TransactionComposer`

Build and execute atomic transaction groups.

```go
composer := algokit.NewTransactionComposer(algodClient)
composer.AddMethodCall(ctx, algokit.MethodCallParams{
    AppID:      appID,
    Method:     method,
    MethodArgs: []interface{}{arg1},
    Sender:     addr,
    Signer:     signer,
})
result, _ := composer.Execute(ctx, 5) // wait 5 rounds
```

### `AlgoAmount`

Type-safe Algo/microAlgo amounts.

```go
amount := algokit.Algos(1.5)
fee := algokit.MicroAlgos(2000)
total := amount.Add(fee)
fmt.Println(total) // "1.502000 ALGO"
```

### `CallParams[T]` / `FactoryCreateCallParams[T]`

Generic parameter types used by generated typed clients for compile-time type safety on method arguments.

```go
// Used by generated code — you typically don't construct these manually
result, _ := typedClient.SendTransfer(ctx, algokit.CallParams[TransferArgs]{
    Args: TransferArgs{Receiver: addr, Amount: 100},
})
```

## Features

- **ARC-56 & ARC-32** — full parsing, conversion (`Arc32ToArc56`), and method resolution
- **ABI encoding/decoding** — `ABIEncode`, `ABIDecode`, `StructToTuple`, `TupleToStruct`, `DecodeABIReturn`
- **State management** — typed access to global, local, and box storage
- **Account management** — signer registration and lookup via `AccountManager`
- **Asset operations** — create, opt-in, transfer, and query ASAs via `AssetManager`
- **Payments** — `SendPayment` and `MakePaymentTxn` helpers
- **Go generics** — `CallParams[T]` and `FactoryCreateCallParams[T]` for generated client type safety

## Related

Use **[algokit-client-generator-go](https://github.com/kylebeee/algokit-client-generator-go)** to generate fully typed Go client packages from ARC-56/ARC-32 app specs — producing type-safe `Send{Method}()` calls, composers, and factories powered by this library.
