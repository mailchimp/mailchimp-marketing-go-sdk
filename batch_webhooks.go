// Copyright © 2026 Intuit Inc.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
// SPDX-License-Identifier: Apache-2.0

// Code generated from our API definition. DO NOT EDIT.

package api

import (
	json "encoding/json"
	fmt "fmt"
	internal "github.com/mailchimp/mailchimp-marketing-go-sdk/internal"
	big "math/big"
)

var (
	createBatchWebhooksRequestFieldEnabled = big.NewInt(1 << 0)
	createBatchWebhooksRequestFieldURL     = big.NewInt(1 << 1)
)

type CreateBatchWebhooksRequest struct {
	// Whether the webhook receives requests or not.
	Enabled *bool `json:"enabled,omitempty" url:"-"`
	// A valid URL for the Webhook.
	URL string `json:"url" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (c *CreateBatchWebhooksRequest) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetEnabled sets the Enabled field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateBatchWebhooksRequest) SetEnabled(enabled *bool) {
	c.Enabled = enabled
	c.require(createBatchWebhooksRequestFieldEnabled)
}

// SetURL sets the URL field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateBatchWebhooksRequest) SetURL(url string) {
	c.URL = url
	c.require(createBatchWebhooksRequestFieldURL)
}

func (c *CreateBatchWebhooksRequest) UnmarshalJSON(data []byte) error {
	type unmarshaler CreateBatchWebhooksRequest
	var body unmarshaler
	if err := json.Unmarshal(data, &body); err != nil {
		return err
	}
	*c = CreateBatchWebhooksRequest(body)
	return nil
}

func (c *CreateBatchWebhooksRequest) MarshalJSON() ([]byte, error) {
	type embed CreateBatchWebhooksRequest
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

var (
	deleteBatchWebhooksRequestFieldBatchWebhookID = big.NewInt(1 << 0)
)

type DeleteBatchWebhooksRequest struct {
	// The unique id for the batch webhook.
	BatchWebhookID string `json:"-" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (d *DeleteBatchWebhooksRequest) require(field *big.Int) {
	next := new(big.Int)
	if d.explicitFields != nil {
		next.Set(d.explicitFields)
	}
	next.Or(next, field)
	d.explicitFields = next
}

// SetBatchWebhookID sets the BatchWebhookID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (d *DeleteBatchWebhooksRequest) SetBatchWebhookID(batchWebhookID string) {
	d.BatchWebhookID = batchWebhookID
	d.require(deleteBatchWebhooksRequestFieldBatchWebhookID)
}

var (
	getBatchWebhooksRequestFieldBatchWebhookID = big.NewInt(1 << 0)
	getBatchWebhooksRequestFieldFields         = big.NewInt(1 << 1)
	getBatchWebhooksRequestFieldExcludeFields  = big.NewInt(1 << 2)
)

type GetBatchWebhooksRequest struct {
	// The unique id for the batch webhook.
	BatchWebhookID string `json:"-" url:"-"`
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (g *GetBatchWebhooksRequest) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetBatchWebhookID sets the BatchWebhookID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetBatchWebhooksRequest) SetBatchWebhookID(batchWebhookID string) {
	g.BatchWebhookID = batchWebhookID
	g.require(getBatchWebhooksRequestFieldBatchWebhookID)
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetBatchWebhooksRequest) SetFields(fields []*string) {
	g.Fields = fields
	g.require(getBatchWebhooksRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetBatchWebhooksRequest) SetExcludeFields(excludeFields []*string) {
	g.ExcludeFields = excludeFields
	g.require(getBatchWebhooksRequestFieldExcludeFields)
}

var (
	listBatchWebhooksRequestFieldFields        = big.NewInt(1 << 0)
	listBatchWebhooksRequestFieldExcludeFields = big.NewInt(1 << 1)
	listBatchWebhooksRequestFieldCount         = big.NewInt(1 << 2)
	listBatchWebhooksRequestFieldOffset        = big.NewInt(1 << 3)
)

type ListBatchWebhooksRequest struct {
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`
	// The number of records to return. Default value is 10. Maximum value is 1000
	Count *int `json:"-" url:"count,omitempty"`
	// Used for [pagination](https://mailchimp.com/developer/marketing/docs/methods-parameters/#pagination), this is the number of records from a collection to skip. Default value is 0.
	Offset *int `json:"-" url:"offset,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (l *ListBatchWebhooksRequest) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListBatchWebhooksRequest) SetFields(fields []*string) {
	l.Fields = fields
	l.require(listBatchWebhooksRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListBatchWebhooksRequest) SetExcludeFields(excludeFields []*string) {
	l.ExcludeFields = excludeFields
	l.require(listBatchWebhooksRequestFieldExcludeFields)
}

// SetCount sets the Count field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListBatchWebhooksRequest) SetCount(count *int) {
	l.Count = count
	l.require(listBatchWebhooksRequestFieldCount)
}

// SetOffset sets the Offset field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListBatchWebhooksRequest) SetOffset(offset *int) {
	l.Offset = offset
	l.require(listBatchWebhooksRequestFieldOffset)
}

