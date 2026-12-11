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
	createSegmentRequestFieldDefinition = big.NewInt(1 << 0)
	createSegmentRequestFieldListID     = big.NewInt(1 << 1)
	createSegmentRequestFieldName       = big.NewInt(1 << 2)
)

type CreateSegmentRequest struct {
	Definition *SegmentDefinition `json:"definition" url:"-"`
	// The unique ID of the list that contains the segment.
	ListID string `json:"list_id" url:"-"`
	// The name of the segment.
	Name string `json:"name" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (c *CreateSegmentRequest) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetDefinition sets the Definition field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateSegmentRequest) SetDefinition(definition *SegmentDefinition) {
	c.Definition = definition
	c.require(createSegmentRequestFieldDefinition)
}

// SetListID sets the ListID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateSegmentRequest) SetListID(listID string) {
	c.ListID = listID
	c.require(createSegmentRequestFieldListID)
}

// SetName sets the Name field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateSegmentRequest) SetName(name string) {
	c.Name = name
	c.require(createSegmentRequestFieldName)
}

func (c *CreateSegmentRequest) UnmarshalJSON(data []byte) error {
	type unmarshaler CreateSegmentRequest
	var body unmarshaler
	if err := json.Unmarshal(data, &body); err != nil {
		return err
	}
	*c = CreateSegmentRequest(body)
	return nil
}

func (c *CreateSegmentRequest) MarshalJSON() ([]byte, error) {
	type embed CreateSegmentRequest
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

var (
	createSegmentSnapshotRequestFieldSegmentID = big.NewInt(1 << 0)
)

type CreateSegmentSnapshotRequest struct {
	// The unique id for the segment.
	SegmentID string `json:"-" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (c *CreateSegmentSnapshotRequest) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetSegmentID sets the SegmentID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateSegmentSnapshotRequest) SetSegmentID(segmentID string) {
	c.SegmentID = segmentID
	c.require(createSegmentSnapshotRequestFieldSegmentID)
}

var (
	deleteSegmentRequestFieldSegmentID = big.NewInt(1 << 0)
)

type DeleteSegmentRequest struct {
	// The unique id for the segment.
	SegmentID string `json:"-" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (d *DeleteSegmentRequest) require(field *big.Int) {
	next := new(big.Int)
	if d.explicitFields != nil {
		next.Set(d.explicitFields)
	}
	next.Or(next, field)
	d.explicitFields = next
}

// SetSegmentID sets the SegmentID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (d *DeleteSegmentRequest) SetSegmentID(segmentID string) {
	d.SegmentID = segmentID
	d.require(deleteSegmentRequestFieldSegmentID)
}

var (
	getSegmentRequestFieldSegmentID     = big.NewInt(1 << 0)
	getSegmentRequestFieldFields        = big.NewInt(1 << 1)
	getSegmentRequestFieldExcludeFields = big.NewInt(1 << 2)
)

type GetSegmentRequest struct {
	// The unique id for the segment.
	SegmentID string `json:"-" url:"-"`
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (g *GetSegmentRequest) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetSegmentID sets the SegmentID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentRequest) SetSegmentID(segmentID string) {
	g.SegmentID = segmentID
	g.require(getSegmentRequestFieldSegmentID)
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentRequest) SetFields(fields []*string) {
	g.Fields = fields
	g.require(getSegmentRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentRequest) SetExcludeFields(excludeFields []*string) {
	g.ExcludeFields = excludeFields
	g.require(getSegmentRequestFieldExcludeFields)
}

var (
	getSegmentCountRequestFieldSegmentID = big.NewInt(1 << 0)
)

type GetSegmentCountRequest struct {
	// The unique id for the segment.
	SegmentID string `json:"-" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (g *GetSegmentCountRequest) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetSegmentID sets the SegmentID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentCountRequest) SetSegmentID(segmentID string) {
	g.SegmentID = segmentID
	g.require(getSegmentCountRequestFieldSegmentID)
}

var (
	getSegmentListRequestFieldFields        = big.NewInt(1 << 0)
	getSegmentListRequestFieldExcludeFields = big.NewInt(1 << 1)
	getSegmentListRequestFieldCount         = big.NewInt(1 << 2)
	getSegmentListRequestFieldCursor        = big.NewInt(1 << 3)
	getSegmentListRequestFieldListID        = big.NewInt(1 << 4)
	getSegmentListRequestFieldSortField     = big.NewInt(1 << 5)
	getSegmentListRequestFieldSortDir       = big.NewInt(1 << 6)
)

type GetSegmentListRequest struct {
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`
	// The number of segments to return. The default is 10. Use a whole number from 1 to 1000. If you use a different value, the API returns a 400 error. The API does not change the value.
	Count *int `json:"-" url:"count,omitempty"`
	// To get the next page of segments, set `cursor` to the `next_cursor` value from the previous response. Do not make or change a cursor value. If you do, pagination can stop without notice. To get the first page, do not include `cursor`. If a response does not contain `next_cursor`, there are no more pages. If segments are created or deleted while you get the pages, the response can skip or repeat a segment.
	Cursor *string `json:"-" url:"cursor,omitempty"`
	// The unique ID of the list to get segments from.
	ListID string `json:"-" url:"list_id"`
	// The field to sort the segments by.
	SortField *GetSegmentListRequestSortField `json:"-" url:"sort_field,omitempty"`
	// The sort direction. The default is DESC. Use ASC or DESC. The value is not case-sensitive. If you use a different value, the API returns a 400 error.
	SortDir *GetSegmentListRequestSortDir `json:"-" url:"sort_dir,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (g *GetSegmentListRequest) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentListRequest) SetFields(fields []*string) {
	g.Fields = fields
	g.require(getSegmentListRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentListRequest) SetExcludeFields(excludeFields []*string) {
	g.ExcludeFields = excludeFields
	g.require(getSegmentListRequestFieldExcludeFields)
}

// SetCount sets the Count field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentListRequest) SetCount(count *int) {
	g.Count = count
	g.require(getSegmentListRequestFieldCount)
}

// SetCursor sets the Cursor field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentListRequest) SetCursor(cursor *string) {
	g.Cursor = cursor
	g.require(getSegmentListRequestFieldCursor)
}

// SetListID sets the ListID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentListRequest) SetListID(listID string) {
	g.ListID = listID
	g.require(getSegmentListRequestFieldListID)
}

// SetSortField sets the SortField field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentListRequest) SetSortField(sortField *GetSegmentListRequestSortField) {
	g.SortField = sortField
	g.require(getSegmentListRequestFieldSortField)
}

// SetSortDir sets the SortDir field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentListRequest) SetSortDir(sortDir *GetSegmentListRequestSortDir) {
	g.SortDir = sortDir
	g.require(getSegmentListRequestFieldSortDir)
}

var (
	getSegmentSnapshotRequestFieldSegmentID  = big.NewInt(1 << 0)
	getSegmentSnapshotRequestFieldSnapshotID = big.NewInt(1 << 1)
)

type GetSegmentSnapshotRequest struct {
	// The unique id for the segment.
	SegmentID string `json:"-" url:"-"`
	// The unique id for the snapshot.
	SnapshotID string `json:"-" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (g *GetSegmentSnapshotRequest) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetSegmentID sets the SegmentID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentSnapshotRequest) SetSegmentID(segmentID string) {
	g.SegmentID = segmentID
	g.require(getSegmentSnapshotRequestFieldSegmentID)
}

// SetSnapshotID sets the SnapshotID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentSnapshotRequest) SetSnapshotID(snapshotID string) {
	g.SnapshotID = snapshotID
	g.require(getSegmentSnapshotRequestFieldSnapshotID)
}

var (
	getSegmentSnapshotContactIDListRequestFieldSegmentID     = big.NewInt(1 << 0)
	getSegmentSnapshotContactIDListRequestFieldSnapshotID    = big.NewInt(1 << 1)
	getSegmentSnapshotContactIDListRequestFieldFields        = big.NewInt(1 << 2)
	getSegmentSnapshotContactIDListRequestFieldExcludeFields = big.NewInt(1 << 3)
	getSegmentSnapshotContactIDListRequestFieldCount         = big.NewInt(1 << 4)
	getSegmentSnapshotContactIDListRequestFieldLimit         = big.NewInt(1 << 5)
	getSegmentSnapshotContactIDListRequestFieldCursor        = big.NewInt(1 << 6)
)

type GetSegmentSnapshotContactIDListRequest struct {
	// The unique id for the segment.
	SegmentID string `json:"-" url:"-"`
	// The unique id for the snapshot.
	SnapshotID string `json:"-" url:"-"`
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`
	// The number of records to return. Default value is 10. Maximum value is 1000
	Count *int `json:"-" url:"count,omitempty"`
	// The number of members to return in one page. The default is 1000. The maximum is 100000.
	Limit *int `json:"-" url:"limit,omitempty"`
	// Paginate through a collection of records by setting the `cursor` parameter to a `next_cursor` attribute returned by a previous request. Default value fetches the first "page" of results.
	Cursor *string `json:"-" url:"cursor,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (g *GetSegmentSnapshotContactIDListRequest) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetSegmentID sets the SegmentID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentSnapshotContactIDListRequest) SetSegmentID(segmentID string) {
	g.SegmentID = segmentID
	g.require(getSegmentSnapshotContactIDListRequestFieldSegmentID)
}

// SetSnapshotID sets the SnapshotID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentSnapshotContactIDListRequest) SetSnapshotID(snapshotID string) {
	g.SnapshotID = snapshotID
	g.require(getSegmentSnapshotContactIDListRequestFieldSnapshotID)
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentSnapshotContactIDListRequest) SetFields(fields []*string) {
	g.Fields = fields
	g.require(getSegmentSnapshotContactIDListRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentSnapshotContactIDListRequest) SetExcludeFields(excludeFields []*string) {
	g.ExcludeFields = excludeFields
	g.require(getSegmentSnapshotContactIDListRequestFieldExcludeFields)
}

// SetCount sets the Count field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentSnapshotContactIDListRequest) SetCount(count *int) {
	g.Count = count
	g.require(getSegmentSnapshotContactIDListRequestFieldCount)
}

// SetLimit sets the Limit field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentSnapshotContactIDListRequest) SetLimit(limit *int) {
	g.Limit = limit
	g.require(getSegmentSnapshotContactIDListRequestFieldLimit)
}

// SetCursor sets the Cursor field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentSnapshotContactIDListRequest) SetCursor(cursor *string) {
	g.Cursor = cursor
	g.require(getSegmentSnapshotContactIDListRequestFieldCursor)
}

var (
	segmentDefinitionFieldConditions    = big.NewInt(1 << 0)
	segmentDefinitionFieldContacts      = big.NewInt(1 << 1)
	segmentDefinitionFieldExtra         = big.NewInt(1 << 2)
	segmentDefinitionFieldField         = big.NewInt(1 << 3)
	segmentDefinitionFieldFilters       = big.NewInt(1 << 4)
	segmentDefinitionFieldLocation      = big.NewInt(1 << 5)
	segmentDefinitionFieldMatch         = big.NewInt(1 << 6)
	segmentDefinitionFieldOp            = big.NewInt(1 << 7)
	segmentDefinitionFieldSchemaVersion = big.NewInt(1 << 8)
	segmentDefinitionFieldValue         = big.NewInt(1 << 9)
	segmentDefinitionFieldValueOp       = big.NewInt(1 << 10)
)

// A node in a segment definition. A node is a group or a condition. A group contains the `match` property and combines the nodes in its `conditions` array. A condition contains the `field` property and tests one contact attribute. A node cannot contain both `match` and `field`. The root node of a definition is always a group. In a request, the root group must contain `match` and `conditions`. This schema shows the properties of both node types together. Limits: A definition can contain a maximum of 100 conditions, including the conditions in `filters`. A definition can contain a maximum of 2 levels of groups. The root group is level 1. The Mailchimp segment builder uses the same group limit. If a definition is more than a limit, the API returns a 400 error. In this API version, Mailchimp does not change or remove existing fields, but Mailchimp can add new fields. Make sure that your client ignores fields that it does not know.
type SegmentDefinition struct {
	// Only for groups. The nodes in the group. Each item is a condition or a group, and one array can contain both. Each item has the same properties as this node. A definition can contain a maximum of 100 conditions, including the conditions in `filters`. A definition can contain a maximum of 2 levels of groups. The root group is level 1.
	Conditions []map[string]any `json:"conditions" url:"conditions"`
	// The contacts that the segment can include, by channel and subscription status. Use this object only in the root group. If you do not include it, the segment can include all contacts on all channels: email, SMS, and WhatsApp. In a request, one entry can select more than one subscription status. For example, `{"sendable": false}` selects all statuses that cannot receive marketing on that channel. In a response, each entry selects exactly one subscription status. If you send a response object in a request, it selects the same contacts.
	Contacts *SegmentDefinitionContacts `json:"contacts,omitempty" url:"contacts,omitempty"`
	// Only for conditions. More data for some conditions (a string or an array). Its meaning changes with the field.
	Extra any `json:"extra,omitempty" url:"extra,omitempty"`
	// Only for conditions. The contact attribute that the condition tests. The `field` property identifies a node as a condition. Each field has its own operators, values, and filters. Contact data: `merge0` (email address), `merge<N>` (merge field by `merge_id`; its operators change with its type), `language`, `gmonkey` (VIP), `rating` (1-5), `timestamp_opt` (subscription date), `info_changed`, `metadata_created` (date the contact was added), `original_signup_source`, `static_segment` (tags, by tag ID), `interests-<N>` (groups; beta), `list_email_status`, `marketing_preference` (beta), `age_gating`, `ipgeo` (predicted location; uses `location`). Messages: `email_campaign_activity` (sent, opened, clicked, bounced; filter by campaign `web_id` and time period), `email_marketing_engagement`, `sms_campaign_activity`, `sms_bounce_reason`, `sms_contact_status`, `sms_timestamp_opt`, `sms_country_code`, `whatsapp_campaign_interaction`, `whatsapp_contact_status`, `whatsapp_timestamp_opt`. E-commerce (connected store): `ecomm` (purchases; filter by date, campaign, store, product, variant, vendor, collection, total, and count), `total_spent`, `spent_avg`, `orders_count`, `ecomm_page_viewed`, `ecomm_product_viewed`, `ecomm_collection_viewed`, `ecomm_search_submitted`, `ecomm_product_added_to_cart`, `ecomm_checkout_started`, `ecomm_review_submitted`, `ecomm_back_in_stock_request`. Predictions and integrations: `predicted_clv`, `likelihood_to_purchase` (0-1000), `time_to_next_purchase`, `ecomm_churn_risk`, `clv_lifetime_value` and `clv_lifecycle` (earlier customer lifetime value fields), `age_range`, `gender`, `lead_ad`, `booking_activity`, `qbo_invoice_activity`, `qbo_sales_receipt_activity`. Events: `contact_event` (events from the Events API; filter by name, time period, and property), `custom_event_<namespace>_<event>` (with `namespace`, `event_name`, and typed `custom_event_property_*` filters). To count how many times an event occurred, use the `number_events` filter.
	Field *string `json:"field,omitempty" url:"field,omitempty"`
	// Only for conditions. Filters that limit what the condition selects, for example the campaign and time period filters of `email_campaign_activity`. A filter can contain more filters. A filter cannot contain a group. Each filter has the same properties as a condition.
	Filters []map[string]any `json:"filters,omitempty" url:"filters,omitempty"`
	// The geographic limits of a predicted location (`ipgeo`) condition.
	Location *SegmentDefinitionLocation `json:"location,omitempty" url:"location,omitempty"`
	// Only for groups. How the group combines its nodes. `all` selects contacts that agree with all nodes. `any` selects contacts that agree with one or more nodes. The `match` property identifies a node as a group.
	Match SegmentDefinitionMatch `json:"match" url:"match"`
	// Only for conditions. The comparison that the condition uses. Each condition and each filter must have an operator. Each field has its own operators, for example `is`, `contains`, `greater`, or `date_within`. On some fields, the operator `any` applies no limit.
	Op *string `json:"op,omitempty" url:"op,omitempty"`
	// Reserved for later versions of this format. Use it only in the root group. The API accepts all values. Responses always show the current version, 2.
	SchemaVersion *int `json:"schema_version,omitempty" url:"schema_version,omitempty"`
	// Only for conditions. The value that the condition compares with. Its type (string, number, boolean, or array) changes with the field and the operator. For a campaign, use its `web_id` from `/campaigns`. For a tag, use its integer tag ID. Interest groups, marketing permissions, and e-commerce stores use Mailchimp's own ID values (beta). To get one of these IDs, make a segment in Mailchimp. Then read the segment through this API and copy the ID.
	Value any `json:"value,omitempty" url:"value,omitempty"`
	// Only for conditions. How the condition combines the items in `value`, for merge field conditions that accept more than one value. `or` selects contacts that agree with one or more items. `and` selects contacts that agree with all items.
	ValueOp *SegmentDefinitionValueOp `json:"value_op,omitempty" url:"value_op,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentDefinition) GetConditions() []map[string]any {
	if s == nil {
		return nil
	}
	return s.Conditions
}

