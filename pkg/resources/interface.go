package resources

import (
	"context"
	"time"
)

// Resource represents a cloud resource
type Resource struct {
	ID       string            `json:"id"`
	Name     string            `json:"name"`
	Type     string            `json:"type"`
	Provider string            `json:"provider"`
	Region   string            `json:"region"`
	State    string            `json:"state"`
	Tags     map[string]string `json:"tags"`
	Created  time.Time         `json:"created"`
	Cost     *Cost             `json:"cost,omitempty"`
}

// Cost represents resource cost information
type Cost struct {
	Monthly  float64 `json:"monthly"`
	Currency string  `json:"currency"`
}

// Provider interface that all cloud providers must implement
type Provider interface {
	// Authentication
	Authenticate(ctx context.Context) error

	// Resource operations
	ListInstances(ctx context.Context, region string) ([]*Resource, error)
	CreateInstance(ctx context.Context, req *CreateInstanceRequest) (*Resource, error)
	DeleteInstance(ctx context.Context, id string) error

	ListStorageBuckets(ctx context.Context) ([]*Resource, error)
	CreateStorageBucket(ctx context.Context, req *CreateBucketRequest) (*Resource, error)
	DeleteStorageBucket(ctx context.Context, name string) error

	// Provider info
	GetProviderName() string
	GetSupportedRegions() []string
}

// Request structs for resource creation
type CreateInstanceRequest struct {
	Name         string            `json:"name"`
	InstanceType string            `json:"instance_type"`
	Image        string            `json:"image"`
	Region       string            `json:"region"`
	Tags         map[string]string `json:"tags"`
}

type CreateBucketRequest struct {
	Name   string            `json:"name"`
	Region string            `json:"region"`
	Tags   map[string]string `json:"tags"`
	Public bool              `json:"public"`
}
