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

func TestRoutineDocumentNew(t *testing.T) {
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
	_, err := client.Routines.Document.New(context.TODO(), mobilerun.RoutineDocumentNewParams{
		Document: map[string]any{
			"$schema": "https://api.mobilerun.ai/v1/flows/document-schema",
			"name":    "Save a note as a file",
			"on": map[string]any{
				"custom": map[string]any{
					"inputs": map[string]any{
						"properties": map[string]any{
							"text": map[string]any{
								"type": "string",
							},
						},
						"required": []string{
							"text",
						},
						"type": "object",
					},
				},
			},
			"steps": []any{
				map[string]any{
					"id":   "save",
					"uses": "files.upload",
					"with": map[string]any{
						"content":  "{{event.payload.text}}",
						"filename": "note.txt",
						"mimeType": "text/plain",
					},
				},
				map[string]any{
					"id":   "notify",
					"uses": "webhooks.send",
					"with": map[string]any{
						"data": map[string]any{
							"fileId": "{{steps.save.body.fileId}}",
						},
						"endpointId": "00000000-0000-0000-0000-000000000000",
					},
				},
			},
			"version": 1,
		},
	})
	if err != nil {
		var apierr *mobilerun.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestRoutineDocumentGet(t *testing.T) {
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
	_, err := client.Routines.Document.Get(context.TODO(), "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e")
	if err != nil {
		var apierr *mobilerun.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestRoutineDocumentReplace(t *testing.T) {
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
	_, err := client.Routines.Document.Replace(
		context.TODO(),
		"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		mobilerun.RoutineDocumentReplaceParams{
			Document: map[string]any{
				"$schema": "https://api.mobilerun.ai/v1/flows/document-schema",
				"name":    "Save a note as a file",
				"on": map[string]any{
					"custom": map[string]any{
						"inputs": map[string]any{
							"properties": map[string]any{
								"text": map[string]any{
									"type": "string",
								},
							},
							"required": []string{
								"text",
							},
							"type": "object",
						},
					},
				},
				"steps": []any{
					map[string]any{
						"id":   "save",
						"uses": "files.upload",
						"with": map[string]any{
							"content":  "{{event.payload.text}}",
							"filename": "note.txt",
							"mimeType": "text/plain",
						},
					},
					map[string]any{
						"id":   "notify",
						"uses": "webhooks.send",
						"with": map[string]any{
							"data": map[string]any{
								"fileId": "{{steps.save.body.fileId}}",
							},
							"endpointId": "00000000-0000-0000-0000-000000000000",
						},
					},
				},
				"version": 1,
			},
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

func TestRoutineDocumentSchemaWithOptionalParams(t *testing.T) {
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
	_, err := client.Routines.Document.Schema(context.TODO(), mobilerun.RoutineDocumentSchemaParams{
		Profile: mobilerun.RoutineDocumentSchemaParamsProfileAgentRoutine,
	})
	if err != nil {
		var apierr *mobilerun.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestRoutineDocumentValidate(t *testing.T) {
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
	_, err := client.Routines.Document.Validate(context.TODO(), mobilerun.RoutineDocumentValidateParams{
		Document: map[string]any{
			"$schema": "https://api.mobilerun.ai/v1/flows/document-schema",
			"name":    "Save a note as a file",
			"on": map[string]any{
				"custom": map[string]any{
					"inputs": map[string]any{
						"properties": map[string]any{
							"text": map[string]any{
								"type": "string",
							},
						},
						"required": []string{
							"text",
						},
						"type": "object",
					},
				},
			},
			"steps": []any{
				map[string]any{
					"id":   "save",
					"uses": "files.upload",
					"with": map[string]any{
						"content":  "{{event.payload.text}}",
						"filename": "note.txt",
						"mimeType": "text/plain",
					},
				},
				map[string]any{
					"id":   "notify",
					"uses": "webhooks.send",
					"with": map[string]any{
						"data": map[string]any{
							"fileId": "{{steps.save.body.fileId}}",
						},
						"endpointId": "00000000-0000-0000-0000-000000000000",
					},
				},
			},
			"version": 1,
		},
	})
	if err != nil {
		var apierr *mobilerun.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}
