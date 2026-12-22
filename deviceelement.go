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
	"github.com/droidrun/mobilerun-sdk-go/v6/internal/requestconfig"
	"github.com/droidrun/mobilerun-sdk-go/v6/option"
	"github.com/droidrun/mobilerun-sdk-go/v6/packages/param"
	"github.com/droidrun/mobilerun-sdk-go/v6/packages/respjson"
)

// DeviceElementService contains methods and other services that help with
// interacting with the mobilerun API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewDeviceElementService] method instead.
type DeviceElementService struct {
	options []option.RequestOption
}

// NewDeviceElementService generates a new service that applies the given options
// to each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewDeviceElementService(opts ...option.RequestOption) (r DeviceElementService) {
	r = DeviceElementService{}
	r.options = opts
	return
}

// Find elements in the main accessibility tree using literal AND criteria. Returns
// pre-order matches and freshness metadata; optionally waits for at least one
// match. Does not search the keyboard tree or prove occlusion.
func (r *DeviceElementService) Find(ctx context.Context, deviceID string, params DeviceElementFindParams, opts ...option.RequestOption) (res *ElementFindResult, err error) {
	if !param.IsOmitted(params.XDeviceDisplayID) {
		opts = append(opts, option.WithHeader("X-Device-Display-ID", fmt.Sprintf("%v", params.XDeviceDisplayID.Value)))
	}
	opts = slices.Concat(r.options, opts)
	if deviceID == "" {
		err = errors.New("missing required deviceId parameter")
		return nil, err
	}
	path := fmt.Sprintf("devices/%s/elements/find", url.PathEscape(deviceID))
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, params, &res, opts...)
	return res, err
}

type ElementFindResult struct {
	Matches  []ElementMatch `json:"matches" api:"required"`
	WaitedMs int64          `json:"waitedMs" api:"required"`
	// A URL to the JSON Schema for this object.
	Schema         string `json:"$schema" format:"uri"`
	Degraded       bool   `json:"degraded"`
	DegradedReason string `json:"degradedReason"`
	SnapshotAgeMs  int64  `json:"snapshotAgeMs"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Matches        respjson.Field
		WaitedMs       respjson.Field
		Schema         respjson.Field
		Degraded       respjson.Field
		DegradedReason respjson.Field
		SnapshotAgeMs  respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ElementFindResult) RawJSON() string { return r.JSON.raw }
func (r *ElementFindResult) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ElementMatch struct {
	ID          string             `json:"id" api:"required"`
	Bounds      ElementMatchBounds `json:"bounds" api:"required"`
	Center      ElementMatchCenter `json:"center" api:"required"`
	ClassName   string             `json:"className" api:"required"`
	Description string             `json:"description" api:"required"`
	Enabled     bool               `json:"enabled" api:"required"`
	Hidden      bool               `json:"hidden" api:"required"`
	Offscreen   bool               `json:"offscreen" api:"required"`
	Text        string             `json:"text" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID          respjson.Field
		Bounds      respjson.Field
		Center      respjson.Field
		ClassName   respjson.Field
		Description respjson.Field
		Enabled     respjson.Field
		Hidden      respjson.Field
		Offscreen   respjson.Field
		Text        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ElementMatch) RawJSON() string { return r.JSON.raw }
func (r *ElementMatch) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ElementMatchBounds struct {
	Bottom int64 `json:"bottom" api:"required"`
	Left   int64 `json:"left" api:"required"`
	Right  int64 `json:"right" api:"required"`
	Top    int64 `json:"top" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Bottom      respjson.Field
		Left        respjson.Field
		Right       respjson.Field
		Top         respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ElementMatchBounds) RawJSON() string { return r.JSON.raw }
func (r *ElementMatchBounds) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type ElementMatchCenter struct {
	X int64 `json:"x" api:"required"`
	Y int64 `json:"y" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		X           respjson.Field
		Y           respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r ElementMatchCenter) RawJSON() string { return r.JSON.raw }
