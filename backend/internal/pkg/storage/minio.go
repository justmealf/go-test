package storage

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type StorageClient interface {
	UploadFile(ctx context.Context, bucketName, objectName string, reader io.Reader, objectSize int64, contentType string) (string, error)
}

type minioStorage struct {
	client *minio.Client
}

func InitMinIO() (StorageClient, error) {
	endpoint := os.Getenv("MINIO_ENDPOINT") // minio:9000
	accessKey := os.Getenv("MINIO_ROOT_USER")
	secretKey := os.Getenv("MINIO_ROOT_PASSWORD")
	bucketName := getEnv("MINIO_BUCKET", "helpdesk-attachments")

	if accessKey == "" {
		accessKey = "minioadmin"
	}
	if secretKey == "" {
		secretKey = "minioadmin"
	}

	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: false,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MinIO: %w", err)
	}

	ctx := context.Background()
	exists, errBucket := client.BucketExists(ctx, bucketName)
	if errBucket == nil && !exists {
		_ = client.MakeBucket(ctx, bucketName, minio.MakeBucketOptions{})
	}

	// --- SET PUBLIC READ POLICY DARI GO SDK ---
	policyJSON := fmt.Sprintf(`{
		"Version": "2012-10-17",
		"Statement": [
			{
				"Effect": "Allow",
				"Principal": {"AWS": ["*"]},
				"Action": ["s3:GetObject"],
				"Resource": ["arn:aws:s3:::%s/*"]
			}
		]
	}`, bucketName)

	if err := client.SetBucketPolicy(ctx, bucketName, policyJSON); err != nil {
		log.Printf("Warning: Gagal mengatur public bucket policy: %v", err)
	} else {
		log.Printf("Bucket %s berhasil di-set ke PUBLIC READ", bucketName)
	}

	return &minioStorage{client: client}, nil
}

func (m *minioStorage) UploadFile(ctx context.Context, bucketName, objectName string, reader io.Reader, objectSize int64, contentType string) (string, error) {
	if bucketName == "" {
		bucketName = getEnv("MINIO_BUCKET", "helpdesk-attachments")
	}

	_, err := m.client.PutObject(ctx, bucketName, objectName, reader, objectSize, minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		return "", fmt.Errorf("failed to upload object to MinIO: %w", err)
	}

	fileURL := fmt.Sprintf("/%s/%s", bucketName, objectName)
	return fileURL, nil
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return fallback
}
