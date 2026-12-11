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
	time "time"
)

var (
	createBatchesRequestFieldOperations = big.NewInt(1 << 0)
)

type CreateBatchesRequest struct {
	// An array of objects that describes operations to perform.
	Operations []*CreateBatchesRequestOperationsItem `json:"operations" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (c *CreateBatchesRequest) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetOperations sets the Operations field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateBatchesRequest) SetOperations(operations []*CreateBatchesRequestOperationsItem) {
	c.Operations = operations
	c.require(createBatchesRequestFieldOperations)
}

func (c *CreateBatchesRequest) UnmarshalJSON(data []byte) error {
	type unmarshaler CreateBatchesRequest
	var body unmarshaler
	if err := json.Unmarshal(data, &body); err != nil {
		return err
	}
	*c = CreateBatchesRequest(body)
	return nil
}

func (c *CreateBatchesRequest) MarshalJSON() ([]byte, error) {
	type embed CreateBatchesRequest
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

var (
	deleteBatchesRequestFieldBatchID = big.NewInt(1 << 0)
)

type DeleteBatchesRequest struct {
	// The unique id for the batch operation.
	BatchID string `json:"-" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (d *DeleteBatchesRequest) require(field *big.Int) {
	next := new(big.Int)
	if d.explicitFields != nil {
		next.Set(d.explicitFields)
	}
	next.Or(next, field)
	d.explicitFields = next
}

// SetBatchID sets the BatchID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (d *DeleteBatchesRequest) SetBatchID(batchID string) {
	d.BatchID = batchID
	d.require(deleteBatchesRequestFieldBatchID)
}

var (
	getBatchesRequestFieldBatchID       = big.NewInt(1 << 0)
	getBatchesRequestFieldFields        = big.NewInt(1 << 1)
	getBatchesRequestFieldExcludeFields = big.NewInt(1 << 2)
)

type GetBatchesRequest struct {
	// The unique id for the batch operation.
	BatchID string `json:"-" url:"-"`
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (g *GetBatchesRequest) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetBatchID sets the BatchID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetBatchesRequest) SetBatchID(batchID string) {
	g.BatchID = batchID
	g.require(getBatchesRequestFieldBatchID)
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetBatchesRequest) SetFields(fields []*string) {
	g.Fields = fields
	g.require(getBatchesRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetBatchesRequest) SetExcludeFields(excludeFields []*string) {
	g.ExcludeFields = excludeFields
	g.require(getBatchesRequestFieldExcludeFields)
}

var (
	listBatchesRequestFieldFields        = big.NewInt(1 << 0)
	listBatchesRequestFieldExcludeFields = big.NewInt(1 << 1)
	listBatchesRequestFieldCount         = big.NewInt(1 << 2)
	listBatchesRequestFieldOffset        = big.NewInt(1 << 3)
)

type ListBatchesRequest struct {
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

func (l *ListBatchesRequest) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListBatchesRequest) SetFields(fields []*string) {
	l.Fields = fields
	l.require(listBatchesRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListBatchesRequest) SetExcludeFields(excludeFields []*string) {
	l.ExcludeFields = excludeFields
	l.require(listBatchesRequestFieldExcludeFields)
}

// SetCount sets the Count field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListBatchesRequest) SetCount(count *int) {
	l.Count = count
	l.require(listBatchesRequestFieldCount)
}

// SetOffset sets the Offset field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListBatchesRequest) SetOffset(offset *int) {
	l.Offset = offset
	l.require(listBatchesRequestFieldOffset)
}

var (
	batchFieldLinks              = big.NewInt(1 << 0)
	batchFieldCompletedAt        = big.NewInt(1 << 1)
	batchFieldErroredOperations  = big.NewInt(1 << 2)
	batchFieldFinishedOperations = big.NewInt(1 << 3)
	batchFieldID                 = big.NewInt(1 << 4)
	batchFieldResponseBodyURL    = big.NewInt(1 << 5)
	batchFieldStatus             = big.NewInt(1 << 6)
	batchFieldSubmittedAt        = big.NewInt(1 << 7)
	batchFieldTotalOperations    = big.NewInt(1 << 8)
)

