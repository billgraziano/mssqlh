// Package sqlerr formats SQL Server errors from go-mssqldb.
package sqlerr

import (
	"errors"
	"fmt"
	"strings"

	mssql "github.com/microsoft/go-mssqldb"
)

// Format shows the number, level, state and line of each SQL Server error.
// It follows single-error wrappers and preserves their surrounding text
// when they include the cause's message. Other errors keep their original
// message. Format returns an empty string for nil.
func Format(err error) string {
	msg, _ := format(err)
	return msg
}

// The second result is false when a nil driver value would make Error
// panic, including when a wrapper calls the driver's Error method.
func format(err error) (string, bool) {
	if err == nil {
		return "", false
	}
	wrapped := false
	for cause := err; cause != nil; cause = errors.Unwrap(cause) {
		var msg string
		safe := true
		switch e := cause.(type) {
		case mssql.Error:
			msg = formatSQL(e)
		case mssql.StreamError:
			msg, safe = withCause("Invalid TDS stream", e.InnerError)
		case mssql.ServerError:
			inner := e.Unwrap()
			if sql, ok := inner.(mssql.Error); ok && sql.Number == 0 && sql.Message == "" && len(sql.All) == 0 {
				msg = e.Error()
			} else {
				msg, safe = withCause(e.Error(), inner)
			}
		case mssql.RetryableError:
			msg, safe = withCause("Retryable error", e.Unwrap())
		case *mssql.Error:
			msg, safe = formatPointer(e)
		case *mssql.StreamError:
			msg, safe = formatPointer(e)
		case *mssql.ServerError:
			msg, safe = formatPointer(e)
		case *mssql.RetryableError:
			msg, safe = formatPointer(e)
		default:
			wrapped = true
			continue
		}

		if !wrapped || !safe {
			return msg, safe
		}
		outer, inner := err.Error(), cause.Error()
		if i := strings.LastIndex(outer, inner); i >= 0 {
			return outer[:i] + msg + outer[i+len(inner):], true
		}
		return outer, true
	}
	return err.Error(), true
}

func formatSQL(e mssql.Error) string {
	// All includes the last error, also stored in e itself.
	all := e.All
	if len(all) == 0 {
		all = []mssql.Error{e}
	}
	var b strings.Builder
	for i, msg := range all {
		if i > 0 {
			b.WriteByte('\n')
		}
		fmt.Fprintf(&b, "Error: %s (Msg %d, Level %d, State %d, Line %d)",
			msg.Message, msg.Number, msg.Class, msg.State, msg.LineNo)
	}
	return b.String()
}

func formatPointer[T error](e *T) (string, bool) {
	if e == nil {
		return "", false
	}
	return format(*e)
}

func withCause(msg string, cause error) (string, bool) {
	detail, ok := format(cause)
	if detail != "" {
		msg += ": " + detail
	}
	return msg, ok
}
