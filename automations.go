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
	createAutomationsRequestFieldRecipients      = big.NewInt(1 << 0)
	createAutomationsRequestFieldSettings        = big.NewInt(1 << 1)
	createAutomationsRequestFieldTriggerSettings = big.NewInt(1 << 2)
)

type CreateAutomationsRequest struct {
	// List settings for the Automation.
	Recipients *CreateAutomationsRequestRecipients `json:"recipients" url:"-"`
	// The settings for the Automation workflow.
	Settings *CreateAutomationsRequestSettings `json:"settings,omitempty" url:"-"`
	// Trigger settings for the Automation.
	TriggerSettings *CreateAutomationsRequestTriggerSettings `json:"trigger_settings" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (c *CreateAutomationsRequest) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetRecipients sets the Recipients field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateAutomationsRequest) SetRecipients(recipients *CreateAutomationsRequestRecipients) {
	c.Recipients = recipients
	c.require(createAutomationsRequestFieldRecipients)
}

// SetSettings sets the Settings field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateAutomationsRequest) SetSettings(settings *CreateAutomationsRequestSettings) {
	c.Settings = settings
	c.require(createAutomationsRequestFieldSettings)
}

// SetTriggerSettings sets the TriggerSettings field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateAutomationsRequest) SetTriggerSettings(triggerSettings *CreateAutomationsRequestTriggerSettings) {
	c.TriggerSettings = triggerSettings
	c.require(createAutomationsRequestFieldTriggerSettings)
}

func (c *CreateAutomationsRequest) UnmarshalJSON(data []byte) error {
	type unmarshaler CreateAutomationsRequest
	var body unmarshaler
	if err := json.Unmarshal(data, &body); err != nil {
		return err
	}
	*c = CreateAutomationsRequest(body)
	return nil
}

func (c *CreateAutomationsRequest) MarshalJSON() ([]byte, error) {
	type embed CreateAutomationsRequest
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

var (
	createActionArchiveAutomationsRequestFieldWorkflowID = big.NewInt(1 << 0)
)

type CreateActionArchiveAutomationsRequest struct {
	// The unique id for the Automation workflow.
	WorkflowID string `json:"-" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (c *CreateActionArchiveAutomationsRequest) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetWorkflowID sets the WorkflowID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateActionArchiveAutomationsRequest) SetWorkflowID(workflowID string) {
	c.WorkflowID = workflowID
	c.require(createActionArchiveAutomationsRequestFieldWorkflowID)
}

var (
	createActionPauseAllEmailAutomationsRequestFieldWorkflowID = big.NewInt(1 << 0)
)

type CreateActionPauseAllEmailAutomationsRequest struct {
	// The unique id for the Automation workflow.
	WorkflowID string `json:"-" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (c *CreateActionPauseAllEmailAutomationsRequest) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetWorkflowID sets the WorkflowID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateActionPauseAllEmailAutomationsRequest) SetWorkflowID(workflowID string) {
	c.WorkflowID = workflowID
	c.require(createActionPauseAllEmailAutomationsRequestFieldWorkflowID)
}

var (
	createActionStartAllEmailAutomationsRequestFieldWorkflowID = big.NewInt(1 << 0)
)

type CreateActionStartAllEmailAutomationsRequest struct {
	// The unique id for the Automation workflow.
	WorkflowID string `json:"-" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (c *CreateActionStartAllEmailAutomationsRequest) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetWorkflowID sets the WorkflowID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateActionStartAllEmailAutomationsRequest) SetWorkflowID(workflowID string) {
	c.WorkflowID = workflowID
	c.require(createActionStartAllEmailAutomationsRequestFieldWorkflowID)
}

var (
	createEmailActionPauseAutomationsRequestFieldWorkflowID      = big.NewInt(1 << 0)
	createEmailActionPauseAutomationsRequestFieldWorkflowEmailID = big.NewInt(1 << 1)
)

type CreateEmailActionPauseAutomationsRequest struct {
	// The unique id for the Automation workflow.
	WorkflowID string `json:"-" url:"-"`
	// The unique id for the Automation workflow email.
	WorkflowEmailID string `json:"-" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (c *CreateEmailActionPauseAutomationsRequest) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetWorkflowID sets the WorkflowID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateEmailActionPauseAutomationsRequest) SetWorkflowID(workflowID string) {
	c.WorkflowID = workflowID
	c.require(createEmailActionPauseAutomationsRequestFieldWorkflowID)
}

// SetWorkflowEmailID sets the WorkflowEmailID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateEmailActionPauseAutomationsRequest) SetWorkflowEmailID(workflowEmailID string) {
	c.WorkflowEmailID = workflowEmailID
	c.require(createEmailActionPauseAutomationsRequestFieldWorkflowEmailID)
}

var (
	createEmailActionStartAutomationsRequestFieldWorkflowID      = big.NewInt(1 << 0)
	createEmailActionStartAutomationsRequestFieldWorkflowEmailID = big.NewInt(1 << 1)
)

type CreateEmailActionStartAutomationsRequest struct {
	// The unique id for the Automation workflow.
	WorkflowID string `json:"-" url:"-"`
	// The unique id for the Automation workflow email.
	WorkflowEmailID string `json:"-" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (c *CreateEmailActionStartAutomationsRequest) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetWorkflowID sets the WorkflowID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateEmailActionStartAutomationsRequest) SetWorkflowID(workflowID string) {
	c.WorkflowID = workflowID
	c.require(createEmailActionStartAutomationsRequestFieldWorkflowID)
}

// SetWorkflowEmailID sets the WorkflowEmailID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateEmailActionStartAutomationsRequest) SetWorkflowEmailID(workflowEmailID string) {
	c.WorkflowEmailID = workflowEmailID
	c.require(createEmailActionStartAutomationsRequestFieldWorkflowEmailID)
}

var (
	createEmailQueueAutomationsRequestFieldWorkflowID      = big.NewInt(1 << 0)
	createEmailQueueAutomationsRequestFieldWorkflowEmailID = big.NewInt(1 << 1)
	createEmailQueueAutomationsRequestFieldEmailAddress    = big.NewInt(1 << 2)
)

type CreateEmailQueueAutomationsRequest struct {
	// The unique id for the Automation workflow.
	WorkflowID string `json:"-" url:"-"`
	// The unique id for the Automation workflow email.
	WorkflowEmailID string `json:"-" url:"-"`
	// The list member's email address.
	EmailAddress string `json:"email_address" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (c *CreateEmailQueueAutomationsRequest) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetWorkflowID sets the WorkflowID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateEmailQueueAutomationsRequest) SetWorkflowID(workflowID string) {
	c.WorkflowID = workflowID
	c.require(createEmailQueueAutomationsRequestFieldWorkflowID)
}

// SetWorkflowEmailID sets the WorkflowEmailID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateEmailQueueAutomationsRequest) SetWorkflowEmailID(workflowEmailID string) {
	c.WorkflowEmailID = workflowEmailID
	c.require(createEmailQueueAutomationsRequestFieldWorkflowEmailID)
}

// SetEmailAddress sets the EmailAddress field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateEmailQueueAutomationsRequest) SetEmailAddress(emailAddress string) {
	c.EmailAddress = emailAddress
	c.require(createEmailQueueAutomationsRequestFieldEmailAddress)
}

func (c *CreateEmailQueueAutomationsRequest) UnmarshalJSON(data []byte) error {
	type unmarshaler CreateEmailQueueAutomationsRequest
	var body unmarshaler
	if err := json.Unmarshal(data, &body); err != nil {
		return err
	}
	*c = CreateEmailQueueAutomationsRequest(body)
	return nil
}

func (c *CreateEmailQueueAutomationsRequest) MarshalJSON() ([]byte, error) {
	type embed CreateEmailQueueAutomationsRequest
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

var (
	createRemovedSubscriberAutomationsRequestFieldWorkflowID   = big.NewInt(1 << 0)
	createRemovedSubscriberAutomationsRequestFieldEmailAddress = big.NewInt(1 << 1)
)

type CreateRemovedSubscriberAutomationsRequest struct {
	// The unique id for the Automation workflow.
	WorkflowID string `json:"-" url:"-"`
	// The list member's email address.
	EmailAddress string `json:"email_address" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (c *CreateRemovedSubscriberAutomationsRequest) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetWorkflowID sets the WorkflowID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateRemovedSubscriberAutomationsRequest) SetWorkflowID(workflowID string) {
	c.WorkflowID = workflowID
	c.require(createRemovedSubscriberAutomationsRequestFieldWorkflowID)
}

// SetEmailAddress sets the EmailAddress field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateRemovedSubscriberAutomationsRequest) SetEmailAddress(emailAddress string) {
	c.EmailAddress = emailAddress
	c.require(createRemovedSubscriberAutomationsRequestFieldEmailAddress)
}

func (c *CreateRemovedSubscriberAutomationsRequest) UnmarshalJSON(data []byte) error {
	type unmarshaler CreateRemovedSubscriberAutomationsRequest
	var body unmarshaler
	if err := json.Unmarshal(data, &body); err != nil {
		return err
	}
	*c = CreateRemovedSubscriberAutomationsRequest(body)
	return nil
}

func (c *CreateRemovedSubscriberAutomationsRequest) MarshalJSON() ([]byte, error) {
	type embed CreateRemovedSubscriberAutomationsRequest
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

var (
	deleteEmailAutomationsRequestFieldWorkflowID      = big.NewInt(1 << 0)
	deleteEmailAutomationsRequestFieldWorkflowEmailID = big.NewInt(1 << 1)
)

type DeleteEmailAutomationsRequest struct {
	// The unique id for the Automation workflow.
	WorkflowID string `json:"-" url:"-"`
	// The unique id for the Automation workflow email.
	WorkflowEmailID string `json:"-" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (d *DeleteEmailAutomationsRequest) require(field *big.Int) {
	next := new(big.Int)
	if d.explicitFields != nil {
		next.Set(d.explicitFields)
	}
	next.Or(next, field)
	d.explicitFields = next
}

// SetWorkflowID sets the WorkflowID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (d *DeleteEmailAutomationsRequest) SetWorkflowID(workflowID string) {
	d.WorkflowID = workflowID
	d.require(deleteEmailAutomationsRequestFieldWorkflowID)
}

// SetWorkflowEmailID sets the WorkflowEmailID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (d *DeleteEmailAutomationsRequest) SetWorkflowEmailID(workflowEmailID string) {
	d.WorkflowEmailID = workflowEmailID
	d.require(deleteEmailAutomationsRequestFieldWorkflowEmailID)
}

var (
	getAutomationsRequestFieldWorkflowID    = big.NewInt(1 << 0)
	getAutomationsRequestFieldFields        = big.NewInt(1 << 1)
	getAutomationsRequestFieldExcludeFields = big.NewInt(1 << 2)
)

type GetAutomationsRequest struct {
	// The unique id for the Automation workflow.
	WorkflowID string `json:"-" url:"-"`
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (g *GetAutomationsRequest) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetWorkflowID sets the WorkflowID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetAutomationsRequest) SetWorkflowID(workflowID string) {
	g.WorkflowID = workflowID
	g.require(getAutomationsRequestFieldWorkflowID)
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetAutomationsRequest) SetFields(fields []*string) {
	g.Fields = fields
	g.require(getAutomationsRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetAutomationsRequest) SetExcludeFields(excludeFields []*string) {
	g.ExcludeFields = excludeFields
	g.require(getAutomationsRequestFieldExcludeFields)
}

var (
	getEmailAutomationsRequestFieldWorkflowID      = big.NewInt(1 << 0)
	getEmailAutomationsRequestFieldWorkflowEmailID = big.NewInt(1 << 1)
)

type GetEmailAutomationsRequest struct {
	// The unique id for the Automation workflow.
	WorkflowID string `json:"-" url:"-"`
	// The unique id for the Automation workflow email.
	WorkflowEmailID string `json:"-" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (g *GetEmailAutomationsRequest) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetWorkflowID sets the WorkflowID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetEmailAutomationsRequest) SetWorkflowID(workflowID string) {
	g.WorkflowID = workflowID
	g.require(getEmailAutomationsRequestFieldWorkflowID)
}

// SetWorkflowEmailID sets the WorkflowEmailID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetEmailAutomationsRequest) SetWorkflowEmailID(workflowEmailID string) {
	g.WorkflowEmailID = workflowEmailID
	g.require(getEmailAutomationsRequestFieldWorkflowEmailID)
}

var (
	getEmailQueueAutomationsRequestFieldWorkflowID      = big.NewInt(1 << 0)
	getEmailQueueAutomationsRequestFieldWorkflowEmailID = big.NewInt(1 << 1)
	getEmailQueueAutomationsRequestFieldSubscriberHash  = big.NewInt(1 << 2)
)

type GetEmailQueueAutomationsRequest struct {
	// The unique id for the Automation workflow.
	WorkflowID string `json:"-" url:"-"`
	// The unique id for the Automation workflow email.
	WorkflowEmailID string `json:"-" url:"-"`
	// The MD5 hash of the lowercase version of the list member's email address.
	SubscriberHash string `json:"-" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (g *GetEmailQueueAutomationsRequest) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetWorkflowID sets the WorkflowID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetEmailQueueAutomationsRequest) SetWorkflowID(workflowID string) {
	g.WorkflowID = workflowID
	g.require(getEmailQueueAutomationsRequestFieldWorkflowID)
}

// SetWorkflowEmailID sets the WorkflowEmailID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetEmailQueueAutomationsRequest) SetWorkflowEmailID(workflowEmailID string) {
	g.WorkflowEmailID = workflowEmailID
	g.require(getEmailQueueAutomationsRequestFieldWorkflowEmailID)
}

// SetSubscriberHash sets the SubscriberHash field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetEmailQueueAutomationsRequest) SetSubscriberHash(subscriberHash string) {
	g.SubscriberHash = subscriberHash
	g.require(getEmailQueueAutomationsRequestFieldSubscriberHash)
}

var (
	getRemovedSubscriberAutomationsRequestFieldWorkflowID     = big.NewInt(1 << 0)
	getRemovedSubscriberAutomationsRequestFieldSubscriberHash = big.NewInt(1 << 1)
)

type GetRemovedSubscriberAutomationsRequest struct {
	// The unique id for the Automation workflow.
	WorkflowID string `json:"-" url:"-"`
	// The MD5 hash of the lowercase version of the list member's email address.
	SubscriberHash string `json:"-" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (g *GetRemovedSubscriberAutomationsRequest) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetWorkflowID sets the WorkflowID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetRemovedSubscriberAutomationsRequest) SetWorkflowID(workflowID string) {
	g.WorkflowID = workflowID
	g.require(getRemovedSubscriberAutomationsRequestFieldWorkflowID)
}

// SetSubscriberHash sets the SubscriberHash field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetRemovedSubscriberAutomationsRequest) SetSubscriberHash(subscriberHash string) {
	g.SubscriberHash = subscriberHash
	g.require(getRemovedSubscriberAutomationsRequestFieldSubscriberHash)
}

var (
	listAutomationsRequestFieldCount            = big.NewInt(1 << 0)
	listAutomationsRequestFieldOffset           = big.NewInt(1 << 1)
	listAutomationsRequestFieldFields           = big.NewInt(1 << 2)
	listAutomationsRequestFieldExcludeFields    = big.NewInt(1 << 3)
	listAutomationsRequestFieldBeforeCreateTime = big.NewInt(1 << 4)
	listAutomationsRequestFieldSinceCreateTime  = big.NewInt(1 << 5)
	listAutomationsRequestFieldBeforeStartTime  = big.NewInt(1 << 6)
	listAutomationsRequestFieldSinceStartTime   = big.NewInt(1 << 7)
	listAutomationsRequestFieldStatus           = big.NewInt(1 << 8)
)

type ListAutomationsRequest struct {
	// The number of records to return. Default value is 10. Maximum value is 1000
	Count *int `json:"-" url:"count,omitempty"`
	// Used for [pagination](https://mailchimp.com/developer/marketing/docs/methods-parameters/#pagination), this is the number of records from a collection to skip. Default value is 0.
	Offset *int `json:"-" url:"offset,omitempty"`
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`
	// Restrict the response to automations created before this time. Uses the ISO 8601 time format: 2015-10-21T15:41:36+00:00.
	BeforeCreateTime *time.Time `json:"-" url:"before_create_time,omitempty"`
	// Restrict the response to automations created after this time. Uses the ISO 8601 time format: 2015-10-21T15:41:36+00:00.
	SinceCreateTime *time.Time `json:"-" url:"since_create_time,omitempty"`
	// Restrict the response to automations started before this time. Uses the ISO 8601 time format: 2015-10-21T15:41:36+00:00.
	BeforeStartTime *time.Time `json:"-" url:"before_start_time,omitempty"`
	// Restrict the response to automations started after this time. Uses the ISO 8601 time format: 2015-10-21T15:41:36+00:00.
	SinceStartTime *time.Time `json:"-" url:"since_start_time,omitempty"`
	// Restrict the results to automations with the specified status.
	Status *ListAutomationsRequestStatus `json:"-" url:"status,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (l *ListAutomationsRequest) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetCount sets the Count field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListAutomationsRequest) SetCount(count *int) {
	l.Count = count
	l.require(listAutomationsRequestFieldCount)
}

// SetOffset sets the Offset field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListAutomationsRequest) SetOffset(offset *int) {
	l.Offset = offset
	l.require(listAutomationsRequestFieldOffset)
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListAutomationsRequest) SetFields(fields []*string) {
	l.Fields = fields
	l.require(listAutomationsRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListAutomationsRequest) SetExcludeFields(excludeFields []*string) {
	l.ExcludeFields = excludeFields
	l.require(listAutomationsRequestFieldExcludeFields)
}

// SetBeforeCreateTime sets the BeforeCreateTime field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListAutomationsRequest) SetBeforeCreateTime(beforeCreateTime *time.Time) {
	l.BeforeCreateTime = beforeCreateTime
	l.require(listAutomationsRequestFieldBeforeCreateTime)
}

// SetSinceCreateTime sets the SinceCreateTime field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListAutomationsRequest) SetSinceCreateTime(sinceCreateTime *time.Time) {
	l.SinceCreateTime = sinceCreateTime
	l.require(listAutomationsRequestFieldSinceCreateTime)
}

// SetBeforeStartTime sets the BeforeStartTime field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListAutomationsRequest) SetBeforeStartTime(beforeStartTime *time.Time) {
	l.BeforeStartTime = beforeStartTime
	l.require(listAutomationsRequestFieldBeforeStartTime)
}

// SetSinceStartTime sets the SinceStartTime field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListAutomationsRequest) SetSinceStartTime(sinceStartTime *time.Time) {
	l.SinceStartTime = sinceStartTime
	l.require(listAutomationsRequestFieldSinceStartTime)
}

// SetStatus sets the Status field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListAutomationsRequest) SetStatus(status *ListAutomationsRequestStatus) {
	l.Status = status
	l.require(listAutomationsRequestFieldStatus)
}

var (
	listEmailQueueAutomationsRequestFieldWorkflowID      = big.NewInt(1 << 0)
	listEmailQueueAutomationsRequestFieldWorkflowEmailID = big.NewInt(1 << 1)
)

type ListEmailQueueAutomationsRequest struct {
	// The unique id for the Automation workflow.
	WorkflowID string `json:"-" url:"-"`
	// The unique id for the Automation workflow email.
	WorkflowEmailID string `json:"-" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (l *ListEmailQueueAutomationsRequest) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetWorkflowID sets the WorkflowID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEmailQueueAutomationsRequest) SetWorkflowID(workflowID string) {
	l.WorkflowID = workflowID
	l.require(listEmailQueueAutomationsRequestFieldWorkflowID)
}

// SetWorkflowEmailID sets the WorkflowEmailID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEmailQueueAutomationsRequest) SetWorkflowEmailID(workflowEmailID string) {
	l.WorkflowEmailID = workflowEmailID
	l.require(listEmailQueueAutomationsRequestFieldWorkflowEmailID)
}

var (
	listEmailsAutomationsRequestFieldWorkflowID = big.NewInt(1 << 0)
)

type ListEmailsAutomationsRequest struct {
	// The unique id for the Automation workflow.
	WorkflowID string `json:"-" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (l *ListEmailsAutomationsRequest) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetWorkflowID sets the WorkflowID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEmailsAutomationsRequest) SetWorkflowID(workflowID string) {
	l.WorkflowID = workflowID
	l.require(listEmailsAutomationsRequestFieldWorkflowID)
}

var (
	listRemovedSubscribersAutomationsRequestFieldWorkflowID = big.NewInt(1 << 0)
)

type ListRemovedSubscribersAutomationsRequest struct {
	// The unique id for the Automation workflow.
	WorkflowID string `json:"-" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (l *ListRemovedSubscribersAutomationsRequest) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetWorkflowID sets the WorkflowID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListRemovedSubscribersAutomationsRequest) SetWorkflowID(workflowID string) {
	l.WorkflowID = workflowID
	l.require(listRemovedSubscribersAutomationsRequestFieldWorkflowID)
}

var (
	automationWorkflowFieldLinks           = big.NewInt(1 << 0)
	automationWorkflowFieldCreateTime      = big.NewInt(1 << 1)
	automationWorkflowFieldEmailsSent      = big.NewInt(1 << 2)
	automationWorkflowFieldID              = big.NewInt(1 << 3)
	automationWorkflowFieldRecipients      = big.NewInt(1 << 4)
	automationWorkflowFieldReportSummary   = big.NewInt(1 << 5)
	automationWorkflowFieldSettings        = big.NewInt(1 << 6)
	automationWorkflowFieldStartTime       = big.NewInt(1 << 7)
	automationWorkflowFieldStatus          = big.NewInt(1 << 8)
	automationWorkflowFieldTracking        = big.NewInt(1 << 9)
	automationWorkflowFieldTriggerSettings = big.NewInt(1 << 10)
)

// A summary of an individual Automation workflow's settings and content.
type AutomationWorkflow struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*AutomationWorkflowLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// The date and time the Automation was created in ISO 8601 format.
	CreateTime *time.Time `json:"create_time,omitempty" url:"create_time,omitempty"`
	// The total number of emails sent for the Automation.
	EmailsSent *int `json:"emails_sent,omitempty" url:"emails_sent,omitempty"`
	// A string that identifies the Automation.
	ID *string `json:"id,omitempty" url:"id,omitempty"`
	// List settings for the Automation.
	Recipients *AutomationWorkflowRecipients `json:"recipients,omitempty" url:"recipients,omitempty"`
	// A summary of opens and clicks for sent campaigns.
	ReportSummary *AutomationWorkflowReportSummary `json:"report_summary,omitempty" url:"report_summary,omitempty"`
	// The settings for the Automation workflow.
	Settings *AutomationWorkflowSettings `json:"settings,omitempty" url:"settings,omitempty"`
	// The date and time the Automation was started in ISO 8601 format.
	StartTime *time.Time `json:"start_time,omitempty" url:"start_time,omitempty"`
	// The current status of the Automation.
	Status *AutomationWorkflowStatus `json:"status,omitempty" url:"status,omitempty"`
	// The tracking options for the Automation.
	Tracking *AutomationWorkflowTracking `json:"tracking,omitempty" url:"tracking,omitempty"`
	// Available triggers for Automation workflows.
	TriggerSettings *AutomationWorkflowTriggerSettings `json:"trigger_settings,omitempty" url:"trigger_settings,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (a *AutomationWorkflow) GetLinks() []*AutomationWorkflowLinksItem {
	if a == nil {
		return nil
	}
	return a.Links
}

func (a *AutomationWorkflow) GetCreateTime() *time.Time {
	if a == nil {
		return nil
	}
	return a.CreateTime
}

func (a *AutomationWorkflow) GetEmailsSent() *int {
	if a == nil {
		return nil
	}
	return a.EmailsSent
}

func (a *AutomationWorkflow) GetID() *string {
	if a == nil {
		return nil
	}
	return a.ID
}

func (a *AutomationWorkflow) GetRecipients() *AutomationWorkflowRecipients {
	if a == nil {
		return nil
	}
	return a.Recipients
}

func (a *AutomationWorkflow) GetReportSummary() *AutomationWorkflowReportSummary {
	if a == nil {
		return nil
	}
	return a.ReportSummary
}

func (a *AutomationWorkflow) GetSettings() *AutomationWorkflowSettings {
	if a == nil {
		return nil
	}
	return a.Settings
}

func (a *AutomationWorkflow) GetStartTime() *time.Time {
	if a == nil {
		return nil
	}
	return a.StartTime
}

func (a *AutomationWorkflow) GetStatus() *AutomationWorkflowStatus {
	if a == nil {
		return nil
	}
	return a.Status
}

func (a *AutomationWorkflow) GetTracking() *AutomationWorkflowTracking {
	if a == nil {
		return nil
	}
	return a.Tracking
}

func (a *AutomationWorkflow) GetTriggerSettings() *AutomationWorkflowTriggerSettings {
	if a == nil {
		return nil
	}
	return a.TriggerSettings
}

func (a *AutomationWorkflow) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a *AutomationWorkflow) require(field *big.Int) {
	next := new(big.Int)
	if a.explicitFields != nil {
		next.Set(a.explicitFields)
	}
	next.Or(next, field)
	a.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflow) SetLinks(links []*AutomationWorkflowLinksItem) {
	a.Links = links
	a.require(automationWorkflowFieldLinks)
}

// SetCreateTime sets the CreateTime field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflow) SetCreateTime(createTime *time.Time) {
	a.CreateTime = createTime
	a.require(automationWorkflowFieldCreateTime)
}

// SetEmailsSent sets the EmailsSent field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflow) SetEmailsSent(emailsSent *int) {
	a.EmailsSent = emailsSent
	a.require(automationWorkflowFieldEmailsSent)
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflow) SetID(id *string) {
	a.ID = id
	a.require(automationWorkflowFieldID)
}

// SetRecipients sets the Recipients field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflow) SetRecipients(recipients *AutomationWorkflowRecipients) {
	a.Recipients = recipients
	a.require(automationWorkflowFieldRecipients)
}

// SetReportSummary sets the ReportSummary field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflow) SetReportSummary(reportSummary *AutomationWorkflowReportSummary) {
	a.ReportSummary = reportSummary
	a.require(automationWorkflowFieldReportSummary)
}

// SetSettings sets the Settings field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflow) SetSettings(settings *AutomationWorkflowSettings) {
	a.Settings = settings
	a.require(automationWorkflowFieldSettings)
}

// SetStartTime sets the StartTime field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflow) SetStartTime(startTime *time.Time) {
	a.StartTime = startTime
	a.require(automationWorkflowFieldStartTime)
}

// SetStatus sets the Status field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflow) SetStatus(status *AutomationWorkflowStatus) {
	a.Status = status
	a.require(automationWorkflowFieldStatus)
}

// SetTracking sets the Tracking field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflow) SetTracking(tracking *AutomationWorkflowTracking) {
	a.Tracking = tracking
	a.require(automationWorkflowFieldTracking)
}

// SetTriggerSettings sets the TriggerSettings field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflow) SetTriggerSettings(triggerSettings *AutomationWorkflowTriggerSettings) {
	a.TriggerSettings = triggerSettings
	a.require(automationWorkflowFieldTriggerSettings)
}

