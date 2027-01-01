package mssqlh

import (
	"fmt"
	"net/url"
	"strconv"
)

// mssqlString returns a connection string for a GO MSSQL connection
func (c Connection) mssqlString() string {
	// We copied c so we can make changes to it
	c.setDefaults()

	query := url.Values{}
	// TODO get the app name from the executable if blank (testing?)
	if c.Application != "" {
		query.Add("app name", c.Application)
	} else {
		if !mock {
			app, err := exeName()
			if err == nil { // swallow any error
				query.Add("app name", app)
			}
		}
	}

	if c.Database != "" {
		query.Add("database", c.Database)
	}
	if c.DialTimeout > 0 {
		query.Add("dial timeout", strconv.Itoa(c.DialTimeout))
	}
	if c.ConnectTimeout > 0 {
		query.Add("connect timeout", strconv.Itoa(c.ConnectTimeout))
	}
	if c.Protocol != "" {
		query.Add("protocol", c.Protocol)
	}

	if c.Encrypt != "" {
		switch c.Encrypt {
		case EncryptMandatory:
			query.Add("encrypt", "true")
		case EncryptNo:
			query.Add("encrypt", "false")
		case EncryptOptional:
			query.Add("encrypt", "false")
		case EncryptStrict:
			query.Add("encrypt", "strict")
		case EncryptYes:
			query.Add("encrypt", "true")
		default: // let the driver handle any errors
			query.Add("encrypt", c.Encrypt)
		}
	}

	if c.TrustServerCertificate != nil {
		if *c.TrustServerCertificate {
			query.Add("TrustServerCertificate", "true")
		} else {
			query.Add("TrustServerCertificate", "false")
		}
	}

	// TODO apply any parameters
	u := &url.URL{
		Scheme:   "sqlserver",
		Host:     mssqlHost(c.Computer(), c.Instance(), c.Port()),
		Path:     c.Instance(),
		RawQuery: query.Encode(),
	}
	if c.User != "" || c.Password != "" {
		u.User = url.UserPassword(c.User, c.Password)
	}

	return u.String()
}

// mssqlHost returns the host and port for the URL of a GO MSSQL connection.
// An IPv6 address is placed in brackets.
func mssqlHost(host, instance string, port int) string {
	if !isIPv6(host) {
		return hostPortString(host, port)
	}
	// The driver only reads a bracketed address correctly when a port
	// follows it.  The default instance listens on 1433.  A named
	// instance has no fixed port so one can't be added for it.
	if port == 0 && instance == "" {
		port = 1433
	}
	return hostPortString("["+host+"]", port)
}

// hostPortString converts a host and port into host:port format
// If port is zero, it is ommitted
func hostPortString(host string, port int) string {
	if port == 0 {
		return host
	}
	return fmt.Sprintf("%s:%d", host, port)
}
