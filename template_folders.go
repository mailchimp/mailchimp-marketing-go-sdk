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
	createTemplateFoldersRequestFieldName = big.NewInt(1 << 0)
)

type CreateTemplateFoldersRequest struct {
	// The name of the folder.
	Name string `json:"name" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (c *CreateTemplateFoldersRequest) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetName sets the Name field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateTemplateFoldersRequest) SetName(name string) {
	c.Name = name
	c.require(createTemplateFoldersRequestFieldName)
}

func (c *CreateTemplateFoldersRequest) UnmarshalJSON(data []byte) error {
	type unmarshaler CreateTemplateFoldersRequest
	var body unmarshaler
	if err := json.Unmarshal(data, &body); err != nil {
		return err
	}
	*c = CreateTemplateFoldersRequest(body)
	return nil
}

func (c *CreateTemplateFoldersRequest) MarshalJSON() ([]byte, error) {
	type embed CreateTemplateFoldersRequest
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

var (
	deleteTemplateFoldersRequestFieldFolderID = big.NewInt(1 << 0)
)

type DeleteTemplateFoldersRequest struct {
	// The unique id for the template folder.
	FolderID string `json:"-" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (d *DeleteTemplateFoldersRequest) require(field *big.Int) {
	next := new(big.Int)
	if d.explicitFields != nil {
		next.Set(d.explicitFields)
	}
	next.Or(next, field)
	d.explicitFields = next
}

// SetFolderID sets the FolderID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (d *DeleteTemplateFoldersRequest) SetFolderID(folderID string) {
	d.FolderID = folderID
	d.require(deleteTemplateFoldersRequestFieldFolderID)
}

var (
	getTemplateFoldersRequestFieldFolderID      = big.NewInt(1 << 0)
	getTemplateFoldersRequestFieldFields        = big.NewInt(1 << 1)
	getTemplateFoldersRequestFieldExcludeFields = big.NewInt(1 << 2)
)

type GetTemplateFoldersRequest struct {
	// The unique id for the template folder.
	FolderID string `json:"-" url:"-"`
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (g *GetTemplateFoldersRequest) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetFolderID sets the FolderID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetTemplateFoldersRequest) SetFolderID(folderID string) {
	g.FolderID = folderID
	g.require(getTemplateFoldersRequestFieldFolderID)
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetTemplateFoldersRequest) SetFields(fields []*string) {
	g.Fields = fields
	g.require(getTemplateFoldersRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetTemplateFoldersRequest) SetExcludeFields(excludeFields []*string) {
	g.ExcludeFields = excludeFields
	g.require(getTemplateFoldersRequestFieldExcludeFields)
}

var (
	listTemplateFoldersRequestFieldFields        = big.NewInt(1 << 0)
	listTemplateFoldersRequestFieldExcludeFields = big.NewInt(1 << 1)
	listTemplateFoldersRequestFieldCount         = big.NewInt(1 << 2)
	listTemplateFoldersRequestFieldOffset        = big.NewInt(1 << 3)
)

type ListTemplateFoldersRequest struct {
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

func (l *ListTemplateFoldersRequest) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTemplateFoldersRequest) SetFields(fields []*string) {
	l.Fields = fields
	l.require(listTemplateFoldersRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTemplateFoldersRequest) SetExcludeFields(excludeFields []*string) {
	l.ExcludeFields = excludeFields
	l.require(listTemplateFoldersRequestFieldExcludeFields)
}

// SetCount sets the Count field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTemplateFoldersRequest) SetCount(count *int) {
	l.Count = count
	l.require(listTemplateFoldersRequestFieldCount)
}

// SetOffset sets the Offset field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTemplateFoldersRequest) SetOffset(offset *int) {
	l.Offset = offset
	l.require(listTemplateFoldersRequestFieldOffset)
}

var (
	createTemplateFoldersResponseFieldLinks = big.NewInt(1 << 0)
	createTemplateFoldersResponseFieldCount = big.NewInt(1 << 1)
	createTemplateFoldersResponseFieldID    = big.NewInt(1 << 2)
	createTemplateFoldersResponseFieldName  = big.NewInt(1 << 3)
)

