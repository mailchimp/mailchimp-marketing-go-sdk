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
	createTemplatesRequestFieldFolderID = big.NewInt(1 << 0)
	createTemplatesRequestFieldHTML     = big.NewInt(1 << 1)
	createTemplatesRequestFieldName     = big.NewInt(1 << 2)
)

type CreateTemplatesRequest struct {
	// The id of the folder the template is currently in.
	FolderID *string `json:"folder_id,omitempty" url:"-"`
	// The raw HTML for the template. We  support the Mailchimp [Template Language](https://mailchimp.com/help/getting-started-with-mailchimps-template-language/) in any HTML code passed via the API.
	HTML string `json:"html" url:"-"`
	// The name of the template.
	Name string `json:"name" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (c *CreateTemplatesRequest) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetFolderID sets the FolderID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateTemplatesRequest) SetFolderID(folderID *string) {
	c.FolderID = folderID
	c.require(createTemplatesRequestFieldFolderID)
}

// SetHTML sets the HTML field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateTemplatesRequest) SetHTML(html string) {
	c.HTML = html
	c.require(createTemplatesRequestFieldHTML)
}

// SetName sets the Name field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateTemplatesRequest) SetName(name string) {
	c.Name = name
	c.require(createTemplatesRequestFieldName)
}

func (c *CreateTemplatesRequest) UnmarshalJSON(data []byte) error {
	type unmarshaler CreateTemplatesRequest
	var body unmarshaler
	if err := json.Unmarshal(data, &body); err != nil {
		return err
	}
	*c = CreateTemplatesRequest(body)
	return nil
}

func (c *CreateTemplatesRequest) MarshalJSON() ([]byte, error) {
	type embed CreateTemplatesRequest
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

var (
	deleteTemplatesRequestFieldTemplateID = big.NewInt(1 << 0)
)

type DeleteTemplatesRequest struct {
	// The unique id for the template.
	TemplateID string `json:"-" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (d *DeleteTemplatesRequest) require(field *big.Int) {
	next := new(big.Int)
	if d.explicitFields != nil {
		next.Set(d.explicitFields)
	}
	next.Or(next, field)
	d.explicitFields = next
}

// SetTemplateID sets the TemplateID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (d *DeleteTemplatesRequest) SetTemplateID(templateID string) {
	d.TemplateID = templateID
	d.require(deleteTemplatesRequestFieldTemplateID)
}

var (
	getTemplatesRequestFieldTemplateID    = big.NewInt(1 << 0)
	getTemplatesRequestFieldFields        = big.NewInt(1 << 1)
	getTemplatesRequestFieldExcludeFields = big.NewInt(1 << 2)
)

type GetTemplatesRequest struct {
	// The unique id for the template.
	TemplateID string `json:"-" url:"-"`
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (g *GetTemplatesRequest) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetTemplateID sets the TemplateID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetTemplatesRequest) SetTemplateID(templateID string) {
	g.TemplateID = templateID
	g.require(getTemplatesRequestFieldTemplateID)
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetTemplatesRequest) SetFields(fields []*string) {
	g.Fields = fields
	g.require(getTemplatesRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetTemplatesRequest) SetExcludeFields(excludeFields []*string) {
	g.ExcludeFields = excludeFields
	g.require(getTemplatesRequestFieldExcludeFields)
}

var (
	listTemplatesRequestFieldFields            = big.NewInt(1 << 0)
	listTemplatesRequestFieldExcludeFields     = big.NewInt(1 << 1)
	listTemplatesRequestFieldCount             = big.NewInt(1 << 2)
	listTemplatesRequestFieldOffset            = big.NewInt(1 << 3)
	listTemplatesRequestFieldCreatedBy         = big.NewInt(1 << 4)
	listTemplatesRequestFieldSinceDateCreated  = big.NewInt(1 << 5)
	listTemplatesRequestFieldBeforeDateCreated = big.NewInt(1 << 6)
	listTemplatesRequestFieldType              = big.NewInt(1 << 7)
	listTemplatesRequestFieldCategory          = big.NewInt(1 << 8)
	listTemplatesRequestFieldFolderID          = big.NewInt(1 << 9)
	listTemplatesRequestFieldSortField         = big.NewInt(1 << 10)
	listTemplatesRequestFieldContentType       = big.NewInt(1 << 11)
	listTemplatesRequestFieldSortDir           = big.NewInt(1 << 12)
)

type ListTemplatesRequest struct {
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`
	// The number of records to return. Default value is 10. Maximum value is 1000
	Count *int `json:"-" url:"count,omitempty"`
	// Used for [pagination](https://mailchimp.com/developer/marketing/docs/methods-parameters/#pagination), this is the number of records from a collection to skip. Default value is 0.
	Offset *int `json:"-" url:"offset,omitempty"`
	// The Mailchimp account user who created the template.
	CreatedBy *string `json:"-" url:"created_by,omitempty"`
	// Restrict the response to templates created after the set date. Uses ISO 8601 time format: 2015-10-21T15:41:36+00:00.
	SinceDateCreated *string `json:"-" url:"since_date_created,omitempty"`
	// Restrict the response to templates created before the set date. Uses ISO 8601 time format: 2015-10-21T15:41:36+00:00.
	BeforeDateCreated *string `json:"-" url:"before_date_created,omitempty"`
	// Limit results based on template type.
	Type *string `json:"-" url:"type,omitempty"`
	// Limit results based on category.
	Category *string `json:"-" url:"category,omitempty"`
	// The unique folder id.
	FolderID *string `json:"-" url:"folder_id,omitempty"`
	// Returns user templates sorted by the specified field.
	SortField *ListTemplatesRequestSortField `json:"-" url:"sort_field,omitempty"`
	// Limit results based on how the template's content is put together. Only templates of type `user` can be filtered by `content_type`. If you want to retrieve saved templates created with the legacy email editor, then filter `content_type` to `template`. If you'd rather pull your saved templates for the new editor, filter to `multichannel`. For code your own templates, filter to `html`.
	ContentType *ListTemplatesRequestContentType `json:"-" url:"content_type,omitempty"`
	// Determines the order direction for sorted results.
	SortDir *ListTemplatesRequestSortDir `json:"-" url:"sort_dir,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (l *ListTemplatesRequest) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTemplatesRequest) SetFields(fields []*string) {
	l.Fields = fields
	l.require(listTemplatesRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTemplatesRequest) SetExcludeFields(excludeFields []*string) {
	l.ExcludeFields = excludeFields
	l.require(listTemplatesRequestFieldExcludeFields)
}

// SetCount sets the Count field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTemplatesRequest) SetCount(count *int) {
	l.Count = count
	l.require(listTemplatesRequestFieldCount)
}

// SetOffset sets the Offset field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTemplatesRequest) SetOffset(offset *int) {
	l.Offset = offset
	l.require(listTemplatesRequestFieldOffset)
}