func (s *SegmentDefinition) GetContacts() *SegmentDefinitionContacts {
	if s == nil {
		return nil
	}
	return s.Contacts
}

func (s *SegmentDefinition) GetExtra() any {
	if s == nil {
		return nil
	}
	return s.Extra
}

func (s *SegmentDefinition) GetField() *string {
	if s == nil {
		return nil
	}
	return s.Field
}

func (s *SegmentDefinition) GetFilters() []map[string]any {
	if s == nil {
		return nil
	}
	return s.Filters
}

func (s *SegmentDefinition) GetLocation() *SegmentDefinitionLocation {
	if s == nil {
		return nil
	}
	return s.Location
}

func (s *SegmentDefinition) GetMatch() SegmentDefinitionMatch {
	if s == nil {
		return ""
	}
	return s.Match
}

func (s *SegmentDefinition) GetOp() *string {
	if s == nil {
		return nil
	}
	return s.Op
}

func (s *SegmentDefinition) GetSchemaVersion() *int {
	if s == nil {
		return nil
	}
	return s.SchemaVersion
}

func (s *SegmentDefinition) GetValue() any {
	if s == nil {
		return nil
	}
	return s.Value
}

func (s *SegmentDefinition) GetValueOp() *SegmentDefinitionValueOp {
	if s == nil {
		return nil
	}
	return s.ValueOp
}

func (s *SegmentDefinition) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentDefinition) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetConditions sets the Conditions field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentDefinition) SetConditions(conditions []map[string]any) {
	s.Conditions = conditions
	s.require(segmentDefinitionFieldConditions)
}

// SetContacts sets the Contacts field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentDefinition) SetContacts(contacts *SegmentDefinitionContacts) {
	s.Contacts = contacts
	s.require(segmentDefinitionFieldContacts)
}

// SetExtra sets the Extra field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentDefinition) SetExtra(extra any) {
	s.Extra = extra
	s.require(segmentDefinitionFieldExtra)
}

// SetField sets the Field field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentDefinition) SetField(field *string) {
	s.Field = field
	s.require(segmentDefinitionFieldField)
}

// SetFilters sets the Filters field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentDefinition) SetFilters(filters []map[string]any) {
	s.Filters = filters
	s.require(segmentDefinitionFieldFilters)
}

// SetLocation sets the Location field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentDefinition) SetLocation(location *SegmentDefinitionLocation) {
	s.Location = location
	s.require(segmentDefinitionFieldLocation)
}

// SetMatch sets the Match field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentDefinition) SetMatch(match SegmentDefinitionMatch) {
	s.Match = match
	s.require(segmentDefinitionFieldMatch)
}

// SetOp sets the Op field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentDefinition) SetOp(op *string) {
	s.Op = op
	s.require(segmentDefinitionFieldOp)
}

// SetSchemaVersion sets the SchemaVersion field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentDefinition) SetSchemaVersion(schemaVersion *int) {
	s.SchemaVersion = schemaVersion
	s.require(segmentDefinitionFieldSchemaVersion)
}

// SetValue sets the Value field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentDefinition) SetValue(value any) {
	s.Value = value
	s.require(segmentDefinitionFieldValue)
}

// SetValueOp sets the ValueOp field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentDefinition) SetValueOp(valueOp *SegmentDefinitionValueOp) {
	s.ValueOp = valueOp
	s.require(segmentDefinitionFieldValueOp)
}

func (s *SegmentDefinition) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentDefinition
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentDefinition(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentDefinition) MarshalJSON() ([]byte, error) {
	type embed SegmentDefinition
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentDefinition) String() string {
	if s == nil {
		return "<nil>"
	}
	if len(s.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(s.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(s); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", s)
}

var (
	segmentDefinitionContactsFieldEmail    = big.NewInt(1 << 0)
	segmentDefinitionContactsFieldSms      = big.NewInt(1 << 1)
	segmentDefinitionContactsFieldWhatsapp = big.NewInt(1 << 2)
)

// The contacts that the segment can include, by channel and subscription status. Use this object only in the root group. If you do not include it, the segment can include all contacts on all channels: email, SMS, and WhatsApp. In a request, one entry can select more than one subscription status. For example, `{"sendable": false}` selects all statuses that cannot receive marketing on that channel. In a response, each entry selects exactly one subscription status. If you send a response object in a request, it selects the same contacts.
type SegmentDefinitionContacts struct {
	Email    *SegmentDefinitionContactsEmail    `json:"email,omitempty" url:"email,omitempty"`
	Sms      *SegmentDefinitionContactsSms      `json:"sms,omitempty" url:"sms,omitempty"`
	Whatsapp *SegmentDefinitionContactsWhatsapp `json:"whatsapp,omitempty" url:"whatsapp,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentDefinitionContacts) GetEmail() *SegmentDefinitionContactsEmail {
	if s == nil {
		return nil
	}
	return s.Email
}

func (s *SegmentDefinitionContacts) GetSms() *SegmentDefinitionContactsSms {
	if s == nil {
		return nil
	}
	return s.Sms
}

func (s *SegmentDefinitionContacts) GetWhatsapp() *SegmentDefinitionContactsWhatsapp {
	if s == nil {
		return nil
	}
	return s.Whatsapp
}

func (s *SegmentDefinitionContacts) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentDefinitionContacts) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetEmail sets the Email field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentDefinitionContacts) SetEmail(email *SegmentDefinitionContactsEmail) {
	s.Email = email
	s.require(segmentDefinitionContactsFieldEmail)
}

// SetSms sets the Sms field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentDefinitionContacts) SetSms(sms *SegmentDefinitionContactsSms) {
	s.Sms = sms
	s.require(segmentDefinitionContactsFieldSms)
}

// SetWhatsapp sets the Whatsapp field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentDefinitionContacts) SetWhatsapp(whatsapp *SegmentDefinitionContactsWhatsapp) {
	s.Whatsapp = whatsapp
	s.require(segmentDefinitionContactsFieldWhatsapp)
}

func (s *SegmentDefinitionContacts) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentDefinitionContacts
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentDefinitionContacts(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentDefinitionContacts) MarshalJSON() ([]byte, error) {
	type embed SegmentDefinitionContacts
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentDefinitionContacts) String() string {
	if s == nil {
		return "<nil>"
	}
	if len(s.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(s.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(s); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", s)
}

var (
	segmentDefinitionContactsEmailFieldMarketing     = big.NewInt(1 << 0)
	segmentDefinitionContactsEmailFieldTransactional = big.NewInt(1 << 1)
)

type SegmentDefinitionContactsEmail struct {
	// The marketing subscription statuses that the segment includes on this channel. Each entry selects one or more statuses. The segment includes the contacts of all entries.
	Marketing []*SegmentDefinitionContactsEmailMarketingItem `json:"marketing,omitempty" url:"marketing,omitempty"`
	// The transactional email statuses that the segment includes. This is an array, the same as `marketing`. Only one entry has an effect.
	Transactional []*SegmentDefinitionContactsEmailTransactionalItem `json:"transactional,omitempty" url:"transactional,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentDefinitionContactsEmail) GetMarketing() []*SegmentDefinitionContactsEmailMarketingItem {
	if s == nil {
		return nil
	}
	return s.Marketing
}

func (s *SegmentDefinitionContactsEmail) GetTransactional() []*SegmentDefinitionContactsEmailTransactionalItem {
	if s == nil {
		return nil
	}
	return s.Transactional
}

func (s *SegmentDefinitionContactsEmail) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentDefinitionContactsEmail) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetMarketing sets the Marketing field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentDefinitionContactsEmail) SetMarketing(marketing []*SegmentDefinitionContactsEmailMarketingItem) {
	s.Marketing = marketing
	s.require(segmentDefinitionContactsEmailFieldMarketing)
}

// SetTransactional sets the Transactional field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentDefinitionContactsEmail) SetTransactional(transactional []*SegmentDefinitionContactsEmailTransactionalItem) {
	s.Transactional = transactional
	s.require(segmentDefinitionContactsEmailFieldTransactional)
}

