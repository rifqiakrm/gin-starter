// Package miniosdk provides functions for MinIO integrations.
package miniosdk

import (
	"context"
	"fmt"
	"mime"
	"mime/multipart"
	"net/http"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/pkg/errors"

	"gin-starter/common/helper"
	"gin-starter/config"
)

// MinioBucket wraps MinIO client operations.
type MinioBucket struct {
	cfg    config.Config
	client *minio.Client
}

// NewMinioBucket initializes a MinIO client using the provided config.
func NewMinioBucket(_ context.Context, cfg config.Config) (*MinioBucket, error) {
	useSSL, _ := strconv.ParseBool(cfg.Minio.UseSSL)

	client, err := minio.New(cfg.Minio.Host, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.Minio.AccessKey, cfg.Minio.SecretKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		return nil, errors.Wrap(err, "[MinioBucket-NewMinioBucket] failed to create minio client")
	}

	return &MinioBucket{
		cfg:    cfg,
		client: client,
	}, nil
}

// Upload uploads a file to the configured MinIO bucket and returns its stored path.
func (m *MinioBucket) Upload(ctx context.Context, f *multipart.FileHeader, folder string) (string, error) {
	src, err := f.Open()
	if err != nil {
		return "", errors.Wrap(err, "[MinioBucket-Upload] unable to open file")
	}
	defer func(src multipart.File) {
		err := src.Close()
		if err != nil {
			return
		}
	}(src)

	ext := filepath.Ext(f.Filename)
	fileName := fmt.Sprintf("%s%s", helper.SHAEncrypt(f.Filename), ext)
	objectKey := fmt.Sprintf("%s/%s", folder, fileName)

	// Try to detect the MIME type from the extension
	contentType := mime.TypeByExtension(strings.ToLower(ext))
	if contentType == "" {
		// Fallback: sniff from first 512 bytes
		buffer := make([]byte, 512)
		n, _ := src.Read(buffer)
		contentType = http.DetectContentType(buffer[:n])
		// Reset file pointer so upload starts from beginning
		_, _ = src.Seek(0, 0)
	}

	// Upload the file with detected content type
	_, err = m.client.PutObject(
		ctx,
		m.cfg.Minio.Bucket,
		objectKey,
		src,
		f.Size,
		minio.PutObjectOptions{
			ContentType: contentType,
		},
	)
	if err != nil {
		return "", fmt.Errorf("[MinioBucket-Upload] failed to upload file: %w", err)
	}

	return objectKey, nil
}

// Delete removes a file from the MinIO bucket.
func (m *MinioBucket) Delete(ctx context.Context, key string) error {
	err := m.client.RemoveObject(ctx, m.cfg.Minio.Bucket, key, minio.RemoveObjectOptions{})
	if err != nil {
		return fmt.Errorf("[MinioBucket-Delete] failed to delete object: %w", err)
	}

	// Wait until object is deleted
	deadline := time.Now().Add(30 * time.Second)
	for {
		_, err := m.client.StatObject(ctx, m.cfg.Minio.Bucket, key, minio.StatObjectOptions{})
		if err != nil {
			// object not found → deleted
			break
		}
		if time.Now().After(deadline) {
			return errors.New("[MinioBucket-Delete] object still exists after timeout")
		}
		time.Sleep(2 * time.Second)
	}

	return nil
}

// GetPublicURL returns a direct public URL (works only if bucket policy is public).
func (m *MinioBucket) GetPublicURL(key string) string {
	return fmt.Sprintf("%s/%s/%s", m.cfg.Minio.Host, m.cfg.Minio.BucketPublic, key)
}

// GetPresignedURL returns a presigned URL with default expiry of 7 days
func (m *MinioBucket) GetPresignedURL(ctx context.Context, key string, expiry ...time.Duration) (string, error) {
	if key == "" {
		return "", nil
	}

	// default to 15 mins
	exp := 15 * time.Minute

	if len(expiry) > 0 {
		exp = expiry[0] // use provided expiry if passed
	}

	reqParams := make(url.Values)
	presignedURL, err := m.client.PresignedGetObject(
		ctx,
		m.cfg.Minio.Bucket,
		key,
		exp,
		reqParams,
	)
	if err != nil {
		return "", fmt.Errorf("[MinioBucket-GeneratePresignedURL] failed: %w", err)
	}

	return presignedURL.String(), nil
}
