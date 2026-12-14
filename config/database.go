package config

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"database/sql/driver"
	"errors"
	"net"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
	"go.laravel.com/config"
	"go.laravel.com/db"
	laravelmysql "go.laravel.com/db/mysql"
	"go.laravel.com/db/sqlite"
	modernsqlite "modernc.org/sqlite"
)

const (
	defaultConnection = "mysql"
	mysqlCATLSConfig  = "koel-ca"
	sqliteFilePrefix  = "sqlite::memory:?file="
)

var sqliteSyncSetting = regexp.MustCompile(`(?i)_sync|synchronous`)

func init() {
	modernsqlite.RegisterConnectionHook(skipSyncOnCommit)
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

// SQLiteDriver opens the file of a URL that sqliteFileURL wraps.
var SQLiteDriver db.Driver = sqliteDriver{sqlite.Driver}

type sqliteDriver struct {
	db.Driver
}

func (driver sqliteDriver) Open(cfg db.Config) (*sql.DB, db.Dialect, error) {
	cfg.URL = strings.TrimPrefix(cfg.URL, sqliteFilePrefix)

	return driver.Driver.Open(cfg)
}

// skipSyncOnCommit needs WAL: with another journal, a power cut could break the database.
func skipSyncOnCommit(connection modernsqlite.ExecQuerierContext, dsn string) error {
	_, query, _ := strings.Cut(dsn, "?")
	if sqliteSyncSetting.MatchString(query) {
		return nil
	}

	journal, err := journalMode(connection)
	if journal != "wal" || err != nil {
		return err
	}

	_, err = connection.ExecContext(context.Background(), "pragma synchronous = normal", nil)

	return err
}

func journalMode(connection modernsqlite.ExecQuerierContext) (string, error) {
	rows, err := connection.QueryContext(context.Background(), "pragma journal_mode", nil)
	if err != nil {
		return "", err
	}
	defer rows.Close()

	row := make([]driver.Value, 1)
	if err := rows.Next(row); err != nil {
		return "", err
	}

	mode, _ := row[0].(string)

	return mode, nil
}

// sqliteFileURL makes a SQLite file look like an in-memory database, since the framework loads the schema dump into
// any other one with the sqlite3 command, which a server may not have.
func sqliteFileURL(connectionURL string) string {
	if !strings.HasPrefix(connectionURL, "sqlite:") {
		return connectionURL
	}

	return sqliteFilePrefix + connectionURL
}

func configureDatabase(database *config.Database, env *config.Env) {
	koelName := env.String("DB_CONNECTION", defaultConnection)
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
	case "sqlite", "sqlite-e2e", "sqlite-persistent":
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

	defaultFile := "database/database.sqlite"
	switch koelName {
	case "sqlite-e2e":
		defaultFile = "database/e2e.sqlite"
	case "sqlite-persistent":
		defaultFile = "database/koel.sqlite"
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