func (s *SegmentDefinitionContactsEmail) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentDefinitionContactsEmail
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentDefinitionContactsEmail(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentDefinitionContactsEmail) MarshalJSON() ([]byte, error) {
	type embed SegmentDefinitionContactsEmail
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentDefinitionContactsEmail) String() string {
	if s == nil {
		return "<nil>"
	}
	if len(s.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(s.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(s); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", s)
}

var (
	segmentDefinitionContactsEmailMarketingItemFieldConsent  = big.NewInt(1 << 0)
	segmentDefinitionContactsEmailMarketingItemFieldReason   = big.NewInt(1 << 1)
	segmentDefinitionContactsEmailMarketingItemFieldSendable = big.NewInt(1 << 2)
)

type SegmentDefinitionContactsEmailMarketingItem struct {
	// Selects a subset of the contacts that cannot receive marketing. `confirmed`, or no value, selects all of these contacts. `denied` selects only the contacts that unsubscribed. `unknown` selects only the contacts that never subscribed. On email, these are the contacts that can receive only transactional email. If `sendable` is true, the only permitted value is `confirmed`. Do not use `consent` with `reason`. If a request breaks one of these rules, the API returns a 400 error. On email, `denied` also selects the contacts that an account admin unsubscribed.
	Consent *SegmentDefinitionContactsEmailMarketingItemConsent `json:"consent,omitempty" url:"consent,omitempty"`
	// Selects the contacts that Mailchimp removed because of delivery problems (cleaned contacts). Use it only on email, and only when `sendable` is false. Do not use it with `consent`. If a request breaks one of these rules, the API returns a 400 error.
	Reason *SegmentDefinitionContactsEmailMarketingItemReason `json:"reason,omitempty" url:"reason,omitempty"`
	// Shows if the contacts can receive marketing on this channel now. Use it with `consent` and `reason` to select subscription statuses.
	Sendable bool `json:"sendable" url:"sendable"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentDefinitionContactsEmailMarketingItem) GetConsent() *SegmentDefinitionContactsEmailMarketingItemConsent {
	if s == nil {
		return nil
	}
	return s.Consent
}

func (s *SegmentDefinitionContactsEmailMarketingItem) GetReason() *SegmentDefinitionContactsEmailMarketingItemReason {
	if s == nil {
		return nil
	}
	return s.Reason
}

func (s *SegmentDefinitionContactsEmailMarketingItem) GetSendable() bool {
	if s == nil {
		return false
	}
	return s.Sendable
}

func (s *SegmentDefinitionContactsEmailMarketingItem) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentDefinitionContactsEmailMarketingItem) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetConsent sets the Consent field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentDefinitionContactsEmailMarketingItem) SetConsent(consent *SegmentDefinitionContactsEmailMarketingItemConsent) {
	s.Consent = consent
	s.require(segmentDefinitionContactsEmailMarketingItemFieldConsent)
}

// SetReason sets the Reason field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentDefinitionContactsEmailMarketingItem) SetReason(reason *SegmentDefinitionContactsEmailMarketingItemReason) {
	s.Reason = reason
	s.require(segmentDefinitionContactsEmailMarketingItemFieldReason)
}

// SetSendable sets the Sendable field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentDefinitionContactsEmailMarketingItem) SetSendable(sendable bool) {
	s.Sendable = sendable
	s.require(segmentDefinitionContactsEmailMarketingItemFieldSendable)
}

func (s *SegmentDefinitionContactsEmailMarketingItem) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentDefinitionContactsEmailMarketingItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentDefinitionContactsEmailMarketingItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentDefinitionContactsEmailMarketingItem) MarshalJSON() ([]byte, error) {
	type embed SegmentDefinitionContactsEmailMarketingItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentDefinitionContactsEmailMarketingItem) String() string {
	if s == nil {
		return "<nil>"
	}
	if len(s.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(s.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(s); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", s)
}

// Selects a subset of the contacts that cannot receive marketing. `confirmed`, or no value, selects all of these contacts. `denied` selects only the contacts that unsubscribed. `unknown` selects only the contacts that never subscribed. On email, these are the contacts that can receive only transactional email. If `sendable` is true, the only permitted value is `confirmed`. Do not use `consent` with `reason`. If a request breaks one of these rules, the API returns a 400 error. On email, `denied` also selects the contacts that an account admin unsubscribed.
type SegmentDefinitionContactsEmailMarketingItemConsent string

const (
	SegmentDefinitionContactsEmailMarketingItemConsentUnknown   SegmentDefinitionContactsEmailMarketingItemConsent = "unknown"
	SegmentDefinitionContactsEmailMarketingItemConsentConfirmed SegmentDefinitionContactsEmailMarketingItemConsent = "confirmed"
	SegmentDefinitionContactsEmailMarketingItemConsentDenied    SegmentDefinitionContactsEmailMarketingItemConsent = "denied"
)

func NewSegmentDefinitionContactsEmailMarketingItemConsentFromString(s string) (SegmentDefinitionContactsEmailMarketingItemConsent, error) {
	switch s {
	case "unknown":
		return SegmentDefinitionContactsEmailMarketingItemConsentUnknown, nil
	case "confirmed":
		return SegmentDefinitionContactsEmailMarketingItemConsentConfirmed, nil
	case "denied":
		return SegmentDefinitionContactsEmailMarketingItemConsentDenied, nil
	}
	var t SegmentDefinitionContactsEmailMarketingItemConsent
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentDefinitionContactsEmailMarketingItemConsent) Ptr() *SegmentDefinitionContactsEmailMarketingItemConsent {
	return &s
}

// Selects the contacts that Mailchimp removed because of delivery problems (cleaned contacts). Use it only on email, and only when `sendable` is false. Do not use it with `consent`. If a request breaks one of these rules, the API returns a 400 error.
type SegmentDefinitionContactsEmailMarketingItemReason string

const (
	SegmentDefinitionContactsEmailMarketingItemReasonDeliverability SegmentDefinitionContactsEmailMarketingItemReason = "deliverability"
)

func NewSegmentDefinitionContactsEmailMarketingItemReasonFromString(s string) (SegmentDefinitionContactsEmailMarketingItemReason, error) {
	switch s {
	case "deliverability":
		return SegmentDefinitionContactsEmailMarketingItemReasonDeliverability, nil
	}
	var t SegmentDefinitionContactsEmailMarketingItemReason
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentDefinitionContactsEmailMarketingItemReason) Ptr() *SegmentDefinitionContactsEmailMarketingItemReason {
	return &s
}

var (
	segmentDefinitionContactsEmailTransactionalItemFieldSendable = big.NewInt(1 << 0)
)

type SegmentDefinitionContactsEmailTransactionalItem struct {
	// If true, the segment includes the contacts that can receive only transactional email. The API accepts false, but false selects no contacts.
	Sendable bool `json:"sendable" url:"sendable"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentDefinitionContactsEmailTransactionalItem) GetSendable() bool {
	if s == nil {
		return false
	}
	return s.Sendable
}

func (s *SegmentDefinitionContactsEmailTransactionalItem) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentDefinitionContactsEmailTransactionalItem) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetSendable sets the Sendable field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentDefinitionContactsEmailTransactionalItem) SetSendable(sendable bool) {
	s.Sendable = sendable
	s.require(segmentDefinitionContactsEmailTransactionalItemFieldSendable)
}

func (s *SegmentDefinitionContactsEmailTransactionalItem) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentDefinitionContactsEmailTransactionalItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentDefinitionContactsEmailTransactionalItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentDefinitionContactsEmailTransactionalItem) MarshalJSON() ([]byte, error) {
	type embed SegmentDefinitionContactsEmailTransactionalItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentDefinitionContactsEmailTransactionalItem) String() string {
	if s == nil {
		return "<nil>"
	}
	if len(s.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(s.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(s); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", s)
}

var (
	segmentDefinitionContactsSmsFieldMarketing     = big.NewInt(1 << 0)
	segmentDefinitionContactsSmsFieldTransactional = big.NewInt(1 << 1)
)

type SegmentDefinitionContactsSms struct {
	// The marketing subscription statuses that the segment includes on this channel. Each entry selects one or more statuses. The segment includes the contacts of all entries.
	Marketing []*SegmentDefinitionContactsSmsMarketingItem `json:"marketing,omitempty" url:"marketing,omitempty"`
	// Reserved. Do not use this property. If a request includes it, the API returns a 400 error.
	Transactional []*SegmentDefinitionContactsSmsTransactionalItem `json:"transactional,omitempty" url:"transactional,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentDefinitionContactsSms) GetMarketing() []*SegmentDefinitionContactsSmsMarketingItem {
	if s == nil {
		return nil
	}
	return s.Marketing
}

func (s *SegmentDefinitionContactsSms) GetTransactional() []*SegmentDefinitionContactsSmsTransactionalItem {
	if s == nil {
		return nil
	}
	return s.Transactional
}

func (s *SegmentDefinitionContactsSms) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentDefinitionContactsSms) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetMarketing sets the Marketing field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentDefinitionContactsSms) SetMarketing(marketing []*SegmentDefinitionContactsSmsMarketingItem) {
	s.Marketing = marketing
	s.require(segmentDefinitionContactsSmsFieldMarketing)
}

// SetTransactional sets the Transactional field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentDefinitionContactsSms) SetTransactional(transactional []*SegmentDefinitionContactsSmsTransactionalItem) {
	s.Transactional = transactional
	s.require(segmentDefinitionContactsSmsFieldTransactional)
}

func (s *SegmentDefinitionContactsSms) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentDefinitionContactsSms
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentDefinitionContactsSms(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentDefinitionContactsSms) MarshalJSON() ([]byte, error) {
	type embed SegmentDefinitionContactsSms
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentDefinitionContactsSms) String() string {
	if s == nil {
		return "<nil>"
	}
	if len(s.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(s.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(s); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", s)
}

var (
	segmentDefinitionContactsSmsMarketingItemFieldConsent  = big.NewInt(1 << 0)
	segmentDefinitionContactsSmsMarketingItemFieldReason   = big.NewInt(1 << 1)
	segmentDefinitionContactsSmsMarketingItemFieldSendable = big.NewInt(1 << 2)
)

type SegmentDefinitionContactsSmsMarketingItem struct {
	// Selects a subset of the contacts that cannot receive marketing. `confirmed`, or no value, selects all of these contacts. `denied` selects only the contacts that unsubscribed. `unknown` selects only the contacts that never subscribed. On email, these are the contacts that can receive only transactional email. If `sendable` is true, the only permitted value is `confirmed`. Do not use `consent` with `reason`. If a request breaks one of these rules, the API returns a 400 error. On email, `denied` also selects the contacts that an account admin unsubscribed.
	Consent *SegmentDefinitionContactsSmsMarketingItemConsent `json:"consent,omitempty" url:"consent,omitempty"`
	// Selects the contacts that Mailchimp removed because of delivery problems (cleaned contacts). Use it only on email, and only when `sendable` is false. Do not use it with `consent`. If a request breaks one of these rules, the API returns a 400 error.
	Reason *SegmentDefinitionContactsSmsMarketingItemReason `json:"reason,omitempty" url:"reason,omitempty"`
	// Shows if the contacts can receive marketing on this channel now. Use it with `consent` and `reason` to select subscription statuses.
	Sendable bool `json:"sendable" url:"sendable"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentDefinitionContactsSmsMarketingItem) GetConsent() *SegmentDefinitionContactsSmsMarketingItemConsent {
	if s == nil {
		return nil
	}
	return s.Consent
}

func (s *SegmentDefinitionContactsSmsMarketingItem) GetReason() *SegmentDefinitionContactsSmsMarketingItemReason {
	if s == nil {
		return nil
	}
	return s.Reason
}

func (s *SegmentDefinitionContactsSmsMarketingItem) GetSendable() bool {
	if s == nil {
		return false
	}
	return s.Sendable
}

func (s *SegmentDefinitionContactsSmsMarketingItem) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentDefinitionContactsSmsMarketingItem) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetConsent sets the Consent field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentDefinitionContactsSmsMarketingItem) SetConsent(consent *SegmentDefinitionContactsSmsMarketingItemConsent) {
	s.Consent = consent
	s.require(segmentDefinitionContactsSmsMarketingItemFieldConsent)
}

// SetReason sets the Reason field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentDefinitionContactsSmsMarketingItem) SetReason(reason *SegmentDefinitionContactsSmsMarketingItemReason) {
	s.Reason = reason
	s.require(segmentDefinitionContactsSmsMarketingItemFieldReason)
}

// SetSendable sets the Sendable field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentDefinitionContactsSmsMarketingItem) SetSendable(sendable bool) {
	s.Sendable = sendable
	s.require(segmentDefinitionContactsSmsMarketingItemFieldSendable)
}

