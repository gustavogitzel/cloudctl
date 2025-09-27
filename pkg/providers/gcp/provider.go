package gcp

import (
	"context"
	"fmt"

	"cloudctl/pkg/resources"
)

type GCPProvider struct {
	projectID string
	region    string
}

// NewGCPProvider creates a new GCP provider instance
func NewGCPProvider(projectID, region string) *GCPProvider {
	return &GCPProvider{
		projectID: projectID,
		region:    region,
	}
}

// Authenticate initializes GCP clients with credentials
func (p *GCPProvider) Authenticate(ctx context.Context) error {
	// TODO: Implement GCP authentication
	return fmt.Errorf("GCP provider not implemented yet")
}

// ListInstances returns all Compute Engine instances
func (p *GCPProvider) ListInstances(ctx context.Context, region string) ([]*resources.Resource, error) {
	return nil, fmt.Errorf("GCP ListInstances not implemented yet")
}

// CreateInstance creates a new Compute Engine instance
func (p *GCPProvider) CreateInstance(ctx context.Context, req *resources.CreateInstanceRequest) (*resources.Resource, error) {
	return nil, fmt.Errorf("GCP CreateInstance not implemented yet")
}

// DeleteInstance deletes a Compute Engine instance
func (p *GCPProvider) DeleteInstance(ctx context.Context, id string) error {
	return fmt.Errorf("GCP DeleteInstance not implemented yet")
}

// ListStorageBuckets returns all Cloud Storage buckets
func (p *GCPProvider) ListStorageBuckets(ctx context.Context) ([]*resources.Resource, error) {
	return nil, fmt.Errorf("GCP ListStorageBuckets not implemented yet")
}

// CreateStorageBucket creates a new Cloud Storage bucket
func (p *GCPProvider) CreateStorageBucket(ctx context.Context, req *resources.CreateBucketRequest) (*resources.Resource, error) {
	return nil, fmt.Errorf("GCP CreateStorageBucket not implemented yet")
}

// DeleteStorageBucket deletes a Cloud Storage bucket
func (p *GCPProvider) DeleteStorageBucket(ctx context.Context, name string) error {
	return fmt.Errorf("GCP DeleteStorageBucket not implemented yet")
}

// GetProviderName returns the provider name
func (p *GCPProvider) GetProviderName() string {
	return "gcp"
}

// GetSupportedRegions returns list of GCP regions
func (p *GCPProvider) GetSupportedRegions() []string {
	return []string{
		"us-central1", "us-east1", "us-west1", "us-west2",
		"europe-west1", "europe-west2", "europe-west3",
		"asia-southeast1", "asia-northeast1",
	}
}
