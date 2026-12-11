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
	createLandingPagesRequestFieldUseDefaultList = big.NewInt(1 << 0)
	createLandingPagesRequestFieldDescription    = big.NewInt(1 << 1)
	createLandingPagesRequestFieldListID         = big.NewInt(1 << 2)
	createLandingPagesRequestFieldName           = big.NewInt(1 << 3)
	createLandingPagesRequestFieldStoreID        = big.NewInt(1 << 4)
	createLandingPagesRequestFieldTemplateID     = big.NewInt(1 << 5)
	createLandingPagesRequestFieldTitle          = big.NewInt(1 << 6)
	createLandingPagesRequestFieldTracking       = big.NewInt(1 << 7)
	createLandingPagesRequestFieldType           = big.NewInt(1 << 8)
)

type CreateLandingPagesRequest struct {
	// Will create the Landing Page using the account's Default List instead of requiring a list_id.
	UseDefaultList *bool `json:"-" url:"use_default_list,omitempty"`
	// The description of this landing page.
	Description *string `json:"description,omitempty" url:"-"`
	// The list's ID associated with this landing page.
	ListID *string `json:"list_id,omitempty" url:"-"`
	// The name of this landing page.
	Name *string `json:"name,omitempty" url:"-"`
	// The ID of the store associated with this landing page.
	StoreID *string `json:"store_id,omitempty" url:"-"`
	// The template_id of this landing page.
	TemplateID *int `json:"template_id,omitempty" url:"-"`
	// The title of this landing page seen in the browser's title bar.
	Title *string `json:"title,omitempty" url:"-"`
	// The tracking settings applied to this landing page.
	Tracking *CreateLandingPagesRequestTracking `json:"tracking,omitempty" url:"-"`
	// The type of template the landing page has.
	Type *CreateLandingPagesRequestType `json:"type,omitempty" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (c *CreateLandingPagesRequest) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetUseDefaultList sets the UseDefaultList field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateLandingPagesRequest) SetUseDefaultList(useDefaultList *bool) {
	c.UseDefaultList = useDefaultList
	c.require(createLandingPagesRequestFieldUseDefaultList)
}

// SetDescription sets the Description field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateLandingPagesRequest) SetDescription(description *string) {
	c.Description = description
	c.require(createLandingPagesRequestFieldDescription)
}

// SetListID sets the ListID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateLandingPagesRequest) SetListID(listID *string) {
	c.ListID = listID
	c.require(createLandingPagesRequestFieldListID)
}

// SetName sets the Name field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateLandingPagesRequest) SetName(name *string) {
	c.Name = name
	c.require(createLandingPagesRequestFieldName)
}

// SetStoreID sets the StoreID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateLandingPagesRequest) SetStoreID(storeID *string) {
	c.StoreID = storeID
	c.require(createLandingPagesRequestFieldStoreID)
}

// SetTemplateID sets the TemplateID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateLandingPagesRequest) SetTemplateID(templateID *int) {
	c.TemplateID = templateID
	c.require(createLandingPagesRequestFieldTemplateID)
}

// SetTitle sets the Title field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateLandingPagesRequest) SetTitle(title *string) {
	c.Title = title
	c.require(createLandingPagesRequestFieldTitle)
}

// SetTracking sets the Tracking field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateLandingPagesRequest) SetTracking(tracking *CreateLandingPagesRequestTracking) {
	c.Tracking = tracking
	c.require(createLandingPagesRequestFieldTracking)
}

// SetType sets the Type field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateLandingPagesRequest) SetType(type_ *CreateLandingPagesRequestType) {
	c.Type = type_
	c.require(createLandingPagesRequestFieldType)
}

func (c *CreateLandingPagesRequest) UnmarshalJSON(data []byte) error {
	type unmarshaler CreateLandingPagesRequest
	var body unmarshaler
	if err := json.Unmarshal(data, &body); err != nil {
		return err
	}
	*c = CreateLandingPagesRequest(body)
	return nil
}

func (c *CreateLandingPagesRequest) MarshalJSON() ([]byte, error) {
	type embed CreateLandingPagesRequest
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

var (
	createActionPublishLandingPagesRequestFieldPageID = big.NewInt(1 << 0)
)

type CreateActionPublishLandingPagesRequest struct {
	// The unique id for the page.
	PageID string `json:"-" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (c *CreateActionPublishLandingPagesRequest) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetPageID sets the PageID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateActionPublishLandingPagesRequest) SetPageID(pageID string) {
	c.PageID = pageID
	c.require(createActionPublishLandingPagesRequestFieldPageID)
}

var (
	createActionUnpublishLandingPagesRequestFieldPageID = big.NewInt(1 << 0)
)

type CreateActionUnpublishLandingPagesRequest struct {
	// The unique id for the page.
	PageID string `json:"-" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (c *CreateActionUnpublishLandingPagesRequest) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetPageID sets the PageID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateActionUnpublishLandingPagesRequest) SetPageID(pageID string) {
	c.PageID = pageID
	c.require(createActionUnpublishLandingPagesRequestFieldPageID)
}

var (
	deleteLandingPagesRequestFieldPageID = big.NewInt(1 << 0)
)

type DeleteLandingPagesRequest struct {
	// The unique id for the page.
	PageID string `json:"-" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (d *DeleteLandingPagesRequest) require(field *big.Int) {
	next := new(big.Int)
	if d.explicitFields != nil {
		next.Set(d.explicitFields)
	}
	next.Or(next, field)
	d.explicitFields = next
}

// SetPageID sets the PageID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (d *DeleteLandingPagesRequest) SetPageID(pageID string) {
	d.PageID = pageID
	d.require(deleteLandingPagesRequestFieldPageID)
}

var (
	getLandingPagesRequestFieldPageID        = big.NewInt(1 << 0)
	getLandingPagesRequestFieldFields        = big.NewInt(1 << 1)
	getLandingPagesRequestFieldExcludeFields = big.NewInt(1 << 2)
)