func (a *AutomationWorkflow) UnmarshalJSON(data []byte) error {
	type embed AutomationWorkflow
	var unmarshaler = struct {
		embed
		CreateTime *internal.DateTime `json:"create_time,omitempty"`
		StartTime  *internal.DateTime `json:"start_time,omitempty"`
	}{
		embed: embed(*a),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*a = AutomationWorkflow(unmarshaler.embed)
	a.CreateTime = unmarshaler.CreateTime.TimePtr()
	a.StartTime = unmarshaler.StartTime.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	a.rawJSON = json.RawMessage(data)
	return nil
}

func (a *AutomationWorkflow) MarshalJSON() ([]byte, error) {
	type embed AutomationWorkflow
	var marshaler = struct {
		embed
		CreateTime *internal.DateTime `json:"create_time,omitempty"`
		StartTime  *internal.DateTime `json:"start_time,omitempty"`
	}{
		embed:      embed(*a),
		CreateTime: internal.NewOptionalDateTime(a.CreateTime),
		StartTime:  internal.NewOptionalDateTime(a.StartTime),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, a.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (a *AutomationWorkflow) String() string {
	if a == nil {
		return "<nil>"
	}
	if len(a.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(a.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(a); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", a)
}

var (
	automationWorkflowEmailFieldLinks             = big.NewInt(1 << 0)
	automationWorkflowEmailFieldArchiveURL        = big.NewInt(1 << 1)
	automationWorkflowEmailFieldContentType       = big.NewInt(1 << 2)
	automationWorkflowEmailFieldCreateTime        = big.NewInt(1 << 3)
	automationWorkflowEmailFieldDelay             = big.NewInt(1 << 4)
	automationWorkflowEmailFieldEmailsSent        = big.NewInt(1 << 5)
	automationWorkflowEmailFieldHasLogoMergeTag   = big.NewInt(1 << 6)
	automationWorkflowEmailFieldID                = big.NewInt(1 << 7)
	automationWorkflowEmailFieldNeedsBlockRefresh = big.NewInt(1 << 8)
	automationWorkflowEmailFieldPosition          = big.NewInt(1 << 9)
	automationWorkflowEmailFieldRecipients        = big.NewInt(1 << 10)
	automationWorkflowEmailFieldReportSummary     = big.NewInt(1 << 11)
	automationWorkflowEmailFieldSendTime          = big.NewInt(1 << 12)
	automationWorkflowEmailFieldSettings          = big.NewInt(1 << 13)
	automationWorkflowEmailFieldSocialCard        = big.NewInt(1 << 14)
	automationWorkflowEmailFieldStartTime         = big.NewInt(1 << 15)
	automationWorkflowEmailFieldStatus            = big.NewInt(1 << 16)
	automationWorkflowEmailFieldTracking          = big.NewInt(1 << 17)
	automationWorkflowEmailFieldTriggerSettings   = big.NewInt(1 << 18)
	automationWorkflowEmailFieldWebID             = big.NewInt(1 << 19)
	automationWorkflowEmailFieldWorkflowID        = big.NewInt(1 << 20)
)

// A summary of an individual Automation workflow email.
type AutomationWorkflowEmail struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*AutomationWorkflowEmailLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// The link to the campaign's archive version in ISO 8601 format.
	ArchiveURL *string `json:"archive_url,omitempty" url:"archive_url,omitempty"`
	// How the campaign's content is put together ('template', 'drag_and_drop', 'html', 'url').
	ContentType *string `json:"content_type,omitempty" url:"content_type,omitempty"`
	// The date and time the campaign was created in ISO 8601 format.
	CreateTime *time.Time `json:"create_time,omitempty" url:"create_time,omitempty"`
	// The delay settings for an Automation email.
	Delay *AutomationWorkflowEmailDelay `json:"delay,omitempty" url:"delay,omitempty"`
	// The total number of emails sent for this campaign.
	EmailsSent *int `json:"emails_sent,omitempty" url:"emails_sent,omitempty"`
	// Determines if the campaign contains the *|BRAND:LOGO|* merge tag.
	HasLogoMergeTag *bool `json:"has_logo_merge_tag,omitempty" url:"has_logo_merge_tag,omitempty"`
	// A string that uniquely identifies the Automation email.
	ID *string `json:"id,omitempty" url:"id,omitempty"`
	// Determines if the automation email needs its blocks refreshed by opening the web-based campaign editor.
	NeedsBlockRefresh *bool `json:"needs_block_refresh,omitempty" url:"needs_block_refresh,omitempty"`
	// The position of an Automation email in a workflow.
	Position *int `json:"position,omitempty" url:"position,omitempty"`
	// List settings for the campaign.
	Recipients *AutomationWorkflowEmailRecipients `json:"recipients,omitempty" url:"recipients,omitempty"`
	// For sent campaigns, a summary of opens and clicks.
	ReportSummary *AutomationWorkflowEmailReportSummary `json:"report_summary,omitempty" url:"report_summary,omitempty"`
	// The date and time a campaign was sent in ISO 8601 format
	SendTime *time.Time `json:"send_time,omitempty" url:"send_time,omitempty"`
	// Settings for the campaign including the email subject, from name, and from email address.
	Settings *AutomationWorkflowEmailSettings `json:"settings,omitempty" url:"settings,omitempty"`
	// The preview for the campaign, rendered by social networks like Facebook and Twitter. [Learn more](https://mailchimp.com/help/enable-and-customize-social-cards/).
	SocialCard *AutomationWorkflowEmailSocialCard `json:"social_card,omitempty" url:"social_card,omitempty"`
	// The date and time the campaign was started in ISO 8601 format.
	StartTime *time.Time `json:"start_time,omitempty" url:"start_time,omitempty"`
	// The current status of the campaign.
	Status *AutomationWorkflowEmailStatus `json:"status,omitempty" url:"status,omitempty"`
	// The tracking options for a campaign.
	Tracking *AutomationWorkflowEmailTracking `json:"tracking,omitempty" url:"tracking,omitempty"`
	// Available triggers for Automation workflows.
	TriggerSettings *AutomationWorkflowEmailTriggerSettings `json:"trigger_settings,omitempty" url:"trigger_settings,omitempty"`
	// The ID used in the Mailchimp web application. View this automation in your Mailchimp account at `https://{dc}.admin.mailchimp.com/campaigns/show/?id={web_id}`.
	WebID *int `json:"web_id,omitempty" url:"web_id,omitempty"`
	// A string that uniquely identifies an Automation workflow.
	WorkflowID *string `json:"workflow_id,omitempty" url:"workflow_id,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (a *AutomationWorkflowEmail) GetLinks() []*AutomationWorkflowEmailLinksItem {
	if a == nil {
		return nil
	}
	return a.Links
}

func (a *AutomationWorkflowEmail) GetArchiveURL() *string {
	if a == nil {
		return nil
	}
	return a.ArchiveURL
}

func (a *AutomationWorkflowEmail) GetContentType() *string {
	if a == nil {
		return nil
	}
	return a.ContentType
}

func (a *AutomationWorkflowEmail) GetCreateTime() *time.Time {
	if a == nil {
		return nil
	}
	return a.CreateTime
}

func (a *AutomationWorkflowEmail) GetDelay() *AutomationWorkflowEmailDelay {
	if a == nil {
		return nil
	}
	return a.Delay
}

func (a *AutomationWorkflowEmail) GetEmailsSent() *int {
	if a == nil {
		return nil
	}
	return a.EmailsSent
}

func (a *AutomationWorkflowEmail) GetHasLogoMergeTag() *bool {
	if a == nil {
		return nil
	}
	return a.HasLogoMergeTag
}

func (a *AutomationWorkflowEmail) GetID() *string {
	if a == nil {
		return nil
	}
	return a.ID
}

func (a *AutomationWorkflowEmail) GetNeedsBlockRefresh() *bool {
	if a == nil {
		return nil
	}
	return a.NeedsBlockRefresh
}

func (a *AutomationWorkflowEmail) GetPosition() *int {
	if a == nil {
		return nil
	}
	return a.Position
}

func (a *AutomationWorkflowEmail) GetRecipients() *AutomationWorkflowEmailRecipients {
	if a == nil {
		return nil
	}
	return a.Recipients
}

func (a *AutomationWorkflowEmail) GetReportSummary() *AutomationWorkflowEmailReportSummary {
	if a == nil {
		return nil
	}
	return a.ReportSummary
}

func (a *AutomationWorkflowEmail) GetSendTime() *time.Time {
	if a == nil {
		return nil
	}
	return a.SendTime
}

func (a *AutomationWorkflowEmail) GetSettings() *AutomationWorkflowEmailSettings {
	if a == nil {
		return nil
	}
	return a.Settings
}

func (a *AutomationWorkflowEmail) GetSocialCard() *AutomationWorkflowEmailSocialCard {
	if a == nil {
		return nil
	}
	return a.SocialCard
}

func (a *AutomationWorkflowEmail) GetStartTime() *time.Time {
	if a == nil {
		return nil
	}
	return a.StartTime
}

func (a *AutomationWorkflowEmail) GetStatus() *AutomationWorkflowEmailStatus {
	if a == nil {
		return nil
	}
	return a.Status
}

func (a *AutomationWorkflowEmail) GetTracking() *AutomationWorkflowEmailTracking {
	if a == nil {
		return nil
	}
	return a.Tracking
}

func (a *AutomationWorkflowEmail) GetTriggerSettings() *AutomationWorkflowEmailTriggerSettings {
	if a == nil {
		return nil
	}
	return a.TriggerSettings
}

func (a *AutomationWorkflowEmail) GetWebID() *int {
	if a == nil {
		return nil
	}
	return a.WebID
}

func (a *AutomationWorkflowEmail) GetWorkflowID() *string {
	if a == nil {
		return nil
	}
	return a.WorkflowID
}

func (a *AutomationWorkflowEmail) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a *AutomationWorkflowEmail) require(field *big.Int) {
	next := new(big.Int)
	if a.explicitFields != nil {
		next.Set(a.explicitFields)
	}
	next.Or(next, field)
	a.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmail) SetLinks(links []*AutomationWorkflowEmailLinksItem) {
	a.Links = links
	a.require(automationWorkflowEmailFieldLinks)
}

// SetArchiveURL sets the ArchiveURL field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmail) SetArchiveURL(archiveURL *string) {
	a.ArchiveURL = archiveURL
	a.require(automationWorkflowEmailFieldArchiveURL)
}

// SetContentType sets the ContentType field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmail) SetContentType(contentType *string) {
	a.ContentType = contentType
	a.require(automationWorkflowEmailFieldContentType)
}

// SetCreateTime sets the CreateTime field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmail) SetCreateTime(createTime *time.Time) {
	a.CreateTime = createTime
	a.require(automationWorkflowEmailFieldCreateTime)
}

// SetDelay sets the Delay field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmail) SetDelay(delay *AutomationWorkflowEmailDelay) {
	a.Delay = delay
	a.require(automationWorkflowEmailFieldDelay)
}

// SetEmailsSent sets the EmailsSent field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmail) SetEmailsSent(emailsSent *int) {
	a.EmailsSent = emailsSent
	a.require(automationWorkflowEmailFieldEmailsSent)
}

// SetHasLogoMergeTag sets the HasLogoMergeTag field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmail) SetHasLogoMergeTag(hasLogoMergeTag *bool) {
	a.HasLogoMergeTag = hasLogoMergeTag
	a.require(automationWorkflowEmailFieldHasLogoMergeTag)
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmail) SetID(id *string) {
	a.ID = id
	a.require(automationWorkflowEmailFieldID)
}

// SetNeedsBlockRefresh sets the NeedsBlockRefresh field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmail) SetNeedsBlockRefresh(needsBlockRefresh *bool) {
	a.NeedsBlockRefresh = needsBlockRefresh
	a.require(automationWorkflowEmailFieldNeedsBlockRefresh)
}

// SetPosition sets the Position field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmail) SetPosition(position *int) {
	a.Position = position
	a.require(automationWorkflowEmailFieldPosition)
}

// SetRecipients sets the Recipients field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmail) SetRecipients(recipients *AutomationWorkflowEmailRecipients) {
	a.Recipients = recipients
	a.require(automationWorkflowEmailFieldRecipients)
}

// SetReportSummary sets the ReportSummary field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmail) SetReportSummary(reportSummary *AutomationWorkflowEmailReportSummary) {
	a.ReportSummary = reportSummary
	a.require(automationWorkflowEmailFieldReportSummary)
}

// SetSendTime sets the SendTime field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmail) SetSendTime(sendTime *time.Time) {
	a.SendTime = sendTime
	a.require(automationWorkflowEmailFieldSendTime)
}

// SetSettings sets the Settings field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmail) SetSettings(settings *AutomationWorkflowEmailSettings) {
	a.Settings = settings
	a.require(automationWorkflowEmailFieldSettings)
}

// SetSocialCard sets the SocialCard field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmail) SetSocialCard(socialCard *AutomationWorkflowEmailSocialCard) {
	a.SocialCard = socialCard
	a.require(automationWorkflowEmailFieldSocialCard)
}

// SetStartTime sets the StartTime field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmail) SetStartTime(startTime *time.Time) {
	a.StartTime = startTime
	a.require(automationWorkflowEmailFieldStartTime)
}

// SetStatus sets the Status field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmail) SetStatus(status *AutomationWorkflowEmailStatus) {
	a.Status = status
	a.require(automationWorkflowEmailFieldStatus)
}

// SetTracking sets the Tracking field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmail) SetTracking(tracking *AutomationWorkflowEmailTracking) {
	a.Tracking = tracking
	a.require(automationWorkflowEmailFieldTracking)
}

// SetTriggerSettings sets the TriggerSettings field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmail) SetTriggerSettings(triggerSettings *AutomationWorkflowEmailTriggerSettings) {
	a.TriggerSettings = triggerSettings
	a.require(automationWorkflowEmailFieldTriggerSettings)
}

// SetWebID sets the WebID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmail) SetWebID(webID *int) {
	a.WebID = webID
	a.require(automationWorkflowEmailFieldWebID)
}

// SetWorkflowID sets the WorkflowID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmail) SetWorkflowID(workflowID *string) {
	a.WorkflowID = workflowID
	a.require(automationWorkflowEmailFieldWorkflowID)
}

func (a *AutomationWorkflowEmail) UnmarshalJSON(data []byte) error {
	type embed AutomationWorkflowEmail
	var unmarshaler = struct {
		embed
		CreateTime *internal.DateTime `json:"create_time,omitempty"`
		SendTime   *internal.DateTime `json:"send_time,omitempty"`
		StartTime  *internal.DateTime `json:"start_time,omitempty"`
	}{
		embed: embed(*a),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*a = AutomationWorkflowEmail(unmarshaler.embed)
	a.CreateTime = unmarshaler.CreateTime.TimePtr()
	a.SendTime = unmarshaler.SendTime.TimePtr()
	a.StartTime = unmarshaler.StartTime.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	a.rawJSON = json.RawMessage(data)
	return nil
}

func (a *AutomationWorkflowEmail) MarshalJSON() ([]byte, error) {
	type embed AutomationWorkflowEmail
	var marshaler = struct {
		embed
		CreateTime *internal.DateTime `json:"create_time,omitempty"`
		SendTime   *internal.DateTime `json:"send_time,omitempty"`
		StartTime  *internal.DateTime `json:"start_time,omitempty"`
	}{
		embed:      embed(*a),
		CreateTime: internal.NewOptionalDateTime(a.CreateTime),
		SendTime:   internal.NewOptionalDateTime(a.SendTime),
		StartTime:  internal.NewOptionalDateTime(a.StartTime),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, a.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (a *AutomationWorkflowEmail) String() string {
	if a == nil {
		return "<nil>"
	}
	if len(a.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(a.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(a); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", a)
}

var (
	automationWorkflowEmailDelayFieldAction            = big.NewInt(1 << 0)
	automationWorkflowEmailDelayFieldActionDescription = big.NewInt(1 << 1)
	automationWorkflowEmailDelayFieldAmount            = big.NewInt(1 << 2)
	automationWorkflowEmailDelayFieldDirection         = big.NewInt(1 << 3)
	automationWorkflowEmailDelayFieldFullDescription   = big.NewInt(1 << 4)
	automationWorkflowEmailDelayFieldType              = big.NewInt(1 << 5)
)

// The delay settings for an Automation email.
type AutomationWorkflowEmailDelay struct {
	// The action that triggers the delay of an Automation email.
	Action *AutomationWorkflowEmailDelayAction `json:"action,omitempty" url:"action,omitempty"`
	// The user-friendly description of the action that triggers an Automation email.
	ActionDescription *string `json:"action_description,omitempty" url:"action_description,omitempty"`
	// The delay amount for an Automation email.
	Amount *int `json:"amount,omitempty" url:"amount,omitempty"`
	// Whether the delay settings describe before or after the delay action of an Automation email.
	Direction *AutomationWorkflowEmailDelayDirection `json:"direction,omitempty" url:"direction,omitempty"`
	// The user-friendly description of the delay and trigger action settings for an Automation email.
	FullDescription *string `json:"full_description,omitempty" url:"full_description,omitempty"`
	// The type of delay for an Automation email.
	Type *AutomationWorkflowEmailDelayType `json:"type,omitempty" url:"type,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (a *AutomationWorkflowEmailDelay) GetAction() *AutomationWorkflowEmailDelayAction {
	if a == nil {
		return nil
	}
	return a.Action
}

func (a *AutomationWorkflowEmailDelay) GetActionDescription() *string {
	if a == nil {
		return nil
	}
	return a.ActionDescription
}

func (a *AutomationWorkflowEmailDelay) GetAmount() *int {
	if a == nil {
		return nil
	}
	return a.Amount
}

func (a *AutomationWorkflowEmailDelay) GetDirection() *AutomationWorkflowEmailDelayDirection {
	if a == nil {
		return nil
	}
	return a.Direction
}

func (a *AutomationWorkflowEmailDelay) GetFullDescription() *string {
	if a == nil {
		return nil
	}
	return a.FullDescription
}

func (a *AutomationWorkflowEmailDelay) GetType() *AutomationWorkflowEmailDelayType {
	if a == nil {
		return nil
	}
	return a.Type
}

func (a *AutomationWorkflowEmailDelay) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a *AutomationWorkflowEmailDelay) require(field *big.Int) {
	next := new(big.Int)
	if a.explicitFields != nil {
		next.Set(a.explicitFields)
	}
	next.Or(next, field)
	a.explicitFields = next
}

// SetAction sets the Action field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailDelay) SetAction(action *AutomationWorkflowEmailDelayAction) {
	a.Action = action
	a.require(automationWorkflowEmailDelayFieldAction)
}

// SetActionDescription sets the ActionDescription field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailDelay) SetActionDescription(actionDescription *string) {
	a.ActionDescription = actionDescription
	a.require(automationWorkflowEmailDelayFieldActionDescription)
}

// SetAmount sets the Amount field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailDelay) SetAmount(amount *int) {
	a.Amount = amount
	a.require(automationWorkflowEmailDelayFieldAmount)
}

// SetDirection sets the Direction field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailDelay) SetDirection(direction *AutomationWorkflowEmailDelayDirection) {
	a.Direction = direction
	a.require(automationWorkflowEmailDelayFieldDirection)
}

// SetFullDescription sets the FullDescription field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailDelay) SetFullDescription(fullDescription *string) {
	a.FullDescription = fullDescription
	a.require(automationWorkflowEmailDelayFieldFullDescription)
}

// SetType sets the Type field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailDelay) SetType(type_ *AutomationWorkflowEmailDelayType) {
	a.Type = type_
	a.require(automationWorkflowEmailDelayFieldType)
}

