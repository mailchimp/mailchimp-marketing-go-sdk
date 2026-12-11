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
	createFileFileManagerRequestFieldFileData = big.NewInt(1 << 0)
	createFileFileManagerRequestFieldFolderID = big.NewInt(1 << 1)
	createFileFileManagerRequestFieldName     = big.NewInt(1 << 2)
)

type CreateFileFileManagerRequest struct {
	// The base64-encoded contents of the file.
	FileData string `json:"file_data" url:"-"`
	// The id of the folder.
	FolderID *int `json:"folder_id,omitempty" url:"-"`
	// The name of the file.
	Name string `json:"name" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (c *CreateFileFileManagerRequest) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetFileData sets the FileData field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateFileFileManagerRequest) SetFileData(fileData string) {
	c.FileData = fileData
	c.require(createFileFileManagerRequestFieldFileData)
}

// SetFolderID sets the FolderID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateFileFileManagerRequest) SetFolderID(folderID *int) {
	c.FolderID = folderID
	c.require(createFileFileManagerRequestFieldFolderID)
}

// SetName sets the Name field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateFileFileManagerRequest) SetName(name string) {
	c.Name = name
	c.require(createFileFileManagerRequestFieldName)
}

func (c *CreateFileFileManagerRequest) UnmarshalJSON(data []byte) error {
	type unmarshaler CreateFileFileManagerRequest
	var body unmarshaler
	if err := json.Unmarshal(data, &body); err != nil {
		return err
	}
	*c = CreateFileFileManagerRequest(body)
	return nil
}

func (c *CreateFileFileManagerRequest) MarshalJSON() ([]byte, error) {
	type embed CreateFileFileManagerRequest
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

var (
	createFolderFileManagerRequestFieldName = big.NewInt(1 << 0)
)

type CreateFolderFileManagerRequest struct {
	// The name of the folder.
	Name string `json:"name" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (c *CreateFolderFileManagerRequest) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetName sets the Name field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateFolderFileManagerRequest) SetName(name string) {
	c.Name = name
	c.require(createFolderFileManagerRequestFieldName)
}

func (c *CreateFolderFileManagerRequest) UnmarshalJSON(data []byte) error {
	type unmarshaler CreateFolderFileManagerRequest
	var body unmarshaler
	if err := json.Unmarshal(data, &body); err != nil {
		return err
	}
	*c = CreateFolderFileManagerRequest(body)
	return nil
}

func (c *CreateFolderFileManagerRequest) MarshalJSON() ([]byte, error) {
	type embed CreateFolderFileManagerRequest
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

var (
	deleteFileFileManagerRequestFieldFileID = big.NewInt(1 << 0)
)

type DeleteFileFileManagerRequest struct {
	// The unique id for the File Manager file.
	FileID string `json:"-" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (d *DeleteFileFileManagerRequest) require(field *big.Int) {
	next := new(big.Int)
	if d.explicitFields != nil {
		next.Set(d.explicitFields)
	}
	next.Or(next, field)
	d.explicitFields = next
}

// SetFileID sets the FileID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (d *DeleteFileFileManagerRequest) SetFileID(fileID string) {
	d.FileID = fileID
	d.require(deleteFileFileManagerRequestFieldFileID)
}

var (
	deleteFolderFileManagerRequestFieldFolderID = big.NewInt(1 << 0)
)

type DeleteFolderFileManagerRequest struct {
	// The unique id for the File Manager folder.
	FolderID string `json:"-" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (d *DeleteFolderFileManagerRequest) require(field *big.Int) {
	next := new(big.Int)
	if d.explicitFields != nil {
		next.Set(d.explicitFields)
	}
	next.Or(next, field)
	d.explicitFields = next
}

// SetFolderID sets the FolderID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (d *DeleteFolderFileManagerRequest) SetFolderID(folderID string) {
	d.FolderID = folderID
	d.require(deleteFolderFileManagerRequestFieldFolderID)
}

var (
	getFileFileManagerRequestFieldFileID        = big.NewInt(1 << 0)
	getFileFileManagerRequestFieldFields        = big.NewInt(1 << 1)
	getFileFileManagerRequestFieldExcludeFields = big.NewInt(1 << 2)
)

type GetFileFileManagerRequest struct {
	// The unique id for the File Manager file.
	FileID string `json:"-" url:"-"`
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (g *GetFileFileManagerRequest) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetFileID sets the FileID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetFileFileManagerRequest) SetFileID(fileID string) {
	g.FileID = fileID
	g.require(getFileFileManagerRequestFieldFileID)
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetFileFileManagerRequest) SetFields(fields []*string) {
	g.Fields = fields
	g.require(getFileFileManagerRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetFileFileManagerRequest) SetExcludeFields(excludeFields []*string) {
	g.ExcludeFields = excludeFields
	g.require(getFileFileManagerRequestFieldExcludeFields)
}

var (
	getFolderFileManagerRequestFieldFolderID      = big.NewInt(1 << 0)
	getFolderFileManagerRequestFieldFields        = big.NewInt(1 << 1)
	getFolderFileManagerRequestFieldExcludeFields = big.NewInt(1 << 2)
)

type GetFolderFileManagerRequest struct {
	// The unique id for the File Manager folder.
	FolderID string `json:"-" url:"-"`
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (g *GetFolderFileManagerRequest) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetFolderID sets the FolderID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetFolderFileManagerRequest) SetFolderID(folderID string) {
	g.FolderID = folderID
	g.require(getFolderFileManagerRequestFieldFolderID)
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetFolderFileManagerRequest) SetFields(fields []*string) {
	g.Fields = fields
	g.require(getFolderFileManagerRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetFolderFileManagerRequest) SetExcludeFields(excludeFields []*string) {
	g.ExcludeFields = excludeFields
	g.require(getFolderFileManagerRequestFieldExcludeFields)
}

var (
	listFilesFileManagerRequestFieldFields          = big.NewInt(1 << 0)
	listFilesFileManagerRequestFieldExcludeFields   = big.NewInt(1 << 1)
	listFilesFileManagerRequestFieldCount           = big.NewInt(1 << 2)
	listFilesFileManagerRequestFieldOffset          = big.NewInt(1 << 3)
	listFilesFileManagerRequestFieldType            = big.NewInt(1 << 4)
	listFilesFileManagerRequestFieldCreatedBy       = big.NewInt(1 << 5)
	listFilesFileManagerRequestFieldBeforeCreatedAt = big.NewInt(1 << 6)
	listFilesFileManagerRequestFieldSinceCreatedAt  = big.NewInt(1 << 7)
	listFilesFileManagerRequestFieldSortField       = big.NewInt(1 << 8)
	listFilesFileManagerRequestFieldSortDir         = big.NewInt(1 << 9)
)

type ListFilesFileManagerRequest struct {
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`
	// The number of records to return. Default value is 10. Maximum value is 1000
	Count *int `json:"-" url:"count,omitempty"`
	// Used for [pagination](https://mailchimp.com/developer/marketing/docs/methods-parameters/#pagination), this is the number of records from a collection to skip. Default value is 0.
	Offset *int `json:"-" url:"offset,omitempty"`
	// The file type for the File Manager file.
	Type *string `json:"-" url:"type,omitempty"`
	// The Mailchimp account user who created the File Manager file.
	CreatedBy *string `json:"-" url:"created_by,omitempty"`
	// Restrict the response to files created before the set date. Uses ISO 8601 time format: 2015-10-21T15:41:36+00:00.
	BeforeCreatedAt *string `json:"-" url:"before_created_at,omitempty"`
	// Restrict the response to files created after the set date. Uses ISO 8601 time format: 2015-10-21T15:41:36+00:00.
	SinceCreatedAt *string `json:"-" url:"since_created_at,omitempty"`
	// Returns files sorted by the specified field.
	SortField *ListFilesFileManagerRequestSortField `json:"-" url:"sort_field,omitempty"`
	// Determines the order direction for sorted results.
	SortDir *ListFilesFileManagerRequestSortDir `json:"-" url:"sort_dir,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (l *ListFilesFileManagerRequest) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFilesFileManagerRequest) SetFields(fields []*string) {
	l.Fields = fields
	l.require(listFilesFileManagerRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFilesFileManagerRequest) SetExcludeFields(excludeFields []*string) {
	l.ExcludeFields = excludeFields
	l.require(listFilesFileManagerRequestFieldExcludeFields)
}

// SetCount sets the Count field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFilesFileManagerRequest) SetCount(count *int) {
	l.Count = count
	l.require(listFilesFileManagerRequestFieldCount)
}

// SetOffset sets the Offset field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFilesFileManagerRequest) SetOffset(offset *int) {
	l.Offset = offset
	l.require(listFilesFileManagerRequestFieldOffset)
}

// SetType sets the Type field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFilesFileManagerRequest) SetType(type_ *string) {
	l.Type = type_
	l.require(listFilesFileManagerRequestFieldType)
}

// SetCreatedBy sets the CreatedBy field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFilesFileManagerRequest) SetCreatedBy(createdBy *string) {
	l.CreatedBy = createdBy
	l.require(listFilesFileManagerRequestFieldCreatedBy)
}

// SetBeforeCreatedAt sets the BeforeCreatedAt field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFilesFileManagerRequest) SetBeforeCreatedAt(beforeCreatedAt *string) {
	l.BeforeCreatedAt = beforeCreatedAt
	l.require(listFilesFileManagerRequestFieldBeforeCreatedAt)
}

// SetSinceCreatedAt sets the SinceCreatedAt field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFilesFileManagerRequest) SetSinceCreatedAt(sinceCreatedAt *string) {
	l.SinceCreatedAt = sinceCreatedAt
	l.require(listFilesFileManagerRequestFieldSinceCreatedAt)
}

// SetSortField sets the SortField field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFilesFileManagerRequest) SetSortField(sortField *ListFilesFileManagerRequestSortField) {
	l.SortField = sortField
	l.require(listFilesFileManagerRequestFieldSortField)
}

// SetSortDir sets the SortDir field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFilesFileManagerRequest) SetSortDir(sortDir *ListFilesFileManagerRequestSortDir) {
	l.SortDir = sortDir
	l.require(listFilesFileManagerRequestFieldSortDir)
}

var (
	listFolderFilesFileManagerRequestFieldFolderID        = big.NewInt(1 << 0)
	listFolderFilesFileManagerRequestFieldFields          = big.NewInt(1 << 1)
	listFolderFilesFileManagerRequestFieldExcludeFields   = big.NewInt(1 << 2)
	listFolderFilesFileManagerRequestFieldCount           = big.NewInt(1 << 3)
	listFolderFilesFileManagerRequestFieldOffset          = big.NewInt(1 << 4)
	listFolderFilesFileManagerRequestFieldType            = big.NewInt(1 << 5)
	listFolderFilesFileManagerRequestFieldCreatedBy       = big.NewInt(1 << 6)
	listFolderFilesFileManagerRequestFieldBeforeCreatedAt = big.NewInt(1 << 7)
	listFolderFilesFileManagerRequestFieldSinceCreatedAt  = big.NewInt(1 << 8)
	listFolderFilesFileManagerRequestFieldSortField       = big.NewInt(1 << 9)
	listFolderFilesFileManagerRequestFieldSortDir         = big.NewInt(1 << 10)
)

type ListFolderFilesFileManagerRequest struct {
	// The unique id for the File Manager folder.
	FolderID string `json:"-" url:"-"`
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`
	// The number of records to return. Default value is 10. Maximum value is 1000
	Count *int `json:"-" url:"count,omitempty"`
	// Used for [pagination](https://mailchimp.com/developer/marketing/docs/methods-parameters/#pagination), this is the number of records from a collection to skip. Default value is 0.
	Offset *int `json:"-" url:"offset,omitempty"`
	// The file type for the File Manager file.
	Type *string `json:"-" url:"type,omitempty"`
	// The Mailchimp account user who created the File Manager file.
	CreatedBy *string `json:"-" url:"created_by,omitempty"`
	// Restrict the response to files created before the set date. Uses ISO 8601 time format: 2015-10-21T15:41:36+00:00.
	BeforeCreatedAt *string `json:"-" url:"before_created_at,omitempty"`
	// Restrict the response to files created after the set date. Uses ISO 8601 time format: 2015-10-21T15:41:36+00:00.
	SinceCreatedAt *string `json:"-" url:"since_created_at,omitempty"`
	// Returns files sorted by the specified field.
	SortField *ListFolderFilesFileManagerRequestSortField `json:"-" url:"sort_field,omitempty"`
	// Determines the order direction for sorted results.
	SortDir *ListFolderFilesFileManagerRequestSortDir `json:"-" url:"sort_dir,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (l *ListFolderFilesFileManagerRequest) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetFolderID sets the FolderID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFolderFilesFileManagerRequest) SetFolderID(folderID string) {
	l.FolderID = folderID
	l.require(listFolderFilesFileManagerRequestFieldFolderID)
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFolderFilesFileManagerRequest) SetFields(fields []*string) {
	l.Fields = fields
	l.require(listFolderFilesFileManagerRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFolderFilesFileManagerRequest) SetExcludeFields(excludeFields []*string) {
	l.ExcludeFields = excludeFields
	l.require(listFolderFilesFileManagerRequestFieldExcludeFields)
}

// SetCount sets the Count field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFolderFilesFileManagerRequest) SetCount(count *int) {
	l.Count = count
	l.require(listFolderFilesFileManagerRequestFieldCount)
}

