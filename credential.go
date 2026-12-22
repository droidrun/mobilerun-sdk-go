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

	"github.com/droidrun/mobilerun-sdk-go/v6/internal/apijson"
	"github.com/droidrun/mobilerun-sdk-go/v6/internal/apiquery"
	"github.com/droidrun/mobilerun-sdk-go/v6/internal/requestconfig"
	"github.com/droidrun/mobilerun-sdk-go/v6/option"
	"github.com/droidrun/mobilerun-sdk-go/v6/packages/pagination"
	"github.com/droidrun/mobilerun-sdk-go/v6/packages/param"
	"github.com/droidrun/mobilerun-sdk-go/v6/packages/respjson"
)

// CredentialService contains methods and other services that help with interacting
// with the mobilerun API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewCredentialService] method instead.
type CredentialService struct {
	options     []option.RequestOption
	Packages    CredentialPackageService
	Onepassword CredentialOnepasswordService
}

// NewCredentialService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewCredentialService(opts ...option.RequestOption) (r CredentialService) {
	r = CredentialService{}
	r.options = opts
	r.Packages = NewCredentialPackageService(opts...)
	r.Onepassword = NewCredentialOnepasswordService(opts...)
	return
}

// Returns one credential by its id: package, name, label and the field types,
// never values. Unknown ids and ids of another owner answer 404.
func (r *CredentialService) Get(ctx context.Context, credentialID string, opts ...option.RequestOption) (res *CredentialGetResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if credentialID == "" {
		err = errors.New("missing required credentialId parameter")
		return nil, err
	}
	path := fmt.Sprintf("credentials/%s", credentialID)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, nil, &res, opts...)
	return res, err
}

// Returns a paginated list of all credentials belonging to the authenticated user
// across every package. Accepts standard pagination query parameters and responds
// with the credential items plus pagination metadata. Use values=false to list
// native fields without values.
func (r *CredentialService) List(ctx context.Context, query CredentialListParams, opts ...option.RequestOption) (res *pagination.Page[CredentialListResponse], err error) {
	var raw *http.Response
	opts = slices.Concat(r.options, opts)
	opts = append([]option.RequestOption{option.WithResponseInto(&raw)}, opts...)
	path := "credentials"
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

// Returns a paginated list of all credentials belonging to the authenticated user
// across every package. Accepts standard pagination query parameters and responds
// with the credential items plus pagination metadata. Use values=false to list
// native fields without values.
func (r *CredentialService) ListAutoPaging(ctx context.Context, query CredentialListParams, opts ...option.RequestOption) *pagination.PageAutoPager[CredentialListResponse] {
	return pagination.NewPageAutoPager(r.List(ctx, query, opts...))
}

// Returns the credential by id reduced to the one field of the given `fieldType`,
// with its value. Only credentials with values stored in Mobilerun are served: 404
// when the id is unknown, belongs to another owner, the credential is linked
// (1Password or wallet), or has no such field. `app` (required) is the app package
// in the foreground: the owner compares it, in the stored folder form, with the
// credential's package and answers 409 credential_app_mismatch without a value
// unless it matches or the credential is in all_apps; payment cards are always
// refused with 409. Every call writes an identifiers-only audit log line, and a
// refusal a second one.
func (r *CredentialService) GetField(ctx context.Context, fieldType CredentialGetFieldParamsFieldType, params CredentialGetFieldParams, opts ...option.RequestOption) (res *CredentialGetFieldResponse, err error) {
	opts = slices.Concat(r.options, opts)
	if params.CredentialID == "" {
		err = errors.New("missing required credentialId parameter")
		return nil, err
	}
	path := fmt.Sprintf("credentials/%s/fields/%v", params.CredentialID, fieldType)
	err = requestconfig.ExecuteNewRequest(ctx, http.MethodGet, path, params, &res, opts...)
	return res, err
}

type Credential struct {
	ID             string            `json:"id" api:"required" format:"uuid"`
	CreatedBy      string            `json:"createdBy" api:"required"`
	CredentialName string            `json:"credentialName" api:"required"`
	Fields         []CredentialField `json:"fields" api:"required"`
	OwnerID        string            `json:"ownerId" api:"required"`
	PackageName    string            `json:"packageName" api:"required"`
	// Opaque legacy pair reference; not a physical storage address.
	//
	// Deprecated: deprecated
	SecretPath string `json:"secretPath" api:"required"`
	// Deprecated: use createdBy (same value — the creating actor). Null for
	// credentials created before rollout.
	//
	// Deprecated: deprecated
	UserID string              `json:"userId" api:"required"`
	Label  string              `json:"label"`
	Link   CredentialLinkUnion `json:"link"`
	// Any of "mobilerun", "onepassword", "wallet".
	Source CredentialSource `json:"source"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID             respjson.Field
		CreatedBy      respjson.Field
		CredentialName respjson.Field
		Fields         respjson.Field
		OwnerID        respjson.Field
		PackageName    respjson.Field
		SecretPath     respjson.Field
		UserID         respjson.Field
		Label          respjson.Field
		Link           respjson.Field
		Source         respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r Credential) RawJSON() string { return r.JSON.raw }
func (r *Credential) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CredentialField struct {
	// Any of "email", "username", "password", "api_token", "phone_number",
	// "two_factor_secret", "backup_codes", "cc_number", "cc_exp", "cc_csc", "cc_name".
	FieldType string `json:"fieldType" api:"required"`
	Value     string `json:"value" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		FieldType   respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CredentialField) RawJSON() string { return r.JSON.raw }
func (r *CredentialField) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// CredentialLinkUnion contains all possible properties and values from
// [CredentialLinkObject], [CredentialLinkObject2].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type CredentialLinkUnion struct {
	// This field is a union of [[]CredentialLinkObjectFieldMap],
	// [[]CredentialLinkObject2FieldMap]
	FieldMap CredentialLinkUnionFieldMap `json:"fieldMap"`
	// This field is from variant [CredentialLinkObject].
	ItemID string `json:"itemId"`
	// This field is from variant [CredentialLinkObject].
	ItemTitle string `json:"itemTitle"`
	Provider  string `json:"provider"`
	// This field is from variant [CredentialLinkObject].
	VaultID string `json:"vaultId"`
	// This field is from variant [CredentialLinkObject].
	VaultName string `json:"vaultName"`
	// This field is from variant [CredentialLinkObject2].
	CardID string `json:"cardId"`
	// This field is from variant [CredentialLinkObject2].
	Label string `json:"label"`
	JSON  struct {
		FieldMap  respjson.Field
		ItemID    respjson.Field
		ItemTitle respjson.Field
		Provider  respjson.Field
		VaultID   respjson.Field
		VaultName respjson.Field
		CardID    respjson.Field
		Label     respjson.Field
		raw       string
	} `json:"-"`
}

