package mssqlh

import (
	"database/sql"
	"fmt"
	"net/netip"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/pkg/errors"
)

// Connection is the basis for building connection strings
type Connection struct {
	// Driver sets the GO driver that will be used.
	// Leaving this blank defaults to DriverMSSQL (the native GO driver).
	Driver                 string
	Protocol               string
	FQDN                   string
	User                   string
	Password               string
	Database               string
	Application            string
	DialTimeout            int
	ConnectTimeout         int
	ODBCDriver             string
	Encrypt                string
	TrustServerCertificate *bool
}

// NewConnection returns a connection with sane defaults.
// You can specify the server "host[\instance]",
// "host:port", or "host,port" format.
// You can prefix the host with the protocol.  For example, "tcp:host,1433".
// Supported protocols are "tcp", "np" (named pipes), "lpc" (shared memory).
// Optionally you can set the Protocol directly in the Connection object
func NewConnection(server, user, password, database, app string) Connection {
	conn := Connection{FQDN: server, User: user, Password: password, Database: database, Application: app}
	//conn.SetInstance(server)
	conn.setDefaults()
	//conn.ExtraValues = make(map[string]string)
	return conn
}

// Open connects to a SQL Server.  It accepts "host[\instance]",
// "host:port", or "host,port".
// You can prefix the host with the protocol.  For example, "tcp:host,1433".
// Supported protocols are "tcp", "np" (named pipes), "lpc" (shared memory).
// Optionally you can set the Protocol directly in the Connection object
func Open(fqdn, database string) (*sql.DB, error) {
	conn := Connection{FQDN: fqdn, Database: database}
	conn.setDefaults()
	return conn.Open()
}

// ServerName buids a string in the format server\instance or server:host.
// Most likely you won't have an instance and a port.  Plus I don't think
// that works.  This should be roughly what it tries to connect to.
func (c Connection) ServerName() string {
	c.setDefaults()
	return c.FQDN
}

// String returns a connection string for the given connection.
// Setting Driver to an invalid type returns an unusable connection string
// but not an error.  It should be caught on Open
func (c Connection) String() string {
	c.setDefaults()
	switch c.Driver {
	case DriverMSSQL:
		return c.mssqlString()
	case DriverODBC:
		return c.odbcString()
	}
	return fmt.Sprintf("invalid driver: %s", c.Driver)
}

// Redacted returns a connection string with the password
// replaced with "redacted".  Optionally, you can specify
// how many characters of the password to include
func (c Connection) Redacted(n int) string {

	c.setDefaults()
	// never show the whole password
	// must not be negative
	n = max(min(n, len(c.Password)-1), 0)

	if c.Password == "" {
		return c.String()
	}
	if n >= len(c.Password) {
		return c.String()
	}
	if n == 0 {
		c.Password = "redacted"
		return c.String()
	}
	pwd := c.Password[:n]
	c.Password = fmt.Sprintf("%s_redacted", pwd)
	return c.String()
}

// ErrInvalidServer is returned by Open if the server name can't be parsed
var ErrInvalidServer = errors.New("invalid server name")

// ErrMissingUser is returned by Open if a password is set without a user
var ErrMissingUser = errors.New("password set without a user")

// Open connects to the SQL Server.  It returns ErrInvalidServer
// if the server name can't be parsed and ErrMissingUser if a
// password is set without a user.
func (c Connection) Open() (*sql.DB, error) {
	c.setDefaults()
	if _, _, _, ok := splitServer(c.FQDN); !ok {
		return nil, errors.Wrapf(ErrInvalidServer, "%q", c.FQDN)
	}
	if c.User == "" && c.Password != "" {
		return nil, ErrMissingUser
	}
	return sql.Open(c.Driver, c.String())
}

// Computer returns the computer (or host) name from FQDN
func (c Connection) Computer() string {
	c.setDefaults()
	_, computer, _, _ := parseFQDN(c.FQDN)
	return computer
}

// Instance returns the instance from FQDN
func (c Connection) Instance() string {
	c.setDefaults()
	_, _, instance, _ := parseFQDN(c.FQDN)
	return instance
}