type GetLandingPagesRequest struct {
	// The unique id for the page.
	PageID string `json:"-" url:"-"`
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (g *GetLandingPagesRequest) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetPageID sets the PageID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetLandingPagesRequest) SetPageID(pageID string) {
	g.PageID = pageID
	g.require(getLandingPagesRequestFieldPageID)
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetLandingPagesRequest) SetFields(fields []*string) {
	g.Fields = fields
	g.require(getLandingPagesRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetLandingPagesRequest) SetExcludeFields(excludeFields []*string) {
	g.ExcludeFields = excludeFields
	g.require(getLandingPagesRequestFieldExcludeFields)
}

var (
	listLandingPagesRequestFieldSortDir       = big.NewInt(1 << 0)
	listLandingPagesRequestFieldSortField     = big.NewInt(1 << 1)
	listLandingPagesRequestFieldFields        = big.NewInt(1 << 2)
	listLandingPagesRequestFieldExcludeFields = big.NewInt(1 << 3)
	listLandingPagesRequestFieldCount         = big.NewInt(1 << 4)
)

type ListLandingPagesRequest struct {
	// Determines the order direction for sorted results.
	SortDir *ListLandingPagesRequestSortDir `json:"-" url:"sort_dir,omitempty"`
	// Returns files sorted by the specified field.
	SortField *ListLandingPagesRequestSortField `json:"-" url:"sort_field,omitempty"`
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`
	// The number of records to return. Default value is 10. Maximum value is 1000
	Count *int `json:"-" url:"count,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (l *ListLandingPagesRequest) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetSortDir sets the SortDir field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListLandingPagesRequest) SetSortDir(sortDir *ListLandingPagesRequestSortDir) {
	l.SortDir = sortDir
	l.require(listLandingPagesRequestFieldSortDir)
}

// SetSortField sets the SortField field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListLandingPagesRequest) SetSortField(sortField *ListLandingPagesRequestSortField) {
	l.SortField = sortField
	l.require(listLandingPagesRequestFieldSortField)
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListLandingPagesRequest) SetFields(fields []*string) {
	l.Fields = fields
	l.require(listLandingPagesRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListLandingPagesRequest) SetExcludeFields(excludeFields []*string) {
	l.ExcludeFields = excludeFields
	l.require(listLandingPagesRequestFieldExcludeFields)
}

// SetCount sets the Count field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListLandingPagesRequest) SetCount(count *int) {
	l.Count = count
	l.require(listLandingPagesRequestFieldCount)
}

var (
	listContentLandingPagesRequestFieldPageID        = big.NewInt(1 << 0)
	listContentLandingPagesRequestFieldFields        = big.NewInt(1 << 1)
	listContentLandingPagesRequestFieldExcludeFields = big.NewInt(1 << 2)
)