// SetOffset sets the Offset field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFolderFilesFileManagerRequest) SetOffset(offset *int) {
	l.Offset = offset
	l.require(listFolderFilesFileManagerRequestFieldOffset)
}

// SetType sets the Type field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFolderFilesFileManagerRequest) SetType(type_ *string) {
	l.Type = type_
	l.require(listFolderFilesFileManagerRequestFieldType)
}

// SetCreatedBy sets the CreatedBy field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFolderFilesFileManagerRequest) SetCreatedBy(createdBy *string) {
	l.CreatedBy = createdBy
	l.require(listFolderFilesFileManagerRequestFieldCreatedBy)
}

// SetBeforeCreatedAt sets the BeforeCreatedAt field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFolderFilesFileManagerRequest) SetBeforeCreatedAt(beforeCreatedAt *string) {
	l.BeforeCreatedAt = beforeCreatedAt
	l.require(listFolderFilesFileManagerRequestFieldBeforeCreatedAt)
}

// SetSinceCreatedAt sets the SinceCreatedAt field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFolderFilesFileManagerRequest) SetSinceCreatedAt(sinceCreatedAt *string) {
	l.SinceCreatedAt = sinceCreatedAt
	l.require(listFolderFilesFileManagerRequestFieldSinceCreatedAt)
}

// SetSortField sets the SortField field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFolderFilesFileManagerRequest) SetSortField(sortField *ListFolderFilesFileManagerRequestSortField) {
	l.SortField = sortField
	l.require(listFolderFilesFileManagerRequestFieldSortField)
}

// SetSortDir sets the SortDir field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFolderFilesFileManagerRequest) SetSortDir(sortDir *ListFolderFilesFileManagerRequestSortDir) {
	l.SortDir = sortDir
	l.require(listFolderFilesFileManagerRequestFieldSortDir)
}

var (
	listFoldersFileManagerRequestFieldFields          = big.NewInt(1 << 0)
	listFoldersFileManagerRequestFieldExcludeFields   = big.NewInt(1 << 1)
	listFoldersFileManagerRequestFieldCount           = big.NewInt(1 << 2)
	listFoldersFileManagerRequestFieldOffset          = big.NewInt(1 << 3)
	listFoldersFileManagerRequestFieldCreatedBy       = big.NewInt(1 << 4)
	listFoldersFileManagerRequestFieldBeforeCreatedAt = big.NewInt(1 << 5)
	listFoldersFileManagerRequestFieldSinceCreatedAt  = big.NewInt(1 << 6)
)

type ListFoldersFileManagerRequest struct {
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`
	// The number of records to return. Default value is 10. Maximum value is 1000
	Count *int `json:"-" url:"count,omitempty"`
	// Used for [pagination](https://mailchimp.com/developer/marketing/docs/methods-parameters/#pagination), this is the number of records from a collection to skip. Default value is 0.
	Offset *int `json:"-" url:"offset,omitempty"`
	// The Mailchimp account user who created the File Manager file.
	CreatedBy *string `json:"-" url:"created_by,omitempty"`
	// Restrict the response to files created before the set date. Uses ISO 8601 time format: 2015-10-21T15:41:36+00:00.
	BeforeCreatedAt *string `json:"-" url:"before_created_at,omitempty"`
	// Restrict the response to files created after the set date. Uses ISO 8601 time format: 2015-10-21T15:41:36+00:00.
	SinceCreatedAt *string `json:"-" url:"since_created_at,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (l *ListFoldersFileManagerRequest) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFoldersFileManagerRequest) SetFields(fields []*string) {
	l.Fields = fields
	l.require(listFoldersFileManagerRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFoldersFileManagerRequest) SetExcludeFields(excludeFields []*string) {
	l.ExcludeFields = excludeFields
	l.require(listFoldersFileManagerRequestFieldExcludeFields)
}

// SetCount sets the Count field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFoldersFileManagerRequest) SetCount(count *int) {
	l.Count = count
	l.require(listFoldersFileManagerRequestFieldCount)
}

// SetOffset sets the Offset field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFoldersFileManagerRequest) SetOffset(offset *int) {
	l.Offset = offset
	l.require(listFoldersFileManagerRequestFieldOffset)
}

// SetCreatedBy sets the CreatedBy field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFoldersFileManagerRequest) SetCreatedBy(createdBy *string) {
	l.CreatedBy = createdBy
	l.require(listFoldersFileManagerRequestFieldCreatedBy)
}

// SetBeforeCreatedAt sets the BeforeCreatedAt field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFoldersFileManagerRequest) SetBeforeCreatedAt(beforeCreatedAt *string) {
	l.BeforeCreatedAt = beforeCreatedAt
	l.require(listFoldersFileManagerRequestFieldBeforeCreatedAt)
}

// SetSinceCreatedAt sets the SinceCreatedAt field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFoldersFileManagerRequest) SetSinceCreatedAt(sinceCreatedAt *string) {
	l.SinceCreatedAt = sinceCreatedAt
	l.require(listFoldersFileManagerRequestFieldSinceCreatedAt)
}

var (
	galleryFileFieldLinks        = big.NewInt(1 << 0)
	galleryFileFieldCreatedAt    = big.NewInt(1 << 1)
	galleryFileFieldCreatedBy    = big.NewInt(1 << 2)
	galleryFileFieldFolderID     = big.NewInt(1 << 3)
	galleryFileFieldFullSizeURL  = big.NewInt(1 << 4)
	galleryFileFieldHeight       = big.NewInt(1 << 5)
	galleryFileFieldID           = big.NewInt(1 << 6)
	galleryFileFieldName         = big.NewInt(1 << 7)
	galleryFileFieldSize         = big.NewInt(1 << 8)
	galleryFileFieldThumbnailURL = big.NewInt(1 << 9)
	galleryFileFieldType         = big.NewInt(1 << 10)
	galleryFileFieldWidth        = big.NewInt(1 << 11)
)

// An individual file listed in the File Manager.
type GalleryFile struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*GalleryFileLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// The date and time a file was added to the File Manager in ISO 8601 format.
	CreatedAt *time.Time `json:"created_at,omitempty" url:"created_at,omitempty"`
	// The username of the profile that uploaded the file.
	CreatedBy *string `json:"created_by,omitempty" url:"created_by,omitempty"`
	// The id of the folder.
	FolderID *int `json:"folder_id,omitempty" url:"folder_id,omitempty"`
	// The url of the full-size file.
	FullSizeURL *string `json:"full_size_url,omitempty" url:"full_size_url,omitempty"`
	// The height of an image.
	Height *int `json:"height,omitempty" url:"height,omitempty"`
	// The unique id of the file.
	ID *int `json:"id,omitempty" url:"id,omitempty"`
	// The name of the file.
	Name *string `json:"name,omitempty" url:"name,omitempty"`
	// The size of the file in bytes.
	Size *int `json:"size,omitempty" url:"size,omitempty"`
	// The url of the thumbnail preview.
	ThumbnailURL *string `json:"thumbnail_url,omitempty" url:"thumbnail_url,omitempty"`
	// The type of file in the File Manager.
	Type *GalleryFileType `json:"type,omitempty" url:"type,omitempty"`
	// The width of the image.
	Width *int `json:"width,omitempty" url:"width,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (g *GalleryFile) GetLinks() []*GalleryFileLinksItem {
	if g == nil {
		return nil
	}
	return g.Links
}

func (g *GalleryFile) GetCreatedAt() *time.Time {
	if g == nil {
		return nil
	}
	return g.CreatedAt
}

func (g *GalleryFile) GetCreatedBy() *string {
	if g == nil {
		return nil
	}
	return g.CreatedBy
}

func (g *GalleryFile) GetFolderID() *int {
	if g == nil {
		return nil
	}
	return g.FolderID
}

func (g *GalleryFile) GetFullSizeURL() *string {
	if g == nil {
		return nil
	}
	return g.FullSizeURL
}

func (g *GalleryFile) GetHeight() *int {
	if g == nil {
		return nil
	}
	return g.Height
}

func (g *GalleryFile) GetID() *int {
	if g == nil {
		return nil
	}
	return g.ID
}

func (g *GalleryFile) GetName() *string {
	if g == nil {
		return nil
	}
	return g.Name
}

func (g *GalleryFile) GetSize() *int {
	if g == nil {
		return nil
	}
	return g.Size
}

func (g *GalleryFile) GetThumbnailURL() *string {
	if g == nil {
		return nil
	}
	return g.ThumbnailURL
}

func (g *GalleryFile) GetType() *GalleryFileType {
	if g == nil {
		return nil
	}
	return g.Type
}

func (g *GalleryFile) GetWidth() *int {
	if g == nil {
		return nil
	}
	return g.Width
}

func (g *GalleryFile) GetExtraProperties() map[string]interface{} {
	if g == nil {
		return nil
	}
	return g.extraProperties
}

func (g *GalleryFile) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GalleryFile) SetLinks(links []*GalleryFileLinksItem) {
	g.Links = links
	g.require(galleryFileFieldLinks)
}

// SetCreatedAt sets the CreatedAt field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GalleryFile) SetCreatedAt(createdAt *time.Time) {
	g.CreatedAt = createdAt
	g.require(galleryFileFieldCreatedAt)
}

// SetCreatedBy sets the CreatedBy field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GalleryFile) SetCreatedBy(createdBy *string) {
	g.CreatedBy = createdBy
	g.require(galleryFileFieldCreatedBy)
}

// SetFolderID sets the FolderID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GalleryFile) SetFolderID(folderID *int) {
	g.FolderID = folderID
	g.require(galleryFileFieldFolderID)
}

// SetFullSizeURL sets the FullSizeURL field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GalleryFile) SetFullSizeURL(fullSizeURL *string) {
	g.FullSizeURL = fullSizeURL
	g.require(galleryFileFieldFullSizeURL)
}

// SetHeight sets the Height field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GalleryFile) SetHeight(height *int) {
	g.Height = height
	g.require(galleryFileFieldHeight)
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GalleryFile) SetID(id *int) {
	g.ID = id
	g.require(galleryFileFieldID)
}

// SetName sets the Name field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GalleryFile) SetName(name *string) {
	g.Name = name
	g.require(galleryFileFieldName)
}

// SetSize sets the Size field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GalleryFile) SetSize(size *int) {
	g.Size = size
	g.require(galleryFileFieldSize)
}

// SetThumbnailURL sets the ThumbnailURL field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GalleryFile) SetThumbnailURL(thumbnailURL *string) {
	g.ThumbnailURL = thumbnailURL
	g.require(galleryFileFieldThumbnailURL)
}

// SetType sets the Type field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GalleryFile) SetType(type_ *GalleryFileType) {
	g.Type = type_
	g.require(galleryFileFieldType)
}

// SetWidth sets the Width field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GalleryFile) SetWidth(width *int) {
	g.Width = width
	g.require(galleryFileFieldWidth)
}

func (g *GalleryFile) UnmarshalJSON(data []byte) error {
	type embed GalleryFile
	var unmarshaler = struct {
		embed
		CreatedAt *internal.DateTime `json:"created_at,omitempty"`
	}{
		embed: embed(*g),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*g = GalleryFile(unmarshaler.embed)
	g.CreatedAt = unmarshaler.CreatedAt.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *g)
	if err != nil {
		return err
	}
	g.extraProperties = extraProperties
	g.rawJSON = json.RawMessage(data)
	return nil
}

func (g *GalleryFile) MarshalJSON() ([]byte, error) {
	type embed GalleryFile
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

func (g *GalleryFile) String() string {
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
	galleryFileLinksItemFieldHref         = big.NewInt(1 << 0)
	galleryFileLinksItemFieldMethod       = big.NewInt(1 << 1)
	galleryFileLinksItemFieldRel          = big.NewInt(1 << 2)
	galleryFileLinksItemFieldSchema       = big.NewInt(1 << 3)
	galleryFileLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type GalleryFileLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *GalleryFileLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (g *GalleryFileLinksItem) GetHref() *string {
	if g == nil {
		return nil
	}
	return g.Href
}

func (g *GalleryFileLinksItem) GetMethod() *GalleryFileLinksItemMethod {
	if g == nil {
		return nil
	}
	return g.Method
}

func (g *GalleryFileLinksItem) GetRel() *string {
	if g == nil {
		return nil
	}
	return g.Rel
}

func (g *GalleryFileLinksItem) GetSchema() *string {
	if g == nil {
		return nil
	}
	return g.Schema
}

func (g *GalleryFileLinksItem) GetTargetSchema() *string {
	if g == nil {
		return nil
	}
	return g.TargetSchema
}

func (g *GalleryFileLinksItem) GetExtraProperties() map[string]interface{} {
	if g == nil {
		return nil
	}
	return g.extraProperties
}

func (g *GalleryFileLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GalleryFileLinksItem) SetHref(href *string) {
	g.Href = href
	g.require(galleryFileLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GalleryFileLinksItem) SetMethod(method *GalleryFileLinksItemMethod) {
	g.Method = method
	g.require(galleryFileLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GalleryFileLinksItem) SetRel(rel *string) {
	g.Rel = rel
	g.require(galleryFileLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GalleryFileLinksItem) SetSchema(schema *string) {
	g.Schema = schema
	g.require(galleryFileLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GalleryFileLinksItem) SetTargetSchema(targetSchema *string) {
	g.TargetSchema = targetSchema
	g.require(galleryFileLinksItemFieldTargetSchema)
}

func (g *GalleryFileLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler GalleryFileLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*g = GalleryFileLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *g)
	if err != nil {
		return err
	}
	g.extraProperties = extraProperties
	g.rawJSON = json.RawMessage(data)
	return nil
}

func (g *GalleryFileLinksItem) MarshalJSON() ([]byte, error) {
	type embed GalleryFileLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*g),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, g.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (g *GalleryFileLinksItem) String() string {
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
type GalleryFileLinksItemMethod string

const (
	GalleryFileLinksItemMethodGet     GalleryFileLinksItemMethod = "GET"
	GalleryFileLinksItemMethodPost    GalleryFileLinksItemMethod = "POST"
	GalleryFileLinksItemMethodPut     GalleryFileLinksItemMethod = "PUT"
	GalleryFileLinksItemMethodPatch   GalleryFileLinksItemMethod = "PATCH"
	GalleryFileLinksItemMethodDelete  GalleryFileLinksItemMethod = "DELETE"
	GalleryFileLinksItemMethodOptions GalleryFileLinksItemMethod = "OPTIONS"
	GalleryFileLinksItemMethodHead    GalleryFileLinksItemMethod = "HEAD"
)

func NewGalleryFileLinksItemMethodFromString(s string) (GalleryFileLinksItemMethod, error) {
	switch s {
	case "GET":
		return GalleryFileLinksItemMethodGet, nil
	case "POST":
		return GalleryFileLinksItemMethodPost, nil
	case "PUT":
		return GalleryFileLinksItemMethodPut, nil
	case "PATCH":
		return GalleryFileLinksItemMethodPatch, nil
	case "DELETE":
		return GalleryFileLinksItemMethodDelete, nil
	case "OPTIONS":
		return GalleryFileLinksItemMethodOptions, nil
	case "HEAD":
		return GalleryFileLinksItemMethodHead, nil
	}
	var t GalleryFileLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (g GalleryFileLinksItemMethod) Ptr() *GalleryFileLinksItemMethod {
	return &g
}

// The type of file in the File Manager.
type GalleryFileType string

const (
	GalleryFileTypeImage GalleryFileType = "image"
	GalleryFileTypeFile  GalleryFileType = "file"
)

func NewGalleryFileTypeFromString(s string) (GalleryFileType, error) {
	switch s {
	case "image":
		return GalleryFileTypeImage, nil
	case "file":
		return GalleryFileTypeFile, nil
	}
	var t GalleryFileType
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (g GalleryFileType) Ptr() *GalleryFileType {
	return &g
}

var (
	createFolderFileManagerResponseFieldLinks     = big.NewInt(1 << 0)
	createFolderFileManagerResponseFieldCreatedAt = big.NewInt(1 << 1)
	createFolderFileManagerResponseFieldCreatedBy = big.NewInt(1 << 2)
	createFolderFileManagerResponseFieldFileCount = big.NewInt(1 << 3)
	createFolderFileManagerResponseFieldID        = big.NewInt(1 << 4)
	createFolderFileManagerResponseFieldName      = big.NewInt(1 << 5)
)

// An individual folder listed in the File Manager.
type CreateFolderFileManagerResponse struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*CreateFolderFileManagerResponseLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// The date and time a file was added to the File Manager in ISO 8601 format.
	CreatedAt *time.Time `json:"created_at,omitempty" url:"created_at,omitempty"`
	// The username of the profile that created the folder.
	CreatedBy *string `json:"created_by,omitempty" url:"created_by,omitempty"`
	// The number of files in the folder.
	FileCount *int `json:"file_count,omitempty" url:"file_count,omitempty"`
	// The unique id for the folder.
	ID *int `json:"id,omitempty" url:"id,omitempty"`
	// The name of the folder.
	Name *string `json:"name,omitempty" url:"name,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CreateFolderFileManagerResponse) GetLinks() []*CreateFolderFileManagerResponseLinksItem {
	if c == nil {
		return nil
	}
	return c.Links
}

