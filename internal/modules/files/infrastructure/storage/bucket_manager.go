package storage

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"

	"maagi/internal/shared/domain"
)

// BucketManager handles S3 bucket operations
type BucketManager struct {
	s3Client *s3.Client
	logger   domain.Logger
}

// NewBucketManager creates a new bucket manager
func NewBucketManager(s3Client *s3.Client, logger domain.Logger) *BucketManager {
	return &BucketManager{
		s3Client: s3Client,
		logger:   logger,
	}
}

// BucketExists checks if a bucket exists
func (bm *BucketManager) BucketExists(ctx context.Context, bucketName string) (bool, error) {
	_, err := bm.s3Client.HeadBucket(ctx, &s3.HeadBucketInput{
		Bucket: aws.String(bucketName),
	})

	if err != nil {
		var apiErr smithy.APIError
		if errors.As(err, &apiErr) {
			switch apiErr.ErrorCode() {
			case "NoSuchBucket", "NotFound", "Forbidden":
				return false, nil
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
		input.CreateBucketConfiguration = &types.CreateBucketConfiguration{
			LocationConstraint: types.BucketLocationConstraint(region),
		}
	}

	_, err = bm.s3Client.CreateBucket(ctx, input)
	if err != nil {
		// Check if bucket was created by another process (race condition)
		var owned *types.BucketAlreadyOwnedByYou
		var exists *types.BucketAlreadyExists
		if errors.As(err, &owned) || errors.As(err, &exists) {
			if bm.logger != nil {
				bm.logger.Info("Bucket was created by another process",
					domain.Field{Key: "bucket", Value: bucketName})
			}
			return nil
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
	_, err := bm.s3Client.DeleteBucket(ctx, &s3.DeleteBucketInput{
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
	result, err := bm.s3Client.ListBuckets(ctx, &s3.ListBucketsInput{})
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
	_, err := bm.s3Client.PutBucketPolicy(ctx, &s3.PutBucketPolicyInput{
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
	_, err := bm.s3Client.PutBucketVersioning(ctx, &s3.PutBucketVersioningInput{
		Bucket: aws.String(bucketName),
		VersioningConfiguration: &types.VersioningConfiguration{
			Status: types.BucketVersioningStatusEnabled,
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
	corsRules := make([]types.CORSRule, 0, len(allowedOrigins))
	for _, origin := range allowedOrigins {
		corsRules = append(corsRules, types.CORSRule{
			AllowedHeaders: []string{"*"},
			AllowedMethods: []string{"GET", "PUT", "POST", "DELETE"},
			AllowedOrigins: []string{origin},
			ExposeHeaders:  []string{"ETag"},
			MaxAgeSeconds:  aws.Int32(3000),
		})
	}

	_, err := bm.s3Client.PutBucketCors(ctx, &s3.PutBucketCorsInput{
		Bucket: aws.String(bucketName),
		CORSConfiguration: &types.CORSConfiguration{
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
	result, err := bm.s3Client.GetBucketLocation(ctx, &s3.GetBucketLocationInput{
		Bucket: aws.String(bucketName),
	})

	if err != nil {
		return "", fmt.Errorf("failed to get bucket region: %w", err)
	}

	region := string(result.LocationConstraint)
	if region == "" {
		region = "us-east-1" // Default region when LocationConstraint is nil
	}

	return region, nil
}

// EmptyBucket deletes all objects in a bucket (for cleanup)
func (bm *BucketManager) EmptyBucket(ctx context.Context, bucketName string) error {
	// List all objects, page by page, deleting each
	paginator := s3.NewListObjectsV2Paginator(bm.s3Client, &s3.ListObjectsV2Input{
		Bucket: aws.String(bucketName),
	})
	var err error
	for paginator.HasMorePages() {
		page, pageErr := paginator.NextPage(ctx)
		if pageErr != nil {
			err = pageErr
			break
		}
		for _, obj := range page.Contents {
			_, delErr := bm.s3Client.DeleteObject(ctx, &s3.DeleteObjectInput{
				Bucket: aws.String(bucketName),
				Key:    obj.Key,
			})
			if delErr != nil && bm.logger != nil {
				bm.logger.Error("Failed to delete object during bucket empty",
					domain.Field{Key: "bucket", Value: bucketName},
					domain.Field{Key: "key", Value: aws.ToString(obj.Key)},
					domain.Field{Key: "error", Value: delErr.Error()})
			}
		}
	}

	if err != nil {
		return fmt.Errorf("failed to empty bucket: %w", err)
	}

	if bm.logger != nil {
		bm.logger.Info("Bucket emptied successfully",
			domain.Field{Key: "bucket", Value: bucketName})
	}

	return nil
}
