// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package mobilerun

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/droidrun/mobilerun-sdk-go/v6/internal/apijson"
	"github.com/droidrun/mobilerun-sdk-go/v6/internal/apiquery"
	"github.com/droidrun/mobilerun-sdk-go/v6/internal/requestconfig"
	"github.com/droidrun/mobilerun-sdk-go/v6/option"
	"github.com/droidrun/mobilerun-sdk-go/v6/packages/param"
	"github.com/droidrun/mobilerun-sdk-go/v6/packages/respjson"
)

// RoutineDocumentService contains methods and other services that help with
// interacting with the mobilerun API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewRoutineDocumentService] method instead.
type RoutineDocumentService struct {
	options []option.RequestOption
}

// NewRoutineDocumentService generates a new service that applies the given options
// to each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewRoutineDocumentService(opts ...option.RequestOption) (r RoutineDocumentService) {
	r = RoutineDocumentService{}
	r.options = opts
	return
}

// Atomically creates the trigger, actions and disabled flow. Body: {document}.
// Optional Idempotency-Key fingerprints the canonical document; identical retries
// reload the resource, changed documents return idempotency_key_reused. The owner
// can enable a routine with at least one step directly through PATCH
// /flows/{flowId} using enabled: true or lifecycleStatus: "enabled", without
// verification. For the verified path used by agent deploys, call POST
// /flows/{flowId}/verify then POST /flows/{flowId}/activate; activation requires a
// successful verification of the current graph.
func (r *RoutineDocumentService) New(ctx context.Context, body RoutineDocumentNewParams, opts ...option.RequestOption) (res *RoutineDocumentNewResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "routines/document"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Returns the canonical routine document, including delivery, recording, health,
// cooldown, owner wake and scheduled inputs. Unsupported stored behavior returns
// document_unsupported with JSON Pointer paths.
func (r *RoutineDocumentService) Get(ctx context.Context, flowID string, opts ...option.RequestOption) (res *RoutineDocumentGetResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if flowID == "" {
		err = errors.New("missing required flowId parameter")
		return nil, err
	}
	path := fmt.Sprintf("routines/%s/document", flowID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Body: {document}. Preserves enabled state. Omitted settings preserves all stored
// settings; present settings replaces them, with absent fields defaulted. Agent
// routines require a new version deployed through the agent. Omitted description,
// devices and trigger options clear their values. Shared triggers return
// trigger_shared and agent-managed routines return routine_agent_managed (409);
// shared action definitions are never modified. To enable a disabled routine with
// at least one step, the owner can PATCH /flows/{flowId} with enabled: true or
// lifecycleStatus: "enabled", without verification. For the verified path used by
// agent deploys, call POST /flows/{flowId}/verify then POST
// /flows/{flowId}/activate; activation requires a successful verification of the
// current graph.
func (r *RoutineDocumentService) Replace(ctx context.Context, flowID string, body RoutineDocumentReplaceParams, opts ...option.RequestOption) (res *RoutineDocumentReplaceResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if flowID == "" {
		err = errors.New("missing required flowId parameter")
		return nil, err
	}
	path := fmt.Sprintf("routines/%s/document", flowID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, body, &res, opts...)
	return res, err
}

// The optional agent_routine profile lists only agent-eligible steps. This is
// authoring guidance; backend validation remains authoritative.
func (r *RoutineDocumentService) Schema(ctx context.Context, query RoutineDocumentSchemaParams, opts ...option.RequestOption) (res *RoutineDocumentSchemaResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "routines/document-schema"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Validates graph, settings and scheduled inputs without writing. Disconnected
// delivery destinations produce warnings; create and replace enforce the existing
// delivery connection checks.
func (r *RoutineDocumentService) Validate(ctx context.Context, body RoutineDocumentValidateParams, opts ...option.RequestOption) (res *RoutineDocumentValidateResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "routines/document/validate"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

type RoutineDocumentNewResponse struct {
	Data RoutineDocumentNewResponseData `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineDocumentNewResponse) RawJSON() string { return r.JSON.raw }
func (r *RoutineDocumentNewResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineDocumentNewResponseData struct {
	Document map[string]any                     `json:"document" api:"required"`
	Flow     RoutineDocumentNewResponseDataFlow `json:"flow" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Document    respjson.Field
		Flow        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineDocumentNewResponseData) RawJSON() string { return r.JSON.raw }
func (r *RoutineDocumentNewResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineDocumentNewResponseDataFlow struct {
	ID         string    `json:"id" api:"required" format:"uuid"`
	AgentID    string    `json:"agentId" api:"required" format:"uuid"`
	ArchivedAt time.Time `json:"archivedAt" api:"required" format:"date-time"`
	BlockedAt  time.Time `json:"blockedAt" api:"required" format:"date-time"`
	// Why the routine is blocked: phones (every phone is unavailable; it unblocks when
	// one returns), failures (repeated script failures) or config (invalid
	// configuration). Null when not blocked, and for blocks that predate this field.
	//
	// Any of "phones", "failures", "config".
	BlockSource         string `json:"blockSource" api:"required"`
	ConsecutiveFailures int64  `json:"consecutiveFailures" api:"required"`
	// Any of "flow", "device".
	CooldownScope   string                                     `json:"cooldownScope" api:"required"`
	CooldownSeconds int64                                      `json:"cooldownSeconds" api:"required"`
	CreatedAt       time.Time                                  `json:"createdAt" api:"required" format:"date-time"`
	CreatedBy       string                                     `json:"createdBy" api:"required" format:"uuid"`
	Delivery        RoutineDocumentNewResponseDataFlowDelivery `json:"delivery" api:"required"`
	Description     string                                     `json:"description" api:"required"`
	// The phones of this routine that cannot run it right now, one entry each; empty
	// when every phone is fine. Runs skip these phones and the routine blocks only
	// when none of its phones is left. A phone returns by itself once it is fine
	// again. Empty while health monitoring is off.
	DeviceHealth []RoutineDocumentNewResponseDataFlowDeviceHealth `json:"deviceHealth" api:"required"`
	DeviceIDs    []string                                         `json:"deviceIds" api:"required" format:"uuid"`
	// Compatibility projection of lifecycleStatus; true only when lifecycleStatus is
	// enabled.
	Enabled                 bool      `json:"enabled" api:"required"`
	HealthMonitoringEnabled bool      `json:"healthMonitoringEnabled" api:"required"`
	LastFailureAt           time.Time `json:"lastFailureAt" api:"required" format:"date-time"`
	// Curated flow failure class. device_unavailable blocks immediately for a
	// terminated device or a device confirmed gone; event deviceState="gone" is
	// triggers-defined for a deleted/not-found device.
	//
	// Any of "device_not_found", "device_unavailable", "permission_denied",
	// "client_error", "transient", "logic", "invalid_config".
	LastFailureCode string    `json:"lastFailureCode" api:"required"`
	LastTriggeredAt time.Time `json:"lastTriggeredAt" api:"required" format:"date-time"`
	// Any of "enabled", "disabled", "archived".
	LifecycleStatus string `json:"lifecycleStatus" api:"required"`
	Name            string `json:"name" api:"required"`
	NotifyOnFailure bool   `json:"notifyOnFailure" api:"required"`
	NotifyOnSuccess bool   `json:"notifyOnSuccess" api:"required"`
	NotifyWebhookID string `json:"notifyWebhookId" api:"required" format:"uuid"`
	OwnerID         string `json:"ownerId" api:"required" format:"uuid"`
	// Defaults to final.
	//
	// Any of "final", "off".
	OwnerWake string `json:"ownerWake" api:"required"`
	// Deprecated: use recordingPolicy.mode ("flow" = recordingEnabled=true, "off" =
	// recordingEnabled=false).
	//
	// Deprecated: deprecated
	RecordingEnabled bool            `json:"recordingEnabled" api:"required"`
	RecordingPolicy  RecordingPolicy `json:"recordingPolicy" api:"required"`
	// Effective routine result delivery: the stored setting, else message for a chat
	// sink, else none.
	//
	// Any of "none", "message", "wake".
	ResultDelivery         string `json:"resultDelivery" api:"required"`
	SaveSandboxLogs        bool   `json:"saveSandboxLogs" api:"required"`
	SelfHealingEnabled     bool   `json:"selfHealingEnabled" api:"required"`
	SelfHealingMaxAttempts int64  `json:"selfHealingMaxAttempts" api:"required"`
	// Any of "healthy", "failing", "blocked".
	Status string `json:"status" api:"required"`
	// Always 3: steps are addressed as {{steps.KEY...}}; trigger.payload is not
	// available.
	TemplateResolutionVersion int64     `json:"templateResolutionVersion" api:"required"`
	TriggerID                 string    `json:"triggerId" api:"required" format:"uuid"`
	UpdatedAt                 time.Time `json:"updatedAt" api:"required" format:"date-time"`
	// Deprecated: use ownerId (tenancy) / createdBy (actor).
	//
	// Deprecated: deprecated
	UserID string `json:"userId" api:"required" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                        respjson.Field
		AgentID                   respjson.Field
		ArchivedAt                respjson.Field
		BlockedAt                 respjson.Field
		BlockSource               respjson.Field
		ConsecutiveFailures       respjson.Field
		CooldownScope             respjson.Field
		CooldownSeconds           respjson.Field
		CreatedAt                 respjson.Field
		CreatedBy                 respjson.Field
		Delivery                  respjson.Field
		Description               respjson.Field
		DeviceHealth              respjson.Field
		DeviceIDs                 respjson.Field
		Enabled                   respjson.Field
		HealthMonitoringEnabled   respjson.Field
		LastFailureAt             respjson.Field
		LastFailureCode           respjson.Field
		LastTriggeredAt           respjson.Field
		LifecycleStatus           respjson.Field
		Name                      respjson.Field
		NotifyOnFailure           respjson.Field
		NotifyOnSuccess           respjson.Field
		NotifyWebhookID           respjson.Field
		OwnerID                   respjson.Field
		OwnerWake                 respjson.Field
		RecordingEnabled          respjson.Field
		RecordingPolicy           respjson.Field
		ResultDelivery            respjson.Field
		SaveSandboxLogs           respjson.Field
		SelfHealingEnabled        respjson.Field
		SelfHealingMaxAttempts    respjson.Field
		Status                    respjson.Field
		TemplateResolutionVersion respjson.Field
		TriggerID                 respjson.Field
		UpdatedAt                 respjson.Field
		UserID                    respjson.Field
		ExtraFields               map[string]respjson.Field
		raw                       string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineDocumentNewResponseDataFlow) RawJSON() string { return r.JSON.raw }
func (r *RoutineDocumentNewResponseDataFlow) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineDocumentNewResponseDataFlowDelivery struct {
	// Any of "mobilerun", "one_drive", "google_drive".
	Destination string `json:"destination" api:"required"`
	// Absolute destination folder. For destination mobilerun, a folder turns on saving
	// a copy of the run's recording, screenshots and files.upload outputs in Mobilerun
	// storage under that folder (counts against storage). May contain {{meta.<name>}}
	// (for example {{meta.shortDate}} = YYMMDD, {{meta.fileTime}} = HH-mm, in the
	// trigger timezone) and {{event.payload.<field>}} placeholders, resolved once per
	// run so every artifact of that run lands in the same folder. Each substituted
	// value must be a single safe folder name (no "/", "\", "..", control characters);
	// otherwise delivery fails with invalid_delivery_folder. For OneDrive and Google
	// Drive, screenshots are delivered directly into the resolved folder with a
	// placeholder folder, and into a per-run "<flow>-<timestamp>-<id>-screenshots"
	// subfolder with a static folder. Mobilerun copies always go directly into the
	// folder.
	Folder      string                                              `json:"folder"`
	Recording   RoutineDocumentNewResponseDataFlowDeliveryRecording `json:"recording"`
	Screenshots any                                                 `json:"screenshots"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Destination respjson.Field
		Folder      respjson.Field
		Recording   respjson.Field
		Screenshots respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineDocumentNewResponseDataFlowDelivery) RawJSON() string { return r.JSON.raw }
func (r *RoutineDocumentNewResponseDataFlowDelivery) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineDocumentNewResponseDataFlowDeliveryRecording struct {
	Filename string `json:"filename" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Filename    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineDocumentNewResponseDataFlowDeliveryRecording) RawJSON() string { return r.JSON.raw }
func (r *RoutineDocumentNewResponseDataFlowDeliveryRecording) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineDocumentNewResponseDataFlowDeviceHealth struct {
	DeviceID string `json:"deviceId" api:"required" format:"uuid"`
	// device_not_found: the phone no longer exists; permission_denied: it no longer
	// belongs to the owner; device_terminated: it was terminated.
	//
	// Any of "device_not_found", "permission_denied", "device_terminated".
	Reason string `json:"reason" api:"required"`
	// Start of the current unavailable episode; repeated failures keep it.
	Since time.Time `json:"since" api:"required" format:"date-time"`
	// Any of "unavailable".
	Status string `json:"status" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeviceID    respjson.Field
		Reason      respjson.Field
		Since       respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineDocumentNewResponseDataFlowDeviceHealth) RawJSON() string { return r.JSON.raw }
func (r *RoutineDocumentNewResponseDataFlowDeviceHealth) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineDocumentGetResponse struct {
	Data map[string]any `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineDocumentGetResponse) RawJSON() string { return r.JSON.raw }
func (r *RoutineDocumentGetResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineDocumentReplaceResponse struct {
	Data RoutineDocumentReplaceResponseData `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineDocumentReplaceResponse) RawJSON() string { return r.JSON.raw }
func (r *RoutineDocumentReplaceResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineDocumentReplaceResponseData struct {
	Document map[string]any                         `json:"document" api:"required"`
	Flow     RoutineDocumentReplaceResponseDataFlow `json:"flow" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Document    respjson.Field
		Flow        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineDocumentReplaceResponseData) RawJSON() string { return r.JSON.raw }
func (r *RoutineDocumentReplaceResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineDocumentReplaceResponseDataFlow struct {
	ID         string    `json:"id" api:"required" format:"uuid"`
	AgentID    string    `json:"agentId" api:"required" format:"uuid"`
	ArchivedAt time.Time `json:"archivedAt" api:"required" format:"date-time"`
	BlockedAt  time.Time `json:"blockedAt" api:"required" format:"date-time"`
	// Why the routine is blocked: phones (every phone is unavailable; it unblocks when
	// one returns), failures (repeated script failures) or config (invalid
	// configuration). Null when not blocked, and for blocks that predate this field.
	//
	// Any of "phones", "failures", "config".
	BlockSource         string `json:"blockSource" api:"required"`
	ConsecutiveFailures int64  `json:"consecutiveFailures" api:"required"`
	// Any of "flow", "device".
	CooldownScope   string                                         `json:"cooldownScope" api:"required"`
	CooldownSeconds int64                                          `json:"cooldownSeconds" api:"required"`
	CreatedAt       time.Time                                      `json:"createdAt" api:"required" format:"date-time"`
	CreatedBy       string                                         `json:"createdBy" api:"required" format:"uuid"`
	Delivery        RoutineDocumentReplaceResponseDataFlowDelivery `json:"delivery" api:"required"`
	Description     string                                         `json:"description" api:"required"`
	// The phones of this routine that cannot run it right now, one entry each; empty
	// when every phone is fine. Runs skip these phones and the routine blocks only
	// when none of its phones is left. A phone returns by itself once it is fine
	// again. Empty while health monitoring is off.
	DeviceHealth []RoutineDocumentReplaceResponseDataFlowDeviceHealth `json:"deviceHealth" api:"required"`
	DeviceIDs    []string                                             `json:"deviceIds" api:"required" format:"uuid"`
	// Compatibility projection of lifecycleStatus; true only when lifecycleStatus is
	// enabled.
	Enabled                 bool      `json:"enabled" api:"required"`
	HealthMonitoringEnabled bool      `json:"healthMonitoringEnabled" api:"required"`
	LastFailureAt           time.Time `json:"lastFailureAt" api:"required" format:"date-time"`
	// Curated flow failure class. device_unavailable blocks immediately for a
	// terminated device or a device confirmed gone; event deviceState="gone" is
	// triggers-defined for a deleted/not-found device.
	//
	// Any of "device_not_found", "device_unavailable", "permission_denied",
	// "client_error", "transient", "logic", "invalid_config".
	LastFailureCode string    `json:"lastFailureCode" api:"required"`
	LastTriggeredAt time.Time `json:"lastTriggeredAt" api:"required" format:"date-time"`
	// Any of "enabled", "disabled", "archived".
	LifecycleStatus string `json:"lifecycleStatus" api:"required"`
	Name            string `json:"name" api:"required"`
	NotifyOnFailure bool   `json:"notifyOnFailure" api:"required"`
	NotifyOnSuccess bool   `json:"notifyOnSuccess" api:"required"`
	NotifyWebhookID string `json:"notifyWebhookId" api:"required" format:"uuid"`
	OwnerID         string `json:"ownerId" api:"required" format:"uuid"`
	// Defaults to final.
	//
	// Any of "final", "off".
	OwnerWake string `json:"ownerWake" api:"required"`
	// Deprecated: use recordingPolicy.mode ("flow" = recordingEnabled=true, "off" =
	// recordingEnabled=false).
	//
	// Deprecated: deprecated
	RecordingEnabled bool            `json:"recordingEnabled" api:"required"`
	RecordingPolicy  RecordingPolicy `json:"recordingPolicy" api:"required"`
	// Effective routine result delivery: the stored setting, else message for a chat
	// sink, else none.
	//
	// Any of "none", "message", "wake".
	ResultDelivery         string `json:"resultDelivery" api:"required"`
	SaveSandboxLogs        bool   `json:"saveSandboxLogs" api:"required"`
	SelfHealingEnabled     bool   `json:"selfHealingEnabled" api:"required"`
	SelfHealingMaxAttempts int64  `json:"selfHealingMaxAttempts" api:"required"`
	// Any of "healthy", "failing", "blocked".
	Status string `json:"status" api:"required"`
	// Always 3: steps are addressed as {{steps.KEY...}}; trigger.payload is not
	// available.
	TemplateResolutionVersion int64     `json:"templateResolutionVersion" api:"required"`
	TriggerID                 string    `json:"triggerId" api:"required" format:"uuid"`
	UpdatedAt                 time.Time `json:"updatedAt" api:"required" format:"date-time"`
	// Deprecated: use ownerId (tenancy) / createdBy (actor).
	//
	// Deprecated: deprecated
	UserID string `json:"userId" api:"required" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                        respjson.Field
		AgentID                   respjson.Field
		ArchivedAt                respjson.Field
		BlockedAt                 respjson.Field
		BlockSource               respjson.Field
		ConsecutiveFailures       respjson.Field
		CooldownScope             respjson.Field
		CooldownSeconds           respjson.Field
		CreatedAt                 respjson.Field
		CreatedBy                 respjson.Field
		Delivery                  respjson.Field
		Description               respjson.Field
		DeviceHealth              respjson.Field
		DeviceIDs                 respjson.Field
		Enabled                   respjson.Field
		HealthMonitoringEnabled   respjson.Field
		LastFailureAt             respjson.Field
		LastFailureCode           respjson.Field
		LastTriggeredAt           respjson.Field
		LifecycleStatus           respjson.Field
		Name                      respjson.Field
		NotifyOnFailure           respjson.Field
		NotifyOnSuccess           respjson.Field
		NotifyWebhookID           respjson.Field
		OwnerID                   respjson.Field
		OwnerWake                 respjson.Field
		RecordingEnabled          respjson.Field
		RecordingPolicy           respjson.Field
		ResultDelivery            respjson.Field
		SaveSandboxLogs           respjson.Field
		SelfHealingEnabled        respjson.Field
		SelfHealingMaxAttempts    respjson.Field
		Status                    respjson.Field
		TemplateResolutionVersion respjson.Field
		TriggerID                 respjson.Field
		UpdatedAt                 respjson.Field
		UserID                    respjson.Field
		ExtraFields               map[string]respjson.Field
		raw                       string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineDocumentReplaceResponseDataFlow) RawJSON() string { return r.JSON.raw }
func (r *RoutineDocumentReplaceResponseDataFlow) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineDocumentReplaceResponseDataFlowDelivery struct {
	// Any of "mobilerun", "one_drive", "google_drive".
	Destination string `json:"destination" api:"required"`
	// Absolute destination folder. For destination mobilerun, a folder turns on saving
	// a copy of the run's recording, screenshots and files.upload outputs in Mobilerun
	// storage under that folder (counts against storage). May contain {{meta.<name>}}
	// (for example {{meta.shortDate}} = YYMMDD, {{meta.fileTime}} = HH-mm, in the
	// trigger timezone) and {{event.payload.<field>}} placeholders, resolved once per
	// run so every artifact of that run lands in the same folder. Each substituted
	// value must be a single safe folder name (no "/", "\", "..", control characters);
	// otherwise delivery fails with invalid_delivery_folder. For OneDrive and Google
	// Drive, screenshots are delivered directly into the resolved folder with a
	// placeholder folder, and into a per-run "<flow>-<timestamp>-<id>-screenshots"
	// subfolder with a static folder. Mobilerun copies always go directly into the
	// folder.
	Folder      string                                                  `json:"folder"`
	Recording   RoutineDocumentReplaceResponseDataFlowDeliveryRecording `json:"recording"`
	Screenshots any                                                     `json:"screenshots"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Destination respjson.Field
		Folder      respjson.Field
		Recording   respjson.Field
		Screenshots respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineDocumentReplaceResponseDataFlowDelivery) RawJSON() string { return r.JSON.raw }
func (r *RoutineDocumentReplaceResponseDataFlowDelivery) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineDocumentReplaceResponseDataFlowDeliveryRecording struct {
	Filename string `json:"filename" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Filename    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineDocumentReplaceResponseDataFlowDeliveryRecording) RawJSON() string { return r.JSON.raw }
func (r *RoutineDocumentReplaceResponseDataFlowDeliveryRecording) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineDocumentReplaceResponseDataFlowDeviceHealth struct {
	DeviceID string `json:"deviceId" api:"required" format:"uuid"`
	// device_not_found: the phone no longer exists; permission_denied: it no longer
	// belongs to the owner; device_terminated: it was terminated.
	//
	// Any of "device_not_found", "permission_denied", "device_terminated".
	Reason string `json:"reason" api:"required"`
	// Start of the current unavailable episode; repeated failures keep it.
	Since time.Time `json:"since" api:"required" format:"date-time"`
	// Any of "unavailable".
	Status string `json:"status" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DeviceID    respjson.Field
		Reason      respjson.Field
		Since       respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineDocumentReplaceResponseDataFlowDeviceHealth) RawJSON() string { return r.JSON.raw }
func (r *RoutineDocumentReplaceResponseDataFlowDeviceHealth) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineDocumentSchemaResponse map[string]any

type RoutineDocumentValidateResponse struct {
	Data RoutineDocumentValidateResponseData `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineDocumentValidateResponse) RawJSON() string { return r.JSON.raw }
func (r *RoutineDocumentValidateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineDocumentValidateResponseData struct {
	Errors   []RoutineDocumentValidateResponseDataError   `json:"errors" api:"required"`
	Valid    bool                                         `json:"valid" api:"required"`
	Warnings []RoutineDocumentValidateResponseDataWarning `json:"warnings" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Errors      respjson.Field
		Valid       respjson.Field
		Warnings    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineDocumentValidateResponseData) RawJSON() string { return r.JSON.raw }
func (r *RoutineDocumentValidateResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineDocumentValidateResponseDataError struct {
	Code string `json:"code" api:"required"`
	// RFC 6901 JSON Pointer; empty string is the document root
	Field   string                                         `json:"field" api:"required"`
	Message string                                         `json:"message" api:"required"`
	Repair  RoutineDocumentValidateResponseDataErrorRepair `json:"repair" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Code        respjson.Field
		Field       respjson.Field
		Message     respjson.Field
		Repair      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineDocumentValidateResponseDataError) RawJSON() string { return r.JSON.raw }
func (r *RoutineDocumentValidateResponseDataError) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineDocumentValidateResponseDataErrorRepair struct {
	// Any of "fix_spec_and_restart", "ask_user", "retry_later".
	Action string `json:"action" api:"required"`
	Hint   string `json:"hint" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Action      respjson.Field
		Hint        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineDocumentValidateResponseDataErrorRepair) RawJSON() string { return r.JSON.raw }
func (r *RoutineDocumentValidateResponseDataErrorRepair) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineDocumentValidateResponseDataWarning struct {
	Code    string `json:"code" api:"required"`
	Message string `json:"message" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Code        respjson.Field
		Message     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineDocumentValidateResponseDataWarning) RawJSON() string { return r.JSON.raw }
func (r *RoutineDocumentValidateResponseDataWarning) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineDocumentNewParams struct {
	// Routine document; format at GET /flows/document-schema
	Document any `json:"document,omitzero" api:"required"`
	paramObj
}

func (r RoutineDocumentNewParams) MarshalJSON() (data []byte, err error) {
	type shadow RoutineDocumentNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineDocumentNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineDocumentReplaceParams struct {
	// Routine document; format at GET /flows/document-schema
	Document any `json:"document,omitzero" api:"required"`
	paramObj
}

func (r RoutineDocumentReplaceParams) MarshalJSON() (data []byte, err error) {
	type shadow RoutineDocumentReplaceParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineDocumentReplaceParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineDocumentSchemaParams struct {
	// Any of "agent_routine".
	Profile RoutineDocumentSchemaParamsProfile `query:"profile,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [RoutineDocumentSchemaParams]'s query parameters as
// `url.Values`.
func (r RoutineDocumentSchemaParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type RoutineDocumentSchemaParamsProfile string

const (
	RoutineDocumentSchemaParamsProfileAgentRoutine RoutineDocumentSchemaParamsProfile = "agent_routine"
)

type RoutineDocumentValidateParams struct {
	// Routine document; format at GET /flows/document-schema
	Document any `json:"document,omitzero" api:"required"`
	paramObj
}

func (r RoutineDocumentValidateParams) MarshalJSON() (data []byte, err error) {
	type shadow RoutineDocumentValidateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineDocumentValidateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