func (a *AutomationWorkflowEmailDelay) UnmarshalJSON(data []byte) error {
	type unmarshaler AutomationWorkflowEmailDelay
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*a = AutomationWorkflowEmailDelay(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	a.rawJSON = json.RawMessage(data)
	return nil
}

func (a *AutomationWorkflowEmailDelay) MarshalJSON() ([]byte, error) {
	type embed AutomationWorkflowEmailDelay
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, a.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (a *AutomationWorkflowEmailDelay) String() string {
	if a == nil {
		return "<nil>"
	}
	if len(a.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(a.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(a); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", a)
}

// The action that triggers the delay of an Automation email.
type AutomationWorkflowEmailDelayAction string

const (
	AutomationWorkflowEmailDelayActionPreviousCampaignSent            AutomationWorkflowEmailDelayAction = "previous_campaign_sent"
	AutomationWorkflowEmailDelayActionPreviousCampaignOpened          AutomationWorkflowEmailDelayAction = "previous_campaign_opened"
	AutomationWorkflowEmailDelayActionPreviousCampaignNotOpened       AutomationWorkflowEmailDelayAction = "previous_campaign_not_opened"
	AutomationWorkflowEmailDelayActionPreviousCampaignClickedAny      AutomationWorkflowEmailDelayAction = "previous_campaign_clicked_any"
	AutomationWorkflowEmailDelayActionPreviousCampaignNotClickedAny   AutomationWorkflowEmailDelayAction = "previous_campaign_not_clicked_any"
	AutomationWorkflowEmailDelayActionPreviousCampaignSpecificClicked AutomationWorkflowEmailDelayAction = "previous_campaign_specific_clicked"
	AutomationWorkflowEmailDelayActionEcommBoughtAny                  AutomationWorkflowEmailDelayAction = "ecomm_bought_any"
	AutomationWorkflowEmailDelayActionEcommBoughtProduct              AutomationWorkflowEmailDelayAction = "ecomm_bought_product"
	AutomationWorkflowEmailDelayActionEcommBoughtCategory             AutomationWorkflowEmailDelayAction = "ecomm_bought_category"
	AutomationWorkflowEmailDelayActionEcommNotBoughtAny               AutomationWorkflowEmailDelayAction = "ecomm_not_bought_any"
	AutomationWorkflowEmailDelayActionEcommAbandonedCart              AutomationWorkflowEmailDelayAction = "ecomm_abandoned_cart"
	AutomationWorkflowEmailDelayActionCampaignSent                    AutomationWorkflowEmailDelayAction = "campaign_sent"
	AutomationWorkflowEmailDelayActionOpenedEmail                     AutomationWorkflowEmailDelayAction = "opened_email"
	AutomationWorkflowEmailDelayActionNotOpenedEmail                  AutomationWorkflowEmailDelayAction = "not_opened_email"
	AutomationWorkflowEmailDelayActionClickedEmail                    AutomationWorkflowEmailDelayAction = "clicked_email"
	AutomationWorkflowEmailDelayActionNotClickedEmail                 AutomationWorkflowEmailDelayAction = "not_clicked_email"
	AutomationWorkflowEmailDelayActionCampaignSpecificClicked         AutomationWorkflowEmailDelayAction = "campaign_specific_clicked"
	AutomationWorkflowEmailDelayActionManual                          AutomationWorkflowEmailDelayAction = "manual"
	AutomationWorkflowEmailDelayActionSignup                          AutomationWorkflowEmailDelayAction = "signup"
	AutomationWorkflowEmailDelayActionMergeChanged                    AutomationWorkflowEmailDelayAction = "merge_changed"
	AutomationWorkflowEmailDelayActionGroupAdd                        AutomationWorkflowEmailDelayAction = "group_add"
	AutomationWorkflowEmailDelayActionGroupRemove                     AutomationWorkflowEmailDelayAction = "group_remove"
	AutomationWorkflowEmailDelayActionMandrillSent                    AutomationWorkflowEmailDelayAction = "mandrill_sent"
	AutomationWorkflowEmailDelayActionMandrillOpened                  AutomationWorkflowEmailDelayAction = "mandrill_opened"
	AutomationWorkflowEmailDelayActionMandrillClicked                 AutomationWorkflowEmailDelayAction = "mandrill_clicked"
	AutomationWorkflowEmailDelayActionMandrillAny                     AutomationWorkflowEmailDelayAction = "mandrill_any"
	AutomationWorkflowEmailDelayActionAPI                             AutomationWorkflowEmailDelayAction = "api"
	AutomationWorkflowEmailDelayActionGoal                            AutomationWorkflowEmailDelayAction = "goal"
	AutomationWorkflowEmailDelayActionAnnual                          AutomationWorkflowEmailDelayAction = "annual"
	AutomationWorkflowEmailDelayActionBirthday                        AutomationWorkflowEmailDelayAction = "birthday"
	AutomationWorkflowEmailDelayActionDate                            AutomationWorkflowEmailDelayAction = "date"
	AutomationWorkflowEmailDelayActionDateAdded                       AutomationWorkflowEmailDelayAction = "date_added"
	AutomationWorkflowEmailDelayActionTagAdd                          AutomationWorkflowEmailDelayAction = "tag_add"
)

func NewAutomationWorkflowEmailDelayActionFromString(s string) (AutomationWorkflowEmailDelayAction, error) {
	switch s {
	case "previous_campaign_sent":
		return AutomationWorkflowEmailDelayActionPreviousCampaignSent, nil
	case "previous_campaign_opened":
		return AutomationWorkflowEmailDelayActionPreviousCampaignOpened, nil
	case "previous_campaign_not_opened":
		return AutomationWorkflowEmailDelayActionPreviousCampaignNotOpened, nil
	case "previous_campaign_clicked_any":
		return AutomationWorkflowEmailDelayActionPreviousCampaignClickedAny, nil
	case "previous_campaign_not_clicked_any":
		return AutomationWorkflowEmailDelayActionPreviousCampaignNotClickedAny, nil
	case "previous_campaign_specific_clicked":
		return AutomationWorkflowEmailDelayActionPreviousCampaignSpecificClicked, nil
	case "ecomm_bought_any":
		return AutomationWorkflowEmailDelayActionEcommBoughtAny, nil
	case "ecomm_bought_product":
		return AutomationWorkflowEmailDelayActionEcommBoughtProduct, nil
	case "ecomm_bought_category":
		return AutomationWorkflowEmailDelayActionEcommBoughtCategory, nil
	case "ecomm_not_bought_any":
		return AutomationWorkflowEmailDelayActionEcommNotBoughtAny, nil
	case "ecomm_abandoned_cart":
		return AutomationWorkflowEmailDelayActionEcommAbandonedCart, nil
	case "campaign_sent":
		return AutomationWorkflowEmailDelayActionCampaignSent, nil
	case "opened_email":
		return AutomationWorkflowEmailDelayActionOpenedEmail, nil
	case "not_opened_email":
		return AutomationWorkflowEmailDelayActionNotOpenedEmail, nil
	case "clicked_email":
		return AutomationWorkflowEmailDelayActionClickedEmail, nil
	case "not_clicked_email":
		return AutomationWorkflowEmailDelayActionNotClickedEmail, nil
	case "campaign_specific_clicked":
		return AutomationWorkflowEmailDelayActionCampaignSpecificClicked, nil
	case "manual":
		return AutomationWorkflowEmailDelayActionManual, nil
	case "signup":
		return AutomationWorkflowEmailDelayActionSignup, nil
	case "merge_changed":
		return AutomationWorkflowEmailDelayActionMergeChanged, nil
	case "group_add":
		return AutomationWorkflowEmailDelayActionGroupAdd, nil
	case "group_remove":
		return AutomationWorkflowEmailDelayActionGroupRemove, nil
	case "mandrill_sent":
		return AutomationWorkflowEmailDelayActionMandrillSent, nil
	case "mandrill_opened":
		return AutomationWorkflowEmailDelayActionMandrillOpened, nil
	case "mandrill_clicked":
		return AutomationWorkflowEmailDelayActionMandrillClicked, nil
	case "mandrill_any":
		return AutomationWorkflowEmailDelayActionMandrillAny, nil
	case "api":
		return AutomationWorkflowEmailDelayActionAPI, nil
	case "goal":
		return AutomationWorkflowEmailDelayActionGoal, nil
	case "annual":
		return AutomationWorkflowEmailDelayActionAnnual, nil
	case "birthday":
		return AutomationWorkflowEmailDelayActionBirthday, nil
	case "date":
		return AutomationWorkflowEmailDelayActionDate, nil
	case "date_added":
		return AutomationWorkflowEmailDelayActionDateAdded, nil
	case "tag_add":
		return AutomationWorkflowEmailDelayActionTagAdd, nil
	}
	var t AutomationWorkflowEmailDelayAction
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (a AutomationWorkflowEmailDelayAction) Ptr() *AutomationWorkflowEmailDelayAction {
	return &a
}

// Whether the delay settings describe before or after the delay action of an Automation email.
type AutomationWorkflowEmailDelayDirection string

const (
	AutomationWorkflowEmailDelayDirectionBefore AutomationWorkflowEmailDelayDirection = "before"
	AutomationWorkflowEmailDelayDirectionAfter  AutomationWorkflowEmailDelayDirection = "after"
)

func NewAutomationWorkflowEmailDelayDirectionFromString(s string) (AutomationWorkflowEmailDelayDirection, error) {
	switch s {
	case "before":
		return AutomationWorkflowEmailDelayDirectionBefore, nil
	case "after":
		return AutomationWorkflowEmailDelayDirectionAfter, nil
	}
	var t AutomationWorkflowEmailDelayDirection
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (a AutomationWorkflowEmailDelayDirection) Ptr() *AutomationWorkflowEmailDelayDirection {
	return &a
}

// The type of delay for an Automation email.
type AutomationWorkflowEmailDelayType string

const (
	AutomationWorkflowEmailDelayTypeNow  AutomationWorkflowEmailDelayType = "now"
	AutomationWorkflowEmailDelayTypeDay  AutomationWorkflowEmailDelayType = "day"
	AutomationWorkflowEmailDelayTypeHour AutomationWorkflowEmailDelayType = "hour"
	AutomationWorkflowEmailDelayTypeWeek AutomationWorkflowEmailDelayType = "week"
)

func NewAutomationWorkflowEmailDelayTypeFromString(s string) (AutomationWorkflowEmailDelayType, error) {
	switch s {
	case "now":
		return AutomationWorkflowEmailDelayTypeNow, nil
	case "day":
		return AutomationWorkflowEmailDelayTypeDay, nil
	case "hour":
		return AutomationWorkflowEmailDelayTypeHour, nil
	case "week":
		return AutomationWorkflowEmailDelayTypeWeek, nil
	}
	var t AutomationWorkflowEmailDelayType
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (a AutomationWorkflowEmailDelayType) Ptr() *AutomationWorkflowEmailDelayType {
	return &a
}

var (
	automationWorkflowEmailLinksItemFieldHref         = big.NewInt(1 << 0)
	automationWorkflowEmailLinksItemFieldMethod       = big.NewInt(1 << 1)
	automationWorkflowEmailLinksItemFieldRel          = big.NewInt(1 << 2)
	automationWorkflowEmailLinksItemFieldSchema       = big.NewInt(1 << 3)
	automationWorkflowEmailLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type AutomationWorkflowEmailLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *AutomationWorkflowEmailLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (a *AutomationWorkflowEmailLinksItem) GetHref() *string {
	if a == nil {
		return nil
	}
	return a.Href
}

func (a *AutomationWorkflowEmailLinksItem) GetMethod() *AutomationWorkflowEmailLinksItemMethod {
	if a == nil {
		return nil
	}
	return a.Method
}

func (a *AutomationWorkflowEmailLinksItem) GetRel() *string {
	if a == nil {
		return nil
	}
	return a.Rel
}

func (a *AutomationWorkflowEmailLinksItem) GetSchema() *string {
	if a == nil {
		return nil
	}
	return a.Schema
}

func (a *AutomationWorkflowEmailLinksItem) GetTargetSchema() *string {
	if a == nil {
		return nil
	}
	return a.TargetSchema
}

func (a *AutomationWorkflowEmailLinksItem) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a *AutomationWorkflowEmailLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if a.explicitFields != nil {
		next.Set(a.explicitFields)
	}
	next.Or(next, field)
	a.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailLinksItem) SetHref(href *string) {
	a.Href = href
	a.require(automationWorkflowEmailLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailLinksItem) SetMethod(method *AutomationWorkflowEmailLinksItemMethod) {
	a.Method = method
	a.require(automationWorkflowEmailLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailLinksItem) SetRel(rel *string) {
	a.Rel = rel
	a.require(automationWorkflowEmailLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailLinksItem) SetSchema(schema *string) {
	a.Schema = schema
	a.require(automationWorkflowEmailLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailLinksItem) SetTargetSchema(targetSchema *string) {
	a.TargetSchema = targetSchema
	a.require(automationWorkflowEmailLinksItemFieldTargetSchema)
}

func (a *AutomationWorkflowEmailLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler AutomationWorkflowEmailLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*a = AutomationWorkflowEmailLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	a.rawJSON = json.RawMessage(data)
	return nil
}

func (a *AutomationWorkflowEmailLinksItem) MarshalJSON() ([]byte, error) {
	type embed AutomationWorkflowEmailLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, a.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (a *AutomationWorkflowEmailLinksItem) String() string {
	if a == nil {
		return "<nil>"
	}
	if len(a.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(a.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(a); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", a)
}

// The HTTP method that should be used when accessing the URL defined in 'href'.
type AutomationWorkflowEmailLinksItemMethod string

const (
	AutomationWorkflowEmailLinksItemMethodGet     AutomationWorkflowEmailLinksItemMethod = "GET"
	AutomationWorkflowEmailLinksItemMethodPost    AutomationWorkflowEmailLinksItemMethod = "POST"
	AutomationWorkflowEmailLinksItemMethodPut     AutomationWorkflowEmailLinksItemMethod = "PUT"
	AutomationWorkflowEmailLinksItemMethodPatch   AutomationWorkflowEmailLinksItemMethod = "PATCH"
	AutomationWorkflowEmailLinksItemMethodDelete  AutomationWorkflowEmailLinksItemMethod = "DELETE"
	AutomationWorkflowEmailLinksItemMethodOptions AutomationWorkflowEmailLinksItemMethod = "OPTIONS"
	AutomationWorkflowEmailLinksItemMethodHead    AutomationWorkflowEmailLinksItemMethod = "HEAD"
)

func NewAutomationWorkflowEmailLinksItemMethodFromString(s string) (AutomationWorkflowEmailLinksItemMethod, error) {
	switch s {
	case "GET":
		return AutomationWorkflowEmailLinksItemMethodGet, nil
	case "POST":
		return AutomationWorkflowEmailLinksItemMethodPost, nil
	case "PUT":
		return AutomationWorkflowEmailLinksItemMethodPut, nil
	case "PATCH":
		return AutomationWorkflowEmailLinksItemMethodPatch, nil
	case "DELETE":
		return AutomationWorkflowEmailLinksItemMethodDelete, nil
	case "OPTIONS":
		return AutomationWorkflowEmailLinksItemMethodOptions, nil
	case "HEAD":
		return AutomationWorkflowEmailLinksItemMethodHead, nil
	}
	var t AutomationWorkflowEmailLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (a AutomationWorkflowEmailLinksItemMethod) Ptr() *AutomationWorkflowEmailLinksItemMethod {
	return &a
}

var (
	automationWorkflowEmailRecipientsFieldListID         = big.NewInt(1 << 0)
	automationWorkflowEmailRecipientsFieldListIsActive   = big.NewInt(1 << 1)
	automationWorkflowEmailRecipientsFieldListName       = big.NewInt(1 << 2)
	automationWorkflowEmailRecipientsFieldRecipientCount = big.NewInt(1 << 3)
	automationWorkflowEmailRecipientsFieldSegmentOpts    = big.NewInt(1 << 4)
	automationWorkflowEmailRecipientsFieldSegmentText    = big.NewInt(1 << 5)
)

// List settings for the campaign.
type AutomationWorkflowEmailRecipients struct {
	// The unique list id.
	ListID *string `json:"list_id,omitempty" url:"list_id,omitempty"`
	// The status of the list used, namely if it's deleted or disabled.
	ListIsActive *bool `json:"list_is_active,omitempty" url:"list_is_active,omitempty"`
	// The name of the list.
	ListName *string `json:"list_name,omitempty" url:"list_name,omitempty"`
	// Count of the recipients on the associated list. Formatted as an integer.
	RecipientCount *int `json:"recipient_count,omitempty" url:"recipient_count,omitempty"`
	// An object representing all segmentation options. This object should contain a `saved_segment_id` to use an existing segment, or you can create a new segment by including both `match` and `conditions` options.
	SegmentOpts *AutomationWorkflowEmailRecipientsSegmentOpts `json:"segment_opts,omitempty" url:"segment_opts,omitempty"`
	// A description of the [segment](https://mailchimp.com/help/getting-started-with-groups/) used for the campaign. Formatted as a string marked up with HTML.
	SegmentText *string `json:"segment_text,omitempty" url:"segment_text,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (a *AutomationWorkflowEmailRecipients) GetListID() *string {
	if a == nil {
		return nil
	}
	return a.ListID
}

func (a *AutomationWorkflowEmailRecipients) GetListIsActive() *bool {
	if a == nil {
		return nil
	}
	return a.ListIsActive
}

func (a *AutomationWorkflowEmailRecipients) GetListName() *string {
	if a == nil {
		return nil
	}
	return a.ListName
}

func (a *AutomationWorkflowEmailRecipients) GetRecipientCount() *int {
	if a == nil {
		return nil
	}
	return a.RecipientCount
}

func (a *AutomationWorkflowEmailRecipients) GetSegmentOpts() *AutomationWorkflowEmailRecipientsSegmentOpts {
	if a == nil {
		return nil
	}
	return a.SegmentOpts
}

func (a *AutomationWorkflowEmailRecipients) GetSegmentText() *string {
	if a == nil {
		return nil
	}
	return a.SegmentText
}

func (a *AutomationWorkflowEmailRecipients) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a *AutomationWorkflowEmailRecipients) require(field *big.Int) {
	next := new(big.Int)
	if a.explicitFields != nil {
		next.Set(a.explicitFields)
	}
	next.Or(next, field)
	a.explicitFields = next
}

// SetListID sets the ListID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailRecipients) SetListID(listID *string) {
	a.ListID = listID
	a.require(automationWorkflowEmailRecipientsFieldListID)
}

// SetListIsActive sets the ListIsActive field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailRecipients) SetListIsActive(listIsActive *bool) {
	a.ListIsActive = listIsActive
	a.require(automationWorkflowEmailRecipientsFieldListIsActive)
}

// SetListName sets the ListName field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailRecipients) SetListName(listName *string) {
	a.ListName = listName
	a.require(automationWorkflowEmailRecipientsFieldListName)
}

// SetRecipientCount sets the RecipientCount field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailRecipients) SetRecipientCount(recipientCount *int) {
	a.RecipientCount = recipientCount
	a.require(automationWorkflowEmailRecipientsFieldRecipientCount)
}

// SetSegmentOpts sets the SegmentOpts field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailRecipients) SetSegmentOpts(segmentOpts *AutomationWorkflowEmailRecipientsSegmentOpts) {
	a.SegmentOpts = segmentOpts
	a.require(automationWorkflowEmailRecipientsFieldSegmentOpts)
}

// SetSegmentText sets the SegmentText field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailRecipients) SetSegmentText(segmentText *string) {
	a.SegmentText = segmentText
	a.require(automationWorkflowEmailRecipientsFieldSegmentText)
}

func (a *AutomationWorkflowEmailRecipients) UnmarshalJSON(data []byte) error {
	type unmarshaler AutomationWorkflowEmailRecipients
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*a = AutomationWorkflowEmailRecipients(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	a.rawJSON = json.RawMessage(data)
	return nil
}

func (a *AutomationWorkflowEmailRecipients) MarshalJSON() ([]byte, error) {
	type embed AutomationWorkflowEmailRecipients
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, a.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (a *AutomationWorkflowEmailRecipients) String() string {
	if a == nil {
		return "<nil>"
	}
	if len(a.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(a.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(a); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", a)
}

var (
	automationWorkflowEmailRecipientsSegmentOptsFieldConditions        = big.NewInt(1 << 0)
	automationWorkflowEmailRecipientsSegmentOptsFieldMatch             = big.NewInt(1 << 1)
	automationWorkflowEmailRecipientsSegmentOptsFieldPrebuiltSegmentID = big.NewInt(1 << 2)
	automationWorkflowEmailRecipientsSegmentOptsFieldSavedSegmentID    = big.NewInt(1 << 3)
)

// An object representing all segmentation options. This object should contain a `saved_segment_id` to use an existing segment, or you can create a new segment by including both `match` and `conditions` options.
type AutomationWorkflowEmailRecipientsSegmentOpts struct {
	Conditions *SegmentType `json:"conditions,omitempty" url:"conditions,omitempty"`
	// Segment match type.
	Match *AutomationWorkflowEmailRecipientsSegmentOptsMatch `json:"match,omitempty" url:"match,omitempty"`
	// The prebuilt segment id, if a prebuilt segment has been designated for this campaign.
	PrebuiltSegmentID *string `json:"prebuilt_segment_id,omitempty" url:"prebuilt_segment_id,omitempty"`
	// The id for an existing saved segment.
	SavedSegmentID *AutomationWorkflowEmailRecipientsSegmentOptsSavedSegmentID `json:"saved_segment_id,omitempty" url:"saved_segment_id,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (a *AutomationWorkflowEmailRecipientsSegmentOpts) GetConditions() *SegmentType {
	if a == nil {
		return nil
	}
	return a.Conditions
}

func (a *AutomationWorkflowEmailRecipientsSegmentOpts) GetMatch() *AutomationWorkflowEmailRecipientsSegmentOptsMatch {
	if a == nil {
		return nil
	}
	return a.Match
}

func (a *AutomationWorkflowEmailRecipientsSegmentOpts) GetPrebuiltSegmentID() *string {
	if a == nil {
		return nil
	}
	return a.PrebuiltSegmentID
}

func (a *AutomationWorkflowEmailRecipientsSegmentOpts) GetSavedSegmentID() *AutomationWorkflowEmailRecipientsSegmentOptsSavedSegmentID {
	if a == nil {
		return nil
	}
	return a.SavedSegmentID
}

func (a *AutomationWorkflowEmailRecipientsSegmentOpts) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a *AutomationWorkflowEmailRecipientsSegmentOpts) require(field *big.Int) {
	next := new(big.Int)
	if a.explicitFields != nil {
		next.Set(a.explicitFields)
	}
	next.Or(next, field)
	a.explicitFields = next
}

// SetConditions sets the Conditions field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailRecipientsSegmentOpts) SetConditions(conditions *SegmentType) {
	a.Conditions = conditions
	a.require(automationWorkflowEmailRecipientsSegmentOptsFieldConditions)
}

// SetMatch sets the Match field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailRecipientsSegmentOpts) SetMatch(match *AutomationWorkflowEmailRecipientsSegmentOptsMatch) {
	a.Match = match
	a.require(automationWorkflowEmailRecipientsSegmentOptsFieldMatch)
}

// SetPrebuiltSegmentID sets the PrebuiltSegmentID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailRecipientsSegmentOpts) SetPrebuiltSegmentID(prebuiltSegmentID *string) {
	a.PrebuiltSegmentID = prebuiltSegmentID
	a.require(automationWorkflowEmailRecipientsSegmentOptsFieldPrebuiltSegmentID)
}

// SetSavedSegmentID sets the SavedSegmentID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailRecipientsSegmentOpts) SetSavedSegmentID(savedSegmentID *AutomationWorkflowEmailRecipientsSegmentOptsSavedSegmentID) {
	a.SavedSegmentID = savedSegmentID
	a.require(automationWorkflowEmailRecipientsSegmentOptsFieldSavedSegmentID)
}

func (a *AutomationWorkflowEmailRecipientsSegmentOpts) UnmarshalJSON(data []byte) error {
	type unmarshaler AutomationWorkflowEmailRecipientsSegmentOpts
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*a = AutomationWorkflowEmailRecipientsSegmentOpts(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	a.rawJSON = json.RawMessage(data)
	return nil
}

func (a *AutomationWorkflowEmailRecipientsSegmentOpts) MarshalJSON() ([]byte, error) {
	type embed AutomationWorkflowEmailRecipientsSegmentOpts
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, a.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (a *AutomationWorkflowEmailRecipientsSegmentOpts) String() string {
	if a == nil {
		return "<nil>"
	}
	if len(a.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(a.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(a); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", a)
}

// Segment match type.
type AutomationWorkflowEmailRecipientsSegmentOptsMatch string

const (
	AutomationWorkflowEmailRecipientsSegmentOptsMatchAny AutomationWorkflowEmailRecipientsSegmentOptsMatch = "any"
	AutomationWorkflowEmailRecipientsSegmentOptsMatchAll AutomationWorkflowEmailRecipientsSegmentOptsMatch = "all"
)

func NewAutomationWorkflowEmailRecipientsSegmentOptsMatchFromString(s string) (AutomationWorkflowEmailRecipientsSegmentOptsMatch, error) {
	switch s {
	case "any":
		return AutomationWorkflowEmailRecipientsSegmentOptsMatchAny, nil
	case "all":
		return AutomationWorkflowEmailRecipientsSegmentOptsMatchAll, nil
	}
	var t AutomationWorkflowEmailRecipientsSegmentOptsMatch
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (a AutomationWorkflowEmailRecipientsSegmentOptsMatch) Ptr() *AutomationWorkflowEmailRecipientsSegmentOptsMatch {
	return &a
}

// The id for an existing saved segment.
type AutomationWorkflowEmailRecipientsSegmentOptsSavedSegmentID struct {
	Integer int
	String  string

	typ string
}

func (a *AutomationWorkflowEmailRecipientsSegmentOptsSavedSegmentID) GetInteger() int {
	if a == nil {
		return 0
	}
	return a.Integer
}

func (a *AutomationWorkflowEmailRecipientsSegmentOptsSavedSegmentID) GetString() string {
	if a == nil {
		return ""
	}
	return a.String
}

func (a *AutomationWorkflowEmailRecipientsSegmentOptsSavedSegmentID) UnmarshalJSON(data []byte) error {
	var valueInteger int
	if err := json.Unmarshal(data, &valueInteger); err == nil {
		a.typ = "Integer"
		a.Integer = valueInteger
		return nil
	}
	var valueString string
	if err := json.Unmarshal(data, &valueString); err == nil {
		a.typ = "String"
		a.String = valueString
		return nil
	}
	return fmt.Errorf("%s cannot be deserialized as a %T", data, a)
}

func (a AutomationWorkflowEmailRecipientsSegmentOptsSavedSegmentID) MarshalJSON() ([]byte, error) {
	if a.typ == "Integer" || a.Integer != 0 {
		return json.Marshal(a.Integer)
	}
	if a.typ == "String" || a.String != "" {
		return json.Marshal(a.String)
	}
	return nil, fmt.Errorf("type %T does not include a non-empty union type", a)
}

type AutomationWorkflowEmailRecipientsSegmentOptsSavedSegmentIDVisitor interface {
	VisitInteger(int) error
	VisitString(string) error
}

func (a *AutomationWorkflowEmailRecipientsSegmentOptsSavedSegmentID) Accept(visitor AutomationWorkflowEmailRecipientsSegmentOptsSavedSegmentIDVisitor) error {
	if a.typ == "Integer" || a.Integer != 0 {
		return visitor.VisitInteger(a.Integer)
	}
	if a.typ == "String" || a.String != "" {
		return visitor.VisitString(a.String)
	}
	return fmt.Errorf("type %T does not include a non-empty union type", a)
}

var (
	automationWorkflowEmailReportSummaryFieldClickRate        = big.NewInt(1 << 0)
	automationWorkflowEmailReportSummaryFieldClicks           = big.NewInt(1 << 1)
	automationWorkflowEmailReportSummaryFieldOpenRate         = big.NewInt(1 << 2)
	automationWorkflowEmailReportSummaryFieldOpens            = big.NewInt(1 << 3)
	automationWorkflowEmailReportSummaryFieldSubscriberClicks = big.NewInt(1 << 4)
	automationWorkflowEmailReportSummaryFieldUniqueOpens      = big.NewInt(1 << 5)
)

// For sent campaigns, a summary of opens and clicks.
type AutomationWorkflowEmailReportSummary struct {
	// The number of unique clicks divided by the total number of successful deliveries.
	ClickRate *float64 `json:"click_rate,omitempty" url:"click_rate,omitempty"`
	// The total number of clicks for an campaign.
	Clicks *int `json:"clicks,omitempty" url:"clicks,omitempty"`
	// The number of unique opens divided by the total number of successful deliveries.
	OpenRate *float64 `json:"open_rate,omitempty" url:"open_rate,omitempty"`
	// The total number of opens for a campaign.
	Opens *int `json:"opens,omitempty" url:"opens,omitempty"`
	// The number of unique clicks.
	SubscriberClicks *int `json:"subscriber_clicks,omitempty" url:"subscriber_clicks,omitempty"`
	// The number of unique opens.
	UniqueOpens *int `json:"unique_opens,omitempty" url:"unique_opens,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (a *AutomationWorkflowEmailReportSummary) GetClickRate() *float64 {
	if a == nil {
		return nil
	}
	return a.ClickRate
}

func (a *AutomationWorkflowEmailReportSummary) GetClicks() *int {
	if a == nil {
		return nil
	}
	return a.Clicks
}

func (a *AutomationWorkflowEmailReportSummary) GetOpenRate() *float64 {
	if a == nil {
		return nil
	}
	return a.OpenRate
}

func (a *AutomationWorkflowEmailReportSummary) GetOpens() *int {
	if a == nil {
		return nil
	}
	return a.Opens
}

func (a *AutomationWorkflowEmailReportSummary) GetSubscriberClicks() *int {
	if a == nil {
		return nil
	}
	return a.SubscriberClicks
}

func (a *AutomationWorkflowEmailReportSummary) GetUniqueOpens() *int {
	if a == nil {
		return nil
	}
	return a.UniqueOpens
}

func (a *AutomationWorkflowEmailReportSummary) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a *AutomationWorkflowEmailReportSummary) require(field *big.Int) {
	next := new(big.Int)
	if a.explicitFields != nil {
		next.Set(a.explicitFields)
	}
	next.Or(next, field)
	a.explicitFields = next
}

// SetClickRate sets the ClickRate field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailReportSummary) SetClickRate(clickRate *float64) {
	a.ClickRate = clickRate
	a.require(automationWorkflowEmailReportSummaryFieldClickRate)
}

// SetClicks sets the Clicks field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailReportSummary) SetClicks(clicks *int) {
	a.Clicks = clicks
	a.require(automationWorkflowEmailReportSummaryFieldClicks)
}

// SetOpenRate sets the OpenRate field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailReportSummary) SetOpenRate(openRate *float64) {
	a.OpenRate = openRate
	a.require(automationWorkflowEmailReportSummaryFieldOpenRate)
}

// SetOpens sets the Opens field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailReportSummary) SetOpens(opens *int) {
	a.Opens = opens
	a.require(automationWorkflowEmailReportSummaryFieldOpens)
}

// SetSubscriberClicks sets the SubscriberClicks field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailReportSummary) SetSubscriberClicks(subscriberClicks *int) {
	a.SubscriberClicks = subscriberClicks
	a.require(automationWorkflowEmailReportSummaryFieldSubscriberClicks)
}

// SetUniqueOpens sets the UniqueOpens field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailReportSummary) SetUniqueOpens(uniqueOpens *int) {
	a.UniqueOpens = uniqueOpens
	a.require(automationWorkflowEmailReportSummaryFieldUniqueOpens)
}

func (a *AutomationWorkflowEmailReportSummary) UnmarshalJSON(data []byte) error {
	type unmarshaler AutomationWorkflowEmailReportSummary
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*a = AutomationWorkflowEmailReportSummary(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	a.rawJSON = json.RawMessage(data)
	return nil
}

func (a *AutomationWorkflowEmailReportSummary) MarshalJSON() ([]byte, error) {
	type embed AutomationWorkflowEmailReportSummary
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, a.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (a *AutomationWorkflowEmailReportSummary) String() string {
	if a == nil {
		return "<nil>"
	}
	if len(a.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(a.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(a); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", a)
}

var (
	automationWorkflowEmailSettingsFieldAuthenticate = big.NewInt(1 << 0)
	automationWorkflowEmailSettingsFieldAutoFbPost   = big.NewInt(1 << 1)
	automationWorkflowEmailSettingsFieldAutoFooter   = big.NewInt(1 << 2)
	automationWorkflowEmailSettingsFieldAutoTweet    = big.NewInt(1 << 3)
	automationWorkflowEmailSettingsFieldDragAndDrop  = big.NewInt(1 << 4)
	automationWorkflowEmailSettingsFieldFbComments   = big.NewInt(1 << 5)
	automationWorkflowEmailSettingsFieldFromName     = big.NewInt(1 << 6)
	automationWorkflowEmailSettingsFieldInlineCSS    = big.NewInt(1 << 7)
	automationWorkflowEmailSettingsFieldPreviewText  = big.NewInt(1 << 8)
	automationWorkflowEmailSettingsFieldReplyTo      = big.NewInt(1 << 9)
	automationWorkflowEmailSettingsFieldSubjectLine  = big.NewInt(1 << 10)
	automationWorkflowEmailSettingsFieldTemplateID   = big.NewInt(1 << 11)
	automationWorkflowEmailSettingsFieldTitle        = big.NewInt(1 << 12)
)

// Settings for the campaign including the email subject, from name, and from email address.
type AutomationWorkflowEmailSettings struct {
	// Whether Mailchimp [authenticated](https://mailchimp.com/help/about-email-authentication/) the campaign. Defaults to `true`.
	Authenticate *bool `json:"authenticate,omitempty" url:"authenticate,omitempty"`
	// An array of [Facebook](https://mailchimp.com/help/connect-or-disconnect-the-facebook-integration/) page ids to auto-post to.
	AutoFbPost []string `json:"auto_fb_post,omitempty" url:"auto_fb_post,omitempty"`
	// Automatically append Mailchimp's [default footer](https://mailchimp.com/help/about-campaign-footers/) to the campaign.
	AutoFooter *bool `json:"auto_footer,omitempty" url:"auto_footer,omitempty"`
	// Automatically tweet a link to the [campaign archive](https://mailchimp.com/help/about-email-campaign-archives-and-pages/) page when the campaign is sent.
	AutoTweet *bool `json:"auto_tweet,omitempty" url:"auto_tweet,omitempty"`
	// Whether the campaign uses the drag-and-drop editor.
	DragAndDrop *bool `json:"drag_and_drop,omitempty" url:"drag_and_drop,omitempty"`
	// Allows Facebook comments on the campaign (also force-enables the Campaign Archive toolbar). Defaults to `true`.
	FbComments *bool `json:"fb_comments,omitempty" url:"fb_comments,omitempty"`
	// The 'from' name on the campaign (not an email address).
	FromName *string `json:"from_name,omitempty" url:"from_name,omitempty"`
	// Automatically inline the CSS included with the campaign content.
	InlineCSS *bool `json:"inline_css,omitempty" url:"inline_css,omitempty"`
	// The preview text for the campaign.
	PreviewText *string `json:"preview_text,omitempty" url:"preview_text,omitempty"`
	// The reply-to email address for the campaign.
	ReplyTo *string `json:"reply_to,omitempty" url:"reply_to,omitempty"`
	// The subject line for the campaign.
	SubjectLine *string `json:"subject_line,omitempty" url:"subject_line,omitempty"`
	// The id for the template used in this campaign.
	TemplateID *int `json:"template_id,omitempty" url:"template_id,omitempty"`
	// The title of the campaign.
	Title *string `json:"title,omitempty" url:"title,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (a *AutomationWorkflowEmailSettings) GetAuthenticate() *bool {
	if a == nil {
		return nil
	}
	return a.Authenticate
}

func (a *AutomationWorkflowEmailSettings) GetAutoFbPost() []string {
	if a == nil {
		return nil
	}
	return a.AutoFbPost
}

func (a *AutomationWorkflowEmailSettings) GetAutoFooter() *bool {
	if a == nil {
		return nil
	}
	return a.AutoFooter
}

func (a *AutomationWorkflowEmailSettings) GetAutoTweet() *bool {
	if a == nil {
		return nil
	}
	return a.AutoTweet
}

func (a *AutomationWorkflowEmailSettings) GetDragAndDrop() *bool {
	if a == nil {
		return nil
	}
	return a.DragAndDrop
}

func (a *AutomationWorkflowEmailSettings) GetFbComments() *bool {
	if a == nil {
		return nil
	}
	return a.FbComments
}

func (a *AutomationWorkflowEmailSettings) GetFromName() *string {
	if a == nil {
		return nil
	}
	return a.FromName
}

func (a *AutomationWorkflowEmailSettings) GetInlineCSS() *bool {
	if a == nil {
		return nil
	}
	return a.InlineCSS
}

func (a *AutomationWorkflowEmailSettings) GetPreviewText() *string {
	if a == nil {
		return nil
	}
	return a.PreviewText
}

func (a *AutomationWorkflowEmailSettings) GetReplyTo() *string {
	if a == nil {
		return nil
	}
	return a.ReplyTo
}

func (a *AutomationWorkflowEmailSettings) GetSubjectLine() *string {
	if a == nil {
		return nil
	}
	return a.SubjectLine
}

func (a *AutomationWorkflowEmailSettings) GetTemplateID() *int {
	if a == nil {
		return nil
	}
	return a.TemplateID
}

func (a *AutomationWorkflowEmailSettings) GetTitle() *string {
	if a == nil {
		return nil
	}
	return a.Title
}

func (a *AutomationWorkflowEmailSettings) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a *AutomationWorkflowEmailSettings) require(field *big.Int) {
	next := new(big.Int)
	if a.explicitFields != nil {
		next.Set(a.explicitFields)
	}
	next.Or(next, field)
	a.explicitFields = next
}

// SetAuthenticate sets the Authenticate field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailSettings) SetAuthenticate(authenticate *bool) {
	a.Authenticate = authenticate
	a.require(automationWorkflowEmailSettingsFieldAuthenticate)
}

// SetAutoFbPost sets the AutoFbPost field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailSettings) SetAutoFbPost(autoFbPost []string) {
	a.AutoFbPost = autoFbPost
	a.require(automationWorkflowEmailSettingsFieldAutoFbPost)
}

// SetAutoFooter sets the AutoFooter field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailSettings) SetAutoFooter(autoFooter *bool) {
	a.AutoFooter = autoFooter
	a.require(automationWorkflowEmailSettingsFieldAutoFooter)
}

// SetAutoTweet sets the AutoTweet field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailSettings) SetAutoTweet(autoTweet *bool) {
	a.AutoTweet = autoTweet
	a.require(automationWorkflowEmailSettingsFieldAutoTweet)
}

// SetDragAndDrop sets the DragAndDrop field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailSettings) SetDragAndDrop(dragAndDrop *bool) {
	a.DragAndDrop = dragAndDrop
	a.require(automationWorkflowEmailSettingsFieldDragAndDrop)
}

// SetFbComments sets the FbComments field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailSettings) SetFbComments(fbComments *bool) {
	a.FbComments = fbComments
	a.require(automationWorkflowEmailSettingsFieldFbComments)
}

// SetFromName sets the FromName field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailSettings) SetFromName(fromName *string) {
	a.FromName = fromName
	a.require(automationWorkflowEmailSettingsFieldFromName)
}

// SetInlineCSS sets the InlineCSS field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailSettings) SetInlineCSS(inlineCSS *bool) {
	a.InlineCSS = inlineCSS
	a.require(automationWorkflowEmailSettingsFieldInlineCSS)
}

// SetPreviewText sets the PreviewText field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailSettings) SetPreviewText(previewText *string) {
	a.PreviewText = previewText
	a.require(automationWorkflowEmailSettingsFieldPreviewText)
}

// SetReplyTo sets the ReplyTo field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailSettings) SetReplyTo(replyTo *string) {
	a.ReplyTo = replyTo
	a.require(automationWorkflowEmailSettingsFieldReplyTo)
}

// SetSubjectLine sets the SubjectLine field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailSettings) SetSubjectLine(subjectLine *string) {
	a.SubjectLine = subjectLine
	a.require(automationWorkflowEmailSettingsFieldSubjectLine)
}

// SetTemplateID sets the TemplateID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailSettings) SetTemplateID(templateID *int) {
	a.TemplateID = templateID
	a.require(automationWorkflowEmailSettingsFieldTemplateID)
}

// SetTitle sets the Title field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailSettings) SetTitle(title *string) {
	a.Title = title
	a.require(automationWorkflowEmailSettingsFieldTitle)
}

func (a *AutomationWorkflowEmailSettings) UnmarshalJSON(data []byte) error {
	type unmarshaler AutomationWorkflowEmailSettings
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*a = AutomationWorkflowEmailSettings(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	a.rawJSON = json.RawMessage(data)
	return nil
}

func (a *AutomationWorkflowEmailSettings) MarshalJSON() ([]byte, error) {
	type embed AutomationWorkflowEmailSettings
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, a.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (a *AutomationWorkflowEmailSettings) String() string {
	if a == nil {
		return "<nil>"
	}
	if len(a.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(a.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(a); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", a)
}

var (
	automationWorkflowEmailSocialCardFieldDescription = big.NewInt(1 << 0)
	automationWorkflowEmailSocialCardFieldImageURL    = big.NewInt(1 << 1)
	automationWorkflowEmailSocialCardFieldTitle       = big.NewInt(1 << 2)
)

// The preview for the campaign, rendered by social networks like Facebook and Twitter. [Learn more](https://mailchimp.com/help/enable-and-customize-social-cards/).
type AutomationWorkflowEmailSocialCard struct {
	// A short summary of the campaign to display.
	Description *string `json:"description,omitempty" url:"description,omitempty"`
	// The url for the header image for the card.
	ImageURL *string `json:"image_url,omitempty" url:"image_url,omitempty"`
	// The title for the card. Typically the subject line of the campaign.
	Title *string `json:"title,omitempty" url:"title,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (a *AutomationWorkflowEmailSocialCard) GetDescription() *string {
	if a == nil {
		return nil
	}
	return a.Description
}

func (a *AutomationWorkflowEmailSocialCard) GetImageURL() *string {
	if a == nil {
		return nil
	}
	return a.ImageURL
}

func (a *AutomationWorkflowEmailSocialCard) GetTitle() *string {
	if a == nil {
		return nil
	}
	return a.Title
}

func (a *AutomationWorkflowEmailSocialCard) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a *AutomationWorkflowEmailSocialCard) require(field *big.Int) {
	next := new(big.Int)
	if a.explicitFields != nil {
		next.Set(a.explicitFields)
	}
	next.Or(next, field)
	a.explicitFields = next
}

// SetDescription sets the Description field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailSocialCard) SetDescription(description *string) {
	a.Description = description
	a.require(automationWorkflowEmailSocialCardFieldDescription)
}

// SetImageURL sets the ImageURL field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailSocialCard) SetImageURL(imageURL *string) {
	a.ImageURL = imageURL
	a.require(automationWorkflowEmailSocialCardFieldImageURL)
}

// SetTitle sets the Title field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailSocialCard) SetTitle(title *string) {
	a.Title = title
	a.require(automationWorkflowEmailSocialCardFieldTitle)
}

func (a *AutomationWorkflowEmailSocialCard) UnmarshalJSON(data []byte) error {
	type unmarshaler AutomationWorkflowEmailSocialCard
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*a = AutomationWorkflowEmailSocialCard(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	a.rawJSON = json.RawMessage(data)
	return nil
}

func (a *AutomationWorkflowEmailSocialCard) MarshalJSON() ([]byte, error) {
	type embed AutomationWorkflowEmailSocialCard
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, a.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (a *AutomationWorkflowEmailSocialCard) String() string {
	if a == nil {
		return "<nil>"
	}
	if len(a.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(a.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(a); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", a)
}

// The current status of the campaign.
type AutomationWorkflowEmailStatus string

const (
	AutomationWorkflowEmailStatusSave    AutomationWorkflowEmailStatus = "save"
	AutomationWorkflowEmailStatusPaused  AutomationWorkflowEmailStatus = "paused"
	AutomationWorkflowEmailStatusSending AutomationWorkflowEmailStatus = "sending"
)

func NewAutomationWorkflowEmailStatusFromString(s string) (AutomationWorkflowEmailStatus, error) {
	switch s {
	case "save":
		return AutomationWorkflowEmailStatusSave, nil
	case "paused":
		return AutomationWorkflowEmailStatusPaused, nil
	case "sending":
		return AutomationWorkflowEmailStatusSending, nil
	}
	var t AutomationWorkflowEmailStatus
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (a AutomationWorkflowEmailStatus) Ptr() *AutomationWorkflowEmailStatus {
	return &a
}

var (
	automationWorkflowEmailTrackingFieldCapsule         = big.NewInt(1 << 0)
	automationWorkflowEmailTrackingFieldClicktale       = big.NewInt(1 << 1)
	automationWorkflowEmailTrackingFieldEcomm360        = big.NewInt(1 << 2)
	automationWorkflowEmailTrackingFieldGoalTracking    = big.NewInt(1 << 3)
	automationWorkflowEmailTrackingFieldGoogleAnalytics = big.NewInt(1 << 4)
	automationWorkflowEmailTrackingFieldHTMLClicks      = big.NewInt(1 << 5)
	automationWorkflowEmailTrackingFieldOpens           = big.NewInt(1 << 6)
	automationWorkflowEmailTrackingFieldSalesforce      = big.NewInt(1 << 7)
	automationWorkflowEmailTrackingFieldTextClicks      = big.NewInt(1 << 8)
)

// The tracking options for a campaign.
type AutomationWorkflowEmailTracking struct {
	// Deprecated
	Capsule *AutomationWorkflowEmailTrackingCapsule `json:"capsule,omitempty" url:"capsule,omitempty"`
	// The custom slug for [Click Tale](https://mailchimp.com/help/additional-tracking-options-for-campaigns/) tracking (max of 50 bytes).
	Clicktale *string `json:"clicktale,omitempty" url:"clicktale,omitempty"`
	// Whether to enable e-commerce tracking.
	Ecomm360 *bool `json:"ecomm360,omitempty" url:"ecomm360,omitempty"`
	// Deprecated
	GoalTracking *bool `json:"goal_tracking,omitempty" url:"goal_tracking,omitempty"`
	// The custom slug for [Google Analytics](https://mailchimp.com/help/integrate-google-analytics-with-mailchimp/) tracking (max of 50 bytes).
	GoogleAnalytics *string `json:"google_analytics,omitempty" url:"google_analytics,omitempty"`
	// Whether to [track clicks](https://mailchimp.com/help/enable-and-view-click-tracking/) in the HTML version of the campaign. Defaults to `true`.
	HTMLClicks *bool `json:"html_clicks,omitempty" url:"html_clicks,omitempty"`
	// Whether to [track opens](https://mailchimp.com/help/about-open-tracking/). Defaults to `true`.
	Opens *bool `json:"opens,omitempty" url:"opens,omitempty"`
	// Deprecated
	Salesforce *AutomationWorkflowEmailTrackingSalesforce `json:"salesforce,omitempty" url:"salesforce,omitempty"`
	// Whether to [track clicks](https://mailchimp.com/help/enable-and-view-click-tracking/) in the plain-text version of the campaign. Defaults to `true`.
	TextClicks *bool `json:"text_clicks,omitempty" url:"text_clicks,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (a *AutomationWorkflowEmailTracking) GetCapsule() *AutomationWorkflowEmailTrackingCapsule {
	if a == nil {
		return nil
	}
	return a.Capsule
}

func (a *AutomationWorkflowEmailTracking) GetClicktale() *string {
	if a == nil {
		return nil
	}
	return a.Clicktale
}

func (a *AutomationWorkflowEmailTracking) GetEcomm360() *bool {
	if a == nil {
		return nil
	}
	return a.Ecomm360
}

func (a *AutomationWorkflowEmailTracking) GetGoalTracking() *bool {
	if a == nil {
		return nil
	}
	return a.GoalTracking
}

func (a *AutomationWorkflowEmailTracking) GetGoogleAnalytics() *string {
	if a == nil {
		return nil
	}
	return a.GoogleAnalytics
}

func (a *AutomationWorkflowEmailTracking) GetHTMLClicks() *bool {
	if a == nil {
		return nil
	}
	return a.HTMLClicks
}

func (a *AutomationWorkflowEmailTracking) GetOpens() *bool {
	if a == nil {
		return nil
	}
	return a.Opens
}

func (a *AutomationWorkflowEmailTracking) GetSalesforce() *AutomationWorkflowEmailTrackingSalesforce {
	if a == nil {
		return nil
	}
	return a.Salesforce
}

func (a *AutomationWorkflowEmailTracking) GetTextClicks() *bool {
	if a == nil {
		return nil
	}
	return a.TextClicks
}

func (a *AutomationWorkflowEmailTracking) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a *AutomationWorkflowEmailTracking) require(field *big.Int) {
	next := new(big.Int)
	if a.explicitFields != nil {
		next.Set(a.explicitFields)
	}
	next.Or(next, field)
	a.explicitFields = next
}

// SetCapsule sets the Capsule field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailTracking) SetCapsule(capsule *AutomationWorkflowEmailTrackingCapsule) {
	a.Capsule = capsule
	a.require(automationWorkflowEmailTrackingFieldCapsule)
}

// SetClicktale sets the Clicktale field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailTracking) SetClicktale(clicktale *string) {
	a.Clicktale = clicktale
	a.require(automationWorkflowEmailTrackingFieldClicktale)
}

// SetEcomm360 sets the Ecomm360 field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailTracking) SetEcomm360(ecomm360 *bool) {
	a.Ecomm360 = ecomm360
	a.require(automationWorkflowEmailTrackingFieldEcomm360)
}

// SetGoalTracking sets the GoalTracking field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailTracking) SetGoalTracking(goalTracking *bool) {
	a.GoalTracking = goalTracking
	a.require(automationWorkflowEmailTrackingFieldGoalTracking)
}