func (s *SegmentDefinitionContactsSmsMarketingItem) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentDefinitionContactsSmsMarketingItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentDefinitionContactsSmsMarketingItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentDefinitionContactsSmsMarketingItem) MarshalJSON() ([]byte, error) {
	type embed SegmentDefinitionContactsSmsMarketingItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentDefinitionContactsSmsMarketingItem) String() string {
	if s == nil {
		return "<nil>"
	}
	if len(s.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(s.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(s); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", s)
}

// Selects a subset of the contacts that cannot receive marketing. `confirmed`, or no value, selects all of these contacts. `denied` selects only the contacts that unsubscribed. `unknown` selects only the contacts that never subscribed. On email, these are the contacts that can receive only transactional email. If `sendable` is true, the only permitted value is `confirmed`. Do not use `consent` with `reason`. If a request breaks one of these rules, the API returns a 400 error. On email, `denied` also selects the contacts that an account admin unsubscribed.
type SegmentDefinitionContactsSmsMarketingItemConsent string

const (
	SegmentDefinitionContactsSmsMarketingItemConsentUnknown   SegmentDefinitionContactsSmsMarketingItemConsent = "unknown"
	SegmentDefinitionContactsSmsMarketingItemConsentConfirmed SegmentDefinitionContactsSmsMarketingItemConsent = "confirmed"
	SegmentDefinitionContactsSmsMarketingItemConsentDenied    SegmentDefinitionContactsSmsMarketingItemConsent = "denied"
)

func NewSegmentDefinitionContactsSmsMarketingItemConsentFromString(s string) (SegmentDefinitionContactsSmsMarketingItemConsent, error) {
	switch s {
	case "unknown":
		return SegmentDefinitionContactsSmsMarketingItemConsentUnknown, nil
	case "confirmed":
		return SegmentDefinitionContactsSmsMarketingItemConsentConfirmed, nil
	case "denied":
		return SegmentDefinitionContactsSmsMarketingItemConsentDenied, nil
	}
	var t SegmentDefinitionContactsSmsMarketingItemConsent
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentDefinitionContactsSmsMarketingItemConsent) Ptr() *SegmentDefinitionContactsSmsMarketingItemConsent {
	return &s
}

// Selects the contacts that Mailchimp removed because of delivery problems (cleaned contacts). Use it only on email, and only when `sendable` is false. Do not use it with `consent`. If a request breaks one of these rules, the API returns a 400 error.
type SegmentDefinitionContactsSmsMarketingItemReason string

const (
	SegmentDefinitionContactsSmsMarketingItemReasonDeliverability SegmentDefinitionContactsSmsMarketingItemReason = "deliverability"
)

func NewSegmentDefinitionContactsSmsMarketingItemReasonFromString(s string) (SegmentDefinitionContactsSmsMarketingItemReason, error) {
	switch s {
	case "deliverability":
		return SegmentDefinitionContactsSmsMarketingItemReasonDeliverability, nil
	}
	var t SegmentDefinitionContactsSmsMarketingItemReason
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentDefinitionContactsSmsMarketingItemReason) Ptr() *SegmentDefinitionContactsSmsMarketingItemReason {
	return &s
}

var (
	segmentDefinitionContactsSmsTransactionalItemFieldSendable = big.NewInt(1 << 0)
)

type SegmentDefinitionContactsSmsTransactionalItem struct {
	// If true, the segment includes the contacts that can receive only transactional email. The API accepts false, but false selects no contacts.
	Sendable bool `json:"sendable" url:"sendable"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentDefinitionContactsSmsTransactionalItem) GetSendable() bool {
	if s == nil {
		return false
	}
	return s.Sendable
}

func (s *SegmentDefinitionContactsSmsTransactionalItem) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentDefinitionContactsSmsTransactionalItem) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetSendable sets the Sendable field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentDefinitionContactsSmsTransactionalItem) SetSendable(sendable bool) {
	s.Sendable = sendable
	s.require(segmentDefinitionContactsSmsTransactionalItemFieldSendable)
}

func (s *SegmentDefinitionContactsSmsTransactionalItem) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentDefinitionContactsSmsTransactionalItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentDefinitionContactsSmsTransactionalItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentDefinitionContactsSmsTransactionalItem) MarshalJSON() ([]byte, error) {
	type embed SegmentDefinitionContactsSmsTransactionalItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentDefinitionContactsSmsTransactionalItem) String() string {
	if s == nil {
		return "<nil>"
	}
	if len(s.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(s.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(s); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", s)
}

var (
	segmentDefinitionContactsWhatsappFieldMarketing     = big.NewInt(1 << 0)
	segmentDefinitionContactsWhatsappFieldTransactional = big.NewInt(1 << 1)
)

type SegmentDefinitionContactsWhatsapp struct {
	// The marketing subscription statuses that the segment includes on this channel. Each entry selects one or more statuses. The segment includes the contacts of all entries.
	Marketing []*SegmentDefinitionContactsWhatsappMarketingItem `json:"marketing,omitempty" url:"marketing,omitempty"`
	// Reserved. Do not use this property. If a request includes it, the API returns a 400 error.
	Transactional []*SegmentDefinitionContactsWhatsappTransactionalItem `json:"transactional,omitempty" url:"transactional,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentDefinitionContactsWhatsapp) GetMarketing() []*SegmentDefinitionContactsWhatsappMarketingItem {
	if s == nil {
		return nil
	}
	return s.Marketing
}

func (s *SegmentDefinitionContactsWhatsapp) GetTransactional() []*SegmentDefinitionContactsWhatsappTransactionalItem {
	if s == nil {
		return nil
	}
	return s.Transactional
}

func (s *SegmentDefinitionContactsWhatsapp) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentDefinitionContactsWhatsapp) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetMarketing sets the Marketing field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentDefinitionContactsWhatsapp) SetMarketing(marketing []*SegmentDefinitionContactsWhatsappMarketingItem) {
	s.Marketing = marketing
	s.require(segmentDefinitionContactsWhatsappFieldMarketing)
}

// SetTransactional sets the Transactional field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentDefinitionContactsWhatsapp) SetTransactional(transactional []*SegmentDefinitionContactsWhatsappTransactionalItem) {
	s.Transactional = transactional
	s.require(segmentDefinitionContactsWhatsappFieldTransactional)
}

func (s *SegmentDefinitionContactsWhatsapp) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentDefinitionContactsWhatsapp
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentDefinitionContactsWhatsapp(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentDefinitionContactsWhatsapp) MarshalJSON() ([]byte, error) {
	type embed SegmentDefinitionContactsWhatsapp
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentDefinitionContactsWhatsapp) String() string {
	if s == nil {
		return "<nil>"
	}
	if len(s.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(s.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(s); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", s)
}

var (
	segmentDefinitionContactsWhatsappMarketingItemFieldConsent  = big.NewInt(1 << 0)
	segmentDefinitionContactsWhatsappMarketingItemFieldReason   = big.NewInt(1 << 1)
	segmentDefinitionContactsWhatsappMarketingItemFieldSendable = big.NewInt(1 << 2)
)

type SegmentDefinitionContactsWhatsappMarketingItem struct {
	// Selects a subset of the contacts that cannot receive marketing. `confirmed`, or no value, selects all of these contacts. `denied` selects only the contacts that unsubscribed. `unknown` selects only the contacts that never subscribed. On email, these are the contacts that can receive only transactional email. If `sendable` is true, the only permitted value is `confirmed`. Do not use `consent` with `reason`. If a request breaks one of these rules, the API returns a 400 error. On email, `denied` also selects the contacts that an account admin unsubscribed.
	Consent *SegmentDefinitionContactsWhatsappMarketingItemConsent `json:"consent,omitempty" url:"consent,omitempty"`
	// Selects the contacts that Mailchimp removed because of delivery problems (cleaned contacts). Use it only on email, and only when `sendable` is false. Do not use it with `consent`. If a request breaks one of these rules, the API returns a 400 error.
	Reason *SegmentDefinitionContactsWhatsappMarketingItemReason `json:"reason,omitempty" url:"reason,omitempty"`
	// Shows if the contacts can receive marketing on this channel now. Use it with `consent` and `reason` to select subscription statuses.
	Sendable bool `json:"sendable" url:"sendable"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentDefinitionContactsWhatsappMarketingItem) GetConsent() *SegmentDefinitionContactsWhatsappMarketingItemConsent {
	if s == nil {
		return nil
	}
	return s.Consent
}

func (s *SegmentDefinitionContactsWhatsappMarketingItem) GetReason() *SegmentDefinitionContactsWhatsappMarketingItemReason {
	if s == nil {
		return nil
	}
	return s.Reason
}

func (s *SegmentDefinitionContactsWhatsappMarketingItem) GetSendable() bool {
	if s == nil {
		return false
	}
	return s.Sendable
}

func (s *SegmentDefinitionContactsWhatsappMarketingItem) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentDefinitionContactsWhatsappMarketingItem) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetConsent sets the Consent field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentDefinitionContactsWhatsappMarketingItem) SetConsent(consent *SegmentDefinitionContactsWhatsappMarketingItemConsent) {
	s.Consent = consent
	s.require(segmentDefinitionContactsWhatsappMarketingItemFieldConsent)
}

// SetReason sets the Reason field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentDefinitionContactsWhatsappMarketingItem) SetReason(reason *SegmentDefinitionContactsWhatsappMarketingItemReason) {
	s.Reason = reason
	s.require(segmentDefinitionContactsWhatsappMarketingItemFieldReason)
}

// SetSendable sets the Sendable field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentDefinitionContactsWhatsappMarketingItem) SetSendable(sendable bool) {
	s.Sendable = sendable
	s.require(segmentDefinitionContactsWhatsappMarketingItemFieldSendable)
}

func (s *SegmentDefinitionContactsWhatsappMarketingItem) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentDefinitionContactsWhatsappMarketingItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentDefinitionContactsWhatsappMarketingItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentDefinitionContactsWhatsappMarketingItem) MarshalJSON() ([]byte, error) {
	type embed SegmentDefinitionContactsWhatsappMarketingItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentDefinitionContactsWhatsappMarketingItem) String() string {
	if s == nil {
		return "<nil>"
	}
	if len(s.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(s.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(s); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", s)
}

// Selects a subset of the contacts that cannot receive marketing. `confirmed`, or no value, selects all of these contacts. `denied` selects only the contacts that unsubscribed. `unknown` selects only the contacts that never subscribed. On email, these are the contacts that can receive only transactional email. If `sendable` is true, the only permitted value is `confirmed`. Do not use `consent` with `reason`. If a request breaks one of these rules, the API returns a 400 error. On email, `denied` also selects the contacts that an account admin unsubscribed.
type SegmentDefinitionContactsWhatsappMarketingItemConsent string

const (
	SegmentDefinitionContactsWhatsappMarketingItemConsentUnknown   SegmentDefinitionContactsWhatsappMarketingItemConsent = "unknown"
	SegmentDefinitionContactsWhatsappMarketingItemConsentConfirmed SegmentDefinitionContactsWhatsappMarketingItemConsent = "confirmed"
	SegmentDefinitionContactsWhatsappMarketingItemConsentDenied    SegmentDefinitionContactsWhatsappMarketingItemConsent = "denied"
)

func NewSegmentDefinitionContactsWhatsappMarketingItemConsentFromString(s string) (SegmentDefinitionContactsWhatsappMarketingItemConsent, error) {
	switch s {
	case "unknown":
		return SegmentDefinitionContactsWhatsappMarketingItemConsentUnknown, nil
	case "confirmed":
		return SegmentDefinitionContactsWhatsappMarketingItemConsentConfirmed, nil
	case "denied":
		return SegmentDefinitionContactsWhatsappMarketingItemConsentDenied, nil
	}
	var t SegmentDefinitionContactsWhatsappMarketingItemConsent
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentDefinitionContactsWhatsappMarketingItemConsent) Ptr() *SegmentDefinitionContactsWhatsappMarketingItemConsent {
	return &s
}

// Selects the contacts that Mailchimp removed because of delivery problems (cleaned contacts). Use it only on email, and only when `sendable` is false. Do not use it with `consent`. If a request breaks one of these rules, the API returns a 400 error.
type SegmentDefinitionContactsWhatsappMarketingItemReason string

const (
	SegmentDefinitionContactsWhatsappMarketingItemReasonDeliverability SegmentDefinitionContactsWhatsappMarketingItemReason = "deliverability"
)

func NewSegmentDefinitionContactsWhatsappMarketingItemReasonFromString(s string) (SegmentDefinitionContactsWhatsappMarketingItemReason, error) {
	switch s {
	case "deliverability":
		return SegmentDefinitionContactsWhatsappMarketingItemReasonDeliverability, nil
	}
	var t SegmentDefinitionContactsWhatsappMarketingItemReason
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentDefinitionContactsWhatsappMarketingItemReason) Ptr() *SegmentDefinitionContactsWhatsappMarketingItemReason {
	return &s
}

var (
	segmentDefinitionContactsWhatsappTransactionalItemFieldSendable = big.NewInt(1 << 0)
)

type SegmentDefinitionContactsWhatsappTransactionalItem struct {
	// If true, the segment includes the contacts that can receive only transactional email. The API accepts false, but false selects no contacts.
	Sendable bool `json:"sendable" url:"sendable"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentDefinitionContactsWhatsappTransactionalItem) GetSendable() bool {
	if s == nil {
		return false
	}
	return s.Sendable
}

func (s *SegmentDefinitionContactsWhatsappTransactionalItem) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentDefinitionContactsWhatsappTransactionalItem) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetSendable sets the Sendable field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentDefinitionContactsWhatsappTransactionalItem) SetSendable(sendable bool) {
	s.Sendable = sendable
	s.require(segmentDefinitionContactsWhatsappTransactionalItemFieldSendable)
}

