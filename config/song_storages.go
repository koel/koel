package config

import "go.laravel.com/config"

type Dropbox struct {
	AppKey       string
	AppSecret    string
	RefreshToken string
}

func DropboxFromEnv(env *config.Env) Dropbox {
	return Dropbox{
		AppKey:       env.String("DROPBOX_APP_KEY", ""),
		AppSecret:    env.String("DROPBOX_APP_SECRET", ""),
		RefreshToken: env.String("DROPBOX_REFRESH_TOKEN", ""),
	}
}

type SFTP struct {
	Host       string
	Port       int
	Root       string
	Username   string
	Password   string
	PrivateKey string
	Passphrase string
}

func SFTPFromEnv(env *config.Env) SFTP {
	return SFTP{
		Host:       env.String("SFTP_HOST", ""),
		Port:       env.Int("SFTP_PORT", 22),
		Root:       env.String("SFTP_ROOT", ""),
		Username:   env.String("SFTP_USERNAME", ""),
		Password:   env.String("SFTP_PASSWORD", ""),
		PrivateKey: env.String("SFTP_PRIVATE_KEY", ""),
		Passphrase: env.String("SFTP_PASSPHRASE", ""),
	}
}

type WebDAV struct {
	BaseURL    string
	Username   string
	Password   string
	PathPrefix string
}

func WebDAVFromEnv(env *config.Env) WebDAV {
	return WebDAV{
		BaseURL:    env.String("WEBDAV_BASE_URL", ""),
		Username:   env.String("WEBDAV_USERNAME", ""),
		Password:   env.String("WEBDAV_PASSWORD", ""),
		PathPrefix: env.String("WEBDAV_PATH_PREFIX", ""),
	}
}
