package sqlerr

import (
	"errors"
	"fmt"
	"testing"

	mssql "github.com/microsoft/go-mssqldb"
	pkgerrors "github.com/pkg/errors"
)

func TestFormat(t *testing.T) {
	e := mssql.Error{Number: 207, Class: 16, State: 1, LineNo: 3, Message: "Invalid column name 'id'."}
	const want = "Error: Invalid column name 'id'. (Msg 207, Level 16, State 1, Line 3)"
	batch := e
	batch.All = []mssql.Error{
		{Number: 102, Class: 15, State: 2, LineNo: 1, Message: "Incorrect syntax near ')'."},
		e,
	}
	stream := mssql.StreamError{InnerError: fmt.Errorf("reading rows: %w", &e)}

	tests := []struct {
		name string
		err  error
		want string
	}{
		{"nil", nil, ""},
		{"nil pointer", (*mssql.Error)(nil), ""},
		{"other", fmt.Errorf("open: %w", errors.New("driver unavailable")), "open: driver unavailable"},
		{"value", e, want},
		{"pointer", &e, want},
		{"wrapped", fmt.Errorf("query: %w", e), "query: " + want},
		{"wrapped pointer", pkgerrors.Wrap(&e, "select"), "select: " + want},
		{"repeated text", fmt.Errorf("after %s: %w", e.Error(), e), "after " + e.Error() + ": " + want},
		{"batch", batch, "Error: Incorrect syntax near ')'. (Msg 102, Level 15, State 2, Line 1)\n" + want},
		{"stream", stream, "Invalid TDS stream: reading rows: " + want},
		{"wrapped stream", fmt.Errorf("query: %w", &stream), "query: Invalid TDS stream: reading rows: " + want},
		{"non-SQL stream", mssql.StreamError{InnerError: errors.New("EOF")}, "Invalid TDS stream: EOF"},
		{"empty stream", mssql.StreamError{}, "Invalid TDS stream"},
		{"empty server", mssql.ServerError{}, "SQL Server had internal error"},
		{"empty retryable", mssql.RetryableError{}, "Retryable error"},
		{"wrapped empty stream", pkgerrors.Wrap(mssql.StreamError{}, "query"), "Invalid TDS stream"},
		{"wrapped empty retryable", pkgerrors.Wrap(mssql.RetryableError{}, "query"), "Retryable error"},
		{"wrapped nil pointer", pkgerrors.Wrap((*mssql.Error)(nil), "query"), ""},
		{"nested nil pointer", pkgerrors.Wrap(&mssql.StreamError{InnerError: (*mssql.Error)(nil)}, "query"), "Invalid TDS stream"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Format(tt.err); got != tt.want {
				t.Errorf("Format() = %q, want %q", got, tt.want)
			}
		})
	}
}