type ListContentLandingPagesRequest struct {
	// The unique id for the page.
	PageID string `json:"-" url:"-"`
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (l *ListContentLandingPagesRequest) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetPageID sets the PageID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListContentLandingPagesRequest) SetPageID(pageID string) {
	l.PageID = pageID
	l.require(listContentLandingPagesRequestFieldPageID)
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListContentLandingPagesRequest) SetFields(fields []*string) {
	l.Fields = fields
	l.require(listContentLandingPagesRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListContentLandingPagesRequest) SetExcludeFields(excludeFields []*string) {
	l.ExcludeFields = excludeFields
	l.require(listContentLandingPagesRequestFieldExcludeFields)
}

var (
	landingPageFieldLinks           = big.NewInt(1 << 0)
	landingPageFieldCreatedAt       = big.NewInt(1 << 1)
	landingPageFieldCreatedBySource = big.NewInt(1 << 2)
	landingPageFieldDescription     = big.NewInt(1 << 3)
	landingPageFieldID              = big.NewInt(1 << 4)
	landingPageFieldListID          = big.NewInt(1 << 5)
	landingPageFieldName            = big.NewInt(1 << 6)
	landingPageFieldPublishedAt     = big.NewInt(1 << 7)
	landingPageFieldStatus          = big.NewInt(1 << 8)
	landingPageFieldStoreID         = big.NewInt(1 << 9)
	landingPageFieldTemplateID      = big.NewInt(1 << 10)
	landingPageFieldTitle           = big.NewInt(1 << 11)
	landingPageFieldTracking        = big.NewInt(1 << 12)
	landingPageFieldUnpublishedAt   = big.NewInt(1 << 13)
	landingPageFieldUpdatedAt       = big.NewInt(1 << 14)
	landingPageFieldURL             = big.NewInt(1 << 15)
	landingPageFieldWebID           = big.NewInt(1 << 16)
)

// A summary of an individual landing page's settings and content.
type LandingPage struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*LandingPageLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// The time this landing page was created.
	CreatedAt *time.Time `json:"created_at,omitempty" url:"created_at,omitempty"`
	// Created by mobile or web
	CreatedBySource *string `json:"created_by_source,omitempty" url:"created_by_source,omitempty"`
	// The description of this landing page.
	Description *string `json:"description,omitempty" url:"description,omitempty"`
	// A string that uniquely identifies this landing page.
	ID *string `json:"id,omitempty" url:"id,omitempty"`
	// The list's ID associated with this landing page.
	ListID *string `json:"list_id,omitempty" url:"list_id,omitempty"`
	// The name of this landing page.
	Name *string `json:"name,omitempty" url:"name,omitempty"`
	// The time this landing page was published.
	PublishedAt *time.Time `json:"published_at,omitempty" url:"published_at,omitempty"`
	// The status of this landing page.
	Status *LandingPageStatus `json:"status,omitempty" url:"status,omitempty"`
	// The ID of the store associated with this landing page.
	StoreID *string `json:"store_id,omitempty" url:"store_id,omitempty"`
	// The template_id of this landing page.
	TemplateID *int `json:"template_id,omitempty" url:"template_id,omitempty"`
	// The title of this landing page seen in the browser's title bar.
	Title *string `json:"title,omitempty" url:"title,omitempty"`
	// The tracking settings applied to this landing page.
	Tracking *LandingPageTracking `json:"tracking,omitempty" url:"tracking,omitempty"`
	// The time this landing page was unpublished.
	UnpublishedAt *time.Time `json:"unpublished_at,omitempty" url:"unpublished_at,omitempty"`
	// The time this landing page was updated at.
	UpdatedAt *time.Time `json:"updated_at,omitempty" url:"updated_at,omitempty"`
	// The url of the published landing page.
	URL *string `json:"url,omitempty" url:"url,omitempty"`
	// The ID used in the Mailchimp web application.
	WebID *int `json:"web_id,omitempty" url:"web_id,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *LandingPage) GetLinks() []*LandingPageLinksItem {
	if l == nil {
		return nil
	}
	return l.Links
}

func (l *LandingPage) GetCreatedAt() *time.Time {
	if l == nil {
		return nil
	}
	return l.CreatedAt
}

func (l *LandingPage) GetCreatedBySource() *string {
	if l == nil {
		return nil
	}
	return l.CreatedBySource
}

func (l *LandingPage) GetDescription() *string {
	if l == nil {
		return nil
	}
	return l.Description
}

func (l *LandingPage) GetID() *string {
	if l == nil {
		return nil
	}
	return l.ID
}

func (l *LandingPage) GetListID() *string {
	if l == nil {
		return nil
	}
	return l.ListID
}

func (l *LandingPage) GetName() *string {
	if l == nil {
		return nil
	}
	return l.Name
}

func (l *LandingPage) GetPublishedAt() *time.Time {
	if l == nil {
		return nil
	}
	return l.PublishedAt
}

func (l *LandingPage) GetStatus() *LandingPageStatus {
	if l == nil {
		return nil
	}
	return l.Status
}

func (l *LandingPage) GetStoreID() *string {
	if l == nil {
		return nil
	}
	return l.StoreID
}

func (l *LandingPage) GetTemplateID() *int {
	if l == nil {
		return nil
	}
	return l.TemplateID
}

func (l *LandingPage) GetTitle() *string {
	if l == nil {
		return nil
	}
	return l.Title
}

func (l *LandingPage) GetTracking() *LandingPageTracking {
	if l == nil {
		return nil
	}
	return l.Tracking
}

func (l *LandingPage) GetUnpublishedAt() *time.Time {
	if l == nil {
		return nil
	}
	return l.UnpublishedAt
}

func (l *LandingPage) GetUpdatedAt() *time.Time {
	if l == nil {
		return nil
	}
	return l.UpdatedAt
}

func (l *LandingPage) GetURL() *string {
	if l == nil {
		return nil
	}
	return l.URL
}

func (l *LandingPage) GetWebID() *int {
	if l == nil {
		return nil
	}
	return l.WebID
}

func (l *LandingPage) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *LandingPage) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *LandingPage) SetLinks(links []*LandingPageLinksItem) {
	l.Links = links
	l.require(landingPageFieldLinks)
}

// SetCreatedAt sets the CreatedAt field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *LandingPage) SetCreatedAt(createdAt *time.Time) {
	l.CreatedAt = createdAt
	l.require(landingPageFieldCreatedAt)
}

// SetCreatedBySource sets the CreatedBySource field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *LandingPage) SetCreatedBySource(createdBySource *string) {
	l.CreatedBySource = createdBySource
	l.require(landingPageFieldCreatedBySource)
}

// SetDescription sets the Description field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *LandingPage) SetDescription(description *string) {
	l.Description = description
	l.require(landingPageFieldDescription)
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *LandingPage) SetID(id *string) {
	l.ID = id
	l.require(landingPageFieldID)
}

// SetListID sets the ListID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *LandingPage) SetListID(listID *string) {
	l.ListID = listID
	l.require(landingPageFieldListID)
}

// SetName sets the Name field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *LandingPage) SetName(name *string) {
	l.Name = name
	l.require(landingPageFieldName)
}

// SetPublishedAt sets the PublishedAt field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *LandingPage) SetPublishedAt(publishedAt *time.Time) {
	l.PublishedAt = publishedAt
	l.require(landingPageFieldPublishedAt)
}

// SetStatus sets the Status field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *LandingPage) SetStatus(status *LandingPageStatus) {
	l.Status = status
	l.require(landingPageFieldStatus)
}

// SetStoreID sets the StoreID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *LandingPage) SetStoreID(storeID *string) {
	l.StoreID = storeID
	l.require(landingPageFieldStoreID)
}

// SetTemplateID sets the TemplateID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *LandingPage) SetTemplateID(templateID *int) {
	l.TemplateID = templateID
	l.require(landingPageFieldTemplateID)
}

// SetTitle sets the Title field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *LandingPage) SetTitle(title *string) {
	l.Title = title
	l.require(landingPageFieldTitle)
}

// SetTracking sets the Tracking field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *LandingPage) SetTracking(tracking *LandingPageTracking) {
	l.Tracking = tracking
	l.require(landingPageFieldTracking)
}

// SetUnpublishedAt sets the UnpublishedAt field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *LandingPage) SetUnpublishedAt(unpublishedAt *time.Time) {
	l.UnpublishedAt = unpublishedAt
	l.require(landingPageFieldUnpublishedAt)
}

// SetUpdatedAt sets the UpdatedAt field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *LandingPage) SetUpdatedAt(updatedAt *time.Time) {
	l.UpdatedAt = updatedAt
	l.require(landingPageFieldUpdatedAt)
}

// SetURL sets the URL field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *LandingPage) SetURL(url *string) {
	l.URL = url
	l.require(landingPageFieldURL)
}

// SetWebID sets the WebID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *LandingPage) SetWebID(webID *int) {
	l.WebID = webID
	l.require(landingPageFieldWebID)
}

func (l *LandingPage) UnmarshalJSON(data []byte) error {
	type embed LandingPage
	var unmarshaler = struct {
		embed
		CreatedAt     *internal.DateTime `json:"created_at,omitempty"`
		PublishedAt   *internal.DateTime `json:"published_at,omitempty"`
		UnpublishedAt *internal.DateTime `json:"unpublished_at,omitempty"`
		UpdatedAt     *internal.DateTime `json:"updated_at,omitempty"`
	}{
		embed: embed(*l),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*l = LandingPage(unmarshaler.embed)
	l.CreatedAt = unmarshaler.CreatedAt.TimePtr()
	l.PublishedAt = unmarshaler.PublishedAt.TimePtr()
	l.UnpublishedAt = unmarshaler.UnpublishedAt.TimePtr()
	l.UpdatedAt = unmarshaler.UpdatedAt.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *LandingPage) MarshalJSON() ([]byte, error) {
	type embed LandingPage
	var marshaler = struct {
		embed
		CreatedAt     *internal.DateTime `json:"created_at,omitempty"`
		PublishedAt   *internal.DateTime `json:"published_at,omitempty"`
		UnpublishedAt *internal.DateTime `json:"unpublished_at,omitempty"`
		UpdatedAt     *internal.DateTime `json:"updated_at,omitempty"`
	}{
		embed:         embed(*l),
		CreatedAt:     internal.NewOptionalDateTime(l.CreatedAt),
		PublishedAt:   internal.NewOptionalDateTime(l.PublishedAt),
		UnpublishedAt: internal.NewOptionalDateTime(l.UnpublishedAt),
		UpdatedAt:     internal.NewOptionalDateTime(l.UpdatedAt),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *LandingPage) String() string {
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
	landingPageLinksItemFieldHref         = big.NewInt(1 << 0)
	landingPageLinksItemFieldMethod       = big.NewInt(1 << 1)
	landingPageLinksItemFieldRel          = big.NewInt(1 << 2)
	landingPageLinksItemFieldSchema       = big.NewInt(1 << 3)
	landingPageLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type LandingPageLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *LandingPageLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (l *LandingPageLinksItem) GetHref() *string {
	if l == nil {
		return nil
	}
	return l.Href
}

func (l *LandingPageLinksItem) GetMethod() *LandingPageLinksItemMethod {
	if l == nil {
		return nil
	}
	return l.Method
}

func (l *LandingPageLinksItem) GetRel() *string {
	if l == nil {
		return nil
	}
	return l.Rel
}

func (l *LandingPageLinksItem) GetSchema() *string {
	if l == nil {
		return nil
	}
	return l.Schema
}

func (l *LandingPageLinksItem) GetTargetSchema() *string {
	if l == nil {
		return nil
	}
	return l.TargetSchema
}

func (l *LandingPageLinksItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *LandingPageLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *LandingPageLinksItem) SetHref(href *string) {
	l.Href = href
	l.require(landingPageLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *LandingPageLinksItem) SetMethod(method *LandingPageLinksItemMethod) {
	l.Method = method
	l.require(landingPageLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *LandingPageLinksItem) SetRel(rel *string) {
	l.Rel = rel
	l.require(landingPageLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *LandingPageLinksItem) SetSchema(schema *string) {
	l.Schema = schema
	l.require(landingPageLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *LandingPageLinksItem) SetTargetSchema(targetSchema *string) {
	l.TargetSchema = targetSchema
	l.require(landingPageLinksItemFieldTargetSchema)
}

func (l *LandingPageLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler LandingPageLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = LandingPageLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *LandingPageLinksItem) MarshalJSON() ([]byte, error) {
	type embed LandingPageLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *LandingPageLinksItem) String() string {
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
type LandingPageLinksItemMethod string

const (
	LandingPageLinksItemMethodGet     LandingPageLinksItemMethod = "GET"
	LandingPageLinksItemMethodPost    LandingPageLinksItemMethod = "POST"
	LandingPageLinksItemMethodPut     LandingPageLinksItemMethod = "PUT"
	LandingPageLinksItemMethodPatch   LandingPageLinksItemMethod = "PATCH"
	LandingPageLinksItemMethodDelete  LandingPageLinksItemMethod = "DELETE"
	LandingPageLinksItemMethodOptions LandingPageLinksItemMethod = "OPTIONS"
	LandingPageLinksItemMethodHead    LandingPageLinksItemMethod = "HEAD"
)

func NewLandingPageLinksItemMethodFromString(s string) (LandingPageLinksItemMethod, error) {
	switch s {
	case "GET":
		return LandingPageLinksItemMethodGet, nil
	case "POST":
		return LandingPageLinksItemMethodPost, nil
	case "PUT":
		return LandingPageLinksItemMethodPut, nil
	case "PATCH":
		return LandingPageLinksItemMethodPatch, nil
	case "DELETE":
		return LandingPageLinksItemMethodDelete, nil
	case "OPTIONS":
		return LandingPageLinksItemMethodOptions, nil
	case "HEAD":
		return LandingPageLinksItemMethodHead, nil
	}
	var t LandingPageLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l LandingPageLinksItemMethod) Ptr() *LandingPageLinksItemMethod {
	return &l
}

// The status of this landing page.
type LandingPageStatus string

const (
	LandingPageStatusPublished   LandingPageStatus = "published"
	LandingPageStatusUnpublished LandingPageStatus = "unpublished"
	LandingPageStatusDraft       LandingPageStatus = "draft"
)

func NewLandingPageStatusFromString(s string) (LandingPageStatus, error) {
	switch s {
	case "published":
		return LandingPageStatusPublished, nil
	case "unpublished":
		return LandingPageStatusUnpublished, nil
	case "draft":
		return LandingPageStatusDraft, nil
	}
	var t LandingPageStatus
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l LandingPageStatus) Ptr() *LandingPageStatus {
	return &l
}

var (
	landingPageTrackingFieldEnableRestrictedDataProcessing = big.NewInt(1 << 0)
	landingPageTrackingFieldTrackWithMailchimp             = big.NewInt(1 << 1)
)

// The tracking settings applied to this landing page.
type LandingPageTracking struct {
	// Google offers restricted data processing in connection with the California Consumer Privacy Act (CCPA) to restrict how Google uses certain identifiers and other data processed in the provision of its services. You can learn more about Google's restricted data processing within Google Ads [here](https://privacy.google.com/businesses/rdp/).
	EnableRestrictedDataProcessing *bool `json:"enable_restricted_data_processing,omitempty" url:"enable_restricted_data_processing,omitempty"`
	// Use cookies to track unique visitors and calculate overall conversion rate. Learn more [here](https://mailchimp.com/help/use-track-mailchimp/).
	TrackWithMailchimp *bool `json:"track_with_mailchimp,omitempty" url:"track_with_mailchimp,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *LandingPageTracking) GetEnableRestrictedDataProcessing() *bool {
	if l == nil {
		return nil
	}
	return l.EnableRestrictedDataProcessing
}

