package storage

import (
	"context"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/awserr"
	"github.com/aws/aws-sdk-go/service/s3"

	"maagi/internal/shared/domain"
)

// BucketManager handles S3 bucket operations
type BucketManager struct {
	s3Client *s3.S3
	logger   domain.Logger
}

// NewBucketManager creates a new bucket manager
func NewBucketManager(s3Client *s3.S3, logger domain.Logger) *BucketManager {
	return &BucketManager{
		s3Client: s3Client,
		logger:   logger,
	}
}

// BucketExists checks if a bucket exists
func (bm *BucketManager) BucketExists(ctx context.Context, bucketName string) (bool, error) {
	_, err := bm.s3Client.HeadBucketWithContext(ctx, &s3.HeadBucketInput{
		Bucket: aws.String(bucketName),
	})

	if err != nil {
		if aerr, ok := err.(awserr.Error); ok {
			switch aerr.Code() {
			case s3.ErrCodeNoSuchBucket, "NotFound", "Forbidden":
				return false, nil
			default:
				return false, fmt.Errorf("failed to check bucket existence: %w", err)
			}
		}
		return false, fmt.Errorf("failed to check bucket existence: %w", err)
	}

	return true, nil
}

// CreateBucket creates a new S3 bucket if it doesn't exist
func (bm *BucketManager) CreateBucket(ctx context.Context, bucketName, region string) error {
	// Check if bucket already exists
	exists, err := bm.BucketExists(ctx, bucketName)
	if err != nil {
		return fmt.Errorf("failed to check bucket existence: %w", err)
	}

	if exists {
		if bm.logger != nil {
			bm.logger.Info("Bucket already exists",
				domain.Field{Key: "bucket", Value: bucketName})
		}
		return nil
	}

	// Create bucket
	input := &s3.CreateBucketInput{
		Bucket: aws.String(bucketName),
	}

	// For regions other than us-east-1, we need to specify LocationConstraint
	if region != "" && region != "us-east-1" {
		input.CreateBucketConfiguration = &s3.CreateBucketConfiguration{
			LocationConstraint: aws.String(region),
		}
	}

	_, err = bm.s3Client.CreateBucketWithContext(ctx, input)
	if err != nil {
		// Check if bucket was created by another process (race condition)
		if aerr, ok := err.(awserr.Error); ok {
			if aerr.Code() == s3.ErrCodeBucketAlreadyOwnedByYou || aerr.Code() == s3.ErrCodeBucketAlreadyExists {
				if bm.logger != nil {
					bm.logger.Info("Bucket was created by another process",
						domain.Field{Key: "bucket", Value: bucketName})
				}
				return nil
			}
		}
		return fmt.Errorf("failed to create bucket: %w", err)
	}

	if bm.logger != nil {
		bm.logger.Info("Bucket created successfully",
			domain.Field{Key: "bucket", Value: bucketName},
			domain.Field{Key: "region", Value: region})
	}

	return nil
}

// EnsureBucket ensures a bucket exists, creating it if necessary
func (bm *BucketManager) EnsureBucket(ctx context.Context, bucketName, region string) error {
	return bm.CreateBucket(ctx, bucketName, region)
}

// EnsureBuckets ensures multiple buckets exist
func (bm *BucketManager) EnsureBuckets(ctx context.Context, bucketNames []string, region string) error {
	for _, bucketName := range bucketNames {
		if err := bm.EnsureBucket(ctx, bucketName, region); err != nil {
			return fmt.Errorf("failed to ensure bucket %s: %w", bucketName, err)
		}
	}
	return nil
}

// DeleteBucket deletes an S3 bucket (only if empty)
func (bm *BucketManager) DeleteBucket(ctx context.Context, bucketName string) error {
	_, err := bm.s3Client.DeleteBucketWithContext(ctx, &s3.DeleteBucketInput{
		Bucket: aws.String(bucketName),
	})

	if err != nil {
		return fmt.Errorf("failed to delete bucket: %w", err)
	}

	if bm.logger != nil {
		bm.logger.Info("Bucket deleted successfully",
			domain.Field{Key: "bucket", Value: bucketName})
	}

	return nil
}

// ListBuckets lists all S3 buckets
func (bm *BucketManager) ListBuckets(ctx context.Context) ([]string, error) {
	result, err := bm.s3Client.ListBucketsWithContext(ctx, &s3.ListBucketsInput{})
	if err != nil {
		return nil, fmt.Errorf("failed to list buckets: %w", err)
	}

	buckets := make([]string, 0, len(result.Buckets))
	for _, bucket := range result.Buckets {
		if bucket.Name != nil {
			buckets = append(buckets, *bucket.Name)
		}
	}

	return buckets, nil
}

