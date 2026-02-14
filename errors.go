package algokit

import (
	"errors"
	"fmt"
	"strings"
)

var (
	// ErrAppNotFound is returned when an application is not found.
	ErrAppNotFound = errors.New("application not found")

	// ErrNoSigner is returned when no transaction signer is available.
	ErrNoSigner = errors.New("no transaction signer available")

	// ErrNoSender is returned when no sender address is available.
	ErrNoSender = errors.New("no sender address available")

	// ErrMethodNotFound is returned when a method is not found in the app spec.
	ErrMethodNotFound = errors.New("method not found in application specification")

	// ErrInvalidAppSpec is returned when an application specification is invalid.
	ErrInvalidAppSpec = errors.New("invalid application specification")

	// ErrDeploymentFailed is returned when deployment fails.
	ErrDeploymentFailed = errors.New("deployment failed")

	// ErrSchemaBreak is returned when a schema break is detected during deployment.
	ErrSchemaBreak = errors.New("schema break detected")

	// ErrTransactionFailed is returned when a transaction fails.
	ErrTransactionFailed = errors.New("transaction failed")
)

// AppCallError wraps an error from an application call with additional context.
type AppCallError struct {
	AppID   uint64
	Method  string
	TxID    string
	Message string
	Cause   error
}

func (e *AppCallError) Error() string {
	var parts []string
	parts = append(parts, fmt.Sprintf("app call failed for app %d", e.AppID))
	if e.Method != "" {
		parts = append(parts, fmt.Sprintf("method %s", e.Method))
	}
	if e.TxID != "" {
		parts = append(parts, fmt.Sprintf("txid %s", e.TxID))
	}
	if e.Message != "" {
		parts = append(parts, e.Message)
	}
	result := strings.Join(parts, ": ")
	if e.Cause != nil {
		result += ": " + e.Cause.Error()
	}
	return result
}

func (e *AppCallError) Unwrap() error {
	return e.Cause
}
