package config

import (
	"strings"

	"go.laravel.com/config"
)

const defaultImageMount = "storage/images"

func configureFilesystems(filesystems *config.Filesystems, env *config.Env) {
	if filesystems.Disks == nil {
		filesystems.Disks = map[string]config.Disk{}
	}

	bucket := env.String("AWS_BUCKET", "")
	filesystems.Disks["s3"] = S3FromEnv(env)

	if env.String("IMAGE_STORAGE_DRIVER", "local") == "local" {
		filesystems.Disks["images"] = localImagesDisk(env.String("IMAGE_STORAGE_DIR", ""))

		return
	}

	filesystems.Disks["images"] = koelS3Disk(env, env.String("IMAGE_STORAGE_BUCKET", bucket), env.String("IMAGE_STORAGE_URL", ""))
}

// S3FromEnv is the bucket that song files go in.
func S3FromEnv(env *config.Env) config.S3Disk {
	return koelS3Disk(env, env.String("AWS_BUCKET", ""), env.String("AWS_URL", ""))
}

func localImagesDisk(customDirectory string) config.LocalDisk {
	directory := strings.Trim(customDirectory, "/")
	if directory == "" || directory == defaultImageMount {
		return config.LocalDisk{Root: "storage/app/public/images", Mount: "/" + defaultImageMount, Public: true}
	}

	return config.LocalDisk{Root: "public/" + directory, Mount: "/" + directory, Public: true}
}

func koelS3Disk(env *config.Env, bucket, publicURL string) config.S3Disk {
	return config.S3Disk{
		Bucket:    bucket,
		Region:    env.String("AWS_REGION", env.String("AWS_DEFAULT_REGION", "us-east-1")),
		Endpoint:  env.String("AWS_ENDPOINT", ""),
		PathStyle: env.Bool("AWS_USE_PATH_STYLE_ENDPOINT", false),
		URL:       publicURL,
		Credentials: config.AWSCredentials{
			AccessKeyID:     env.String("AWS_ACCESS_KEY_ID", ""),
			SecretAccessKey: env.String("AWS_SECRET_ACCESS_KEY", ""),
		},
	}
}
