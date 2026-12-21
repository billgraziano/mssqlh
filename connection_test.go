package mssqlh

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRedacted(t *testing.T) {
	assert := assert.New(t)
	conn := Connection{
		User:     "u1",
		Password: "pass",
	}
	assert.Equal("sqlserver://u1:redacted@localhost", conn.Redacted(0))
	assert.Equal("sqlserver://u1:pas_redacted@localhost", conn.Redacted(5))
	assert.Equal("sqlserver://u1:pas_redacted@localhost", conn.Redacted(4))
	assert.Equal("sqlserver://u1:pas_redacted@localhost", conn.Redacted(3))
	assert.Equal("sqlserver://u1:pa_redacted@localhost", conn.Redacted(2))
	assert.Equal("sqlserver://u1:p_redacted@localhost", conn.Redacted(1))
	assert.Equal("pass", conn.Password)
}

func TestSetInstance(t *testing.T) {
	assert := assert.New(t)
	var c0 Connection
	c0.FQDN = "host"
	assert.Equal("host", c0.Computer(), "host only")
	assert.Equal("", c0.Instance(), "host only")

	var c1 Connection
	c1.FQDN = "host\\instance"
	assert.Equal("host", c1.Computer(), "host instance")
	assert.Equal("instance", c1.Instance(), "host instance")

	var c2 Connection
	c2.FQDN = "tcp:host\\instance"
	assert.Equal("host", c2.Computer(), "host instance")
	assert.Equal("instance", c2.Instance(), "host instance")
}

func TestNameSplitter(t *testing.T) {
	assert := assert.New(t)
	var tests = []struct {
		name     string
		in       string
		host     string
		inst     string
		port     int
		protocol string
	}{
		{"host", "host", "host", "", 0, ""},
		{"host", "host-name", "host-name", "", 0, ""},
		{"np:host", "np:host-name", "host-name", "", 0, "np"},
		{"host", "host_name", "host_name", "", 0, ""},
		{"host", "host_name", "host_name", "", 0, ""},
		{"fqdb", "host.domain.name", "host.domain.name", "", 0, ""},
		{"tcp:fqdb", "tcp:host.domain.name", "host.domain.name", "", 0, "tcp"},
		{"instance", "host\\instance", "host", "instance", 0, ""},
		{"lpc:instance", "lpc:host\\instance", "host", "instance", 0, "lpc"},
		{"instance", "host\\instance_name", "host", "instance_name", 0, ""},
		{"instance", "host\\instance-name", "host", "instance-name", 0, ""},
		{"fq-instance", "h.domain.name\\instance-name", "h.domain.name", "instance-name", 0, ""},
		{"port-colon", "host:1433", "host", "", 1433, ""},
		{"tcp:port-colon", "tcp:host:1433", "host", "", 1433, "tcp"},
		{"port-comma", "host,1433", "host", "", 1433, ""},
		{"tcp:port-comma", "tcp:host,1433", "host", "", 1433, "tcp"},
		{"all-three", "host\\instance,1433", "host", "instance", 1433, ""},
		{"tcp:all-three", "tcp:host\\instance,1433", "host", "instance", 1433, "tcp"},
		{"fq-port", "h.domain.com:1433", "h.domain.com", "", 1433, ""},
		{"tcp:fq-port", "tcp:h.domain.com:1433", "h.domain.com", "", 1433, "tcp"},
	}

	for _, tc := range tests {
		protocol, host, instance, port := parseFQDN(tc.in)
		assert.Equal(tc.host, host, tc.name)
		assert.Equal(tc.inst, instance, tc.name)
		assert.Equal(tc.port, port, tc.name)
		assert.Equal(tc.protocol, protocol, tc.name)
	}
}

func TestStripProtocol(t *testing.T) {
	assert := assert.New(t)
	var tests = []struct {
		got      string
		protocol string
		server   string
	}{
		{"host", "", "host"},
		{"tcp:host", "tcp", "host"},
		{"lpc:host", "lpc", "host"},
		{"np:host", "np", "host"},
		{"admin:host", "", "admin:host"},
		{"other:host", "", "other:host"},
	}
	for _, tc := range tests {
		protocol, server := StripProtocol(tc.got)
		assert.Equal(tc.protocol, protocol)
		assert.Equal(tc.server, server)
	}
}

func TestNameSplitterIPv6(t *testing.T) {
	assert := assert.New(t)
	var tests = []struct {
		in       string
		host     string
		inst     string
		port     int
		protocol string
	}{
		{"::1", "::1", "", 0, ""},
		{"[::1]", "::1", "", 0, ""},
		{"::1,1433", "::1", "", 1433, ""},
		{"[::1]:1433", "::1", "", 1433, ""},
		{"[::1],1433", "::1", "", 1433, ""},
		{"::1\\instance", "::1", "instance", 0, ""},
		{"[::1]\\instance", "::1", "instance", 0, ""},
		{"[::1]\\instance:1433", "::1", "instance", 1433, ""},
		{"::1\\instance,1433", "::1", "instance", 1433, ""},
		{"tcp:[::1]:1433", "::1", "", 1433, "tcp"},
		{"tcp:::1", "::1", "", 0, "tcp"},
		{"fe80::1", "fe80::1", "", 0, ""},
		{"2001:db8::8a2e:370:7334", "2001:db8::8a2e:370:7334", "", 0, ""},
		{"[fe80::1%eth0]:1433", "fe80::1%eth0", "", 1433, ""},
		{"127.0.0.1:1433", "127.0.0.1", "", 1433, ""},
	}
	for _, tc := range tests {
		protocol, host, instance, port := parseFQDN(tc.in)
		assert.Equal(tc.host, host, tc.in)
		assert.Equal(tc.inst, instance, tc.in)
		assert.Equal(tc.port, port, tc.in)
		assert.Equal(tc.protocol, protocol, tc.in)
	}
}