// SetCreatedBy sets the CreatedBy field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTemplatesRequest) SetCreatedBy(createdBy *string) {
	l.CreatedBy = createdBy
	l.require(listTemplatesRequestFieldCreatedBy)
}

// SetSinceDateCreated sets the SinceDateCreated field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTemplatesRequest) SetSinceDateCreated(sinceDateCreated *string) {
	l.SinceDateCreated = sinceDateCreated
	l.require(listTemplatesRequestFieldSinceDateCreated)
}

// SetBeforeDateCreated sets the BeforeDateCreated field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTemplatesRequest) SetBeforeDateCreated(beforeDateCreated *string) {
	l.BeforeDateCreated = beforeDateCreated
	l.require(listTemplatesRequestFieldBeforeDateCreated)
}

// SetType sets the Type field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTemplatesRequest) SetType(type_ *string) {
	l.Type = type_
	l.require(listTemplatesRequestFieldType)
}

// SetCategory sets the Category field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTemplatesRequest) SetCategory(category *string) {
	l.Category = category
	l.require(listTemplatesRequestFieldCategory)
}

// SetFolderID sets the FolderID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTemplatesRequest) SetFolderID(folderID *string) {
	l.FolderID = folderID
	l.require(listTemplatesRequestFieldFolderID)
}

// SetSortField sets the SortField field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTemplatesRequest) SetSortField(sortField *ListTemplatesRequestSortField) {
	l.SortField = sortField
	l.require(listTemplatesRequestFieldSortField)
}

// SetContentType sets the ContentType field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTemplatesRequest) SetContentType(contentType *ListTemplatesRequestContentType) {
	l.ContentType = contentType
	l.require(listTemplatesRequestFieldContentType)
}

// SetSortDir sets the SortDir field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTemplatesRequest) SetSortDir(sortDir *ListTemplatesRequestSortDir) {
	l.SortDir = sortDir
	l.require(listTemplatesRequestFieldSortDir)
}

var (
	listDefaultContentTemplatesRequestFieldTemplateID    = big.NewInt(1 << 0)
	listDefaultContentTemplatesRequestFieldFields        = big.NewInt(1 << 1)
	listDefaultContentTemplatesRequestFieldExcludeFields = big.NewInt(1 << 2)
)

