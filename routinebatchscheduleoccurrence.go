// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package mobilerun

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"

	"github.com/droidrun/mobilerun-sdk-go/v6/internal/apijson"
	"github.com/droidrun/mobilerun-sdk-go/v6/internal/apiquery"
	"github.com/droidrun/mobilerun-sdk-go/v6/internal/requestconfig"
	"github.com/droidrun/mobilerun-sdk-go/v6/option"
	"github.com/droidrun/mobilerun-sdk-go/v6/packages/pagination"
	"github.com/droidrun/mobilerun-sdk-go/v6/packages/param"
	"github.com/droidrun/mobilerun-sdk-go/v6/packages/respjson"
)

// RoutineBatchScheduleOccurrenceService contains methods and other services that
// help with interacting with the mobilerun API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewRoutineBatchScheduleOccurrenceService] method instead.
type RoutineBatchScheduleOccurrenceService struct {
	options []option.RequestOption
}

// NewRoutineBatchScheduleOccurrenceService generates a new service that applies
// the given options to each request. These options are applied after the parent
// client's options (if there is one), and before any request-specific options.
func NewRoutineBatchScheduleOccurrenceService(opts ...option.RequestOption) (r RoutineBatchScheduleOccurrenceService) {
	r = RoutineBatchScheduleOccurrenceService{}
	r.options = opts
	return
}

// Only planned, paused or skipped occurrences within their starting deadline are
// editable.
func (r *RoutineBatchScheduleOccurrenceService) Update(ctx context.Context, occurrenceID string, params RoutineBatchScheduleOccurrenceUpdateParams, opts ...option.RequestOption) (res *RoutineBatchScheduleOccurrenceUpdateResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if params.FlowID == "" {
		err = errors.New("missing required flowId parameter")
		return nil, err
	}
	if params.ScheduleID == "" {
		err = errors.New("missing required scheduleId parameter")
		return nil, err
	}
	if occurrenceID == "" {
		err = errors.New("missing required occurrenceId parameter")
		return nil, err
	}
	path := fmt.Sprintf("routines/%s/batch-schedules/%s/occurrences/%s", params.FlowID, params.ScheduleID, occurrenceID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPatch, path, params, &res, opts...)
	return res, err
}

// Upcoming editable occurrences by default, ordered by nominal time. Use
// status=all for history.
func (r *RoutineBatchScheduleOccurrenceService) List(ctx context.Context, scheduleID string, params RoutineBatchScheduleOccurrenceListParams, opts ...option.RequestOption) (res *pagination.Page[BatchScheduleOccurrence], err error) {
	var raw *http.Response
	opts = slices.Concat(r.options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	if params.FlowID == "" {
		err = errors.New("missing required flowId parameter")
		return nil, err
	}
	if scheduleID == "" {
		err = errors.New("missing required scheduleId parameter")
		return nil, err
	}
	path := fmt.Sprintf("routines/%s/batch-schedules/%s/occurrences", params.FlowID, scheduleID)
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

// Upcoming editable occurrences by default, ordered by nominal time. Use
// status=all for history.
func (r *RoutineBatchScheduleOccurrenceService) ListAutoPaging(ctx context.Context, scheduleID string, params RoutineBatchScheduleOccurrenceListParams, opts ...option.RequestOption) *pagination.PageAutoPager[BatchScheduleOccurrence] {
	return pagination.NewPageAutoPager(r.List(ctx, scheduleID, params, opts...))
}

type RoutineBatchScheduleOccurrenceUpdateResponse struct {
	Data BatchScheduleOccurrence `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineBatchScheduleOccurrenceUpdateResponse) RawJSON() string { return r.JSON.raw }
func (r *RoutineBatchScheduleOccurrenceUpdateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineBatchScheduleOccurrenceUpdateParams struct {
	FlowID     string `path:"flowId" api:"required" format:"uuid" json:"-"`
	ScheduleID string `path:"scheduleId" api:"required" format:"uuid" json:"-"`
	// Any of "planned", "paused", "skipped".
	Status RoutineBatchScheduleOccurrenceUpdateParamsStatus `json:"status,omitzero" api:"required"`
	paramObj
}

func (r RoutineBatchScheduleOccurrenceUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow RoutineBatchScheduleOccurrenceUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineBatchScheduleOccurrenceUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineBatchScheduleOccurrenceUpdateParamsStatus string

const (
	RoutineBatchScheduleOccurrenceUpdateParamsStatusPlanned RoutineBatchScheduleOccurrenceUpdateParamsStatus = "planned"
	RoutineBatchScheduleOccurrenceUpdateParamsStatusPaused  RoutineBatchScheduleOccurrenceUpdateParamsStatus = "paused"
	RoutineBatchScheduleOccurrenceUpdateParamsStatusSkipped RoutineBatchScheduleOccurrenceUpdateParamsStatus = "skipped"
)

type RoutineBatchScheduleOccurrenceListParams struct {
	FlowID   string           `path:"flowId" api:"required" format:"uuid" json:"-"`
	Page     param.Opt[int64] `query:"page,omitzero" json:"-"`
	PageSize param.Opt[int64] `query:"pageSize,omitzero" json:"-"`
	// Any of "upcoming", "all".
	Status RoutineBatchScheduleOccurrenceListParamsStatus `query:"status,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [RoutineBatchScheduleOccurrenceListParams]'s query
// parameters as `url.Values`.
func (r RoutineBatchScheduleOccurrenceListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type RoutineBatchScheduleOccurrenceListParamsStatus string

const (
	RoutineBatchScheduleOccurrenceListParamsStatusUpcoming RoutineBatchScheduleOccurrenceListParamsStatus = "upcoming"
	RoutineBatchScheduleOccurrenceListParamsStatusAll      RoutineBatchScheduleOccurrenceListParamsStatus = "all"
)