func (l *LandingPageTracking) GetTrackWithMailchimp() *bool {
	if l == nil {
		return nil
	}
	return l.TrackWithMailchimp
}

func (l *LandingPageTracking) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *LandingPageTracking) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetEnableRestrictedDataProcessing sets the EnableRestrictedDataProcessing field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *LandingPageTracking) SetEnableRestrictedDataProcessing(enableRestrictedDataProcessing *bool) {
	l.EnableRestrictedDataProcessing = enableRestrictedDataProcessing
	l.require(landingPageTrackingFieldEnableRestrictedDataProcessing)
}

// SetTrackWithMailchimp sets the TrackWithMailchimp field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *LandingPageTracking) SetTrackWithMailchimp(trackWithMailchimp *bool) {
	l.TrackWithMailchimp = trackWithMailchimp
	l.require(landingPageTrackingFieldTrackWithMailchimp)
}

func (l *LandingPageTracking) UnmarshalJSON(data []byte) error {
	type unmarshaler LandingPageTracking
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = LandingPageTracking(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *LandingPageTracking) MarshalJSON() ([]byte, error) {
	type embed LandingPageTracking
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *LandingPageTracking) String() string {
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
	createLandingPagesRequestTrackingFieldEnableRestrictedDataProcessing = big.NewInt(1 << 0)
	createLandingPagesRequestTrackingFieldTrackWithMailchimp             = big.NewInt(1 << 1)
)

// The tracking settings applied to this landing page.
type CreateLandingPagesRequestTracking struct {
	// Google offers restricted data processing in connection with the California Consumer Privacy Act (CCPA) to restrict how Google uses certain identifiers and other data processed in the provision of its services. You can learn more about Google's restricted data processing within Google Ads [here](https://privacy.google.com/businesses/rdp/).
	EnableRestrictedDataProcessing *bool `json:"enable_restricted_data_processing,omitempty" url:"enable_restricted_data_processing,omitempty"`
	// Use cookies to track unique visitors and calculate overall conversion rate. Learn more [here](https://mailchimp.com/help/use-track-mailchimp/).
	TrackWithMailchimp *bool `json:"track_with_mailchimp,omitempty" url:"track_with_mailchimp,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CreateLandingPagesRequestTracking) GetEnableRestrictedDataProcessing() *bool {
	if c == nil {
		return nil
	}
	return c.EnableRestrictedDataProcessing
}

func (c *CreateLandingPagesRequestTracking) GetTrackWithMailchimp() *bool {
	if c == nil {
		return nil
	}
	return c.TrackWithMailchimp
}

func (c *CreateLandingPagesRequestTracking) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CreateLandingPagesRequestTracking) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetEnableRestrictedDataProcessing sets the EnableRestrictedDataProcessing field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateLandingPagesRequestTracking) SetEnableRestrictedDataProcessing(enableRestrictedDataProcessing *bool) {
	c.EnableRestrictedDataProcessing = enableRestrictedDataProcessing
	c.require(createLandingPagesRequestTrackingFieldEnableRestrictedDataProcessing)
}

// SetTrackWithMailchimp sets the TrackWithMailchimp field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateLandingPagesRequestTracking) SetTrackWithMailchimp(trackWithMailchimp *bool) {
	c.TrackWithMailchimp = trackWithMailchimp
	c.require(createLandingPagesRequestTrackingFieldTrackWithMailchimp)
}

func (c *CreateLandingPagesRequestTracking) UnmarshalJSON(data []byte) error {
	type unmarshaler CreateLandingPagesRequestTracking
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CreateLandingPagesRequestTracking(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CreateLandingPagesRequestTracking) MarshalJSON() ([]byte, error) {
	type embed CreateLandingPagesRequestTracking
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CreateLandingPagesRequestTracking) String() string {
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

// The type of template the landing page has.
type CreateLandingPagesRequestType string

const (
	CreateLandingPagesRequestTypeSignup  CreateLandingPagesRequestType = "signup"
	CreateLandingPagesRequestTypeProduct CreateLandingPagesRequestType = "product"
)

func NewCreateLandingPagesRequestTypeFromString(s string) (CreateLandingPagesRequestType, error) {
	switch s {
	case "signup":
		return CreateLandingPagesRequestTypeSignup, nil
	case "product":
		return CreateLandingPagesRequestTypeProduct, nil
	}
	var t CreateLandingPagesRequestType
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (c CreateLandingPagesRequestType) Ptr() *CreateLandingPagesRequestType {
	return &c
}

var (
	listContentLandingPagesResponseFieldLinks = big.NewInt(1 << 0)
	listContentLandingPagesResponseFieldHTML  = big.NewInt(1 << 1)
	listContentLandingPagesResponseFieldJSON  = big.NewInt(1 << 2)
)

// The HTML content for a landing page.
type ListContentLandingPagesResponse struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*ListContentLandingPagesResponseLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// The raw HTML for the landing page.
	HTML *string `json:"html,omitempty" url:"html,omitempty"`
	// The JSON Structure for the landing page
	JSON *string `json:"json,omitempty" url:"json,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListContentLandingPagesResponse) GetLinks() []*ListContentLandingPagesResponseLinksItem {
	if l == nil {
		return nil
	}
	return l.Links
}

func (l *ListContentLandingPagesResponse) GetHTML() *string {
	if l == nil {
		return nil
	}
	return l.HTML
}

func (l *ListContentLandingPagesResponse) GetJSON() *string {
	if l == nil {
		return nil
	}
	return l.JSON
}

func (l *ListContentLandingPagesResponse) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListContentLandingPagesResponse) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListContentLandingPagesResponse) SetLinks(links []*ListContentLandingPagesResponseLinksItem) {
	l.Links = links
	l.require(listContentLandingPagesResponseFieldLinks)
}