type ListDefaultContentTemplatesRequest struct {
	// The unique id for the template.
	TemplateID string `json:"-" url:"-"`
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (l *ListDefaultContentTemplatesRequest) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetTemplateID sets the TemplateID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListDefaultContentTemplatesRequest) SetTemplateID(templateID string) {
	l.TemplateID = templateID
	l.require(listDefaultContentTemplatesRequestFieldTemplateID)
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListDefaultContentTemplatesRequest) SetFields(fields []*string) {
	l.Fields = fields
	l.require(listDefaultContentTemplatesRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListDefaultContentTemplatesRequest) SetExcludeFields(excludeFields []*string) {
	l.ExcludeFields = excludeFields
	l.require(listDefaultContentTemplatesRequestFieldExcludeFields)
}

var (
	templateInstanceFieldLinks       = big.NewInt(1 << 0)
	templateInstanceFieldActive      = big.NewInt(1 << 1)
	templateInstanceFieldCategory    = big.NewInt(1 << 2)
	templateInstanceFieldContentType = big.NewInt(1 << 3)
	templateInstanceFieldCreatedBy   = big.NewInt(1 << 4)
	templateInstanceFieldDateCreated = big.NewInt(1 << 5)
	templateInstanceFieldDateEdited  = big.NewInt(1 << 6)
	templateInstanceFieldDragAndDrop = big.NewInt(1 << 7)
	templateInstanceFieldEditedBy    = big.NewInt(1 << 8)
	templateInstanceFieldFolderID    = big.NewInt(1 << 9)
	templateInstanceFieldID          = big.NewInt(1 << 10)
	templateInstanceFieldName        = big.NewInt(1 << 11)
	templateInstanceFieldResponsive  = big.NewInt(1 << 12)
	templateInstanceFieldShareURL    = big.NewInt(1 << 13)
	templateInstanceFieldThumbnail   = big.NewInt(1 << 14)
	templateInstanceFieldType        = big.NewInt(1 << 15)
)

// Information about a specific template.
type TemplateInstance struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*TemplateInstanceLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// User templates are not 'deleted,' but rather marked as 'inactive.' Returns whether the template is still active.
	Active *bool `json:"active,omitempty" url:"active,omitempty"`
	// If available, the category the template is listed in.
	Category *string `json:"category,omitempty" url:"category,omitempty"`
	// How the template's content is put together.
	ContentType *TemplateInstanceContentType `json:"content_type,omitempty" url:"content_type,omitempty"`
	// The login name for template's creator.
	CreatedBy *string `json:"created_by,omitempty" url:"created_by,omitempty"`
	// The date and time the template was created in ISO 8601 format.
	DateCreated *time.Time `json:"date_created,omitempty" url:"date_created,omitempty"`
	// The date and time the template was edited in ISO 8601 format.
	DateEdited *time.Time `json:"date_edited,omitempty" url:"date_edited,omitempty"`
	// Whether the template uses the drag and drop editor.
	DragAndDrop *bool `json:"drag_and_drop,omitempty" url:"drag_and_drop,omitempty"`
	// The login name who last edited the template.
	EditedBy *string `json:"edited_by,omitempty" url:"edited_by,omitempty"`
	// The id of the folder the template is currently in.
	FolderID *string `json:"folder_id,omitempty" url:"folder_id,omitempty"`
	// The individual id for the template.
	ID *int `json:"id,omitempty" url:"id,omitempty"`
	// The name of the template.
	Name *string `json:"name,omitempty" url:"name,omitempty"`
	// Whether the template contains media queries to make it responsive.
	Responsive *bool `json:"responsive,omitempty" url:"responsive,omitempty"`
	// The URL used for [template sharing](https://mailchimp.com/help/share-a-template/).
	ShareURL *string `json:"share_url,omitempty" url:"share_url,omitempty"`
	// If available, the URL for a thumbnail of the template.
	Thumbnail *string `json:"thumbnail,omitempty" url:"thumbnail,omitempty"`
	// The type of template (user, base, or gallery).
	Type *string `json:"type,omitempty" url:"type,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (t *TemplateInstance) GetLinks() []*TemplateInstanceLinksItem {
	if t == nil {
		return nil
	}
	return t.Links
}

func (t *TemplateInstance) GetActive() *bool {
	if t == nil {
		return nil
	}
	return t.Active
}

func (t *TemplateInstance) GetCategory() *string {
	if t == nil {
		return nil
	}
	return t.Category
}

func (t *TemplateInstance) GetContentType() *TemplateInstanceContentType {
	if t == nil {
		return nil
	}
	return t.ContentType
}

func (t *TemplateInstance) GetCreatedBy() *string {
	if t == nil {
		return nil
	}
	return t.CreatedBy
}

func (t *TemplateInstance) GetDateCreated() *time.Time {
	if t == nil {
		return nil
	}
	return t.DateCreated
}

func (t *TemplateInstance) GetDateEdited() *time.Time {
	if t == nil {
		return nil
	}
	return t.DateEdited
}

func (t *TemplateInstance) GetDragAndDrop() *bool {
	if t == nil {
		return nil
	}
	return t.DragAndDrop
}

func (t *TemplateInstance) GetEditedBy() *string {
	if t == nil {
		return nil
	}
	return t.EditedBy
}

func (t *TemplateInstance) GetFolderID() *string {
	if t == nil {
		return nil
	}
	return t.FolderID
}

func (t *TemplateInstance) GetID() *int {
	if t == nil {
		return nil
	}
	return t.ID
}

func (t *TemplateInstance) GetName() *string {
	if t == nil {
		return nil
	}
	return t.Name
}

func (t *TemplateInstance) GetResponsive() *bool {
	if t == nil {
		return nil
	}
	return t.Responsive
}

func (t *TemplateInstance) GetShareURL() *string {
	if t == nil {
		return nil
	}
	return t.ShareURL
}

func (t *TemplateInstance) GetThumbnail() *string {
	if t == nil {
		return nil
	}
	return t.Thumbnail
}

func (t *TemplateInstance) GetType() *string {
	if t == nil {
		return nil
	}
	return t.Type
}

func (t *TemplateInstance) GetExtraProperties() map[string]interface{} {
	if t == nil {
		return nil
	}
	return t.extraProperties
}

func (t *TemplateInstance) require(field *big.Int) {
	next := new(big.Int)
	if t.explicitFields != nil {
		next.Set(t.explicitFields)
	}
	next.Or(next, field)
	t.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TemplateInstance) SetLinks(links []*TemplateInstanceLinksItem) {
	t.Links = links
	t.require(templateInstanceFieldLinks)
}

// SetActive sets the Active field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TemplateInstance) SetActive(active *bool) {
	t.Active = active
	t.require(templateInstanceFieldActive)
}

// SetCategory sets the Category field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TemplateInstance) SetCategory(category *string) {
	t.Category = category
	t.require(templateInstanceFieldCategory)
}

// SetContentType sets the ContentType field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TemplateInstance) SetContentType(contentType *TemplateInstanceContentType) {
	t.ContentType = contentType
	t.require(templateInstanceFieldContentType)
}

// SetCreatedBy sets the CreatedBy field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TemplateInstance) SetCreatedBy(createdBy *string) {
	t.CreatedBy = createdBy
	t.require(templateInstanceFieldCreatedBy)
}

// SetDateCreated sets the DateCreated field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TemplateInstance) SetDateCreated(dateCreated *time.Time) {
	t.DateCreated = dateCreated
	t.require(templateInstanceFieldDateCreated)
}

// SetDateEdited sets the DateEdited field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TemplateInstance) SetDateEdited(dateEdited *time.Time) {
	t.DateEdited = dateEdited
	t.require(templateInstanceFieldDateEdited)
}

// SetDragAndDrop sets the DragAndDrop field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TemplateInstance) SetDragAndDrop(dragAndDrop *bool) {
	t.DragAndDrop = dragAndDrop
	t.require(templateInstanceFieldDragAndDrop)
}

// SetEditedBy sets the EditedBy field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TemplateInstance) SetEditedBy(editedBy *string) {
	t.EditedBy = editedBy
	t.require(templateInstanceFieldEditedBy)
}

// SetFolderID sets the FolderID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TemplateInstance) SetFolderID(folderID *string) {
	t.FolderID = folderID
	t.require(templateInstanceFieldFolderID)
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TemplateInstance) SetID(id *int) {
	t.ID = id
	t.require(templateInstanceFieldID)
}

// SetName sets the Name field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TemplateInstance) SetName(name *string) {
	t.Name = name
	t.require(templateInstanceFieldName)
}

// SetResponsive sets the Responsive field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TemplateInstance) SetResponsive(responsive *bool) {
	t.Responsive = responsive
	t.require(templateInstanceFieldResponsive)
}

// SetShareURL sets the ShareURL field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TemplateInstance) SetShareURL(shareURL *string) {
	t.ShareURL = shareURL
	t.require(templateInstanceFieldShareURL)
}

// SetThumbnail sets the Thumbnail field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TemplateInstance) SetThumbnail(thumbnail *string) {
	t.Thumbnail = thumbnail
	t.require(templateInstanceFieldThumbnail)
}

// SetType sets the Type field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TemplateInstance) SetType(type_ *string) {
	t.Type = type_
	t.require(templateInstanceFieldType)
}

func (t *TemplateInstance) UnmarshalJSON(data []byte) error {
	type embed TemplateInstance
	var unmarshaler = struct {
		embed
		DateCreated *internal.DateTime `json:"date_created,omitempty"`
		DateEdited  *internal.DateTime `json:"date_edited,omitempty"`
	}{
		embed: embed(*t),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*t = TemplateInstance(unmarshaler.embed)
	t.DateCreated = unmarshaler.DateCreated.TimePtr()
	t.DateEdited = unmarshaler.DateEdited.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *t)
	if err != nil {
		return err
	}
	t.extraProperties = extraProperties
	t.rawJSON = json.RawMessage(data)
	return nil
}

func (t *TemplateInstance) MarshalJSON() ([]byte, error) {
	type embed TemplateInstance
	var marshaler = struct {
		embed
		DateCreated *internal.DateTime `json:"date_created,omitempty"`
		DateEdited  *internal.DateTime `json:"date_edited,omitempty"`
	}{
		embed:       embed(*t),
		DateCreated: internal.NewOptionalDateTime(t.DateCreated),
		DateEdited:  internal.NewOptionalDateTime(t.DateEdited),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, t.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (t *TemplateInstance) String() string {
	if t == nil {
		return "<nil>"
	}
	if len(t.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(t.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(t); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", t)
}

// How the template's content is put together.
type TemplateInstanceContentType string

const (
	TemplateInstanceContentTypeTemplate     TemplateInstanceContentType = "template"
	TemplateInstanceContentTypeMultichannel TemplateInstanceContentType = "multichannel"
	TemplateInstanceContentTypeHTML         TemplateInstanceContentType = "html"
)

func NewTemplateInstanceContentTypeFromString(s string) (TemplateInstanceContentType, error) {
	switch s {
	case "template":
		return TemplateInstanceContentTypeTemplate, nil
	case "multichannel":
		return TemplateInstanceContentTypeMultichannel, nil
	case "html":
		return TemplateInstanceContentTypeHTML, nil
	}
	var t TemplateInstanceContentType
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (t TemplateInstanceContentType) Ptr() *TemplateInstanceContentType {
	return &t
}

var (
	templateInstanceLinksItemFieldHref         = big.NewInt(1 << 0)
	templateInstanceLinksItemFieldMethod       = big.NewInt(1 << 1)
	templateInstanceLinksItemFieldRel          = big.NewInt(1 << 2)
	templateInstanceLinksItemFieldSchema       = big.NewInt(1 << 3)
	templateInstanceLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type TemplateInstanceLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *TemplateInstanceLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (t *TemplateInstanceLinksItem) GetHref() *string {
	if t == nil {
		return nil
	}
	return t.Href
}

func (t *TemplateInstanceLinksItem) GetMethod() *TemplateInstanceLinksItemMethod {
	if t == nil {
		return nil
	}
	return t.Method
}

func (t *TemplateInstanceLinksItem) GetRel() *string {
	if t == nil {
		return nil
	}
	return t.Rel
}

func (t *TemplateInstanceLinksItem) GetSchema() *string {
	if t == nil {
		return nil
	}
	return t.Schema
}

func (t *TemplateInstanceLinksItem) GetTargetSchema() *string {
	if t == nil {
		return nil
	}
	return t.TargetSchema
}

func (t *TemplateInstanceLinksItem) GetExtraProperties() map[string]interface{} {
	if t == nil {
		return nil
	}
	return t.extraProperties
}

func (t *TemplateInstanceLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if t.explicitFields != nil {
		next.Set(t.explicitFields)
	}
	next.Or(next, field)
	t.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TemplateInstanceLinksItem) SetHref(href *string) {
	t.Href = href
	t.require(templateInstanceLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TemplateInstanceLinksItem) SetMethod(method *TemplateInstanceLinksItemMethod) {
	t.Method = method
	t.require(templateInstanceLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TemplateInstanceLinksItem) SetRel(rel *string) {
	t.Rel = rel
	t.require(templateInstanceLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TemplateInstanceLinksItem) SetSchema(schema *string) {
	t.Schema = schema
	t.require(templateInstanceLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (t *TemplateInstanceLinksItem) SetTargetSchema(targetSchema *string) {
	t.TargetSchema = targetSchema
	t.require(templateInstanceLinksItemFieldTargetSchema)
}

func (t *TemplateInstanceLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler TemplateInstanceLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*t = TemplateInstanceLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *t)
	if err != nil {
		return err
	}
	t.extraProperties = extraProperties
	t.rawJSON = json.RawMessage(data)
	return nil
}

func (t *TemplateInstanceLinksItem) MarshalJSON() ([]byte, error) {
	type embed TemplateInstanceLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*t),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, t.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (t *TemplateInstanceLinksItem) String() string {
	if t == nil {
		return "<nil>"
	}
	if len(t.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(t.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(t); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", t)
}

// The HTTP method that should be used when accessing the URL defined in 'href'.
type TemplateInstanceLinksItemMethod string

const (
	TemplateInstanceLinksItemMethodGet     TemplateInstanceLinksItemMethod = "GET"
	TemplateInstanceLinksItemMethodPost    TemplateInstanceLinksItemMethod = "POST"
	TemplateInstanceLinksItemMethodPut     TemplateInstanceLinksItemMethod = "PUT"
	TemplateInstanceLinksItemMethodPatch   TemplateInstanceLinksItemMethod = "PATCH"
	TemplateInstanceLinksItemMethodDelete  TemplateInstanceLinksItemMethod = "DELETE"
	TemplateInstanceLinksItemMethodOptions TemplateInstanceLinksItemMethod = "OPTIONS"
	TemplateInstanceLinksItemMethodHead    TemplateInstanceLinksItemMethod = "HEAD"
)

func NewTemplateInstanceLinksItemMethodFromString(s string) (TemplateInstanceLinksItemMethod, error) {
	switch s {
	case "GET":
		return TemplateInstanceLinksItemMethodGet, nil
	case "POST":
		return TemplateInstanceLinksItemMethodPost, nil
	case "PUT":
		return TemplateInstanceLinksItemMethodPut, nil
	case "PATCH":
		return TemplateInstanceLinksItemMethodPatch, nil
	case "DELETE":
		return TemplateInstanceLinksItemMethodDelete, nil
	case "OPTIONS":
		return TemplateInstanceLinksItemMethodOptions, nil
	case "HEAD":
		return TemplateInstanceLinksItemMethodHead, nil
	}
	var t TemplateInstanceLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (t TemplateInstanceLinksItemMethod) Ptr() *TemplateInstanceLinksItemMethod {
	return &t
}

var (
	listDefaultContentTemplatesResponseFieldLinks    = big.NewInt(1 << 0)
	listDefaultContentTemplatesResponseFieldSections = big.NewInt(1 << 1)
)

// Default content for a template.
type ListDefaultContentTemplatesResponse struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*ListDefaultContentTemplatesResponseLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// The sections that you can edit in the template, including each section's default content.
	Sections map[string]any `json:"sections,omitempty" url:"sections,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListDefaultContentTemplatesResponse) GetLinks() []*ListDefaultContentTemplatesResponseLinksItem {
	if l == nil {
		return nil
	}
	return l.Links
}