func (c *CreateFolderFileManagerResponse) GetCreatedAt() *time.Time {
	if c == nil {
		return nil
	}
	return c.CreatedAt
}

func (c *CreateFolderFileManagerResponse) GetCreatedBy() *string {
	if c == nil {
		return nil
	}
	return c.CreatedBy
}

func (c *CreateFolderFileManagerResponse) GetFileCount() *int {
	if c == nil {
		return nil
	}
	return c.FileCount
}

func (c *CreateFolderFileManagerResponse) GetID() *int {
	if c == nil {
		return nil
	}
	return c.ID
}

func (c *CreateFolderFileManagerResponse) GetName() *string {
	if c == nil {
		return nil
	}
	return c.Name
}

func (c *CreateFolderFileManagerResponse) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CreateFolderFileManagerResponse) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateFolderFileManagerResponse) SetLinks(links []*CreateFolderFileManagerResponseLinksItem) {
	c.Links = links
	c.require(createFolderFileManagerResponseFieldLinks)
}

// SetCreatedAt sets the CreatedAt field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateFolderFileManagerResponse) SetCreatedAt(createdAt *time.Time) {
	c.CreatedAt = createdAt
	c.require(createFolderFileManagerResponseFieldCreatedAt)
}

// SetCreatedBy sets the CreatedBy field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateFolderFileManagerResponse) SetCreatedBy(createdBy *string) {
	c.CreatedBy = createdBy
	c.require(createFolderFileManagerResponseFieldCreatedBy)
}

// SetFileCount sets the FileCount field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateFolderFileManagerResponse) SetFileCount(fileCount *int) {
	c.FileCount = fileCount
	c.require(createFolderFileManagerResponseFieldFileCount)
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateFolderFileManagerResponse) SetID(id *int) {
	c.ID = id
	c.require(createFolderFileManagerResponseFieldID)
}

// SetName sets the Name field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateFolderFileManagerResponse) SetName(name *string) {
	c.Name = name
	c.require(createFolderFileManagerResponseFieldName)
}