func (s *SegmentDefinitionContactsWhatsappTransactionalItem) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentDefinitionContactsWhatsappTransactionalItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentDefinitionContactsWhatsappTransactionalItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentDefinitionContactsWhatsappTransactionalItem) MarshalJSON() ([]byte, error) {
	type embed SegmentDefinitionContactsWhatsappTransactionalItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentDefinitionContactsWhatsappTransactionalItem) String() string {
	if s == nil {
		return "<nil>"
	}
	if len(s.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(s.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(s); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", s)
}

var (
	segmentDefinitionLocationFieldCity        = big.NewInt(1 << 0)
	segmentDefinitionLocationFieldCountryCode = big.NewInt(1 << 1)
	segmentDefinitionLocationFieldLat         = big.NewInt(1 << 2)
	segmentDefinitionLocationFieldLng         = big.NewInt(1 << 3)
	segmentDefinitionLocationFieldRegion      = big.NewInt(1 << 4)
)

// The geographic limits of a predicted location (`ipgeo`) condition.
type SegmentDefinitionLocation struct {
	City *string `json:"city,omitempty" url:"city,omitempty"`
	// The two-letter country code.
	CountryCode *string  `json:"country_code,omitempty" url:"country_code,omitempty"`
	Lat         *float64 `json:"lat,omitempty" url:"lat,omitempty"`
	Lng         *float64 `json:"lng,omitempty" url:"lng,omitempty"`
	Region      *string  `json:"region,omitempty" url:"region,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentDefinitionLocation) GetCity() *string {
	if s == nil {
		return nil
	}
	return s.City
}

func (s *SegmentDefinitionLocation) GetCountryCode() *string {
	if s == nil {
		return nil
	}
	return s.CountryCode
}

func (s *SegmentDefinitionLocation) GetLat() *float64 {
	if s == nil {
		return nil
	}
	return s.Lat
}

func (s *SegmentDefinitionLocation) GetLng() *float64 {
	if s == nil {
		return nil
	}
	return s.Lng
}

func (s *SegmentDefinitionLocation) GetRegion() *string {
	if s == nil {
		return nil
	}
	return s.Region
}

func (s *SegmentDefinitionLocation) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentDefinitionLocation) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetCity sets the City field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentDefinitionLocation) SetCity(city *string) {
	s.City = city
	s.require(segmentDefinitionLocationFieldCity)
}

// SetCountryCode sets the CountryCode field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentDefinitionLocation) SetCountryCode(countryCode *string) {
	s.CountryCode = countryCode
	s.require(segmentDefinitionLocationFieldCountryCode)
}

// SetLat sets the Lat field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentDefinitionLocation) SetLat(lat *float64) {
	s.Lat = lat
	s.require(segmentDefinitionLocationFieldLat)
}

// SetLng sets the Lng field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentDefinitionLocation) SetLng(lng *float64) {
	s.Lng = lng
	s.require(segmentDefinitionLocationFieldLng)
}

// SetRegion sets the Region field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentDefinitionLocation) SetRegion(region *string) {
	s.Region = region
	s.require(segmentDefinitionLocationFieldRegion)
}

func (s *SegmentDefinitionLocation) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentDefinitionLocation
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentDefinitionLocation(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentDefinitionLocation) MarshalJSON() ([]byte, error) {
	type embed SegmentDefinitionLocation
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentDefinitionLocation) String() string {
	if s == nil {
		return "<nil>"
	}
	if len(s.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(s.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(s); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", s)
}

// Only for groups. How the group combines its nodes. `all` selects contacts that agree with all nodes. `any` selects contacts that agree with one or more nodes. The `match` property identifies a node as a group.
type SegmentDefinitionMatch string

const (
	SegmentDefinitionMatchAll SegmentDefinitionMatch = "all"
	SegmentDefinitionMatchAny SegmentDefinitionMatch = "any"
)

func NewSegmentDefinitionMatchFromString(s string) (SegmentDefinitionMatch, error) {
	switch s {
	case "all":
		return SegmentDefinitionMatchAll, nil
	case "any":
		return SegmentDefinitionMatchAny, nil
	}
	var t SegmentDefinitionMatch
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentDefinitionMatch) Ptr() *SegmentDefinitionMatch {
	return &s
}

// Only for conditions. How the condition combines the items in `value`, for merge field conditions that accept more than one value. `or` selects contacts that agree with one or more items. `and` selects contacts that agree with all items.
type SegmentDefinitionValueOp string

const (
	SegmentDefinitionValueOpAnd SegmentDefinitionValueOp = "and"
	SegmentDefinitionValueOpOr  SegmentDefinitionValueOp = "or"
)

func NewSegmentDefinitionValueOpFromString(s string) (SegmentDefinitionValueOp, error) {
	switch s {
	case "and":
		return SegmentDefinitionValueOpAnd, nil
	case "or":
		return SegmentDefinitionValueOpOr, nil
	}
	var t SegmentDefinitionValueOp
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentDefinitionValueOp) Ptr() *SegmentDefinitionValueOp {
	return &s
}

var (
	createSegmentResponseFieldCreatedAt  = big.NewInt(1 << 0)
	createSegmentResponseFieldDefinition = big.NewInt(1 << 1)
	createSegmentResponseFieldID         = big.NewInt(1 << 2)
	createSegmentResponseFieldListID     = big.NewInt(1 << 3)
	createSegmentResponseFieldReadOnly   = big.NewInt(1 << 4)
	createSegmentResponseFieldName       = big.NewInt(1 << 5)
)

// A segment. It is an advanced segment, or a read-only segment that a different Mailchimp tool made. In this API version, Mailchimp does not change or remove existing fields, but Mailchimp can add new fields. Make sure that your client ignores fields that it does not know.
type CreateSegmentResponse struct {
	// The date and time when Mailchimp created the segment, in ISO 8601 format.
	CreatedAt *time.Time `json:"created_at,omitempty" url:"created_at,omitempty"`
	// The segment definition. Read-only segments do not have a definition, so the response does not include this property for them. It contains the `match` and `conditions` that you sent, the current `schema_version`, and the `contacts` object. In the `contacts` object, each entry selects exactly one subscription status. The request body of Add Segment shows all properties of a definition.
	Definition map[string]any `json:"definition,omitempty" url:"definition,omitempty"`
	// The unique ID of the segment. Do not parse or change this value. Use it exactly as you received it.
	ID *string `json:"id,omitempty" url:"id,omitempty"`
	// The unique ID of the list that contains the segment.
	ListID *string `json:"list_id,omitempty" url:"list_id,omitempty"`
	// If true, you can read, count, and snapshot the segment, but you cannot update or delete it. Segments that other Mailchimp tools made, for example Google Analytics segments, are read-only. A read-only segment does not have a definition.
	ReadOnly *bool `json:"read_only,omitempty" url:"read_only,omitempty"`
	// The name of the segment.
	Name *string `json:"name,omitempty" url:"name,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CreateSegmentResponse) GetCreatedAt() *time.Time {
	if c == nil {
		return nil
	}
	return c.CreatedAt
}

func (c *CreateSegmentResponse) GetDefinition() map[string]any {
	if c == nil {
		return nil
	}
	return c.Definition
}

func (c *CreateSegmentResponse) GetID() *string {
	if c == nil {
		return nil
	}
	return c.ID
}

func (c *CreateSegmentResponse) GetListID() *string {
	if c == nil {
		return nil
	}
	return c.ListID
}

func (c *CreateSegmentResponse) GetReadOnly() *bool {
	if c == nil {
		return nil
	}
	return c.ReadOnly
}

func (c *CreateSegmentResponse) GetName() *string {
	if c == nil {
		return nil
	}
	return c.Name
}

func (c *CreateSegmentResponse) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CreateSegmentResponse) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetCreatedAt sets the CreatedAt field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateSegmentResponse) SetCreatedAt(createdAt *time.Time) {
	c.CreatedAt = createdAt
	c.require(createSegmentResponseFieldCreatedAt)
}

// SetDefinition sets the Definition field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateSegmentResponse) SetDefinition(definition map[string]any) {
	c.Definition = definition
	c.require(createSegmentResponseFieldDefinition)
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateSegmentResponse) SetID(id *string) {
	c.ID = id
	c.require(createSegmentResponseFieldID)
}

// SetListID sets the ListID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateSegmentResponse) SetListID(listID *string) {
	c.ListID = listID
	c.require(createSegmentResponseFieldListID)
}

// SetReadOnly sets the ReadOnly field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateSegmentResponse) SetReadOnly(readOnly *bool) {
	c.ReadOnly = readOnly
	c.require(createSegmentResponseFieldReadOnly)
}

// SetName sets the Name field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateSegmentResponse) SetName(name *string) {
	c.Name = name
	c.require(createSegmentResponseFieldName)
}

