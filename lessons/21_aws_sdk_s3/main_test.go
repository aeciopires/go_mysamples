package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

// fakeS3 implements S3API in memory. No network, no credentials, no cost.
type fakeS3 struct {
	buckets  map[string]map[string][]byte // bucket -> key -> content
	pageSize int
	failList bool
}

func newFake() *fakeS3 {
	return &fakeS3{buckets: map[string]map[string][]byte{}, pageSize: 2}
}

func (f *fakeS3) ListBuckets(context.Context, *s3.ListBucketsInput, ...func(*s3.Options)) (*s3.ListBucketsOutput, error) {
	if f.failList {
		return nil, errors.New("AccessDenied")
	}
	out := &s3.ListBucketsOutput{}
	for _, name := range sortedKeys(f.buckets) {
		out.Buckets = append(out.Buckets, types.Bucket{Name: aws.String(name)})
	}
	return out, nil
}

func (f *fakeS3) CreateBucket(_ context.Context, in *s3.CreateBucketInput, _ ...func(*s3.Options)) (*s3.CreateBucketOutput, error) {
	name := aws.ToString(in.Bucket)
	if _, exists := f.buckets[name]; exists {
		return nil, errors.New("BucketAlreadyOwnedByYou")
	}
	f.buckets[name] = map[string][]byte{}
	return &s3.CreateBucketOutput{}, nil
}

func (f *fakeS3) PutObject(_ context.Context, in *s3.PutObjectInput, _ ...func(*s3.Options)) (*s3.PutObjectOutput, error) {
	b, ok := f.buckets[aws.ToString(in.Bucket)]
	if !ok {
		return nil, errors.New("NoSuchBucket")
	}
	data, err := io.ReadAll(in.Body)
	if err != nil {
		return nil, err
	}
	b[aws.ToString(in.Key)] = data
	return &s3.PutObjectOutput{}, nil
}

// ListObjectsV2 returns pageSize keys per call with a continuation token,
// so the paginator in BucketReport is really exercised.
func (f *fakeS3) ListObjectsV2(_ context.Context, in *s3.ListObjectsV2Input, _ ...func(*s3.Options)) (*s3.ListObjectsV2Output, error) {
	b, ok := f.buckets[aws.ToString(in.Bucket)]
	if !ok {
		return nil, errors.New("NoSuchBucket")
	}
	keys := sortedKeys(b)
	start := 0
	if in.ContinuationToken != nil {
		fmt.Sscan(*in.ContinuationToken, &start)
	}
	end := min(start+f.pageSize, len(keys))
	out := &s3.ListObjectsV2Output{IsTruncated: aws.Bool(end < len(keys))}
	for _, k := range keys[start:end] {
		out.Contents = append(out.Contents, types.Object{Key: aws.String(k), Size: aws.Int64(int64(len(b[k])))})
	}
	if end < len(keys) {
		out.NextContinuationToken = aws.String(fmt.Sprint(end))
	}
	return out, nil
}

func sortedKeys[V any](m map[string]V) []string {
	return slices.Sorted(maps.Keys(m))
}

func TestBucketReportPaginates(t *testing.T) {
	f := newFake()
	f.buckets["logs"] = map[string][]byte{"a": make([]byte, 10), "b": make([]byte, 20), "c": make([]byte, 30), "d": make([]byte, 40), "e": make([]byte, 50)}
	f.buckets["empty"] = map[string][]byte{}

	report, err := BucketReport(t.Context(), f)
	if err != nil {
		t.Fatal(err)
	}
	want := []BucketUsage{{"empty", 0, 0}, {"logs", 5, 150}}
	if len(report) != 2 || report[0] != want[0] || report[1] != want[1] {
		t.Errorf("got %+v, want %+v", report, want)
	}
}

func TestBucketReportErrors(t *testing.T) {
	f := newFake()
	f.failList = true
	if _, err := BucketReport(t.Context(), f); err == nil || !strings.Contains(err.Error(), "AccessDenied") {
		t.Errorf("err = %v", err)
	}
}

func TestUpload(t *testing.T) {
	f := newFake()
	f.buckets["dev"] = map[string][]byte{}
	path := filepath.Join(t.TempDir(), "report.csv")
	if err := os.WriteFile(path, []byte("a,b\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	key, err := Upload(t.Context(), f, "dev", path)
	if err != nil || key != "report.csv" || string(f.buckets["dev"]["report.csv"]) != "a,b\n" {
		t.Errorf("key %q, err %v, stored %q", key, err, f.buckets["dev"]["report.csv"])
	}
	if _, err := Upload(t.Context(), f, "missing", path); err == nil {
		t.Error("expected NoSuchBucket")
	}
	if _, err := Upload(t.Context(), f, "dev", filepath.Join(t.TempDir(), "nope")); err == nil {
		t.Error("expected a file error")
	}
}

func TestRun(t *testing.T) {
	f := newFake()
	file := filepath.Join(t.TempDir(), "x.txt")
	if err := os.WriteFile(file, []byte("12345"), 0o600); err != nil {
		t.Fatal(err)
	}
	steps := []struct {
		args    []string
		code    int
		wantOut string
	}{
		{[]string{"-path-style", "-create-bucket", "demo"}, 0, "created bucket demo"},
		{[]string{"-create-bucket", "demo"}, 1, ""},
		{[]string{"-bucket", "demo", "-put", file}, 0, "uploaded s3://demo/x.txt"},
		{[]string{"-put", file}, 2, ""},
		{[]string{"-bucket", "nope", "-put", file}, 1, ""},
		{[]string{}, 0, "demo    1        5"},
		{[]string{"-unknown"}, 2, ""},
	}
	for _, s := range steps {
		var stdout, stderr strings.Builder
		code := run(t.Context(), f, s.args, &stdout, &stderr)
		if code != s.code || !strings.Contains(stdout.String(), s.wantOut) {
			t.Errorf("run(%v) = %d, stdout %q, stderr %q", s.args, code, stdout.String(), stderr.String())
		}
	}
	f.failList = true
	if code := run(t.Context(), f, nil, io.Discard, io.Discard); code != 1 {
		t.Errorf("report with failing ListBuckets: code %d", code)
	}
}

func TestPathStyleRequested(t *testing.T) {
	if !pathStyleRequested([]string{"-bucket", "x", "-path-style"}) || pathStyleRequested([]string{"-bucket", "x"}) {
		t.Error("unexpected pathStyleRequested result")
	}
}

func TestNewClient(t *testing.T) {
	t.Setenv("AWS_REGION", "us-east-1") // restored automatically after the test
	t.Setenv("AWS_ACCESS_KEY_ID", "test")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "test")
	client, err := NewClient(t.Context(), true)
	if err != nil || client == nil || !client.Options().UsePathStyle {
		t.Errorf("client %v, err %v", client, err)
	}
}
