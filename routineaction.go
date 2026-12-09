// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package mobilerun

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"

	"github.com/droidrun/mobilerun-sdk-go/v6/internal/apijson"
	"github.com/droidrun/mobilerun-sdk-go/v6/internal/requestconfig"
	"github.com/droidrun/mobilerun-sdk-go/v6/option"
	"github.com/droidrun/mobilerun-sdk-go/v6/packages/param"
	"github.com/droidrun/mobilerun-sdk-go/v6/packages/respjson"
)

// RoutineActionService contains methods and other services that help with
// interacting with the mobilerun API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewRoutineActionService] method instead.
type RoutineActionService struct {
	options []option.RequestOption
}

// NewRoutineActionService generates a new service that applies the given options
// to each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewRoutineActionService(opts ...option.RequestOption) (r RoutineActionService) {
	r = RoutineActionService{}
	r.options = opts
	return
}

// Append a single action to a flow at the given `position`, optionally nesting it
// under a `parentFlowActionId` or supplying its own `children`. Supports a
// `nameOverride`, param `overrides`, and `continueOnError`. Returns 404 if the
// flow does not exist.
//
// Supports an optional `Idempotency-Key` header (1-255 printable ASCII
// characters). Replays with the same key and an identical body return the original
// 201; a changed body under the same key returns 422 `idempotency_key_reused`.
func (r *RoutineActionService) New(ctx context.Context, flowID string, body RoutineActionNewParams, opts ...option.RequestOption) (res *RoutineActionNewResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if flowID == "" {
		err = errors.New("missing required flowId parameter")
		return nil, err
	}
	path := fmt.Sprintf("routines/%s/actions", flowID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// Return the ordered list of actions attached to a flow, including any nested
// child actions. Returns 404 if the flow does not exist.
func (r *RoutineActionService) List(ctx context.Context, flowID string, opts ...option.RequestOption) (res *RoutineActionListResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if flowID == "" {
		err = errors.New("missing required flowId parameter")
		return nil, err
	}
	path := fmt.Sprintf("routines/%s/actions", flowID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Remove a single action from a flow by its `flowActionId`. Returns 404 if the
// flow or flow action does not exist.
func (r *RoutineActionService) Delete(ctx context.Context, flowActionID string, body RoutineActionDeleteParams, opts ...option.RequestOption) (res *RoutineActionDeleteResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if body.FlowID == "" {
		err = errors.New("missing required flowId parameter")
		return nil, err
	}
	if flowActionID == "" {
		err = errors.New("missing required flowActionId parameter")
		return nil, err
	}
	path := fmt.Sprintf("routines/%s/actions/%s", body.FlowID, flowActionID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodDelete, path, nil, &res, opts...)
	return res, err
}

// Replace a flow's entire action list with the supplied set (at least one
// required). Each action references an `actionId` and a unique `position`, and may
// include nested `children`, a `nameOverride`, param `overrides`, and a
// `continueOnError` flag. Returns 404 if the flow does not exist.
func (r *RoutineActionService) Replace(ctx context.Context, flowID string, body RoutineActionReplaceParams, opts ...option.RequestOption) (res *RoutineActionReplaceResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if flowID == "" {
		err = errors.New("missing required flowId parameter")
		return nil, err
	}
	path := fmt.Sprintf("routines/%s/actions", flowID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, body, &res, opts...)
	return res, err
}

type RoutineActionNewResponse struct {
	Data FlowAction `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineActionNewResponse) RawJSON() string { return r.JSON.raw }
func (r *RoutineActionNewResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineActionListResponse struct {
	Data []FlowAction `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineActionListResponse) RawJSON() string { return r.JSON.raw }
func (r *RoutineActionListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineActionDeleteResponse struct {
	Message string `json:"message" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Message     respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineActionDeleteResponse) RawJSON() string { return r.JSON.raw }
func (r *RoutineActionDeleteResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineActionReplaceResponse struct {
	Data []FlowAction `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r RoutineActionReplaceResponse) RawJSON() string { return r.JSON.raw }
func (r *RoutineActionReplaceResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineActionNewParams struct {
	ActionID           string            `json:"actionId" api:"required" format:"uuid"`
	Position           int64             `json:"position" api:"required"`
	ParentFlowActionID param.Opt[string] `json:"parentFlowActionId,omitzero" format:"uuid"`
	ContinueOnError    param.Opt[bool]   `json:"continueOnError,omitzero"`
	// Stable identifier used by template resolution v2+ to address this step as
	// {{key.field}}. Omitted keys are derived from the step name whenever a flow is
	// created. For template resolution v3, replacing an existing flow's full action
	// tree requires every step to carry an explicit key — a missing key is rejected
	// there, not derived, so a name change can never silently move a step's key.
	Key               param.Opt[string]               `json:"key,omitzero"`
	NameOverride      param.Opt[string]               `json:"nameOverride,omitzero"`
	RecordingEnabled  param.Opt[bool]                 `json:"recordingEnabled,omitzero"`
	OverridesProperty RoutineActionNewParamsOverrides `json:"overrides,omitzero"`
	Children          []RoutineActionNewParamsChild   `json:"children,omitzero"`
	paramObj
}

func (r RoutineActionNewParams) MarshalJSON() (data []byte, err error) {
	type shadow RoutineActionNewParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineActionNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties ActionID, Position are required.
type RoutineActionNewParamsChild struct {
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
	OverridesProperty RoutineActionNewParamsChildOverrides `json:"overrides,omitzero"`
	paramObj
}

func (r RoutineActionNewParamsChild) MarshalJSON() (data []byte, err error) {
	type shadow RoutineActionNewParamsChild
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineActionNewParamsChild) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineActionNewParamsChildOverrides struct {
	Params map[string]any `json:"params,omitzero"`
	paramObj
}

func (r RoutineActionNewParamsChildOverrides) MarshalJSON() (data []byte, err error) {
	type shadow RoutineActionNewParamsChildOverrides
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineActionNewParamsChildOverrides) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineActionNewParamsOverrides struct {
	Params map[string]any `json:"params,omitzero"`
	paramObj
}

func (r RoutineActionNewParamsOverrides) MarshalJSON() (data []byte, err error) {
	type shadow RoutineActionNewParamsOverrides
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineActionNewParamsOverrides) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineActionDeleteParams struct {
	FlowID string `path:"flowId" api:"required" format:"uuid" json:"-"`
	paramObj
}

type RoutineActionReplaceParams struct {
	Actions []RoutineActionReplaceParamsAction `json:"actions,omitzero" api:"required"`
	paramObj
}

func (r RoutineActionReplaceParams) MarshalJSON() (data []byte, err error) {
	type shadow RoutineActionReplaceParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineActionReplaceParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties ActionID, Position are required.
type RoutineActionReplaceParamsAction struct {
	ActionID        string          `json:"actionId" api:"required" format:"uuid"`
	Position        int64           `json:"position" api:"required"`
	ContinueOnError param.Opt[bool] `json:"continueOnError,omitzero"`
	// Stable identifier used by template resolution v2+ to address this step as
	// {{key.field}}. Omitted keys are derived from the step name whenever a flow is
	// created. For template resolution v3, replacing an existing flow's full action
	// tree requires every step to carry an explicit key — a missing key is rejected
	// there, not derived, so a name change can never silently move a step's key.
	Key               param.Opt[string]                         `json:"key,omitzero"`
	NameOverride      param.Opt[string]                         `json:"nameOverride,omitzero"`
	RecordingEnabled  param.Opt[bool]                           `json:"recordingEnabled,omitzero"`
	OverridesProperty RoutineActionReplaceParamsActionOverrides `json:"overrides,omitzero"`
	Children          []RoutineActionReplaceParamsActionChild   `json:"children,omitzero"`
	paramObj
}

func (r RoutineActionReplaceParamsAction) MarshalJSON() (data []byte, err error) {
	type shadow RoutineActionReplaceParamsAction
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineActionReplaceParamsAction) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The properties ActionID, Position are required.
type RoutineActionReplaceParamsActionChild struct {
	ActionID        string          `json:"actionId" api:"required" format:"uuid"`
	Position        int64           `json:"position" api:"required"`
	ContinueOnError param.Opt[bool] `json:"continueOnError,omitzero"`
	// Stable identifier used by template resolution v2+ to address this step as
	// {{key.field}}. Omitted keys are derived from the step name whenever a flow is
	// created. For template resolution v3, replacing an existing flow's full action
	// tree requires every step to carry an explicit key — a missing key is rejected
	// there, not derived, so a name change can never silently move a step's key.
	Key               param.Opt[string]                              `json:"key,omitzero"`
	NameOverride      param.Opt[string]                              `json:"nameOverride,omitzero"`
	RecordingEnabled  param.Opt[bool]                                `json:"recordingEnabled,omitzero"`
	OverridesProperty RoutineActionReplaceParamsActionChildOverrides `json:"overrides,omitzero"`
	paramObj
}

func (r RoutineActionReplaceParamsActionChild) MarshalJSON() (data []byte, err error) {
	type shadow RoutineActionReplaceParamsActionChild
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineActionReplaceParamsActionChild) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineActionReplaceParamsActionChildOverrides struct {
	Params map[string]any `json:"params,omitzero"`
	paramObj
}

func (r RoutineActionReplaceParamsActionChildOverrides) MarshalJSON() (data []byte, err error) {
	type shadow RoutineActionReplaceParamsActionChildOverrides
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineActionReplaceParamsActionChildOverrides) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type RoutineActionReplaceParamsActionOverrides struct {
	Params map[string]any `json:"params,omitzero"`
	paramObj
}

func (r RoutineActionReplaceParamsActionOverrides) MarshalJSON() (data []byte, err error) {
	type shadow RoutineActionReplaceParamsActionOverrides
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *RoutineActionReplaceParamsActionOverrides) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