// The status of a batch request
type Batch struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*BatchLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// The date and time when all operations in the batch request completed in ISO 8601 format.
	CompletedAt *BatchCompletedAt `json:"completed_at,omitempty" url:"completed_at,omitempty"`
	// The number of completed operations that returned an error.
	ErroredOperations *int `json:"errored_operations,omitempty" url:"errored_operations,omitempty"`
	// The number of completed operations. This includes operations that returned an error.
	FinishedOperations *int `json:"finished_operations,omitempty" url:"finished_operations,omitempty"`
	// A string that uniquely identifies this batch request.
	ID *string `json:"id,omitempty" url:"id,omitempty"`
	// The URL of the gzipped archive of the results of all the operations.
	ResponseBodyURL *string `json:"response_body_url,omitempty" url:"response_body_url,omitempty"`
	// The status of the batch call. [Learn more](https://mailchimp.com/developer/marketing/guides/run-async-requests-batch-endpoint/#check-the-status-of-a-batch-operation) about the batch operation status.
	Status *BatchStatus `json:"status,omitempty" url:"status,omitempty"`
	// The date and time when the server received the batch request in ISO 8601 format.
	SubmittedAt *time.Time `json:"submitted_at,omitempty" url:"submitted_at,omitempty"`
	// The total number of operations to complete as part of this batch request. For GET requests requiring pagination, each page counts as a separate operation.
	TotalOperations *int `json:"total_operations,omitempty" url:"total_operations,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (b *Batch) GetLinks() []*BatchLinksItem {
	if b == nil {
		return nil
	}
	return b.Links
}

func (b *Batch) GetCompletedAt() *BatchCompletedAt {
	if b == nil {
		return nil
	}
	return b.CompletedAt
}

func (b *Batch) GetErroredOperations() *int {
	if b == nil {
		return nil
	}
	return b.ErroredOperations
}

func (b *Batch) GetFinishedOperations() *int {
	if b == nil {
		return nil
	}
	return b.FinishedOperations
}

func (b *Batch) GetID() *string {
	if b == nil {
		return nil
	}
	return b.ID
}

func (b *Batch) GetResponseBodyURL() *string {
	if b == nil {
		return nil
	}
	return b.ResponseBodyURL
}

func (b *Batch) GetStatus() *BatchStatus {
	if b == nil {
		return nil
	}
	return b.Status
}

func (b *Batch) GetSubmittedAt() *time.Time {
	if b == nil {
		return nil
	}
	return b.SubmittedAt
}

func (b *Batch) GetTotalOperations() *int {
	if b == nil {
		return nil
	}
	return b.TotalOperations
}

func (b *Batch) GetExtraProperties() map[string]interface{} {
	if b == nil {
		return nil
	}
	return b.extraProperties
}

func (b *Batch) require(field *big.Int) {
	next := new(big.Int)
	if b.explicitFields != nil {
		next.Set(b.explicitFields)
	}
	next.Or(next, field)
	b.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (b *Batch) SetLinks(links []*BatchLinksItem) {
	b.Links = links
	b.require(batchFieldLinks)
}

// SetCompletedAt sets the CompletedAt field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (b *Batch) SetCompletedAt(completedAt *BatchCompletedAt) {
	b.CompletedAt = completedAt
	b.require(batchFieldCompletedAt)
}

// SetErroredOperations sets the ErroredOperations field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (b *Batch) SetErroredOperations(erroredOperations *int) {
	b.ErroredOperations = erroredOperations
	b.require(batchFieldErroredOperations)
}

// SetFinishedOperations sets the FinishedOperations field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (b *Batch) SetFinishedOperations(finishedOperations *int) {
	b.FinishedOperations = finishedOperations
	b.require(batchFieldFinishedOperations)
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (b *Batch) SetID(id *string) {
	b.ID = id
	b.require(batchFieldID)
}

// SetResponseBodyURL sets the ResponseBodyURL field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (b *Batch) SetResponseBodyURL(responseBodyURL *string) {
	b.ResponseBodyURL = responseBodyURL
	b.require(batchFieldResponseBodyURL)
}

// SetStatus sets the Status field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (b *Batch) SetStatus(status *BatchStatus) {
	b.Status = status
	b.require(batchFieldStatus)
}

// SetSubmittedAt sets the SubmittedAt field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (b *Batch) SetSubmittedAt(submittedAt *time.Time) {
	b.SubmittedAt = submittedAt
	b.require(batchFieldSubmittedAt)
}

// SetTotalOperations sets the TotalOperations field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (b *Batch) SetTotalOperations(totalOperations *int) {
	b.TotalOperations = totalOperations
	b.require(batchFieldTotalOperations)
}

func (b *Batch) UnmarshalJSON(data []byte) error {
	type embed Batch
	var unmarshaler = struct {
		embed
		SubmittedAt *internal.DateTime `json:"submitted_at,omitempty"`
	}{
		embed: embed(*b),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*b = Batch(unmarshaler.embed)
	b.SubmittedAt = unmarshaler.SubmittedAt.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *b)
	if err != nil {
		return err
	}
	b.extraProperties = extraProperties
	b.rawJSON = json.RawMessage(data)
	return nil
}

func (b *Batch) MarshalJSON() ([]byte, error) {
	type embed Batch
	var marshaler = struct {
		embed
		SubmittedAt *internal.DateTime `json:"submitted_at,omitempty"`
	}{
		embed:       embed(*b),
		SubmittedAt: internal.NewOptionalDateTime(b.SubmittedAt),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, b.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (b *Batch) String() string {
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

// The date and time when all operations in the batch request completed in ISO 8601 format.
type BatchCompletedAt struct {
	DateTime            time.Time
	BatchCompletedAtOne BatchCompletedAtOne

	typ string
}

func (b *BatchCompletedAt) GetDateTime() time.Time {
	if b == nil {
		return time.Time{}
	}
	return b.DateTime
}

func (b *BatchCompletedAt) GetBatchCompletedAtOne() BatchCompletedAtOne {
	if b == nil {
		return ""
	}
	return b.BatchCompletedAtOne
}

func (b *BatchCompletedAt) UnmarshalJSON(data []byte) error {
	var valueDateTime *internal.DateTime
	if err := json.Unmarshal(data, &valueDateTime); err == nil {
		b.typ = "DateTime"
		b.DateTime = valueDateTime.Time()
		return nil
	}
	var valueBatchCompletedAtOne BatchCompletedAtOne
	if err := json.Unmarshal(data, &valueBatchCompletedAtOne); err == nil {
		b.typ = "BatchCompletedAtOne"
		b.BatchCompletedAtOne = valueBatchCompletedAtOne
		return nil
	}
	return fmt.Errorf("%s cannot be deserialized as a %T", data, b)
}

func (b BatchCompletedAt) MarshalJSON() ([]byte, error) {
	if b.typ == "DateTime" || !b.DateTime.IsZero() {
		return json.Marshal(internal.NewDateTime(b.DateTime))
	}
	if b.typ == "BatchCompletedAtOne" || b.BatchCompletedAtOne != "" {
		return json.Marshal(b.BatchCompletedAtOne)
	}
	return nil, fmt.Errorf("type %T does not include a non-empty union type", b)
}

type BatchCompletedAtVisitor interface {
	VisitDateTime(time.Time) error
	VisitBatchCompletedAtOne(BatchCompletedAtOne) error
}

func (b *BatchCompletedAt) Accept(visitor BatchCompletedAtVisitor) error {
	if b.typ == "DateTime" || !b.DateTime.IsZero() {
		return visitor.VisitDateTime(b.DateTime)
	}
	if b.typ == "BatchCompletedAtOne" || b.BatchCompletedAtOne != "" {
		return visitor.VisitBatchCompletedAtOne(b.BatchCompletedAtOne)
	}
	return fmt.Errorf("type %T does not include a non-empty union type", b)
}

type BatchCompletedAtOne string

const (
	BatchCompletedAtOneEmpty BatchCompletedAtOne = ""
)

func NewBatchCompletedAtOneFromString(s string) (BatchCompletedAtOne, error) {
	switch s {
	case "":
		return BatchCompletedAtOneEmpty, nil
	}
	var t BatchCompletedAtOne
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (b BatchCompletedAtOne) Ptr() *BatchCompletedAtOne {
	return &b
}

var (
	batchLinksItemFieldHref         = big.NewInt(1 << 0)
	batchLinksItemFieldMethod       = big.NewInt(1 << 1)
	batchLinksItemFieldRel          = big.NewInt(1 << 2)
	batchLinksItemFieldSchema       = big.NewInt(1 << 3)
	batchLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type BatchLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *BatchLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (b *BatchLinksItem) GetHref() *string {
	if b == nil {
		return nil
	}
	return b.Href
}

func (b *BatchLinksItem) GetMethod() *BatchLinksItemMethod {
	if b == nil {
		return nil
	}
	return b.Method
}

func (b *BatchLinksItem) GetRel() *string {
	if b == nil {
		return nil
	}
	return b.Rel
}

func (b *BatchLinksItem) GetSchema() *string {
	if b == nil {
		return nil
	}
	return b.Schema
}

func (b *BatchLinksItem) GetTargetSchema() *string {
	if b == nil {
		return nil
	}
	return b.TargetSchema
}

func (b *BatchLinksItem) GetExtraProperties() map[string]interface{} {
	if b == nil {
		return nil
	}
	return b.extraProperties
}

func (b *BatchLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if b.explicitFields != nil {
		next.Set(b.explicitFields)
	}
	next.Or(next, field)
	b.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (b *BatchLinksItem) SetHref(href *string) {
	b.Href = href
	b.require(batchLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (b *BatchLinksItem) SetMethod(method *BatchLinksItemMethod) {
	b.Method = method
	b.require(batchLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (b *BatchLinksItem) SetRel(rel *string) {
	b.Rel = rel
	b.require(batchLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (b *BatchLinksItem) SetSchema(schema *string) {
	b.Schema = schema
	b.require(batchLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (b *BatchLinksItem) SetTargetSchema(targetSchema *string) {
	b.TargetSchema = targetSchema
	b.require(batchLinksItemFieldTargetSchema)
}

func (b *BatchLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler BatchLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*b = BatchLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *b)
	if err != nil {
		return err
	}
	b.extraProperties = extraProperties
	b.rawJSON = json.RawMessage(data)
	return nil
}

func (b *BatchLinksItem) MarshalJSON() ([]byte, error) {
	type embed BatchLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*b),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, b.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (b *BatchLinksItem) String() string {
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
type BatchLinksItemMethod string

const (
	BatchLinksItemMethodGet     BatchLinksItemMethod = "GET"
	BatchLinksItemMethodPost    BatchLinksItemMethod = "POST"
	BatchLinksItemMethodPut     BatchLinksItemMethod = "PUT"
	BatchLinksItemMethodPatch   BatchLinksItemMethod = "PATCH"
	BatchLinksItemMethodDelete  BatchLinksItemMethod = "DELETE"
	BatchLinksItemMethodOptions BatchLinksItemMethod = "OPTIONS"
	BatchLinksItemMethodHead    BatchLinksItemMethod = "HEAD"
)

func NewBatchLinksItemMethodFromString(s string) (BatchLinksItemMethod, error) {
	switch s {
	case "GET":
		return BatchLinksItemMethodGet, nil
	case "POST":
		return BatchLinksItemMethodPost, nil
	case "PUT":
		return BatchLinksItemMethodPut, nil
	case "PATCH":
		return BatchLinksItemMethodPatch, nil
	case "DELETE":
		return BatchLinksItemMethodDelete, nil
	case "OPTIONS":
		return BatchLinksItemMethodOptions, nil
	case "HEAD":
		return BatchLinksItemMethodHead, nil
	}
	var t BatchLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (b BatchLinksItemMethod) Ptr() *BatchLinksItemMethod {
	return &b
}

// The status of the batch call. [Learn more](https://mailchimp.com/developer/marketing/guides/run-async-requests-batch-endpoint/#check-the-status-of-a-batch-operation) about the batch operation status.
type BatchStatus string

const (
	BatchStatusPending       BatchStatus = "pending"
	BatchStatusPreprocessing BatchStatus = "preprocessing"
	BatchStatusStarted       BatchStatus = "started"
	BatchStatusFinalizing    BatchStatus = "finalizing"
	BatchStatusFinished      BatchStatus = "finished"
)

func NewBatchStatusFromString(s string) (BatchStatus, error) {
	switch s {
	case "pending":
		return BatchStatusPending, nil
	case "preprocessing":
		return BatchStatusPreprocessing, nil
	case "started":
		return BatchStatusStarted, nil
	case "finalizing":
		return BatchStatusFinalizing, nil
	case "finished":
		return BatchStatusFinished, nil
	}
	var t BatchStatus
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (b BatchStatus) Ptr() *BatchStatus {
	return &b
}

var (
	createBatchesRequestOperationsItemFieldBody        = big.NewInt(1 << 0)
	createBatchesRequestOperationsItemFieldHeaders     = big.NewInt(1 << 1)
	createBatchesRequestOperationsItemFieldMethod      = big.NewInt(1 << 2)
	createBatchesRequestOperationsItemFieldOperationID = big.NewInt(1 << 3)
	createBatchesRequestOperationsItemFieldParams      = big.NewInt(1 << 4)
	createBatchesRequestOperationsItemFieldPath        = big.NewInt(1 << 5)
)

type CreateBatchesRequestOperationsItem struct {
	// A string containing the JSON body to use with the request.
	Body *string `json:"body,omitempty" url:"body,omitempty"`
	// Any HTTP headers to include with the request.
	Headers *CreateBatchesRequestOperationsItemHeaders `json:"headers,omitempty" url:"headers,omitempty"`
	// The HTTP method to use for the operation.
	Method CreateBatchesRequestOperationsItemMethod `json:"method" url:"method"`
	// An optional client-supplied id returned with the operation results.
	OperationID *string `json:"operation_id,omitempty" url:"operation_id,omitempty"`
	// Any request query parameters. Example parameters: {"count":10, "offset":0}
	Params *CreateBatchesRequestOperationsItemParams `json:"params,omitempty" url:"params,omitempty"`
	// The relative path to use for the operation.
	Path string `json:"path" url:"path"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CreateBatchesRequestOperationsItem) GetBody() *string {
	if c == nil {
		return nil
	}
	return c.Body
}