func (c *CreateFolderFileManagerResponse) UnmarshalJSON(data []byte) error {
	type embed CreateFolderFileManagerResponse
	var unmarshaler = struct {
		embed
		CreatedAt *internal.DateTime `json:"created_at,omitempty"`
	}{
		embed: embed(*c),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*c = CreateFolderFileManagerResponse(unmarshaler.embed)
	c.CreatedAt = unmarshaler.CreatedAt.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CreateFolderFileManagerResponse) MarshalJSON() ([]byte, error) {
	type embed CreateFolderFileManagerResponse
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

func (c *CreateFolderFileManagerResponse) String() string {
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
	createFolderFileManagerResponseLinksItemFieldHref         = big.NewInt(1 << 0)
	createFolderFileManagerResponseLinksItemFieldMethod       = big.NewInt(1 << 1)
	createFolderFileManagerResponseLinksItemFieldRel          = big.NewInt(1 << 2)
	createFolderFileManagerResponseLinksItemFieldSchema       = big.NewInt(1 << 3)
	createFolderFileManagerResponseLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type CreateFolderFileManagerResponseLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *CreateFolderFileManagerResponseLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (c *CreateFolderFileManagerResponseLinksItem) GetHref() *string {
	if c == nil {
		return nil
	}
	return c.Href
}

func (c *CreateFolderFileManagerResponseLinksItem) GetMethod() *CreateFolderFileManagerResponseLinksItemMethod {
	if c == nil {
		return nil
	}
	return c.Method
}

func (c *CreateFolderFileManagerResponseLinksItem) GetRel() *string {
	if c == nil {
		return nil
	}
	return c.Rel
}

func (c *CreateFolderFileManagerResponseLinksItem) GetSchema() *string {
	if c == nil {
		return nil
	}
	return c.Schema
}

func (c *CreateFolderFileManagerResponseLinksItem) GetTargetSchema() *string {
	if c == nil {
		return nil
	}
	return c.TargetSchema
}

func (c *CreateFolderFileManagerResponseLinksItem) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CreateFolderFileManagerResponseLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateFolderFileManagerResponseLinksItem) SetHref(href *string) {
	c.Href = href
	c.require(createFolderFileManagerResponseLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateFolderFileManagerResponseLinksItem) SetMethod(method *CreateFolderFileManagerResponseLinksItemMethod) {
	c.Method = method
	c.require(createFolderFileManagerResponseLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateFolderFileManagerResponseLinksItem) SetRel(rel *string) {
	c.Rel = rel
	c.require(createFolderFileManagerResponseLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateFolderFileManagerResponseLinksItem) SetSchema(schema *string) {
	c.Schema = schema
	c.require(createFolderFileManagerResponseLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateFolderFileManagerResponseLinksItem) SetTargetSchema(targetSchema *string) {
	c.TargetSchema = targetSchema
	c.require(createFolderFileManagerResponseLinksItemFieldTargetSchema)
}

func (c *CreateFolderFileManagerResponseLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler CreateFolderFileManagerResponseLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CreateFolderFileManagerResponseLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CreateFolderFileManagerResponseLinksItem) MarshalJSON() ([]byte, error) {
	type embed CreateFolderFileManagerResponseLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CreateFolderFileManagerResponseLinksItem) String() string {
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
type CreateFolderFileManagerResponseLinksItemMethod string

const (
	CreateFolderFileManagerResponseLinksItemMethodGet     CreateFolderFileManagerResponseLinksItemMethod = "GET"
	CreateFolderFileManagerResponseLinksItemMethodPost    CreateFolderFileManagerResponseLinksItemMethod = "POST"
	CreateFolderFileManagerResponseLinksItemMethodPut     CreateFolderFileManagerResponseLinksItemMethod = "PUT"
	CreateFolderFileManagerResponseLinksItemMethodPatch   CreateFolderFileManagerResponseLinksItemMethod = "PATCH"
	CreateFolderFileManagerResponseLinksItemMethodDelete  CreateFolderFileManagerResponseLinksItemMethod = "DELETE"
	CreateFolderFileManagerResponseLinksItemMethodOptions CreateFolderFileManagerResponseLinksItemMethod = "OPTIONS"
	CreateFolderFileManagerResponseLinksItemMethodHead    CreateFolderFileManagerResponseLinksItemMethod = "HEAD"
)

func NewCreateFolderFileManagerResponseLinksItemMethodFromString(s string) (CreateFolderFileManagerResponseLinksItemMethod, error) {
	switch s {
	case "GET":
		return CreateFolderFileManagerResponseLinksItemMethodGet, nil
	case "POST":
		return CreateFolderFileManagerResponseLinksItemMethodPost, nil
	case "PUT":
		return CreateFolderFileManagerResponseLinksItemMethodPut, nil
	case "PATCH":
		return CreateFolderFileManagerResponseLinksItemMethodPatch, nil
	case "DELETE":
		return CreateFolderFileManagerResponseLinksItemMethodDelete, nil
	case "OPTIONS":
		return CreateFolderFileManagerResponseLinksItemMethodOptions, nil
	case "HEAD":
		return CreateFolderFileManagerResponseLinksItemMethodHead, nil
	}
	var t CreateFolderFileManagerResponseLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (c CreateFolderFileManagerResponseLinksItemMethod) Ptr() *CreateFolderFileManagerResponseLinksItemMethod {
	return &c
}

var (
	getFolderFileManagerResponseFieldLinks     = big.NewInt(1 << 0)
	getFolderFileManagerResponseFieldCreatedAt = big.NewInt(1 << 1)
	getFolderFileManagerResponseFieldCreatedBy = big.NewInt(1 << 2)
	getFolderFileManagerResponseFieldFileCount = big.NewInt(1 << 3)
	getFolderFileManagerResponseFieldID        = big.NewInt(1 << 4)
	getFolderFileManagerResponseFieldName      = big.NewInt(1 << 5)
)

// An individual folder listed in the File Manager.
type GetFolderFileManagerResponse struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*GetFolderFileManagerResponseLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// The date and time a file was added to the File Manager in ISO 8601 format.
	CreatedAt *time.Time `json:"created_at,omitempty" url:"created_at,omitempty"`
	// The username of the profile that created the folder.
	CreatedBy *string `json:"created_by,omitempty" url:"created_by,omitempty"`
	// The number of files in the folder.
	FileCount *int `json:"file_count,omitempty" url:"file_count,omitempty"`
	// The unique id for the folder.
	ID *int `json:"id,omitempty" url:"id,omitempty"`
	// The name of the folder.
	Name *string `json:"name,omitempty" url:"name,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (g *GetFolderFileManagerResponse) GetLinks() []*GetFolderFileManagerResponseLinksItem {
	if g == nil {
		return nil
	}
	return g.Links
}

func (g *GetFolderFileManagerResponse) GetCreatedAt() *time.Time {
	if g == nil {
		return nil
	}
	return g.CreatedAt
}

func (g *GetFolderFileManagerResponse) GetCreatedBy() *string {
	if g == nil {
		return nil
	}
	return g.CreatedBy
}

func (g *GetFolderFileManagerResponse) GetFileCount() *int {
	if g == nil {
		return nil
	}
	return g.FileCount
}

func (g *GetFolderFileManagerResponse) GetID() *int {
	if g == nil {
		return nil
	}
	return g.ID
}

func (g *GetFolderFileManagerResponse) GetName() *string {
	if g == nil {
		return nil
	}
	return g.Name
}

func (g *GetFolderFileManagerResponse) GetExtraProperties() map[string]interface{} {
	if g == nil {
		return nil
	}
	return g.extraProperties
}

func (g *GetFolderFileManagerResponse) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetFolderFileManagerResponse) SetLinks(links []*GetFolderFileManagerResponseLinksItem) {
	g.Links = links
	g.require(getFolderFileManagerResponseFieldLinks)
}

// SetCreatedAt sets the CreatedAt field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetFolderFileManagerResponse) SetCreatedAt(createdAt *time.Time) {
	g.CreatedAt = createdAt
	g.require(getFolderFileManagerResponseFieldCreatedAt)
}

// SetCreatedBy sets the CreatedBy field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetFolderFileManagerResponse) SetCreatedBy(createdBy *string) {
	g.CreatedBy = createdBy
	g.require(getFolderFileManagerResponseFieldCreatedBy)
}

// SetFileCount sets the FileCount field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetFolderFileManagerResponse) SetFileCount(fileCount *int) {
	g.FileCount = fileCount
	g.require(getFolderFileManagerResponseFieldFileCount)
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetFolderFileManagerResponse) SetID(id *int) {
	g.ID = id
	g.require(getFolderFileManagerResponseFieldID)
}

// SetName sets the Name field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetFolderFileManagerResponse) SetName(name *string) {
	g.Name = name
	g.require(getFolderFileManagerResponseFieldName)
}

func (g *GetFolderFileManagerResponse) UnmarshalJSON(data []byte) error {
	type embed GetFolderFileManagerResponse
	var unmarshaler = struct {
		embed
		CreatedAt *internal.DateTime `json:"created_at,omitempty"`
	}{
		embed: embed(*g),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*g = GetFolderFileManagerResponse(unmarshaler.embed)
	g.CreatedAt = unmarshaler.CreatedAt.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *g)
	if err != nil {
		return err
	}
	g.extraProperties = extraProperties
	g.rawJSON = json.RawMessage(data)
	return nil
}

func (g *GetFolderFileManagerResponse) MarshalJSON() ([]byte, error) {
	type embed GetFolderFileManagerResponse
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

func (g *GetFolderFileManagerResponse) String() string {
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
	getFolderFileManagerResponseLinksItemFieldHref         = big.NewInt(1 << 0)
	getFolderFileManagerResponseLinksItemFieldMethod       = big.NewInt(1 << 1)
	getFolderFileManagerResponseLinksItemFieldRel          = big.NewInt(1 << 2)
	getFolderFileManagerResponseLinksItemFieldSchema       = big.NewInt(1 << 3)
	getFolderFileManagerResponseLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type GetFolderFileManagerResponseLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *GetFolderFileManagerResponseLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (g *GetFolderFileManagerResponseLinksItem) GetHref() *string {
	if g == nil {
		return nil
	}
	return g.Href
}

func (g *GetFolderFileManagerResponseLinksItem) GetMethod() *GetFolderFileManagerResponseLinksItemMethod {
	if g == nil {
		return nil
	}
	return g.Method
}

func (g *GetFolderFileManagerResponseLinksItem) GetRel() *string {
	if g == nil {
		return nil
	}
	return g.Rel
}

func (g *GetFolderFileManagerResponseLinksItem) GetSchema() *string {
	if g == nil {
		return nil
	}
	return g.Schema
}

func (g *GetFolderFileManagerResponseLinksItem) GetTargetSchema() *string {
	if g == nil {
		return nil
	}
	return g.TargetSchema
}

func (g *GetFolderFileManagerResponseLinksItem) GetExtraProperties() map[string]interface{} {
	if g == nil {
		return nil
	}
	return g.extraProperties
}

func (g *GetFolderFileManagerResponseLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetFolderFileManagerResponseLinksItem) SetHref(href *string) {
	g.Href = href
	g.require(getFolderFileManagerResponseLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetFolderFileManagerResponseLinksItem) SetMethod(method *GetFolderFileManagerResponseLinksItemMethod) {
	g.Method = method
	g.require(getFolderFileManagerResponseLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetFolderFileManagerResponseLinksItem) SetRel(rel *string) {
	g.Rel = rel
	g.require(getFolderFileManagerResponseLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetFolderFileManagerResponseLinksItem) SetSchema(schema *string) {
	g.Schema = schema
	g.require(getFolderFileManagerResponseLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetFolderFileManagerResponseLinksItem) SetTargetSchema(targetSchema *string) {
	g.TargetSchema = targetSchema
	g.require(getFolderFileManagerResponseLinksItemFieldTargetSchema)
}

func (g *GetFolderFileManagerResponseLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler GetFolderFileManagerResponseLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*g = GetFolderFileManagerResponseLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *g)
	if err != nil {
		return err
	}
	g.extraProperties = extraProperties
	g.rawJSON = json.RawMessage(data)
	return nil
}

func (g *GetFolderFileManagerResponseLinksItem) MarshalJSON() ([]byte, error) {
	type embed GetFolderFileManagerResponseLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*g),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, g.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (g *GetFolderFileManagerResponseLinksItem) String() string {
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
type GetFolderFileManagerResponseLinksItemMethod string

const (
	GetFolderFileManagerResponseLinksItemMethodGet     GetFolderFileManagerResponseLinksItemMethod = "GET"
	GetFolderFileManagerResponseLinksItemMethodPost    GetFolderFileManagerResponseLinksItemMethod = "POST"
	GetFolderFileManagerResponseLinksItemMethodPut     GetFolderFileManagerResponseLinksItemMethod = "PUT"
	GetFolderFileManagerResponseLinksItemMethodPatch   GetFolderFileManagerResponseLinksItemMethod = "PATCH"
	GetFolderFileManagerResponseLinksItemMethodDelete  GetFolderFileManagerResponseLinksItemMethod = "DELETE"
	GetFolderFileManagerResponseLinksItemMethodOptions GetFolderFileManagerResponseLinksItemMethod = "OPTIONS"
	GetFolderFileManagerResponseLinksItemMethodHead    GetFolderFileManagerResponseLinksItemMethod = "HEAD"
)

func NewGetFolderFileManagerResponseLinksItemMethodFromString(s string) (GetFolderFileManagerResponseLinksItemMethod, error) {
	switch s {
	case "GET":
		return GetFolderFileManagerResponseLinksItemMethodGet, nil
	case "POST":
		return GetFolderFileManagerResponseLinksItemMethodPost, nil
	case "PUT":
		return GetFolderFileManagerResponseLinksItemMethodPut, nil
	case "PATCH":
		return GetFolderFileManagerResponseLinksItemMethodPatch, nil
	case "DELETE":
		return GetFolderFileManagerResponseLinksItemMethodDelete, nil
	case "OPTIONS":
		return GetFolderFileManagerResponseLinksItemMethodOptions, nil
	case "HEAD":
		return GetFolderFileManagerResponseLinksItemMethodHead, nil
	}
	var t GetFolderFileManagerResponseLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (g GetFolderFileManagerResponseLinksItemMethod) Ptr() *GetFolderFileManagerResponseLinksItemMethod {
	return &g
}

var (
	listFileManagerResponseItemFieldHref         = big.NewInt(1 << 0)
	listFileManagerResponseItemFieldMethod       = big.NewInt(1 << 1)
	listFileManagerResponseItemFieldRel          = big.NewInt(1 << 2)
	listFileManagerResponseItemFieldSchema       = big.NewInt(1 << 3)
	listFileManagerResponseItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type ListFileManagerResponseItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *ListFileManagerResponseItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (l *ListFileManagerResponseItem) GetHref() *string {
	if l == nil {
		return nil
	}
	return l.Href
}

func (l *ListFileManagerResponseItem) GetMethod() *ListFileManagerResponseItemMethod {
	if l == nil {
		return nil
	}
	return l.Method
}

func (l *ListFileManagerResponseItem) GetRel() *string {
	if l == nil {
		return nil
	}
	return l.Rel
}

func (l *ListFileManagerResponseItem) GetSchema() *string {
	if l == nil {
		return nil
	}
	return l.Schema
}

func (l *ListFileManagerResponseItem) GetTargetSchema() *string {
	if l == nil {
		return nil
	}
	return l.TargetSchema
}

func (l *ListFileManagerResponseItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListFileManagerResponseItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFileManagerResponseItem) SetHref(href *string) {
	l.Href = href
	l.require(listFileManagerResponseItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFileManagerResponseItem) SetMethod(method *ListFileManagerResponseItemMethod) {
	l.Method = method
	l.require(listFileManagerResponseItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFileManagerResponseItem) SetRel(rel *string) {
	l.Rel = rel
	l.require(listFileManagerResponseItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFileManagerResponseItem) SetSchema(schema *string) {
	l.Schema = schema
	l.require(listFileManagerResponseItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFileManagerResponseItem) SetTargetSchema(targetSchema *string) {
	l.TargetSchema = targetSchema
	l.require(listFileManagerResponseItemFieldTargetSchema)
}

func (l *ListFileManagerResponseItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListFileManagerResponseItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListFileManagerResponseItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListFileManagerResponseItem) MarshalJSON() ([]byte, error) {
	type embed ListFileManagerResponseItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListFileManagerResponseItem) String() string {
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
type ListFileManagerResponseItemMethod string

const (
	ListFileManagerResponseItemMethodGet     ListFileManagerResponseItemMethod = "GET"
	ListFileManagerResponseItemMethodPost    ListFileManagerResponseItemMethod = "POST"
	ListFileManagerResponseItemMethodPut     ListFileManagerResponseItemMethod = "PUT"
	ListFileManagerResponseItemMethodPatch   ListFileManagerResponseItemMethod = "PATCH"
	ListFileManagerResponseItemMethodDelete  ListFileManagerResponseItemMethod = "DELETE"
	ListFileManagerResponseItemMethodOptions ListFileManagerResponseItemMethod = "OPTIONS"
	ListFileManagerResponseItemMethodHead    ListFileManagerResponseItemMethod = "HEAD"
)

func NewListFileManagerResponseItemMethodFromString(s string) (ListFileManagerResponseItemMethod, error) {
	switch s {
	case "GET":
		return ListFileManagerResponseItemMethodGet, nil
	case "POST":
		return ListFileManagerResponseItemMethodPost, nil
	case "PUT":
		return ListFileManagerResponseItemMethodPut, nil
	case "PATCH":
		return ListFileManagerResponseItemMethodPatch, nil
	case "DELETE":
		return ListFileManagerResponseItemMethodDelete, nil
	case "OPTIONS":
		return ListFileManagerResponseItemMethodOptions, nil
	case "HEAD":
		return ListFileManagerResponseItemMethodHead, nil
	}
	var t ListFileManagerResponseItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListFileManagerResponseItemMethod) Ptr() *ListFileManagerResponseItemMethod {
	return &l
}

type ListFilesFileManagerRequestSortDir string

const (
	ListFilesFileManagerRequestSortDirAsc  ListFilesFileManagerRequestSortDir = "ASC"
	ListFilesFileManagerRequestSortDirDesc ListFilesFileManagerRequestSortDir = "DESC"
)

func NewListFilesFileManagerRequestSortDirFromString(s string) (ListFilesFileManagerRequestSortDir, error) {
	switch s {
	case "ASC":
		return ListFilesFileManagerRequestSortDirAsc, nil
	case "DESC":
		return ListFilesFileManagerRequestSortDirDesc, nil
	}
	var t ListFilesFileManagerRequestSortDir
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListFilesFileManagerRequestSortDir) Ptr() *ListFilesFileManagerRequestSortDir {
	return &l
}

type ListFilesFileManagerRequestSortField string

const (
	ListFilesFileManagerRequestSortFieldAddedDate ListFilesFileManagerRequestSortField = "added_date"
	ListFilesFileManagerRequestSortFieldName      ListFilesFileManagerRequestSortField = "name"
	ListFilesFileManagerRequestSortFieldSize      ListFilesFileManagerRequestSortField = "size"
)

func NewListFilesFileManagerRequestSortFieldFromString(s string) (ListFilesFileManagerRequestSortField, error) {
	switch s {
	case "added_date":
		return ListFilesFileManagerRequestSortFieldAddedDate, nil
	case "name":
		return ListFilesFileManagerRequestSortFieldName, nil
	case "size":
		return ListFilesFileManagerRequestSortFieldSize, nil
	}
	var t ListFilesFileManagerRequestSortField
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListFilesFileManagerRequestSortField) Ptr() *ListFilesFileManagerRequestSortField {
	return &l
}

var (
	listFilesFileManagerResponseFieldLinks         = big.NewInt(1 << 0)
	listFilesFileManagerResponseFieldFiles         = big.NewInt(1 << 1)
	listFilesFileManagerResponseFieldTotalFileSize = big.NewInt(1 << 2)
	listFilesFileManagerResponseFieldTotalItems    = big.NewInt(1 << 3)
)

// A list of available images and files stored in the File Manager for the account.
type ListFilesFileManagerResponse struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*ListFilesFileManagerResponseLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// A list of files and images in an account.
	Files []*GalleryFile `json:"files,omitempty" url:"files,omitempty"`
	// The total size of all File Manager files in bytes.
	TotalFileSize *float64 `json:"total_file_size,omitempty" url:"total_file_size,omitempty"`
	// The total number of items matching the query regardless of pagination.
	TotalItems *int `json:"total_items,omitempty" url:"total_items,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListFilesFileManagerResponse) GetLinks() []*ListFilesFileManagerResponseLinksItem {
	if l == nil {
		return nil
	}
	return l.Links
}

func (l *ListFilesFileManagerResponse) GetFiles() []*GalleryFile {
	if l == nil {
		return nil
	}
	return l.Files
}

func (l *ListFilesFileManagerResponse) GetTotalFileSize() *float64 {
	if l == nil {
		return nil
	}
	return l.TotalFileSize
}

func (l *ListFilesFileManagerResponse) GetTotalItems() *int {
	if l == nil {
		return nil
	}
	return l.TotalItems
}

func (l *ListFilesFileManagerResponse) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListFilesFileManagerResponse) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFilesFileManagerResponse) SetLinks(links []*ListFilesFileManagerResponseLinksItem) {
	l.Links = links
	l.require(listFilesFileManagerResponseFieldLinks)
}

// SetFiles sets the Files field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFilesFileManagerResponse) SetFiles(files []*GalleryFile) {
	l.Files = files
	l.require(listFilesFileManagerResponseFieldFiles)
}

// SetTotalFileSize sets the TotalFileSize field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFilesFileManagerResponse) SetTotalFileSize(totalFileSize *float64) {
	l.TotalFileSize = totalFileSize
	l.require(listFilesFileManagerResponseFieldTotalFileSize)
}

// SetTotalItems sets the TotalItems field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFilesFileManagerResponse) SetTotalItems(totalItems *int) {
	l.TotalItems = totalItems
	l.require(listFilesFileManagerResponseFieldTotalItems)
}

func (l *ListFilesFileManagerResponse) UnmarshalJSON(data []byte) error {
	type unmarshaler ListFilesFileManagerResponse
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListFilesFileManagerResponse(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListFilesFileManagerResponse) MarshalJSON() ([]byte, error) {
	type embed ListFilesFileManagerResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListFilesFileManagerResponse) String() string {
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
	listFilesFileManagerResponseLinksItemFieldHref         = big.NewInt(1 << 0)
	listFilesFileManagerResponseLinksItemFieldMethod       = big.NewInt(1 << 1)
	listFilesFileManagerResponseLinksItemFieldRel          = big.NewInt(1 << 2)
	listFilesFileManagerResponseLinksItemFieldSchema       = big.NewInt(1 << 3)
	listFilesFileManagerResponseLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type ListFilesFileManagerResponseLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *ListFilesFileManagerResponseLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (l *ListFilesFileManagerResponseLinksItem) GetHref() *string {
	if l == nil {
		return nil
	}
	return l.Href
}

func (l *ListFilesFileManagerResponseLinksItem) GetMethod() *ListFilesFileManagerResponseLinksItemMethod {
	if l == nil {
		return nil
	}
	return l.Method
}

func (l *ListFilesFileManagerResponseLinksItem) GetRel() *string {
	if l == nil {
		return nil
	}
	return l.Rel
}

func (l *ListFilesFileManagerResponseLinksItem) GetSchema() *string {
	if l == nil {
		return nil
	}
	return l.Schema
}

func (l *ListFilesFileManagerResponseLinksItem) GetTargetSchema() *string {
	if l == nil {
		return nil
	}
	return l.TargetSchema
}

func (l *ListFilesFileManagerResponseLinksItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListFilesFileManagerResponseLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFilesFileManagerResponseLinksItem) SetHref(href *string) {
	l.Href = href
	l.require(listFilesFileManagerResponseLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFilesFileManagerResponseLinksItem) SetMethod(method *ListFilesFileManagerResponseLinksItemMethod) {
	l.Method = method
	l.require(listFilesFileManagerResponseLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFilesFileManagerResponseLinksItem) SetRel(rel *string) {
	l.Rel = rel
	l.require(listFilesFileManagerResponseLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFilesFileManagerResponseLinksItem) SetSchema(schema *string) {
	l.Schema = schema
	l.require(listFilesFileManagerResponseLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFilesFileManagerResponseLinksItem) SetTargetSchema(targetSchema *string) {
	l.TargetSchema = targetSchema
	l.require(listFilesFileManagerResponseLinksItemFieldTargetSchema)
}

func (l *ListFilesFileManagerResponseLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListFilesFileManagerResponseLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListFilesFileManagerResponseLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListFilesFileManagerResponseLinksItem) MarshalJSON() ([]byte, error) {
	type embed ListFilesFileManagerResponseLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListFilesFileManagerResponseLinksItem) String() string {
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
type ListFilesFileManagerResponseLinksItemMethod string

const (
	ListFilesFileManagerResponseLinksItemMethodGet     ListFilesFileManagerResponseLinksItemMethod = "GET"
	ListFilesFileManagerResponseLinksItemMethodPost    ListFilesFileManagerResponseLinksItemMethod = "POST"
	ListFilesFileManagerResponseLinksItemMethodPut     ListFilesFileManagerResponseLinksItemMethod = "PUT"
	ListFilesFileManagerResponseLinksItemMethodPatch   ListFilesFileManagerResponseLinksItemMethod = "PATCH"
	ListFilesFileManagerResponseLinksItemMethodDelete  ListFilesFileManagerResponseLinksItemMethod = "DELETE"
	ListFilesFileManagerResponseLinksItemMethodOptions ListFilesFileManagerResponseLinksItemMethod = "OPTIONS"
	ListFilesFileManagerResponseLinksItemMethodHead    ListFilesFileManagerResponseLinksItemMethod = "HEAD"
)

func NewListFilesFileManagerResponseLinksItemMethodFromString(s string) (ListFilesFileManagerResponseLinksItemMethod, error) {
	switch s {
	case "GET":
		return ListFilesFileManagerResponseLinksItemMethodGet, nil
	case "POST":
		return ListFilesFileManagerResponseLinksItemMethodPost, nil
	case "PUT":
		return ListFilesFileManagerResponseLinksItemMethodPut, nil
	case "PATCH":
		return ListFilesFileManagerResponseLinksItemMethodPatch, nil
	case "DELETE":
		return ListFilesFileManagerResponseLinksItemMethodDelete, nil
	case "OPTIONS":
		return ListFilesFileManagerResponseLinksItemMethodOptions, nil
	case "HEAD":
		return ListFilesFileManagerResponseLinksItemMethodHead, nil
	}
	var t ListFilesFileManagerResponseLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListFilesFileManagerResponseLinksItemMethod) Ptr() *ListFilesFileManagerResponseLinksItemMethod {
	return &l
}

type ListFolderFilesFileManagerRequestSortDir string

const (
	ListFolderFilesFileManagerRequestSortDirAsc  ListFolderFilesFileManagerRequestSortDir = "ASC"
	ListFolderFilesFileManagerRequestSortDirDesc ListFolderFilesFileManagerRequestSortDir = "DESC"
)

func NewListFolderFilesFileManagerRequestSortDirFromString(s string) (ListFolderFilesFileManagerRequestSortDir, error) {
	switch s {
	case "ASC":
		return ListFolderFilesFileManagerRequestSortDirAsc, nil
	case "DESC":
		return ListFolderFilesFileManagerRequestSortDirDesc, nil
	}
	var t ListFolderFilesFileManagerRequestSortDir
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListFolderFilesFileManagerRequestSortDir) Ptr() *ListFolderFilesFileManagerRequestSortDir {
	return &l
}

type ListFolderFilesFileManagerRequestSortField string

const (
	ListFolderFilesFileManagerRequestSortFieldAddedDate ListFolderFilesFileManagerRequestSortField = "added_date"
	ListFolderFilesFileManagerRequestSortFieldName      ListFolderFilesFileManagerRequestSortField = "name"
	ListFolderFilesFileManagerRequestSortFieldSize      ListFolderFilesFileManagerRequestSortField = "size"
)

func NewListFolderFilesFileManagerRequestSortFieldFromString(s string) (ListFolderFilesFileManagerRequestSortField, error) {
	switch s {
	case "added_date":
		return ListFolderFilesFileManagerRequestSortFieldAddedDate, nil
	case "name":
		return ListFolderFilesFileManagerRequestSortFieldName, nil
	case "size":
		return ListFolderFilesFileManagerRequestSortFieldSize, nil
	}
	var t ListFolderFilesFileManagerRequestSortField
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListFolderFilesFileManagerRequestSortField) Ptr() *ListFolderFilesFileManagerRequestSortField {
	return &l
}

var (
	listFolderFilesFileManagerResponseFieldLinks         = big.NewInt(1 << 0)
	listFolderFilesFileManagerResponseFieldFiles         = big.NewInt(1 << 1)
	listFolderFilesFileManagerResponseFieldTotalFileSize = big.NewInt(1 << 2)
	listFolderFilesFileManagerResponseFieldTotalItems    = big.NewInt(1 << 3)
)

// A list of available images and files stored in the File Manager for the account.
type ListFolderFilesFileManagerResponse struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*ListFolderFilesFileManagerResponseLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// A list of files and images in an account.
	Files []*GalleryFile `json:"files,omitempty" url:"files,omitempty"`
	// The total size of all File Manager files in bytes.
	TotalFileSize *float64 `json:"total_file_size,omitempty" url:"total_file_size,omitempty"`
	// The total number of items matching the query regardless of pagination.
	TotalItems *int `json:"total_items,omitempty" url:"total_items,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListFolderFilesFileManagerResponse) GetLinks() []*ListFolderFilesFileManagerResponseLinksItem {
	if l == nil {
		return nil
	}
	return l.Links
}

func (l *ListFolderFilesFileManagerResponse) GetFiles() []*GalleryFile {
	if l == nil {
		return nil
	}
	return l.Files
}

func (l *ListFolderFilesFileManagerResponse) GetTotalFileSize() *float64 {
	if l == nil {
		return nil
	}
	return l.TotalFileSize
}

func (l *ListFolderFilesFileManagerResponse) GetTotalItems() *int {
	if l == nil {
		return nil
	}
	return l.TotalItems
}

func (l *ListFolderFilesFileManagerResponse) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListFolderFilesFileManagerResponse) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFolderFilesFileManagerResponse) SetLinks(links []*ListFolderFilesFileManagerResponseLinksItem) {
	l.Links = links
	l.require(listFolderFilesFileManagerResponseFieldLinks)
}

// SetFiles sets the Files field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFolderFilesFileManagerResponse) SetFiles(files []*GalleryFile) {
	l.Files = files
	l.require(listFolderFilesFileManagerResponseFieldFiles)
}

// SetTotalFileSize sets the TotalFileSize field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFolderFilesFileManagerResponse) SetTotalFileSize(totalFileSize *float64) {
	l.TotalFileSize = totalFileSize
	l.require(listFolderFilesFileManagerResponseFieldTotalFileSize)
}

// SetTotalItems sets the TotalItems field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFolderFilesFileManagerResponse) SetTotalItems(totalItems *int) {
	l.TotalItems = totalItems
	l.require(listFolderFilesFileManagerResponseFieldTotalItems)
}

func (l *ListFolderFilesFileManagerResponse) UnmarshalJSON(data []byte) error {
	type unmarshaler ListFolderFilesFileManagerResponse
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListFolderFilesFileManagerResponse(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListFolderFilesFileManagerResponse) MarshalJSON() ([]byte, error) {
	type embed ListFolderFilesFileManagerResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListFolderFilesFileManagerResponse) String() string {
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
	listFolderFilesFileManagerResponseLinksItemFieldHref         = big.NewInt(1 << 0)
	listFolderFilesFileManagerResponseLinksItemFieldMethod       = big.NewInt(1 << 1)
	listFolderFilesFileManagerResponseLinksItemFieldRel          = big.NewInt(1 << 2)
	listFolderFilesFileManagerResponseLinksItemFieldSchema       = big.NewInt(1 << 3)
	listFolderFilesFileManagerResponseLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type ListFolderFilesFileManagerResponseLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *ListFolderFilesFileManagerResponseLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (l *ListFolderFilesFileManagerResponseLinksItem) GetHref() *string {
	if l == nil {
		return nil
	}
	return l.Href
}

func (l *ListFolderFilesFileManagerResponseLinksItem) GetMethod() *ListFolderFilesFileManagerResponseLinksItemMethod {
	if l == nil {
		return nil
	}
	return l.Method
}

func (l *ListFolderFilesFileManagerResponseLinksItem) GetRel() *string {
	if l == nil {
		return nil
	}
	return l.Rel
}

func (l *ListFolderFilesFileManagerResponseLinksItem) GetSchema() *string {
	if l == nil {
		return nil
	}
	return l.Schema
}

func (l *ListFolderFilesFileManagerResponseLinksItem) GetTargetSchema() *string {
	if l == nil {
		return nil
	}
	return l.TargetSchema
}

func (l *ListFolderFilesFileManagerResponseLinksItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListFolderFilesFileManagerResponseLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFolderFilesFileManagerResponseLinksItem) SetHref(href *string) {
	l.Href = href
	l.require(listFolderFilesFileManagerResponseLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFolderFilesFileManagerResponseLinksItem) SetMethod(method *ListFolderFilesFileManagerResponseLinksItemMethod) {
	l.Method = method
	l.require(listFolderFilesFileManagerResponseLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFolderFilesFileManagerResponseLinksItem) SetRel(rel *string) {
	l.Rel = rel
	l.require(listFolderFilesFileManagerResponseLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFolderFilesFileManagerResponseLinksItem) SetSchema(schema *string) {
	l.Schema = schema
	l.require(listFolderFilesFileManagerResponseLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFolderFilesFileManagerResponseLinksItem) SetTargetSchema(targetSchema *string) {
	l.TargetSchema = targetSchema
	l.require(listFolderFilesFileManagerResponseLinksItemFieldTargetSchema)
}

func (l *ListFolderFilesFileManagerResponseLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListFolderFilesFileManagerResponseLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListFolderFilesFileManagerResponseLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListFolderFilesFileManagerResponseLinksItem) MarshalJSON() ([]byte, error) {
	type embed ListFolderFilesFileManagerResponseLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListFolderFilesFileManagerResponseLinksItem) String() string {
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
type ListFolderFilesFileManagerResponseLinksItemMethod string

const (
	ListFolderFilesFileManagerResponseLinksItemMethodGet     ListFolderFilesFileManagerResponseLinksItemMethod = "GET"
	ListFolderFilesFileManagerResponseLinksItemMethodPost    ListFolderFilesFileManagerResponseLinksItemMethod = "POST"
	ListFolderFilesFileManagerResponseLinksItemMethodPut     ListFolderFilesFileManagerResponseLinksItemMethod = "PUT"
	ListFolderFilesFileManagerResponseLinksItemMethodPatch   ListFolderFilesFileManagerResponseLinksItemMethod = "PATCH"
	ListFolderFilesFileManagerResponseLinksItemMethodDelete  ListFolderFilesFileManagerResponseLinksItemMethod = "DELETE"
	ListFolderFilesFileManagerResponseLinksItemMethodOptions ListFolderFilesFileManagerResponseLinksItemMethod = "OPTIONS"
	ListFolderFilesFileManagerResponseLinksItemMethodHead    ListFolderFilesFileManagerResponseLinksItemMethod = "HEAD"
)

func NewListFolderFilesFileManagerResponseLinksItemMethodFromString(s string) (ListFolderFilesFileManagerResponseLinksItemMethod, error) {
	switch s {
	case "GET":
		return ListFolderFilesFileManagerResponseLinksItemMethodGet, nil
	case "POST":
		return ListFolderFilesFileManagerResponseLinksItemMethodPost, nil
	case "PUT":
		return ListFolderFilesFileManagerResponseLinksItemMethodPut, nil
	case "PATCH":
		return ListFolderFilesFileManagerResponseLinksItemMethodPatch, nil
	case "DELETE":
		return ListFolderFilesFileManagerResponseLinksItemMethodDelete, nil
	case "OPTIONS":
		return ListFolderFilesFileManagerResponseLinksItemMethodOptions, nil
	case "HEAD":
		return ListFolderFilesFileManagerResponseLinksItemMethodHead, nil
	}
	var t ListFolderFilesFileManagerResponseLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListFolderFilesFileManagerResponseLinksItemMethod) Ptr() *ListFolderFilesFileManagerResponseLinksItemMethod {
	return &l
}

var (
	listFoldersFileManagerResponseFieldLinks      = big.NewInt(1 << 0)
	listFoldersFileManagerResponseFieldFolders    = big.NewInt(1 << 1)
	listFoldersFileManagerResponseFieldTotalItems = big.NewInt(1 << 2)
)

// A list of all folders in the File Manager.
type ListFoldersFileManagerResponse struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*ListFoldersFileManagerResponseLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// A list of all folders in the File Manager.
	Folders []*ListFoldersFileManagerResponseFoldersItem `json:"folders,omitempty" url:"folders,omitempty"`
	// The total number of items matching the query regardless of pagination.
	TotalItems *int `json:"total_items,omitempty" url:"total_items,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListFoldersFileManagerResponse) GetLinks() []*ListFoldersFileManagerResponseLinksItem {
	if l == nil {
		return nil
	}
	return l.Links
}

func (l *ListFoldersFileManagerResponse) GetFolders() []*ListFoldersFileManagerResponseFoldersItem {
	if l == nil {
		return nil
	}
	return l.Folders
}

func (l *ListFoldersFileManagerResponse) GetTotalItems() *int {
	if l == nil {
		return nil
	}
	return l.TotalItems
}

func (l *ListFoldersFileManagerResponse) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListFoldersFileManagerResponse) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFoldersFileManagerResponse) SetLinks(links []*ListFoldersFileManagerResponseLinksItem) {
	l.Links = links
	l.require(listFoldersFileManagerResponseFieldLinks)
}

// SetFolders sets the Folders field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFoldersFileManagerResponse) SetFolders(folders []*ListFoldersFileManagerResponseFoldersItem) {
	l.Folders = folders
	l.require(listFoldersFileManagerResponseFieldFolders)
}

// SetTotalItems sets the TotalItems field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFoldersFileManagerResponse) SetTotalItems(totalItems *int) {
	l.TotalItems = totalItems
	l.require(listFoldersFileManagerResponseFieldTotalItems)
}

func (l *ListFoldersFileManagerResponse) UnmarshalJSON(data []byte) error {
	type unmarshaler ListFoldersFileManagerResponse
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListFoldersFileManagerResponse(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListFoldersFileManagerResponse) MarshalJSON() ([]byte, error) {
	type embed ListFoldersFileManagerResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListFoldersFileManagerResponse) String() string {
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
	listFoldersFileManagerResponseFoldersItemFieldLinks     = big.NewInt(1 << 0)
	listFoldersFileManagerResponseFoldersItemFieldCreatedAt = big.NewInt(1 << 1)
	listFoldersFileManagerResponseFoldersItemFieldCreatedBy = big.NewInt(1 << 2)
	listFoldersFileManagerResponseFoldersItemFieldFileCount = big.NewInt(1 << 3)
	listFoldersFileManagerResponseFoldersItemFieldID        = big.NewInt(1 << 4)
	listFoldersFileManagerResponseFoldersItemFieldName      = big.NewInt(1 << 5)
)

// An individual folder listed in the File Manager.
type ListFoldersFileManagerResponseFoldersItem struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*ListFoldersFileManagerResponseFoldersItemLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// The date and time a file was added to the File Manager in ISO 8601 format.
	CreatedAt *time.Time `json:"created_at,omitempty" url:"created_at,omitempty"`
	// The username of the profile that created the folder.
	CreatedBy *string `json:"created_by,omitempty" url:"created_by,omitempty"`
	// The number of files in the folder.
	FileCount *int `json:"file_count,omitempty" url:"file_count,omitempty"`
	// The unique id for the folder.
	ID *int `json:"id,omitempty" url:"id,omitempty"`
	// The name of the folder.
	Name *string `json:"name,omitempty" url:"name,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListFoldersFileManagerResponseFoldersItem) GetLinks() []*ListFoldersFileManagerResponseFoldersItemLinksItem {
	if l == nil {
		return nil
	}
	return l.Links
}

func (l *ListFoldersFileManagerResponseFoldersItem) GetCreatedAt() *time.Time {
	if l == nil {
		return nil
	}
	return l.CreatedAt
}

func (l *ListFoldersFileManagerResponseFoldersItem) GetCreatedBy() *string {
	if l == nil {
		return nil
	}
	return l.CreatedBy
}

func (l *ListFoldersFileManagerResponseFoldersItem) GetFileCount() *int {
	if l == nil {
		return nil
	}
	return l.FileCount
}

func (l *ListFoldersFileManagerResponseFoldersItem) GetID() *int {
	if l == nil {
		return nil
	}
	return l.ID
}

func (l *ListFoldersFileManagerResponseFoldersItem) GetName() *string {
	if l == nil {
		return nil
	}
	return l.Name
}

func (l *ListFoldersFileManagerResponseFoldersItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListFoldersFileManagerResponseFoldersItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFoldersFileManagerResponseFoldersItem) SetLinks(links []*ListFoldersFileManagerResponseFoldersItemLinksItem) {
	l.Links = links
	l.require(listFoldersFileManagerResponseFoldersItemFieldLinks)
}

// SetCreatedAt sets the CreatedAt field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFoldersFileManagerResponseFoldersItem) SetCreatedAt(createdAt *time.Time) {
	l.CreatedAt = createdAt
	l.require(listFoldersFileManagerResponseFoldersItemFieldCreatedAt)
}

// SetCreatedBy sets the CreatedBy field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFoldersFileManagerResponseFoldersItem) SetCreatedBy(createdBy *string) {
	l.CreatedBy = createdBy
	l.require(listFoldersFileManagerResponseFoldersItemFieldCreatedBy)
}

// SetFileCount sets the FileCount field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFoldersFileManagerResponseFoldersItem) SetFileCount(fileCount *int) {
	l.FileCount = fileCount
	l.require(listFoldersFileManagerResponseFoldersItemFieldFileCount)
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFoldersFileManagerResponseFoldersItem) SetID(id *int) {
	l.ID = id
	l.require(listFoldersFileManagerResponseFoldersItemFieldID)
}

// SetName sets the Name field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFoldersFileManagerResponseFoldersItem) SetName(name *string) {
	l.Name = name
	l.require(listFoldersFileManagerResponseFoldersItemFieldName)
}

func (l *ListFoldersFileManagerResponseFoldersItem) UnmarshalJSON(data []byte) error {
	type embed ListFoldersFileManagerResponseFoldersItem
	var unmarshaler = struct {
		embed
		CreatedAt *internal.DateTime `json:"created_at,omitempty"`
	}{
		embed: embed(*l),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*l = ListFoldersFileManagerResponseFoldersItem(unmarshaler.embed)
	l.CreatedAt = unmarshaler.CreatedAt.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListFoldersFileManagerResponseFoldersItem) MarshalJSON() ([]byte, error) {
	type embed ListFoldersFileManagerResponseFoldersItem
	var marshaler = struct {
		embed
		CreatedAt *internal.DateTime `json:"created_at,omitempty"`
	}{
		embed:     embed(*l),
		CreatedAt: internal.NewOptionalDateTime(l.CreatedAt),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListFoldersFileManagerResponseFoldersItem) String() string {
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
	listFoldersFileManagerResponseFoldersItemLinksItemFieldHref         = big.NewInt(1 << 0)
	listFoldersFileManagerResponseFoldersItemLinksItemFieldMethod       = big.NewInt(1 << 1)
	listFoldersFileManagerResponseFoldersItemLinksItemFieldRel          = big.NewInt(1 << 2)
	listFoldersFileManagerResponseFoldersItemLinksItemFieldSchema       = big.NewInt(1 << 3)
	listFoldersFileManagerResponseFoldersItemLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type ListFoldersFileManagerResponseFoldersItemLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *ListFoldersFileManagerResponseFoldersItemLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (l *ListFoldersFileManagerResponseFoldersItemLinksItem) GetHref() *string {
	if l == nil {
		return nil
	}
	return l.Href
}

func (l *ListFoldersFileManagerResponseFoldersItemLinksItem) GetMethod() *ListFoldersFileManagerResponseFoldersItemLinksItemMethod {
	if l == nil {
		return nil
	}
	return l.Method
}

func (l *ListFoldersFileManagerResponseFoldersItemLinksItem) GetRel() *string {
	if l == nil {
		return nil
	}
	return l.Rel
}

func (l *ListFoldersFileManagerResponseFoldersItemLinksItem) GetSchema() *string {
	if l == nil {
		return nil
	}
	return l.Schema
}

func (l *ListFoldersFileManagerResponseFoldersItemLinksItem) GetTargetSchema() *string {
	if l == nil {
		return nil
	}
	return l.TargetSchema
}

func (l *ListFoldersFileManagerResponseFoldersItemLinksItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListFoldersFileManagerResponseFoldersItemLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFoldersFileManagerResponseFoldersItemLinksItem) SetHref(href *string) {
	l.Href = href
	l.require(listFoldersFileManagerResponseFoldersItemLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFoldersFileManagerResponseFoldersItemLinksItem) SetMethod(method *ListFoldersFileManagerResponseFoldersItemLinksItemMethod) {
	l.Method = method
	l.require(listFoldersFileManagerResponseFoldersItemLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFoldersFileManagerResponseFoldersItemLinksItem) SetRel(rel *string) {
	l.Rel = rel
	l.require(listFoldersFileManagerResponseFoldersItemLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFoldersFileManagerResponseFoldersItemLinksItem) SetSchema(schema *string) {
	l.Schema = schema
	l.require(listFoldersFileManagerResponseFoldersItemLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFoldersFileManagerResponseFoldersItemLinksItem) SetTargetSchema(targetSchema *string) {
	l.TargetSchema = targetSchema
	l.require(listFoldersFileManagerResponseFoldersItemLinksItemFieldTargetSchema)
}

func (l *ListFoldersFileManagerResponseFoldersItemLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListFoldersFileManagerResponseFoldersItemLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListFoldersFileManagerResponseFoldersItemLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListFoldersFileManagerResponseFoldersItemLinksItem) MarshalJSON() ([]byte, error) {
	type embed ListFoldersFileManagerResponseFoldersItemLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListFoldersFileManagerResponseFoldersItemLinksItem) String() string {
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
type ListFoldersFileManagerResponseFoldersItemLinksItemMethod string

const (
	ListFoldersFileManagerResponseFoldersItemLinksItemMethodGet     ListFoldersFileManagerResponseFoldersItemLinksItemMethod = "GET"
	ListFoldersFileManagerResponseFoldersItemLinksItemMethodPost    ListFoldersFileManagerResponseFoldersItemLinksItemMethod = "POST"
	ListFoldersFileManagerResponseFoldersItemLinksItemMethodPut     ListFoldersFileManagerResponseFoldersItemLinksItemMethod = "PUT"
	ListFoldersFileManagerResponseFoldersItemLinksItemMethodPatch   ListFoldersFileManagerResponseFoldersItemLinksItemMethod = "PATCH"
	ListFoldersFileManagerResponseFoldersItemLinksItemMethodDelete  ListFoldersFileManagerResponseFoldersItemLinksItemMethod = "DELETE"
	ListFoldersFileManagerResponseFoldersItemLinksItemMethodOptions ListFoldersFileManagerResponseFoldersItemLinksItemMethod = "OPTIONS"
	ListFoldersFileManagerResponseFoldersItemLinksItemMethodHead    ListFoldersFileManagerResponseFoldersItemLinksItemMethod = "HEAD"
)

func NewListFoldersFileManagerResponseFoldersItemLinksItemMethodFromString(s string) (ListFoldersFileManagerResponseFoldersItemLinksItemMethod, error) {
	switch s {
	case "GET":
		return ListFoldersFileManagerResponseFoldersItemLinksItemMethodGet, nil
	case "POST":
		return ListFoldersFileManagerResponseFoldersItemLinksItemMethodPost, nil
	case "PUT":
		return ListFoldersFileManagerResponseFoldersItemLinksItemMethodPut, nil
	case "PATCH":
		return ListFoldersFileManagerResponseFoldersItemLinksItemMethodPatch, nil
	case "DELETE":
		return ListFoldersFileManagerResponseFoldersItemLinksItemMethodDelete, nil
	case "OPTIONS":
		return ListFoldersFileManagerResponseFoldersItemLinksItemMethodOptions, nil
	case "HEAD":
		return ListFoldersFileManagerResponseFoldersItemLinksItemMethodHead, nil
	}
	var t ListFoldersFileManagerResponseFoldersItemLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListFoldersFileManagerResponseFoldersItemLinksItemMethod) Ptr() *ListFoldersFileManagerResponseFoldersItemLinksItemMethod {
	return &l
}

var (
	listFoldersFileManagerResponseLinksItemFieldHref         = big.NewInt(1 << 0)
	listFoldersFileManagerResponseLinksItemFieldMethod       = big.NewInt(1 << 1)
	listFoldersFileManagerResponseLinksItemFieldRel          = big.NewInt(1 << 2)
	listFoldersFileManagerResponseLinksItemFieldSchema       = big.NewInt(1 << 3)
	listFoldersFileManagerResponseLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type ListFoldersFileManagerResponseLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *ListFoldersFileManagerResponseLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (l *ListFoldersFileManagerResponseLinksItem) GetHref() *string {
	if l == nil {
		return nil
	}
	return l.Href
}

func (l *ListFoldersFileManagerResponseLinksItem) GetMethod() *ListFoldersFileManagerResponseLinksItemMethod {
	if l == nil {
		return nil
	}
	return l.Method
}

func (l *ListFoldersFileManagerResponseLinksItem) GetRel() *string {
	if l == nil {
		return nil
	}
	return l.Rel
}

func (l *ListFoldersFileManagerResponseLinksItem) GetSchema() *string {
	if l == nil {
		return nil
	}
	return l.Schema
}

func (l *ListFoldersFileManagerResponseLinksItem) GetTargetSchema() *string {
	if l == nil {
		return nil
	}
	return l.TargetSchema
}

func (l *ListFoldersFileManagerResponseLinksItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListFoldersFileManagerResponseLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFoldersFileManagerResponseLinksItem) SetHref(href *string) {
	l.Href = href
	l.require(listFoldersFileManagerResponseLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFoldersFileManagerResponseLinksItem) SetMethod(method *ListFoldersFileManagerResponseLinksItemMethod) {
	l.Method = method
	l.require(listFoldersFileManagerResponseLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFoldersFileManagerResponseLinksItem) SetRel(rel *string) {
	l.Rel = rel
	l.require(listFoldersFileManagerResponseLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFoldersFileManagerResponseLinksItem) SetSchema(schema *string) {
	l.Schema = schema
	l.require(listFoldersFileManagerResponseLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFoldersFileManagerResponseLinksItem) SetTargetSchema(targetSchema *string) {
	l.TargetSchema = targetSchema
	l.require(listFoldersFileManagerResponseLinksItemFieldTargetSchema)
}

func (l *ListFoldersFileManagerResponseLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListFoldersFileManagerResponseLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListFoldersFileManagerResponseLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListFoldersFileManagerResponseLinksItem) MarshalJSON() ([]byte, error) {
	type embed ListFoldersFileManagerResponseLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListFoldersFileManagerResponseLinksItem) String() string {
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
type ListFoldersFileManagerResponseLinksItemMethod string

const (
	ListFoldersFileManagerResponseLinksItemMethodGet     ListFoldersFileManagerResponseLinksItemMethod = "GET"
	ListFoldersFileManagerResponseLinksItemMethodPost    ListFoldersFileManagerResponseLinksItemMethod = "POST"
	ListFoldersFileManagerResponseLinksItemMethodPut     ListFoldersFileManagerResponseLinksItemMethod = "PUT"
	ListFoldersFileManagerResponseLinksItemMethodPatch   ListFoldersFileManagerResponseLinksItemMethod = "PATCH"
	ListFoldersFileManagerResponseLinksItemMethodDelete  ListFoldersFileManagerResponseLinksItemMethod = "DELETE"
	ListFoldersFileManagerResponseLinksItemMethodOptions ListFoldersFileManagerResponseLinksItemMethod = "OPTIONS"
	ListFoldersFileManagerResponseLinksItemMethodHead    ListFoldersFileManagerResponseLinksItemMethod = "HEAD"
)

func NewListFoldersFileManagerResponseLinksItemMethodFromString(s string) (ListFoldersFileManagerResponseLinksItemMethod, error) {
	switch s {
	case "GET":
		return ListFoldersFileManagerResponseLinksItemMethodGet, nil
	case "POST":
		return ListFoldersFileManagerResponseLinksItemMethodPost, nil
	case "PUT":
		return ListFoldersFileManagerResponseLinksItemMethodPut, nil
	case "PATCH":
		return ListFoldersFileManagerResponseLinksItemMethodPatch, nil
	case "DELETE":
		return ListFoldersFileManagerResponseLinksItemMethodDelete, nil
	case "OPTIONS":
		return ListFoldersFileManagerResponseLinksItemMethodOptions, nil
	case "HEAD":
		return ListFoldersFileManagerResponseLinksItemMethodHead, nil
	}
	var t ListFoldersFileManagerResponseLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListFoldersFileManagerResponseLinksItemMethod) Ptr() *ListFoldersFileManagerResponseLinksItemMethod {
	return &l
}

var (
	updateFolderFileManagerResponseFieldLinks     = big.NewInt(1 << 0)
	updateFolderFileManagerResponseFieldCreatedAt = big.NewInt(1 << 1)
	updateFolderFileManagerResponseFieldCreatedBy = big.NewInt(1 << 2)
	updateFolderFileManagerResponseFieldFileCount = big.NewInt(1 << 3)
	updateFolderFileManagerResponseFieldID        = big.NewInt(1 << 4)
	updateFolderFileManagerResponseFieldName      = big.NewInt(1 << 5)
)

// An individual folder listed in the File Manager.
type UpdateFolderFileManagerResponse struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*UpdateFolderFileManagerResponseLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// The date and time a file was added to the File Manager in ISO 8601 format.
	CreatedAt *time.Time `json:"created_at,omitempty" url:"created_at,omitempty"`
	// The username of the profile that created the folder.
	CreatedBy *string `json:"created_by,omitempty" url:"created_by,omitempty"`
	// The number of files in the folder.
	FileCount *int `json:"file_count,omitempty" url:"file_count,omitempty"`
	// The unique id for the folder.
	ID *int `json:"id,omitempty" url:"id,omitempty"`
	// The name of the folder.
	Name *string `json:"name,omitempty" url:"name,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (u *UpdateFolderFileManagerResponse) GetLinks() []*UpdateFolderFileManagerResponseLinksItem {
	if u == nil {
		return nil
	}
	return u.Links
}

func (u *UpdateFolderFileManagerResponse) GetCreatedAt() *time.Time {
	if u == nil {
		return nil
	}
	return u.CreatedAt
}

func (u *UpdateFolderFileManagerResponse) GetCreatedBy() *string {
	if u == nil {
		return nil
	}
	return u.CreatedBy
}

func (u *UpdateFolderFileManagerResponse) GetFileCount() *int {
	if u == nil {
		return nil
	}
	return u.FileCount
}

func (u *UpdateFolderFileManagerResponse) GetID() *int {
	if u == nil {
		return nil
	}
	return u.ID
}

func (u *UpdateFolderFileManagerResponse) GetName() *string {
	if u == nil {
		return nil
	}
	return u.Name
}

func (u *UpdateFolderFileManagerResponse) GetExtraProperties() map[string]interface{} {
	if u == nil {
		return nil
	}
	return u.extraProperties
}

func (u *UpdateFolderFileManagerResponse) require(field *big.Int) {
	next := new(big.Int)
	if u.explicitFields != nil {
		next.Set(u.explicitFields)
	}
	next.Or(next, field)
	u.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateFolderFileManagerResponse) SetLinks(links []*UpdateFolderFileManagerResponseLinksItem) {
	u.Links = links
	u.require(updateFolderFileManagerResponseFieldLinks)
}

// SetCreatedAt sets the CreatedAt field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateFolderFileManagerResponse) SetCreatedAt(createdAt *time.Time) {
	u.CreatedAt = createdAt
	u.require(updateFolderFileManagerResponseFieldCreatedAt)
}

// SetCreatedBy sets the CreatedBy field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateFolderFileManagerResponse) SetCreatedBy(createdBy *string) {
	u.CreatedBy = createdBy
	u.require(updateFolderFileManagerResponseFieldCreatedBy)
}

// SetFileCount sets the FileCount field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateFolderFileManagerResponse) SetFileCount(fileCount *int) {
	u.FileCount = fileCount
	u.require(updateFolderFileManagerResponseFieldFileCount)
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateFolderFileManagerResponse) SetID(id *int) {
	u.ID = id
	u.require(updateFolderFileManagerResponseFieldID)
}

// SetName sets the Name field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateFolderFileManagerResponse) SetName(name *string) {
	u.Name = name
	u.require(updateFolderFileManagerResponseFieldName)
}