// A folder used to organize templates.
type CreateTemplateFoldersResponse struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*CreateTemplateFoldersResponseLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// The number of templates in the folder.
	Count *int `json:"count,omitempty" url:"count,omitempty"`
	// A string that uniquely identifies this template folder.
	ID *string `json:"id,omitempty" url:"id,omitempty"`
	// The name of the folder.
	Name *string `json:"name,omitempty" url:"name,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CreateTemplateFoldersResponse) GetLinks() []*CreateTemplateFoldersResponseLinksItem {
	if c == nil {
		return nil
	}
	return c.Links
}

func (c *CreateTemplateFoldersResponse) GetCount() *int {
	if c == nil {
		return nil
	}
	return c.Count
}

func (c *CreateTemplateFoldersResponse) GetID() *string {
	if c == nil {
		return nil
	}
	return c.ID
}

func (c *CreateTemplateFoldersResponse) GetName() *string {
	if c == nil {
		return nil
	}
	return c.Name
}

func (c *CreateTemplateFoldersResponse) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CreateTemplateFoldersResponse) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateTemplateFoldersResponse) SetLinks(links []*CreateTemplateFoldersResponseLinksItem) {
	c.Links = links
	c.require(createTemplateFoldersResponseFieldLinks)
}

// SetCount sets the Count field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateTemplateFoldersResponse) SetCount(count *int) {
	c.Count = count
	c.require(createTemplateFoldersResponseFieldCount)
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateTemplateFoldersResponse) SetID(id *string) {
	c.ID = id
	c.require(createTemplateFoldersResponseFieldID)
}

// SetName sets the Name field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateTemplateFoldersResponse) SetName(name *string) {
	c.Name = name
	c.require(createTemplateFoldersResponseFieldName)
}

func (c *CreateTemplateFoldersResponse) UnmarshalJSON(data []byte) error {
	type unmarshaler CreateTemplateFoldersResponse
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CreateTemplateFoldersResponse(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CreateTemplateFoldersResponse) MarshalJSON() ([]byte, error) {
	type embed CreateTemplateFoldersResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CreateTemplateFoldersResponse) String() string {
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
	createTemplateFoldersResponseLinksItemFieldHref         = big.NewInt(1 << 0)
	createTemplateFoldersResponseLinksItemFieldMethod       = big.NewInt(1 << 1)
	createTemplateFoldersResponseLinksItemFieldRel          = big.NewInt(1 << 2)
	createTemplateFoldersResponseLinksItemFieldSchema       = big.NewInt(1 << 3)
	createTemplateFoldersResponseLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type CreateTemplateFoldersResponseLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *CreateTemplateFoldersResponseLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (c *CreateTemplateFoldersResponseLinksItem) GetHref() *string {
	if c == nil {
		return nil
	}
	return c.Href
}

func (c *CreateTemplateFoldersResponseLinksItem) GetMethod() *CreateTemplateFoldersResponseLinksItemMethod {
	if c == nil {
		return nil
	}
	return c.Method
}

func (c *CreateTemplateFoldersResponseLinksItem) GetRel() *string {
	if c == nil {
		return nil
	}
	return c.Rel
}

func (c *CreateTemplateFoldersResponseLinksItem) GetSchema() *string {
	if c == nil {
		return nil
	}
	return c.Schema
}

func (c *CreateTemplateFoldersResponseLinksItem) GetTargetSchema() *string {
	if c == nil {
		return nil
	}
	return c.TargetSchema
}

func (c *CreateTemplateFoldersResponseLinksItem) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CreateTemplateFoldersResponseLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateTemplateFoldersResponseLinksItem) SetHref(href *string) {
	c.Href = href
	c.require(createTemplateFoldersResponseLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateTemplateFoldersResponseLinksItem) SetMethod(method *CreateTemplateFoldersResponseLinksItemMethod) {
	c.Method = method
	c.require(createTemplateFoldersResponseLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateTemplateFoldersResponseLinksItem) SetRel(rel *string) {
	c.Rel = rel
	c.require(createTemplateFoldersResponseLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateTemplateFoldersResponseLinksItem) SetSchema(schema *string) {
	c.Schema = schema
	c.require(createTemplateFoldersResponseLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateTemplateFoldersResponseLinksItem) SetTargetSchema(targetSchema *string) {
	c.TargetSchema = targetSchema
	c.require(createTemplateFoldersResponseLinksItemFieldTargetSchema)
}

func (c *CreateTemplateFoldersResponseLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler CreateTemplateFoldersResponseLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CreateTemplateFoldersResponseLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CreateTemplateFoldersResponseLinksItem) MarshalJSON() ([]byte, error) {
	type embed CreateTemplateFoldersResponseLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CreateTemplateFoldersResponseLinksItem) String() string {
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

// The HTTP method that should be used when accessing the URL defined in 'href'.
type CreateTemplateFoldersResponseLinksItemMethod string

const (
	CreateTemplateFoldersResponseLinksItemMethodGet     CreateTemplateFoldersResponseLinksItemMethod = "GET"
	CreateTemplateFoldersResponseLinksItemMethodPost    CreateTemplateFoldersResponseLinksItemMethod = "POST"
	CreateTemplateFoldersResponseLinksItemMethodPut     CreateTemplateFoldersResponseLinksItemMethod = "PUT"
	CreateTemplateFoldersResponseLinksItemMethodPatch   CreateTemplateFoldersResponseLinksItemMethod = "PATCH"
	CreateTemplateFoldersResponseLinksItemMethodDelete  CreateTemplateFoldersResponseLinksItemMethod = "DELETE"
	CreateTemplateFoldersResponseLinksItemMethodOptions CreateTemplateFoldersResponseLinksItemMethod = "OPTIONS"
	CreateTemplateFoldersResponseLinksItemMethodHead    CreateTemplateFoldersResponseLinksItemMethod = "HEAD"
)

func NewCreateTemplateFoldersResponseLinksItemMethodFromString(s string) (CreateTemplateFoldersResponseLinksItemMethod, error) {
	switch s {
	case "GET":
		return CreateTemplateFoldersResponseLinksItemMethodGet, nil
	case "POST":
		return CreateTemplateFoldersResponseLinksItemMethodPost, nil
	case "PUT":
		return CreateTemplateFoldersResponseLinksItemMethodPut, nil
	case "PATCH":
		return CreateTemplateFoldersResponseLinksItemMethodPatch, nil
	case "DELETE":
		return CreateTemplateFoldersResponseLinksItemMethodDelete, nil
	case "OPTIONS":
		return CreateTemplateFoldersResponseLinksItemMethodOptions, nil
	case "HEAD":
		return CreateTemplateFoldersResponseLinksItemMethodHead, nil
	}
	var t CreateTemplateFoldersResponseLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (c CreateTemplateFoldersResponseLinksItemMethod) Ptr() *CreateTemplateFoldersResponseLinksItemMethod {
	return &c
}

var (
	getTemplateFoldersResponseFieldLinks = big.NewInt(1 << 0)
	getTemplateFoldersResponseFieldCount = big.NewInt(1 << 1)
	getTemplateFoldersResponseFieldID    = big.NewInt(1 << 2)
	getTemplateFoldersResponseFieldName  = big.NewInt(1 << 3)
)

// A folder used to organize templates.
type GetTemplateFoldersResponse struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*GetTemplateFoldersResponseLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// The number of templates in the folder.
	Count *int `json:"count,omitempty" url:"count,omitempty"`
	// A string that uniquely identifies this template folder.
	ID *string `json:"id,omitempty" url:"id,omitempty"`
	// The name of the folder.
	Name *string `json:"name,omitempty" url:"name,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (g *GetTemplateFoldersResponse) GetLinks() []*GetTemplateFoldersResponseLinksItem {
	if g == nil {
		return nil
	}
	return g.Links
}

