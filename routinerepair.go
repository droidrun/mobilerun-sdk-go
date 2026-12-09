// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package mobilerun

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/droidrun/mobilerun-sdk-go/v6/internal/apijson"
	"github.com/droidrun/mobilerun-sdk-go/v6/internal/requestconfig"
	"github.com/droidrun/mobilerun-sdk-go/v6/option"
	"github.com/droidrun/mobilerun-sdk-go/v6/packages/respjson"
)

// RoutineRepairService contains methods and other services that help with
// interacting with the mobilerun API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewRoutineRepairService] method instead.
type RoutineRepairService struct {
	options []option.RequestOption
}

// NewRoutineRepairService generates a new service that applies the given options
// to each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewRoutineRepairService(opts ...option.RequestOption) (r RoutineRepairService) {
	r = RoutineRepairService{}
	r.options = opts
	return
}

// Get a self-healing repair episode
func (r *RoutineRepairService) Get(ctx context.Context, episodeID string, query RoutineRepairGetParams, opts ...option.RequestOption) (res *RoutineRepairGetResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if query.FlowID == "" {
		err = errors.New("missing required flowId parameter")
		return nil, err
	}
	if episodeID == "" {
		err = errors.New("missing required episodeId parameter")
		return nil, err
	}
	path := fmt.Sprintf("routines/%s/repairs/%s", query.FlowID, episodeID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// List self-healing repair episodes
func (r *RoutineRepairService) List(ctx context.Context, flowID string, opts ...option.RequestOption) (res *RoutineRepairListResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if flowID == "" {
		err = errors.New("missing required flowId parameter")
		return nil, err
	}
	path := fmt.Sprintf("routines/%s/repairs", flowID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

type RoutineRepairGetResponse struct {
	Data RoutineRepairGetResponseData `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineRepairGetResponse) RawJSON() string { return r.JSON.raw }
func (r *RoutineRepairGetResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineRepairGetResponseData struct {
	ID               string    `json:"id" api:"required" format:"uuid"`
	AgentID          string    `json:"agentId" api:"required" format:"uuid"`
	AgentRunID       string    `json:"agentRunId" api:"required"`
	Attempt          int64     `json:"attempt" api:"required"`
	CanaryRunID      string    `json:"canaryRunId" api:"required" format:"uuid"`
	CandidateSlug    string    `json:"candidateSlug" api:"required"`
	CandidateVersion int64     `json:"candidateVersion" api:"required"`
	ChatSessionID    string    `json:"chatSessionId" api:"required" format:"uuid"`
	CreatedAt        time.Time `json:"createdAt" api:"required" format:"date-time"`
	DeviceID         string    `json:"deviceId" api:"required" format:"uuid"`
	Episode          int64     `json:"episode" api:"required"`
	Error            string    `json:"error" api:"required"`
	FailedStepIndex  int64     `json:"failedStepIndex" api:"required"`
	FailedVersion    int64     `json:"failedVersion" api:"required"`
	FinishedAt       time.Time `json:"finishedAt" api:"required" format:"date-time"`
	FlowID           string    `json:"flowId" api:"required" format:"uuid"`
	// Any of "healthy", "failing", "blocked".
	FlowStatus          string    `json:"flowStatus" api:"required"`
	FunctionID          string    `json:"functionId" api:"required" format:"uuid"`
	MaxAttempts         int64     `json:"maxAttempts" api:"required"`
	OriginalSlug        string    `json:"originalSlug" api:"required"`
	PublicationRevision int64     `json:"publicationRevision" api:"required"`
	PublishedVersion    int64     `json:"publishedVersion" api:"required"`
	SourceExecutionID   string    `json:"sourceExecutionId" api:"required" format:"uuid"`
	StartedAt           time.Time `json:"startedAt" api:"required" format:"date-time"`
	// Any of "pending", "running", "canary", "promoting", "repaired", "failed",
	// "escalated".
	Status string `json:"status" api:"required"`
	// Any of "script", "function".
	TargetKind string                              `json:"targetKind" api:"required"`
	Terminal   bool                                `json:"terminal" api:"required"`
	UpdatedAt  time.Time                           `json:"updatedAt" api:"required" format:"date-time"`
	Verdict    RoutineRepairGetResponseDataVerdict `json:"verdict" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                  respjson.Field
		AgentID             respjson.Field
		AgentRunID          respjson.Field
		Attempt             respjson.Field
		CanaryRunID         respjson.Field
		CandidateSlug       respjson.Field
		CandidateVersion    respjson.Field
		ChatSessionID       respjson.Field
		CreatedAt           respjson.Field
		DeviceID            respjson.Field
		Episode             respjson.Field
		Error               respjson.Field
		FailedStepIndex     respjson.Field
		FailedVersion       respjson.Field
		FinishedAt          respjson.Field
		FlowID              respjson.Field
		FlowStatus          respjson.Field
		FunctionID          respjson.Field
		MaxAttempts         respjson.Field
		OriginalSlug        respjson.Field
		PublicationRevision respjson.Field
		PublishedVersion    respjson.Field
		SourceExecutionID   respjson.Field
		StartedAt           respjson.Field
		Status              respjson.Field
		TargetKind          respjson.Field
		Terminal            respjson.Field
		UpdatedAt           respjson.Field
		Verdict             respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineRepairGetResponseData) RawJSON() string { return r.JSON.raw }
func (r *RoutineRepairGetResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineRepairGetResponseDataVerdict struct {
	// Any of "ok", "flaky", "broken".
	Outcome string `json:"outcome" api:"required"`
	Summary string `json:"summary" api:"required"`
	Reason  string `json:"reason"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Outcome     respjson.Field
		Summary     respjson.Field
		Reason      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineRepairGetResponseDataVerdict) RawJSON() string { return r.JSON.raw }
func (r *RoutineRepairGetResponseDataVerdict) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineRepairListResponse struct {
	Data []RoutineRepairListResponseData `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineRepairListResponse) RawJSON() string { return r.JSON.raw }
func (r *RoutineRepairListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineRepairListResponseData struct {
	ID                  string    `json:"id" api:"required" format:"uuid"`
	AgentID             string    `json:"agentId" api:"required" format:"uuid"`
	AgentRunID          string    `json:"agentRunId" api:"required"`
	Attempt             int64     `json:"attempt" api:"required"`
	CanaryRunID         string    `json:"canaryRunId" api:"required" format:"uuid"`
	CandidateSlug       string    `json:"candidateSlug" api:"required"`
	CandidateVersion    int64     `json:"candidateVersion" api:"required"`
	ChatSessionID       string    `json:"chatSessionId" api:"required" format:"uuid"`
	CreatedAt           time.Time `json:"createdAt" api:"required" format:"date-time"`
	DeviceID            string    `json:"deviceId" api:"required" format:"uuid"`
	Episode             int64     `json:"episode" api:"required"`
	Error               string    `json:"error" api:"required"`
	FailedStepIndex     int64     `json:"failedStepIndex" api:"required"`
	FailedVersion       int64     `json:"failedVersion" api:"required"`
	FinishedAt          time.Time `json:"finishedAt" api:"required" format:"date-time"`
	FlowID              string    `json:"flowId" api:"required" format:"uuid"`
	FunctionID          string    `json:"functionId" api:"required" format:"uuid"`
	MaxAttempts         int64     `json:"maxAttempts" api:"required"`
	OriginalSlug        string    `json:"originalSlug" api:"required"`
	PublicationRevision int64     `json:"publicationRevision" api:"required"`
	PublishedVersion    int64     `json:"publishedVersion" api:"required"`
	SourceExecutionID   string    `json:"sourceExecutionId" api:"required" format:"uuid"`
	StartedAt           time.Time `json:"startedAt" api:"required" format:"date-time"`
	// Any of "pending", "running", "canary", "promoting", "repaired", "failed",
	// "escalated".
	Status string `json:"status" api:"required"`
	// Any of "script", "function".
	TargetKind string                               `json:"targetKind" api:"required"`
	Terminal   bool                                 `json:"terminal" api:"required"`
	UpdatedAt  time.Time                            `json:"updatedAt" api:"required" format:"date-time"`
	Verdict    RoutineRepairListResponseDataVerdict `json:"verdict" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID                  respjson.Field
		AgentID             respjson.Field
		AgentRunID          respjson.Field
		Attempt             respjson.Field
		CanaryRunID         respjson.Field
		CandidateSlug       respjson.Field
		CandidateVersion    respjson.Field
		ChatSessionID       respjson.Field
		CreatedAt           respjson.Field
		DeviceID            respjson.Field
		Episode             respjson.Field
		Error               respjson.Field
		FailedStepIndex     respjson.Field
		FailedVersion       respjson.Field
		FinishedAt          respjson.Field
		FlowID              respjson.Field
		FunctionID          respjson.Field
		MaxAttempts         respjson.Field
		OriginalSlug        respjson.Field
		PublicationRevision respjson.Field
		PublishedVersion    respjson.Field
		SourceExecutionID   respjson.Field
		StartedAt           respjson.Field
		Status              respjson.Field
		TargetKind          respjson.Field
		Terminal            respjson.Field
		UpdatedAt           respjson.Field
		Verdict             respjson.Field
		ExtraFields         map[string]respjson.Field
		raw                 string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineRepairListResponseData) RawJSON() string { return r.JSON.raw }
func (r *RoutineRepairListResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineRepairListResponseDataVerdict struct {
	// Any of "ok", "flaky", "broken".
	Outcome string `json:"outcome" api:"required"`
	Summary string `json:"summary" api:"required"`
	Reason  string `json:"reason"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Outcome     respjson.Field
		Summary     respjson.Field
		Reason      respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineRepairListResponseDataVerdict) RawJSON() string { return r.JSON.raw }
func (r *RoutineRepairListResponseDataVerdict) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineRepairGetParams struct {
	FlowID string `path:"flowId" api:"required" format:"uuid" json:"-"`
	paramObj
}
