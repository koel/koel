package config

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"errors"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
	"go.laravel.com/config"
	"go.laravel.com/db"
	laravelmysql "go.laravel.com/db/mysql"
	"go.laravel.com/db/sqlite"
)

const (
	SQLiteConnection  = "sqlite-persistent"
	MySQLConnection   = "mysql"
	SQLiteFolder      = "database"
	DefaultSQLiteFile = SQLiteFolder + "/koel.sqlite"

	mysqlCATLSConfig = "koel-ca"
	sqliteFilePrefix = "sqlite::memory:?file="
)

// ConnectionVariables describe the database that DB_CONNECTION names.
var ConnectionVariables = []string{
	"DATABASE_URL", "DB_URL", "DB_HOST", "DB_PORT", "DB_DATABASE", "DB_USERNAME", "DB_PASSWORD", "DB_SOCKET",
	"MYSQL_ATTR_SSL_CA",
}

// MySQLDriver writes MariaDB's SQL to every server, since DB_CONNECTION=mysql may name either one. MySQL accepts it,
// except for RETURNING, vectors, and shared locks with SKIP LOCKED or NOWAIT, so don't use those.
var MySQLDriver db.Driver = mysqlDriver{laravelmysql.Driver}

type mysqlDriver struct {
	db.Driver
}

func (driver mysqlDriver) Open(cfg db.Config) (*sql.DB, db.Dialect, error) {
	pool, _, err := driver.Driver.Open(cfg)

	return pool, db.MariaDB, err
}

// SQLiteDriver opens the file of a URL that sqliteFileURL wraps, without waiting for the disk on every commit.
var SQLiteDriver db.Driver = sqliteDriver{sqlite.Driver}

type sqliteDriver struct {
	db.Driver
}

func (driver sqliteDriver) Open(cfg db.Config) (*sql.DB, db.Dialect, error) {
	path, query, _ := strings.Cut(strings.TrimPrefix(cfg.URL, sqliteFilePrefix), "?")
	cfg.URL = path + "?_pragma=synchronous(normal)&" + query

	return driver.Driver.Open(cfg)
}

// sqliteFileURL makes a SQLite file look like an in-memory database, since the framework loads the schema dump into
// any other one with the sqlite3 command, which a server may not have.
func sqliteFileURL(connectionURL string) string {
	if !strings.HasPrefix(connectionURL, "sqlite:") {
		return connectionURL
	}

	return sqliteFilePrefix + connectionURL
}

// SQLiteFile is the path of the connection's SQLite file, and empty for any other database.
func SQLiteFile(connectionURL string) string {
	wrapped, isFile := strings.CutPrefix(connectionURL, sqliteFilePrefix+"sqlite:")
	path, _, _ := strings.Cut(strings.TrimPrefix(wrapped, "//"), "?")
	if !isFile || path == ":memory:" {
		return ""
	}

	return path
}

// defaultConnection stays MySQL for an installation that describes its database without DB_CONNECTION.
func defaultConnection(env *config.Env) string {
	for _, name := range ConnectionVariables {
		if _, ok := env.Lookup(name); ok {
			return MySQLConnection
		}
	}

	return SQLiteConnection
}

func configureDatabase(database *config.Database, env *config.Env) {
	koelName := env.String("DB_CONNECTION", defaultConnection(env))
	driver := DriverName(koelName)

	connection := database.Connection
	connection.URL = sqliteFileURL(env.String("DATABASE_URL", ConnectionURL(koelName, env)))
	connection.TimePrecision = time.Second
	if driver == "mysql" || driver == "mariadb" {
		connection.Init = []string{"SET NAMES utf8mb4 COLLATE utf8mb4_unicode_ci"}
	}

	database.Default = driver
	if database.Connections == nil {
		database.Connections = map[string]config.Connection{}
	}
	database.Connections[driver] = connection
}

// DriverName names the connection after its driver, which is also the name of its schema dump, such as
// sqlite-schema.sql.
func DriverName(koelName string) string {
	switch koelName {
	case "sqlite", "sqlite-e2e", SQLiteConnection:
		return "sqlite"
	case "pgsql", "postgres":
		return "pgsql"
	case "mariadb":
		return "mariadb"
	default:
		return "mysql"
	}
}

// ConnectionURL spells out the connection Koel's DB_* variables describe.
func ConnectionURL(koelName string, env *config.Env) string {
	switch DriverName(koelName) {
	case "sqlite":
		return sqliteURL(koelName, env)
	case "pgsql":
		return serverURL("postgres", 5432, env).String()
	default:
		return mysqlURL(koelName, env)
	}
}

func sqliteURL(koelName string, env *config.Env) string {
	if url, ok := env.Lookup("DB_URL"); ok {
		return url
	}

	defaultFile := SQLiteFolder + "/database.sqlite"
	switch koelName {
	case "sqlite-e2e":
		defaultFile = SQLiteFolder + "/e2e.sqlite"
	case SQLiteConnection:
		defaultFile = DefaultSQLiteFile
	}

	return "sqlite:" + env.String("DB_DATABASE", defaultFile)
}

func mysqlURL(koelName string, env *config.Env) string {
	scheme := "mysql"
	if koelName == "mariadb" {
		scheme = "mariadb"
	}

	if socket, ok := env.Lookup("DB_SOCKET"); ok {
		dialThroughSocket(socket)
	}

	connection := serverURL(scheme, 3306, env)
	if env.Value("MYSQL_ATTR_SSL_CA", false, registerCertificateAuthority) {
		connection.RawQuery = url.Values{"tls": {mysqlCATLSConfig}}.Encode()
	}

	return connection.String()
}

// dialThroughSocket sends the MySQL driver's connections to the Unix socket, since the framework's driver dials only
// TCP.
func dialThroughSocket(socket string) {
	mysql.RegisterDialContext("tcp", func(ctx context.Context, _ string) (net.Conn, error) {
		var dialer net.Dialer

		return dialer.DialContext(ctx, "unix", socket)
	})
}

func serverURL(scheme string, defaultPort int, env *config.Env) *url.URL {
	return &url.URL{
		Scheme: scheme,
		User:   url.UserPassword(env.String("DB_USERNAME", "forge"), env.String("DB_PASSWORD", "")),
		Host:   net.JoinHostPort(env.String("DB_HOST", "127.0.0.1"), strconv.Itoa(env.Int("DB_PORT", defaultPort))),
		Path:   "/" + env.String("DB_DATABASE", "forge"),
	}
}

func registerCertificateAuthority(path string) (bool, error) {
	pem, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}

	authorities := x509.NewCertPool()
	if !authorities.AppendCertsFromPEM(pem) {
		return false, errors.New("isn't a PEM certificate")
	}

	err = mysql.RegisterTLSConfig(mysqlCATLSConfig, &tls.Config{
		InsecureSkipVerify: true,
		VerifyPeerCertificate: func(rawCertificates [][]byte, _ [][]*x509.Certificate) error {
			return verifyChain(rawCertificates, authorities)
		},
	})

	return err == nil, err
}

func verifyChain(rawCertificates [][]byte, authorities *x509.CertPool) error {
	if len(rawCertificates) == 0 {
		return errors.New("the database server sent no certificate")
	}

	intermediates := x509.NewCertPool()
	var leaf *x509.Certificate
	for i, raw := range rawCertificates {
		certificate, err := x509.ParseCertificate(raw)
		if err != nil {
			return err
		}
		if i == 0 {
			leaf = certificate
		} else {
			intermediates.AddCert(certificate)
		}
	}

	_, err := leaf.Verify(x509.VerifyOptions{Roots: authorities, Intermediates: intermediates})

	return err
}