func (c *CreateBatchesRequestOperationsItem) GetHeaders() *CreateBatchesRequestOperationsItemHeaders {
	if c == nil {
		return nil
	}
	return c.Headers
}

func (c *CreateBatchesRequestOperationsItem) GetMethod() CreateBatchesRequestOperationsItemMethod {
	if c == nil {
		return ""
	}
	return c.Method
}

func (c *CreateBatchesRequestOperationsItem) GetOperationID() *string {
	if c == nil {
		return nil
	}
	return c.OperationID
}

func (c *CreateBatchesRequestOperationsItem) GetParams() *CreateBatchesRequestOperationsItemParams {
	if c == nil {
		return nil
	}
	return c.Params
}

func (c *CreateBatchesRequestOperationsItem) GetPath() string {
	if c == nil {
		return ""
	}
	return c.Path
}

func (c *CreateBatchesRequestOperationsItem) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CreateBatchesRequestOperationsItem) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetBody sets the Body field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateBatchesRequestOperationsItem) SetBody(body *string) {
	c.Body = body
	c.require(createBatchesRequestOperationsItemFieldBody)
}

// SetHeaders sets the Headers field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateBatchesRequestOperationsItem) SetHeaders(headers *CreateBatchesRequestOperationsItemHeaders) {
	c.Headers = headers
	c.require(createBatchesRequestOperationsItemFieldHeaders)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateBatchesRequestOperationsItem) SetMethod(method CreateBatchesRequestOperationsItemMethod) {
	c.Method = method
	c.require(createBatchesRequestOperationsItemFieldMethod)
}

