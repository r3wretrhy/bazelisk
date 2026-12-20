package repositories

import (
	"testing"

	"github.com/bazelbuild/bazelisk/httputil"
)

func installFakeTransport(t *testing.T) *httputil.FakeTransport {
	t.Helper()
	orig := httputil.DefaultTransport
	ft := httputil.NewFakeTransport()
	httputil.DefaultTransport = ft
	t.Cleanup(func() {
		httputil.DefaultTransport = orig
	})
	return ft
}

func TestGetRollingVersionsEmptyHistory(t *testing.T) {
	ft := installFakeTransport(t)
	ft.AddResponse(
		"https://www.googleapis.com/storage/v1/b/bazel/o?delimiter=/",
		200,
		`{"prefixes": []}`,
		nil,
	)

	repo := &GCSRepo{}
	got, err := repo.GetRollingVersions("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("got %v, want empty", got)
	}
}

func TestGetRollingVersionsSingleTrackNoRolling(t *testing.T) {
	ft := installFakeTransport(t)
	ft.AddResponse(
		"https://www.googleapis.com/storage/v1/b/bazel/o?delimiter=/",
		200,
		`{"prefixes": ["8.0.0/"]}`,
		nil,
	)
	ft.AddResponse(
		"https://www.googleapis.com/storage/v1/b/bazel/o?delimiter=/&prefix=8.0.0/rolling/",
		200,
		`{"prefixes": ["8.0.0/rolling/8.0.0-pre.20240101.1rc1/"]}`,
		nil,
	)

	repo := &GCSRepo{}
	got, err := repo.GetRollingVersions("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("got %v, want empty", got)
	}
}

func TestGetRollingVersionsSkipsShortPrefixes(t *testing.T) {
	ft := installFakeTransport(t)
	ft.AddResponse(
		"https://www.googleapis.com/storage/v1/b/bazel/o?delimiter=/",
		200,
		`{"prefixes": ["8.0.0/"]}`,
		nil,
	)
	ft.AddResponse(
		"https://www.googleapis.com/storage/v1/b/bazel/o?delimiter=/&prefix=8.0.0/rolling/",
		200,
		`{"prefixes": ["8.0.0/rolling", "8.0.0/rolling/", "8.0.0/rolling/8.0.0-pre.20240101.1/"]}`,
		nil,
	)

	repo := &GCSRepo{}
	got, err := repo.GetRollingVersions("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 1 || got[0] != "8.0.0-pre.20240101.1" {
		t.Fatalf("got %v, want [8.0.0-pre.20240101.1]", got)
	}
}
