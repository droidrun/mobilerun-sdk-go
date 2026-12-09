// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package mobilerun

import (
	"context"
	"net/http"
	"slices"

	"github.com/droidrun/mobilerun-sdk-go/v6/internal/apijson"
	shimjson "github.com/droidrun/mobilerun-sdk-go/v6/internal/encoding/json"
	"github.com/droidrun/mobilerun-sdk-go/v6/internal/requestconfig"
	"github.com/droidrun/mobilerun-sdk-go/v6/option"
	"github.com/droidrun/mobilerun-sdk-go/v6/packages/param"
)

// AIChatCompletionService contains methods and other services that help with
// interacting with the mobilerun API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewAIChatCompletionService] method instead.
type AIChatCompletionService struct {
	options []option.RequestOption
}

// NewAIChatCompletionService generates a new service that applies the given
// options to each request. These options are applied after the parent client's
// options (if there is one), and before any request-specific options.
func NewAIChatCompletionService(opts ...option.RequestOption) (r AIChatCompletionService) {
	r = AIChatCompletionService{}
	r.options = opts
	return
}

// OpenAI-compatible chat completions. Use an OpenAI client with
// `base_url=https://api.mobilerun.ai/v1/ai` and your Mobilerun API key; usage is
// billed to your organization. `model` must be one of `GET /v1/ai/models`. Message
// content may contain text, inline images (`data:` URLs) and inline audio. Scoped
// API keys need the `ai.create` permission.
func (r *AIChatCompletionService) New(ctx context.Context, body AIChatCompletionNewParams, opts ...option.RequestOption) (res *LlmProxyResponse, err error) {
	opts = slices.Concat(r.options, opts)
	path := "ai/chat/completions"
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodPost, path, body, &res, opts...)
	return res, err
}

// The property Model is required.
type LlmProxyRequestParam struct {
	Model       string          `json:"model" api:"required"`
	Stream      param.Opt[bool] `json:"stream,omitzero"`
	ExtraFields map[string]any  `json:"-"`
	paramObj
}

func (r LlmProxyRequestParam) MarshalJSON() (data []byte, err error) {
	type shadow LlmProxyRequestParam
	return param.MarshalWithExtras(r, (*shadow)(&r), r.ExtraFields)
}
func (r *LlmProxyRequestParam) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type LlmProxyResponse map[string]any

type AIChatCompletionNewParams struct {
	LlmProxyRequest LlmProxyRequestParam
	paramObj
}

func (r AIChatCompletionNewParams) MarshalJSON() (data []byte, err error) {
	return shimjson.Marshal(r.LlmProxyRequest)
}
func (r *AIChatCompletionNewParams) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}
