package config

import (
	"net"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/db"
)

func TestErrorDetailsShowInLocalDevelopmentOnly(t *testing.T) {
	for environment, want := range map[config.Environment]bool{"local": true, "production": false} {
		cfg := config.Config{App: config.App{Env: environment, Debug: true}}

		Configure(&cfg, config.NewEnv(nil))

		if cfg.App.Debug != want {
			t.Errorf("%s: debug is %t", environment, cfg.App.Debug)
		}
	}
}

func TestForcedHTTPSMakesCookiesSecure(t *testing.T) {
	var cfg config.Config

	Configure(&cfg, config.NewEnv(map[string]string{"FORCE_HTTPS": "true"}))

	if cfg.Session.Secure != config.SecureAlways {
		t.Errorf("got %v", cfg.Session.Secure)
	}
}

func TestKoelVariablesSpellOutAPostgresConnection(t *testing.T) {
	env := config.NewEnv(map[string]string{"DB_HOST": "db.local", "DB_DATABASE": "koel", "DB_USERNAME": "koel"})

	if got := ConnectionURL("pgsql", env); got != "postgres://koel:@db.local:5432/koel" {
		t.Errorf("the connection is %s", got)
	}
}

func TestMariaDBIsToldApartFromMySQL(t *testing.T) {
	env := config.NewEnv(nil)

	if got := ConnectionURL("mariadb", env); got != "mariadb://forge:@127.0.0.1:3306/forge" {
		t.Errorf("the MariaDB connection is %s", got)
	}

	if got := ConnectionURL("mysql", env); got != "mysql://forge:@127.0.0.1:3306/forge" {
		t.Errorf("the MySQL connection is %s", got)
	}
}

func TestAMySQLConnectionSpeaksSQLThatMariaDBAccepts(t *testing.T) {
	connection, err := db.Open(db.Config{URL: ConnectionURL("mysql", config.NewEnv(nil))}, MySQLDriver)
	if err != nil {
		t.Fatal(err)
	}
	defer connection.Close()

	if connection.Dialect() != db.MariaDB {
		t.Errorf("the dialect is %s", connection.Dialect())
	}
}

func TestSQLiteConnectionsDefaultToTheirOwnFiles(t *testing.T) {
	if got := ConnectionURL("sqlite-persistent", config.NewEnv(nil)); got != "sqlite:database/koel.sqlite" {
		t.Errorf("the connection is %s", got)
	}
}

func TestKoelCacheDriversPickASharedStore(t *testing.T) {
	cases := []struct {
		env   map[string]string
		store string
	}{
		{nil, "database"},
		{map[string]string{"CACHE_DRIVER": "redis"}, "redis"},
		{map[string]string{"CACHE_DRIVER": "redis", "CACHE_STORE": "memory"}, "memory"},
	}

	for _, c := range cases {
		cache := config.Cache{Store: "memory"}
		configureCache(&cache, config.NewEnv(c.env))

		if cache.Store != c.store {
			t.Errorf("%v: the store is %s", c.env, cache.Store)
		}
	}
}

func imagesDisk(t *testing.T, env map[string]string) config.Disk {
	t.Helper()

	var filesystems config.Filesystems
	configureFilesystems(&filesystems, config.NewEnv(env))

	return filesystems.Disks["images"]
}

func TestLocalImagesAreServedFromTheirOwnFolder(t *testing.T) {
	want := config.LocalDisk{Root: "storage/app/public/images", Mount: "/storage/images", Public: true}

	if disk := imagesDisk(t, nil); disk != want {
		t.Errorf("the images disk is %+v", disk)
	}
}

func TestACustomImageFolderStaysUnderPublic(t *testing.T) {
	want := config.LocalDisk{Root: "public/covers", Mount: "/covers", Public: true}

	if disk := imagesDisk(t, map[string]string{"IMAGE_STORAGE_DIR": "/covers/"}); disk != want {
		t.Errorf("the images disk is %+v", disk)
	}
}

func TestTheSongBucketReadsKoelsRegion(t *testing.T) {
	var filesystems config.Filesystems
	configureFilesystems(&filesystems, config.NewEnv(map[string]string{"AWS_BUCKET": "songs", "AWS_REGION": "auto"}))

	disk, ok := filesystems.Disks["s3"].(config.S3Disk)
	if !ok || disk.Bucket != "songs" || disk.Region != "auto" {
		t.Errorf("the s3 disk is %+v", filesystems.Disks["s3"])
	}
}

func TestKoelsExampleSettingsSendThroughSMTPWithoutCredentials(t *testing.T) {
	env := config.NewEnv(map[string]string{
		"MAIL_HOST":       "mailhog",
		"MAIL_PORT":       "1025",
		"MAIL_USERNAME":   "null",
		"MAIL_ENCRYPTION": "null",
	})

	var mail config.Mail
	configureMail(&mail, env)
	if mail.Mailer != SMTP {
		t.Errorf("the mailer is %s", mail.Mailer)
	}

	want := SMTPSettings{Host: "mailhog", Port: 1025, Encryption: OpportunisticTLS}
	if settings := smtpSettings(env); settings != want {
		t.Errorf("the settings are %+v", settings)
	}
}