func (r *ElementMatchCenter) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DeviceElementFindParams struct {

	//
	// Request body variants
	//

	// This field is a request body variant, only one variant field can be set.
	OfObject *DeviceElementFindParamsBodyObject `json:",inline"`
	// This field is a request body variant, only one variant field can be set.
	OfDeviceElementFindsBodyObject2 *DeviceElementFindParamsBodyObject2 `json:",inline"`
	// This field is a request body variant, only one variant field can be set.
	OfDeviceElementFindsBodyObject3 *DeviceElementFindParamsBodyObject3 `json:",inline"`
	// This field is a request body variant, only one variant field can be set.
	OfDeviceElementFindsBodyObject4 *DeviceElementFindParamsBodyObject4 `json:",inline"`
	// This field is a request body variant, only one variant field can be set.
	OfDeviceElementFindsBodyObject5 *DeviceElementFindParamsBodyObject5 `json:",inline"`
	// This field is a request body variant, only one variant field can be set.
	OfDeviceElementFindsBodyObject6 *DeviceElementFindParamsBodyObject6 `json:",inline"`

	XDeviceDisplayID param.Opt[int64] `header:"X-Device-Display-ID,omitzero" json:"-"`
	paramObj
}

func (u DeviceElementFindParams) MarshalJSON() ([]byte, error) {
	return param.MarshalUnion(u, u.OfObject,
		u.OfDeviceElementFindsBodyObject2,
		u.OfDeviceElementFindsBodyObject3,
		u.OfDeviceElementFindsBodyObject4,
		u.OfDeviceElementFindsBodyObject5,
		u.OfDeviceElementFindsBodyObject6)
}
func (r *DeviceElementFindParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property Text is required.
type DeviceElementFindParamsBodyObject struct {
	// Literal criterion; all supplied criteria are ANDed. Contains criteria are
	// case-insensitive substrings.
	Text string `json:"text" api:"required"`
	// Literal criterion; all supplied criteria are ANDed. Contains criteria are
	// case-insensitive substrings.
	ID param.Opt[string] `json:"id,omitzero"`
	// Literal criterion; all supplied criteria are ANDed. Contains criteria are
	// case-insensitive substrings.
	AnyContains param.Opt[string] `json:"anyContains,omitzero"`
	// Literal criterion; all supplied criteria are ANDed. Contains criteria are
	// case-insensitive substrings.
	Description param.Opt[string] `json:"description,omitzero"`
	// Literal criterion; all supplied criteria are ANDed. Contains criteria are
	// case-insensitive substrings.
	DescriptionContains param.Opt[string] `json:"descriptionContains,omitzero"`
	// Zero-based pre-order index among matches, after onScreen filtering where
	// applicable.
	Index param.Opt[int64] `json:"index,omitzero"`
	Limit param.Opt[int64] `json:"limit,omitzero"`
	// Filter to valid bounds intersecting the screen and enclosing scroll containers.
	// Does not prove visibility or enabled state.
	OnScreen param.Opt[bool] `json:"onScreen,omitzero"`
	// Literal criterion; all supplied criteria are ANDed. Contains criteria are
	// case-insensitive substrings.
	TextContains param.Opt[string] `json:"textContains,omitzero"`
	// Lookup budget including state reads. 0 means one read (at most 10 seconds);
	// positive values wait 250 ms between reads. The input acknowledgement is
	// separate.
	WaitMs param.Opt[int64] `json:"waitMs,omitzero"`
	paramObj
}

func (r DeviceElementFindParamsBodyObject) MarshalJSON() (data []byte, err error) {
	type shadow DeviceElementFindParamsBodyObject
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DeviceElementFindParamsBodyObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property ID is required.
type DeviceElementFindParamsBodyObject2 struct {
	// Literal criterion; all supplied criteria are ANDed. Contains criteria are
	// case-insensitive substrings.
	ID string `json:"id" api:"required"`
	// Literal criterion; all supplied criteria are ANDed. Contains criteria are
	// case-insensitive substrings.
	AnyContains param.Opt[string] `json:"anyContains,omitzero"`
	// Literal criterion; all supplied criteria are ANDed. Contains criteria are
	// case-insensitive substrings.
	Description param.Opt[string] `json:"description,omitzero"`
	// Literal criterion; all supplied criteria are ANDed. Contains criteria are
	// case-insensitive substrings.
	DescriptionContains param.Opt[string] `json:"descriptionContains,omitzero"`
	// Zero-based pre-order index among matches, after onScreen filtering where
	// applicable.
	Index param.Opt[int64] `json:"index,omitzero"`
	Limit param.Opt[int64] `json:"limit,omitzero"`
	// Filter to valid bounds intersecting the screen and enclosing scroll containers.
	// Does not prove visibility or enabled state.
	OnScreen param.Opt[bool] `json:"onScreen,omitzero"`
	// Literal criterion; all supplied criteria are ANDed. Contains criteria are
	// case-insensitive substrings.
	Text param.Opt[string] `json:"text,omitzero"`
	// Literal criterion; all supplied criteria are ANDed. Contains criteria are
	// case-insensitive substrings.
	TextContains param.Opt[string] `json:"textContains,omitzero"`
	// Lookup budget including state reads. 0 means one read (at most 10 seconds);
	// positive values wait 250 ms between reads. The input acknowledgement is
	// separate.
	WaitMs param.Opt[int64] `json:"waitMs,omitzero"`
	paramObj
}

func (r DeviceElementFindParamsBodyObject2) MarshalJSON() (data []byte, err error) {
	type shadow DeviceElementFindParamsBodyObject2
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DeviceElementFindParamsBodyObject2) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property Description is required.
type DeviceElementFindParamsBodyObject3 struct {
	// Literal criterion; all supplied criteria are ANDed. Contains criteria are
	// case-insensitive substrings.
	Description string `json:"description" api:"required"`
	// Literal criterion; all supplied criteria are ANDed. Contains criteria are
	// case-insensitive substrings.
	ID param.Opt[string] `json:"id,omitzero"`
	// Literal criterion; all supplied criteria are ANDed. Contains criteria are
	// case-insensitive substrings.
	AnyContains param.Opt[string] `json:"anyContains,omitzero"`
	// Literal criterion; all supplied criteria are ANDed. Contains criteria are
	// case-insensitive substrings.
	DescriptionContains param.Opt[string] `json:"descriptionContains,omitzero"`
	// Zero-based pre-order index among matches, after onScreen filtering where
	// applicable.
	Index param.Opt[int64] `json:"index,omitzero"`
	Limit param.Opt[int64] `json:"limit,omitzero"`
	// Filter to valid bounds intersecting the screen and enclosing scroll containers.
	// Does not prove visibility or enabled state.
	OnScreen param.Opt[bool] `json:"onScreen,omitzero"`
	// Literal criterion; all supplied criteria are ANDed. Contains criteria are
	// case-insensitive substrings.
	Text param.Opt[string] `json:"text,omitzero"`
	// Literal criterion; all supplied criteria are ANDed. Contains criteria are
	// case-insensitive substrings.
	TextContains param.Opt[string] `json:"textContains,omitzero"`
	// Lookup budget including state reads. 0 means one read (at most 10 seconds);
	// positive values wait 250 ms between reads. The input acknowledgement is
	// separate.
	WaitMs param.Opt[int64] `json:"waitMs,omitzero"`
	paramObj
}

func (r DeviceElementFindParamsBodyObject3) MarshalJSON() (data []byte, err error) {
	type shadow DeviceElementFindParamsBodyObject3
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DeviceElementFindParamsBodyObject3) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property TextContains is required.
type DeviceElementFindParamsBodyObject4 struct {
	// Literal criterion; all supplied criteria are ANDed. Contains criteria are
	// case-insensitive substrings.
	TextContains string `json:"textContains" api:"required"`
	// Literal criterion; all supplied criteria are ANDed. Contains criteria are
	// case-insensitive substrings.
	ID param.Opt[string] `json:"id,omitzero"`
	// Literal criterion; all supplied criteria are ANDed. Contains criteria are
	// case-insensitive substrings.
	AnyContains param.Opt[string] `json:"anyContains,omitzero"`
	// Literal criterion; all supplied criteria are ANDed. Contains criteria are
	// case-insensitive substrings.
	Description param.Opt[string] `json:"description,omitzero"`
	// Literal criterion; all supplied criteria are ANDed. Contains criteria are
	// case-insensitive substrings.
	DescriptionContains param.Opt[string] `json:"descriptionContains,omitzero"`
	// Zero-based pre-order index among matches, after onScreen filtering where
	// applicable.
	Index param.Opt[int64] `json:"index,omitzero"`
	Limit param.Opt[int64] `json:"limit,omitzero"`
	// Filter to valid bounds intersecting the screen and enclosing scroll containers.
	// Does not prove visibility or enabled state.
	OnScreen param.Opt[bool] `json:"onScreen,omitzero"`
	// Literal criterion; all supplied criteria are ANDed. Contains criteria are
	// case-insensitive substrings.
	Text param.Opt[string] `json:"text,omitzero"`
	// Lookup budget including state reads. 0 means one read (at most 10 seconds);
	// positive values wait 250 ms between reads. The input acknowledgement is
	// separate.
	WaitMs param.Opt[int64] `json:"waitMs,omitzero"`
	paramObj
}

func (r DeviceElementFindParamsBodyObject4) MarshalJSON() (data []byte, err error) {
	type shadow DeviceElementFindParamsBodyObject4
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DeviceElementFindParamsBodyObject4) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property DescriptionContains is required.
type DeviceElementFindParamsBodyObject5 struct {
	// Literal criterion; all supplied criteria are ANDed. Contains criteria are
	// case-insensitive substrings.
	DescriptionContains string `json:"descriptionContains" api:"required"`
	// Literal criterion; all supplied criteria are ANDed. Contains criteria are
	// case-insensitive substrings.
	ID param.Opt[string] `json:"id,omitzero"`
	// Literal criterion; all supplied criteria are ANDed. Contains criteria are
	// case-insensitive substrings.
	AnyContains param.Opt[string] `json:"anyContains,omitzero"`
	// Literal criterion; all supplied criteria are ANDed. Contains criteria are
	// case-insensitive substrings.
	Description param.Opt[string] `json:"description,omitzero"`
	// Zero-based pre-order index among matches, after onScreen filtering where
	// applicable.
	Index param.Opt[int64] `json:"index,omitzero"`
	Limit param.Opt[int64] `json:"limit,omitzero"`
	// Filter to valid bounds intersecting the screen and enclosing scroll containers.
	// Does not prove visibility or enabled state.
	OnScreen param.Opt[bool] `json:"onScreen,omitzero"`
	// Literal criterion; all supplied criteria are ANDed. Contains criteria are
	// case-insensitive substrings.
	Text param.Opt[string] `json:"text,omitzero"`
	// Literal criterion; all supplied criteria are ANDed. Contains criteria are
	// case-insensitive substrings.
	TextContains param.Opt[string] `json:"textContains,omitzero"`
	// Lookup budget including state reads. 0 means one read (at most 10 seconds);
	// positive values wait 250 ms between reads. The input acknowledgement is
	// separate.
	WaitMs param.Opt[int64] `json:"waitMs,omitzero"`
	paramObj
}

func (r DeviceElementFindParamsBodyObject5) MarshalJSON() (data []byte, err error) {
	type shadow DeviceElementFindParamsBodyObject5
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DeviceElementFindParamsBodyObject5) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// The property AnyContains is required.
type DeviceElementFindParamsBodyObject6 struct {
	// Literal criterion; all supplied criteria are ANDed. Contains criteria are
	// case-insensitive substrings.
	AnyContains string `json:"anyContains" api:"required"`
	// Literal criterion; all supplied criteria are ANDed. Contains criteria are
	// case-insensitive substrings.
	ID param.Opt[string] `json:"id,omitzero"`
	// Literal criterion; all supplied criteria are ANDed. Contains criteria are
	// case-insensitive substrings.
	Description param.Opt[string] `json:"description,omitzero"`
	// Literal criterion; all supplied criteria are ANDed. Contains criteria are
	// case-insensitive substrings.
	DescriptionContains param.Opt[string] `json:"descriptionContains,omitzero"`
	// Zero-based pre-order index among matches, after onScreen filtering where
	// applicable.
	Index param.Opt[int64] `json:"index,omitzero"`
	Limit param.Opt[int64] `json:"limit,omitzero"`
	// Filter to valid bounds intersecting the screen and enclosing scroll containers.
	// Does not prove visibility or enabled state.
	OnScreen param.Opt[bool] `json:"onScreen,omitzero"`
	// Literal criterion; all supplied criteria are ANDed. Contains criteria are
	// case-insensitive substrings.
	Text param.Opt[string] `json:"text,omitzero"`
	// Literal criterion; all supplied criteria are ANDed. Contains criteria are
	// case-insensitive substrings.
	TextContains param.Opt[string] `json:"textContains,omitzero"`
	// Lookup budget including state reads. 0 means one read (at most 10 seconds);
	// positive values wait 250 ms between reads. The input acknowledgement is
	// separate.
	WaitMs param.Opt[int64] `json:"waitMs,omitzero"`
	paramObj
}

func (r DeviceElementFindParamsBodyObject6) MarshalJSON() (data []byte, err error) {
	type shadow DeviceElementFindParamsBodyObject6
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DeviceElementFindParamsBodyObject6) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
