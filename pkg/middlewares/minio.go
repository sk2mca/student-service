package middlewares

import (
	"context"
	"fmt"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

func (minioSecret *MinIOSecret) ConfigureMinIO() (*minio.Client, error) {

	URL := fmt.Sprintf("%s:%s", minioSecret.Host, minioSecret.PORT)
	minioClient, err := minio.New(URL, &minio.Options{
		Creds:  credentials.NewStaticV4(minioSecret.Username, minioSecret.Password, ""),
		Secure: false,
	})

	exist, err := minioClient.BucketExists(context.Background(), "student-files")
	if !exist {
		minioClient.MakeBucket(context.Background(), "student-files", minio.MakeBucketOptions{})
	}

	return minioClient, err
}
