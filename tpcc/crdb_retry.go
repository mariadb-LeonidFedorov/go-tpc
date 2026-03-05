package tpcc

import (
	"strings"

	"github.com/lib/pq"
)

const crdbSerializationErrorCode = "40001"

// isCRDBRetryable checks whether an error is a CockroachDB serialization
// failure (SQLSTATE 40001) that should be retried at the application level.
func isCRDBRetryable(err error) bool {
	if err == nil {
		return false
	}
	if pqErr, ok := err.(*pq.Error); ok {
		return string(pqErr.Code) == crdbSerializationErrorCode
	}
	// Fallback: check the error string for wrapped errors
	return strings.Contains(err.Error(), "restart transaction") ||
		strings.Contains(err.Error(), "TransactionRetryWithProtoRefreshError")
}