// SetBucketPolicy sets a bucket policy for public or private access
func (bm *BucketManager) SetBucketPolicy(ctx context.Context, bucketName, policy string) error {
	_, err := bm.s3Client.PutBucketPolicyWithContext(ctx, &s3.PutBucketPolicyInput{
		Bucket: aws.String(bucketName),
		Policy: aws.String(policy),
	})

	if err != nil {
		return fmt.Errorf("failed to set bucket policy: %w", err)
	}

	if bm.logger != nil {
		bm.logger.Info("Bucket policy set successfully",
			domain.Field{Key: "bucket", Value: bucketName})
	}

	return nil
}

// EnableBucketVersioning enables versioning on a bucket
func (bm *BucketManager) EnableBucketVersioning(ctx context.Context, bucketName string) error {
	_, err := bm.s3Client.PutBucketVersioningWithContext(ctx, &s3.PutBucketVersioningInput{
		Bucket: aws.String(bucketName),
		VersioningConfiguration: &s3.VersioningConfiguration{
			Status: aws.String("Enabled"),
		},
	})

	if err != nil {
		return fmt.Errorf("failed to enable bucket versioning: %w", err)
	}

	if bm.logger != nil {
		bm.logger.Info("Bucket versioning enabled",
			domain.Field{Key: "bucket", Value: bucketName})
	}

	return nil
}

// SetBucketCORS configures CORS for a bucket
func (bm *BucketManager) SetBucketCORS(ctx context.Context, bucketName string, allowedOrigins []string) error {
	corsRules := make([]*s3.CORSRule, 0, len(allowedOrigins))
	for _, origin := range allowedOrigins {
		corsRules = append(corsRules, &s3.CORSRule{
			AllowedHeaders: []*string{aws.String("*")},
			AllowedMethods: []*string{
				aws.String("GET"),
				aws.String("PUT"),
				aws.String("POST"),
				aws.String("DELETE"),
			},
			AllowedOrigins: []*string{aws.String(origin)},
			ExposeHeaders:  []*string{aws.String("ETag")},
			MaxAgeSeconds:  aws.Int64(3000),
		})
	}

	_, err := bm.s3Client.PutBucketCorsWithContext(ctx, &s3.PutBucketCorsInput{
		Bucket: aws.String(bucketName),
		CORSConfiguration: &s3.CORSConfiguration{
			CORSRules: corsRules,
		},
	})

	if err != nil {
		return fmt.Errorf("failed to set bucket CORS: %w", err)
	}

	if bm.logger != nil {
		bm.logger.Info("Bucket CORS configured",
			domain.Field{Key: "bucket", Value: bucketName},
			domain.Field{Key: "origins", Value: strings.Join(allowedOrigins, ", ")})
	}

	return nil
}

// GetBucketRegion gets the region of a bucket
func (bm *BucketManager) GetBucketRegion(ctx context.Context, bucketName string) (string, error) {
	result, err := bm.s3Client.GetBucketLocationWithContext(ctx, &s3.GetBucketLocationInput{
		Bucket: aws.String(bucketName),
	})

	if err != nil {
		return "", fmt.Errorf("failed to get bucket region: %w", err)
	}

	region := aws.StringValue(result.LocationConstraint)
	if region == "" {
		region = "us-east-1" // Default region when LocationConstraint is nil
	}

	return region, nil
}

// EmptyBucket deletes all objects in a bucket (for cleanup)
func (bm *BucketManager) EmptyBucket(ctx context.Context, bucketName string) error {
	// List all objects
	err := bm.s3Client.ListObjectsV2PagesWithContext(ctx,
		&s3.ListObjectsV2Input{
			Bucket: aws.String(bucketName),
		},
		func(page *s3.ListObjectsV2Output, lastPage bool) bool {
			for _, obj := range page.Contents {
				// Delete each object
				_, err := bm.s3Client.DeleteObjectWithContext(ctx, &s3.DeleteObjectInput{
					Bucket: aws.String(bucketName),
					Key:    obj.Key,
				})
				if err != nil && bm.logger != nil {
					bm.logger.Error("Failed to delete object during bucket empty",
						domain.Field{Key: "bucket", Value: bucketName},
						domain.Field{Key: "key", Value: aws.StringValue(obj.Key)},
						domain.Field{Key: "error", Value: err.Error()})
				}
			}
			return !lastPage
		},
	)

	if err != nil {
		return fmt.Errorf("failed to empty bucket: %w", err)
	}

	if bm.logger != nil {
		bm.logger.Info("Bucket emptied successfully",
			domain.Field{Key: "bucket", Value: bucketName})
	}

	return nil
}
