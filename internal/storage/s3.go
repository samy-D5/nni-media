package storage

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"time"

	//"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"

	//"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	//"github.com/aws/aws-sdk-go-v2/service/s3/presign"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/joho/godotenv"
)

type S3Storage struct {
	Client *s3.Client
	Bucket string
	Region string
}

func NewS3Storage() (*S3Storage, error) {
	_ = godotenv.Load() // load .env into os.Environ()
	// Load AWS config
	cfg, err := config.LoadDefaultConfig(context.TODO())
		if err != nil {
		return nil, err
	}

	bucket := os.Getenv("AWS_BUCKET_NAME")
	if bucket == "" {
		return nil, fmt.Errorf("AWS_BUCKET_NAME is not set")
	}

	region := os.Getenv("AWS_REGION")
	if region == "" {
		return nil, fmt.Errorf("AWS_REGION is not set")
	}

	client := s3.NewFromConfig(cfg)

	return &S3Storage{
		Client: client,
		Bucket: bucket,
		Region: region,
	}, nil
}

func (s *S3Storage) UploadFile(file multipart.File, fileName string) (string, error) {
	uploader := manager.NewUploader(s.Client)

	// Read file into buffer
	buf := new(bytes.Buffer)
	_, err := io.Copy(buf, file)
	if err != nil {
		return "", err
	}

	// Upload
	_, err = uploader.Upload(context.TODO(), &s3.PutObjectInput{
		Bucket: aws.String(s.Bucket),
		Key:    aws.String(fileName),
		Body:   bytes.NewReader(buf.Bytes()),
		//ACL:    "public-read", // OPTIONAL : make file public
	})
	if err != nil {
		return "", err
	}

	// Construct public S3 URL (works if bucket policy allows public access or presigned URLs used)
	url := fmt.Sprintf("https://%s.s3.%s.amazonaws.com/%s", s.Bucket, s.Region, fileName)
	return url, nil
}

func (s *S3Storage) DeleteFile(ctx context.Context, key string) error {
	_, err := s.Client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(s.Bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return fmt.Errorf("failed to delete object: %w", err)
	}

	// Confirm deletion using waiter
	waiter := s3.NewObjectNotExistsWaiter(s.Client)

	err = waiter.Wait(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(s.Bucket),
		Key:    aws.String(key),
	}, 5*time.Second, // Polling interval
		//30*time.Second, //Max time to wait
	)
	if err != nil {
		return fmt.Errorf("error waiting for object deletion: %w", err)
	}

	return nil
}

