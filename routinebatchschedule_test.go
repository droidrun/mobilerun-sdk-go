// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package mobilerun_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/droidrun/mobilerun-sdk-go/v6"
	"github.com/droidrun/mobilerun-sdk-go/v6/internal/testutil"
	"github.com/droidrun/mobilerun-sdk-go/v6/option"
)

func TestRoutineBatchScheduleNewWithOptionalParams(t *testing.T) {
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
	_, err := client.Routines.BatchSchedules.New(
		context.TODO(),
		"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		mobilerun.RoutineBatchScheduleNewParams{
			BatchTemplate: mobilerun.RoutineBatchScheduleNewParamsBatchTemplate{
				Items: []mobilerun.RoutineBatchScheduleNewParamsBatchTemplateItem{{
					Payload: map[string]any{
						"foo": "bar",
					},
				}},
				ActiveDeadlineSeconds: mobilerun.Int(60),
				BackoffLimitPerItem:   mobilerun.Int(0),
				DeviceIDs:             []string{"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"},
				MaxFailedItems:        mobilerun.Int(0),
				Parallelism:           mobilerun.Int(1),
			},
			Name: "x",
			Rules: []mobilerun.RoutineBatchScheduleNewParamsRuleUnion{{
				OfRoutineBatchScheduleNewsRuleObject: &mobilerun.RoutineBatchScheduleNewParamsRuleObject{
					DateTime: time.Now(),
					Type:     "once",
				},
			}},
			TimeZone:                "timeZone",
			StartingDeadlineSeconds: mobilerun.Int(60),
			Suspend:                 mobilerun.Bool(true),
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

func TestRoutineBatchScheduleGet(t *testing.T) {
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
	_, err := client.Routines.BatchSchedules.Get(
		context.TODO(),
		"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		mobilerun.RoutineBatchScheduleGetParams{
			FlowID: "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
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

func TestRoutineBatchScheduleUpdateWithOptionalParams(t *testing.T) {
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
	_, err := client.Routines.BatchSchedules.Update(
		context.TODO(),
		"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		mobilerun.RoutineBatchScheduleUpdateParams{
			FlowID: "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			BatchTemplate: mobilerun.RoutineBatchScheduleUpdateParamsBatchTemplate{
				Items: []mobilerun.RoutineBatchScheduleUpdateParamsBatchTemplateItem{{
					Payload: map[string]any{
						"foo": "bar",
					},
				}},
				ActiveDeadlineSeconds: mobilerun.Int(60),
				BackoffLimitPerItem:   mobilerun.Int(0),
				DeviceIDs:             []string{"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"},
				MaxFailedItems:        mobilerun.Int(0),
				Parallelism:           mobilerun.Int(1),
			},
			Name: mobilerun.String("x"),
			Rules: []mobilerun.RoutineBatchScheduleUpdateParamsRuleUnion{{
				OfRoutineBatchScheduleUpdatesRuleObject: &mobilerun.RoutineBatchScheduleUpdateParamsRuleObject{
					DateTime: time.Now(),
					Type:     "once",
				},
			}},
			StartingDeadlineSeconds: mobilerun.Int(60),
			Suspend:                 mobilerun.Bool(true),
			TimeZone:                mobilerun.String("timeZone"),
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

func TestRoutineBatchScheduleListWithOptionalParams(t *testing.T) {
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
	_, err := client.Routines.BatchSchedules.List(
		context.TODO(),
		"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		mobilerun.RoutineBatchScheduleListParams{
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

func TestRoutineBatchScheduleDelete(t *testing.T) {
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
	err := client.Routines.BatchSchedules.Delete(
		context.TODO(),
		"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		mobilerun.RoutineBatchScheduleDeleteParams{
			FlowID: "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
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
