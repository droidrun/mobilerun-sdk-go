// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package mobilerun_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/droidrun/mobilerun-sdk-go/v6"
	"github.com/droidrun/mobilerun-sdk-go/v6/internal/testutil"
	"github.com/droidrun/mobilerun-sdk-go/v6/option"
)

func TestComputeFunctionVersionNewWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := mobilerun.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Compute.Functions.Versions.New(
		context.TODO(),
		"550e8400-e29b-41d4-a716-446655440000",
		mobilerun.ComputeFunctionVersionNewParams{
			Source: "x",
			APIKey: mobilerun.ComputeFunctionVersionNewParamsAPIKeyUnion{
				OfComputeFunctionVersionNewsAPIKeyPermissions: &mobilerun.ComputeFunctionVersionNewParamsAPIKeyPermissions{
					Permissions: map[string][]string{
						"foo": {"x"},
					},
				},
			},
			Manifest: mobilerun.FunctionManifestParam{
				Credentials: []mobilerun.FunctionManifestCredentialParam{{
					Name:        "x",
					PackageName: "x",
				}},
				Hosts:  []string{"string"},
				Scopes: []string{"_lk___klzn__.____uu"},
			},
			RuntimeVersion: mobilerun.String("runtimeVersion"),
		},
	)
	if err != nil {
		var apierr *mobilerun.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestComputeFunctionVersionGet(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := mobilerun.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Compute.Functions.Versions.Get(
		context.TODO(),
		mobilerun.ComputeFunctionVersionGetParamsVersionUnion{
			OfComputeFunctionVersionGetsVersionString: mobilerun.String("latest"),
		},
		mobilerun.ComputeFunctionVersionGetParams{
			FunctionID: "550e8400-e29b-41d4-a716-446655440000",
		},
	)
	if err != nil {
		var apierr *mobilerun.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestComputeFunctionVersionListWithOptionalParams(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := mobilerun.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	_, err := client.Compute.Functions.Versions.List(
		context.TODO(),
		"550e8400-e29b-41d4-a716-446655440000",
		mobilerun.ComputeFunctionVersionListParams{
			Page:     mobilerun.Int(1),
			PageSize: mobilerun.Int(1),
		},
	)
	if err != nil {
		var apierr *mobilerun.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestComputeFunctionVersionDelete(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	baseURL := "http://localhost:4010"
	if envURL, ok := os.LookupEnv("TEST_API_BASE_URL"); ok {
		baseURL = envURL
	}
	if !testutil.CheckTestServer(t, baseURL) {
		return
	}
	client := mobilerun.NewClient(
		option.WithBaseURL(baseURL),
		option.WithAPIKey("My API Key"),
	)
	err := client.Compute.Functions.Versions.Delete(
		context.TODO(),
		1,
		mobilerun.ComputeFunctionVersionDeleteParams{
			FunctionID: "550e8400-e29b-41d4-a716-446655440000",
		},
	)
	if err != nil {
		var apierr *mobilerun.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
