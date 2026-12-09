// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package mobilerun

import (
	"context"
	"net/http"
	"slices"

	"github.com/droidrun/mobilerun-sdk-go/v6/internal/apijson"
	"github.com/droidrun/mobilerun-sdk-go/v6/internal/requestconfig"
	"github.com/droidrun/mobilerun-sdk-go/v6/option"
	"github.com/droidrun/mobilerun-sdk-go/v6/packages/param"
	"github.com/droidrun/mobilerun-sdk-go/v6/packages/respjson"
)

// DeviceIdleTimeoutService contains methods and other services that help with
// interacting with the mobilerun API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewDeviceIdleTimeoutService] method instead.
type DeviceIdleTimeoutService struct {
	options []option.RequestOption
}

// NewDeviceIdleTimeoutService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewDeviceIdleTimeoutService(opts ...option.RequestOption) (r DeviceIdleTimeoutService) {
	r = DeviceIdleTimeoutService{}
	r.options = opts
	return
}

// Returns the workspace's idle timeout for pay-as-you-go devices that have no idle
// setting of their own: `minutes` is `0` (auto-stop off), 5 to 240, or `null` when
// the workspace has none and the platform default applies. `defaultMinutes` is the
// platform default (`0` = none). A device's own setting always wins over the
// workspace setting.
func (r *DeviceIdleTimeoutService) Get(ctx context.Context, opts ...option.RequestOption) (res *DeviceIdleTimeoutGetResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "devices/idle-timeout"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Sets the idle timeout for all pay-as-you-go devices of the workspace that have
// no idle setting of their own, including devices created later. `minutes` between
// 5 and 240 sets a custom timeout; `0` turns auto-stop off for them; `null`
// removes the workspace setting, so the platform default applies again. Other
// values return 422. A device's own setting (PUT /devices/{deviceId}/idle-timeout)
// always wins. Devices whose timer is on after the change start counting idleness
// afresh, so none is stopped because of time idle before the change.
func (r *DeviceIdleTimeoutService) Update(ctx context.Context, body DeviceIdleTimeoutUpdateParams, opts ...option.RequestOption) (res *DeviceIdleTimeoutUpdateResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "devices/idle-timeout"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPut, path, body, &res, opts...)
	return res, err
}

type DeviceIdleTimeoutGetResponse struct {
	// The platform default idle timeout in minutes that applies while the workspace
	// has no setting; 0 = no default.
	DefaultMinutes int64 `json:"defaultMinutes" api:"required"`
	// The workspace's own idle timeout in minutes: 0 = auto-stop off, 5 to 240 =
	// custom, null = not set (the platform default applies).
	Minutes int64 `json:"minutes" api:"required"`
	// A URL to the JSON Schema for this object.
	Schema string `json:"$schema" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DefaultMinutes respjson.Field
		Minutes        respjson.Field
		Schema         respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DeviceIdleTimeoutGetResponse) RawJSON() string { return r.JSON.raw }
func (r *DeviceIdleTimeoutGetResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DeviceIdleTimeoutUpdateResponse struct {
	// The platform default idle timeout in minutes that applies while the workspace
	// has no setting; 0 = no default.
	DefaultMinutes int64 `json:"defaultMinutes" api:"required"`
	// The workspace's own idle timeout in minutes: 0 = auto-stop off, 5 to 240 =
	// custom, null = not set (the platform default applies).
	Minutes int64 `json:"minutes" api:"required"`
	// A URL to the JSON Schema for this object.
	Schema string `json:"$schema" format:"uri"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		DefaultMinutes respjson.Field
		Minutes        respjson.Field
		Schema         respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r DeviceIdleTimeoutUpdateResponse) RawJSON() string { return r.JSON.raw }
func (r *DeviceIdleTimeoutUpdateResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type DeviceIdleTimeoutUpdateParams struct {
	// Minutes without client activity after which pay-as-you-go devices of the
	// workspace without their own idle setting are stopped automatically: 5 to 240
	// sets a custom timeout, 0 turns auto-stop off for them, null removes the
	// workspace setting so the platform default applies again (if any). 1 to 4 are
	// rejected.
	Minutes param.Opt[int64] `json:"minutes,omitzero" api:"required"`
	paramObj
}

func (r DeviceIdleTimeoutUpdateParams) MarshalJSON() (data []byte, err error) {
	type shadow DeviceIdleTimeoutUpdateParams
	return param.MarshalObject(r, (*shadow)(&r))
}
func (r *DeviceIdleTimeoutUpdateParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