var (
	batchWebhookFieldLinks          = big.NewInt(1 << 0)
	batchWebhookFieldEnabled        = big.NewInt(1 << 1)
	batchWebhookFieldID             = big.NewInt(1 << 2)
	batchWebhookFieldSigningEnabled = big.NewInt(1 << 3)
	batchWebhookFieldURL            = big.NewInt(1 << 4)
)

// A webhook configured for batch status updates.
type BatchWebhook struct {
	// A list of link types and descriptions for the API schema documents.
	Links [][]*BatchWebhookLinksItemItem `json:"_links,omitempty" url:"_links,omitempty"`
	// Whether the webhook receives requests or not.
	Enabled *bool `json:"enabled,omitempty" url:"enabled,omitempty"`
	// A string that uniquely identifies this Batch Webhook.
	ID *string `json:"id,omitempty" url:"id,omitempty"`
	// Whether outbound deliveries are HMAC-signed.
	SigningEnabled *bool `json:"signing_enabled,omitempty" url:"signing_enabled,omitempty"`
	// A valid URL for the Webhook.
	URL *string `json:"url,omitempty" url:"url,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (b *BatchWebhook) GetLinks() [][]*BatchWebhookLinksItemItem {
	if b == nil {
		return nil
	}
	return b.Links
}

func (b *BatchWebhook) GetEnabled() *bool {
	if b == nil {
		return nil
	}
	return b.Enabled
}

func (b *BatchWebhook) GetID() *string {
	if b == nil {
		return nil
	}
	return b.ID
}

func (b *BatchWebhook) GetSigningEnabled() *bool {
	if b == nil {
		return nil
	}
	return b.SigningEnabled
}

func (b *BatchWebhook) GetURL() *string {
	if b == nil {
		return nil
	}
	return b.URL
}

func (b *BatchWebhook) GetExtraProperties() map[string]interface{} {
	if b == nil {
		return nil
	}
	return b.extraProperties
}

func (b *BatchWebhook) require(field *big.Int) {
	next := new(big.Int)
	if b.explicitFields != nil {
		next.Set(b.explicitFields)
	}
	next.Or(next, field)
	b.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (b *BatchWebhook) SetLinks(links [][]*BatchWebhookLinksItemItem) {
	b.Links = links
	b.require(batchWebhookFieldLinks)
}

// SetEnabled sets the Enabled field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (b *BatchWebhook) SetEnabled(enabled *bool) {
	b.Enabled = enabled
	b.require(batchWebhookFieldEnabled)
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (b *BatchWebhook) SetID(id *string) {
	b.ID = id
	b.require(batchWebhookFieldID)
}

// SetSigningEnabled sets the SigningEnabled field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (b *BatchWebhook) SetSigningEnabled(signingEnabled *bool) {
	b.SigningEnabled = signingEnabled
	b.require(batchWebhookFieldSigningEnabled)
}

// SetURL sets the URL field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (b *BatchWebhook) SetURL(url *string) {
	b.URL = url
	b.require(batchWebhookFieldURL)
}

func (b *BatchWebhook) UnmarshalJSON(data []byte) error {
	type unmarshaler BatchWebhook
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*b = BatchWebhook(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *b)
	if err != nil {
		return err
	}
	b.extraProperties = extraProperties
	b.rawJSON = json.RawMessage(data)
	return nil
}

func (b *BatchWebhook) MarshalJSON() ([]byte, error) {
	type embed BatchWebhook
	var marshaler = struct {
		embed
	}{
		embed: embed(*b),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, b.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (b *BatchWebhook) String() string {
	if b == nil {
		return "<nil>"
	}
	if len(b.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(b.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(b); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", b)
}

var (
	batchWebhookLinksItemItemFieldHref         = big.NewInt(1 << 0)
	batchWebhookLinksItemItemFieldMethod       = big.NewInt(1 << 1)
	batchWebhookLinksItemItemFieldRel          = big.NewInt(1 << 2)
	batchWebhookLinksItemItemFieldSchema       = big.NewInt(1 << 3)
	batchWebhookLinksItemItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type BatchWebhookLinksItemItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *BatchWebhookLinksItemItemMethod `json:"method,omitempty" url:"method,omitempty"`
	// As with an HTML 'rel' attribute, this describes the type of link.
	Rel *string `json:"rel,omitempty" url:"rel,omitempty"`
	// For HTTP methods that can receive bodies (POST and PUT), this is a URL representing the schema that the body should conform to.
	Schema *string `json:"schema,omitempty" url:"schema,omitempty"`
	// For GETs, this is a URL representing the schema that the response should conform to.
	TargetSchema *string `json:"targetSchema,omitempty" url:"targetSchema,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (b *BatchWebhookLinksItemItem) GetHref() *string {
	if b == nil {
		return nil
	}
	return b.Href
}

