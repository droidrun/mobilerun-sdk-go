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

func TestComputeFunctionRunNewWithOptionalParams(t *testing.T) {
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
	_, err := client.Compute.Functions.Runs.New(
		context.TODO(),
		"550e8400-e29b-41d4-a716-446655440000",
		mobilerun.ComputeFunctionRunNewParams{
			Input: map[string]any{
				"foo": "bar",
			},
			Bindings: map[string]mobilerun.ComputeFunctionRunNewParamsBindingUnion{
				"foo": {
					OfString: mobilerun.String("x"),
				},
			},
			DeviceID: mobilerun.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
			TimeoutS: mobilerun.Int(1),
			Version: mobilerun.ComputeFunctionRunNewParamsVersionUnion{
				OfComputeFunctionRunNewsVersionString: mobilerun.String("latest"),
			},
			WaitS: mobilerun.Int(0),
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

func TestComputeFunctionRunListWithOptionalParams(t *testing.T) {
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
	_, err := client.Compute.Functions.Runs.List(
		context.TODO(),
		"550e8400-e29b-41d4-a716-446655440000",
		mobilerun.ComputeFunctionRunListParams{
			Page:     mobilerun.Int(1),
			PageSize: mobilerun.Int(1),
			Status:   mobilerun.ComputeFunctionRunListParamsStatusRunning,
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