func (c *CreateSegmentResponse) UnmarshalJSON(data []byte) error {
	type embed CreateSegmentResponse
	var unmarshaler = struct {
		embed
		CreatedAt *internal.DateTime `json:"created_at,omitempty"`
	}{
		embed: embed(*c),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*c = CreateSegmentResponse(unmarshaler.embed)
	c.CreatedAt = unmarshaler.CreatedAt.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CreateSegmentResponse) MarshalJSON() ([]byte, error) {
	type embed CreateSegmentResponse
	var marshaler = struct {
		embed
		CreatedAt *internal.DateTime `json:"created_at,omitempty"`
	}{
		embed:     embed(*c),
		CreatedAt: internal.NewOptionalDateTime(c.CreatedAt),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CreateSegmentResponse) String() string {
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
	createSegmentSnapshotResponseFieldID     = big.NewInt(1 << 0)
	createSegmentSnapshotResponseFieldStatus = big.NewInt(1 << 1)
)

// A segment snapshot.
type CreateSegmentSnapshotResponse struct {
	// The unique ID of the snapshot.
	ID *string `json:"id,omitempty" url:"id,omitempty"`
	// The status of the snapshot.
	Status *CreateSegmentSnapshotResponseStatus `json:"status,omitempty" url:"status,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CreateSegmentSnapshotResponse) GetID() *string {
	if c == nil {
		return nil
	}
	return c.ID
}

func (c *CreateSegmentSnapshotResponse) GetStatus() *CreateSegmentSnapshotResponseStatus {
	if c == nil {
		return nil
	}
	return c.Status
}

func (c *CreateSegmentSnapshotResponse) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CreateSegmentSnapshotResponse) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateSegmentSnapshotResponse) SetID(id *string) {
	c.ID = id
	c.require(createSegmentSnapshotResponseFieldID)
}

// SetStatus sets the Status field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateSegmentSnapshotResponse) SetStatus(status *CreateSegmentSnapshotResponseStatus) {
	c.Status = status
	c.require(createSegmentSnapshotResponseFieldStatus)
}

func (c *CreateSegmentSnapshotResponse) UnmarshalJSON(data []byte) error {
	type unmarshaler CreateSegmentSnapshotResponse
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CreateSegmentSnapshotResponse(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CreateSegmentSnapshotResponse) MarshalJSON() ([]byte, error) {
	type embed CreateSegmentSnapshotResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CreateSegmentSnapshotResponse) String() string {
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

// The status of the snapshot.
type CreateSegmentSnapshotResponseStatus string

const (
	CreateSegmentSnapshotResponseStatusPending   CreateSegmentSnapshotResponseStatus = "pending"
	CreateSegmentSnapshotResponseStatusRunning   CreateSegmentSnapshotResponseStatus = "running"
	CreateSegmentSnapshotResponseStatusCompleted CreateSegmentSnapshotResponseStatus = "completed"
	CreateSegmentSnapshotResponseStatusFailed    CreateSegmentSnapshotResponseStatus = "failed"
	CreateSegmentSnapshotResponseStatusCanceled  CreateSegmentSnapshotResponseStatus = "canceled"
)

func NewCreateSegmentSnapshotResponseStatusFromString(s string) (CreateSegmentSnapshotResponseStatus, error) {
	switch s {
	case "pending":
		return CreateSegmentSnapshotResponseStatusPending, nil
	case "running":
		return CreateSegmentSnapshotResponseStatusRunning, nil
	case "completed":
		return CreateSegmentSnapshotResponseStatusCompleted, nil
	case "failed":
		return CreateSegmentSnapshotResponseStatusFailed, nil
	case "canceled":
		return CreateSegmentSnapshotResponseStatusCanceled, nil
	}
	var t CreateSegmentSnapshotResponseStatus
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (c CreateSegmentSnapshotResponseStatus) Ptr() *CreateSegmentSnapshotResponseStatus {
	return &c
}

var (
	getSegmentCountResponseFieldCount = big.NewInt(1 << 0)
)

// getSegmentCountResponseNullableFields maps the wire names of GetSegmentCountResponse's nullable fields (required or optional) to their field bits.
var getSegmentCountResponseNullableFields = map[string]*big.Int{
	"count": getSegmentCountResponseFieldCount,
}

// The current number of members in a segment.
type GetSegmentCountResponse struct {
	// The number of members that are in the segment now.
	Count *int `json:"count,omitempty" url:"count,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (g *GetSegmentCountResponse) GetCount() *int {
	if g == nil {
		return nil
	}
	return g.Count
}

func (g *GetSegmentCountResponse) GetExtraProperties() map[string]interface{} {
	if g == nil {
		return nil
	}
	return g.extraProperties
}

func (g *GetSegmentCountResponse) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetCount sets the Count field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentCountResponse) SetCount(count *int) {
	g.Count = count
	g.require(getSegmentCountResponseFieldCount)
}

func (g *GetSegmentCountResponse) UnmarshalJSON(data []byte) error {
	type unmarshaler GetSegmentCountResponse
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*g = GetSegmentCountResponse(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *g)
	if err != nil {
		return err
	}
	g.extraProperties = extraProperties
	presentFields, err := internal.ExplicitFieldsFromJSON(data, getSegmentCountResponseNullableFields)
	if err != nil {
		return err
	}
	if presentFields != nil {
		g.require(presentFields)
	}
	g.rawJSON = json.RawMessage(data)
	return nil
}

func (g *GetSegmentCountResponse) MarshalJSON() ([]byte, error) {
	type embed GetSegmentCountResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*g),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, g.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (g *GetSegmentCountResponse) String() string {
	if g == nil {
		return "<nil>"
	}
	if len(g.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(g.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(g); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", g)
}

type GetSegmentListRequestSortDir string

const (
	GetSegmentListRequestSortDirAsc  GetSegmentListRequestSortDir = "ASC"
	GetSegmentListRequestSortDirDesc GetSegmentListRequestSortDir = "DESC"
)

func NewGetSegmentListRequestSortDirFromString(s string) (GetSegmentListRequestSortDir, error) {
	switch s {
	case "ASC":
		return GetSegmentListRequestSortDirAsc, nil
	case "DESC":
		return GetSegmentListRequestSortDirDesc, nil
	}
	var t GetSegmentListRequestSortDir
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (g GetSegmentListRequestSortDir) Ptr() *GetSegmentListRequestSortDir {
	return &g
}

type GetSegmentListRequestSortField string

const (
	GetSegmentListRequestSortFieldCreatedAt GetSegmentListRequestSortField = "created_at"
	GetSegmentListRequestSortFieldName      GetSegmentListRequestSortField = "name"
)

func NewGetSegmentListRequestSortFieldFromString(s string) (GetSegmentListRequestSortField, error) {
	switch s {
	case "created_at":
		return GetSegmentListRequestSortFieldCreatedAt, nil
	case "name":
		return GetSegmentListRequestSortFieldName, nil
	}
	var t GetSegmentListRequestSortField
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (g GetSegmentListRequestSortField) Ptr() *GetSegmentListRequestSortField {
	return &g
}

var (
	getSegmentListResponseFieldLinks      = big.NewInt(1 << 0)
	getSegmentListResponseFieldNextCursor = big.NewInt(1 << 1)
	getSegmentListResponseFieldSegments   = big.NewInt(1 << 2)
	getSegmentListResponseFieldTotalItems = big.NewInt(1 << 3)
)

// A list of segments. Each segment contains only its metadata.
type GetSegmentListResponse struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*GetSegmentListResponseLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// A cursor pointing to the last item on this page of the collection. Paginate through a collection of records by setting the `cursor` parameter on a subsequent request to this value.
	NextCursor *string `json:"next_cursor,omitempty" url:"next_cursor,omitempty"`
	// The segments of the list. The `read_only` property of each segment shows if you can update it.
	Segments []*GetSegmentListResponseSegmentsItem `json:"segments,omitempty" url:"segments,omitempty"`
	// The total number of segments that match the request. It does not change with `count` or `cursor`.
	TotalItems *int `json:"total_items,omitempty" url:"total_items,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (g *GetSegmentListResponse) GetLinks() []*GetSegmentListResponseLinksItem {
	if g == nil {
		return nil
	}
	return g.Links
}

func (g *GetSegmentListResponse) GetNextCursor() *string {
	if g == nil {
		return nil
	}
	return g.NextCursor
}

func (g *GetSegmentListResponse) GetSegments() []*GetSegmentListResponseSegmentsItem {
	if g == nil {
		return nil
	}
	return g.Segments
}

func (g *GetSegmentListResponse) GetTotalItems() *int {
	if g == nil {
		return nil
	}
	return g.TotalItems
}

func (g *GetSegmentListResponse) GetExtraProperties() map[string]interface{} {
	if g == nil {
		return nil
	}
	return g.extraProperties
}

func (g *GetSegmentListResponse) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentListResponse) SetLinks(links []*GetSegmentListResponseLinksItem) {
	g.Links = links
	g.require(getSegmentListResponseFieldLinks)
}

// SetNextCursor sets the NextCursor field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentListResponse) SetNextCursor(nextCursor *string) {
	g.NextCursor = nextCursor
	g.require(getSegmentListResponseFieldNextCursor)
}

// SetSegments sets the Segments field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentListResponse) SetSegments(segments []*GetSegmentListResponseSegmentsItem) {
	g.Segments = segments
	g.require(getSegmentListResponseFieldSegments)
}

// SetTotalItems sets the TotalItems field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentListResponse) SetTotalItems(totalItems *int) {
	g.TotalItems = totalItems
	g.require(getSegmentListResponseFieldTotalItems)
}

func (g *GetSegmentListResponse) UnmarshalJSON(data []byte) error {
	type unmarshaler GetSegmentListResponse
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*g = GetSegmentListResponse(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *g)
	if err != nil {
		return err
	}
	g.extraProperties = extraProperties
	g.rawJSON = json.RawMessage(data)
	return nil
}

func (g *GetSegmentListResponse) MarshalJSON() ([]byte, error) {
	type embed GetSegmentListResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*g),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, g.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (g *GetSegmentListResponse) String() string {
	if g == nil {
		return "<nil>"
	}
	if len(g.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(g.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(g); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", g)
}

var (
	getSegmentListResponseLinksItemFieldHref         = big.NewInt(1 << 0)
	getSegmentListResponseLinksItemFieldMethod       = big.NewInt(1 << 1)
	getSegmentListResponseLinksItemFieldRel          = big.NewInt(1 << 2)
	getSegmentListResponseLinksItemFieldSchema       = big.NewInt(1 << 3)
	getSegmentListResponseLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type GetSegmentListResponseLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *GetSegmentListResponseLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (g *GetSegmentListResponseLinksItem) GetHref() *string {
	if g == nil {
		return nil
	}
	return g.Href
}

func (g *GetSegmentListResponseLinksItem) GetMethod() *GetSegmentListResponseLinksItemMethod {
	if g == nil {
		return nil
	}
	return g.Method
}

func (g *GetSegmentListResponseLinksItem) GetRel() *string {
	if g == nil {
		return nil
	}
	return g.Rel
}

func (g *GetSegmentListResponseLinksItem) GetSchema() *string {
	if g == nil {
		return nil
	}
	return g.Schema
}

func (g *GetSegmentListResponseLinksItem) GetTargetSchema() *string {
	if g == nil {
		return nil
	}
	return g.TargetSchema
}

func (g *GetSegmentListResponseLinksItem) GetExtraProperties() map[string]interface{} {
	if g == nil {
		return nil
	}
	return g.extraProperties
}

func (g *GetSegmentListResponseLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentListResponseLinksItem) SetHref(href *string) {
	g.Href = href
	g.require(getSegmentListResponseLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentListResponseLinksItem) SetMethod(method *GetSegmentListResponseLinksItemMethod) {
	g.Method = method
	g.require(getSegmentListResponseLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentListResponseLinksItem) SetRel(rel *string) {
	g.Rel = rel
	g.require(getSegmentListResponseLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentListResponseLinksItem) SetSchema(schema *string) {
	g.Schema = schema
	g.require(getSegmentListResponseLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentListResponseLinksItem) SetTargetSchema(targetSchema *string) {
	g.TargetSchema = targetSchema
	g.require(getSegmentListResponseLinksItemFieldTargetSchema)
}

func (g *GetSegmentListResponseLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler GetSegmentListResponseLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*g = GetSegmentListResponseLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *g)
	if err != nil {
		return err
	}
	g.extraProperties = extraProperties
	g.rawJSON = json.RawMessage(data)
	return nil
}

func (g *GetSegmentListResponseLinksItem) MarshalJSON() ([]byte, error) {
	type embed GetSegmentListResponseLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*g),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, g.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (g *GetSegmentListResponseLinksItem) String() string {
	if g == nil {
		return "<nil>"
	}
	if len(g.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(g.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(g); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", g)
}

// The HTTP method that should be used when accessing the URL defined in 'href'.
type GetSegmentListResponseLinksItemMethod string

const (
	GetSegmentListResponseLinksItemMethodGet     GetSegmentListResponseLinksItemMethod = "GET"
	GetSegmentListResponseLinksItemMethodPost    GetSegmentListResponseLinksItemMethod = "POST"
	GetSegmentListResponseLinksItemMethodPut     GetSegmentListResponseLinksItemMethod = "PUT"
	GetSegmentListResponseLinksItemMethodPatch   GetSegmentListResponseLinksItemMethod = "PATCH"
	GetSegmentListResponseLinksItemMethodDelete  GetSegmentListResponseLinksItemMethod = "DELETE"
	GetSegmentListResponseLinksItemMethodOptions GetSegmentListResponseLinksItemMethod = "OPTIONS"
	GetSegmentListResponseLinksItemMethodHead    GetSegmentListResponseLinksItemMethod = "HEAD"
)

func NewGetSegmentListResponseLinksItemMethodFromString(s string) (GetSegmentListResponseLinksItemMethod, error) {
	switch s {
	case "GET":
		return GetSegmentListResponseLinksItemMethodGet, nil
	case "POST":
		return GetSegmentListResponseLinksItemMethodPost, nil
	case "PUT":
		return GetSegmentListResponseLinksItemMethodPut, nil
	case "PATCH":
		return GetSegmentListResponseLinksItemMethodPatch, nil
	case "DELETE":
		return GetSegmentListResponseLinksItemMethodDelete, nil
	case "OPTIONS":
		return GetSegmentListResponseLinksItemMethodOptions, nil
	case "HEAD":
		return GetSegmentListResponseLinksItemMethodHead, nil
	}
	var t GetSegmentListResponseLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (g GetSegmentListResponseLinksItemMethod) Ptr() *GetSegmentListResponseLinksItemMethod {
	return &g
}

var (
	getSegmentListResponseSegmentsItemFieldCreatedAt = big.NewInt(1 << 0)
	getSegmentListResponseSegmentsItemFieldID        = big.NewInt(1 << 1)
	getSegmentListResponseSegmentsItemFieldListID    = big.NewInt(1 << 2)
	getSegmentListResponseSegmentsItemFieldReadOnly  = big.NewInt(1 << 3)
	getSegmentListResponseSegmentsItemFieldName      = big.NewInt(1 << 4)
)

// The metadata of a segment in the segment list. It does not include the `definition` or a member count. In this API version, Mailchimp does not change or remove existing fields, but Mailchimp can add new fields. Make sure that your client ignores fields that it does not know.
type GetSegmentListResponseSegmentsItem struct {
	// The date and time when Mailchimp created the segment, in ISO 8601 format.
	CreatedAt *time.Time `json:"created_at,omitempty" url:"created_at,omitempty"`
	// The unique ID of the segment. Do not parse or change this value. Use it exactly as you received it.
	ID *string `json:"id,omitempty" url:"id,omitempty"`
	// The unique ID of the list that contains the segment.
	ListID *string `json:"list_id,omitempty" url:"list_id,omitempty"`
	// If true, you can read, count, and snapshot the segment, but you cannot update or delete it. Segments that other Mailchimp tools made, for example Google Analytics segments, are read-only. A read-only segment does not have a definition.
	ReadOnly *bool `json:"read_only,omitempty" url:"read_only,omitempty"`
	// The name of the segment.
	Name *string `json:"name,omitempty" url:"name,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (g *GetSegmentListResponseSegmentsItem) GetCreatedAt() *time.Time {
	if g == nil {
		return nil
	}
	return g.CreatedAt
}

func (g *GetSegmentListResponseSegmentsItem) GetID() *string {
	if g == nil {
		return nil
	}
	return g.ID
}

func (g *GetSegmentListResponseSegmentsItem) GetListID() *string {
	if g == nil {
		return nil
	}
	return g.ListID
}

func (g *GetSegmentListResponseSegmentsItem) GetReadOnly() *bool {
	if g == nil {
		return nil
	}
	return g.ReadOnly
}

func (g *GetSegmentListResponseSegmentsItem) GetName() *string {
	if g == nil {
		return nil
	}
	return g.Name
}

func (g *GetSegmentListResponseSegmentsItem) GetExtraProperties() map[string]interface{} {
	if g == nil {
		return nil
	}
	return g.extraProperties
}

func (g *GetSegmentListResponseSegmentsItem) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetCreatedAt sets the CreatedAt field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentListResponseSegmentsItem) SetCreatedAt(createdAt *time.Time) {
	g.CreatedAt = createdAt
	g.require(getSegmentListResponseSegmentsItemFieldCreatedAt)
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentListResponseSegmentsItem) SetID(id *string) {
	g.ID = id
	g.require(getSegmentListResponseSegmentsItemFieldID)
}

// SetListID sets the ListID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentListResponseSegmentsItem) SetListID(listID *string) {
	g.ListID = listID
	g.require(getSegmentListResponseSegmentsItemFieldListID)
}

// SetReadOnly sets the ReadOnly field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentListResponseSegmentsItem) SetReadOnly(readOnly *bool) {
	g.ReadOnly = readOnly
	g.require(getSegmentListResponseSegmentsItemFieldReadOnly)
}

// SetName sets the Name field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentListResponseSegmentsItem) SetName(name *string) {
	g.Name = name
	g.require(getSegmentListResponseSegmentsItemFieldName)
}

func (g *GetSegmentListResponseSegmentsItem) UnmarshalJSON(data []byte) error {
	type embed GetSegmentListResponseSegmentsItem
	var unmarshaler = struct {
		embed
		CreatedAt *internal.DateTime `json:"created_at,omitempty"`
	}{
		embed: embed(*g),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*g = GetSegmentListResponseSegmentsItem(unmarshaler.embed)
	g.CreatedAt = unmarshaler.CreatedAt.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *g)
	if err != nil {
		return err
	}
	g.extraProperties = extraProperties
	g.rawJSON = json.RawMessage(data)
	return nil
}

