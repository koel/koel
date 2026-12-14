package remotedisk

import (
	"context"
	"sync"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"go.laravel.com/config"
	"go.laravel.com/date"
)

// UploadSigner signs links that take one new file of one size. The links the framework's disk gives take any size, and
// replace what is there.
type UploadSigner struct {
	bucket string
	client func() (*s3.PresignClient, error)
}

// SignedUpload is a link to send a file to, with the headers to send along.
type SignedUpload struct {
	URL       string
	Headers   map[string]string
	ExpiresAt time.Time
}

func NewUploadSigner(disk config.S3Disk) UploadSigner {
	return UploadSigner{
		bucket: disk.Bucket,
		client: sync.OnceValues(func() (*s3.PresignClient, error) { return newPresignClient(disk) }),
	}
}

func newPresignClient(disk config.S3Disk) (*s3.PresignClient, error) {
	settings := aws.Config{Region: disk.Region}

	if keys := disk.Credentials; keys.AccessKeyID != "" && keys.SecretAccessKey != "" {
		settings.Credentials = credentials.NewStaticCredentialsProvider(keys.AccessKeyID, keys.SecretAccessKey, keys.SessionToken)
	} else {
		var err error
		if settings, err = awsconfig.LoadDefaultConfig(context.Background(), awsconfig.WithRegion(disk.Region)); err != nil {
			return nil, err
		}
	}

	return s3.NewPresignClient(s3.NewFromConfig(settings, func(options *s3.Options) {
		options.UsePathStyle = disk.PathStyle
		options.RequestChecksumCalculation = aws.RequestChecksumCalculationWhenRequired

		if disk.Endpoint != "" {
			options.BaseEndpoint = &disk.Endpoint
		}
	})), nil
}

func (signer UploadSigner) Sign(ctx context.Context, path string, size int64) (SignedUpload, error) {
	const onlyIfMissing = "*"

	client, err := signer.client()
	if err != nil {
		return SignedUpload{}, err
	}

	input := &s3.PutObjectInput{
		Bucket:        &signer.bucket,
		Key:           &path,
		ContentLength: &size,
		IfNoneMatch:   aws.String(onlyIfMissing),
	}

	request, err := client.PresignPutObject(ctx, input, s3.WithPresignExpires(linkLifetime))
	if err != nil {
		return SignedUpload{}, err
	}

	return SignedUpload{
		URL:       request.URL,
		Headers:   map[string]string{"If-None-Match": onlyIfMissing},
		ExpiresAt: date.Now(ctx).Add(linkLifetime),
	}, nil
}