func (g *GetTemplateFoldersResponse) GetCount() *int {
	if g == nil {
		return nil
	}
	return g.Count
}

func (g *GetTemplateFoldersResponse) GetID() *string {
	if g == nil {
		return nil
	}
	return g.ID
}

func (g *GetTemplateFoldersResponse) GetName() *string {
	if g == nil {
		return nil
	}
	return g.Name
}

func (g *GetTemplateFoldersResponse) GetExtraProperties() map[string]interface{} {
	if g == nil {
		return nil
	}
	return g.extraProperties
}

func (g *GetTemplateFoldersResponse) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetTemplateFoldersResponse) SetLinks(links []*GetTemplateFoldersResponseLinksItem) {
	g.Links = links
	g.require(getTemplateFoldersResponseFieldLinks)
}

// SetCount sets the Count field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetTemplateFoldersResponse) SetCount(count *int) {
	g.Count = count
	g.require(getTemplateFoldersResponseFieldCount)
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetTemplateFoldersResponse) SetID(id *string) {
	g.ID = id
	g.require(getTemplateFoldersResponseFieldID)
}

// SetName sets the Name field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetTemplateFoldersResponse) SetName(name *string) {
	g.Name = name
	g.require(getTemplateFoldersResponseFieldName)
}

func (g *GetTemplateFoldersResponse) UnmarshalJSON(data []byte) error {
	type unmarshaler GetTemplateFoldersResponse
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*g = GetTemplateFoldersResponse(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *g)
	if err != nil {
		return err
	}
	g.extraProperties = extraProperties
	g.rawJSON = json.RawMessage(data)
	return nil
}