// SetHTML sets the HTML field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListContentLandingPagesResponse) SetHTML(html *string) {
	l.HTML = html
	l.require(listContentLandingPagesResponseFieldHTML)
}

// SetJSON sets the JSON field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListContentLandingPagesResponse) SetJSON(json *string) {
	l.JSON = json
	l.require(listContentLandingPagesResponseFieldJSON)
}

func (l *ListContentLandingPagesResponse) UnmarshalJSON(data []byte) error {
	type unmarshaler ListContentLandingPagesResponse
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListContentLandingPagesResponse(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListContentLandingPagesResponse) MarshalJSON() ([]byte, error) {
	type embed ListContentLandingPagesResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListContentLandingPagesResponse) String() string {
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
	listContentLandingPagesResponseLinksItemFieldHref         = big.NewInt(1 << 0)
	listContentLandingPagesResponseLinksItemFieldMethod       = big.NewInt(1 << 1)
	listContentLandingPagesResponseLinksItemFieldRel          = big.NewInt(1 << 2)
	listContentLandingPagesResponseLinksItemFieldSchema       = big.NewInt(1 << 3)
	listContentLandingPagesResponseLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type ListContentLandingPagesResponseLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *ListContentLandingPagesResponseLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (l *ListContentLandingPagesResponseLinksItem) GetHref() *string {
	if l == nil {
		return nil
	}
	return l.Href
}

func (l *ListContentLandingPagesResponseLinksItem) GetMethod() *ListContentLandingPagesResponseLinksItemMethod {
	if l == nil {
		return nil
	}
	return l.Method
}

func (l *ListContentLandingPagesResponseLinksItem) GetRel() *string {
	if l == nil {
		return nil
	}
	return l.Rel
}

func (l *ListContentLandingPagesResponseLinksItem) GetSchema() *string {
	if l == nil {
		return nil
	}
	return l.Schema
}

func (l *ListContentLandingPagesResponseLinksItem) GetTargetSchema() *string {
	if l == nil {
		return nil
	}
	return l.TargetSchema
}

func (l *ListContentLandingPagesResponseLinksItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListContentLandingPagesResponseLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListContentLandingPagesResponseLinksItem) SetHref(href *string) {
	l.Href = href
	l.require(listContentLandingPagesResponseLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListContentLandingPagesResponseLinksItem) SetMethod(method *ListContentLandingPagesResponseLinksItemMethod) {
	l.Method = method
	l.require(listContentLandingPagesResponseLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListContentLandingPagesResponseLinksItem) SetRel(rel *string) {
	l.Rel = rel
	l.require(listContentLandingPagesResponseLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListContentLandingPagesResponseLinksItem) SetSchema(schema *string) {
	l.Schema = schema
	l.require(listContentLandingPagesResponseLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListContentLandingPagesResponseLinksItem) SetTargetSchema(targetSchema *string) {
	l.TargetSchema = targetSchema
	l.require(listContentLandingPagesResponseLinksItemFieldTargetSchema)
}

func (l *ListContentLandingPagesResponseLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListContentLandingPagesResponseLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListContentLandingPagesResponseLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListContentLandingPagesResponseLinksItem) MarshalJSON() ([]byte, error) {
	type embed ListContentLandingPagesResponseLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListContentLandingPagesResponseLinksItem) String() string {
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
type ListContentLandingPagesResponseLinksItemMethod string

const (
	ListContentLandingPagesResponseLinksItemMethodGet     ListContentLandingPagesResponseLinksItemMethod = "GET"
	ListContentLandingPagesResponseLinksItemMethodPost    ListContentLandingPagesResponseLinksItemMethod = "POST"
	ListContentLandingPagesResponseLinksItemMethodPut     ListContentLandingPagesResponseLinksItemMethod = "PUT"
	ListContentLandingPagesResponseLinksItemMethodPatch   ListContentLandingPagesResponseLinksItemMethod = "PATCH"
	ListContentLandingPagesResponseLinksItemMethodDelete  ListContentLandingPagesResponseLinksItemMethod = "DELETE"
	ListContentLandingPagesResponseLinksItemMethodOptions ListContentLandingPagesResponseLinksItemMethod = "OPTIONS"
	ListContentLandingPagesResponseLinksItemMethodHead    ListContentLandingPagesResponseLinksItemMethod = "HEAD"
)

func NewListContentLandingPagesResponseLinksItemMethodFromString(s string) (ListContentLandingPagesResponseLinksItemMethod, error) {
	switch s {
	case "GET":
		return ListContentLandingPagesResponseLinksItemMethodGet, nil
	case "POST":
		return ListContentLandingPagesResponseLinksItemMethodPost, nil
	case "PUT":
		return ListContentLandingPagesResponseLinksItemMethodPut, nil
	case "PATCH":
		return ListContentLandingPagesResponseLinksItemMethodPatch, nil
	case "DELETE":
		return ListContentLandingPagesResponseLinksItemMethodDelete, nil
	case "OPTIONS":
		return ListContentLandingPagesResponseLinksItemMethodOptions, nil
	case "HEAD":
		return ListContentLandingPagesResponseLinksItemMethodHead, nil
	}
	var t ListContentLandingPagesResponseLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListContentLandingPagesResponseLinksItemMethod) Ptr() *ListContentLandingPagesResponseLinksItemMethod {
	return &l
}

type ListLandingPagesRequestSortDir string

const (
	ListLandingPagesRequestSortDirAsc  ListLandingPagesRequestSortDir = "ASC"
	ListLandingPagesRequestSortDirDesc ListLandingPagesRequestSortDir = "DESC"
)

func NewListLandingPagesRequestSortDirFromString(s string) (ListLandingPagesRequestSortDir, error) {
	switch s {
	case "ASC":
		return ListLandingPagesRequestSortDirAsc, nil
	case "DESC":
		return ListLandingPagesRequestSortDirDesc, nil
	}
	var t ListLandingPagesRequestSortDir
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListLandingPagesRequestSortDir) Ptr() *ListLandingPagesRequestSortDir {
	return &l
}

type ListLandingPagesRequestSortField string

const (
	ListLandingPagesRequestSortFieldCreatedAt ListLandingPagesRequestSortField = "created_at"
	ListLandingPagesRequestSortFieldUpdatedAt ListLandingPagesRequestSortField = "updated_at"
)

func NewListLandingPagesRequestSortFieldFromString(s string) (ListLandingPagesRequestSortField, error) {
	switch s {
	case "created_at":
		return ListLandingPagesRequestSortFieldCreatedAt, nil
	case "updated_at":
		return ListLandingPagesRequestSortFieldUpdatedAt, nil
	}
	var t ListLandingPagesRequestSortField
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListLandingPagesRequestSortField) Ptr() *ListLandingPagesRequestSortField {
	return &l
}

var (
	listLandingPagesResponseFieldLinks        = big.NewInt(1 << 0)
	listLandingPagesResponseFieldLandingPages = big.NewInt(1 << 1)
	listLandingPagesResponseFieldTotalItems   = big.NewInt(1 << 2)
)

// A collection of landing pages.
type ListLandingPagesResponse struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*ListLandingPagesResponseLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// The landing pages on the account
	LandingPages []*LandingPage `json:"landing_pages,omitempty" url:"landing_pages,omitempty"`
	// The total number of items matching the query regardless of pagination.
	TotalItems *int `json:"total_items,omitempty" url:"total_items,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListLandingPagesResponse) GetLinks() []*ListLandingPagesResponseLinksItem {
	if l == nil {
		return nil
	}
	return l.Links
}

func (l *ListLandingPagesResponse) GetLandingPages() []*LandingPage {
	if l == nil {
		return nil
	}
	return l.LandingPages
}

func (l *ListLandingPagesResponse) GetTotalItems() *int {
	if l == nil {
		return nil
	}
	return l.TotalItems
}

func (l *ListLandingPagesResponse) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListLandingPagesResponse) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListLandingPagesResponse) SetLinks(links []*ListLandingPagesResponseLinksItem) {
	l.Links = links
	l.require(listLandingPagesResponseFieldLinks)
}

// SetLandingPages sets the LandingPages field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListLandingPagesResponse) SetLandingPages(landingPages []*LandingPage) {
	l.LandingPages = landingPages
	l.require(listLandingPagesResponseFieldLandingPages)
}

// SetTotalItems sets the TotalItems field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListLandingPagesResponse) SetTotalItems(totalItems *int) {
	l.TotalItems = totalItems
	l.require(listLandingPagesResponseFieldTotalItems)
}

func (l *ListLandingPagesResponse) UnmarshalJSON(data []byte) error {
	type unmarshaler ListLandingPagesResponse
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListLandingPagesResponse(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListLandingPagesResponse) MarshalJSON() ([]byte, error) {
	type embed ListLandingPagesResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListLandingPagesResponse) String() string {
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
	listLandingPagesResponseLinksItemFieldHref         = big.NewInt(1 << 0)
	listLandingPagesResponseLinksItemFieldMethod       = big.NewInt(1 << 1)
	listLandingPagesResponseLinksItemFieldRel          = big.NewInt(1 << 2)
	listLandingPagesResponseLinksItemFieldSchema       = big.NewInt(1 << 3)
	listLandingPagesResponseLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type ListLandingPagesResponseLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *ListLandingPagesResponseLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (l *ListLandingPagesResponseLinksItem) GetHref() *string {
	if l == nil {
		return nil
	}
	return l.Href
}

func (l *ListLandingPagesResponseLinksItem) GetMethod() *ListLandingPagesResponseLinksItemMethod {
	if l == nil {
		return nil
	}
	return l.Method
}

func (l *ListLandingPagesResponseLinksItem) GetRel() *string {
	if l == nil {
		return nil
	}
	return l.Rel
}

func (l *ListLandingPagesResponseLinksItem) GetSchema() *string {
	if l == nil {
		return nil
	}
	return l.Schema
}

func (l *ListLandingPagesResponseLinksItem) GetTargetSchema() *string {
	if l == nil {
		return nil
	}
	return l.TargetSchema
}

func (l *ListLandingPagesResponseLinksItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListLandingPagesResponseLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListLandingPagesResponseLinksItem) SetHref(href *string) {
	l.Href = href
	l.require(listLandingPagesResponseLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListLandingPagesResponseLinksItem) SetMethod(method *ListLandingPagesResponseLinksItemMethod) {
	l.Method = method
	l.require(listLandingPagesResponseLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListLandingPagesResponseLinksItem) SetRel(rel *string) {
	l.Rel = rel
	l.require(listLandingPagesResponseLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListLandingPagesResponseLinksItem) SetSchema(schema *string) {
	l.Schema = schema
	l.require(listLandingPagesResponseLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListLandingPagesResponseLinksItem) SetTargetSchema(targetSchema *string) {
	l.TargetSchema = targetSchema
	l.require(listLandingPagesResponseLinksItemFieldTargetSchema)
}

func (l *ListLandingPagesResponseLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListLandingPagesResponseLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListLandingPagesResponseLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListLandingPagesResponseLinksItem) MarshalJSON() ([]byte, error) {
	type embed ListLandingPagesResponseLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListLandingPagesResponseLinksItem) String() string {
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
type ListLandingPagesResponseLinksItemMethod string

const (
	ListLandingPagesResponseLinksItemMethodGet     ListLandingPagesResponseLinksItemMethod = "GET"
	ListLandingPagesResponseLinksItemMethodPost    ListLandingPagesResponseLinksItemMethod = "POST"
	ListLandingPagesResponseLinksItemMethodPut     ListLandingPagesResponseLinksItemMethod = "PUT"
	ListLandingPagesResponseLinksItemMethodPatch   ListLandingPagesResponseLinksItemMethod = "PATCH"
	ListLandingPagesResponseLinksItemMethodDelete  ListLandingPagesResponseLinksItemMethod = "DELETE"
	ListLandingPagesResponseLinksItemMethodOptions ListLandingPagesResponseLinksItemMethod = "OPTIONS"
	ListLandingPagesResponseLinksItemMethodHead    ListLandingPagesResponseLinksItemMethod = "HEAD"
)

func NewListLandingPagesResponseLinksItemMethodFromString(s string) (ListLandingPagesResponseLinksItemMethod, error) {
	switch s {
	case "GET":
		return ListLandingPagesResponseLinksItemMethodGet, nil
	case "POST":
		return ListLandingPagesResponseLinksItemMethodPost, nil
	case "PUT":
		return ListLandingPagesResponseLinksItemMethodPut, nil
	case "PATCH":
		return ListLandingPagesResponseLinksItemMethodPatch, nil
	case "DELETE":
		return ListLandingPagesResponseLinksItemMethodDelete, nil
	case "OPTIONS":
		return ListLandingPagesResponseLinksItemMethodOptions, nil
	case "HEAD":
		return ListLandingPagesResponseLinksItemMethodHead, nil
	}
	var t ListLandingPagesResponseLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListLandingPagesResponseLinksItemMethod) Ptr() *ListLandingPagesResponseLinksItemMethod {
	return &l
}

var (
	updateLandingPagesRequestTrackingFieldEnableRestrictedDataProcessing = big.NewInt(1 << 0)
	updateLandingPagesRequestTrackingFieldTrackWithMailchimp             = big.NewInt(1 << 1)
)

// The tracking settings applied to this landing page.
type UpdateLandingPagesRequestTracking struct {
	// Google offers restricted data processing in connection with the California Consumer Privacy Act (CCPA) to restrict how Google uses certain identifiers and other data processed in the provision of its services. You can learn more about Google's restricted data processing within Google Ads [here](https://privacy.google.com/businesses/rdp/).
	EnableRestrictedDataProcessing *bool `json:"enable_restricted_data_processing,omitempty" url:"enable_restricted_data_processing,omitempty"`
	// Use cookies to track unique visitors and calculate overall conversion rate. Learn more [here](https://mailchimp.com/help/use-track-mailchimp/).
	TrackWithMailchimp *bool `json:"track_with_mailchimp,omitempty" url:"track_with_mailchimp,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (u *UpdateLandingPagesRequestTracking) GetEnableRestrictedDataProcessing() *bool {
	if u == nil {
		return nil
	}
	return u.EnableRestrictedDataProcessing
}

func (u *UpdateLandingPagesRequestTracking) GetTrackWithMailchimp() *bool {
	if u == nil {
		return nil
	}
	return u.TrackWithMailchimp
}

func (u *UpdateLandingPagesRequestTracking) GetExtraProperties() map[string]interface{} {
	if u == nil {
		return nil
	}
	return u.extraProperties
}

func (u *UpdateLandingPagesRequestTracking) require(field *big.Int) {
	next := new(big.Int)
	if u.explicitFields != nil {
		next.Set(u.explicitFields)
	}
	next.Or(next, field)
	u.explicitFields = next
}

// SetEnableRestrictedDataProcessing sets the EnableRestrictedDataProcessing field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateLandingPagesRequestTracking) SetEnableRestrictedDataProcessing(enableRestrictedDataProcessing *bool) {
	u.EnableRestrictedDataProcessing = enableRestrictedDataProcessing
	u.require(updateLandingPagesRequestTrackingFieldEnableRestrictedDataProcessing)
}

// SetTrackWithMailchimp sets the TrackWithMailchimp field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateLandingPagesRequestTracking) SetTrackWithMailchimp(trackWithMailchimp *bool) {
	u.TrackWithMailchimp = trackWithMailchimp
	u.require(updateLandingPagesRequestTrackingFieldTrackWithMailchimp)
}

func (u *UpdateLandingPagesRequestTracking) UnmarshalJSON(data []byte) error {
	type unmarshaler UpdateLandingPagesRequestTracking
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*u = UpdateLandingPagesRequestTracking(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *u)
	if err != nil {
		return err
	}
	u.extraProperties = extraProperties
	u.rawJSON = json.RawMessage(data)
	return nil
}

func (u *UpdateLandingPagesRequestTracking) MarshalJSON() ([]byte, error) {
	type embed UpdateLandingPagesRequestTracking
	var marshaler = struct {
		embed
	}{
		embed: embed(*u),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, u.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (u *UpdateLandingPagesRequestTracking) String() string {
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
	updateLandingPagesRequestFieldPageID      = big.NewInt(1 << 0)
	updateLandingPagesRequestFieldDescription = big.NewInt(1 << 1)
	updateLandingPagesRequestFieldListID      = big.NewInt(1 << 2)
	updateLandingPagesRequestFieldName        = big.NewInt(1 << 3)
	updateLandingPagesRequestFieldStoreID     = big.NewInt(1 << 4)
	updateLandingPagesRequestFieldTitle       = big.NewInt(1 << 5)
	updateLandingPagesRequestFieldTracking    = big.NewInt(1 << 6)
)

type UpdateLandingPagesRequest struct {
	// The unique id for the page.
	PageID string `json:"-" url:"-"`
	// The description of this landing page.
	Description *string `json:"description,omitempty" url:"-"`
	// The list's ID associated with this landing page.
	ListID *string `json:"list_id,omitempty" url:"-"`
	// The name of this landing page.
	Name *string `json:"name,omitempty" url:"-"`
	// The ID of the store associated with this landing page.
	StoreID *string `json:"store_id,omitempty" url:"-"`
	// The title of this landing page seen in the browser's title bar.
	Title *string `json:"title,omitempty" url:"-"`
	// The tracking settings applied to this landing page.
	Tracking *UpdateLandingPagesRequestTracking `json:"tracking,omitempty" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (u *UpdateLandingPagesRequest) require(field *big.Int) {
	next := new(big.Int)
	if u.explicitFields != nil {
		next.Set(u.explicitFields)
	}
	next.Or(next, field)
	u.explicitFields = next
}

// SetPageID sets the PageID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateLandingPagesRequest) SetPageID(pageID string) {
	u.PageID = pageID
	u.require(updateLandingPagesRequestFieldPageID)
}

// SetDescription sets the Description field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateLandingPagesRequest) SetDescription(description *string) {
	u.Description = description
	u.require(updateLandingPagesRequestFieldDescription)
}

// SetListID sets the ListID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateLandingPagesRequest) SetListID(listID *string) {
	u.ListID = listID
	u.require(updateLandingPagesRequestFieldListID)
}

// SetName sets the Name field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateLandingPagesRequest) SetName(name *string) {
	u.Name = name
	u.require(updateLandingPagesRequestFieldName)
}

// SetStoreID sets the StoreID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateLandingPagesRequest) SetStoreID(storeID *string) {
	u.StoreID = storeID
	u.require(updateLandingPagesRequestFieldStoreID)
}

// SetTitle sets the Title field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateLandingPagesRequest) SetTitle(title *string) {
	u.Title = title
	u.require(updateLandingPagesRequestFieldTitle)
}

// SetTracking sets the Tracking field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateLandingPagesRequest) SetTracking(tracking *UpdateLandingPagesRequestTracking) {
	u.Tracking = tracking
	u.require(updateLandingPagesRequestFieldTracking)
}

func (u *UpdateLandingPagesRequest) UnmarshalJSON(data []byte) error {
	type unmarshaler UpdateLandingPagesRequest
	var body unmarshaler
	if err := json.Unmarshal(data, &body); err != nil {
		return err
	}
	*u = UpdateLandingPagesRequest(body)
	return nil
}

func (u *UpdateLandingPagesRequest) MarshalJSON() ([]byte, error) {
	type embed UpdateLandingPagesRequest
	var marshaler = struct {
		embed
	}{
		embed: embed(*u),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, u.explicitFields)
	return json.Marshal(explicitMarshaler)
}
