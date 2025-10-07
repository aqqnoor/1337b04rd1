package storage

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type S3Storage struct {
	endpoint      string
	postBucket    string
	commentBucket string
}

func NewS3Storage(endpoint, postBucket, commentBucket string) *S3Storage {
	return &S3Storage{
		endpoint:      endpoint,
		postBucket:    postBucket,
		commentBucket: commentBucket,
	}
}

func (s *S3Storage) UploadPost(ctx context.Context, objectKey string, data []byte, contentType string) (string, error) {
	if len(data) > 5*1024*1024 {
		return "", errors.New("file is too large")
	}

	url := fmt.Sprintf("%s/%s/%s", s.endpoint, s.postBucket, objectKey)

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, url, bytes.NewReader(data))
	if err != nil {
		return "", nil
	}

	req.Header.Set("Content-type", contentType)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("upload failed: %s", string(body))
	}

	updatedURL := strings.Replace(url, "http://minio:9000", "http://localhost:9000", 1)

	return updatedURL, nil
}

func (s *S3Storage) UploadComment(ctx context.Context, objectKey string, data []byte, contentType string) (string, error) {
	if len(data) > 5*1024*1024 {
		return "", errors.New("file is too large")
	}

	url := fmt.Sprintf("%s/%s/%s", s.endpoint, s.commentBucket, objectKey)

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, url, bytes.NewReader(data))
	if err != nil {
		return "", nil
	}

	req.Header.Set("Content-type", contentType)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("upload failed: %s", string(body))
	}

	updatedURL := strings.Replace(url, "http://minio:9000", "http://localhost:9000", 1)

	return updatedURL, nil
}

// func (s *S3Storage) Delete(ctx context.Context, objectKey string) error {
// 	url := fmt.Sprintf("%s/%s/%s", s.endpoint, s.bucketName, objectKey)

// 	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, url, nil)
// 	if err != nil {
// 		return err
// 	}

// 	resp, err := http.DefaultClient.Do(req)
// 	if err != nil {
// 		return err
// 	}
// 	defer resp.Body.Close()

// 	if resp.StatusCode != http.StatusNoContent {
// 		body, _ := io.ReadAll(resp.Body)
// 		return fmt.Errorf("delete failed: %s", string(body))
// 	}
// 	return nil
// }