// SetOperationID sets the OperationID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateBatchesRequestOperationsItem) SetOperationID(operationID *string) {
	c.OperationID = operationID
	c.require(createBatchesRequestOperationsItemFieldOperationID)
}

// SetParams sets the Params field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateBatchesRequestOperationsItem) SetParams(params *CreateBatchesRequestOperationsItemParams) {
	c.Params = params
	c.require(createBatchesRequestOperationsItemFieldParams)
}

// SetPath sets the Path field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateBatchesRequestOperationsItem) SetPath(path string) {
	c.Path = path
	c.require(createBatchesRequestOperationsItemFieldPath)
}

func (c *CreateBatchesRequestOperationsItem) UnmarshalJSON(data []byte) error {
	type unmarshaler CreateBatchesRequestOperationsItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CreateBatchesRequestOperationsItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CreateBatchesRequestOperationsItem) MarshalJSON() ([]byte, error) {
	type embed CreateBatchesRequestOperationsItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CreateBatchesRequestOperationsItem) String() string {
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

// Any HTTP headers to include with the request.
type CreateBatchesRequestOperationsItemHeaders struct {

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CreateBatchesRequestOperationsItemHeaders) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CreateBatchesRequestOperationsItemHeaders) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

func (c *CreateBatchesRequestOperationsItemHeaders) UnmarshalJSON(data []byte) error {
	type unmarshaler CreateBatchesRequestOperationsItemHeaders
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CreateBatchesRequestOperationsItemHeaders(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CreateBatchesRequestOperationsItemHeaders) MarshalJSON() ([]byte, error) {
	type embed CreateBatchesRequestOperationsItemHeaders
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CreateBatchesRequestOperationsItemHeaders) String() string {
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

// The HTTP method to use for the operation.
type CreateBatchesRequestOperationsItemMethod string

const (
	CreateBatchesRequestOperationsItemMethodGet    CreateBatchesRequestOperationsItemMethod = "GET"
	CreateBatchesRequestOperationsItemMethodPost   CreateBatchesRequestOperationsItemMethod = "POST"
	CreateBatchesRequestOperationsItemMethodPut    CreateBatchesRequestOperationsItemMethod = "PUT"
	CreateBatchesRequestOperationsItemMethodPatch  CreateBatchesRequestOperationsItemMethod = "PATCH"
	CreateBatchesRequestOperationsItemMethodDelete CreateBatchesRequestOperationsItemMethod = "DELETE"
)

func NewCreateBatchesRequestOperationsItemMethodFromString(s string) (CreateBatchesRequestOperationsItemMethod, error) {
	switch s {
	case "GET":
		return CreateBatchesRequestOperationsItemMethodGet, nil
	case "POST":
		return CreateBatchesRequestOperationsItemMethodPost, nil
	case "PUT":
		return CreateBatchesRequestOperationsItemMethodPut, nil
	case "PATCH":
		return CreateBatchesRequestOperationsItemMethodPatch, nil
	case "DELETE":
		return CreateBatchesRequestOperationsItemMethodDelete, nil
	}
	var t CreateBatchesRequestOperationsItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (c CreateBatchesRequestOperationsItemMethod) Ptr() *CreateBatchesRequestOperationsItemMethod {
	return &c
}

// Any request query parameters. Example parameters: {"count":10, "offset":0}
type CreateBatchesRequestOperationsItemParams struct {

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CreateBatchesRequestOperationsItemParams) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CreateBatchesRequestOperationsItemParams) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

func (c *CreateBatchesRequestOperationsItemParams) UnmarshalJSON(data []byte) error {
	type unmarshaler CreateBatchesRequestOperationsItemParams
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CreateBatchesRequestOperationsItemParams(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CreateBatchesRequestOperationsItemParams) MarshalJSON() ([]byte, error) {
	type embed CreateBatchesRequestOperationsItemParams
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CreateBatchesRequestOperationsItemParams) String() string {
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
	listBatchesResponseFieldLinks      = big.NewInt(1 << 0)
	listBatchesResponseFieldBatches    = big.NewInt(1 << 1)
	listBatchesResponseFieldTotalItems = big.NewInt(1 << 2)
)

// A summary of batch requests that have been made.
type ListBatchesResponse struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*ListBatchesResponseLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// An array of objects representing batch calls.
	Batches []*Batch `json:"batches,omitempty" url:"batches,omitempty"`
	// The total number of items matching the query regardless of pagination.
	TotalItems *int `json:"total_items,omitempty" url:"total_items,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListBatchesResponse) GetLinks() []*ListBatchesResponseLinksItem {
	if l == nil {
		return nil
	}
	return l.Links
}

func (l *ListBatchesResponse) GetBatches() []*Batch {
	if l == nil {
		return nil
	}
	return l.Batches
}

func (l *ListBatchesResponse) GetTotalItems() *int {
	if l == nil {
		return nil
	}
	return l.TotalItems
}

func (l *ListBatchesResponse) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListBatchesResponse) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListBatchesResponse) SetLinks(links []*ListBatchesResponseLinksItem) {
	l.Links = links
	l.require(listBatchesResponseFieldLinks)
}

// SetBatches sets the Batches field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListBatchesResponse) SetBatches(batches []*Batch) {
	l.Batches = batches
	l.require(listBatchesResponseFieldBatches)
}

// SetTotalItems sets the TotalItems field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListBatchesResponse) SetTotalItems(totalItems *int) {
	l.TotalItems = totalItems
	l.require(listBatchesResponseFieldTotalItems)
}

func (l *ListBatchesResponse) UnmarshalJSON(data []byte) error {
	type unmarshaler ListBatchesResponse
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListBatchesResponse(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListBatchesResponse) MarshalJSON() ([]byte, error) {
	type embed ListBatchesResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListBatchesResponse) String() string {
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
	listBatchesResponseLinksItemFieldHref         = big.NewInt(1 << 0)
	listBatchesResponseLinksItemFieldMethod       = big.NewInt(1 << 1)
	listBatchesResponseLinksItemFieldRel          = big.NewInt(1 << 2)
	listBatchesResponseLinksItemFieldSchema       = big.NewInt(1 << 3)
	listBatchesResponseLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type ListBatchesResponseLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *ListBatchesResponseLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (l *ListBatchesResponseLinksItem) GetHref() *string {
	if l == nil {
		return nil
	}
	return l.Href
}

func (l *ListBatchesResponseLinksItem) GetMethod() *ListBatchesResponseLinksItemMethod {
	if l == nil {
		return nil
	}
	return l.Method
}

func (l *ListBatchesResponseLinksItem) GetRel() *string {
	if l == nil {
		return nil
	}
	return l.Rel
}

func (l *ListBatchesResponseLinksItem) GetSchema() *string {
	if l == nil {
		return nil
	}
	return l.Schema
}

func (l *ListBatchesResponseLinksItem) GetTargetSchema() *string {
	if l == nil {
		return nil
	}
	return l.TargetSchema
}

func (l *ListBatchesResponseLinksItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListBatchesResponseLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListBatchesResponseLinksItem) SetHref(href *string) {
	l.Href = href
	l.require(listBatchesResponseLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListBatchesResponseLinksItem) SetMethod(method *ListBatchesResponseLinksItemMethod) {
	l.Method = method
	l.require(listBatchesResponseLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListBatchesResponseLinksItem) SetRel(rel *string) {
	l.Rel = rel
	l.require(listBatchesResponseLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListBatchesResponseLinksItem) SetSchema(schema *string) {
	l.Schema = schema
	l.require(listBatchesResponseLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListBatchesResponseLinksItem) SetTargetSchema(targetSchema *string) {
	l.TargetSchema = targetSchema
	l.require(listBatchesResponseLinksItemFieldTargetSchema)
}

func (l *ListBatchesResponseLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListBatchesResponseLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListBatchesResponseLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListBatchesResponseLinksItem) MarshalJSON() ([]byte, error) {
	type embed ListBatchesResponseLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListBatchesResponseLinksItem) String() string {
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
type ListBatchesResponseLinksItemMethod string

const (
	ListBatchesResponseLinksItemMethodGet     ListBatchesResponseLinksItemMethod = "GET"
	ListBatchesResponseLinksItemMethodPost    ListBatchesResponseLinksItemMethod = "POST"
	ListBatchesResponseLinksItemMethodPut     ListBatchesResponseLinksItemMethod = "PUT"
	ListBatchesResponseLinksItemMethodPatch   ListBatchesResponseLinksItemMethod = "PATCH"
	ListBatchesResponseLinksItemMethodDelete  ListBatchesResponseLinksItemMethod = "DELETE"
	ListBatchesResponseLinksItemMethodOptions ListBatchesResponseLinksItemMethod = "OPTIONS"
	ListBatchesResponseLinksItemMethodHead    ListBatchesResponseLinksItemMethod = "HEAD"
)

func NewListBatchesResponseLinksItemMethodFromString(s string) (ListBatchesResponseLinksItemMethod, error) {
	switch s {
	case "GET":
		return ListBatchesResponseLinksItemMethodGet, nil
	case "POST":
		return ListBatchesResponseLinksItemMethodPost, nil
	case "PUT":
		return ListBatchesResponseLinksItemMethodPut, nil
	case "PATCH":
		return ListBatchesResponseLinksItemMethodPatch, nil
	case "DELETE":
		return ListBatchesResponseLinksItemMethodDelete, nil
	case "OPTIONS":
		return ListBatchesResponseLinksItemMethodOptions, nil
	case "HEAD":
		return ListBatchesResponseLinksItemMethodHead, nil
	}
	var t ListBatchesResponseLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListBatchesResponseLinksItemMethod) Ptr() *ListBatchesResponseLinksItemMethod {
	return &l
}
