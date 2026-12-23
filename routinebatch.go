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
	"github.com/droidrun/mobilerun-sdk-go/v6/packages/jsonl"
	"github.com/droidrun/mobilerun-sdk-go/v6/packages/pagination"
	"github.com/droidrun/mobilerun-sdk-go/v6/packages/param"
	"github.com/droidrun/mobilerun-sdk-go/v6/packages/respjson"
)

// RoutineBatchService contains methods and other services that help with
// interacting with the mobilerun API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewRoutineBatchService] method instead.
type RoutineBatchService struct {
	options []option.RequestOption
}

// NewRoutineBatchService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewRoutineBatchService(opts ...option.RequestOption) (r RoutineBatchService) {
	r = RoutineBatchService{}
	r.options = opts
	return
}

// Creates a batch: a queue of 1 to 1000 items, each run as one flow execution with
// its own payload on a phone of the pool, at most `parallelism` at a time. A
// failed item is retried up to `backoffLimitPerItem` times; `maxFailedItems` and
// `activeDeadlineSeconds` stop the whole batch. Item payloads are validated like
// the payload of Run now. Supports an optional Idempotency-Key; a replay returns
// the current batch with the original 201 status.
func (r *RoutineBatchService) New(ctx context.Context, flowID string, body RoutineBatchNewParams, opts ...option.RequestOption) (res *RoutineBatchNewResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if flowID == "" {
		err = errors.New("missing required flowId parameter")
		return nil, err
	}
	path := fmt.Sprintf("routines/%s/batches", flowID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Get a batch
func (r *RoutineBatchService) Get(ctx context.Context, batchID string, query RoutineBatchGetParams, opts ...option.RequestOption) (res *RoutineBatchGetResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if query.FlowID == "" {
		err = errors.New("missing required flowId parameter")
		return nil, err
	}
	if batchID == "" {
		err = errors.New("missing required batchId parameter")
		return nil, err
	}
	path := fmt.Sprintf("routines/%s/batches/%s", query.FlowID, batchID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Suspending stops new items and cancels the running attempts without using a
// retry; resuming continues and restarts the deadline clock.
func (r *RoutineBatchService) Update(ctx context.Context, batchID string, params RoutineBatchUpdateParams, opts ...option.RequestOption) (res *RoutineBatchUpdateResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if params.FlowID == "" {
		err = errors.New("missing required flowId parameter")
		return nil, err
	}
	if batchID == "" {
		err = errors.New("missing required batchId parameter")
		return nil, err
	}
	path := fmt.Sprintf("routines/%s/batches/%s", params.FlowID, batchID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, params, &res, opts...)
	return res, err
}

// Newest first. Filter with `status`.
func (r *RoutineBatchService) List(ctx context.Context, flowID string, query RoutineBatchListParams, opts ...option.RequestOption) (res *pagination.Page[Batch], err error) {
	var raw *http.Response
	opts = slices.Concat(r.options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	if flowID == "" {
		err = errors.New("missing required flowId parameter")
		return nil, err
	}
	path := fmt.Sprintf("routines/%s/batches", flowID)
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

// Newest first. Filter with `status`.
func (r *RoutineBatchService) ListAutoPaging(ctx context.Context, flowID string, query RoutineBatchListParams, opts ...option.RequestOption) *pagination.PageAutoPager[Batch] {
	return pagination.NewPageAutoPager(r.List(ctx, flowID, query, opts...))
}

// Cancels the pending items and the running attempts. Cancelling an already
// cancelled batch returns it unchanged.
func (r *RoutineBatchService) Cancel(ctx context.Context, batchID string, body RoutineBatchCancelParams, opts ...option.RequestOption) (res *RoutineBatchCancelResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if body.FlowID == "" {
		err = errors.New("missing required flowId parameter")
		return nil, err
	}
	if batchID == "" {
		err = errors.New("missing required batchId parameter")
		return nil, err
	}
	path := fmt.Sprintf("routines/%s/batches/%s/cancel", body.FlowID, batchID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, nil, &res, opts...)
	return res, err
}

// Ordered by item index. Filter with `status`; add current attempt results with
// `include=result`.
func (r *RoutineBatchService) ListItems(ctx context.Context, batchID string, params RoutineBatchListItemsParams, opts ...option.RequestOption) (res *pagination.Page[RoutineBatchListItemsResponse], err error) {
	var raw *http.Response
	opts = slices.Concat(r.options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	if params.FlowID == "" {
		err = errors.New("missing required flowId parameter")
		return nil, err
	}
	if batchID == "" {
		err = errors.New("missing required batchId parameter")
		return nil, err
	}
	path := fmt.Sprintf("routines/%s/batches/%s/items", params.FlowID, batchID)
	cfg, err := requestconfig.NewRequestConfig(ctx, http.MethodGet, path, params, &res, opts...)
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

// Ordered by item index. Filter with `status`; add current attempt results with
// `include=result`.
func (r *RoutineBatchService) ListItemsAutoPaging(ctx context.Context, batchID string, params RoutineBatchListItemsParams, opts ...option.RequestOption) *pagination.PageAutoPager[RoutineBatchListItemsResponse] {
	return pagination.NewPageAutoPager(r.ListItems(ctx, batchID, params, opts...))
}

// Streams one JSON object per item in index order, including unfinished items with
// `result: null`. Only the current attempt is included. Step bodies above 256 KiB
// use a response-cap marker; results above 1 MiB replace every step body with that
// marker and set `result.truncated: true`. If file metadata is unavailable after
// the response has started, the stream ends with an error; retry from the last
// cursor. Results remain available while the batch exists.
func (r *RoutineBatchService) ResultsStreaming(ctx context.Context, batchID string, query RoutineBatchResultsParams, opts ...option.RequestOption) (stream *jsonl.Stream[BatchItemWithResult]) {
	var (
		raw *http.Response
		err error
	)
	opts = slices.Concat(r.options, opts)
	opts = append([]option.RequestOption{option.WithHeader("Accept", "application/x-ndjson")}, opts...)
	if query.FlowID == "" {
		err = errors.New("missing required flowId parameter")
		return jsonl.NewStream[BatchItemWithResult](nil, err)
	}
	if batchID == "" {
		err = errors.New("missing required batchId parameter")
		return jsonl.NewStream[BatchItemWithResult](nil, err)
	}
	path := fmt.Sprintf("routines/%s/batches/%s/results", query.FlowID, batchID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &raw, opts...)
	return jsonl.NewStream[BatchItemWithResult](raw, err)
}

type Batch struct {
	ID                    string `json:"id" api:"required" format:"uuid"`
	ActiveDeadlineSeconds int64  `json:"activeDeadlineSeconds" api:"required"`
	// Control actions the batch accepts now. Empty once the batch has finished.
	//
	// Any of "suspend", "resume", "cancel".
	AllowedActions      []string `json:"allowedActions" api:"required"`
	BackoffLimitPerItem int64    `json:"backoffLimitPerItem" api:"required"`
	// Items that reached a final state: succeeded + failed + cancelled.
	CompletedCount int64            `json:"completedCount" api:"required"`
	Conditions     []BatchCondition `json:"conditions" api:"required"`
	Counts         BatchCounts      `json:"counts" api:"required"`
	CreatedAt      time.Time        `json:"createdAt" api:"required" format:"date-time"`
	DeviceIDs      []string         `json:"deviceIds" api:"required" format:"uuid"`
	// Pool phones taken out of the batch after repeated phone-level failures.
	ExcludedDeviceIDs []string  `json:"excludedDeviceIds" api:"required" format:"uuid"`
	FinishedAt        time.Time `json:"finishedAt" api:"required" format:"date-time"`
	FlowID            string    `json:"flowId" api:"required" format:"uuid"`
	MaxFailedItems    int64     `json:"maxFailedItems" api:"required"`
	Parallelism       int64     `json:"parallelism" api:"required"`
	ScheduledFor      time.Time `json:"scheduledFor" api:"required" format:"date-time"`
	ScheduleID        string    `json:"scheduleId" api:"required" format:"uuid"`
	ScheduleName      string    `json:"scheduleName" api:"required"`
	StartAt           time.Time `json:"startAt" api:"required" format:"date-time"`
	StartedAt         time.Time `json:"startedAt" api:"required" format:"date-time"`
	// Any of "pending", "running", "suspended", "succeeded", "failed", "cancelled".
	Status BatchStatus `json:"status" api:"required"`
	// Percentage 0–100 of finished items that succeeded: succeeded ÷ (succeeded +
	// failed), by each item's final outcome; cancelled items are not counted. Null
	// when no item finished.
	SuccessRate float64 `json:"successRate" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                    respjson.Field
		ActiveDeadlineSeconds respjson.Field
		AllowedActions        respjson.Field
		BackoffLimitPerItem   respjson.Field
		CompletedCount        respjson.Field
		Conditions            respjson.Field
		Counts                respjson.Field
		CreatedAt             respjson.Field
		DeviceIDs             respjson.Field
		ExcludedDeviceIDs     respjson.Field
		FinishedAt            respjson.Field
		FlowID                respjson.Field
		MaxFailedItems        respjson.Field
		Parallelism           respjson.Field
		ScheduledFor          respjson.Field
		ScheduleID            respjson.Field
		ScheduleName          respjson.Field
		StartAt               respjson.Field
		StartedAt             respjson.Field
		Status                respjson.Field
		SuccessRate           respjson.Field
		ExtraFields           map[string]respjson.Field
		raw                   string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Batch) RawJSON() string { return r.JSON.raw }
func (r *Batch) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BatchStatus string

const (
	BatchStatusPending   BatchStatus = "pending"
	BatchStatusRunning   BatchStatus = "running"
	BatchStatusSuspended BatchStatus = "suspended"
	BatchStatusSucceeded BatchStatus = "succeeded"
	BatchStatusFailed    BatchStatus = "failed"
	BatchStatusCancelled BatchStatus = "cancelled"
)

type BatchCondition struct {
	At     time.Time `json:"at" api:"required" format:"date-time"`
	Reason string    `json:"reason" api:"required"`
	// Any of "Complete", "Failed", "Suspended", "RepairInProgress".
	Type BatchConditionType `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		At          respjson.Field
		Reason      respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BatchCondition) RawJSON() string { return r.JSON.raw }
func (r *BatchCondition) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BatchConditionType string

const (
	BatchConditionTypeComplete         BatchConditionType = "Complete"
	BatchConditionTypeFailed           BatchConditionType = "Failed"
	BatchConditionTypeSuspended        BatchConditionType = "Suspended"
	BatchConditionTypeRepairInProgress BatchConditionType = "RepairInProgress"
)

type BatchCounts struct {
	Active    int64 `json:"active" api:"required"`
	Cancelled int64 `json:"cancelled" api:"required"`
	Failed    int64 `json:"failed" api:"required"`
	Pending   int64 `json:"pending" api:"required"`
	Succeeded int64 `json:"succeeded" api:"required"`
	Total     int64 `json:"total" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Active      respjson.Field
		Cancelled   respjson.Field
		Failed      respjson.Field
		Pending     respjson.Field
		Succeeded   respjson.Field
		Total       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BatchCounts) RawJSON() string { return r.JSON.raw }
func (r *BatchCounts) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BatchItem struct {
	Attempt     int64          `json:"attempt" api:"required"`
	DeviceID    string         `json:"deviceId" api:"required" format:"uuid"`
	Error       string         `json:"error" api:"required"`
	ExecutionID string         `json:"executionId" api:"required" format:"uuid"`
	FinishedAt  time.Time      `json:"finishedAt" api:"required" format:"date-time"`
	Generation  int64          `json:"generation" api:"required"`
	Index       int64          `json:"index" api:"required"`
	Payload     map[string]any `json:"payload" api:"required"`
	StartedAt   time.Time      `json:"startedAt" api:"required" format:"date-time"`
	// Any of "pending", "active", "succeeded", "failed", "cancelled".
	Status BatchItemStatus `json:"status" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Attempt     respjson.Field
		DeviceID    respjson.Field
		Error       respjson.Field
		ExecutionID respjson.Field
		FinishedAt  respjson.Field
		Generation  respjson.Field
		Index       respjson.Field
		Payload     respjson.Field
		StartedAt   respjson.Field
		Status      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BatchItem) RawJSON() string { return r.JSON.raw }
func (r *BatchItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BatchItemStatus string

const (
	BatchItemStatusPending   BatchItemStatus = "pending"
	BatchItemStatusActive    BatchItemStatus = "active"
	BatchItemStatusSucceeded BatchItemStatus = "succeeded"
	BatchItemStatusFailed    BatchItemStatus = "failed"
	BatchItemStatusCancelled BatchItemStatus = "cancelled"
)

type BatchItemResult struct {
	// Any of "pending", "running", "success", "failed", "cancelled", "skipped",
	// "invalid".
	ExecutionStatus BatchItemResultExecutionStatus `json:"executionStatus" api:"required"`
	Files           []BatchItemResultFile          `json:"files" api:"required"`
	// Current attempt steps, including nested loop iterations, as in execution detail.
	Steps []map[string]any `json:"steps" api:"required"`
	// True when the item result exceeded 1 MiB and step bodies were replaced.
	Truncated bool `json:"truncated" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ExecutionStatus respjson.Field
		Files           respjson.Field
		Steps           respjson.Field
		Truncated       respjson.Field
		ExtraFields     map[string]respjson.Field
		raw             string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BatchItemResult) RawJSON() string { return r.JSON.raw }
func (r *BatchItemResult) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BatchItemResultExecutionStatus string

const (
	BatchItemResultExecutionStatusPending   BatchItemResultExecutionStatus = "pending"
	BatchItemResultExecutionStatusRunning   BatchItemResultExecutionStatus = "running"
	BatchItemResultExecutionStatusSuccess   BatchItemResultExecutionStatus = "success"
	BatchItemResultExecutionStatusFailed    BatchItemResultExecutionStatus = "failed"
	BatchItemResultExecutionStatusCancelled BatchItemResultExecutionStatus = "cancelled"
	BatchItemResultExecutionStatusSkipped   BatchItemResultExecutionStatus = "skipped"
	BatchItemResultExecutionStatusInvalid   BatchItemResultExecutionStatus = "invalid"
)

type BatchItemResultFile struct {
	// The stored file as files-api describes it. Null when there is no files-api file
	// for this entry (an older entry without one, or a file files-api no longer
	// returns).
	File   BatchItemResultFileFile `json:"file" api:"required"`
	FileID string                  `json:"fileId" api:"required" format:"uuid"`
	// Deprecated: use file.filename.
	//
	// Deprecated: deprecated
	Filename string `json:"filename" api:"required"`
	// Deprecated: use file.mimeType.
	//
	// Deprecated: deprecated
	MimeType string `json:"mimeType" api:"required"`
	// Deprecated: use file.sizeBytes.
	//
	// Deprecated: deprecated
	SizeBytes int64 `json:"sizeBytes" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		File        respjson.Field
		FileID      respjson.Field
		Filename    respjson.Field
		MimeType    respjson.Field
		SizeBytes   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BatchItemResultFile) RawJSON() string { return r.JSON.raw }
func (r *BatchItemResultFile) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The stored file as files-api describes it. Null when there is no files-api file
// for this entry (an older entry without one, or a file files-api no longer
// returns).
type BatchItemResultFileFile struct {
	ID         string                            `json:"id" api:"required" format:"uuid"`
	AttachedTo BatchItemResultFileFileAttachedTo `json:"attachedTo" api:"required"`
	Billed     bool                              `json:"billed" api:"required"`
	CreatedAt  time.Time                         `json:"createdAt" api:"required" format:"date-time"`
	CreatedBy  string                            `json:"createdBy" api:"required" format:"uuid"`
	// Whether the owner may delete this File through DELETE /files/{id}
	Deletable bool      `json:"deletable" api:"required"`
	DeletedAt time.Time `json:"deletedAt" api:"required" format:"date-time"`
	// Any of "expired", "user", "resource", "abandoned".
	DeleteReason string    `json:"deleteReason" api:"required"`
	ExpiresAt    time.Time `json:"expiresAt" api:"required" format:"date-time"`
	Filename     string    `json:"filename" api:"required"`
	Md5          string    `json:"md5" api:"required"`
	MimeType     string    `json:"mimeType" api:"required"`
	// Purpose name, see the purposes list.
	Purpose   string  `json:"purpose" api:"required"`
	Sha256    string  `json:"sha256" api:"required"`
	SizeBytes float64 `json:"sizeBytes" api:"required"`
	// Any of "user", "agent", "workflow", "system".
	Source string `json:"source" api:"required"`
	// Any of "pending", "ready", "deleting", "deleted".
	Status string `json:"status" api:"required"`
	URL    string `json:"url" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID           respjson.Field
		AttachedTo   respjson.Field
		Billed       respjson.Field
		CreatedAt    respjson.Field
		CreatedBy    respjson.Field
		Deletable    respjson.Field
		DeletedAt    respjson.Field
		DeleteReason respjson.Field
		ExpiresAt    respjson.Field
		Filename     respjson.Field
		Md5          respjson.Field
		MimeType     respjson.Field
		Purpose      respjson.Field
		Sha256       respjson.Field
		SizeBytes    respjson.Field
		Source       respjson.Field
		Status       respjson.Field
		URL          respjson.Field
		ExtraFields  map[string]respjson.Field
		raw          string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BatchItemResultFileFile) RawJSON() string { return r.JSON.raw }
func (r *BatchItemResultFileFile) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BatchItemResultFileFileAttachedTo struct {
	ID   string `json:"id" api:"required"`
	Type string `json:"type" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Type        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r BatchItemResultFileFileAttachedTo) RawJSON() string { return r.JSON.raw }
func (r *BatchItemResultFileFileAttachedTo) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type BatchItemWithResult struct {
	Result BatchItemResult `json:"result" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Result      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	BatchItem
}

// Returns the unmodified JSON received from the API
func (r BatchItemWithResult) RawJSON() string { return r.JSON.raw }
func (r *BatchItemWithResult) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineBatchNewResponse struct {
	Data Batch `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineBatchNewResponse) RawJSON() string { return r.JSON.raw }
func (r *RoutineBatchNewResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineBatchGetResponse struct {
	Data Batch `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineBatchGetResponse) RawJSON() string { return r.JSON.raw }
func (r *RoutineBatchGetResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineBatchUpdateResponse struct {
	Data Batch `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineBatchUpdateResponse) RawJSON() string { return r.JSON.raw }
func (r *RoutineBatchUpdateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineBatchCancelResponse struct {
	Data Batch `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineBatchCancelResponse) RawJSON() string { return r.JSON.raw }
func (r *RoutineBatchCancelResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineBatchListItemsResponse struct {
	Result BatchItemResult `json:"result" api:"nullable"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Result      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
	BatchItem
}

// Returns the unmodified JSON received from the API
func (r RoutineBatchListItemsResponse) RawJSON() string { return r.JSON.raw }
func (r *RoutineBatchListItemsResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineBatchNewParams struct {
	// The work items. Item `index` is the position in this list; each payload is
	// validated like the payload of Run now.
	Items []RoutineBatchNewParamsItem `json:"items,omitzero" api:"required"`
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
	// RFC 3339 time with an offset, at most 30 days ahead. A time in the past starts
	// the batch now.
	StartAt param.Opt[time.Time] `json:"startAt,omitzero" format:"date-time"`
	// Create the batch suspended; resume it with PATCH.
	Suspend param.Opt[bool] `json:"suspend,omitzero"`
	// The phone pool. Defaults to the devices bound to the flow.
	DeviceIDs []string `json:"deviceIds,omitzero" format:"uuid"`
	paramObj
}

func (r RoutineBatchNewParams) MarshalJSON() (data []byte, err error) {
	type shadow RoutineBatchNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineBatchNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineBatchNewParamsItem struct {
	// For schedule flows, payload fields override stored inputs for this run only.
	// Other stored fields are kept.
	Payload map[string]any `json:"payload,omitzero"`
	paramObj
}

func (r RoutineBatchNewParamsItem) MarshalJSON() (data []byte, err error) {
	type shadow RoutineBatchNewParamsItem
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineBatchNewParamsItem) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineBatchGetParams struct {
	FlowID string `path:"flowId" api:"required" format:"uuid" json:"-"`
	paramObj
}

type RoutineBatchUpdateParams struct {
	FlowID string `path:"flowId" api:"required" format:"uuid" json:"-"`
	// true suspends the batch, false resumes it.
	Suspend bool `json:"suspend" api:"required"`
	paramObj
}

func (r RoutineBatchUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow RoutineBatchUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineBatchUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineBatchListParams struct {
	Page       param.Opt[int64]  `query:"page,omitzero" json:"-"`
	PageSize   param.Opt[int64]  `query:"pageSize,omitzero" json:"-"`
	ScheduleID param.Opt[string] `query:"scheduleId,omitzero" format:"uuid" json:"-"`
	// Any of "pending", "running", "suspended", "succeeded", "failed", "cancelled".
	Status RoutineBatchListParamsStatus `query:"status,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [RoutineBatchListParams]'s query parameters as `url.Values`.
func (r RoutineBatchListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type RoutineBatchListParamsStatus string

const (
	RoutineBatchListParamsStatusPending   RoutineBatchListParamsStatus = "pending"
	RoutineBatchListParamsStatusRunning   RoutineBatchListParamsStatus = "running"
	RoutineBatchListParamsStatusSuspended RoutineBatchListParamsStatus = "suspended"
	RoutineBatchListParamsStatusSucceeded RoutineBatchListParamsStatus = "succeeded"
	RoutineBatchListParamsStatusFailed    RoutineBatchListParamsStatus = "failed"
	RoutineBatchListParamsStatusCancelled RoutineBatchListParamsStatus = "cancelled"
)

type RoutineBatchCancelParams struct {
	FlowID string `path:"flowId" api:"required" format:"uuid" json:"-"`
	paramObj
}

type RoutineBatchListItemsParams struct {
	FlowID   string           `path:"flowId" api:"required" format:"uuid" json:"-"`
	Page     param.Opt[int64] `query:"page,omitzero" json:"-"`
	PageSize param.Opt[int64] `query:"pageSize,omitzero" json:"-"`
	// Add the finished current attempt’s steps and files as `result`; null for
	// unfinished items.
	//
	// Any of "result".
	Include RoutineBatchListItemsParamsInclude `query:"include,omitzero" json:"-"`
	// Any of "pending", "active", "succeeded", "failed", "cancelled".
	Status RoutineBatchListItemsParamsStatus `query:"status,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [RoutineBatchListItemsParams]'s query parameters as
// `url.Values`.
func (r RoutineBatchListItemsParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Add the finished current attempt’s steps and files as `result`; null for
// unfinished items.
type RoutineBatchListItemsParamsInclude string

const (
	RoutineBatchListItemsParamsIncludeResult RoutineBatchListItemsParamsInclude = "result"
)

type RoutineBatchListItemsParamsStatus string

const (
	RoutineBatchListItemsParamsStatusPending   RoutineBatchListItemsParamsStatus = "pending"
	RoutineBatchListItemsParamsStatusActive    RoutineBatchListItemsParamsStatus = "active"
	RoutineBatchListItemsParamsStatusSucceeded RoutineBatchListItemsParamsStatus = "succeeded"
	RoutineBatchListItemsParamsStatusFailed    RoutineBatchListItemsParamsStatus = "failed"
	RoutineBatchListItemsParamsStatusCancelled RoutineBatchListItemsParamsStatus = "cancelled"
)

type RoutineBatchResultsParams struct {
	FlowID string `path:"flowId" api:"required" format:"uuid" json:"-"`
	paramObj
}