// SetGoogleAnalytics sets the GoogleAnalytics field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailTracking) SetGoogleAnalytics(googleAnalytics *string) {
	a.GoogleAnalytics = googleAnalytics
	a.require(automationWorkflowEmailTrackingFieldGoogleAnalytics)
}

// SetHTMLClicks sets the HTMLClicks field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailTracking) SetHTMLClicks(htmlClicks *bool) {
	a.HTMLClicks = htmlClicks
	a.require(automationWorkflowEmailTrackingFieldHTMLClicks)
}

// SetOpens sets the Opens field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailTracking) SetOpens(opens *bool) {
	a.Opens = opens
	a.require(automationWorkflowEmailTrackingFieldOpens)
}

// SetSalesforce sets the Salesforce field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailTracking) SetSalesforce(salesforce *AutomationWorkflowEmailTrackingSalesforce) {
	a.Salesforce = salesforce
	a.require(automationWorkflowEmailTrackingFieldSalesforce)
}

// SetTextClicks sets the TextClicks field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailTracking) SetTextClicks(textClicks *bool) {
	a.TextClicks = textClicks
	a.require(automationWorkflowEmailTrackingFieldTextClicks)
}

func (a *AutomationWorkflowEmailTracking) UnmarshalJSON(data []byte) error {
	type unmarshaler AutomationWorkflowEmailTracking
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*a = AutomationWorkflowEmailTracking(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	a.rawJSON = json.RawMessage(data)
	return nil
}

func (a *AutomationWorkflowEmailTracking) MarshalJSON() ([]byte, error) {
	type embed AutomationWorkflowEmailTracking
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, a.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (a *AutomationWorkflowEmailTracking) String() string {
	if a == nil {
		return "<nil>"
	}
	if len(a.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(a.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(a); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", a)
}

var (
	automationWorkflowEmailTrackingCapsuleFieldNotes = big.NewInt(1 << 0)
)

// Deprecated
type AutomationWorkflowEmailTrackingCapsule struct {
	// Update contact notes for a campaign based on a subscriber's email address.
	Notes *bool `json:"notes,omitempty" url:"notes,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (a *AutomationWorkflowEmailTrackingCapsule) GetNotes() *bool {
	if a == nil {
		return nil
	}
	return a.Notes
}

func (a *AutomationWorkflowEmailTrackingCapsule) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a *AutomationWorkflowEmailTrackingCapsule) require(field *big.Int) {
	next := new(big.Int)
	if a.explicitFields != nil {
		next.Set(a.explicitFields)
	}
	next.Or(next, field)
	a.explicitFields = next
}

// SetNotes sets the Notes field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailTrackingCapsule) SetNotes(notes *bool) {
	a.Notes = notes
	a.require(automationWorkflowEmailTrackingCapsuleFieldNotes)
}

func (a *AutomationWorkflowEmailTrackingCapsule) UnmarshalJSON(data []byte) error {
	type unmarshaler AutomationWorkflowEmailTrackingCapsule
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*a = AutomationWorkflowEmailTrackingCapsule(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	a.rawJSON = json.RawMessage(data)
	return nil
}

func (a *AutomationWorkflowEmailTrackingCapsule) MarshalJSON() ([]byte, error) {
	type embed AutomationWorkflowEmailTrackingCapsule
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, a.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (a *AutomationWorkflowEmailTrackingCapsule) String() string {
	if a == nil {
		return "<nil>"
	}
	if len(a.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(a.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(a); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", a)
}

var (
	automationWorkflowEmailTrackingSalesforceFieldCampaign = big.NewInt(1 << 0)
	automationWorkflowEmailTrackingSalesforceFieldNotes    = big.NewInt(1 << 1)
)

// Deprecated
type AutomationWorkflowEmailTrackingSalesforce struct {
	// Create a campaign in a connected Salesforce account.
	Campaign *bool `json:"campaign,omitempty" url:"campaign,omitempty"`
	// Update contact notes for a campaign based on a subscriber's email address.
	Notes *bool `json:"notes,omitempty" url:"notes,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (a *AutomationWorkflowEmailTrackingSalesforce) GetCampaign() *bool {
	if a == nil {
		return nil
	}
	return a.Campaign
}

func (a *AutomationWorkflowEmailTrackingSalesforce) GetNotes() *bool {
	if a == nil {
		return nil
	}
	return a.Notes
}

func (a *AutomationWorkflowEmailTrackingSalesforce) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a *AutomationWorkflowEmailTrackingSalesforce) require(field *big.Int) {
	next := new(big.Int)
	if a.explicitFields != nil {
		next.Set(a.explicitFields)
	}
	next.Or(next, field)
	a.explicitFields = next
}

// SetCampaign sets the Campaign field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailTrackingSalesforce) SetCampaign(campaign *bool) {
	a.Campaign = campaign
	a.require(automationWorkflowEmailTrackingSalesforceFieldCampaign)
}

// SetNotes sets the Notes field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailTrackingSalesforce) SetNotes(notes *bool) {
	a.Notes = notes
	a.require(automationWorkflowEmailTrackingSalesforceFieldNotes)
}

func (a *AutomationWorkflowEmailTrackingSalesforce) UnmarshalJSON(data []byte) error {
	type unmarshaler AutomationWorkflowEmailTrackingSalesforce
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*a = AutomationWorkflowEmailTrackingSalesforce(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	a.rawJSON = json.RawMessage(data)
	return nil
}

func (a *AutomationWorkflowEmailTrackingSalesforce) MarshalJSON() ([]byte, error) {
	type embed AutomationWorkflowEmailTrackingSalesforce
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, a.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (a *AutomationWorkflowEmailTrackingSalesforce) String() string {
	if a == nil {
		return "<nil>"
	}
	if len(a.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(a.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(a); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", a)
}

var (
	automationWorkflowEmailTriggerSettingsFieldRuntime             = big.NewInt(1 << 0)
	automationWorkflowEmailTriggerSettingsFieldWorkflowEmailsCount = big.NewInt(1 << 1)
	automationWorkflowEmailTriggerSettingsFieldWorkflowTitle       = big.NewInt(1 << 2)
	automationWorkflowEmailTriggerSettingsFieldWorkflowType        = big.NewInt(1 << 3)
)

// Available triggers for Automation workflows.
type AutomationWorkflowEmailTriggerSettings struct {
	// A workflow's runtime settings for an Automation.
	Runtime *AutomationWorkflowEmailTriggerSettingsRuntime `json:"runtime,omitempty" url:"runtime,omitempty"`
	// The number of emails in the Automation workflow.
	WorkflowEmailsCount *int `json:"workflow_emails_count,omitempty" url:"workflow_emails_count,omitempty"`
	// The title of the workflow type.
	WorkflowTitle *string `json:"workflow_title,omitempty" url:"workflow_title,omitempty"`
	// The type of Automation workflow.
	WorkflowType AutomationWorkflowEmailTriggerSettingsWorkflowType `json:"workflow_type" url:"workflow_type"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (a *AutomationWorkflowEmailTriggerSettings) GetRuntime() *AutomationWorkflowEmailTriggerSettingsRuntime {
	if a == nil {
		return nil
	}
	return a.Runtime
}

func (a *AutomationWorkflowEmailTriggerSettings) GetWorkflowEmailsCount() *int {
	if a == nil {
		return nil
	}
	return a.WorkflowEmailsCount
}

func (a *AutomationWorkflowEmailTriggerSettings) GetWorkflowTitle() *string {
	if a == nil {
		return nil
	}
	return a.WorkflowTitle
}

func (a *AutomationWorkflowEmailTriggerSettings) GetWorkflowType() AutomationWorkflowEmailTriggerSettingsWorkflowType {
	if a == nil {
		return ""
	}
	return a.WorkflowType
}

func (a *AutomationWorkflowEmailTriggerSettings) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a *AutomationWorkflowEmailTriggerSettings) require(field *big.Int) {
	next := new(big.Int)
	if a.explicitFields != nil {
		next.Set(a.explicitFields)
	}
	next.Or(next, field)
	a.explicitFields = next
}

// SetRuntime sets the Runtime field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailTriggerSettings) SetRuntime(runtime *AutomationWorkflowEmailTriggerSettingsRuntime) {
	a.Runtime = runtime
	a.require(automationWorkflowEmailTriggerSettingsFieldRuntime)
}

// SetWorkflowEmailsCount sets the WorkflowEmailsCount field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailTriggerSettings) SetWorkflowEmailsCount(workflowEmailsCount *int) {
	a.WorkflowEmailsCount = workflowEmailsCount
	a.require(automationWorkflowEmailTriggerSettingsFieldWorkflowEmailsCount)
}

// SetWorkflowTitle sets the WorkflowTitle field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailTriggerSettings) SetWorkflowTitle(workflowTitle *string) {
	a.WorkflowTitle = workflowTitle
	a.require(automationWorkflowEmailTriggerSettingsFieldWorkflowTitle)
}

// SetWorkflowType sets the WorkflowType field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailTriggerSettings) SetWorkflowType(workflowType AutomationWorkflowEmailTriggerSettingsWorkflowType) {
	a.WorkflowType = workflowType
	a.require(automationWorkflowEmailTriggerSettingsFieldWorkflowType)
}

func (a *AutomationWorkflowEmailTriggerSettings) UnmarshalJSON(data []byte) error {
	type unmarshaler AutomationWorkflowEmailTriggerSettings
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*a = AutomationWorkflowEmailTriggerSettings(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	a.rawJSON = json.RawMessage(data)
	return nil
}

func (a *AutomationWorkflowEmailTriggerSettings) MarshalJSON() ([]byte, error) {
	type embed AutomationWorkflowEmailTriggerSettings
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, a.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (a *AutomationWorkflowEmailTriggerSettings) String() string {
	if a == nil {
		return "<nil>"
	}
	if len(a.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(a.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(a); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", a)
}

var (
	automationWorkflowEmailTriggerSettingsRuntimeFieldDays  = big.NewInt(1 << 0)
	automationWorkflowEmailTriggerSettingsRuntimeFieldHours = big.NewInt(1 << 1)
)

// A workflow's runtime settings for an Automation.
type AutomationWorkflowEmailTriggerSettingsRuntime struct {
	// The days an Automation workflow can send.
	Days []AutomationWorkflowEmailTriggerSettingsRuntimeDaysItem `json:"days,omitempty" url:"days,omitempty"`
	// The hours an Automation workflow can send.
	Hours *AutomationWorkflowEmailTriggerSettingsRuntimeHours `json:"hours,omitempty" url:"hours,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (a *AutomationWorkflowEmailTriggerSettingsRuntime) GetDays() []AutomationWorkflowEmailTriggerSettingsRuntimeDaysItem {
	if a == nil {
		return nil
	}
	return a.Days
}

func (a *AutomationWorkflowEmailTriggerSettingsRuntime) GetHours() *AutomationWorkflowEmailTriggerSettingsRuntimeHours {
	if a == nil {
		return nil
	}
	return a.Hours
}

func (a *AutomationWorkflowEmailTriggerSettingsRuntime) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a *AutomationWorkflowEmailTriggerSettingsRuntime) require(field *big.Int) {
	next := new(big.Int)
	if a.explicitFields != nil {
		next.Set(a.explicitFields)
	}
	next.Or(next, field)
	a.explicitFields = next
}

// SetDays sets the Days field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailTriggerSettingsRuntime) SetDays(days []AutomationWorkflowEmailTriggerSettingsRuntimeDaysItem) {
	a.Days = days
	a.require(automationWorkflowEmailTriggerSettingsRuntimeFieldDays)
}

// SetHours sets the Hours field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailTriggerSettingsRuntime) SetHours(hours *AutomationWorkflowEmailTriggerSettingsRuntimeHours) {
	a.Hours = hours
	a.require(automationWorkflowEmailTriggerSettingsRuntimeFieldHours)
}

func (a *AutomationWorkflowEmailTriggerSettingsRuntime) UnmarshalJSON(data []byte) error {
	type unmarshaler AutomationWorkflowEmailTriggerSettingsRuntime
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*a = AutomationWorkflowEmailTriggerSettingsRuntime(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	a.rawJSON = json.RawMessage(data)
	return nil
}

func (a *AutomationWorkflowEmailTriggerSettingsRuntime) MarshalJSON() ([]byte, error) {
	type embed AutomationWorkflowEmailTriggerSettingsRuntime
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, a.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (a *AutomationWorkflowEmailTriggerSettingsRuntime) String() string {
	if a == nil {
		return "<nil>"
	}
	if len(a.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(a.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(a); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", a)
}

type AutomationWorkflowEmailTriggerSettingsRuntimeDaysItem string

const (
	AutomationWorkflowEmailTriggerSettingsRuntimeDaysItemSunday    AutomationWorkflowEmailTriggerSettingsRuntimeDaysItem = "sunday"
	AutomationWorkflowEmailTriggerSettingsRuntimeDaysItemMonday    AutomationWorkflowEmailTriggerSettingsRuntimeDaysItem = "monday"
	AutomationWorkflowEmailTriggerSettingsRuntimeDaysItemTuesday   AutomationWorkflowEmailTriggerSettingsRuntimeDaysItem = "tuesday"
	AutomationWorkflowEmailTriggerSettingsRuntimeDaysItemWednesday AutomationWorkflowEmailTriggerSettingsRuntimeDaysItem = "wednesday"
	AutomationWorkflowEmailTriggerSettingsRuntimeDaysItemThursday  AutomationWorkflowEmailTriggerSettingsRuntimeDaysItem = "thursday"
	AutomationWorkflowEmailTriggerSettingsRuntimeDaysItemFriday    AutomationWorkflowEmailTriggerSettingsRuntimeDaysItem = "friday"
	AutomationWorkflowEmailTriggerSettingsRuntimeDaysItemSaturday  AutomationWorkflowEmailTriggerSettingsRuntimeDaysItem = "saturday"
)

func NewAutomationWorkflowEmailTriggerSettingsRuntimeDaysItemFromString(s string) (AutomationWorkflowEmailTriggerSettingsRuntimeDaysItem, error) {
	switch s {
	case "sunday":
		return AutomationWorkflowEmailTriggerSettingsRuntimeDaysItemSunday, nil
	case "monday":
		return AutomationWorkflowEmailTriggerSettingsRuntimeDaysItemMonday, nil
	case "tuesday":
		return AutomationWorkflowEmailTriggerSettingsRuntimeDaysItemTuesday, nil
	case "wednesday":
		return AutomationWorkflowEmailTriggerSettingsRuntimeDaysItemWednesday, nil
	case "thursday":
		return AutomationWorkflowEmailTriggerSettingsRuntimeDaysItemThursday, nil
	case "friday":
		return AutomationWorkflowEmailTriggerSettingsRuntimeDaysItemFriday, nil
	case "saturday":
		return AutomationWorkflowEmailTriggerSettingsRuntimeDaysItemSaturday, nil
	}
	var t AutomationWorkflowEmailTriggerSettingsRuntimeDaysItem
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (a AutomationWorkflowEmailTriggerSettingsRuntimeDaysItem) Ptr() *AutomationWorkflowEmailTriggerSettingsRuntimeDaysItem {
	return &a
}

var (
	automationWorkflowEmailTriggerSettingsRuntimeHoursFieldType = big.NewInt(1 << 0)
)

// The hours an Automation workflow can send.
type AutomationWorkflowEmailTriggerSettingsRuntimeHours struct {
	// When to send the Automation email.
	Type AutomationWorkflowEmailTriggerSettingsRuntimeHoursType `json:"type" url:"type"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (a *AutomationWorkflowEmailTriggerSettingsRuntimeHours) GetType() AutomationWorkflowEmailTriggerSettingsRuntimeHoursType {
	if a == nil {
		return ""
	}
	return a.Type
}

func (a *AutomationWorkflowEmailTriggerSettingsRuntimeHours) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a *AutomationWorkflowEmailTriggerSettingsRuntimeHours) require(field *big.Int) {
	next := new(big.Int)
	if a.explicitFields != nil {
		next.Set(a.explicitFields)
	}
	next.Or(next, field)
	a.explicitFields = next
}

// SetType sets the Type field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowEmailTriggerSettingsRuntimeHours) SetType(type_ AutomationWorkflowEmailTriggerSettingsRuntimeHoursType) {
	a.Type = type_
	a.require(automationWorkflowEmailTriggerSettingsRuntimeHoursFieldType)
}

func (a *AutomationWorkflowEmailTriggerSettingsRuntimeHours) UnmarshalJSON(data []byte) error {
	type unmarshaler AutomationWorkflowEmailTriggerSettingsRuntimeHours
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*a = AutomationWorkflowEmailTriggerSettingsRuntimeHours(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	a.rawJSON = json.RawMessage(data)
	return nil
}

func (a *AutomationWorkflowEmailTriggerSettingsRuntimeHours) MarshalJSON() ([]byte, error) {
	type embed AutomationWorkflowEmailTriggerSettingsRuntimeHours
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, a.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (a *AutomationWorkflowEmailTriggerSettingsRuntimeHours) String() string {
	if a == nil {
		return "<nil>"
	}
	if len(a.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(a.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(a); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", a)
}

// When to send the Automation email.
type AutomationWorkflowEmailTriggerSettingsRuntimeHoursType string

const (
	AutomationWorkflowEmailTriggerSettingsRuntimeHoursTypeSendAsap    AutomationWorkflowEmailTriggerSettingsRuntimeHoursType = "send_asap"
	AutomationWorkflowEmailTriggerSettingsRuntimeHoursTypeSendBetween AutomationWorkflowEmailTriggerSettingsRuntimeHoursType = "send_between"
	AutomationWorkflowEmailTriggerSettingsRuntimeHoursTypeSendAt      AutomationWorkflowEmailTriggerSettingsRuntimeHoursType = "send_at"
)

func NewAutomationWorkflowEmailTriggerSettingsRuntimeHoursTypeFromString(s string) (AutomationWorkflowEmailTriggerSettingsRuntimeHoursType, error) {
	switch s {
	case "send_asap":
		return AutomationWorkflowEmailTriggerSettingsRuntimeHoursTypeSendAsap, nil
	case "send_between":
		return AutomationWorkflowEmailTriggerSettingsRuntimeHoursTypeSendBetween, nil
	case "send_at":
		return AutomationWorkflowEmailTriggerSettingsRuntimeHoursTypeSendAt, nil
	}
	var t AutomationWorkflowEmailTriggerSettingsRuntimeHoursType
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (a AutomationWorkflowEmailTriggerSettingsRuntimeHoursType) Ptr() *AutomationWorkflowEmailTriggerSettingsRuntimeHoursType {
	return &a
}

// The type of Automation workflow.
type AutomationWorkflowEmailTriggerSettingsWorkflowType string

const (
	AutomationWorkflowEmailTriggerSettingsWorkflowTypeAbandonedBrowse  AutomationWorkflowEmailTriggerSettingsWorkflowType = "abandonedBrowse"
	AutomationWorkflowEmailTriggerSettingsWorkflowTypeAbandonedCart    AutomationWorkflowEmailTriggerSettingsWorkflowType = "abandonedCart"
	AutomationWorkflowEmailTriggerSettingsWorkflowTypeAPI              AutomationWorkflowEmailTriggerSettingsWorkflowType = "api"
	AutomationWorkflowEmailTriggerSettingsWorkflowTypeBestCustomers    AutomationWorkflowEmailTriggerSettingsWorkflowType = "bestCustomers"
	AutomationWorkflowEmailTriggerSettingsWorkflowTypeCategoryFollowup AutomationWorkflowEmailTriggerSettingsWorkflowType = "categoryFollowup"
	AutomationWorkflowEmailTriggerSettingsWorkflowTypeDateAdded        AutomationWorkflowEmailTriggerSettingsWorkflowType = "dateAdded"
	AutomationWorkflowEmailTriggerSettingsWorkflowTypeEmailFollowup    AutomationWorkflowEmailTriggerSettingsWorkflowType = "emailFollowup"
	AutomationWorkflowEmailTriggerSettingsWorkflowTypeEmailSeries      AutomationWorkflowEmailTriggerSettingsWorkflowType = "emailSeries"
	AutomationWorkflowEmailTriggerSettingsWorkflowTypeGroupAdd         AutomationWorkflowEmailTriggerSettingsWorkflowType = "groupAdd"
	AutomationWorkflowEmailTriggerSettingsWorkflowTypeGroupRemove      AutomationWorkflowEmailTriggerSettingsWorkflowType = "groupRemove"
	AutomationWorkflowEmailTriggerSettingsWorkflowTypeMandrill         AutomationWorkflowEmailTriggerSettingsWorkflowType = "mandrill"
	AutomationWorkflowEmailTriggerSettingsWorkflowTypeProductFollowup  AutomationWorkflowEmailTriggerSettingsWorkflowType = "productFollowup"
	AutomationWorkflowEmailTriggerSettingsWorkflowTypePurchaseFollowup AutomationWorkflowEmailTriggerSettingsWorkflowType = "purchaseFollowup"
	AutomationWorkflowEmailTriggerSettingsWorkflowTypeRecurringEvent   AutomationWorkflowEmailTriggerSettingsWorkflowType = "recurringEvent"
	AutomationWorkflowEmailTriggerSettingsWorkflowTypeSpecialEvent     AutomationWorkflowEmailTriggerSettingsWorkflowType = "specialEvent"
	AutomationWorkflowEmailTriggerSettingsWorkflowTypeVisitURL         AutomationWorkflowEmailTriggerSettingsWorkflowType = "visitUrl"
	AutomationWorkflowEmailTriggerSettingsWorkflowTypeWelcomeSeries    AutomationWorkflowEmailTriggerSettingsWorkflowType = "welcomeSeries"
)

func NewAutomationWorkflowEmailTriggerSettingsWorkflowTypeFromString(s string) (AutomationWorkflowEmailTriggerSettingsWorkflowType, error) {
	switch s {
	case "abandonedBrowse":
		return AutomationWorkflowEmailTriggerSettingsWorkflowTypeAbandonedBrowse, nil
	case "abandonedCart":
		return AutomationWorkflowEmailTriggerSettingsWorkflowTypeAbandonedCart, nil
	case "api":
		return AutomationWorkflowEmailTriggerSettingsWorkflowTypeAPI, nil
	case "bestCustomers":
		return AutomationWorkflowEmailTriggerSettingsWorkflowTypeBestCustomers, nil
	case "categoryFollowup":
		return AutomationWorkflowEmailTriggerSettingsWorkflowTypeCategoryFollowup, nil
	case "dateAdded":
		return AutomationWorkflowEmailTriggerSettingsWorkflowTypeDateAdded, nil
	case "emailFollowup":
		return AutomationWorkflowEmailTriggerSettingsWorkflowTypeEmailFollowup, nil
	case "emailSeries":
		return AutomationWorkflowEmailTriggerSettingsWorkflowTypeEmailSeries, nil
	case "groupAdd":
		return AutomationWorkflowEmailTriggerSettingsWorkflowTypeGroupAdd, nil
	case "groupRemove":
		return AutomationWorkflowEmailTriggerSettingsWorkflowTypeGroupRemove, nil
	case "mandrill":
		return AutomationWorkflowEmailTriggerSettingsWorkflowTypeMandrill, nil
	case "productFollowup":
		return AutomationWorkflowEmailTriggerSettingsWorkflowTypeProductFollowup, nil
	case "purchaseFollowup":
		return AutomationWorkflowEmailTriggerSettingsWorkflowTypePurchaseFollowup, nil
	case "recurringEvent":
		return AutomationWorkflowEmailTriggerSettingsWorkflowTypeRecurringEvent, nil
	case "specialEvent":
		return AutomationWorkflowEmailTriggerSettingsWorkflowTypeSpecialEvent, nil
	case "visitUrl":
		return AutomationWorkflowEmailTriggerSettingsWorkflowTypeVisitURL, nil
	case "welcomeSeries":
		return AutomationWorkflowEmailTriggerSettingsWorkflowTypeWelcomeSeries, nil
	}
	var t AutomationWorkflowEmailTriggerSettingsWorkflowType
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (a AutomationWorkflowEmailTriggerSettingsWorkflowType) Ptr() *AutomationWorkflowEmailTriggerSettingsWorkflowType {
	return &a
}

var (
	automationWorkflowLinksItemFieldHref         = big.NewInt(1 << 0)
	automationWorkflowLinksItemFieldMethod       = big.NewInt(1 << 1)
	automationWorkflowLinksItemFieldRel          = big.NewInt(1 << 2)
	automationWorkflowLinksItemFieldSchema       = big.NewInt(1 << 3)
	automationWorkflowLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type AutomationWorkflowLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *AutomationWorkflowLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (a *AutomationWorkflowLinksItem) GetHref() *string {
	if a == nil {
		return nil
	}
	return a.Href
}

func (a *AutomationWorkflowLinksItem) GetMethod() *AutomationWorkflowLinksItemMethod {
	if a == nil {
		return nil
	}
	return a.Method
}

func (a *AutomationWorkflowLinksItem) GetRel() *string {
	if a == nil {
		return nil
	}
	return a.Rel
}

func (a *AutomationWorkflowLinksItem) GetSchema() *string {
	if a == nil {
		return nil
	}
	return a.Schema
}

func (a *AutomationWorkflowLinksItem) GetTargetSchema() *string {
	if a == nil {
		return nil
	}
	return a.TargetSchema
}

func (a *AutomationWorkflowLinksItem) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a *AutomationWorkflowLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if a.explicitFields != nil {
		next.Set(a.explicitFields)
	}
	next.Or(next, field)
	a.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowLinksItem) SetHref(href *string) {
	a.Href = href
	a.require(automationWorkflowLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowLinksItem) SetMethod(method *AutomationWorkflowLinksItemMethod) {
	a.Method = method
	a.require(automationWorkflowLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowLinksItem) SetRel(rel *string) {
	a.Rel = rel
	a.require(automationWorkflowLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowLinksItem) SetSchema(schema *string) {
	a.Schema = schema
	a.require(automationWorkflowLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowLinksItem) SetTargetSchema(targetSchema *string) {
	a.TargetSchema = targetSchema
	a.require(automationWorkflowLinksItemFieldTargetSchema)
}

func (a *AutomationWorkflowLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler AutomationWorkflowLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*a = AutomationWorkflowLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	a.rawJSON = json.RawMessage(data)
	return nil
}

func (a *AutomationWorkflowLinksItem) MarshalJSON() ([]byte, error) {
	type embed AutomationWorkflowLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, a.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (a *AutomationWorkflowLinksItem) String() string {
	if a == nil {
		return "<nil>"
	}
	if len(a.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(a.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(a); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", a)
}

// The HTTP method that should be used when accessing the URL defined in 'href'.
type AutomationWorkflowLinksItemMethod string

const (
	AutomationWorkflowLinksItemMethodGet     AutomationWorkflowLinksItemMethod = "GET"
	AutomationWorkflowLinksItemMethodPost    AutomationWorkflowLinksItemMethod = "POST"
	AutomationWorkflowLinksItemMethodPut     AutomationWorkflowLinksItemMethod = "PUT"
	AutomationWorkflowLinksItemMethodPatch   AutomationWorkflowLinksItemMethod = "PATCH"
	AutomationWorkflowLinksItemMethodDelete  AutomationWorkflowLinksItemMethod = "DELETE"
	AutomationWorkflowLinksItemMethodOptions AutomationWorkflowLinksItemMethod = "OPTIONS"
	AutomationWorkflowLinksItemMethodHead    AutomationWorkflowLinksItemMethod = "HEAD"
)

func NewAutomationWorkflowLinksItemMethodFromString(s string) (AutomationWorkflowLinksItemMethod, error) {
	switch s {
	case "GET":
		return AutomationWorkflowLinksItemMethodGet, nil
	case "POST":
		return AutomationWorkflowLinksItemMethodPost, nil
	case "PUT":
		return AutomationWorkflowLinksItemMethodPut, nil
	case "PATCH":
		return AutomationWorkflowLinksItemMethodPatch, nil
	case "DELETE":
		return AutomationWorkflowLinksItemMethodDelete, nil
	case "OPTIONS":
		return AutomationWorkflowLinksItemMethodOptions, nil
	case "HEAD":
		return AutomationWorkflowLinksItemMethodHead, nil
	}
	var t AutomationWorkflowLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (a AutomationWorkflowLinksItemMethod) Ptr() *AutomationWorkflowLinksItemMethod {
	return &a
}

var (
	automationWorkflowRecipientsFieldListID       = big.NewInt(1 << 0)
	automationWorkflowRecipientsFieldListIsActive = big.NewInt(1 << 1)
	automationWorkflowRecipientsFieldListName     = big.NewInt(1 << 2)
	automationWorkflowRecipientsFieldSegmentOpts  = big.NewInt(1 << 3)
	automationWorkflowRecipientsFieldStoreID      = big.NewInt(1 << 4)
)

// List settings for the Automation.
type AutomationWorkflowRecipients struct {
	// The unique list id.
	ListID *string `json:"list_id,omitempty" url:"list_id,omitempty"`
	// The status of the list used, namely if it's deleted or disabled.
	ListIsActive *bool `json:"list_is_active,omitempty" url:"list_is_active,omitempty"`
	// List Name.
	ListName    *string      `json:"list_name,omitempty" url:"list_name,omitempty"`
	SegmentOpts *SegmentType `json:"segment_opts,omitempty" url:"segment_opts,omitempty"`
	// The id of the store.
	StoreID *string `json:"store_id,omitempty" url:"store_id,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (a *AutomationWorkflowRecipients) GetListID() *string {
	if a == nil {
		return nil
	}
	return a.ListID
}

func (a *AutomationWorkflowRecipients) GetListIsActive() *bool {
	if a == nil {
		return nil
	}
	return a.ListIsActive
}

func (a *AutomationWorkflowRecipients) GetListName() *string {
	if a == nil {
		return nil
	}
	return a.ListName
}

func (a *AutomationWorkflowRecipients) GetSegmentOpts() *SegmentType {
	if a == nil {
		return nil
	}
	return a.SegmentOpts
}

func (a *AutomationWorkflowRecipients) GetStoreID() *string {
	if a == nil {
		return nil
	}
	return a.StoreID
}

func (a *AutomationWorkflowRecipients) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a *AutomationWorkflowRecipients) require(field *big.Int) {
	next := new(big.Int)
	if a.explicitFields != nil {
		next.Set(a.explicitFields)
	}
	next.Or(next, field)
	a.explicitFields = next
}

// SetListID sets the ListID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowRecipients) SetListID(listID *string) {
	a.ListID = listID
	a.require(automationWorkflowRecipientsFieldListID)
}

// SetListIsActive sets the ListIsActive field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowRecipients) SetListIsActive(listIsActive *bool) {
	a.ListIsActive = listIsActive
	a.require(automationWorkflowRecipientsFieldListIsActive)
}

// SetListName sets the ListName field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowRecipients) SetListName(listName *string) {
	a.ListName = listName
	a.require(automationWorkflowRecipientsFieldListName)
}

// SetSegmentOpts sets the SegmentOpts field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowRecipients) SetSegmentOpts(segmentOpts *SegmentType) {
	a.SegmentOpts = segmentOpts
	a.require(automationWorkflowRecipientsFieldSegmentOpts)
}

// SetStoreID sets the StoreID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowRecipients) SetStoreID(storeID *string) {
	a.StoreID = storeID
	a.require(automationWorkflowRecipientsFieldStoreID)
}

func (a *AutomationWorkflowRecipients) UnmarshalJSON(data []byte) error {
	type unmarshaler AutomationWorkflowRecipients
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*a = AutomationWorkflowRecipients(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	a.rawJSON = json.RawMessage(data)
	return nil
}

func (a *AutomationWorkflowRecipients) MarshalJSON() ([]byte, error) {
	type embed AutomationWorkflowRecipients
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, a.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (a *AutomationWorkflowRecipients) String() string {
	if a == nil {
		return "<nil>"
	}
	if len(a.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(a.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(a); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", a)
}

var (
	automationWorkflowReportSummaryFieldClickRate        = big.NewInt(1 << 0)
	automationWorkflowReportSummaryFieldClicks           = big.NewInt(1 << 1)
	automationWorkflowReportSummaryFieldOpenRate         = big.NewInt(1 << 2)
	automationWorkflowReportSummaryFieldOpens            = big.NewInt(1 << 3)
	automationWorkflowReportSummaryFieldSubscriberClicks = big.NewInt(1 << 4)
	automationWorkflowReportSummaryFieldUniqueOpens      = big.NewInt(1 << 5)
)

// A summary of opens and clicks for sent campaigns.
type AutomationWorkflowReportSummary struct {
	// The number of unique clicks, divided by the total number of successful deliveries.
	ClickRate *float64 `json:"click_rate,omitempty" url:"click_rate,omitempty"`
	// The total number of clicks for an campaign.
	Clicks *int `json:"clicks,omitempty" url:"clicks,omitempty"`
	// The number of unique opens divided by the total number of successful deliveries.
	OpenRate *float64 `json:"open_rate,omitempty" url:"open_rate,omitempty"`
	// The total number of opens for a campaign.
	Opens *int `json:"opens,omitempty" url:"opens,omitempty"`
	// The number of unique clicks.
	SubscriberClicks *int `json:"subscriber_clicks,omitempty" url:"subscriber_clicks,omitempty"`
	// The number of unique opens.
	UniqueOpens *int `json:"unique_opens,omitempty" url:"unique_opens,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (a *AutomationWorkflowReportSummary) GetClickRate() *float64 {
	if a == nil {
		return nil
	}
	return a.ClickRate
}

func (a *AutomationWorkflowReportSummary) GetClicks() *int {
	if a == nil {
		return nil
	}
	return a.Clicks
}

func (a *AutomationWorkflowReportSummary) GetOpenRate() *float64 {
	if a == nil {
		return nil
	}
	return a.OpenRate
}

func (a *AutomationWorkflowReportSummary) GetOpens() *int {
	if a == nil {
		return nil
	}
	return a.Opens
}

func (a *AutomationWorkflowReportSummary) GetSubscriberClicks() *int {
	if a == nil {
		return nil
	}
	return a.SubscriberClicks
}

func (a *AutomationWorkflowReportSummary) GetUniqueOpens() *int {
	if a == nil {
		return nil
	}
	return a.UniqueOpens
}

func (a *AutomationWorkflowReportSummary) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a *AutomationWorkflowReportSummary) require(field *big.Int) {
	next := new(big.Int)
	if a.explicitFields != nil {
		next.Set(a.explicitFields)
	}
	next.Or(next, field)
	a.explicitFields = next
}

// SetClickRate sets the ClickRate field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowReportSummary) SetClickRate(clickRate *float64) {
	a.ClickRate = clickRate
	a.require(automationWorkflowReportSummaryFieldClickRate)
}

// SetClicks sets the Clicks field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowReportSummary) SetClicks(clicks *int) {
	a.Clicks = clicks
	a.require(automationWorkflowReportSummaryFieldClicks)
}

// SetOpenRate sets the OpenRate field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowReportSummary) SetOpenRate(openRate *float64) {
	a.OpenRate = openRate
	a.require(automationWorkflowReportSummaryFieldOpenRate)
}

// SetOpens sets the Opens field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowReportSummary) SetOpens(opens *int) {
	a.Opens = opens
	a.require(automationWorkflowReportSummaryFieldOpens)
}

// SetSubscriberClicks sets the SubscriberClicks field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowReportSummary) SetSubscriberClicks(subscriberClicks *int) {
	a.SubscriberClicks = subscriberClicks
	a.require(automationWorkflowReportSummaryFieldSubscriberClicks)
}

// SetUniqueOpens sets the UniqueOpens field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowReportSummary) SetUniqueOpens(uniqueOpens *int) {
	a.UniqueOpens = uniqueOpens
	a.require(automationWorkflowReportSummaryFieldUniqueOpens)
}

func (a *AutomationWorkflowReportSummary) UnmarshalJSON(data []byte) error {
	type unmarshaler AutomationWorkflowReportSummary
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*a = AutomationWorkflowReportSummary(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	a.rawJSON = json.RawMessage(data)
	return nil
}

func (a *AutomationWorkflowReportSummary) MarshalJSON() ([]byte, error) {
	type embed AutomationWorkflowReportSummary
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, a.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (a *AutomationWorkflowReportSummary) String() string {
	if a == nil {
		return "<nil>"
	}
	if len(a.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(a.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(a); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", a)
}

var (
	automationWorkflowSettingsFieldAuthenticate    = big.NewInt(1 << 0)
	automationWorkflowSettingsFieldAutoFooter      = big.NewInt(1 << 1)
	automationWorkflowSettingsFieldFromName        = big.NewInt(1 << 2)
	automationWorkflowSettingsFieldInlineCSS       = big.NewInt(1 << 3)
	automationWorkflowSettingsFieldReplyTo         = big.NewInt(1 << 4)
	automationWorkflowSettingsFieldTitle           = big.NewInt(1 << 5)
	automationWorkflowSettingsFieldToName          = big.NewInt(1 << 6)
	automationWorkflowSettingsFieldUseConversation = big.NewInt(1 << 7)
)

// The settings for the Automation workflow.
type AutomationWorkflowSettings struct {
	// Whether Mailchimp [authenticated](https://mailchimp.com/help/about-email-authentication/) the Automation. Defaults to `true`.
	Authenticate *bool `json:"authenticate,omitempty" url:"authenticate,omitempty"`
	// Whether to automatically append Mailchimp's [default footer](https://mailchimp.com/help/about-campaign-footers/) to the Automation.
	AutoFooter *bool `json:"auto_footer,omitempty" url:"auto_footer,omitempty"`
	// The 'from' name for the Automation (not an email address).
	FromName *string `json:"from_name,omitempty" url:"from_name,omitempty"`
	// Whether to automatically inline the CSS included with the Automation content.
	InlineCSS *bool `json:"inline_css,omitempty" url:"inline_css,omitempty"`
	// The reply-to email address for the Automation.
	ReplyTo *string `json:"reply_to,omitempty" url:"reply_to,omitempty"`
	// The title of the Automation.
	Title *string `json:"title,omitempty" url:"title,omitempty"`
	// The Automation's custom 'To' name, typically the first name [audience field](https://mailchimp.com/help/getting-started-with-merge-tags/).
	ToName *string `json:"to_name,omitempty" url:"to_name,omitempty"`
	// Whether to use Mailchimp Conversation feature to manage replies
	UseConversation *bool `json:"use_conversation,omitempty" url:"use_conversation,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (a *AutomationWorkflowSettings) GetAuthenticate() *bool {
	if a == nil {
		return nil
	}
	return a.Authenticate
}

func (a *AutomationWorkflowSettings) GetAutoFooter() *bool {
	if a == nil {
		return nil
	}
	return a.AutoFooter
}

func (a *AutomationWorkflowSettings) GetFromName() *string {
	if a == nil {
		return nil
	}
	return a.FromName
}

func (a *AutomationWorkflowSettings) GetInlineCSS() *bool {
	if a == nil {
		return nil
	}
	return a.InlineCSS
}

func (a *AutomationWorkflowSettings) GetReplyTo() *string {
	if a == nil {
		return nil
	}
	return a.ReplyTo
}

func (a *AutomationWorkflowSettings) GetTitle() *string {
	if a == nil {
		return nil
	}
	return a.Title
}

func (a *AutomationWorkflowSettings) GetToName() *string {
	if a == nil {
		return nil
	}
	return a.ToName
}

func (a *AutomationWorkflowSettings) GetUseConversation() *bool {
	if a == nil {
		return nil
	}
	return a.UseConversation
}

func (a *AutomationWorkflowSettings) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a *AutomationWorkflowSettings) require(field *big.Int) {
	next := new(big.Int)
	if a.explicitFields != nil {
		next.Set(a.explicitFields)
	}
	next.Or(next, field)
	a.explicitFields = next
}

// SetAuthenticate sets the Authenticate field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowSettings) SetAuthenticate(authenticate *bool) {
	a.Authenticate = authenticate
	a.require(automationWorkflowSettingsFieldAuthenticate)
}

// SetAutoFooter sets the AutoFooter field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowSettings) SetAutoFooter(autoFooter *bool) {
	a.AutoFooter = autoFooter
	a.require(automationWorkflowSettingsFieldAutoFooter)
}

// SetFromName sets the FromName field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowSettings) SetFromName(fromName *string) {
	a.FromName = fromName
	a.require(automationWorkflowSettingsFieldFromName)
}

// SetInlineCSS sets the InlineCSS field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowSettings) SetInlineCSS(inlineCSS *bool) {
	a.InlineCSS = inlineCSS
	a.require(automationWorkflowSettingsFieldInlineCSS)
}

