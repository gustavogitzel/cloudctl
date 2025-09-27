# CloudCtl - Multi-Cloud Resource Manager

A unified CLI tool for managing cloud resources across AWS, Google Cloud Platform, and Microsoft Azure.

## Features

- **Unified Interface**: Same commands work across all cloud providers
- **Multi-Provider**: Support for AWS, GCP, and Azure
- **Resource Management**: Create, list, and delete instances and storage buckets
- **Flexible Output**: Table, JSON, and YAML output formats
- **Configuration**: YAML-based configuration with provider defaults

## Installation

```bash
git clone <repository>
cd cloudctl
go mod tidy
go build -o cloudctl
```

## Quick Start

### Configuration

Create a config file at `~/.cloudctl.yaml`:

```yaml
default:
  provider: aws
  region: us-east-1
  output: table

providers:
  aws:
    default_region: us-east-1
```

### Authentication

#### AWS
```bash
# Set environment variables
export AWS_ACCESS_KEY_ID=your_access_key
export AWS_SECRET_ACCESS_KEY=your_secret_key

# Or use AWS CLI
aws configure
```

#### GCP
```bash
export GOOGLE_APPLICATION_CREDENTIALS=/path/to/service-account.json
```

#### Azure
```bash
az login
```

## Usage

### List Resources

```bash
# List EC2 instances in AWS
cloudctl list instances --provider aws --region us-east-1

# List S3 buckets
cloudctl list buckets --provider aws

# List with JSON output
cloudctl list instances --provider aws --output json
```

### Create Resources

```bash
# Create EC2 instance
cloudctl create instance \
  --provider aws \
  --name my-web-server \
  --instance-type t2.micro \
  --region us-east-1 \
  --tags env=prod,team=backend

# Create S3 bucket
cloudctl create bucket \
  --provider aws \
  --name my-unique-bucket-name \
  --region us-east-1
```

### Delete Resources

```bash
# Delete instance (with confirmation)
cloudctl delete instance i-1234567890abcdef0 --provider aws

# Force delete bucket
cloudctl delete bucket my-bucket-name --provider aws --force
```

## Commands

- `cloudctl list [instances|buckets]` - List resources
- `cloudctl create [instance|bucket]` - Create resources
- `cloudctl delete [instance|bucket] [id]` - Delete resources

## Global Flags

- `--provider, -p` - Cloud provider (aws, gcp, azure)
- `--output, -o` - Output format (table, json, yaml)
- `--config` - Config file path
- `--verbose, -v` - Enable verbose output

## Example Workflows

### Multi-Cloud Instance Management

```bash
# List instances across providers
cloudctl list instances --provider aws
cloudctl list instances --provider gcp  
cloudctl list instances --provider azure

# Create instances in different clouds
cloudctl create instance --provider aws --name aws-vm --region us-east-1
cloudctl create instance --provider gcp --name gcp-vm --region us-central1
```

### Bulk Operations

```bash
# List all resources with tags
cloudctl list instances --provider aws --tags env=prod

# Create multiple tagged resources
cloudctl create instance --provider aws --name web-1 --tags env=prod,role=web
cloudctl create instance --provider aws --name web-2 --tags env=prod,role=web
```

## Architecture

- **Modular Design**: Each cloud provider is a separate module
- **Interface-Based**: All providers implement the same interface
- **Extensible**: Easy to add new providers and resource types
- **Caching**: Optional resource caching for performance

## Supported Resources

### Current
- Compute Instances (EC2, Compute Engine, Virtual Machines)
- Storage Buckets (S3, Cloud Storage, Blob Storage)

### Planned
- Databases (RDS, Cloud SQL, Azure Database)
- Networks (VPC, VNet, Subnets)
- Load Balancers
- DNS Records

## Development

### Adding a New Provider

1. Create provider directory: `pkg/providers/newprovider/`
2. Implement the `resources.Provider` interface
3. Add provider to command factories
4. Update documentation

### Adding a New Resource Type

1. Add methods to `resources.Provider` interface
2. Implement in all providers
3. Add command line support
4. Update help text

## Contributing

1. Fork the repository
2. Create a feature branch
3. Add tests for new functionality
4. Submit a pull request

## License

MIT License - see LICENSE file for details.