// TestInvalidServerNames checks that a server name that can't be parsed
// is kept whole.  It must not panic and must not be cut down to a
// different host.
func TestInvalidServerNames(t *testing.T) {
	assert := assert.New(t)
	mock = true
	names := []string{
		",", "\\", ":1433", "host:", "host,", "host\\", "host\\,1433",
		"[::1", "[host]:1433", "[::1]x", "1:2:3", "a:b:c:d",
		"host:1433\\inst", "host\\inst:x", "host:name", "host\\a\\b",
		"host,99999", "host:0", "host:+1433", "host:-1", "admin:host",
	}
	for _, name := range names {
		_, host, instance, port := parseFQDN(name)
		assert.Equal(name, host, name)
		assert.Equal("", instance, name)
		assert.Equal(0, port, name)

		for _, driver := range []string{DriverMSSQL, DriverODBC} {
			c := Connection{FQDN: name, Driver: driver, ODBCDriver: "SQL Server"}
			assert.NotPanics(func() { _ = c.String() }, name)
			assert.Equal(name, c.Computer(), name)
			db, err := c.Open()
			assert.Nil(db, name)
			assert.ErrorIs(err, ErrInvalidServer, name)
		}
	}
	// a protocol with no host is the local host
	c := Connection{FQDN: "tcp:"}
	assert.Equal("localhost", c.Computer())
	assert.Equal("sqlserver://localhost?protocol=tcp", c.String())
}

func TestIPv6Strings(t *testing.T) {
	assert := assert.New(t)
	mock = true
	var tests = []struct {
		in    string
		mssql string
		odbc  string
	}{
		// the GO driver needs a port to read a bracketed address
		{"::1", "sqlserver://[::1]:1433", "Driver={SQL Server}; Server=::1; Trusted_Connection=Yes;"},
		{"[::1]", "sqlserver://[::1]:1433", "Driver={SQL Server}; Server=::1; Trusted_Connection=Yes;"},
		{"[::1]:5000", "sqlserver://[::1]:5000", "Driver={SQL Server}; Server=::1,5000; Trusted_Connection=Yes;"},
		{"::1,5000", "sqlserver://[::1]:5000", "Driver={SQL Server}; Server=::1,5000; Trusted_Connection=Yes;"},
		{"::1\\inst", "sqlserver://[::1]/inst", "Driver={SQL Server}; Server=::1\\inst; Trusted_Connection=Yes;"},
		{"[::1]\\inst:5000", "sqlserver://[::1]:5000/inst", "Driver={SQL Server}; Server=::1\\inst,5000; Trusted_Connection=Yes;"},
		{"tcp:[::1]:5000", "sqlserver://[::1]:5000?protocol=tcp", "Driver={SQL Server}; Server=tcp:::1,5000; Trusted_Connection=Yes;"},
		{"[fe80::1%eth0]:5000", "sqlserver://[fe80::1%25eth0]:5000", "Driver={SQL Server}; Server=fe80::1%eth0,5000; Trusted_Connection=Yes;"},
	}
	for _, tc := range tests {
		c := Connection{FQDN: tc.in}
		assert.Equal(tc.mssql, c.String(), tc.in)
		c.Driver = DriverODBC
		c.ODBCDriver = "SQL Server"
		assert.Equal(tc.odbc, c.String(), tc.in)
	}
}

// TestPasswordWithoutUser checks that a password without a user never
// falls back to a trusted connection.
func TestPasswordWithoutUser(t *testing.T) {
	assert := assert.New(t)
	mock = true
	c := Connection{Password: "pass"}
	assert.Equal("sqlserver://:pass@localhost", c.String())
	db, err := c.Open()
	assert.Nil(db)
	assert.ErrorIs(err, ErrMissingUser)

	c.Driver = DriverODBC
	c.ODBCDriver = "SQL Server"
	assert.Equal("Driver={SQL Server}; Server=localhost; UID=; PWD=pass;", c.String())
	assert.Equal("Driver={SQL Server}; Server=localhost; UID=; PWD=redacted;", c.Redacted(0))
	db, err = c.Open()
	assert.Nil(db)
	assert.ErrorIs(err, ErrMissingUser)

	// no user and no password is still a trusted connection
	c.Password = ""
	assert.Equal("Driver={SQL Server}; Server=localhost; Trusted_Connection=Yes;", c.String())
}