// SetReplyTo sets the ReplyTo field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowSettings) SetReplyTo(replyTo *string) {
	a.ReplyTo = replyTo
	a.require(automationWorkflowSettingsFieldReplyTo)
}

// SetTitle sets the Title field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowSettings) SetTitle(title *string) {
	a.Title = title
	a.require(automationWorkflowSettingsFieldTitle)
}

// SetToName sets the ToName field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowSettings) SetToName(toName *string) {
	a.ToName = toName
	a.require(automationWorkflowSettingsFieldToName)
}

// SetUseConversation sets the UseConversation field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowSettings) SetUseConversation(useConversation *bool) {
	a.UseConversation = useConversation
	a.require(automationWorkflowSettingsFieldUseConversation)
}

func (a *AutomationWorkflowSettings) UnmarshalJSON(data []byte) error {
	type unmarshaler AutomationWorkflowSettings
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*a = AutomationWorkflowSettings(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	a.rawJSON = json.RawMessage(data)
	return nil
}

func (a *AutomationWorkflowSettings) MarshalJSON() ([]byte, error) {
	type embed AutomationWorkflowSettings
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, a.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (a *AutomationWorkflowSettings) String() string {
	if a == nil {
		return "<nil>"
	}
	if len(a.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(a.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(a); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", a)
}

// The current status of the Automation.
type AutomationWorkflowStatus string

const (
	AutomationWorkflowStatusSave    AutomationWorkflowStatus = "save"
	AutomationWorkflowStatusPaused  AutomationWorkflowStatus = "paused"
	AutomationWorkflowStatusSending AutomationWorkflowStatus = "sending"
)

func NewAutomationWorkflowStatusFromString(s string) (AutomationWorkflowStatus, error) {
	switch s {
	case "save":
		return AutomationWorkflowStatusSave, nil
	case "paused":
		return AutomationWorkflowStatusPaused, nil
	case "sending":
		return AutomationWorkflowStatusSending, nil
	}
	var t AutomationWorkflowStatus
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (a AutomationWorkflowStatus) Ptr() *AutomationWorkflowStatus {
	return &a
}

var (
	automationWorkflowTrackingFieldCapsule         = big.NewInt(1 << 0)
	automationWorkflowTrackingFieldClicktale       = big.NewInt(1 << 1)
	automationWorkflowTrackingFieldEcomm360        = big.NewInt(1 << 2)
	automationWorkflowTrackingFieldGoalTracking    = big.NewInt(1 << 3)
	automationWorkflowTrackingFieldGoogleAnalytics = big.NewInt(1 << 4)
	automationWorkflowTrackingFieldHTMLClicks      = big.NewInt(1 << 5)
	automationWorkflowTrackingFieldOpens           = big.NewInt(1 << 6)
	automationWorkflowTrackingFieldSalesforce      = big.NewInt(1 << 7)
	automationWorkflowTrackingFieldTextClicks      = big.NewInt(1 << 8)
)

// The tracking options for the Automation.
type AutomationWorkflowTracking struct {
	// Deprecated
	Capsule *AutomationWorkflowTrackingCapsule `json:"capsule,omitempty" url:"capsule,omitempty"`
	// The custom slug for [ClickTale](https://mailchimp.com/help/additional-tracking-options-for-campaigns/) tracking (max of 50 bytes).
	Clicktale *string `json:"clicktale,omitempty" url:"clicktale,omitempty"`
	// Whether to enable e-commerce tracking.
	Ecomm360 *bool `json:"ecomm360,omitempty" url:"ecomm360,omitempty"`
	// Deprecated
	GoalTracking *bool `json:"goal_tracking,omitempty" url:"goal_tracking,omitempty"`
	// The custom slug for [Google Analytics](https://mailchimp.com/help/integrate-google-analytics-with-mailchimp/) tracking (max of 50 bytes).
	GoogleAnalytics *string `json:"google_analytics,omitempty" url:"google_analytics,omitempty"`
	// Whether to [track clicks](https://mailchimp.com/help/enable-and-view-click-tracking/) in the HTML version of the Automation. Defaults to `true`.
	HTMLClicks *bool `json:"html_clicks,omitempty" url:"html_clicks,omitempty"`
	// Whether to [track opens](https://mailchimp.com/help/about-open-tracking/). Defaults to `true`.
	Opens *bool `json:"opens,omitempty" url:"opens,omitempty"`
	// Deprecated
	Salesforce *AutomationWorkflowTrackingSalesforce `json:"salesforce,omitempty" url:"salesforce,omitempty"`
	// Whether to [track clicks](https://mailchimp.com/help/enable-and-view-click-tracking/) in the plain-text version of the Automation. Defaults to `true`.
	TextClicks *bool `json:"text_clicks,omitempty" url:"text_clicks,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (a *AutomationWorkflowTracking) GetCapsule() *AutomationWorkflowTrackingCapsule {
	if a == nil {
		return nil
	}
	return a.Capsule
}

func (a *AutomationWorkflowTracking) GetClicktale() *string {
	if a == nil {
		return nil
	}
	return a.Clicktale
}

func (a *AutomationWorkflowTracking) GetEcomm360() *bool {
	if a == nil {
		return nil
	}
	return a.Ecomm360
}

func (a *AutomationWorkflowTracking) GetGoalTracking() *bool {
	if a == nil {
		return nil
	}
	return a.GoalTracking
}

func (a *AutomationWorkflowTracking) GetGoogleAnalytics() *string {
	if a == nil {
		return nil
	}
	return a.GoogleAnalytics
}

func (a *AutomationWorkflowTracking) GetHTMLClicks() *bool {
	if a == nil {
		return nil
	}
	return a.HTMLClicks
}

func (a *AutomationWorkflowTracking) GetOpens() *bool {
	if a == nil {
		return nil
	}
	return a.Opens
}

func (a *AutomationWorkflowTracking) GetSalesforce() *AutomationWorkflowTrackingSalesforce {
	if a == nil {
		return nil
	}
	return a.Salesforce
}

func (a *AutomationWorkflowTracking) GetTextClicks() *bool {
	if a == nil {
		return nil
	}
	return a.TextClicks
}

func (a *AutomationWorkflowTracking) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a *AutomationWorkflowTracking) require(field *big.Int) {
	next := new(big.Int)
	if a.explicitFields != nil {
		next.Set(a.explicitFields)
	}
	next.Or(next, field)
	a.explicitFields = next
}

// SetCapsule sets the Capsule field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowTracking) SetCapsule(capsule *AutomationWorkflowTrackingCapsule) {
	a.Capsule = capsule
	a.require(automationWorkflowTrackingFieldCapsule)
}

// SetClicktale sets the Clicktale field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowTracking) SetClicktale(clicktale *string) {
	a.Clicktale = clicktale
	a.require(automationWorkflowTrackingFieldClicktale)
}

// SetEcomm360 sets the Ecomm360 field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowTracking) SetEcomm360(ecomm360 *bool) {
	a.Ecomm360 = ecomm360
	a.require(automationWorkflowTrackingFieldEcomm360)
}

// SetGoalTracking sets the GoalTracking field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowTracking) SetGoalTracking(goalTracking *bool) {
	a.GoalTracking = goalTracking
	a.require(automationWorkflowTrackingFieldGoalTracking)
}

// SetGoogleAnalytics sets the GoogleAnalytics field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowTracking) SetGoogleAnalytics(googleAnalytics *string) {
	a.GoogleAnalytics = googleAnalytics
	a.require(automationWorkflowTrackingFieldGoogleAnalytics)
}

// SetHTMLClicks sets the HTMLClicks field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowTracking) SetHTMLClicks(htmlClicks *bool) {
	a.HTMLClicks = htmlClicks
	a.require(automationWorkflowTrackingFieldHTMLClicks)
}

// SetOpens sets the Opens field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowTracking) SetOpens(opens *bool) {
	a.Opens = opens
	a.require(automationWorkflowTrackingFieldOpens)
}

// SetSalesforce sets the Salesforce field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowTracking) SetSalesforce(salesforce *AutomationWorkflowTrackingSalesforce) {
	a.Salesforce = salesforce
	a.require(automationWorkflowTrackingFieldSalesforce)
}

// SetTextClicks sets the TextClicks field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowTracking) SetTextClicks(textClicks *bool) {
	a.TextClicks = textClicks
	a.require(automationWorkflowTrackingFieldTextClicks)
}

func (a *AutomationWorkflowTracking) UnmarshalJSON(data []byte) error {
	type unmarshaler AutomationWorkflowTracking
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*a = AutomationWorkflowTracking(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	a.rawJSON = json.RawMessage(data)
	return nil
}

func (a *AutomationWorkflowTracking) MarshalJSON() ([]byte, error) {
	type embed AutomationWorkflowTracking
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, a.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (a *AutomationWorkflowTracking) String() string {
	if a == nil {
		return "<nil>"
	}
	if len(a.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(a.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(a); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", a)
}

var (
	automationWorkflowTrackingCapsuleFieldNotes = big.NewInt(1 << 0)
)

// Deprecated
type AutomationWorkflowTrackingCapsule struct {
	// Update contact notes for a campaign based on a subscriber's email addresses.
	Notes *bool `json:"notes,omitempty" url:"notes,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (a *AutomationWorkflowTrackingCapsule) GetNotes() *bool {
	if a == nil {
		return nil
	}
	return a.Notes
}

func (a *AutomationWorkflowTrackingCapsule) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a *AutomationWorkflowTrackingCapsule) require(field *big.Int) {
	next := new(big.Int)
	if a.explicitFields != nil {
		next.Set(a.explicitFields)
	}
	next.Or(next, field)
	a.explicitFields = next
}

// SetNotes sets the Notes field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowTrackingCapsule) SetNotes(notes *bool) {
	a.Notes = notes
	a.require(automationWorkflowTrackingCapsuleFieldNotes)
}

func (a *AutomationWorkflowTrackingCapsule) UnmarshalJSON(data []byte) error {
	type unmarshaler AutomationWorkflowTrackingCapsule
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*a = AutomationWorkflowTrackingCapsule(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	a.rawJSON = json.RawMessage(data)
	return nil
}

func (a *AutomationWorkflowTrackingCapsule) MarshalJSON() ([]byte, error) {
	type embed AutomationWorkflowTrackingCapsule
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, a.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (a *AutomationWorkflowTrackingCapsule) String() string {
	if a == nil {
		return "<nil>"
	}
	if len(a.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(a.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(a); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", a)
}

var (
	automationWorkflowTrackingSalesforceFieldCampaign = big.NewInt(1 << 0)
	automationWorkflowTrackingSalesforceFieldNotes    = big.NewInt(1 << 1)
)

// Deprecated
type AutomationWorkflowTrackingSalesforce struct {
	// Create a campaign in a connected Salesforce account.
	Campaign *bool `json:"campaign,omitempty" url:"campaign,omitempty"`
	// Update contact notes for a campaign based on a subscriber's email address.
	Notes *bool `json:"notes,omitempty" url:"notes,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (a *AutomationWorkflowTrackingSalesforce) GetCampaign() *bool {
	if a == nil {
		return nil
	}
	return a.Campaign
}

func (a *AutomationWorkflowTrackingSalesforce) GetNotes() *bool {
	if a == nil {
		return nil
	}
	return a.Notes
}

func (a *AutomationWorkflowTrackingSalesforce) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a *AutomationWorkflowTrackingSalesforce) require(field *big.Int) {
	next := new(big.Int)
	if a.explicitFields != nil {
		next.Set(a.explicitFields)
	}
	next.Or(next, field)
	a.explicitFields = next
}

// SetCampaign sets the Campaign field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowTrackingSalesforce) SetCampaign(campaign *bool) {
	a.Campaign = campaign
	a.require(automationWorkflowTrackingSalesforceFieldCampaign)
}

// SetNotes sets the Notes field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowTrackingSalesforce) SetNotes(notes *bool) {
	a.Notes = notes
	a.require(automationWorkflowTrackingSalesforceFieldNotes)
}

func (a *AutomationWorkflowTrackingSalesforce) UnmarshalJSON(data []byte) error {
	type unmarshaler AutomationWorkflowTrackingSalesforce
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*a = AutomationWorkflowTrackingSalesforce(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	a.rawJSON = json.RawMessage(data)
	return nil
}

func (a *AutomationWorkflowTrackingSalesforce) MarshalJSON() ([]byte, error) {
	type embed AutomationWorkflowTrackingSalesforce
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, a.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (a *AutomationWorkflowTrackingSalesforce) String() string {
	if a == nil {
		return "<nil>"
	}
	if len(a.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(a.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(a); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", a)
}

var (
	automationWorkflowTriggerSettingsFieldRuntime             = big.NewInt(1 << 0)
	automationWorkflowTriggerSettingsFieldWorkflowEmailsCount = big.NewInt(1 << 1)
	automationWorkflowTriggerSettingsFieldWorkflowTitle       = big.NewInt(1 << 2)
	automationWorkflowTriggerSettingsFieldWorkflowType        = big.NewInt(1 << 3)
)

// Available triggers for Automation workflows.
type AutomationWorkflowTriggerSettings struct {
	// A workflow's runtime settings for an Automation.
	Runtime *AutomationWorkflowTriggerSettingsRuntime `json:"runtime,omitempty" url:"runtime,omitempty"`
	// The number of emails in the Automation workflow.
	WorkflowEmailsCount *int `json:"workflow_emails_count,omitempty" url:"workflow_emails_count,omitempty"`
	// The title of the workflow type.
	WorkflowTitle *string `json:"workflow_title,omitempty" url:"workflow_title,omitempty"`
	// The type of Automation workflow.
	WorkflowType AutomationWorkflowTriggerSettingsWorkflowType `json:"workflow_type" url:"workflow_type"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (a *AutomationWorkflowTriggerSettings) GetRuntime() *AutomationWorkflowTriggerSettingsRuntime {
	if a == nil {
		return nil
	}
	return a.Runtime
}

func (a *AutomationWorkflowTriggerSettings) GetWorkflowEmailsCount() *int {
	if a == nil {
		return nil
	}
	return a.WorkflowEmailsCount
}

func (a *AutomationWorkflowTriggerSettings) GetWorkflowTitle() *string {
	if a == nil {
		return nil
	}
	return a.WorkflowTitle
}

func (a *AutomationWorkflowTriggerSettings) GetWorkflowType() AutomationWorkflowTriggerSettingsWorkflowType {
	if a == nil {
		return ""
	}
	return a.WorkflowType
}

func (a *AutomationWorkflowTriggerSettings) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a *AutomationWorkflowTriggerSettings) require(field *big.Int) {
	next := new(big.Int)
	if a.explicitFields != nil {
		next.Set(a.explicitFields)
	}
	next.Or(next, field)
	a.explicitFields = next
}

// SetRuntime sets the Runtime field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowTriggerSettings) SetRuntime(runtime *AutomationWorkflowTriggerSettingsRuntime) {
	a.Runtime = runtime
	a.require(automationWorkflowTriggerSettingsFieldRuntime)
}

// SetWorkflowEmailsCount sets the WorkflowEmailsCount field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowTriggerSettings) SetWorkflowEmailsCount(workflowEmailsCount *int) {
	a.WorkflowEmailsCount = workflowEmailsCount
	a.require(automationWorkflowTriggerSettingsFieldWorkflowEmailsCount)
}

// SetWorkflowTitle sets the WorkflowTitle field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowTriggerSettings) SetWorkflowTitle(workflowTitle *string) {
	a.WorkflowTitle = workflowTitle
	a.require(automationWorkflowTriggerSettingsFieldWorkflowTitle)
}

// SetWorkflowType sets the WorkflowType field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowTriggerSettings) SetWorkflowType(workflowType AutomationWorkflowTriggerSettingsWorkflowType) {
	a.WorkflowType = workflowType
	a.require(automationWorkflowTriggerSettingsFieldWorkflowType)
}

func (a *AutomationWorkflowTriggerSettings) UnmarshalJSON(data []byte) error {
	type unmarshaler AutomationWorkflowTriggerSettings
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*a = AutomationWorkflowTriggerSettings(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	a.rawJSON = json.RawMessage(data)
	return nil
}

func (a *AutomationWorkflowTriggerSettings) MarshalJSON() ([]byte, error) {
	type embed AutomationWorkflowTriggerSettings
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, a.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (a *AutomationWorkflowTriggerSettings) String() string {
	if a == nil {
		return "<nil>"
	}
	if len(a.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(a.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(a); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", a)
}

var (
	automationWorkflowTriggerSettingsRuntimeFieldDays  = big.NewInt(1 << 0)
	automationWorkflowTriggerSettingsRuntimeFieldHours = big.NewInt(1 << 1)
)

// A workflow's runtime settings for an Automation.
type AutomationWorkflowTriggerSettingsRuntime struct {
	// The days an Automation workflow can send.
	Days []AutomationWorkflowTriggerSettingsRuntimeDaysItem `json:"days,omitempty" url:"days,omitempty"`
	// The hours an Automation workflow can send.
	Hours *AutomationWorkflowTriggerSettingsRuntimeHours `json:"hours,omitempty" url:"hours,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (a *AutomationWorkflowTriggerSettingsRuntime) GetDays() []AutomationWorkflowTriggerSettingsRuntimeDaysItem {
	if a == nil {
		return nil
	}
	return a.Days
}

func (a *AutomationWorkflowTriggerSettingsRuntime) GetHours() *AutomationWorkflowTriggerSettingsRuntimeHours {
	if a == nil {
		return nil
	}
	return a.Hours
}

func (a *AutomationWorkflowTriggerSettingsRuntime) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a *AutomationWorkflowTriggerSettingsRuntime) require(field *big.Int) {
	next := new(big.Int)
	if a.explicitFields != nil {
		next.Set(a.explicitFields)
	}
	next.Or(next, field)
	a.explicitFields = next
}

// SetDays sets the Days field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowTriggerSettingsRuntime) SetDays(days []AutomationWorkflowTriggerSettingsRuntimeDaysItem) {
	a.Days = days
	a.require(automationWorkflowTriggerSettingsRuntimeFieldDays)
}

// SetHours sets the Hours field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowTriggerSettingsRuntime) SetHours(hours *AutomationWorkflowTriggerSettingsRuntimeHours) {
	a.Hours = hours
	a.require(automationWorkflowTriggerSettingsRuntimeFieldHours)
}

func (a *AutomationWorkflowTriggerSettingsRuntime) UnmarshalJSON(data []byte) error {
	type unmarshaler AutomationWorkflowTriggerSettingsRuntime
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*a = AutomationWorkflowTriggerSettingsRuntime(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	a.rawJSON = json.RawMessage(data)
	return nil
}

func (a *AutomationWorkflowTriggerSettingsRuntime) MarshalJSON() ([]byte, error) {
	type embed AutomationWorkflowTriggerSettingsRuntime
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, a.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (a *AutomationWorkflowTriggerSettingsRuntime) String() string {
	if a == nil {
		return "<nil>"
	}
	if len(a.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(a.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(a); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", a)
}

type AutomationWorkflowTriggerSettingsRuntimeDaysItem string

const (
	AutomationWorkflowTriggerSettingsRuntimeDaysItemSunday    AutomationWorkflowTriggerSettingsRuntimeDaysItem = "sunday"
	AutomationWorkflowTriggerSettingsRuntimeDaysItemMonday    AutomationWorkflowTriggerSettingsRuntimeDaysItem = "monday"
	AutomationWorkflowTriggerSettingsRuntimeDaysItemTuesday   AutomationWorkflowTriggerSettingsRuntimeDaysItem = "tuesday"
	AutomationWorkflowTriggerSettingsRuntimeDaysItemWednesday AutomationWorkflowTriggerSettingsRuntimeDaysItem = "wednesday"
	AutomationWorkflowTriggerSettingsRuntimeDaysItemThursday  AutomationWorkflowTriggerSettingsRuntimeDaysItem = "thursday"
	AutomationWorkflowTriggerSettingsRuntimeDaysItemFriday    AutomationWorkflowTriggerSettingsRuntimeDaysItem = "friday"
	AutomationWorkflowTriggerSettingsRuntimeDaysItemSaturday  AutomationWorkflowTriggerSettingsRuntimeDaysItem = "saturday"
)

func NewAutomationWorkflowTriggerSettingsRuntimeDaysItemFromString(s string) (AutomationWorkflowTriggerSettingsRuntimeDaysItem, error) {
	switch s {
	case "sunday":
		return AutomationWorkflowTriggerSettingsRuntimeDaysItemSunday, nil
	case "monday":
		return AutomationWorkflowTriggerSettingsRuntimeDaysItemMonday, nil
	case "tuesday":
		return AutomationWorkflowTriggerSettingsRuntimeDaysItemTuesday, nil
	case "wednesday":
		return AutomationWorkflowTriggerSettingsRuntimeDaysItemWednesday, nil
	case "thursday":
		return AutomationWorkflowTriggerSettingsRuntimeDaysItemThursday, nil
	case "friday":
		return AutomationWorkflowTriggerSettingsRuntimeDaysItemFriday, nil
	case "saturday":
		return AutomationWorkflowTriggerSettingsRuntimeDaysItemSaturday, nil
	}
	var t AutomationWorkflowTriggerSettingsRuntimeDaysItem
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (a AutomationWorkflowTriggerSettingsRuntimeDaysItem) Ptr() *AutomationWorkflowTriggerSettingsRuntimeDaysItem {
	return &a
}

var (
	automationWorkflowTriggerSettingsRuntimeHoursFieldType = big.NewInt(1 << 0)
)

// The hours an Automation workflow can send.
type AutomationWorkflowTriggerSettingsRuntimeHours struct {
	// When to send the Automation email.
	Type AutomationWorkflowTriggerSettingsRuntimeHoursType `json:"type" url:"type"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (a *AutomationWorkflowTriggerSettingsRuntimeHours) GetType() AutomationWorkflowTriggerSettingsRuntimeHoursType {
	if a == nil {
		return ""
	}
	return a.Type
}

func (a *AutomationWorkflowTriggerSettingsRuntimeHours) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a *AutomationWorkflowTriggerSettingsRuntimeHours) require(field *big.Int) {
	next := new(big.Int)
	if a.explicitFields != nil {
		next.Set(a.explicitFields)
	}
	next.Or(next, field)
	a.explicitFields = next
}

// SetType sets the Type field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AutomationWorkflowTriggerSettingsRuntimeHours) SetType(type_ AutomationWorkflowTriggerSettingsRuntimeHoursType) {
	a.Type = type_
	a.require(automationWorkflowTriggerSettingsRuntimeHoursFieldType)
}

func (a *AutomationWorkflowTriggerSettingsRuntimeHours) UnmarshalJSON(data []byte) error {
	type unmarshaler AutomationWorkflowTriggerSettingsRuntimeHours
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*a = AutomationWorkflowTriggerSettingsRuntimeHours(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	a.rawJSON = json.RawMessage(data)
	return nil
}

func (a *AutomationWorkflowTriggerSettingsRuntimeHours) MarshalJSON() ([]byte, error) {
	type embed AutomationWorkflowTriggerSettingsRuntimeHours
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, a.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (a *AutomationWorkflowTriggerSettingsRuntimeHours) String() string {
	if a == nil {
		return "<nil>"
	}
	if len(a.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(a.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(a); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", a)
}

// When to send the Automation email.
type AutomationWorkflowTriggerSettingsRuntimeHoursType string

const (
	AutomationWorkflowTriggerSettingsRuntimeHoursTypeSendAsap    AutomationWorkflowTriggerSettingsRuntimeHoursType = "send_asap"
	AutomationWorkflowTriggerSettingsRuntimeHoursTypeSendBetween AutomationWorkflowTriggerSettingsRuntimeHoursType = "send_between"
	AutomationWorkflowTriggerSettingsRuntimeHoursTypeSendAt      AutomationWorkflowTriggerSettingsRuntimeHoursType = "send_at"
)

func NewAutomationWorkflowTriggerSettingsRuntimeHoursTypeFromString(s string) (AutomationWorkflowTriggerSettingsRuntimeHoursType, error) {
	switch s {
	case "send_asap":
		return AutomationWorkflowTriggerSettingsRuntimeHoursTypeSendAsap, nil
	case "send_between":
		return AutomationWorkflowTriggerSettingsRuntimeHoursTypeSendBetween, nil
	case "send_at":
		return AutomationWorkflowTriggerSettingsRuntimeHoursTypeSendAt, nil
	}
	var t AutomationWorkflowTriggerSettingsRuntimeHoursType
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (a AutomationWorkflowTriggerSettingsRuntimeHoursType) Ptr() *AutomationWorkflowTriggerSettingsRuntimeHoursType {
	return &a
}

// The type of Automation workflow.
type AutomationWorkflowTriggerSettingsWorkflowType string

const (
	AutomationWorkflowTriggerSettingsWorkflowTypeAbandonedBrowse  AutomationWorkflowTriggerSettingsWorkflowType = "abandonedBrowse"
	AutomationWorkflowTriggerSettingsWorkflowTypeAbandonedCart    AutomationWorkflowTriggerSettingsWorkflowType = "abandonedCart"
	AutomationWorkflowTriggerSettingsWorkflowTypeAPI              AutomationWorkflowTriggerSettingsWorkflowType = "api"
	AutomationWorkflowTriggerSettingsWorkflowTypeBestCustomers    AutomationWorkflowTriggerSettingsWorkflowType = "bestCustomers"
	AutomationWorkflowTriggerSettingsWorkflowTypeCategoryFollowup AutomationWorkflowTriggerSettingsWorkflowType = "categoryFollowup"
	AutomationWorkflowTriggerSettingsWorkflowTypeDateAdded        AutomationWorkflowTriggerSettingsWorkflowType = "dateAdded"
	AutomationWorkflowTriggerSettingsWorkflowTypeEmailFollowup    AutomationWorkflowTriggerSettingsWorkflowType = "emailFollowup"
	AutomationWorkflowTriggerSettingsWorkflowTypeEmailSeries      AutomationWorkflowTriggerSettingsWorkflowType = "emailSeries"
	AutomationWorkflowTriggerSettingsWorkflowTypeGroupAdd         AutomationWorkflowTriggerSettingsWorkflowType = "groupAdd"
	AutomationWorkflowTriggerSettingsWorkflowTypeGroupRemove      AutomationWorkflowTriggerSettingsWorkflowType = "groupRemove"
	AutomationWorkflowTriggerSettingsWorkflowTypeMandrill         AutomationWorkflowTriggerSettingsWorkflowType = "mandrill"
	AutomationWorkflowTriggerSettingsWorkflowTypeProductFollowup  AutomationWorkflowTriggerSettingsWorkflowType = "productFollowup"
	AutomationWorkflowTriggerSettingsWorkflowTypePurchaseFollowup AutomationWorkflowTriggerSettingsWorkflowType = "purchaseFollowup"
	AutomationWorkflowTriggerSettingsWorkflowTypeRecurringEvent   AutomationWorkflowTriggerSettingsWorkflowType = "recurringEvent"
	AutomationWorkflowTriggerSettingsWorkflowTypeSpecialEvent     AutomationWorkflowTriggerSettingsWorkflowType = "specialEvent"
	AutomationWorkflowTriggerSettingsWorkflowTypeVisitURL         AutomationWorkflowTriggerSettingsWorkflowType = "visitUrl"
	AutomationWorkflowTriggerSettingsWorkflowTypeWelcomeSeries    AutomationWorkflowTriggerSettingsWorkflowType = "welcomeSeries"
)

func NewAutomationWorkflowTriggerSettingsWorkflowTypeFromString(s string) (AutomationWorkflowTriggerSettingsWorkflowType, error) {
	switch s {
	case "abandonedBrowse":
		return AutomationWorkflowTriggerSettingsWorkflowTypeAbandonedBrowse, nil
	case "abandonedCart":
		return AutomationWorkflowTriggerSettingsWorkflowTypeAbandonedCart, nil
	case "api":
		return AutomationWorkflowTriggerSettingsWorkflowTypeAPI, nil
	case "bestCustomers":
		return AutomationWorkflowTriggerSettingsWorkflowTypeBestCustomers, nil
	case "categoryFollowup":
		return AutomationWorkflowTriggerSettingsWorkflowTypeCategoryFollowup, nil
	case "dateAdded":
		return AutomationWorkflowTriggerSettingsWorkflowTypeDateAdded, nil
	case "emailFollowup":
		return AutomationWorkflowTriggerSettingsWorkflowTypeEmailFollowup, nil
	case "emailSeries":
		return AutomationWorkflowTriggerSettingsWorkflowTypeEmailSeries, nil
	case "groupAdd":
		return AutomationWorkflowTriggerSettingsWorkflowTypeGroupAdd, nil
	case "groupRemove":
		return AutomationWorkflowTriggerSettingsWorkflowTypeGroupRemove, nil
	case "mandrill":
		return AutomationWorkflowTriggerSettingsWorkflowTypeMandrill, nil
	case "productFollowup":
		return AutomationWorkflowTriggerSettingsWorkflowTypeProductFollowup, nil
	case "purchaseFollowup":
		return AutomationWorkflowTriggerSettingsWorkflowTypePurchaseFollowup, nil
	case "recurringEvent":
		return AutomationWorkflowTriggerSettingsWorkflowTypeRecurringEvent, nil
	case "specialEvent":
		return AutomationWorkflowTriggerSettingsWorkflowTypeSpecialEvent, nil
	case "visitUrl":
		return AutomationWorkflowTriggerSettingsWorkflowTypeVisitURL, nil
	case "welcomeSeries":
		return AutomationWorkflowTriggerSettingsWorkflowTypeWelcomeSeries, nil
	}
	var t AutomationWorkflowTriggerSettingsWorkflowType
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (a AutomationWorkflowTriggerSettingsWorkflowType) Ptr() *AutomationWorkflowTriggerSettingsWorkflowType {
	return &a
}

var (
	subscriberInAutomationQueueFieldLinks        = big.NewInt(1 << 0)
	subscriberInAutomationQueueFieldEmailAddress = big.NewInt(1 << 1)
	subscriberInAutomationQueueFieldEmailID      = big.NewInt(1 << 2)
	subscriberInAutomationQueueFieldID           = big.NewInt(1 << 3)
	subscriberInAutomationQueueFieldListID       = big.NewInt(1 << 4)
	subscriberInAutomationQueueFieldListIsActive = big.NewInt(1 << 5)
	subscriberInAutomationQueueFieldNextSend     = big.NewInt(1 << 6)
	subscriberInAutomationQueueFieldWorkflowID   = big.NewInt(1 << 7)
)

// Information about subscribers in an Automation email queue.
type SubscriberInAutomationQueue struct {
	// A list of link types and descriptions for the API schema documents.
	Links [][]*SubscriberInAutomationQueueLinksItemItem `json:"_links,omitempty" url:"_links,omitempty"`
	// The list member's email address.
	EmailAddress *string `json:"email_address,omitempty" url:"email_address,omitempty"`
	// A string that uniquely identifies an email in an Automation workflow.
	EmailID *string `json:"email_id,omitempty" url:"email_id,omitempty"`
	// The MD5 hash of the lowercase version of the list member's email address.
	ID *string `json:"id,omitempty" url:"id,omitempty"`
	// A string that uniquely identifies a list.
	ListID *string `json:"list_id,omitempty" url:"list_id,omitempty"`
	// The status of the list used, namely if it's deleted or disabled.
	ListIsActive *bool `json:"list_is_active,omitempty" url:"list_is_active,omitempty"`
	// The date and time of the next send for the workflow email in ISO 8601 format.
	NextSend *time.Time `json:"next_send,omitempty" url:"next_send,omitempty"`
	// A string that uniquely identifies an Automation workflow.
	WorkflowID *string `json:"workflow_id,omitempty" url:"workflow_id,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SubscriberInAutomationQueue) GetLinks() [][]*SubscriberInAutomationQueueLinksItemItem {
	if s == nil {
		return nil
	}
	return s.Links
}

func (s *SubscriberInAutomationQueue) GetEmailAddress() *string {
	if s == nil {
		return nil
	}
	return s.EmailAddress
}

func (s *SubscriberInAutomationQueue) GetEmailID() *string {
	if s == nil {
		return nil
	}
	return s.EmailID
}

func (s *SubscriberInAutomationQueue) GetID() *string {
	if s == nil {
		return nil
	}
	return s.ID
}

func (s *SubscriberInAutomationQueue) GetListID() *string {
	if s == nil {
		return nil
	}
	return s.ListID
}

func (s *SubscriberInAutomationQueue) GetListIsActive() *bool {
	if s == nil {
		return nil
	}
	return s.ListIsActive
}

func (s *SubscriberInAutomationQueue) GetNextSend() *time.Time {
	if s == nil {
		return nil
	}
	return s.NextSend
}

func (s *SubscriberInAutomationQueue) GetWorkflowID() *string {
	if s == nil {
		return nil
	}
	return s.WorkflowID
}

func (s *SubscriberInAutomationQueue) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SubscriberInAutomationQueue) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SubscriberInAutomationQueue) SetLinks(links [][]*SubscriberInAutomationQueueLinksItemItem) {
	s.Links = links
	s.require(subscriberInAutomationQueueFieldLinks)
}

// SetEmailAddress sets the EmailAddress field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SubscriberInAutomationQueue) SetEmailAddress(emailAddress *string) {
	s.EmailAddress = emailAddress
	s.require(subscriberInAutomationQueueFieldEmailAddress)
}

// SetEmailID sets the EmailID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SubscriberInAutomationQueue) SetEmailID(emailID *string) {
	s.EmailID = emailID
	s.require(subscriberInAutomationQueueFieldEmailID)
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SubscriberInAutomationQueue) SetID(id *string) {
	s.ID = id
	s.require(subscriberInAutomationQueueFieldID)
}

// SetListID sets the ListID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SubscriberInAutomationQueue) SetListID(listID *string) {
	s.ListID = listID
	s.require(subscriberInAutomationQueueFieldListID)
}

// SetListIsActive sets the ListIsActive field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SubscriberInAutomationQueue) SetListIsActive(listIsActive *bool) {
	s.ListIsActive = listIsActive
	s.require(subscriberInAutomationQueueFieldListIsActive)
}

// SetNextSend sets the NextSend field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SubscriberInAutomationQueue) SetNextSend(nextSend *time.Time) {
	s.NextSend = nextSend
	s.require(subscriberInAutomationQueueFieldNextSend)
}

// SetWorkflowID sets the WorkflowID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SubscriberInAutomationQueue) SetWorkflowID(workflowID *string) {
	s.WorkflowID = workflowID
	s.require(subscriberInAutomationQueueFieldWorkflowID)
}

func (s *SubscriberInAutomationQueue) UnmarshalJSON(data []byte) error {
	type embed SubscriberInAutomationQueue
	var unmarshaler = struct {
		embed
		NextSend *internal.DateTime `json:"next_send,omitempty"`
	}{
		embed: embed(*s),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*s = SubscriberInAutomationQueue(unmarshaler.embed)
	s.NextSend = unmarshaler.NextSend.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SubscriberInAutomationQueue) MarshalJSON() ([]byte, error) {
	type embed SubscriberInAutomationQueue
	var marshaler = struct {
		embed
		NextSend *internal.DateTime `json:"next_send,omitempty"`
	}{
		embed:    embed(*s),
		NextSend: internal.NewOptionalDateTime(s.NextSend),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SubscriberInAutomationQueue) String() string {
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
	subscriberInAutomationQueueLinksItemItemFieldHref         = big.NewInt(1 << 0)
	subscriberInAutomationQueueLinksItemItemFieldMethod       = big.NewInt(1 << 1)
	subscriberInAutomationQueueLinksItemItemFieldRel          = big.NewInt(1 << 2)
	subscriberInAutomationQueueLinksItemItemFieldSchema       = big.NewInt(1 << 3)
	subscriberInAutomationQueueLinksItemItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type SubscriberInAutomationQueueLinksItemItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *SubscriberInAutomationQueueLinksItemItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (s *SubscriberInAutomationQueueLinksItemItem) GetHref() *string {
	if s == nil {
		return nil
	}
	return s.Href
}

func (s *SubscriberInAutomationQueueLinksItemItem) GetMethod() *SubscriberInAutomationQueueLinksItemItemMethod {
	if s == nil {
		return nil
	}
	return s.Method
}

func (s *SubscriberInAutomationQueueLinksItemItem) GetRel() *string {
	if s == nil {
		return nil
	}
	return s.Rel
}

func (s *SubscriberInAutomationQueueLinksItemItem) GetSchema() *string {
	if s == nil {
		return nil
	}
	return s.Schema
}

func (s *SubscriberInAutomationQueueLinksItemItem) GetTargetSchema() *string {
	if s == nil {
		return nil
	}
	return s.TargetSchema
}

func (s *SubscriberInAutomationQueueLinksItemItem) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SubscriberInAutomationQueueLinksItemItem) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SubscriberInAutomationQueueLinksItemItem) SetHref(href *string) {
	s.Href = href
	s.require(subscriberInAutomationQueueLinksItemItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SubscriberInAutomationQueueLinksItemItem) SetMethod(method *SubscriberInAutomationQueueLinksItemItemMethod) {
	s.Method = method
	s.require(subscriberInAutomationQueueLinksItemItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SubscriberInAutomationQueueLinksItemItem) SetRel(rel *string) {
	s.Rel = rel
	s.require(subscriberInAutomationQueueLinksItemItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SubscriberInAutomationQueueLinksItemItem) SetSchema(schema *string) {
	s.Schema = schema
	s.require(subscriberInAutomationQueueLinksItemItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SubscriberInAutomationQueueLinksItemItem) SetTargetSchema(targetSchema *string) {
	s.TargetSchema = targetSchema
	s.require(subscriberInAutomationQueueLinksItemItemFieldTargetSchema)
}

func (s *SubscriberInAutomationQueueLinksItemItem) UnmarshalJSON(data []byte) error {
	type unmarshaler SubscriberInAutomationQueueLinksItemItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SubscriberInAutomationQueueLinksItemItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SubscriberInAutomationQueueLinksItemItem) MarshalJSON() ([]byte, error) {
	type embed SubscriberInAutomationQueueLinksItemItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SubscriberInAutomationQueueLinksItemItem) String() string {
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

// The HTTP method that should be used when accessing the URL defined in 'href'.
type SubscriberInAutomationQueueLinksItemItemMethod string

const (
	SubscriberInAutomationQueueLinksItemItemMethodGet     SubscriberInAutomationQueueLinksItemItemMethod = "GET"
	SubscriberInAutomationQueueLinksItemItemMethodPost    SubscriberInAutomationQueueLinksItemItemMethod = "POST"
	SubscriberInAutomationQueueLinksItemItemMethodPut     SubscriberInAutomationQueueLinksItemItemMethod = "PUT"
	SubscriberInAutomationQueueLinksItemItemMethodPatch   SubscriberInAutomationQueueLinksItemItemMethod = "PATCH"
	SubscriberInAutomationQueueLinksItemItemMethodDelete  SubscriberInAutomationQueueLinksItemItemMethod = "DELETE"
	SubscriberInAutomationQueueLinksItemItemMethodOptions SubscriberInAutomationQueueLinksItemItemMethod = "OPTIONS"
	SubscriberInAutomationQueueLinksItemItemMethodHead    SubscriberInAutomationQueueLinksItemItemMethod = "HEAD"
)

func NewSubscriberInAutomationQueueLinksItemItemMethodFromString(s string) (SubscriberInAutomationQueueLinksItemItemMethod, error) {
	switch s {
	case "GET":
		return SubscriberInAutomationQueueLinksItemItemMethodGet, nil
	case "POST":
		return SubscriberInAutomationQueueLinksItemItemMethodPost, nil
	case "PUT":
		return SubscriberInAutomationQueueLinksItemItemMethodPut, nil
	case "PATCH":
		return SubscriberInAutomationQueueLinksItemItemMethodPatch, nil
	case "DELETE":
		return SubscriberInAutomationQueueLinksItemItemMethodDelete, nil
	case "OPTIONS":
		return SubscriberInAutomationQueueLinksItemItemMethodOptions, nil
	case "HEAD":
		return SubscriberInAutomationQueueLinksItemItemMethodHead, nil
	}
	var t SubscriberInAutomationQueueLinksItemItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SubscriberInAutomationQueueLinksItemItemMethod) Ptr() *SubscriberInAutomationQueueLinksItemItemMethod {
	return &s
}

var (
	subscriberRemovedFromAutomationWorkflowFieldLinks        = big.NewInt(1 << 0)
	subscriberRemovedFromAutomationWorkflowFieldEmailAddress = big.NewInt(1 << 1)
	subscriberRemovedFromAutomationWorkflowFieldID           = big.NewInt(1 << 2)
	subscriberRemovedFromAutomationWorkflowFieldListID       = big.NewInt(1 << 3)
	subscriberRemovedFromAutomationWorkflowFieldWorkflowID   = big.NewInt(1 << 4)
)

// A summary of a subscriber removed from an Automation workflow.
type SubscriberRemovedFromAutomationWorkflow struct {
	// A list of link types and descriptions for the API schema documents.
	Links [][]*SubscriberRemovedFromAutomationWorkflowLinksItemItem `json:"_links,omitempty" url:"_links,omitempty"`
	// The list member's email address.
	EmailAddress *string `json:"email_address,omitempty" url:"email_address,omitempty"`
	// The MD5 hash of the lowercase version of the list member's email address.
	ID *string `json:"id,omitempty" url:"id,omitempty"`
	// A string that uniquely identifies a list.
	ListID *string `json:"list_id,omitempty" url:"list_id,omitempty"`
	// A string that uniquely identifies an Automation workflow.
	WorkflowID *string `json:"workflow_id,omitempty" url:"workflow_id,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SubscriberRemovedFromAutomationWorkflow) GetLinks() [][]*SubscriberRemovedFromAutomationWorkflowLinksItemItem {
	if s == nil {
		return nil
	}
	return s.Links
}

func (s *SubscriberRemovedFromAutomationWorkflow) GetEmailAddress() *string {
	if s == nil {
		return nil
	}
	return s.EmailAddress
}

func (s *SubscriberRemovedFromAutomationWorkflow) GetID() *string {
	if s == nil {
		return nil
	}
	return s.ID
}

func (s *SubscriberRemovedFromAutomationWorkflow) GetListID() *string {
	if s == nil {
		return nil
	}
	return s.ListID
}

func (s *SubscriberRemovedFromAutomationWorkflow) GetWorkflowID() *string {
	if s == nil {
		return nil
	}
	return s.WorkflowID
}

func (s *SubscriberRemovedFromAutomationWorkflow) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SubscriberRemovedFromAutomationWorkflow) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SubscriberRemovedFromAutomationWorkflow) SetLinks(links [][]*SubscriberRemovedFromAutomationWorkflowLinksItemItem) {
	s.Links = links
	s.require(subscriberRemovedFromAutomationWorkflowFieldLinks)
}

// SetEmailAddress sets the EmailAddress field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SubscriberRemovedFromAutomationWorkflow) SetEmailAddress(emailAddress *string) {
	s.EmailAddress = emailAddress
	s.require(subscriberRemovedFromAutomationWorkflowFieldEmailAddress)
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SubscriberRemovedFromAutomationWorkflow) SetID(id *string) {
	s.ID = id
	s.require(subscriberRemovedFromAutomationWorkflowFieldID)
}

// SetListID sets the ListID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SubscriberRemovedFromAutomationWorkflow) SetListID(listID *string) {
	s.ListID = listID
	s.require(subscriberRemovedFromAutomationWorkflowFieldListID)
}

// SetWorkflowID sets the WorkflowID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SubscriberRemovedFromAutomationWorkflow) SetWorkflowID(workflowID *string) {
	s.WorkflowID = workflowID
	s.require(subscriberRemovedFromAutomationWorkflowFieldWorkflowID)
}

func (s *SubscriberRemovedFromAutomationWorkflow) UnmarshalJSON(data []byte) error {
	type unmarshaler SubscriberRemovedFromAutomationWorkflow
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SubscriberRemovedFromAutomationWorkflow(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SubscriberRemovedFromAutomationWorkflow) MarshalJSON() ([]byte, error) {
	type embed SubscriberRemovedFromAutomationWorkflow
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SubscriberRemovedFromAutomationWorkflow) String() string {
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
	subscriberRemovedFromAutomationWorkflowLinksItemItemFieldHref         = big.NewInt(1 << 0)
	subscriberRemovedFromAutomationWorkflowLinksItemItemFieldMethod       = big.NewInt(1 << 1)
	subscriberRemovedFromAutomationWorkflowLinksItemItemFieldRel          = big.NewInt(1 << 2)
	subscriberRemovedFromAutomationWorkflowLinksItemItemFieldSchema       = big.NewInt(1 << 3)
	subscriberRemovedFromAutomationWorkflowLinksItemItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type SubscriberRemovedFromAutomationWorkflowLinksItemItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *SubscriberRemovedFromAutomationWorkflowLinksItemItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (s *SubscriberRemovedFromAutomationWorkflowLinksItemItem) GetHref() *string {
	if s == nil {
		return nil
	}
	return s.Href
}

func (s *SubscriberRemovedFromAutomationWorkflowLinksItemItem) GetMethod() *SubscriberRemovedFromAutomationWorkflowLinksItemItemMethod {
	if s == nil {
		return nil
	}
	return s.Method
}

func (s *SubscriberRemovedFromAutomationWorkflowLinksItemItem) GetRel() *string {
	if s == nil {
		return nil
	}
	return s.Rel
}

func (s *SubscriberRemovedFromAutomationWorkflowLinksItemItem) GetSchema() *string {
	if s == nil {
		return nil
	}
	return s.Schema
}

func (s *SubscriberRemovedFromAutomationWorkflowLinksItemItem) GetTargetSchema() *string {
	if s == nil {
		return nil
	}
	return s.TargetSchema
}

func (s *SubscriberRemovedFromAutomationWorkflowLinksItemItem) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SubscriberRemovedFromAutomationWorkflowLinksItemItem) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SubscriberRemovedFromAutomationWorkflowLinksItemItem) SetHref(href *string) {
	s.Href = href
	s.require(subscriberRemovedFromAutomationWorkflowLinksItemItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SubscriberRemovedFromAutomationWorkflowLinksItemItem) SetMethod(method *SubscriberRemovedFromAutomationWorkflowLinksItemItemMethod) {
	s.Method = method
	s.require(subscriberRemovedFromAutomationWorkflowLinksItemItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SubscriberRemovedFromAutomationWorkflowLinksItemItem) SetRel(rel *string) {
	s.Rel = rel
	s.require(subscriberRemovedFromAutomationWorkflowLinksItemItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SubscriberRemovedFromAutomationWorkflowLinksItemItem) SetSchema(schema *string) {
	s.Schema = schema
	s.require(subscriberRemovedFromAutomationWorkflowLinksItemItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SubscriberRemovedFromAutomationWorkflowLinksItemItem) SetTargetSchema(targetSchema *string) {
	s.TargetSchema = targetSchema
	s.require(subscriberRemovedFromAutomationWorkflowLinksItemItemFieldTargetSchema)
}

func (s *SubscriberRemovedFromAutomationWorkflowLinksItemItem) UnmarshalJSON(data []byte) error {
	type unmarshaler SubscriberRemovedFromAutomationWorkflowLinksItemItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SubscriberRemovedFromAutomationWorkflowLinksItemItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SubscriberRemovedFromAutomationWorkflowLinksItemItem) MarshalJSON() ([]byte, error) {
	type embed SubscriberRemovedFromAutomationWorkflowLinksItemItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SubscriberRemovedFromAutomationWorkflowLinksItemItem) String() string {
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

// The HTTP method that should be used when accessing the URL defined in 'href'.
type SubscriberRemovedFromAutomationWorkflowLinksItemItemMethod string

const (
	SubscriberRemovedFromAutomationWorkflowLinksItemItemMethodGet     SubscriberRemovedFromAutomationWorkflowLinksItemItemMethod = "GET"
	SubscriberRemovedFromAutomationWorkflowLinksItemItemMethodPost    SubscriberRemovedFromAutomationWorkflowLinksItemItemMethod = "POST"
	SubscriberRemovedFromAutomationWorkflowLinksItemItemMethodPut     SubscriberRemovedFromAutomationWorkflowLinksItemItemMethod = "PUT"
	SubscriberRemovedFromAutomationWorkflowLinksItemItemMethodPatch   SubscriberRemovedFromAutomationWorkflowLinksItemItemMethod = "PATCH"
	SubscriberRemovedFromAutomationWorkflowLinksItemItemMethodDelete  SubscriberRemovedFromAutomationWorkflowLinksItemItemMethod = "DELETE"
	SubscriberRemovedFromAutomationWorkflowLinksItemItemMethodOptions SubscriberRemovedFromAutomationWorkflowLinksItemItemMethod = "OPTIONS"
	SubscriberRemovedFromAutomationWorkflowLinksItemItemMethodHead    SubscriberRemovedFromAutomationWorkflowLinksItemItemMethod = "HEAD"
)

func NewSubscriberRemovedFromAutomationWorkflowLinksItemItemMethodFromString(s string) (SubscriberRemovedFromAutomationWorkflowLinksItemItemMethod, error) {
	switch s {
	case "GET":
		return SubscriberRemovedFromAutomationWorkflowLinksItemItemMethodGet, nil
	case "POST":
		return SubscriberRemovedFromAutomationWorkflowLinksItemItemMethodPost, nil
	case "PUT":
		return SubscriberRemovedFromAutomationWorkflowLinksItemItemMethodPut, nil
	case "PATCH":
		return SubscriberRemovedFromAutomationWorkflowLinksItemItemMethodPatch, nil
	case "DELETE":
		return SubscriberRemovedFromAutomationWorkflowLinksItemItemMethodDelete, nil
	case "OPTIONS":
		return SubscriberRemovedFromAutomationWorkflowLinksItemItemMethodOptions, nil
	case "HEAD":
		return SubscriberRemovedFromAutomationWorkflowLinksItemItemMethodHead, nil
	}
	var t SubscriberRemovedFromAutomationWorkflowLinksItemItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SubscriberRemovedFromAutomationWorkflowLinksItemItemMethod) Ptr() *SubscriberRemovedFromAutomationWorkflowLinksItemItemMethod {
	return &s
}

var (
	createAutomationsRequestRecipientsFieldListID  = big.NewInt(1 << 0)
	createAutomationsRequestRecipientsFieldStoreID = big.NewInt(1 << 1)
)

// List settings for the Automation.
type CreateAutomationsRequestRecipients struct {
	// The id of the List.
	ListID *string `json:"list_id,omitempty" url:"list_id,omitempty"`
	// The id of the store.
	StoreID *string `json:"store_id,omitempty" url:"store_id,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CreateAutomationsRequestRecipients) GetListID() *string {
	if c == nil {
		return nil
	}
	return c.ListID
}

func (c *CreateAutomationsRequestRecipients) GetStoreID() *string {
	if c == nil {
		return nil
	}
	return c.StoreID
}

func (c *CreateAutomationsRequestRecipients) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CreateAutomationsRequestRecipients) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetListID sets the ListID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateAutomationsRequestRecipients) SetListID(listID *string) {
	c.ListID = listID
	c.require(createAutomationsRequestRecipientsFieldListID)
}

// SetStoreID sets the StoreID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateAutomationsRequestRecipients) SetStoreID(storeID *string) {
	c.StoreID = storeID
	c.require(createAutomationsRequestRecipientsFieldStoreID)
}

func (c *CreateAutomationsRequestRecipients) UnmarshalJSON(data []byte) error {
	type unmarshaler CreateAutomationsRequestRecipients
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CreateAutomationsRequestRecipients(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CreateAutomationsRequestRecipients) MarshalJSON() ([]byte, error) {
	type embed CreateAutomationsRequestRecipients
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CreateAutomationsRequestRecipients) String() string {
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
	createAutomationsRequestSettingsFieldFromName = big.NewInt(1 << 0)
	createAutomationsRequestSettingsFieldReplyTo  = big.NewInt(1 << 1)
)

// The settings for the Automation workflow.
type CreateAutomationsRequestSettings struct {
	// The 'from' name for the Automation (not an email address).
	FromName *string `json:"from_name,omitempty" url:"from_name,omitempty"`
	// The reply-to email address for the Automation.
	ReplyTo *string `json:"reply_to,omitempty" url:"reply_to,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CreateAutomationsRequestSettings) GetFromName() *string {
	if c == nil {
		return nil
	}
	return c.FromName
}

func (c *CreateAutomationsRequestSettings) GetReplyTo() *string {
	if c == nil {
		return nil
	}
	return c.ReplyTo
}

func (c *CreateAutomationsRequestSettings) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CreateAutomationsRequestSettings) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetFromName sets the FromName field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateAutomationsRequestSettings) SetFromName(fromName *string) {
	c.FromName = fromName
	c.require(createAutomationsRequestSettingsFieldFromName)
}

// SetReplyTo sets the ReplyTo field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateAutomationsRequestSettings) SetReplyTo(replyTo *string) {
	c.ReplyTo = replyTo
	c.require(createAutomationsRequestSettingsFieldReplyTo)
}

func (c *CreateAutomationsRequestSettings) UnmarshalJSON(data []byte) error {
	type unmarshaler CreateAutomationsRequestSettings
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CreateAutomationsRequestSettings(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CreateAutomationsRequestSettings) MarshalJSON() ([]byte, error) {
	type embed CreateAutomationsRequestSettings
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CreateAutomationsRequestSettings) String() string {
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
	createAutomationsRequestTriggerSettingsFieldWorkflowType = big.NewInt(1 << 0)
)

// Trigger settings for the Automation.
type CreateAutomationsRequestTriggerSettings struct {
	// The type of Automation workflow.
	WorkflowType CreateAutomationsRequestTriggerSettingsWorkflowType `json:"workflow_type" url:"workflow_type"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CreateAutomationsRequestTriggerSettings) GetWorkflowType() CreateAutomationsRequestTriggerSettingsWorkflowType {
	if c == nil {
		return ""
	}
	return c.WorkflowType
}

func (c *CreateAutomationsRequestTriggerSettings) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CreateAutomationsRequestTriggerSettings) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetWorkflowType sets the WorkflowType field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateAutomationsRequestTriggerSettings) SetWorkflowType(workflowType CreateAutomationsRequestTriggerSettingsWorkflowType) {
	c.WorkflowType = workflowType
	c.require(createAutomationsRequestTriggerSettingsFieldWorkflowType)
}

func (c *CreateAutomationsRequestTriggerSettings) UnmarshalJSON(data []byte) error {
	type unmarshaler CreateAutomationsRequestTriggerSettings
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CreateAutomationsRequestTriggerSettings(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CreateAutomationsRequestTriggerSettings) MarshalJSON() ([]byte, error) {
	type embed CreateAutomationsRequestTriggerSettings
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CreateAutomationsRequestTriggerSettings) String() string {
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

// The type of Automation workflow.
type CreateAutomationsRequestTriggerSettingsWorkflowType string

const (
	CreateAutomationsRequestTriggerSettingsWorkflowTypeAbandonedBrowse CreateAutomationsRequestTriggerSettingsWorkflowType = "abandonedBrowse"
	CreateAutomationsRequestTriggerSettingsWorkflowTypeAbandonedCart   CreateAutomationsRequestTriggerSettingsWorkflowType = "abandonedCart"
	CreateAutomationsRequestTriggerSettingsWorkflowTypeEmailFollowup   CreateAutomationsRequestTriggerSettingsWorkflowType = "emailFollowup"
	CreateAutomationsRequestTriggerSettingsWorkflowTypeSingleWelcome   CreateAutomationsRequestTriggerSettingsWorkflowType = "singleWelcome"
)

func NewCreateAutomationsRequestTriggerSettingsWorkflowTypeFromString(s string) (CreateAutomationsRequestTriggerSettingsWorkflowType, error) {
	switch s {
	case "abandonedBrowse":
		return CreateAutomationsRequestTriggerSettingsWorkflowTypeAbandonedBrowse, nil
	case "abandonedCart":
		return CreateAutomationsRequestTriggerSettingsWorkflowTypeAbandonedCart, nil
	case "emailFollowup":
		return CreateAutomationsRequestTriggerSettingsWorkflowTypeEmailFollowup, nil
	case "singleWelcome":
		return CreateAutomationsRequestTriggerSettingsWorkflowTypeSingleWelcome, nil
	}
	var t CreateAutomationsRequestTriggerSettingsWorkflowType
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (c CreateAutomationsRequestTriggerSettingsWorkflowType) Ptr() *CreateAutomationsRequestTriggerSettingsWorkflowType {
	return &c
}

type ListAutomationsRequestStatus string

const (
	ListAutomationsRequestStatusSave    ListAutomationsRequestStatus = "save"
	ListAutomationsRequestStatusPaused  ListAutomationsRequestStatus = "paused"
	ListAutomationsRequestStatusSending ListAutomationsRequestStatus = "sending"
)

func NewListAutomationsRequestStatusFromString(s string) (ListAutomationsRequestStatus, error) {
	switch s {
	case "save":
		return ListAutomationsRequestStatusSave, nil
	case "paused":
		return ListAutomationsRequestStatusPaused, nil
	case "sending":
		return ListAutomationsRequestStatusSending, nil
	}
	var t ListAutomationsRequestStatus
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListAutomationsRequestStatus) Ptr() *ListAutomationsRequestStatus {
	return &l
}

var (
	listAutomationsResponseFieldLinks       = big.NewInt(1 << 0)
	listAutomationsResponseFieldAutomations = big.NewInt(1 << 1)
	listAutomationsResponseFieldTotalItems  = big.NewInt(1 << 2)
)

// An array of objects, each representing an Automation workflow.
type ListAutomationsResponse struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*ListAutomationsResponseLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// An array of objects, each representing an Automation workflow.
	Automations []*AutomationWorkflow `json:"automations,omitempty" url:"automations,omitempty"`
	// The total number of items matching the query regardless of pagination.
	TotalItems *int `json:"total_items,omitempty" url:"total_items,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListAutomationsResponse) GetLinks() []*ListAutomationsResponseLinksItem {
	if l == nil {
		return nil
	}
	return l.Links
}

func (l *ListAutomationsResponse) GetAutomations() []*AutomationWorkflow {
	if l == nil {
		return nil
	}
	return l.Automations
}

func (l *ListAutomationsResponse) GetTotalItems() *int {
	if l == nil {
		return nil
	}
	return l.TotalItems
}

func (l *ListAutomationsResponse) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListAutomationsResponse) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListAutomationsResponse) SetLinks(links []*ListAutomationsResponseLinksItem) {
	l.Links = links
	l.require(listAutomationsResponseFieldLinks)
}

// SetAutomations sets the Automations field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListAutomationsResponse) SetAutomations(automations []*AutomationWorkflow) {
	l.Automations = automations
	l.require(listAutomationsResponseFieldAutomations)
}

// SetTotalItems sets the TotalItems field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListAutomationsResponse) SetTotalItems(totalItems *int) {
	l.TotalItems = totalItems
	l.require(listAutomationsResponseFieldTotalItems)
}

func (l *ListAutomationsResponse) UnmarshalJSON(data []byte) error {
	type unmarshaler ListAutomationsResponse
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListAutomationsResponse(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListAutomationsResponse) MarshalJSON() ([]byte, error) {
	type embed ListAutomationsResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListAutomationsResponse) String() string {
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
	listAutomationsResponseLinksItemFieldHref         = big.NewInt(1 << 0)
	listAutomationsResponseLinksItemFieldMethod       = big.NewInt(1 << 1)
	listAutomationsResponseLinksItemFieldRel          = big.NewInt(1 << 2)
	listAutomationsResponseLinksItemFieldSchema       = big.NewInt(1 << 3)
	listAutomationsResponseLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type ListAutomationsResponseLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *ListAutomationsResponseLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (l *ListAutomationsResponseLinksItem) GetHref() *string {
	if l == nil {
		return nil
	}
	return l.Href
}

func (l *ListAutomationsResponseLinksItem) GetMethod() *ListAutomationsResponseLinksItemMethod {
	if l == nil {
		return nil
	}
	return l.Method
}

func (l *ListAutomationsResponseLinksItem) GetRel() *string {
	if l == nil {
		return nil
	}
	return l.Rel
}

func (l *ListAutomationsResponseLinksItem) GetSchema() *string {
	if l == nil {
		return nil
	}
	return l.Schema
}

func (l *ListAutomationsResponseLinksItem) GetTargetSchema() *string {
	if l == nil {
		return nil
	}
	return l.TargetSchema
}

func (l *ListAutomationsResponseLinksItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListAutomationsResponseLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListAutomationsResponseLinksItem) SetHref(href *string) {
	l.Href = href
	l.require(listAutomationsResponseLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListAutomationsResponseLinksItem) SetMethod(method *ListAutomationsResponseLinksItemMethod) {
	l.Method = method
	l.require(listAutomationsResponseLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListAutomationsResponseLinksItem) SetRel(rel *string) {
	l.Rel = rel
	l.require(listAutomationsResponseLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListAutomationsResponseLinksItem) SetSchema(schema *string) {
	l.Schema = schema
	l.require(listAutomationsResponseLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListAutomationsResponseLinksItem) SetTargetSchema(targetSchema *string) {
	l.TargetSchema = targetSchema
	l.require(listAutomationsResponseLinksItemFieldTargetSchema)
}

func (l *ListAutomationsResponseLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListAutomationsResponseLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListAutomationsResponseLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListAutomationsResponseLinksItem) MarshalJSON() ([]byte, error) {
	type embed ListAutomationsResponseLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListAutomationsResponseLinksItem) String() string {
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
type ListAutomationsResponseLinksItemMethod string

const (
	ListAutomationsResponseLinksItemMethodGet     ListAutomationsResponseLinksItemMethod = "GET"
	ListAutomationsResponseLinksItemMethodPost    ListAutomationsResponseLinksItemMethod = "POST"
	ListAutomationsResponseLinksItemMethodPut     ListAutomationsResponseLinksItemMethod = "PUT"
	ListAutomationsResponseLinksItemMethodPatch   ListAutomationsResponseLinksItemMethod = "PATCH"
	ListAutomationsResponseLinksItemMethodDelete  ListAutomationsResponseLinksItemMethod = "DELETE"
	ListAutomationsResponseLinksItemMethodOptions ListAutomationsResponseLinksItemMethod = "OPTIONS"
	ListAutomationsResponseLinksItemMethodHead    ListAutomationsResponseLinksItemMethod = "HEAD"
)

func NewListAutomationsResponseLinksItemMethodFromString(s string) (ListAutomationsResponseLinksItemMethod, error) {
	switch s {
	case "GET":
		return ListAutomationsResponseLinksItemMethodGet, nil
	case "POST":
		return ListAutomationsResponseLinksItemMethodPost, nil
	case "PUT":
		return ListAutomationsResponseLinksItemMethodPut, nil
	case "PATCH":
		return ListAutomationsResponseLinksItemMethodPatch, nil
	case "DELETE":
		return ListAutomationsResponseLinksItemMethodDelete, nil
	case "OPTIONS":
		return ListAutomationsResponseLinksItemMethodOptions, nil
	case "HEAD":
		return ListAutomationsResponseLinksItemMethodHead, nil
	}
	var t ListAutomationsResponseLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListAutomationsResponseLinksItemMethod) Ptr() *ListAutomationsResponseLinksItemMethod {
	return &l
}

var (
	listEmailQueueAutomationsResponseFieldLinks      = big.NewInt(1 << 0)
	listEmailQueueAutomationsResponseFieldEmailID    = big.NewInt(1 << 1)
	listEmailQueueAutomationsResponseFieldQueue      = big.NewInt(1 << 2)
	listEmailQueueAutomationsResponseFieldTotalItems = big.NewInt(1 << 3)
	listEmailQueueAutomationsResponseFieldWorkflowID = big.NewInt(1 << 4)
)

// An automation workflow
type ListEmailQueueAutomationsResponse struct {
	// A list of link types and descriptions for the API schema documents.
	Links [][]*ListEmailQueueAutomationsResponseLinksItemItem `json:"_links,omitempty" url:"_links,omitempty"`
	// A string that uniquely identifies an email in an Automation workflow.
	EmailID *string `json:"email_id,omitempty" url:"email_id,omitempty"`
	// An array of objects, each representing a subscriber queue for an email in an Automation workflow.
	Queue []*ListEmailQueueAutomationsResponseQueueItem `json:"queue,omitempty" url:"queue,omitempty"`
	// The total number of items matching the query regardless of pagination.
	TotalItems *int `json:"total_items,omitempty" url:"total_items,omitempty"`
	// A string that uniquely identifies an Automation workflow.
	WorkflowID *string `json:"workflow_id,omitempty" url:"workflow_id,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListEmailQueueAutomationsResponse) GetLinks() [][]*ListEmailQueueAutomationsResponseLinksItemItem {
	if l == nil {
		return nil
	}
	return l.Links
}

func (l *ListEmailQueueAutomationsResponse) GetEmailID() *string {
	if l == nil {
		return nil
	}
	return l.EmailID
}

func (l *ListEmailQueueAutomationsResponse) GetQueue() []*ListEmailQueueAutomationsResponseQueueItem {
	if l == nil {
		return nil
	}
	return l.Queue
}

func (l *ListEmailQueueAutomationsResponse) GetTotalItems() *int {
	if l == nil {
		return nil
	}
	return l.TotalItems
}

func (l *ListEmailQueueAutomationsResponse) GetWorkflowID() *string {
	if l == nil {
		return nil
	}
	return l.WorkflowID
}

func (l *ListEmailQueueAutomationsResponse) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListEmailQueueAutomationsResponse) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEmailQueueAutomationsResponse) SetLinks(links [][]*ListEmailQueueAutomationsResponseLinksItemItem) {
	l.Links = links
	l.require(listEmailQueueAutomationsResponseFieldLinks)
}

// SetEmailID sets the EmailID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEmailQueueAutomationsResponse) SetEmailID(emailID *string) {
	l.EmailID = emailID
	l.require(listEmailQueueAutomationsResponseFieldEmailID)
}

// SetQueue sets the Queue field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEmailQueueAutomationsResponse) SetQueue(queue []*ListEmailQueueAutomationsResponseQueueItem) {
	l.Queue = queue
	l.require(listEmailQueueAutomationsResponseFieldQueue)
}

// SetTotalItems sets the TotalItems field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEmailQueueAutomationsResponse) SetTotalItems(totalItems *int) {
	l.TotalItems = totalItems
	l.require(listEmailQueueAutomationsResponseFieldTotalItems)
}

// SetWorkflowID sets the WorkflowID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEmailQueueAutomationsResponse) SetWorkflowID(workflowID *string) {
	l.WorkflowID = workflowID
	l.require(listEmailQueueAutomationsResponseFieldWorkflowID)
}

func (l *ListEmailQueueAutomationsResponse) UnmarshalJSON(data []byte) error {
	type unmarshaler ListEmailQueueAutomationsResponse
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListEmailQueueAutomationsResponse(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListEmailQueueAutomationsResponse) MarshalJSON() ([]byte, error) {
	type embed ListEmailQueueAutomationsResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListEmailQueueAutomationsResponse) String() string {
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
	listEmailQueueAutomationsResponseLinksItemItemFieldHref         = big.NewInt(1 << 0)
	listEmailQueueAutomationsResponseLinksItemItemFieldMethod       = big.NewInt(1 << 1)
	listEmailQueueAutomationsResponseLinksItemItemFieldRel          = big.NewInt(1 << 2)
	listEmailQueueAutomationsResponseLinksItemItemFieldSchema       = big.NewInt(1 << 3)
	listEmailQueueAutomationsResponseLinksItemItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type ListEmailQueueAutomationsResponseLinksItemItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *ListEmailQueueAutomationsResponseLinksItemItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (l *ListEmailQueueAutomationsResponseLinksItemItem) GetHref() *string {
	if l == nil {
		return nil
	}
	return l.Href
}

func (l *ListEmailQueueAutomationsResponseLinksItemItem) GetMethod() *ListEmailQueueAutomationsResponseLinksItemItemMethod {
	if l == nil {
		return nil
	}
	return l.Method
}

func (l *ListEmailQueueAutomationsResponseLinksItemItem) GetRel() *string {
	if l == nil {
		return nil
	}
	return l.Rel
}

func (l *ListEmailQueueAutomationsResponseLinksItemItem) GetSchema() *string {
	if l == nil {
		return nil
	}
	return l.Schema
}

func (l *ListEmailQueueAutomationsResponseLinksItemItem) GetTargetSchema() *string {
	if l == nil {
		return nil
	}
	return l.TargetSchema
}

func (l *ListEmailQueueAutomationsResponseLinksItemItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListEmailQueueAutomationsResponseLinksItemItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEmailQueueAutomationsResponseLinksItemItem) SetHref(href *string) {
	l.Href = href
	l.require(listEmailQueueAutomationsResponseLinksItemItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEmailQueueAutomationsResponseLinksItemItem) SetMethod(method *ListEmailQueueAutomationsResponseLinksItemItemMethod) {
	l.Method = method
	l.require(listEmailQueueAutomationsResponseLinksItemItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEmailQueueAutomationsResponseLinksItemItem) SetRel(rel *string) {
	l.Rel = rel
	l.require(listEmailQueueAutomationsResponseLinksItemItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEmailQueueAutomationsResponseLinksItemItem) SetSchema(schema *string) {
	l.Schema = schema
	l.require(listEmailQueueAutomationsResponseLinksItemItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEmailQueueAutomationsResponseLinksItemItem) SetTargetSchema(targetSchema *string) {
	l.TargetSchema = targetSchema
	l.require(listEmailQueueAutomationsResponseLinksItemItemFieldTargetSchema)
}

func (l *ListEmailQueueAutomationsResponseLinksItemItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListEmailQueueAutomationsResponseLinksItemItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListEmailQueueAutomationsResponseLinksItemItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListEmailQueueAutomationsResponseLinksItemItem) MarshalJSON() ([]byte, error) {
	type embed ListEmailQueueAutomationsResponseLinksItemItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListEmailQueueAutomationsResponseLinksItemItem) String() string {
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
type ListEmailQueueAutomationsResponseLinksItemItemMethod string

const (
	ListEmailQueueAutomationsResponseLinksItemItemMethodGet     ListEmailQueueAutomationsResponseLinksItemItemMethod = "GET"
	ListEmailQueueAutomationsResponseLinksItemItemMethodPost    ListEmailQueueAutomationsResponseLinksItemItemMethod = "POST"
	ListEmailQueueAutomationsResponseLinksItemItemMethodPut     ListEmailQueueAutomationsResponseLinksItemItemMethod = "PUT"
	ListEmailQueueAutomationsResponseLinksItemItemMethodPatch   ListEmailQueueAutomationsResponseLinksItemItemMethod = "PATCH"
	ListEmailQueueAutomationsResponseLinksItemItemMethodDelete  ListEmailQueueAutomationsResponseLinksItemItemMethod = "DELETE"
	ListEmailQueueAutomationsResponseLinksItemItemMethodOptions ListEmailQueueAutomationsResponseLinksItemItemMethod = "OPTIONS"
	ListEmailQueueAutomationsResponseLinksItemItemMethodHead    ListEmailQueueAutomationsResponseLinksItemItemMethod = "HEAD"
)

func NewListEmailQueueAutomationsResponseLinksItemItemMethodFromString(s string) (ListEmailQueueAutomationsResponseLinksItemItemMethod, error) {
	switch s {
	case "GET":
		return ListEmailQueueAutomationsResponseLinksItemItemMethodGet, nil
	case "POST":
		return ListEmailQueueAutomationsResponseLinksItemItemMethodPost, nil
	case "PUT":
		return ListEmailQueueAutomationsResponseLinksItemItemMethodPut, nil
	case "PATCH":
		return ListEmailQueueAutomationsResponseLinksItemItemMethodPatch, nil
	case "DELETE":
		return ListEmailQueueAutomationsResponseLinksItemItemMethodDelete, nil
	case "OPTIONS":
		return ListEmailQueueAutomationsResponseLinksItemItemMethodOptions, nil
	case "HEAD":
		return ListEmailQueueAutomationsResponseLinksItemItemMethodHead, nil
	}
	var t ListEmailQueueAutomationsResponseLinksItemItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListEmailQueueAutomationsResponseLinksItemItemMethod) Ptr() *ListEmailQueueAutomationsResponseLinksItemItemMethod {
	return &l
}

var (
	listEmailQueueAutomationsResponseQueueItemFieldLinks        = big.NewInt(1 << 0)
	listEmailQueueAutomationsResponseQueueItemFieldEmailAddress = big.NewInt(1 << 1)
	listEmailQueueAutomationsResponseQueueItemFieldEmailID      = big.NewInt(1 << 2)
	listEmailQueueAutomationsResponseQueueItemFieldID           = big.NewInt(1 << 3)
	listEmailQueueAutomationsResponseQueueItemFieldListID       = big.NewInt(1 << 4)
	listEmailQueueAutomationsResponseQueueItemFieldNextSend     = big.NewInt(1 << 5)
	listEmailQueueAutomationsResponseQueueItemFieldWorkflowID   = big.NewInt(1 << 6)
)

// Information about subscribers in an Automation email queue.
type ListEmailQueueAutomationsResponseQueueItem struct {
	// A list of link types and descriptions for the API schema documents.
	Links [][]*ListEmailQueueAutomationsResponseQueueItemLinksItemItem `json:"_links,omitempty" url:"_links,omitempty"`
	// The list member's email address.
	EmailAddress string `json:"email_address" url:"email_address"`
	// A string that uniquely identifies an email in an Automation workflow.
	EmailID *string `json:"email_id,omitempty" url:"email_id,omitempty"`
	// The MD5 hash of the lowercase version of the list member's email address.
	ID *string `json:"id,omitempty" url:"id,omitempty"`
	// A string that uniquely identifies a list.
	ListID *string `json:"list_id,omitempty" url:"list_id,omitempty"`
	// The date and time of the next send for the workflow email in ISO 8601 format.
	NextSend *time.Time `json:"next_send,omitempty" url:"next_send,omitempty"`
	// A string that uniquely identifies an Automation workflow.
	WorkflowID *string `json:"workflow_id,omitempty" url:"workflow_id,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListEmailQueueAutomationsResponseQueueItem) GetLinks() [][]*ListEmailQueueAutomationsResponseQueueItemLinksItemItem {
	if l == nil {
		return nil
	}
	return l.Links
}

func (l *ListEmailQueueAutomationsResponseQueueItem) GetEmailAddress() string {
	if l == nil {
		return ""
	}
	return l.EmailAddress
}

func (l *ListEmailQueueAutomationsResponseQueueItem) GetEmailID() *string {
	if l == nil {
		return nil
	}
	return l.EmailID
}

func (l *ListEmailQueueAutomationsResponseQueueItem) GetID() *string {
	if l == nil {
		return nil
	}
	return l.ID
}

func (l *ListEmailQueueAutomationsResponseQueueItem) GetListID() *string {
	if l == nil {
		return nil
	}
	return l.ListID
}

func (l *ListEmailQueueAutomationsResponseQueueItem) GetNextSend() *time.Time {
	if l == nil {
		return nil
	}
	return l.NextSend
}

func (l *ListEmailQueueAutomationsResponseQueueItem) GetWorkflowID() *string {
	if l == nil {
		return nil
	}
	return l.WorkflowID
}

func (l *ListEmailQueueAutomationsResponseQueueItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListEmailQueueAutomationsResponseQueueItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEmailQueueAutomationsResponseQueueItem) SetLinks(links [][]*ListEmailQueueAutomationsResponseQueueItemLinksItemItem) {
	l.Links = links
	l.require(listEmailQueueAutomationsResponseQueueItemFieldLinks)
}

// SetEmailAddress sets the EmailAddress field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEmailQueueAutomationsResponseQueueItem) SetEmailAddress(emailAddress string) {
	l.EmailAddress = emailAddress
	l.require(listEmailQueueAutomationsResponseQueueItemFieldEmailAddress)
}

// SetEmailID sets the EmailID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEmailQueueAutomationsResponseQueueItem) SetEmailID(emailID *string) {
	l.EmailID = emailID
	l.require(listEmailQueueAutomationsResponseQueueItemFieldEmailID)
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEmailQueueAutomationsResponseQueueItem) SetID(id *string) {
	l.ID = id
	l.require(listEmailQueueAutomationsResponseQueueItemFieldID)
}

// SetListID sets the ListID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEmailQueueAutomationsResponseQueueItem) SetListID(listID *string) {
	l.ListID = listID
	l.require(listEmailQueueAutomationsResponseQueueItemFieldListID)
}

// SetNextSend sets the NextSend field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEmailQueueAutomationsResponseQueueItem) SetNextSend(nextSend *time.Time) {
	l.NextSend = nextSend
	l.require(listEmailQueueAutomationsResponseQueueItemFieldNextSend)
}

// SetWorkflowID sets the WorkflowID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEmailQueueAutomationsResponseQueueItem) SetWorkflowID(workflowID *string) {
	l.WorkflowID = workflowID
	l.require(listEmailQueueAutomationsResponseQueueItemFieldWorkflowID)
}

func (l *ListEmailQueueAutomationsResponseQueueItem) UnmarshalJSON(data []byte) error {
	type embed ListEmailQueueAutomationsResponseQueueItem
	var unmarshaler = struct {
		embed
		NextSend *internal.DateTime `json:"next_send,omitempty"`
	}{
		embed: embed(*l),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*l = ListEmailQueueAutomationsResponseQueueItem(unmarshaler.embed)
	l.NextSend = unmarshaler.NextSend.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListEmailQueueAutomationsResponseQueueItem) MarshalJSON() ([]byte, error) {
	type embed ListEmailQueueAutomationsResponseQueueItem
	var marshaler = struct {
		embed
		NextSend *internal.DateTime `json:"next_send,omitempty"`
	}{
		embed:    embed(*l),
		NextSend: internal.NewOptionalDateTime(l.NextSend),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListEmailQueueAutomationsResponseQueueItem) String() string {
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
	listEmailQueueAutomationsResponseQueueItemLinksItemItemFieldHref         = big.NewInt(1 << 0)
	listEmailQueueAutomationsResponseQueueItemLinksItemItemFieldMethod       = big.NewInt(1 << 1)
	listEmailQueueAutomationsResponseQueueItemLinksItemItemFieldRel          = big.NewInt(1 << 2)
	listEmailQueueAutomationsResponseQueueItemLinksItemItemFieldSchema       = big.NewInt(1 << 3)
	listEmailQueueAutomationsResponseQueueItemLinksItemItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type ListEmailQueueAutomationsResponseQueueItemLinksItemItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *ListEmailQueueAutomationsResponseQueueItemLinksItemItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (l *ListEmailQueueAutomationsResponseQueueItemLinksItemItem) GetHref() *string {
	if l == nil {
		return nil
	}
	return l.Href
}

func (l *ListEmailQueueAutomationsResponseQueueItemLinksItemItem) GetMethod() *ListEmailQueueAutomationsResponseQueueItemLinksItemItemMethod {
	if l == nil {
		return nil
	}
	return l.Method
}

func (l *ListEmailQueueAutomationsResponseQueueItemLinksItemItem) GetRel() *string {
	if l == nil {
		return nil
	}
	return l.Rel
}

func (l *ListEmailQueueAutomationsResponseQueueItemLinksItemItem) GetSchema() *string {
	if l == nil {
		return nil
	}
	return l.Schema
}

func (l *ListEmailQueueAutomationsResponseQueueItemLinksItemItem) GetTargetSchema() *string {
	if l == nil {
		return nil
	}
	return l.TargetSchema
}

func (l *ListEmailQueueAutomationsResponseQueueItemLinksItemItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListEmailQueueAutomationsResponseQueueItemLinksItemItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEmailQueueAutomationsResponseQueueItemLinksItemItem) SetHref(href *string) {
	l.Href = href
	l.require(listEmailQueueAutomationsResponseQueueItemLinksItemItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEmailQueueAutomationsResponseQueueItemLinksItemItem) SetMethod(method *ListEmailQueueAutomationsResponseQueueItemLinksItemItemMethod) {
	l.Method = method
	l.require(listEmailQueueAutomationsResponseQueueItemLinksItemItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEmailQueueAutomationsResponseQueueItemLinksItemItem) SetRel(rel *string) {
	l.Rel = rel
	l.require(listEmailQueueAutomationsResponseQueueItemLinksItemItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEmailQueueAutomationsResponseQueueItemLinksItemItem) SetSchema(schema *string) {
	l.Schema = schema
	l.require(listEmailQueueAutomationsResponseQueueItemLinksItemItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEmailQueueAutomationsResponseQueueItemLinksItemItem) SetTargetSchema(targetSchema *string) {
	l.TargetSchema = targetSchema
	l.require(listEmailQueueAutomationsResponseQueueItemLinksItemItemFieldTargetSchema)
}

func (l *ListEmailQueueAutomationsResponseQueueItemLinksItemItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListEmailQueueAutomationsResponseQueueItemLinksItemItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListEmailQueueAutomationsResponseQueueItemLinksItemItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListEmailQueueAutomationsResponseQueueItemLinksItemItem) MarshalJSON() ([]byte, error) {
	type embed ListEmailQueueAutomationsResponseQueueItemLinksItemItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListEmailQueueAutomationsResponseQueueItemLinksItemItem) String() string {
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
type ListEmailQueueAutomationsResponseQueueItemLinksItemItemMethod string

const (
	ListEmailQueueAutomationsResponseQueueItemLinksItemItemMethodGet     ListEmailQueueAutomationsResponseQueueItemLinksItemItemMethod = "GET"
	ListEmailQueueAutomationsResponseQueueItemLinksItemItemMethodPost    ListEmailQueueAutomationsResponseQueueItemLinksItemItemMethod = "POST"
	ListEmailQueueAutomationsResponseQueueItemLinksItemItemMethodPut     ListEmailQueueAutomationsResponseQueueItemLinksItemItemMethod = "PUT"
	ListEmailQueueAutomationsResponseQueueItemLinksItemItemMethodPatch   ListEmailQueueAutomationsResponseQueueItemLinksItemItemMethod = "PATCH"
	ListEmailQueueAutomationsResponseQueueItemLinksItemItemMethodDelete  ListEmailQueueAutomationsResponseQueueItemLinksItemItemMethod = "DELETE"
	ListEmailQueueAutomationsResponseQueueItemLinksItemItemMethodOptions ListEmailQueueAutomationsResponseQueueItemLinksItemItemMethod = "OPTIONS"
	ListEmailQueueAutomationsResponseQueueItemLinksItemItemMethodHead    ListEmailQueueAutomationsResponseQueueItemLinksItemItemMethod = "HEAD"
)

func NewListEmailQueueAutomationsResponseQueueItemLinksItemItemMethodFromString(s string) (ListEmailQueueAutomationsResponseQueueItemLinksItemItemMethod, error) {
	switch s {
	case "GET":
		return ListEmailQueueAutomationsResponseQueueItemLinksItemItemMethodGet, nil
	case "POST":
		return ListEmailQueueAutomationsResponseQueueItemLinksItemItemMethodPost, nil
	case "PUT":
		return ListEmailQueueAutomationsResponseQueueItemLinksItemItemMethodPut, nil
	case "PATCH":
		return ListEmailQueueAutomationsResponseQueueItemLinksItemItemMethodPatch, nil
	case "DELETE":
		return ListEmailQueueAutomationsResponseQueueItemLinksItemItemMethodDelete, nil
	case "OPTIONS":
		return ListEmailQueueAutomationsResponseQueueItemLinksItemItemMethodOptions, nil
	case "HEAD":
		return ListEmailQueueAutomationsResponseQueueItemLinksItemItemMethodHead, nil
	}
	var t ListEmailQueueAutomationsResponseQueueItemLinksItemItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListEmailQueueAutomationsResponseQueueItemLinksItemItemMethod) Ptr() *ListEmailQueueAutomationsResponseQueueItemLinksItemItemMethod {
	return &l
}

var (
	listEmailsAutomationsResponseFieldLinks      = big.NewInt(1 << 0)
	listEmailsAutomationsResponseFieldEmails     = big.NewInt(1 << 1)
	listEmailsAutomationsResponseFieldTotalItems = big.NewInt(1 << 2)
)

// A summary of the emails in an Automation workflow.
type ListEmailsAutomationsResponse struct {
	// A list of link types and descriptions for the API schema documents.
	Links [][]*ListEmailsAutomationsResponseLinksItemItem `json:"_links,omitempty" url:"_links,omitempty"`
	// An array of objects, each representing an email in an Automation workflow.
	Emails []*AutomationWorkflowEmail `json:"emails,omitempty" url:"emails,omitempty"`
	// The total number of items matching the query regardless of pagination.
	TotalItems *int `json:"total_items,omitempty" url:"total_items,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListEmailsAutomationsResponse) GetLinks() [][]*ListEmailsAutomationsResponseLinksItemItem {
	if l == nil {
		return nil
	}
	return l.Links
}

func (l *ListEmailsAutomationsResponse) GetEmails() []*AutomationWorkflowEmail {
	if l == nil {
		return nil
	}
	return l.Emails
}

func (l *ListEmailsAutomationsResponse) GetTotalItems() *int {
	if l == nil {
		return nil
	}
	return l.TotalItems
}

func (l *ListEmailsAutomationsResponse) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListEmailsAutomationsResponse) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEmailsAutomationsResponse) SetLinks(links [][]*ListEmailsAutomationsResponseLinksItemItem) {
	l.Links = links
	l.require(listEmailsAutomationsResponseFieldLinks)
}

// SetEmails sets the Emails field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEmailsAutomationsResponse) SetEmails(emails []*AutomationWorkflowEmail) {
	l.Emails = emails
	l.require(listEmailsAutomationsResponseFieldEmails)
}

// SetTotalItems sets the TotalItems field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEmailsAutomationsResponse) SetTotalItems(totalItems *int) {
	l.TotalItems = totalItems
	l.require(listEmailsAutomationsResponseFieldTotalItems)
}

func (l *ListEmailsAutomationsResponse) UnmarshalJSON(data []byte) error {
	type unmarshaler ListEmailsAutomationsResponse
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListEmailsAutomationsResponse(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListEmailsAutomationsResponse) MarshalJSON() ([]byte, error) {
	type embed ListEmailsAutomationsResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListEmailsAutomationsResponse) String() string {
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
	listEmailsAutomationsResponseLinksItemItemFieldHref         = big.NewInt(1 << 0)
	listEmailsAutomationsResponseLinksItemItemFieldMethod       = big.NewInt(1 << 1)
	listEmailsAutomationsResponseLinksItemItemFieldRel          = big.NewInt(1 << 2)
	listEmailsAutomationsResponseLinksItemItemFieldSchema       = big.NewInt(1 << 3)
	listEmailsAutomationsResponseLinksItemItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type ListEmailsAutomationsResponseLinksItemItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *ListEmailsAutomationsResponseLinksItemItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (l *ListEmailsAutomationsResponseLinksItemItem) GetHref() *string {
	if l == nil {
		return nil
	}
	return l.Href
}

func (l *ListEmailsAutomationsResponseLinksItemItem) GetMethod() *ListEmailsAutomationsResponseLinksItemItemMethod {
	if l == nil {
		return nil
	}
	return l.Method
}

func (l *ListEmailsAutomationsResponseLinksItemItem) GetRel() *string {
	if l == nil {
		return nil
	}
	return l.Rel
}

func (l *ListEmailsAutomationsResponseLinksItemItem) GetSchema() *string {
	if l == nil {
		return nil
	}
	return l.Schema
}

func (l *ListEmailsAutomationsResponseLinksItemItem) GetTargetSchema() *string {
	if l == nil {
		return nil
	}
	return l.TargetSchema
}

func (l *ListEmailsAutomationsResponseLinksItemItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListEmailsAutomationsResponseLinksItemItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEmailsAutomationsResponseLinksItemItem) SetHref(href *string) {
	l.Href = href
	l.require(listEmailsAutomationsResponseLinksItemItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEmailsAutomationsResponseLinksItemItem) SetMethod(method *ListEmailsAutomationsResponseLinksItemItemMethod) {
	l.Method = method
	l.require(listEmailsAutomationsResponseLinksItemItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEmailsAutomationsResponseLinksItemItem) SetRel(rel *string) {
	l.Rel = rel
	l.require(listEmailsAutomationsResponseLinksItemItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEmailsAutomationsResponseLinksItemItem) SetSchema(schema *string) {
	l.Schema = schema
	l.require(listEmailsAutomationsResponseLinksItemItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEmailsAutomationsResponseLinksItemItem) SetTargetSchema(targetSchema *string) {
	l.TargetSchema = targetSchema
	l.require(listEmailsAutomationsResponseLinksItemItemFieldTargetSchema)
}

func (l *ListEmailsAutomationsResponseLinksItemItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListEmailsAutomationsResponseLinksItemItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListEmailsAutomationsResponseLinksItemItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListEmailsAutomationsResponseLinksItemItem) MarshalJSON() ([]byte, error) {
	type embed ListEmailsAutomationsResponseLinksItemItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListEmailsAutomationsResponseLinksItemItem) String() string {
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
type ListEmailsAutomationsResponseLinksItemItemMethod string

const (
	ListEmailsAutomationsResponseLinksItemItemMethodGet     ListEmailsAutomationsResponseLinksItemItemMethod = "GET"
	ListEmailsAutomationsResponseLinksItemItemMethodPost    ListEmailsAutomationsResponseLinksItemItemMethod = "POST"
	ListEmailsAutomationsResponseLinksItemItemMethodPut     ListEmailsAutomationsResponseLinksItemItemMethod = "PUT"
	ListEmailsAutomationsResponseLinksItemItemMethodPatch   ListEmailsAutomationsResponseLinksItemItemMethod = "PATCH"
	ListEmailsAutomationsResponseLinksItemItemMethodDelete  ListEmailsAutomationsResponseLinksItemItemMethod = "DELETE"
	ListEmailsAutomationsResponseLinksItemItemMethodOptions ListEmailsAutomationsResponseLinksItemItemMethod = "OPTIONS"
	ListEmailsAutomationsResponseLinksItemItemMethodHead    ListEmailsAutomationsResponseLinksItemItemMethod = "HEAD"
)

func NewListEmailsAutomationsResponseLinksItemItemMethodFromString(s string) (ListEmailsAutomationsResponseLinksItemItemMethod, error) {
	switch s {
	case "GET":
		return ListEmailsAutomationsResponseLinksItemItemMethodGet, nil
	case "POST":
		return ListEmailsAutomationsResponseLinksItemItemMethodPost, nil
	case "PUT":
		return ListEmailsAutomationsResponseLinksItemItemMethodPut, nil
	case "PATCH":
		return ListEmailsAutomationsResponseLinksItemItemMethodPatch, nil
	case "DELETE":
		return ListEmailsAutomationsResponseLinksItemItemMethodDelete, nil
	case "OPTIONS":
		return ListEmailsAutomationsResponseLinksItemItemMethodOptions, nil
	case "HEAD":
		return ListEmailsAutomationsResponseLinksItemItemMethodHead, nil
	}
	var t ListEmailsAutomationsResponseLinksItemItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListEmailsAutomationsResponseLinksItemItemMethod) Ptr() *ListEmailsAutomationsResponseLinksItemItemMethod {
	return &l
}

var (
	listRemovedSubscribersAutomationsResponseFieldLinks       = big.NewInt(1 << 0)
	listRemovedSubscribersAutomationsResponseFieldSubscribers = big.NewInt(1 << 1)
	listRemovedSubscribersAutomationsResponseFieldTotalItems  = big.NewInt(1 << 2)
	listRemovedSubscribersAutomationsResponseFieldWorkflowID  = big.NewInt(1 << 3)
)

// A summary of the subscribers who were removed from an Automation workflow.
type ListRemovedSubscribersAutomationsResponse struct {
	// A list of link types and descriptions for the API schema documents.
	Links [][]*ListRemovedSubscribersAutomationsResponseLinksItemItem `json:"_links,omitempty" url:"_links,omitempty"`
	// An array of objects, each representing a subscriber who was removed from an Automation workflow.
	Subscribers []*SubscriberRemovedFromAutomationWorkflow `json:"subscribers,omitempty" url:"subscribers,omitempty"`
	// The total number of items matching the query regardless of pagination.
	TotalItems *int `json:"total_items,omitempty" url:"total_items,omitempty"`
	// A string that uniquely identifies an Automation workflow.
	WorkflowID *string `json:"workflow_id,omitempty" url:"workflow_id,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListRemovedSubscribersAutomationsResponse) GetLinks() [][]*ListRemovedSubscribersAutomationsResponseLinksItemItem {
	if l == nil {
		return nil
	}
	return l.Links
}

func (l *ListRemovedSubscribersAutomationsResponse) GetSubscribers() []*SubscriberRemovedFromAutomationWorkflow {
	if l == nil {
		return nil
	}
	return l.Subscribers
}

func (l *ListRemovedSubscribersAutomationsResponse) GetTotalItems() *int {
	if l == nil {
		return nil
	}
	return l.TotalItems
}

func (l *ListRemovedSubscribersAutomationsResponse) GetWorkflowID() *string {
	if l == nil {
		return nil
	}
	return l.WorkflowID
}

func (l *ListRemovedSubscribersAutomationsResponse) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListRemovedSubscribersAutomationsResponse) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListRemovedSubscribersAutomationsResponse) SetLinks(links [][]*ListRemovedSubscribersAutomationsResponseLinksItemItem) {
	l.Links = links
	l.require(listRemovedSubscribersAutomationsResponseFieldLinks)
}

// SetSubscribers sets the Subscribers field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListRemovedSubscribersAutomationsResponse) SetSubscribers(subscribers []*SubscriberRemovedFromAutomationWorkflow) {
	l.Subscribers = subscribers
	l.require(listRemovedSubscribersAutomationsResponseFieldSubscribers)
}

// SetTotalItems sets the TotalItems field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListRemovedSubscribersAutomationsResponse) SetTotalItems(totalItems *int) {
	l.TotalItems = totalItems
	l.require(listRemovedSubscribersAutomationsResponseFieldTotalItems)
}

// SetWorkflowID sets the WorkflowID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListRemovedSubscribersAutomationsResponse) SetWorkflowID(workflowID *string) {
	l.WorkflowID = workflowID
	l.require(listRemovedSubscribersAutomationsResponseFieldWorkflowID)
}

func (l *ListRemovedSubscribersAutomationsResponse) UnmarshalJSON(data []byte) error {
	type unmarshaler ListRemovedSubscribersAutomationsResponse
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListRemovedSubscribersAutomationsResponse(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListRemovedSubscribersAutomationsResponse) MarshalJSON() ([]byte, error) {
	type embed ListRemovedSubscribersAutomationsResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListRemovedSubscribersAutomationsResponse) String() string {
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
	listRemovedSubscribersAutomationsResponseLinksItemItemFieldHref         = big.NewInt(1 << 0)
	listRemovedSubscribersAutomationsResponseLinksItemItemFieldMethod       = big.NewInt(1 << 1)
	listRemovedSubscribersAutomationsResponseLinksItemItemFieldRel          = big.NewInt(1 << 2)
	listRemovedSubscribersAutomationsResponseLinksItemItemFieldSchema       = big.NewInt(1 << 3)
	listRemovedSubscribersAutomationsResponseLinksItemItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type ListRemovedSubscribersAutomationsResponseLinksItemItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *ListRemovedSubscribersAutomationsResponseLinksItemItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (l *ListRemovedSubscribersAutomationsResponseLinksItemItem) GetHref() *string {
	if l == nil {
		return nil
	}
	return l.Href
}

func (l *ListRemovedSubscribersAutomationsResponseLinksItemItem) GetMethod() *ListRemovedSubscribersAutomationsResponseLinksItemItemMethod {
	if l == nil {
		return nil
	}
	return l.Method
}

func (l *ListRemovedSubscribersAutomationsResponseLinksItemItem) GetRel() *string {
	if l == nil {
		return nil
	}
	return l.Rel
}

func (l *ListRemovedSubscribersAutomationsResponseLinksItemItem) GetSchema() *string {
	if l == nil {
		return nil
	}
	return l.Schema
}

func (l *ListRemovedSubscribersAutomationsResponseLinksItemItem) GetTargetSchema() *string {
	if l == nil {
		return nil
	}
	return l.TargetSchema
}

func (l *ListRemovedSubscribersAutomationsResponseLinksItemItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListRemovedSubscribersAutomationsResponseLinksItemItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListRemovedSubscribersAutomationsResponseLinksItemItem) SetHref(href *string) {
	l.Href = href
	l.require(listRemovedSubscribersAutomationsResponseLinksItemItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListRemovedSubscribersAutomationsResponseLinksItemItem) SetMethod(method *ListRemovedSubscribersAutomationsResponseLinksItemItemMethod) {
	l.Method = method
	l.require(listRemovedSubscribersAutomationsResponseLinksItemItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListRemovedSubscribersAutomationsResponseLinksItemItem) SetRel(rel *string) {
	l.Rel = rel
	l.require(listRemovedSubscribersAutomationsResponseLinksItemItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListRemovedSubscribersAutomationsResponseLinksItemItem) SetSchema(schema *string) {
	l.Schema = schema
	l.require(listRemovedSubscribersAutomationsResponseLinksItemItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListRemovedSubscribersAutomationsResponseLinksItemItem) SetTargetSchema(targetSchema *string) {
	l.TargetSchema = targetSchema
	l.require(listRemovedSubscribersAutomationsResponseLinksItemItemFieldTargetSchema)
}

func (l *ListRemovedSubscribersAutomationsResponseLinksItemItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListRemovedSubscribersAutomationsResponseLinksItemItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListRemovedSubscribersAutomationsResponseLinksItemItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListRemovedSubscribersAutomationsResponseLinksItemItem) MarshalJSON() ([]byte, error) {
	type embed ListRemovedSubscribersAutomationsResponseLinksItemItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListRemovedSubscribersAutomationsResponseLinksItemItem) String() string {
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
type ListRemovedSubscribersAutomationsResponseLinksItemItemMethod string

const (
	ListRemovedSubscribersAutomationsResponseLinksItemItemMethodGet     ListRemovedSubscribersAutomationsResponseLinksItemItemMethod = "GET"
	ListRemovedSubscribersAutomationsResponseLinksItemItemMethodPost    ListRemovedSubscribersAutomationsResponseLinksItemItemMethod = "POST"
	ListRemovedSubscribersAutomationsResponseLinksItemItemMethodPut     ListRemovedSubscribersAutomationsResponseLinksItemItemMethod = "PUT"
	ListRemovedSubscribersAutomationsResponseLinksItemItemMethodPatch   ListRemovedSubscribersAutomationsResponseLinksItemItemMethod = "PATCH"
	ListRemovedSubscribersAutomationsResponseLinksItemItemMethodDelete  ListRemovedSubscribersAutomationsResponseLinksItemItemMethod = "DELETE"
	ListRemovedSubscribersAutomationsResponseLinksItemItemMethodOptions ListRemovedSubscribersAutomationsResponseLinksItemItemMethod = "OPTIONS"
	ListRemovedSubscribersAutomationsResponseLinksItemItemMethodHead    ListRemovedSubscribersAutomationsResponseLinksItemItemMethod = "HEAD"
)

func NewListRemovedSubscribersAutomationsResponseLinksItemItemMethodFromString(s string) (ListRemovedSubscribersAutomationsResponseLinksItemItemMethod, error) {
	switch s {
	case "GET":
		return ListRemovedSubscribersAutomationsResponseLinksItemItemMethodGet, nil
	case "POST":
		return ListRemovedSubscribersAutomationsResponseLinksItemItemMethodPost, nil
	case "PUT":
		return ListRemovedSubscribersAutomationsResponseLinksItemItemMethodPut, nil
	case "PATCH":
		return ListRemovedSubscribersAutomationsResponseLinksItemItemMethodPatch, nil
	case "DELETE":
		return ListRemovedSubscribersAutomationsResponseLinksItemItemMethodDelete, nil
	case "OPTIONS":
		return ListRemovedSubscribersAutomationsResponseLinksItemItemMethodOptions, nil
	case "HEAD":
		return ListRemovedSubscribersAutomationsResponseLinksItemItemMethodHead, nil
	}
	var t ListRemovedSubscribersAutomationsResponseLinksItemItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListRemovedSubscribersAutomationsResponseLinksItemItemMethod) Ptr() *ListRemovedSubscribersAutomationsResponseLinksItemItemMethod {
	return &l
}

var (
	updateEmailAutomationsRequestDelayFieldAction    = big.NewInt(1 << 0)
	updateEmailAutomationsRequestDelayFieldAmount    = big.NewInt(1 << 1)
	updateEmailAutomationsRequestDelayFieldDirection = big.NewInt(1 << 2)
	updateEmailAutomationsRequestDelayFieldType      = big.NewInt(1 << 3)
)

// The delay settings for an automation email.
type UpdateEmailAutomationsRequestDelay struct {
	// The action that triggers the delay of an automation emails.
	Action UpdateEmailAutomationsRequestDelayAction `json:"action" url:"action"`
	// The delay amount for an automation email.
	Amount *int `json:"amount,omitempty" url:"amount,omitempty"`
	// Whether the delay settings describe before or after the delay action of an automation email.
	Direction *UpdateEmailAutomationsRequestDelayDirection `json:"direction,omitempty" url:"direction,omitempty"`
	// The type of delay for an automation email.
	Type *UpdateEmailAutomationsRequestDelayType `json:"type,omitempty" url:"type,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (u *UpdateEmailAutomationsRequestDelay) GetAction() UpdateEmailAutomationsRequestDelayAction {
	if u == nil {
		return ""
	}
	return u.Action
}

func (u *UpdateEmailAutomationsRequestDelay) GetAmount() *int {
	if u == nil {
		return nil
	}
	return u.Amount
}

func (u *UpdateEmailAutomationsRequestDelay) GetDirection() *UpdateEmailAutomationsRequestDelayDirection {
	if u == nil {
		return nil
	}
	return u.Direction
}

func (u *UpdateEmailAutomationsRequestDelay) GetType() *UpdateEmailAutomationsRequestDelayType {
	if u == nil {
		return nil
	}
	return u.Type
}

func (u *UpdateEmailAutomationsRequestDelay) GetExtraProperties() map[string]interface{} {
	if u == nil {
		return nil
	}
	return u.extraProperties
}

func (u *UpdateEmailAutomationsRequestDelay) require(field *big.Int) {
	next := new(big.Int)
	if u.explicitFields != nil {
		next.Set(u.explicitFields)
	}
	next.Or(next, field)
	u.explicitFields = next
}

// SetAction sets the Action field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateEmailAutomationsRequestDelay) SetAction(action UpdateEmailAutomationsRequestDelayAction) {
	u.Action = action
	u.require(updateEmailAutomationsRequestDelayFieldAction)
}

// SetAmount sets the Amount field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateEmailAutomationsRequestDelay) SetAmount(amount *int) {
	u.Amount = amount
	u.require(updateEmailAutomationsRequestDelayFieldAmount)
}

// SetDirection sets the Direction field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateEmailAutomationsRequestDelay) SetDirection(direction *UpdateEmailAutomationsRequestDelayDirection) {
	u.Direction = direction
	u.require(updateEmailAutomationsRequestDelayFieldDirection)
}

// SetType sets the Type field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateEmailAutomationsRequestDelay) SetType(type_ *UpdateEmailAutomationsRequestDelayType) {
	u.Type = type_
	u.require(updateEmailAutomationsRequestDelayFieldType)
}

func (u *UpdateEmailAutomationsRequestDelay) UnmarshalJSON(data []byte) error {
	type unmarshaler UpdateEmailAutomationsRequestDelay
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*u = UpdateEmailAutomationsRequestDelay(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *u)
	if err != nil {
		return err
	}
	u.extraProperties = extraProperties
	u.rawJSON = json.RawMessage(data)
	return nil
}

func (u *UpdateEmailAutomationsRequestDelay) MarshalJSON() ([]byte, error) {
	type embed UpdateEmailAutomationsRequestDelay
	var marshaler = struct {
		embed
	}{
		embed: embed(*u),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, u.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (u *UpdateEmailAutomationsRequestDelay) String() string {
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

// The action that triggers the delay of an automation emails.
type UpdateEmailAutomationsRequestDelayAction string

const (
	UpdateEmailAutomationsRequestDelayActionSignup               UpdateEmailAutomationsRequestDelayAction = "signup"
	UpdateEmailAutomationsRequestDelayActionEcommAbandonedBrowse UpdateEmailAutomationsRequestDelayAction = "ecomm_abandoned_browse"
	UpdateEmailAutomationsRequestDelayActionEcommAbandonedCart   UpdateEmailAutomationsRequestDelayAction = "ecomm_abandoned_cart"
)

func NewUpdateEmailAutomationsRequestDelayActionFromString(s string) (UpdateEmailAutomationsRequestDelayAction, error) {
	switch s {
	case "signup":
		return UpdateEmailAutomationsRequestDelayActionSignup, nil
	case "ecomm_abandoned_browse":
		return UpdateEmailAutomationsRequestDelayActionEcommAbandonedBrowse, nil
	case "ecomm_abandoned_cart":
		return UpdateEmailAutomationsRequestDelayActionEcommAbandonedCart, nil
	}
	var t UpdateEmailAutomationsRequestDelayAction
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (u UpdateEmailAutomationsRequestDelayAction) Ptr() *UpdateEmailAutomationsRequestDelayAction {
	return &u
}

// Whether the delay settings describe before or after the delay action of an automation email.
type UpdateEmailAutomationsRequestDelayDirection string

const (
	UpdateEmailAutomationsRequestDelayDirectionAfter UpdateEmailAutomationsRequestDelayDirection = "after"
)

func NewUpdateEmailAutomationsRequestDelayDirectionFromString(s string) (UpdateEmailAutomationsRequestDelayDirection, error) {
	switch s {
	case "after":
		return UpdateEmailAutomationsRequestDelayDirectionAfter, nil
	}
	var t UpdateEmailAutomationsRequestDelayDirection
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (u UpdateEmailAutomationsRequestDelayDirection) Ptr() *UpdateEmailAutomationsRequestDelayDirection {
	return &u
}

// The type of delay for an automation email.
type UpdateEmailAutomationsRequestDelayType string

const (
	UpdateEmailAutomationsRequestDelayTypeNow  UpdateEmailAutomationsRequestDelayType = "now"
	UpdateEmailAutomationsRequestDelayTypeDay  UpdateEmailAutomationsRequestDelayType = "day"
	UpdateEmailAutomationsRequestDelayTypeHour UpdateEmailAutomationsRequestDelayType = "hour"
	UpdateEmailAutomationsRequestDelayTypeWeek UpdateEmailAutomationsRequestDelayType = "week"
)

func NewUpdateEmailAutomationsRequestDelayTypeFromString(s string) (UpdateEmailAutomationsRequestDelayType, error) {
	switch s {
	case "now":
		return UpdateEmailAutomationsRequestDelayTypeNow, nil
	case "day":
		return UpdateEmailAutomationsRequestDelayTypeDay, nil
	case "hour":
		return UpdateEmailAutomationsRequestDelayTypeHour, nil
	case "week":
		return UpdateEmailAutomationsRequestDelayTypeWeek, nil
	}
	var t UpdateEmailAutomationsRequestDelayType
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (u UpdateEmailAutomationsRequestDelayType) Ptr() *UpdateEmailAutomationsRequestDelayType {
	return &u
}

var (
	updateEmailAutomationsRequestSettingsFieldFromName    = big.NewInt(1 << 0)
	updateEmailAutomationsRequestSettingsFieldPreviewText = big.NewInt(1 << 1)
	updateEmailAutomationsRequestSettingsFieldReplyTo     = big.NewInt(1 << 2)
	updateEmailAutomationsRequestSettingsFieldSubjectLine = big.NewInt(1 << 3)
	updateEmailAutomationsRequestSettingsFieldTitle       = big.NewInt(1 << 4)
)

// Settings for the campaign including the email subject, from name, and from email address.
type UpdateEmailAutomationsRequestSettings struct {
	// The 'from' name for the Automation (not an email address).
	FromName *string `json:"from_name,omitempty" url:"from_name,omitempty"`
	// The preview text for the campaign.
	PreviewText *string `json:"preview_text,omitempty" url:"preview_text,omitempty"`
	// The reply-to email address for the Automation.
	ReplyTo *string `json:"reply_to,omitempty" url:"reply_to,omitempty"`
	// The subject line for the campaign.
	SubjectLine *string `json:"subject_line,omitempty" url:"subject_line,omitempty"`
	// The title of the Automation.
	Title *string `json:"title,omitempty" url:"title,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (u *UpdateEmailAutomationsRequestSettings) GetFromName() *string {
	if u == nil {
		return nil
	}
	return u.FromName
}

func (u *UpdateEmailAutomationsRequestSettings) GetPreviewText() *string {
	if u == nil {
		return nil
	}
	return u.PreviewText
}

func (u *UpdateEmailAutomationsRequestSettings) GetReplyTo() *string {
	if u == nil {
		return nil
	}
	return u.ReplyTo
}

func (u *UpdateEmailAutomationsRequestSettings) GetSubjectLine() *string {
	if u == nil {
		return nil
	}
	return u.SubjectLine
}

func (u *UpdateEmailAutomationsRequestSettings) GetTitle() *string {
	if u == nil {
		return nil
	}
	return u.Title
}

func (u *UpdateEmailAutomationsRequestSettings) GetExtraProperties() map[string]interface{} {
	if u == nil {
		return nil
	}
	return u.extraProperties
}

func (u *UpdateEmailAutomationsRequestSettings) require(field *big.Int) {
	next := new(big.Int)
	if u.explicitFields != nil {
		next.Set(u.explicitFields)
	}
	next.Or(next, field)
	u.explicitFields = next
}

// SetFromName sets the FromName field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateEmailAutomationsRequestSettings) SetFromName(fromName *string) {
	u.FromName = fromName
	u.require(updateEmailAutomationsRequestSettingsFieldFromName)
}

// SetPreviewText sets the PreviewText field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateEmailAutomationsRequestSettings) SetPreviewText(previewText *string) {
	u.PreviewText = previewText
	u.require(updateEmailAutomationsRequestSettingsFieldPreviewText)
}

// SetReplyTo sets the ReplyTo field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateEmailAutomationsRequestSettings) SetReplyTo(replyTo *string) {
	u.ReplyTo = replyTo
	u.require(updateEmailAutomationsRequestSettingsFieldReplyTo)
}

// SetSubjectLine sets the SubjectLine field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateEmailAutomationsRequestSettings) SetSubjectLine(subjectLine *string) {
	u.SubjectLine = subjectLine
	u.require(updateEmailAutomationsRequestSettingsFieldSubjectLine)
}

// SetTitle sets the Title field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateEmailAutomationsRequestSettings) SetTitle(title *string) {
	u.Title = title
	u.require(updateEmailAutomationsRequestSettingsFieldTitle)
}

func (u *UpdateEmailAutomationsRequestSettings) UnmarshalJSON(data []byte) error {
	type unmarshaler UpdateEmailAutomationsRequestSettings
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*u = UpdateEmailAutomationsRequestSettings(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *u)
	if err != nil {
		return err
	}
	u.extraProperties = extraProperties
	u.rawJSON = json.RawMessage(data)
	return nil
}

func (u *UpdateEmailAutomationsRequestSettings) MarshalJSON() ([]byte, error) {
	type embed UpdateEmailAutomationsRequestSettings
	var marshaler = struct {
		embed
	}{
		embed: embed(*u),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, u.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (u *UpdateEmailAutomationsRequestSettings) String() string {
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
	updateEmailAutomationsRequestFieldWorkflowID      = big.NewInt(1 << 0)
	updateEmailAutomationsRequestFieldWorkflowEmailID = big.NewInt(1 << 1)
	updateEmailAutomationsRequestFieldDelay           = big.NewInt(1 << 2)
	updateEmailAutomationsRequestFieldSettings        = big.NewInt(1 << 3)
)

type UpdateEmailAutomationsRequest struct {
	// The unique id for the Automation workflow.
	WorkflowID string `json:"-" url:"-"`
	// The unique id for the Automation workflow email.
	WorkflowEmailID string `json:"-" url:"-"`
	// The delay settings for an automation email.
	Delay *UpdateEmailAutomationsRequestDelay `json:"delay,omitempty" url:"-"`
	// Settings for the campaign including the email subject, from name, and from email address.
	Settings *UpdateEmailAutomationsRequestSettings `json:"settings,omitempty" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (u *UpdateEmailAutomationsRequest) require(field *big.Int) {
	next := new(big.Int)
	if u.explicitFields != nil {
		next.Set(u.explicitFields)
	}
	next.Or(next, field)
	u.explicitFields = next
}

// SetWorkflowID sets the WorkflowID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateEmailAutomationsRequest) SetWorkflowID(workflowID string) {
	u.WorkflowID = workflowID
	u.require(updateEmailAutomationsRequestFieldWorkflowID)
}

// SetWorkflowEmailID sets the WorkflowEmailID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateEmailAutomationsRequest) SetWorkflowEmailID(workflowEmailID string) {
	u.WorkflowEmailID = workflowEmailID
	u.require(updateEmailAutomationsRequestFieldWorkflowEmailID)
}

// SetDelay sets the Delay field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateEmailAutomationsRequest) SetDelay(delay *UpdateEmailAutomationsRequestDelay) {
	u.Delay = delay
	u.require(updateEmailAutomationsRequestFieldDelay)
}

// SetSettings sets the Settings field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateEmailAutomationsRequest) SetSettings(settings *UpdateEmailAutomationsRequestSettings) {
	u.Settings = settings
	u.require(updateEmailAutomationsRequestFieldSettings)
}

func (u *UpdateEmailAutomationsRequest) UnmarshalJSON(data []byte) error {
	type unmarshaler UpdateEmailAutomationsRequest
	var body unmarshaler
	if err := json.Unmarshal(data, &body); err != nil {
		return err
	}
	*u = UpdateEmailAutomationsRequest(body)
	return nil
}

func (u *UpdateEmailAutomationsRequest) MarshalJSON() ([]byte, error) {
	type embed UpdateEmailAutomationsRequest
	var marshaler = struct {
		embed
	}{
		embed: embed(*u),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, u.explicitFields)
	return json.Marshal(explicitMarshaler)
}
