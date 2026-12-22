// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package mobilerun

import (
	"context"
	"encoding/json"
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

// RoutineBatchScheduleService contains methods and other services that help with
// interacting with the mobilerun API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewRoutineBatchScheduleService] method instead.
type RoutineBatchScheduleService struct {
	options     []option.RequestOption
	Occurrences RoutineBatchScheduleOccurrenceService
}

// NewRoutineBatchScheduleService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewRoutineBatchScheduleService(opts ...option.RequestOption) (r RoutineBatchScheduleService) {
	r = RoutineBatchScheduleService{}
	r.options = opts
	r.Occurrences = NewRoutineBatchScheduleOccurrenceService(opts...)
	return
}

// Saves a batch template and nominal start rules. Coincident rules start one
// batch. Occurrences are independent: after an outage or resume, every occurrence
// within its starting deadline starts its own batch. Supports Idempotency-Key; a
// replay returns the current schedule with the original 201 status.
func (r *RoutineBatchScheduleService) New(ctx context.Context, flowID string, body RoutineBatchScheduleNewParams, opts ...option.RequestOption) (res *RoutineBatchScheduleNewResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if flowID == "" {
		err = errors.New("missing required flowId parameter")
		return nil, err
	}
	path := fmt.Sprintf("routines/%s/batch-schedules", flowID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Get a batch schedule
func (r *RoutineBatchScheduleService) Get(ctx context.Context, scheduleID string, query RoutineBatchScheduleGetParams, opts ...option.RequestOption) (res *RoutineBatchScheduleGetResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if query.FlowID == "" {
		err = errors.New("missing required flowId parameter")
		return nil, err
	}
	if scheduleID == "" {
		err = errors.New("missing required scheduleId parameter")
		return nil, err
	}
	path := fmt.Sprintf("routines/%s/batch-schedules/%s", query.FlowID, scheduleID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Rule changes materialise independent occurrences for the next 30 days, up to 50.
// Retained times keep their pause or skip choices. Suspension pauses firing
// without changing occurrences. Occurrences are independent: after an outage or
// resume, every occurrence within its starting deadline starts its own batch.
func (r *RoutineBatchScheduleService) Update(ctx context.Context, scheduleID string, params RoutineBatchScheduleUpdateParams, opts ...option.RequestOption) (res *RoutineBatchScheduleUpdateResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if params.FlowID == "" {
		err = errors.New("missing required flowId parameter")
		return nil, err
	}
	if scheduleID == "" {
		err = errors.New("missing required scheduleId parameter")
		return nil, err
	}
	path := fmt.Sprintf("routines/%s/batch-schedules/%s", params.FlowID, scheduleID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, params, &res, opts...)
	return res, err
}

// Newest first. Returns item counts without the saved items.
func (r *RoutineBatchScheduleService) List(ctx context.Context, flowID string, query RoutineBatchScheduleListParams, opts ...option.RequestOption) (res *pagination.Page[BatchScheduleSummary], err error) {
	var raw *http.Response
	opts = slices.Concat(r.options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	if flowID == "" {
		err = errors.New("missing required flowId parameter")
		return nil, err
	}
	path := fmt.Sprintf("routines/%s/batch-schedules", flowID)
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

// Newest first. Returns item counts without the saved items.
func (r *RoutineBatchScheduleService) ListAutoPaging(ctx context.Context, flowID string, query RoutineBatchScheduleListParams, opts ...option.RequestOption) *pagination.PageAutoPager[BatchScheduleSummary] {
	return pagination.NewPageAutoPager(r.List(ctx, flowID, query, opts...))
}

// Stops future occurrences. Batches that already started keep running.
func (r *RoutineBatchScheduleService) Delete(ctx context.Context, scheduleID string, body RoutineBatchScheduleDeleteParams, opts ...option.RequestOption) (err error) {
	opts = slices.Concat(r.options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "*/*")}, opts...)
	if body.FlowID == "" {
		err = errors.New("missing required flowId parameter")
		return err
	}
	if scheduleID == "" {
		err = errors.New("missing required scheduleId parameter")
		return err
	}
	path := fmt.Sprintf("routines/%s/batch-schedules/%s", body.FlowID, scheduleID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, nil, opts...)
	return err
}

type BatchSchedule struct {
	BatchTemplate BatchScheduleBatchTemplate `json:"batchTemplate" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		BatchTemplate respjson.Field
		ExtraFields   map[string]respjson.Field
		raw           string
	} `json:"-"`
	BatchScheduleSummary
}

// Returns the unmodified JSON received from the API
func (r BatchSchedule) RawJSON() string { return r.JSON.raw }
func (r *BatchSchedule) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BatchScheduleBatchTemplate struct {
	// The work items. Item `index` is the position in this list; each payload is
	// validated like the payload of Run now.
	Items []BatchScheduleBatchTemplateItem `json:"items" api:"required"`
	// Running time after which the batch fails. The clock starts at the first start
	// and restarts on resume. Unlimited when omitted or null.
	ActiveDeadlineSeconds int64 `json:"activeDeadlineSeconds" api:"nullable"`
	// Retries per failed item. Defaults to 0.
	BackoffLimitPerItem int64 `json:"backoffLimitPerItem"`
	// The phone pool. Defaults to the devices bound to the flow.
	DeviceIDs []string `json:"deviceIds" format:"uuid"`
	// The batch fails once more items than this have failed (0 stops at the first
	// failed item). Unlimited when omitted or null.
	MaxFailedItems int64 `json:"maxFailedItems" api:"nullable"`
	// Items running at once, 1 to the pool size. Defaults to the pool size.
	Parallelism int64 `json:"parallelism"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Items                 respjson.Field
		ActiveDeadlineSeconds respjson.Field
		BackoffLimitPerItem   respjson.Field
		DeviceIDs             respjson.Field
		MaxFailedItems        respjson.Field
		Parallelism           respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BatchScheduleBatchTemplate) RawJSON() string { return r.JSON.raw }
func (r *BatchScheduleBatchTemplate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BatchScheduleBatchTemplateItem struct {
	// For schedule flows, payload fields override stored inputs for this run only.
	// Other stored fields are kept.
	Payload map[string]any `json:"payload"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Payload     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BatchScheduleBatchTemplateItem) RawJSON() string { return r.JSON.raw }
func (r *BatchScheduleBatchTemplateItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BatchScheduleCronRule struct {
	ID         string `json:"id" api:"required" format:"uuid"`
	Expression string `json:"expression" api:"required"`
	// Any of "cron".
	Type BatchScheduleCronRuleType `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Expression  respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BatchScheduleCronRule) RawJSON() string { return r.JSON.raw }
func (r *BatchScheduleCronRule) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BatchScheduleCronRuleType string

const (
	BatchScheduleCronRuleTypeCron BatchScheduleCronRuleType = "cron"
)

type BatchScheduleOccurrence struct {
	ID        string    `json:"id" api:"required" format:"uuid"`
	BatchID   string    `json:"batchId" api:"required" format:"uuid"`
	CreatedAt time.Time `json:"createdAt" api:"required" format:"date-time"`
	// Any of "starting_deadline_exceeded", "items_invalid", "batch_pool_empty",
	// "flow_has_no_steps", "device_unavailable", "flow_blocked", "flow_disabled".
	Reason       BatchScheduleOccurrenceReason `json:"reason" api:"required"`
	ScheduledFor time.Time                     `json:"scheduledFor" api:"required" format:"date-time"`
	ScheduleID   string                        `json:"scheduleId" api:"required" format:"uuid"`
	// Any of "planned", "paused", "skipped", "started", "missed", "failed".
	Status    BatchScheduleOccurrenceStatus `json:"status" api:"required"`
	UpdatedAt time.Time                     `json:"updatedAt" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		BatchID      respjson.Field
		CreatedAt    respjson.Field
		Reason       respjson.Field
		ScheduledFor respjson.Field
		ScheduleID   respjson.Field
		Status       respjson.Field
		UpdatedAt    respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BatchScheduleOccurrence) RawJSON() string { return r.JSON.raw }
func (r *BatchScheduleOccurrence) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BatchScheduleOccurrenceReason string

const (
	BatchScheduleOccurrenceReasonStartingDeadlineExceeded BatchScheduleOccurrenceReason = "starting_deadline_exceeded"
	BatchScheduleOccurrenceReasonItemsInvalid             BatchScheduleOccurrenceReason = "items_invalid"
	BatchScheduleOccurrenceReasonBatchPoolEmpty           BatchScheduleOccurrenceReason = "batch_pool_empty"
	BatchScheduleOccurrenceReasonFlowHasNoSteps           BatchScheduleOccurrenceReason = "flow_has_no_steps"
	BatchScheduleOccurrenceReasonDeviceUnavailable        BatchScheduleOccurrenceReason = "device_unavailable"
	BatchScheduleOccurrenceReasonFlowBlocked              BatchScheduleOccurrenceReason = "flow_blocked"
	BatchScheduleOccurrenceReasonFlowDisabled             BatchScheduleOccurrenceReason = "flow_disabled"
)

type BatchScheduleOccurrenceStatus string

const (
	BatchScheduleOccurrenceStatusPlanned BatchScheduleOccurrenceStatus = "planned"
	BatchScheduleOccurrenceStatusPaused  BatchScheduleOccurrenceStatus = "paused"
	BatchScheduleOccurrenceStatusSkipped BatchScheduleOccurrenceStatus = "skipped"
	BatchScheduleOccurrenceStatusStarted BatchScheduleOccurrenceStatus = "started"
	BatchScheduleOccurrenceStatusMissed  BatchScheduleOccurrenceStatus = "missed"
	BatchScheduleOccurrenceStatusFailed  BatchScheduleOccurrenceStatus = "failed"
)

type BatchScheduleOnceRule struct {
	ID       string    `json:"id" api:"required" format:"uuid"`
	DateTime time.Time `json:"dateTime" api:"required" format:"date-time"`
	// Any of "once".
	Type BatchScheduleOnceRuleType `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		DateTime    respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BatchScheduleOnceRule) RawJSON() string { return r.JSON.raw }
func (r *BatchScheduleOnceRule) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BatchScheduleOnceRuleType string

const (
	BatchScheduleOnceRuleTypeOnce BatchScheduleOnceRuleType = "once"
)

type BatchScheduleRecurringRule struct {
	ID    string `json:"id" api:"required" format:"uuid"`
	Rrule string `json:"rrule" api:"required"`
	// Any of "recurring".
	Type BatchScheduleRecurringRuleType `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Rrule       respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BatchScheduleRecurringRule) RawJSON() string { return r.JSON.raw }
func (r *BatchScheduleRecurringRule) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BatchScheduleRecurringRuleType string

const (
	BatchScheduleRecurringRuleTypeRecurring BatchScheduleRecurringRuleType = "recurring"
)

type BatchScheduleSummary struct {
	ID                      string                          `json:"id" api:"required" format:"uuid"`
	ActiveBatchIDs          []string                        `json:"activeBatchIds" api:"required" format:"uuid"`
	CreatedAt               time.Time                       `json:"createdAt" api:"required" format:"date-time"`
	FlowID                  string                          `json:"flowId" api:"required" format:"uuid"`
	ItemCount               int64                           `json:"itemCount" api:"required"`
	LastOutcome             BatchScheduleSummaryLastOutcome `json:"lastOutcome" api:"required"`
	Name                    string                          `json:"name" api:"required"`
	NextFireAt              time.Time                       `json:"nextFireAt" api:"required" format:"date-time"`
	Rules                   []BatchScheduleSummaryRuleUnion `json:"rules" api:"required"`
	StartingDeadlineSeconds int64                           `json:"startingDeadlineSeconds" api:"required"`
	Suspend                 bool                            `json:"suspend" api:"required"`
	TimeZone                string                          `json:"timeZone" api:"required"`
	UpdatedAt               time.Time                       `json:"updatedAt" api:"required" format:"date-time"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                      respjson.Field
		ActiveBatchIDs          respjson.Field
		CreatedAt               respjson.Field
		FlowID                  respjson.Field
		ItemCount               respjson.Field
		LastOutcome             respjson.Field
		Name                    respjson.Field
		NextFireAt              respjson.Field
		Rules                   respjson.Field
		StartingDeadlineSeconds respjson.Field
		Suspend                 respjson.Field
		TimeZone                respjson.Field
		UpdatedAt               respjson.Field
		ExtraFields             map[string]respjson.Field
		raw                     string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BatchScheduleSummary) RawJSON() string { return r.JSON.raw }
func (r *BatchScheduleSummary) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BatchScheduleSummaryLastOutcome struct {
	BatchID string `json:"batchId" api:"required" format:"uuid"`
	// Any of "starting_deadline_exceeded", "items_invalid", "batch_pool_empty",
	// "flow_has_no_steps", "device_unavailable", "flow_blocked", "flow_disabled".
	Reason       string    `json:"reason" api:"required"`
	ScheduledFor time.Time `json:"scheduledFor" api:"required" format:"date-time"`
	// Any of "started", "skipped", "failed", "missed".
	Status string `json:"status" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		BatchID      respjson.Field
		Reason       respjson.Field
		ScheduledFor respjson.Field
		Status       respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BatchScheduleSummaryLastOutcome) RawJSON() string { return r.JSON.raw }
func (r *BatchScheduleSummaryLastOutcome) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// BatchScheduleSummaryRuleUnion contains all possible properties and values from
// [BatchScheduleOnceRule], [BatchScheduleCronRule], [BatchScheduleRecurringRule].
//
// Use the [BatchScheduleSummaryRuleUnion.AsAny] method to switch on the variant.
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type BatchScheduleSummaryRuleUnion struct {
	ID string `json:"id"`
	// This field is from variant [BatchScheduleOnceRule].
	DateTime time.Time `json:"dateTime"`
	// Any of "once", "cron", "recurring".
	Type string `json:"type"`
	// This field is from variant [BatchScheduleCronRule].
	Expression string `json:"expression"`
	// This field is from variant [BatchScheduleRecurringRule].
	Rrule string `json:"rrule"`
	JSON  struct {
		ID         respjson.Field
		DateTime   respjson.Field
		Type       respjson.Field
		Expression respjson.Field
		Rrule      respjson.Field
		raw        string
	} `json:"-"`
}

// anyBatchScheduleSummaryRule is implemented by each variant of
// [BatchScheduleSummaryRuleUnion] to add type safety for the return type of
// [BatchScheduleSummaryRuleUnion.AsAny]
type anyBatchScheduleSummaryRule interface {
	implBatchScheduleSummaryRuleUnion()
}

func (BatchScheduleOnceRule) implBatchScheduleSummaryRuleUnion()      {}
func (BatchScheduleCronRule) implBatchScheduleSummaryRuleUnion()      {}
func (BatchScheduleRecurringRule) implBatchScheduleSummaryRuleUnion() {}

// Use the following switch statement to find the correct variant
//
//	switch variant := BatchScheduleSummaryRuleUnion.AsAny().(type) {
//	case mobilerun.BatchScheduleOnceRule:
//	case mobilerun.BatchScheduleCronRule:
//	case mobilerun.BatchScheduleRecurringRule:
//	default:
//	  fmt.Errorf("no variant present")
//	}
func (u BatchScheduleSummaryRuleUnion) AsAny() anyBatchScheduleSummaryRule {
	switch u.Type {
	case "once":
		return u.AsOnce()
	case "cron":
		return u.AsCron()
	case "recurring":
		return u.AsRecurring()
	}
	return nil
}

func (u BatchScheduleSummaryRuleUnion) AsOnce() (v BatchScheduleOnceRule) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BatchScheduleSummaryRuleUnion) AsCron() (v BatchScheduleCronRule) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u BatchScheduleSummaryRuleUnion) AsRecurring() (v BatchScheduleRecurringRule) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u BatchScheduleSummaryRuleUnion) RawJSON() string { return u.JSON.raw }

func (r *BatchScheduleSummaryRuleUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineBatchScheduleNewResponse struct {
	Data BatchSchedule `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineBatchScheduleNewResponse) RawJSON() string { return r.JSON.raw }
func (r *RoutineBatchScheduleNewResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineBatchScheduleGetResponse struct {
	Data BatchSchedule `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineBatchScheduleGetResponse) RawJSON() string { return r.JSON.raw }
func (r *RoutineBatchScheduleGetResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineBatchScheduleUpdateResponse struct {
	Data BatchSchedule `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineBatchScheduleUpdateResponse) RawJSON() string { return r.JSON.raw }
func (r *RoutineBatchScheduleUpdateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineBatchScheduleNewParams struct {
	BatchTemplate           RoutineBatchScheduleNewParamsBatchTemplate `json:"batchTemplate,omitzero" api:"required"`
	Name                    string                                     `json:"name" api:"required"`
	Rules                   []RoutineBatchScheduleNewParamsRuleUnion   `json:"rules,omitzero" api:"required"`
	TimeZone                string                                     `json:"timeZone" api:"required"`
	StartingDeadlineSeconds param.Opt[int64]                           `json:"startingDeadlineSeconds,omitzero"`
	Suspend                 param.Opt[bool]                            `json:"suspend,omitzero"`
	paramObj
}

func (r RoutineBatchScheduleNewParams) MarshalJSON() (data []byte, err error) {
	type shadow RoutineBatchScheduleNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineBatchScheduleNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property Items is required.
type RoutineBatchScheduleNewParamsBatchTemplate struct {
	// The work items. Item `index` is the position in this list; each payload is
	// validated like the payload of Run now.
	Items []RoutineBatchScheduleNewParamsBatchTemplateItem `json:"items,omitzero" api:"required"`
	// Running time after which the batch fails. The clock starts at the first start
	// and restarts on resume. Unlimited when omitted or null.
	ActiveDeadlineSeconds param.Opt[int64] `json:"activeDeadlineSeconds,omitzero"`
	// The batch fails once more items than this have failed (0 stops at the first
	// failed item). Unlimited when omitted or null.
	MaxFailedItems param.Opt[int64] `json:"maxFailedItems,omitzero"`
	// Retries per failed item. Defaults to 0.
	BackoffLimitPerItem param.Opt[int64] `json:"backoffLimitPerItem,omitzero"`
	// Items running at once, 1 to the pool size. Defaults to the pool size.
	Parallelism param.Opt[int64] `json:"parallelism,omitzero"`
	// The phone pool. Defaults to the devices bound to the flow.
	DeviceIDs []string `json:"deviceIds,omitzero" format:"uuid"`
	paramObj
}

func (r RoutineBatchScheduleNewParamsBatchTemplate) MarshalJSON() (data []byte, err error) {
	type shadow RoutineBatchScheduleNewParamsBatchTemplate
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineBatchScheduleNewParamsBatchTemplate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineBatchScheduleNewParamsBatchTemplateItem struct {
	// For schedule flows, payload fields override stored inputs for this run only.
	// Other stored fields are kept.
	Payload map[string]any `json:"payload,omitzero"`
	paramObj
}

func (r RoutineBatchScheduleNewParamsBatchTemplateItem) MarshalJSON() (data []byte, err error) {
	type shadow RoutineBatchScheduleNewParamsBatchTemplateItem
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineBatchScheduleNewParamsBatchTemplateItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type RoutineBatchScheduleNewParamsRuleUnion struct {
	OfRoutineBatchScheduleNewsRuleObject  *RoutineBatchScheduleNewParamsRuleObject  `json:",omitzero,inline"`
	OfRoutineBatchScheduleNewsRuleObject2 *RoutineBatchScheduleNewParamsRuleObject2 `json:",omitzero,inline"`
	OfRoutineBatchScheduleNewsRuleObject3 *RoutineBatchScheduleNewParamsRuleObject3 `json:",omitzero,inline"`
	paramUnion
}

func (u RoutineBatchScheduleNewParamsRuleUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfRoutineBatchScheduleNewsRuleObject, u.OfRoutineBatchScheduleNewsRuleObject2, u.OfRoutineBatchScheduleNewsRuleObject3)
}
func (u *RoutineBatchScheduleNewParamsRuleUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// The properties DateTime, Type are required.
type RoutineBatchScheduleNewParamsRuleObject struct {
	DateTime time.Time `json:"dateTime" api:"required" format:"date-time"`
	// Any of "once".
	Type string `json:"type,omitzero" api:"required"`
	paramObj
}

func (r RoutineBatchScheduleNewParamsRuleObject) MarshalJSON() (data []byte, err error) {
	type shadow RoutineBatchScheduleNewParamsRuleObject
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineBatchScheduleNewParamsRuleObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[RoutineBatchScheduleNewParamsRuleObject](
		"type", "once",
	)
}

// The properties Expression, Type are required.
type RoutineBatchScheduleNewParamsRuleObject2 struct {
	Expression string `json:"expression" api:"required"`
	// Any of "cron".
	Type string `json:"type,omitzero" api:"required"`
	paramObj
}

func (r RoutineBatchScheduleNewParamsRuleObject2) MarshalJSON() (data []byte, err error) {
	type shadow RoutineBatchScheduleNewParamsRuleObject2
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineBatchScheduleNewParamsRuleObject2) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[RoutineBatchScheduleNewParamsRuleObject2](
		"type", "cron",
	)
}

// The properties Rrule, Type are required.
type RoutineBatchScheduleNewParamsRuleObject3 struct {
	Rrule string `json:"rrule" api:"required"`
	// Any of "recurring".
	Type string `json:"type,omitzero" api:"required"`
	paramObj
}

func (r RoutineBatchScheduleNewParamsRuleObject3) MarshalJSON() (data []byte, err error) {
	type shadow RoutineBatchScheduleNewParamsRuleObject3
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineBatchScheduleNewParamsRuleObject3) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[RoutineBatchScheduleNewParamsRuleObject3](
		"type", "recurring",
	)
}

type RoutineBatchScheduleGetParams struct {
	FlowID string `path:"flowId" api:"required" format:"uuid" json:"-"`
	paramObj
}

type RoutineBatchScheduleUpdateParams struct {
	FlowID                  string                                        `path:"flowId" api:"required" format:"uuid" json:"-"`
	Name                    param.Opt[string]                             `json:"name,omitzero"`
	StartingDeadlineSeconds param.Opt[int64]                              `json:"startingDeadlineSeconds,omitzero"`
	Suspend                 param.Opt[bool]                               `json:"suspend,omitzero"`
	TimeZone                param.Opt[string]                             `json:"timeZone,omitzero"`
	BatchTemplate           RoutineBatchScheduleUpdateParamsBatchTemplate `json:"batchTemplate,omitzero"`
	Rules                   []RoutineBatchScheduleUpdateParamsRuleUnion   `json:"rules,omitzero"`
	paramObj
}

func (r RoutineBatchScheduleUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow RoutineBatchScheduleUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineBatchScheduleUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property Items is required.
type RoutineBatchScheduleUpdateParamsBatchTemplate struct {
	// The work items. Item `index` is the position in this list; each payload is
	// validated like the payload of Run now.
	Items []RoutineBatchScheduleUpdateParamsBatchTemplateItem `json:"items,omitzero" api:"required"`
	// Running time after which the batch fails. The clock starts at the first start
	// and restarts on resume. Unlimited when omitted or null.
	ActiveDeadlineSeconds param.Opt[int64] `json:"activeDeadlineSeconds,omitzero"`
	// The batch fails once more items than this have failed (0 stops at the first
	// failed item). Unlimited when omitted or null.
	MaxFailedItems param.Opt[int64] `json:"maxFailedItems,omitzero"`
	// Retries per failed item. Defaults to 0.
	BackoffLimitPerItem param.Opt[int64] `json:"backoffLimitPerItem,omitzero"`
	// Items running at once, 1 to the pool size. Defaults to the pool size.
	Parallelism param.Opt[int64] `json:"parallelism,omitzero"`
	// The phone pool. Defaults to the devices bound to the flow.
	DeviceIDs []string `json:"deviceIds,omitzero" format:"uuid"`
	paramObj
}

func (r RoutineBatchScheduleUpdateParamsBatchTemplate) MarshalJSON() (data []byte, err error) {
	type shadow RoutineBatchScheduleUpdateParamsBatchTemplate
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineBatchScheduleUpdateParamsBatchTemplate) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineBatchScheduleUpdateParamsBatchTemplateItem struct {
	// For schedule flows, payload fields override stored inputs for this run only.
	// Other stored fields are kept.
	Payload map[string]any `json:"payload,omitzero"`
	paramObj
}

func (r RoutineBatchScheduleUpdateParamsBatchTemplateItem) MarshalJSON() (data []byte, err error) {
	type shadow RoutineBatchScheduleUpdateParamsBatchTemplateItem
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineBatchScheduleUpdateParamsBatchTemplateItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// Only one field can be non-zero.
//
// Use [param.IsOmitted] to confirm if a field is set.
type RoutineBatchScheduleUpdateParamsRuleUnion struct {
	OfRoutineBatchScheduleUpdatesRuleObject  *RoutineBatchScheduleUpdateParamsRuleObject  `json:",omitzero,inline"`
	OfRoutineBatchScheduleUpdatesRuleObject2 *RoutineBatchScheduleUpdateParamsRuleObject2 `json:",omitzero,inline"`
	OfRoutineBatchScheduleUpdatesRuleObject3 *RoutineBatchScheduleUpdateParamsRuleObject3 `json:",omitzero,inline"`
	paramUnion
}

func (u RoutineBatchScheduleUpdateParamsRuleUnion) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfRoutineBatchScheduleUpdatesRuleObject, u.OfRoutineBatchScheduleUpdatesRuleObject2, u.OfRoutineBatchScheduleUpdatesRuleObject3)
}
func (u *RoutineBatchScheduleUpdateParamsRuleUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, u)
}

// The properties DateTime, Type are required.
type RoutineBatchScheduleUpdateParamsRuleObject struct {
	DateTime time.Time `json:"dateTime" api:"required" format:"date-time"`
	// Any of "once".
	Type string `json:"type,omitzero" api:"required"`
	paramObj
}

func (r RoutineBatchScheduleUpdateParamsRuleObject) MarshalJSON() (data []byte, err error) {
	type shadow RoutineBatchScheduleUpdateParamsRuleObject
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineBatchScheduleUpdateParamsRuleObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[RoutineBatchScheduleUpdateParamsRuleObject](
		"type", "once",
	)
}

// The properties Expression, Type are required.
type RoutineBatchScheduleUpdateParamsRuleObject2 struct {
	Expression string `json:"expression" api:"required"`
	// Any of "cron".
	Type string `json:"type,omitzero" api:"required"`
	paramObj
}

func (r RoutineBatchScheduleUpdateParamsRuleObject2) MarshalJSON() (data []byte, err error) {
	type shadow RoutineBatchScheduleUpdateParamsRuleObject2
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineBatchScheduleUpdateParamsRuleObject2) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[RoutineBatchScheduleUpdateParamsRuleObject2](
		"type", "cron",
	)
}

// The properties Rrule, Type are required.
type RoutineBatchScheduleUpdateParamsRuleObject3 struct {
	Rrule string `json:"rrule" api:"required"`
	// Any of "recurring".
	Type string `json:"type,omitzero" api:"required"`
	paramObj
}

func (r RoutineBatchScheduleUpdateParamsRuleObject3) MarshalJSON() (data []byte, err error) {
	type shadow RoutineBatchScheduleUpdateParamsRuleObject3
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineBatchScheduleUpdateParamsRuleObject3) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

func init() {
	apijson.RegisterFieldValidator[RoutineBatchScheduleUpdateParamsRuleObject3](
		"type", "recurring",
	)
}

type RoutineBatchScheduleListParams struct {
	Page     param.Opt[int64] `query:"page,omitzero" json:"-"`
	PageSize param.Opt[int64] `query:"pageSize,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [RoutineBatchScheduleListParams]'s query parameters as
// `url.Values`.
func (r RoutineBatchScheduleListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type RoutineBatchScheduleDeleteParams struct {
	FlowID string `path:"flowId" api:"required" format:"uuid" json:"-"`
	paramObj
}