func (u *UpdateFolderFileManagerResponse) UnmarshalJSON(data []byte) error {
	type embed UpdateFolderFileManagerResponse
	var unmarshaler = struct {
		embed
		CreatedAt *internal.DateTime `json:"created_at,omitempty"`
	}{
		embed: embed(*u),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*u = UpdateFolderFileManagerResponse(unmarshaler.embed)
	u.CreatedAt = unmarshaler.CreatedAt.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *u)
	if err != nil {
		return err
	}
	u.extraProperties = extraProperties
	u.rawJSON = json.RawMessage(data)
	return nil
}

func (u *UpdateFolderFileManagerResponse) MarshalJSON() ([]byte, error) {
	type embed UpdateFolderFileManagerResponse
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

func (u *UpdateFolderFileManagerResponse) String() string {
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
	updateFolderFileManagerResponseLinksItemFieldHref         = big.NewInt(1 << 0)
	updateFolderFileManagerResponseLinksItemFieldMethod       = big.NewInt(1 << 1)
	updateFolderFileManagerResponseLinksItemFieldRel          = big.NewInt(1 << 2)
	updateFolderFileManagerResponseLinksItemFieldSchema       = big.NewInt(1 << 3)
	updateFolderFileManagerResponseLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type UpdateFolderFileManagerResponseLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *UpdateFolderFileManagerResponseLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (u *UpdateFolderFileManagerResponseLinksItem) GetHref() *string {
	if u == nil {
		return nil
	}
	return u.Href
}

func (u *UpdateFolderFileManagerResponseLinksItem) GetMethod() *UpdateFolderFileManagerResponseLinksItemMethod {
	if u == nil {
		return nil
	}
	return u.Method
}

func (u *UpdateFolderFileManagerResponseLinksItem) GetRel() *string {
	if u == nil {
		return nil
	}
	return u.Rel
}

func (u *UpdateFolderFileManagerResponseLinksItem) GetSchema() *string {
	if u == nil {
		return nil
	}
	return u.Schema
}

func (u *UpdateFolderFileManagerResponseLinksItem) GetTargetSchema() *string {
	if u == nil {
		return nil
	}
	return u.TargetSchema
}

func (u *UpdateFolderFileManagerResponseLinksItem) GetExtraProperties() map[string]interface{} {
	if u == nil {
		return nil
	}
	return u.extraProperties
}

func (u *UpdateFolderFileManagerResponseLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if u.explicitFields != nil {
		next.Set(u.explicitFields)
	}
	next.Or(next, field)
	u.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateFolderFileManagerResponseLinksItem) SetHref(href *string) {
	u.Href = href
	u.require(updateFolderFileManagerResponseLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateFolderFileManagerResponseLinksItem) SetMethod(method *UpdateFolderFileManagerResponseLinksItemMethod) {
	u.Method = method
	u.require(updateFolderFileManagerResponseLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateFolderFileManagerResponseLinksItem) SetRel(rel *string) {
	u.Rel = rel
	u.require(updateFolderFileManagerResponseLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateFolderFileManagerResponseLinksItem) SetSchema(schema *string) {
	u.Schema = schema
	u.require(updateFolderFileManagerResponseLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateFolderFileManagerResponseLinksItem) SetTargetSchema(targetSchema *string) {
	u.TargetSchema = targetSchema
	u.require(updateFolderFileManagerResponseLinksItemFieldTargetSchema)
}

func (u *UpdateFolderFileManagerResponseLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler UpdateFolderFileManagerResponseLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*u = UpdateFolderFileManagerResponseLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *u)
	if err != nil {
		return err
	}
	u.extraProperties = extraProperties
	u.rawJSON = json.RawMessage(data)
	return nil
}

func (u *UpdateFolderFileManagerResponseLinksItem) MarshalJSON() ([]byte, error) {
	type embed UpdateFolderFileManagerResponseLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*u),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, u.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (u *UpdateFolderFileManagerResponseLinksItem) String() string {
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
type UpdateFolderFileManagerResponseLinksItemMethod string

const (
	UpdateFolderFileManagerResponseLinksItemMethodGet     UpdateFolderFileManagerResponseLinksItemMethod = "GET"
	UpdateFolderFileManagerResponseLinksItemMethodPost    UpdateFolderFileManagerResponseLinksItemMethod = "POST"
	UpdateFolderFileManagerResponseLinksItemMethodPut     UpdateFolderFileManagerResponseLinksItemMethod = "PUT"
	UpdateFolderFileManagerResponseLinksItemMethodPatch   UpdateFolderFileManagerResponseLinksItemMethod = "PATCH"
	UpdateFolderFileManagerResponseLinksItemMethodDelete  UpdateFolderFileManagerResponseLinksItemMethod = "DELETE"
	UpdateFolderFileManagerResponseLinksItemMethodOptions UpdateFolderFileManagerResponseLinksItemMethod = "OPTIONS"
	UpdateFolderFileManagerResponseLinksItemMethodHead    UpdateFolderFileManagerResponseLinksItemMethod = "HEAD"
)

func NewUpdateFolderFileManagerResponseLinksItemMethodFromString(s string) (UpdateFolderFileManagerResponseLinksItemMethod, error) {
	switch s {
	case "GET":
		return UpdateFolderFileManagerResponseLinksItemMethodGet, nil
	case "POST":
		return UpdateFolderFileManagerResponseLinksItemMethodPost, nil
	case "PUT":
		return UpdateFolderFileManagerResponseLinksItemMethodPut, nil
	case "PATCH":
		return UpdateFolderFileManagerResponseLinksItemMethodPatch, nil
	case "DELETE":
		return UpdateFolderFileManagerResponseLinksItemMethodDelete, nil
	case "OPTIONS":
		return UpdateFolderFileManagerResponseLinksItemMethodOptions, nil
	case "HEAD":
		return UpdateFolderFileManagerResponseLinksItemMethodHead, nil
	}
	var t UpdateFolderFileManagerResponseLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (u UpdateFolderFileManagerResponseLinksItemMethod) Ptr() *UpdateFolderFileManagerResponseLinksItemMethod {
	return &u
}

var (
	updateFileFileManagerRequestFieldFileID   = big.NewInt(1 << 0)
	updateFileFileManagerRequestFieldFolderID = big.NewInt(1 << 1)
	updateFileFileManagerRequestFieldName     = big.NewInt(1 << 2)
)

type UpdateFileFileManagerRequest struct {
	// The unique id for the File Manager file.
	FileID string `json:"-" url:"-"`
	// The id of the folder. Setting `folder_id` to `0` will remove a file from its current folder.
	FolderID *int `json:"folder_id,omitempty" url:"-"`
	// The name of the file.
	Name *string `json:"name,omitempty" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (u *UpdateFileFileManagerRequest) require(field *big.Int) {
	next := new(big.Int)
	if u.explicitFields != nil {
		next.Set(u.explicitFields)
	}
	next.Or(next, field)
	u.explicitFields = next
}

// SetFileID sets the FileID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateFileFileManagerRequest) SetFileID(fileID string) {
	u.FileID = fileID
	u.require(updateFileFileManagerRequestFieldFileID)
}

// SetFolderID sets the FolderID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateFileFileManagerRequest) SetFolderID(folderID *int) {
	u.FolderID = folderID
	u.require(updateFileFileManagerRequestFieldFolderID)
}

// SetName sets the Name field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateFileFileManagerRequest) SetName(name *string) {
	u.Name = name
	u.require(updateFileFileManagerRequestFieldName)
}

func (u *UpdateFileFileManagerRequest) UnmarshalJSON(data []byte) error {
	type unmarshaler UpdateFileFileManagerRequest
	var body unmarshaler
	if err := json.Unmarshal(data, &body); err != nil {
		return err
	}
	*u = UpdateFileFileManagerRequest(body)
	return nil
}

func (u *UpdateFileFileManagerRequest) MarshalJSON() ([]byte, error) {
	type embed UpdateFileFileManagerRequest
	var marshaler = struct {
		embed
	}{
		embed: embed(*u),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, u.explicitFields)
	return json.Marshal(explicitMarshaler)
}

var (
	updateFolderFileManagerRequestFieldFolderID = big.NewInt(1 << 0)
	updateFolderFileManagerRequestFieldName     = big.NewInt(1 << 1)
)

type UpdateFolderFileManagerRequest struct {
	// The unique id for the File Manager folder.
	FolderID string `json:"-" url:"-"`
	// The name of the folder.
	Name string `json:"name" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (u *UpdateFolderFileManagerRequest) require(field *big.Int) {
	next := new(big.Int)
	if u.explicitFields != nil {
		next.Set(u.explicitFields)
	}
	next.Or(next, field)
	u.explicitFields = next
}

// SetFolderID sets the FolderID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateFolderFileManagerRequest) SetFolderID(folderID string) {
	u.FolderID = folderID
	u.require(updateFolderFileManagerRequestFieldFolderID)
}

// SetName sets the Name field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateFolderFileManagerRequest) SetName(name string) {
	u.Name = name
	u.require(updateFolderFileManagerRequestFieldName)
}

func (u *UpdateFolderFileManagerRequest) UnmarshalJSON(data []byte) error {
	type unmarshaler UpdateFolderFileManagerRequest
	var body unmarshaler
	if err := json.Unmarshal(data, &body); err != nil {
		return err
	}
	*u = UpdateFolderFileManagerRequest(body)
	return nil
}

func (u *UpdateFolderFileManagerRequest) MarshalJSON() ([]byte, error) {
	type embed UpdateFolderFileManagerRequest
	var marshaler = struct {
		embed
	}{
		embed: embed(*u),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, u.explicitFields)
	return json.Marshal(explicitMarshaler)
}
