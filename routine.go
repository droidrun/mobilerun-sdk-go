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
	"github.com/droidrun/mobilerun-sdk-go/v6/packages/pagination"
	"github.com/droidrun/mobilerun-sdk-go/v6/packages/param"
	"github.com/droidrun/mobilerun-sdk-go/v6/packages/respjson"
)

// RoutineService contains methods and other services that help with interacting
// with the mobilerun API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewRoutineService] method instead.
type RoutineService struct {
	options        []option.RequestOption
	Runs           RoutineRunService
	Batches        RoutineBatchService
	BatchSchedules RoutineBatchScheduleService
	ScheduledRuns  RoutineScheduledRunService
	State          RoutineStateService
	Actions        RoutineActionService
	Delivery       RoutineDeliveryService
	Repairs        RoutineRepairService
	Document       RoutineDocumentService
}

// NewRoutineService generates a new service that applies the given options to each
// request. These options are applied after the parent client's options (if there
// is one), and before any request-specific options.
func NewRoutineService(opts ...option.RequestOption) (r RoutineService) {
	r = RoutineService{}
	r.options = opts
	r.Runs = NewRoutineRunService(opts...)
	r.Batches = NewRoutineBatchService(opts...)
	r.BatchSchedules = NewRoutineBatchScheduleService(opts...)
	r.ScheduledRuns = NewRoutineScheduledRunService(opts...)
	r.State = NewRoutineStateService(opts...)
	r.Actions = NewRoutineActionService(opts...)
	r.Delivery = NewRoutineDeliveryService(opts...)
	r.Repairs = NewRoutineRepairService(opts...)
	r.Document = NewRoutineDocumentService(opts...)
	return
}

