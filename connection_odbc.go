package mssqlh

import (
	"fmt"
	"strings"

	"github.com/billgraziano/mssqlh/v3/odbch"
)

// odbcString returns a connection string for a GO ODBC connection
func (c Connection) odbcString() string {

	var str string

	// We copied c so we can make changes to it
	c.setDefaults()

	if c.ODBCDriver == "" {
		// We are swallowing this error.  Whatever uses this connection
		// string will fail and it can deal with the error then.  This
		// only happens if there are no drivers installed.
		c.ODBCDriver, _ = odbch.BestDriver()
	}
	str += fmt.Sprintf("Driver={%s}; ", odbcDriverName(c.ODBCDriver))

	server := c.getODBCServerName()
	if c.Protocol != "" {
		server = c.Protocol + ":" + server
	}
	str += fmt.Sprintf("Server=%s; ", odbcQuote(server))

	// Only use a trusted connection if there is no user and no password.
	// A password without a user is a mistake.  It must not silently
	// connect as the Windows account instead.
	if c.User == "" && c.Password == "" {
		str += "Trusted_Connection=Yes; "
	} else {
		str += fmt.Sprintf("UID=%s; PWD=%s; ", odbcQuote(c.User), odbcQuote(c.Password))
	}

	if c.Database != "" {
		str += fmt.Sprintf("Database=%s; ", odbcQuote(c.Database))
	}

	if c.Application != "" {
		str += fmt.Sprintf("App=%s; ", odbcQuote(c.Application))
	} else {
		if !mock {
			app, err := exeName()
			if err == nil { // swallow any error
				str += fmt.Sprintf("App=%s; ", odbcQuote(app))
			}
		}
	}

	to := c.DialTimeout + c.ConnectTimeout
	if to > 0 {
		str += fmt.Sprintf("Timeout=%d; ", to)
	}

	c.Encrypt = strings.TrimSpace(c.Encrypt)
	// ODBC18 requires a value for Encrypt.
	// Use Optional if no value specified.
	if c.Encrypt == "" && c.ODBCDriver == odbch.ODBC18 {
		c.Encrypt = EncryptOptional
	}
	if c.Encrypt != "" {
		str += fmt.Sprintf("Encrypt=%s; ", odbcQuote(c.Encrypt))
	}

	if c.TrustServerCertificate != nil {
		if *c.TrustServerCertificate {
			str += "TrustServerCertificate=Yes; "
		} else {
			str += "TrustServerCertificate=No; "
		}
	}

	return strings.TrimSpace(str)
}

// combineHostInstance returns the Server and Instance as Server\Instance
func (c *Connection) getODBCServerName() string {
	str := c.Computer()
	if c.Instance() != "" {
		str += "\\" + c.Instance()
	}
	if c.Port() != 0 {
		str += fmt.Sprintf(",%d", c.Port())
	}
	return str
}

// odbcQuote makes a value safe to place in an ODBC connection string.
// Values that contain a semicolon or brace, or that have leading or
// trailing white space, are wrapped in {braces} and any closing brace
// is doubled.  The driver then reads the whole value literally, so it
// can't end the attribute early and add attributes of its own.
// Other values are returned unchanged.
func odbcQuote(s string) string {
	if !strings.ContainsAny(s, ";{}") && s == strings.TrimSpace(s) {
		return s
	}
	return "{" + strings.ReplaceAll(s, "}", "}}") + "}"
}

// odbcDriverName makes a driver name safe to place inside Driver={...}.
// The driver manager ends the name at the first closing brace, so a
// closing brace can't be escaped and is removed.  No valid driver name
// contains one.
func odbcDriverName(s string) string {
	return strings.ReplaceAll(s, "}", "")
}