func (u CredentialLinkUnion) AsCredentialLinkObject() (v CredentialLinkObject) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u CredentialLinkUnion) AsCredentialLinkObject2() (v CredentialLinkObject2) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u CredentialLinkUnion) RawJSON() string { return u.JSON.raw }

func (r *CredentialLinkUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// CredentialLinkUnionFieldMap is an implicit subunion of [CredentialLinkUnion].
// CredentialLinkUnionFieldMap provides convenient access to the sub-properties of
// the union.
//
// For type safety it is recommended to directly use a variant of the
// [CredentialLinkUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfCredentialLinkObjectFieldMapArray
// OfCredentialLinkObject2FieldMapArray]
type CredentialLinkUnionFieldMap struct {
	// This field will be present if the value is a [[]CredentialLinkObjectFieldMap]
	// instead of an object.
	OfCredentialLinkObjectFieldMapArray []CredentialLinkObjectFieldMap `json:",inline"`
	// This field will be present if the value is a [[]CredentialLinkObject2FieldMap]
	// instead of an object.
	OfCredentialLinkObject2FieldMapArray []CredentialLinkObject2FieldMap `json:",inline"`
	JSON                                 struct {
		OfCredentialLinkObjectFieldMapArray  respjson.Field
		OfCredentialLinkObject2FieldMapArray respjson.Field
		raw                                  string
	} `json:"-"`
}

func (r *CredentialLinkUnionFieldMap) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CredentialLinkObject struct {
	FieldMap  []CredentialLinkObjectFieldMap `json:"fieldMap" api:"required"`
	ItemID    string                         `json:"itemId" api:"required"`
	ItemTitle string                         `json:"itemTitle" api:"required"`
	// Any of "onepassword".
	Provider  string `json:"provider" api:"required"`
	VaultID   string `json:"vaultId" api:"required"`
	VaultName string `json:"vaultName" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		FieldMap    respjson.Field
		ItemID      respjson.Field
		ItemTitle   respjson.Field
		Provider    respjson.Field
		VaultID     respjson.Field
		VaultName   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CredentialLinkObject) RawJSON() string { return r.JSON.raw }
func (r *CredentialLinkObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CredentialLinkObjectFieldMap struct {
	FieldID string `json:"fieldId" api:"required"`
	// Any of "email", "username", "password", "api_token", "phone_number",
	// "two_factor_secret", "backup_codes", "cc_number", "cc_exp", "cc_csc", "cc_name".
	FieldType string `json:"fieldType" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		FieldID     respjson.Field
		FieldType   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CredentialLinkObjectFieldMap) RawJSON() string { return r.JSON.raw }
func (r *CredentialLinkObjectFieldMap) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CredentialLinkObject2 struct {
	CardID   string                          `json:"cardId" api:"required" format:"uuid"`
	FieldMap []CredentialLinkObject2FieldMap `json:"fieldMap" api:"required"`
	Label    string                          `json:"label" api:"required"`
	// Any of "wallet".
	Provider string `json:"provider" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CardID      respjson.Field
		FieldMap    respjson.Field
		Label       respjson.Field
		Provider    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CredentialLinkObject2) RawJSON() string { return r.JSON.raw }
func (r *CredentialLinkObject2) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CredentialLinkObject2FieldMap struct {
	FieldID string `json:"fieldId" api:"required"`
	// Any of "email", "username", "password", "api_token", "phone_number",
	// "two_factor_secret", "backup_codes", "cc_number", "cc_exp", "cc_csc", "cc_name".
	FieldType string `json:"fieldType" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		FieldID     respjson.Field
		FieldType   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CredentialLinkObject2FieldMap) RawJSON() string { return r.JSON.raw }
func (r *CredentialLinkObject2FieldMap) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CredentialSource string

const (
	CredentialSourceMobilerun   CredentialSource = "mobilerun"
	CredentialSourceOnepassword CredentialSource = "onepassword"
	CredentialSourceWallet      CredentialSource = "wallet"
)

type CredentialGetResponse struct {
	Data CredentialGetResponseData `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CredentialGetResponse) RawJSON() string { return r.JSON.raw }
func (r *CredentialGetResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CredentialGetResponseData struct {
	ID             string                           `json:"id" api:"required" format:"uuid"`
	CreatedBy      string                           `json:"createdBy" api:"required"`
	CredentialName string                           `json:"credentialName" api:"required"`
	Fields         []CredentialGetResponseDataField `json:"fields" api:"required"`
	OwnerID        string                           `json:"ownerId" api:"required"`
	PackageName    string                           `json:"packageName" api:"required"`
	// Opaque legacy pair reference; not a physical storage address.
	//
	// Deprecated: deprecated
	SecretPath string `json:"secretPath" api:"required"`
	// Deprecated: use createdBy (same value — the creating actor). Null for
	// credentials created before rollout.
	//
	// Deprecated: deprecated
	UserID string                             `json:"userId" api:"required"`
	Label  string                             `json:"label"`
	Link   CredentialGetResponseDataLinkUnion `json:"link"`
	// Any of "mobilerun", "onepassword", "wallet".
	Source string `json:"source"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID             respjson.Field
		CreatedBy      respjson.Field
		CredentialName respjson.Field
		Fields         respjson.Field
		OwnerID        respjson.Field
		PackageName    respjson.Field
		SecretPath     respjson.Field
		UserID         respjson.Field
		Label          respjson.Field
		Link           respjson.Field
		Source         respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CredentialGetResponseData) RawJSON() string { return r.JSON.raw }
func (r *CredentialGetResponseData) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CredentialGetResponseDataField struct {
	// Any of "email", "username", "password", "api_token", "phone_number",
	// "two_factor_secret", "backup_codes", "cc_number", "cc_exp", "cc_csc", "cc_name".
	FieldType string `json:"fieldType" api:"required"`
	Value     string `json:"value"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		FieldType   respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CredentialGetResponseDataField) RawJSON() string { return r.JSON.raw }
func (r *CredentialGetResponseDataField) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// CredentialGetResponseDataLinkUnion contains all possible properties and values
// from [CredentialGetResponseDataLinkObject],
// [CredentialGetResponseDataLinkObject2].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type CredentialGetResponseDataLinkUnion struct {
	// This field is a union of [[]CredentialGetResponseDataLinkObjectFieldMap],
	// [[]CredentialGetResponseDataLinkObject2FieldMap]
	FieldMap CredentialGetResponseDataLinkUnionFieldMap `json:"fieldMap"`
	// This field is from variant [CredentialGetResponseDataLinkObject].
	ItemID string `json:"itemId"`
	// This field is from variant [CredentialGetResponseDataLinkObject].
	ItemTitle string `json:"itemTitle"`
	Provider  string `json:"provider"`
	// This field is from variant [CredentialGetResponseDataLinkObject].
	VaultID string `json:"vaultId"`
	// This field is from variant [CredentialGetResponseDataLinkObject].
	VaultName string `json:"vaultName"`
	// This field is from variant [CredentialGetResponseDataLinkObject2].
	CardID string `json:"cardId"`
	// This field is from variant [CredentialGetResponseDataLinkObject2].
	Label string `json:"label"`
	JSON  struct {
		FieldMap  respjson.Field
		ItemID    respjson.Field
		ItemTitle respjson.Field
		Provider  respjson.Field
		VaultID   respjson.Field
		VaultName respjson.Field
		CardID    respjson.Field
		Label     respjson.Field
		raw       string
	} `json:"-"`
}

func (u CredentialGetResponseDataLinkUnion) AsCredentialGetResponseDataLinkObject() (v CredentialGetResponseDataLinkObject) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u CredentialGetResponseDataLinkUnion) AsCredentialGetResponseDataLinkObject2() (v CredentialGetResponseDataLinkObject2) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u CredentialGetResponseDataLinkUnion) RawJSON() string { return u.JSON.raw }

func (r *CredentialGetResponseDataLinkUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// CredentialGetResponseDataLinkUnionFieldMap is an implicit subunion of
// [CredentialGetResponseDataLinkUnion]. CredentialGetResponseDataLinkUnionFieldMap
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [CredentialGetResponseDataLinkUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfCredentialGetResponseDataLinkObjectFieldMapArray
// OfCredentialGetResponseDataLinkObject2FieldMapArray]
type CredentialGetResponseDataLinkUnionFieldMap struct {
	// This field will be present if the value is a
	// [[]CredentialGetResponseDataLinkObjectFieldMap] instead of an object.
	OfCredentialGetResponseDataLinkObjectFieldMapArray []CredentialGetResponseDataLinkObjectFieldMap `json:",inline"`
	// This field will be present if the value is a
	// [[]CredentialGetResponseDataLinkObject2FieldMap] instead of an object.
	OfCredentialGetResponseDataLinkObject2FieldMapArray []CredentialGetResponseDataLinkObject2FieldMap `json:",inline"`
	JSON                                                struct {
		OfCredentialGetResponseDataLinkObjectFieldMapArray  respjson.Field
		OfCredentialGetResponseDataLinkObject2FieldMapArray respjson.Field
		raw                                                 string
	} `json:"-"`
}

func (r *CredentialGetResponseDataLinkUnionFieldMap) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CredentialGetResponseDataLinkObject struct {
	FieldMap  []CredentialGetResponseDataLinkObjectFieldMap `json:"fieldMap" api:"required"`
	ItemID    string                                        `json:"itemId" api:"required"`
	ItemTitle string                                        `json:"itemTitle" api:"required"`
	// Any of "onepassword".
	Provider  string `json:"provider" api:"required"`
	VaultID   string `json:"vaultId" api:"required"`
	VaultName string `json:"vaultName" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		FieldMap    respjson.Field
		ItemID      respjson.Field
		ItemTitle   respjson.Field
		Provider    respjson.Field
		VaultID     respjson.Field
		VaultName   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CredentialGetResponseDataLinkObject) RawJSON() string { return r.JSON.raw }
func (r *CredentialGetResponseDataLinkObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CredentialGetResponseDataLinkObjectFieldMap struct {
	FieldID string `json:"fieldId" api:"required"`
	// Any of "email", "username", "password", "api_token", "phone_number",
	// "two_factor_secret", "backup_codes", "cc_number", "cc_exp", "cc_csc", "cc_name".
	FieldType string `json:"fieldType" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		FieldID     respjson.Field
		FieldType   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CredentialGetResponseDataLinkObjectFieldMap) RawJSON() string { return r.JSON.raw }
func (r *CredentialGetResponseDataLinkObjectFieldMap) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CredentialGetResponseDataLinkObject2 struct {
	CardID   string                                         `json:"cardId" api:"required" format:"uuid"`
	FieldMap []CredentialGetResponseDataLinkObject2FieldMap `json:"fieldMap" api:"required"`
	Label    string                                         `json:"label" api:"required"`
	// Any of "wallet".
	Provider string `json:"provider" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CardID      respjson.Field
		FieldMap    respjson.Field
		Label       respjson.Field
		Provider    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CredentialGetResponseDataLinkObject2) RawJSON() string { return r.JSON.raw }
func (r *CredentialGetResponseDataLinkObject2) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CredentialGetResponseDataLinkObject2FieldMap struct {
	FieldID string `json:"fieldId" api:"required"`
	// Any of "email", "username", "password", "api_token", "phone_number",
	// "two_factor_secret", "backup_codes", "cc_number", "cc_exp", "cc_csc", "cc_name".
	FieldType string `json:"fieldType" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		FieldID     respjson.Field
		FieldType   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CredentialGetResponseDataLinkObject2FieldMap) RawJSON() string { return r.JSON.raw }
func (r *CredentialGetResponseDataLinkObject2FieldMap) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CredentialListResponse struct {
	ID             string                        `json:"id" api:"required" format:"uuid"`
	CreatedBy      string                        `json:"createdBy" api:"required"`
	CredentialName string                        `json:"credentialName" api:"required"`
	Fields         []CredentialListResponseField `json:"fields" api:"required"`
	OwnerID        string                        `json:"ownerId" api:"required"`
	PackageName    string                        `json:"packageName" api:"required"`
	// Opaque legacy pair reference; not a physical storage address.
	//
	// Deprecated: deprecated
	SecretPath string `json:"secretPath" api:"required"`
	// Deprecated: use createdBy (same value — the creating actor). Null for
	// credentials created before rollout.
	//
	// Deprecated: deprecated
	UserID string                          `json:"userId" api:"required"`
	Label  string                          `json:"label"`
	Link   CredentialListResponseLinkUnion `json:"link"`
	// Any of "mobilerun", "onepassword", "wallet".
	Source CredentialListResponseSource `json:"source"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		ID             respjson.Field
		CreatedBy      respjson.Field
		CredentialName respjson.Field
		Fields         respjson.Field
		OwnerID        respjson.Field
		PackageName    respjson.Field
		SecretPath     respjson.Field
		UserID         respjson.Field
		Label          respjson.Field
		Link           respjson.Field
		Source         respjson.Field
		ExtraFields    map[string]respjson.Field
		raw            string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CredentialListResponse) RawJSON() string { return r.JSON.raw }
func (r *CredentialListResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CredentialListResponseField struct {
	// Any of "email", "username", "password", "api_token", "phone_number",
	// "two_factor_secret", "backup_codes", "cc_number", "cc_exp", "cc_csc", "cc_name".
	FieldType string `json:"fieldType" api:"required"`
	Value     string `json:"value"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		FieldType   respjson.Field
		Value       respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CredentialListResponseField) RawJSON() string { return r.JSON.raw }
func (r *CredentialListResponseField) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// CredentialListResponseLinkUnion contains all possible properties and values from
// [CredentialListResponseLinkObject], [CredentialListResponseLinkObject2].
//
// Use the methods beginning with 'As' to cast the union to one of its variants.
type CredentialListResponseLinkUnion struct {
	// This field is a union of [[]CredentialListResponseLinkObjectFieldMap],
	// [[]CredentialListResponseLinkObject2FieldMap]
	FieldMap CredentialListResponseLinkUnionFieldMap `json:"fieldMap"`
	// This field is from variant [CredentialListResponseLinkObject].
	ItemID string `json:"itemId"`
	// This field is from variant [CredentialListResponseLinkObject].
	ItemTitle string `json:"itemTitle"`
	Provider  string `json:"provider"`
	// This field is from variant [CredentialListResponseLinkObject].
	VaultID string `json:"vaultId"`
	// This field is from variant [CredentialListResponseLinkObject].
	VaultName string `json:"vaultName"`
	// This field is from variant [CredentialListResponseLinkObject2].
	CardID string `json:"cardId"`
	// This field is from variant [CredentialListResponseLinkObject2].
	Label string `json:"label"`
	JSON  struct {
		FieldMap  respjson.Field
		ItemID    respjson.Field
		ItemTitle respjson.Field
		Provider  respjson.Field
		VaultID   respjson.Field
		VaultName respjson.Field
		CardID    respjson.Field
		Label     respjson.Field
		raw       string
	} `json:"-"`
}

func (u CredentialListResponseLinkUnion) AsCredentialListResponseLinkObject() (v CredentialListResponseLinkObject) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

func (u CredentialListResponseLinkUnion) AsCredentialListResponseLinkObject2() (v CredentialListResponseLinkObject2) {
	apijson.UnmarshalRoot(json.RawMessage(u.JSON.raw), &v)
	return
}

// Returns the unmodified JSON received from the API
func (u CredentialListResponseLinkUnion) RawJSON() string { return u.JSON.raw }

func (r *CredentialListResponseLinkUnion) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

// CredentialListResponseLinkUnionFieldMap is an implicit subunion of
// [CredentialListResponseLinkUnion]. CredentialListResponseLinkUnionFieldMap
// provides convenient access to the sub-properties of the union.
//
// For type safety it is recommended to directly use a variant of the
// [CredentialListResponseLinkUnion].
//
// If the underlying value is not a json object, one of the following properties
// will be valid: OfCredentialListResponseLinkObjectFieldMapArray
// OfCredentialListResponseLinkObject2FieldMapArray]
type CredentialListResponseLinkUnionFieldMap struct {
	// This field will be present if the value is a
	// [[]CredentialListResponseLinkObjectFieldMap] instead of an object.
	OfCredentialListResponseLinkObjectFieldMapArray []CredentialListResponseLinkObjectFieldMap `json:",inline"`
	// This field will be present if the value is a
	// [[]CredentialListResponseLinkObject2FieldMap] instead of an object.
	OfCredentialListResponseLinkObject2FieldMapArray []CredentialListResponseLinkObject2FieldMap `json:",inline"`
	JSON                                             struct {
		OfCredentialListResponseLinkObjectFieldMapArray  respjson.Field
		OfCredentialListResponseLinkObject2FieldMapArray respjson.Field
		raw                                              string
	} `json:"-"`
}

func (r *CredentialListResponseLinkUnionFieldMap) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CredentialListResponseLinkObject struct {
	FieldMap  []CredentialListResponseLinkObjectFieldMap `json:"fieldMap" api:"required"`
	ItemID    string                                     `json:"itemId" api:"required"`
	ItemTitle string                                     `json:"itemTitle" api:"required"`
	// Any of "onepassword".
	Provider  string `json:"provider" api:"required"`
	VaultID   string `json:"vaultId" api:"required"`
	VaultName string `json:"vaultName" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		FieldMap    respjson.Field
		ItemID      respjson.Field
		ItemTitle   respjson.Field
		Provider    respjson.Field
		VaultID     respjson.Field
		VaultName   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CredentialListResponseLinkObject) RawJSON() string { return r.JSON.raw }
func (r *CredentialListResponseLinkObject) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CredentialListResponseLinkObjectFieldMap struct {
	FieldID string `json:"fieldId" api:"required"`
	// Any of "email", "username", "password", "api_token", "phone_number",
	// "two_factor_secret", "backup_codes", "cc_number", "cc_exp", "cc_csc", "cc_name".
	FieldType string `json:"fieldType" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		FieldID     respjson.Field
		FieldType   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CredentialListResponseLinkObjectFieldMap) RawJSON() string { return r.JSON.raw }
func (r *CredentialListResponseLinkObjectFieldMap) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CredentialListResponseLinkObject2 struct {
	CardID   string                                      `json:"cardId" api:"required" format:"uuid"`
	FieldMap []CredentialListResponseLinkObject2FieldMap `json:"fieldMap" api:"required"`
	Label    string                                      `json:"label" api:"required"`
	// Any of "wallet".
	Provider string `json:"provider" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		CardID      respjson.Field
		FieldMap    respjson.Field
		Label       respjson.Field
		Provider    respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CredentialListResponseLinkObject2) RawJSON() string { return r.JSON.raw }
func (r *CredentialListResponseLinkObject2) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CredentialListResponseLinkObject2FieldMap struct {
	FieldID string `json:"fieldId" api:"required"`
	// Any of "email", "username", "password", "api_token", "phone_number",
	// "two_factor_secret", "backup_codes", "cc_number", "cc_exp", "cc_csc", "cc_name".
	FieldType string `json:"fieldType" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		FieldID     respjson.Field
		FieldType   respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CredentialListResponseLinkObject2FieldMap) RawJSON() string { return r.JSON.raw }
func (r *CredentialListResponseLinkObject2FieldMap) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CredentialListResponseSource string

const (
	CredentialListResponseSourceMobilerun   CredentialListResponseSource = "mobilerun"
	CredentialListResponseSourceOnepassword CredentialListResponseSource = "onepassword"
	CredentialListResponseSourceWallet      CredentialListResponseSource = "wallet"
)

type CredentialGetFieldResponse struct {
	Data Credential `json:"data" api:"required"`
	// JSON contains metadata for fields, check presence with [respjson.Field.Valid].
	JSON struct {
		Data        respjson.Field
		ExtraFields map[string]respjson.Field
		raw         string
	} `json:"-"`
}

// Returns the unmodified JSON received from the API
func (r CredentialGetFieldResponse) RawJSON() string { return r.JSON.raw }
func (r *CredentialGetFieldResponse) UnmarshalJSON(data []byte) error {
	return apijson.UnmarshalRoot(data, r)
}

type CredentialListParams struct {
	Page     param.Opt[int64] `query:"page,omitzero" json:"-"`
	PageSize param.Opt[int64] `query:"pageSize,omitzero" json:"-"`
	// Set false to omit field values.
	//
	// Any of "true", "false".
	Values CredentialListParamsValues `query:"values,omitzero" json:"-"`
	paramObj
}

// URLQuery serializes [CredentialListParams]'s query parameters as `url.Values`.
func (r CredentialListParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

// Set false to omit field values.
type CredentialListParamsValues string

const (
	CredentialListParamsValuesTrue  CredentialListParamsValues = "true"
	CredentialListParamsValuesFalse CredentialListParamsValues = "false"
)

type CredentialGetFieldParams struct {
	CredentialID string `path:"credentialId" api:"required" format:"uuid" json:"-"`
	// The app package in the foreground (e.g. com.example.app). The value is only
	// returned for a credential stored under this app or in all_apps.
	App string `query:"app" api:"required" json:"-"`
	paramObj
}

// URLQuery serializes [CredentialGetFieldParams]'s query parameters as
// `url.Values`.
func (r CredentialGetFieldParams) URLQuery() (v url.Values, err error) {
	return apiquery.MarshalWithSettings(r, apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatComma,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	})
}

type CredentialGetFieldParamsFieldType string

const (
	CredentialGetFieldParamsFieldTypeEmail           CredentialGetFieldParamsFieldType = "email"
	CredentialGetFieldParamsFieldTypeUsername        CredentialGetFieldParamsFieldType = "username"
	CredentialGetFieldParamsFieldTypePassword        CredentialGetFieldParamsFieldType = "password"
	CredentialGetFieldParamsFieldTypeAPIToken        CredentialGetFieldParamsFieldType = "api_token"
	CredentialGetFieldParamsFieldTypePhoneNumber     CredentialGetFieldParamsFieldType = "phone_number"
	CredentialGetFieldParamsFieldTypeTwoFactorSecret CredentialGetFieldParamsFieldType = "two_factor_secret"
	CredentialGetFieldParamsFieldTypeBackupCodes     CredentialGetFieldParamsFieldType = "backup_codes"
	CredentialGetFieldParamsFieldTypeCcNumber        CredentialGetFieldParamsFieldType = "cc_number"
	CredentialGetFieldParamsFieldTypeCcExp           CredentialGetFieldParamsFieldType = "cc_exp"
	CredentialGetFieldParamsFieldTypeCcCsc           CredentialGetFieldParamsFieldType = "cc_csc"
	CredentialGetFieldParamsFieldTypeCcName          CredentialGetFieldParamsFieldType = "cc_name"
)