func TestPort465UsesImplicitTLS(t *testing.T) {
	if settings := smtpSettings(config.NewEnv(map[string]string{"MAIL_PORT": "465"})); settings.Encryption != ImplicitTLS {
		t.Errorf("the encryption is %v", settings.Encryption)
	}
}

func TestKoelVariablesSpellOutTheRedisServer(t *testing.T) {
	env := config.NewEnv(map[string]string{"REDIS_HOST": "cache.local", "REDIS_PASSWORD": "p@ss", "REDIS_PORT": "6380"})

	if got := koelRedisURL(env); got != "redis://:p%40ss@cache.local:6380" {
		t.Errorf("the URL is %s", got)
	}
}

func TestPrivateSubnetsExpandAmongTheTrustedProxies(t *testing.T) {
	proxies := KoelFromEnv(config.NewEnv(map[string]string{"TRUSTED_PROXIES": "203.0.113.9, PRIVATE_SUBNETS"})).TrustedProxies

	if !slices.Equal(proxies, append([]string{"203.0.113.9"}, privateSubnets...)) {
		t.Errorf("the proxies are %v", proxies)
	}
}

func TestMySQLConnectsThroughTheSocketKoelNames(t *testing.T) {
	directory, err := os.MkdirTemp("", "koel")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(directory) })

	socket := filepath.Join(directory, "mysql.sock")
	listener, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	accepted := make(chan struct{})
	go func() {
		if connection, err := listener.Accept(); err == nil {
			connection.Close()
			close(accepted)
		}
	}()

	connectionURL := ConnectionURL("mysql", config.NewEnv(map[string]string{"DB_SOCKET": socket}))
	pool, _, err := MySQLDriver.Open(db.Config{URL: connectionURL})
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	_ = pool.PingContext(t.Context())

	select {
	case <-accepted:
	case <-time.After(5 * time.Second):
		t.Error("nothing connected to the socket")
	}
}

func TestFLACNeedsTranscodingUnlessTurnedOff(t *testing.T) {
	transcodesFLAC := Streaming{TranscodesFLAC: true}
	keepsFLAC := Streaming{}

	if !transcodesFLAC.MimeTypeNeedsTranscoding("audio/flac") || keepsFLAC.MimeTypeNeedsTranscoding("audio/flac") {
		t.Error("FLAC should be transcoded only when TRANSCODE_FLAC is on")
	}

	if !keepsFLAC.MimeTypeNeedsTranscoding("audio/amr") || keepsFLAC.MimeTypeNeedsTranscoding("audio/mpeg") {
		t.Error("only formats browsers can't play should be transcoded")
	}
}

func TestATranscodeBitRateOfZeroLeavesTheBitRateToTheOutputOne(t *testing.T) {
	streaming := StreamingFromEnv(config.NewEnv(map[string]string{"TRANSCODE_BIT_RATE": "0", "OUTPUT_BIT_RATE": "192"}))

	if got := streaming.BitRate(); got != 192 {
		t.Errorf("the bit rate is %d", got)
	}
}

func TestKoelSearchDriversPickAnEngine(t *testing.T) {
	cases := []struct {
		env    map[string]string
		engine string
	}{
		{nil, Bleve},
		{map[string]string{"SCOUT_DRIVER": "tntsearch"}, Bleve},
		{map[string]string{"SCOUT_DRIVER": "database"}, "database"},
		{map[string]string{"SCOUT_DRIVER": "algolia"}, Algolia},
		{map[string]string{"SCOUT_DRIVER": "algolia", "SEARCH_ENGINE": "tantivy"}, Bleve},
	}

	for _, c := range cases {
		var search config.Search
		configureSearch(&search, config.NewEnv(c.env))

		if search.Engine != c.engine {
			t.Errorf("%v: the engine is %s", c.env, search.Engine)
		}
	}
}

func TestOnlyTurningLiveEventsOffStopsThem(t *testing.T) {
	for connection, want := range map[string]bool{
		"": true, "sse": true, "pusher": true, "reverb": true, "null": true, "log": false, "discard": false,
	} {
		if got := SendsLiveEvents(config.NewEnv(map[string]string{"BROADCAST_CONNECTION": connection})); got != want {
			t.Errorf("%q: sends live events is %t", connection, got)
		}
	}
}

func TestJobsWaitForAWorkerUnlessToldOtherwise(t *testing.T) {
	for connection, want := range map[string]string{"": "database", "sync": "sync"} {
		queue := config.Queue{Default: "sync"}
		configureQueue(&queue, config.NewEnv(map[string]string{"QUEUE_CONNECTION": connection}))

		if queue.Default != want {
			t.Errorf("%q: the connection is %s", connection, queue.Default)
		}
	}
}