func (g *GetSegmentListResponseSegmentsItem) MarshalJSON() ([]byte, error) {
	type embed GetSegmentListResponseSegmentsItem
	var marshaler = struct {
		embed
		CreatedAt *internal.DateTime `json:"created_at,omitempty"`
	}{
		embed:     embed(*g),
		CreatedAt: internal.NewOptionalDateTime(g.CreatedAt),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, g.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (g *GetSegmentListResponseSegmentsItem) String() string {
	if g == nil {
		return "<nil>"
	}
	if len(g.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(g.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(g); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", g)
}

var (
	getSegmentResponseFieldCreatedAt  = big.NewInt(1 << 0)
	getSegmentResponseFieldDefinition = big.NewInt(1 << 1)
	getSegmentResponseFieldID         = big.NewInt(1 << 2)
	getSegmentResponseFieldListID     = big.NewInt(1 << 3)
	getSegmentResponseFieldReadOnly   = big.NewInt(1 << 4)
	getSegmentResponseFieldName       = big.NewInt(1 << 5)
)

// A segment. It is an advanced segment, or a read-only segment that a different Mailchimp tool made. In this API version, Mailchimp does not change or remove existing fields, but Mailchimp can add new fields. Make sure that your client ignores fields that it does not know.
type GetSegmentResponse struct {
	// The date and time when Mailchimp created the segment, in ISO 8601 format.
	CreatedAt *time.Time `json:"created_at,omitempty" url:"created_at,omitempty"`
	// The segment definition. Read-only segments do not have a definition, so the response does not include this property for them. It contains the `match` and `conditions` that you sent, the current `schema_version`, and the `contacts` object. In the `contacts` object, each entry selects exactly one subscription status. The request body of Add Segment shows all properties of a definition.
	Definition map[string]any `json:"definition,omitempty" url:"definition,omitempty"`
	// The unique ID of the segment. Do not parse or change this value. Use it exactly as you received it.
	ID *string `json:"id,omitempty" url:"id,omitempty"`
	// The unique ID of the list that contains the segment.
	ListID *string `json:"list_id,omitempty" url:"list_id,omitempty"`
	// If true, you can read, count, and snapshot the segment, but you cannot update or delete it. Segments that other Mailchimp tools made, for example Google Analytics segments, are read-only. A read-only segment does not have a definition.
	ReadOnly *bool `json:"read_only,omitempty" url:"read_only,omitempty"`
	// The name of the segment.
	Name *string `json:"name,omitempty" url:"name,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (g *GetSegmentResponse) GetCreatedAt() *time.Time {
	if g == nil {
		return nil
	}
	return g.CreatedAt
}

func (g *GetSegmentResponse) GetDefinition() map[string]any {
	if g == nil {
		return nil
	}
	return g.Definition
}

func (g *GetSegmentResponse) GetID() *string {
	if g == nil {
		return nil
	}
	return g.ID
}

func (g *GetSegmentResponse) GetListID() *string {
	if g == nil {
		return nil
	}
	return g.ListID
}

func (g *GetSegmentResponse) GetReadOnly() *bool {
	if g == nil {
		return nil
	}
	return g.ReadOnly
}

func (g *GetSegmentResponse) GetName() *string {
	if g == nil {
		return nil
	}
	return g.Name
}

func (g *GetSegmentResponse) GetExtraProperties() map[string]interface{} {
	if g == nil {
		return nil
	}
	return g.extraProperties
}

func (g *GetSegmentResponse) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetCreatedAt sets the CreatedAt field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentResponse) SetCreatedAt(createdAt *time.Time) {
	g.CreatedAt = createdAt
	g.require(getSegmentResponseFieldCreatedAt)
}

// SetDefinition sets the Definition field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentResponse) SetDefinition(definition map[string]any) {
	g.Definition = definition
	g.require(getSegmentResponseFieldDefinition)
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentResponse) SetID(id *string) {
	g.ID = id
	g.require(getSegmentResponseFieldID)
}

// SetListID sets the ListID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentResponse) SetListID(listID *string) {
	g.ListID = listID
	g.require(getSegmentResponseFieldListID)
}

// SetReadOnly sets the ReadOnly field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentResponse) SetReadOnly(readOnly *bool) {
	g.ReadOnly = readOnly
	g.require(getSegmentResponseFieldReadOnly)
}

// SetName sets the Name field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentResponse) SetName(name *string) {
	g.Name = name
	g.require(getSegmentResponseFieldName)
}

func (g *GetSegmentResponse) UnmarshalJSON(data []byte) error {
	type embed GetSegmentResponse
	var unmarshaler = struct {
		embed
		CreatedAt *internal.DateTime `json:"created_at,omitempty"`
	}{
		embed: embed(*g),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*g = GetSegmentResponse(unmarshaler.embed)
	g.CreatedAt = unmarshaler.CreatedAt.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *g)
	if err != nil {
		return err
	}
	g.extraProperties = extraProperties
	g.rawJSON = json.RawMessage(data)
	return nil
}

func (g *GetSegmentResponse) MarshalJSON() ([]byte, error) {
	type embed GetSegmentResponse
	var marshaler = struct {
		embed
		CreatedAt *internal.DateTime `json:"created_at,omitempty"`
	}{
		embed:     embed(*g),
		CreatedAt: internal.NewOptionalDateTime(g.CreatedAt),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, g.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (g *GetSegmentResponse) String() string {
	if g == nil {
		return "<nil>"
	}
	if len(g.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(g.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(g); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", g)
}

var (
	getSegmentSnapshotContactIDListResponseFieldLinks      = big.NewInt(1 << 0)
	getSegmentSnapshotContactIDListResponseFieldMembers    = big.NewInt(1 << 1)
	getSegmentSnapshotContactIDListResponseFieldNextCursor = big.NewInt(1 << 2)
	getSegmentSnapshotContactIDListResponseFieldTotalItems = big.NewInt(1 << 3)
)

// A list of the members in a segment snapshot.
type GetSegmentSnapshotContactIDListResponse struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*GetSegmentSnapshotContactIDListResponseLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// A list of the members in a segment snapshot.
	Members []*GetSegmentSnapshotContactIDListResponseMembersItem `json:"members,omitempty" url:"members,omitempty"`
	// A cursor pointing to the last item on this page of the collection. Paginate through a collection of records by setting the `cursor` parameter on a subsequent request to this value.
	NextCursor *string `json:"next_cursor,omitempty" url:"next_cursor,omitempty"`
	// The total number of members in the snapshot. It is the same on each page.
	TotalItems *int `json:"total_items,omitempty" url:"total_items,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (g *GetSegmentSnapshotContactIDListResponse) GetLinks() []*GetSegmentSnapshotContactIDListResponseLinksItem {
	if g == nil {
		return nil
	}
	return g.Links
}

func (g *GetSegmentSnapshotContactIDListResponse) GetMembers() []*GetSegmentSnapshotContactIDListResponseMembersItem {
	if g == nil {
		return nil
	}
	return g.Members
}

func (g *GetSegmentSnapshotContactIDListResponse) GetNextCursor() *string {
	if g == nil {
		return nil
	}
	return g.NextCursor
}

func (g *GetSegmentSnapshotContactIDListResponse) GetTotalItems() *int {
	if g == nil {
		return nil
	}
	return g.TotalItems
}

func (g *GetSegmentSnapshotContactIDListResponse) GetExtraProperties() map[string]interface{} {
	if g == nil {
		return nil
	}
	return g.extraProperties
}

func (g *GetSegmentSnapshotContactIDListResponse) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentSnapshotContactIDListResponse) SetLinks(links []*GetSegmentSnapshotContactIDListResponseLinksItem) {
	g.Links = links
	g.require(getSegmentSnapshotContactIDListResponseFieldLinks)
}

// SetMembers sets the Members field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentSnapshotContactIDListResponse) SetMembers(members []*GetSegmentSnapshotContactIDListResponseMembersItem) {
	g.Members = members
	g.require(getSegmentSnapshotContactIDListResponseFieldMembers)
}

// SetNextCursor sets the NextCursor field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentSnapshotContactIDListResponse) SetNextCursor(nextCursor *string) {
	g.NextCursor = nextCursor
	g.require(getSegmentSnapshotContactIDListResponseFieldNextCursor)
}

// SetTotalItems sets the TotalItems field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentSnapshotContactIDListResponse) SetTotalItems(totalItems *int) {
	g.TotalItems = totalItems
	g.require(getSegmentSnapshotContactIDListResponseFieldTotalItems)
}

func (g *GetSegmentSnapshotContactIDListResponse) UnmarshalJSON(data []byte) error {
	type unmarshaler GetSegmentSnapshotContactIDListResponse
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*g = GetSegmentSnapshotContactIDListResponse(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *g)
	if err != nil {
		return err
	}
	g.extraProperties = extraProperties
	g.rawJSON = json.RawMessage(data)
	return nil
}