// Create a flow that binds a trigger to an ordered list of actions. Send either
// `triggerId` (an existing trigger) or `trigger` (a new trigger created with the
// flow in one transaction; if the create fails no trigger is left behind). The
// list may be empty or omitted: a routine without steps is stored disabled and
// cannot be enabled, run or verified until it has a step. Enabling it returns 400
// with "Add a step before enabling this routine". Optional settings include target
// `deviceIds`, a cooldown (`cooldownSeconds`/`cooldownScope`), and webhook
// notifications on success or failure.
//
// Supports an optional `Idempotency-Key` header (1-255 printable ASCII
// characters). Replays with the same key and an identical body return the original
// 201; a changed body under the same key returns 422 `idempotency_key_reused`.
func (r *RoutineService) New(ctx context.Context, body RoutineNewParams, opts ...option.RequestOption) (res *RoutineNewResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "routines"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Fetch a single flow by its ID, including its trigger binding, configuration, and
// current status. Returns 404 if no flow matches.
func (r *RoutineService) Get(ctx context.Context, flowID string, opts ...option.RequestOption) (res *RoutineGetResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if flowID == "" {
		err = errors.New("missing required flowId parameter")
		return nil, err
	}
	path := fmt.Sprintf("routines/%s", flowID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Partially update a flow's settings — name, trigger binding, enabled state,
// target devices, cooldown, or notifications; all fields are optional. `trigger`
// (same rules as PATCH /triggers/{triggerId}) and `actions` (same rules as PUT
// /flows/{flowId}/actions) save the whole routine in one request: everything is
// applied in one transaction, so a rejected part leaves the flow, trigger and
// steps unchanged. A trigger shared with another routine is copied for this
// routine before it is edited; the response `triggerId` is then the new trigger.
// `trigger` and `triggerId` are mutually exclusive. The owner can enable a routine
// directly with `enabled: true` or `lifecycleStatus: "enabled"`, without
// verification; at least one step is required. For the verified path used by agent
// deploys, use POST /flows/{flowId}/verify then POST /flows/{flowId}/activate
// instead. Returns 404 if the flow does not exist.
func (r *RoutineService) Update(ctx context.Context, flowID string, body RoutineUpdateParams, opts ...option.RequestOption) (res *RoutineUpdateResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if flowID == "" {
		err = errors.New("missing required flowId parameter")
		return nil, err
	}
	path := fmt.Sprintf("routines/%s", flowID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, body, &res, opts...)
	return res, err
}

// Return a paginated list of flows. Supports filtering by `agentId` (UUID or
// `unassigned`; omit for all buckets), `triggerId`, `enabled`, one or more health
// `status` values (healthy, failing, blocked), `mine` (flows created by the
// calling actor), `createdBy` (flows created by a given actor id — mutually
// exclusive with `mine`), plus free-text `search` and ordering.
func (r *RoutineService) List(ctx context.Context, query RoutineListParams, opts ...option.RequestOption) (res *pagination.Page[RoutineListResponse], err error) {
	var raw *http.Response
	opts = slices.Concat(r.options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "routines"
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodGet, path, query, &res, opts...)
	if err != nil {
		return nil, err
	}
	err = cfg.Execute()
	if err != nil {
		return nil, err
	}
	res.SetPageConfig(cfg, raw)
	return res, nil
}

// Return a paginated list of flows. Supports filtering by `agentId` (UUID or
// `unassigned`; omit for all buckets), `triggerId`, `enabled`, one or more health
// `status` values (healthy, failing, blocked), `mine` (flows created by the
// calling actor), `createdBy` (flows created by a given actor id — mutually
// exclusive with `mine`), plus free-text `search` and ordering.
func (r *RoutineService) ListAutoPaging(ctx context.Context, query RoutineListParams, opts ...option.RequestOption) *pagination.PageAutoPager[RoutineListResponse] {
	return pagination.NewPageAutoPager(r.List(ctx, query, opts...))
}

// Terminally archive a flow by its ID. Archived flows cannot be restored and are
// hidden from customer reads. Repeating the request is idempotent for the owner.
// Files saved by its runs are deleted with it.
func (r *RoutineService) Delete(ctx context.Context, flowID string, opts ...option.RequestOption) (res *RoutineDeleteResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if flowID == "" {
		err = errors.New("missing required flowId parameter")
		return nil, err
	}
	path := fmt.Sprintf("routines/%s", flowID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// The verified activation path used by agent deploys: first run POST
// /flows/{flowId}/verify, then activate the disabled flow only when the supplied
// verification execution succeeded and the flow graph has not changed since
// verification. A fresh successful verification also clears an existing block
// atomically with activation after all bound devices pass the same existence check
// as unblock. An unavailable device returns 400 still_broken and preserves the
// block. A block or graph edit after verification began makes it stale. Repeating
// activation is idempotent for an already-enabled healthy flow. Alternatively, the
// owner can enable a routine with at least one step directly through PATCH
// /flows/{flowId} using `enabled: true` or `lifecycleStatus: "enabled"`, without
// verification.
func (r *RoutineService) Activate(ctx context.Context, flowID string, body RoutineActivateParams, opts ...option.RequestOption) (res *RoutineActivateResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if flowID == "" {
		err = errors.New("missing required flowId parameter")
		return nil, err
	}
	path := fmt.Sprintf("routines/%s/activate", flowID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Returns the environment routine limit and remaining capacity for this owner and
// agent bucket, counting enabled and disabled non-deleted flows. Omit agentId (or
// use unassigned) for the unassigned bucket. This is advisory; create and clone
// enforce admission under a bucket lock.
func (r *RoutineService) Capacity(ctx context.Context, query RoutineCapacityParams, opts ...option.RequestOption) (res *RoutineCapacityResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "routines/capacity"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Create a copy of an existing flow, including its actions and settings. The copy
// gets its own copy of the trigger (same activation, schedule, timezone, event
// type, conditions, payload schema and payload) with a new trigger id, so editing
// one flow's trigger never changes the other. The optional body can override the
// new flow's `name` and target `deviceIds`. Returns 404 if the source flow does
// not exist.
//
// Supports an optional `Idempotency-Key` header (1-255 printable ASCII
// characters). Replays with the same key and an identical body return the original
// 201; a changed body under the same key returns 422 `idempotency_key_reused`.
func (r *RoutineService) Clone(ctx context.Context, flowID string, body RoutineCloneParams, opts ...option.RequestOption) (res *RoutineCloneResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if flowID == "" {
		err = errors.New("missing required flowId parameter")
		return nil, err
	}
	path := fmt.Sprintf("routines/%s/clone", flowID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Simulate this flow firing without storing events, enqueuing jobs, or consuming
// cooldown/rate-limit slots.
//
// Checks referenced Serverless Functions for owner access and version usability. A
// missing or not-ready function makes validation invalid and the manual test not
// ready. A transient function-check dependency failure returns 503
// service_unavailable.
//
// Works for every trigger activation type:
//
//   - `event`: validates the payload against the event catalog schema and evaluates
//     the trigger conditions.
//   - `custom`: validates the payload against the custom payload schema (conditions
//     do not apply).
//   - `schedule`: overlays request payload fields onto stored trigger inputs,
//     validates the result and its step references, and reports the next fire time.
//
// The response reports `wouldFire` — whether the flow would actually run right now
// — alongside the gates that decide it (enabled, device attached, blocked,
// cooldown). `rateLimited` is informational and is not folded into `wouldFire`.
func (r *RoutineService) DryRun(ctx context.Context, flowID string, body RoutineDryRunParams, opts ...option.RequestOption) (res *RoutineDryRunResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if flowID == "" {
		err = errors.New("missing required flowId parameter")
		return nil, err
	}
	path := fmt.Sprintf("routines/%s/dry-run", flowID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Immediately enqueue one live execution on every device bound to the flow,
// regardless of whether its trigger is event-based, custom, or scheduled. A
// routine without steps is refused with 409 `flow_has_no_steps`.
//
// Supports an optional `Idempotency-Key` header (1-255 printable ASCII
// characters). The run identity is derived from the key, so a retry never starts a
// second run. Replays with the same key and an identical body return the original
// status and the original `executionIds`; a changed body under the same key
// returns 422 `idempotency_key_reused`.
func (r *RoutineService) Run(ctx context.Context, flowID string, body RoutineRunParams, opts ...option.RequestOption) (res *RoutineRunResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if flowID == "" {
		err = errors.New("missing required flowId parameter")
		return nil, err
	}
	path := fmt.Sprintf("routines/%s/run", flowID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Get routine template context
func (r *RoutineService) TemplateContext(ctx context.Context, query RoutineTemplateContextParams, opts ...option.RequestOption) (res *RoutineTemplateContextResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "routines/template-context"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, query, &res, opts...)
	return res, err
}

// Clear a flow's blocked status after fixing the underlying issue. Idempotent: a
// non-blocked flow is returned unchanged, preserving failure evidence and
// timestamps without function or device preflight.
func (r *RoutineService) Unblock(ctx context.Context, flowID string, opts ...option.RequestOption) (res *RoutineUnblockResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if flowID == "" {
		err = errors.New("missing required flowId parameter")
		return nil, err
	}
	path := fmt.Sprintf("routines/%s/unblock", flowID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// Validate a routine
func (r *RoutineService) Validate(ctx context.Context, body RoutineValidateParams, opts ...option.RequestOption) (res *RoutineValidateResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "routines/validate"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Run a bound, deduplicated **verification** of this flow on exactly one device as
// a real run.
//
// Unlike a normal trigger firing, verification:
//
//   - runs a flow that is `enabled` OR `disabled` (an archived flow returns 404);
//   - refuses routines without steps with 409 `flow_has_no_steps`;
//   - targets one device (`deviceId`, or the single bound device);
//   - is idempotent per `invocationId`: a repeat returns the existing run
//     (`deduplicated: true`, HTTP 200) instead of enqueuing another (HTTP 202);
//   - never mutates flow health, `lastTriggeredAt`, or the repair loop.
//
// Per-activation payload gate:
//
//   - `custom`: validates the payload against the custom payload schema (422 on
//     failure).
//   - `event`: validates the payload against the event catalog schema and evaluates
//     the trigger conditions; a failing gate returns 409 `conditions_not_met` with
//     the dry-run report.
//   - `schedule`: overlays request payload fields onto stored trigger inputs as
//     event.payload for this run only.
func (r *RoutineService) Verify(ctx context.Context, flowID string, body RoutineVerifyParams, opts ...option.RequestOption) (res *RoutineVerifyResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if flowID == "" {
		err = errors.New("missing required flowId parameter")
		return nil, err
	}
	path := fmt.Sprintf("routines/%s/verify", flowID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

type RoutineNewResponse struct {
	Data RoutineNewResponseData `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineNewResponse) RawJSON() string { return r.JSON.raw }
func (r *RoutineNewResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineNewResponseData struct {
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
	CooldownScope   string                         `json:"cooldownScope" api:"required"`
	CooldownSeconds int64                          `json:"cooldownSeconds" api:"required"`
	CreatedAt       time.Time                      `json:"createdAt" api:"required" format:"date-time"`
	CreatedBy       string                         `json:"createdBy" api:"required" format:"uuid"`
	Delivery        RoutineNewResponseDataDelivery `json:"delivery" api:"required"`
	Description     string                         `json:"description" api:"required"`
	// The phones of this routine that cannot run it right now, one entry each; empty
	// when every phone is fine. Runs skip these phones and the routine blocks only
	// when none of its phones is left. A phone returns by itself once it is fine
	// again. Empty while health monitoring is off.
	DeviceHealth []RoutineNewResponseDataDeviceHealth `json:"deviceHealth" api:"required"`
	DeviceIDs    []string                             `json:"deviceIds" api:"required" format:"uuid"`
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
func (r RoutineNewResponseData) RawJSON() string { return r.JSON.raw }
func (r *RoutineNewResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineNewResponseDataDelivery struct {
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
	Folder      string                                  `json:"folder"`
	Recording   RoutineNewResponseDataDeliveryRecording `json:"recording"`
	Screenshots any                                     `json:"screenshots"`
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
func (r RoutineNewResponseDataDelivery) RawJSON() string { return r.JSON.raw }
func (r *RoutineNewResponseDataDelivery) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineNewResponseDataDeliveryRecording struct {
	Filename string `json:"filename" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Filename    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineNewResponseDataDeliveryRecording) RawJSON() string { return r.JSON.raw }
func (r *RoutineNewResponseDataDeliveryRecording) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineNewResponseDataDeviceHealth struct {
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
func (r RoutineNewResponseDataDeviceHealth) RawJSON() string { return r.JSON.raw }
func (r *RoutineNewResponseDataDeviceHealth) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineGetResponse struct {
	Data RoutineGetResponseData `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineGetResponse) RawJSON() string { return r.JSON.raw }
func (r *RoutineGetResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineGetResponseData struct {
	ID         string    `json:"id" api:"required" format:"uuid"`
	AgentID    string    `json:"agentId" api:"required" format:"uuid"`
	ArchivedAt time.Time `json:"archivedAt" api:"required" format:"date-time"`
	BlockedAt  time.Time `json:"blockedAt" api:"required" format:"date-time"`
	// Why the routine is blocked: phones (every phone is unavailable; it unblocks when
	// one returns), failures (repeated script failures) or config (invalid
	// configuration). Null when not blocked, and for blocks that predate this field.
	//
	// Any of "phones", "failures", "config".
	BlockSource         string                             `json:"blockSource" api:"required"`
	Capabilities        RoutineGetResponseDataCapabilities `json:"capabilities" api:"required"`
	ConsecutiveFailures int64                              `json:"consecutiveFailures" api:"required"`
	// Any of "flow", "device".
	CooldownScope   string                         `json:"cooldownScope" api:"required"`
	CooldownSeconds int64                          `json:"cooldownSeconds" api:"required"`
	CreatedAt       time.Time                      `json:"createdAt" api:"required" format:"date-time"`
	CreatedBy       string                         `json:"createdBy" api:"required" format:"uuid"`
	Delivery        RoutineGetResponseDataDelivery `json:"delivery" api:"required"`
	Description     string                         `json:"description" api:"required"`
	// The phones of this routine that cannot run it right now, one entry each; empty
	// when every phone is fine. Runs skip these phones and the routine blocks only
	// when none of its phones is left. A phone returns by itself once it is fine
	// again. Empty while health monitoring is off.
	DeviceHealth []RoutineGetResponseDataDeviceHealth `json:"deviceHealth" api:"required"`
	DeviceIDs    []string                             `json:"deviceIds" api:"required" format:"uuid"`
	// Compatibility projection of lifecycleStatus; true only when lifecycleStatus is
	// enabled.
	Enabled                 bool                         `json:"enabled" api:"required"`
	Health                  RoutineGetResponseDataHealth `json:"health" api:"required"`
	HealthMonitoringEnabled bool                         `json:"healthMonitoringEnabled" api:"required"`
	LastFailureAt           time.Time                    `json:"lastFailureAt" api:"required" format:"date-time"`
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
		Capabilities              respjson.Field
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
		Health                    respjson.Field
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
func (r RoutineGetResponseData) RawJSON() string { return r.JSON.raw }
func (r *RoutineGetResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineGetResponseDataCapabilities struct {
	Run      RoutineGetResponseDataCapabilitiesRun      `json:"run" api:"required"`
	Schedule RoutineGetResponseDataCapabilitiesSchedule `json:"schedule" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Run         respjson.Field
		Schedule    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineGetResponseDataCapabilities) RawJSON() string { return r.JSON.raw }
func (r *RoutineGetResponseDataCapabilities) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineGetResponseDataCapabilitiesRun struct {
	// Reasons Run now would not start a run, in the order the operation checks them;
	// empty when ready.
	Blockers []RoutineGetResponseDataCapabilitiesRunBlocker `json:"blockers" api:"required"`
	Ready    bool                                           `json:"ready" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Blockers    respjson.Field
		Ready       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineGetResponseDataCapabilitiesRun) RawJSON() string { return r.JSON.raw }
func (r *RoutineGetResponseDataCapabilitiesRun) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineGetResponseDataCapabilitiesRunBlocker struct {
	// Any of "flow_blocked", "flow_has_no_steps", "flow_disabled", "device_required",
	// "device_unavailable".
	Code string `json:"code" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Code        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineGetResponseDataCapabilitiesRunBlocker) RawJSON() string { return r.JSON.raw }
func (r *RoutineGetResponseDataCapabilitiesRunBlocker) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineGetResponseDataCapabilitiesSchedule struct {
	// Reasons scheduling a run is refused; empty when ready. A disabled routine can
	// still be scheduled.
	Blockers []RoutineGetResponseDataCapabilitiesScheduleBlocker `json:"blockers" api:"required"`
	Ready    bool                                                `json:"ready" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Blockers    respjson.Field
		Ready       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineGetResponseDataCapabilitiesSchedule) RawJSON() string { return r.JSON.raw }
func (r *RoutineGetResponseDataCapabilitiesSchedule) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineGetResponseDataCapabilitiesScheduleBlocker struct {
	// Any of "flow_blocked", "flow_has_no_steps", "scheduled_run_limit_reached".
	Code string `json:"code" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Code        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineGetResponseDataCapabilitiesScheduleBlocker) RawJSON() string { return r.JSON.raw }
func (r *RoutineGetResponseDataCapabilitiesScheduleBlocker) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineGetResponseDataDelivery struct {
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
	Folder      string                                  `json:"folder"`
	Recording   RoutineGetResponseDataDeliveryRecording `json:"recording"`
	Screenshots any                                     `json:"screenshots"`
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
func (r RoutineGetResponseDataDelivery) RawJSON() string { return r.JSON.raw }
func (r *RoutineGetResponseDataDelivery) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineGetResponseDataDeliveryRecording struct {
	Filename string `json:"filename" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Filename    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineGetResponseDataDeliveryRecording) RawJSON() string { return r.JSON.raw }
func (r *RoutineGetResponseDataDeliveryRecording) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineGetResponseDataDeviceHealth struct {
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
func (r RoutineGetResponseDataDeviceHealth) RawJSON() string { return r.JSON.raw }
func (r *RoutineGetResponseDataDeviceHealth) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineGetResponseDataHealth struct {
	// Whether automatic health-status transitions are enabled; healthMonitoringEnabled
	// must also be true.
	AutoBlockEnabled bool  `json:"autoBlockEnabled" api:"required"`
	BlockThreshold   int64 `json:"blockThreshold" api:"required"`
	FailingThreshold int64 `json:"failingThreshold" api:"required"`
	// Default for new routines; this flow uses selfHealingMaxAttempts.
	MaxAttemptsDefault int64 `json:"maxAttemptsDefault" api:"required"`
	// Permanent failure classes count toward the thresholds; invalid_config, preflight
	// device_not_found, and device_unavailable with a terminated or confirmed gone
	// device block immediately. Event deviceState="gone" is triggers-defined for a
	// deleted/not-found device. Other device_unavailable states use normal thresholds;
	// transient never counts.
	//
	// Any of "device_not_found", "device_unavailable", "permission_denied",
	// "client_error", "transient", "logic", "invalid_config".
	PermanentFailureCodes []*string `json:"permanentFailureCodes" api:"required"`
	// Configuration eligibility: health monitoring and self-healing are both enabled,
	// and the flow is enabled and not deleted. Actual repair additionally requires an
	// enabled repair worker and an eligible script execution/timeout failure.
	SelfHealingEligible bool `json:"selfHealingEligible" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		AutoBlockEnabled      respjson.Field
		BlockThreshold        respjson.Field
		FailingThreshold      respjson.Field
		MaxAttemptsDefault    respjson.Field
		PermanentFailureCodes respjson.Field
		SelfHealingEligible   respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineGetResponseDataHealth) RawJSON() string { return r.JSON.raw }
func (r *RoutineGetResponseDataHealth) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineUpdateResponse struct {
	Data RoutineUpdateResponseData `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineUpdateResponse) RawJSON() string { return r.JSON.raw }
func (r *RoutineUpdateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineUpdateResponseData struct {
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
	CooldownScope   string                            `json:"cooldownScope" api:"required"`
	CooldownSeconds int64                             `json:"cooldownSeconds" api:"required"`
	CreatedAt       time.Time                         `json:"createdAt" api:"required" format:"date-time"`
	CreatedBy       string                            `json:"createdBy" api:"required" format:"uuid"`
	Delivery        RoutineUpdateResponseDataDelivery `json:"delivery" api:"required"`
	Description     string                            `json:"description" api:"required"`
	// The phones of this routine that cannot run it right now, one entry each; empty
	// when every phone is fine. Runs skip these phones and the routine blocks only
	// when none of its phones is left. A phone returns by itself once it is fine
	// again. Empty while health monitoring is off.
	DeviceHealth []RoutineUpdateResponseDataDeviceHealth `json:"deviceHealth" api:"required"`
	DeviceIDs    []string                                `json:"deviceIds" api:"required" format:"uuid"`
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
func (r RoutineUpdateResponseData) RawJSON() string { return r.JSON.raw }
func (r *RoutineUpdateResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineUpdateResponseDataDelivery struct {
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
	Folder      string                                     `json:"folder"`
	Recording   RoutineUpdateResponseDataDeliveryRecording `json:"recording"`
	Screenshots any                                        `json:"screenshots"`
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
func (r RoutineUpdateResponseDataDelivery) RawJSON() string { return r.JSON.raw }
func (r *RoutineUpdateResponseDataDelivery) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineUpdateResponseDataDeliveryRecording struct {
	Filename string `json:"filename" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Filename    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineUpdateResponseDataDeliveryRecording) RawJSON() string { return r.JSON.raw }
func (r *RoutineUpdateResponseDataDeliveryRecording) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineUpdateResponseDataDeviceHealth struct {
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
func (r RoutineUpdateResponseDataDeviceHealth) RawJSON() string { return r.JSON.raw }
func (r *RoutineUpdateResponseDataDeviceHealth) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineListResponse struct {
	ID         string    `json:"id" api:"required" format:"uuid"`
	AgentID    string    `json:"agentId" api:"required" format:"uuid"`
	ArchivedAt time.Time `json:"archivedAt" api:"required" format:"date-time"`
	BlockedAt  time.Time `json:"blockedAt" api:"required" format:"date-time"`
	// Why the routine is blocked: phones (every phone is unavailable; it unblocks when
	// one returns), failures (repeated script failures) or config (invalid
	// configuration). Null when not blocked, and for blocks that predate this field.
	//
	// Any of "phones", "failures", "config".
	BlockSource         RoutineListResponseBlockSource  `json:"blockSource" api:"required"`
	Capabilities        RoutineListResponseCapabilities `json:"capabilities" api:"required"`
	ConsecutiveFailures int64                           `json:"consecutiveFailures" api:"required"`
	// Any of "flow", "device".
	CooldownScope   RoutineListResponseCooldownScope `json:"cooldownScope" api:"required"`
	CooldownSeconds int64                            `json:"cooldownSeconds" api:"required"`
	CreatedAt       time.Time                        `json:"createdAt" api:"required" format:"date-time"`
	CreatedBy       string                           `json:"createdBy" api:"required" format:"uuid"`
	Delivery        RoutineListResponseDelivery      `json:"delivery" api:"required"`
	Description     string                           `json:"description" api:"required"`
	// The phones of this routine that cannot run it right now, one entry each; empty
	// when every phone is fine. Runs skip these phones and the routine blocks only
	// when none of its phones is left. A phone returns by itself once it is fine
	// again. Empty while health monitoring is off.
	DeviceHealth []RoutineListResponseDeviceHealth `json:"deviceHealth" api:"required"`
	DeviceIDs    []string                          `json:"deviceIds" api:"required" format:"uuid"`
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
	LastFailureCode RoutineListResponseLastFailureCode `json:"lastFailureCode" api:"required"`
	LastTriggeredAt time.Time                          `json:"lastTriggeredAt" api:"required" format:"date-time"`
	// Any of "enabled", "disabled", "archived".
	LifecycleStatus RoutineListResponseLifecycleStatus `json:"lifecycleStatus" api:"required"`
	Name            string                             `json:"name" api:"required"`
	NotifyOnFailure bool                               `json:"notifyOnFailure" api:"required"`
	NotifyOnSuccess bool                               `json:"notifyOnSuccess" api:"required"`
	NotifyWebhookID string                             `json:"notifyWebhookId" api:"required" format:"uuid"`
	OwnerID         string                             `json:"ownerId" api:"required" format:"uuid"`
	// Defaults to final.
	//
	// Any of "final", "off".
	OwnerWake RoutineListResponseOwnerWake `json:"ownerWake" api:"required"`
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
	ResultDelivery         RoutineListResponseResultDelivery `json:"resultDelivery" api:"required"`
	SaveSandboxLogs        bool                              `json:"saveSandboxLogs" api:"required"`
	SelfHealingEnabled     bool                              `json:"selfHealingEnabled" api:"required"`
	SelfHealingMaxAttempts int64                             `json:"selfHealingMaxAttempts" api:"required"`
	// Any of "healthy", "failing", "blocked".
	Status RoutineListResponseStatus `json:"status" api:"required"`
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
		Capabilities              respjson.Field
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
func (r RoutineListResponse) RawJSON() string { return r.JSON.raw }
func (r *RoutineListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Why the routine is blocked: phones (every phone is unavailable; it unblocks when
// one returns), failures (repeated script failures) or config (invalid
// configuration). Null when not blocked, and for blocks that predate this field.
type RoutineListResponseBlockSource string

const (
	RoutineListResponseBlockSourcePhones   RoutineListResponseBlockSource = "phones"
	RoutineListResponseBlockSourceFailures RoutineListResponseBlockSource = "failures"
	RoutineListResponseBlockSourceConfig   RoutineListResponseBlockSource = "config"
)

type RoutineListResponseCapabilities struct {
	Run      RoutineListResponseCapabilitiesRun      `json:"run" api:"required"`
	Schedule RoutineListResponseCapabilitiesSchedule `json:"schedule" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Run         respjson.Field
		Schedule    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineListResponseCapabilities) RawJSON() string { return r.JSON.raw }
func (r *RoutineListResponseCapabilities) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineListResponseCapabilitiesRun struct {
	// Reasons Run now would not start a run, in the order the operation checks them;
	// empty when ready.
	Blockers []RoutineListResponseCapabilitiesRunBlocker `json:"blockers" api:"required"`
	Ready    bool                                        `json:"ready" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Blockers    respjson.Field
		Ready       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineListResponseCapabilitiesRun) RawJSON() string { return r.JSON.raw }
func (r *RoutineListResponseCapabilitiesRun) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineListResponseCapabilitiesRunBlocker struct {
	// Any of "flow_blocked", "flow_has_no_steps", "flow_disabled", "device_required",
	// "device_unavailable".
	Code string `json:"code" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Code        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineListResponseCapabilitiesRunBlocker) RawJSON() string { return r.JSON.raw }
func (r *RoutineListResponseCapabilitiesRunBlocker) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineListResponseCapabilitiesSchedule struct {
	// Reasons scheduling a run is refused; empty when ready. A disabled routine can
	// still be scheduled.
	Blockers []RoutineListResponseCapabilitiesScheduleBlocker `json:"blockers" api:"required"`
	Ready    bool                                             `json:"ready" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Blockers    respjson.Field
		Ready       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineListResponseCapabilitiesSchedule) RawJSON() string { return r.JSON.raw }
func (r *RoutineListResponseCapabilitiesSchedule) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineListResponseCapabilitiesScheduleBlocker struct {
	// Any of "flow_blocked", "flow_has_no_steps", "scheduled_run_limit_reached".
	Code string `json:"code" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Code        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineListResponseCapabilitiesScheduleBlocker) RawJSON() string { return r.JSON.raw }
func (r *RoutineListResponseCapabilitiesScheduleBlocker) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineListResponseCooldownScope string

const (
	RoutineListResponseCooldownScopeFlow   RoutineListResponseCooldownScope = "flow"
	RoutineListResponseCooldownScopeDevice RoutineListResponseCooldownScope = "device"
)

type RoutineListResponseDelivery struct {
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
	Folder      string                               `json:"folder"`
	Recording   RoutineListResponseDeliveryRecording `json:"recording"`
	Screenshots any                                  `json:"screenshots"`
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
func (r RoutineListResponseDelivery) RawJSON() string { return r.JSON.raw }
func (r *RoutineListResponseDelivery) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineListResponseDeliveryRecording struct {
	Filename string `json:"filename" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Filename    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineListResponseDeliveryRecording) RawJSON() string { return r.JSON.raw }
func (r *RoutineListResponseDeliveryRecording) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineListResponseDeviceHealth struct {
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
func (r RoutineListResponseDeviceHealth) RawJSON() string { return r.JSON.raw }
func (r *RoutineListResponseDeviceHealth) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Curated flow failure class. device_unavailable blocks immediately for a
// terminated device or a device confirmed gone; event deviceState="gone" is
// triggers-defined for a deleted/not-found device.
type RoutineListResponseLastFailureCode string

const (
	RoutineListResponseLastFailureCodeDeviceNotFound    RoutineListResponseLastFailureCode = "device_not_found"
	RoutineListResponseLastFailureCodeDeviceUnavailable RoutineListResponseLastFailureCode = "device_unavailable"
	RoutineListResponseLastFailureCodePermissionDenied  RoutineListResponseLastFailureCode = "permission_denied"
	RoutineListResponseLastFailureCodeClientError       RoutineListResponseLastFailureCode = "client_error"
	RoutineListResponseLastFailureCodeTransient         RoutineListResponseLastFailureCode = "transient"
	RoutineListResponseLastFailureCodeLogic             RoutineListResponseLastFailureCode = "logic"
	RoutineListResponseLastFailureCodeInvalidConfig     RoutineListResponseLastFailureCode = "invalid_config"
)

type RoutineListResponseLifecycleStatus string

const (
	RoutineListResponseLifecycleStatusEnabled  RoutineListResponseLifecycleStatus = "enabled"
	RoutineListResponseLifecycleStatusDisabled RoutineListResponseLifecycleStatus = "disabled"
	RoutineListResponseLifecycleStatusArchived RoutineListResponseLifecycleStatus = "archived"
)

// Defaults to final.
type RoutineListResponseOwnerWake string

const (
	RoutineListResponseOwnerWakeFinal RoutineListResponseOwnerWake = "final"
	RoutineListResponseOwnerWakeOff   RoutineListResponseOwnerWake = "off"
)

// Effective routine result delivery: the stored setting, else message for a chat
// sink, else none.
type RoutineListResponseResultDelivery string

const (
	RoutineListResponseResultDeliveryNone    RoutineListResponseResultDelivery = "none"
	RoutineListResponseResultDeliveryMessage RoutineListResponseResultDelivery = "message"
	RoutineListResponseResultDeliveryWake    RoutineListResponseResultDelivery = "wake"
)

type RoutineListResponseStatus string

const (
	RoutineListResponseStatusHealthy RoutineListResponseStatus = "healthy"
	RoutineListResponseStatusFailing RoutineListResponseStatus = "failing"
	RoutineListResponseStatusBlocked RoutineListResponseStatus = "blocked"
)

type RoutineDeleteResponse struct {
	Message string `json:"message" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Message     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineDeleteResponse) RawJSON() string { return r.JSON.raw }
func (r *RoutineDeleteResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineActivateResponse struct {
	Data RoutineActivateResponseData `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineActivateResponse) RawJSON() string { return r.JSON.raw }
func (r *RoutineActivateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineActivateResponseData struct {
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
	CooldownScope   string                              `json:"cooldownScope" api:"required"`
	CooldownSeconds int64                               `json:"cooldownSeconds" api:"required"`
	CreatedAt       time.Time                           `json:"createdAt" api:"required" format:"date-time"`
	CreatedBy       string                              `json:"createdBy" api:"required" format:"uuid"`
	Delivery        RoutineActivateResponseDataDelivery `json:"delivery" api:"required"`
	Description     string                              `json:"description" api:"required"`
	// The phones of this routine that cannot run it right now, one entry each; empty
	// when every phone is fine. Runs skip these phones and the routine blocks only
	// when none of its phones is left. A phone returns by itself once it is fine
	// again. Empty while health monitoring is off.
	DeviceHealth []RoutineActivateResponseDataDeviceHealth `json:"deviceHealth" api:"required"`
	DeviceIDs    []string                                  `json:"deviceIds" api:"required" format:"uuid"`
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
func (r RoutineActivateResponseData) RawJSON() string { return r.JSON.raw }
func (r *RoutineActivateResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineActivateResponseDataDelivery struct {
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
	Folder      string                                       `json:"folder"`
	Recording   RoutineActivateResponseDataDeliveryRecording `json:"recording"`
	Screenshots any                                          `json:"screenshots"`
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
func (r RoutineActivateResponseDataDelivery) RawJSON() string { return r.JSON.raw }
func (r *RoutineActivateResponseDataDelivery) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineActivateResponseDataDeliveryRecording struct {
	Filename string `json:"filename" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Filename    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineActivateResponseDataDeliveryRecording) RawJSON() string { return r.JSON.raw }
func (r *RoutineActivateResponseDataDeliveryRecording) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineActivateResponseDataDeviceHealth struct {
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
func (r RoutineActivateResponseDataDeviceHealth) RawJSON() string { return r.JSON.raw }
func (r *RoutineActivateResponseDataDeviceHealth) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineCapacityResponse struct {
	Data RoutineCapacityResponseData `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineCapacityResponse) RawJSON() string { return r.JSON.raw }
func (r *RoutineCapacityResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineCapacityResponseData struct {
	Included  int64 `json:"included" api:"required"`
	Remaining int64 `json:"remaining" api:"required"`
	// Any of "available", "exhausted".
	Status string `json:"status" api:"required"`
	Used   int64  `json:"used" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Included    respjson.Field
		Remaining   respjson.Field
		Status      respjson.Field
		Used        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineCapacityResponseData) RawJSON() string { return r.JSON.raw }
func (r *RoutineCapacityResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineCloneResponse struct {
	Data RoutineCloneResponseData `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineCloneResponse) RawJSON() string { return r.JSON.raw }
func (r *RoutineCloneResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineCloneResponseData struct {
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
	CooldownScope   string                           `json:"cooldownScope" api:"required"`
	CooldownSeconds int64                            `json:"cooldownSeconds" api:"required"`
	CreatedAt       time.Time                        `json:"createdAt" api:"required" format:"date-time"`
	CreatedBy       string                           `json:"createdBy" api:"required" format:"uuid"`
	Delivery        RoutineCloneResponseDataDelivery `json:"delivery" api:"required"`
	Description     string                           `json:"description" api:"required"`
	// The phones of this routine that cannot run it right now, one entry each; empty
	// when every phone is fine. Runs skip these phones and the routine blocks only
	// when none of its phones is left. A phone returns by itself once it is fine
	// again. Empty while health monitoring is off.
	DeviceHealth []RoutineCloneResponseDataDeviceHealth `json:"deviceHealth" api:"required"`
	DeviceIDs    []string                               `json:"deviceIds" api:"required" format:"uuid"`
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
func (r RoutineCloneResponseData) RawJSON() string { return r.JSON.raw }
func (r *RoutineCloneResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineCloneResponseDataDelivery struct {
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
	Folder      string                                    `json:"folder"`
	Recording   RoutineCloneResponseDataDeliveryRecording `json:"recording"`
	Screenshots any                                       `json:"screenshots"`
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
func (r RoutineCloneResponseDataDelivery) RawJSON() string { return r.JSON.raw }
func (r *RoutineCloneResponseDataDelivery) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineCloneResponseDataDeliveryRecording struct {
	Filename string `json:"filename" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Filename    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineCloneResponseDataDeliveryRecording) RawJSON() string { return r.JSON.raw }
func (r *RoutineCloneResponseDataDeliveryRecording) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineCloneResponseDataDeviceHealth struct {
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
func (r RoutineCloneResponseDataDeviceHealth) RawJSON() string { return r.JSON.raw }
func (r *RoutineCloneResponseDataDeviceHealth) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineDryRunResponse struct {
	Data RoutineDryRunResponseData `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineDryRunResponse) RawJSON() string { return r.JSON.raw }
func (r *RoutineDryRunResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineDryRunResponseData struct {
	Actions []RoutineDryRunResponseDataAction `json:"actions" api:"required"`
	// Any of "event", "schedule", "custom".
	Activation       string `json:"activation" api:"required"`
	ConditionsPassed bool   `json:"conditionsPassed" api:"required"`
	// Every reason the flow would not fire right now; empty when wouldFire is true.
	FireBlockers []RoutineDryRunResponseDataFireBlocker `json:"fireBlockers" api:"required"`
	Gates        RoutineDryRunResponseDataGates         `json:"gates" api:"required"`
	NextFireTime string                                 `json:"nextFireTime" api:"required"`
	RateLimited  bool                                   `json:"rateLimited" api:"required"`
	TestRun      RoutineDryRunResponseDataTestRun       `json:"testRun" api:"required"`
	Validation   RoutineDryRunResponseDataValidation    `json:"validation" api:"required"`
	WouldFire    bool                                   `json:"wouldFire" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Actions          respjson.Field
		Activation       respjson.Field
		ConditionsPassed respjson.Field
		FireBlockers     respjson.Field
		Gates            respjson.Field
		NextFireTime     respjson.Field
		RateLimited      respjson.Field
		TestRun          respjson.Field
		Validation       respjson.Field
		WouldFire        respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineDryRunResponseData) RawJSON() string { return r.JSON.raw }
func (r *RoutineDryRunResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineDryRunResponseDataAction struct {
	ContinueOnError bool   `json:"continueOnError" api:"required"`
	FlowActionID    string `json:"flowActionId" api:"required" format:"uuid"`
	Key             string `json:"key" api:"required"`
	// Deprecated: use uses.
	//
	// Deprecated: deprecated
	Method           string `json:"method" api:"required"`
	Name             string `json:"name" api:"required"`
	RecordingEnabled bool   `json:"recordingEnabled" api:"required"`
	// Deprecated: use uses.
	//
	// Deprecated: deprecated
	Service string `json:"service" api:"required"`
	// Authored step name; null when this step has no name. Includes hidden executable
	// steps.
	Uses string `json:"uses" api:"required"`
	// Nested child actions (loop/branch bodies), each the same shape as a
	// ResolvedAction, including nullable uses and deprecated service/method.
	Children []any          `json:"children"`
	Params   map[string]any `json:"params"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ContinueOnError  respjson.Field
		FlowActionID     respjson.Field
		Key              respjson.Field
		Method           respjson.Field
		Name             respjson.Field
		RecordingEnabled respjson.Field
		Service          respjson.Field
		Uses             respjson.Field
		Children         respjson.Field
		Params           respjson.Field
		ExtraFields      map[string]respjson.Field
		raw              string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineDryRunResponseDataAction) RawJSON() string { return r.JSON.raw }
func (r *RoutineDryRunResponseDataAction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineDryRunResponseDataFireBlocker struct {
	// Any of "flow_disabled", "no_device", "flow_blocked", "cooldown_active",
	// "conditions_not_met", "no_next_run", "validation".
	Code string `json:"code" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Code        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineDryRunResponseDataFireBlocker) RawJSON() string { return r.JSON.raw }
func (r *RoutineDryRunResponseDataFireBlocker) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineDryRunResponseDataGates struct {
	Blocked        bool     `json:"blocked" api:"required"`
	CooldownActive bool     `json:"cooldownActive" api:"required"`
	DeviceAttached bool     `json:"deviceAttached" api:"required"`
	DeviceIDs      []string `json:"deviceIds" api:"required" format:"uuid"`
	Enabled        bool     `json:"enabled" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Blocked        respjson.Field
		CooldownActive respjson.Field
		DeviceAttached respjson.Field
		DeviceIDs      respjson.Field
		Enabled        respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineDryRunResponseDataGates) RawJSON() string { return r.JSON.raw }
func (r *RoutineDryRunResponseDataGates) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineDryRunResponseDataTestRun struct {
	// Reasons a manual test cannot start; empty when ready is true.
	Blockers []RoutineDryRunResponseDataTestRunBlocker `json:"blockers" api:"required"`
	// Absent required or referenced input paths to supply at test time; empty for
	// stored schedule inputs.
	MissingInputs []string `json:"missingInputs" api:"required"`
	// Whether verification can start, allowing paused or blocked flows and inputs
	// supplied at test time.
	Ready bool `json:"ready" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Blockers      respjson.Field
		MissingInputs respjson.Field
		Ready         respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineDryRunResponseDataTestRun) RawJSON() string { return r.JSON.raw }
func (r *RoutineDryRunResponseDataTestRun) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineDryRunResponseDataTestRunBlocker struct {
	// Blocking reason: invalid payload, failed conditions, required device absent,
	// account rate limit reached, or a deployment of the flow in progress,
	// respectively.
	//
	// Any of "validation", "conditions_not_met", "no_device", "rate_limited",
	// "deploy_in_progress".
	Code string `json:"code" api:"required"`
	// Validation error field path, in the same format as validation.errors[].field.
	Field string `json:"field"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Code        respjson.Field
		Field       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineDryRunResponseDataTestRunBlocker) RawJSON() string { return r.JSON.raw }
func (r *RoutineDryRunResponseDataTestRunBlocker) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineDryRunResponseDataValidation struct {
	Valid  bool                                       `json:"valid" api:"required"`
	Errors []RoutineDryRunResponseDataValidationError `json:"errors"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Valid       respjson.Field
		Errors      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineDryRunResponseDataValidation) RawJSON() string { return r.JSON.raw }
func (r *RoutineDryRunResponseDataValidation) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineDryRunResponseDataValidationError struct {
	Field   string `json:"field" api:"required"`
	Message string `json:"message" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Field       respjson.Field
		Message     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineDryRunResponseDataValidationError) RawJSON() string { return r.JSON.raw }
func (r *RoutineDryRunResponseDataValidationError) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineRunResponse struct {
	Data RoutineRunResponseData `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineRunResponse) RawJSON() string { return r.JSON.raw }
func (r *RoutineRunResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineRunResponseData struct {
	EnqueuedCount int64 `json:"enqueuedCount" api:"required"`
	// Ids of the executions this run created. An idempotent replay returns the ids of
	// the original run.
	ExecutionIDs []string `json:"executionIds" api:"required" format:"uuid"`
	// Why no execution was admitted: device_required means no device and actions are
	// not device-free eligible; flow_disabled means disabled at admission;
	// flow_unavailable means missing or archived at admission; device_unavailable
	// means the requested phone is unavailable for the routine (see deviceHealth on
	// the routine). Blocked flows keep their existing error response. Manual runs
	// ignore trigger conditions.
	Skipped RoutineRunResponseDataSkipped `json:"skipped"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		EnqueuedCount respjson.Field
		ExecutionIDs  respjson.Field
		Skipped       respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineRunResponseData) RawJSON() string { return r.JSON.raw }
func (r *RoutineRunResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Why no execution was admitted: device_required means no device and actions are
// not device-free eligible; flow_disabled means disabled at admission;
// flow_unavailable means missing or archived at admission; device_unavailable
// means the requested phone is unavailable for the routine (see deviceHealth on
// the routine). Blocked flows keep their existing error response. Manual runs
// ignore trigger conditions.
type RoutineRunResponseDataSkipped struct {
	// Any of "device_required", "flow_disabled", "flow_unavailable",
	// "device_unavailable".
	Reason string `json:"reason" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Reason      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineRunResponseDataSkipped) RawJSON() string { return r.JSON.raw }
func (r *RoutineRunResponseDataSkipped) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineTemplateContextResponse struct {
	Data RoutineTemplateContextResponseData `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineTemplateContextResponse) RawJSON() string { return r.JSON.raw }
func (r *RoutineTemplateContextResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineTemplateContextResponseData struct {
	Grammar                   string                                          `json:"grammar" api:"required"`
	Loop                      RoutineTemplateContextResponseDataLoop          `json:"loop" api:"required"`
	PayloadAliases            []string                                        `json:"payloadAliases" api:"required"`
	Roots                     []RoutineTemplateContextResponseDataRoot        `json:"roots" api:"required"`
	StepReference             RoutineTemplateContextResponseDataStepReference `json:"stepReference" api:"required"`
	TemplateResolutionVersion int64                                           `json:"templateResolutionVersion" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Grammar                   respjson.Field
		Loop                      respjson.Field
		PayloadAliases            respjson.Field
		Roots                     respjson.Field
		StepReference             respjson.Field
		TemplateResolutionVersion respjson.Field
		ExtraFields               map[string]respjson.Field
		raw                       string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineTemplateContextResponseData) RawJSON() string { return r.JSON.raw }
func (r *RoutineTemplateContextResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineTemplateContextResponseDataLoop struct {
	Context             []string `json:"context" api:"required"`
	ItemVariableDefault string   `json:"itemVariableDefault" api:"required"`
	Name                string   `json:"name" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Context             respjson.Field
		ItemVariableDefault respjson.Field
		Name                respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineTemplateContextResponseDataLoop) RawJSON() string { return r.JSON.raw }
func (r *RoutineTemplateContextResponseDataLoop) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineTemplateContextResponseDataRoot struct {
	Description string `json:"description" api:"required"`
	Name        string `json:"name" api:"required"`
	// Known root members; meta lists all execution calendar variables
	Shape []RoutineTemplateContextResponseDataRootShape `json:"shape" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Description respjson.Field
		Name        respjson.Field
		Shape       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineTemplateContextResponseDataRoot) RawJSON() string { return r.JSON.raw }
func (r *RoutineTemplateContextResponseDataRoot) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineTemplateContextResponseDataRootShape struct {
	Description string `json:"description" api:"required"`
	Example     string `json:"example" api:"required"`
	Name        string `json:"name" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Description respjson.Field
		Example     respjson.Field
		Name        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineTemplateContextResponseDataRootShape) RawJSON() string { return r.JSON.raw }
func (r *RoutineTemplateContextResponseDataRootShape) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineTemplateContextResponseDataStepReference struct {
	Note     string `json:"note" api:"required"`
	Pattern  string `json:"pattern" api:"required"`
	KeyRule  string `json:"keyRule"`
	SlugRule string `json:"slugRule"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Note        respjson.Field
		Pattern     respjson.Field
		KeyRule     respjson.Field
		SlugRule    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineTemplateContextResponseDataStepReference) RawJSON() string { return r.JSON.raw }
func (r *RoutineTemplateContextResponseDataStepReference) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineUnblockResponse struct {
	Data RoutineUnblockResponseData `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineUnblockResponse) RawJSON() string { return r.JSON.raw }
func (r *RoutineUnblockResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineUnblockResponseData struct {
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
	CooldownScope   string                             `json:"cooldownScope" api:"required"`
	CooldownSeconds int64                              `json:"cooldownSeconds" api:"required"`
	CreatedAt       time.Time                          `json:"createdAt" api:"required" format:"date-time"`
	CreatedBy       string                             `json:"createdBy" api:"required" format:"uuid"`
	Delivery        RoutineUnblockResponseDataDelivery `json:"delivery" api:"required"`
	Description     string                             `json:"description" api:"required"`
	// The phones of this routine that cannot run it right now, one entry each; empty
	// when every phone is fine. Runs skip these phones and the routine blocks only
	// when none of its phones is left. A phone returns by itself once it is fine
	// again. Empty while health monitoring is off.
	DeviceHealth []RoutineUnblockResponseDataDeviceHealth `json:"deviceHealth" api:"required"`
	DeviceIDs    []string                                 `json:"deviceIds" api:"required" format:"uuid"`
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
func (r RoutineUnblockResponseData) RawJSON() string { return r.JSON.raw }
func (r *RoutineUnblockResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineUnblockResponseDataDelivery struct {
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
	Folder      string                                      `json:"folder"`
	Recording   RoutineUnblockResponseDataDeliveryRecording `json:"recording"`
	Screenshots any                                         `json:"screenshots"`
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
func (r RoutineUnblockResponseDataDelivery) RawJSON() string { return r.JSON.raw }
func (r *RoutineUnblockResponseDataDelivery) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineUnblockResponseDataDeliveryRecording struct {
	Filename string `json:"filename" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Filename    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineUnblockResponseDataDeliveryRecording) RawJSON() string { return r.JSON.raw }
func (r *RoutineUnblockResponseDataDeliveryRecording) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineUnblockResponseDataDeviceHealth struct {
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
func (r RoutineUnblockResponseDataDeviceHealth) RawJSON() string { return r.JSON.raw }
func (r *RoutineUnblockResponseDataDeviceHealth) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineValidateResponse struct {
	Data RoutineValidateResponseData `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineValidateResponse) RawJSON() string { return r.JSON.raw }
func (r *RoutineValidateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineValidateResponseData struct {
	Errors   []RoutineValidateResponseDataError   `json:"errors" api:"required"`
	Valid    bool                                 `json:"valid" api:"required"`
	Warnings []RoutineValidateResponseDataWarning `json:"warnings" api:"required"`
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
func (r RoutineValidateResponseData) RawJSON() string { return r.JSON.raw }
func (r *RoutineValidateResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineValidateResponseDataError struct {
	Code       string                                 `json:"code" api:"required"`
	Field      string                                 `json:"field" api:"required"`
	Message    string                                 `json:"message" api:"required"`
	ActionID   string                                 `json:"actionId"`
	KnownSteps []string                               `json:"knownSteps"`
	Reference  string                                 `json:"reference"`
	Repair     RoutineValidateResponseDataErrorRepair `json:"repair"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Code        respjson.Field
		Field       respjson.Field
		Message     respjson.Field
		ActionID    respjson.Field
		KnownSteps  respjson.Field
		Reference   respjson.Field
		Repair      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineValidateResponseDataError) RawJSON() string { return r.JSON.raw }
func (r *RoutineValidateResponseDataError) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineValidateResponseDataErrorRepair struct {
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
func (r RoutineValidateResponseDataErrorRepair) RawJSON() string { return r.JSON.raw }
func (r *RoutineValidateResponseDataErrorRepair) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineValidateResponseDataWarning struct {
	Code        string `json:"code" api:"required"`
	Message     string `json:"message" api:"required"`
	ConnectKey  string `json:"connectKey"`
	Destination string `json:"destination"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Code        respjson.Field
		Message     respjson.Field
		ConnectKey  respjson.Field
		Destination respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineValidateResponseDataWarning) RawJSON() string { return r.JSON.raw }
func (r *RoutineValidateResponseDataWarning) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineVerifyResponse struct {
	Data RoutineVerifyResponseData `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineVerifyResponse) RawJSON() string { return r.JSON.raw }
func (r *RoutineVerifyResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineVerifyResponseData struct {
	// True when this run already existed for the (flow, invocationId) key (HTTP 200);
	// false for a newly enqueued run (HTTP 202).
	Deduplicated bool `json:"deduplicated" api:"required"`
	// Device the verification runs on; null for a device-free verification (a 0-device
	// flow whose actions are all device-free allowlisted).
	DeviceID     string `json:"deviceId" api:"required" format:"uuid"`
	ExecutionID  string `json:"executionId" api:"required" format:"uuid"`
	FlowID       string `json:"flowId" api:"required" format:"uuid"`
	InvocationID string `json:"invocationId" api:"required" format:"uuid"`
	// Any of "verification".
	Kind string `json:"kind" api:"required"`
	// Any of "pending", "running", "success", "failed", "cancelled", "skipped",
	// "invalid".
	Status    string `json:"status" api:"required"`
	TriggerID string `json:"triggerId" api:"required" format:"uuid"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Deduplicated respjson.Field
		DeviceID     respjson.Field
		ExecutionID  respjson.Field
		FlowID       respjson.Field
		InvocationID respjson.Field
		Kind         respjson.Field
		Status       respjson.Field
		TriggerID    respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineVerifyResponseData) RawJSON() string { return r.JSON.raw }
func (r *RoutineVerifyResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineNewParams struct {
	Name            string            `json:"name" api:"required"`
	CooldownSeconds param.Opt[int64]  `json:"cooldownSeconds,omitzero"`
	NotifyWebhookID param.Opt[string] `json:"notifyWebhookId,omitzero" format:"uuid"`
	Description     param.Opt[string] `json:"description,omitzero"`
	// Defaults to true when steps exist. A routine without steps is created disabled;
	// explicit true is rejected.
	Enabled                 param.Opt[bool]  `json:"enabled,omitzero"`
	HealthMonitoringEnabled param.Opt[bool]  `json:"healthMonitoringEnabled,omitzero"`
	NotifyOnFailure         param.Opt[bool]  `json:"notifyOnFailure,omitzero"`
	NotifyOnSuccess         param.Opt[bool]  `json:"notifyOnSuccess,omitzero"`
	RecordingEnabled        param.Opt[bool]  `json:"recordingEnabled,omitzero"`
	SaveSandboxLogs         param.Opt[bool]  `json:"saveSandboxLogs,omitzero"`
	SelfHealingEnabled      param.Opt[bool]  `json:"selfHealingEnabled,omitzero"`
	SelfHealingMaxAttempts  param.Opt[int64] `json:"selfHealingMaxAttempts,omitzero"`
	// Existing trigger to bind. Public create takes either `triggerId` or `trigger`.
	TriggerID param.Opt[string]        `json:"triggerId,omitzero" format:"uuid"`
	Actions   []RoutineNewParamsAction `json:"actions,omitzero"`
	// Any of "flow", "device".
	CooldownScope RoutineNewParamsCooldownScope `json:"cooldownScope,omitzero"`
	Delivery      RoutineNewParamsDelivery      `json:"delivery,omitzero"`
	DeviceIDs     []string                      `json:"deviceIds,omitzero" format:"uuid"`
	// Defaults to final.
	//
	// Any of "final", "off".
	OwnerWake       RoutineNewParamsOwnerWake       `json:"ownerWake,omitzero"`
	RecordingPolicy RoutineNewParamsRecordingPolicy `json:"recordingPolicy,omitzero"`
	// Trigger created together with the flow in one transaction. Send either
	// `triggerId` or `trigger`.
	Trigger RoutineNewParamsTrigger `json:"trigger,omitzero"`
	paramObj
}

func (r RoutineNewParams) MarshalJSON() (data []byte, err error) {
	type shadow RoutineNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties ActionID, Position are required.
type RoutineNewParamsAction struct {
	ActionID        string          `json:"actionId" api:"required" format:"uuid"`
	Position        int64           `json:"position" api:"required"`
	ContinueOnError param.Opt[bool] `json:"continueOnError,omitzero"`
	// Stable identifier used by template resolution v2+ to address this step as
	// {{key.field}}. Omitted keys are derived from the step name whenever a flow is
	// created. For template resolution v3, replacing an existing flow's full action
	// tree requires every step to carry an explicit key — a missing key is rejected
	// there, not derived, so a name change can never silently move a step's key.
	Key               param.Opt[string]               `json:"key,omitzero"`
	NameOverride      param.Opt[string]               `json:"nameOverride,omitzero"`
	RecordingEnabled  param.Opt[bool]                 `json:"recordingEnabled,omitzero"`
	OverridesProperty RoutineNewParamsActionOverrides `json:"overrides,omitzero"`
	Children          []RoutineNewParamsActionChild   `json:"children,omitzero"`
	paramObj
}

func (r RoutineNewParamsAction) MarshalJSON() (data []byte, err error) {
	type shadow RoutineNewParamsAction
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineNewParamsAction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties ActionID, Position are required.
type RoutineNewParamsActionChild struct {
	ActionID        string          `json:"actionId" api:"required" format:"uuid"`
	Position        int64           `json:"position" api:"required"`
	ContinueOnError param.Opt[bool] `json:"continueOnError,omitzero"`
	// Stable identifier used by template resolution v2+ to address this step as
	// {{key.field}}. Omitted keys are derived from the step name whenever a flow is
	// created. For template resolution v3, replacing an existing flow's full action
	// tree requires every step to carry an explicit key — a missing key is rejected
	// there, not derived, so a name change can never silently move a step's key.
	Key               param.Opt[string]                    `json:"key,omitzero"`
	NameOverride      param.Opt[string]                    `json:"nameOverride,omitzero"`
	RecordingEnabled  param.Opt[bool]                      `json:"recordingEnabled,omitzero"`
	OverridesProperty RoutineNewParamsActionChildOverrides `json:"overrides,omitzero"`
	paramObj
}

func (r RoutineNewParamsActionChild) MarshalJSON() (data []byte, err error) {
	type shadow RoutineNewParamsActionChild
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineNewParamsActionChild) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineNewParamsActionChildOverrides struct {
	Params map[string]any `json:"params,omitzero"`
	paramObj
}

func (r RoutineNewParamsActionChildOverrides) MarshalJSON() (data []byte, err error) {
	type shadow RoutineNewParamsActionChildOverrides
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineNewParamsActionChildOverrides) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineNewParamsActionOverrides struct {
	Params map[string]any `json:"params,omitzero"`
	paramObj
}

func (r RoutineNewParamsActionOverrides) MarshalJSON() (data []byte, err error) {
	type shadow RoutineNewParamsActionOverrides
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineNewParamsActionOverrides) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineNewParamsCooldownScope string

const (
	RoutineNewParamsCooldownScopeFlow   RoutineNewParamsCooldownScope = "flow"
	RoutineNewParamsCooldownScopeDevice RoutineNewParamsCooldownScope = "device"
)

// The property Destination is required.
type RoutineNewParamsDelivery struct {
	// Any of "mobilerun", "one_drive", "google_drive".
	Destination string `json:"destination,omitzero" api:"required"`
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
	Folder      param.Opt[string]                 `json:"folder,omitzero"`
	Recording   RoutineNewParamsDeliveryRecording `json:"recording,omitzero"`
	Screenshots any                               `json:"screenshots,omitzero"`
	paramObj
}

func (r RoutineNewParamsDelivery) MarshalJSON() (data []byte, err error) {
	type shadow RoutineNewParamsDelivery
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineNewParamsDelivery) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[RoutineNewParamsDelivery](
		"destination", "mobilerun", "one_drive", "google_drive",
	)
}

// The property Filename is required.
type RoutineNewParamsDeliveryRecording struct {
	Filename string `json:"filename" api:"required"`
	paramObj
}

func (r RoutineNewParamsDeliveryRecording) MarshalJSON() (data []byte, err error) {
	type shadow RoutineNewParamsDeliveryRecording
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineNewParamsDeliveryRecording) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Defaults to final.
type RoutineNewParamsOwnerWake string

const (
	RoutineNewParamsOwnerWakeFinal RoutineNewParamsOwnerWake = "final"
	RoutineNewParamsOwnerWakeOff   RoutineNewParamsOwnerWake = "off"
)

// The property Mode is required.
type RoutineNewParamsRecordingPolicy struct {
	// Any of "off", "flow", "selected_steps".
	Mode string `json:"mode,omitzero" api:"required"`
	paramObj
}

func (r RoutineNewParamsRecordingPolicy) MarshalJSON() (data []byte, err error) {
	type shadow RoutineNewParamsRecordingPolicy
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineNewParamsRecordingPolicy) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[RoutineNewParamsRecordingPolicy](
		"mode", "off", "flow", "selected_steps",
	)
}

// Trigger created together with the flow in one transaction. Send either
// `triggerId` or `trigger`.
//
// The properties Activation, Name are required.
type RoutineNewParamsTrigger struct {
	// Any of "event", "schedule", "custom".
	Activation  string                            `json:"activation,omitzero" api:"required"`
	Name        string                            `json:"name" api:"required"`
	Description param.Opt[string]                 `json:"description,omitzero"`
	EventType   param.Opt[string]                 `json:"eventType,omitzero"`
	Timezone    param.Opt[string]                 `json:"timezone,omitzero"`
	Conditions  RoutineNewParamsTriggerConditions `json:"conditions,omitzero"`
	// Optional JSON Schema for validating payloads for custom or schedule triggers
	CustomPayloadSchema map[string]any `json:"customPayloadSchema,omitzero"`
	// Stored input values for schedule triggers (maximum 1 MiB of JSON). Requires
	// customPayloadSchema; available as event.payload on every run.
	Payload      map[string]any                      `json:"payload,omitzero"`
	ScheduleRule RoutineNewParamsTriggerScheduleRule `json:"scheduleRule,omitzero"`
	paramObj
}

func (r RoutineNewParamsTrigger) MarshalJSON() (data []byte, err error) {
	type shadow RoutineNewParamsTrigger
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineNewParamsTrigger) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[RoutineNewParamsTrigger](
		"activation", "event", "schedule", "custom",
	)
}

type RoutineNewParamsTriggerConditions struct {
	All []any `json:"all,omitzero"`
	Any []any `json:"any,omitzero"`
	paramObj
}

func (r RoutineNewParamsTriggerConditions) MarshalJSON() (data []byte, err error) {
	type shadow RoutineNewParamsTriggerConditions
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineNewParamsTriggerConditions) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property Type is required.
type RoutineNewParamsTriggerScheduleRule struct {
	// Any of "once", "cron", "recurring".
	Type string `json:"type,omitzero" api:"required"`
	// ISO 8601 datetime (for type=once)
	DateTime param.Opt[string] `json:"dateTime,omitzero"`
	// Cron expression (for type=cron)
	Expression param.Opt[string] `json:"expression,omitzero"`
	// RRULE string (for type=recurring)
	Rrule param.Opt[string] `json:"rrule,omitzero"`
	// Optional per-occurrence random window around the nominal schedule time
	Jitter RoutineNewParamsTriggerScheduleRuleJitter `json:"jitter,omitzero"`
	paramObj
}

func (r RoutineNewParamsTriggerScheduleRule) MarshalJSON() (data []byte, err error) {
	type shadow RoutineNewParamsTriggerScheduleRule
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineNewParamsTriggerScheduleRule) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[RoutineNewParamsTriggerScheduleRule](
		"type", "once", "cron", "recurring",
	)
}

// Optional per-occurrence random window around the nominal schedule time
type RoutineNewParamsTriggerScheduleRuleJitter struct {
	AfterMinutes  param.Opt[int64] `json:"afterMinutes,omitzero"`
	BeforeMinutes param.Opt[int64] `json:"beforeMinutes,omitzero"`
	paramObj
}

func (r RoutineNewParamsTriggerScheduleRuleJitter) MarshalJSON() (data []byte, err error) {
	type shadow RoutineNewParamsTriggerScheduleRuleJitter
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineNewParamsTriggerScheduleRuleJitter) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineUpdateParams struct {
	CooldownSeconds         param.Opt[int64]  `json:"cooldownSeconds,omitzero"`
	NotifyWebhookID         param.Opt[string] `json:"notifyWebhookId,omitzero" format:"uuid"`
	Description             param.Opt[string] `json:"description,omitzero"`
	Enabled                 param.Opt[bool]   `json:"enabled,omitzero"`
	HealthMonitoringEnabled param.Opt[bool]   `json:"healthMonitoringEnabled,omitzero"`
	Name                    param.Opt[string] `json:"name,omitzero"`
	NotifyOnFailure         param.Opt[bool]   `json:"notifyOnFailure,omitzero"`
	NotifyOnSuccess         param.Opt[bool]   `json:"notifyOnSuccess,omitzero"`
	// Deprecated compatibility field. true maps to recordingPolicy.mode="flow"; false
	// maps to "off".
	RecordingEnabled       param.Opt[bool]             `json:"recordingEnabled,omitzero"`
	SaveSandboxLogs        param.Opt[bool]             `json:"saveSandboxLogs,omitzero"`
	SelfHealingEnabled     param.Opt[bool]             `json:"selfHealingEnabled,omitzero"`
	SelfHealingMaxAttempts param.Opt[int64]            `json:"selfHealingMaxAttempts,omitzero"`
	TriggerID              param.Opt[string]           `json:"triggerId,omitzero" format:"uuid"`
	Delivery               RoutineUpdateParamsDelivery `json:"delivery,omitzero"`
	// Replaces the whole step list in the same transaction (same rules as PUT
	// /flows/{flowId}/actions). Omit to leave the steps untouched.
	Actions []RoutineUpdateParamsAction `json:"actions,omitzero"`
	// Any of "flow", "device".
	CooldownScope RoutineUpdateParamsCooldownScope `json:"cooldownScope,omitzero"`
	DeviceIDs     []string                         `json:"deviceIds,omitzero" format:"uuid"`
	// Set the visible agent lifecycle. Archive remains available only through DELETE.
	//
	// Any of "enabled", "disabled".
	LifecycleStatus RoutineUpdateParamsLifecycleStatus `json:"lifecycleStatus,omitzero"`
	// Defaults to final.
	//
	// Any of "final", "off".
	OwnerWake       RoutineUpdateParamsOwnerWake       `json:"ownerWake,omitzero"`
	RecordingPolicy RoutineUpdateParamsRecordingPolicy `json:"recordingPolicy,omitzero"`
	// Trigger edits applied in the same transaction as the flow fields and `actions`.
	// Same rules as PATCH /triggers/{triggerId}. A trigger shared with another routine
	// is copied for this routine first. Mutually exclusive with `triggerId`.
	Trigger RoutineUpdateParamsTrigger `json:"trigger,omitzero"`
	paramObj
}

func (r RoutineUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow RoutineUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties ActionID, Position are required.
type RoutineUpdateParamsAction struct {
	ActionID        string          `json:"actionId" api:"required" format:"uuid"`
	Position        int64           `json:"position" api:"required"`
	ContinueOnError param.Opt[bool] `json:"continueOnError,omitzero"`
	// Stable identifier used by template resolution v2+ to address this step as
	// {{key.field}}. Omitted keys are derived from the step name whenever a flow is
	// created. For template resolution v3, replacing an existing flow's full action
	// tree requires every step to carry an explicit key — a missing key is rejected
	// there, not derived, so a name change can never silently move a step's key.
	Key               param.Opt[string]                  `json:"key,omitzero"`
	NameOverride      param.Opt[string]                  `json:"nameOverride,omitzero"`
	RecordingEnabled  param.Opt[bool]                    `json:"recordingEnabled,omitzero"`
	OverridesProperty RoutineUpdateParamsActionOverrides `json:"overrides,omitzero"`
	Children          []RoutineUpdateParamsActionChild   `json:"children,omitzero"`
	paramObj
}

func (r RoutineUpdateParamsAction) MarshalJSON() (data []byte, err error) {
	type shadow RoutineUpdateParamsAction
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineUpdateParamsAction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties ActionID, Position are required.
type RoutineUpdateParamsActionChild struct {
	ActionID        string          `json:"actionId" api:"required" format:"uuid"`
	Position        int64           `json:"position" api:"required"`
	ContinueOnError param.Opt[bool] `json:"continueOnError,omitzero"`
	// Stable identifier used by template resolution v2+ to address this step as
	// {{key.field}}. Omitted keys are derived from the step name whenever a flow is
	// created. For template resolution v3, replacing an existing flow's full action
	// tree requires every step to carry an explicit key — a missing key is rejected
	// there, not derived, so a name change can never silently move a step's key.
	Key               param.Opt[string]                       `json:"key,omitzero"`
	NameOverride      param.Opt[string]                       `json:"nameOverride,omitzero"`
	RecordingEnabled  param.Opt[bool]                         `json:"recordingEnabled,omitzero"`
	OverridesProperty RoutineUpdateParamsActionChildOverrides `json:"overrides,omitzero"`
	paramObj
}

func (r RoutineUpdateParamsActionChild) MarshalJSON() (data []byte, err error) {
	type shadow RoutineUpdateParamsActionChild
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineUpdateParamsActionChild) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineUpdateParamsActionChildOverrides struct {
	Params map[string]any `json:"params,omitzero"`
	paramObj
}

func (r RoutineUpdateParamsActionChildOverrides) MarshalJSON() (data []byte, err error) {
	type shadow RoutineUpdateParamsActionChildOverrides
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineUpdateParamsActionChildOverrides) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineUpdateParamsActionOverrides struct {
	Params map[string]any `json:"params,omitzero"`
	paramObj
}

func (r RoutineUpdateParamsActionOverrides) MarshalJSON() (data []byte, err error) {
	type shadow RoutineUpdateParamsActionOverrides
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineUpdateParamsActionOverrides) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineUpdateParamsCooldownScope string

const (
	RoutineUpdateParamsCooldownScopeFlow   RoutineUpdateParamsCooldownScope = "flow"
	RoutineUpdateParamsCooldownScopeDevice RoutineUpdateParamsCooldownScope = "device"
)

// The property Destination is required.
type RoutineUpdateParamsDelivery struct {
	// Any of "mobilerun", "one_drive", "google_drive".
	Destination string `json:"destination,omitzero" api:"required"`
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
	Folder      param.Opt[string]                    `json:"folder,omitzero"`
	Recording   RoutineUpdateParamsDeliveryRecording `json:"recording,omitzero"`
	Screenshots any                                  `json:"screenshots,omitzero"`
	paramObj
}

func (r RoutineUpdateParamsDelivery) MarshalJSON() (data []byte, err error) {
	type shadow RoutineUpdateParamsDelivery
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineUpdateParamsDelivery) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[RoutineUpdateParamsDelivery](
		"destination", "mobilerun", "one_drive", "google_drive",
	)
}

// The property Filename is required.
type RoutineUpdateParamsDeliveryRecording struct {
	Filename string `json:"filename" api:"required"`
	paramObj
}

func (r RoutineUpdateParamsDeliveryRecording) MarshalJSON() (data []byte, err error) {
	type shadow RoutineUpdateParamsDeliveryRecording
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineUpdateParamsDeliveryRecording) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Set the visible agent lifecycle. Archive remains available only through DELETE.
type RoutineUpdateParamsLifecycleStatus string

const (
	RoutineUpdateParamsLifecycleStatusEnabled  RoutineUpdateParamsLifecycleStatus = "enabled"
	RoutineUpdateParamsLifecycleStatusDisabled RoutineUpdateParamsLifecycleStatus = "disabled"
)

// Defaults to final.
type RoutineUpdateParamsOwnerWake string

const (
	RoutineUpdateParamsOwnerWakeFinal RoutineUpdateParamsOwnerWake = "final"
	RoutineUpdateParamsOwnerWakeOff   RoutineUpdateParamsOwnerWake = "off"
)

// The property Mode is required.
type RoutineUpdateParamsRecordingPolicy struct {
	// Any of "off", "flow", "selected_steps".
	Mode string `json:"mode,omitzero" api:"required"`
	paramObj
}

func (r RoutineUpdateParamsRecordingPolicy) MarshalJSON() (data []byte, err error) {
	type shadow RoutineUpdateParamsRecordingPolicy
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineUpdateParamsRecordingPolicy) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[RoutineUpdateParamsRecordingPolicy](
		"mode", "off", "flow", "selected_steps",
	)
}

// Trigger edits applied in the same transaction as the flow fields and `actions`.
// Same rules as PATCH /triggers/{triggerId}. A trigger shared with another routine
// is copied for this routine first. Mutually exclusive with `triggerId`.
type RoutineUpdateParamsTrigger struct {
	Timezone    param.Opt[string]                    `json:"timezone,omitzero"`
	Description param.Opt[string]                    `json:"description,omitzero"`
	EventType   param.Opt[string]                    `json:"eventType,omitzero"`
	Name        param.Opt[string]                    `json:"name,omitzero"`
	Conditions  RoutineUpdateParamsTriggerConditions `json:"conditions,omitzero"`
	// Optional JSON Schema for validating payloads for custom or schedule triggers
	CustomPayloadSchema map[string]any `json:"customPayloadSchema,omitzero"`
	// Stored schedule input values (maximum 1 MiB of JSON); null clears them. Requires
	// customPayloadSchema.
	Payload      map[string]any                         `json:"payload,omitzero"`
	ScheduleRule RoutineUpdateParamsTriggerScheduleRule `json:"scheduleRule,omitzero"`
	// Any of "event", "schedule", "custom".
	Activation string `json:"activation,omitzero"`
	paramObj
}

func (r RoutineUpdateParamsTrigger) MarshalJSON() (data []byte, err error) {
	type shadow RoutineUpdateParamsTrigger
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineUpdateParamsTrigger) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[RoutineUpdateParamsTrigger](
		"activation", "event", "schedule", "custom",
	)
}

type RoutineUpdateParamsTriggerConditions struct {
	All []any `json:"all,omitzero"`
	Any []any `json:"any,omitzero"`
	paramObj
}

func (r RoutineUpdateParamsTriggerConditions) MarshalJSON() (data []byte, err error) {
	type shadow RoutineUpdateParamsTriggerConditions
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineUpdateParamsTriggerConditions) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property Type is required.
type RoutineUpdateParamsTriggerScheduleRule struct {
	// Any of "once", "cron", "recurring".
	Type string `json:"type,omitzero" api:"required"`
	// ISO 8601 datetime (for type=once)
	DateTime param.Opt[string] `json:"dateTime,omitzero"`
	// Cron expression (for type=cron)
	Expression param.Opt[string] `json:"expression,omitzero"`
	// RRULE string (for type=recurring)
	Rrule param.Opt[string] `json:"rrule,omitzero"`
	// Optional per-occurrence random window around the nominal schedule time
	Jitter RoutineUpdateParamsTriggerScheduleRuleJitter `json:"jitter,omitzero"`
	paramObj
}

func (r RoutineUpdateParamsTriggerScheduleRule) MarshalJSON() (data []byte, err error) {
	type shadow RoutineUpdateParamsTriggerScheduleRule
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineUpdateParamsTriggerScheduleRule) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[RoutineUpdateParamsTriggerScheduleRule](
		"type", "once", "cron", "recurring",
	)
}

// Optional per-occurrence random window around the nominal schedule time
type RoutineUpdateParamsTriggerScheduleRuleJitter struct {
	AfterMinutes  param.Opt[int64] `json:"afterMinutes,omitzero"`
	BeforeMinutes param.Opt[int64] `json:"beforeMinutes,omitzero"`
	paramObj
}

func (r RoutineUpdateParamsTriggerScheduleRuleJitter) MarshalJSON() (data []byte, err error) {
	type shadow RoutineUpdateParamsTriggerScheduleRuleJitter
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineUpdateParamsTriggerScheduleRuleJitter) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineListParams struct {
	CreatedBy param.Opt[string] `query:"createdBy,omitzero" format:"uuid" json:"-"`
	Page      param.Opt[int64]  `query:"page,omitzero" json:"-"`
	PageSize  param.Opt[int64]  `query:"pageSize,omitzero" json:"-"`
	Search    param.Opt[string] `query:"search,omitzero" json:"-"`
	TriggerID param.Opt[string] `query:"triggerId,omitzero" format:"uuid" json:"-"`
	// Only include flows in these agent buckets (agent UUIDs or unassigned).
	// Comma-separated, at most 100.
	AgentID []string `query:"agentId,omitzero" json:"-"`
	// Only include flows with this enabled state.
	//
	// Any of "true", "false".
	Enabled RoutineListParamsEnabled `query:"enabled,omitzero" json:"-"`
	// Only include flows created by you.
	//
	// Any of "true", "false".
	Mine RoutineListParamsMine `query:"mine,omitzero" json:"-"`
	// Any of "name", "createdAt", "updatedAt".
	OrderBy RoutineListParamsOrderBy `query:"orderBy,omitzero" json:"-"`
	// Any of "asc", "desc".
	OrderByDirection RoutineListParamsOrderByDirection `query:"orderByDirection,omitzero" json:"-"`
	// Any of "healthy", "failing", "blocked".
	Status []string `query:"status,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [RoutineListParams]'s query parameters as `url.Values`.
func (r RoutineListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Only include flows with this enabled state.
type RoutineListParamsEnabled string

const (
	RoutineListParamsEnabledTrue  RoutineListParamsEnabled = "true"
	RoutineListParamsEnabledFalse RoutineListParamsEnabled = "false"
)

// Only include flows created by you.
type RoutineListParamsMine string

const (
	RoutineListParamsMineTrue  RoutineListParamsMine = "true"
	RoutineListParamsMineFalse RoutineListParamsMine = "false"
)

type RoutineListParamsOrderBy string

const (
	RoutineListParamsOrderByName      RoutineListParamsOrderBy = "name"
	RoutineListParamsOrderByCreatedAt RoutineListParamsOrderBy = "createdAt"
	RoutineListParamsOrderByUpdatedAt RoutineListParamsOrderBy = "updatedAt"
)

type RoutineListParamsOrderByDirection string

const (
	RoutineListParamsOrderByDirectionAsc  RoutineListParamsOrderByDirection = "asc"
	RoutineListParamsOrderByDirectionDesc RoutineListParamsOrderByDirection = "desc"
)

type RoutineActivateParams struct {
	VerificationExecutionID string `json:"verificationExecutionId" api:"required" format:"uuid"`
	paramObj
}

func (r RoutineActivateParams) MarshalJSON() (data []byte, err error) {
	type shadow RoutineActivateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineActivateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineCapacityParams struct {
	// Agent bucket UUID or unassigned. Omit on list to include every bucket; omit on
	// capacity for unassigned.
	AgentID RoutineCapacityParamsAgentID `query:"agentId,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [RoutineCapacityParams]'s query parameters as `url.Values`.
func (r RoutineCapacityParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Agent bucket UUID or unassigned. Omit on list to include every bucket; omit on
// capacity for unassigned.
type RoutineCapacityParamsAgentID string

const (
	RoutineCapacityParamsAgentIDUnassigned RoutineCapacityParamsAgentID = "unassigned"
)

type RoutineCloneParams struct {
	Name      param.Opt[string] `json:"name,omitzero"`
	DeviceIDs []string          `json:"deviceIds,omitzero" format:"uuid"`
	paramObj
}

func (r RoutineCloneParams) MarshalJSON() (data []byte, err error) {
	type shadow RoutineCloneParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineCloneParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineDryRunParams struct {
	Payload map[string]any `json:"payload,omitzero"`
	paramObj
}

func (r RoutineDryRunParams) MarshalJSON() (data []byte, err error) {
	type shadow RoutineDryRunParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineDryRunParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineRunParams struct {
	// Record and keep this run's scripts.run screenshots
	// (device.screenshot(save=True)) even without flow delivery. Used for a one-off
	// proof run.
	CaptureScreenshots param.Opt[bool] `json:"captureScreenshots,omitzero"`
	// For schedule flows, payload fields override stored inputs for this run only.
	// Other stored fields are kept.
	Payload map[string]any `json:"payload,omitzero"`
	paramObj
}

func (r RoutineRunParams) MarshalJSON() (data []byte, err error) {
	type shadow RoutineRunParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineRunParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineTemplateContextParams struct {
	TemplateResolutionVersion param.Opt[int64] `query:"templateResolutionVersion,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [RoutineTemplateContextParams]'s query parameters as
// `url.Values`.
func (r RoutineTemplateContextParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type RoutineValidateParams struct {

	//
	// Request body variants
	//

	// This field is a request body variant, only one variant field can be set.
	OfObject *RoutineValidateParamsBodyObject `json:",inline"`
	// This field is a request body variant, only one variant field can be set.
	OfRoutineValidatesBodyObject2 *RoutineValidateParamsBodyObject2 `json:",inline"`

	paramObj
}

func (u RoutineValidateParams) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfObject, u.OfRoutineValidatesBodyObject2)
}
func (r *RoutineValidateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Actions, Name are required.
type RoutineValidateParamsBodyObject struct {
	Actions                 []RoutineValidateParamsBodyObjectActionUnion `json:"actions,omitzero" api:"required"`
	Name                    string                                       `json:"name" api:"required"`
	CooldownSeconds         param.Opt[int64]                             `json:"cooldownSeconds,omitzero"`
	NotifyWebhookID         param.Opt[string]                            `json:"notifyWebhookId,omitzero" format:"uuid"`
	Description             param.Opt[string]                            `json:"description,omitzero"`
	Enabled                 param.Opt[bool]                              `json:"enabled,omitzero"`
	HealthMonitoringEnabled param.Opt[bool]                              `json:"healthMonitoringEnabled,omitzero"`
	NotifyOnFailure         param.Opt[bool]                              `json:"notifyOnFailure,omitzero"`
	NotifyOnSuccess         param.Opt[bool]                              `json:"notifyOnSuccess,omitzero"`
	RecordingEnabled        param.Opt[bool]                              `json:"recordingEnabled,omitzero"`
	SaveSandboxLogs         param.Opt[bool]                              `json:"saveSandboxLogs,omitzero"`
	SelfHealingEnabled      param.Opt[bool]                              `json:"selfHealingEnabled,omitzero"`
	SelfHealingMaxAttempts  param.Opt[int64]                             `json:"selfHealingMaxAttempts,omitzero"`
	TriggerID               param.Opt[string]                            `json:"triggerId,omitzero" format:"uuid"`
	// Any of "flow", "device".
	CooldownScope string                                  `json:"cooldownScope,omitzero"`
	Delivery      RoutineValidateParamsBodyObjectDelivery `json:"delivery,omitzero"`
	DeviceIDs     []string                                `json:"deviceIds,omitzero" format:"uuid"`
	// Defaults to final.
	//
	// Any of "final", "off".
	OwnerWake       string                                         `json:"ownerWake,omitzero"`
	RecordingPolicy RoutineValidateParamsBodyObjectRecordingPolicy `json:"recordingPolicy,omitzero"`
	paramObj
}

func (r RoutineValidateParamsBodyObject) MarshalJSON() (data []byte, err error) {
	type shadow RoutineValidateParamsBodyObject
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineValidateParamsBodyObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[RoutineValidateParamsBodyObject](
		"cooldownScope", "flow", "device",
	)
	apijson.RegisterFieldValidator[RoutineValidateParamsBodyObject](
		"ownerWake", "final", "off",
	)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type RoutineValidateParamsBodyObjectActionUnion struct {
	OfRoutineValidatesBodyObjectActionFlowActionInput      *RoutineValidateParamsBodyObjectActionFlowActionInput      `json:",omitzero,inline"`
	OfRoutineValidatesBodyObjectActionFlowDraftActionInput *RoutineValidateParamsBodyObjectActionFlowDraftActionInput `json:",omitzero,inline"`
	paramUnion
}

func (u RoutineValidateParamsBodyObjectActionUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfRoutineValidatesBodyObjectActionFlowActionInput, u.OfRoutineValidatesBodyObjectActionFlowDraftActionInput)
}
func (u *RoutineValidateParamsBodyObjectActionUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// The properties ActionID, Position are required.
type RoutineValidateParamsBodyObjectActionFlowActionInput struct {
	ActionID        string          `json:"actionId" api:"required" format:"uuid"`
	Position        int64           `json:"position" api:"required"`
	ContinueOnError param.Opt[bool] `json:"continueOnError,omitzero"`
	// Stable identifier used by template resolution v2+ to address this step as
	// {{key.field}}. Omitted keys are derived from the step name whenever a flow is
	// created. For template resolution v3, replacing an existing flow's full action
	// tree requires every step to carry an explicit key — a missing key is rejected
	// there, not derived, so a name change can never silently move a step's key.
	Key               param.Opt[string]                                             `json:"key,omitzero"`
	NameOverride      param.Opt[string]                                             `json:"nameOverride,omitzero"`
	RecordingEnabled  param.Opt[bool]                                               `json:"recordingEnabled,omitzero"`
	OverridesProperty RoutineValidateParamsBodyObjectActionFlowActionInputOverrides `json:"overrides,omitzero"`
	Children          []RoutineValidateParamsBodyObjectActionFlowActionInputChild   `json:"children,omitzero"`
	paramObj
}

func (r RoutineValidateParamsBodyObjectActionFlowActionInput) MarshalJSON() (data []byte, err error) {
	type shadow RoutineValidateParamsBodyObjectActionFlowActionInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineValidateParamsBodyObjectActionFlowActionInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties ActionID, Position are required.
type RoutineValidateParamsBodyObjectActionFlowActionInputChild struct {
	ActionID        string          `json:"actionId" api:"required" format:"uuid"`
	Position        int64           `json:"position" api:"required"`
	ContinueOnError param.Opt[bool] `json:"continueOnError,omitzero"`
	// Stable identifier used by template resolution v2+ to address this step as
	// {{key.field}}. Omitted keys are derived from the step name whenever a flow is
	// created. For template resolution v3, replacing an existing flow's full action
	// tree requires every step to carry an explicit key — a missing key is rejected
	// there, not derived, so a name change can never silently move a step's key.
	Key               param.Opt[string]                                                  `json:"key,omitzero"`
	NameOverride      param.Opt[string]                                                  `json:"nameOverride,omitzero"`
	RecordingEnabled  param.Opt[bool]                                                    `json:"recordingEnabled,omitzero"`
	OverridesProperty RoutineValidateParamsBodyObjectActionFlowActionInputChildOverrides `json:"overrides,omitzero"`
	paramObj
}

func (r RoutineValidateParamsBodyObjectActionFlowActionInputChild) MarshalJSON() (data []byte, err error) {
	type shadow RoutineValidateParamsBodyObjectActionFlowActionInputChild
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineValidateParamsBodyObjectActionFlowActionInputChild) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineValidateParamsBodyObjectActionFlowActionInputChildOverrides struct {
	Params map[string]any `json:"params,omitzero"`
	paramObj
}

func (r RoutineValidateParamsBodyObjectActionFlowActionInputChildOverrides) MarshalJSON() (data []byte, err error) {
	type shadow RoutineValidateParamsBodyObjectActionFlowActionInputChildOverrides
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineValidateParamsBodyObjectActionFlowActionInputChildOverrides) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineValidateParamsBodyObjectActionFlowActionInputOverrides struct {
	Params map[string]any `json:"params,omitzero"`
	paramObj
}

func (r RoutineValidateParamsBodyObjectActionFlowActionInputOverrides) MarshalJSON() (data []byte, err error) {
	type shadow RoutineValidateParamsBodyObjectActionFlowActionInputOverrides
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineValidateParamsBodyObjectActionFlowActionInputOverrides) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Draft, Position are required.
type RoutineValidateParamsBodyObjectActionFlowDraftActionInput struct {
	Draft           RoutineValidateParamsBodyObjectActionFlowDraftActionInputDraft `json:"draft,omitzero" api:"required"`
	Position        int64                                                          `json:"position" api:"required"`
	ContinueOnError param.Opt[bool]                                                `json:"continueOnError,omitzero"`
	// Stable identifier used by template resolution v2+ to address this step as
	// {{key.field}}. Omitted keys are derived from the step name whenever a flow is
	// created. For template resolution v3, replacing an existing flow's full action
	// tree requires every step to carry an explicit key — a missing key is rejected
	// there, not derived, so a name change can never silently move a step's key.
	Key               param.Opt[string]                                                  `json:"key,omitzero"`
	NameOverride      param.Opt[string]                                                  `json:"nameOverride,omitzero"`
	RecordingEnabled  param.Opt[bool]                                                    `json:"recordingEnabled,omitzero"`
	OverridesProperty RoutineValidateParamsBodyObjectActionFlowDraftActionInputOverrides `json:"overrides,omitzero"`
	paramObj
}

func (r RoutineValidateParamsBodyObjectActionFlowDraftActionInput) MarshalJSON() (data []byte, err error) {
	type shadow RoutineValidateParamsBodyObjectActionFlowDraftActionInput
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineValidateParamsBodyObjectActionFlowDraftActionInput) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Method, Name, Service are required.
type RoutineValidateParamsBodyObjectActionFlowDraftActionInputDraft struct {
	Method  string         `json:"method" api:"required"`
	Name    string         `json:"name" api:"required"`
	Service string         `json:"service" api:"required"`
	Params  map[string]any `json:"params,omitzero"`
	paramObj
}

func (r RoutineValidateParamsBodyObjectActionFlowDraftActionInputDraft) MarshalJSON() (data []byte, err error) {
	type shadow RoutineValidateParamsBodyObjectActionFlowDraftActionInputDraft
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineValidateParamsBodyObjectActionFlowDraftActionInputDraft) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineValidateParamsBodyObjectActionFlowDraftActionInputOverrides struct {
	Params map[string]any `json:"params,omitzero"`
	paramObj
}

func (r RoutineValidateParamsBodyObjectActionFlowDraftActionInputOverrides) MarshalJSON() (data []byte, err error) {
	type shadow RoutineValidateParamsBodyObjectActionFlowDraftActionInputOverrides
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineValidateParamsBodyObjectActionFlowDraftActionInputOverrides) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property Destination is required.
type RoutineValidateParamsBodyObjectDelivery struct {
	// Any of "mobilerun", "one_drive", "google_drive".
	Destination string `json:"destination,omitzero" api:"required"`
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
	Folder      param.Opt[string]                                `json:"folder,omitzero"`
	Recording   RoutineValidateParamsBodyObjectDeliveryRecording `json:"recording,omitzero"`
	Screenshots any                                              `json:"screenshots,omitzero"`
	paramObj
}

func (r RoutineValidateParamsBodyObjectDelivery) MarshalJSON() (data []byte, err error) {
	type shadow RoutineValidateParamsBodyObjectDelivery
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineValidateParamsBodyObjectDelivery) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[RoutineValidateParamsBodyObjectDelivery](
		"destination", "mobilerun", "one_drive", "google_drive",
	)
}

// The property Filename is required.
type RoutineValidateParamsBodyObjectDeliveryRecording struct {
	Filename string `json:"filename" api:"required"`
	paramObj
}

func (r RoutineValidateParamsBodyObjectDeliveryRecording) MarshalJSON() (data []byte, err error) {
	type shadow RoutineValidateParamsBodyObjectDeliveryRecording
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineValidateParamsBodyObjectDeliveryRecording) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property Mode is required.
type RoutineValidateParamsBodyObjectRecordingPolicy struct {
	// Any of "off", "flow", "selected_steps".
	Mode string `json:"mode,omitzero" api:"required"`
	paramObj
}

func (r RoutineValidateParamsBodyObjectRecordingPolicy) MarshalJSON() (data []byte, err error) {
	type shadow RoutineValidateParamsBodyObjectRecordingPolicy
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineValidateParamsBodyObjectRecordingPolicy) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[RoutineValidateParamsBodyObjectRecordingPolicy](
		"mode", "off", "flow", "selected_steps",
	)
}

// The property Draft is required.
type RoutineValidateParamsBodyObject2 struct {
	Draft    RoutineValidateParamsBodyObject2Draft    `json:"draft,omitzero" api:"required"`
	AgentID  param.Opt[string]                        `json:"agentId,omitzero" format:"uuid"`
	Contract RoutineValidateParamsBodyObject2Contract `json:"contract,omitzero"`
	Verify   RoutineValidateParamsBodyObject2Verify   `json:"verify,omitzero"`
	paramObj
}

func (r RoutineValidateParamsBodyObject2) MarshalJSON() (data []byte, err error) {
	type shadow RoutineValidateParamsBodyObject2
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineValidateParamsBodyObject2) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Actions, Flow, Trigger are required.
type RoutineValidateParamsBodyObject2Draft struct {
	Actions []RoutineValidateParamsBodyObject2DraftAction `json:"actions,omitzero" api:"required"`
	Flow    RoutineValidateParamsBodyObject2DraftFlow     `json:"flow,omitzero" api:"required"`
	Trigger map[string]any                                `json:"trigger,omitzero" api:"required"`
	paramObj
}

func (r RoutineValidateParamsBodyObject2Draft) MarshalJSON() (data []byte, err error) {
	type shadow RoutineValidateParamsBodyObject2Draft
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineValidateParamsBodyObject2Draft) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties CatalogEntryID, Name, Position, Role are required.
type RoutineValidateParamsBodyObject2DraftAction struct {
	CatalogEntryID string            `json:"catalogEntryId" api:"required" format:"uuid"`
	Name           string            `json:"name" api:"required"`
	Position       int64             `json:"position" api:"required"`
	Role           string            `json:"role" api:"required"`
	Description    param.Opt[string] `json:"description,omitzero"`
	Params         map[string]any    `json:"params,omitzero"`
	paramObj
}

func (r RoutineValidateParamsBodyObject2DraftAction) MarshalJSON() (data []byte, err error) {
	type shadow RoutineValidateParamsBodyObject2DraftAction
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineValidateParamsBodyObject2DraftAction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineValidateParamsBodyObject2DraftFlow struct {
	CooldownSeconds         param.Opt[int64]  `json:"cooldownSeconds,omitzero"`
	Description             param.Opt[string] `json:"description,omitzero"`
	HealthMonitoringEnabled param.Opt[bool]   `json:"healthMonitoringEnabled,omitzero"`
	Name                    param.Opt[string] `json:"name,omitzero"`
	SelfHealingEnabled      param.Opt[bool]   `json:"selfHealingEnabled,omitzero"`
	SelfHealingMaxAttempts  param.Opt[int64]  `json:"selfHealingMaxAttempts,omitzero"`
	// Any of "flow", "device".
	CooldownScope string                                            `json:"cooldownScope,omitzero"`
	Delivery      RoutineValidateParamsBodyObject2DraftFlowDelivery `json:"delivery,omitzero"`
	DeviceIDs     []string                                          `json:"deviceIds,omitzero" format:"uuid"`
	// Any of "device", "cloud".
	ExecutionMode   string                                                   `json:"executionMode,omitzero"`
	RecordingPolicy RoutineValidateParamsBodyObject2DraftFlowRecordingPolicy `json:"recordingPolicy,omitzero"`
	paramObj
}

func (r RoutineValidateParamsBodyObject2DraftFlow) MarshalJSON() (data []byte, err error) {
	type shadow RoutineValidateParamsBodyObject2DraftFlow
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineValidateParamsBodyObject2DraftFlow) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[RoutineValidateParamsBodyObject2DraftFlow](
		"cooldownScope", "flow", "device",
	)
	apijson.RegisterFieldValidator[RoutineValidateParamsBodyObject2DraftFlow](
		"executionMode", "device", "cloud",
	)
}

// The property Destination is required.
type RoutineValidateParamsBodyObject2DraftFlowDelivery struct {
	// Any of "mobilerun", "one_drive", "google_drive".
	Destination string `json:"destination,omitzero" api:"required"`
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
	Folder      param.Opt[string]                                          `json:"folder,omitzero"`
	Recording   RoutineValidateParamsBodyObject2DraftFlowDeliveryRecording `json:"recording,omitzero"`
	Screenshots any                                                        `json:"screenshots,omitzero"`
	paramObj
}

func (r RoutineValidateParamsBodyObject2DraftFlowDelivery) MarshalJSON() (data []byte, err error) {
	type shadow RoutineValidateParamsBodyObject2DraftFlowDelivery
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineValidateParamsBodyObject2DraftFlowDelivery) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[RoutineValidateParamsBodyObject2DraftFlowDelivery](
		"destination", "mobilerun", "one_drive", "google_drive",
	)
}

// The property Filename is required.
type RoutineValidateParamsBodyObject2DraftFlowDeliveryRecording struct {
	Filename string `json:"filename" api:"required"`
	paramObj
}

func (r RoutineValidateParamsBodyObject2DraftFlowDeliveryRecording) MarshalJSON() (data []byte, err error) {
	type shadow RoutineValidateParamsBodyObject2DraftFlowDeliveryRecording
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineValidateParamsBodyObject2DraftFlowDeliveryRecording) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property Mode is required.
type RoutineValidateParamsBodyObject2DraftFlowRecordingPolicy struct {
	// Any of "off", "flow", "selected_steps".
	Mode string `json:"mode,omitzero" api:"required"`
	paramObj
}

func (r RoutineValidateParamsBodyObject2DraftFlowRecordingPolicy) MarshalJSON() (data []byte, err error) {
	type shadow RoutineValidateParamsBodyObject2DraftFlowRecordingPolicy
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineValidateParamsBodyObject2DraftFlowRecordingPolicy) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[RoutineValidateParamsBodyObject2DraftFlowRecordingPolicy](
		"mode", "off", "flow", "selected_steps",
	)
}

type RoutineValidateParamsBodyObject2Contract struct {
	// Ignored with agent_routine; derived from the action graph.
	IntegrationRole param.Opt[string] `json:"integrationRole,omitzero"`
	Slug            param.Opt[string] `json:"slug,omitzero"`
	// Ignored with agent_routine; derived from the action graph.
	UploadRole param.Opt[string] `json:"uploadRole,omitzero"`
	// Required without profile. Ignored with agent_routine; derived from
	// meta.sink.type.
	//
	// Any of "none", "file", "chat", "integration".
	Deliverable     string                                                  `json:"deliverable,omitzero"`
	ExecutionTarget RoutineValidateParamsBodyObject2ContractExecutionTarget `json:"executionTarget,omitzero"`
	Meta            RoutineValidateParamsBodyObject2ContractMeta            `json:"meta,omitzero"`
	// Ignored with agent_routine; derived from the action graph.
	ProducerRoles []string `json:"producerRoles,omitzero"`
	// For agent_routine, contract.meta owns trigger activation, eventType,
	// scheduleRule and timezone. Draft timing copies are deprecated and ignored;
	// deploy still checks the types of supplied copies, while public full-draft
	// trigger objects retain their existing loose structure. For agent_routine,
	// contract.meta.flow owns healthMonitoringEnabled, selfHealingEnabled,
	// selfHealingMaxAttempts and explicit recordingMode. Draft setting copies are
	// deprecated and ignored after type checking. When metadata omits recordingMode,
	// the draft recordingPolicy still applies (implicitly off when absent).
	//
	// Any of "agent_routine".
	Profile string `json:"profile,omitzero"`
	paramObj
}

func (r RoutineValidateParamsBodyObject2Contract) MarshalJSON() (data []byte, err error) {
	type shadow RoutineValidateParamsBodyObject2Contract
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineValidateParamsBodyObject2Contract) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[RoutineValidateParamsBodyObject2Contract](
		"deliverable", "none", "file", "chat", "integration",
	)
	apijson.RegisterFieldValidator[RoutineValidateParamsBodyObject2Contract](
		"profile", "agent_routine",
	)
}

// The properties APIKey, FunctionID, Kind, ManifestSha256, Sha256, Version are
// required.
type RoutineValidateParamsBodyObject2ContractExecutionTarget struct {
	APIKey     RoutineValidateParamsBodyObject2ContractExecutionTargetAPIKeyUnion `json:"apiKey,omitzero" api:"required"`
	FunctionID string                                                             `json:"functionId" api:"required" format:"uuid"`
	// Any of "function".
	Kind           string `json:"kind,omitzero" api:"required"`
	ManifestSha256 string `json:"manifestSha256" api:"required"`
	Sha256         string `json:"sha256" api:"required"`
	Version        int64  `json:"version" api:"required"`
	paramObj
}

func (r RoutineValidateParamsBodyObject2ContractExecutionTarget) MarshalJSON() (data []byte, err error) {
	type shadow RoutineValidateParamsBodyObject2ContractExecutionTarget
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineValidateParamsBodyObject2ContractExecutionTarget) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[RoutineValidateParamsBodyObject2ContractExecutionTarget](
		"kind", "function",
	)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type RoutineValidateParamsBodyObject2ContractExecutionTargetAPIKeyUnion struct {
	OfRoutineValidatesBodyObject2ContractExecutionTargetAPIKeyFull        *RoutineValidateParamsBodyObject2ContractExecutionTargetAPIKeyFull        `json:",omitzero,inline"`
	OfRoutineValidatesBodyObject2ContractExecutionTargetAPIKeyPermissions *RoutineValidateParamsBodyObject2ContractExecutionTargetAPIKeyPermissions `json:",omitzero,inline"`
	paramUnion
}

func (u RoutineValidateParamsBodyObject2ContractExecutionTargetAPIKeyUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfRoutineValidatesBodyObject2ContractExecutionTargetAPIKeyFull, u.OfRoutineValidatesBodyObject2ContractExecutionTargetAPIKeyPermissions)
}
func (u *RoutineValidateParamsBodyObject2ContractExecutionTargetAPIKeyUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// The property Full is required.
type RoutineValidateParamsBodyObject2ContractExecutionTargetAPIKeyFull struct {
	// Any of true.
	Full bool `json:"full,omitzero" api:"required"`
	paramObj
}

func (r RoutineValidateParamsBodyObject2ContractExecutionTargetAPIKeyFull) MarshalJSON() (data []byte, err error) {
	type shadow RoutineValidateParamsBodyObject2ContractExecutionTargetAPIKeyFull
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineValidateParamsBodyObject2ContractExecutionTargetAPIKeyFull) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[RoutineValidateParamsBodyObject2ContractExecutionTargetAPIKeyFull](
		"full", true,
	)
}

// The property Permissions is required.
type RoutineValidateParamsBodyObject2ContractExecutionTargetAPIKeyPermissions struct {
	Permissions map[string][]string `json:"permissions,omitzero" api:"required"`
	paramObj
}

func (r RoutineValidateParamsBodyObject2ContractExecutionTargetAPIKeyPermissions) MarshalJSON() (data []byte, err error) {
	type shadow RoutineValidateParamsBodyObject2ContractExecutionTargetAPIKeyPermissions
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineValidateParamsBodyObject2ContractExecutionTargetAPIKeyPermissions) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties Flow, Sink, Timezone, Trigger, Verification are required.
type RoutineValidateParamsBodyObject2ContractMeta struct {
	Timezone param.Opt[string]                                   `json:"timezone,omitzero" api:"required"`
	Flow     RoutineValidateParamsBodyObject2ContractMetaFlow    `json:"flow,omitzero" api:"required"`
	Sink     RoutineValidateParamsBodyObject2ContractMetaSink    `json:"sink,omitzero" api:"required"`
	Trigger  RoutineValidateParamsBodyObject2ContractMetaTrigger `json:"trigger,omitzero" api:"required"`
	// Any of "rules", "agent_review", "rules_then_review", "none".
	Verification   string                                                    `json:"verification,omitzero" api:"required"`
	OutputFilename param.Opt[string]                                         `json:"outputFilename,omitzero"`
	CloudActions   []RoutineValidateParamsBodyObject2ContractMetaCloudAction `json:"cloudActions,omitzero"`
	// Absent means version 1 (internal service.method names); version 2 signs public
	// step names. Signed records are never rewritten.
	//
	// Any of 1, 2.
	Version float64 `json:"version,omitzero"`
	paramObj
}

func (r RoutineValidateParamsBodyObject2ContractMeta) MarshalJSON() (data []byte, err error) {
	type shadow RoutineValidateParamsBodyObject2ContractMeta
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineValidateParamsBodyObject2ContractMeta) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[RoutineValidateParamsBodyObject2ContractMeta](
		"verification", "rules", "agent_review", "rules_then_review", "none",
	)
	apijson.RegisterFieldValidator[RoutineValidateParamsBodyObject2ContractMeta](
		"version", 1, 2,
	)
}

// The properties HealthMonitoringEnabled, SelfHealingEnabled,
// SelfHealingMaxAttempts are required.
type RoutineValidateParamsBodyObject2ContractMetaFlow struct {
	HealthMonitoringEnabled bool  `json:"healthMonitoringEnabled" api:"required"`
	SelfHealingEnabled      bool  `json:"selfHealingEnabled" api:"required"`
	SelfHealingMaxAttempts  int64 `json:"selfHealingMaxAttempts" api:"required"`
	// Any of "off", "flow", "selected_steps".
	RecordingMode string `json:"recordingMode,omitzero"`
	// Any of "none", "message", "wake".
	ResultDelivery string `json:"resultDelivery,omitzero"`
	paramObj
}

func (r RoutineValidateParamsBodyObject2ContractMetaFlow) MarshalJSON() (data []byte, err error) {
	type shadow RoutineValidateParamsBodyObject2ContractMetaFlow
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineValidateParamsBodyObject2ContractMetaFlow) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[RoutineValidateParamsBodyObject2ContractMetaFlow](
		"recordingMode", "off", "flow", "selected_steps",
	)
	apijson.RegisterFieldValidator[RoutineValidateParamsBodyObject2ContractMetaFlow](
		"resultDelivery", "none", "message", "wake",
	)
}

// The property Type is required.
type RoutineValidateParamsBodyObject2ContractMetaSink struct {
	// Any of "chat", "file", "webhook".
	Type       string            `json:"type,omitzero" api:"required"`
	EndpointID param.Opt[string] `json:"endpointId,omitzero"`
	paramObj
}

func (r RoutineValidateParamsBodyObject2ContractMetaSink) MarshalJSON() (data []byte, err error) {
	type shadow RoutineValidateParamsBodyObject2ContractMetaSink
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineValidateParamsBodyObject2ContractMetaSink) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[RoutineValidateParamsBodyObject2ContractMetaSink](
		"type", "chat", "file", "webhook",
	)
}

// The properties Cadence, EventType, ScheduleRule, Timezone, Type are required.
type RoutineValidateParamsBodyObject2ContractMetaTrigger struct {
	Cadence      param.Opt[string] `json:"cadence,omitzero" api:"required"`
	EventType    param.Opt[string] `json:"eventType,omitzero" api:"required"`
	Timezone     param.Opt[string] `json:"timezone,omitzero" api:"required"`
	ScheduleRule ScheduleRuleParam `json:"scheduleRule,omitzero" api:"required"`
	// Any of "schedule", "app_event", "device_event", "platform_event", "custom".
	Type string `json:"type,omitzero" api:"required"`
	// Optional; derived from trigger.type with agent_routine.
	//
	// Any of "event", "schedule", "custom".
	Activation string `json:"activation,omitzero"`
	paramObj
}

func (r RoutineValidateParamsBodyObject2ContractMetaTrigger) MarshalJSON() (data []byte, err error) {
	type shadow RoutineValidateParamsBodyObject2ContractMetaTrigger
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineValidateParamsBodyObject2ContractMetaTrigger) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[RoutineValidateParamsBodyObject2ContractMetaTrigger](
		"type", "schedule", "app_event", "device_event", "platform_event", "custom",
	)
	apijson.RegisterFieldValidator[RoutineValidateParamsBodyObject2ContractMetaTrigger](
		"activation", "event", "schedule", "custom",
	)
}

// The properties Method, Role are required.
type RoutineValidateParamsBodyObject2ContractMetaCloudAction struct {
	Method string `json:"method" api:"required"`
	Role   string `json:"role" api:"required"`
	paramObj
}

func (r RoutineValidateParamsBodyObject2ContractMetaCloudAction) MarshalJSON() (data []byte, err error) {
	type shadow RoutineValidateParamsBodyObject2ContractMetaCloudAction
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineValidateParamsBodyObject2ContractMetaCloudAction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineValidateParamsBodyObject2Verify struct {
	DeviceID param.Opt[string] `json:"deviceId,omitzero" format:"uuid"`
	Payload  map[string]any    `json:"payload,omitzero"`
	paramObj
}

func (r RoutineValidateParamsBodyObject2Verify) MarshalJSON() (data []byte, err error) {
	type shadow RoutineValidateParamsBodyObject2Verify
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineValidateParamsBodyObject2Verify) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineVerifyParams struct {
	// Client-supplied idempotency key. A repeat request for the same (flow,
	// invocationId) returns the existing verification run (`deduplicated: true`,
	// HTTP 200) instead of enqueuing another.
	InvocationID string `json:"invocationId" api:"required" format:"uuid"`
	// Device to run the verification on. Must be one the flow is bound to. Optional
	// only when the flow is bound to exactly one device (that device is used);
	// otherwise required.
	DeviceID param.Opt[string] `json:"deviceId,omitzero" format:"uuid"`
	Payload  map[string]any    `json:"payload,omitzero"`
	paramObj
}

func (r RoutineVerifyParams) MarshalJSON() (data []byte, err error) {
	type shadow RoutineVerifyParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineVerifyParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