// Port returns the port from FQDN.  It returns 0 if no port.
func (c Connection) Port() int {
	c.setDefaults()
	_, _, _, port := parseFQDN(c.FQDN)
	return port
}

// StripProtocol accepts a server name or FQDN and the format [protocol:]FQDN and returns protocol and FQDN.
// It supports "np", "lpc" (shared memory), and "tcp".
// This function is case-sensitive.
func StripProtocol(server string) (string, string) {
	prefixes := []string{"tcp:", "np:", "lpc:"}
	for _, prefix := range prefixes {
		if strings.HasPrefix(server, prefix) {
			return strings.TrimSuffix(prefix, ":"), strings.TrimPrefix(server, prefix)
		}
	}
	return "", server
}

// setDefaults sets defaults for the driver and host name.
// This allows and empty connection to be used
func (c *Connection) setDefaults() {
	if c.Driver == "" {
		c.Driver = DriverMSSQL
	}
	protocol, server := StripProtocol(c.FQDN)
	if protocol != "" {
		c.Protocol = protocol
		c.FQDN = server
	}
	// default the host after the protocol is removed so that
	// "tcp:" is the same as "tcp:localhost"
	if c.FQDN == "" {
		c.FQDN = "localhost"
	}
	// a whitespace-only Encrypt is treated as not set for all drivers
	c.Encrypt = strings.TrimSpace(c.Encrypt)
}

// exeName gets the default app name which is the executable name
func exeName() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", errors.Wrap(err, "os.executable")
	}
	return filepath.Base(exe), nil
}

// parseFQDN splits a server name into its protocol, host, instance and port.
// It accepts host, host\instance, host:port, host,port, host\instance:port
// and host\instance,port, each with an optional protocol prefix.
//
// The host can be an IPv6 address.  A bare address takes a port after a
// comma (::1,1433).  Put the address in brackets to use a colon ([::1]:1433).
// The host is returned without the brackets.
//
// If the name can't be parsed, the whole name is returned as the host with
// no instance or port.  The connection then fails instead of going to a
// host built from part of the name.
func parseFQDN(s string) (protocol, host, instance string, port int) {
	protocol, s = StripProtocol(s)
	host, instance, port, ok := splitServer(s)
	if !ok {
		return protocol, s, "", 0
	}
	return protocol, host, instance, port
}

// splitServer splits host[\instance][:port|,port].  It returns false
// if the name doesn't match that format.
func splitServer(s string) (host, instance string, port int, ok bool) {
	var rest string
	if strings.HasPrefix(s, "[") {
		// [IPv6 address]
		end := strings.IndexByte(s, ']')
		if end < 0 || !isIPv6(s[1:end]) {
			return "", "", 0, false
		}
		host, rest = s[1:end], s[end+1:]
	} else {
		// a bare IPv6 address runs up to the instance or a comma
		end := indexAnyOrEnd(s, `\,`)
		if strings.Count(s[:end], ":") >= 2 {
			if !isIPv6(s[:end]) {
				return "", "", 0, false
			}
		} else {
			end = indexAnyOrEnd(s, `:,\`)
		}
		host, rest = s[:end], s[end:]
	}
	if host == "" {
		return "", "", 0, false
	}

	if strings.HasPrefix(rest, `\`) {
		rest = rest[1:]
		end := indexAnyOrEnd(rest, ":,")
		instance, rest = rest[:end], rest[end:]
		if instance == "" || strings.Contains(instance, `\`) {
			return "", "", 0, false
		}
	}

	if rest != "" {
		if rest[0] != ':' && rest[0] != ',' {
			return "", "", 0, false
		}
		p, err := strconv.ParseUint(rest[1:], 10, 16)
		if err != nil || p == 0 {
			return "", "", 0, false
		}
		port = int(p)
	}
	return host, instance, port, true
}

// indexAnyOrEnd returns the index of the first character of s that is
// in chars, or the length of s if there is none.
func indexAnyOrEnd(s, chars string) int {
	i := strings.IndexAny(s, chars)
	if i < 0 {
		return len(s)
	}
	return i
}

// isIPv6 tests if a string is an IPv6 address without brackets
func isIPv6(s string) bool {
	addr, err := netip.ParseAddr(s)
	return err == nil && addr.Is6()
}