func (l *ListDefaultContentTemplatesResponse) GetSections() map[string]any {
	if l == nil {
		return nil
	}
	return l.Sections
}

func (l *ListDefaultContentTemplatesResponse) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListDefaultContentTemplatesResponse) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListDefaultContentTemplatesResponse) SetLinks(links []*ListDefaultContentTemplatesResponseLinksItem) {
	l.Links = links
	l.require(listDefaultContentTemplatesResponseFieldLinks)
}

// SetSections sets the Sections field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListDefaultContentTemplatesResponse) SetSections(sections map[string]any) {
	l.Sections = sections
	l.require(listDefaultContentTemplatesResponseFieldSections)
}

func (l *ListDefaultContentTemplatesResponse) UnmarshalJSON(data []byte) error {
	type unmarshaler ListDefaultContentTemplatesResponse
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListDefaultContentTemplatesResponse(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListDefaultContentTemplatesResponse) MarshalJSON() ([]byte, error) {
	type embed ListDefaultContentTemplatesResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListDefaultContentTemplatesResponse) String() string {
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
	listDefaultContentTemplatesResponseLinksItemFieldHref         = big.NewInt(1 << 0)
	listDefaultContentTemplatesResponseLinksItemFieldMethod       = big.NewInt(1 << 1)
	listDefaultContentTemplatesResponseLinksItemFieldRel          = big.NewInt(1 << 2)
	listDefaultContentTemplatesResponseLinksItemFieldSchema       = big.NewInt(1 << 3)
	listDefaultContentTemplatesResponseLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type ListDefaultContentTemplatesResponseLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *ListDefaultContentTemplatesResponseLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (l *ListDefaultContentTemplatesResponseLinksItem) GetHref() *string {
	if l == nil {
		return nil
	}
	return l.Href
}

func (l *ListDefaultContentTemplatesResponseLinksItem) GetMethod() *ListDefaultContentTemplatesResponseLinksItemMethod {
	if l == nil {
		return nil
	}
	return l.Method
}

func (l *ListDefaultContentTemplatesResponseLinksItem) GetRel() *string {
	if l == nil {
		return nil
	}
	return l.Rel
}

func (l *ListDefaultContentTemplatesResponseLinksItem) GetSchema() *string {
	if l == nil {
		return nil
	}
	return l.Schema
}

func (l *ListDefaultContentTemplatesResponseLinksItem) GetTargetSchema() *string {
	if l == nil {
		return nil
	}
	return l.TargetSchema
}

func (l *ListDefaultContentTemplatesResponseLinksItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListDefaultContentTemplatesResponseLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListDefaultContentTemplatesResponseLinksItem) SetHref(href *string) {
	l.Href = href
	l.require(listDefaultContentTemplatesResponseLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListDefaultContentTemplatesResponseLinksItem) SetMethod(method *ListDefaultContentTemplatesResponseLinksItemMethod) {
	l.Method = method
	l.require(listDefaultContentTemplatesResponseLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListDefaultContentTemplatesResponseLinksItem) SetRel(rel *string) {
	l.Rel = rel
	l.require(listDefaultContentTemplatesResponseLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListDefaultContentTemplatesResponseLinksItem) SetSchema(schema *string) {
	l.Schema = schema
	l.require(listDefaultContentTemplatesResponseLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListDefaultContentTemplatesResponseLinksItem) SetTargetSchema(targetSchema *string) {
	l.TargetSchema = targetSchema
	l.require(listDefaultContentTemplatesResponseLinksItemFieldTargetSchema)
}

func (l *ListDefaultContentTemplatesResponseLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListDefaultContentTemplatesResponseLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListDefaultContentTemplatesResponseLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListDefaultContentTemplatesResponseLinksItem) MarshalJSON() ([]byte, error) {
	type embed ListDefaultContentTemplatesResponseLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListDefaultContentTemplatesResponseLinksItem) String() string {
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
type ListDefaultContentTemplatesResponseLinksItemMethod string

const (
	ListDefaultContentTemplatesResponseLinksItemMethodGet     ListDefaultContentTemplatesResponseLinksItemMethod = "GET"
	ListDefaultContentTemplatesResponseLinksItemMethodPost    ListDefaultContentTemplatesResponseLinksItemMethod = "POST"
	ListDefaultContentTemplatesResponseLinksItemMethodPut     ListDefaultContentTemplatesResponseLinksItemMethod = "PUT"
	ListDefaultContentTemplatesResponseLinksItemMethodPatch   ListDefaultContentTemplatesResponseLinksItemMethod = "PATCH"
	ListDefaultContentTemplatesResponseLinksItemMethodDelete  ListDefaultContentTemplatesResponseLinksItemMethod = "DELETE"
	ListDefaultContentTemplatesResponseLinksItemMethodOptions ListDefaultContentTemplatesResponseLinksItemMethod = "OPTIONS"
	ListDefaultContentTemplatesResponseLinksItemMethodHead    ListDefaultContentTemplatesResponseLinksItemMethod = "HEAD"
)

func NewListDefaultContentTemplatesResponseLinksItemMethodFromString(s string) (ListDefaultContentTemplatesResponseLinksItemMethod, error) {
	switch s {
	case "GET":
		return ListDefaultContentTemplatesResponseLinksItemMethodGet, nil
	case "POST":
		return ListDefaultContentTemplatesResponseLinksItemMethodPost, nil
	case "PUT":
		return ListDefaultContentTemplatesResponseLinksItemMethodPut, nil
	case "PATCH":
		return ListDefaultContentTemplatesResponseLinksItemMethodPatch, nil
	case "DELETE":
		return ListDefaultContentTemplatesResponseLinksItemMethodDelete, nil
	case "OPTIONS":
		return ListDefaultContentTemplatesResponseLinksItemMethodOptions, nil
	case "HEAD":
		return ListDefaultContentTemplatesResponseLinksItemMethodHead, nil
	}
	var t ListDefaultContentTemplatesResponseLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListDefaultContentTemplatesResponseLinksItemMethod) Ptr() *ListDefaultContentTemplatesResponseLinksItemMethod {
	return &l
}

type ListTemplatesRequestContentType string

const (
	ListTemplatesRequestContentTypeHTML         ListTemplatesRequestContentType = "html"
	ListTemplatesRequestContentTypeTemplate     ListTemplatesRequestContentType = "template"
	ListTemplatesRequestContentTypeMultichannel ListTemplatesRequestContentType = "multichannel"
)

func NewListTemplatesRequestContentTypeFromString(s string) (ListTemplatesRequestContentType, error) {
	switch s {
	case "html":
		return ListTemplatesRequestContentTypeHTML, nil
	case "template":
		return ListTemplatesRequestContentTypeTemplate, nil
	case "multichannel":
		return ListTemplatesRequestContentTypeMultichannel, nil
	}
	var t ListTemplatesRequestContentType
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListTemplatesRequestContentType) Ptr() *ListTemplatesRequestContentType {
	return &l
}

type ListTemplatesRequestSortDir string

const (
	ListTemplatesRequestSortDirAsc  ListTemplatesRequestSortDir = "ASC"
	ListTemplatesRequestSortDirDesc ListTemplatesRequestSortDir = "DESC"
)

func NewListTemplatesRequestSortDirFromString(s string) (ListTemplatesRequestSortDir, error) {
	switch s {
	case "ASC":
		return ListTemplatesRequestSortDirAsc, nil
	case "DESC":
		return ListTemplatesRequestSortDirDesc, nil
	}
	var t ListTemplatesRequestSortDir
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListTemplatesRequestSortDir) Ptr() *ListTemplatesRequestSortDir {
	return &l
}

type ListTemplatesRequestSortField string

const (
	ListTemplatesRequestSortFieldDateCreated ListTemplatesRequestSortField = "date_created"
	ListTemplatesRequestSortFieldDateEdited  ListTemplatesRequestSortField = "date_edited"
	ListTemplatesRequestSortFieldName        ListTemplatesRequestSortField = "name"
)

func NewListTemplatesRequestSortFieldFromString(s string) (ListTemplatesRequestSortField, error) {
	switch s {
	case "date_created":
		return ListTemplatesRequestSortFieldDateCreated, nil
	case "date_edited":
		return ListTemplatesRequestSortFieldDateEdited, nil
	case "name":
		return ListTemplatesRequestSortFieldName, nil
	}
	var t ListTemplatesRequestSortField
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListTemplatesRequestSortField) Ptr() *ListTemplatesRequestSortField {
	return &l
}

var (
	listTemplatesResponseFieldLinks      = big.NewInt(1 << 0)
	listTemplatesResponseFieldTemplates  = big.NewInt(1 << 1)
	listTemplatesResponseFieldTotalItems = big.NewInt(1 << 2)
)

// A list an account's available templates.
type ListTemplatesResponse struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*ListTemplatesResponseLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// All of an account's saved or custom templates.
	Templates []*TemplateInstance `json:"templates,omitempty" url:"templates,omitempty"`
	// The total number of items matching the query regardless of pagination.
	TotalItems *int `json:"total_items,omitempty" url:"total_items,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListTemplatesResponse) GetLinks() []*ListTemplatesResponseLinksItem {
	if l == nil {
		return nil
	}
	return l.Links
}

func (l *ListTemplatesResponse) GetTemplates() []*TemplateInstance {
	if l == nil {
		return nil
	}
	return l.Templates
}

func (l *ListTemplatesResponse) GetTotalItems() *int {
	if l == nil {
		return nil
	}
	return l.TotalItems
}

func (l *ListTemplatesResponse) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListTemplatesResponse) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTemplatesResponse) SetLinks(links []*ListTemplatesResponseLinksItem) {
	l.Links = links
	l.require(listTemplatesResponseFieldLinks)
}

// SetTemplates sets the Templates field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTemplatesResponse) SetTemplates(templates []*TemplateInstance) {
	l.Templates = templates
	l.require(listTemplatesResponseFieldTemplates)
}

// SetTotalItems sets the TotalItems field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTemplatesResponse) SetTotalItems(totalItems *int) {
	l.TotalItems = totalItems
	l.require(listTemplatesResponseFieldTotalItems)
}

func (l *ListTemplatesResponse) UnmarshalJSON(data []byte) error {
	type unmarshaler ListTemplatesResponse
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListTemplatesResponse(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListTemplatesResponse) MarshalJSON() ([]byte, error) {
	type embed ListTemplatesResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListTemplatesResponse) String() string {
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
	listTemplatesResponseLinksItemFieldHref         = big.NewInt(1 << 0)
	listTemplatesResponseLinksItemFieldMethod       = big.NewInt(1 << 1)
	listTemplatesResponseLinksItemFieldRel          = big.NewInt(1 << 2)
	listTemplatesResponseLinksItemFieldSchema       = big.NewInt(1 << 3)
	listTemplatesResponseLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type ListTemplatesResponseLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *ListTemplatesResponseLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (l *ListTemplatesResponseLinksItem) GetHref() *string {
	if l == nil {
		return nil
	}
	return l.Href
}

func (l *ListTemplatesResponseLinksItem) GetMethod() *ListTemplatesResponseLinksItemMethod {
	if l == nil {
		return nil
	}
	return l.Method
}

func (l *ListTemplatesResponseLinksItem) GetRel() *string {
	if l == nil {
		return nil
	}
	return l.Rel
}

func (l *ListTemplatesResponseLinksItem) GetSchema() *string {
	if l == nil {
		return nil
	}
	return l.Schema
}

func (l *ListTemplatesResponseLinksItem) GetTargetSchema() *string {
	if l == nil {
		return nil
	}
	return l.TargetSchema
}

func (l *ListTemplatesResponseLinksItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListTemplatesResponseLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTemplatesResponseLinksItem) SetHref(href *string) {
	l.Href = href
	l.require(listTemplatesResponseLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTemplatesResponseLinksItem) SetMethod(method *ListTemplatesResponseLinksItemMethod) {
	l.Method = method
	l.require(listTemplatesResponseLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTemplatesResponseLinksItem) SetRel(rel *string) {
	l.Rel = rel
	l.require(listTemplatesResponseLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTemplatesResponseLinksItem) SetSchema(schema *string) {
	l.Schema = schema
	l.require(listTemplatesResponseLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTemplatesResponseLinksItem) SetTargetSchema(targetSchema *string) {
	l.TargetSchema = targetSchema
	l.require(listTemplatesResponseLinksItemFieldTargetSchema)
}

func (l *ListTemplatesResponseLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListTemplatesResponseLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListTemplatesResponseLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListTemplatesResponseLinksItem) MarshalJSON() ([]byte, error) {
	type embed ListTemplatesResponseLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListTemplatesResponseLinksItem) String() string {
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
type ListTemplatesResponseLinksItemMethod string

const (
	ListTemplatesResponseLinksItemMethodGet     ListTemplatesResponseLinksItemMethod = "GET"
	ListTemplatesResponseLinksItemMethodPost    ListTemplatesResponseLinksItemMethod = "POST"
	ListTemplatesResponseLinksItemMethodPut     ListTemplatesResponseLinksItemMethod = "PUT"
	ListTemplatesResponseLinksItemMethodPatch   ListTemplatesResponseLinksItemMethod = "PATCH"
	ListTemplatesResponseLinksItemMethodDelete  ListTemplatesResponseLinksItemMethod = "DELETE"
	ListTemplatesResponseLinksItemMethodOptions ListTemplatesResponseLinksItemMethod = "OPTIONS"
	ListTemplatesResponseLinksItemMethodHead    ListTemplatesResponseLinksItemMethod = "HEAD"
)

func NewListTemplatesResponseLinksItemMethodFromString(s string) (ListTemplatesResponseLinksItemMethod, error) {
	switch s {
	case "GET":
		return ListTemplatesResponseLinksItemMethodGet, nil
	case "POST":
		return ListTemplatesResponseLinksItemMethodPost, nil
	case "PUT":
		return ListTemplatesResponseLinksItemMethodPut, nil
	case "PATCH":
		return ListTemplatesResponseLinksItemMethodPatch, nil
	case "DELETE":
		return ListTemplatesResponseLinksItemMethodDelete, nil
	case "OPTIONS":
		return ListTemplatesResponseLinksItemMethodOptions, nil
	case "HEAD":
		return ListTemplatesResponseLinksItemMethodHead, nil
	}
	var t ListTemplatesResponseLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListTemplatesResponseLinksItemMethod) Ptr() *ListTemplatesResponseLinksItemMethod {
	return &l
}

var (
	updateTemplatesRequestFieldTemplateID = big.NewInt(1 << 0)
	updateTemplatesRequestFieldFolderID   = big.NewInt(1 << 1)
	updateTemplatesRequestFieldHTML       = big.NewInt(1 << 2)
	updateTemplatesRequestFieldName       = big.NewInt(1 << 3)
)

type UpdateTemplatesRequest struct {
	// The unique id for the template.
	TemplateID string `json:"-" url:"-"`
	// The id of the folder the template is currently in.
	FolderID *string `json:"folder_id,omitempty" url:"-"`
	// The raw HTML for the template. We  support the Mailchimp [Template Language](https://mailchimp.com/help/getting-started-with-mailchimps-template-language/) in any HTML code passed via the API.
	HTML *string `json:"html,omitempty" url:"-"`
	// The name of the template.
	Name *string `json:"name,omitempty" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (u *UpdateTemplatesRequest) require(field *big.Int) {
	next := new(big.Int)
	if u.explicitFields != nil {
		next.Set(u.explicitFields)
	}
	next.Or(next, field)
	u.explicitFields = next
}

// SetTemplateID sets the TemplateID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateTemplatesRequest) SetTemplateID(templateID string) {
	u.TemplateID = templateID
	u.require(updateTemplatesRequestFieldTemplateID)
}

// SetFolderID sets the FolderID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateTemplatesRequest) SetFolderID(folderID *string) {
	u.FolderID = folderID
	u.require(updateTemplatesRequestFieldFolderID)
}

// SetHTML sets the HTML field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateTemplatesRequest) SetHTML(html *string) {
	u.HTML = html
	u.require(updateTemplatesRequestFieldHTML)
}

// SetName sets the Name field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateTemplatesRequest) SetName(name *string) {
	u.Name = name
	u.require(updateTemplatesRequestFieldName)
}

func (u *UpdateTemplatesRequest) UnmarshalJSON(data []byte) error {
	type unmarshaler UpdateTemplatesRequest
	var body unmarshaler
	if err := json.Unmarshal(data, &body); err != nil {
		return err
	}
	*u = UpdateTemplatesRequest(body)
	return nil
}

func (u *UpdateTemplatesRequest) MarshalJSON() ([]byte, error) {
	type embed UpdateTemplatesRequest
	var marshaler = struct {
		embed
	}{
		embed: embed(*u),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, u.explicitFields)
	return json.Marshal(explicitMarshaler)
}