func (g *GetTemplateFoldersResponse) MarshalJSON() ([]byte, error) {
	type embed GetTemplateFoldersResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*g),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, g.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (g *GetTemplateFoldersResponse) String() string {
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
	getTemplateFoldersResponseLinksItemFieldHref         = big.NewInt(1 << 0)
	getTemplateFoldersResponseLinksItemFieldMethod       = big.NewInt(1 << 1)
	getTemplateFoldersResponseLinksItemFieldRel          = big.NewInt(1 << 2)
	getTemplateFoldersResponseLinksItemFieldSchema       = big.NewInt(1 << 3)
	getTemplateFoldersResponseLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type GetTemplateFoldersResponseLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *GetTemplateFoldersResponseLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (g *GetTemplateFoldersResponseLinksItem) GetHref() *string {
	if g == nil {
		return nil
	}
	return g.Href
}

func (g *GetTemplateFoldersResponseLinksItem) GetMethod() *GetTemplateFoldersResponseLinksItemMethod {
	if g == nil {
		return nil
	}
	return g.Method
}

func (g *GetTemplateFoldersResponseLinksItem) GetRel() *string {
	if g == nil {
		return nil
	}
	return g.Rel
}

func (g *GetTemplateFoldersResponseLinksItem) GetSchema() *string {
	if g == nil {
		return nil
	}
	return g.Schema
}

func (g *GetTemplateFoldersResponseLinksItem) GetTargetSchema() *string {
	if g == nil {
		return nil
	}
	return g.TargetSchema
}

func (g *GetTemplateFoldersResponseLinksItem) GetExtraProperties() map[string]interface{} {
	if g == nil {
		return nil
	}
	return g.extraProperties
}

func (g *GetTemplateFoldersResponseLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetTemplateFoldersResponseLinksItem) SetHref(href *string) {
	g.Href = href
	g.require(getTemplateFoldersResponseLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetTemplateFoldersResponseLinksItem) SetMethod(method *GetTemplateFoldersResponseLinksItemMethod) {
	g.Method = method
	g.require(getTemplateFoldersResponseLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetTemplateFoldersResponseLinksItem) SetRel(rel *string) {
	g.Rel = rel
	g.require(getTemplateFoldersResponseLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetTemplateFoldersResponseLinksItem) SetSchema(schema *string) {
	g.Schema = schema
	g.require(getTemplateFoldersResponseLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetTemplateFoldersResponseLinksItem) SetTargetSchema(targetSchema *string) {
	g.TargetSchema = targetSchema
	g.require(getTemplateFoldersResponseLinksItemFieldTargetSchema)
}

func (g *GetTemplateFoldersResponseLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler GetTemplateFoldersResponseLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*g = GetTemplateFoldersResponseLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *g)
	if err != nil {
		return err
	}
	g.extraProperties = extraProperties
	g.rawJSON = json.RawMessage(data)
	return nil
}

func (g *GetTemplateFoldersResponseLinksItem) MarshalJSON() ([]byte, error) {
	type embed GetTemplateFoldersResponseLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*g),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, g.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (g *GetTemplateFoldersResponseLinksItem) String() string {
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
type GetTemplateFoldersResponseLinksItemMethod string

const (
	GetTemplateFoldersResponseLinksItemMethodGet     GetTemplateFoldersResponseLinksItemMethod = "GET"
	GetTemplateFoldersResponseLinksItemMethodPost    GetTemplateFoldersResponseLinksItemMethod = "POST"
	GetTemplateFoldersResponseLinksItemMethodPut     GetTemplateFoldersResponseLinksItemMethod = "PUT"
	GetTemplateFoldersResponseLinksItemMethodPatch   GetTemplateFoldersResponseLinksItemMethod = "PATCH"
	GetTemplateFoldersResponseLinksItemMethodDelete  GetTemplateFoldersResponseLinksItemMethod = "DELETE"
	GetTemplateFoldersResponseLinksItemMethodOptions GetTemplateFoldersResponseLinksItemMethod = "OPTIONS"
	GetTemplateFoldersResponseLinksItemMethodHead    GetTemplateFoldersResponseLinksItemMethod = "HEAD"
)

func NewGetTemplateFoldersResponseLinksItemMethodFromString(s string) (GetTemplateFoldersResponseLinksItemMethod, error) {
	switch s {
	case "GET":
		return GetTemplateFoldersResponseLinksItemMethodGet, nil
	case "POST":
		return GetTemplateFoldersResponseLinksItemMethodPost, nil
	case "PUT":
		return GetTemplateFoldersResponseLinksItemMethodPut, nil
	case "PATCH":
		return GetTemplateFoldersResponseLinksItemMethodPatch, nil
	case "DELETE":
		return GetTemplateFoldersResponseLinksItemMethodDelete, nil
	case "OPTIONS":
		return GetTemplateFoldersResponseLinksItemMethodOptions, nil
	case "HEAD":
		return GetTemplateFoldersResponseLinksItemMethodHead, nil
	}
	var t GetTemplateFoldersResponseLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (g GetTemplateFoldersResponseLinksItemMethod) Ptr() *GetTemplateFoldersResponseLinksItemMethod {
	return &g
}

var (
	listTemplateFoldersResponseFieldLinks      = big.NewInt(1 << 0)
	listTemplateFoldersResponseFieldFolders    = big.NewInt(1 << 1)
	listTemplateFoldersResponseFieldTotalItems = big.NewInt(1 << 2)
)

// A list of template folders
type ListTemplateFoldersResponse struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*ListTemplateFoldersResponseLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// An array of objects representing template folders.
	Folders []*ListTemplateFoldersResponseFoldersItem `json:"folders,omitempty" url:"folders,omitempty"`
	// The total number of items matching the query regardless of pagination.
	TotalItems *int `json:"total_items,omitempty" url:"total_items,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListTemplateFoldersResponse) GetLinks() []*ListTemplateFoldersResponseLinksItem {
	if l == nil {
		return nil
	}
	return l.Links
}

func (l *ListTemplateFoldersResponse) GetFolders() []*ListTemplateFoldersResponseFoldersItem {
	if l == nil {
		return nil
	}
	return l.Folders
}

func (l *ListTemplateFoldersResponse) GetTotalItems() *int {
	if l == nil {
		return nil
	}
	return l.TotalItems
}

func (l *ListTemplateFoldersResponse) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListTemplateFoldersResponse) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTemplateFoldersResponse) SetLinks(links []*ListTemplateFoldersResponseLinksItem) {
	l.Links = links
	l.require(listTemplateFoldersResponseFieldLinks)
}

// SetFolders sets the Folders field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTemplateFoldersResponse) SetFolders(folders []*ListTemplateFoldersResponseFoldersItem) {
	l.Folders = folders
	l.require(listTemplateFoldersResponseFieldFolders)
}

// SetTotalItems sets the TotalItems field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTemplateFoldersResponse) SetTotalItems(totalItems *int) {
	l.TotalItems = totalItems
	l.require(listTemplateFoldersResponseFieldTotalItems)
}

func (l *ListTemplateFoldersResponse) UnmarshalJSON(data []byte) error {
	type unmarshaler ListTemplateFoldersResponse
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListTemplateFoldersResponse(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListTemplateFoldersResponse) MarshalJSON() ([]byte, error) {
	type embed ListTemplateFoldersResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListTemplateFoldersResponse) String() string {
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
	listTemplateFoldersResponseFoldersItemFieldLinks = big.NewInt(1 << 0)
	listTemplateFoldersResponseFoldersItemFieldCount = big.NewInt(1 << 1)
	listTemplateFoldersResponseFoldersItemFieldID    = big.NewInt(1 << 2)
	listTemplateFoldersResponseFoldersItemFieldName  = big.NewInt(1 << 3)
)

// A folder used to organize templates.
type ListTemplateFoldersResponseFoldersItem struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*ListTemplateFoldersResponseFoldersItemLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// The number of templates in the folder.
	Count *int `json:"count,omitempty" url:"count,omitempty"`
	// A string that uniquely identifies this template folder.
	ID *string `json:"id,omitempty" url:"id,omitempty"`
	// The name of the folder.
	Name *string `json:"name,omitempty" url:"name,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListTemplateFoldersResponseFoldersItem) GetLinks() []*ListTemplateFoldersResponseFoldersItemLinksItem {
	if l == nil {
		return nil
	}
	return l.Links
}

func (l *ListTemplateFoldersResponseFoldersItem) GetCount() *int {
	if l == nil {
		return nil
	}
	return l.Count
}

func (l *ListTemplateFoldersResponseFoldersItem) GetID() *string {
	if l == nil {
		return nil
	}
	return l.ID
}

func (l *ListTemplateFoldersResponseFoldersItem) GetName() *string {
	if l == nil {
		return nil
	}
	return l.Name
}

func (l *ListTemplateFoldersResponseFoldersItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListTemplateFoldersResponseFoldersItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTemplateFoldersResponseFoldersItem) SetLinks(links []*ListTemplateFoldersResponseFoldersItemLinksItem) {
	l.Links = links
	l.require(listTemplateFoldersResponseFoldersItemFieldLinks)
}

// SetCount sets the Count field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTemplateFoldersResponseFoldersItem) SetCount(count *int) {
	l.Count = count
	l.require(listTemplateFoldersResponseFoldersItemFieldCount)
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTemplateFoldersResponseFoldersItem) SetID(id *string) {
	l.ID = id
	l.require(listTemplateFoldersResponseFoldersItemFieldID)
}

// SetName sets the Name field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTemplateFoldersResponseFoldersItem) SetName(name *string) {
	l.Name = name
	l.require(listTemplateFoldersResponseFoldersItemFieldName)
}

func (l *ListTemplateFoldersResponseFoldersItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListTemplateFoldersResponseFoldersItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListTemplateFoldersResponseFoldersItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListTemplateFoldersResponseFoldersItem) MarshalJSON() ([]byte, error) {
	type embed ListTemplateFoldersResponseFoldersItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListTemplateFoldersResponseFoldersItem) String() string {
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
	listTemplateFoldersResponseFoldersItemLinksItemFieldHref         = big.NewInt(1 << 0)
	listTemplateFoldersResponseFoldersItemLinksItemFieldMethod       = big.NewInt(1 << 1)
	listTemplateFoldersResponseFoldersItemLinksItemFieldRel          = big.NewInt(1 << 2)
	listTemplateFoldersResponseFoldersItemLinksItemFieldSchema       = big.NewInt(1 << 3)
	listTemplateFoldersResponseFoldersItemLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type ListTemplateFoldersResponseFoldersItemLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *ListTemplateFoldersResponseFoldersItemLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (l *ListTemplateFoldersResponseFoldersItemLinksItem) GetHref() *string {
	if l == nil {
		return nil
	}
	return l.Href
}

func (l *ListTemplateFoldersResponseFoldersItemLinksItem) GetMethod() *ListTemplateFoldersResponseFoldersItemLinksItemMethod {
	if l == nil {
		return nil
	}
	return l.Method
}

func (l *ListTemplateFoldersResponseFoldersItemLinksItem) GetRel() *string {
	if l == nil {
		return nil
	}
	return l.Rel
}

func (l *ListTemplateFoldersResponseFoldersItemLinksItem) GetSchema() *string {
	if l == nil {
		return nil
	}
	return l.Schema
}

func (l *ListTemplateFoldersResponseFoldersItemLinksItem) GetTargetSchema() *string {
	if l == nil {
		return nil
	}
	return l.TargetSchema
}

func (l *ListTemplateFoldersResponseFoldersItemLinksItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListTemplateFoldersResponseFoldersItemLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTemplateFoldersResponseFoldersItemLinksItem) SetHref(href *string) {
	l.Href = href
	l.require(listTemplateFoldersResponseFoldersItemLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTemplateFoldersResponseFoldersItemLinksItem) SetMethod(method *ListTemplateFoldersResponseFoldersItemLinksItemMethod) {
	l.Method = method
	l.require(listTemplateFoldersResponseFoldersItemLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTemplateFoldersResponseFoldersItemLinksItem) SetRel(rel *string) {
	l.Rel = rel
	l.require(listTemplateFoldersResponseFoldersItemLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTemplateFoldersResponseFoldersItemLinksItem) SetSchema(schema *string) {
	l.Schema = schema
	l.require(listTemplateFoldersResponseFoldersItemLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTemplateFoldersResponseFoldersItemLinksItem) SetTargetSchema(targetSchema *string) {
	l.TargetSchema = targetSchema
	l.require(listTemplateFoldersResponseFoldersItemLinksItemFieldTargetSchema)
}

func (l *ListTemplateFoldersResponseFoldersItemLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListTemplateFoldersResponseFoldersItemLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListTemplateFoldersResponseFoldersItemLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListTemplateFoldersResponseFoldersItemLinksItem) MarshalJSON() ([]byte, error) {
	type embed ListTemplateFoldersResponseFoldersItemLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListTemplateFoldersResponseFoldersItemLinksItem) String() string {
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
type ListTemplateFoldersResponseFoldersItemLinksItemMethod string

const (
	ListTemplateFoldersResponseFoldersItemLinksItemMethodGet     ListTemplateFoldersResponseFoldersItemLinksItemMethod = "GET"
	ListTemplateFoldersResponseFoldersItemLinksItemMethodPost    ListTemplateFoldersResponseFoldersItemLinksItemMethod = "POST"
	ListTemplateFoldersResponseFoldersItemLinksItemMethodPut     ListTemplateFoldersResponseFoldersItemLinksItemMethod = "PUT"
	ListTemplateFoldersResponseFoldersItemLinksItemMethodPatch   ListTemplateFoldersResponseFoldersItemLinksItemMethod = "PATCH"
	ListTemplateFoldersResponseFoldersItemLinksItemMethodDelete  ListTemplateFoldersResponseFoldersItemLinksItemMethod = "DELETE"
	ListTemplateFoldersResponseFoldersItemLinksItemMethodOptions ListTemplateFoldersResponseFoldersItemLinksItemMethod = "OPTIONS"
	ListTemplateFoldersResponseFoldersItemLinksItemMethodHead    ListTemplateFoldersResponseFoldersItemLinksItemMethod = "HEAD"
)

func NewListTemplateFoldersResponseFoldersItemLinksItemMethodFromString(s string) (ListTemplateFoldersResponseFoldersItemLinksItemMethod, error) {
	switch s {
	case "GET":
		return ListTemplateFoldersResponseFoldersItemLinksItemMethodGet, nil
	case "POST":
		return ListTemplateFoldersResponseFoldersItemLinksItemMethodPost, nil
	case "PUT":
		return ListTemplateFoldersResponseFoldersItemLinksItemMethodPut, nil
	case "PATCH":
		return ListTemplateFoldersResponseFoldersItemLinksItemMethodPatch, nil
	case "DELETE":
		return ListTemplateFoldersResponseFoldersItemLinksItemMethodDelete, nil
	case "OPTIONS":
		return ListTemplateFoldersResponseFoldersItemLinksItemMethodOptions, nil
	case "HEAD":
		return ListTemplateFoldersResponseFoldersItemLinksItemMethodHead, nil
	}
	var t ListTemplateFoldersResponseFoldersItemLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListTemplateFoldersResponseFoldersItemLinksItemMethod) Ptr() *ListTemplateFoldersResponseFoldersItemLinksItemMethod {
	return &l
}

var (
	listTemplateFoldersResponseLinksItemFieldHref         = big.NewInt(1 << 0)
	listTemplateFoldersResponseLinksItemFieldMethod       = big.NewInt(1 << 1)
	listTemplateFoldersResponseLinksItemFieldRel          = big.NewInt(1 << 2)
	listTemplateFoldersResponseLinksItemFieldSchema       = big.NewInt(1 << 3)
	listTemplateFoldersResponseLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type ListTemplateFoldersResponseLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *ListTemplateFoldersResponseLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (l *ListTemplateFoldersResponseLinksItem) GetHref() *string {
	if l == nil {
		return nil
	}
	return l.Href
}

func (l *ListTemplateFoldersResponseLinksItem) GetMethod() *ListTemplateFoldersResponseLinksItemMethod {
	if l == nil {
		return nil
	}
	return l.Method
}

func (l *ListTemplateFoldersResponseLinksItem) GetRel() *string {
	if l == nil {
		return nil
	}
	return l.Rel
}

func (l *ListTemplateFoldersResponseLinksItem) GetSchema() *string {
	if l == nil {
		return nil
	}
	return l.Schema
}

func (l *ListTemplateFoldersResponseLinksItem) GetTargetSchema() *string {
	if l == nil {
		return nil
	}
	return l.TargetSchema
}

func (l *ListTemplateFoldersResponseLinksItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListTemplateFoldersResponseLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTemplateFoldersResponseLinksItem) SetHref(href *string) {
	l.Href = href
	l.require(listTemplateFoldersResponseLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTemplateFoldersResponseLinksItem) SetMethod(method *ListTemplateFoldersResponseLinksItemMethod) {
	l.Method = method
	l.require(listTemplateFoldersResponseLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTemplateFoldersResponseLinksItem) SetRel(rel *string) {
	l.Rel = rel
	l.require(listTemplateFoldersResponseLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTemplateFoldersResponseLinksItem) SetSchema(schema *string) {
	l.Schema = schema
	l.require(listTemplateFoldersResponseLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListTemplateFoldersResponseLinksItem) SetTargetSchema(targetSchema *string) {
	l.TargetSchema = targetSchema
	l.require(listTemplateFoldersResponseLinksItemFieldTargetSchema)
}

func (l *ListTemplateFoldersResponseLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListTemplateFoldersResponseLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListTemplateFoldersResponseLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListTemplateFoldersResponseLinksItem) MarshalJSON() ([]byte, error) {
	type embed ListTemplateFoldersResponseLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListTemplateFoldersResponseLinksItem) String() string {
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
type ListTemplateFoldersResponseLinksItemMethod string

const (
	ListTemplateFoldersResponseLinksItemMethodGet     ListTemplateFoldersResponseLinksItemMethod = "GET"
	ListTemplateFoldersResponseLinksItemMethodPost    ListTemplateFoldersResponseLinksItemMethod = "POST"
	ListTemplateFoldersResponseLinksItemMethodPut     ListTemplateFoldersResponseLinksItemMethod = "PUT"
	ListTemplateFoldersResponseLinksItemMethodPatch   ListTemplateFoldersResponseLinksItemMethod = "PATCH"
	ListTemplateFoldersResponseLinksItemMethodDelete  ListTemplateFoldersResponseLinksItemMethod = "DELETE"
	ListTemplateFoldersResponseLinksItemMethodOptions ListTemplateFoldersResponseLinksItemMethod = "OPTIONS"
	ListTemplateFoldersResponseLinksItemMethodHead    ListTemplateFoldersResponseLinksItemMethod = "HEAD"
)

func NewListTemplateFoldersResponseLinksItemMethodFromString(s string) (ListTemplateFoldersResponseLinksItemMethod, error) {
	switch s {
	case "GET":
		return ListTemplateFoldersResponseLinksItemMethodGet, nil
	case "POST":
		return ListTemplateFoldersResponseLinksItemMethodPost, nil
	case "PUT":
		return ListTemplateFoldersResponseLinksItemMethodPut, nil
	case "PATCH":
		return ListTemplateFoldersResponseLinksItemMethodPatch, nil
	case "DELETE":
		return ListTemplateFoldersResponseLinksItemMethodDelete, nil
	case "OPTIONS":
		return ListTemplateFoldersResponseLinksItemMethodOptions, nil
	case "HEAD":
		return ListTemplateFoldersResponseLinksItemMethodHead, nil
	}
	var t ListTemplateFoldersResponseLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListTemplateFoldersResponseLinksItemMethod) Ptr() *ListTemplateFoldersResponseLinksItemMethod {
	return &l
}

var (
	updateTemplateFoldersResponseFieldLinks = big.NewInt(1 << 0)
	updateTemplateFoldersResponseFieldCount = big.NewInt(1 << 1)
	updateTemplateFoldersResponseFieldID    = big.NewInt(1 << 2)
	updateTemplateFoldersResponseFieldName  = big.NewInt(1 << 3)
)

// A folder used to organize templates.
type UpdateTemplateFoldersResponse struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*UpdateTemplateFoldersResponseLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// The number of templates in the folder.
	Count *int `json:"count,omitempty" url:"count,omitempty"`
	// A string that uniquely identifies this template folder.
	ID *string `json:"id,omitempty" url:"id,omitempty"`
	// The name of the folder.
	Name *string `json:"name,omitempty" url:"name,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (u *UpdateTemplateFoldersResponse) GetLinks() []*UpdateTemplateFoldersResponseLinksItem {
	if u == nil {
		return nil
	}
	return u.Links
}

func (u *UpdateTemplateFoldersResponse) GetCount() *int {
	if u == nil {
		return nil
	}
	return u.Count
}

func (u *UpdateTemplateFoldersResponse) GetID() *string {
	if u == nil {
		return nil
	}
	return u.ID
}

func (u *UpdateTemplateFoldersResponse) GetName() *string {
	if u == nil {
		return nil
	}
	return u.Name
}

func (u *UpdateTemplateFoldersResponse) GetExtraProperties() map[string]interface{} {
	if u == nil {
		return nil
	}
	return u.extraProperties
}

func (u *UpdateTemplateFoldersResponse) require(field *big.Int) {
	next := new(big.Int)
	if u.explicitFields != nil {
		next.Set(u.explicitFields)
	}
	next.Or(next, field)
	u.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateTemplateFoldersResponse) SetLinks(links []*UpdateTemplateFoldersResponseLinksItem) {
	u.Links = links
	u.require(updateTemplateFoldersResponseFieldLinks)
}

// SetCount sets the Count field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateTemplateFoldersResponse) SetCount(count *int) {
	u.Count = count
	u.require(updateTemplateFoldersResponseFieldCount)
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateTemplateFoldersResponse) SetID(id *string) {
	u.ID = id
	u.require(updateTemplateFoldersResponseFieldID)
}

// SetName sets the Name field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateTemplateFoldersResponse) SetName(name *string) {
	u.Name = name
	u.require(updateTemplateFoldersResponseFieldName)
}

func (u *UpdateTemplateFoldersResponse) UnmarshalJSON(data []byte) error {
	type unmarshaler UpdateTemplateFoldersResponse
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*u = UpdateTemplateFoldersResponse(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *u)
	if err != nil {
		return err
	}
	u.extraProperties = extraProperties
	u.rawJSON = json.RawMessage(data)
	return nil
}

func (u *UpdateTemplateFoldersResponse) MarshalJSON() ([]byte, error) {
	type embed UpdateTemplateFoldersResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*u),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, u.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (u *UpdateTemplateFoldersResponse) String() string {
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
	updateTemplateFoldersResponseLinksItemFieldHref         = big.NewInt(1 << 0)
	updateTemplateFoldersResponseLinksItemFieldMethod       = big.NewInt(1 << 1)
	updateTemplateFoldersResponseLinksItemFieldRel          = big.NewInt(1 << 2)
	updateTemplateFoldersResponseLinksItemFieldSchema       = big.NewInt(1 << 3)
	updateTemplateFoldersResponseLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type UpdateTemplateFoldersResponseLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *UpdateTemplateFoldersResponseLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (u *UpdateTemplateFoldersResponseLinksItem) GetHref() *string {
	if u == nil {
		return nil
	}
	return u.Href
}

func (u *UpdateTemplateFoldersResponseLinksItem) GetMethod() *UpdateTemplateFoldersResponseLinksItemMethod {
	if u == nil {
		return nil
	}
	return u.Method
}

func (u *UpdateTemplateFoldersResponseLinksItem) GetRel() *string {
	if u == nil {
		return nil
	}
	return u.Rel
}

func (u *UpdateTemplateFoldersResponseLinksItem) GetSchema() *string {
	if u == nil {
		return nil
	}
	return u.Schema
}

func (u *UpdateTemplateFoldersResponseLinksItem) GetTargetSchema() *string {
	if u == nil {
		return nil
	}
	return u.TargetSchema
}

func (u *UpdateTemplateFoldersResponseLinksItem) GetExtraProperties() map[string]interface{} {
	if u == nil {
		return nil
	}
	return u.extraProperties
}

func (u *UpdateTemplateFoldersResponseLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if u.explicitFields != nil {
		next.Set(u.explicitFields)
	}
	next.Or(next, field)
	u.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateTemplateFoldersResponseLinksItem) SetHref(href *string) {
	u.Href = href
	u.require(updateTemplateFoldersResponseLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateTemplateFoldersResponseLinksItem) SetMethod(method *UpdateTemplateFoldersResponseLinksItemMethod) {
	u.Method = method
	u.require(updateTemplateFoldersResponseLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateTemplateFoldersResponseLinksItem) SetRel(rel *string) {
	u.Rel = rel
	u.require(updateTemplateFoldersResponseLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateTemplateFoldersResponseLinksItem) SetSchema(schema *string) {
	u.Schema = schema
	u.require(updateTemplateFoldersResponseLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateTemplateFoldersResponseLinksItem) SetTargetSchema(targetSchema *string) {
	u.TargetSchema = targetSchema
	u.require(updateTemplateFoldersResponseLinksItemFieldTargetSchema)
}

func (u *UpdateTemplateFoldersResponseLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler UpdateTemplateFoldersResponseLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*u = UpdateTemplateFoldersResponseLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *u)
	if err != nil {
		return err
	}
	u.extraProperties = extraProperties
	u.rawJSON = json.RawMessage(data)
	return nil
}

func (u *UpdateTemplateFoldersResponseLinksItem) MarshalJSON() ([]byte, error) {
	type embed UpdateTemplateFoldersResponseLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*u),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, u.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (u *UpdateTemplateFoldersResponseLinksItem) String() string {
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

// The HTTP method that should be used when accessing the URL defined in 'href'.
type UpdateTemplateFoldersResponseLinksItemMethod string

const (
	UpdateTemplateFoldersResponseLinksItemMethodGet     UpdateTemplateFoldersResponseLinksItemMethod = "GET"
	UpdateTemplateFoldersResponseLinksItemMethodPost    UpdateTemplateFoldersResponseLinksItemMethod = "POST"
	UpdateTemplateFoldersResponseLinksItemMethodPut     UpdateTemplateFoldersResponseLinksItemMethod = "PUT"
	UpdateTemplateFoldersResponseLinksItemMethodPatch   UpdateTemplateFoldersResponseLinksItemMethod = "PATCH"
	UpdateTemplateFoldersResponseLinksItemMethodDelete  UpdateTemplateFoldersResponseLinksItemMethod = "DELETE"
	UpdateTemplateFoldersResponseLinksItemMethodOptions UpdateTemplateFoldersResponseLinksItemMethod = "OPTIONS"
	UpdateTemplateFoldersResponseLinksItemMethodHead    UpdateTemplateFoldersResponseLinksItemMethod = "HEAD"
)

func NewUpdateTemplateFoldersResponseLinksItemMethodFromString(s string) (UpdateTemplateFoldersResponseLinksItemMethod, error) {
	switch s {
	case "GET":
		return UpdateTemplateFoldersResponseLinksItemMethodGet, nil
	case "POST":
		return UpdateTemplateFoldersResponseLinksItemMethodPost, nil
	case "PUT":
		return UpdateTemplateFoldersResponseLinksItemMethodPut, nil
	case "PATCH":
		return UpdateTemplateFoldersResponseLinksItemMethodPatch, nil
	case "DELETE":
		return UpdateTemplateFoldersResponseLinksItemMethodDelete, nil
	case "OPTIONS":
		return UpdateTemplateFoldersResponseLinksItemMethodOptions, nil
	case "HEAD":
		return UpdateTemplateFoldersResponseLinksItemMethodHead, nil
	}
	var t UpdateTemplateFoldersResponseLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (u UpdateTemplateFoldersResponseLinksItemMethod) Ptr() *UpdateTemplateFoldersResponseLinksItemMethod {
	return &u
}

var (
	updateTemplateFoldersRequestFieldFolderID = big.NewInt(1 << 0)
	updateTemplateFoldersRequestFieldName     = big.NewInt(1 << 1)
)

type UpdateTemplateFoldersRequest struct {
	// The unique id for the template folder.
	FolderID string `json:"-" url:"-"`
	// The name of the folder.
	Name string `json:"name" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (u *UpdateTemplateFoldersRequest) require(field *big.Int) {
	next := new(big.Int)
	if u.explicitFields != nil {
		next.Set(u.explicitFields)
	}
	next.Or(next, field)
	u.explicitFields = next
}

// SetFolderID sets the FolderID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateTemplateFoldersRequest) SetFolderID(folderID string) {
	u.FolderID = folderID
	u.require(updateTemplateFoldersRequestFieldFolderID)
}

// SetName sets the Name field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateTemplateFoldersRequest) SetName(name string) {
	u.Name = name
	u.require(updateTemplateFoldersRequestFieldName)
}

func (u *UpdateTemplateFoldersRequest) UnmarshalJSON(data []byte) error {
	type unmarshaler UpdateTemplateFoldersRequest
	var body unmarshaler
	if err := json.Unmarshal(data, &body); err != nil {
		return err
	}
	*u = UpdateTemplateFoldersRequest(body)
	return nil
}

func (u *UpdateTemplateFoldersRequest) MarshalJSON() ([]byte, error) {
	type embed UpdateTemplateFoldersRequest
	var marshaler = struct {
		embed
	}{
		embed: embed(*u),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, u.explicitFields)
	return json.Marshal(explicitMarshaler)
}
