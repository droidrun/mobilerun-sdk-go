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

func TestRoutineNewWithOptionalParams(t *testing.T) {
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
	_, err := client.Routines.New(context.TODO(), mobilerun.RoutineNewParams{
		Name: "Daily report",
		Actions: []mobilerun.RoutineNewParamsAction{{
			ActionID: "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			Position: 0,
			Children: []mobilerun.RoutineNewParamsActionChild{{
				ActionID:        "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
				Position:        0,
				ContinueOnError: mobilerun.Bool(true),
				Key:             mobilerun.String("key"),
				NameOverride:    mobilerun.String("x"),
				OverridesProperty: mobilerun.RoutineNewParamsActionChildOverrides{
					Params: map[string]any{
						"foo": "bar",
					},
				},
				RecordingEnabled: mobilerun.Bool(true),
			}},
			ContinueOnError: mobilerun.Bool(true),
			Key:             mobilerun.String("key"),
			NameOverride:    mobilerun.String("x"),
			OverridesProperty: mobilerun.RoutineNewParamsActionOverrides{
				Params: map[string]any{
					"foo": "bar",
				},
			},
			RecordingEnabled: mobilerun.Bool(true),
		}},
		CooldownScope:   mobilerun.RoutineNewParamsCooldownScopeFlow,
		CooldownSeconds: mobilerun.Int(0),
		Delivery: mobilerun.RoutineNewParamsDelivery{
			Destination: "mobilerun",
			Folder:      mobilerun.String("x"),
			Recording: mobilerun.RoutineNewParamsDeliveryRecording{
				Filename: "x",
			},
			Screenshots: map[string]any{},
		},
		Description:             mobilerun.String("description"),
		DeviceIDs:               []string{"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"},
		Enabled:                 mobilerun.Bool(true),
		HealthMonitoringEnabled: mobilerun.Bool(true),
		NotifyOnFailure:         mobilerun.Bool(true),
		NotifyOnSuccess:         mobilerun.Bool(true),
		NotifyWebhookID:         mobilerun.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
		OwnerWake:               mobilerun.RoutineNewParamsOwnerWakeFinal,
		RecordingEnabled:        mobilerun.Bool(true),
		RecordingPolicy: mobilerun.RoutineNewParamsRecordingPolicy{
			Mode: "off",
		},
		SaveSandboxLogs:        mobilerun.Bool(true),
		SelfHealingEnabled:     mobilerun.Bool(true),
		SelfHealingMaxAttempts: mobilerun.Int(1),
		Trigger: mobilerun.RoutineNewParamsTrigger{
			Activation: "event",
			Name:       "x",
			Conditions: mobilerun.RoutineNewParamsTriggerConditions{
				All: []any{map[string]any{}},
				Any: []any{map[string]any{}},
			},
			CustomPayloadSchema: map[string]any{
				"foo": "bar",
			},
			Description: mobilerun.String("description"),
			EventType:   mobilerun.String("eventType"),
			Payload: map[string]any{
				"foo": "bar",
			},
			ScheduleRule: mobilerun.RoutineNewParamsTriggerScheduleRule{
				Type:       "once",
				DateTime:   mobilerun.String("dateTime"),
				Expression: mobilerun.String("expression"),
				Jitter: mobilerun.RoutineNewParamsTriggerScheduleRuleJitter{
					AfterMinutes:  mobilerun.Int(0),
					BeforeMinutes: mobilerun.Int(0),
				},
				Rrule: mobilerun.String("rrule"),
			},
			Timezone: mobilerun.String("timezone"),
		},
		TriggerID: mobilerun.String("3f2b8c4e-5a1d-4e6f-9b7a-2c1d0e9f8a7b"),
	})
	if err != nil {
		var apierr *mobilerun.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestRoutineGet(t *testing.T) {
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
	_, err := client.Routines.Get(context.TODO(), "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e")
	if err != nil {
		var apierr *mobilerun.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestRoutineUpdateWithOptionalParams(t *testing.T) {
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
	_, err := client.Routines.Update(
		context.TODO(),
		"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		mobilerun.RoutineUpdateParams{
			Actions: []mobilerun.RoutineUpdateParamsAction{{
				ActionID: "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
				Position: 0,
				Children: []mobilerun.RoutineUpdateParamsActionChild{{
					ActionID:        "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
					Position:        0,
					ContinueOnError: mobilerun.Bool(true),
					Key:             mobilerun.String("key"),
					NameOverride:    mobilerun.String("x"),
					OverridesProperty: mobilerun.RoutineUpdateParamsActionChildOverrides{
						Params: map[string]any{
							"foo": "bar",
						},
					},
					RecordingEnabled: mobilerun.Bool(true),
				}},
				ContinueOnError: mobilerun.Bool(true),
				Key:             mobilerun.String("key"),
				NameOverride:    mobilerun.String("x"),
				OverridesProperty: mobilerun.RoutineUpdateParamsActionOverrides{
					Params: map[string]any{
						"foo": "bar",
					},
				},
				RecordingEnabled: mobilerun.Bool(true),
			}},
			CooldownScope:   mobilerun.RoutineUpdateParamsCooldownScopeFlow,
			CooldownSeconds: mobilerun.Int(0),
			Delivery: mobilerun.RoutineUpdateParamsDelivery{
				Destination: "mobilerun",
				Folder:      mobilerun.String("x"),
				Recording: mobilerun.RoutineUpdateParamsDeliveryRecording{
					Filename: "x",
				},
				Screenshots: map[string]any{},
			},
			Description:             mobilerun.String("description"),
			DeviceIDs:               []string{"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"},
			Enabled:                 mobilerun.Bool(true),
			HealthMonitoringEnabled: mobilerun.Bool(true),
			LifecycleStatus:         mobilerun.RoutineUpdateParamsLifecycleStatusEnabled,
			Name:                    mobilerun.String("x"),
			NotifyOnFailure:         mobilerun.Bool(true),
			NotifyOnSuccess:         mobilerun.Bool(true),
			NotifyWebhookID:         mobilerun.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
			OwnerWake:               mobilerun.RoutineUpdateParamsOwnerWakeFinal,
			RecordingEnabled:        mobilerun.Bool(true),
			RecordingPolicy: mobilerun.RoutineUpdateParamsRecordingPolicy{
				Mode: "off",
			},
			SaveSandboxLogs:        mobilerun.Bool(true),
			SelfHealingEnabled:     mobilerun.Bool(true),
			SelfHealingMaxAttempts: mobilerun.Int(1),
			Trigger: mobilerun.RoutineUpdateParamsTrigger{
				Activation: "event",
				Conditions: mobilerun.RoutineUpdateParamsTriggerConditions{
					All: []any{map[string]any{}},
					Any: []any{map[string]any{}},
				},
				CustomPayloadSchema: map[string]any{
					"foo": "bar",
				},
				Description: mobilerun.String("description"),
				EventType:   mobilerun.String("eventType"),
				Name:        mobilerun.String("x"),
				Payload: map[string]any{
					"foo": "bar",
				},
				ScheduleRule: mobilerun.RoutineUpdateParamsTriggerScheduleRule{
					Type:       "once",
					DateTime:   mobilerun.String("dateTime"),
					Expression: mobilerun.String("expression"),
					Jitter: mobilerun.RoutineUpdateParamsTriggerScheduleRuleJitter{
						AfterMinutes:  mobilerun.Int(0),
						BeforeMinutes: mobilerun.Int(0),
					},
					Rrule: mobilerun.String("rrule"),
				},
				Timezone: mobilerun.String("timezone"),
			},
			TriggerID: mobilerun.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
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

func TestRoutineListWithOptionalParams(t *testing.T) {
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
	_, err := client.Routines.List(context.TODO(), mobilerun.RoutineListParams{
		AgentID:          []string{"unassigned"},
		CreatedBy:        mobilerun.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
		Enabled:          mobilerun.RoutineListParamsEnabledTrue,
		Mine:             mobilerun.RoutineListParamsMineTrue,
		OrderBy:          mobilerun.RoutineListParamsOrderByName,
		OrderByDirection: mobilerun.RoutineListParamsOrderByDirectionAsc,
		Page:             mobilerun.Int(1),
		PageSize:         mobilerun.Int(1),
		Search:           mobilerun.String("x"),
		Status:           []string{"healthy"},
		TriggerID:        mobilerun.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
	})
	if err != nil {
		var apierr *mobilerun.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestRoutineDelete(t *testing.T) {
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
	_, err := client.Routines.Delete(context.TODO(), "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e")
	if err != nil {
		var apierr *mobilerun.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestRoutineActivate(t *testing.T) {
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
	_, err := client.Routines.Activate(
		context.TODO(),
		"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		mobilerun.RoutineActivateParams{
			VerificationExecutionID: "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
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

func TestRoutineCapacityWithOptionalParams(t *testing.T) {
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
	_, err := client.Routines.Capacity(context.TODO(), mobilerun.RoutineCapacityParams{
		AgentID: mobilerun.RoutineCapacityParamsAgentIDUnassigned,
	})
	if err != nil {
		var apierr *mobilerun.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestRoutineCloneWithOptionalParams(t *testing.T) {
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
	_, err := client.Routines.Clone(
		context.TODO(),
		"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		mobilerun.RoutineCloneParams{
			DeviceIDs: []string{"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"},
			Name:      mobilerun.String("x"),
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

func TestRoutineDryRunWithOptionalParams(t *testing.T) {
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
	_, err := client.Routines.DryRun(
		context.TODO(),
		"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		mobilerun.RoutineDryRunParams{
			Payload: map[string]any{
				"foo": "bar",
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

func TestRoutineRunWithOptionalParams(t *testing.T) {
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
	_, err := client.Routines.Run(
		context.TODO(),
		"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		mobilerun.RoutineRunParams{
			CaptureScreenshots: mobilerun.Bool(true),
			Payload: map[string]any{
				"foo": "bar",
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

func TestRoutineTemplateContextWithOptionalParams(t *testing.T) {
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
	_, err := client.Routines.TemplateContext(context.TODO(), mobilerun.RoutineTemplateContextParams{
		TemplateResolutionVersion: mobilerun.Int(2),
	})
	if err != nil {
		var apierr *mobilerun.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestRoutineUnblock(t *testing.T) {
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
	_, err := client.Routines.Unblock(context.TODO(), "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e")
	if err != nil {
		var apierr *mobilerun.Error
		if errors.As(err, &apierr) {
			t.Log(string(apierr.DumpRequest(true)))
		}
		t.Fatalf("err should be nil: %s", err.Error())
	}
}

func TestRoutineValidateWithOptionalParams(t *testing.T) {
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
	_, err := client.Routines.Validate(context.TODO(), mobilerun.RoutineValidateParams{
		OfObject: &mobilerun.RoutineValidateParamsBodyObject{
			Actions: []mobilerun.RoutineValidateParamsBodyObjectActionUnion{{
				OfRoutineValidatesBodyObjectActionFlowActionInput: &mobilerun.RoutineValidateParamsBodyObjectActionFlowActionInput{
					ActionID: "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
					Position: 0,
					Children: []mobilerun.RoutineValidateParamsBodyObjectActionFlowActionInputChild{{
						ActionID:        "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
						Position:        0,
						ContinueOnError: mobilerun.Bool(true),
						Key:             mobilerun.String("key"),
						NameOverride:    mobilerun.String("x"),
						OverridesProperty: mobilerun.RoutineValidateParamsBodyObjectActionFlowActionInputChildOverrides{
							Params: map[string]any{
								"foo": "bar",
							},
						},
						RecordingEnabled: mobilerun.Bool(true),
					}},
					ContinueOnError: mobilerun.Bool(true),
					Key:             mobilerun.String("key"),
					NameOverride:    mobilerun.String("x"),
					OverridesProperty: mobilerun.RoutineValidateParamsBodyObjectActionFlowActionInputOverrides{
						Params: map[string]any{
							"foo": "bar",
						},
					},
					RecordingEnabled: mobilerun.Bool(true),
				},
			}},
			Name:            "x",
			CooldownScope:   "flow",
			CooldownSeconds: mobilerun.Int(0),
			Delivery: mobilerun.RoutineValidateParamsBodyObjectDelivery{
				Destination: "mobilerun",
				Folder:      mobilerun.String("x"),
				Recording: mobilerun.RoutineValidateParamsBodyObjectDeliveryRecording{
					Filename: "x",
				},
				Screenshots: map[string]any{},
			},
			Description:             mobilerun.String("description"),
			DeviceIDs:               []string{"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"},
			Enabled:                 mobilerun.Bool(true),
			HealthMonitoringEnabled: mobilerun.Bool(true),
			NotifyOnFailure:         mobilerun.Bool(true),
			NotifyOnSuccess:         mobilerun.Bool(true),
			NotifyWebhookID:         mobilerun.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
			OwnerWake:               "final",
			RecordingEnabled:        mobilerun.Bool(true),
			RecordingPolicy: mobilerun.RoutineValidateParamsBodyObjectRecordingPolicy{
				Mode: "off",
			},
			SaveSandboxLogs:        mobilerun.Bool(true),
			SelfHealingEnabled:     mobilerun.Bool(true),
			SelfHealingMaxAttempts: mobilerun.Int(1),
			TriggerID:              mobilerun.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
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

func TestRoutineVerifyWithOptionalParams(t *testing.T) {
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
	_, err := client.Routines.Verify(
		context.TODO(),
		"182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		mobilerun.RoutineVerifyParams{
			InvocationID: "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			DeviceID:     mobilerun.String("182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"),
			Payload: map[string]any{
				"foo": "bar",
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
