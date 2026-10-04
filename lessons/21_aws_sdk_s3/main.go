// Command aws_sdk_s3 uses the AWS SDK for Go v2 to report every S3 bucket
// with its number of objects and total size, and to upload a file - a
// typical inventory/cost script. It runs against real AWS or, for free,
// against a local emulator such as floci (https://floci.io).
//
//	export AWS_ENDPOINT_URL=http://localhost:4566 AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_REGION=us-east-1
//	go run ./21_aws_sdk_s3 -path-style -create-bucket learning-go-dev-s3-demo
//	go run ./21_aws_sdk_s3 -path-style -bucket learning-go-dev-s3-demo -put go.mod
//	go run ./21_aws_sdk_s3 -path-style
//
// Official references:
//   - https://docs.aws.amazon.com/sdk-for-go/v2/developer-guide/getting-started.html
//   - https://docs.aws.amazon.com/sdk-for-go/v2/developer-guide/configure-gosdk.html
//   - https://docs.aws.amazon.com/sdk-for-go/v2/developer-guide/unit-testing.html
//   - https://pkg.go.dev/github.com/aws/aws-sdk-go-v2/service/s3
//   - https://docs.aws.amazon.com/sdkref/latest/guide/feature-ss-endpoints.html (AWS_ENDPOINT_URL)
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"text/tabwriter"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// S3API is the subset of *s3.Client this tool uses. Depending on a small
// interface (not on the concrete client) lets tests pass a fake - the
// approach the SDK's unit-testing guide describes.
type S3API interface {
	ListBuckets(ctx context.Context, in *s3.ListBucketsInput, opts ...func(*s3.Options)) (*s3.ListBucketsOutput, error)
	CreateBucket(ctx context.Context, in *s3.CreateBucketInput, opts ...func(*s3.Options)) (*s3.CreateBucketOutput, error)
	PutObject(ctx context.Context, in *s3.PutObjectInput, opts ...func(*s3.Options)) (*s3.PutObjectOutput, error)
	s3.ListObjectsV2APIClient // ListObjectsV2, used by the paginator
}

// BucketUsage is one line of the report.
type BucketUsage struct {
	Name    string
	Objects int
	Bytes   int64
}

// BucketReport lists every bucket and sums its objects. ListObjectsV2
// returns at most 1,000 keys per call; the paginator follows the
// continuation tokens for us.
func BucketReport(ctx context.Context, client S3API) ([]BucketUsage, error) {
	out, err := client.ListBuckets(ctx, &s3.ListBucketsInput{})
	if err != nil {
		return nil, fmt.Errorf("list buckets: %w", err)
	}
	var report []BucketUsage
	for _, b := range out.Buckets {
		usage := BucketUsage{Name: aws.ToString(b.Name)}
		pages := s3.NewListObjectsV2Paginator(client, &s3.ListObjectsV2Input{Bucket: b.Name})
		for pages.HasMorePages() {
			page, err := pages.NextPage(ctx)
			if err != nil {
				return nil, fmt.Errorf("list objects in %s: %w", usage.Name, err)
			}
			for _, obj := range page.Contents {
				usage.Objects++
				usage.Bytes += aws.ToInt64(obj.Size)
			}
		}
		report = append(report, usage)
	}
	return report, nil
}

// Upload sends a local file to bucket under its base name.
func Upload(ctx context.Context, client S3API, bucket, path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	key := filepath.Base(path)
	_, err = client.PutObject(ctx, &s3.PutObjectInput{Bucket: aws.String(bucket), Key: aws.String(key), Body: f})
	if err != nil {
		return "", fmt.Errorf("put s3://%s/%s: %w", bucket, key, err)
	}
	return key, nil
}

// NewClient loads the standard configuration chain (environment variables,
// ~/.aws/config and ~/.aws/credentials, SSO, IAM roles...). AWS_ENDPOINT_URL,
// when set, points every call at another endpoint such as floci.
func NewClient(ctx context.Context, pathStyle bool) (*s3.Client, error) {
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, err
	}
	return s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.UsePathStyle = pathStyle // http://host/bucket/key instead of http://bucket.host/key
	}), nil
}

func run(ctx context.Context, client S3API, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("aws_sdk_s3", flag.ContinueOnError)
	fs.SetOutput(stderr)
	_ = fs.Bool("path-style", false, "use path-style S3 URLs (needed by most local emulators)")
	create := fs.String("create-bucket", "", "create this bucket and exit")
	bucket := fs.String("bucket", "", "bucket used by -put")
	put := fs.String("put", "", "upload this file to -bucket")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	switch {
	case *create != "":
		if _, err := client.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: create}); err != nil {
			fmt.Fprintln(stderr, "error:", err)
			return 1
		}
		fmt.Fprintln(stdout, "created bucket", *create)
	case *put != "":
		if *bucket == "" {
			fmt.Fprintln(stderr, "error: -put needs -bucket")
			return 2
		}
		key, err := Upload(ctx, client, *bucket, *put)
		if err != nil {
			fmt.Fprintln(stderr, "error:", err)
			return 1
		}
		fmt.Fprintf(stdout, "uploaded s3://%s/%s\n", *bucket, key)
	default:
		report, err := BucketReport(ctx, client)
		if err != nil {
			fmt.Fprintln(stderr, "error:", err)
			return 1
		}
		tw := tabwriter.NewWriter(stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(tw, "BUCKET\tOBJECTS\tBYTES")
		for _, u := range report {
			fmt.Fprintf(tw, "%s\t%d\t%d\n", u.Name, u.Objects, u.Bytes)
		}
		_ = tw.Flush()
	}
	return 0
}

// pathStyleRequested looks for -path-style before the real parse, because
// the client must exist before run parses the flags.
func pathStyleRequested(args []string) bool {
	for _, a := range args {
		if a == "-path-style" || a == "--path-style" || a == "-path-style=true" || a == "--path-style=true" {
			return true
		}
	}
	return false
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	client, err := NewClient(ctx, pathStyleRequested(os.Args[1:]))
	if err != nil {
		fmt.Fprintln(os.Stderr, "error: load AWS config:", err)
		cancel()
		os.Exit(1)
	}
	code := run(ctx, client, os.Args[1:], os.Stdout, os.Stderr)
	cancel()
	os.Exit(code)
}