func (b *BatchWebhookLinksItemItem) GetMethod() *BatchWebhookLinksItemItemMethod {
	if b == nil {
		return nil
	}
	return b.Method
}

func (b *BatchWebhookLinksItemItem) GetRel() *string {
	if b == nil {
		return nil
	}
	return b.Rel
}

func (b *BatchWebhookLinksItemItem) GetSchema() *string {
	if b == nil {
		return nil
	}
	return b.Schema
}

func (b *BatchWebhookLinksItemItem) GetTargetSchema() *string {
	if b == nil {
		return nil
	}
	return b.TargetSchema
}

func (b *BatchWebhookLinksItemItem) GetExtraProperties() map[string]interface{} {
	if b == nil {
		return nil
	}
	return b.extraProperties
}

func (b *BatchWebhookLinksItemItem) require(field *big.Int) {
	next := new(big.Int)
	if b.explicitFields != nil {
		next.Set(b.explicitFields)
	}
	next.Or(next, field)
	b.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (b *BatchWebhookLinksItemItem) SetHref(href *string) {
	b.Href = href
	b.require(batchWebhookLinksItemItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (b *BatchWebhookLinksItemItem) SetMethod(method *BatchWebhookLinksItemItemMethod) {
	b.Method = method
	b.require(batchWebhookLinksItemItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (b *BatchWebhookLinksItemItem) SetRel(rel *string) {
	b.Rel = rel
	b.require(batchWebhookLinksItemItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (b *BatchWebhookLinksItemItem) SetSchema(schema *string) {
	b.Schema = schema
	b.require(batchWebhookLinksItemItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (b *BatchWebhookLinksItemItem) SetTargetSchema(targetSchema *string) {
	b.TargetSchema = targetSchema
	b.require(batchWebhookLinksItemItemFieldTargetSchema)
}

func (b *BatchWebhookLinksItemItem) UnmarshalJSON(data []byte) error {
	type unmarshaler BatchWebhookLinksItemItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*b = BatchWebhookLinksItemItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *b)
	if err != nil {
		return err
	}
	b.extraProperties = extraProperties
	b.rawJSON = json.RawMessage(data)
	return nil
}

func (b *BatchWebhookLinksItemItem) MarshalJSON() ([]byte, error) {
	type embed BatchWebhookLinksItemItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*b),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, b.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (b *BatchWebhookLinksItemItem) String() string {
	if b == nil {
		return "<nil>"
	}
	if len(b.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(b.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(b); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", b)
}

// The HTTP method that should be used when accessing the URL defined in 'href'.
type BatchWebhookLinksItemItemMethod string

const (
	BatchWebhookLinksItemItemMethodGet     BatchWebhookLinksItemItemMethod = "GET"
	BatchWebhookLinksItemItemMethodPost    BatchWebhookLinksItemItemMethod = "POST"
	BatchWebhookLinksItemItemMethodPut     BatchWebhookLinksItemItemMethod = "PUT"
	BatchWebhookLinksItemItemMethodPatch   BatchWebhookLinksItemItemMethod = "PATCH"
	BatchWebhookLinksItemItemMethodDelete  BatchWebhookLinksItemItemMethod = "DELETE"
	BatchWebhookLinksItemItemMethodOptions BatchWebhookLinksItemItemMethod = "OPTIONS"
	BatchWebhookLinksItemItemMethodHead    BatchWebhookLinksItemItemMethod = "HEAD"
)

func NewBatchWebhookLinksItemItemMethodFromString(s string) (BatchWebhookLinksItemItemMethod, error) {
	switch s {
	case "GET":
		return BatchWebhookLinksItemItemMethodGet, nil
	case "POST":
		return BatchWebhookLinksItemItemMethodPost, nil
	case "PUT":
		return BatchWebhookLinksItemItemMethodPut, nil
	case "PATCH":
		return BatchWebhookLinksItemItemMethodPatch, nil
	case "DELETE":
		return BatchWebhookLinksItemItemMethodDelete, nil
	case "OPTIONS":
		return BatchWebhookLinksItemItemMethodOptions, nil
	case "HEAD":
		return BatchWebhookLinksItemItemMethodHead, nil
	}
	var t BatchWebhookLinksItemItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (b BatchWebhookLinksItemItemMethod) Ptr() *BatchWebhookLinksItemItemMethod {
	return &b
}

var (
	createBatchWebhooksResponseFieldLinks          = big.NewInt(1 << 0)
	createBatchWebhooksResponseFieldEnabled        = big.NewInt(1 << 1)
	createBatchWebhooksResponseFieldID             = big.NewInt(1 << 2)
	createBatchWebhooksResponseFieldSigningEnabled = big.NewInt(1 << 3)
	createBatchWebhooksResponseFieldURL            = big.NewInt(1 << 4)
	createBatchWebhooksResponseFieldSigningSecret  = big.NewInt(1 << 5)
)

type CreateBatchWebhooksResponse struct {
	// A list of link types and descriptions for the API schema documents.
	Links [][]*BatchWebhookLinksItemItem `json:"_links,omitempty" url:"_links,omitempty"`
	// Whether the webhook receives requests or not.
	Enabled *bool `json:"enabled,omitempty" url:"enabled,omitempty"`
	// A string that uniquely identifies this Batch Webhook.
	ID *string `json:"id,omitempty" url:"id,omitempty"`
	// Whether outbound deliveries are HMAC-signed.
	SigningEnabled *bool `json:"signing_enabled,omitempty" url:"signing_enabled,omitempty"`
	// A valid URL for the Webhook.
	URL *string `json:"url,omitempty" url:"url,omitempty"`
	// The HMAC signing secret. Returned exactly once at creation. This should be stored securely; if lost, delete and recreate the webhook to obtain a new secret.
	SigningSecret *string `json:"signing_secret,omitempty" url:"signing_secret,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CreateBatchWebhooksResponse) GetLinks() [][]*BatchWebhookLinksItemItem {
	if c == nil {
		return nil
	}
	return c.Links
}

func (c *CreateBatchWebhooksResponse) GetEnabled() *bool {
	if c == nil {
		return nil
	}
	return c.Enabled
}

func (c *CreateBatchWebhooksResponse) GetID() *string {
	if c == nil {
		return nil
	}
	return c.ID
}

func (c *CreateBatchWebhooksResponse) GetSigningEnabled() *bool {
	if c == nil {
		return nil
	}
	return c.SigningEnabled
}

func (c *CreateBatchWebhooksResponse) GetURL() *string {
	if c == nil {
		return nil
	}
	return c.URL
}

func (c *CreateBatchWebhooksResponse) GetSigningSecret() *string {
	if c == nil {
		return nil
	}
	return c.SigningSecret
}

func (c *CreateBatchWebhooksResponse) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CreateBatchWebhooksResponse) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateBatchWebhooksResponse) SetLinks(links [][]*BatchWebhookLinksItemItem) {
	c.Links = links
	c.require(createBatchWebhooksResponseFieldLinks)
}

// SetEnabled sets the Enabled field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateBatchWebhooksResponse) SetEnabled(enabled *bool) {
	c.Enabled = enabled
	c.require(createBatchWebhooksResponseFieldEnabled)
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateBatchWebhooksResponse) SetID(id *string) {
	c.ID = id
	c.require(createBatchWebhooksResponseFieldID)
}

// SetSigningEnabled sets the SigningEnabled field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateBatchWebhooksResponse) SetSigningEnabled(signingEnabled *bool) {
	c.SigningEnabled = signingEnabled
	c.require(createBatchWebhooksResponseFieldSigningEnabled)
}

// SetURL sets the URL field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateBatchWebhooksResponse) SetURL(url *string) {
	c.URL = url
	c.require(createBatchWebhooksResponseFieldURL)
}

// SetSigningSecret sets the SigningSecret field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateBatchWebhooksResponse) SetSigningSecret(signingSecret *string) {
	c.SigningSecret = signingSecret
	c.require(createBatchWebhooksResponseFieldSigningSecret)
}

func (c *CreateBatchWebhooksResponse) UnmarshalJSON(data []byte) error {
	type unmarshaler CreateBatchWebhooksResponse
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CreateBatchWebhooksResponse(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CreateBatchWebhooksResponse) MarshalJSON() ([]byte, error) {
	type embed CreateBatchWebhooksResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CreateBatchWebhooksResponse) String() string {
	if c == nil {
		return "<nil>"
	}
	if len(c.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(c.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(c); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", c)
}

var (
	listBatchWebhooksResponseFieldLinks      = big.NewInt(1 << 0)
	listBatchWebhooksResponseFieldTotalItems = big.NewInt(1 << 1)
	listBatchWebhooksResponseFieldWebhooks   = big.NewInt(1 << 2)
)

// Manage webhooks for batch requests.
type ListBatchWebhooksResponse struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*ListBatchWebhooksResponseLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// The total number of items matching the query regardless of pagination.
	TotalItems *int `json:"total_items,omitempty" url:"total_items,omitempty"`
	// An array of objects, each representing a Batch Webhook.
	Webhooks []*BatchWebhook `json:"webhooks,omitempty" url:"webhooks,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListBatchWebhooksResponse) GetLinks() []*ListBatchWebhooksResponseLinksItem {
	if l == nil {
		return nil
	}
	return l.Links
}

func (l *ListBatchWebhooksResponse) GetTotalItems() *int {
	if l == nil {
		return nil
	}
	return l.TotalItems
}

func (l *ListBatchWebhooksResponse) GetWebhooks() []*BatchWebhook {
	if l == nil {
		return nil
	}
	return l.Webhooks
}

func (l *ListBatchWebhooksResponse) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListBatchWebhooksResponse) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListBatchWebhooksResponse) SetLinks(links []*ListBatchWebhooksResponseLinksItem) {
	l.Links = links
	l.require(listBatchWebhooksResponseFieldLinks)
}

// SetTotalItems sets the TotalItems field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListBatchWebhooksResponse) SetTotalItems(totalItems *int) {
	l.TotalItems = totalItems
	l.require(listBatchWebhooksResponseFieldTotalItems)
}

// SetWebhooks sets the Webhooks field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListBatchWebhooksResponse) SetWebhooks(webhooks []*BatchWebhook) {
	l.Webhooks = webhooks
	l.require(listBatchWebhooksResponseFieldWebhooks)
}

func (l *ListBatchWebhooksResponse) UnmarshalJSON(data []byte) error {
	type unmarshaler ListBatchWebhooksResponse
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListBatchWebhooksResponse(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListBatchWebhooksResponse) MarshalJSON() ([]byte, error) {
	type embed ListBatchWebhooksResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListBatchWebhooksResponse) String() string {
	if l == nil {
		return "<nil>"
	}
	if len(l.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(l.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(l); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", l)
}

var (
	listBatchWebhooksResponseLinksItemFieldHref         = big.NewInt(1 << 0)
	listBatchWebhooksResponseLinksItemFieldMethod       = big.NewInt(1 << 1)
	listBatchWebhooksResponseLinksItemFieldRel          = big.NewInt(1 << 2)
	listBatchWebhooksResponseLinksItemFieldSchema       = big.NewInt(1 << 3)
	listBatchWebhooksResponseLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type ListBatchWebhooksResponseLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *ListBatchWebhooksResponseLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
	// As with an HTML 'rel' attribute, this describes the type of link.
	Rel *string `json:"rel,omitempty" url:"rel,omitempty"`
	// For HTTP methods that can receive bodies (POST and PUT), this is a URL representing the schema that the body should conform to.
	Schema *string `json:"schema,omitempty" url:"schema,omitempty"`
	// For GETs, this is a URL representing the schema that the response should conform to.
	TargetSchema *string `json:"targetSchema,omitempty" url:"targetSchema,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListBatchWebhooksResponseLinksItem) GetHref() *string {
	if l == nil {
		return nil
	}
	return l.Href
}

func (l *ListBatchWebhooksResponseLinksItem) GetMethod() *ListBatchWebhooksResponseLinksItemMethod {
	if l == nil {
		return nil
	}
	return l.Method
}

func (l *ListBatchWebhooksResponseLinksItem) GetRel() *string {
	if l == nil {
		return nil
	}
	return l.Rel
}

func (l *ListBatchWebhooksResponseLinksItem) GetSchema() *string {
	if l == nil {
		return nil
	}
	return l.Schema
}

func (l *ListBatchWebhooksResponseLinksItem) GetTargetSchema() *string {
	if l == nil {
		return nil
	}
	return l.TargetSchema
}

func (l *ListBatchWebhooksResponseLinksItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListBatchWebhooksResponseLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListBatchWebhooksResponseLinksItem) SetHref(href *string) {
	l.Href = href
	l.require(listBatchWebhooksResponseLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListBatchWebhooksResponseLinksItem) SetMethod(method *ListBatchWebhooksResponseLinksItemMethod) {
	l.Method = method
	l.require(listBatchWebhooksResponseLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListBatchWebhooksResponseLinksItem) SetRel(rel *string) {
	l.Rel = rel
	l.require(listBatchWebhooksResponseLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListBatchWebhooksResponseLinksItem) SetSchema(schema *string) {
	l.Schema = schema
	l.require(listBatchWebhooksResponseLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListBatchWebhooksResponseLinksItem) SetTargetSchema(targetSchema *string) {
	l.TargetSchema = targetSchema
	l.require(listBatchWebhooksResponseLinksItemFieldTargetSchema)
}

func (l *ListBatchWebhooksResponseLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListBatchWebhooksResponseLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListBatchWebhooksResponseLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListBatchWebhooksResponseLinksItem) MarshalJSON() ([]byte, error) {
	type embed ListBatchWebhooksResponseLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListBatchWebhooksResponseLinksItem) String() string {
	if l == nil {
		return "<nil>"
	}
	if len(l.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(l.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(l); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", l)
}

// The HTTP method that should be used when accessing the URL defined in 'href'.
type ListBatchWebhooksResponseLinksItemMethod string

const (
	ListBatchWebhooksResponseLinksItemMethodGet     ListBatchWebhooksResponseLinksItemMethod = "GET"
	ListBatchWebhooksResponseLinksItemMethodPost    ListBatchWebhooksResponseLinksItemMethod = "POST"
	ListBatchWebhooksResponseLinksItemMethodPut     ListBatchWebhooksResponseLinksItemMethod = "PUT"
	ListBatchWebhooksResponseLinksItemMethodPatch   ListBatchWebhooksResponseLinksItemMethod = "PATCH"
	ListBatchWebhooksResponseLinksItemMethodDelete  ListBatchWebhooksResponseLinksItemMethod = "DELETE"
	ListBatchWebhooksResponseLinksItemMethodOptions ListBatchWebhooksResponseLinksItemMethod = "OPTIONS"
	ListBatchWebhooksResponseLinksItemMethodHead    ListBatchWebhooksResponseLinksItemMethod = "HEAD"
)

func NewListBatchWebhooksResponseLinksItemMethodFromString(s string) (ListBatchWebhooksResponseLinksItemMethod, error) {
	switch s {
	case "GET":
		return ListBatchWebhooksResponseLinksItemMethodGet, nil
	case "POST":
		return ListBatchWebhooksResponseLinksItemMethodPost, nil
	case "PUT":
		return ListBatchWebhooksResponseLinksItemMethodPut, nil
	case "PATCH":
		return ListBatchWebhooksResponseLinksItemMethodPatch, nil
	case "DELETE":
		return ListBatchWebhooksResponseLinksItemMethodDelete, nil
	case "OPTIONS":
		return ListBatchWebhooksResponseLinksItemMethodOptions, nil
	case "HEAD":
		return ListBatchWebhooksResponseLinksItemMethodHead, nil
	}
	var t ListBatchWebhooksResponseLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListBatchWebhooksResponseLinksItemMethod) Ptr() *ListBatchWebhooksResponseLinksItemMethod {
	return &l
}

var (
	updateBatchWebhooksRequestFieldBatchWebhookID = big.NewInt(1 << 0)
	updateBatchWebhooksRequestFieldEnabled        = big.NewInt(1 << 1)
	updateBatchWebhooksRequestFieldURL            = big.NewInt(1 << 2)
)

type UpdateBatchWebhooksRequest struct {
	// The unique id for the batch webhook.
	BatchWebhookID string `json:"-" url:"-"`
	// Whether the webhook receives requests or not.
	Enabled *bool `json:"enabled,omitempty" url:"-"`
	// A valid URL for the Webhook.
	URL *string `json:"url,omitempty" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (u *UpdateBatchWebhooksRequest) require(field *big.Int) {
	next := new(big.Int)
	if u.explicitFields != nil {
		next.Set(u.explicitFields)
	}
	next.Or(next, field)
	u.explicitFields = next
}

// SetBatchWebhookID sets the BatchWebhookID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateBatchWebhooksRequest) SetBatchWebhookID(batchWebhookID string) {
	u.BatchWebhookID = batchWebhookID
	u.require(updateBatchWebhooksRequestFieldBatchWebhookID)
}

// SetEnabled sets the Enabled field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateBatchWebhooksRequest) SetEnabled(enabled *bool) {
	u.Enabled = enabled
	u.require(updateBatchWebhooksRequestFieldEnabled)
}

// SetURL sets the URL field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateBatchWebhooksRequest) SetURL(url *string) {
	u.URL = url
	u.require(updateBatchWebhooksRequestFieldURL)
}

func (u *UpdateBatchWebhooksRequest) UnmarshalJSON(data []byte) error {
	type unmarshaler UpdateBatchWebhooksRequest
	var body unmarshaler
	if err := json.Unmarshal(data, &body); err != nil {
		return err
	}
	*u = UpdateBatchWebhooksRequest(body)
	return nil
}

func (u *UpdateBatchWebhooksRequest) MarshalJSON() ([]byte, error) {
	type embed UpdateBatchWebhooksRequest
	var marshaler = struct {
		embed
	}{
		embed: embed(*u),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, u.explicitFields)
	return json.Marshal(explicitMarshaler)
}
