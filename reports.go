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
	getReportsRequestFieldCampaignID    = big.NewInt(1 << 0)
	getReportsRequestFieldFields        = big.NewInt(1 << 1)
	getReportsRequestFieldExcludeFields = big.NewInt(1 << 2)
)

type GetReportsRequest struct {
	// The unique id for the campaign.
	CampaignID string `json:"-" url:"-"`
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (g *GetReportsRequest) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetReportsRequest) SetCampaignID(campaignID string) {
	g.CampaignID = campaignID
	g.require(getReportsRequestFieldCampaignID)
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetReportsRequest) SetFields(fields []*string) {
	g.Fields = fields
	g.require(getReportsRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetReportsRequest) SetExcludeFields(excludeFields []*string) {
	g.ExcludeFields = excludeFields
	g.require(getReportsRequestFieldExcludeFields)
}

var (
	getAbuseReportReportsRequestFieldCampaignID    = big.NewInt(1 << 0)
	getAbuseReportReportsRequestFieldReportID      = big.NewInt(1 << 1)
	getAbuseReportReportsRequestFieldFields        = big.NewInt(1 << 2)
	getAbuseReportReportsRequestFieldExcludeFields = big.NewInt(1 << 3)
)

type GetAbuseReportReportsRequest struct {
	// The unique id for the campaign.
	CampaignID string `json:"-" url:"-"`
	// The id for the abuse report.
	ReportID string `json:"-" url:"-"`
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (g *GetAbuseReportReportsRequest) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetAbuseReportReportsRequest) SetCampaignID(campaignID string) {
	g.CampaignID = campaignID
	g.require(getAbuseReportReportsRequestFieldCampaignID)
}

// SetReportID sets the ReportID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetAbuseReportReportsRequest) SetReportID(reportID string) {
	g.ReportID = reportID
	g.require(getAbuseReportReportsRequestFieldReportID)
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetAbuseReportReportsRequest) SetFields(fields []*string) {
	g.Fields = fields
	g.require(getAbuseReportReportsRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetAbuseReportReportsRequest) SetExcludeFields(excludeFields []*string) {
	g.ExcludeFields = excludeFields
	g.require(getAbuseReportReportsRequestFieldExcludeFields)
}

var (
	getClickDetailReportsRequestFieldCampaignID    = big.NewInt(1 << 0)
	getClickDetailReportsRequestFieldLinkID        = big.NewInt(1 << 1)
	getClickDetailReportsRequestFieldFields        = big.NewInt(1 << 2)
	getClickDetailReportsRequestFieldExcludeFields = big.NewInt(1 << 3)
	getClickDetailReportsRequestFieldFilterBots    = big.NewInt(1 << 4)
)

type GetClickDetailReportsRequest struct {
	// The unique id for the campaign.
	CampaignID string `json:"-" url:"-"`
	// The id for the link.
	LinkID string `json:"-" url:"-"`
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`
	// When true, exclude automated bot clicks so the returned click counts reflect human clicks only, matching the in-app Recipient Activity view. Filtering changes a link's counts, but never removes a link from the response. Defaults to false (all clicks).
	FilterBots *bool `json:"-" url:"filter_bots,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (g *GetClickDetailReportsRequest) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetClickDetailReportsRequest) SetCampaignID(campaignID string) {
	g.CampaignID = campaignID
	g.require(getClickDetailReportsRequestFieldCampaignID)
}

// SetLinkID sets the LinkID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetClickDetailReportsRequest) SetLinkID(linkID string) {
	g.LinkID = linkID
	g.require(getClickDetailReportsRequestFieldLinkID)
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetClickDetailReportsRequest) SetFields(fields []*string) {
	g.Fields = fields
	g.require(getClickDetailReportsRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetClickDetailReportsRequest) SetExcludeFields(excludeFields []*string) {
	g.ExcludeFields = excludeFields
	g.require(getClickDetailReportsRequestFieldExcludeFields)
}

// SetFilterBots sets the FilterBots field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetClickDetailReportsRequest) SetFilterBots(filterBots *bool) {
	g.FilterBots = filterBots
	g.require(getClickDetailReportsRequestFieldFilterBots)
}

var (
	getClickDetailMemberReportsRequestFieldCampaignID     = big.NewInt(1 << 0)
	getClickDetailMemberReportsRequestFieldLinkID         = big.NewInt(1 << 1)
	getClickDetailMemberReportsRequestFieldSubscriberHash = big.NewInt(1 << 2)
	getClickDetailMemberReportsRequestFieldFields         = big.NewInt(1 << 3)
	getClickDetailMemberReportsRequestFieldExcludeFields  = big.NewInt(1 << 4)
)

type GetClickDetailMemberReportsRequest struct {
	// The unique id for the campaign.
	CampaignID string `json:"-" url:"-"`
	// The id for the link.
	LinkID string `json:"-" url:"-"`
	// The MD5 hash of the lowercase version of the list member's email address.
	SubscriberHash string `json:"-" url:"-"`
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (g *GetClickDetailMemberReportsRequest) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetClickDetailMemberReportsRequest) SetCampaignID(campaignID string) {
	g.CampaignID = campaignID
	g.require(getClickDetailMemberReportsRequestFieldCampaignID)
}

// SetLinkID sets the LinkID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetClickDetailMemberReportsRequest) SetLinkID(linkID string) {
	g.LinkID = linkID
	g.require(getClickDetailMemberReportsRequestFieldLinkID)
}

// SetSubscriberHash sets the SubscriberHash field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetClickDetailMemberReportsRequest) SetSubscriberHash(subscriberHash string) {
	g.SubscriberHash = subscriberHash
	g.require(getClickDetailMemberReportsRequestFieldSubscriberHash)
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetClickDetailMemberReportsRequest) SetFields(fields []*string) {
	g.Fields = fields
	g.require(getClickDetailMemberReportsRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetClickDetailMemberReportsRequest) SetExcludeFields(excludeFields []*string) {
	g.ExcludeFields = excludeFields
	g.require(getClickDetailMemberReportsRequestFieldExcludeFields)
}

var (
	getEmailActivityReportsRequestFieldCampaignID     = big.NewInt(1 << 0)
	getEmailActivityReportsRequestFieldSubscriberHash = big.NewInt(1 << 1)
	getEmailActivityReportsRequestFieldFields         = big.NewInt(1 << 2)
	getEmailActivityReportsRequestFieldExcludeFields  = big.NewInt(1 << 3)
	getEmailActivityReportsRequestFieldSince          = big.NewInt(1 << 4)
	getEmailActivityReportsRequestFieldFilterBots     = big.NewInt(1 << 5)
)

type GetEmailActivityReportsRequest struct {
	// The unique id for the campaign.
	CampaignID string `json:"-" url:"-"`
	// The MD5 hash of the lowercase version of the list member's email address.
	SubscriberHash string `json:"-" url:"-"`
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`
	// Restrict results to email activity events that occur after a specific time. Uses ISO 8601 time format: 2015-10-21T15:41:36+00:00.
	Since *string `json:"-" url:"since,omitempty"`
	// When true, exclude automated bot and Apple Mail Privacy Protection (MPP) proxy activity so the returned activity reflects human-only opens and clicks, matching the in-app Recipient Activity view. Filtering removes events from a member's activity, but never removes the member from the response. Defaults to false (all activity).
	FilterBots *bool `json:"-" url:"filter_bots,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (g *GetEmailActivityReportsRequest) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetEmailActivityReportsRequest) SetCampaignID(campaignID string) {
	g.CampaignID = campaignID
	g.require(getEmailActivityReportsRequestFieldCampaignID)
}

// SetSubscriberHash sets the SubscriberHash field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetEmailActivityReportsRequest) SetSubscriberHash(subscriberHash string) {
	g.SubscriberHash = subscriberHash
	g.require(getEmailActivityReportsRequestFieldSubscriberHash)
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetEmailActivityReportsRequest) SetFields(fields []*string) {
	g.Fields = fields
	g.require(getEmailActivityReportsRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetEmailActivityReportsRequest) SetExcludeFields(excludeFields []*string) {
	g.ExcludeFields = excludeFields
	g.require(getEmailActivityReportsRequestFieldExcludeFields)
}

// SetSince sets the Since field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetEmailActivityReportsRequest) SetSince(since *string) {
	g.Since = since
	g.require(getEmailActivityReportsRequestFieldSince)
}

// SetFilterBots sets the FilterBots field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetEmailActivityReportsRequest) SetFilterBots(filterBots *bool) {
	g.FilterBots = filterBots
	g.require(getEmailActivityReportsRequestFieldFilterBots)
}

var (
	getOpenDetailReportsRequestFieldCampaignID     = big.NewInt(1 << 0)
	getOpenDetailReportsRequestFieldSubscriberHash = big.NewInt(1 << 1)
	getOpenDetailReportsRequestFieldFields         = big.NewInt(1 << 2)
	getOpenDetailReportsRequestFieldExcludeFields  = big.NewInt(1 << 3)
	getOpenDetailReportsRequestFieldFilterBots     = big.NewInt(1 << 4)
)

type GetOpenDetailReportsRequest struct {
	// The unique id for the campaign.
	CampaignID string `json:"-" url:"-"`
	// The MD5 hash of the lowercase version of the list member's email address.
	SubscriberHash string `json:"-" url:"-"`
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`
	// When true, exclude automated (proxy/bot) opens so the returned open counts reflect human opens only, matching the in-app Recipient Activity view. A member whose opens are all automated is excluded from the human-only view. Defaults to false (all opens).
	FilterBots *bool `json:"-" url:"filter_bots,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (g *GetOpenDetailReportsRequest) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetOpenDetailReportsRequest) SetCampaignID(campaignID string) {
	g.CampaignID = campaignID
	g.require(getOpenDetailReportsRequestFieldCampaignID)
}

// SetSubscriberHash sets the SubscriberHash field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetOpenDetailReportsRequest) SetSubscriberHash(subscriberHash string) {
	g.SubscriberHash = subscriberHash
	g.require(getOpenDetailReportsRequestFieldSubscriberHash)
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetOpenDetailReportsRequest) SetFields(fields []*string) {
	g.Fields = fields
	g.require(getOpenDetailReportsRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetOpenDetailReportsRequest) SetExcludeFields(excludeFields []*string) {
	g.ExcludeFields = excludeFields
	g.require(getOpenDetailReportsRequestFieldExcludeFields)
}

// SetFilterBots sets the FilterBots field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetOpenDetailReportsRequest) SetFilterBots(filterBots *bool) {
	g.FilterBots = filterBots
	g.require(getOpenDetailReportsRequestFieldFilterBots)
}

var (
	getSentToReportsRequestFieldCampaignID     = big.NewInt(1 << 0)
	getSentToReportsRequestFieldSubscriberHash = big.NewInt(1 << 1)
	getSentToReportsRequestFieldFields         = big.NewInt(1 << 2)
	getSentToReportsRequestFieldExcludeFields  = big.NewInt(1 << 3)
)

type GetSentToReportsRequest struct {
	// The unique id for the campaign.
	CampaignID string `json:"-" url:"-"`
	// The MD5 hash of the lowercase version of the list member's email address.
	SubscriberHash string `json:"-" url:"-"`
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (g *GetSentToReportsRequest) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSentToReportsRequest) SetCampaignID(campaignID string) {
	g.CampaignID = campaignID
	g.require(getSentToReportsRequestFieldCampaignID)
}

// SetSubscriberHash sets the SubscriberHash field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSentToReportsRequest) SetSubscriberHash(subscriberHash string) {
	g.SubscriberHash = subscriberHash
	g.require(getSentToReportsRequestFieldSubscriberHash)
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSentToReportsRequest) SetFields(fields []*string) {
	g.Fields = fields
	g.require(getSentToReportsRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetSentToReportsRequest) SetExcludeFields(excludeFields []*string) {
	g.ExcludeFields = excludeFields
	g.require(getSentToReportsRequestFieldExcludeFields)
}

var (
	getUnsubscribedReportsRequestFieldCampaignID     = big.NewInt(1 << 0)
	getUnsubscribedReportsRequestFieldSubscriberHash = big.NewInt(1 << 1)
	getUnsubscribedReportsRequestFieldFields         = big.NewInt(1 << 2)
	getUnsubscribedReportsRequestFieldExcludeFields  = big.NewInt(1 << 3)
)

type GetUnsubscribedReportsRequest struct {
	// The unique id for the campaign.
	CampaignID string `json:"-" url:"-"`
	// The MD5 hash of the lowercase version of the list member's email address.
	SubscriberHash string `json:"-" url:"-"`
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (g *GetUnsubscribedReportsRequest) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetUnsubscribedReportsRequest) SetCampaignID(campaignID string) {
	g.CampaignID = campaignID
	g.require(getUnsubscribedReportsRequestFieldCampaignID)
}

// SetSubscriberHash sets the SubscriberHash field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetUnsubscribedReportsRequest) SetSubscriberHash(subscriberHash string) {
	g.SubscriberHash = subscriberHash
	g.require(getUnsubscribedReportsRequestFieldSubscriberHash)
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetUnsubscribedReportsRequest) SetFields(fields []*string) {
	g.Fields = fields
	g.require(getUnsubscribedReportsRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetUnsubscribedReportsRequest) SetExcludeFields(excludeFields []*string) {
	g.ExcludeFields = excludeFields
	g.require(getUnsubscribedReportsRequestFieldExcludeFields)
}

var (
	listReportsRequestFieldFields         = big.NewInt(1 << 0)
	listReportsRequestFieldExcludeFields  = big.NewInt(1 << 1)
	listReportsRequestFieldCount          = big.NewInt(1 << 2)
	listReportsRequestFieldOffset         = big.NewInt(1 << 3)
	listReportsRequestFieldType           = big.NewInt(1 << 4)
	listReportsRequestFieldBeforeSendTime = big.NewInt(1 << 5)
	listReportsRequestFieldSinceSendTime  = big.NewInt(1 << 6)
)

type ListReportsRequest struct {
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`
	// The number of records to return. Default value is 10. Maximum value is 1000
	Count *int `json:"-" url:"count,omitempty"`
	// Used for [pagination](https://mailchimp.com/developer/marketing/docs/methods-parameters/#pagination), this is the number of records from a collection to skip. Default value is 0.
	Offset *int `json:"-" url:"offset,omitempty"`
	// The campaign type.
	Type *ListReportsRequestType `json:"-" url:"type,omitempty"`
	// Restrict the response to campaigns sent before the set time. Uses ISO 8601 time format: 2015-10-21T15:41:36+00:00.
	BeforeSendTime *time.Time `json:"-" url:"before_send_time,omitempty"`
	// Restrict the response to campaigns sent after the set time. Uses ISO 8601 time format: 2015-10-21T15:41:36+00:00.
	SinceSendTime *time.Time `json:"-" url:"since_send_time,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (l *ListReportsRequest) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListReportsRequest) SetFields(fields []*string) {
	l.Fields = fields
	l.require(listReportsRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListReportsRequest) SetExcludeFields(excludeFields []*string) {
	l.ExcludeFields = excludeFields
	l.require(listReportsRequestFieldExcludeFields)
}

// SetCount sets the Count field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListReportsRequest) SetCount(count *int) {
	l.Count = count
	l.require(listReportsRequestFieldCount)
}

// SetOffset sets the Offset field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListReportsRequest) SetOffset(offset *int) {
	l.Offset = offset
	l.require(listReportsRequestFieldOffset)
}

// SetType sets the Type field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListReportsRequest) SetType(type_ *ListReportsRequestType) {
	l.Type = type_
	l.require(listReportsRequestFieldType)
}

// SetBeforeSendTime sets the BeforeSendTime field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListReportsRequest) SetBeforeSendTime(beforeSendTime *time.Time) {
	l.BeforeSendTime = beforeSendTime
	l.require(listReportsRequestFieldBeforeSendTime)
}

// SetSinceSendTime sets the SinceSendTime field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListReportsRequest) SetSinceSendTime(sinceSendTime *time.Time) {
	l.SinceSendTime = sinceSendTime
	l.require(listReportsRequestFieldSinceSendTime)
}

var (
	listAbuseReportsReportsRequestFieldCampaignID    = big.NewInt(1 << 0)
	listAbuseReportsReportsRequestFieldFields        = big.NewInt(1 << 1)
	listAbuseReportsReportsRequestFieldExcludeFields = big.NewInt(1 << 2)
)

type ListAbuseReportsReportsRequest struct {
	// The unique id for the campaign.
	CampaignID string `json:"-" url:"-"`
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (l *ListAbuseReportsReportsRequest) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListAbuseReportsReportsRequest) SetCampaignID(campaignID string) {
	l.CampaignID = campaignID
	l.require(listAbuseReportsReportsRequestFieldCampaignID)
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListAbuseReportsReportsRequest) SetFields(fields []*string) {
	l.Fields = fields
	l.require(listAbuseReportsReportsRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListAbuseReportsReportsRequest) SetExcludeFields(excludeFields []*string) {
	l.ExcludeFields = excludeFields
	l.require(listAbuseReportsReportsRequestFieldExcludeFields)
}

var (
	listAdviceReportsRequestFieldCampaignID    = big.NewInt(1 << 0)
	listAdviceReportsRequestFieldFields        = big.NewInt(1 << 1)
	listAdviceReportsRequestFieldExcludeFields = big.NewInt(1 << 2)
)

type ListAdviceReportsRequest struct {
	// The unique id for the campaign.
	CampaignID string `json:"-" url:"-"`
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (l *ListAdviceReportsRequest) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListAdviceReportsRequest) SetCampaignID(campaignID string) {
	l.CampaignID = campaignID
	l.require(listAdviceReportsRequestFieldCampaignID)
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListAdviceReportsRequest) SetFields(fields []*string) {
	l.Fields = fields
	l.require(listAdviceReportsRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListAdviceReportsRequest) SetExcludeFields(excludeFields []*string) {
	l.ExcludeFields = excludeFields
	l.require(listAdviceReportsRequestFieldExcludeFields)
}

var (
	listClickDetailMembersReportsRequestFieldCampaignID    = big.NewInt(1 << 0)
	listClickDetailMembersReportsRequestFieldLinkID        = big.NewInt(1 << 1)
	listClickDetailMembersReportsRequestFieldFields        = big.NewInt(1 << 2)
	listClickDetailMembersReportsRequestFieldExcludeFields = big.NewInt(1 << 3)
	listClickDetailMembersReportsRequestFieldCount         = big.NewInt(1 << 4)
	listClickDetailMembersReportsRequestFieldOffset        = big.NewInt(1 << 5)
)

type ListClickDetailMembersReportsRequest struct {
	// The unique id for the campaign.
	CampaignID string `json:"-" url:"-"`
	// The id for the link.
	LinkID string `json:"-" url:"-"`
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

func (l *ListClickDetailMembersReportsRequest) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListClickDetailMembersReportsRequest) SetCampaignID(campaignID string) {
	l.CampaignID = campaignID
	l.require(listClickDetailMembersReportsRequestFieldCampaignID)
}

// SetLinkID sets the LinkID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListClickDetailMembersReportsRequest) SetLinkID(linkID string) {
	l.LinkID = linkID
	l.require(listClickDetailMembersReportsRequestFieldLinkID)
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListClickDetailMembersReportsRequest) SetFields(fields []*string) {
	l.Fields = fields
	l.require(listClickDetailMembersReportsRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListClickDetailMembersReportsRequest) SetExcludeFields(excludeFields []*string) {
	l.ExcludeFields = excludeFields
	l.require(listClickDetailMembersReportsRequestFieldExcludeFields)
}

// SetCount sets the Count field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListClickDetailMembersReportsRequest) SetCount(count *int) {
	l.Count = count
	l.require(listClickDetailMembersReportsRequestFieldCount)
}

// SetOffset sets the Offset field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListClickDetailMembersReportsRequest) SetOffset(offset *int) {
	l.Offset = offset
	l.require(listClickDetailMembersReportsRequestFieldOffset)
}

var (
	listClickDetailsReportsRequestFieldCampaignID    = big.NewInt(1 << 0)
	listClickDetailsReportsRequestFieldFields        = big.NewInt(1 << 1)
	listClickDetailsReportsRequestFieldExcludeFields = big.NewInt(1 << 2)
	listClickDetailsReportsRequestFieldCount         = big.NewInt(1 << 3)
	listClickDetailsReportsRequestFieldOffset        = big.NewInt(1 << 4)
	listClickDetailsReportsRequestFieldSortField     = big.NewInt(1 << 5)
	listClickDetailsReportsRequestFieldSortDir       = big.NewInt(1 << 6)
	listClickDetailsReportsRequestFieldFilterBots    = big.NewInt(1 << 7)
)

type ListClickDetailsReportsRequest struct {
	// The unique id for the campaign.
	CampaignID string `json:"-" url:"-"`
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`
	// The number of records to return. Default value is 10. Maximum value is 1000
	Count *int `json:"-" url:"count,omitempty"`
	// Used for [pagination](https://mailchimp.com/developer/marketing/docs/methods-parameters/#pagination), this is the number of records from a collection to skip. Default value is 0.
	Offset *int `json:"-" url:"offset,omitempty"`
	// Returns click reports sorted by the specified field.
	SortField *ListClickDetailsReportsRequestSortField `json:"-" url:"sort_field,omitempty"`
	// Determines the order direction for sorted results.
	SortDir *ListClickDetailsReportsRequestSortDir `json:"-" url:"sort_dir,omitempty"`
	// When true, exclude automated bot clicks so the returned click counts reflect human clicks only, matching the in-app Recipient Activity view. Filtering changes a link's counts, but never removes a link from the response. Defaults to false (all clicks).
	FilterBots *bool `json:"-" url:"filter_bots,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (l *ListClickDetailsReportsRequest) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListClickDetailsReportsRequest) SetCampaignID(campaignID string) {
	l.CampaignID = campaignID
	l.require(listClickDetailsReportsRequestFieldCampaignID)
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListClickDetailsReportsRequest) SetFields(fields []*string) {
	l.Fields = fields
	l.require(listClickDetailsReportsRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListClickDetailsReportsRequest) SetExcludeFields(excludeFields []*string) {
	l.ExcludeFields = excludeFields
	l.require(listClickDetailsReportsRequestFieldExcludeFields)
}

// SetCount sets the Count field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListClickDetailsReportsRequest) SetCount(count *int) {
	l.Count = count
	l.require(listClickDetailsReportsRequestFieldCount)
}

// SetOffset sets the Offset field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListClickDetailsReportsRequest) SetOffset(offset *int) {
	l.Offset = offset
	l.require(listClickDetailsReportsRequestFieldOffset)
}

// SetSortField sets the SortField field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListClickDetailsReportsRequest) SetSortField(sortField *ListClickDetailsReportsRequestSortField) {
	l.SortField = sortField
	l.require(listClickDetailsReportsRequestFieldSortField)
}

// SetSortDir sets the SortDir field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListClickDetailsReportsRequest) SetSortDir(sortDir *ListClickDetailsReportsRequestSortDir) {
	l.SortDir = sortDir
	l.require(listClickDetailsReportsRequestFieldSortDir)
}

// SetFilterBots sets the FilterBots field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListClickDetailsReportsRequest) SetFilterBots(filterBots *bool) {
	l.FilterBots = filterBots
	l.require(listClickDetailsReportsRequestFieldFilterBots)
}

var (
	listDomainPerformanceReportsRequestFieldCampaignID    = big.NewInt(1 << 0)
	listDomainPerformanceReportsRequestFieldFields        = big.NewInt(1 << 1)
	listDomainPerformanceReportsRequestFieldExcludeFields = big.NewInt(1 << 2)
)

type ListDomainPerformanceReportsRequest struct {
	// The unique id for the campaign.
	CampaignID string `json:"-" url:"-"`
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (l *ListDomainPerformanceReportsRequest) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListDomainPerformanceReportsRequest) SetCampaignID(campaignID string) {
	l.CampaignID = campaignID
	l.require(listDomainPerformanceReportsRequestFieldCampaignID)
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListDomainPerformanceReportsRequest) SetFields(fields []*string) {
	l.Fields = fields
	l.require(listDomainPerformanceReportsRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListDomainPerformanceReportsRequest) SetExcludeFields(excludeFields []*string) {
	l.ExcludeFields = excludeFields
	l.require(listDomainPerformanceReportsRequestFieldExcludeFields)
}

var (
	listEcommerceProductActivityReportsRequestFieldCampaignID    = big.NewInt(1 << 0)
	listEcommerceProductActivityReportsRequestFieldFields        = big.NewInt(1 << 1)
	listEcommerceProductActivityReportsRequestFieldExcludeFields = big.NewInt(1 << 2)
	listEcommerceProductActivityReportsRequestFieldCount         = big.NewInt(1 << 3)
	listEcommerceProductActivityReportsRequestFieldOffset        = big.NewInt(1 << 4)
	listEcommerceProductActivityReportsRequestFieldSortField     = big.NewInt(1 << 5)
)

type ListEcommerceProductActivityReportsRequest struct {
	// The unique id for the campaign.
	CampaignID string `json:"-" url:"-"`
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`
	// The number of records to return. Default value is 10. Maximum value is 1000
	Count *int `json:"-" url:"count,omitempty"`
	// Used for [pagination](https://mailchimp.com/developer/marketing/docs/methods-parameters/#pagination), this is the number of records from a collection to skip. Default value is 0.
	Offset *int `json:"-" url:"offset,omitempty"`
	// Returns files sorted by the specified field.
	SortField *ListEcommerceProductActivityReportsRequestSortField `json:"-" url:"sort_field,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (l *ListEcommerceProductActivityReportsRequest) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEcommerceProductActivityReportsRequest) SetCampaignID(campaignID string) {
	l.CampaignID = campaignID
	l.require(listEcommerceProductActivityReportsRequestFieldCampaignID)
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEcommerceProductActivityReportsRequest) SetFields(fields []*string) {
	l.Fields = fields
	l.require(listEcommerceProductActivityReportsRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEcommerceProductActivityReportsRequest) SetExcludeFields(excludeFields []*string) {
	l.ExcludeFields = excludeFields
	l.require(listEcommerceProductActivityReportsRequestFieldExcludeFields)
}

// SetCount sets the Count field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEcommerceProductActivityReportsRequest) SetCount(count *int) {
	l.Count = count
	l.require(listEcommerceProductActivityReportsRequestFieldCount)
}

// SetOffset sets the Offset field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEcommerceProductActivityReportsRequest) SetOffset(offset *int) {
	l.Offset = offset
	l.require(listEcommerceProductActivityReportsRequestFieldOffset)
}

// SetSortField sets the SortField field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEcommerceProductActivityReportsRequest) SetSortField(sortField *ListEcommerceProductActivityReportsRequestSortField) {
	l.SortField = sortField
	l.require(listEcommerceProductActivityReportsRequestFieldSortField)
}

var (
	listEepurlReportsRequestFieldCampaignID    = big.NewInt(1 << 0)
	listEepurlReportsRequestFieldFields        = big.NewInt(1 << 1)
	listEepurlReportsRequestFieldExcludeFields = big.NewInt(1 << 2)
)

type ListEepurlReportsRequest struct {
	// The unique id for the campaign.
	CampaignID string `json:"-" url:"-"`
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (l *ListEepurlReportsRequest) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEepurlReportsRequest) SetCampaignID(campaignID string) {
	l.CampaignID = campaignID
	l.require(listEepurlReportsRequestFieldCampaignID)
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEepurlReportsRequest) SetFields(fields []*string) {
	l.Fields = fields
	l.require(listEepurlReportsRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEepurlReportsRequest) SetExcludeFields(excludeFields []*string) {
	l.ExcludeFields = excludeFields
	l.require(listEepurlReportsRequestFieldExcludeFields)
}

var (
	listEmailActivityReportsRequestFieldCampaignID    = big.NewInt(1 << 0)
	listEmailActivityReportsRequestFieldFields        = big.NewInt(1 << 1)
	listEmailActivityReportsRequestFieldExcludeFields = big.NewInt(1 << 2)
	listEmailActivityReportsRequestFieldCount         = big.NewInt(1 << 3)
	listEmailActivityReportsRequestFieldOffset        = big.NewInt(1 << 4)
	listEmailActivityReportsRequestFieldSince         = big.NewInt(1 << 5)
	listEmailActivityReportsRequestFieldFilterBots    = big.NewInt(1 << 6)
)

type ListEmailActivityReportsRequest struct {
	// The unique id for the campaign.
	CampaignID string `json:"-" url:"-"`
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`
	// The number of records to return. Default value is 10. Maximum value is 1000
	Count *int `json:"-" url:"count,omitempty"`
	// Used for [pagination](https://mailchimp.com/developer/marketing/docs/methods-parameters/#pagination), this is the number of records from a collection to skip. Default value is 0.
	Offset *int `json:"-" url:"offset,omitempty"`
	// Restrict results to email activity events that occur after a specific time. Uses ISO 8601 time format: 2015-10-21T15:41:36+00:00.
	Since *string `json:"-" url:"since,omitempty"`
	// When true, exclude automated bot and Apple Mail Privacy Protection (MPP) proxy activity so the returned activity reflects human-only opens and clicks, matching the in-app Recipient Activity view. Filtering removes events from a member's activity, but never removes the member from the response. Defaults to false (all activity).
	FilterBots *bool `json:"-" url:"filter_bots,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (l *ListEmailActivityReportsRequest) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEmailActivityReportsRequest) SetCampaignID(campaignID string) {
	l.CampaignID = campaignID
	l.require(listEmailActivityReportsRequestFieldCampaignID)
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEmailActivityReportsRequest) SetFields(fields []*string) {
	l.Fields = fields
	l.require(listEmailActivityReportsRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEmailActivityReportsRequest) SetExcludeFields(excludeFields []*string) {
	l.ExcludeFields = excludeFields
	l.require(listEmailActivityReportsRequestFieldExcludeFields)
}

// SetCount sets the Count field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEmailActivityReportsRequest) SetCount(count *int) {
	l.Count = count
	l.require(listEmailActivityReportsRequestFieldCount)
}

// SetOffset sets the Offset field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEmailActivityReportsRequest) SetOffset(offset *int) {
	l.Offset = offset
	l.require(listEmailActivityReportsRequestFieldOffset)
}

// SetSince sets the Since field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEmailActivityReportsRequest) SetSince(since *string) {
	l.Since = since
	l.require(listEmailActivityReportsRequestFieldSince)
}

// SetFilterBots sets the FilterBots field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEmailActivityReportsRequest) SetFilterBots(filterBots *bool) {
	l.FilterBots = filterBots
	l.require(listEmailActivityReportsRequestFieldFilterBots)
}

var (
	listLocationsReportsRequestFieldCampaignID    = big.NewInt(1 << 0)
	listLocationsReportsRequestFieldFields        = big.NewInt(1 << 1)
	listLocationsReportsRequestFieldExcludeFields = big.NewInt(1 << 2)
	listLocationsReportsRequestFieldCount         = big.NewInt(1 << 3)
	listLocationsReportsRequestFieldOffset        = big.NewInt(1 << 4)
)

type ListLocationsReportsRequest struct {
	// The unique id for the campaign.
	CampaignID string `json:"-" url:"-"`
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

func (l *ListLocationsReportsRequest) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListLocationsReportsRequest) SetCampaignID(campaignID string) {
	l.CampaignID = campaignID
	l.require(listLocationsReportsRequestFieldCampaignID)
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListLocationsReportsRequest) SetFields(fields []*string) {
	l.Fields = fields
	l.require(listLocationsReportsRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListLocationsReportsRequest) SetExcludeFields(excludeFields []*string) {
	l.ExcludeFields = excludeFields
	l.require(listLocationsReportsRequestFieldExcludeFields)
}

// SetCount sets the Count field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListLocationsReportsRequest) SetCount(count *int) {
	l.Count = count
	l.require(listLocationsReportsRequestFieldCount)
}

// SetOffset sets the Offset field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListLocationsReportsRequest) SetOffset(offset *int) {
	l.Offset = offset
	l.require(listLocationsReportsRequestFieldOffset)
}

var (
	listOpenDetailsReportsRequestFieldCampaignID    = big.NewInt(1 << 0)
	listOpenDetailsReportsRequestFieldFields        = big.NewInt(1 << 1)
	listOpenDetailsReportsRequestFieldExcludeFields = big.NewInt(1 << 2)
	listOpenDetailsReportsRequestFieldCount         = big.NewInt(1 << 3)
	listOpenDetailsReportsRequestFieldOffset        = big.NewInt(1 << 4)
	listOpenDetailsReportsRequestFieldSince         = big.NewInt(1 << 5)
	listOpenDetailsReportsRequestFieldSortField     = big.NewInt(1 << 6)
	listOpenDetailsReportsRequestFieldSortDir       = big.NewInt(1 << 7)
	listOpenDetailsReportsRequestFieldFilterBots    = big.NewInt(1 << 8)
)

type ListOpenDetailsReportsRequest struct {
	// The unique id for the campaign.
	CampaignID string `json:"-" url:"-"`
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`
	// The number of records to return. Default value is 10. Maximum value is 1000
	Count *int `json:"-" url:"count,omitempty"`
	// Used for [pagination](https://mailchimp.com/developer/marketing/docs/methods-parameters/#pagination), this is the number of records from a collection to skip. Default value is 0.
	Offset *int `json:"-" url:"offset,omitempty"`
	// Restrict results to campaign open events that occur after a specific time. Uses ISO 8601 time format: 2015-10-21T15:41:36+00:00.
	Since *string `json:"-" url:"since,omitempty"`
	// Returns open reports sorted by the specified field.
	SortField *ListOpenDetailsReportsRequestSortField `json:"-" url:"sort_field,omitempty"`
	// Determines the order direction for sorted results.
	SortDir *ListOpenDetailsReportsRequestSortDir `json:"-" url:"sort_dir,omitempty"`
	// When true, exclude automated (proxy/bot) opens so the returned open counts reflect human opens only, matching the in-app Recipient Activity view. A member whose opens are all automated is excluded from the human-only view. Defaults to false (all opens).
	FilterBots *bool `json:"-" url:"filter_bots,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (l *ListOpenDetailsReportsRequest) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListOpenDetailsReportsRequest) SetCampaignID(campaignID string) {
	l.CampaignID = campaignID
	l.require(listOpenDetailsReportsRequestFieldCampaignID)
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListOpenDetailsReportsRequest) SetFields(fields []*string) {
	l.Fields = fields
	l.require(listOpenDetailsReportsRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListOpenDetailsReportsRequest) SetExcludeFields(excludeFields []*string) {
	l.ExcludeFields = excludeFields
	l.require(listOpenDetailsReportsRequestFieldExcludeFields)
}

// SetCount sets the Count field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListOpenDetailsReportsRequest) SetCount(count *int) {
	l.Count = count
	l.require(listOpenDetailsReportsRequestFieldCount)
}

// SetOffset sets the Offset field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListOpenDetailsReportsRequest) SetOffset(offset *int) {
	l.Offset = offset
	l.require(listOpenDetailsReportsRequestFieldOffset)
}

// SetSince sets the Since field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListOpenDetailsReportsRequest) SetSince(since *string) {
	l.Since = since
	l.require(listOpenDetailsReportsRequestFieldSince)
}

// SetSortField sets the SortField field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListOpenDetailsReportsRequest) SetSortField(sortField *ListOpenDetailsReportsRequestSortField) {
	l.SortField = sortField
	l.require(listOpenDetailsReportsRequestFieldSortField)
}

// SetSortDir sets the SortDir field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListOpenDetailsReportsRequest) SetSortDir(sortDir *ListOpenDetailsReportsRequestSortDir) {
	l.SortDir = sortDir
	l.require(listOpenDetailsReportsRequestFieldSortDir)
}

// SetFilterBots sets the FilterBots field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListOpenDetailsReportsRequest) SetFilterBots(filterBots *bool) {
	l.FilterBots = filterBots
	l.require(listOpenDetailsReportsRequestFieldFilterBots)
}

var (
	listSentToReportsRequestFieldCampaignID    = big.NewInt(1 << 0)
	listSentToReportsRequestFieldFields        = big.NewInt(1 << 1)
	listSentToReportsRequestFieldExcludeFields = big.NewInt(1 << 2)
	listSentToReportsRequestFieldCount         = big.NewInt(1 << 3)
	listSentToReportsRequestFieldOffset        = big.NewInt(1 << 4)
)

type ListSentToReportsRequest struct {
	// The unique id for the campaign.
	CampaignID string `json:"-" url:"-"`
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

func (l *ListSentToReportsRequest) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListSentToReportsRequest) SetCampaignID(campaignID string) {
	l.CampaignID = campaignID
	l.require(listSentToReportsRequestFieldCampaignID)
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListSentToReportsRequest) SetFields(fields []*string) {
	l.Fields = fields
	l.require(listSentToReportsRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListSentToReportsRequest) SetExcludeFields(excludeFields []*string) {
	l.ExcludeFields = excludeFields
	l.require(listSentToReportsRequestFieldExcludeFields)
}

// SetCount sets the Count field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListSentToReportsRequest) SetCount(count *int) {
	l.Count = count
	l.require(listSentToReportsRequestFieldCount)
}

// SetOffset sets the Offset field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListSentToReportsRequest) SetOffset(offset *int) {
	l.Offset = offset
	l.require(listSentToReportsRequestFieldOffset)
}

var (
	listSubReportsReportsRequestFieldCampaignID    = big.NewInt(1 << 0)
	listSubReportsReportsRequestFieldFields        = big.NewInt(1 << 1)
	listSubReportsReportsRequestFieldExcludeFields = big.NewInt(1 << 2)
)

type ListSubReportsReportsRequest struct {
	// The unique id for the campaign.
	CampaignID string `json:"-" url:"-"`
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (l *ListSubReportsReportsRequest) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListSubReportsReportsRequest) SetCampaignID(campaignID string) {
	l.CampaignID = campaignID
	l.require(listSubReportsReportsRequestFieldCampaignID)
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListSubReportsReportsRequest) SetFields(fields []*string) {
	l.Fields = fields
	l.require(listSubReportsReportsRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListSubReportsReportsRequest) SetExcludeFields(excludeFields []*string) {
	l.ExcludeFields = excludeFields
	l.require(listSubReportsReportsRequestFieldExcludeFields)
}

var (
	listUnsubscribedReportsRequestFieldCampaignID    = big.NewInt(1 << 0)
	listUnsubscribedReportsRequestFieldFields        = big.NewInt(1 << 1)
	listUnsubscribedReportsRequestFieldExcludeFields = big.NewInt(1 << 2)
	listUnsubscribedReportsRequestFieldCount         = big.NewInt(1 << 3)
	listUnsubscribedReportsRequestFieldOffset        = big.NewInt(1 << 4)
)

type ListUnsubscribedReportsRequest struct {
	// The unique id for the campaign.
	CampaignID string `json:"-" url:"-"`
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

func (l *ListUnsubscribedReportsRequest) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListUnsubscribedReportsRequest) SetCampaignID(campaignID string) {
	l.CampaignID = campaignID
	l.require(listUnsubscribedReportsRequestFieldCampaignID)
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListUnsubscribedReportsRequest) SetFields(fields []*string) {
	l.Fields = fields
	l.require(listUnsubscribedReportsRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListUnsubscribedReportsRequest) SetExcludeFields(excludeFields []*string) {
	l.ExcludeFields = excludeFields
	l.require(listUnsubscribedReportsRequestFieldExcludeFields)
}

// SetCount sets the Count field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListUnsubscribedReportsRequest) SetCount(count *int) {
	l.Count = count
	l.require(listUnsubscribedReportsRequestFieldCount)
}

// SetOffset sets the Offset field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListUnsubscribedReportsRequest) SetOffset(offset *int) {
	l.Offset = offset
	l.require(listUnsubscribedReportsRequestFieldOffset)
}

var (
	abuseComplaintFieldLinks        = big.NewInt(1 << 0)
	abuseComplaintFieldCampaignID   = big.NewInt(1 << 1)
	abuseComplaintFieldDate         = big.NewInt(1 << 2)
	abuseComplaintFieldEmailAddress = big.NewInt(1 << 3)
	abuseComplaintFieldEmailID      = big.NewInt(1 << 4)
	abuseComplaintFieldID           = big.NewInt(1 << 5)
	abuseComplaintFieldListID       = big.NewInt(1 << 6)
	abuseComplaintFieldListIsActive = big.NewInt(1 << 7)
	abuseComplaintFieldMergeFields  = big.NewInt(1 << 8)
	abuseComplaintFieldVip          = big.NewInt(1 << 9)
)

// Details of abuse complaints for a specific list. An abuse complaint occurs when your recipient clicks to 'report spam' in their email program.
type AbuseComplaint struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*AbuseComplaintLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// The campaign id for the abuse report
	CampaignID *string `json:"campaign_id,omitempty" url:"campaign_id,omitempty"`
	// Date for the abuse report
	Date *time.Time `json:"date,omitempty" url:"date,omitempty"`
	// Email address for a subscriber.
	EmailAddress *string `json:"email_address,omitempty" url:"email_address,omitempty"`
	// The MD5 hash of the lowercase version of the list member's email address.
	EmailID *string `json:"email_id,omitempty" url:"email_id,omitempty"`
	// The id for the abuse report
	ID *int `json:"id,omitempty" url:"id,omitempty"`
	// The unique id of the list for the abuse report.
	ListID *string `json:"list_id,omitempty" url:"list_id,omitempty"`
	// The status of the list used, namely if it's deleted or disabled.
	ListIsActive *bool `json:"list_is_active,omitempty" url:"list_is_active,omitempty"`
	// A dictionary of merge fields where the keys are the merge tags. See the [Merge Fields documentation](https://mailchimp.com/developer/marketing/docs/merge-fields/#structure) for more about the structure.
	MergeFields map[string]*AbuseComplaintMergeFieldsValue `json:"merge_fields,omitempty" url:"merge_fields,omitempty"`
	// [VIP status](https://mailchimp.com/help/designate-and-send-to-vip-contacts/) for subscriber.
	Vip *bool `json:"vip,omitempty" url:"vip,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (a *AbuseComplaint) GetLinks() []*AbuseComplaintLinksItem {
	if a == nil {
		return nil
	}
	return a.Links
}

func (a *AbuseComplaint) GetCampaignID() *string {
	if a == nil {
		return nil
	}
	return a.CampaignID
}

func (a *AbuseComplaint) GetDate() *time.Time {
	if a == nil {
		return nil
	}
	return a.Date
}

func (a *AbuseComplaint) GetEmailAddress() *string {
	if a == nil {
		return nil
	}
	return a.EmailAddress
}

func (a *AbuseComplaint) GetEmailID() *string {
	if a == nil {
		return nil
	}
	return a.EmailID
}

func (a *AbuseComplaint) GetID() *int {
	if a == nil {
		return nil
	}
	return a.ID
}

func (a *AbuseComplaint) GetListID() *string {
	if a == nil {
		return nil
	}
	return a.ListID
}

func (a *AbuseComplaint) GetListIsActive() *bool {
	if a == nil {
		return nil
	}
	return a.ListIsActive
}

func (a *AbuseComplaint) GetMergeFields() map[string]*AbuseComplaintMergeFieldsValue {
	if a == nil {
		return nil
	}
	return a.MergeFields
}

func (a *AbuseComplaint) GetVip() *bool {
	if a == nil {
		return nil
	}
	return a.Vip
}

func (a *AbuseComplaint) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a *AbuseComplaint) require(field *big.Int) {
	next := new(big.Int)
	if a.explicitFields != nil {
		next.Set(a.explicitFields)
	}
	next.Or(next, field)
	a.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AbuseComplaint) SetLinks(links []*AbuseComplaintLinksItem) {
	a.Links = links
	a.require(abuseComplaintFieldLinks)
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AbuseComplaint) SetCampaignID(campaignID *string) {
	a.CampaignID = campaignID
	a.require(abuseComplaintFieldCampaignID)
}

// SetDate sets the Date field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AbuseComplaint) SetDate(date *time.Time) {
	a.Date = date
	a.require(abuseComplaintFieldDate)
}

// SetEmailAddress sets the EmailAddress field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AbuseComplaint) SetEmailAddress(emailAddress *string) {
	a.EmailAddress = emailAddress
	a.require(abuseComplaintFieldEmailAddress)
}

// SetEmailID sets the EmailID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AbuseComplaint) SetEmailID(emailID *string) {
	a.EmailID = emailID
	a.require(abuseComplaintFieldEmailID)
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AbuseComplaint) SetID(id *int) {
	a.ID = id
	a.require(abuseComplaintFieldID)
}

// SetListID sets the ListID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AbuseComplaint) SetListID(listID *string) {
	a.ListID = listID
	a.require(abuseComplaintFieldListID)
}

// SetListIsActive sets the ListIsActive field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AbuseComplaint) SetListIsActive(listIsActive *bool) {
	a.ListIsActive = listIsActive
	a.require(abuseComplaintFieldListIsActive)
}

// SetMergeFields sets the MergeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AbuseComplaint) SetMergeFields(mergeFields map[string]*AbuseComplaintMergeFieldsValue) {
	a.MergeFields = mergeFields
	a.require(abuseComplaintFieldMergeFields)
}

// SetVip sets the Vip field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AbuseComplaint) SetVip(vip *bool) {
	a.Vip = vip
	a.require(abuseComplaintFieldVip)
}

func (a *AbuseComplaint) UnmarshalJSON(data []byte) error {
	type embed AbuseComplaint
	var unmarshaler = struct {
		embed
		Date *internal.DateTime `json:"date,omitempty"`
	}{
		embed: embed(*a),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*a = AbuseComplaint(unmarshaler.embed)
	a.Date = unmarshaler.Date.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	a.rawJSON = json.RawMessage(data)
	return nil
}

func (a *AbuseComplaint) MarshalJSON() ([]byte, error) {
	type embed AbuseComplaint
	var marshaler = struct {
		embed
		Date *internal.DateTime `json:"date,omitempty"`
	}{
		embed: embed(*a),
		Date:  internal.NewOptionalDateTime(a.Date),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, a.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (a *AbuseComplaint) String() string {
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
	abuseComplaintLinksItemFieldHref         = big.NewInt(1 << 0)
	abuseComplaintLinksItemFieldMethod       = big.NewInt(1 << 1)
	abuseComplaintLinksItemFieldRel          = big.NewInt(1 << 2)
	abuseComplaintLinksItemFieldSchema       = big.NewInt(1 << 3)
	abuseComplaintLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type AbuseComplaintLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *AbuseComplaintLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (a *AbuseComplaintLinksItem) GetHref() *string {
	if a == nil {
		return nil
	}
	return a.Href
}

func (a *AbuseComplaintLinksItem) GetMethod() *AbuseComplaintLinksItemMethod {
	if a == nil {
		return nil
	}
	return a.Method
}

func (a *AbuseComplaintLinksItem) GetRel() *string {
	if a == nil {
		return nil
	}
	return a.Rel
}

func (a *AbuseComplaintLinksItem) GetSchema() *string {
	if a == nil {
		return nil
	}
	return a.Schema
}

func (a *AbuseComplaintLinksItem) GetTargetSchema() *string {
	if a == nil {
		return nil
	}
	return a.TargetSchema
}

func (a *AbuseComplaintLinksItem) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a *AbuseComplaintLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if a.explicitFields != nil {
		next.Set(a.explicitFields)
	}
	next.Or(next, field)
	a.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AbuseComplaintLinksItem) SetHref(href *string) {
	a.Href = href
	a.require(abuseComplaintLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AbuseComplaintLinksItem) SetMethod(method *AbuseComplaintLinksItemMethod) {
	a.Method = method
	a.require(abuseComplaintLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AbuseComplaintLinksItem) SetRel(rel *string) {
	a.Rel = rel
	a.require(abuseComplaintLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AbuseComplaintLinksItem) SetSchema(schema *string) {
	a.Schema = schema
	a.require(abuseComplaintLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AbuseComplaintLinksItem) SetTargetSchema(targetSchema *string) {
	a.TargetSchema = targetSchema
	a.require(abuseComplaintLinksItemFieldTargetSchema)
}

func (a *AbuseComplaintLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler AbuseComplaintLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*a = AbuseComplaintLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	a.rawJSON = json.RawMessage(data)
	return nil
}

func (a *AbuseComplaintLinksItem) MarshalJSON() ([]byte, error) {
	type embed AbuseComplaintLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, a.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (a *AbuseComplaintLinksItem) String() string {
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
type AbuseComplaintLinksItemMethod string

const (
	AbuseComplaintLinksItemMethodGet     AbuseComplaintLinksItemMethod = "GET"
	AbuseComplaintLinksItemMethodPost    AbuseComplaintLinksItemMethod = "POST"
	AbuseComplaintLinksItemMethodPut     AbuseComplaintLinksItemMethod = "PUT"
	AbuseComplaintLinksItemMethodPatch   AbuseComplaintLinksItemMethod = "PATCH"
	AbuseComplaintLinksItemMethodDelete  AbuseComplaintLinksItemMethod = "DELETE"
	AbuseComplaintLinksItemMethodOptions AbuseComplaintLinksItemMethod = "OPTIONS"
	AbuseComplaintLinksItemMethodHead    AbuseComplaintLinksItemMethod = "HEAD"
)

func NewAbuseComplaintLinksItemMethodFromString(s string) (AbuseComplaintLinksItemMethod, error) {
	switch s {
	case "GET":
		return AbuseComplaintLinksItemMethodGet, nil
	case "POST":
		return AbuseComplaintLinksItemMethodPost, nil
	case "PUT":
		return AbuseComplaintLinksItemMethodPut, nil
	case "PATCH":
		return AbuseComplaintLinksItemMethodPatch, nil
	case "DELETE":
		return AbuseComplaintLinksItemMethodDelete, nil
	case "OPTIONS":
		return AbuseComplaintLinksItemMethodOptions, nil
	case "HEAD":
		return AbuseComplaintLinksItemMethodHead, nil
	}
	var t AbuseComplaintLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (a AbuseComplaintLinksItemMethod) Ptr() *AbuseComplaintLinksItemMethod {
	return &a
}

// This object's keys are merge tags (like FNAME). It's values are the values to be added to the merge field.
type AbuseComplaintMergeFieldsValue struct {
	AbuseComplaintMergeFieldsValueAddr1 *AbuseComplaintMergeFieldsValueAddr1
	String                              string
	Double                              float64

	typ string
}

func (a *AbuseComplaintMergeFieldsValue) GetAbuseComplaintMergeFieldsValueAddr1() *AbuseComplaintMergeFieldsValueAddr1 {
	if a == nil {
		return nil
	}
	return a.AbuseComplaintMergeFieldsValueAddr1
}

func (a *AbuseComplaintMergeFieldsValue) GetString() string {
	if a == nil {
		return ""
	}
	return a.String
}

func (a *AbuseComplaintMergeFieldsValue) GetDouble() float64 {
	if a == nil {
		return 0
	}
	return a.Double
}

func (a *AbuseComplaintMergeFieldsValue) UnmarshalJSON(data []byte) error {
	if internal.MatchesObjectKeys(data, []string{"addr1", "addr2", "city", "state", "zip", "country"}, []string{"addr1", "city", "state", "zip"}) {
		valueAbuseComplaintMergeFieldsValueAddr1 := new(AbuseComplaintMergeFieldsValueAddr1)
		if err := json.Unmarshal(data, &valueAbuseComplaintMergeFieldsValueAddr1); err == nil {
			a.typ = "AbuseComplaintMergeFieldsValueAddr1"
			a.AbuseComplaintMergeFieldsValueAddr1 = valueAbuseComplaintMergeFieldsValueAddr1
			return nil
		}
	}
	var valueString string
	if err := json.Unmarshal(data, &valueString); err == nil {
		a.typ = "String"
		a.String = valueString
		return nil
	}
	var valueDouble float64
	if err := json.Unmarshal(data, &valueDouble); err == nil {
		a.typ = "Double"
		a.Double = valueDouble
		return nil
	}
	if internal.HasObjectKeys(data, []string{"addr1", "city", "state", "zip"}) {
		valueAbuseComplaintMergeFieldsValueAddr1 := new(AbuseComplaintMergeFieldsValueAddr1)
		if err := json.Unmarshal(data, &valueAbuseComplaintMergeFieldsValueAddr1); err == nil {
			a.typ = "AbuseComplaintMergeFieldsValueAddr1"
			a.AbuseComplaintMergeFieldsValueAddr1 = valueAbuseComplaintMergeFieldsValueAddr1
			return nil
		}
	}
	valueAbuseComplaintMergeFieldsValueAddr1 := new(AbuseComplaintMergeFieldsValueAddr1)
	if err := json.Unmarshal(data, &valueAbuseComplaintMergeFieldsValueAddr1); err == nil {
		a.typ = "AbuseComplaintMergeFieldsValueAddr1"
		a.AbuseComplaintMergeFieldsValueAddr1 = valueAbuseComplaintMergeFieldsValueAddr1
		return nil
	}
	return fmt.Errorf("%s cannot be deserialized as a %T", data, a)
}

func (a AbuseComplaintMergeFieldsValue) MarshalJSON() ([]byte, error) {
	if a.typ == "AbuseComplaintMergeFieldsValueAddr1" || a.AbuseComplaintMergeFieldsValueAddr1 != nil {
		return json.Marshal(a.AbuseComplaintMergeFieldsValueAddr1)
	}
	if a.typ == "String" || a.String != "" {
		return json.Marshal(a.String)
	}
	if a.typ == "Double" || a.Double != 0 {
		return json.Marshal(a.Double)
	}
	return nil, fmt.Errorf("type %T does not include a non-empty union type", a)
}

type AbuseComplaintMergeFieldsValueVisitor interface {
	VisitAbuseComplaintMergeFieldsValueAddr1(*AbuseComplaintMergeFieldsValueAddr1) error
	VisitString(string) error
	VisitDouble(float64) error
}

func (a *AbuseComplaintMergeFieldsValue) Accept(visitor AbuseComplaintMergeFieldsValueVisitor) error {
	if a.typ == "AbuseComplaintMergeFieldsValueAddr1" || a.AbuseComplaintMergeFieldsValueAddr1 != nil {
		return visitor.VisitAbuseComplaintMergeFieldsValueAddr1(a.AbuseComplaintMergeFieldsValueAddr1)
	}
	if a.typ == "String" || a.String != "" {
		return visitor.VisitString(a.String)
	}
	if a.typ == "Double" || a.Double != 0 {
		return visitor.VisitDouble(a.Double)
	}
	return fmt.Errorf("type %T does not include a non-empty union type", a)
}

var (
	abuseComplaintMergeFieldsValueAddr1FieldAddr1   = big.NewInt(1 << 0)
	abuseComplaintMergeFieldsValueAddr1FieldAddr2   = big.NewInt(1 << 1)
	abuseComplaintMergeFieldsValueAddr1FieldCity    = big.NewInt(1 << 2)
	abuseComplaintMergeFieldsValueAddr1FieldState   = big.NewInt(1 << 3)
	abuseComplaintMergeFieldsValueAddr1FieldZip     = big.NewInt(1 << 4)
	abuseComplaintMergeFieldsValueAddr1FieldCountry = big.NewInt(1 << 5)
)

type AbuseComplaintMergeFieldsValueAddr1 struct {
	Addr1   string  `json:"addr1" url:"addr1"`
	Addr2   *string `json:"addr2,omitempty" url:"addr2,omitempty"`
	City    string  `json:"city" url:"city"`
	State   string  `json:"state" url:"state"`
	Zip     string  `json:"zip" url:"zip"`
	Country *string `json:"country,omitempty" url:"country,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (a *AbuseComplaintMergeFieldsValueAddr1) GetAddr1() string {
	if a == nil {
		return ""
	}
	return a.Addr1
}

func (a *AbuseComplaintMergeFieldsValueAddr1) GetAddr2() *string {
	if a == nil {
		return nil
	}
	return a.Addr2
}

func (a *AbuseComplaintMergeFieldsValueAddr1) GetCity() string {
	if a == nil {
		return ""
	}
	return a.City
}

func (a *AbuseComplaintMergeFieldsValueAddr1) GetState() string {
	if a == nil {
		return ""
	}
	return a.State
}

func (a *AbuseComplaintMergeFieldsValueAddr1) GetZip() string {
	if a == nil {
		return ""
	}
	return a.Zip
}

func (a *AbuseComplaintMergeFieldsValueAddr1) GetCountry() *string {
	if a == nil {
		return nil
	}
	return a.Country
}

func (a *AbuseComplaintMergeFieldsValueAddr1) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a *AbuseComplaintMergeFieldsValueAddr1) require(field *big.Int) {
	next := new(big.Int)
	if a.explicitFields != nil {
		next.Set(a.explicitFields)
	}
	next.Or(next, field)
	a.explicitFields = next
}

// SetAddr1 sets the Addr1 field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AbuseComplaintMergeFieldsValueAddr1) SetAddr1(addr1 string) {
	a.Addr1 = addr1
	a.require(abuseComplaintMergeFieldsValueAddr1FieldAddr1)
}

// SetAddr2 sets the Addr2 field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AbuseComplaintMergeFieldsValueAddr1) SetAddr2(addr2 *string) {
	a.Addr2 = addr2
	a.require(abuseComplaintMergeFieldsValueAddr1FieldAddr2)
}

// SetCity sets the City field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AbuseComplaintMergeFieldsValueAddr1) SetCity(city string) {
	a.City = city
	a.require(abuseComplaintMergeFieldsValueAddr1FieldCity)
}

// SetState sets the State field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AbuseComplaintMergeFieldsValueAddr1) SetState(state string) {
	a.State = state
	a.require(abuseComplaintMergeFieldsValueAddr1FieldState)
}

// SetZip sets the Zip field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AbuseComplaintMergeFieldsValueAddr1) SetZip(zip string) {
	a.Zip = zip
	a.require(abuseComplaintMergeFieldsValueAddr1FieldZip)
}

// SetCountry sets the Country field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AbuseComplaintMergeFieldsValueAddr1) SetCountry(country *string) {
	a.Country = country
	a.require(abuseComplaintMergeFieldsValueAddr1FieldCountry)
}

func (a *AbuseComplaintMergeFieldsValueAddr1) UnmarshalJSON(data []byte) error {
	type unmarshaler AbuseComplaintMergeFieldsValueAddr1
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*a = AbuseComplaintMergeFieldsValueAddr1(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	a.rawJSON = json.RawMessage(data)
	return nil
}

func (a *AbuseComplaintMergeFieldsValueAddr1) MarshalJSON() ([]byte, error) {
	type embed AbuseComplaintMergeFieldsValueAddr1
	var marshaler = struct {
		embed
	}{
		embed: embed(*a),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, a.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (a *AbuseComplaintMergeFieldsValueAddr1) String() string {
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
	campaignReportFieldLinks          = big.NewInt(1 << 0)
	campaignReportFieldAbSplit        = big.NewInt(1 << 1)
	campaignReportFieldAbuseReports   = big.NewInt(1 << 2)
	campaignReportFieldBounces        = big.NewInt(1 << 3)
	campaignReportFieldCampaignTitle  = big.NewInt(1 << 4)
	campaignReportFieldClicks         = big.NewInt(1 << 5)
	campaignReportFieldDeliveryStatus = big.NewInt(1 << 6)
	campaignReportFieldEcommerce      = big.NewInt(1 << 7)
	campaignReportFieldEmailsSent     = big.NewInt(1 << 8)
	campaignReportFieldFacebookLikes  = big.NewInt(1 << 9)
	campaignReportFieldForwards       = big.NewInt(1 << 10)
	campaignReportFieldID             = big.NewInt(1 << 11)
	campaignReportFieldIndustryStats  = big.NewInt(1 << 12)
	campaignReportFieldListID         = big.NewInt(1 << 13)
	campaignReportFieldListIsActive   = big.NewInt(1 << 14)
	campaignReportFieldListName       = big.NewInt(1 << 15)
	campaignReportFieldListStats      = big.NewInt(1 << 16)
	campaignReportFieldOpens          = big.NewInt(1 << 17)
	campaignReportFieldPreviewText    = big.NewInt(1 << 18)
	campaignReportFieldRssLastSend    = big.NewInt(1 << 19)
	campaignReportFieldSendTime       = big.NewInt(1 << 20)
	campaignReportFieldShareReport    = big.NewInt(1 << 21)
	campaignReportFieldSubjectLine    = big.NewInt(1 << 22)
	campaignReportFieldTimeseries     = big.NewInt(1 << 23)
	campaignReportFieldTimewarp       = big.NewInt(1 << 24)
	campaignReportFieldType           = big.NewInt(1 << 25)
	campaignReportFieldUnsubscribed   = big.NewInt(1 << 26)
)

// Report details about a sent campaign.
type CampaignReport struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*CampaignReportLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// General stats about different groups of an A/B Split campaign. Does not return information about Multivariate Campaigns.
	AbSplit *CampaignReportAbSplit `json:"ab_split,omitempty" url:"ab_split,omitempty"`
	// The number of abuse reports generated for this campaign.
	AbuseReports *int `json:"abuse_reports,omitempty" url:"abuse_reports,omitempty"`
	// An object describing the bounce summary for the campaign.
	Bounces *CampaignReportBounces `json:"bounces,omitempty" url:"bounces,omitempty"`
	// The title of the campaign.
	CampaignTitle *string `json:"campaign_title,omitempty" url:"campaign_title,omitempty"`
	// An object describing the click activity for the campaign.
	Clicks *CampaignReportClicks `json:"clicks,omitempty" url:"clicks,omitempty"`
	// Updates on campaigns in the process of sending.
	DeliveryStatus *CampaignReportDeliveryStatus `json:"delivery_status,omitempty" url:"delivery_status,omitempty"`
	// E-Commerce stats for a campaign.
	Ecommerce *CampaignReportEcommerce `json:"ecommerce,omitempty" url:"ecommerce,omitempty"`
	// The total number of emails sent for this campaign.
	EmailsSent *int `json:"emails_sent,omitempty" url:"emails_sent,omitempty"`
	// An object describing campaign engagement on Facebook.
	FacebookLikes *CampaignReportFacebookLikes `json:"facebook_likes,omitempty" url:"facebook_likes,omitempty"`
	// An object describing the forwards and forward activity for the campaign.
	Forwards *CampaignReportForwards `json:"forwards,omitempty" url:"forwards,omitempty"`
	// A string that uniquely identifies this campaign.
	ID *string `json:"id,omitempty" url:"id,omitempty"`
	// The average campaign statistics for your industry.
	IndustryStats *CampaignReportIndustryStats `json:"industry_stats,omitempty" url:"industry_stats,omitempty"`
	// The unique list id.
	ListID *string `json:"list_id,omitempty" url:"list_id,omitempty"`
	// The status of the list used, namely if it's deleted or disabled.
	ListIsActive *bool `json:"list_is_active,omitempty" url:"list_is_active,omitempty"`
	// The name of the list.
	ListName *string `json:"list_name,omitempty" url:"list_name,omitempty"`
	// The average campaign statistics for your list. This won't be present if we haven't calculated it yet for this list.
	ListStats *CampaignReportListStats `json:"list_stats,omitempty" url:"list_stats,omitempty"`
	// An object describing the open activity for the campaign.
	Opens *CampaignReportOpens `json:"opens,omitempty" url:"opens,omitempty"`
	// The preview text for the campaign.
	PreviewText *string `json:"preview_text,omitempty" url:"preview_text,omitempty"`
	// For RSS campaigns, the date and time of the last send in ISO 8601 format.
	RssLastSend *time.Time `json:"rss_last_send,omitempty" url:"rss_last_send,omitempty"`
	// The date and time a campaign was sent in ISO 8601 format.
	SendTime *time.Time `json:"send_time,omitempty" url:"send_time,omitempty"`
	// The url and password for the [VIP report](https://mailchimp.com/help/share-a-campaign-report/).
	ShareReport *CampaignReportShareReport `json:"share_report,omitempty" url:"share_report,omitempty"`
	// The subject line for the campaign.
	SubjectLine *string `json:"subject_line,omitempty" url:"subject_line,omitempty"`
	// An hourly breakdown of the performance of the campaign over the first 24 hours.
	Timeseries []*CampaignReportTimeseriesItem `json:"timeseries,omitempty" url:"timeseries,omitempty"`
	// An hourly breakdown of sends, opens, and clicks if a campaign is sent using timewarp.
	Timewarp []*CampaignReportTimewarpItem `json:"timewarp,omitempty" url:"timewarp,omitempty"`
	// The type of campaign (regular, plain-text, ab_split, rss, automation, variate, or auto).
	Type *string `json:"type,omitempty" url:"type,omitempty"`
	// The total number of unsubscribed members for this campaign.
	Unsubscribed *int `json:"unsubscribed,omitempty" url:"unsubscribed,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignReport) GetLinks() []*CampaignReportLinksItem {
	if c == nil {
		return nil
	}
	return c.Links
}

func (c *CampaignReport) GetAbSplit() *CampaignReportAbSplit {
	if c == nil {
		return nil
	}
	return c.AbSplit
}

func (c *CampaignReport) GetAbuseReports() *int {
	if c == nil {
		return nil
	}
	return c.AbuseReports
}

func (c *CampaignReport) GetBounces() *CampaignReportBounces {
	if c == nil {
		return nil
	}
	return c.Bounces
}

func (c *CampaignReport) GetCampaignTitle() *string {
	if c == nil {
		return nil
	}
	return c.CampaignTitle
}

func (c *CampaignReport) GetClicks() *CampaignReportClicks {
	if c == nil {
		return nil
	}
	return c.Clicks
}

func (c *CampaignReport) GetDeliveryStatus() *CampaignReportDeliveryStatus {
	if c == nil {
		return nil
	}
	return c.DeliveryStatus
}

func (c *CampaignReport) GetEcommerce() *CampaignReportEcommerce {
	if c == nil {
		return nil
	}
	return c.Ecommerce
}

func (c *CampaignReport) GetEmailsSent() *int {
	if c == nil {
		return nil
	}
	return c.EmailsSent
}

func (c *CampaignReport) GetFacebookLikes() *CampaignReportFacebookLikes {
	if c == nil {
		return nil
	}
	return c.FacebookLikes
}

func (c *CampaignReport) GetForwards() *CampaignReportForwards {
	if c == nil {
		return nil
	}
	return c.Forwards
}

func (c *CampaignReport) GetID() *string {
	if c == nil {
		return nil
	}
	return c.ID
}

func (c *CampaignReport) GetIndustryStats() *CampaignReportIndustryStats {
	if c == nil {
		return nil
	}
	return c.IndustryStats
}

func (c *CampaignReport) GetListID() *string {
	if c == nil {
		return nil
	}
	return c.ListID
}

func (c *CampaignReport) GetListIsActive() *bool {
	if c == nil {
		return nil
	}
	return c.ListIsActive
}

func (c *CampaignReport) GetListName() *string {
	if c == nil {
		return nil
	}
	return c.ListName
}

func (c *CampaignReport) GetListStats() *CampaignReportListStats {
	if c == nil {
		return nil
	}
	return c.ListStats
}

func (c *CampaignReport) GetOpens() *CampaignReportOpens {
	if c == nil {
		return nil
	}
	return c.Opens
}

func (c *CampaignReport) GetPreviewText() *string {
	if c == nil {
		return nil
	}
	return c.PreviewText
}

func (c *CampaignReport) GetRssLastSend() *time.Time {
	if c == nil {
		return nil
	}
	return c.RssLastSend
}

func (c *CampaignReport) GetSendTime() *time.Time {
	if c == nil {
		return nil
	}
	return c.SendTime
}

func (c *CampaignReport) GetShareReport() *CampaignReportShareReport {
	if c == nil {
		return nil
	}
	return c.ShareReport
}

func (c *CampaignReport) GetSubjectLine() *string {
	if c == nil {
		return nil
	}
	return c.SubjectLine
}

func (c *CampaignReport) GetTimeseries() []*CampaignReportTimeseriesItem {
	if c == nil {
		return nil
	}
	return c.Timeseries
}

func (c *CampaignReport) GetTimewarp() []*CampaignReportTimewarpItem {
	if c == nil {
		return nil
	}
	return c.Timewarp
}

func (c *CampaignReport) GetType() *string {
	if c == nil {
		return nil
	}
	return c.Type
}

func (c *CampaignReport) GetUnsubscribed() *int {
	if c == nil {
		return nil
	}
	return c.Unsubscribed
}

func (c *CampaignReport) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignReport) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReport) SetLinks(links []*CampaignReportLinksItem) {
	c.Links = links
	c.require(campaignReportFieldLinks)
}

// SetAbSplit sets the AbSplit field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReport) SetAbSplit(abSplit *CampaignReportAbSplit) {
	c.AbSplit = abSplit
	c.require(campaignReportFieldAbSplit)
}

// SetAbuseReports sets the AbuseReports field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReport) SetAbuseReports(abuseReports *int) {
	c.AbuseReports = abuseReports
	c.require(campaignReportFieldAbuseReports)
}

// SetBounces sets the Bounces field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReport) SetBounces(bounces *CampaignReportBounces) {
	c.Bounces = bounces
	c.require(campaignReportFieldBounces)
}

// SetCampaignTitle sets the CampaignTitle field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReport) SetCampaignTitle(campaignTitle *string) {
	c.CampaignTitle = campaignTitle
	c.require(campaignReportFieldCampaignTitle)
}

// SetClicks sets the Clicks field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReport) SetClicks(clicks *CampaignReportClicks) {
	c.Clicks = clicks
	c.require(campaignReportFieldClicks)
}

// SetDeliveryStatus sets the DeliveryStatus field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReport) SetDeliveryStatus(deliveryStatus *CampaignReportDeliveryStatus) {
	c.DeliveryStatus = deliveryStatus
	c.require(campaignReportFieldDeliveryStatus)
}

// SetEcommerce sets the Ecommerce field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReport) SetEcommerce(ecommerce *CampaignReportEcommerce) {
	c.Ecommerce = ecommerce
	c.require(campaignReportFieldEcommerce)
}

// SetEmailsSent sets the EmailsSent field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReport) SetEmailsSent(emailsSent *int) {
	c.EmailsSent = emailsSent
	c.require(campaignReportFieldEmailsSent)
}

// SetFacebookLikes sets the FacebookLikes field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReport) SetFacebookLikes(facebookLikes *CampaignReportFacebookLikes) {
	c.FacebookLikes = facebookLikes
	c.require(campaignReportFieldFacebookLikes)
}

// SetForwards sets the Forwards field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReport) SetForwards(forwards *CampaignReportForwards) {
	c.Forwards = forwards
	c.require(campaignReportFieldForwards)
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReport) SetID(id *string) {
	c.ID = id
	c.require(campaignReportFieldID)
}

// SetIndustryStats sets the IndustryStats field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReport) SetIndustryStats(industryStats *CampaignReportIndustryStats) {
	c.IndustryStats = industryStats
	c.require(campaignReportFieldIndustryStats)
}

// SetListID sets the ListID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReport) SetListID(listID *string) {
	c.ListID = listID
	c.require(campaignReportFieldListID)
}

// SetListIsActive sets the ListIsActive field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReport) SetListIsActive(listIsActive *bool) {
	c.ListIsActive = listIsActive
	c.require(campaignReportFieldListIsActive)
}

// SetListName sets the ListName field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReport) SetListName(listName *string) {
	c.ListName = listName
	c.require(campaignReportFieldListName)
}

// SetListStats sets the ListStats field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReport) SetListStats(listStats *CampaignReportListStats) {
	c.ListStats = listStats
	c.require(campaignReportFieldListStats)
}

// SetOpens sets the Opens field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReport) SetOpens(opens *CampaignReportOpens) {
	c.Opens = opens
	c.require(campaignReportFieldOpens)
}

// SetPreviewText sets the PreviewText field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReport) SetPreviewText(previewText *string) {
	c.PreviewText = previewText
	c.require(campaignReportFieldPreviewText)
}

// SetRssLastSend sets the RssLastSend field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReport) SetRssLastSend(rssLastSend *time.Time) {
	c.RssLastSend = rssLastSend
	c.require(campaignReportFieldRssLastSend)
}

// SetSendTime sets the SendTime field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReport) SetSendTime(sendTime *time.Time) {
	c.SendTime = sendTime
	c.require(campaignReportFieldSendTime)
}

// SetShareReport sets the ShareReport field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReport) SetShareReport(shareReport *CampaignReportShareReport) {
	c.ShareReport = shareReport
	c.require(campaignReportFieldShareReport)
}

// SetSubjectLine sets the SubjectLine field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReport) SetSubjectLine(subjectLine *string) {
	c.SubjectLine = subjectLine
	c.require(campaignReportFieldSubjectLine)
}

// SetTimeseries sets the Timeseries field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReport) SetTimeseries(timeseries []*CampaignReportTimeseriesItem) {
	c.Timeseries = timeseries
	c.require(campaignReportFieldTimeseries)
}

// SetTimewarp sets the Timewarp field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReport) SetTimewarp(timewarp []*CampaignReportTimewarpItem) {
	c.Timewarp = timewarp
	c.require(campaignReportFieldTimewarp)
}

// SetType sets the Type field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReport) SetType(type_ *string) {
	c.Type = type_
	c.require(campaignReportFieldType)
}

// SetUnsubscribed sets the Unsubscribed field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReport) SetUnsubscribed(unsubscribed *int) {
	c.Unsubscribed = unsubscribed
	c.require(campaignReportFieldUnsubscribed)
}

func (c *CampaignReport) UnmarshalJSON(data []byte) error {
	type embed CampaignReport
	var unmarshaler = struct {
		embed
		RssLastSend *internal.DateTime `json:"rss_last_send,omitempty"`
		SendTime    *internal.DateTime `json:"send_time,omitempty"`
	}{
		embed: embed(*c),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*c = CampaignReport(unmarshaler.embed)
	c.RssLastSend = unmarshaler.RssLastSend.TimePtr()
	c.SendTime = unmarshaler.SendTime.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignReport) MarshalJSON() ([]byte, error) {
	type embed CampaignReport
	var marshaler = struct {
		embed
		RssLastSend *internal.DateTime `json:"rss_last_send,omitempty"`
		SendTime    *internal.DateTime `json:"send_time,omitempty"`
	}{
		embed:       embed(*c),
		RssLastSend: internal.NewOptionalDateTime(c.RssLastSend),
		SendTime:    internal.NewOptionalDateTime(c.SendTime),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignReport) String() string {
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
	campaignReportAbSplitFieldA = big.NewInt(1 << 0)
	campaignReportAbSplitFieldB = big.NewInt(1 << 1)
)

// General stats about different groups of an A/B Split campaign. Does not return information about Multivariate Campaigns.
type CampaignReportAbSplit struct {
	// Stats for Campaign A.
	A *CampaignReportAbSplitA `json:"a,omitempty" url:"a,omitempty"`
	// Stats for Campaign B.
	B *CampaignReportAbSplitB `json:"b,omitempty" url:"b,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignReportAbSplit) GetA() *CampaignReportAbSplitA {
	if c == nil {
		return nil
	}
	return c.A
}

func (c *CampaignReportAbSplit) GetB() *CampaignReportAbSplitB {
	if c == nil {
		return nil
	}
	return c.B
}

func (c *CampaignReportAbSplit) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignReportAbSplit) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetA sets the A field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportAbSplit) SetA(a *CampaignReportAbSplitA) {
	c.A = a
	c.require(campaignReportAbSplitFieldA)
}

// SetB sets the B field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportAbSplit) SetB(b *CampaignReportAbSplitB) {
	c.B = b
	c.require(campaignReportAbSplitFieldB)
}

func (c *CampaignReportAbSplit) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignReportAbSplit
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignReportAbSplit(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignReportAbSplit) MarshalJSON() ([]byte, error) {
	type embed CampaignReportAbSplit
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignReportAbSplit) String() string {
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
	campaignReportAbSplitAFieldAbuseReports    = big.NewInt(1 << 0)
	campaignReportAbSplitAFieldBounces         = big.NewInt(1 << 1)
	campaignReportAbSplitAFieldForwards        = big.NewInt(1 << 2)
	campaignReportAbSplitAFieldForwardsOpens   = big.NewInt(1 << 3)
	campaignReportAbSplitAFieldLastOpen        = big.NewInt(1 << 4)
	campaignReportAbSplitAFieldOpens           = big.NewInt(1 << 5)
	campaignReportAbSplitAFieldRecipientClicks = big.NewInt(1 << 6)
	campaignReportAbSplitAFieldUniqueOpens     = big.NewInt(1 << 7)
	campaignReportAbSplitAFieldUnsubs          = big.NewInt(1 << 8)
)

// Stats for Campaign A.
type CampaignReportAbSplitA struct {
	// Abuse reports for Campaign A.
	AbuseReports *int `json:"abuse_reports,omitempty" url:"abuse_reports,omitempty"`
	// Bounces for Campaign A.
	Bounces *int `json:"bounces,omitempty" url:"bounces,omitempty"`
	// Forwards for Campaign A.
	Forwards *int `json:"forwards,omitempty" url:"forwards,omitempty"`
	// Opens from forwards for Campaign A.
	ForwardsOpens *int `json:"forwards_opens,omitempty" url:"forwards_opens,omitempty"`
	// The last open for Campaign A.
	LastOpen *string `json:"last_open,omitempty" url:"last_open,omitempty"`
	// Opens for Campaign A.
	Opens *int `json:"opens,omitempty" url:"opens,omitempty"`
	// Recipient Clicks for Campaign A.
	RecipientClicks *int `json:"recipient_clicks,omitempty" url:"recipient_clicks,omitempty"`
	// Unique opens for Campaign A.
	UniqueOpens *int `json:"unique_opens,omitempty" url:"unique_opens,omitempty"`
	// Unsubscribes for Campaign A.
	Unsubs *int `json:"unsubs,omitempty" url:"unsubs,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignReportAbSplitA) GetAbuseReports() *int {
	if c == nil {
		return nil
	}
	return c.AbuseReports
}

func (c *CampaignReportAbSplitA) GetBounces() *int {
	if c == nil {
		return nil
	}
	return c.Bounces
}

func (c *CampaignReportAbSplitA) GetForwards() *int {
	if c == nil {
		return nil
	}
	return c.Forwards
}

func (c *CampaignReportAbSplitA) GetForwardsOpens() *int {
	if c == nil {
		return nil
	}
	return c.ForwardsOpens
}

func (c *CampaignReportAbSplitA) GetLastOpen() *string {
	if c == nil {
		return nil
	}
	return c.LastOpen
}

func (c *CampaignReportAbSplitA) GetOpens() *int {
	if c == nil {
		return nil
	}
	return c.Opens
}

func (c *CampaignReportAbSplitA) GetRecipientClicks() *int {
	if c == nil {
		return nil
	}
	return c.RecipientClicks
}

func (c *CampaignReportAbSplitA) GetUniqueOpens() *int {
	if c == nil {
		return nil
	}
	return c.UniqueOpens
}

func (c *CampaignReportAbSplitA) GetUnsubs() *int {
	if c == nil {
		return nil
	}
	return c.Unsubs
}

func (c *CampaignReportAbSplitA) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignReportAbSplitA) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetAbuseReports sets the AbuseReports field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportAbSplitA) SetAbuseReports(abuseReports *int) {
	c.AbuseReports = abuseReports
	c.require(campaignReportAbSplitAFieldAbuseReports)
}

// SetBounces sets the Bounces field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportAbSplitA) SetBounces(bounces *int) {
	c.Bounces = bounces
	c.require(campaignReportAbSplitAFieldBounces)
}

// SetForwards sets the Forwards field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportAbSplitA) SetForwards(forwards *int) {
	c.Forwards = forwards
	c.require(campaignReportAbSplitAFieldForwards)
}

// SetForwardsOpens sets the ForwardsOpens field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportAbSplitA) SetForwardsOpens(forwardsOpens *int) {
	c.ForwardsOpens = forwardsOpens
	c.require(campaignReportAbSplitAFieldForwardsOpens)
}

// SetLastOpen sets the LastOpen field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportAbSplitA) SetLastOpen(lastOpen *string) {
	c.LastOpen = lastOpen
	c.require(campaignReportAbSplitAFieldLastOpen)
}

// SetOpens sets the Opens field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportAbSplitA) SetOpens(opens *int) {
	c.Opens = opens
	c.require(campaignReportAbSplitAFieldOpens)
}

// SetRecipientClicks sets the RecipientClicks field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportAbSplitA) SetRecipientClicks(recipientClicks *int) {
	c.RecipientClicks = recipientClicks
	c.require(campaignReportAbSplitAFieldRecipientClicks)
}

// SetUniqueOpens sets the UniqueOpens field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportAbSplitA) SetUniqueOpens(uniqueOpens *int) {
	c.UniqueOpens = uniqueOpens
	c.require(campaignReportAbSplitAFieldUniqueOpens)
}

// SetUnsubs sets the Unsubs field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportAbSplitA) SetUnsubs(unsubs *int) {
	c.Unsubs = unsubs
	c.require(campaignReportAbSplitAFieldUnsubs)
}

func (c *CampaignReportAbSplitA) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignReportAbSplitA
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignReportAbSplitA(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignReportAbSplitA) MarshalJSON() ([]byte, error) {
	type embed CampaignReportAbSplitA
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignReportAbSplitA) String() string {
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
	campaignReportAbSplitBFieldAbuseReports    = big.NewInt(1 << 0)
	campaignReportAbSplitBFieldBounces         = big.NewInt(1 << 1)
	campaignReportAbSplitBFieldForwards        = big.NewInt(1 << 2)
	campaignReportAbSplitBFieldForwardsOpens   = big.NewInt(1 << 3)
	campaignReportAbSplitBFieldLastOpen        = big.NewInt(1 << 4)
	campaignReportAbSplitBFieldOpens           = big.NewInt(1 << 5)
	campaignReportAbSplitBFieldRecipientClicks = big.NewInt(1 << 6)
	campaignReportAbSplitBFieldUniqueOpens     = big.NewInt(1 << 7)
	campaignReportAbSplitBFieldUnsubs          = big.NewInt(1 << 8)
)

// Stats for Campaign B.
type CampaignReportAbSplitB struct {
	// Abuse reports for Campaign B.
	AbuseReports *int `json:"abuse_reports,omitempty" url:"abuse_reports,omitempty"`
	// Bounces for Campaign B.
	Bounces *int `json:"bounces,omitempty" url:"bounces,omitempty"`
	// Forwards for Campaign B.
	Forwards *int `json:"forwards,omitempty" url:"forwards,omitempty"`
	// Opens for forwards from Campaign B.
	ForwardsOpens *int `json:"forwards_opens,omitempty" url:"forwards_opens,omitempty"`
	// The last open for Campaign B.
	LastOpen *string `json:"last_open,omitempty" url:"last_open,omitempty"`
	// Opens for Campaign B.
	Opens *int `json:"opens,omitempty" url:"opens,omitempty"`
	// Recipients clicks for Campaign B.
	RecipientClicks *int `json:"recipient_clicks,omitempty" url:"recipient_clicks,omitempty"`
	// Unique opens for Campaign B.
	UniqueOpens *int `json:"unique_opens,omitempty" url:"unique_opens,omitempty"`
	// Unsubscribes for Campaign B.
	Unsubs *int `json:"unsubs,omitempty" url:"unsubs,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignReportAbSplitB) GetAbuseReports() *int {
	if c == nil {
		return nil
	}
	return c.AbuseReports
}

func (c *CampaignReportAbSplitB) GetBounces() *int {
	if c == nil {
		return nil
	}
	return c.Bounces
}

func (c *CampaignReportAbSplitB) GetForwards() *int {
	if c == nil {
		return nil
	}
	return c.Forwards
}

func (c *CampaignReportAbSplitB) GetForwardsOpens() *int {
	if c == nil {
		return nil
	}
	return c.ForwardsOpens
}

func (c *CampaignReportAbSplitB) GetLastOpen() *string {
	if c == nil {
		return nil
	}
	return c.LastOpen
}

func (c *CampaignReportAbSplitB) GetOpens() *int {
	if c == nil {
		return nil
	}
	return c.Opens
}

func (c *CampaignReportAbSplitB) GetRecipientClicks() *int {
	if c == nil {
		return nil
	}
	return c.RecipientClicks
}

func (c *CampaignReportAbSplitB) GetUniqueOpens() *int {
	if c == nil {
		return nil
	}
	return c.UniqueOpens
}

func (c *CampaignReportAbSplitB) GetUnsubs() *int {
	if c == nil {
		return nil
	}
	return c.Unsubs
}

func (c *CampaignReportAbSplitB) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignReportAbSplitB) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetAbuseReports sets the AbuseReports field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportAbSplitB) SetAbuseReports(abuseReports *int) {
	c.AbuseReports = abuseReports
	c.require(campaignReportAbSplitBFieldAbuseReports)
}

// SetBounces sets the Bounces field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportAbSplitB) SetBounces(bounces *int) {
	c.Bounces = bounces
	c.require(campaignReportAbSplitBFieldBounces)
}

// SetForwards sets the Forwards field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportAbSplitB) SetForwards(forwards *int) {
	c.Forwards = forwards
	c.require(campaignReportAbSplitBFieldForwards)
}

// SetForwardsOpens sets the ForwardsOpens field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportAbSplitB) SetForwardsOpens(forwardsOpens *int) {
	c.ForwardsOpens = forwardsOpens
	c.require(campaignReportAbSplitBFieldForwardsOpens)
}

// SetLastOpen sets the LastOpen field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportAbSplitB) SetLastOpen(lastOpen *string) {
	c.LastOpen = lastOpen
	c.require(campaignReportAbSplitBFieldLastOpen)
}

// SetOpens sets the Opens field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportAbSplitB) SetOpens(opens *int) {
	c.Opens = opens
	c.require(campaignReportAbSplitBFieldOpens)
}

// SetRecipientClicks sets the RecipientClicks field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportAbSplitB) SetRecipientClicks(recipientClicks *int) {
	c.RecipientClicks = recipientClicks
	c.require(campaignReportAbSplitBFieldRecipientClicks)
}

// SetUniqueOpens sets the UniqueOpens field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportAbSplitB) SetUniqueOpens(uniqueOpens *int) {
	c.UniqueOpens = uniqueOpens
	c.require(campaignReportAbSplitBFieldUniqueOpens)
}

// SetUnsubs sets the Unsubs field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportAbSplitB) SetUnsubs(unsubs *int) {
	c.Unsubs = unsubs
	c.require(campaignReportAbSplitBFieldUnsubs)
}

func (c *CampaignReportAbSplitB) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignReportAbSplitB
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignReportAbSplitB(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignReportAbSplitB) MarshalJSON() ([]byte, error) {
	type embed CampaignReportAbSplitB
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignReportAbSplitB) String() string {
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
	campaignReportBouncesFieldHardBounces  = big.NewInt(1 << 0)
	campaignReportBouncesFieldSoftBounces  = big.NewInt(1 << 1)
	campaignReportBouncesFieldSyntaxErrors = big.NewInt(1 << 2)
)

// An object describing the bounce summary for the campaign.
type CampaignReportBounces struct {
	// The total number of hard bounced email addresses.
	HardBounces *int `json:"hard_bounces,omitempty" url:"hard_bounces,omitempty"`
	// The total number of soft bounced email addresses.
	SoftBounces *int `json:"soft_bounces,omitempty" url:"soft_bounces,omitempty"`
	// The total number of addresses that were syntax-related bounces.
	SyntaxErrors *int `json:"syntax_errors,omitempty" url:"syntax_errors,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignReportBounces) GetHardBounces() *int {
	if c == nil {
		return nil
	}
	return c.HardBounces
}

func (c *CampaignReportBounces) GetSoftBounces() *int {
	if c == nil {
		return nil
	}
	return c.SoftBounces
}

func (c *CampaignReportBounces) GetSyntaxErrors() *int {
	if c == nil {
		return nil
	}
	return c.SyntaxErrors
}

func (c *CampaignReportBounces) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignReportBounces) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetHardBounces sets the HardBounces field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportBounces) SetHardBounces(hardBounces *int) {
	c.HardBounces = hardBounces
	c.require(campaignReportBouncesFieldHardBounces)
}

// SetSoftBounces sets the SoftBounces field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportBounces) SetSoftBounces(softBounces *int) {
	c.SoftBounces = softBounces
	c.require(campaignReportBouncesFieldSoftBounces)
}

// SetSyntaxErrors sets the SyntaxErrors field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportBounces) SetSyntaxErrors(syntaxErrors *int) {
	c.SyntaxErrors = syntaxErrors
	c.require(campaignReportBouncesFieldSyntaxErrors)
}

func (c *CampaignReportBounces) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignReportBounces
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignReportBounces(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignReportBounces) MarshalJSON() ([]byte, error) {
	type embed CampaignReportBounces
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignReportBounces) String() string {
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
	campaignReportClicksFieldClickRate              = big.NewInt(1 << 0)
	campaignReportClicksFieldClicksTotal            = big.NewInt(1 << 1)
	campaignReportClicksFieldLastClick              = big.NewInt(1 << 2)
	campaignReportClicksFieldUniqueClicks           = big.NewInt(1 << 3)
	campaignReportClicksFieldUniqueSubscriberClicks = big.NewInt(1 << 4)
)

// An object describing the click activity for the campaign.
type CampaignReportClicks struct {
	// The number of unique clicks divided by the total number of successful deliveries.
	ClickRate *float64 `json:"click_rate,omitempty" url:"click_rate,omitempty"`
	// The total number of clicks for the campaign.
	ClicksTotal *int `json:"clicks_total,omitempty" url:"clicks_total,omitempty"`
	// The date and time of the last recorded click for the campaign in ISO 8601 format.
	LastClick *time.Time `json:"last_click,omitempty" url:"last_click,omitempty"`
	// The total number of unique clicks for links across a campaign.
	UniqueClicks *int `json:"unique_clicks,omitempty" url:"unique_clicks,omitempty"`
	// The total number of subscribers who clicked on a campaign.
	UniqueSubscriberClicks *int `json:"unique_subscriber_clicks,omitempty" url:"unique_subscriber_clicks,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignReportClicks) GetClickRate() *float64 {
	if c == nil {
		return nil
	}
	return c.ClickRate
}

func (c *CampaignReportClicks) GetClicksTotal() *int {
	if c == nil {
		return nil
	}
	return c.ClicksTotal
}

func (c *CampaignReportClicks) GetLastClick() *time.Time {
	if c == nil {
		return nil
	}
	return c.LastClick
}

func (c *CampaignReportClicks) GetUniqueClicks() *int {
	if c == nil {
		return nil
	}
	return c.UniqueClicks
}

func (c *CampaignReportClicks) GetUniqueSubscriberClicks() *int {
	if c == nil {
		return nil
	}
	return c.UniqueSubscriberClicks
}

func (c *CampaignReportClicks) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignReportClicks) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetClickRate sets the ClickRate field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportClicks) SetClickRate(clickRate *float64) {
	c.ClickRate = clickRate
	c.require(campaignReportClicksFieldClickRate)
}

// SetClicksTotal sets the ClicksTotal field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportClicks) SetClicksTotal(clicksTotal *int) {
	c.ClicksTotal = clicksTotal
	c.require(campaignReportClicksFieldClicksTotal)
}

// SetLastClick sets the LastClick field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportClicks) SetLastClick(lastClick *time.Time) {
	c.LastClick = lastClick
	c.require(campaignReportClicksFieldLastClick)
}

// SetUniqueClicks sets the UniqueClicks field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportClicks) SetUniqueClicks(uniqueClicks *int) {
	c.UniqueClicks = uniqueClicks
	c.require(campaignReportClicksFieldUniqueClicks)
}

// SetUniqueSubscriberClicks sets the UniqueSubscriberClicks field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportClicks) SetUniqueSubscriberClicks(uniqueSubscriberClicks *int) {
	c.UniqueSubscriberClicks = uniqueSubscriberClicks
	c.require(campaignReportClicksFieldUniqueSubscriberClicks)
}

func (c *CampaignReportClicks) UnmarshalJSON(data []byte) error {
	type embed CampaignReportClicks
	var unmarshaler = struct {
		embed
		LastClick *internal.DateTime `json:"last_click,omitempty"`
	}{
		embed: embed(*c),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*c = CampaignReportClicks(unmarshaler.embed)
	c.LastClick = unmarshaler.LastClick.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignReportClicks) MarshalJSON() ([]byte, error) {
	type embed CampaignReportClicks
	var marshaler = struct {
		embed
		LastClick *internal.DateTime `json:"last_click,omitempty"`
	}{
		embed:     embed(*c),
		LastClick: internal.NewOptionalDateTime(c.LastClick),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignReportClicks) String() string {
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
	campaignReportDeliveryStatusFieldCanCancel      = big.NewInt(1 << 0)
	campaignReportDeliveryStatusFieldEmailsCanceled = big.NewInt(1 << 1)
	campaignReportDeliveryStatusFieldEmailsSent     = big.NewInt(1 << 2)
	campaignReportDeliveryStatusFieldEnabled        = big.NewInt(1 << 3)
	campaignReportDeliveryStatusFieldStatus         = big.NewInt(1 << 4)
)

// Updates on campaigns in the process of sending.
type CampaignReportDeliveryStatus struct {
	// Whether a campaign send can be canceled.
	CanCancel *bool `json:"can_cancel,omitempty" url:"can_cancel,omitempty"`
	// The total number of emails canceled for this campaign.
	EmailsCanceled *int `json:"emails_canceled,omitempty" url:"emails_canceled,omitempty"`
	// The total number of emails confirmed sent for this campaign so far.
	EmailsSent *int `json:"emails_sent,omitempty" url:"emails_sent,omitempty"`
	// Whether Campaign Delivery Status is enabled for this account and campaign.
	Enabled *bool `json:"enabled,omitempty" url:"enabled,omitempty"`
	// The current state of a campaign delivery.
	Status *CampaignReportDeliveryStatusStatus `json:"status,omitempty" url:"status,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignReportDeliveryStatus) GetCanCancel() *bool {
	if c == nil {
		return nil
	}
	return c.CanCancel
}

func (c *CampaignReportDeliveryStatus) GetEmailsCanceled() *int {
	if c == nil {
		return nil
	}
	return c.EmailsCanceled
}

func (c *CampaignReportDeliveryStatus) GetEmailsSent() *int {
	if c == nil {
		return nil
	}
	return c.EmailsSent
}

func (c *CampaignReportDeliveryStatus) GetEnabled() *bool {
	if c == nil {
		return nil
	}
	return c.Enabled
}

func (c *CampaignReportDeliveryStatus) GetStatus() *CampaignReportDeliveryStatusStatus {
	if c == nil {
		return nil
	}
	return c.Status
}

func (c *CampaignReportDeliveryStatus) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignReportDeliveryStatus) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetCanCancel sets the CanCancel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportDeliveryStatus) SetCanCancel(canCancel *bool) {
	c.CanCancel = canCancel
	c.require(campaignReportDeliveryStatusFieldCanCancel)
}

// SetEmailsCanceled sets the EmailsCanceled field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportDeliveryStatus) SetEmailsCanceled(emailsCanceled *int) {
	c.EmailsCanceled = emailsCanceled
	c.require(campaignReportDeliveryStatusFieldEmailsCanceled)
}

// SetEmailsSent sets the EmailsSent field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportDeliveryStatus) SetEmailsSent(emailsSent *int) {
	c.EmailsSent = emailsSent
	c.require(campaignReportDeliveryStatusFieldEmailsSent)
}

// SetEnabled sets the Enabled field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportDeliveryStatus) SetEnabled(enabled *bool) {
	c.Enabled = enabled
	c.require(campaignReportDeliveryStatusFieldEnabled)
}

// SetStatus sets the Status field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportDeliveryStatus) SetStatus(status *CampaignReportDeliveryStatusStatus) {
	c.Status = status
	c.require(campaignReportDeliveryStatusFieldStatus)
}

func (c *CampaignReportDeliveryStatus) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignReportDeliveryStatus
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignReportDeliveryStatus(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignReportDeliveryStatus) MarshalJSON() ([]byte, error) {
	type embed CampaignReportDeliveryStatus
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignReportDeliveryStatus) String() string {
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

// The current state of a campaign delivery.
type CampaignReportDeliveryStatusStatus string

const (
	CampaignReportDeliveryStatusStatusDelivering CampaignReportDeliveryStatusStatus = "delivering"
	CampaignReportDeliveryStatusStatusDelivered  CampaignReportDeliveryStatusStatus = "delivered"
	CampaignReportDeliveryStatusStatusCanceling  CampaignReportDeliveryStatusStatus = "canceling"
	CampaignReportDeliveryStatusStatusCanceled   CampaignReportDeliveryStatusStatus = "canceled"
)

func NewCampaignReportDeliveryStatusStatusFromString(s string) (CampaignReportDeliveryStatusStatus, error) {
	switch s {
	case "delivering":
		return CampaignReportDeliveryStatusStatusDelivering, nil
	case "delivered":
		return CampaignReportDeliveryStatusStatusDelivered, nil
	case "canceling":
		return CampaignReportDeliveryStatusStatusCanceling, nil
	case "canceled":
		return CampaignReportDeliveryStatusStatusCanceled, nil
	}
	var t CampaignReportDeliveryStatusStatus
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (c CampaignReportDeliveryStatusStatus) Ptr() *CampaignReportDeliveryStatusStatus {
	return &c
}

var (
	campaignReportEcommerceFieldCurrencyCode = big.NewInt(1 << 0)
	campaignReportEcommerceFieldTotalOrders  = big.NewInt(1 << 1)
	campaignReportEcommerceFieldTotalRevenue = big.NewInt(1 << 2)
	campaignReportEcommerceFieldTotalSpent   = big.NewInt(1 << 3)
)

// E-Commerce stats for a campaign.
type CampaignReportEcommerce struct {
	CurrencyCode *string `json:"currency_code,omitempty" url:"currency_code,omitempty"`
	// The total orders for a campaign.
	TotalOrders *int `json:"total_orders,omitempty" url:"total_orders,omitempty"`
	// The total revenue for a campaign. Calculated as the sum of all order totals minus shipping and tax totals.
	TotalRevenue *float64 `json:"total_revenue,omitempty" url:"total_revenue,omitempty"`
	// The total spent for a campaign. Calculated as the sum of all order totals with no deductions.
	TotalSpent *float64 `json:"total_spent,omitempty" url:"total_spent,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignReportEcommerce) GetCurrencyCode() *string {
	if c == nil {
		return nil
	}
	return c.CurrencyCode
}

func (c *CampaignReportEcommerce) GetTotalOrders() *int {
	if c == nil {
		return nil
	}
	return c.TotalOrders
}

func (c *CampaignReportEcommerce) GetTotalRevenue() *float64 {
	if c == nil {
		return nil
	}
	return c.TotalRevenue
}

func (c *CampaignReportEcommerce) GetTotalSpent() *float64 {
	if c == nil {
		return nil
	}
	return c.TotalSpent
}

func (c *CampaignReportEcommerce) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignReportEcommerce) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetCurrencyCode sets the CurrencyCode field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportEcommerce) SetCurrencyCode(currencyCode *string) {
	c.CurrencyCode = currencyCode
	c.require(campaignReportEcommerceFieldCurrencyCode)
}

// SetTotalOrders sets the TotalOrders field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportEcommerce) SetTotalOrders(totalOrders *int) {
	c.TotalOrders = totalOrders
	c.require(campaignReportEcommerceFieldTotalOrders)
}

// SetTotalRevenue sets the TotalRevenue field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportEcommerce) SetTotalRevenue(totalRevenue *float64) {
	c.TotalRevenue = totalRevenue
	c.require(campaignReportEcommerceFieldTotalRevenue)
}

// SetTotalSpent sets the TotalSpent field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportEcommerce) SetTotalSpent(totalSpent *float64) {
	c.TotalSpent = totalSpent
	c.require(campaignReportEcommerceFieldTotalSpent)
}

func (c *CampaignReportEcommerce) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignReportEcommerce
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignReportEcommerce(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignReportEcommerce) MarshalJSON() ([]byte, error) {
	type embed CampaignReportEcommerce
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignReportEcommerce) String() string {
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
	campaignReportFacebookLikesFieldFacebookLikes  = big.NewInt(1 << 0)
	campaignReportFacebookLikesFieldRecipientLikes = big.NewInt(1 << 1)
	campaignReportFacebookLikesFieldUniqueLikes    = big.NewInt(1 << 2)
)

// An object describing campaign engagement on Facebook.
type CampaignReportFacebookLikes struct {
	// The number of Facebook likes for the campaign.
	FacebookLikes *int `json:"facebook_likes,omitempty" url:"facebook_likes,omitempty"`
	// The number of recipients who liked the campaign on Facebook.
	RecipientLikes *int `json:"recipient_likes,omitempty" url:"recipient_likes,omitempty"`
	// The number of unique likes.
	UniqueLikes *int `json:"unique_likes,omitempty" url:"unique_likes,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignReportFacebookLikes) GetFacebookLikes() *int {
	if c == nil {
		return nil
	}
	return c.FacebookLikes
}

func (c *CampaignReportFacebookLikes) GetRecipientLikes() *int {
	if c == nil {
		return nil
	}
	return c.RecipientLikes
}

func (c *CampaignReportFacebookLikes) GetUniqueLikes() *int {
	if c == nil {
		return nil
	}
	return c.UniqueLikes
}

func (c *CampaignReportFacebookLikes) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignReportFacebookLikes) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetFacebookLikes sets the FacebookLikes field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportFacebookLikes) SetFacebookLikes(facebookLikes *int) {
	c.FacebookLikes = facebookLikes
	c.require(campaignReportFacebookLikesFieldFacebookLikes)
}

// SetRecipientLikes sets the RecipientLikes field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportFacebookLikes) SetRecipientLikes(recipientLikes *int) {
	c.RecipientLikes = recipientLikes
	c.require(campaignReportFacebookLikesFieldRecipientLikes)
}

// SetUniqueLikes sets the UniqueLikes field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportFacebookLikes) SetUniqueLikes(uniqueLikes *int) {
	c.UniqueLikes = uniqueLikes
	c.require(campaignReportFacebookLikesFieldUniqueLikes)
}

func (c *CampaignReportFacebookLikes) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignReportFacebookLikes
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignReportFacebookLikes(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignReportFacebookLikes) MarshalJSON() ([]byte, error) {
	type embed CampaignReportFacebookLikes
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignReportFacebookLikes) String() string {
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
	campaignReportForwardsFieldForwardsCount = big.NewInt(1 << 0)
	campaignReportForwardsFieldForwardsOpens = big.NewInt(1 << 1)
)

// An object describing the forwards and forward activity for the campaign.
type CampaignReportForwards struct {
	// How many times the campaign has been forwarded.
	ForwardsCount *int `json:"forwards_count,omitempty" url:"forwards_count,omitempty"`
	// How many times the forwarded campaign has been opened.
	ForwardsOpens *int `json:"forwards_opens,omitempty" url:"forwards_opens,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignReportForwards) GetForwardsCount() *int {
	if c == nil {
		return nil
	}
	return c.ForwardsCount
}

func (c *CampaignReportForwards) GetForwardsOpens() *int {
	if c == nil {
		return nil
	}
	return c.ForwardsOpens
}

func (c *CampaignReportForwards) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignReportForwards) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetForwardsCount sets the ForwardsCount field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportForwards) SetForwardsCount(forwardsCount *int) {
	c.ForwardsCount = forwardsCount
	c.require(campaignReportForwardsFieldForwardsCount)
}

// SetForwardsOpens sets the ForwardsOpens field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportForwards) SetForwardsOpens(forwardsOpens *int) {
	c.ForwardsOpens = forwardsOpens
	c.require(campaignReportForwardsFieldForwardsOpens)
}

func (c *CampaignReportForwards) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignReportForwards
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignReportForwards(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignReportForwards) MarshalJSON() ([]byte, error) {
	type embed CampaignReportForwards
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignReportForwards) String() string {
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
	campaignReportIndustryStatsFieldAbuseRate  = big.NewInt(1 << 0)
	campaignReportIndustryStatsFieldBounceRate = big.NewInt(1 << 1)
	campaignReportIndustryStatsFieldClickRate  = big.NewInt(1 << 2)
	campaignReportIndustryStatsFieldOpenRate   = big.NewInt(1 << 3)
	campaignReportIndustryStatsFieldType       = big.NewInt(1 << 4)
	campaignReportIndustryStatsFieldUnopenRate = big.NewInt(1 << 5)
	campaignReportIndustryStatsFieldUnsubRate  = big.NewInt(1 << 6)
)

// The average campaign statistics for your industry.
type CampaignReportIndustryStats struct {
	// The industry abuse rate.
	AbuseRate *float64 `json:"abuse_rate,omitempty" url:"abuse_rate,omitempty"`
	// The industry bounce rate.
	BounceRate *float64 `json:"bounce_rate,omitempty" url:"bounce_rate,omitempty"`
	// The industry click rate.
	ClickRate *float64 `json:"click_rate,omitempty" url:"click_rate,omitempty"`
	// The industry open rate.
	OpenRate *float64 `json:"open_rate,omitempty" url:"open_rate,omitempty"`
	// The type of business industry associated with your account. For example: retail, education, etc.
	Type *string `json:"type,omitempty" url:"type,omitempty"`
	// The industry unopened rate.
	UnopenRate *float64 `json:"unopen_rate,omitempty" url:"unopen_rate,omitempty"`
	// The industry unsubscribe rate.
	UnsubRate *float64 `json:"unsub_rate,omitempty" url:"unsub_rate,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignReportIndustryStats) GetAbuseRate() *float64 {
	if c == nil {
		return nil
	}
	return c.AbuseRate
}

func (c *CampaignReportIndustryStats) GetBounceRate() *float64 {
	if c == nil {
		return nil
	}
	return c.BounceRate
}

func (c *CampaignReportIndustryStats) GetClickRate() *float64 {
	if c == nil {
		return nil
	}
	return c.ClickRate
}

func (c *CampaignReportIndustryStats) GetOpenRate() *float64 {
	if c == nil {
		return nil
	}
	return c.OpenRate
}

func (c *CampaignReportIndustryStats) GetType() *string {
	if c == nil {
		return nil
	}
	return c.Type
}

func (c *CampaignReportIndustryStats) GetUnopenRate() *float64 {
	if c == nil {
		return nil
	}
	return c.UnopenRate
}

func (c *CampaignReportIndustryStats) GetUnsubRate() *float64 {
	if c == nil {
		return nil
	}
	return c.UnsubRate
}

func (c *CampaignReportIndustryStats) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignReportIndustryStats) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetAbuseRate sets the AbuseRate field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportIndustryStats) SetAbuseRate(abuseRate *float64) {
	c.AbuseRate = abuseRate
	c.require(campaignReportIndustryStatsFieldAbuseRate)
}

// SetBounceRate sets the BounceRate field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportIndustryStats) SetBounceRate(bounceRate *float64) {
	c.BounceRate = bounceRate
	c.require(campaignReportIndustryStatsFieldBounceRate)
}

// SetClickRate sets the ClickRate field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportIndustryStats) SetClickRate(clickRate *float64) {
	c.ClickRate = clickRate
	c.require(campaignReportIndustryStatsFieldClickRate)
}

// SetOpenRate sets the OpenRate field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportIndustryStats) SetOpenRate(openRate *float64) {
	c.OpenRate = openRate
	c.require(campaignReportIndustryStatsFieldOpenRate)
}

// SetType sets the Type field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportIndustryStats) SetType(type_ *string) {
	c.Type = type_
	c.require(campaignReportIndustryStatsFieldType)
}

// SetUnopenRate sets the UnopenRate field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportIndustryStats) SetUnopenRate(unopenRate *float64) {
	c.UnopenRate = unopenRate
	c.require(campaignReportIndustryStatsFieldUnopenRate)
}

// SetUnsubRate sets the UnsubRate field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportIndustryStats) SetUnsubRate(unsubRate *float64) {
	c.UnsubRate = unsubRate
	c.require(campaignReportIndustryStatsFieldUnsubRate)
}

func (c *CampaignReportIndustryStats) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignReportIndustryStats
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignReportIndustryStats(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignReportIndustryStats) MarshalJSON() ([]byte, error) {
	type embed CampaignReportIndustryStats
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignReportIndustryStats) String() string {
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
	campaignReportLinksItemFieldHref         = big.NewInt(1 << 0)
	campaignReportLinksItemFieldMethod       = big.NewInt(1 << 1)
	campaignReportLinksItemFieldRel          = big.NewInt(1 << 2)
	campaignReportLinksItemFieldSchema       = big.NewInt(1 << 3)
	campaignReportLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type CampaignReportLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *CampaignReportLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (c *CampaignReportLinksItem) GetHref() *string {
	if c == nil {
		return nil
	}
	return c.Href
}

func (c *CampaignReportLinksItem) GetMethod() *CampaignReportLinksItemMethod {
	if c == nil {
		return nil
	}
	return c.Method
}

func (c *CampaignReportLinksItem) GetRel() *string {
	if c == nil {
		return nil
	}
	return c.Rel
}

func (c *CampaignReportLinksItem) GetSchema() *string {
	if c == nil {
		return nil
	}
	return c.Schema
}

func (c *CampaignReportLinksItem) GetTargetSchema() *string {
	if c == nil {
		return nil
	}
	return c.TargetSchema
}

func (c *CampaignReportLinksItem) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignReportLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportLinksItem) SetHref(href *string) {
	c.Href = href
	c.require(campaignReportLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportLinksItem) SetMethod(method *CampaignReportLinksItemMethod) {
	c.Method = method
	c.require(campaignReportLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportLinksItem) SetRel(rel *string) {
	c.Rel = rel
	c.require(campaignReportLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportLinksItem) SetSchema(schema *string) {
	c.Schema = schema
	c.require(campaignReportLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportLinksItem) SetTargetSchema(targetSchema *string) {
	c.TargetSchema = targetSchema
	c.require(campaignReportLinksItemFieldTargetSchema)
}

func (c *CampaignReportLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignReportLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignReportLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignReportLinksItem) MarshalJSON() ([]byte, error) {
	type embed CampaignReportLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignReportLinksItem) String() string {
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
type CampaignReportLinksItemMethod string

const (
	CampaignReportLinksItemMethodGet     CampaignReportLinksItemMethod = "GET"
	CampaignReportLinksItemMethodPost    CampaignReportLinksItemMethod = "POST"
	CampaignReportLinksItemMethodPut     CampaignReportLinksItemMethod = "PUT"
	CampaignReportLinksItemMethodPatch   CampaignReportLinksItemMethod = "PATCH"
	CampaignReportLinksItemMethodDelete  CampaignReportLinksItemMethod = "DELETE"
	CampaignReportLinksItemMethodOptions CampaignReportLinksItemMethod = "OPTIONS"
	CampaignReportLinksItemMethodHead    CampaignReportLinksItemMethod = "HEAD"
)

func NewCampaignReportLinksItemMethodFromString(s string) (CampaignReportLinksItemMethod, error) {
	switch s {
	case "GET":
		return CampaignReportLinksItemMethodGet, nil
	case "POST":
		return CampaignReportLinksItemMethodPost, nil
	case "PUT":
		return CampaignReportLinksItemMethodPut, nil
	case "PATCH":
		return CampaignReportLinksItemMethodPatch, nil
	case "DELETE":
		return CampaignReportLinksItemMethodDelete, nil
	case "OPTIONS":
		return CampaignReportLinksItemMethodOptions, nil
	case "HEAD":
		return CampaignReportLinksItemMethodHead, nil
	}
	var t CampaignReportLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (c CampaignReportLinksItemMethod) Ptr() *CampaignReportLinksItemMethod {
	return &c
}

var (
	campaignReportListStatsFieldClickRate             = big.NewInt(1 << 0)
	campaignReportListStatsFieldOpenRate              = big.NewInt(1 << 1)
	campaignReportListStatsFieldProxyExcludedOpenRate = big.NewInt(1 << 2)
	campaignReportListStatsFieldSubRate               = big.NewInt(1 << 3)
	campaignReportListStatsFieldUnsubRate             = big.NewInt(1 << 4)
)

// The average campaign statistics for your list. This won't be present if we haven't calculated it yet for this list.
type CampaignReportListStats struct {
	// The average click rate (a percentage represented as a number between 0 and 100) per campaign for the list.
	ClickRate *float64 `json:"click_rate,omitempty" url:"click_rate,omitempty"`
	// The average unique open rate (a percentage represented as a number between 0 and 100) per campaign for the list.
	OpenRate *float64 `json:"open_rate,omitempty" url:"open_rate,omitempty"`
	// The average unique open rate (a percentage represented as a number between 0 and 100) per campaign for the list, excluding opens from email clients that use proxies.
	ProxyExcludedOpenRate *float64 `json:"proxy_excluded_open_rate,omitempty" url:"proxy_excluded_open_rate,omitempty"`
	// The average number of subscriptions per month for the list.
	SubRate *float64 `json:"sub_rate,omitempty" url:"sub_rate,omitempty"`
	// The average number of unsubscriptions per month for the list.
	UnsubRate *float64 `json:"unsub_rate,omitempty" url:"unsub_rate,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignReportListStats) GetClickRate() *float64 {
	if c == nil {
		return nil
	}
	return c.ClickRate
}

func (c *CampaignReportListStats) GetOpenRate() *float64 {
	if c == nil {
		return nil
	}
	return c.OpenRate
}

func (c *CampaignReportListStats) GetProxyExcludedOpenRate() *float64 {
	if c == nil {
		return nil
	}
	return c.ProxyExcludedOpenRate
}

func (c *CampaignReportListStats) GetSubRate() *float64 {
	if c == nil {
		return nil
	}
	return c.SubRate
}

func (c *CampaignReportListStats) GetUnsubRate() *float64 {
	if c == nil {
		return nil
	}
	return c.UnsubRate
}

func (c *CampaignReportListStats) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignReportListStats) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetClickRate sets the ClickRate field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportListStats) SetClickRate(clickRate *float64) {
	c.ClickRate = clickRate
	c.require(campaignReportListStatsFieldClickRate)
}

// SetOpenRate sets the OpenRate field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportListStats) SetOpenRate(openRate *float64) {
	c.OpenRate = openRate
	c.require(campaignReportListStatsFieldOpenRate)
}

// SetProxyExcludedOpenRate sets the ProxyExcludedOpenRate field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportListStats) SetProxyExcludedOpenRate(proxyExcludedOpenRate *float64) {
	c.ProxyExcludedOpenRate = proxyExcludedOpenRate
	c.require(campaignReportListStatsFieldProxyExcludedOpenRate)
}

// SetSubRate sets the SubRate field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportListStats) SetSubRate(subRate *float64) {
	c.SubRate = subRate
	c.require(campaignReportListStatsFieldSubRate)
}

// SetUnsubRate sets the UnsubRate field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportListStats) SetUnsubRate(unsubRate *float64) {
	c.UnsubRate = unsubRate
	c.require(campaignReportListStatsFieldUnsubRate)
}

func (c *CampaignReportListStats) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignReportListStats
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignReportListStats(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignReportListStats) MarshalJSON() ([]byte, error) {
	type embed CampaignReportListStats
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignReportListStats) String() string {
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
	campaignReportOpensFieldLastOpen                 = big.NewInt(1 << 0)
	campaignReportOpensFieldOpenRate                 = big.NewInt(1 << 1)
	campaignReportOpensFieldOpensTotal               = big.NewInt(1 << 2)
	campaignReportOpensFieldProxyExcludedOpenRate    = big.NewInt(1 << 3)
	campaignReportOpensFieldProxyExcludedOpens       = big.NewInt(1 << 4)
	campaignReportOpensFieldProxyExcludedUniqueOpens = big.NewInt(1 << 5)
	campaignReportOpensFieldUniqueOpens              = big.NewInt(1 << 6)
)

// An object describing the open activity for the campaign.
type CampaignReportOpens struct {
	// The date and time of the last recorded open in ISO 8601 format.
	LastOpen *time.Time `json:"last_open,omitempty" url:"last_open,omitempty"`
	// The number of unique opens for a campaign divided by the total number of successful deliveries.
	OpenRate *float64 `json:"open_rate,omitempty" url:"open_rate,omitempty"`
	// The total number of opens for a campaign.
	OpensTotal *int `json:"opens_total,omitempty" url:"opens_total,omitempty"`
	// The average unique open rate for a campaign, excluding opens from email clients that use proxies.
	ProxyExcludedOpenRate *float64 `json:"proxy_excluded_open_rate,omitempty" url:"proxy_excluded_open_rate,omitempty"`
	// The total number of opens for a campaign, excluding opens from email clients that use proxies.
	ProxyExcludedOpens *int `json:"proxy_excluded_opens,omitempty" url:"proxy_excluded_opens,omitempty"`
	// The total number of unique opens for a campaign, excluding opens from email clients that use proxies.
	ProxyExcludedUniqueOpens *int `json:"proxy_excluded_unique_opens,omitempty" url:"proxy_excluded_unique_opens,omitempty"`
	// The total number of unique opens for a campaign.
	UniqueOpens *int `json:"unique_opens,omitempty" url:"unique_opens,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignReportOpens) GetLastOpen() *time.Time {
	if c == nil {
		return nil
	}
	return c.LastOpen
}

func (c *CampaignReportOpens) GetOpenRate() *float64 {
	if c == nil {
		return nil
	}
	return c.OpenRate
}

func (c *CampaignReportOpens) GetOpensTotal() *int {
	if c == nil {
		return nil
	}
	return c.OpensTotal
}

func (c *CampaignReportOpens) GetProxyExcludedOpenRate() *float64 {
	if c == nil {
		return nil
	}
	return c.ProxyExcludedOpenRate
}

func (c *CampaignReportOpens) GetProxyExcludedOpens() *int {
	if c == nil {
		return nil
	}
	return c.ProxyExcludedOpens
}

func (c *CampaignReportOpens) GetProxyExcludedUniqueOpens() *int {
	if c == nil {
		return nil
	}
	return c.ProxyExcludedUniqueOpens
}

func (c *CampaignReportOpens) GetUniqueOpens() *int {
	if c == nil {
		return nil
	}
	return c.UniqueOpens
}

func (c *CampaignReportOpens) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignReportOpens) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetLastOpen sets the LastOpen field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportOpens) SetLastOpen(lastOpen *time.Time) {
	c.LastOpen = lastOpen
	c.require(campaignReportOpensFieldLastOpen)
}

// SetOpenRate sets the OpenRate field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportOpens) SetOpenRate(openRate *float64) {
	c.OpenRate = openRate
	c.require(campaignReportOpensFieldOpenRate)
}

// SetOpensTotal sets the OpensTotal field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportOpens) SetOpensTotal(opensTotal *int) {
	c.OpensTotal = opensTotal
	c.require(campaignReportOpensFieldOpensTotal)
}

// SetProxyExcludedOpenRate sets the ProxyExcludedOpenRate field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportOpens) SetProxyExcludedOpenRate(proxyExcludedOpenRate *float64) {
	c.ProxyExcludedOpenRate = proxyExcludedOpenRate
	c.require(campaignReportOpensFieldProxyExcludedOpenRate)
}

// SetProxyExcludedOpens sets the ProxyExcludedOpens field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportOpens) SetProxyExcludedOpens(proxyExcludedOpens *int) {
	c.ProxyExcludedOpens = proxyExcludedOpens
	c.require(campaignReportOpensFieldProxyExcludedOpens)
}

// SetProxyExcludedUniqueOpens sets the ProxyExcludedUniqueOpens field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportOpens) SetProxyExcludedUniqueOpens(proxyExcludedUniqueOpens *int) {
	c.ProxyExcludedUniqueOpens = proxyExcludedUniqueOpens
	c.require(campaignReportOpensFieldProxyExcludedUniqueOpens)
}

// SetUniqueOpens sets the UniqueOpens field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportOpens) SetUniqueOpens(uniqueOpens *int) {
	c.UniqueOpens = uniqueOpens
	c.require(campaignReportOpensFieldUniqueOpens)
}

func (c *CampaignReportOpens) UnmarshalJSON(data []byte) error {
	type embed CampaignReportOpens
	var unmarshaler = struct {
		embed
		LastOpen *internal.DateTime `json:"last_open,omitempty"`
	}{
		embed: embed(*c),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*c = CampaignReportOpens(unmarshaler.embed)
	c.LastOpen = unmarshaler.LastOpen.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignReportOpens) MarshalJSON() ([]byte, error) {
	type embed CampaignReportOpens
	var marshaler = struct {
		embed
		LastOpen *internal.DateTime `json:"last_open,omitempty"`
	}{
		embed:    embed(*c),
		LastOpen: internal.NewOptionalDateTime(c.LastOpen),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignReportOpens) String() string {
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
	campaignReportShareReportFieldSharePassword = big.NewInt(1 << 0)
	campaignReportShareReportFieldShareURL      = big.NewInt(1 << 1)
)

// The url and password for the [VIP report](https://mailchimp.com/help/share-a-campaign-report/).
type CampaignReportShareReport struct {
	// If password protected, the password for the VIP report.
	SharePassword *string `json:"share_password,omitempty" url:"share_password,omitempty"`
	// The URL for the VIP report.
	ShareURL *string `json:"share_url,omitempty" url:"share_url,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignReportShareReport) GetSharePassword() *string {
	if c == nil {
		return nil
	}
	return c.SharePassword
}

func (c *CampaignReportShareReport) GetShareURL() *string {
	if c == nil {
		return nil
	}
	return c.ShareURL
}

func (c *CampaignReportShareReport) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignReportShareReport) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetSharePassword sets the SharePassword field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportShareReport) SetSharePassword(sharePassword *string) {
	c.SharePassword = sharePassword
	c.require(campaignReportShareReportFieldSharePassword)
}

// SetShareURL sets the ShareURL field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportShareReport) SetShareURL(shareURL *string) {
	c.ShareURL = shareURL
	c.require(campaignReportShareReportFieldShareURL)
}

func (c *CampaignReportShareReport) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignReportShareReport
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignReportShareReport(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignReportShareReport) MarshalJSON() ([]byte, error) {
	type embed CampaignReportShareReport
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignReportShareReport) String() string {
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
	campaignReportTimeseriesItemFieldEmailsSent               = big.NewInt(1 << 0)
	campaignReportTimeseriesItemFieldProxyExcludedUniqueOpens = big.NewInt(1 << 1)
	campaignReportTimeseriesItemFieldRecipientsClicks         = big.NewInt(1 << 2)
	campaignReportTimeseriesItemFieldTimestamp                = big.NewInt(1 << 3)
	campaignReportTimeseriesItemFieldUniqueOpens              = big.NewInt(1 << 4)
)

type CampaignReportTimeseriesItem struct {
	// The number of emails sent in the timeseries.
	EmailsSent *int `json:"emails_sent,omitempty" url:"emails_sent,omitempty"`
	// The number of unique opens in the timeseries, excluding opens from email clients that use proxies.
	ProxyExcludedUniqueOpens *int `json:"proxy_excluded_unique_opens,omitempty" url:"proxy_excluded_unique_opens,omitempty"`
	// The number of clicks in the timeseries.
	RecipientsClicks *int `json:"recipients_clicks,omitempty" url:"recipients_clicks,omitempty"`
	// The date and time for the series in ISO 8601 format.
	Timestamp *time.Time `json:"timestamp,omitempty" url:"timestamp,omitempty"`
	// The number of unique opens in the timeseries.
	UniqueOpens *int `json:"unique_opens,omitempty" url:"unique_opens,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignReportTimeseriesItem) GetEmailsSent() *int {
	if c == nil {
		return nil
	}
	return c.EmailsSent
}

func (c *CampaignReportTimeseriesItem) GetProxyExcludedUniqueOpens() *int {
	if c == nil {
		return nil
	}
	return c.ProxyExcludedUniqueOpens
}

func (c *CampaignReportTimeseriesItem) GetRecipientsClicks() *int {
	if c == nil {
		return nil
	}
	return c.RecipientsClicks
}

func (c *CampaignReportTimeseriesItem) GetTimestamp() *time.Time {
	if c == nil {
		return nil
	}
	return c.Timestamp
}

func (c *CampaignReportTimeseriesItem) GetUniqueOpens() *int {
	if c == nil {
		return nil
	}
	return c.UniqueOpens
}

func (c *CampaignReportTimeseriesItem) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignReportTimeseriesItem) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetEmailsSent sets the EmailsSent field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportTimeseriesItem) SetEmailsSent(emailsSent *int) {
	c.EmailsSent = emailsSent
	c.require(campaignReportTimeseriesItemFieldEmailsSent)
}

// SetProxyExcludedUniqueOpens sets the ProxyExcludedUniqueOpens field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportTimeseriesItem) SetProxyExcludedUniqueOpens(proxyExcludedUniqueOpens *int) {
	c.ProxyExcludedUniqueOpens = proxyExcludedUniqueOpens
	c.require(campaignReportTimeseriesItemFieldProxyExcludedUniqueOpens)
}

// SetRecipientsClicks sets the RecipientsClicks field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportTimeseriesItem) SetRecipientsClicks(recipientsClicks *int) {
	c.RecipientsClicks = recipientsClicks
	c.require(campaignReportTimeseriesItemFieldRecipientsClicks)
}

// SetTimestamp sets the Timestamp field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportTimeseriesItem) SetTimestamp(timestamp *time.Time) {
	c.Timestamp = timestamp
	c.require(campaignReportTimeseriesItemFieldTimestamp)
}

// SetUniqueOpens sets the UniqueOpens field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportTimeseriesItem) SetUniqueOpens(uniqueOpens *int) {
	c.UniqueOpens = uniqueOpens
	c.require(campaignReportTimeseriesItemFieldUniqueOpens)
}

func (c *CampaignReportTimeseriesItem) UnmarshalJSON(data []byte) error {
	type embed CampaignReportTimeseriesItem
	var unmarshaler = struct {
		embed
		Timestamp *internal.DateTime `json:"timestamp,omitempty"`
	}{
		embed: embed(*c),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*c = CampaignReportTimeseriesItem(unmarshaler.embed)
	c.Timestamp = unmarshaler.Timestamp.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignReportTimeseriesItem) MarshalJSON() ([]byte, error) {
	type embed CampaignReportTimeseriesItem
	var marshaler = struct {
		embed
		Timestamp *internal.DateTime `json:"timestamp,omitempty"`
	}{
		embed:     embed(*c),
		Timestamp: internal.NewOptionalDateTime(c.Timestamp),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignReportTimeseriesItem) String() string {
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
	campaignReportTimewarpItemFieldBounces      = big.NewInt(1 << 0)
	campaignReportTimewarpItemFieldClicks       = big.NewInt(1 << 1)
	campaignReportTimewarpItemFieldGmtOffset    = big.NewInt(1 << 2)
	campaignReportTimewarpItemFieldLastClick    = big.NewInt(1 << 3)
	campaignReportTimewarpItemFieldLastOpen     = big.NewInt(1 << 4)
	campaignReportTimewarpItemFieldOpens        = big.NewInt(1 << 5)
	campaignReportTimewarpItemFieldUniqueClicks = big.NewInt(1 << 6)
	campaignReportTimewarpItemFieldUniqueOpens  = big.NewInt(1 << 7)
)

type CampaignReportTimewarpItem struct {
	// The number of bounces.
	Bounces *int `json:"bounces,omitempty" url:"bounces,omitempty"`
	// The number of clicks.
	Clicks *int `json:"clicks,omitempty" url:"clicks,omitempty"`
	// For campaigns sent with timewarp, the time zone group the member is apart of.
	GmtOffset *int `json:"gmt_offset,omitempty" url:"gmt_offset,omitempty"`
	// The date and time of the last click in ISO 8601 format.
	LastClick *time.Time `json:"last_click,omitempty" url:"last_click,omitempty"`
	// The date and time of the last open in ISO 8601 format.
	LastOpen *time.Time `json:"last_open,omitempty" url:"last_open,omitempty"`
	// The number of opens.
	Opens *int `json:"opens,omitempty" url:"opens,omitempty"`
	// The number of unique clicks.
	UniqueClicks *int `json:"unique_clicks,omitempty" url:"unique_clicks,omitempty"`
	// The number of unique opens.
	UniqueOpens *int `json:"unique_opens,omitempty" url:"unique_opens,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignReportTimewarpItem) GetBounces() *int {
	if c == nil {
		return nil
	}
	return c.Bounces
}

func (c *CampaignReportTimewarpItem) GetClicks() *int {
	if c == nil {
		return nil
	}
	return c.Clicks
}

func (c *CampaignReportTimewarpItem) GetGmtOffset() *int {
	if c == nil {
		return nil
	}
	return c.GmtOffset
}

func (c *CampaignReportTimewarpItem) GetLastClick() *time.Time {
	if c == nil {
		return nil
	}
	return c.LastClick
}

func (c *CampaignReportTimewarpItem) GetLastOpen() *time.Time {
	if c == nil {
		return nil
	}
	return c.LastOpen
}

func (c *CampaignReportTimewarpItem) GetOpens() *int {
	if c == nil {
		return nil
	}
	return c.Opens
}

func (c *CampaignReportTimewarpItem) GetUniqueClicks() *int {
	if c == nil {
		return nil
	}
	return c.UniqueClicks
}

func (c *CampaignReportTimewarpItem) GetUniqueOpens() *int {
	if c == nil {
		return nil
	}
	return c.UniqueOpens
}

func (c *CampaignReportTimewarpItem) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignReportTimewarpItem) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetBounces sets the Bounces field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportTimewarpItem) SetBounces(bounces *int) {
	c.Bounces = bounces
	c.require(campaignReportTimewarpItemFieldBounces)
}

// SetClicks sets the Clicks field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportTimewarpItem) SetClicks(clicks *int) {
	c.Clicks = clicks
	c.require(campaignReportTimewarpItemFieldClicks)
}

// SetGmtOffset sets the GmtOffset field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportTimewarpItem) SetGmtOffset(gmtOffset *int) {
	c.GmtOffset = gmtOffset
	c.require(campaignReportTimewarpItemFieldGmtOffset)
}

// SetLastClick sets the LastClick field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportTimewarpItem) SetLastClick(lastClick *time.Time) {
	c.LastClick = lastClick
	c.require(campaignReportTimewarpItemFieldLastClick)
}

// SetLastOpen sets the LastOpen field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportTimewarpItem) SetLastOpen(lastOpen *time.Time) {
	c.LastOpen = lastOpen
	c.require(campaignReportTimewarpItemFieldLastOpen)
}

// SetOpens sets the Opens field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportTimewarpItem) SetOpens(opens *int) {
	c.Opens = opens
	c.require(campaignReportTimewarpItemFieldOpens)
}

// SetUniqueClicks sets the UniqueClicks field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportTimewarpItem) SetUniqueClicks(uniqueClicks *int) {
	c.UniqueClicks = uniqueClicks
	c.require(campaignReportTimewarpItemFieldUniqueClicks)
}

// SetUniqueOpens sets the UniqueOpens field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportTimewarpItem) SetUniqueOpens(uniqueOpens *int) {
	c.UniqueOpens = uniqueOpens
	c.require(campaignReportTimewarpItemFieldUniqueOpens)
}

func (c *CampaignReportTimewarpItem) UnmarshalJSON(data []byte) error {
	type embed CampaignReportTimewarpItem
	var unmarshaler = struct {
		embed
		LastClick *internal.DateTime `json:"last_click,omitempty"`
		LastOpen  *internal.DateTime `json:"last_open,omitempty"`
	}{
		embed: embed(*c),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*c = CampaignReportTimewarpItem(unmarshaler.embed)
	c.LastClick = unmarshaler.LastClick.TimePtr()
	c.LastOpen = unmarshaler.LastOpen.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignReportTimewarpItem) MarshalJSON() ([]byte, error) {
	type embed CampaignReportTimewarpItem
	var marshaler = struct {
		embed
		LastClick *internal.DateTime `json:"last_click,omitempty"`
		LastOpen  *internal.DateTime `json:"last_open,omitempty"`
	}{
		embed:     embed(*c),
		LastClick: internal.NewOptionalDateTime(c.LastClick),
		LastOpen:  internal.NewOptionalDateTime(c.LastOpen),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignReportTimewarpItem) String() string {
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
	clickDetailMemberFieldLinks         = big.NewInt(1 << 0)
	clickDetailMemberFieldCampaignID    = big.NewInt(1 << 1)
	clickDetailMemberFieldClicks        = big.NewInt(1 << 2)
	clickDetailMemberFieldContactStatus = big.NewInt(1 << 3)
	clickDetailMemberFieldEmailAddress  = big.NewInt(1 << 4)
	clickDetailMemberFieldEmailID       = big.NewInt(1 << 5)
	clickDetailMemberFieldListID        = big.NewInt(1 << 6)
	clickDetailMemberFieldListIsActive  = big.NewInt(1 << 7)
	clickDetailMemberFieldMergeFields   = big.NewInt(1 << 8)
	clickDetailMemberFieldUrlId         = big.NewInt(1 << 9)
	clickDetailMemberFieldVip           = big.NewInt(1 << 10)
)

// A subscriber who clicked a specific URL in a specific campaign.
type ClickDetailMember struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*ClickDetailMemberLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// The campaign id.
	CampaignID *string `json:"campaign_id,omitempty" url:"campaign_id,omitempty"`
	// The total number of times the subscriber clicked on the link.
	Clicks *int `json:"clicks,omitempty" url:"clicks,omitempty"`
	// The status of the member, namely if they are subscribed, unsubscribed, deleted, non-subscribed, transactional, pending, or need reconfirmation.
	ContactStatus *string `json:"contact_status,omitempty" url:"contact_status,omitempty"`
	// Email address for a subscriber.
	EmailAddress *string `json:"email_address,omitempty" url:"email_address,omitempty"`
	// The MD5 hash of the lowercase version of the list member's email address.
	EmailID *string `json:"email_id,omitempty" url:"email_id,omitempty"`
	// The list id.
	ListID *string `json:"list_id,omitempty" url:"list_id,omitempty"`
	// The status of the list used, namely if it's deleted or disabled.
	ListIsActive *bool `json:"list_is_active,omitempty" url:"list_is_active,omitempty"`
	// A dictionary of merge fields where the keys are the merge tags. See the [Merge Fields documentation](https://mailchimp.com/developer/marketing/docs/merge-fields/#structure) for more about the structure.
	MergeFields map[string]*ClickDetailMemberMergeFieldsValue `json:"merge_fields,omitempty" url:"merge_fields,omitempty"`
	// The id for the tracked URL in the campaign.
	UrlId *string `json:"url_id,omitempty" url:"url_id,omitempty"`
	// [VIP status](https://mailchimp.com/help/designate-and-send-to-vip-contacts/) for subscriber.
	Vip *bool `json:"vip,omitempty" url:"vip,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *ClickDetailMember) GetLinks() []*ClickDetailMemberLinksItem {
	if c == nil {
		return nil
	}
	return c.Links
}

func (c *ClickDetailMember) GetCampaignID() *string {
	if c == nil {
		return nil
	}
	return c.CampaignID
}

func (c *ClickDetailMember) GetClicks() *int {
	if c == nil {
		return nil
	}
	return c.Clicks
}

func (c *ClickDetailMember) GetContactStatus() *string {
	if c == nil {
		return nil
	}
	return c.ContactStatus
}

func (c *ClickDetailMember) GetEmailAddress() *string {
	if c == nil {
		return nil
	}
	return c.EmailAddress
}

func (c *ClickDetailMember) GetEmailID() *string {
	if c == nil {
		return nil
	}
	return c.EmailID
}

func (c *ClickDetailMember) GetListID() *string {
	if c == nil {
		return nil
	}
	return c.ListID
}

func (c *ClickDetailMember) GetListIsActive() *bool {
	if c == nil {
		return nil
	}
	return c.ListIsActive
}

func (c *ClickDetailMember) GetMergeFields() map[string]*ClickDetailMemberMergeFieldsValue {
	if c == nil {
		return nil
	}
	return c.MergeFields
}

func (c *ClickDetailMember) GetUrlId() *string {
	if c == nil {
		return nil
	}
	return c.UrlId
}

func (c *ClickDetailMember) GetVip() *bool {
	if c == nil {
		return nil
	}
	return c.Vip
}

func (c *ClickDetailMember) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *ClickDetailMember) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ClickDetailMember) SetLinks(links []*ClickDetailMemberLinksItem) {
	c.Links = links
	c.require(clickDetailMemberFieldLinks)
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ClickDetailMember) SetCampaignID(campaignID *string) {
	c.CampaignID = campaignID
	c.require(clickDetailMemberFieldCampaignID)
}

// SetClicks sets the Clicks field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ClickDetailMember) SetClicks(clicks *int) {
	c.Clicks = clicks
	c.require(clickDetailMemberFieldClicks)
}

// SetContactStatus sets the ContactStatus field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ClickDetailMember) SetContactStatus(contactStatus *string) {
	c.ContactStatus = contactStatus
	c.require(clickDetailMemberFieldContactStatus)
}

// SetEmailAddress sets the EmailAddress field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ClickDetailMember) SetEmailAddress(emailAddress *string) {
	c.EmailAddress = emailAddress
	c.require(clickDetailMemberFieldEmailAddress)
}

// SetEmailID sets the EmailID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ClickDetailMember) SetEmailID(emailID *string) {
	c.EmailID = emailID
	c.require(clickDetailMemberFieldEmailID)
}

// SetListID sets the ListID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ClickDetailMember) SetListID(listID *string) {
	c.ListID = listID
	c.require(clickDetailMemberFieldListID)
}

// SetListIsActive sets the ListIsActive field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ClickDetailMember) SetListIsActive(listIsActive *bool) {
	c.ListIsActive = listIsActive
	c.require(clickDetailMemberFieldListIsActive)
}

// SetMergeFields sets the MergeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ClickDetailMember) SetMergeFields(mergeFields map[string]*ClickDetailMemberMergeFieldsValue) {
	c.MergeFields = mergeFields
	c.require(clickDetailMemberFieldMergeFields)
}

// SetUrlId sets the UrlId field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ClickDetailMember) SetUrlId(urlId *string) {
	c.UrlId = urlId
	c.require(clickDetailMemberFieldUrlId)
}

// SetVip sets the Vip field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ClickDetailMember) SetVip(vip *bool) {
	c.Vip = vip
	c.require(clickDetailMemberFieldVip)
}

func (c *ClickDetailMember) UnmarshalJSON(data []byte) error {
	type unmarshaler ClickDetailMember
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = ClickDetailMember(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *ClickDetailMember) MarshalJSON() ([]byte, error) {
	type embed ClickDetailMember
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *ClickDetailMember) String() string {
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
	clickDetailMemberLinksItemFieldHref         = big.NewInt(1 << 0)
	clickDetailMemberLinksItemFieldMethod       = big.NewInt(1 << 1)
	clickDetailMemberLinksItemFieldRel          = big.NewInt(1 << 2)
	clickDetailMemberLinksItemFieldSchema       = big.NewInt(1 << 3)
	clickDetailMemberLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type ClickDetailMemberLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *ClickDetailMemberLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (c *ClickDetailMemberLinksItem) GetHref() *string {
	if c == nil {
		return nil
	}
	return c.Href
}

func (c *ClickDetailMemberLinksItem) GetMethod() *ClickDetailMemberLinksItemMethod {
	if c == nil {
		return nil
	}
	return c.Method
}

func (c *ClickDetailMemberLinksItem) GetRel() *string {
	if c == nil {
		return nil
	}
	return c.Rel
}

func (c *ClickDetailMemberLinksItem) GetSchema() *string {
	if c == nil {
		return nil
	}
	return c.Schema
}

func (c *ClickDetailMemberLinksItem) GetTargetSchema() *string {
	if c == nil {
		return nil
	}
	return c.TargetSchema
}

func (c *ClickDetailMemberLinksItem) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *ClickDetailMemberLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ClickDetailMemberLinksItem) SetHref(href *string) {
	c.Href = href
	c.require(clickDetailMemberLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ClickDetailMemberLinksItem) SetMethod(method *ClickDetailMemberLinksItemMethod) {
	c.Method = method
	c.require(clickDetailMemberLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ClickDetailMemberLinksItem) SetRel(rel *string) {
	c.Rel = rel
	c.require(clickDetailMemberLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ClickDetailMemberLinksItem) SetSchema(schema *string) {
	c.Schema = schema
	c.require(clickDetailMemberLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ClickDetailMemberLinksItem) SetTargetSchema(targetSchema *string) {
	c.TargetSchema = targetSchema
	c.require(clickDetailMemberLinksItemFieldTargetSchema)
}

func (c *ClickDetailMemberLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ClickDetailMemberLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = ClickDetailMemberLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *ClickDetailMemberLinksItem) MarshalJSON() ([]byte, error) {
	type embed ClickDetailMemberLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *ClickDetailMemberLinksItem) String() string {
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
type ClickDetailMemberLinksItemMethod string

const (
	ClickDetailMemberLinksItemMethodGet     ClickDetailMemberLinksItemMethod = "GET"
	ClickDetailMemberLinksItemMethodPost    ClickDetailMemberLinksItemMethod = "POST"
	ClickDetailMemberLinksItemMethodPut     ClickDetailMemberLinksItemMethod = "PUT"
	ClickDetailMemberLinksItemMethodPatch   ClickDetailMemberLinksItemMethod = "PATCH"
	ClickDetailMemberLinksItemMethodDelete  ClickDetailMemberLinksItemMethod = "DELETE"
	ClickDetailMemberLinksItemMethodOptions ClickDetailMemberLinksItemMethod = "OPTIONS"
	ClickDetailMemberLinksItemMethodHead    ClickDetailMemberLinksItemMethod = "HEAD"
)

func NewClickDetailMemberLinksItemMethodFromString(s string) (ClickDetailMemberLinksItemMethod, error) {
	switch s {
	case "GET":
		return ClickDetailMemberLinksItemMethodGet, nil
	case "POST":
		return ClickDetailMemberLinksItemMethodPost, nil
	case "PUT":
		return ClickDetailMemberLinksItemMethodPut, nil
	case "PATCH":
		return ClickDetailMemberLinksItemMethodPatch, nil
	case "DELETE":
		return ClickDetailMemberLinksItemMethodDelete, nil
	case "OPTIONS":
		return ClickDetailMemberLinksItemMethodOptions, nil
	case "HEAD":
		return ClickDetailMemberLinksItemMethodHead, nil
	}
	var t ClickDetailMemberLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (c ClickDetailMemberLinksItemMethod) Ptr() *ClickDetailMemberLinksItemMethod {
	return &c
}

// This object's keys are merge tags (like FNAME). It's values are the values to be added to the merge field.
type ClickDetailMemberMergeFieldsValue struct {
	ClickDetailMemberMergeFieldsValueAddr1 *ClickDetailMemberMergeFieldsValueAddr1
	String                                 string
	Double                                 float64

	typ string
}

func (c *ClickDetailMemberMergeFieldsValue) GetClickDetailMemberMergeFieldsValueAddr1() *ClickDetailMemberMergeFieldsValueAddr1 {
	if c == nil {
		return nil
	}
	return c.ClickDetailMemberMergeFieldsValueAddr1
}

func (c *ClickDetailMemberMergeFieldsValue) GetString() string {
	if c == nil {
		return ""
	}
	return c.String
}

func (c *ClickDetailMemberMergeFieldsValue) GetDouble() float64 {
	if c == nil {
		return 0
	}
	return c.Double
}

func (c *ClickDetailMemberMergeFieldsValue) UnmarshalJSON(data []byte) error {
	if internal.MatchesObjectKeys(data, []string{"addr1", "addr2", "city", "state", "zip", "country"}, []string{"addr1", "city", "state", "zip"}) {
		valueClickDetailMemberMergeFieldsValueAddr1 := new(ClickDetailMemberMergeFieldsValueAddr1)
		if err := json.Unmarshal(data, &valueClickDetailMemberMergeFieldsValueAddr1); err == nil {
			c.typ = "ClickDetailMemberMergeFieldsValueAddr1"
			c.ClickDetailMemberMergeFieldsValueAddr1 = valueClickDetailMemberMergeFieldsValueAddr1
			return nil
		}
	}
	var valueString string
	if err := json.Unmarshal(data, &valueString); err == nil {
		c.typ = "String"
		c.String = valueString
		return nil
	}
	var valueDouble float64
	if err := json.Unmarshal(data, &valueDouble); err == nil {
		c.typ = "Double"
		c.Double = valueDouble
		return nil
	}
	if internal.HasObjectKeys(data, []string{"addr1", "city", "state", "zip"}) {
		valueClickDetailMemberMergeFieldsValueAddr1 := new(ClickDetailMemberMergeFieldsValueAddr1)
		if err := json.Unmarshal(data, &valueClickDetailMemberMergeFieldsValueAddr1); err == nil {
			c.typ = "ClickDetailMemberMergeFieldsValueAddr1"
			c.ClickDetailMemberMergeFieldsValueAddr1 = valueClickDetailMemberMergeFieldsValueAddr1
			return nil
		}
	}
	valueClickDetailMemberMergeFieldsValueAddr1 := new(ClickDetailMemberMergeFieldsValueAddr1)
	if err := json.Unmarshal(data, &valueClickDetailMemberMergeFieldsValueAddr1); err == nil {
		c.typ = "ClickDetailMemberMergeFieldsValueAddr1"
		c.ClickDetailMemberMergeFieldsValueAddr1 = valueClickDetailMemberMergeFieldsValueAddr1
		return nil
	}
	return fmt.Errorf("%s cannot be deserialized as a %T", data, c)
}

func (c ClickDetailMemberMergeFieldsValue) MarshalJSON() ([]byte, error) {
	if c.typ == "ClickDetailMemberMergeFieldsValueAddr1" || c.ClickDetailMemberMergeFieldsValueAddr1 != nil {
		return json.Marshal(c.ClickDetailMemberMergeFieldsValueAddr1)
	}
	if c.typ == "String" || c.String != "" {
		return json.Marshal(c.String)
	}
	if c.typ == "Double" || c.Double != 0 {
		return json.Marshal(c.Double)
	}
	return nil, fmt.Errorf("type %T does not include a non-empty union type", c)
}

type ClickDetailMemberMergeFieldsValueVisitor interface {
	VisitClickDetailMemberMergeFieldsValueAddr1(*ClickDetailMemberMergeFieldsValueAddr1) error
	VisitString(string) error
	VisitDouble(float64) error
}

func (c *ClickDetailMemberMergeFieldsValue) Accept(visitor ClickDetailMemberMergeFieldsValueVisitor) error {
	if c.typ == "ClickDetailMemberMergeFieldsValueAddr1" || c.ClickDetailMemberMergeFieldsValueAddr1 != nil {
		return visitor.VisitClickDetailMemberMergeFieldsValueAddr1(c.ClickDetailMemberMergeFieldsValueAddr1)
	}
	if c.typ == "String" || c.String != "" {
		return visitor.VisitString(c.String)
	}
	if c.typ == "Double" || c.Double != 0 {
		return visitor.VisitDouble(c.Double)
	}
	return fmt.Errorf("type %T does not include a non-empty union type", c)
}

var (
	clickDetailMemberMergeFieldsValueAddr1FieldAddr1   = big.NewInt(1 << 0)
	clickDetailMemberMergeFieldsValueAddr1FieldAddr2   = big.NewInt(1 << 1)
	clickDetailMemberMergeFieldsValueAddr1FieldCity    = big.NewInt(1 << 2)
	clickDetailMemberMergeFieldsValueAddr1FieldState   = big.NewInt(1 << 3)
	clickDetailMemberMergeFieldsValueAddr1FieldZip     = big.NewInt(1 << 4)
	clickDetailMemberMergeFieldsValueAddr1FieldCountry = big.NewInt(1 << 5)
)

type ClickDetailMemberMergeFieldsValueAddr1 struct {
	Addr1   string  `json:"addr1" url:"addr1"`
	Addr2   *string `json:"addr2,omitempty" url:"addr2,omitempty"`
	City    string  `json:"city" url:"city"`
	State   string  `json:"state" url:"state"`
	Zip     string  `json:"zip" url:"zip"`
	Country *string `json:"country,omitempty" url:"country,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *ClickDetailMemberMergeFieldsValueAddr1) GetAddr1() string {
	if c == nil {
		return ""
	}
	return c.Addr1
}

func (c *ClickDetailMemberMergeFieldsValueAddr1) GetAddr2() *string {
	if c == nil {
		return nil
	}
	return c.Addr2
}

func (c *ClickDetailMemberMergeFieldsValueAddr1) GetCity() string {
	if c == nil {
		return ""
	}
	return c.City
}

func (c *ClickDetailMemberMergeFieldsValueAddr1) GetState() string {
	if c == nil {
		return ""
	}
	return c.State
}

func (c *ClickDetailMemberMergeFieldsValueAddr1) GetZip() string {
	if c == nil {
		return ""
	}
	return c.Zip
}

func (c *ClickDetailMemberMergeFieldsValueAddr1) GetCountry() *string {
	if c == nil {
		return nil
	}
	return c.Country
}

func (c *ClickDetailMemberMergeFieldsValueAddr1) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *ClickDetailMemberMergeFieldsValueAddr1) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetAddr1 sets the Addr1 field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ClickDetailMemberMergeFieldsValueAddr1) SetAddr1(addr1 string) {
	c.Addr1 = addr1
	c.require(clickDetailMemberMergeFieldsValueAddr1FieldAddr1)
}

// SetAddr2 sets the Addr2 field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ClickDetailMemberMergeFieldsValueAddr1) SetAddr2(addr2 *string) {
	c.Addr2 = addr2
	c.require(clickDetailMemberMergeFieldsValueAddr1FieldAddr2)
}

// SetCity sets the City field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ClickDetailMemberMergeFieldsValueAddr1) SetCity(city string) {
	c.City = city
	c.require(clickDetailMemberMergeFieldsValueAddr1FieldCity)
}

// SetState sets the State field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ClickDetailMemberMergeFieldsValueAddr1) SetState(state string) {
	c.State = state
	c.require(clickDetailMemberMergeFieldsValueAddr1FieldState)
}

// SetZip sets the Zip field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ClickDetailMemberMergeFieldsValueAddr1) SetZip(zip string) {
	c.Zip = zip
	c.require(clickDetailMemberMergeFieldsValueAddr1FieldZip)
}

// SetCountry sets the Country field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ClickDetailMemberMergeFieldsValueAddr1) SetCountry(country *string) {
	c.Country = country
	c.require(clickDetailMemberMergeFieldsValueAddr1FieldCountry)
}

func (c *ClickDetailMemberMergeFieldsValueAddr1) UnmarshalJSON(data []byte) error {
	type unmarshaler ClickDetailMemberMergeFieldsValueAddr1
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = ClickDetailMemberMergeFieldsValueAddr1(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *ClickDetailMemberMergeFieldsValueAddr1) MarshalJSON() ([]byte, error) {
	type embed ClickDetailMemberMergeFieldsValueAddr1
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *ClickDetailMemberMergeFieldsValueAddr1) String() string {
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
	clickDetailReportFieldLinks                 = big.NewInt(1 << 0)
	clickDetailReportFieldAbSplit               = big.NewInt(1 << 1)
	clickDetailReportFieldCampaignID            = big.NewInt(1 << 2)
	clickDetailReportFieldClickPercentage       = big.NewInt(1 << 3)
	clickDetailReportFieldID                    = big.NewInt(1 << 4)
	clickDetailReportFieldLastClick             = big.NewInt(1 << 5)
	clickDetailReportFieldTotalClicks           = big.NewInt(1 << 6)
	clickDetailReportFieldUniqueClickPercentage = big.NewInt(1 << 7)
	clickDetailReportFieldUniqueClicks          = big.NewInt(1 << 8)
	clickDetailReportFieldURL                   = big.NewInt(1 << 9)
)

// A report of links clicked in a specific campaign.
type ClickDetailReport struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*ClickDetailReportLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// A breakdown of clicks by different groups of an A/B Split campaign. Does not return information about Multivariate Campaigns.
	AbSplit *ClickDetailReportAbSplit `json:"ab_split,omitempty" url:"ab_split,omitempty"`
	// The campaign id.
	CampaignID *string `json:"campaign_id,omitempty" url:"campaign_id,omitempty"`
	// The percentage of total clicks a link generated for a campaign.
	ClickPercentage *float64 `json:"click_percentage,omitempty" url:"click_percentage,omitempty"`
	// The unique id for the link.
	ID *string `json:"id,omitempty" url:"id,omitempty"`
	// The date and time for the last recorded click for a link in ISO 8601 format.
	LastClick *time.Time `json:"last_click,omitempty" url:"last_click,omitempty"`
	// The number of total clicks for a link.
	TotalClicks *int `json:"total_clicks,omitempty" url:"total_clicks,omitempty"`
	// The percentage of unique clicks a link generated for a campaign.
	UniqueClickPercentage *float64 `json:"unique_click_percentage,omitempty" url:"unique_click_percentage,omitempty"`
	// Number of unique clicks for a link.
	UniqueClicks *int `json:"unique_clicks,omitempty" url:"unique_clicks,omitempty"`
	// The URL for the link in the campaign.
	URL *string `json:"url,omitempty" url:"url,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *ClickDetailReport) GetLinks() []*ClickDetailReportLinksItem {
	if c == nil {
		return nil
	}
	return c.Links
}

func (c *ClickDetailReport) GetAbSplit() *ClickDetailReportAbSplit {
	if c == nil {
		return nil
	}
	return c.AbSplit
}

func (c *ClickDetailReport) GetCampaignID() *string {
	if c == nil {
		return nil
	}
	return c.CampaignID
}

func (c *ClickDetailReport) GetClickPercentage() *float64 {
	if c == nil {
		return nil
	}
	return c.ClickPercentage
}

func (c *ClickDetailReport) GetID() *string {
	if c == nil {
		return nil
	}
	return c.ID
}

func (c *ClickDetailReport) GetLastClick() *time.Time {
	if c == nil {
		return nil
	}
	return c.LastClick
}

func (c *ClickDetailReport) GetTotalClicks() *int {
	if c == nil {
		return nil
	}
	return c.TotalClicks
}

func (c *ClickDetailReport) GetUniqueClickPercentage() *float64 {
	if c == nil {
		return nil
	}
	return c.UniqueClickPercentage
}

func (c *ClickDetailReport) GetUniqueClicks() *int {
	if c == nil {
		return nil
	}
	return c.UniqueClicks
}

func (c *ClickDetailReport) GetURL() *string {
	if c == nil {
		return nil
	}
	return c.URL
}

func (c *ClickDetailReport) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *ClickDetailReport) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ClickDetailReport) SetLinks(links []*ClickDetailReportLinksItem) {
	c.Links = links
	c.require(clickDetailReportFieldLinks)
}

// SetAbSplit sets the AbSplit field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ClickDetailReport) SetAbSplit(abSplit *ClickDetailReportAbSplit) {
	c.AbSplit = abSplit
	c.require(clickDetailReportFieldAbSplit)
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ClickDetailReport) SetCampaignID(campaignID *string) {
	c.CampaignID = campaignID
	c.require(clickDetailReportFieldCampaignID)
}

// SetClickPercentage sets the ClickPercentage field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ClickDetailReport) SetClickPercentage(clickPercentage *float64) {
	c.ClickPercentage = clickPercentage
	c.require(clickDetailReportFieldClickPercentage)
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ClickDetailReport) SetID(id *string) {
	c.ID = id
	c.require(clickDetailReportFieldID)
}

// SetLastClick sets the LastClick field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ClickDetailReport) SetLastClick(lastClick *time.Time) {
	c.LastClick = lastClick
	c.require(clickDetailReportFieldLastClick)
}

// SetTotalClicks sets the TotalClicks field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ClickDetailReport) SetTotalClicks(totalClicks *int) {
	c.TotalClicks = totalClicks
	c.require(clickDetailReportFieldTotalClicks)
}

// SetUniqueClickPercentage sets the UniqueClickPercentage field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ClickDetailReport) SetUniqueClickPercentage(uniqueClickPercentage *float64) {
	c.UniqueClickPercentage = uniqueClickPercentage
	c.require(clickDetailReportFieldUniqueClickPercentage)
}

// SetUniqueClicks sets the UniqueClicks field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ClickDetailReport) SetUniqueClicks(uniqueClicks *int) {
	c.UniqueClicks = uniqueClicks
	c.require(clickDetailReportFieldUniqueClicks)
}

// SetURL sets the URL field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ClickDetailReport) SetURL(url *string) {
	c.URL = url
	c.require(clickDetailReportFieldURL)
}

func (c *ClickDetailReport) UnmarshalJSON(data []byte) error {
	type embed ClickDetailReport
	var unmarshaler = struct {
		embed
		LastClick *internal.DateTime `json:"last_click,omitempty"`
	}{
		embed: embed(*c),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*c = ClickDetailReport(unmarshaler.embed)
	c.LastClick = unmarshaler.LastClick.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *ClickDetailReport) MarshalJSON() ([]byte, error) {
	type embed ClickDetailReport
	var marshaler = struct {
		embed
		LastClick *internal.DateTime `json:"last_click,omitempty"`
	}{
		embed:     embed(*c),
		LastClick: internal.NewOptionalDateTime(c.LastClick),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *ClickDetailReport) String() string {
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
	clickDetailReportAbSplitFieldA = big.NewInt(1 << 0)
	clickDetailReportAbSplitFieldB = big.NewInt(1 << 1)
)

// A breakdown of clicks by different groups of an A/B Split campaign. Does not return information about Multivariate Campaigns.
type ClickDetailReportAbSplit struct {
	// Stats for Group A.
	A *ClickDetailReportAbSplitA `json:"a,omitempty" url:"a,omitempty"`
	// Stats for Group B.
	B *ClickDetailReportAbSplitB `json:"b,omitempty" url:"b,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *ClickDetailReportAbSplit) GetA() *ClickDetailReportAbSplitA {
	if c == nil {
		return nil
	}
	return c.A
}

func (c *ClickDetailReportAbSplit) GetB() *ClickDetailReportAbSplitB {
	if c == nil {
		return nil
	}
	return c.B
}

func (c *ClickDetailReportAbSplit) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *ClickDetailReportAbSplit) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetA sets the A field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ClickDetailReportAbSplit) SetA(a *ClickDetailReportAbSplitA) {
	c.A = a
	c.require(clickDetailReportAbSplitFieldA)
}

// SetB sets the B field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ClickDetailReportAbSplit) SetB(b *ClickDetailReportAbSplitB) {
	c.B = b
	c.require(clickDetailReportAbSplitFieldB)
}

func (c *ClickDetailReportAbSplit) UnmarshalJSON(data []byte) error {
	type unmarshaler ClickDetailReportAbSplit
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = ClickDetailReportAbSplit(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *ClickDetailReportAbSplit) MarshalJSON() ([]byte, error) {
	type embed ClickDetailReportAbSplit
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *ClickDetailReportAbSplit) String() string {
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
	clickDetailReportAbSplitAFieldClickPercentageA       = big.NewInt(1 << 0)
	clickDetailReportAbSplitAFieldTotalClicksA           = big.NewInt(1 << 1)
	clickDetailReportAbSplitAFieldUniqueClickPercentageA = big.NewInt(1 << 2)
	clickDetailReportAbSplitAFieldUniqueClicksA          = big.NewInt(1 << 3)
)

// Stats for Group A.
type ClickDetailReportAbSplitA struct {
	// The percentage of total clicks for Group A.
	ClickPercentageA *float64 `json:"click_percentage_a,omitempty" url:"click_percentage_a,omitempty"`
	// The total number of clicks for Group A.
	TotalClicksA *int `json:"total_clicks_a,omitempty" url:"total_clicks_a,omitempty"`
	// The percentage of unique clicks for Group A.
	UniqueClickPercentageA *float64 `json:"unique_click_percentage_a,omitempty" url:"unique_click_percentage_a,omitempty"`
	// The number of unique clicks for Group A.
	UniqueClicksA *int `json:"unique_clicks_a,omitempty" url:"unique_clicks_a,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *ClickDetailReportAbSplitA) GetClickPercentageA() *float64 {
	if c == nil {
		return nil
	}
	return c.ClickPercentageA
}

func (c *ClickDetailReportAbSplitA) GetTotalClicksA() *int {
	if c == nil {
		return nil
	}
	return c.TotalClicksA
}

func (c *ClickDetailReportAbSplitA) GetUniqueClickPercentageA() *float64 {
	if c == nil {
		return nil
	}
	return c.UniqueClickPercentageA
}

func (c *ClickDetailReportAbSplitA) GetUniqueClicksA() *int {
	if c == nil {
		return nil
	}
	return c.UniqueClicksA
}

func (c *ClickDetailReportAbSplitA) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *ClickDetailReportAbSplitA) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetClickPercentageA sets the ClickPercentageA field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ClickDetailReportAbSplitA) SetClickPercentageA(clickPercentageA *float64) {
	c.ClickPercentageA = clickPercentageA
	c.require(clickDetailReportAbSplitAFieldClickPercentageA)
}

// SetTotalClicksA sets the TotalClicksA field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ClickDetailReportAbSplitA) SetTotalClicksA(totalClicksA *int) {
	c.TotalClicksA = totalClicksA
	c.require(clickDetailReportAbSplitAFieldTotalClicksA)
}

// SetUniqueClickPercentageA sets the UniqueClickPercentageA field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ClickDetailReportAbSplitA) SetUniqueClickPercentageA(uniqueClickPercentageA *float64) {
	c.UniqueClickPercentageA = uniqueClickPercentageA
	c.require(clickDetailReportAbSplitAFieldUniqueClickPercentageA)
}

// SetUniqueClicksA sets the UniqueClicksA field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ClickDetailReportAbSplitA) SetUniqueClicksA(uniqueClicksA *int) {
	c.UniqueClicksA = uniqueClicksA
	c.require(clickDetailReportAbSplitAFieldUniqueClicksA)
}

func (c *ClickDetailReportAbSplitA) UnmarshalJSON(data []byte) error {
	type unmarshaler ClickDetailReportAbSplitA
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = ClickDetailReportAbSplitA(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *ClickDetailReportAbSplitA) MarshalJSON() ([]byte, error) {
	type embed ClickDetailReportAbSplitA
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *ClickDetailReportAbSplitA) String() string {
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
	clickDetailReportAbSplitBFieldClickPercentageB       = big.NewInt(1 << 0)
	clickDetailReportAbSplitBFieldTotalClicksB           = big.NewInt(1 << 1)
	clickDetailReportAbSplitBFieldUniqueClickPercentageB = big.NewInt(1 << 2)
	clickDetailReportAbSplitBFieldUniqueClicksB          = big.NewInt(1 << 3)
)

// Stats for Group B.
type ClickDetailReportAbSplitB struct {
	// The percentage of total clicks for Group B.
	ClickPercentageB *float64 `json:"click_percentage_b,omitempty" url:"click_percentage_b,omitempty"`
	// The total number of clicks for Group B.
	TotalClicksB *int `json:"total_clicks_b,omitempty" url:"total_clicks_b,omitempty"`
	// The percentage of unique clicks for Group B.
	UniqueClickPercentageB *float64 `json:"unique_click_percentage_b,omitempty" url:"unique_click_percentage_b,omitempty"`
	// The number of unique clicks for Group B.
	UniqueClicksB *int `json:"unique_clicks_b,omitempty" url:"unique_clicks_b,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *ClickDetailReportAbSplitB) GetClickPercentageB() *float64 {
	if c == nil {
		return nil
	}
	return c.ClickPercentageB
}

func (c *ClickDetailReportAbSplitB) GetTotalClicksB() *int {
	if c == nil {
		return nil
	}
	return c.TotalClicksB
}

func (c *ClickDetailReportAbSplitB) GetUniqueClickPercentageB() *float64 {
	if c == nil {
		return nil
	}
	return c.UniqueClickPercentageB
}

func (c *ClickDetailReportAbSplitB) GetUniqueClicksB() *int {
	if c == nil {
		return nil
	}
	return c.UniqueClicksB
}

func (c *ClickDetailReportAbSplitB) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *ClickDetailReportAbSplitB) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetClickPercentageB sets the ClickPercentageB field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ClickDetailReportAbSplitB) SetClickPercentageB(clickPercentageB *float64) {
	c.ClickPercentageB = clickPercentageB
	c.require(clickDetailReportAbSplitBFieldClickPercentageB)
}

// SetTotalClicksB sets the TotalClicksB field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ClickDetailReportAbSplitB) SetTotalClicksB(totalClicksB *int) {
	c.TotalClicksB = totalClicksB
	c.require(clickDetailReportAbSplitBFieldTotalClicksB)
}

// SetUniqueClickPercentageB sets the UniqueClickPercentageB field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ClickDetailReportAbSplitB) SetUniqueClickPercentageB(uniqueClickPercentageB *float64) {
	c.UniqueClickPercentageB = uniqueClickPercentageB
	c.require(clickDetailReportAbSplitBFieldUniqueClickPercentageB)
}

// SetUniqueClicksB sets the UniqueClicksB field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ClickDetailReportAbSplitB) SetUniqueClicksB(uniqueClicksB *int) {
	c.UniqueClicksB = uniqueClicksB
	c.require(clickDetailReportAbSplitBFieldUniqueClicksB)
}

func (c *ClickDetailReportAbSplitB) UnmarshalJSON(data []byte) error {
	type unmarshaler ClickDetailReportAbSplitB
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = ClickDetailReportAbSplitB(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *ClickDetailReportAbSplitB) MarshalJSON() ([]byte, error) {
	type embed ClickDetailReportAbSplitB
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *ClickDetailReportAbSplitB) String() string {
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
	clickDetailReportLinksItemFieldHref         = big.NewInt(1 << 0)
	clickDetailReportLinksItemFieldMethod       = big.NewInt(1 << 1)
	clickDetailReportLinksItemFieldRel          = big.NewInt(1 << 2)
	clickDetailReportLinksItemFieldSchema       = big.NewInt(1 << 3)
	clickDetailReportLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type ClickDetailReportLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *ClickDetailReportLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (c *ClickDetailReportLinksItem) GetHref() *string {
	if c == nil {
		return nil
	}
	return c.Href
}

func (c *ClickDetailReportLinksItem) GetMethod() *ClickDetailReportLinksItemMethod {
	if c == nil {
		return nil
	}
	return c.Method
}

func (c *ClickDetailReportLinksItem) GetRel() *string {
	if c == nil {
		return nil
	}
	return c.Rel
}

func (c *ClickDetailReportLinksItem) GetSchema() *string {
	if c == nil {
		return nil
	}
	return c.Schema
}

func (c *ClickDetailReportLinksItem) GetTargetSchema() *string {
	if c == nil {
		return nil
	}
	return c.TargetSchema
}

func (c *ClickDetailReportLinksItem) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *ClickDetailReportLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ClickDetailReportLinksItem) SetHref(href *string) {
	c.Href = href
	c.require(clickDetailReportLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ClickDetailReportLinksItem) SetMethod(method *ClickDetailReportLinksItemMethod) {
	c.Method = method
	c.require(clickDetailReportLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ClickDetailReportLinksItem) SetRel(rel *string) {
	c.Rel = rel
	c.require(clickDetailReportLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ClickDetailReportLinksItem) SetSchema(schema *string) {
	c.Schema = schema
	c.require(clickDetailReportLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ClickDetailReportLinksItem) SetTargetSchema(targetSchema *string) {
	c.TargetSchema = targetSchema
	c.require(clickDetailReportLinksItemFieldTargetSchema)
}

func (c *ClickDetailReportLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ClickDetailReportLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = ClickDetailReportLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *ClickDetailReportLinksItem) MarshalJSON() ([]byte, error) {
	type embed ClickDetailReportLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *ClickDetailReportLinksItem) String() string {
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
type ClickDetailReportLinksItemMethod string

const (
	ClickDetailReportLinksItemMethodGet     ClickDetailReportLinksItemMethod = "GET"
	ClickDetailReportLinksItemMethodPost    ClickDetailReportLinksItemMethod = "POST"
	ClickDetailReportLinksItemMethodPut     ClickDetailReportLinksItemMethod = "PUT"
	ClickDetailReportLinksItemMethodPatch   ClickDetailReportLinksItemMethod = "PATCH"
	ClickDetailReportLinksItemMethodDelete  ClickDetailReportLinksItemMethod = "DELETE"
	ClickDetailReportLinksItemMethodOptions ClickDetailReportLinksItemMethod = "OPTIONS"
	ClickDetailReportLinksItemMethodHead    ClickDetailReportLinksItemMethod = "HEAD"
)

func NewClickDetailReportLinksItemMethodFromString(s string) (ClickDetailReportLinksItemMethod, error) {
	switch s {
	case "GET":
		return ClickDetailReportLinksItemMethodGet, nil
	case "POST":
		return ClickDetailReportLinksItemMethodPost, nil
	case "PUT":
		return ClickDetailReportLinksItemMethodPut, nil
	case "PATCH":
		return ClickDetailReportLinksItemMethodPatch, nil
	case "DELETE":
		return ClickDetailReportLinksItemMethodDelete, nil
	case "OPTIONS":
		return ClickDetailReportLinksItemMethodOptions, nil
	case "HEAD":
		return ClickDetailReportLinksItemMethodHead, nil
	}
	var t ClickDetailReportLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (c ClickDetailReportLinksItemMethod) Ptr() *ClickDetailReportLinksItemMethod {
	return &c
}

var (
	emailActivityFieldLinks        = big.NewInt(1 << 0)
	emailActivityFieldActivity     = big.NewInt(1 << 1)
	emailActivityFieldCampaignID   = big.NewInt(1 << 2)
	emailActivityFieldEmailAddress = big.NewInt(1 << 3)
	emailActivityFieldEmailID      = big.NewInt(1 << 4)
	emailActivityFieldListID       = big.NewInt(1 << 5)
	emailActivityFieldListIsActive = big.NewInt(1 << 6)
)

// A list of a member's subscriber activity in a specific campaign, including opens, clicks, and bounces.
type EmailActivity struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*EmailActivityLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// An array of objects, each showing an interaction with the email. Member activity limited to 1,000 open activities and 1,000 click activities per member per campaign.
	Activity []*EmailActivityActivityItem `json:"activity,omitempty" url:"activity,omitempty"`
	// The unique id for the campaign.
	CampaignID *string `json:"campaign_id,omitempty" url:"campaign_id,omitempty"`
	// Email address for a subscriber.
	EmailAddress *string `json:"email_address,omitempty" url:"email_address,omitempty"`
	// The MD5 hash of the lowercase version of the list member's email address.
	EmailID *string `json:"email_id,omitempty" url:"email_id,omitempty"`
	// The unique id for the list.
	ListID *string `json:"list_id,omitempty" url:"list_id,omitempty"`
	// The status of the list used, namely if it's deleted or disabled.
	ListIsActive *bool `json:"list_is_active,omitempty" url:"list_is_active,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (e *EmailActivity) GetLinks() []*EmailActivityLinksItem {
	if e == nil {
		return nil
	}
	return e.Links
}

func (e *EmailActivity) GetActivity() []*EmailActivityActivityItem {
	if e == nil {
		return nil
	}
	return e.Activity
}

func (e *EmailActivity) GetCampaignID() *string {
	if e == nil {
		return nil
	}
	return e.CampaignID
}

func (e *EmailActivity) GetEmailAddress() *string {
	if e == nil {
		return nil
	}
	return e.EmailAddress
}

func (e *EmailActivity) GetEmailID() *string {
	if e == nil {
		return nil
	}
	return e.EmailID
}

func (e *EmailActivity) GetListID() *string {
	if e == nil {
		return nil
	}
	return e.ListID
}

func (e *EmailActivity) GetListIsActive() *bool {
	if e == nil {
		return nil
	}
	return e.ListIsActive
}

func (e *EmailActivity) GetExtraProperties() map[string]interface{} {
	if e == nil {
		return nil
	}
	return e.extraProperties
}

func (e *EmailActivity) require(field *big.Int) {
	next := new(big.Int)
	if e.explicitFields != nil {
		next.Set(e.explicitFields)
	}
	next.Or(next, field)
	e.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *EmailActivity) SetLinks(links []*EmailActivityLinksItem) {
	e.Links = links
	e.require(emailActivityFieldLinks)
}

// SetActivity sets the Activity field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *EmailActivity) SetActivity(activity []*EmailActivityActivityItem) {
	e.Activity = activity
	e.require(emailActivityFieldActivity)
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *EmailActivity) SetCampaignID(campaignID *string) {
	e.CampaignID = campaignID
	e.require(emailActivityFieldCampaignID)
}

// SetEmailAddress sets the EmailAddress field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *EmailActivity) SetEmailAddress(emailAddress *string) {
	e.EmailAddress = emailAddress
	e.require(emailActivityFieldEmailAddress)
}

// SetEmailID sets the EmailID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *EmailActivity) SetEmailID(emailID *string) {
	e.EmailID = emailID
	e.require(emailActivityFieldEmailID)
}

// SetListID sets the ListID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *EmailActivity) SetListID(listID *string) {
	e.ListID = listID
	e.require(emailActivityFieldListID)
}

// SetListIsActive sets the ListIsActive field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *EmailActivity) SetListIsActive(listIsActive *bool) {
	e.ListIsActive = listIsActive
	e.require(emailActivityFieldListIsActive)
}

func (e *EmailActivity) UnmarshalJSON(data []byte) error {
	type unmarshaler EmailActivity
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*e = EmailActivity(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *e)
	if err != nil {
		return err
	}
	e.extraProperties = extraProperties
	e.rawJSON = json.RawMessage(data)
	return nil
}

func (e *EmailActivity) MarshalJSON() ([]byte, error) {
	type embed EmailActivity
	var marshaler = struct {
		embed
	}{
		embed: embed(*e),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, e.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (e *EmailActivity) String() string {
	if e == nil {
		return "<nil>"
	}
	if len(e.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(e.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(e); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", e)
}

var (
	emailActivityActivityItemFieldAction    = big.NewInt(1 << 0)
	emailActivityActivityItemFieldIP        = big.NewInt(1 << 1)
	emailActivityActivityItemFieldTimestamp = big.NewInt(1 << 2)
	emailActivityActivityItemFieldType      = big.NewInt(1 << 3)
	emailActivityActivityItemFieldURL       = big.NewInt(1 << 4)
)

// A summary of the interaction with the campaign.
type EmailActivityActivityItem struct {
	// One of the following actions: 'open', 'click', or 'bounce'
	Action *string `json:"action,omitempty" url:"action,omitempty"`
	// The IP address recorded for the action.
	IP *string `json:"ip,omitempty" url:"ip,omitempty"`
	// The date and time recorded for the action in ISO 8601 format.
	Timestamp *time.Time `json:"timestamp,omitempty" url:"timestamp,omitempty"`
	// If the action is a 'bounce', the type of bounce received: 'hard', 'soft'.
	Type *string `json:"type,omitempty" url:"type,omitempty"`
	// If the action is a 'click', the URL on which the member clicked.
	URL *string `json:"url,omitempty" url:"url,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (e *EmailActivityActivityItem) GetAction() *string {
	if e == nil {
		return nil
	}
	return e.Action
}

func (e *EmailActivityActivityItem) GetIP() *string {
	if e == nil {
		return nil
	}
	return e.IP
}

func (e *EmailActivityActivityItem) GetTimestamp() *time.Time {
	if e == nil {
		return nil
	}
	return e.Timestamp
}

func (e *EmailActivityActivityItem) GetType() *string {
	if e == nil {
		return nil
	}
	return e.Type
}

func (e *EmailActivityActivityItem) GetURL() *string {
	if e == nil {
		return nil
	}
	return e.URL
}

func (e *EmailActivityActivityItem) GetExtraProperties() map[string]interface{} {
	if e == nil {
		return nil
	}
	return e.extraProperties
}

func (e *EmailActivityActivityItem) require(field *big.Int) {
	next := new(big.Int)
	if e.explicitFields != nil {
		next.Set(e.explicitFields)
	}
	next.Or(next, field)
	e.explicitFields = next
}

// SetAction sets the Action field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *EmailActivityActivityItem) SetAction(action *string) {
	e.Action = action
	e.require(emailActivityActivityItemFieldAction)
}

// SetIP sets the IP field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *EmailActivityActivityItem) SetIP(ip *string) {
	e.IP = ip
	e.require(emailActivityActivityItemFieldIP)
}

// SetTimestamp sets the Timestamp field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *EmailActivityActivityItem) SetTimestamp(timestamp *time.Time) {
	e.Timestamp = timestamp
	e.require(emailActivityActivityItemFieldTimestamp)
}

// SetType sets the Type field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *EmailActivityActivityItem) SetType(type_ *string) {
	e.Type = type_
	e.require(emailActivityActivityItemFieldType)
}

// SetURL sets the URL field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *EmailActivityActivityItem) SetURL(url *string) {
	e.URL = url
	e.require(emailActivityActivityItemFieldURL)
}

func (e *EmailActivityActivityItem) UnmarshalJSON(data []byte) error {
	type embed EmailActivityActivityItem
	var unmarshaler = struct {
		embed
		Timestamp *internal.DateTime `json:"timestamp,omitempty"`
	}{
		embed: embed(*e),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*e = EmailActivityActivityItem(unmarshaler.embed)
	e.Timestamp = unmarshaler.Timestamp.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *e)
	if err != nil {
		return err
	}
	e.extraProperties = extraProperties
	e.rawJSON = json.RawMessage(data)
	return nil
}

func (e *EmailActivityActivityItem) MarshalJSON() ([]byte, error) {
	type embed EmailActivityActivityItem
	var marshaler = struct {
		embed
		Timestamp *internal.DateTime `json:"timestamp,omitempty"`
	}{
		embed:     embed(*e),
		Timestamp: internal.NewOptionalDateTime(e.Timestamp),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, e.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (e *EmailActivityActivityItem) String() string {
	if e == nil {
		return "<nil>"
	}
	if len(e.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(e.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(e); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", e)
}

var (
	emailActivityLinksItemFieldHref         = big.NewInt(1 << 0)
	emailActivityLinksItemFieldMethod       = big.NewInt(1 << 1)
	emailActivityLinksItemFieldRel          = big.NewInt(1 << 2)
	emailActivityLinksItemFieldSchema       = big.NewInt(1 << 3)
	emailActivityLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type EmailActivityLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *EmailActivityLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (e *EmailActivityLinksItem) GetHref() *string {
	if e == nil {
		return nil
	}
	return e.Href
}

func (e *EmailActivityLinksItem) GetMethod() *EmailActivityLinksItemMethod {
	if e == nil {
		return nil
	}
	return e.Method
}

func (e *EmailActivityLinksItem) GetRel() *string {
	if e == nil {
		return nil
	}
	return e.Rel
}

func (e *EmailActivityLinksItem) GetSchema() *string {
	if e == nil {
		return nil
	}
	return e.Schema
}

func (e *EmailActivityLinksItem) GetTargetSchema() *string {
	if e == nil {
		return nil
	}
	return e.TargetSchema
}

func (e *EmailActivityLinksItem) GetExtraProperties() map[string]interface{} {
	if e == nil {
		return nil
	}
	return e.extraProperties
}

func (e *EmailActivityLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if e.explicitFields != nil {
		next.Set(e.explicitFields)
	}
	next.Or(next, field)
	e.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *EmailActivityLinksItem) SetHref(href *string) {
	e.Href = href
	e.require(emailActivityLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *EmailActivityLinksItem) SetMethod(method *EmailActivityLinksItemMethod) {
	e.Method = method
	e.require(emailActivityLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *EmailActivityLinksItem) SetRel(rel *string) {
	e.Rel = rel
	e.require(emailActivityLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *EmailActivityLinksItem) SetSchema(schema *string) {
	e.Schema = schema
	e.require(emailActivityLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (e *EmailActivityLinksItem) SetTargetSchema(targetSchema *string) {
	e.TargetSchema = targetSchema
	e.require(emailActivityLinksItemFieldTargetSchema)
}

func (e *EmailActivityLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler EmailActivityLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*e = EmailActivityLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *e)
	if err != nil {
		return err
	}
	e.extraProperties = extraProperties
	e.rawJSON = json.RawMessage(data)
	return nil
}

func (e *EmailActivityLinksItem) MarshalJSON() ([]byte, error) {
	type embed EmailActivityLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*e),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, e.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (e *EmailActivityLinksItem) String() string {
	if e == nil {
		return "<nil>"
	}
	if len(e.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(e.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(e); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", e)
}

// The HTTP method that should be used when accessing the URL defined in 'href'.
type EmailActivityLinksItemMethod string

const (
	EmailActivityLinksItemMethodGet     EmailActivityLinksItemMethod = "GET"
	EmailActivityLinksItemMethodPost    EmailActivityLinksItemMethod = "POST"
	EmailActivityLinksItemMethodPut     EmailActivityLinksItemMethod = "PUT"
	EmailActivityLinksItemMethodPatch   EmailActivityLinksItemMethod = "PATCH"
	EmailActivityLinksItemMethodDelete  EmailActivityLinksItemMethod = "DELETE"
	EmailActivityLinksItemMethodOptions EmailActivityLinksItemMethod = "OPTIONS"
	EmailActivityLinksItemMethodHead    EmailActivityLinksItemMethod = "HEAD"
)

func NewEmailActivityLinksItemMethodFromString(s string) (EmailActivityLinksItemMethod, error) {
	switch s {
	case "GET":
		return EmailActivityLinksItemMethodGet, nil
	case "POST":
		return EmailActivityLinksItemMethodPost, nil
	case "PUT":
		return EmailActivityLinksItemMethodPut, nil
	case "PATCH":
		return EmailActivityLinksItemMethodPatch, nil
	case "DELETE":
		return EmailActivityLinksItemMethodDelete, nil
	case "OPTIONS":
		return EmailActivityLinksItemMethodOptions, nil
	case "HEAD":
		return EmailActivityLinksItemMethodHead, nil
	}
	var t EmailActivityLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (e EmailActivityLinksItemMethod) Ptr() *EmailActivityLinksItemMethod {
	return &e
}

var (
	openActivityFieldLinks                   = big.NewInt(1 << 0)
	openActivityFieldCampaignID              = big.NewInt(1 << 1)
	openActivityFieldContactStatus           = big.NewInt(1 << 2)
	openActivityFieldEmailAddress            = big.NewInt(1 << 3)
	openActivityFieldEmailID                 = big.NewInt(1 << 4)
	openActivityFieldListID                  = big.NewInt(1 << 5)
	openActivityFieldListIsActive            = big.NewInt(1 << 6)
	openActivityFieldMergeFields             = big.NewInt(1 << 7)
	openActivityFieldOpens                   = big.NewInt(1 << 8)
	openActivityFieldOpensCount              = big.NewInt(1 << 9)
	openActivityFieldProxyExcludedOpensCount = big.NewInt(1 << 10)
	openActivityFieldVip                     = big.NewInt(1 << 11)
)

// A list of a member's opens activity in a specific campaign.
type OpenActivity struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*OpenActivityLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// The unique id for the campaign.
	CampaignID *string `json:"campaign_id,omitempty" url:"campaign_id,omitempty"`
	// The status of the member, namely if they are subscribed, unsubscribed, deleted, non-subscribed, transactional, pending, or need reconfirmation.
	ContactStatus *string `json:"contact_status,omitempty" url:"contact_status,omitempty"`
	// Email address for a subscriber.
	EmailAddress *string `json:"email_address,omitempty" url:"email_address,omitempty"`
	// The MD5 hash of the lowercase version of the list member's email address.
	EmailID *string `json:"email_id,omitempty" url:"email_id,omitempty"`
	// The unique id for the list.
	ListID *string `json:"list_id,omitempty" url:"list_id,omitempty"`
	// The status of the list used, namely if it's deleted or disabled.
	ListIsActive *bool `json:"list_is_active,omitempty" url:"list_is_active,omitempty"`
	// A dictionary of merge fields where the keys are the merge tags. See the [Merge Fields documentation](https://mailchimp.com/developer/marketing/docs/merge-fields/#structure) for more about the structure.
	MergeFields map[string]*OpenActivityMergeFieldsValue `json:"merge_fields,omitempty" url:"merge_fields,omitempty"`
	// An array of timestamps for each time a list member opened the campaign. If a list member opens an email multiple times, this will return a separate timestamp for each open event.
	Opens []*OpenActivityOpensItem `json:"opens,omitempty" url:"opens,omitempty"`
	// The total number of times the this campaign was opened by the list member.
	OpensCount *int `json:"opens_count,omitempty" url:"opens_count,omitempty"`
	// The total number of times the this campaign was opened by the list member excluding opens from email clients that use proxies .
	ProxyExcludedOpensCount *int `json:"proxy_excluded_opens_count,omitempty" url:"proxy_excluded_opens_count,omitempty"`
	// [VIP status](https://mailchimp.com/help/designate-and-send-to-vip-contacts/) for subscriber.
	Vip *bool `json:"vip,omitempty" url:"vip,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (o *OpenActivity) GetLinks() []*OpenActivityLinksItem {
	if o == nil {
		return nil
	}
	return o.Links
}

func (o *OpenActivity) GetCampaignID() *string {
	if o == nil {
		return nil
	}
	return o.CampaignID
}

func (o *OpenActivity) GetContactStatus() *string {
	if o == nil {
		return nil
	}
	return o.ContactStatus
}

func (o *OpenActivity) GetEmailAddress() *string {
	if o == nil {
		return nil
	}
	return o.EmailAddress
}

func (o *OpenActivity) GetEmailID() *string {
	if o == nil {
		return nil
	}
	return o.EmailID
}

func (o *OpenActivity) GetListID() *string {
	if o == nil {
		return nil
	}
	return o.ListID
}

func (o *OpenActivity) GetListIsActive() *bool {
	if o == nil {
		return nil
	}
	return o.ListIsActive
}

func (o *OpenActivity) GetMergeFields() map[string]*OpenActivityMergeFieldsValue {
	if o == nil {
		return nil
	}
	return o.MergeFields
}

func (o *OpenActivity) GetOpens() []*OpenActivityOpensItem {
	if o == nil {
		return nil
	}
	return o.Opens
}

func (o *OpenActivity) GetOpensCount() *int {
	if o == nil {
		return nil
	}
	return o.OpensCount
}

func (o *OpenActivity) GetProxyExcludedOpensCount() *int {
	if o == nil {
		return nil
	}
	return o.ProxyExcludedOpensCount
}

func (o *OpenActivity) GetVip() *bool {
	if o == nil {
		return nil
	}
	return o.Vip
}

func (o *OpenActivity) GetExtraProperties() map[string]interface{} {
	if o == nil {
		return nil
	}
	return o.extraProperties
}

func (o *OpenActivity) require(field *big.Int) {
	next := new(big.Int)
	if o.explicitFields != nil {
		next.Set(o.explicitFields)
	}
	next.Or(next, field)
	o.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (o *OpenActivity) SetLinks(links []*OpenActivityLinksItem) {
	o.Links = links
	o.require(openActivityFieldLinks)
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (o *OpenActivity) SetCampaignID(campaignID *string) {
	o.CampaignID = campaignID
	o.require(openActivityFieldCampaignID)
}

// SetContactStatus sets the ContactStatus field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (o *OpenActivity) SetContactStatus(contactStatus *string) {
	o.ContactStatus = contactStatus
	o.require(openActivityFieldContactStatus)
}

// SetEmailAddress sets the EmailAddress field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (o *OpenActivity) SetEmailAddress(emailAddress *string) {
	o.EmailAddress = emailAddress
	o.require(openActivityFieldEmailAddress)
}

// SetEmailID sets the EmailID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (o *OpenActivity) SetEmailID(emailID *string) {
	o.EmailID = emailID
	o.require(openActivityFieldEmailID)
}

// SetListID sets the ListID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (o *OpenActivity) SetListID(listID *string) {
	o.ListID = listID
	o.require(openActivityFieldListID)
}

// SetListIsActive sets the ListIsActive field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (o *OpenActivity) SetListIsActive(listIsActive *bool) {
	o.ListIsActive = listIsActive
	o.require(openActivityFieldListIsActive)
}

// SetMergeFields sets the MergeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (o *OpenActivity) SetMergeFields(mergeFields map[string]*OpenActivityMergeFieldsValue) {
	o.MergeFields = mergeFields
	o.require(openActivityFieldMergeFields)
}

// SetOpens sets the Opens field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (o *OpenActivity) SetOpens(opens []*OpenActivityOpensItem) {
	o.Opens = opens
	o.require(openActivityFieldOpens)
}

// SetOpensCount sets the OpensCount field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (o *OpenActivity) SetOpensCount(opensCount *int) {
	o.OpensCount = opensCount
	o.require(openActivityFieldOpensCount)
}

// SetProxyExcludedOpensCount sets the ProxyExcludedOpensCount field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (o *OpenActivity) SetProxyExcludedOpensCount(proxyExcludedOpensCount *int) {
	o.ProxyExcludedOpensCount = proxyExcludedOpensCount
	o.require(openActivityFieldProxyExcludedOpensCount)
}

// SetVip sets the Vip field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (o *OpenActivity) SetVip(vip *bool) {
	o.Vip = vip
	o.require(openActivityFieldVip)
}

func (o *OpenActivity) UnmarshalJSON(data []byte) error {
	type unmarshaler OpenActivity
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*o = OpenActivity(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *o)
	if err != nil {
		return err
	}
	o.extraProperties = extraProperties
	o.rawJSON = json.RawMessage(data)
	return nil
}

func (o *OpenActivity) MarshalJSON() ([]byte, error) {
	type embed OpenActivity
	var marshaler = struct {
		embed
	}{
		embed: embed(*o),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, o.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (o *OpenActivity) String() string {
	if o == nil {
		return "<nil>"
	}
	if len(o.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(o.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(o); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", o)
}

var (
	openActivityLinksItemFieldHref         = big.NewInt(1 << 0)
	openActivityLinksItemFieldMethod       = big.NewInt(1 << 1)
	openActivityLinksItemFieldRel          = big.NewInt(1 << 2)
	openActivityLinksItemFieldSchema       = big.NewInt(1 << 3)
	openActivityLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type OpenActivityLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *OpenActivityLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (o *OpenActivityLinksItem) GetHref() *string {
	if o == nil {
		return nil
	}
	return o.Href
}

func (o *OpenActivityLinksItem) GetMethod() *OpenActivityLinksItemMethod {
	if o == nil {
		return nil
	}
	return o.Method
}

func (o *OpenActivityLinksItem) GetRel() *string {
	if o == nil {
		return nil
	}
	return o.Rel
}

func (o *OpenActivityLinksItem) GetSchema() *string {
	if o == nil {
		return nil
	}
	return o.Schema
}

func (o *OpenActivityLinksItem) GetTargetSchema() *string {
	if o == nil {
		return nil
	}
	return o.TargetSchema
}

func (o *OpenActivityLinksItem) GetExtraProperties() map[string]interface{} {
	if o == nil {
		return nil
	}
	return o.extraProperties
}

func (o *OpenActivityLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if o.explicitFields != nil {
		next.Set(o.explicitFields)
	}
	next.Or(next, field)
	o.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (o *OpenActivityLinksItem) SetHref(href *string) {
	o.Href = href
	o.require(openActivityLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (o *OpenActivityLinksItem) SetMethod(method *OpenActivityLinksItemMethod) {
	o.Method = method
	o.require(openActivityLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (o *OpenActivityLinksItem) SetRel(rel *string) {
	o.Rel = rel
	o.require(openActivityLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (o *OpenActivityLinksItem) SetSchema(schema *string) {
	o.Schema = schema
	o.require(openActivityLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (o *OpenActivityLinksItem) SetTargetSchema(targetSchema *string) {
	o.TargetSchema = targetSchema
	o.require(openActivityLinksItemFieldTargetSchema)
}

func (o *OpenActivityLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler OpenActivityLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*o = OpenActivityLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *o)
	if err != nil {
		return err
	}
	o.extraProperties = extraProperties
	o.rawJSON = json.RawMessage(data)
	return nil
}

func (o *OpenActivityLinksItem) MarshalJSON() ([]byte, error) {
	type embed OpenActivityLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*o),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, o.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (o *OpenActivityLinksItem) String() string {
	if o == nil {
		return "<nil>"
	}
	if len(o.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(o.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(o); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", o)
}

// The HTTP method that should be used when accessing the URL defined in 'href'.
type OpenActivityLinksItemMethod string

const (
	OpenActivityLinksItemMethodGet     OpenActivityLinksItemMethod = "GET"
	OpenActivityLinksItemMethodPost    OpenActivityLinksItemMethod = "POST"
	OpenActivityLinksItemMethodPut     OpenActivityLinksItemMethod = "PUT"
	OpenActivityLinksItemMethodPatch   OpenActivityLinksItemMethod = "PATCH"
	OpenActivityLinksItemMethodDelete  OpenActivityLinksItemMethod = "DELETE"
	OpenActivityLinksItemMethodOptions OpenActivityLinksItemMethod = "OPTIONS"
	OpenActivityLinksItemMethodHead    OpenActivityLinksItemMethod = "HEAD"
)

func NewOpenActivityLinksItemMethodFromString(s string) (OpenActivityLinksItemMethod, error) {
	switch s {
	case "GET":
		return OpenActivityLinksItemMethodGet, nil
	case "POST":
		return OpenActivityLinksItemMethodPost, nil
	case "PUT":
		return OpenActivityLinksItemMethodPut, nil
	case "PATCH":
		return OpenActivityLinksItemMethodPatch, nil
	case "DELETE":
		return OpenActivityLinksItemMethodDelete, nil
	case "OPTIONS":
		return OpenActivityLinksItemMethodOptions, nil
	case "HEAD":
		return OpenActivityLinksItemMethodHead, nil
	}
	var t OpenActivityLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (o OpenActivityLinksItemMethod) Ptr() *OpenActivityLinksItemMethod {
	return &o
}

// This object's keys are merge tags (like FNAME). It's values are the values to be added to the merge field.
type OpenActivityMergeFieldsValue struct {
	OpenActivityMergeFieldsValueAddr1 *OpenActivityMergeFieldsValueAddr1
	String                            string
	Double                            float64

	typ string
}

func (o *OpenActivityMergeFieldsValue) GetOpenActivityMergeFieldsValueAddr1() *OpenActivityMergeFieldsValueAddr1 {
	if o == nil {
		return nil
	}
	return o.OpenActivityMergeFieldsValueAddr1
}

func (o *OpenActivityMergeFieldsValue) GetString() string {
	if o == nil {
		return ""
	}
	return o.String
}

func (o *OpenActivityMergeFieldsValue) GetDouble() float64 {
	if o == nil {
		return 0
	}
	return o.Double
}

func (o *OpenActivityMergeFieldsValue) UnmarshalJSON(data []byte) error {
	if internal.MatchesObjectKeys(data, []string{"addr1", "addr2", "city", "state", "zip", "country"}, []string{"addr1", "city", "state", "zip"}) {
		valueOpenActivityMergeFieldsValueAddr1 := new(OpenActivityMergeFieldsValueAddr1)
		if err := json.Unmarshal(data, &valueOpenActivityMergeFieldsValueAddr1); err == nil {
			o.typ = "OpenActivityMergeFieldsValueAddr1"
			o.OpenActivityMergeFieldsValueAddr1 = valueOpenActivityMergeFieldsValueAddr1
			return nil
		}
	}
	var valueString string
	if err := json.Unmarshal(data, &valueString); err == nil {
		o.typ = "String"
		o.String = valueString
		return nil
	}
	var valueDouble float64
	if err := json.Unmarshal(data, &valueDouble); err == nil {
		o.typ = "Double"
		o.Double = valueDouble
		return nil
	}
	if internal.HasObjectKeys(data, []string{"addr1", "city", "state", "zip"}) {
		valueOpenActivityMergeFieldsValueAddr1 := new(OpenActivityMergeFieldsValueAddr1)
		if err := json.Unmarshal(data, &valueOpenActivityMergeFieldsValueAddr1); err == nil {
			o.typ = "OpenActivityMergeFieldsValueAddr1"
			o.OpenActivityMergeFieldsValueAddr1 = valueOpenActivityMergeFieldsValueAddr1
			return nil
		}
	}
	valueOpenActivityMergeFieldsValueAddr1 := new(OpenActivityMergeFieldsValueAddr1)
	if err := json.Unmarshal(data, &valueOpenActivityMergeFieldsValueAddr1); err == nil {
		o.typ = "OpenActivityMergeFieldsValueAddr1"
		o.OpenActivityMergeFieldsValueAddr1 = valueOpenActivityMergeFieldsValueAddr1
		return nil
	}
	return fmt.Errorf("%s cannot be deserialized as a %T", data, o)
}

func (o OpenActivityMergeFieldsValue) MarshalJSON() ([]byte, error) {
	if o.typ == "OpenActivityMergeFieldsValueAddr1" || o.OpenActivityMergeFieldsValueAddr1 != nil {
		return json.Marshal(o.OpenActivityMergeFieldsValueAddr1)
	}
	if o.typ == "String" || o.String != "" {
		return json.Marshal(o.String)
	}
	if o.typ == "Double" || o.Double != 0 {
		return json.Marshal(o.Double)
	}
	return nil, fmt.Errorf("type %T does not include a non-empty union type", o)
}

type OpenActivityMergeFieldsValueVisitor interface {
	VisitOpenActivityMergeFieldsValueAddr1(*OpenActivityMergeFieldsValueAddr1) error
	VisitString(string) error
	VisitDouble(float64) error
}

func (o *OpenActivityMergeFieldsValue) Accept(visitor OpenActivityMergeFieldsValueVisitor) error {
	if o.typ == "OpenActivityMergeFieldsValueAddr1" || o.OpenActivityMergeFieldsValueAddr1 != nil {
		return visitor.VisitOpenActivityMergeFieldsValueAddr1(o.OpenActivityMergeFieldsValueAddr1)
	}
	if o.typ == "String" || o.String != "" {
		return visitor.VisitString(o.String)
	}
	if o.typ == "Double" || o.Double != 0 {
		return visitor.VisitDouble(o.Double)
	}
	return fmt.Errorf("type %T does not include a non-empty union type", o)
}

var (
	openActivityMergeFieldsValueAddr1FieldAddr1   = big.NewInt(1 << 0)
	openActivityMergeFieldsValueAddr1FieldAddr2   = big.NewInt(1 << 1)
	openActivityMergeFieldsValueAddr1FieldCity    = big.NewInt(1 << 2)
	openActivityMergeFieldsValueAddr1FieldState   = big.NewInt(1 << 3)
	openActivityMergeFieldsValueAddr1FieldZip     = big.NewInt(1 << 4)
	openActivityMergeFieldsValueAddr1FieldCountry = big.NewInt(1 << 5)
)

type OpenActivityMergeFieldsValueAddr1 struct {
	Addr1   string  `json:"addr1" url:"addr1"`
	Addr2   *string `json:"addr2,omitempty" url:"addr2,omitempty"`
	City    string  `json:"city" url:"city"`
	State   string  `json:"state" url:"state"`
	Zip     string  `json:"zip" url:"zip"`
	Country *string `json:"country,omitempty" url:"country,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (o *OpenActivityMergeFieldsValueAddr1) GetAddr1() string {
	if o == nil {
		return ""
	}
	return o.Addr1
}

func (o *OpenActivityMergeFieldsValueAddr1) GetAddr2() *string {
	if o == nil {
		return nil
	}
	return o.Addr2
}

func (o *OpenActivityMergeFieldsValueAddr1) GetCity() string {
	if o == nil {
		return ""
	}
	return o.City
}

func (o *OpenActivityMergeFieldsValueAddr1) GetState() string {
	if o == nil {
		return ""
	}
	return o.State
}

func (o *OpenActivityMergeFieldsValueAddr1) GetZip() string {
	if o == nil {
		return ""
	}
	return o.Zip
}

func (o *OpenActivityMergeFieldsValueAddr1) GetCountry() *string {
	if o == nil {
		return nil
	}
	return o.Country
}

func (o *OpenActivityMergeFieldsValueAddr1) GetExtraProperties() map[string]interface{} {
	if o == nil {
		return nil
	}
	return o.extraProperties
}

func (o *OpenActivityMergeFieldsValueAddr1) require(field *big.Int) {
	next := new(big.Int)
	if o.explicitFields != nil {
		next.Set(o.explicitFields)
	}
	next.Or(next, field)
	o.explicitFields = next
}

// SetAddr1 sets the Addr1 field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (o *OpenActivityMergeFieldsValueAddr1) SetAddr1(addr1 string) {
	o.Addr1 = addr1
	o.require(openActivityMergeFieldsValueAddr1FieldAddr1)
}

// SetAddr2 sets the Addr2 field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (o *OpenActivityMergeFieldsValueAddr1) SetAddr2(addr2 *string) {
	o.Addr2 = addr2
	o.require(openActivityMergeFieldsValueAddr1FieldAddr2)
}

// SetCity sets the City field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (o *OpenActivityMergeFieldsValueAddr1) SetCity(city string) {
	o.City = city
	o.require(openActivityMergeFieldsValueAddr1FieldCity)
}

// SetState sets the State field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (o *OpenActivityMergeFieldsValueAddr1) SetState(state string) {
	o.State = state
	o.require(openActivityMergeFieldsValueAddr1FieldState)
}

// SetZip sets the Zip field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (o *OpenActivityMergeFieldsValueAddr1) SetZip(zip string) {
	o.Zip = zip
	o.require(openActivityMergeFieldsValueAddr1FieldZip)
}

// SetCountry sets the Country field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (o *OpenActivityMergeFieldsValueAddr1) SetCountry(country *string) {
	o.Country = country
	o.require(openActivityMergeFieldsValueAddr1FieldCountry)
}

func (o *OpenActivityMergeFieldsValueAddr1) UnmarshalJSON(data []byte) error {
	type unmarshaler OpenActivityMergeFieldsValueAddr1
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*o = OpenActivityMergeFieldsValueAddr1(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *o)
	if err != nil {
		return err
	}
	o.extraProperties = extraProperties
	o.rawJSON = json.RawMessage(data)
	return nil
}

func (o *OpenActivityMergeFieldsValueAddr1) MarshalJSON() ([]byte, error) {
	type embed OpenActivityMergeFieldsValueAddr1
	var marshaler = struct {
		embed
	}{
		embed: embed(*o),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, o.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (o *OpenActivityMergeFieldsValueAddr1) String() string {
	if o == nil {
		return "<nil>"
	}
	if len(o.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(o.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(o); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", o)
}

var (
	openActivityOpensItemFieldIsProxyOpen = big.NewInt(1 << 0)
	openActivityOpensItemFieldTimestamp   = big.NewInt(1 << 1)
)

// A summary of the interaction with the campaign.
type OpenActivityOpensItem struct {
	// Indicates if the open was from an email client that use proxies.
	IsProxyOpen *bool `json:"is_proxy_open,omitempty" url:"is_proxy_open,omitempty"`
	// The date and time recorded for the action in ISO 8601 format.
	Timestamp *time.Time `json:"timestamp,omitempty" url:"timestamp,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (o *OpenActivityOpensItem) GetIsProxyOpen() *bool {
	if o == nil {
		return nil
	}
	return o.IsProxyOpen
}

func (o *OpenActivityOpensItem) GetTimestamp() *time.Time {
	if o == nil {
		return nil
	}
	return o.Timestamp
}

func (o *OpenActivityOpensItem) GetExtraProperties() map[string]interface{} {
	if o == nil {
		return nil
	}
	return o.extraProperties
}

func (o *OpenActivityOpensItem) require(field *big.Int) {
	next := new(big.Int)
	if o.explicitFields != nil {
		next.Set(o.explicitFields)
	}
	next.Or(next, field)
	o.explicitFields = next
}

// SetIsProxyOpen sets the IsProxyOpen field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (o *OpenActivityOpensItem) SetIsProxyOpen(isProxyOpen *bool) {
	o.IsProxyOpen = isProxyOpen
	o.require(openActivityOpensItemFieldIsProxyOpen)
}

// SetTimestamp sets the Timestamp field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (o *OpenActivityOpensItem) SetTimestamp(timestamp *time.Time) {
	o.Timestamp = timestamp
	o.require(openActivityOpensItemFieldTimestamp)
}

func (o *OpenActivityOpensItem) UnmarshalJSON(data []byte) error {
	type embed OpenActivityOpensItem
	var unmarshaler = struct {
		embed
		Timestamp *internal.DateTime `json:"timestamp,omitempty"`
	}{
		embed: embed(*o),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*o = OpenActivityOpensItem(unmarshaler.embed)
	o.Timestamp = unmarshaler.Timestamp.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *o)
	if err != nil {
		return err
	}
	o.extraProperties = extraProperties
	o.rawJSON = json.RawMessage(data)
	return nil
}

func (o *OpenActivityOpensItem) MarshalJSON() ([]byte, error) {
	type embed OpenActivityOpensItem
	var marshaler = struct {
		embed
		Timestamp *internal.DateTime `json:"timestamp,omitempty"`
	}{
		embed:     embed(*o),
		Timestamp: internal.NewOptionalDateTime(o.Timestamp),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, o.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (o *OpenActivityOpensItem) String() string {
	if o == nil {
		return "<nil>"
	}
	if len(o.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(o.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(o); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", o)
}

var (
	sentToFieldLinks        = big.NewInt(1 << 0)
	sentToFieldAbsplitGroup = big.NewInt(1 << 1)
	sentToFieldCampaignID   = big.NewInt(1 << 2)
	sentToFieldEmailAddress = big.NewInt(1 << 3)
	sentToFieldEmailID      = big.NewInt(1 << 4)
	sentToFieldGmtOffset    = big.NewInt(1 << 5)
	sentToFieldLastOpen     = big.NewInt(1 << 6)
	sentToFieldListID       = big.NewInt(1 << 7)
	sentToFieldListIsActive = big.NewInt(1 << 8)
	sentToFieldMergeFields  = big.NewInt(1 << 9)
	sentToFieldOpenCount    = big.NewInt(1 << 10)
	sentToFieldStatus       = big.NewInt(1 << 11)
	sentToFieldVip          = big.NewInt(1 << 12)
)

// A subscriber's status for a specific campaign.
type SentTo struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*SentToLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// For A/B Split Campaigns, the group the member was apart of.
	AbsplitGroup *SentToAbsplitGroup `json:"absplit_group,omitempty" url:"absplit_group,omitempty"`
	// The campaign id.
	CampaignID *string `json:"campaign_id,omitempty" url:"campaign_id,omitempty"`
	// Email address for a subscriber.
	EmailAddress *string `json:"email_address,omitempty" url:"email_address,omitempty"`
	// The MD5 hash of the lowercase version of the list member's email address.
	EmailID *string `json:"email_id,omitempty" url:"email_id,omitempty"`
	// For campaigns sent with timewarp, the time zone group the member is apart of.
	GmtOffset *int `json:"gmt_offset,omitempty" url:"gmt_offset,omitempty"`
	// The date and time of the last open for this member in ISO 8601 format.
	LastOpen *time.Time `json:"last_open,omitempty" url:"last_open,omitempty"`
	// The unique list id.
	ListID *string `json:"list_id,omitempty" url:"list_id,omitempty"`
	// The status of the list used, namely if it's deleted or disabled.
	ListIsActive *bool `json:"list_is_active,omitempty" url:"list_is_active,omitempty"`
	// A dictionary of merge fields where the keys are the merge tags. See the [Merge Fields documentation](https://mailchimp.com/developer/marketing/docs/merge-fields/#structure) for more about the structure.
	MergeFields map[string]*SentToMergeFieldsValue `json:"merge_fields,omitempty" url:"merge_fields,omitempty"`
	// The number of times a campaign was opened by this member.
	OpenCount *int `json:"open_count,omitempty" url:"open_count,omitempty"`
	// The status of the email delivered to this subscriber. `hard` and `soft` refer to different [bounce types](https://mailchimp.com/help/soft-vs-hard-bounces/).
	Status *SentToStatus `json:"status,omitempty" url:"status,omitempty"`
	// [VIP status](https://mailchimp.com/help/designate-and-send-to-vip-contacts/) for subscriber.
	Vip *bool `json:"vip,omitempty" url:"vip,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SentTo) GetLinks() []*SentToLinksItem {
	if s == nil {
		return nil
	}
	return s.Links
}

func (s *SentTo) GetAbsplitGroup() *SentToAbsplitGroup {
	if s == nil {
		return nil
	}
	return s.AbsplitGroup
}

func (s *SentTo) GetCampaignID() *string {
	if s == nil {
		return nil
	}
	return s.CampaignID
}

func (s *SentTo) GetEmailAddress() *string {
	if s == nil {
		return nil
	}
	return s.EmailAddress
}

func (s *SentTo) GetEmailID() *string {
	if s == nil {
		return nil
	}
	return s.EmailID
}

func (s *SentTo) GetGmtOffset() *int {
	if s == nil {
		return nil
	}
	return s.GmtOffset
}

func (s *SentTo) GetLastOpen() *time.Time {
	if s == nil {
		return nil
	}
	return s.LastOpen
}

func (s *SentTo) GetListID() *string {
	if s == nil {
		return nil
	}
	return s.ListID
}

func (s *SentTo) GetListIsActive() *bool {
	if s == nil {
		return nil
	}
	return s.ListIsActive
}

func (s *SentTo) GetMergeFields() map[string]*SentToMergeFieldsValue {
	if s == nil {
		return nil
	}
	return s.MergeFields
}

func (s *SentTo) GetOpenCount() *int {
	if s == nil {
		return nil
	}
	return s.OpenCount
}

func (s *SentTo) GetStatus() *SentToStatus {
	if s == nil {
		return nil
	}
	return s.Status
}

func (s *SentTo) GetVip() *bool {
	if s == nil {
		return nil
	}
	return s.Vip
}

func (s *SentTo) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SentTo) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SentTo) SetLinks(links []*SentToLinksItem) {
	s.Links = links
	s.require(sentToFieldLinks)
}

// SetAbsplitGroup sets the AbsplitGroup field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SentTo) SetAbsplitGroup(absplitGroup *SentToAbsplitGroup) {
	s.AbsplitGroup = absplitGroup
	s.require(sentToFieldAbsplitGroup)
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SentTo) SetCampaignID(campaignID *string) {
	s.CampaignID = campaignID
	s.require(sentToFieldCampaignID)
}

// SetEmailAddress sets the EmailAddress field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SentTo) SetEmailAddress(emailAddress *string) {
	s.EmailAddress = emailAddress
	s.require(sentToFieldEmailAddress)
}

// SetEmailID sets the EmailID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SentTo) SetEmailID(emailID *string) {
	s.EmailID = emailID
	s.require(sentToFieldEmailID)
}

// SetGmtOffset sets the GmtOffset field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SentTo) SetGmtOffset(gmtOffset *int) {
	s.GmtOffset = gmtOffset
	s.require(sentToFieldGmtOffset)
}

// SetLastOpen sets the LastOpen field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SentTo) SetLastOpen(lastOpen *time.Time) {
	s.LastOpen = lastOpen
	s.require(sentToFieldLastOpen)
}

// SetListID sets the ListID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SentTo) SetListID(listID *string) {
	s.ListID = listID
	s.require(sentToFieldListID)
}

// SetListIsActive sets the ListIsActive field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SentTo) SetListIsActive(listIsActive *bool) {
	s.ListIsActive = listIsActive
	s.require(sentToFieldListIsActive)
}

// SetMergeFields sets the MergeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SentTo) SetMergeFields(mergeFields map[string]*SentToMergeFieldsValue) {
	s.MergeFields = mergeFields
	s.require(sentToFieldMergeFields)
}

// SetOpenCount sets the OpenCount field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SentTo) SetOpenCount(openCount *int) {
	s.OpenCount = openCount
	s.require(sentToFieldOpenCount)
}

// SetStatus sets the Status field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SentTo) SetStatus(status *SentToStatus) {
	s.Status = status
	s.require(sentToFieldStatus)
}

// SetVip sets the Vip field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SentTo) SetVip(vip *bool) {
	s.Vip = vip
	s.require(sentToFieldVip)
}

func (s *SentTo) UnmarshalJSON(data []byte) error {
	type embed SentTo
	var unmarshaler = struct {
		embed
		LastOpen *internal.DateTime `json:"last_open,omitempty"`
	}{
		embed: embed(*s),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*s = SentTo(unmarshaler.embed)
	s.LastOpen = unmarshaler.LastOpen.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SentTo) MarshalJSON() ([]byte, error) {
	type embed SentTo
	var marshaler = struct {
		embed
		LastOpen *internal.DateTime `json:"last_open,omitempty"`
	}{
		embed:    embed(*s),
		LastOpen: internal.NewOptionalDateTime(s.LastOpen),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SentTo) String() string {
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

// For A/B Split Campaigns, the group the member was apart of.
type SentToAbsplitGroup string

const (
	SentToAbsplitGroupA      SentToAbsplitGroup = "a"
	SentToAbsplitGroupB      SentToAbsplitGroup = "b"
	SentToAbsplitGroupWinner SentToAbsplitGroup = "winner"
)

func NewSentToAbsplitGroupFromString(s string) (SentToAbsplitGroup, error) {
	switch s {
	case "a":
		return SentToAbsplitGroupA, nil
	case "b":
		return SentToAbsplitGroupB, nil
	case "winner":
		return SentToAbsplitGroupWinner, nil
	}
	var t SentToAbsplitGroup
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SentToAbsplitGroup) Ptr() *SentToAbsplitGroup {
	return &s
}

var (
	sentToLinksItemFieldHref         = big.NewInt(1 << 0)
	sentToLinksItemFieldMethod       = big.NewInt(1 << 1)
	sentToLinksItemFieldRel          = big.NewInt(1 << 2)
	sentToLinksItemFieldSchema       = big.NewInt(1 << 3)
	sentToLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type SentToLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *SentToLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (s *SentToLinksItem) GetHref() *string {
	if s == nil {
		return nil
	}
	return s.Href
}

func (s *SentToLinksItem) GetMethod() *SentToLinksItemMethod {
	if s == nil {
		return nil
	}
	return s.Method
}

func (s *SentToLinksItem) GetRel() *string {
	if s == nil {
		return nil
	}
	return s.Rel
}

func (s *SentToLinksItem) GetSchema() *string {
	if s == nil {
		return nil
	}
	return s.Schema
}

func (s *SentToLinksItem) GetTargetSchema() *string {
	if s == nil {
		return nil
	}
	return s.TargetSchema
}

func (s *SentToLinksItem) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SentToLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SentToLinksItem) SetHref(href *string) {
	s.Href = href
	s.require(sentToLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SentToLinksItem) SetMethod(method *SentToLinksItemMethod) {
	s.Method = method
	s.require(sentToLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SentToLinksItem) SetRel(rel *string) {
	s.Rel = rel
	s.require(sentToLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SentToLinksItem) SetSchema(schema *string) {
	s.Schema = schema
	s.require(sentToLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SentToLinksItem) SetTargetSchema(targetSchema *string) {
	s.TargetSchema = targetSchema
	s.require(sentToLinksItemFieldTargetSchema)
}

func (s *SentToLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler SentToLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SentToLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SentToLinksItem) MarshalJSON() ([]byte, error) {
	type embed SentToLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SentToLinksItem) String() string {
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
type SentToLinksItemMethod string

const (
	SentToLinksItemMethodGet     SentToLinksItemMethod = "GET"
	SentToLinksItemMethodPost    SentToLinksItemMethod = "POST"
	SentToLinksItemMethodPut     SentToLinksItemMethod = "PUT"
	SentToLinksItemMethodPatch   SentToLinksItemMethod = "PATCH"
	SentToLinksItemMethodDelete  SentToLinksItemMethod = "DELETE"
	SentToLinksItemMethodOptions SentToLinksItemMethod = "OPTIONS"
	SentToLinksItemMethodHead    SentToLinksItemMethod = "HEAD"
)

func NewSentToLinksItemMethodFromString(s string) (SentToLinksItemMethod, error) {
	switch s {
	case "GET":
		return SentToLinksItemMethodGet, nil
	case "POST":
		return SentToLinksItemMethodPost, nil
	case "PUT":
		return SentToLinksItemMethodPut, nil
	case "PATCH":
		return SentToLinksItemMethodPatch, nil
	case "DELETE":
		return SentToLinksItemMethodDelete, nil
	case "OPTIONS":
		return SentToLinksItemMethodOptions, nil
	case "HEAD":
		return SentToLinksItemMethodHead, nil
	}
	var t SentToLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SentToLinksItemMethod) Ptr() *SentToLinksItemMethod {
	return &s
}

// This object's keys are merge tags (like FNAME). It's values are the values to be added to the merge field.
type SentToMergeFieldsValue struct {
	SentToMergeFieldsValueAddr1 *SentToMergeFieldsValueAddr1
	String                      string
	Double                      float64

	typ string
}

func (s *SentToMergeFieldsValue) GetSentToMergeFieldsValueAddr1() *SentToMergeFieldsValueAddr1 {
	if s == nil {
		return nil
	}
	return s.SentToMergeFieldsValueAddr1
}

func (s *SentToMergeFieldsValue) GetString() string {
	if s == nil {
		return ""
	}
	return s.String
}

func (s *SentToMergeFieldsValue) GetDouble() float64 {
	if s == nil {
		return 0
	}
	return s.Double
}

func (s *SentToMergeFieldsValue) UnmarshalJSON(data []byte) error {
	if internal.MatchesObjectKeys(data, []string{"addr1", "addr2", "city", "state", "zip", "country"}, []string{"addr1", "city", "state", "zip"}) {
		valueSentToMergeFieldsValueAddr1 := new(SentToMergeFieldsValueAddr1)
		if err := json.Unmarshal(data, &valueSentToMergeFieldsValueAddr1); err == nil {
			s.typ = "SentToMergeFieldsValueAddr1"
			s.SentToMergeFieldsValueAddr1 = valueSentToMergeFieldsValueAddr1
			return nil
		}
	}
	var valueString string
	if err := json.Unmarshal(data, &valueString); err == nil {
		s.typ = "String"
		s.String = valueString
		return nil
	}
	var valueDouble float64
	if err := json.Unmarshal(data, &valueDouble); err == nil {
		s.typ = "Double"
		s.Double = valueDouble
		return nil
	}
	if internal.HasObjectKeys(data, []string{"addr1", "city", "state", "zip"}) {
		valueSentToMergeFieldsValueAddr1 := new(SentToMergeFieldsValueAddr1)
		if err := json.Unmarshal(data, &valueSentToMergeFieldsValueAddr1); err == nil {
			s.typ = "SentToMergeFieldsValueAddr1"
			s.SentToMergeFieldsValueAddr1 = valueSentToMergeFieldsValueAddr1
			return nil
		}
	}
	valueSentToMergeFieldsValueAddr1 := new(SentToMergeFieldsValueAddr1)
	if err := json.Unmarshal(data, &valueSentToMergeFieldsValueAddr1); err == nil {
		s.typ = "SentToMergeFieldsValueAddr1"
		s.SentToMergeFieldsValueAddr1 = valueSentToMergeFieldsValueAddr1
		return nil
	}
	return fmt.Errorf("%s cannot be deserialized as a %T", data, s)
}

func (s SentToMergeFieldsValue) MarshalJSON() ([]byte, error) {
	if s.typ == "SentToMergeFieldsValueAddr1" || s.SentToMergeFieldsValueAddr1 != nil {
		return json.Marshal(s.SentToMergeFieldsValueAddr1)
	}
	if s.typ == "String" || s.String != "" {
		return json.Marshal(s.String)
	}
	if s.typ == "Double" || s.Double != 0 {
		return json.Marshal(s.Double)
	}
	return nil, fmt.Errorf("type %T does not include a non-empty union type", s)
}

type SentToMergeFieldsValueVisitor interface {
	VisitSentToMergeFieldsValueAddr1(*SentToMergeFieldsValueAddr1) error
	VisitString(string) error
	VisitDouble(float64) error
}

func (s *SentToMergeFieldsValue) Accept(visitor SentToMergeFieldsValueVisitor) error {
	if s.typ == "SentToMergeFieldsValueAddr1" || s.SentToMergeFieldsValueAddr1 != nil {
		return visitor.VisitSentToMergeFieldsValueAddr1(s.SentToMergeFieldsValueAddr1)
	}
	if s.typ == "String" || s.String != "" {
		return visitor.VisitString(s.String)
	}
	if s.typ == "Double" || s.Double != 0 {
		return visitor.VisitDouble(s.Double)
	}
	return fmt.Errorf("type %T does not include a non-empty union type", s)
}

var (
	sentToMergeFieldsValueAddr1FieldAddr1   = big.NewInt(1 << 0)
	sentToMergeFieldsValueAddr1FieldAddr2   = big.NewInt(1 << 1)
	sentToMergeFieldsValueAddr1FieldCity    = big.NewInt(1 << 2)
	sentToMergeFieldsValueAddr1FieldState   = big.NewInt(1 << 3)
	sentToMergeFieldsValueAddr1FieldZip     = big.NewInt(1 << 4)
	sentToMergeFieldsValueAddr1FieldCountry = big.NewInt(1 << 5)
)

type SentToMergeFieldsValueAddr1 struct {
	Addr1   string  `json:"addr1" url:"addr1"`
	Addr2   *string `json:"addr2,omitempty" url:"addr2,omitempty"`
	City    string  `json:"city" url:"city"`
	State   string  `json:"state" url:"state"`
	Zip     string  `json:"zip" url:"zip"`
	Country *string `json:"country,omitempty" url:"country,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SentToMergeFieldsValueAddr1) GetAddr1() string {
	if s == nil {
		return ""
	}
	return s.Addr1
}

func (s *SentToMergeFieldsValueAddr1) GetAddr2() *string {
	if s == nil {
		return nil
	}
	return s.Addr2
}

func (s *SentToMergeFieldsValueAddr1) GetCity() string {
	if s == nil {
		return ""
	}
	return s.City
}

func (s *SentToMergeFieldsValueAddr1) GetState() string {
	if s == nil {
		return ""
	}
	return s.State
}

func (s *SentToMergeFieldsValueAddr1) GetZip() string {
	if s == nil {
		return ""
	}
	return s.Zip
}

func (s *SentToMergeFieldsValueAddr1) GetCountry() *string {
	if s == nil {
		return nil
	}
	return s.Country
}

func (s *SentToMergeFieldsValueAddr1) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SentToMergeFieldsValueAddr1) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetAddr1 sets the Addr1 field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SentToMergeFieldsValueAddr1) SetAddr1(addr1 string) {
	s.Addr1 = addr1
	s.require(sentToMergeFieldsValueAddr1FieldAddr1)
}

// SetAddr2 sets the Addr2 field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SentToMergeFieldsValueAddr1) SetAddr2(addr2 *string) {
	s.Addr2 = addr2
	s.require(sentToMergeFieldsValueAddr1FieldAddr2)
}

// SetCity sets the City field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SentToMergeFieldsValueAddr1) SetCity(city string) {
	s.City = city
	s.require(sentToMergeFieldsValueAddr1FieldCity)
}

// SetState sets the State field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SentToMergeFieldsValueAddr1) SetState(state string) {
	s.State = state
	s.require(sentToMergeFieldsValueAddr1FieldState)
}

// SetZip sets the Zip field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SentToMergeFieldsValueAddr1) SetZip(zip string) {
	s.Zip = zip
	s.require(sentToMergeFieldsValueAddr1FieldZip)
}

// SetCountry sets the Country field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SentToMergeFieldsValueAddr1) SetCountry(country *string) {
	s.Country = country
	s.require(sentToMergeFieldsValueAddr1FieldCountry)
}

func (s *SentToMergeFieldsValueAddr1) UnmarshalJSON(data []byte) error {
	type unmarshaler SentToMergeFieldsValueAddr1
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SentToMergeFieldsValueAddr1(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SentToMergeFieldsValueAddr1) MarshalJSON() ([]byte, error) {
	type embed SentToMergeFieldsValueAddr1
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SentToMergeFieldsValueAddr1) String() string {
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

// The status of the email delivered to this subscriber. `hard` and `soft` refer to different [bounce types](https://mailchimp.com/help/soft-vs-hard-bounces/).
type SentToStatus string

const (
	SentToStatusSent SentToStatus = "sent"
	SentToStatusHard SentToStatus = "hard"
	SentToStatusSoft SentToStatus = "soft"
)

func NewSentToStatusFromString(s string) (SentToStatus, error) {
	switch s {
	case "sent":
		return SentToStatusSent, nil
	case "hard":
		return SentToStatusHard, nil
	case "soft":
		return SentToStatusSoft, nil
	}
	var t SentToStatus
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SentToStatus) Ptr() *SentToStatus {
	return &s
}

var (
	unsubscribesFieldLinks        = big.NewInt(1 << 0)
	unsubscribesFieldCampaignID   = big.NewInt(1 << 1)
	unsubscribesFieldEmailAddress = big.NewInt(1 << 2)
	unsubscribesFieldEmailID      = big.NewInt(1 << 3)
	unsubscribesFieldListID       = big.NewInt(1 << 4)
	unsubscribesFieldListIsActive = big.NewInt(1 << 5)
	unsubscribesFieldMergeFields  = big.NewInt(1 << 6)
	unsubscribesFieldReason       = big.NewInt(1 << 7)
	unsubscribesFieldTimestamp    = big.NewInt(1 << 8)
	unsubscribesFieldVip          = big.NewInt(1 << 9)
)

// A member who unsubscribed from a specific campaign.
type Unsubscribes struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*UnsubscribesLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// The campaign id.
	CampaignID *string `json:"campaign_id,omitempty" url:"campaign_id,omitempty"`
	// Email address for a subscriber.
	EmailAddress *string `json:"email_address,omitempty" url:"email_address,omitempty"`
	// The MD5 hash of the lowercase version of the list member's email address.
	EmailID *string `json:"email_id,omitempty" url:"email_id,omitempty"`
	// The list id.
	ListID *string `json:"list_id,omitempty" url:"list_id,omitempty"`
	// The status of the list used, namely if it's deleted or disabled.
	ListIsActive *bool `json:"list_is_active,omitempty" url:"list_is_active,omitempty"`
	// A dictionary of merge fields where the keys are the merge tags. See the [Merge Fields documentation](https://mailchimp.com/developer/marketing/docs/merge-fields/#structure) for more about the structure.
	MergeFields map[string]*UnsubscribesMergeFieldsValue `json:"merge_fields,omitempty" url:"merge_fields,omitempty"`
	// If available, the reason listed by the member for unsubscribing.
	Reason *string `json:"reason,omitempty" url:"reason,omitempty"`
	// The date and time the member opted-out in ISO 8601 format.
	Timestamp *time.Time `json:"timestamp,omitempty" url:"timestamp,omitempty"`
	// [VIP status](https://mailchimp.com/help/designate-and-send-to-vip-contacts/) for subscriber.
	Vip *bool `json:"vip,omitempty" url:"vip,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (u *Unsubscribes) GetLinks() []*UnsubscribesLinksItem {
	if u == nil {
		return nil
	}
	return u.Links
}

func (u *Unsubscribes) GetCampaignID() *string {
	if u == nil {
		return nil
	}
	return u.CampaignID
}

func (u *Unsubscribes) GetEmailAddress() *string {
	if u == nil {
		return nil
	}
	return u.EmailAddress
}

func (u *Unsubscribes) GetEmailID() *string {
	if u == nil {
		return nil
	}
	return u.EmailID
}

func (u *Unsubscribes) GetListID() *string {
	if u == nil {
		return nil
	}
	return u.ListID
}

func (u *Unsubscribes) GetListIsActive() *bool {
	if u == nil {
		return nil
	}
	return u.ListIsActive
}

func (u *Unsubscribes) GetMergeFields() map[string]*UnsubscribesMergeFieldsValue {
	if u == nil {
		return nil
	}
	return u.MergeFields
}

func (u *Unsubscribes) GetReason() *string {
	if u == nil {
		return nil
	}
	return u.Reason
}

func (u *Unsubscribes) GetTimestamp() *time.Time {
	if u == nil {
		return nil
	}
	return u.Timestamp
}

func (u *Unsubscribes) GetVip() *bool {
	if u == nil {
		return nil
	}
	return u.Vip
}

func (u *Unsubscribes) GetExtraProperties() map[string]interface{} {
	if u == nil {
		return nil
	}
	return u.extraProperties
}

func (u *Unsubscribes) require(field *big.Int) {
	next := new(big.Int)
	if u.explicitFields != nil {
		next.Set(u.explicitFields)
	}
	next.Or(next, field)
	u.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *Unsubscribes) SetLinks(links []*UnsubscribesLinksItem) {
	u.Links = links
	u.require(unsubscribesFieldLinks)
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *Unsubscribes) SetCampaignID(campaignID *string) {
	u.CampaignID = campaignID
	u.require(unsubscribesFieldCampaignID)
}

// SetEmailAddress sets the EmailAddress field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *Unsubscribes) SetEmailAddress(emailAddress *string) {
	u.EmailAddress = emailAddress
	u.require(unsubscribesFieldEmailAddress)
}

// SetEmailID sets the EmailID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *Unsubscribes) SetEmailID(emailID *string) {
	u.EmailID = emailID
	u.require(unsubscribesFieldEmailID)
}

// SetListID sets the ListID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *Unsubscribes) SetListID(listID *string) {
	u.ListID = listID
	u.require(unsubscribesFieldListID)
}

// SetListIsActive sets the ListIsActive field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *Unsubscribes) SetListIsActive(listIsActive *bool) {
	u.ListIsActive = listIsActive
	u.require(unsubscribesFieldListIsActive)
}

// SetMergeFields sets the MergeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *Unsubscribes) SetMergeFields(mergeFields map[string]*UnsubscribesMergeFieldsValue) {
	u.MergeFields = mergeFields
	u.require(unsubscribesFieldMergeFields)
}

// SetReason sets the Reason field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *Unsubscribes) SetReason(reason *string) {
	u.Reason = reason
	u.require(unsubscribesFieldReason)
}

// SetTimestamp sets the Timestamp field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *Unsubscribes) SetTimestamp(timestamp *time.Time) {
	u.Timestamp = timestamp
	u.require(unsubscribesFieldTimestamp)
}

// SetVip sets the Vip field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *Unsubscribes) SetVip(vip *bool) {
	u.Vip = vip
	u.require(unsubscribesFieldVip)
}

func (u *Unsubscribes) UnmarshalJSON(data []byte) error {
	type embed Unsubscribes
	var unmarshaler = struct {
		embed
		Timestamp *internal.DateTime `json:"timestamp,omitempty"`
	}{
		embed: embed(*u),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*u = Unsubscribes(unmarshaler.embed)
	u.Timestamp = unmarshaler.Timestamp.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *u)
	if err != nil {
		return err
	}
	u.extraProperties = extraProperties
	u.rawJSON = json.RawMessage(data)
	return nil
}

func (u *Unsubscribes) MarshalJSON() ([]byte, error) {
	type embed Unsubscribes
	var marshaler = struct {
		embed
		Timestamp *internal.DateTime `json:"timestamp,omitempty"`
	}{
		embed:     embed(*u),
		Timestamp: internal.NewOptionalDateTime(u.Timestamp),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, u.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (u *Unsubscribes) String() string {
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
	unsubscribesLinksItemFieldHref         = big.NewInt(1 << 0)
	unsubscribesLinksItemFieldMethod       = big.NewInt(1 << 1)
	unsubscribesLinksItemFieldRel          = big.NewInt(1 << 2)
	unsubscribesLinksItemFieldSchema       = big.NewInt(1 << 3)
	unsubscribesLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type UnsubscribesLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *UnsubscribesLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (u *UnsubscribesLinksItem) GetHref() *string {
	if u == nil {
		return nil
	}
	return u.Href
}

func (u *UnsubscribesLinksItem) GetMethod() *UnsubscribesLinksItemMethod {
	if u == nil {
		return nil
	}
	return u.Method
}

func (u *UnsubscribesLinksItem) GetRel() *string {
	if u == nil {
		return nil
	}
	return u.Rel
}

func (u *UnsubscribesLinksItem) GetSchema() *string {
	if u == nil {
		return nil
	}
	return u.Schema
}

func (u *UnsubscribesLinksItem) GetTargetSchema() *string {
	if u == nil {
		return nil
	}
	return u.TargetSchema
}

func (u *UnsubscribesLinksItem) GetExtraProperties() map[string]interface{} {
	if u == nil {
		return nil
	}
	return u.extraProperties
}

func (u *UnsubscribesLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if u.explicitFields != nil {
		next.Set(u.explicitFields)
	}
	next.Or(next, field)
	u.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UnsubscribesLinksItem) SetHref(href *string) {
	u.Href = href
	u.require(unsubscribesLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UnsubscribesLinksItem) SetMethod(method *UnsubscribesLinksItemMethod) {
	u.Method = method
	u.require(unsubscribesLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UnsubscribesLinksItem) SetRel(rel *string) {
	u.Rel = rel
	u.require(unsubscribesLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UnsubscribesLinksItem) SetSchema(schema *string) {
	u.Schema = schema
	u.require(unsubscribesLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UnsubscribesLinksItem) SetTargetSchema(targetSchema *string) {
	u.TargetSchema = targetSchema
	u.require(unsubscribesLinksItemFieldTargetSchema)
}

func (u *UnsubscribesLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler UnsubscribesLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*u = UnsubscribesLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *u)
	if err != nil {
		return err
	}
	u.extraProperties = extraProperties
	u.rawJSON = json.RawMessage(data)
	return nil
}

func (u *UnsubscribesLinksItem) MarshalJSON() ([]byte, error) {
	type embed UnsubscribesLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*u),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, u.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (u *UnsubscribesLinksItem) String() string {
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
type UnsubscribesLinksItemMethod string

const (
	UnsubscribesLinksItemMethodGet     UnsubscribesLinksItemMethod = "GET"
	UnsubscribesLinksItemMethodPost    UnsubscribesLinksItemMethod = "POST"
	UnsubscribesLinksItemMethodPut     UnsubscribesLinksItemMethod = "PUT"
	UnsubscribesLinksItemMethodPatch   UnsubscribesLinksItemMethod = "PATCH"
	UnsubscribesLinksItemMethodDelete  UnsubscribesLinksItemMethod = "DELETE"
	UnsubscribesLinksItemMethodOptions UnsubscribesLinksItemMethod = "OPTIONS"
	UnsubscribesLinksItemMethodHead    UnsubscribesLinksItemMethod = "HEAD"
)

func NewUnsubscribesLinksItemMethodFromString(s string) (UnsubscribesLinksItemMethod, error) {
	switch s {
	case "GET":
		return UnsubscribesLinksItemMethodGet, nil
	case "POST":
		return UnsubscribesLinksItemMethodPost, nil
	case "PUT":
		return UnsubscribesLinksItemMethodPut, nil
	case "PATCH":
		return UnsubscribesLinksItemMethodPatch, nil
	case "DELETE":
		return UnsubscribesLinksItemMethodDelete, nil
	case "OPTIONS":
		return UnsubscribesLinksItemMethodOptions, nil
	case "HEAD":
		return UnsubscribesLinksItemMethodHead, nil
	}
	var t UnsubscribesLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (u UnsubscribesLinksItemMethod) Ptr() *UnsubscribesLinksItemMethod {
	return &u
}

// This object's keys are merge tags (like FNAME). It's values are the values to be added to the merge field.
type UnsubscribesMergeFieldsValue struct {
	UnsubscribesMergeFieldsValueAddr1 *UnsubscribesMergeFieldsValueAddr1
	String                            string
	Double                            float64

	typ string
}

func (u *UnsubscribesMergeFieldsValue) GetUnsubscribesMergeFieldsValueAddr1() *UnsubscribesMergeFieldsValueAddr1 {
	if u == nil {
		return nil
	}
	return u.UnsubscribesMergeFieldsValueAddr1
}

func (u *UnsubscribesMergeFieldsValue) GetString() string {
	if u == nil {
		return ""
	}
	return u.String
}

func (u *UnsubscribesMergeFieldsValue) GetDouble() float64 {
	if u == nil {
		return 0
	}
	return u.Double
}

func (u *UnsubscribesMergeFieldsValue) UnmarshalJSON(data []byte) error {
	if internal.MatchesObjectKeys(data, []string{"addr1", "addr2", "city", "state", "zip", "country"}, []string{"addr1", "city", "state", "zip"}) {
		valueUnsubscribesMergeFieldsValueAddr1 := new(UnsubscribesMergeFieldsValueAddr1)
		if err := json.Unmarshal(data, &valueUnsubscribesMergeFieldsValueAddr1); err == nil {
			u.typ = "UnsubscribesMergeFieldsValueAddr1"
			u.UnsubscribesMergeFieldsValueAddr1 = valueUnsubscribesMergeFieldsValueAddr1
			return nil
		}
	}
	var valueString string
	if err := json.Unmarshal(data, &valueString); err == nil {
		u.typ = "String"
		u.String = valueString
		return nil
	}
	var valueDouble float64
	if err := json.Unmarshal(data, &valueDouble); err == nil {
		u.typ = "Double"
		u.Double = valueDouble
		return nil
	}
	if internal.HasObjectKeys(data, []string{"addr1", "city", "state", "zip"}) {
		valueUnsubscribesMergeFieldsValueAddr1 := new(UnsubscribesMergeFieldsValueAddr1)
		if err := json.Unmarshal(data, &valueUnsubscribesMergeFieldsValueAddr1); err == nil {
			u.typ = "UnsubscribesMergeFieldsValueAddr1"
			u.UnsubscribesMergeFieldsValueAddr1 = valueUnsubscribesMergeFieldsValueAddr1
			return nil
		}
	}
	valueUnsubscribesMergeFieldsValueAddr1 := new(UnsubscribesMergeFieldsValueAddr1)
	if err := json.Unmarshal(data, &valueUnsubscribesMergeFieldsValueAddr1); err == nil {
		u.typ = "UnsubscribesMergeFieldsValueAddr1"
		u.UnsubscribesMergeFieldsValueAddr1 = valueUnsubscribesMergeFieldsValueAddr1
		return nil
	}
	return fmt.Errorf("%s cannot be deserialized as a %T", data, u)
}

func (u UnsubscribesMergeFieldsValue) MarshalJSON() ([]byte, error) {
	if u.typ == "UnsubscribesMergeFieldsValueAddr1" || u.UnsubscribesMergeFieldsValueAddr1 != nil {
		return json.Marshal(u.UnsubscribesMergeFieldsValueAddr1)
	}
	if u.typ == "String" || u.String != "" {
		return json.Marshal(u.String)
	}
	if u.typ == "Double" || u.Double != 0 {
		return json.Marshal(u.Double)
	}
	return nil, fmt.Errorf("type %T does not include a non-empty union type", u)
}

type UnsubscribesMergeFieldsValueVisitor interface {
	VisitUnsubscribesMergeFieldsValueAddr1(*UnsubscribesMergeFieldsValueAddr1) error
	VisitString(string) error
	VisitDouble(float64) error
}

func (u *UnsubscribesMergeFieldsValue) Accept(visitor UnsubscribesMergeFieldsValueVisitor) error {
	if u.typ == "UnsubscribesMergeFieldsValueAddr1" || u.UnsubscribesMergeFieldsValueAddr1 != nil {
		return visitor.VisitUnsubscribesMergeFieldsValueAddr1(u.UnsubscribesMergeFieldsValueAddr1)
	}
	if u.typ == "String" || u.String != "" {
		return visitor.VisitString(u.String)
	}
	if u.typ == "Double" || u.Double != 0 {
		return visitor.VisitDouble(u.Double)
	}
	return fmt.Errorf("type %T does not include a non-empty union type", u)
}

var (
	unsubscribesMergeFieldsValueAddr1FieldAddr1   = big.NewInt(1 << 0)
	unsubscribesMergeFieldsValueAddr1FieldAddr2   = big.NewInt(1 << 1)
	unsubscribesMergeFieldsValueAddr1FieldCity    = big.NewInt(1 << 2)
	unsubscribesMergeFieldsValueAddr1FieldState   = big.NewInt(1 << 3)
	unsubscribesMergeFieldsValueAddr1FieldZip     = big.NewInt(1 << 4)
	unsubscribesMergeFieldsValueAddr1FieldCountry = big.NewInt(1 << 5)
)

type UnsubscribesMergeFieldsValueAddr1 struct {
	Addr1   string  `json:"addr1" url:"addr1"`
	Addr2   *string `json:"addr2,omitempty" url:"addr2,omitempty"`
	City    string  `json:"city" url:"city"`
	State   string  `json:"state" url:"state"`
	Zip     string  `json:"zip" url:"zip"`
	Country *string `json:"country,omitempty" url:"country,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (u *UnsubscribesMergeFieldsValueAddr1) GetAddr1() string {
	if u == nil {
		return ""
	}
	return u.Addr1
}

func (u *UnsubscribesMergeFieldsValueAddr1) GetAddr2() *string {
	if u == nil {
		return nil
	}
	return u.Addr2
}

func (u *UnsubscribesMergeFieldsValueAddr1) GetCity() string {
	if u == nil {
		return ""
	}
	return u.City
}

func (u *UnsubscribesMergeFieldsValueAddr1) GetState() string {
	if u == nil {
		return ""
	}
	return u.State
}

func (u *UnsubscribesMergeFieldsValueAddr1) GetZip() string {
	if u == nil {
		return ""
	}
	return u.Zip
}

func (u *UnsubscribesMergeFieldsValueAddr1) GetCountry() *string {
	if u == nil {
		return nil
	}
	return u.Country
}

func (u *UnsubscribesMergeFieldsValueAddr1) GetExtraProperties() map[string]interface{} {
	if u == nil {
		return nil
	}
	return u.extraProperties
}

func (u *UnsubscribesMergeFieldsValueAddr1) require(field *big.Int) {
	next := new(big.Int)
	if u.explicitFields != nil {
		next.Set(u.explicitFields)
	}
	next.Or(next, field)
	u.explicitFields = next
}

// SetAddr1 sets the Addr1 field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UnsubscribesMergeFieldsValueAddr1) SetAddr1(addr1 string) {
	u.Addr1 = addr1
	u.require(unsubscribesMergeFieldsValueAddr1FieldAddr1)
}

// SetAddr2 sets the Addr2 field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UnsubscribesMergeFieldsValueAddr1) SetAddr2(addr2 *string) {
	u.Addr2 = addr2
	u.require(unsubscribesMergeFieldsValueAddr1FieldAddr2)
}

// SetCity sets the City field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UnsubscribesMergeFieldsValueAddr1) SetCity(city string) {
	u.City = city
	u.require(unsubscribesMergeFieldsValueAddr1FieldCity)
}

// SetState sets the State field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UnsubscribesMergeFieldsValueAddr1) SetState(state string) {
	u.State = state
	u.require(unsubscribesMergeFieldsValueAddr1FieldState)
}

// SetZip sets the Zip field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UnsubscribesMergeFieldsValueAddr1) SetZip(zip string) {
	u.Zip = zip
	u.require(unsubscribesMergeFieldsValueAddr1FieldZip)
}

// SetCountry sets the Country field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UnsubscribesMergeFieldsValueAddr1) SetCountry(country *string) {
	u.Country = country
	u.require(unsubscribesMergeFieldsValueAddr1FieldCountry)
}

func (u *UnsubscribesMergeFieldsValueAddr1) UnmarshalJSON(data []byte) error {
	type unmarshaler UnsubscribesMergeFieldsValueAddr1
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*u = UnsubscribesMergeFieldsValueAddr1(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *u)
	if err != nil {
		return err
	}
	u.extraProperties = extraProperties
	u.rawJSON = json.RawMessage(data)
	return nil
}

func (u *UnsubscribesMergeFieldsValueAddr1) MarshalJSON() ([]byte, error) {
	type embed UnsubscribesMergeFieldsValueAddr1
	var marshaler = struct {
		embed
	}{
		embed: embed(*u),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, u.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (u *UnsubscribesMergeFieldsValueAddr1) String() string {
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
	listAbuseReportsReportsResponseFieldLinks        = big.NewInt(1 << 0)
	listAbuseReportsReportsResponseFieldAbuseReports = big.NewInt(1 << 1)
	listAbuseReportsReportsResponseFieldCampaignID   = big.NewInt(1 << 2)
	listAbuseReportsReportsResponseFieldTotalItems   = big.NewInt(1 << 3)
)

// A list of abuse complaints for a specific list.
type ListAbuseReportsReportsResponse struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*ListAbuseReportsReportsResponseLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// An array of objects, each representing an abuse report resource.
	AbuseReports []*AbuseComplaint `json:"abuse_reports,omitempty" url:"abuse_reports,omitempty"`
	// The campaign id.
	CampaignID *string `json:"campaign_id,omitempty" url:"campaign_id,omitempty"`
	// The total number of items matching the query regardless of pagination.
	TotalItems *int `json:"total_items,omitempty" url:"total_items,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListAbuseReportsReportsResponse) GetLinks() []*ListAbuseReportsReportsResponseLinksItem {
	if l == nil {
		return nil
	}
	return l.Links
}

func (l *ListAbuseReportsReportsResponse) GetAbuseReports() []*AbuseComplaint {
	if l == nil {
		return nil
	}
	return l.AbuseReports
}

func (l *ListAbuseReportsReportsResponse) GetCampaignID() *string {
	if l == nil {
		return nil
	}
	return l.CampaignID
}

func (l *ListAbuseReportsReportsResponse) GetTotalItems() *int {
	if l == nil {
		return nil
	}
	return l.TotalItems
}

func (l *ListAbuseReportsReportsResponse) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListAbuseReportsReportsResponse) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListAbuseReportsReportsResponse) SetLinks(links []*ListAbuseReportsReportsResponseLinksItem) {
	l.Links = links
	l.require(listAbuseReportsReportsResponseFieldLinks)
}

// SetAbuseReports sets the AbuseReports field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListAbuseReportsReportsResponse) SetAbuseReports(abuseReports []*AbuseComplaint) {
	l.AbuseReports = abuseReports
	l.require(listAbuseReportsReportsResponseFieldAbuseReports)
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListAbuseReportsReportsResponse) SetCampaignID(campaignID *string) {
	l.CampaignID = campaignID
	l.require(listAbuseReportsReportsResponseFieldCampaignID)
}

// SetTotalItems sets the TotalItems field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListAbuseReportsReportsResponse) SetTotalItems(totalItems *int) {
	l.TotalItems = totalItems
	l.require(listAbuseReportsReportsResponseFieldTotalItems)
}

func (l *ListAbuseReportsReportsResponse) UnmarshalJSON(data []byte) error {
	type unmarshaler ListAbuseReportsReportsResponse
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListAbuseReportsReportsResponse(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListAbuseReportsReportsResponse) MarshalJSON() ([]byte, error) {
	type embed ListAbuseReportsReportsResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListAbuseReportsReportsResponse) String() string {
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
	listAbuseReportsReportsResponseLinksItemFieldHref         = big.NewInt(1 << 0)
	listAbuseReportsReportsResponseLinksItemFieldMethod       = big.NewInt(1 << 1)
	listAbuseReportsReportsResponseLinksItemFieldRel          = big.NewInt(1 << 2)
	listAbuseReportsReportsResponseLinksItemFieldSchema       = big.NewInt(1 << 3)
	listAbuseReportsReportsResponseLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type ListAbuseReportsReportsResponseLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *ListAbuseReportsReportsResponseLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (l *ListAbuseReportsReportsResponseLinksItem) GetHref() *string {
	if l == nil {
		return nil
	}
	return l.Href
}

func (l *ListAbuseReportsReportsResponseLinksItem) GetMethod() *ListAbuseReportsReportsResponseLinksItemMethod {
	if l == nil {
		return nil
	}
	return l.Method
}

func (l *ListAbuseReportsReportsResponseLinksItem) GetRel() *string {
	if l == nil {
		return nil
	}
	return l.Rel
}

func (l *ListAbuseReportsReportsResponseLinksItem) GetSchema() *string {
	if l == nil {
		return nil
	}
	return l.Schema
}

func (l *ListAbuseReportsReportsResponseLinksItem) GetTargetSchema() *string {
	if l == nil {
		return nil
	}
	return l.TargetSchema
}

func (l *ListAbuseReportsReportsResponseLinksItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListAbuseReportsReportsResponseLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListAbuseReportsReportsResponseLinksItem) SetHref(href *string) {
	l.Href = href
	l.require(listAbuseReportsReportsResponseLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListAbuseReportsReportsResponseLinksItem) SetMethod(method *ListAbuseReportsReportsResponseLinksItemMethod) {
	l.Method = method
	l.require(listAbuseReportsReportsResponseLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListAbuseReportsReportsResponseLinksItem) SetRel(rel *string) {
	l.Rel = rel
	l.require(listAbuseReportsReportsResponseLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListAbuseReportsReportsResponseLinksItem) SetSchema(schema *string) {
	l.Schema = schema
	l.require(listAbuseReportsReportsResponseLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListAbuseReportsReportsResponseLinksItem) SetTargetSchema(targetSchema *string) {
	l.TargetSchema = targetSchema
	l.require(listAbuseReportsReportsResponseLinksItemFieldTargetSchema)
}

func (l *ListAbuseReportsReportsResponseLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListAbuseReportsReportsResponseLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListAbuseReportsReportsResponseLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListAbuseReportsReportsResponseLinksItem) MarshalJSON() ([]byte, error) {
	type embed ListAbuseReportsReportsResponseLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListAbuseReportsReportsResponseLinksItem) String() string {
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
type ListAbuseReportsReportsResponseLinksItemMethod string

const (
	ListAbuseReportsReportsResponseLinksItemMethodGet     ListAbuseReportsReportsResponseLinksItemMethod = "GET"
	ListAbuseReportsReportsResponseLinksItemMethodPost    ListAbuseReportsReportsResponseLinksItemMethod = "POST"
	ListAbuseReportsReportsResponseLinksItemMethodPut     ListAbuseReportsReportsResponseLinksItemMethod = "PUT"
	ListAbuseReportsReportsResponseLinksItemMethodPatch   ListAbuseReportsReportsResponseLinksItemMethod = "PATCH"
	ListAbuseReportsReportsResponseLinksItemMethodDelete  ListAbuseReportsReportsResponseLinksItemMethod = "DELETE"
	ListAbuseReportsReportsResponseLinksItemMethodOptions ListAbuseReportsReportsResponseLinksItemMethod = "OPTIONS"
	ListAbuseReportsReportsResponseLinksItemMethodHead    ListAbuseReportsReportsResponseLinksItemMethod = "HEAD"
)

func NewListAbuseReportsReportsResponseLinksItemMethodFromString(s string) (ListAbuseReportsReportsResponseLinksItemMethod, error) {
	switch s {
	case "GET":
		return ListAbuseReportsReportsResponseLinksItemMethodGet, nil
	case "POST":
		return ListAbuseReportsReportsResponseLinksItemMethodPost, nil
	case "PUT":
		return ListAbuseReportsReportsResponseLinksItemMethodPut, nil
	case "PATCH":
		return ListAbuseReportsReportsResponseLinksItemMethodPatch, nil
	case "DELETE":
		return ListAbuseReportsReportsResponseLinksItemMethodDelete, nil
	case "OPTIONS":
		return ListAbuseReportsReportsResponseLinksItemMethodOptions, nil
	case "HEAD":
		return ListAbuseReportsReportsResponseLinksItemMethodHead, nil
	}
	var t ListAbuseReportsReportsResponseLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListAbuseReportsReportsResponseLinksItemMethod) Ptr() *ListAbuseReportsReportsResponseLinksItemMethod {
	return &l
}

var (
	listAdviceReportsResponseFieldLinks      = big.NewInt(1 << 0)
	listAdviceReportsResponseFieldAdvice     = big.NewInt(1 << 1)
	listAdviceReportsResponseFieldCampaignID = big.NewInt(1 << 2)
	listAdviceReportsResponseFieldTotalItems = big.NewInt(1 << 3)
)

// A list of feedback based on a campaign's statistics.
type ListAdviceReportsResponse struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*ListAdviceReportsResponseLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// An array of objects, each representing a point of campaign feedback.
	Advice []*ListAdviceReportsResponseAdviceItem `json:"advice,omitempty" url:"advice,omitempty"`
	// The campaign id.
	CampaignID *string `json:"campaign_id,omitempty" url:"campaign_id,omitempty"`
	// The total number of items matching the query regardless of pagination.
	TotalItems *int `json:"total_items,omitempty" url:"total_items,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListAdviceReportsResponse) GetLinks() []*ListAdviceReportsResponseLinksItem {
	if l == nil {
		return nil
	}
	return l.Links
}

func (l *ListAdviceReportsResponse) GetAdvice() []*ListAdviceReportsResponseAdviceItem {
	if l == nil {
		return nil
	}
	return l.Advice
}

func (l *ListAdviceReportsResponse) GetCampaignID() *string {
	if l == nil {
		return nil
	}
	return l.CampaignID
}

func (l *ListAdviceReportsResponse) GetTotalItems() *int {
	if l == nil {
		return nil
	}
	return l.TotalItems
}

func (l *ListAdviceReportsResponse) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListAdviceReportsResponse) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListAdviceReportsResponse) SetLinks(links []*ListAdviceReportsResponseLinksItem) {
	l.Links = links
	l.require(listAdviceReportsResponseFieldLinks)
}

// SetAdvice sets the Advice field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListAdviceReportsResponse) SetAdvice(advice []*ListAdviceReportsResponseAdviceItem) {
	l.Advice = advice
	l.require(listAdviceReportsResponseFieldAdvice)
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListAdviceReportsResponse) SetCampaignID(campaignID *string) {
	l.CampaignID = campaignID
	l.require(listAdviceReportsResponseFieldCampaignID)
}

// SetTotalItems sets the TotalItems field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListAdviceReportsResponse) SetTotalItems(totalItems *int) {
	l.TotalItems = totalItems
	l.require(listAdviceReportsResponseFieldTotalItems)
}

func (l *ListAdviceReportsResponse) UnmarshalJSON(data []byte) error {
	type unmarshaler ListAdviceReportsResponse
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListAdviceReportsResponse(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListAdviceReportsResponse) MarshalJSON() ([]byte, error) {
	type embed ListAdviceReportsResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListAdviceReportsResponse) String() string {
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
	listAdviceReportsResponseAdviceItemFieldLinks   = big.NewInt(1 << 0)
	listAdviceReportsResponseAdviceItemFieldMessage = big.NewInt(1 << 1)
	listAdviceReportsResponseAdviceItemFieldType    = big.NewInt(1 << 2)
)

// Campaign feedback details.
type ListAdviceReportsResponseAdviceItem struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*ListAdviceReportsResponseAdviceItemLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// The advice message.
	Message *string `json:"message,omitempty" url:"message,omitempty"`
	// The sentiment type for a feedback message.
	Type *ListAdviceReportsResponseAdviceItemType `json:"type,omitempty" url:"type,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListAdviceReportsResponseAdviceItem) GetLinks() []*ListAdviceReportsResponseAdviceItemLinksItem {
	if l == nil {
		return nil
	}
	return l.Links
}

func (l *ListAdviceReportsResponseAdviceItem) GetMessage() *string {
	if l == nil {
		return nil
	}
	return l.Message
}

func (l *ListAdviceReportsResponseAdviceItem) GetType() *ListAdviceReportsResponseAdviceItemType {
	if l == nil {
		return nil
	}
	return l.Type
}

func (l *ListAdviceReportsResponseAdviceItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListAdviceReportsResponseAdviceItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListAdviceReportsResponseAdviceItem) SetLinks(links []*ListAdviceReportsResponseAdviceItemLinksItem) {
	l.Links = links
	l.require(listAdviceReportsResponseAdviceItemFieldLinks)
}

// SetMessage sets the Message field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListAdviceReportsResponseAdviceItem) SetMessage(message *string) {
	l.Message = message
	l.require(listAdviceReportsResponseAdviceItemFieldMessage)
}

// SetType sets the Type field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListAdviceReportsResponseAdviceItem) SetType(type_ *ListAdviceReportsResponseAdviceItemType) {
	l.Type = type_
	l.require(listAdviceReportsResponseAdviceItemFieldType)
}

func (l *ListAdviceReportsResponseAdviceItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListAdviceReportsResponseAdviceItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListAdviceReportsResponseAdviceItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListAdviceReportsResponseAdviceItem) MarshalJSON() ([]byte, error) {
	type embed ListAdviceReportsResponseAdviceItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListAdviceReportsResponseAdviceItem) String() string {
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
	listAdviceReportsResponseAdviceItemLinksItemFieldHref         = big.NewInt(1 << 0)
	listAdviceReportsResponseAdviceItemLinksItemFieldMethod       = big.NewInt(1 << 1)
	listAdviceReportsResponseAdviceItemLinksItemFieldRel          = big.NewInt(1 << 2)
	listAdviceReportsResponseAdviceItemLinksItemFieldSchema       = big.NewInt(1 << 3)
	listAdviceReportsResponseAdviceItemLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type ListAdviceReportsResponseAdviceItemLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *ListAdviceReportsResponseAdviceItemLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (l *ListAdviceReportsResponseAdviceItemLinksItem) GetHref() *string {
	if l == nil {
		return nil
	}
	return l.Href
}

func (l *ListAdviceReportsResponseAdviceItemLinksItem) GetMethod() *ListAdviceReportsResponseAdviceItemLinksItemMethod {
	if l == nil {
		return nil
	}
	return l.Method
}

func (l *ListAdviceReportsResponseAdviceItemLinksItem) GetRel() *string {
	if l == nil {
		return nil
	}
	return l.Rel
}

func (l *ListAdviceReportsResponseAdviceItemLinksItem) GetSchema() *string {
	if l == nil {
		return nil
	}
	return l.Schema
}

func (l *ListAdviceReportsResponseAdviceItemLinksItem) GetTargetSchema() *string {
	if l == nil {
		return nil
	}
	return l.TargetSchema
}

func (l *ListAdviceReportsResponseAdviceItemLinksItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListAdviceReportsResponseAdviceItemLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListAdviceReportsResponseAdviceItemLinksItem) SetHref(href *string) {
	l.Href = href
	l.require(listAdviceReportsResponseAdviceItemLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListAdviceReportsResponseAdviceItemLinksItem) SetMethod(method *ListAdviceReportsResponseAdviceItemLinksItemMethod) {
	l.Method = method
	l.require(listAdviceReportsResponseAdviceItemLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListAdviceReportsResponseAdviceItemLinksItem) SetRel(rel *string) {
	l.Rel = rel
	l.require(listAdviceReportsResponseAdviceItemLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListAdviceReportsResponseAdviceItemLinksItem) SetSchema(schema *string) {
	l.Schema = schema
	l.require(listAdviceReportsResponseAdviceItemLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListAdviceReportsResponseAdviceItemLinksItem) SetTargetSchema(targetSchema *string) {
	l.TargetSchema = targetSchema
	l.require(listAdviceReportsResponseAdviceItemLinksItemFieldTargetSchema)
}

func (l *ListAdviceReportsResponseAdviceItemLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListAdviceReportsResponseAdviceItemLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListAdviceReportsResponseAdviceItemLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListAdviceReportsResponseAdviceItemLinksItem) MarshalJSON() ([]byte, error) {
	type embed ListAdviceReportsResponseAdviceItemLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListAdviceReportsResponseAdviceItemLinksItem) String() string {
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
type ListAdviceReportsResponseAdviceItemLinksItemMethod string

const (
	ListAdviceReportsResponseAdviceItemLinksItemMethodGet     ListAdviceReportsResponseAdviceItemLinksItemMethod = "GET"
	ListAdviceReportsResponseAdviceItemLinksItemMethodPost    ListAdviceReportsResponseAdviceItemLinksItemMethod = "POST"
	ListAdviceReportsResponseAdviceItemLinksItemMethodPut     ListAdviceReportsResponseAdviceItemLinksItemMethod = "PUT"
	ListAdviceReportsResponseAdviceItemLinksItemMethodPatch   ListAdviceReportsResponseAdviceItemLinksItemMethod = "PATCH"
	ListAdviceReportsResponseAdviceItemLinksItemMethodDelete  ListAdviceReportsResponseAdviceItemLinksItemMethod = "DELETE"
	ListAdviceReportsResponseAdviceItemLinksItemMethodOptions ListAdviceReportsResponseAdviceItemLinksItemMethod = "OPTIONS"
	ListAdviceReportsResponseAdviceItemLinksItemMethodHead    ListAdviceReportsResponseAdviceItemLinksItemMethod = "HEAD"
)

func NewListAdviceReportsResponseAdviceItemLinksItemMethodFromString(s string) (ListAdviceReportsResponseAdviceItemLinksItemMethod, error) {
	switch s {
	case "GET":
		return ListAdviceReportsResponseAdviceItemLinksItemMethodGet, nil
	case "POST":
		return ListAdviceReportsResponseAdviceItemLinksItemMethodPost, nil
	case "PUT":
		return ListAdviceReportsResponseAdviceItemLinksItemMethodPut, nil
	case "PATCH":
		return ListAdviceReportsResponseAdviceItemLinksItemMethodPatch, nil
	case "DELETE":
		return ListAdviceReportsResponseAdviceItemLinksItemMethodDelete, nil
	case "OPTIONS":
		return ListAdviceReportsResponseAdviceItemLinksItemMethodOptions, nil
	case "HEAD":
		return ListAdviceReportsResponseAdviceItemLinksItemMethodHead, nil
	}
	var t ListAdviceReportsResponseAdviceItemLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListAdviceReportsResponseAdviceItemLinksItemMethod) Ptr() *ListAdviceReportsResponseAdviceItemLinksItemMethod {
	return &l
}

// The sentiment type for a feedback message.
type ListAdviceReportsResponseAdviceItemType string

const (
	ListAdviceReportsResponseAdviceItemTypeNegative ListAdviceReportsResponseAdviceItemType = "negative"
	ListAdviceReportsResponseAdviceItemTypePositive ListAdviceReportsResponseAdviceItemType = "positive"
	ListAdviceReportsResponseAdviceItemTypeNeutral  ListAdviceReportsResponseAdviceItemType = "neutral"
)

func NewListAdviceReportsResponseAdviceItemTypeFromString(s string) (ListAdviceReportsResponseAdviceItemType, error) {
	switch s {
	case "negative":
		return ListAdviceReportsResponseAdviceItemTypeNegative, nil
	case "positive":
		return ListAdviceReportsResponseAdviceItemTypePositive, nil
	case "neutral":
		return ListAdviceReportsResponseAdviceItemTypeNeutral, nil
	}
	var t ListAdviceReportsResponseAdviceItemType
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListAdviceReportsResponseAdviceItemType) Ptr() *ListAdviceReportsResponseAdviceItemType {
	return &l
}

var (
	listAdviceReportsResponseLinksItemFieldHref         = big.NewInt(1 << 0)
	listAdviceReportsResponseLinksItemFieldMethod       = big.NewInt(1 << 1)
	listAdviceReportsResponseLinksItemFieldRel          = big.NewInt(1 << 2)
	listAdviceReportsResponseLinksItemFieldSchema       = big.NewInt(1 << 3)
	listAdviceReportsResponseLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type ListAdviceReportsResponseLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *ListAdviceReportsResponseLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (l *ListAdviceReportsResponseLinksItem) GetHref() *string {
	if l == nil {
		return nil
	}
	return l.Href
}

func (l *ListAdviceReportsResponseLinksItem) GetMethod() *ListAdviceReportsResponseLinksItemMethod {
	if l == nil {
		return nil
	}
	return l.Method
}

func (l *ListAdviceReportsResponseLinksItem) GetRel() *string {
	if l == nil {
		return nil
	}
	return l.Rel
}

func (l *ListAdviceReportsResponseLinksItem) GetSchema() *string {
	if l == nil {
		return nil
	}
	return l.Schema
}

func (l *ListAdviceReportsResponseLinksItem) GetTargetSchema() *string {
	if l == nil {
		return nil
	}
	return l.TargetSchema
}

func (l *ListAdviceReportsResponseLinksItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListAdviceReportsResponseLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListAdviceReportsResponseLinksItem) SetHref(href *string) {
	l.Href = href
	l.require(listAdviceReportsResponseLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListAdviceReportsResponseLinksItem) SetMethod(method *ListAdviceReportsResponseLinksItemMethod) {
	l.Method = method
	l.require(listAdviceReportsResponseLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListAdviceReportsResponseLinksItem) SetRel(rel *string) {
	l.Rel = rel
	l.require(listAdviceReportsResponseLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListAdviceReportsResponseLinksItem) SetSchema(schema *string) {
	l.Schema = schema
	l.require(listAdviceReportsResponseLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListAdviceReportsResponseLinksItem) SetTargetSchema(targetSchema *string) {
	l.TargetSchema = targetSchema
	l.require(listAdviceReportsResponseLinksItemFieldTargetSchema)
}

func (l *ListAdviceReportsResponseLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListAdviceReportsResponseLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListAdviceReportsResponseLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListAdviceReportsResponseLinksItem) MarshalJSON() ([]byte, error) {
	type embed ListAdviceReportsResponseLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListAdviceReportsResponseLinksItem) String() string {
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
type ListAdviceReportsResponseLinksItemMethod string

const (
	ListAdviceReportsResponseLinksItemMethodGet     ListAdviceReportsResponseLinksItemMethod = "GET"
	ListAdviceReportsResponseLinksItemMethodPost    ListAdviceReportsResponseLinksItemMethod = "POST"
	ListAdviceReportsResponseLinksItemMethodPut     ListAdviceReportsResponseLinksItemMethod = "PUT"
	ListAdviceReportsResponseLinksItemMethodPatch   ListAdviceReportsResponseLinksItemMethod = "PATCH"
	ListAdviceReportsResponseLinksItemMethodDelete  ListAdviceReportsResponseLinksItemMethod = "DELETE"
	ListAdviceReportsResponseLinksItemMethodOptions ListAdviceReportsResponseLinksItemMethod = "OPTIONS"
	ListAdviceReportsResponseLinksItemMethodHead    ListAdviceReportsResponseLinksItemMethod = "HEAD"
)

func NewListAdviceReportsResponseLinksItemMethodFromString(s string) (ListAdviceReportsResponseLinksItemMethod, error) {
	switch s {
	case "GET":
		return ListAdviceReportsResponseLinksItemMethodGet, nil
	case "POST":
		return ListAdviceReportsResponseLinksItemMethodPost, nil
	case "PUT":
		return ListAdviceReportsResponseLinksItemMethodPut, nil
	case "PATCH":
		return ListAdviceReportsResponseLinksItemMethodPatch, nil
	case "DELETE":
		return ListAdviceReportsResponseLinksItemMethodDelete, nil
	case "OPTIONS":
		return ListAdviceReportsResponseLinksItemMethodOptions, nil
	case "HEAD":
		return ListAdviceReportsResponseLinksItemMethodHead, nil
	}
	var t ListAdviceReportsResponseLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListAdviceReportsResponseLinksItemMethod) Ptr() *ListAdviceReportsResponseLinksItemMethod {
	return &l
}

var (
	listClickDetailMembersReportsResponseFieldLinks      = big.NewInt(1 << 0)
	listClickDetailMembersReportsResponseFieldCampaignID = big.NewInt(1 << 1)
	listClickDetailMembersReportsResponseFieldMembers    = big.NewInt(1 << 2)
	listClickDetailMembersReportsResponseFieldTotalItems = big.NewInt(1 << 3)
)

// A collection of members who clicked on a specific link within a campaign.
type ListClickDetailMembersReportsResponse struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*ListClickDetailMembersReportsResponseLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// The campaign id.
	CampaignID *string `json:"campaign_id,omitempty" url:"campaign_id,omitempty"`
	// An array of objects, each representing a member who clicked a specific link within a campaign.
	Members []*ClickDetailMember `json:"members,omitempty" url:"members,omitempty"`
	// The total number of items matching the query regardless of pagination.
	TotalItems *int `json:"total_items,omitempty" url:"total_items,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListClickDetailMembersReportsResponse) GetLinks() []*ListClickDetailMembersReportsResponseLinksItem {
	if l == nil {
		return nil
	}
	return l.Links
}

func (l *ListClickDetailMembersReportsResponse) GetCampaignID() *string {
	if l == nil {
		return nil
	}
	return l.CampaignID
}

func (l *ListClickDetailMembersReportsResponse) GetMembers() []*ClickDetailMember {
	if l == nil {
		return nil
	}
	return l.Members
}

func (l *ListClickDetailMembersReportsResponse) GetTotalItems() *int {
	if l == nil {
		return nil
	}
	return l.TotalItems
}

func (l *ListClickDetailMembersReportsResponse) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListClickDetailMembersReportsResponse) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListClickDetailMembersReportsResponse) SetLinks(links []*ListClickDetailMembersReportsResponseLinksItem) {
	l.Links = links
	l.require(listClickDetailMembersReportsResponseFieldLinks)
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListClickDetailMembersReportsResponse) SetCampaignID(campaignID *string) {
	l.CampaignID = campaignID
	l.require(listClickDetailMembersReportsResponseFieldCampaignID)
}

// SetMembers sets the Members field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListClickDetailMembersReportsResponse) SetMembers(members []*ClickDetailMember) {
	l.Members = members
	l.require(listClickDetailMembersReportsResponseFieldMembers)
}

// SetTotalItems sets the TotalItems field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListClickDetailMembersReportsResponse) SetTotalItems(totalItems *int) {
	l.TotalItems = totalItems
	l.require(listClickDetailMembersReportsResponseFieldTotalItems)
}

func (l *ListClickDetailMembersReportsResponse) UnmarshalJSON(data []byte) error {
	type unmarshaler ListClickDetailMembersReportsResponse
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListClickDetailMembersReportsResponse(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListClickDetailMembersReportsResponse) MarshalJSON() ([]byte, error) {
	type embed ListClickDetailMembersReportsResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListClickDetailMembersReportsResponse) String() string {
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
	listClickDetailMembersReportsResponseLinksItemFieldHref         = big.NewInt(1 << 0)
	listClickDetailMembersReportsResponseLinksItemFieldMethod       = big.NewInt(1 << 1)
	listClickDetailMembersReportsResponseLinksItemFieldRel          = big.NewInt(1 << 2)
	listClickDetailMembersReportsResponseLinksItemFieldSchema       = big.NewInt(1 << 3)
	listClickDetailMembersReportsResponseLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type ListClickDetailMembersReportsResponseLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *ListClickDetailMembersReportsResponseLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (l *ListClickDetailMembersReportsResponseLinksItem) GetHref() *string {
	if l == nil {
		return nil
	}
	return l.Href
}

func (l *ListClickDetailMembersReportsResponseLinksItem) GetMethod() *ListClickDetailMembersReportsResponseLinksItemMethod {
	if l == nil {
		return nil
	}
	return l.Method
}

func (l *ListClickDetailMembersReportsResponseLinksItem) GetRel() *string {
	if l == nil {
		return nil
	}
	return l.Rel
}

func (l *ListClickDetailMembersReportsResponseLinksItem) GetSchema() *string {
	if l == nil {
		return nil
	}
	return l.Schema
}

func (l *ListClickDetailMembersReportsResponseLinksItem) GetTargetSchema() *string {
	if l == nil {
		return nil
	}
	return l.TargetSchema
}

func (l *ListClickDetailMembersReportsResponseLinksItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListClickDetailMembersReportsResponseLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListClickDetailMembersReportsResponseLinksItem) SetHref(href *string) {
	l.Href = href
	l.require(listClickDetailMembersReportsResponseLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListClickDetailMembersReportsResponseLinksItem) SetMethod(method *ListClickDetailMembersReportsResponseLinksItemMethod) {
	l.Method = method
	l.require(listClickDetailMembersReportsResponseLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListClickDetailMembersReportsResponseLinksItem) SetRel(rel *string) {
	l.Rel = rel
	l.require(listClickDetailMembersReportsResponseLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListClickDetailMembersReportsResponseLinksItem) SetSchema(schema *string) {
	l.Schema = schema
	l.require(listClickDetailMembersReportsResponseLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListClickDetailMembersReportsResponseLinksItem) SetTargetSchema(targetSchema *string) {
	l.TargetSchema = targetSchema
	l.require(listClickDetailMembersReportsResponseLinksItemFieldTargetSchema)
}

func (l *ListClickDetailMembersReportsResponseLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListClickDetailMembersReportsResponseLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListClickDetailMembersReportsResponseLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListClickDetailMembersReportsResponseLinksItem) MarshalJSON() ([]byte, error) {
	type embed ListClickDetailMembersReportsResponseLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListClickDetailMembersReportsResponseLinksItem) String() string {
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
type ListClickDetailMembersReportsResponseLinksItemMethod string

const (
	ListClickDetailMembersReportsResponseLinksItemMethodGet     ListClickDetailMembersReportsResponseLinksItemMethod = "GET"
	ListClickDetailMembersReportsResponseLinksItemMethodPost    ListClickDetailMembersReportsResponseLinksItemMethod = "POST"
	ListClickDetailMembersReportsResponseLinksItemMethodPut     ListClickDetailMembersReportsResponseLinksItemMethod = "PUT"
	ListClickDetailMembersReportsResponseLinksItemMethodPatch   ListClickDetailMembersReportsResponseLinksItemMethod = "PATCH"
	ListClickDetailMembersReportsResponseLinksItemMethodDelete  ListClickDetailMembersReportsResponseLinksItemMethod = "DELETE"
	ListClickDetailMembersReportsResponseLinksItemMethodOptions ListClickDetailMembersReportsResponseLinksItemMethod = "OPTIONS"
	ListClickDetailMembersReportsResponseLinksItemMethodHead    ListClickDetailMembersReportsResponseLinksItemMethod = "HEAD"
)

func NewListClickDetailMembersReportsResponseLinksItemMethodFromString(s string) (ListClickDetailMembersReportsResponseLinksItemMethod, error) {
	switch s {
	case "GET":
		return ListClickDetailMembersReportsResponseLinksItemMethodGet, nil
	case "POST":
		return ListClickDetailMembersReportsResponseLinksItemMethodPost, nil
	case "PUT":
		return ListClickDetailMembersReportsResponseLinksItemMethodPut, nil
	case "PATCH":
		return ListClickDetailMembersReportsResponseLinksItemMethodPatch, nil
	case "DELETE":
		return ListClickDetailMembersReportsResponseLinksItemMethodDelete, nil
	case "OPTIONS":
		return ListClickDetailMembersReportsResponseLinksItemMethodOptions, nil
	case "HEAD":
		return ListClickDetailMembersReportsResponseLinksItemMethodHead, nil
	}
	var t ListClickDetailMembersReportsResponseLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListClickDetailMembersReportsResponseLinksItemMethod) Ptr() *ListClickDetailMembersReportsResponseLinksItemMethod {
	return &l
}

type ListClickDetailsReportsRequestSortDir string

const (
	ListClickDetailsReportsRequestSortDirAsc  ListClickDetailsReportsRequestSortDir = "ASC"
	ListClickDetailsReportsRequestSortDirDesc ListClickDetailsReportsRequestSortDir = "DESC"
)

func NewListClickDetailsReportsRequestSortDirFromString(s string) (ListClickDetailsReportsRequestSortDir, error) {
	switch s {
	case "ASC":
		return ListClickDetailsReportsRequestSortDirAsc, nil
	case "DESC":
		return ListClickDetailsReportsRequestSortDirDesc, nil
	}
	var t ListClickDetailsReportsRequestSortDir
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListClickDetailsReportsRequestSortDir) Ptr() *ListClickDetailsReportsRequestSortDir {
	return &l
}

type ListClickDetailsReportsRequestSortField string

const (
	ListClickDetailsReportsRequestSortFieldTotalClicks  ListClickDetailsReportsRequestSortField = "total_clicks"
	ListClickDetailsReportsRequestSortFieldUniqueClicks ListClickDetailsReportsRequestSortField = "unique_clicks"
)

func NewListClickDetailsReportsRequestSortFieldFromString(s string) (ListClickDetailsReportsRequestSortField, error) {
	switch s {
	case "total_clicks":
		return ListClickDetailsReportsRequestSortFieldTotalClicks, nil
	case "unique_clicks":
		return ListClickDetailsReportsRequestSortFieldUniqueClicks, nil
	}
	var t ListClickDetailsReportsRequestSortField
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListClickDetailsReportsRequestSortField) Ptr() *ListClickDetailsReportsRequestSortField {
	return &l
}

var (
	listClickDetailsReportsResponseFieldLinks       = big.NewInt(1 << 0)
	listClickDetailsReportsResponseFieldCampaignID  = big.NewInt(1 << 1)
	listClickDetailsReportsResponseFieldTotalItems  = big.NewInt(1 << 2)
	listClickDetailsReportsResponseFieldURLsClicked = big.NewInt(1 << 3)
)

// A list of URLs and unique IDs included in HTML and plain-text versions of a campaign.
type ListClickDetailsReportsResponse struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*ListClickDetailsReportsResponseLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// The campaign id.
	CampaignID *string `json:"campaign_id,omitempty" url:"campaign_id,omitempty"`
	// The total number of items matching the query regardless of pagination.
	TotalItems *int `json:"total_items,omitempty" url:"total_items,omitempty"`
	// An array of objects, each representing a specific URL contained in the campaign.
	URLsClicked []*ClickDetailReport `json:"urls_clicked,omitempty" url:"urls_clicked,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListClickDetailsReportsResponse) GetLinks() []*ListClickDetailsReportsResponseLinksItem {
	if l == nil {
		return nil
	}
	return l.Links
}

func (l *ListClickDetailsReportsResponse) GetCampaignID() *string {
	if l == nil {
		return nil
	}
	return l.CampaignID
}

func (l *ListClickDetailsReportsResponse) GetTotalItems() *int {
	if l == nil {
		return nil
	}
	return l.TotalItems
}

func (l *ListClickDetailsReportsResponse) GetURLsClicked() []*ClickDetailReport {
	if l == nil {
		return nil
	}
	return l.URLsClicked
}

func (l *ListClickDetailsReportsResponse) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListClickDetailsReportsResponse) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListClickDetailsReportsResponse) SetLinks(links []*ListClickDetailsReportsResponseLinksItem) {
	l.Links = links
	l.require(listClickDetailsReportsResponseFieldLinks)
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListClickDetailsReportsResponse) SetCampaignID(campaignID *string) {
	l.CampaignID = campaignID
	l.require(listClickDetailsReportsResponseFieldCampaignID)
}

// SetTotalItems sets the TotalItems field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListClickDetailsReportsResponse) SetTotalItems(totalItems *int) {
	l.TotalItems = totalItems
	l.require(listClickDetailsReportsResponseFieldTotalItems)
}

// SetURLsClicked sets the URLsClicked field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListClickDetailsReportsResponse) SetURLsClicked(urlsClicked []*ClickDetailReport) {
	l.URLsClicked = urlsClicked
	l.require(listClickDetailsReportsResponseFieldURLsClicked)
}

func (l *ListClickDetailsReportsResponse) UnmarshalJSON(data []byte) error {
	type unmarshaler ListClickDetailsReportsResponse
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListClickDetailsReportsResponse(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListClickDetailsReportsResponse) MarshalJSON() ([]byte, error) {
	type embed ListClickDetailsReportsResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListClickDetailsReportsResponse) String() string {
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
	listClickDetailsReportsResponseLinksItemFieldHref         = big.NewInt(1 << 0)
	listClickDetailsReportsResponseLinksItemFieldMethod       = big.NewInt(1 << 1)
	listClickDetailsReportsResponseLinksItemFieldRel          = big.NewInt(1 << 2)
	listClickDetailsReportsResponseLinksItemFieldSchema       = big.NewInt(1 << 3)
	listClickDetailsReportsResponseLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type ListClickDetailsReportsResponseLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *ListClickDetailsReportsResponseLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (l *ListClickDetailsReportsResponseLinksItem) GetHref() *string {
	if l == nil {
		return nil
	}
	return l.Href
}

func (l *ListClickDetailsReportsResponseLinksItem) GetMethod() *ListClickDetailsReportsResponseLinksItemMethod {
	if l == nil {
		return nil
	}
	return l.Method
}

func (l *ListClickDetailsReportsResponseLinksItem) GetRel() *string {
	if l == nil {
		return nil
	}
	return l.Rel
}

func (l *ListClickDetailsReportsResponseLinksItem) GetSchema() *string {
	if l == nil {
		return nil
	}
	return l.Schema
}

func (l *ListClickDetailsReportsResponseLinksItem) GetTargetSchema() *string {
	if l == nil {
		return nil
	}
	return l.TargetSchema
}

func (l *ListClickDetailsReportsResponseLinksItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListClickDetailsReportsResponseLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListClickDetailsReportsResponseLinksItem) SetHref(href *string) {
	l.Href = href
	l.require(listClickDetailsReportsResponseLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListClickDetailsReportsResponseLinksItem) SetMethod(method *ListClickDetailsReportsResponseLinksItemMethod) {
	l.Method = method
	l.require(listClickDetailsReportsResponseLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListClickDetailsReportsResponseLinksItem) SetRel(rel *string) {
	l.Rel = rel
	l.require(listClickDetailsReportsResponseLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListClickDetailsReportsResponseLinksItem) SetSchema(schema *string) {
	l.Schema = schema
	l.require(listClickDetailsReportsResponseLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListClickDetailsReportsResponseLinksItem) SetTargetSchema(targetSchema *string) {
	l.TargetSchema = targetSchema
	l.require(listClickDetailsReportsResponseLinksItemFieldTargetSchema)
}

func (l *ListClickDetailsReportsResponseLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListClickDetailsReportsResponseLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListClickDetailsReportsResponseLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListClickDetailsReportsResponseLinksItem) MarshalJSON() ([]byte, error) {
	type embed ListClickDetailsReportsResponseLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListClickDetailsReportsResponseLinksItem) String() string {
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
type ListClickDetailsReportsResponseLinksItemMethod string

const (
	ListClickDetailsReportsResponseLinksItemMethodGet     ListClickDetailsReportsResponseLinksItemMethod = "GET"
	ListClickDetailsReportsResponseLinksItemMethodPost    ListClickDetailsReportsResponseLinksItemMethod = "POST"
	ListClickDetailsReportsResponseLinksItemMethodPut     ListClickDetailsReportsResponseLinksItemMethod = "PUT"
	ListClickDetailsReportsResponseLinksItemMethodPatch   ListClickDetailsReportsResponseLinksItemMethod = "PATCH"
	ListClickDetailsReportsResponseLinksItemMethodDelete  ListClickDetailsReportsResponseLinksItemMethod = "DELETE"
	ListClickDetailsReportsResponseLinksItemMethodOptions ListClickDetailsReportsResponseLinksItemMethod = "OPTIONS"
	ListClickDetailsReportsResponseLinksItemMethodHead    ListClickDetailsReportsResponseLinksItemMethod = "HEAD"
)

func NewListClickDetailsReportsResponseLinksItemMethodFromString(s string) (ListClickDetailsReportsResponseLinksItemMethod, error) {
	switch s {
	case "GET":
		return ListClickDetailsReportsResponseLinksItemMethodGet, nil
	case "POST":
		return ListClickDetailsReportsResponseLinksItemMethodPost, nil
	case "PUT":
		return ListClickDetailsReportsResponseLinksItemMethodPut, nil
	case "PATCH":
		return ListClickDetailsReportsResponseLinksItemMethodPatch, nil
	case "DELETE":
		return ListClickDetailsReportsResponseLinksItemMethodDelete, nil
	case "OPTIONS":
		return ListClickDetailsReportsResponseLinksItemMethodOptions, nil
	case "HEAD":
		return ListClickDetailsReportsResponseLinksItemMethodHead, nil
	}
	var t ListClickDetailsReportsResponseLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListClickDetailsReportsResponseLinksItemMethod) Ptr() *ListClickDetailsReportsResponseLinksItemMethod {
	return &l
}

var (
	listDomainPerformanceReportsResponseFieldLinks      = big.NewInt(1 << 0)
	listDomainPerformanceReportsResponseFieldCampaignID = big.NewInt(1 << 1)
	listDomainPerformanceReportsResponseFieldDomains    = big.NewInt(1 << 2)
	listDomainPerformanceReportsResponseFieldTotalItems = big.NewInt(1 << 3)
	listDomainPerformanceReportsResponseFieldTotalSent  = big.NewInt(1 << 4)
)

// Statistics for the top-performing email domains in a campaign.
type ListDomainPerformanceReportsResponse struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*ListDomainPerformanceReportsResponseLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// The unique id for the campaign.
	CampaignID *string `json:"campaign_id,omitempty" url:"campaign_id,omitempty"`
	// The top 5 email domains based on total delivered emails.
	Domains []*ListDomainPerformanceReportsResponseDomainsItem `json:"domains,omitempty" url:"domains,omitempty"`
	// The total number of items matching the query regardless of pagination.
	TotalItems *int `json:"total_items,omitempty" url:"total_items,omitempty"`
	// The total number of emails sent for the campaign.
	TotalSent *int `json:"total_sent,omitempty" url:"total_sent,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListDomainPerformanceReportsResponse) GetLinks() []*ListDomainPerformanceReportsResponseLinksItem {
	if l == nil {
		return nil
	}
	return l.Links
}

func (l *ListDomainPerformanceReportsResponse) GetCampaignID() *string {
	if l == nil {
		return nil
	}
	return l.CampaignID
}

func (l *ListDomainPerformanceReportsResponse) GetDomains() []*ListDomainPerformanceReportsResponseDomainsItem {
	if l == nil {
		return nil
	}
	return l.Domains
}

func (l *ListDomainPerformanceReportsResponse) GetTotalItems() *int {
	if l == nil {
		return nil
	}
	return l.TotalItems
}

func (l *ListDomainPerformanceReportsResponse) GetTotalSent() *int {
	if l == nil {
		return nil
	}
	return l.TotalSent
}

func (l *ListDomainPerformanceReportsResponse) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListDomainPerformanceReportsResponse) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListDomainPerformanceReportsResponse) SetLinks(links []*ListDomainPerformanceReportsResponseLinksItem) {
	l.Links = links
	l.require(listDomainPerformanceReportsResponseFieldLinks)
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListDomainPerformanceReportsResponse) SetCampaignID(campaignID *string) {
	l.CampaignID = campaignID
	l.require(listDomainPerformanceReportsResponseFieldCampaignID)
}

// SetDomains sets the Domains field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListDomainPerformanceReportsResponse) SetDomains(domains []*ListDomainPerformanceReportsResponseDomainsItem) {
	l.Domains = domains
	l.require(listDomainPerformanceReportsResponseFieldDomains)
}

// SetTotalItems sets the TotalItems field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListDomainPerformanceReportsResponse) SetTotalItems(totalItems *int) {
	l.TotalItems = totalItems
	l.require(listDomainPerformanceReportsResponseFieldTotalItems)
}

// SetTotalSent sets the TotalSent field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListDomainPerformanceReportsResponse) SetTotalSent(totalSent *int) {
	l.TotalSent = totalSent
	l.require(listDomainPerformanceReportsResponseFieldTotalSent)
}

func (l *ListDomainPerformanceReportsResponse) UnmarshalJSON(data []byte) error {
	type unmarshaler ListDomainPerformanceReportsResponse
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListDomainPerformanceReportsResponse(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListDomainPerformanceReportsResponse) MarshalJSON() ([]byte, error) {
	type embed ListDomainPerformanceReportsResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListDomainPerformanceReportsResponse) String() string {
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
	listDomainPerformanceReportsResponseDomainsItemFieldBounces    = big.NewInt(1 << 0)
	listDomainPerformanceReportsResponseDomainsItemFieldBouncesPct = big.NewInt(1 << 1)
	listDomainPerformanceReportsResponseDomainsItemFieldClicks     = big.NewInt(1 << 2)
	listDomainPerformanceReportsResponseDomainsItemFieldClicksPct  = big.NewInt(1 << 3)
	listDomainPerformanceReportsResponseDomainsItemFieldDelivered  = big.NewInt(1 << 4)
	listDomainPerformanceReportsResponseDomainsItemFieldDomain     = big.NewInt(1 << 5)
	listDomainPerformanceReportsResponseDomainsItemFieldEmailsPct  = big.NewInt(1 << 6)
	listDomainPerformanceReportsResponseDomainsItemFieldEmailsSent = big.NewInt(1 << 7)
	listDomainPerformanceReportsResponseDomainsItemFieldOpens      = big.NewInt(1 << 8)
	listDomainPerformanceReportsResponseDomainsItemFieldOpensPct   = big.NewInt(1 << 9)
	listDomainPerformanceReportsResponseDomainsItemFieldUnsubs     = big.NewInt(1 << 10)
	listDomainPerformanceReportsResponseDomainsItemFieldUnsubsPct  = big.NewInt(1 << 11)
)

// A single email domain's performance
type ListDomainPerformanceReportsResponseDomainsItem struct {
	// The number of bounces at a domain.
	Bounces *int `json:"bounces,omitempty" url:"bounces,omitempty"`
	// The percentage of total bounces from this domain.
	BouncesPct *float64 `json:"bounces_pct,omitempty" url:"bounces_pct,omitempty"`
	// The number of clicks for a domain.
	Clicks *int `json:"clicks,omitempty" url:"clicks,omitempty"`
	// The percentage of total clicks from this domain.
	ClicksPct *float64 `json:"clicks_pct,omitempty" url:"clicks_pct,omitempty"`
	// The number of successful deliveries for a domain.
	Delivered *int `json:"delivered,omitempty" url:"delivered,omitempty"`
	// The name of the domain (gmail.com, hotmail.com, yahoo.com).
	Domain *string `json:"domain,omitempty" url:"domain,omitempty"`
	// The percentage of total emails that went to this domain.
	EmailsPct *float64 `json:"emails_pct,omitempty" url:"emails_pct,omitempty"`
	// The number of emails sent to that specific domain.
	EmailsSent *int `json:"emails_sent,omitempty" url:"emails_sent,omitempty"`
	// The number of opens for a domain.
	Opens *int `json:"opens,omitempty" url:"opens,omitempty"`
	// The percentage of total opens from this domain.
	OpensPct *float64 `json:"opens_pct,omitempty" url:"opens_pct,omitempty"`
	// The total number of unsubscribes for a domain.
	Unsubs *int `json:"unsubs,omitempty" url:"unsubs,omitempty"`
	// The percentage of total unsubscribes from this domain.
	UnsubsPct *float64 `json:"unsubs_pct,omitempty" url:"unsubs_pct,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListDomainPerformanceReportsResponseDomainsItem) GetBounces() *int {
	if l == nil {
		return nil
	}
	return l.Bounces
}

func (l *ListDomainPerformanceReportsResponseDomainsItem) GetBouncesPct() *float64 {
	if l == nil {
		return nil
	}
	return l.BouncesPct
}

func (l *ListDomainPerformanceReportsResponseDomainsItem) GetClicks() *int {
	if l == nil {
		return nil
	}
	return l.Clicks
}

func (l *ListDomainPerformanceReportsResponseDomainsItem) GetClicksPct() *float64 {
	if l == nil {
		return nil
	}
	return l.ClicksPct
}

func (l *ListDomainPerformanceReportsResponseDomainsItem) GetDelivered() *int {
	if l == nil {
		return nil
	}
	return l.Delivered
}

func (l *ListDomainPerformanceReportsResponseDomainsItem) GetDomain() *string {
	if l == nil {
		return nil
	}
	return l.Domain
}

func (l *ListDomainPerformanceReportsResponseDomainsItem) GetEmailsPct() *float64 {
	if l == nil {
		return nil
	}
	return l.EmailsPct
}

func (l *ListDomainPerformanceReportsResponseDomainsItem) GetEmailsSent() *int {
	if l == nil {
		return nil
	}
	return l.EmailsSent
}

func (l *ListDomainPerformanceReportsResponseDomainsItem) GetOpens() *int {
	if l == nil {
		return nil
	}
	return l.Opens
}

func (l *ListDomainPerformanceReportsResponseDomainsItem) GetOpensPct() *float64 {
	if l == nil {
		return nil
	}
	return l.OpensPct
}

func (l *ListDomainPerformanceReportsResponseDomainsItem) GetUnsubs() *int {
	if l == nil {
		return nil
	}
	return l.Unsubs
}

func (l *ListDomainPerformanceReportsResponseDomainsItem) GetUnsubsPct() *float64 {
	if l == nil {
		return nil
	}
	return l.UnsubsPct
}

func (l *ListDomainPerformanceReportsResponseDomainsItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListDomainPerformanceReportsResponseDomainsItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetBounces sets the Bounces field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListDomainPerformanceReportsResponseDomainsItem) SetBounces(bounces *int) {
	l.Bounces = bounces
	l.require(listDomainPerformanceReportsResponseDomainsItemFieldBounces)
}

// SetBouncesPct sets the BouncesPct field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListDomainPerformanceReportsResponseDomainsItem) SetBouncesPct(bouncesPct *float64) {
	l.BouncesPct = bouncesPct
	l.require(listDomainPerformanceReportsResponseDomainsItemFieldBouncesPct)
}

// SetClicks sets the Clicks field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListDomainPerformanceReportsResponseDomainsItem) SetClicks(clicks *int) {
	l.Clicks = clicks
	l.require(listDomainPerformanceReportsResponseDomainsItemFieldClicks)
}

// SetClicksPct sets the ClicksPct field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListDomainPerformanceReportsResponseDomainsItem) SetClicksPct(clicksPct *float64) {
	l.ClicksPct = clicksPct
	l.require(listDomainPerformanceReportsResponseDomainsItemFieldClicksPct)
}

// SetDelivered sets the Delivered field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListDomainPerformanceReportsResponseDomainsItem) SetDelivered(delivered *int) {
	l.Delivered = delivered
	l.require(listDomainPerformanceReportsResponseDomainsItemFieldDelivered)
}

// SetDomain sets the Domain field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListDomainPerformanceReportsResponseDomainsItem) SetDomain(domain *string) {
	l.Domain = domain
	l.require(listDomainPerformanceReportsResponseDomainsItemFieldDomain)
}

// SetEmailsPct sets the EmailsPct field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListDomainPerformanceReportsResponseDomainsItem) SetEmailsPct(emailsPct *float64) {
	l.EmailsPct = emailsPct
	l.require(listDomainPerformanceReportsResponseDomainsItemFieldEmailsPct)
}

// SetEmailsSent sets the EmailsSent field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListDomainPerformanceReportsResponseDomainsItem) SetEmailsSent(emailsSent *int) {
	l.EmailsSent = emailsSent
	l.require(listDomainPerformanceReportsResponseDomainsItemFieldEmailsSent)
}

// SetOpens sets the Opens field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListDomainPerformanceReportsResponseDomainsItem) SetOpens(opens *int) {
	l.Opens = opens
	l.require(listDomainPerformanceReportsResponseDomainsItemFieldOpens)
}

// SetOpensPct sets the OpensPct field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListDomainPerformanceReportsResponseDomainsItem) SetOpensPct(opensPct *float64) {
	l.OpensPct = opensPct
	l.require(listDomainPerformanceReportsResponseDomainsItemFieldOpensPct)
}

// SetUnsubs sets the Unsubs field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListDomainPerformanceReportsResponseDomainsItem) SetUnsubs(unsubs *int) {
	l.Unsubs = unsubs
	l.require(listDomainPerformanceReportsResponseDomainsItemFieldUnsubs)
}

// SetUnsubsPct sets the UnsubsPct field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListDomainPerformanceReportsResponseDomainsItem) SetUnsubsPct(unsubsPct *float64) {
	l.UnsubsPct = unsubsPct
	l.require(listDomainPerformanceReportsResponseDomainsItemFieldUnsubsPct)
}

func (l *ListDomainPerformanceReportsResponseDomainsItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListDomainPerformanceReportsResponseDomainsItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListDomainPerformanceReportsResponseDomainsItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListDomainPerformanceReportsResponseDomainsItem) MarshalJSON() ([]byte, error) {
	type embed ListDomainPerformanceReportsResponseDomainsItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListDomainPerformanceReportsResponseDomainsItem) String() string {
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
	listDomainPerformanceReportsResponseLinksItemFieldHref         = big.NewInt(1 << 0)
	listDomainPerformanceReportsResponseLinksItemFieldMethod       = big.NewInt(1 << 1)
	listDomainPerformanceReportsResponseLinksItemFieldRel          = big.NewInt(1 << 2)
	listDomainPerformanceReportsResponseLinksItemFieldSchema       = big.NewInt(1 << 3)
	listDomainPerformanceReportsResponseLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type ListDomainPerformanceReportsResponseLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *ListDomainPerformanceReportsResponseLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (l *ListDomainPerformanceReportsResponseLinksItem) GetHref() *string {
	if l == nil {
		return nil
	}
	return l.Href
}

func (l *ListDomainPerformanceReportsResponseLinksItem) GetMethod() *ListDomainPerformanceReportsResponseLinksItemMethod {
	if l == nil {
		return nil
	}
	return l.Method
}

func (l *ListDomainPerformanceReportsResponseLinksItem) GetRel() *string {
	if l == nil {
		return nil
	}
	return l.Rel
}

func (l *ListDomainPerformanceReportsResponseLinksItem) GetSchema() *string {
	if l == nil {
		return nil
	}
	return l.Schema
}

func (l *ListDomainPerformanceReportsResponseLinksItem) GetTargetSchema() *string {
	if l == nil {
		return nil
	}
	return l.TargetSchema
}

func (l *ListDomainPerformanceReportsResponseLinksItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListDomainPerformanceReportsResponseLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListDomainPerformanceReportsResponseLinksItem) SetHref(href *string) {
	l.Href = href
	l.require(listDomainPerformanceReportsResponseLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListDomainPerformanceReportsResponseLinksItem) SetMethod(method *ListDomainPerformanceReportsResponseLinksItemMethod) {
	l.Method = method
	l.require(listDomainPerformanceReportsResponseLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListDomainPerformanceReportsResponseLinksItem) SetRel(rel *string) {
	l.Rel = rel
	l.require(listDomainPerformanceReportsResponseLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListDomainPerformanceReportsResponseLinksItem) SetSchema(schema *string) {
	l.Schema = schema
	l.require(listDomainPerformanceReportsResponseLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListDomainPerformanceReportsResponseLinksItem) SetTargetSchema(targetSchema *string) {
	l.TargetSchema = targetSchema
	l.require(listDomainPerformanceReportsResponseLinksItemFieldTargetSchema)
}

func (l *ListDomainPerformanceReportsResponseLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListDomainPerformanceReportsResponseLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListDomainPerformanceReportsResponseLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListDomainPerformanceReportsResponseLinksItem) MarshalJSON() ([]byte, error) {
	type embed ListDomainPerformanceReportsResponseLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListDomainPerformanceReportsResponseLinksItem) String() string {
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
type ListDomainPerformanceReportsResponseLinksItemMethod string

const (
	ListDomainPerformanceReportsResponseLinksItemMethodGet     ListDomainPerformanceReportsResponseLinksItemMethod = "GET"
	ListDomainPerformanceReportsResponseLinksItemMethodPost    ListDomainPerformanceReportsResponseLinksItemMethod = "POST"
	ListDomainPerformanceReportsResponseLinksItemMethodPut     ListDomainPerformanceReportsResponseLinksItemMethod = "PUT"
	ListDomainPerformanceReportsResponseLinksItemMethodPatch   ListDomainPerformanceReportsResponseLinksItemMethod = "PATCH"
	ListDomainPerformanceReportsResponseLinksItemMethodDelete  ListDomainPerformanceReportsResponseLinksItemMethod = "DELETE"
	ListDomainPerformanceReportsResponseLinksItemMethodOptions ListDomainPerformanceReportsResponseLinksItemMethod = "OPTIONS"
	ListDomainPerformanceReportsResponseLinksItemMethodHead    ListDomainPerformanceReportsResponseLinksItemMethod = "HEAD"
)

func NewListDomainPerformanceReportsResponseLinksItemMethodFromString(s string) (ListDomainPerformanceReportsResponseLinksItemMethod, error) {
	switch s {
	case "GET":
		return ListDomainPerformanceReportsResponseLinksItemMethodGet, nil
	case "POST":
		return ListDomainPerformanceReportsResponseLinksItemMethodPost, nil
	case "PUT":
		return ListDomainPerformanceReportsResponseLinksItemMethodPut, nil
	case "PATCH":
		return ListDomainPerformanceReportsResponseLinksItemMethodPatch, nil
	case "DELETE":
		return ListDomainPerformanceReportsResponseLinksItemMethodDelete, nil
	case "OPTIONS":
		return ListDomainPerformanceReportsResponseLinksItemMethodOptions, nil
	case "HEAD":
		return ListDomainPerformanceReportsResponseLinksItemMethodHead, nil
	}
	var t ListDomainPerformanceReportsResponseLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListDomainPerformanceReportsResponseLinksItemMethod) Ptr() *ListDomainPerformanceReportsResponseLinksItemMethod {
	return &l
}

type ListEcommerceProductActivityReportsRequestSortField string

const (
	ListEcommerceProductActivityReportsRequestSortFieldTitle          ListEcommerceProductActivityReportsRequestSortField = "title"
	ListEcommerceProductActivityReportsRequestSortFieldTotalRevenue   ListEcommerceProductActivityReportsRequestSortField = "total_revenue"
	ListEcommerceProductActivityReportsRequestSortFieldTotalPurchased ListEcommerceProductActivityReportsRequestSortField = "total_purchased"
)

func NewListEcommerceProductActivityReportsRequestSortFieldFromString(s string) (ListEcommerceProductActivityReportsRequestSortField, error) {
	switch s {
	case "title":
		return ListEcommerceProductActivityReportsRequestSortFieldTitle, nil
	case "total_revenue":
		return ListEcommerceProductActivityReportsRequestSortFieldTotalRevenue, nil
	case "total_purchased":
		return ListEcommerceProductActivityReportsRequestSortFieldTotalPurchased, nil
	}
	var t ListEcommerceProductActivityReportsRequestSortField
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListEcommerceProductActivityReportsRequestSortField) Ptr() *ListEcommerceProductActivityReportsRequestSortField {
	return &l
}

var (
	listEcommerceProductActivityReportsResponseFieldLinks      = big.NewInt(1 << 0)
	listEcommerceProductActivityReportsResponseFieldProducts   = big.NewInt(1 << 1)
	listEcommerceProductActivityReportsResponseFieldTotalItems = big.NewInt(1 << 2)
)

// A collection of ecommerce products.
type ListEcommerceProductActivityReportsResponse struct {
	// A list of link types and descriptions for the API schema documents.
	Links    []*ListEcommerceProductActivityReportsResponseLinksItem    `json:"_links,omitempty" url:"_links,omitempty"`
	Products []*ListEcommerceProductActivityReportsResponseProductsItem `json:"products,omitempty" url:"products,omitempty"`
	// The total number of items matching the query regardless of pagination.
	TotalItems *int `json:"total_items,omitempty" url:"total_items,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListEcommerceProductActivityReportsResponse) GetLinks() []*ListEcommerceProductActivityReportsResponseLinksItem {
	if l == nil {
		return nil
	}
	return l.Links
}

func (l *ListEcommerceProductActivityReportsResponse) GetProducts() []*ListEcommerceProductActivityReportsResponseProductsItem {
	if l == nil {
		return nil
	}
	return l.Products
}

func (l *ListEcommerceProductActivityReportsResponse) GetTotalItems() *int {
	if l == nil {
		return nil
	}
	return l.TotalItems
}

func (l *ListEcommerceProductActivityReportsResponse) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListEcommerceProductActivityReportsResponse) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEcommerceProductActivityReportsResponse) SetLinks(links []*ListEcommerceProductActivityReportsResponseLinksItem) {
	l.Links = links
	l.require(listEcommerceProductActivityReportsResponseFieldLinks)
}

// SetProducts sets the Products field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEcommerceProductActivityReportsResponse) SetProducts(products []*ListEcommerceProductActivityReportsResponseProductsItem) {
	l.Products = products
	l.require(listEcommerceProductActivityReportsResponseFieldProducts)
}

// SetTotalItems sets the TotalItems field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEcommerceProductActivityReportsResponse) SetTotalItems(totalItems *int) {
	l.TotalItems = totalItems
	l.require(listEcommerceProductActivityReportsResponseFieldTotalItems)
}

func (l *ListEcommerceProductActivityReportsResponse) UnmarshalJSON(data []byte) error {
	type unmarshaler ListEcommerceProductActivityReportsResponse
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListEcommerceProductActivityReportsResponse(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListEcommerceProductActivityReportsResponse) MarshalJSON() ([]byte, error) {
	type embed ListEcommerceProductActivityReportsResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListEcommerceProductActivityReportsResponse) String() string {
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
	listEcommerceProductActivityReportsResponseLinksItemFieldHref         = big.NewInt(1 << 0)
	listEcommerceProductActivityReportsResponseLinksItemFieldMethod       = big.NewInt(1 << 1)
	listEcommerceProductActivityReportsResponseLinksItemFieldRel          = big.NewInt(1 << 2)
	listEcommerceProductActivityReportsResponseLinksItemFieldSchema       = big.NewInt(1 << 3)
	listEcommerceProductActivityReportsResponseLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type ListEcommerceProductActivityReportsResponseLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *ListEcommerceProductActivityReportsResponseLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (l *ListEcommerceProductActivityReportsResponseLinksItem) GetHref() *string {
	if l == nil {
		return nil
	}
	return l.Href
}

func (l *ListEcommerceProductActivityReportsResponseLinksItem) GetMethod() *ListEcommerceProductActivityReportsResponseLinksItemMethod {
	if l == nil {
		return nil
	}
	return l.Method
}

func (l *ListEcommerceProductActivityReportsResponseLinksItem) GetRel() *string {
	if l == nil {
		return nil
	}
	return l.Rel
}

func (l *ListEcommerceProductActivityReportsResponseLinksItem) GetSchema() *string {
	if l == nil {
		return nil
	}
	return l.Schema
}

func (l *ListEcommerceProductActivityReportsResponseLinksItem) GetTargetSchema() *string {
	if l == nil {
		return nil
	}
	return l.TargetSchema
}

func (l *ListEcommerceProductActivityReportsResponseLinksItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListEcommerceProductActivityReportsResponseLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEcommerceProductActivityReportsResponseLinksItem) SetHref(href *string) {
	l.Href = href
	l.require(listEcommerceProductActivityReportsResponseLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEcommerceProductActivityReportsResponseLinksItem) SetMethod(method *ListEcommerceProductActivityReportsResponseLinksItemMethod) {
	l.Method = method
	l.require(listEcommerceProductActivityReportsResponseLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEcommerceProductActivityReportsResponseLinksItem) SetRel(rel *string) {
	l.Rel = rel
	l.require(listEcommerceProductActivityReportsResponseLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEcommerceProductActivityReportsResponseLinksItem) SetSchema(schema *string) {
	l.Schema = schema
	l.require(listEcommerceProductActivityReportsResponseLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEcommerceProductActivityReportsResponseLinksItem) SetTargetSchema(targetSchema *string) {
	l.TargetSchema = targetSchema
	l.require(listEcommerceProductActivityReportsResponseLinksItemFieldTargetSchema)
}

func (l *ListEcommerceProductActivityReportsResponseLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListEcommerceProductActivityReportsResponseLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListEcommerceProductActivityReportsResponseLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListEcommerceProductActivityReportsResponseLinksItem) MarshalJSON() ([]byte, error) {
	type embed ListEcommerceProductActivityReportsResponseLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListEcommerceProductActivityReportsResponseLinksItem) String() string {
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
type ListEcommerceProductActivityReportsResponseLinksItemMethod string

const (
	ListEcommerceProductActivityReportsResponseLinksItemMethodGet     ListEcommerceProductActivityReportsResponseLinksItemMethod = "GET"
	ListEcommerceProductActivityReportsResponseLinksItemMethodPost    ListEcommerceProductActivityReportsResponseLinksItemMethod = "POST"
	ListEcommerceProductActivityReportsResponseLinksItemMethodPut     ListEcommerceProductActivityReportsResponseLinksItemMethod = "PUT"
	ListEcommerceProductActivityReportsResponseLinksItemMethodPatch   ListEcommerceProductActivityReportsResponseLinksItemMethod = "PATCH"
	ListEcommerceProductActivityReportsResponseLinksItemMethodDelete  ListEcommerceProductActivityReportsResponseLinksItemMethod = "DELETE"
	ListEcommerceProductActivityReportsResponseLinksItemMethodOptions ListEcommerceProductActivityReportsResponseLinksItemMethod = "OPTIONS"
	ListEcommerceProductActivityReportsResponseLinksItemMethodHead    ListEcommerceProductActivityReportsResponseLinksItemMethod = "HEAD"
)

func NewListEcommerceProductActivityReportsResponseLinksItemMethodFromString(s string) (ListEcommerceProductActivityReportsResponseLinksItemMethod, error) {
	switch s {
	case "GET":
		return ListEcommerceProductActivityReportsResponseLinksItemMethodGet, nil
	case "POST":
		return ListEcommerceProductActivityReportsResponseLinksItemMethodPost, nil
	case "PUT":
		return ListEcommerceProductActivityReportsResponseLinksItemMethodPut, nil
	case "PATCH":
		return ListEcommerceProductActivityReportsResponseLinksItemMethodPatch, nil
	case "DELETE":
		return ListEcommerceProductActivityReportsResponseLinksItemMethodDelete, nil
	case "OPTIONS":
		return ListEcommerceProductActivityReportsResponseLinksItemMethodOptions, nil
	case "HEAD":
		return ListEcommerceProductActivityReportsResponseLinksItemMethodHead, nil
	}
	var t ListEcommerceProductActivityReportsResponseLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListEcommerceProductActivityReportsResponseLinksItemMethod) Ptr() *ListEcommerceProductActivityReportsResponseLinksItemMethod {
	return &l
}

var (
	listEcommerceProductActivityReportsResponseProductsItemFieldCurrencyCode            = big.NewInt(1 << 0)
	listEcommerceProductActivityReportsResponseProductsItemFieldImageURL                = big.NewInt(1 << 1)
	listEcommerceProductActivityReportsResponseProductsItemFieldRecommendationPurchased = big.NewInt(1 << 2)
	listEcommerceProductActivityReportsResponseProductsItemFieldRecommendationTotal     = big.NewInt(1 << 3)
	listEcommerceProductActivityReportsResponseProductsItemFieldSku                     = big.NewInt(1 << 4)
	listEcommerceProductActivityReportsResponseProductsItemFieldTitle                   = big.NewInt(1 << 5)
	listEcommerceProductActivityReportsResponseProductsItemFieldTotalPurchased          = big.NewInt(1 << 6)
	listEcommerceProductActivityReportsResponseProductsItemFieldTotalRevenue            = big.NewInt(1 << 7)
)

type ListEcommerceProductActivityReportsResponseProductsItem struct {
	CurrencyCode            *string  `json:"currency_code,omitempty" url:"currency_code,omitempty"`
	ImageURL                *string  `json:"image_url,omitempty" url:"image_url,omitempty"`
	RecommendationPurchased *int     `json:"recommendation_purchased,omitempty" url:"recommendation_purchased,omitempty"`
	RecommendationTotal     *int     `json:"recommendation_total,omitempty" url:"recommendation_total,omitempty"`
	Sku                     *string  `json:"sku,omitempty" url:"sku,omitempty"`
	Title                   *string  `json:"title,omitempty" url:"title,omitempty"`
	TotalPurchased          *float64 `json:"total_purchased,omitempty" url:"total_purchased,omitempty"`
	TotalRevenue            *float64 `json:"total_revenue,omitempty" url:"total_revenue,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListEcommerceProductActivityReportsResponseProductsItem) GetCurrencyCode() *string {
	if l == nil {
		return nil
	}
	return l.CurrencyCode
}

func (l *ListEcommerceProductActivityReportsResponseProductsItem) GetImageURL() *string {
	if l == nil {
		return nil
	}
	return l.ImageURL
}

func (l *ListEcommerceProductActivityReportsResponseProductsItem) GetRecommendationPurchased() *int {
	if l == nil {
		return nil
	}
	return l.RecommendationPurchased
}

func (l *ListEcommerceProductActivityReportsResponseProductsItem) GetRecommendationTotal() *int {
	if l == nil {
		return nil
	}
	return l.RecommendationTotal
}

func (l *ListEcommerceProductActivityReportsResponseProductsItem) GetSku() *string {
	if l == nil {
		return nil
	}
	return l.Sku
}

func (l *ListEcommerceProductActivityReportsResponseProductsItem) GetTitle() *string {
	if l == nil {
		return nil
	}
	return l.Title
}

func (l *ListEcommerceProductActivityReportsResponseProductsItem) GetTotalPurchased() *float64 {
	if l == nil {
		return nil
	}
	return l.TotalPurchased
}

func (l *ListEcommerceProductActivityReportsResponseProductsItem) GetTotalRevenue() *float64 {
	if l == nil {
		return nil
	}
	return l.TotalRevenue
}

func (l *ListEcommerceProductActivityReportsResponseProductsItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListEcommerceProductActivityReportsResponseProductsItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetCurrencyCode sets the CurrencyCode field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEcommerceProductActivityReportsResponseProductsItem) SetCurrencyCode(currencyCode *string) {
	l.CurrencyCode = currencyCode
	l.require(listEcommerceProductActivityReportsResponseProductsItemFieldCurrencyCode)
}

// SetImageURL sets the ImageURL field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEcommerceProductActivityReportsResponseProductsItem) SetImageURL(imageURL *string) {
	l.ImageURL = imageURL
	l.require(listEcommerceProductActivityReportsResponseProductsItemFieldImageURL)
}

// SetRecommendationPurchased sets the RecommendationPurchased field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEcommerceProductActivityReportsResponseProductsItem) SetRecommendationPurchased(recommendationPurchased *int) {
	l.RecommendationPurchased = recommendationPurchased
	l.require(listEcommerceProductActivityReportsResponseProductsItemFieldRecommendationPurchased)
}

// SetRecommendationTotal sets the RecommendationTotal field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEcommerceProductActivityReportsResponseProductsItem) SetRecommendationTotal(recommendationTotal *int) {
	l.RecommendationTotal = recommendationTotal
	l.require(listEcommerceProductActivityReportsResponseProductsItemFieldRecommendationTotal)
}

// SetSku sets the Sku field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEcommerceProductActivityReportsResponseProductsItem) SetSku(sku *string) {
	l.Sku = sku
	l.require(listEcommerceProductActivityReportsResponseProductsItemFieldSku)
}

// SetTitle sets the Title field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEcommerceProductActivityReportsResponseProductsItem) SetTitle(title *string) {
	l.Title = title
	l.require(listEcommerceProductActivityReportsResponseProductsItemFieldTitle)
}

// SetTotalPurchased sets the TotalPurchased field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEcommerceProductActivityReportsResponseProductsItem) SetTotalPurchased(totalPurchased *float64) {
	l.TotalPurchased = totalPurchased
	l.require(listEcommerceProductActivityReportsResponseProductsItemFieldTotalPurchased)
}

// SetTotalRevenue sets the TotalRevenue field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEcommerceProductActivityReportsResponseProductsItem) SetTotalRevenue(totalRevenue *float64) {
	l.TotalRevenue = totalRevenue
	l.require(listEcommerceProductActivityReportsResponseProductsItemFieldTotalRevenue)
}

func (l *ListEcommerceProductActivityReportsResponseProductsItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListEcommerceProductActivityReportsResponseProductsItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListEcommerceProductActivityReportsResponseProductsItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListEcommerceProductActivityReportsResponseProductsItem) MarshalJSON() ([]byte, error) {
	type embed ListEcommerceProductActivityReportsResponseProductsItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListEcommerceProductActivityReportsResponseProductsItem) String() string {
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
	listEepurlReportsResponseFieldLinks      = big.NewInt(1 << 0)
	listEepurlReportsResponseFieldCampaignID = big.NewInt(1 << 1)
	listEepurlReportsResponseFieldClicks     = big.NewInt(1 << 2)
	listEepurlReportsResponseFieldEepurl     = big.NewInt(1 << 3)
	listEepurlReportsResponseFieldReferrers  = big.NewInt(1 << 4)
	listEepurlReportsResponseFieldTotalItems = big.NewInt(1 << 5)
	listEepurlReportsResponseFieldTwitter    = big.NewInt(1 << 6)
)

// A summary of social activity for the campaign, tracked by EepURL.
type ListEepurlReportsResponse struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*ListEepurlReportsResponseLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// The unique id for the campaign.
	CampaignID *string `json:"campaign_id,omitempty" url:"campaign_id,omitempty"`
	// A summary of the click-throughs on the campaign's URL.
	Clicks *ListEepurlReportsResponseClicks `json:"clicks,omitempty" url:"clicks,omitempty"`
	// The shortened link used for tracking.
	Eepurl *string `json:"eepurl,omitempty" url:"eepurl,omitempty"`
	// A summary of the top referrers for the campaign.
	Referrers []*ListEepurlReportsResponseReferrersItem `json:"referrers,omitempty" url:"referrers,omitempty"`
	// The total number of items matching the query regardless of pagination.
	TotalItems *int `json:"total_items,omitempty" url:"total_items,omitempty"`
	// A summary of Twitter activity for a campaign.
	Twitter *ListEepurlReportsResponseTwitter `json:"twitter,omitempty" url:"twitter,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListEepurlReportsResponse) GetLinks() []*ListEepurlReportsResponseLinksItem {
	if l == nil {
		return nil
	}
	return l.Links
}

func (l *ListEepurlReportsResponse) GetCampaignID() *string {
	if l == nil {
		return nil
	}
	return l.CampaignID
}

func (l *ListEepurlReportsResponse) GetClicks() *ListEepurlReportsResponseClicks {
	if l == nil {
		return nil
	}
	return l.Clicks
}

func (l *ListEepurlReportsResponse) GetEepurl() *string {
	if l == nil {
		return nil
	}
	return l.Eepurl
}

func (l *ListEepurlReportsResponse) GetReferrers() []*ListEepurlReportsResponseReferrersItem {
	if l == nil {
		return nil
	}
	return l.Referrers
}

func (l *ListEepurlReportsResponse) GetTotalItems() *int {
	if l == nil {
		return nil
	}
	return l.TotalItems
}

func (l *ListEepurlReportsResponse) GetTwitter() *ListEepurlReportsResponseTwitter {
	if l == nil {
		return nil
	}
	return l.Twitter
}

func (l *ListEepurlReportsResponse) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListEepurlReportsResponse) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEepurlReportsResponse) SetLinks(links []*ListEepurlReportsResponseLinksItem) {
	l.Links = links
	l.require(listEepurlReportsResponseFieldLinks)
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEepurlReportsResponse) SetCampaignID(campaignID *string) {
	l.CampaignID = campaignID
	l.require(listEepurlReportsResponseFieldCampaignID)
}

// SetClicks sets the Clicks field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEepurlReportsResponse) SetClicks(clicks *ListEepurlReportsResponseClicks) {
	l.Clicks = clicks
	l.require(listEepurlReportsResponseFieldClicks)
}

// SetEepurl sets the Eepurl field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEepurlReportsResponse) SetEepurl(eepurl *string) {
	l.Eepurl = eepurl
	l.require(listEepurlReportsResponseFieldEepurl)
}

// SetReferrers sets the Referrers field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEepurlReportsResponse) SetReferrers(referrers []*ListEepurlReportsResponseReferrersItem) {
	l.Referrers = referrers
	l.require(listEepurlReportsResponseFieldReferrers)
}

// SetTotalItems sets the TotalItems field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEepurlReportsResponse) SetTotalItems(totalItems *int) {
	l.TotalItems = totalItems
	l.require(listEepurlReportsResponseFieldTotalItems)
}

// SetTwitter sets the Twitter field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEepurlReportsResponse) SetTwitter(twitter *ListEepurlReportsResponseTwitter) {
	l.Twitter = twitter
	l.require(listEepurlReportsResponseFieldTwitter)
}

func (l *ListEepurlReportsResponse) UnmarshalJSON(data []byte) error {
	type unmarshaler ListEepurlReportsResponse
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListEepurlReportsResponse(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListEepurlReportsResponse) MarshalJSON() ([]byte, error) {
	type embed ListEepurlReportsResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListEepurlReportsResponse) String() string {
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
	listEepurlReportsResponseClicksFieldClicks     = big.NewInt(1 << 0)
	listEepurlReportsResponseClicksFieldFirstClick = big.NewInt(1 << 1)
	listEepurlReportsResponseClicksFieldLastClick  = big.NewInt(1 << 2)
	listEepurlReportsResponseClicksFieldLocations  = big.NewInt(1 << 3)
)

// A summary of the click-throughs on the campaign's URL.
type ListEepurlReportsResponseClicks struct {
	// The total number of clicks to the campaign's URL.
	Clicks *int `json:"clicks,omitempty" url:"clicks,omitempty"`
	// The timestamp for the first click to the URL.
	FirstClick *time.Time `json:"first_click,omitempty" url:"first_click,omitempty"`
	// The timestamp for the last click to the URL.
	LastClick *time.Time `json:"last_click,omitempty" url:"last_click,omitempty"`
	// A summary of the top click locations.
	Locations []*ListEepurlReportsResponseClicksLocationsItem `json:"locations,omitempty" url:"locations,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListEepurlReportsResponseClicks) GetClicks() *int {
	if l == nil {
		return nil
	}
	return l.Clicks
}

func (l *ListEepurlReportsResponseClicks) GetFirstClick() *time.Time {
	if l == nil {
		return nil
	}
	return l.FirstClick
}

func (l *ListEepurlReportsResponseClicks) GetLastClick() *time.Time {
	if l == nil {
		return nil
	}
	return l.LastClick
}

func (l *ListEepurlReportsResponseClicks) GetLocations() []*ListEepurlReportsResponseClicksLocationsItem {
	if l == nil {
		return nil
	}
	return l.Locations
}

func (l *ListEepurlReportsResponseClicks) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListEepurlReportsResponseClicks) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetClicks sets the Clicks field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEepurlReportsResponseClicks) SetClicks(clicks *int) {
	l.Clicks = clicks
	l.require(listEepurlReportsResponseClicksFieldClicks)
}

// SetFirstClick sets the FirstClick field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEepurlReportsResponseClicks) SetFirstClick(firstClick *time.Time) {
	l.FirstClick = firstClick
	l.require(listEepurlReportsResponseClicksFieldFirstClick)
}

// SetLastClick sets the LastClick field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEepurlReportsResponseClicks) SetLastClick(lastClick *time.Time) {
	l.LastClick = lastClick
	l.require(listEepurlReportsResponseClicksFieldLastClick)
}

// SetLocations sets the Locations field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEepurlReportsResponseClicks) SetLocations(locations []*ListEepurlReportsResponseClicksLocationsItem) {
	l.Locations = locations
	l.require(listEepurlReportsResponseClicksFieldLocations)
}

func (l *ListEepurlReportsResponseClicks) UnmarshalJSON(data []byte) error {
	type embed ListEepurlReportsResponseClicks
	var unmarshaler = struct {
		embed
		FirstClick *internal.DateTime `json:"first_click,omitempty"`
		LastClick  *internal.DateTime `json:"last_click,omitempty"`
	}{
		embed: embed(*l),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*l = ListEepurlReportsResponseClicks(unmarshaler.embed)
	l.FirstClick = unmarshaler.FirstClick.TimePtr()
	l.LastClick = unmarshaler.LastClick.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListEepurlReportsResponseClicks) MarshalJSON() ([]byte, error) {
	type embed ListEepurlReportsResponseClicks
	var marshaler = struct {
		embed
		FirstClick *internal.DateTime `json:"first_click,omitempty"`
		LastClick  *internal.DateTime `json:"last_click,omitempty"`
	}{
		embed:      embed(*l),
		FirstClick: internal.NewOptionalDateTime(l.FirstClick),
		LastClick:  internal.NewOptionalDateTime(l.LastClick),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListEepurlReportsResponseClicks) String() string {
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
	listEepurlReportsResponseClicksLocationsItemFieldCountry = big.NewInt(1 << 0)
	listEepurlReportsResponseClicksLocationsItemFieldRegion  = big.NewInt(1 << 1)
)

// An individual click location.
type ListEepurlReportsResponseClicksLocationsItem struct {
	// The two-digit country code for a recorded click.
	Country *string `json:"country,omitempty" url:"country,omitempty"`
	// If available, a specific region where the click was recorded.
	Region *string `json:"region,omitempty" url:"region,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListEepurlReportsResponseClicksLocationsItem) GetCountry() *string {
	if l == nil {
		return nil
	}
	return l.Country
}

func (l *ListEepurlReportsResponseClicksLocationsItem) GetRegion() *string {
	if l == nil {
		return nil
	}
	return l.Region
}

func (l *ListEepurlReportsResponseClicksLocationsItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListEepurlReportsResponseClicksLocationsItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetCountry sets the Country field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEepurlReportsResponseClicksLocationsItem) SetCountry(country *string) {
	l.Country = country
	l.require(listEepurlReportsResponseClicksLocationsItemFieldCountry)
}

// SetRegion sets the Region field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEepurlReportsResponseClicksLocationsItem) SetRegion(region *string) {
	l.Region = region
	l.require(listEepurlReportsResponseClicksLocationsItemFieldRegion)
}

func (l *ListEepurlReportsResponseClicksLocationsItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListEepurlReportsResponseClicksLocationsItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListEepurlReportsResponseClicksLocationsItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListEepurlReportsResponseClicksLocationsItem) MarshalJSON() ([]byte, error) {
	type embed ListEepurlReportsResponseClicksLocationsItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListEepurlReportsResponseClicksLocationsItem) String() string {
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
	listEepurlReportsResponseLinksItemFieldHref         = big.NewInt(1 << 0)
	listEepurlReportsResponseLinksItemFieldMethod       = big.NewInt(1 << 1)
	listEepurlReportsResponseLinksItemFieldRel          = big.NewInt(1 << 2)
	listEepurlReportsResponseLinksItemFieldSchema       = big.NewInt(1 << 3)
	listEepurlReportsResponseLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type ListEepurlReportsResponseLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *ListEepurlReportsResponseLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (l *ListEepurlReportsResponseLinksItem) GetHref() *string {
	if l == nil {
		return nil
	}
	return l.Href
}

func (l *ListEepurlReportsResponseLinksItem) GetMethod() *ListEepurlReportsResponseLinksItemMethod {
	if l == nil {
		return nil
	}
	return l.Method
}

func (l *ListEepurlReportsResponseLinksItem) GetRel() *string {
	if l == nil {
		return nil
	}
	return l.Rel
}

func (l *ListEepurlReportsResponseLinksItem) GetSchema() *string {
	if l == nil {
		return nil
	}
	return l.Schema
}

func (l *ListEepurlReportsResponseLinksItem) GetTargetSchema() *string {
	if l == nil {
		return nil
	}
	return l.TargetSchema
}

func (l *ListEepurlReportsResponseLinksItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListEepurlReportsResponseLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEepurlReportsResponseLinksItem) SetHref(href *string) {
	l.Href = href
	l.require(listEepurlReportsResponseLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEepurlReportsResponseLinksItem) SetMethod(method *ListEepurlReportsResponseLinksItemMethod) {
	l.Method = method
	l.require(listEepurlReportsResponseLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEepurlReportsResponseLinksItem) SetRel(rel *string) {
	l.Rel = rel
	l.require(listEepurlReportsResponseLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEepurlReportsResponseLinksItem) SetSchema(schema *string) {
	l.Schema = schema
	l.require(listEepurlReportsResponseLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEepurlReportsResponseLinksItem) SetTargetSchema(targetSchema *string) {
	l.TargetSchema = targetSchema
	l.require(listEepurlReportsResponseLinksItemFieldTargetSchema)
}

func (l *ListEepurlReportsResponseLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListEepurlReportsResponseLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListEepurlReportsResponseLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListEepurlReportsResponseLinksItem) MarshalJSON() ([]byte, error) {
	type embed ListEepurlReportsResponseLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListEepurlReportsResponseLinksItem) String() string {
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
type ListEepurlReportsResponseLinksItemMethod string

const (
	ListEepurlReportsResponseLinksItemMethodGet     ListEepurlReportsResponseLinksItemMethod = "GET"
	ListEepurlReportsResponseLinksItemMethodPost    ListEepurlReportsResponseLinksItemMethod = "POST"
	ListEepurlReportsResponseLinksItemMethodPut     ListEepurlReportsResponseLinksItemMethod = "PUT"
	ListEepurlReportsResponseLinksItemMethodPatch   ListEepurlReportsResponseLinksItemMethod = "PATCH"
	ListEepurlReportsResponseLinksItemMethodDelete  ListEepurlReportsResponseLinksItemMethod = "DELETE"
	ListEepurlReportsResponseLinksItemMethodOptions ListEepurlReportsResponseLinksItemMethod = "OPTIONS"
	ListEepurlReportsResponseLinksItemMethodHead    ListEepurlReportsResponseLinksItemMethod = "HEAD"
)

func NewListEepurlReportsResponseLinksItemMethodFromString(s string) (ListEepurlReportsResponseLinksItemMethod, error) {
	switch s {
	case "GET":
		return ListEepurlReportsResponseLinksItemMethodGet, nil
	case "POST":
		return ListEepurlReportsResponseLinksItemMethodPost, nil
	case "PUT":
		return ListEepurlReportsResponseLinksItemMethodPut, nil
	case "PATCH":
		return ListEepurlReportsResponseLinksItemMethodPatch, nil
	case "DELETE":
		return ListEepurlReportsResponseLinksItemMethodDelete, nil
	case "OPTIONS":
		return ListEepurlReportsResponseLinksItemMethodOptions, nil
	case "HEAD":
		return ListEepurlReportsResponseLinksItemMethodHead, nil
	}
	var t ListEepurlReportsResponseLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListEepurlReportsResponseLinksItemMethod) Ptr() *ListEepurlReportsResponseLinksItemMethod {
	return &l
}

var (
	listEepurlReportsResponseReferrersItemFieldClicks     = big.NewInt(1 << 0)
	listEepurlReportsResponseReferrersItemFieldFirstClick = big.NewInt(1 << 1)
	listEepurlReportsResponseReferrersItemFieldLastClick  = big.NewInt(1 << 2)
	listEepurlReportsResponseReferrersItemFieldReferrer   = big.NewInt(1 << 3)
)

// A single instance of a campaign referral.
type ListEepurlReportsResponseReferrersItem struct {
	// The number of clicks a single referrer generated.
	Clicks *int `json:"clicks,omitempty" url:"clicks,omitempty"`
	// The timestamp for the first click from this referrer.
	FirstClick *time.Time `json:"first_click,omitempty" url:"first_click,omitempty"`
	// The timestamp for the last click from this referrer.
	LastClick *time.Time `json:"last_click,omitempty" url:"last_click,omitempty"`
	// A referrer (truncated to 100 bytes).
	Referrer *string `json:"referrer,omitempty" url:"referrer,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListEepurlReportsResponseReferrersItem) GetClicks() *int {
	if l == nil {
		return nil
	}
	return l.Clicks
}

func (l *ListEepurlReportsResponseReferrersItem) GetFirstClick() *time.Time {
	if l == nil {
		return nil
	}
	return l.FirstClick
}

func (l *ListEepurlReportsResponseReferrersItem) GetLastClick() *time.Time {
	if l == nil {
		return nil
	}
	return l.LastClick
}

func (l *ListEepurlReportsResponseReferrersItem) GetReferrer() *string {
	if l == nil {
		return nil
	}
	return l.Referrer
}

func (l *ListEepurlReportsResponseReferrersItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListEepurlReportsResponseReferrersItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetClicks sets the Clicks field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEepurlReportsResponseReferrersItem) SetClicks(clicks *int) {
	l.Clicks = clicks
	l.require(listEepurlReportsResponseReferrersItemFieldClicks)
}

// SetFirstClick sets the FirstClick field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEepurlReportsResponseReferrersItem) SetFirstClick(firstClick *time.Time) {
	l.FirstClick = firstClick
	l.require(listEepurlReportsResponseReferrersItemFieldFirstClick)
}

// SetLastClick sets the LastClick field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEepurlReportsResponseReferrersItem) SetLastClick(lastClick *time.Time) {
	l.LastClick = lastClick
	l.require(listEepurlReportsResponseReferrersItemFieldLastClick)
}

// SetReferrer sets the Referrer field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEepurlReportsResponseReferrersItem) SetReferrer(referrer *string) {
	l.Referrer = referrer
	l.require(listEepurlReportsResponseReferrersItemFieldReferrer)
}

func (l *ListEepurlReportsResponseReferrersItem) UnmarshalJSON(data []byte) error {
	type embed ListEepurlReportsResponseReferrersItem
	var unmarshaler = struct {
		embed
		FirstClick *internal.DateTime `json:"first_click,omitempty"`
		LastClick  *internal.DateTime `json:"last_click,omitempty"`
	}{
		embed: embed(*l),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*l = ListEepurlReportsResponseReferrersItem(unmarshaler.embed)
	l.FirstClick = unmarshaler.FirstClick.TimePtr()
	l.LastClick = unmarshaler.LastClick.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListEepurlReportsResponseReferrersItem) MarshalJSON() ([]byte, error) {
	type embed ListEepurlReportsResponseReferrersItem
	var marshaler = struct {
		embed
		FirstClick *internal.DateTime `json:"first_click,omitempty"`
		LastClick  *internal.DateTime `json:"last_click,omitempty"`
	}{
		embed:      embed(*l),
		FirstClick: internal.NewOptionalDateTime(l.FirstClick),
		LastClick:  internal.NewOptionalDateTime(l.LastClick),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListEepurlReportsResponseReferrersItem) String() string {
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
	listEepurlReportsResponseTwitterFieldFirstTweet = big.NewInt(1 << 0)
	listEepurlReportsResponseTwitterFieldLastTweet  = big.NewInt(1 << 1)
	listEepurlReportsResponseTwitterFieldRetweets   = big.NewInt(1 << 2)
	listEepurlReportsResponseTwitterFieldStatuses   = big.NewInt(1 << 3)
	listEepurlReportsResponseTwitterFieldTweets     = big.NewInt(1 << 4)
)

// A summary of Twitter activity for a campaign.
type ListEepurlReportsResponseTwitter struct {
	// The day and time of the first recorded tweet with a link to the campaign.
	FirstTweet *string `json:"first_tweet,omitempty" url:"first_tweet,omitempty"`
	// The day and time of the last recorded tweet with a link to the campaign.
	LastTweet *string `json:"last_tweet,omitempty" url:"last_tweet,omitempty"`
	// The number of retweets that include a link to the campaign.
	Retweets *int `json:"retweets,omitempty" url:"retweets,omitempty"`
	// A summary of tweets that include a link to the campaign.
	Statuses []*ListEepurlReportsResponseTwitterStatusesItem `json:"statuses,omitempty" url:"statuses,omitempty"`
	// The number of tweets including a link to the campaign.
	Tweets *int `json:"tweets,omitempty" url:"tweets,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListEepurlReportsResponseTwitter) GetFirstTweet() *string {
	if l == nil {
		return nil
	}
	return l.FirstTweet
}

func (l *ListEepurlReportsResponseTwitter) GetLastTweet() *string {
	if l == nil {
		return nil
	}
	return l.LastTweet
}

func (l *ListEepurlReportsResponseTwitter) GetRetweets() *int {
	if l == nil {
		return nil
	}
	return l.Retweets
}

func (l *ListEepurlReportsResponseTwitter) GetStatuses() []*ListEepurlReportsResponseTwitterStatusesItem {
	if l == nil {
		return nil
	}
	return l.Statuses
}

func (l *ListEepurlReportsResponseTwitter) GetTweets() *int {
	if l == nil {
		return nil
	}
	return l.Tweets
}

func (l *ListEepurlReportsResponseTwitter) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListEepurlReportsResponseTwitter) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetFirstTweet sets the FirstTweet field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEepurlReportsResponseTwitter) SetFirstTweet(firstTweet *string) {
	l.FirstTweet = firstTweet
	l.require(listEepurlReportsResponseTwitterFieldFirstTweet)
}

// SetLastTweet sets the LastTweet field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEepurlReportsResponseTwitter) SetLastTweet(lastTweet *string) {
	l.LastTweet = lastTweet
	l.require(listEepurlReportsResponseTwitterFieldLastTweet)
}

// SetRetweets sets the Retweets field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEepurlReportsResponseTwitter) SetRetweets(retweets *int) {
	l.Retweets = retweets
	l.require(listEepurlReportsResponseTwitterFieldRetweets)
}

// SetStatuses sets the Statuses field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEepurlReportsResponseTwitter) SetStatuses(statuses []*ListEepurlReportsResponseTwitterStatusesItem) {
	l.Statuses = statuses
	l.require(listEepurlReportsResponseTwitterFieldStatuses)
}

// SetTweets sets the Tweets field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEepurlReportsResponseTwitter) SetTweets(tweets *int) {
	l.Tweets = tweets
	l.require(listEepurlReportsResponseTwitterFieldTweets)
}

func (l *ListEepurlReportsResponseTwitter) UnmarshalJSON(data []byte) error {
	type unmarshaler ListEepurlReportsResponseTwitter
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListEepurlReportsResponseTwitter(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListEepurlReportsResponseTwitter) MarshalJSON() ([]byte, error) {
	type embed ListEepurlReportsResponseTwitter
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListEepurlReportsResponseTwitter) String() string {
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
	listEepurlReportsResponseTwitterStatusesItemFieldDatetime   = big.NewInt(1 << 0)
	listEepurlReportsResponseTwitterStatusesItemFieldIsRetweet  = big.NewInt(1 << 1)
	listEepurlReportsResponseTwitterStatusesItemFieldScreenName = big.NewInt(1 << 2)
	listEepurlReportsResponseTwitterStatusesItemFieldStatus     = big.NewInt(1 << 3)
	listEepurlReportsResponseTwitterStatusesItemFieldStatusID   = big.NewInt(1 << 4)
)

// An individual tweet.
type ListEepurlReportsResponseTwitterStatusesItem struct {
	// A timestamp for the tweet.
	Datetime *time.Time `json:"datetime,omitempty" url:"datetime,omitempty"`
	// A 'true' or 'false' status of whether the tweet is a retweet.
	IsRetweet *bool `json:"is_retweet,omitempty" url:"is_retweet,omitempty"`
	// The Twitter handle for the author of the tweet.
	ScreenName *string `json:"screen_name,omitempty" url:"screen_name,omitempty"`
	// The body of the tweet.
	Status *string `json:"status,omitempty" url:"status,omitempty"`
	// The individual id for the tweet.
	StatusID *string `json:"status_id,omitempty" url:"status_id,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListEepurlReportsResponseTwitterStatusesItem) GetDatetime() *time.Time {
	if l == nil {
		return nil
	}
	return l.Datetime
}

func (l *ListEepurlReportsResponseTwitterStatusesItem) GetIsRetweet() *bool {
	if l == nil {
		return nil
	}
	return l.IsRetweet
}

func (l *ListEepurlReportsResponseTwitterStatusesItem) GetScreenName() *string {
	if l == nil {
		return nil
	}
	return l.ScreenName
}

func (l *ListEepurlReportsResponseTwitterStatusesItem) GetStatus() *string {
	if l == nil {
		return nil
	}
	return l.Status
}

func (l *ListEepurlReportsResponseTwitterStatusesItem) GetStatusID() *string {
	if l == nil {
		return nil
	}
	return l.StatusID
}

func (l *ListEepurlReportsResponseTwitterStatusesItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListEepurlReportsResponseTwitterStatusesItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetDatetime sets the Datetime field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEepurlReportsResponseTwitterStatusesItem) SetDatetime(datetime *time.Time) {
	l.Datetime = datetime
	l.require(listEepurlReportsResponseTwitterStatusesItemFieldDatetime)
}

// SetIsRetweet sets the IsRetweet field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEepurlReportsResponseTwitterStatusesItem) SetIsRetweet(isRetweet *bool) {
	l.IsRetweet = isRetweet
	l.require(listEepurlReportsResponseTwitterStatusesItemFieldIsRetweet)
}

// SetScreenName sets the ScreenName field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEepurlReportsResponseTwitterStatusesItem) SetScreenName(screenName *string) {
	l.ScreenName = screenName
	l.require(listEepurlReportsResponseTwitterStatusesItemFieldScreenName)
}

// SetStatus sets the Status field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEepurlReportsResponseTwitterStatusesItem) SetStatus(status *string) {
	l.Status = status
	l.require(listEepurlReportsResponseTwitterStatusesItemFieldStatus)
}

// SetStatusID sets the StatusID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEepurlReportsResponseTwitterStatusesItem) SetStatusID(statusID *string) {
	l.StatusID = statusID
	l.require(listEepurlReportsResponseTwitterStatusesItemFieldStatusID)
}

func (l *ListEepurlReportsResponseTwitterStatusesItem) UnmarshalJSON(data []byte) error {
	type embed ListEepurlReportsResponseTwitterStatusesItem
	var unmarshaler = struct {
		embed
		Datetime *internal.DateTime `json:"datetime,omitempty"`
	}{
		embed: embed(*l),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*l = ListEepurlReportsResponseTwitterStatusesItem(unmarshaler.embed)
	l.Datetime = unmarshaler.Datetime.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListEepurlReportsResponseTwitterStatusesItem) MarshalJSON() ([]byte, error) {
	type embed ListEepurlReportsResponseTwitterStatusesItem
	var marshaler = struct {
		embed
		Datetime *internal.DateTime `json:"datetime,omitempty"`
	}{
		embed:    embed(*l),
		Datetime: internal.NewOptionalDateTime(l.Datetime),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListEepurlReportsResponseTwitterStatusesItem) String() string {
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
	listEmailActivityReportsResponseFieldLinks      = big.NewInt(1 << 0)
	listEmailActivityReportsResponseFieldCampaignID = big.NewInt(1 << 1)
	listEmailActivityReportsResponseFieldEmails     = big.NewInt(1 << 2)
	listEmailActivityReportsResponseFieldTotalItems = big.NewInt(1 << 3)
)

// A list of member's subscriber activity in a specific campaign.
type ListEmailActivityReportsResponse struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*ListEmailActivityReportsResponseLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// The unique id for the sent campaign.
	CampaignID *string `json:"campaign_id,omitempty" url:"campaign_id,omitempty"`
	// An array of members that were sent the campaign.
	Emails []*EmailActivity `json:"emails,omitempty" url:"emails,omitempty"`
	// The total number of items matching the query regardless of pagination.
	TotalItems *int `json:"total_items,omitempty" url:"total_items,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListEmailActivityReportsResponse) GetLinks() []*ListEmailActivityReportsResponseLinksItem {
	if l == nil {
		return nil
	}
	return l.Links
}

func (l *ListEmailActivityReportsResponse) GetCampaignID() *string {
	if l == nil {
		return nil
	}
	return l.CampaignID
}

func (l *ListEmailActivityReportsResponse) GetEmails() []*EmailActivity {
	if l == nil {
		return nil
	}
	return l.Emails
}

func (l *ListEmailActivityReportsResponse) GetTotalItems() *int {
	if l == nil {
		return nil
	}
	return l.TotalItems
}

func (l *ListEmailActivityReportsResponse) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListEmailActivityReportsResponse) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEmailActivityReportsResponse) SetLinks(links []*ListEmailActivityReportsResponseLinksItem) {
	l.Links = links
	l.require(listEmailActivityReportsResponseFieldLinks)
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEmailActivityReportsResponse) SetCampaignID(campaignID *string) {
	l.CampaignID = campaignID
	l.require(listEmailActivityReportsResponseFieldCampaignID)
}

// SetEmails sets the Emails field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEmailActivityReportsResponse) SetEmails(emails []*EmailActivity) {
	l.Emails = emails
	l.require(listEmailActivityReportsResponseFieldEmails)
}

// SetTotalItems sets the TotalItems field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEmailActivityReportsResponse) SetTotalItems(totalItems *int) {
	l.TotalItems = totalItems
	l.require(listEmailActivityReportsResponseFieldTotalItems)
}

func (l *ListEmailActivityReportsResponse) UnmarshalJSON(data []byte) error {
	type unmarshaler ListEmailActivityReportsResponse
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListEmailActivityReportsResponse(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListEmailActivityReportsResponse) MarshalJSON() ([]byte, error) {
	type embed ListEmailActivityReportsResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListEmailActivityReportsResponse) String() string {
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
	listEmailActivityReportsResponseLinksItemFieldHref         = big.NewInt(1 << 0)
	listEmailActivityReportsResponseLinksItemFieldMethod       = big.NewInt(1 << 1)
	listEmailActivityReportsResponseLinksItemFieldRel          = big.NewInt(1 << 2)
	listEmailActivityReportsResponseLinksItemFieldSchema       = big.NewInt(1 << 3)
	listEmailActivityReportsResponseLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type ListEmailActivityReportsResponseLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *ListEmailActivityReportsResponseLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (l *ListEmailActivityReportsResponseLinksItem) GetHref() *string {
	if l == nil {
		return nil
	}
	return l.Href
}

func (l *ListEmailActivityReportsResponseLinksItem) GetMethod() *ListEmailActivityReportsResponseLinksItemMethod {
	if l == nil {
		return nil
	}
	return l.Method
}

func (l *ListEmailActivityReportsResponseLinksItem) GetRel() *string {
	if l == nil {
		return nil
	}
	return l.Rel
}

func (l *ListEmailActivityReportsResponseLinksItem) GetSchema() *string {
	if l == nil {
		return nil
	}
	return l.Schema
}

func (l *ListEmailActivityReportsResponseLinksItem) GetTargetSchema() *string {
	if l == nil {
		return nil
	}
	return l.TargetSchema
}

func (l *ListEmailActivityReportsResponseLinksItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListEmailActivityReportsResponseLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEmailActivityReportsResponseLinksItem) SetHref(href *string) {
	l.Href = href
	l.require(listEmailActivityReportsResponseLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEmailActivityReportsResponseLinksItem) SetMethod(method *ListEmailActivityReportsResponseLinksItemMethod) {
	l.Method = method
	l.require(listEmailActivityReportsResponseLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEmailActivityReportsResponseLinksItem) SetRel(rel *string) {
	l.Rel = rel
	l.require(listEmailActivityReportsResponseLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEmailActivityReportsResponseLinksItem) SetSchema(schema *string) {
	l.Schema = schema
	l.require(listEmailActivityReportsResponseLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListEmailActivityReportsResponseLinksItem) SetTargetSchema(targetSchema *string) {
	l.TargetSchema = targetSchema
	l.require(listEmailActivityReportsResponseLinksItemFieldTargetSchema)
}

func (l *ListEmailActivityReportsResponseLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListEmailActivityReportsResponseLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListEmailActivityReportsResponseLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListEmailActivityReportsResponseLinksItem) MarshalJSON() ([]byte, error) {
	type embed ListEmailActivityReportsResponseLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListEmailActivityReportsResponseLinksItem) String() string {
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
type ListEmailActivityReportsResponseLinksItemMethod string

const (
	ListEmailActivityReportsResponseLinksItemMethodGet     ListEmailActivityReportsResponseLinksItemMethod = "GET"
	ListEmailActivityReportsResponseLinksItemMethodPost    ListEmailActivityReportsResponseLinksItemMethod = "POST"
	ListEmailActivityReportsResponseLinksItemMethodPut     ListEmailActivityReportsResponseLinksItemMethod = "PUT"
	ListEmailActivityReportsResponseLinksItemMethodPatch   ListEmailActivityReportsResponseLinksItemMethod = "PATCH"
	ListEmailActivityReportsResponseLinksItemMethodDelete  ListEmailActivityReportsResponseLinksItemMethod = "DELETE"
	ListEmailActivityReportsResponseLinksItemMethodOptions ListEmailActivityReportsResponseLinksItemMethod = "OPTIONS"
	ListEmailActivityReportsResponseLinksItemMethodHead    ListEmailActivityReportsResponseLinksItemMethod = "HEAD"
)

func NewListEmailActivityReportsResponseLinksItemMethodFromString(s string) (ListEmailActivityReportsResponseLinksItemMethod, error) {
	switch s {
	case "GET":
		return ListEmailActivityReportsResponseLinksItemMethodGet, nil
	case "POST":
		return ListEmailActivityReportsResponseLinksItemMethodPost, nil
	case "PUT":
		return ListEmailActivityReportsResponseLinksItemMethodPut, nil
	case "PATCH":
		return ListEmailActivityReportsResponseLinksItemMethodPatch, nil
	case "DELETE":
		return ListEmailActivityReportsResponseLinksItemMethodDelete, nil
	case "OPTIONS":
		return ListEmailActivityReportsResponseLinksItemMethodOptions, nil
	case "HEAD":
		return ListEmailActivityReportsResponseLinksItemMethodHead, nil
	}
	var t ListEmailActivityReportsResponseLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListEmailActivityReportsResponseLinksItemMethod) Ptr() *ListEmailActivityReportsResponseLinksItemMethod {
	return &l
}

var (
	listLocationsReportsResponseFieldLinks      = big.NewInt(1 << 0)
	listLocationsReportsResponseFieldCampaignID = big.NewInt(1 << 1)
	listLocationsReportsResponseFieldLocations  = big.NewInt(1 << 2)
	listLocationsReportsResponseFieldTotalItems = big.NewInt(1 << 3)
)

// Top open locations for a specific campaign.
type ListLocationsReportsResponse struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*ListLocationsReportsResponseLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// The campaign id.
	CampaignID *string `json:"campaign_id,omitempty" url:"campaign_id,omitempty"`
	// An array of objects, each representing a top location for opens.
	Locations []*ListLocationsReportsResponseLocationsItem `json:"locations,omitempty" url:"locations,omitempty"`
	// The total number of items matching the query regardless of pagination.
	TotalItems *int `json:"total_items,omitempty" url:"total_items,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListLocationsReportsResponse) GetLinks() []*ListLocationsReportsResponseLinksItem {
	if l == nil {
		return nil
	}
	return l.Links
}

func (l *ListLocationsReportsResponse) GetCampaignID() *string {
	if l == nil {
		return nil
	}
	return l.CampaignID
}

func (l *ListLocationsReportsResponse) GetLocations() []*ListLocationsReportsResponseLocationsItem {
	if l == nil {
		return nil
	}
	return l.Locations
}

func (l *ListLocationsReportsResponse) GetTotalItems() *int {
	if l == nil {
		return nil
	}
	return l.TotalItems
}

func (l *ListLocationsReportsResponse) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListLocationsReportsResponse) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListLocationsReportsResponse) SetLinks(links []*ListLocationsReportsResponseLinksItem) {
	l.Links = links
	l.require(listLocationsReportsResponseFieldLinks)
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListLocationsReportsResponse) SetCampaignID(campaignID *string) {
	l.CampaignID = campaignID
	l.require(listLocationsReportsResponseFieldCampaignID)
}

// SetLocations sets the Locations field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListLocationsReportsResponse) SetLocations(locations []*ListLocationsReportsResponseLocationsItem) {
	l.Locations = locations
	l.require(listLocationsReportsResponseFieldLocations)
}

// SetTotalItems sets the TotalItems field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListLocationsReportsResponse) SetTotalItems(totalItems *int) {
	l.TotalItems = totalItems
	l.require(listLocationsReportsResponseFieldTotalItems)
}

func (l *ListLocationsReportsResponse) UnmarshalJSON(data []byte) error {
	type unmarshaler ListLocationsReportsResponse
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListLocationsReportsResponse(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListLocationsReportsResponse) MarshalJSON() ([]byte, error) {
	type embed ListLocationsReportsResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListLocationsReportsResponse) String() string {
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
	listLocationsReportsResponseLinksItemFieldHref         = big.NewInt(1 << 0)
	listLocationsReportsResponseLinksItemFieldMethod       = big.NewInt(1 << 1)
	listLocationsReportsResponseLinksItemFieldRel          = big.NewInt(1 << 2)
	listLocationsReportsResponseLinksItemFieldSchema       = big.NewInt(1 << 3)
	listLocationsReportsResponseLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type ListLocationsReportsResponseLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *ListLocationsReportsResponseLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (l *ListLocationsReportsResponseLinksItem) GetHref() *string {
	if l == nil {
		return nil
	}
	return l.Href
}

func (l *ListLocationsReportsResponseLinksItem) GetMethod() *ListLocationsReportsResponseLinksItemMethod {
	if l == nil {
		return nil
	}
	return l.Method
}

func (l *ListLocationsReportsResponseLinksItem) GetRel() *string {
	if l == nil {
		return nil
	}
	return l.Rel
}

func (l *ListLocationsReportsResponseLinksItem) GetSchema() *string {
	if l == nil {
		return nil
	}
	return l.Schema
}

func (l *ListLocationsReportsResponseLinksItem) GetTargetSchema() *string {
	if l == nil {
		return nil
	}
	return l.TargetSchema
}

func (l *ListLocationsReportsResponseLinksItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListLocationsReportsResponseLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListLocationsReportsResponseLinksItem) SetHref(href *string) {
	l.Href = href
	l.require(listLocationsReportsResponseLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListLocationsReportsResponseLinksItem) SetMethod(method *ListLocationsReportsResponseLinksItemMethod) {
	l.Method = method
	l.require(listLocationsReportsResponseLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListLocationsReportsResponseLinksItem) SetRel(rel *string) {
	l.Rel = rel
	l.require(listLocationsReportsResponseLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListLocationsReportsResponseLinksItem) SetSchema(schema *string) {
	l.Schema = schema
	l.require(listLocationsReportsResponseLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListLocationsReportsResponseLinksItem) SetTargetSchema(targetSchema *string) {
	l.TargetSchema = targetSchema
	l.require(listLocationsReportsResponseLinksItemFieldTargetSchema)
}

func (l *ListLocationsReportsResponseLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListLocationsReportsResponseLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListLocationsReportsResponseLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListLocationsReportsResponseLinksItem) MarshalJSON() ([]byte, error) {
	type embed ListLocationsReportsResponseLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListLocationsReportsResponseLinksItem) String() string {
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
type ListLocationsReportsResponseLinksItemMethod string

const (
	ListLocationsReportsResponseLinksItemMethodGet     ListLocationsReportsResponseLinksItemMethod = "GET"
	ListLocationsReportsResponseLinksItemMethodPost    ListLocationsReportsResponseLinksItemMethod = "POST"
	ListLocationsReportsResponseLinksItemMethodPut     ListLocationsReportsResponseLinksItemMethod = "PUT"
	ListLocationsReportsResponseLinksItemMethodPatch   ListLocationsReportsResponseLinksItemMethod = "PATCH"
	ListLocationsReportsResponseLinksItemMethodDelete  ListLocationsReportsResponseLinksItemMethod = "DELETE"
	ListLocationsReportsResponseLinksItemMethodOptions ListLocationsReportsResponseLinksItemMethod = "OPTIONS"
	ListLocationsReportsResponseLinksItemMethodHead    ListLocationsReportsResponseLinksItemMethod = "HEAD"
)

func NewListLocationsReportsResponseLinksItemMethodFromString(s string) (ListLocationsReportsResponseLinksItemMethod, error) {
	switch s {
	case "GET":
		return ListLocationsReportsResponseLinksItemMethodGet, nil
	case "POST":
		return ListLocationsReportsResponseLinksItemMethodPost, nil
	case "PUT":
		return ListLocationsReportsResponseLinksItemMethodPut, nil
	case "PATCH":
		return ListLocationsReportsResponseLinksItemMethodPatch, nil
	case "DELETE":
		return ListLocationsReportsResponseLinksItemMethodDelete, nil
	case "OPTIONS":
		return ListLocationsReportsResponseLinksItemMethodOptions, nil
	case "HEAD":
		return ListLocationsReportsResponseLinksItemMethodHead, nil
	}
	var t ListLocationsReportsResponseLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListLocationsReportsResponseLinksItemMethod) Ptr() *ListLocationsReportsResponseLinksItemMethod {
	return &l
}

var (
	listLocationsReportsResponseLocationsItemFieldCountryCode        = big.NewInt(1 << 0)
	listLocationsReportsResponseLocationsItemFieldOpens              = big.NewInt(1 << 1)
	listLocationsReportsResponseLocationsItemFieldProxyExcludedOpens = big.NewInt(1 << 2)
	listLocationsReportsResponseLocationsItemFieldRegion             = big.NewInt(1 << 3)
	listLocationsReportsResponseLocationsItemFieldRegionName         = big.NewInt(1 << 4)
)

type ListLocationsReportsResponseLocationsItem struct {
	// The ISO 3166 2 digit country code.
	CountryCode *string `json:"country_code,omitempty" url:"country_code,omitempty"`
	// The number of unique campaign opens for a region.
	Opens *int `json:"opens,omitempty" url:"opens,omitempty"`
	// The number of unique campaign opens for a region excluding opens from email clients that use proxies.
	ProxyExcludedOpens *int `json:"proxy_excluded_opens,omitempty" url:"proxy_excluded_opens,omitempty"`
	// An internal code for the region representing the more specific location area such as city or state. When this is blank, it indicates we know the country, but not the region.
	Region *string `json:"region,omitempty" url:"region,omitempty"`
	// The name of the region, if we have one. For blank "region" values, this will be "Rest of Country".
	RegionName *string `json:"region_name,omitempty" url:"region_name,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListLocationsReportsResponseLocationsItem) GetCountryCode() *string {
	if l == nil {
		return nil
	}
	return l.CountryCode
}

func (l *ListLocationsReportsResponseLocationsItem) GetOpens() *int {
	if l == nil {
		return nil
	}
	return l.Opens
}

func (l *ListLocationsReportsResponseLocationsItem) GetProxyExcludedOpens() *int {
	if l == nil {
		return nil
	}
	return l.ProxyExcludedOpens
}

func (l *ListLocationsReportsResponseLocationsItem) GetRegion() *string {
	if l == nil {
		return nil
	}
	return l.Region
}

func (l *ListLocationsReportsResponseLocationsItem) GetRegionName() *string {
	if l == nil {
		return nil
	}
	return l.RegionName
}

func (l *ListLocationsReportsResponseLocationsItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListLocationsReportsResponseLocationsItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetCountryCode sets the CountryCode field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListLocationsReportsResponseLocationsItem) SetCountryCode(countryCode *string) {
	l.CountryCode = countryCode
	l.require(listLocationsReportsResponseLocationsItemFieldCountryCode)
}

// SetOpens sets the Opens field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListLocationsReportsResponseLocationsItem) SetOpens(opens *int) {
	l.Opens = opens
	l.require(listLocationsReportsResponseLocationsItemFieldOpens)
}

// SetProxyExcludedOpens sets the ProxyExcludedOpens field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListLocationsReportsResponseLocationsItem) SetProxyExcludedOpens(proxyExcludedOpens *int) {
	l.ProxyExcludedOpens = proxyExcludedOpens
	l.require(listLocationsReportsResponseLocationsItemFieldProxyExcludedOpens)
}

// SetRegion sets the Region field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListLocationsReportsResponseLocationsItem) SetRegion(region *string) {
	l.Region = region
	l.require(listLocationsReportsResponseLocationsItemFieldRegion)
}

// SetRegionName sets the RegionName field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListLocationsReportsResponseLocationsItem) SetRegionName(regionName *string) {
	l.RegionName = regionName
	l.require(listLocationsReportsResponseLocationsItemFieldRegionName)
}

func (l *ListLocationsReportsResponseLocationsItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListLocationsReportsResponseLocationsItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListLocationsReportsResponseLocationsItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListLocationsReportsResponseLocationsItem) MarshalJSON() ([]byte, error) {
	type embed ListLocationsReportsResponseLocationsItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListLocationsReportsResponseLocationsItem) String() string {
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

type ListOpenDetailsReportsRequestSortDir string

const (
	ListOpenDetailsReportsRequestSortDirAsc  ListOpenDetailsReportsRequestSortDir = "ASC"
	ListOpenDetailsReportsRequestSortDirDesc ListOpenDetailsReportsRequestSortDir = "DESC"
)

func NewListOpenDetailsReportsRequestSortDirFromString(s string) (ListOpenDetailsReportsRequestSortDir, error) {
	switch s {
	case "ASC":
		return ListOpenDetailsReportsRequestSortDirAsc, nil
	case "DESC":
		return ListOpenDetailsReportsRequestSortDirDesc, nil
	}
	var t ListOpenDetailsReportsRequestSortDir
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListOpenDetailsReportsRequestSortDir) Ptr() *ListOpenDetailsReportsRequestSortDir {
	return &l
}

type ListOpenDetailsReportsRequestSortField string

const (
	ListOpenDetailsReportsRequestSortFieldOpensCount ListOpenDetailsReportsRequestSortField = "opens_count"
)

func NewListOpenDetailsReportsRequestSortFieldFromString(s string) (ListOpenDetailsReportsRequestSortField, error) {
	switch s {
	case "opens_count":
		return ListOpenDetailsReportsRequestSortFieldOpensCount, nil
	}
	var t ListOpenDetailsReportsRequestSortField
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListOpenDetailsReportsRequestSortField) Ptr() *ListOpenDetailsReportsRequestSortField {
	return &l
}

var (
	listOpenDetailsReportsResponseFieldLinks                   = big.NewInt(1 << 0)
	listOpenDetailsReportsResponseFieldCampaignID              = big.NewInt(1 << 1)
	listOpenDetailsReportsResponseFieldMembers                 = big.NewInt(1 << 2)
	listOpenDetailsReportsResponseFieldTotalItems              = big.NewInt(1 << 3)
	listOpenDetailsReportsResponseFieldTotalOpens              = big.NewInt(1 << 4)
	listOpenDetailsReportsResponseFieldTotalProxyExcludedOpens = big.NewInt(1 << 5)
)

// A detailed report of any campaign emails that were opened by a list member.
type ListOpenDetailsReportsResponse struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*ListOpenDetailsReportsResponseLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// The campaign id.
	CampaignID *string `json:"campaign_id,omitempty" url:"campaign_id,omitempty"`
	// An array of objects, each representing a list member who opened a campaign email. Each members object will contain information about the number of total opens by a single member, as well as timestamps for each open event.
	Members []*OpenActivity `json:"members,omitempty" url:"members,omitempty"`
	// The total number of items matching the query regardless of pagination.
	TotalItems *int `json:"total_items,omitempty" url:"total_items,omitempty"`
	// The total number of opens matching the query regardless of pagination.
	TotalOpens *int `json:"total_opens,omitempty" url:"total_opens,omitempty"`
	// The total number of opens excluding opens from email clients that use proxies regardless of pagination.
	TotalProxyExcludedOpens *int `json:"total_proxy_excluded_opens,omitempty" url:"total_proxy_excluded_opens,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListOpenDetailsReportsResponse) GetLinks() []*ListOpenDetailsReportsResponseLinksItem {
	if l == nil {
		return nil
	}
	return l.Links
}

func (l *ListOpenDetailsReportsResponse) GetCampaignID() *string {
	if l == nil {
		return nil
	}
	return l.CampaignID
}

func (l *ListOpenDetailsReportsResponse) GetMembers() []*OpenActivity {
	if l == nil {
		return nil
	}
	return l.Members
}

func (l *ListOpenDetailsReportsResponse) GetTotalItems() *int {
	if l == nil {
		return nil
	}
	return l.TotalItems
}

func (l *ListOpenDetailsReportsResponse) GetTotalOpens() *int {
	if l == nil {
		return nil
	}
	return l.TotalOpens
}

func (l *ListOpenDetailsReportsResponse) GetTotalProxyExcludedOpens() *int {
	if l == nil {
		return nil
	}
	return l.TotalProxyExcludedOpens
}

func (l *ListOpenDetailsReportsResponse) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListOpenDetailsReportsResponse) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListOpenDetailsReportsResponse) SetLinks(links []*ListOpenDetailsReportsResponseLinksItem) {
	l.Links = links
	l.require(listOpenDetailsReportsResponseFieldLinks)
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListOpenDetailsReportsResponse) SetCampaignID(campaignID *string) {
	l.CampaignID = campaignID
	l.require(listOpenDetailsReportsResponseFieldCampaignID)
}

// SetMembers sets the Members field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListOpenDetailsReportsResponse) SetMembers(members []*OpenActivity) {
	l.Members = members
	l.require(listOpenDetailsReportsResponseFieldMembers)
}

// SetTotalItems sets the TotalItems field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListOpenDetailsReportsResponse) SetTotalItems(totalItems *int) {
	l.TotalItems = totalItems
	l.require(listOpenDetailsReportsResponseFieldTotalItems)
}

// SetTotalOpens sets the TotalOpens field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListOpenDetailsReportsResponse) SetTotalOpens(totalOpens *int) {
	l.TotalOpens = totalOpens
	l.require(listOpenDetailsReportsResponseFieldTotalOpens)
}

// SetTotalProxyExcludedOpens sets the TotalProxyExcludedOpens field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListOpenDetailsReportsResponse) SetTotalProxyExcludedOpens(totalProxyExcludedOpens *int) {
	l.TotalProxyExcludedOpens = totalProxyExcludedOpens
	l.require(listOpenDetailsReportsResponseFieldTotalProxyExcludedOpens)
}

func (l *ListOpenDetailsReportsResponse) UnmarshalJSON(data []byte) error {
	type unmarshaler ListOpenDetailsReportsResponse
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListOpenDetailsReportsResponse(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListOpenDetailsReportsResponse) MarshalJSON() ([]byte, error) {
	type embed ListOpenDetailsReportsResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListOpenDetailsReportsResponse) String() string {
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
	listOpenDetailsReportsResponseLinksItemFieldHref         = big.NewInt(1 << 0)
	listOpenDetailsReportsResponseLinksItemFieldMethod       = big.NewInt(1 << 1)
	listOpenDetailsReportsResponseLinksItemFieldRel          = big.NewInt(1 << 2)
	listOpenDetailsReportsResponseLinksItemFieldSchema       = big.NewInt(1 << 3)
	listOpenDetailsReportsResponseLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type ListOpenDetailsReportsResponseLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *ListOpenDetailsReportsResponseLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (l *ListOpenDetailsReportsResponseLinksItem) GetHref() *string {
	if l == nil {
		return nil
	}
	return l.Href
}

func (l *ListOpenDetailsReportsResponseLinksItem) GetMethod() *ListOpenDetailsReportsResponseLinksItemMethod {
	if l == nil {
		return nil
	}
	return l.Method
}

func (l *ListOpenDetailsReportsResponseLinksItem) GetRel() *string {
	if l == nil {
		return nil
	}
	return l.Rel
}

func (l *ListOpenDetailsReportsResponseLinksItem) GetSchema() *string {
	if l == nil {
		return nil
	}
	return l.Schema
}

func (l *ListOpenDetailsReportsResponseLinksItem) GetTargetSchema() *string {
	if l == nil {
		return nil
	}
	return l.TargetSchema
}

func (l *ListOpenDetailsReportsResponseLinksItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListOpenDetailsReportsResponseLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListOpenDetailsReportsResponseLinksItem) SetHref(href *string) {
	l.Href = href
	l.require(listOpenDetailsReportsResponseLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListOpenDetailsReportsResponseLinksItem) SetMethod(method *ListOpenDetailsReportsResponseLinksItemMethod) {
	l.Method = method
	l.require(listOpenDetailsReportsResponseLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListOpenDetailsReportsResponseLinksItem) SetRel(rel *string) {
	l.Rel = rel
	l.require(listOpenDetailsReportsResponseLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListOpenDetailsReportsResponseLinksItem) SetSchema(schema *string) {
	l.Schema = schema
	l.require(listOpenDetailsReportsResponseLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListOpenDetailsReportsResponseLinksItem) SetTargetSchema(targetSchema *string) {
	l.TargetSchema = targetSchema
	l.require(listOpenDetailsReportsResponseLinksItemFieldTargetSchema)
}

func (l *ListOpenDetailsReportsResponseLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListOpenDetailsReportsResponseLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListOpenDetailsReportsResponseLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListOpenDetailsReportsResponseLinksItem) MarshalJSON() ([]byte, error) {
	type embed ListOpenDetailsReportsResponseLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListOpenDetailsReportsResponseLinksItem) String() string {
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
type ListOpenDetailsReportsResponseLinksItemMethod string

const (
	ListOpenDetailsReportsResponseLinksItemMethodGet     ListOpenDetailsReportsResponseLinksItemMethod = "GET"
	ListOpenDetailsReportsResponseLinksItemMethodPost    ListOpenDetailsReportsResponseLinksItemMethod = "POST"
	ListOpenDetailsReportsResponseLinksItemMethodPut     ListOpenDetailsReportsResponseLinksItemMethod = "PUT"
	ListOpenDetailsReportsResponseLinksItemMethodPatch   ListOpenDetailsReportsResponseLinksItemMethod = "PATCH"
	ListOpenDetailsReportsResponseLinksItemMethodDelete  ListOpenDetailsReportsResponseLinksItemMethod = "DELETE"
	ListOpenDetailsReportsResponseLinksItemMethodOptions ListOpenDetailsReportsResponseLinksItemMethod = "OPTIONS"
	ListOpenDetailsReportsResponseLinksItemMethodHead    ListOpenDetailsReportsResponseLinksItemMethod = "HEAD"
)

func NewListOpenDetailsReportsResponseLinksItemMethodFromString(s string) (ListOpenDetailsReportsResponseLinksItemMethod, error) {
	switch s {
	case "GET":
		return ListOpenDetailsReportsResponseLinksItemMethodGet, nil
	case "POST":
		return ListOpenDetailsReportsResponseLinksItemMethodPost, nil
	case "PUT":
		return ListOpenDetailsReportsResponseLinksItemMethodPut, nil
	case "PATCH":
		return ListOpenDetailsReportsResponseLinksItemMethodPatch, nil
	case "DELETE":
		return ListOpenDetailsReportsResponseLinksItemMethodDelete, nil
	case "OPTIONS":
		return ListOpenDetailsReportsResponseLinksItemMethodOptions, nil
	case "HEAD":
		return ListOpenDetailsReportsResponseLinksItemMethodHead, nil
	}
	var t ListOpenDetailsReportsResponseLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListOpenDetailsReportsResponseLinksItemMethod) Ptr() *ListOpenDetailsReportsResponseLinksItemMethod {
	return &l
}

type ListReportsRequestType string

const (
	ListReportsRequestTypeRegular   ListReportsRequestType = "regular"
	ListReportsRequestTypePlaintext ListReportsRequestType = "plaintext"
	ListReportsRequestTypeAbsplit   ListReportsRequestType = "absplit"
	ListReportsRequestTypeRss       ListReportsRequestType = "rss"
	ListReportsRequestTypeVariate   ListReportsRequestType = "variate"
)

func NewListReportsRequestTypeFromString(s string) (ListReportsRequestType, error) {
	switch s {
	case "regular":
		return ListReportsRequestTypeRegular, nil
	case "plaintext":
		return ListReportsRequestTypePlaintext, nil
	case "absplit":
		return ListReportsRequestTypeAbsplit, nil
	case "rss":
		return ListReportsRequestTypeRss, nil
	case "variate":
		return ListReportsRequestTypeVariate, nil
	}
	var t ListReportsRequestType
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListReportsRequestType) Ptr() *ListReportsRequestType {
	return &l
}

var (
	listReportsResponseFieldLinks      = big.NewInt(1 << 0)
	listReportsResponseFieldReports    = big.NewInt(1 << 1)
	listReportsResponseFieldTotalItems = big.NewInt(1 << 2)
)

// A list of reports containing campaigns marked as Sent.
type ListReportsResponse struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*ListReportsResponseLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// An array of objects, each representing a report resource.
	Reports []*CampaignReport `json:"reports,omitempty" url:"reports,omitempty"`
	// The total number of items matching the query regardless of pagination.
	TotalItems *int `json:"total_items,omitempty" url:"total_items,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListReportsResponse) GetLinks() []*ListReportsResponseLinksItem {
	if l == nil {
		return nil
	}
	return l.Links
}

func (l *ListReportsResponse) GetReports() []*CampaignReport {
	if l == nil {
		return nil
	}
	return l.Reports
}

func (l *ListReportsResponse) GetTotalItems() *int {
	if l == nil {
		return nil
	}
	return l.TotalItems
}

func (l *ListReportsResponse) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListReportsResponse) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListReportsResponse) SetLinks(links []*ListReportsResponseLinksItem) {
	l.Links = links
	l.require(listReportsResponseFieldLinks)
}

// SetReports sets the Reports field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListReportsResponse) SetReports(reports []*CampaignReport) {
	l.Reports = reports
	l.require(listReportsResponseFieldReports)
}

// SetTotalItems sets the TotalItems field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListReportsResponse) SetTotalItems(totalItems *int) {
	l.TotalItems = totalItems
	l.require(listReportsResponseFieldTotalItems)
}

func (l *ListReportsResponse) UnmarshalJSON(data []byte) error {
	type unmarshaler ListReportsResponse
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListReportsResponse(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListReportsResponse) MarshalJSON() ([]byte, error) {
	type embed ListReportsResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListReportsResponse) String() string {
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
	listReportsResponseLinksItemFieldHref         = big.NewInt(1 << 0)
	listReportsResponseLinksItemFieldMethod       = big.NewInt(1 << 1)
	listReportsResponseLinksItemFieldRel          = big.NewInt(1 << 2)
	listReportsResponseLinksItemFieldSchema       = big.NewInt(1 << 3)
	listReportsResponseLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type ListReportsResponseLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *ListReportsResponseLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (l *ListReportsResponseLinksItem) GetHref() *string {
	if l == nil {
		return nil
	}
	return l.Href
}

func (l *ListReportsResponseLinksItem) GetMethod() *ListReportsResponseLinksItemMethod {
	if l == nil {
		return nil
	}
	return l.Method
}

func (l *ListReportsResponseLinksItem) GetRel() *string {
	if l == nil {
		return nil
	}
	return l.Rel
}

func (l *ListReportsResponseLinksItem) GetSchema() *string {
	if l == nil {
		return nil
	}
	return l.Schema
}

func (l *ListReportsResponseLinksItem) GetTargetSchema() *string {
	if l == nil {
		return nil
	}
	return l.TargetSchema
}

func (l *ListReportsResponseLinksItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListReportsResponseLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListReportsResponseLinksItem) SetHref(href *string) {
	l.Href = href
	l.require(listReportsResponseLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListReportsResponseLinksItem) SetMethod(method *ListReportsResponseLinksItemMethod) {
	l.Method = method
	l.require(listReportsResponseLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListReportsResponseLinksItem) SetRel(rel *string) {
	l.Rel = rel
	l.require(listReportsResponseLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListReportsResponseLinksItem) SetSchema(schema *string) {
	l.Schema = schema
	l.require(listReportsResponseLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListReportsResponseLinksItem) SetTargetSchema(targetSchema *string) {
	l.TargetSchema = targetSchema
	l.require(listReportsResponseLinksItemFieldTargetSchema)
}

func (l *ListReportsResponseLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListReportsResponseLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListReportsResponseLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListReportsResponseLinksItem) MarshalJSON() ([]byte, error) {
	type embed ListReportsResponseLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListReportsResponseLinksItem) String() string {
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
type ListReportsResponseLinksItemMethod string

const (
	ListReportsResponseLinksItemMethodGet     ListReportsResponseLinksItemMethod = "GET"
	ListReportsResponseLinksItemMethodPost    ListReportsResponseLinksItemMethod = "POST"
	ListReportsResponseLinksItemMethodPut     ListReportsResponseLinksItemMethod = "PUT"
	ListReportsResponseLinksItemMethodPatch   ListReportsResponseLinksItemMethod = "PATCH"
	ListReportsResponseLinksItemMethodDelete  ListReportsResponseLinksItemMethod = "DELETE"
	ListReportsResponseLinksItemMethodOptions ListReportsResponseLinksItemMethod = "OPTIONS"
	ListReportsResponseLinksItemMethodHead    ListReportsResponseLinksItemMethod = "HEAD"
)

func NewListReportsResponseLinksItemMethodFromString(s string) (ListReportsResponseLinksItemMethod, error) {
	switch s {
	case "GET":
		return ListReportsResponseLinksItemMethodGet, nil
	case "POST":
		return ListReportsResponseLinksItemMethodPost, nil
	case "PUT":
		return ListReportsResponseLinksItemMethodPut, nil
	case "PATCH":
		return ListReportsResponseLinksItemMethodPatch, nil
	case "DELETE":
		return ListReportsResponseLinksItemMethodDelete, nil
	case "OPTIONS":
		return ListReportsResponseLinksItemMethodOptions, nil
	case "HEAD":
		return ListReportsResponseLinksItemMethodHead, nil
	}
	var t ListReportsResponseLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListReportsResponseLinksItemMethod) Ptr() *ListReportsResponseLinksItemMethod {
	return &l
}

var (
	listSentToReportsResponseFieldLinks      = big.NewInt(1 << 0)
	listSentToReportsResponseFieldCampaignID = big.NewInt(1 << 1)
	listSentToReportsResponseFieldSentTo     = big.NewInt(1 << 2)
	listSentToReportsResponseFieldTotalItems = big.NewInt(1 << 3)
)

// A list of subscribers who were sent a specific campaign.
type ListSentToReportsResponse struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*ListSentToReportsResponseLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// The campaign id.
	CampaignID *string `json:"campaign_id,omitempty" url:"campaign_id,omitempty"`
	// An array of objects, each representing a campaign recipient.
	SentTo []*SentTo `json:"sent_to,omitempty" url:"sent_to,omitempty"`
	// The total number of items matching the query regardless of pagination.
	TotalItems *int `json:"total_items,omitempty" url:"total_items,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListSentToReportsResponse) GetLinks() []*ListSentToReportsResponseLinksItem {
	if l == nil {
		return nil
	}
	return l.Links
}

func (l *ListSentToReportsResponse) GetCampaignID() *string {
	if l == nil {
		return nil
	}
	return l.CampaignID
}

func (l *ListSentToReportsResponse) GetSentTo() []*SentTo {
	if l == nil {
		return nil
	}
	return l.SentTo
}

func (l *ListSentToReportsResponse) GetTotalItems() *int {
	if l == nil {
		return nil
	}
	return l.TotalItems
}

func (l *ListSentToReportsResponse) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListSentToReportsResponse) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListSentToReportsResponse) SetLinks(links []*ListSentToReportsResponseLinksItem) {
	l.Links = links
	l.require(listSentToReportsResponseFieldLinks)
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListSentToReportsResponse) SetCampaignID(campaignID *string) {
	l.CampaignID = campaignID
	l.require(listSentToReportsResponseFieldCampaignID)
}

// SetSentTo sets the SentTo field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListSentToReportsResponse) SetSentTo(sentTo []*SentTo) {
	l.SentTo = sentTo
	l.require(listSentToReportsResponseFieldSentTo)
}

// SetTotalItems sets the TotalItems field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListSentToReportsResponse) SetTotalItems(totalItems *int) {
	l.TotalItems = totalItems
	l.require(listSentToReportsResponseFieldTotalItems)
}

func (l *ListSentToReportsResponse) UnmarshalJSON(data []byte) error {
	type unmarshaler ListSentToReportsResponse
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListSentToReportsResponse(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListSentToReportsResponse) MarshalJSON() ([]byte, error) {
	type embed ListSentToReportsResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListSentToReportsResponse) String() string {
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
	listSentToReportsResponseLinksItemFieldHref         = big.NewInt(1 << 0)
	listSentToReportsResponseLinksItemFieldMethod       = big.NewInt(1 << 1)
	listSentToReportsResponseLinksItemFieldRel          = big.NewInt(1 << 2)
	listSentToReportsResponseLinksItemFieldSchema       = big.NewInt(1 << 3)
	listSentToReportsResponseLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type ListSentToReportsResponseLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *ListSentToReportsResponseLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (l *ListSentToReportsResponseLinksItem) GetHref() *string {
	if l == nil {
		return nil
	}
	return l.Href
}

func (l *ListSentToReportsResponseLinksItem) GetMethod() *ListSentToReportsResponseLinksItemMethod {
	if l == nil {
		return nil
	}
	return l.Method
}

func (l *ListSentToReportsResponseLinksItem) GetRel() *string {
	if l == nil {
		return nil
	}
	return l.Rel
}

func (l *ListSentToReportsResponseLinksItem) GetSchema() *string {
	if l == nil {
		return nil
	}
	return l.Schema
}

func (l *ListSentToReportsResponseLinksItem) GetTargetSchema() *string {
	if l == nil {
		return nil
	}
	return l.TargetSchema
}

func (l *ListSentToReportsResponseLinksItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListSentToReportsResponseLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListSentToReportsResponseLinksItem) SetHref(href *string) {
	l.Href = href
	l.require(listSentToReportsResponseLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListSentToReportsResponseLinksItem) SetMethod(method *ListSentToReportsResponseLinksItemMethod) {
	l.Method = method
	l.require(listSentToReportsResponseLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListSentToReportsResponseLinksItem) SetRel(rel *string) {
	l.Rel = rel
	l.require(listSentToReportsResponseLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListSentToReportsResponseLinksItem) SetSchema(schema *string) {
	l.Schema = schema
	l.require(listSentToReportsResponseLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListSentToReportsResponseLinksItem) SetTargetSchema(targetSchema *string) {
	l.TargetSchema = targetSchema
	l.require(listSentToReportsResponseLinksItemFieldTargetSchema)
}

func (l *ListSentToReportsResponseLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListSentToReportsResponseLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListSentToReportsResponseLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListSentToReportsResponseLinksItem) MarshalJSON() ([]byte, error) {
	type embed ListSentToReportsResponseLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListSentToReportsResponseLinksItem) String() string {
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
type ListSentToReportsResponseLinksItemMethod string

const (
	ListSentToReportsResponseLinksItemMethodGet     ListSentToReportsResponseLinksItemMethod = "GET"
	ListSentToReportsResponseLinksItemMethodPost    ListSentToReportsResponseLinksItemMethod = "POST"
	ListSentToReportsResponseLinksItemMethodPut     ListSentToReportsResponseLinksItemMethod = "PUT"
	ListSentToReportsResponseLinksItemMethodPatch   ListSentToReportsResponseLinksItemMethod = "PATCH"
	ListSentToReportsResponseLinksItemMethodDelete  ListSentToReportsResponseLinksItemMethod = "DELETE"
	ListSentToReportsResponseLinksItemMethodOptions ListSentToReportsResponseLinksItemMethod = "OPTIONS"
	ListSentToReportsResponseLinksItemMethodHead    ListSentToReportsResponseLinksItemMethod = "HEAD"
)

func NewListSentToReportsResponseLinksItemMethodFromString(s string) (ListSentToReportsResponseLinksItemMethod, error) {
	switch s {
	case "GET":
		return ListSentToReportsResponseLinksItemMethodGet, nil
	case "POST":
		return ListSentToReportsResponseLinksItemMethodPost, nil
	case "PUT":
		return ListSentToReportsResponseLinksItemMethodPut, nil
	case "PATCH":
		return ListSentToReportsResponseLinksItemMethodPatch, nil
	case "DELETE":
		return ListSentToReportsResponseLinksItemMethodDelete, nil
	case "OPTIONS":
		return ListSentToReportsResponseLinksItemMethodOptions, nil
	case "HEAD":
		return ListSentToReportsResponseLinksItemMethodHead, nil
	}
	var t ListSentToReportsResponseLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListSentToReportsResponseLinksItemMethod) Ptr() *ListSentToReportsResponseLinksItemMethod {
	return &l
}

var (
	listSubReportsReportsResponseFieldLinks      = big.NewInt(1 << 0)
	listSubReportsReportsResponseFieldCampaignID = big.NewInt(1 << 1)
	listSubReportsReportsResponseFieldReports    = big.NewInt(1 << 2)
	listSubReportsReportsResponseFieldTotalItems = big.NewInt(1 << 3)
)

// A list of reports containing child campaigns for a specific campaign.
type ListSubReportsReportsResponse struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*ListSubReportsReportsResponseLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// Unique identifier of the parent campaign
	CampaignID *string `json:"campaign_id,omitempty" url:"campaign_id,omitempty"`
	// An array of objects, each representing a report resource.
	Reports []*CampaignReport `json:"reports,omitempty" url:"reports,omitempty"`
	// The total number of items matching the query regardless of pagination.
	TotalItems *int `json:"total_items,omitempty" url:"total_items,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListSubReportsReportsResponse) GetLinks() []*ListSubReportsReportsResponseLinksItem {
	if l == nil {
		return nil
	}
	return l.Links
}

func (l *ListSubReportsReportsResponse) GetCampaignID() *string {
	if l == nil {
		return nil
	}
	return l.CampaignID
}

func (l *ListSubReportsReportsResponse) GetReports() []*CampaignReport {
	if l == nil {
		return nil
	}
	return l.Reports
}

func (l *ListSubReportsReportsResponse) GetTotalItems() *int {
	if l == nil {
		return nil
	}
	return l.TotalItems
}

func (l *ListSubReportsReportsResponse) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListSubReportsReportsResponse) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListSubReportsReportsResponse) SetLinks(links []*ListSubReportsReportsResponseLinksItem) {
	l.Links = links
	l.require(listSubReportsReportsResponseFieldLinks)
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListSubReportsReportsResponse) SetCampaignID(campaignID *string) {
	l.CampaignID = campaignID
	l.require(listSubReportsReportsResponseFieldCampaignID)
}

// SetReports sets the Reports field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListSubReportsReportsResponse) SetReports(reports []*CampaignReport) {
	l.Reports = reports
	l.require(listSubReportsReportsResponseFieldReports)
}

// SetTotalItems sets the TotalItems field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListSubReportsReportsResponse) SetTotalItems(totalItems *int) {
	l.TotalItems = totalItems
	l.require(listSubReportsReportsResponseFieldTotalItems)
}

func (l *ListSubReportsReportsResponse) UnmarshalJSON(data []byte) error {
	type unmarshaler ListSubReportsReportsResponse
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListSubReportsReportsResponse(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListSubReportsReportsResponse) MarshalJSON() ([]byte, error) {
	type embed ListSubReportsReportsResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListSubReportsReportsResponse) String() string {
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
	listSubReportsReportsResponseLinksItemFieldHref         = big.NewInt(1 << 0)
	listSubReportsReportsResponseLinksItemFieldMethod       = big.NewInt(1 << 1)
	listSubReportsReportsResponseLinksItemFieldRel          = big.NewInt(1 << 2)
	listSubReportsReportsResponseLinksItemFieldSchema       = big.NewInt(1 << 3)
	listSubReportsReportsResponseLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type ListSubReportsReportsResponseLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *ListSubReportsReportsResponseLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (l *ListSubReportsReportsResponseLinksItem) GetHref() *string {
	if l == nil {
		return nil
	}
	return l.Href
}

func (l *ListSubReportsReportsResponseLinksItem) GetMethod() *ListSubReportsReportsResponseLinksItemMethod {
	if l == nil {
		return nil
	}
	return l.Method
}

func (l *ListSubReportsReportsResponseLinksItem) GetRel() *string {
	if l == nil {
		return nil
	}
	return l.Rel
}

func (l *ListSubReportsReportsResponseLinksItem) GetSchema() *string {
	if l == nil {
		return nil
	}
	return l.Schema
}

func (l *ListSubReportsReportsResponseLinksItem) GetTargetSchema() *string {
	if l == nil {
		return nil
	}
	return l.TargetSchema
}

func (l *ListSubReportsReportsResponseLinksItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListSubReportsReportsResponseLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListSubReportsReportsResponseLinksItem) SetHref(href *string) {
	l.Href = href
	l.require(listSubReportsReportsResponseLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListSubReportsReportsResponseLinksItem) SetMethod(method *ListSubReportsReportsResponseLinksItemMethod) {
	l.Method = method
	l.require(listSubReportsReportsResponseLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListSubReportsReportsResponseLinksItem) SetRel(rel *string) {
	l.Rel = rel
	l.require(listSubReportsReportsResponseLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListSubReportsReportsResponseLinksItem) SetSchema(schema *string) {
	l.Schema = schema
	l.require(listSubReportsReportsResponseLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListSubReportsReportsResponseLinksItem) SetTargetSchema(targetSchema *string) {
	l.TargetSchema = targetSchema
	l.require(listSubReportsReportsResponseLinksItemFieldTargetSchema)
}

func (l *ListSubReportsReportsResponseLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListSubReportsReportsResponseLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListSubReportsReportsResponseLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListSubReportsReportsResponseLinksItem) MarshalJSON() ([]byte, error) {
	type embed ListSubReportsReportsResponseLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListSubReportsReportsResponseLinksItem) String() string {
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
type ListSubReportsReportsResponseLinksItemMethod string

const (
	ListSubReportsReportsResponseLinksItemMethodGet     ListSubReportsReportsResponseLinksItemMethod = "GET"
	ListSubReportsReportsResponseLinksItemMethodPost    ListSubReportsReportsResponseLinksItemMethod = "POST"
	ListSubReportsReportsResponseLinksItemMethodPut     ListSubReportsReportsResponseLinksItemMethod = "PUT"
	ListSubReportsReportsResponseLinksItemMethodPatch   ListSubReportsReportsResponseLinksItemMethod = "PATCH"
	ListSubReportsReportsResponseLinksItemMethodDelete  ListSubReportsReportsResponseLinksItemMethod = "DELETE"
	ListSubReportsReportsResponseLinksItemMethodOptions ListSubReportsReportsResponseLinksItemMethod = "OPTIONS"
	ListSubReportsReportsResponseLinksItemMethodHead    ListSubReportsReportsResponseLinksItemMethod = "HEAD"
)

func NewListSubReportsReportsResponseLinksItemMethodFromString(s string) (ListSubReportsReportsResponseLinksItemMethod, error) {
	switch s {
	case "GET":
		return ListSubReportsReportsResponseLinksItemMethodGet, nil
	case "POST":
		return ListSubReportsReportsResponseLinksItemMethodPost, nil
	case "PUT":
		return ListSubReportsReportsResponseLinksItemMethodPut, nil
	case "PATCH":
		return ListSubReportsReportsResponseLinksItemMethodPatch, nil
	case "DELETE":
		return ListSubReportsReportsResponseLinksItemMethodDelete, nil
	case "OPTIONS":
		return ListSubReportsReportsResponseLinksItemMethodOptions, nil
	case "HEAD":
		return ListSubReportsReportsResponseLinksItemMethodHead, nil
	}
	var t ListSubReportsReportsResponseLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListSubReportsReportsResponseLinksItemMethod) Ptr() *ListSubReportsReportsResponseLinksItemMethod {
	return &l
}

var (
	listUnsubscribedReportsResponseFieldLinks        = big.NewInt(1 << 0)
	listUnsubscribedReportsResponseFieldCampaignID   = big.NewInt(1 << 1)
	listUnsubscribedReportsResponseFieldTotalItems   = big.NewInt(1 << 2)
	listUnsubscribedReportsResponseFieldUnsubscribes = big.NewInt(1 << 3)
)

// A list of members who have unsubscribed from a specific campaign.
type ListUnsubscribedReportsResponse struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*ListUnsubscribedReportsResponseLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// The campaign id.
	CampaignID *string `json:"campaign_id,omitempty" url:"campaign_id,omitempty"`
	// The total number of items matching the query regardless of pagination.
	TotalItems *int `json:"total_items,omitempty" url:"total_items,omitempty"`
	// An array of objects, each representing a member who unsubscribed from a campaign.
	Unsubscribes []*Unsubscribes `json:"unsubscribes,omitempty" url:"unsubscribes,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListUnsubscribedReportsResponse) GetLinks() []*ListUnsubscribedReportsResponseLinksItem {
	if l == nil {
		return nil
	}
	return l.Links
}

func (l *ListUnsubscribedReportsResponse) GetCampaignID() *string {
	if l == nil {
		return nil
	}
	return l.CampaignID
}

func (l *ListUnsubscribedReportsResponse) GetTotalItems() *int {
	if l == nil {
		return nil
	}
	return l.TotalItems
}

func (l *ListUnsubscribedReportsResponse) GetUnsubscribes() []*Unsubscribes {
	if l == nil {
		return nil
	}
	return l.Unsubscribes
}

func (l *ListUnsubscribedReportsResponse) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListUnsubscribedReportsResponse) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListUnsubscribedReportsResponse) SetLinks(links []*ListUnsubscribedReportsResponseLinksItem) {
	l.Links = links
	l.require(listUnsubscribedReportsResponseFieldLinks)
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListUnsubscribedReportsResponse) SetCampaignID(campaignID *string) {
	l.CampaignID = campaignID
	l.require(listUnsubscribedReportsResponseFieldCampaignID)
}

// SetTotalItems sets the TotalItems field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListUnsubscribedReportsResponse) SetTotalItems(totalItems *int) {
	l.TotalItems = totalItems
	l.require(listUnsubscribedReportsResponseFieldTotalItems)
}

// SetUnsubscribes sets the Unsubscribes field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListUnsubscribedReportsResponse) SetUnsubscribes(unsubscribes []*Unsubscribes) {
	l.Unsubscribes = unsubscribes
	l.require(listUnsubscribedReportsResponseFieldUnsubscribes)
}

func (l *ListUnsubscribedReportsResponse) UnmarshalJSON(data []byte) error {
	type unmarshaler ListUnsubscribedReportsResponse
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListUnsubscribedReportsResponse(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListUnsubscribedReportsResponse) MarshalJSON() ([]byte, error) {
	type embed ListUnsubscribedReportsResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListUnsubscribedReportsResponse) String() string {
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
	listUnsubscribedReportsResponseLinksItemFieldHref         = big.NewInt(1 << 0)
	listUnsubscribedReportsResponseLinksItemFieldMethod       = big.NewInt(1 << 1)
	listUnsubscribedReportsResponseLinksItemFieldRel          = big.NewInt(1 << 2)
	listUnsubscribedReportsResponseLinksItemFieldSchema       = big.NewInt(1 << 3)
	listUnsubscribedReportsResponseLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type ListUnsubscribedReportsResponseLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *ListUnsubscribedReportsResponseLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (l *ListUnsubscribedReportsResponseLinksItem) GetHref() *string {
	if l == nil {
		return nil
	}
	return l.Href
}

func (l *ListUnsubscribedReportsResponseLinksItem) GetMethod() *ListUnsubscribedReportsResponseLinksItemMethod {
	if l == nil {
		return nil
	}
	return l.Method
}

func (l *ListUnsubscribedReportsResponseLinksItem) GetRel() *string {
	if l == nil {
		return nil
	}
	return l.Rel
}

func (l *ListUnsubscribedReportsResponseLinksItem) GetSchema() *string {
	if l == nil {
		return nil
	}
	return l.Schema
}

func (l *ListUnsubscribedReportsResponseLinksItem) GetTargetSchema() *string {
	if l == nil {
		return nil
	}
	return l.TargetSchema
}

func (l *ListUnsubscribedReportsResponseLinksItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListUnsubscribedReportsResponseLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListUnsubscribedReportsResponseLinksItem) SetHref(href *string) {
	l.Href = href
	l.require(listUnsubscribedReportsResponseLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListUnsubscribedReportsResponseLinksItem) SetMethod(method *ListUnsubscribedReportsResponseLinksItemMethod) {
	l.Method = method
	l.require(listUnsubscribedReportsResponseLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListUnsubscribedReportsResponseLinksItem) SetRel(rel *string) {
	l.Rel = rel
	l.require(listUnsubscribedReportsResponseLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListUnsubscribedReportsResponseLinksItem) SetSchema(schema *string) {
	l.Schema = schema
	l.require(listUnsubscribedReportsResponseLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListUnsubscribedReportsResponseLinksItem) SetTargetSchema(targetSchema *string) {
	l.TargetSchema = targetSchema
	l.require(listUnsubscribedReportsResponseLinksItemFieldTargetSchema)
}

func (l *ListUnsubscribedReportsResponseLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListUnsubscribedReportsResponseLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListUnsubscribedReportsResponseLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListUnsubscribedReportsResponseLinksItem) MarshalJSON() ([]byte, error) {
	type embed ListUnsubscribedReportsResponseLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListUnsubscribedReportsResponseLinksItem) String() string {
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
type ListUnsubscribedReportsResponseLinksItemMethod string

const (
	ListUnsubscribedReportsResponseLinksItemMethodGet     ListUnsubscribedReportsResponseLinksItemMethod = "GET"
	ListUnsubscribedReportsResponseLinksItemMethodPost    ListUnsubscribedReportsResponseLinksItemMethod = "POST"
	ListUnsubscribedReportsResponseLinksItemMethodPut     ListUnsubscribedReportsResponseLinksItemMethod = "PUT"
	ListUnsubscribedReportsResponseLinksItemMethodPatch   ListUnsubscribedReportsResponseLinksItemMethod = "PATCH"
	ListUnsubscribedReportsResponseLinksItemMethodDelete  ListUnsubscribedReportsResponseLinksItemMethod = "DELETE"
	ListUnsubscribedReportsResponseLinksItemMethodOptions ListUnsubscribedReportsResponseLinksItemMethod = "OPTIONS"
	ListUnsubscribedReportsResponseLinksItemMethodHead    ListUnsubscribedReportsResponseLinksItemMethod = "HEAD"
)

func NewListUnsubscribedReportsResponseLinksItemMethodFromString(s string) (ListUnsubscribedReportsResponseLinksItemMethod, error) {
	switch s {
	case "GET":
		return ListUnsubscribedReportsResponseLinksItemMethodGet, nil
	case "POST":
		return ListUnsubscribedReportsResponseLinksItemMethodPost, nil
	case "PUT":
		return ListUnsubscribedReportsResponseLinksItemMethodPut, nil
	case "PATCH":
		return ListUnsubscribedReportsResponseLinksItemMethodPatch, nil
	case "DELETE":
		return ListUnsubscribedReportsResponseLinksItemMethodDelete, nil
	case "OPTIONS":
		return ListUnsubscribedReportsResponseLinksItemMethodOptions, nil
	case "HEAD":
		return ListUnsubscribedReportsResponseLinksItemMethodHead, nil
	}
	var t ListUnsubscribedReportsResponseLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListUnsubscribedReportsResponseLinksItemMethod) Ptr() *ListUnsubscribedReportsResponseLinksItemMethod {
	return &l
}
