package aws

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"

	"cloudctl/pkg/resources"
)

type AWSProvider struct {
	cfg    aws.Config
	ec2    *ec2.Client
	s3     *s3.Client
	region string
}

// NewAWSProvider creates a new AWS provider instance
func NewAWSProvider(region string) *AWSProvider {
	return &AWSProvider{
		region: region,
	}
}

// Authenticate initializes AWS clients with credentials
func (p *AWSProvider) Authenticate(ctx context.Context) error {
	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(p.region))
	if err != nil {
		return fmt.Errorf("failed to load AWS configs: %w", err)
	}

	p.cfg = cfg
	p.ec2 = ec2.NewFromConfig(cfg)
	p.s3 = s3.NewFromConfig(cfg)

	return nil
}

// ListInstances returns all EC2 instances in the specified region
func (p *AWSProvider) ListInstances(ctx context.Context, region string) ([]*resources.Resource, error) {
	if region != "" && region != p.region {
		// Create a new client for the specified region
		cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(region))
		if err != nil {
			return nil, fmt.Errorf("failed to load configs for region %s: %w", region, err)
		}
		p.ec2 = ec2.NewFromConfig(cfg)
	}

	result, err := p.ec2.DescribeInstances(ctx, &ec2.DescribeInstancesInput{})
	if err != nil {
		return nil, fmt.Errorf("failed to describe instances: %w", err)
	}

	var instances []*resources.Resource

	for _, reservation := range result.Reservations {
		for _, instance := range reservation.Instances {
			resource := &resources.Resource{
				ID:       aws.ToString(instance.InstanceId),
				Name:     getInstanceName(instance.Tags),
				Type:     "instance",
				Provider: "aws",
				Region:   region,
				State:    string(instance.State.Name),
				Tags:     convertAWSTags(instance.Tags),
				Created:  aws.ToTime(instance.LaunchTime),
			}
			instances = append(instances, resource)
		}
	}

	return instances, nil
}

// CreateInstance creates a new EC2 instance
func (p *AWSProvider) CreateInstance(ctx context.Context, req *resources.CreateInstanceRequest) (*resources.Resource, error) {
	// Convert tags to AWS format
	awsTags := make([]types.Tag, 0, len(req.Tags)+1)
	awsTags = append(awsTags, types.Tag{
		Key:   aws.String("Name"),
		Value: aws.String(req.Name),
	})

	for k, v := range req.Tags {
		awsTags = append(awsTags, types.Tag{
			Key:   aws.String(k),
			Value: aws.String(v),
		})
	}

	input := &ec2.RunInstancesInput{
		ImageId:      aws.String(req.Image),
		InstanceType: types.InstanceType(req.InstanceType),
		MinCount:     aws.Int32(1),
		MaxCount:     aws.Int32(1),
		TagSpecifications: []types.TagSpecification{
			{
				ResourceType: types.ResourceTypeInstance,
				Tags:         awsTags,
			},
		},
	}

	result, err := p.ec2.RunInstances(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("failed to create instance: %w", err)
	}

	if len(result.Instances) == 0 {
		return nil, fmt.Errorf("no instance created")
	}

	instance := result.Instances[0]
	return &resources.Resource{
		ID:       aws.ToString(instance.InstanceId),
		Name:     req.Name,
		Type:     "instance",
		Provider: "aws",
		Region:   req.Region,
		State:    string(instance.State.Name),
		Tags:     req.Tags,
		Created:  time.Now(),
	}, nil
}

// DeleteInstance terminates an EC2 instance
func (p *AWSProvider) DeleteInstance(ctx context.Context, id string) error {
	_, err := p.ec2.TerminateInstances(ctx, &ec2.TerminateInstancesInput{
		InstanceIds: []string{id},
	})

	if err != nil {
		return fmt.Errorf("failed to terminate instance %s: %w", id, err)
	}

	return nil
}

// ListStorageBuckets returns all S3 buckets
func (p *AWSProvider) ListStorageBuckets(ctx context.Context) ([]*resources.Resource, error) {
	result, err := p.s3.ListBuckets(ctx, &s3.ListBucketsInput{})
	if err != nil {
		return nil, fmt.Errorf("failed to list buckets: %w", err)
	}

	var buckets []*resources.Resource

	for _, bucket := range result.Buckets {
		resource := &resources.Resource{
			ID:       aws.ToString(bucket.Name),
			Name:     aws.ToString(bucket.Name),
			Type:     "storage-bucket",
			Provider: "aws",
			State:    "available",
			Created:  aws.ToTime(bucket.CreationDate),
		}
		buckets = append(buckets, resource)
	}

	return buckets, nil
}

// CreateStorageBucket creates a new S3 bucket
func (p *AWSProvider) CreateStorageBucket(ctx context.Context, req *resources.CreateBucketRequest) (*resources.Resource, error) {
	input := &s3.CreateBucketInput{
		Bucket: aws.String(req.Name),
	}

	// Add region-specific configuration if not us-east-1
	if req.Region != "us-east-1" {
		input.CreateBucketConfiguration = &s3types.CreateBucketConfiguration{
			LocationConstraint: s3types.BucketLocationConstraint(req.Region),
		}
	}

	_, err := p.s3.CreateBucket(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("failed to create bucket: %w", err)
	}

	return &resources.Resource{
		ID:       req.Name,
		Name:     req.Name,
		Type:     "storage-bucket",
		Provider: "aws",
		Region:   req.Region,
		State:    "available",
		Tags:     req.Tags,
		Created:  time.Now(),
	}, nil
}

// DeleteStorageBucket deletes an S3 bucket
func (p *AWSProvider) DeleteStorageBucket(ctx context.Context, name string) error {
	_, err := p.s3.DeleteBucket(ctx, &s3.DeleteBucketInput{
		Bucket: aws.String(name),
	})

	if err != nil {
		return fmt.Errorf("failed to delete bucket %s: %w", name, err)
	}

	return nil
}

// GetProviderName returns the provider name
func (p *AWSProvider) GetProviderName() string {
	return "aws"
}

// GetSupportedRegions returns list of AWS regions
func (p *AWSProvider) GetSupportedRegions() []string {
	return []string{
		"us-east-1", "us-east-2", "us-west-1", "us-west-2",
		"eu-west-1", "eu-west-2", "eu-west-3", "eu-central-1",
		"ap-southeast-1", "ap-southeast-2", "ap-northeast-1",
	}
}

// Helper functions
func getInstanceName(tags []types.Tag) string {
	for _, tag := range tags {
		if aws.ToString(tag.Key) == "Name" {
			return aws.ToString(tag.Value)
		}
	}
	return ""
}

func convertAWSTags(tags []types.Tag) map[string]string {
	result := make(map[string]string)
	for _, tag := range tags {
		result[aws.ToString(tag.Key)] = aws.ToString(tag.Value)
	}
	return result
}