func (g *GetSegmentSnapshotContactIDListResponse) MarshalJSON() ([]byte, error) {
	type embed GetSegmentSnapshotContactIDListResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*g),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, g.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (g *GetSegmentSnapshotContactIDListResponse) String() string {
	if g == nil {
		return "<nil>"
	}
	if len(g.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(g.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(g); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", g)
}

var (
	getSegmentSnapshotContactIDListResponseLinksItemFieldHref         = big.NewInt(1 << 0)
	getSegmentSnapshotContactIDListResponseLinksItemFieldMethod       = big.NewInt(1 << 1)
	getSegmentSnapshotContactIDListResponseLinksItemFieldRel          = big.NewInt(1 << 2)
	getSegmentSnapshotContactIDListResponseLinksItemFieldSchema       = big.NewInt(1 << 3)
	getSegmentSnapshotContactIDListResponseLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type GetSegmentSnapshotContactIDListResponseLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *GetSegmentSnapshotContactIDListResponseLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (g *GetSegmentSnapshotContactIDListResponseLinksItem) GetHref() *string {
	if g == nil {
		return nil
	}
	return g.Href
}

func (g *GetSegmentSnapshotContactIDListResponseLinksItem) GetMethod() *GetSegmentSnapshotContactIDListResponseLinksItemMethod {
	if g == nil {
		return nil
	}
	return g.Method
}

func (g *GetSegmentSnapshotContactIDListResponseLinksItem) GetRel() *string {
	if g == nil {
		return nil
	}
	return g.Rel
}

func (g *GetSegmentSnapshotContactIDListResponseLinksItem) GetSchema() *string {
	if g == nil {
		return nil
	}
	return g.Schema
}

func (g *GetSegmentSnapshotContactIDListResponseLinksItem) GetTargetSchema() *string {
	if g == nil {
		return nil
	}
	return g.TargetSchema
}

func (g *GetSegmentSnapshotContactIDListResponseLinksItem) GetExtraProperties() map[string]interface{} {
	if g == nil {
		return nil
	}
	return g.extraProperties
}

func (g *GetSegmentSnapshotContactIDListResponseLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentSnapshotContactIDListResponseLinksItem) SetHref(href *string) {
	g.Href = href
	g.require(getSegmentSnapshotContactIDListResponseLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentSnapshotContactIDListResponseLinksItem) SetMethod(method *GetSegmentSnapshotContactIDListResponseLinksItemMethod) {
	g.Method = method
	g.require(getSegmentSnapshotContactIDListResponseLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentSnapshotContactIDListResponseLinksItem) SetRel(rel *string) {
	g.Rel = rel
	g.require(getSegmentSnapshotContactIDListResponseLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentSnapshotContactIDListResponseLinksItem) SetSchema(schema *string) {
	g.Schema = schema
	g.require(getSegmentSnapshotContactIDListResponseLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentSnapshotContactIDListResponseLinksItem) SetTargetSchema(targetSchema *string) {
	g.TargetSchema = targetSchema
	g.require(getSegmentSnapshotContactIDListResponseLinksItemFieldTargetSchema)
}

func (g *GetSegmentSnapshotContactIDListResponseLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler GetSegmentSnapshotContactIDListResponseLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*g = GetSegmentSnapshotContactIDListResponseLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *g)
	if err != nil {
		return err
	}
	g.extraProperties = extraProperties
	g.rawJSON = json.RawMessage(data)
	return nil
}

func (g *GetSegmentSnapshotContactIDListResponseLinksItem) MarshalJSON() ([]byte, error) {
	type embed GetSegmentSnapshotContactIDListResponseLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*g),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, g.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (g *GetSegmentSnapshotContactIDListResponseLinksItem) String() string {
	if g == nil {
		return "<nil>"
	}
	if len(g.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(g.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(g); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", g)
}

// The HTTP method that should be used when accessing the URL defined in 'href'.
type GetSegmentSnapshotContactIDListResponseLinksItemMethod string

const (
	GetSegmentSnapshotContactIDListResponseLinksItemMethodGet     GetSegmentSnapshotContactIDListResponseLinksItemMethod = "GET"
	GetSegmentSnapshotContactIDListResponseLinksItemMethodPost    GetSegmentSnapshotContactIDListResponseLinksItemMethod = "POST"
	GetSegmentSnapshotContactIDListResponseLinksItemMethodPut     GetSegmentSnapshotContactIDListResponseLinksItemMethod = "PUT"
	GetSegmentSnapshotContactIDListResponseLinksItemMethodPatch   GetSegmentSnapshotContactIDListResponseLinksItemMethod = "PATCH"
	GetSegmentSnapshotContactIDListResponseLinksItemMethodDelete  GetSegmentSnapshotContactIDListResponseLinksItemMethod = "DELETE"
	GetSegmentSnapshotContactIDListResponseLinksItemMethodOptions GetSegmentSnapshotContactIDListResponseLinksItemMethod = "OPTIONS"
	GetSegmentSnapshotContactIDListResponseLinksItemMethodHead    GetSegmentSnapshotContactIDListResponseLinksItemMethod = "HEAD"
)

func NewGetSegmentSnapshotContactIDListResponseLinksItemMethodFromString(s string) (GetSegmentSnapshotContactIDListResponseLinksItemMethod, error) {
	switch s {
	case "GET":
		return GetSegmentSnapshotContactIDListResponseLinksItemMethodGet, nil
	case "POST":
		return GetSegmentSnapshotContactIDListResponseLinksItemMethodPost, nil
	case "PUT":
		return GetSegmentSnapshotContactIDListResponseLinksItemMethodPut, nil
	case "PATCH":
		return GetSegmentSnapshotContactIDListResponseLinksItemMethodPatch, nil
	case "DELETE":
		return GetSegmentSnapshotContactIDListResponseLinksItemMethodDelete, nil
	case "OPTIONS":
		return GetSegmentSnapshotContactIDListResponseLinksItemMethodOptions, nil
	case "HEAD":
		return GetSegmentSnapshotContactIDListResponseLinksItemMethodHead, nil
	}
	var t GetSegmentSnapshotContactIDListResponseLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (g GetSegmentSnapshotContactIDListResponseLinksItemMethod) Ptr() *GetSegmentSnapshotContactIDListResponseLinksItemMethod {
	return &g
}

var (
	getSegmentSnapshotContactIDListResponseMembersItemFieldContactID = big.NewInt(1 << 0)
)

// A member of a segment snapshot. The contact ID identifies the member.
type GetSegmentSnapshotContactIDListResponseMembersItem struct {
	// The contact ID of the segment member.
	ContactID *string `json:"contact_id,omitempty" url:"contact_id,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (g *GetSegmentSnapshotContactIDListResponseMembersItem) GetContactID() *string {
	if g == nil {
		return nil
	}
	return g.ContactID
}

func (g *GetSegmentSnapshotContactIDListResponseMembersItem) GetExtraProperties() map[string]interface{} {
	if g == nil {
		return nil
	}
	return g.extraProperties
}

func (g *GetSegmentSnapshotContactIDListResponseMembersItem) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetContactID sets the ContactID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentSnapshotContactIDListResponseMembersItem) SetContactID(contactID *string) {
	g.ContactID = contactID
	g.require(getSegmentSnapshotContactIDListResponseMembersItemFieldContactID)
}

func (g *GetSegmentSnapshotContactIDListResponseMembersItem) UnmarshalJSON(data []byte) error {
	type unmarshaler GetSegmentSnapshotContactIDListResponseMembersItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*g = GetSegmentSnapshotContactIDListResponseMembersItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *g)
	if err != nil {
		return err
	}
	g.extraProperties = extraProperties
	g.rawJSON = json.RawMessage(data)
	return nil
}

func (g *GetSegmentSnapshotContactIDListResponseMembersItem) MarshalJSON() ([]byte, error) {
	type embed GetSegmentSnapshotContactIDListResponseMembersItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*g),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, g.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (g *GetSegmentSnapshotContactIDListResponseMembersItem) String() string {
	if g == nil {
		return "<nil>"
	}
	if len(g.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(g.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(g); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", g)
}

var (
	getSegmentSnapshotResponseFieldID     = big.NewInt(1 << 0)
	getSegmentSnapshotResponseFieldStatus = big.NewInt(1 << 1)
)

// A segment snapshot.
type GetSegmentSnapshotResponse struct {
	// The unique ID of the snapshot.
	ID *string `json:"id,omitempty" url:"id,omitempty"`
	// The status of the snapshot.
	Status *GetSegmentSnapshotResponseStatus `json:"status,omitempty" url:"status,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (g *GetSegmentSnapshotResponse) GetID() *string {
	if g == nil {
		return nil
	}
	return g.ID
}

func (g *GetSegmentSnapshotResponse) GetStatus() *GetSegmentSnapshotResponseStatus {
	if g == nil {
		return nil
	}
	return g.Status
}

func (g *GetSegmentSnapshotResponse) GetExtraProperties() map[string]interface{} {
	if g == nil {
		return nil
	}
	return g.extraProperties
}

func (g *GetSegmentSnapshotResponse) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentSnapshotResponse) SetID(id *string) {
	g.ID = id
	g.require(getSegmentSnapshotResponseFieldID)
}

// SetStatus sets the Status field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSegmentSnapshotResponse) SetStatus(status *GetSegmentSnapshotResponseStatus) {
	g.Status = status
	g.require(getSegmentSnapshotResponseFieldStatus)
}

func (g *GetSegmentSnapshotResponse) UnmarshalJSON(data []byte) error {
	type unmarshaler GetSegmentSnapshotResponse
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*g = GetSegmentSnapshotResponse(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *g)
	if err != nil {
		return err
	}
	g.extraProperties = extraProperties
	g.rawJSON = json.RawMessage(data)
	return nil
}

func (g *GetSegmentSnapshotResponse) MarshalJSON() ([]byte, error) {
	type embed GetSegmentSnapshotResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*g),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, g.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (g *GetSegmentSnapshotResponse) String() string {
	if g == nil {
		return "<nil>"
	}
	if len(g.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(g.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(g); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", g)
}

// The status of the snapshot.
type GetSegmentSnapshotResponseStatus string

const (
	GetSegmentSnapshotResponseStatusPending   GetSegmentSnapshotResponseStatus = "pending"
	GetSegmentSnapshotResponseStatusRunning   GetSegmentSnapshotResponseStatus = "running"
	GetSegmentSnapshotResponseStatusCompleted GetSegmentSnapshotResponseStatus = "completed"
	GetSegmentSnapshotResponseStatusFailed    GetSegmentSnapshotResponseStatus = "failed"
	GetSegmentSnapshotResponseStatusCanceled  GetSegmentSnapshotResponseStatus = "canceled"
)

func NewGetSegmentSnapshotResponseStatusFromString(s string) (GetSegmentSnapshotResponseStatus, error) {
	switch s {
	case "pending":
		return GetSegmentSnapshotResponseStatusPending, nil
	case "running":
		return GetSegmentSnapshotResponseStatusRunning, nil
	case "completed":
		return GetSegmentSnapshotResponseStatusCompleted, nil
	case "failed":
		return GetSegmentSnapshotResponseStatusFailed, nil
	case "canceled":
		return GetSegmentSnapshotResponseStatusCanceled, nil
	}
	var t GetSegmentSnapshotResponseStatus
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (g GetSegmentSnapshotResponseStatus) Ptr() *GetSegmentSnapshotResponseStatus {
	return &g
}

var (
	updateSegmentResponseFieldCreatedAt  = big.NewInt(1 << 0)
	updateSegmentResponseFieldDefinition = big.NewInt(1 << 1)
	updateSegmentResponseFieldID         = big.NewInt(1 << 2)
	updateSegmentResponseFieldListID     = big.NewInt(1 << 3)
	updateSegmentResponseFieldReadOnly   = big.NewInt(1 << 4)
	updateSegmentResponseFieldName       = big.NewInt(1 << 5)
)

// A segment. It is an advanced segment, or a read-only segment that a different Mailchimp tool made. In this API version, Mailchimp does not change or remove existing fields, but Mailchimp can add new fields. Make sure that your client ignores fields that it does not know.
type UpdateSegmentResponse struct {
	// The date and time when Mailchimp created the segment, in ISO 8601 format.
	CreatedAt *time.Time `json:"created_at,omitempty" url:"created_at,omitempty"`
	// The segment definition. Read-only segments do not have a definition, so the response does not include this property for them. It contains the `match` and `conditions` that you sent, the current `schema_version`, and the `contacts` object. In the `contacts` object, each entry selects exactly one subscription status. The request body of Add Segment shows all properties of a definition.
	Definition map[string]any `json:"definition,omitempty" url:"definition,omitempty"`
	// The unique ID of the segment. Do not parse or change this value. Use it exactly as you received it.
	ID *string `json:"id,omitempty" url:"id,omitempty"`
	// The unique ID of the list that contains the segment.
	ListID *string `json:"list_id,omitempty" url:"list_id,omitempty"`
	// If true, you can read, count, and snapshot the segment, but you cannot update or delete it. Segments that other Mailchimp tools made, for example Google Analytics segments, are read-only. A read-only segment does not have a definition.
	ReadOnly *bool `json:"read_only,omitempty" url:"read_only,omitempty"`
	// The name of the segment.
	Name *string `json:"name,omitempty" url:"name,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (u *UpdateSegmentResponse) GetCreatedAt() *time.Time {
	if u == nil {
		return nil
	}
	return u.CreatedAt
}

func (u *UpdateSegmentResponse) GetDefinition() map[string]any {
	if u == nil {
		return nil
	}
	return u.Definition
}

func (u *UpdateSegmentResponse) GetID() *string {
	if u == nil {
		return nil
	}
	return u.ID
}

func (u *UpdateSegmentResponse) GetListID() *string {
	if u == nil {
		return nil
	}
	return u.ListID
}

func (u *UpdateSegmentResponse) GetReadOnly() *bool {
	if u == nil {
		return nil
	}
	return u.ReadOnly
}

func (u *UpdateSegmentResponse) GetName() *string {
	if u == nil {
		return nil
	}
	return u.Name
}

func (u *UpdateSegmentResponse) GetExtraProperties() map[string]interface{} {
	if u == nil {
		return nil
	}
	return u.extraProperties
}

func (u *UpdateSegmentResponse) require(field *big.Int) {
	next := new(big.Int)
	if u.explicitFields != nil {
		next.Set(u.explicitFields)
	}
	next.Or(next, field)
	u.explicitFields = next
}

// SetCreatedAt sets the CreatedAt field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateSegmentResponse) SetCreatedAt(createdAt *time.Time) {
	u.CreatedAt = createdAt
	u.require(updateSegmentResponseFieldCreatedAt)
}

// SetDefinition sets the Definition field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateSegmentResponse) SetDefinition(definition map[string]any) {
	u.Definition = definition
	u.require(updateSegmentResponseFieldDefinition)
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateSegmentResponse) SetID(id *string) {
	u.ID = id
	u.require(updateSegmentResponseFieldID)
}

// SetListID sets the ListID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateSegmentResponse) SetListID(listID *string) {
	u.ListID = listID
	u.require(updateSegmentResponseFieldListID)
}

// SetReadOnly sets the ReadOnly field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateSegmentResponse) SetReadOnly(readOnly *bool) {
	u.ReadOnly = readOnly
	u.require(updateSegmentResponseFieldReadOnly)
}

// SetName sets the Name field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateSegmentResponse) SetName(name *string) {
	u.Name = name
	u.require(updateSegmentResponseFieldName)
}

func (u *UpdateSegmentResponse) UnmarshalJSON(data []byte) error {
	type embed UpdateSegmentResponse
	var unmarshaler = struct {
		embed
		CreatedAt *internal.DateTime `json:"created_at,omitempty"`
	}{
		embed: embed(*u),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*u = UpdateSegmentResponse(unmarshaler.embed)
	u.CreatedAt = unmarshaler.CreatedAt.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *u)
	if err != nil {
		return err
	}
	u.extraProperties = extraProperties
	u.rawJSON = json.RawMessage(data)
	return nil
}

func (u *UpdateSegmentResponse) MarshalJSON() ([]byte, error) {
	type embed UpdateSegmentResponse
	var marshaler = struct {
		embed
		CreatedAt *internal.DateTime `json:"created_at,omitempty"`
	}{
		embed:     embed(*u),
		CreatedAt: internal.NewOptionalDateTime(u.CreatedAt),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, u.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (u *UpdateSegmentResponse) String() string {
	if u == nil {
		return "<nil>"
	}
	if len(u.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(u.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(u); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", u)
}

var (
	updateSegmentRequestFieldSegmentID  = big.NewInt(1 << 0)
	updateSegmentRequestFieldDefinition = big.NewInt(1 << 1)
	updateSegmentRequestFieldName       = big.NewInt(1 << 2)
)

type UpdateSegmentRequest struct {
	// The unique id for the segment.
	SegmentID  string             `json:"-" url:"-"`
	Definition *SegmentDefinition `json:"definition,omitempty" url:"-"`
	// The name of the segment.
	Name *string `json:"name,omitempty" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (u *UpdateSegmentRequest) require(field *big.Int) {
	next := new(big.Int)
	if u.explicitFields != nil {
		next.Set(u.explicitFields)
	}
	next.Or(next, field)
	u.explicitFields = next
}

// SetSegmentID sets the SegmentID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateSegmentRequest) SetSegmentID(segmentID string) {
	u.SegmentID = segmentID
	u.require(updateSegmentRequestFieldSegmentID)
}

// SetDefinition sets the Definition field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateSegmentRequest) SetDefinition(definition *SegmentDefinition) {
	u.Definition = definition
	u.require(updateSegmentRequestFieldDefinition)
}

// SetName sets the Name field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateSegmentRequest) SetName(name *string) {
	u.Name = name
	u.require(updateSegmentRequestFieldName)
}

func (u *UpdateSegmentRequest) UnmarshalJSON(data []byte) error {
	type unmarshaler UpdateSegmentRequest
	var body unmarshaler
	if err := json.Unmarshal(data, &body); err != nil {
		return err
	}
	*u = UpdateSegmentRequest(body)
	return nil
}

func (u *UpdateSegmentRequest) MarshalJSON() ([]byte, error) {
	type embed UpdateSegmentRequest
	var marshaler = struct {
		embed
	}{
		embed: embed(*u),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, u.explicitFields)
	return json.Marshal(explicitMarshaler)
}
