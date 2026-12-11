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
	getFacebookAdsRequestFieldOutreachID    = big.NewInt(1 << 0)
	getFacebookAdsRequestFieldFields        = big.NewInt(1 << 1)
	getFacebookAdsRequestFieldExcludeFields = big.NewInt(1 << 2)
)

type GetFacebookAdsRequest struct {
	// The outreach id.
	OutreachID string `json:"-" url:"-"`
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (g *GetFacebookAdsRequest) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetOutreachID sets the OutreachID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetFacebookAdsRequest) SetOutreachID(outreachID string) {
	g.OutreachID = outreachID
	g.require(getFacebookAdsRequestFieldOutreachID)
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetFacebookAdsRequest) SetFields(fields []*string) {
	g.Fields = fields
	g.require(getFacebookAdsRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetFacebookAdsRequest) SetExcludeFields(excludeFields []*string) {
	g.ExcludeFields = excludeFields
	g.require(getFacebookAdsRequestFieldExcludeFields)
}

var (
	listFacebookAdsRequestFieldFields        = big.NewInt(1 << 0)
	listFacebookAdsRequestFieldExcludeFields = big.NewInt(1 << 1)
	listFacebookAdsRequestFieldCount         = big.NewInt(1 << 2)
	listFacebookAdsRequestFieldOffset        = big.NewInt(1 << 3)
	listFacebookAdsRequestFieldSortField     = big.NewInt(1 << 4)
	listFacebookAdsRequestFieldSortDir       = big.NewInt(1 << 5)
)

type ListFacebookAdsRequest struct {
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`
	// The number of records to return. Default value is 10. Maximum value is 1000
	Count *int `json:"-" url:"count,omitempty"`
	// Used for [pagination](https://mailchimp.com/developer/marketing/docs/methods-parameters/#pagination), this is the number of records from a collection to skip. Default value is 0.
	Offset *int `json:"-" url:"offset,omitempty"`
	// Returns files sorted by the specified field.
	SortField *ListFacebookAdsRequestSortField `json:"-" url:"sort_field,omitempty"`
	// Determines the order direction for sorted results.
	SortDir *ListFacebookAdsRequestSortDir `json:"-" url:"sort_dir,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (l *ListFacebookAdsRequest) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFacebookAdsRequest) SetFields(fields []*string) {
	l.Fields = fields
	l.require(listFacebookAdsRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFacebookAdsRequest) SetExcludeFields(excludeFields []*string) {
	l.ExcludeFields = excludeFields
	l.require(listFacebookAdsRequestFieldExcludeFields)
}

// SetCount sets the Count field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFacebookAdsRequest) SetCount(count *int) {
	l.Count = count
	l.require(listFacebookAdsRequestFieldCount)
}

// SetOffset sets the Offset field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFacebookAdsRequest) SetOffset(offset *int) {
	l.Offset = offset
	l.require(listFacebookAdsRequestFieldOffset)
}

// SetSortField sets the SortField field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFacebookAdsRequest) SetSortField(sortField *ListFacebookAdsRequestSortField) {
	l.SortField = sortField
	l.require(listFacebookAdsRequestFieldSortField)
}

// SetSortDir sets the SortDir field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFacebookAdsRequest) SetSortDir(sortDir *ListFacebookAdsRequestSortDir) {
	l.SortDir = sortDir
	l.require(listFacebookAdsRequestFieldSortDir)
}

var (
	facebookAdFieldCanceledAt    = big.NewInt(1 << 0)
	facebookAdFieldCreateTime    = big.NewInt(1 << 1)
	facebookAdFieldHasSegment    = big.NewInt(1 << 2)
	facebookAdFieldID            = big.NewInt(1 << 3)
	facebookAdFieldName          = big.NewInt(1 << 4)
	facebookAdFieldPublishedTime = big.NewInt(1 << 5)
	facebookAdFieldRecipients    = big.NewInt(1 << 6)
	facebookAdFieldReportSummary = big.NewInt(1 << 7)
	facebookAdFieldShowReport    = big.NewInt(1 << 8)
	facebookAdFieldStartTime     = big.NewInt(1 << 9)
	facebookAdFieldStatus        = big.NewInt(1 << 10)
	facebookAdFieldType          = big.NewInt(1 << 11)
	facebookAdFieldUpdatedAt     = big.NewInt(1 << 12)
	facebookAdFieldWebID         = big.NewInt(1 << 13)
)

type FacebookAd struct {
	// The date and time the outreach was canceled in ISO 8601 format.
	CanceledAt *time.Time `json:"canceled_at,omitempty" url:"canceled_at,omitempty"`
	// The date and time the outreach was created in ISO 8601 format.
	CreateTime *time.Time `json:"create_time,omitempty" url:"create_time,omitempty"`
	// If this outreach targets a segment of your audience.
	HasSegment *bool `json:"has_segment,omitempty" url:"has_segment,omitempty"`
	// Unique ID of an Outreach.
	ID *string `json:"id,omitempty" url:"id,omitempty"`
	// Title or name of an Outreach.
	Name *string `json:"name,omitempty" url:"name,omitempty"`
	// The date and time the outreach was (or will be) published in ISO 8601 format.
	PublishedTime *time.Time `json:"published_time,omitempty" url:"published_time,omitempty"`
	// High level audience information for who the outreach targets.
	Recipients *FacebookAdRecipients `json:"recipients,omitempty" url:"recipients,omitempty"`
	// High level reporting stats for an outreach.
	ReportSummary *FacebookAdReportSummary `json:"report_summary,omitempty" url:"report_summary,omitempty"`
	// Outreach report availability. Note: This property is hotly debated in what it _should_ convey. See [MCP-1371](https://jira.mailchimp.com/browse/MCP-1371) for more context.
	ShowReport *bool `json:"show_report,omitempty" url:"show_report,omitempty"`
	// The date and time the outreach was started in ISO 8601 format.
	StartTime *time.Time `json:"start_time,omitempty" url:"start_time,omitempty"`
	// The status of this outreach.
	Status *FacebookAdStatus `json:"status,omitempty" url:"status,omitempty"`
	// The type of outreach this object is.
	Type *FacebookAdType `json:"type,omitempty" url:"type,omitempty"`
	// The date and time the outreach was last updated in ISO 8601 format.
	UpdatedAt *time.Time `json:"updated_at,omitempty" url:"updated_at,omitempty"`
	// The ID used in the Mailchimp web application. For example, for a `regular` outreach, you can view this campaign in your Mailchimp account at `https://{dc}.admin.mailchimp.com/campaigns/show/?id={web_id}`.
	WebID *int `json:"web_id,omitempty" url:"web_id,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (f *FacebookAd) GetCanceledAt() *time.Time {
	if f == nil {
		return nil
	}
	return f.CanceledAt
}

func (f *FacebookAd) GetCreateTime() *time.Time {
	if f == nil {
		return nil
	}
	return f.CreateTime
}

func (f *FacebookAd) GetHasSegment() *bool {
	if f == nil {
		return nil
	}
	return f.HasSegment
}

func (f *FacebookAd) GetID() *string {
	if f == nil {
		return nil
	}
	return f.ID
}

func (f *FacebookAd) GetName() *string {
	if f == nil {
		return nil
	}
	return f.Name
}

func (f *FacebookAd) GetPublishedTime() *time.Time {
	if f == nil {
		return nil
	}
	return f.PublishedTime
}

func (f *FacebookAd) GetRecipients() *FacebookAdRecipients {
	if f == nil {
		return nil
	}
	return f.Recipients
}

func (f *FacebookAd) GetReportSummary() *FacebookAdReportSummary {
	if f == nil {
		return nil
	}
	return f.ReportSummary
}

func (f *FacebookAd) GetShowReport() *bool {
	if f == nil {
		return nil
	}
	return f.ShowReport
}

func (f *FacebookAd) GetStartTime() *time.Time {
	if f == nil {
		return nil
	}
	return f.StartTime
}

func (f *FacebookAd) GetStatus() *FacebookAdStatus {
	if f == nil {
		return nil
	}
	return f.Status
}

func (f *FacebookAd) GetType() *FacebookAdType {
	if f == nil {
		return nil
	}
	return f.Type
}

func (f *FacebookAd) GetUpdatedAt() *time.Time {
	if f == nil {
		return nil
	}
	return f.UpdatedAt
}

func (f *FacebookAd) GetWebID() *int {
	if f == nil {
		return nil
	}
	return f.WebID
}

func (f *FacebookAd) GetExtraProperties() map[string]interface{} {
	if f == nil {
		return nil
	}
	return f.extraProperties
}

func (f *FacebookAd) require(field *big.Int) {
	next := new(big.Int)
	if f.explicitFields != nil {
		next.Set(f.explicitFields)
	}
	next.Or(next, field)
	f.explicitFields = next
}

// SetCanceledAt sets the CanceledAt field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAd) SetCanceledAt(canceledAt *time.Time) {
	f.CanceledAt = canceledAt
	f.require(facebookAdFieldCanceledAt)
}

// SetCreateTime sets the CreateTime field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAd) SetCreateTime(createTime *time.Time) {
	f.CreateTime = createTime
	f.require(facebookAdFieldCreateTime)
}

// SetHasSegment sets the HasSegment field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAd) SetHasSegment(hasSegment *bool) {
	f.HasSegment = hasSegment
	f.require(facebookAdFieldHasSegment)
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAd) SetID(id *string) {
	f.ID = id
	f.require(facebookAdFieldID)
}

// SetName sets the Name field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAd) SetName(name *string) {
	f.Name = name
	f.require(facebookAdFieldName)
}

// SetPublishedTime sets the PublishedTime field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAd) SetPublishedTime(publishedTime *time.Time) {
	f.PublishedTime = publishedTime
	f.require(facebookAdFieldPublishedTime)
}

// SetRecipients sets the Recipients field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAd) SetRecipients(recipients *FacebookAdRecipients) {
	f.Recipients = recipients
	f.require(facebookAdFieldRecipients)
}

// SetReportSummary sets the ReportSummary field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAd) SetReportSummary(reportSummary *FacebookAdReportSummary) {
	f.ReportSummary = reportSummary
	f.require(facebookAdFieldReportSummary)
}

// SetShowReport sets the ShowReport field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAd) SetShowReport(showReport *bool) {
	f.ShowReport = showReport
	f.require(facebookAdFieldShowReport)
}

// SetStartTime sets the StartTime field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAd) SetStartTime(startTime *time.Time) {
	f.StartTime = startTime
	f.require(facebookAdFieldStartTime)
}

// SetStatus sets the Status field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAd) SetStatus(status *FacebookAdStatus) {
	f.Status = status
	f.require(facebookAdFieldStatus)
}

// SetType sets the Type field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAd) SetType(type_ *FacebookAdType) {
	f.Type = type_
	f.require(facebookAdFieldType)
}

// SetUpdatedAt sets the UpdatedAt field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAd) SetUpdatedAt(updatedAt *time.Time) {
	f.UpdatedAt = updatedAt
	f.require(facebookAdFieldUpdatedAt)
}

// SetWebID sets the WebID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAd) SetWebID(webID *int) {
	f.WebID = webID
	f.require(facebookAdFieldWebID)
}

func (f *FacebookAd) UnmarshalJSON(data []byte) error {
	type embed FacebookAd
	var unmarshaler = struct {
		embed
		CanceledAt    *internal.DateTime `json:"canceled_at,omitempty"`
		CreateTime    *internal.DateTime `json:"create_time,omitempty"`
		PublishedTime *internal.DateTime `json:"published_time,omitempty"`
		StartTime     *internal.DateTime `json:"start_time,omitempty"`
		UpdatedAt     *internal.DateTime `json:"updated_at,omitempty"`
	}{
		embed: embed(*f),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*f = FacebookAd(unmarshaler.embed)
	f.CanceledAt = unmarshaler.CanceledAt.TimePtr()
	f.CreateTime = unmarshaler.CreateTime.TimePtr()
	f.PublishedTime = unmarshaler.PublishedTime.TimePtr()
	f.StartTime = unmarshaler.StartTime.TimePtr()
	f.UpdatedAt = unmarshaler.UpdatedAt.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *f)
	if err != nil {
		return err
	}
	f.extraProperties = extraProperties
	f.rawJSON = json.RawMessage(data)
	return nil
}

func (f *FacebookAd) MarshalJSON() ([]byte, error) {
	type embed FacebookAd
	var marshaler = struct {
		embed
		CanceledAt    *internal.DateTime `json:"canceled_at,omitempty"`
		CreateTime    *internal.DateTime `json:"create_time,omitempty"`
		PublishedTime *internal.DateTime `json:"published_time,omitempty"`
		StartTime     *internal.DateTime `json:"start_time,omitempty"`
		UpdatedAt     *internal.DateTime `json:"updated_at,omitempty"`
	}{
		embed:         embed(*f),
		CanceledAt:    internal.NewOptionalDateTime(f.CanceledAt),
		CreateTime:    internal.NewOptionalDateTime(f.CreateTime),
		PublishedTime: internal.NewOptionalDateTime(f.PublishedTime),
		StartTime:     internal.NewOptionalDateTime(f.StartTime),
		UpdatedAt:     internal.NewOptionalDateTime(f.UpdatedAt),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, f.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (f *FacebookAd) String() string {
	if f == nil {
		return "<nil>"
	}
	if len(f.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(f.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(f); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", f)
}

var (
	facebookAdReportSummaryFieldClickRate                = big.NewInt(1 << 0)
	facebookAdReportSummaryFieldClicks                   = big.NewInt(1 << 1)
	facebookAdReportSummaryFieldConversionRate           = big.NewInt(1 << 2)
	facebookAdReportSummaryFieldEcommerce                = big.NewInt(1 << 3)
	facebookAdReportSummaryFieldEngagements              = big.NewInt(1 << 4)
	facebookAdReportSummaryFieldImpressions              = big.NewInt(1 << 5)
	facebookAdReportSummaryFieldOpenRate                 = big.NewInt(1 << 6)
	facebookAdReportSummaryFieldOpens                    = big.NewInt(1 << 7)
	facebookAdReportSummaryFieldProxyExcludedOpenRate    = big.NewInt(1 << 8)
	facebookAdReportSummaryFieldProxyExcludedOpens       = big.NewInt(1 << 9)
	facebookAdReportSummaryFieldProxyExcludedUniqueOpens = big.NewInt(1 << 10)
	facebookAdReportSummaryFieldReach                    = big.NewInt(1 << 11)
	facebookAdReportSummaryFieldSubscriberClicks         = big.NewInt(1 << 12)
	facebookAdReportSummaryFieldSubscribes               = big.NewInt(1 << 13)
	facebookAdReportSummaryFieldTotalSent                = big.NewInt(1 << 14)
	facebookAdReportSummaryFieldUniqueOpens              = big.NewInt(1 << 15)
	facebookAdReportSummaryFieldUniqueVisits             = big.NewInt(1 << 16)
	facebookAdReportSummaryFieldVisits                   = big.NewInt(1 << 17)
)

// High level reporting stats for an outreach.
type FacebookAdReportSummary struct {
	ClickRate                *float64                          `json:"click_rate,omitempty" url:"click_rate,omitempty"`
	Clicks                   *int                              `json:"clicks,omitempty" url:"clicks,omitempty"`
	ConversionRate           *float64                          `json:"conversion_rate,omitempty" url:"conversion_rate,omitempty"`
	Ecommerce                *FacebookAdReportSummaryEcommerce `json:"ecommerce,omitempty" url:"ecommerce,omitempty"`
	Engagements              *int                              `json:"engagements,omitempty" url:"engagements,omitempty"`
	Impressions              *float64                          `json:"impressions,omitempty" url:"impressions,omitempty"`
	OpenRate                 *float64                          `json:"open_rate,omitempty" url:"open_rate,omitempty"`
	Opens                    *int                              `json:"opens,omitempty" url:"opens,omitempty"`
	ProxyExcludedOpenRate    *float64                          `json:"proxy_excluded_open_rate,omitempty" url:"proxy_excluded_open_rate,omitempty"`
	ProxyExcludedOpens       *int                              `json:"proxy_excluded_opens,omitempty" url:"proxy_excluded_opens,omitempty"`
	ProxyExcludedUniqueOpens *int                              `json:"proxy_excluded_unique_opens,omitempty" url:"proxy_excluded_unique_opens,omitempty"`
	Reach                    *int                              `json:"reach,omitempty" url:"reach,omitempty"`
	SubscriberClicks         *int                              `json:"subscriber_clicks,omitempty" url:"subscriber_clicks,omitempty"`
	Subscribes               *int                              `json:"subscribes,omitempty" url:"subscribes,omitempty"`
	TotalSent                *int                              `json:"total_sent,omitempty" url:"total_sent,omitempty"`
	UniqueOpens              *int                              `json:"unique_opens,omitempty" url:"unique_opens,omitempty"`
	UniqueVisits             *int                              `json:"unique_visits,omitempty" url:"unique_visits,omitempty"`
	Visits                   *int                              `json:"visits,omitempty" url:"visits,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (f *FacebookAdReportSummary) GetClickRate() *float64 {
	if f == nil {
		return nil
	}
	return f.ClickRate
}

func (f *FacebookAdReportSummary) GetClicks() *int {
	if f == nil {
		return nil
	}
	return f.Clicks
}

func (f *FacebookAdReportSummary) GetConversionRate() *float64 {
	if f == nil {
		return nil
	}
	return f.ConversionRate
}

func (f *FacebookAdReportSummary) GetEcommerce() *FacebookAdReportSummaryEcommerce {
	if f == nil {
		return nil
	}
	return f.Ecommerce
}

func (f *FacebookAdReportSummary) GetEngagements() *int {
	if f == nil {
		return nil
	}
	return f.Engagements
}

func (f *FacebookAdReportSummary) GetImpressions() *float64 {
	if f == nil {
		return nil
	}
	return f.Impressions
}

func (f *FacebookAdReportSummary) GetOpenRate() *float64 {
	if f == nil {
		return nil
	}
	return f.OpenRate
}

func (f *FacebookAdReportSummary) GetOpens() *int {
	if f == nil {
		return nil
	}
	return f.Opens
}

func (f *FacebookAdReportSummary) GetProxyExcludedOpenRate() *float64 {
	if f == nil {
		return nil
	}
	return f.ProxyExcludedOpenRate
}

func (f *FacebookAdReportSummary) GetProxyExcludedOpens() *int {
	if f == nil {
		return nil
	}
	return f.ProxyExcludedOpens
}

func (f *FacebookAdReportSummary) GetProxyExcludedUniqueOpens() *int {
	if f == nil {
		return nil
	}
	return f.ProxyExcludedUniqueOpens
}

func (f *FacebookAdReportSummary) GetReach() *int {
	if f == nil {
		return nil
	}
	return f.Reach
}

func (f *FacebookAdReportSummary) GetSubscriberClicks() *int {
	if f == nil {
		return nil
	}
	return f.SubscriberClicks
}

func (f *FacebookAdReportSummary) GetSubscribes() *int {
	if f == nil {
		return nil
	}
	return f.Subscribes
}

func (f *FacebookAdReportSummary) GetTotalSent() *int {
	if f == nil {
		return nil
	}
	return f.TotalSent
}

func (f *FacebookAdReportSummary) GetUniqueOpens() *int {
	if f == nil {
		return nil
	}
	return f.UniqueOpens
}

func (f *FacebookAdReportSummary) GetUniqueVisits() *int {
	if f == nil {
		return nil
	}
	return f.UniqueVisits
}

func (f *FacebookAdReportSummary) GetVisits() *int {
	if f == nil {
		return nil
	}
	return f.Visits
}

func (f *FacebookAdReportSummary) GetExtraProperties() map[string]interface{} {
	if f == nil {
		return nil
	}
	return f.extraProperties
}

func (f *FacebookAdReportSummary) require(field *big.Int) {
	next := new(big.Int)
	if f.explicitFields != nil {
		next.Set(f.explicitFields)
	}
	next.Or(next, field)
	f.explicitFields = next
}

// SetClickRate sets the ClickRate field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdReportSummary) SetClickRate(clickRate *float64) {
	f.ClickRate = clickRate
	f.require(facebookAdReportSummaryFieldClickRate)
}

// SetClicks sets the Clicks field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdReportSummary) SetClicks(clicks *int) {
	f.Clicks = clicks
	f.require(facebookAdReportSummaryFieldClicks)
}

// SetConversionRate sets the ConversionRate field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdReportSummary) SetConversionRate(conversionRate *float64) {
	f.ConversionRate = conversionRate
	f.require(facebookAdReportSummaryFieldConversionRate)
}

// SetEcommerce sets the Ecommerce field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdReportSummary) SetEcommerce(ecommerce *FacebookAdReportSummaryEcommerce) {
	f.Ecommerce = ecommerce
	f.require(facebookAdReportSummaryFieldEcommerce)
}

// SetEngagements sets the Engagements field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdReportSummary) SetEngagements(engagements *int) {
	f.Engagements = engagements
	f.require(facebookAdReportSummaryFieldEngagements)
}

// SetImpressions sets the Impressions field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdReportSummary) SetImpressions(impressions *float64) {
	f.Impressions = impressions
	f.require(facebookAdReportSummaryFieldImpressions)
}

// SetOpenRate sets the OpenRate field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdReportSummary) SetOpenRate(openRate *float64) {
	f.OpenRate = openRate
	f.require(facebookAdReportSummaryFieldOpenRate)
}

// SetOpens sets the Opens field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdReportSummary) SetOpens(opens *int) {
	f.Opens = opens
	f.require(facebookAdReportSummaryFieldOpens)
}

// SetProxyExcludedOpenRate sets the ProxyExcludedOpenRate field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdReportSummary) SetProxyExcludedOpenRate(proxyExcludedOpenRate *float64) {
	f.ProxyExcludedOpenRate = proxyExcludedOpenRate
	f.require(facebookAdReportSummaryFieldProxyExcludedOpenRate)
}

// SetProxyExcludedOpens sets the ProxyExcludedOpens field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdReportSummary) SetProxyExcludedOpens(proxyExcludedOpens *int) {
	f.ProxyExcludedOpens = proxyExcludedOpens
	f.require(facebookAdReportSummaryFieldProxyExcludedOpens)
}

// SetProxyExcludedUniqueOpens sets the ProxyExcludedUniqueOpens field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdReportSummary) SetProxyExcludedUniqueOpens(proxyExcludedUniqueOpens *int) {
	f.ProxyExcludedUniqueOpens = proxyExcludedUniqueOpens
	f.require(facebookAdReportSummaryFieldProxyExcludedUniqueOpens)
}

// SetReach sets the Reach field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdReportSummary) SetReach(reach *int) {
	f.Reach = reach
	f.require(facebookAdReportSummaryFieldReach)
}

// SetSubscriberClicks sets the SubscriberClicks field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdReportSummary) SetSubscriberClicks(subscriberClicks *int) {
	f.SubscriberClicks = subscriberClicks
	f.require(facebookAdReportSummaryFieldSubscriberClicks)
}

// SetSubscribes sets the Subscribes field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdReportSummary) SetSubscribes(subscribes *int) {
	f.Subscribes = subscribes
	f.require(facebookAdReportSummaryFieldSubscribes)
}

// SetTotalSent sets the TotalSent field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdReportSummary) SetTotalSent(totalSent *int) {
	f.TotalSent = totalSent
	f.require(facebookAdReportSummaryFieldTotalSent)
}

// SetUniqueOpens sets the UniqueOpens field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdReportSummary) SetUniqueOpens(uniqueOpens *int) {
	f.UniqueOpens = uniqueOpens
	f.require(facebookAdReportSummaryFieldUniqueOpens)
}

// SetUniqueVisits sets the UniqueVisits field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdReportSummary) SetUniqueVisits(uniqueVisits *int) {
	f.UniqueVisits = uniqueVisits
	f.require(facebookAdReportSummaryFieldUniqueVisits)
}

// SetVisits sets the Visits field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdReportSummary) SetVisits(visits *int) {
	f.Visits = visits
	f.require(facebookAdReportSummaryFieldVisits)
}

func (f *FacebookAdReportSummary) UnmarshalJSON(data []byte) error {
	type unmarshaler FacebookAdReportSummary
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*f = FacebookAdReportSummary(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *f)
	if err != nil {
		return err
	}
	f.extraProperties = extraProperties
	f.rawJSON = json.RawMessage(data)
	return nil
}

func (f *FacebookAdReportSummary) MarshalJSON() ([]byte, error) {
	type embed FacebookAdReportSummary
	var marshaler = struct {
		embed
	}{
		embed: embed(*f),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, f.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (f *FacebookAdReportSummary) String() string {
	if f == nil {
		return "<nil>"
	}
	if len(f.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(f.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(f); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", f)
}

var (
	facebookAdReportSummaryEcommerceFieldAverageOrderRevenue = big.NewInt(1 << 0)
	facebookAdReportSummaryEcommerceFieldCurrencyCode        = big.NewInt(1 << 1)
	facebookAdReportSummaryEcommerceFieldTotalRevenue        = big.NewInt(1 << 2)
)

type FacebookAdReportSummaryEcommerce struct {
	AverageOrderRevenue *float64 `json:"average_order_revenue,omitempty" url:"average_order_revenue,omitempty"`
	CurrencyCode        *string  `json:"currency_code,omitempty" url:"currency_code,omitempty"`
	TotalRevenue        *float64 `json:"total_revenue,omitempty" url:"total_revenue,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (f *FacebookAdReportSummaryEcommerce) GetAverageOrderRevenue() *float64 {
	if f == nil {
		return nil
	}
	return f.AverageOrderRevenue
}

func (f *FacebookAdReportSummaryEcommerce) GetCurrencyCode() *string {
	if f == nil {
		return nil
	}
	return f.CurrencyCode
}

func (f *FacebookAdReportSummaryEcommerce) GetTotalRevenue() *float64 {
	if f == nil {
		return nil
	}
	return f.TotalRevenue
}

func (f *FacebookAdReportSummaryEcommerce) GetExtraProperties() map[string]interface{} {
	if f == nil {
		return nil
	}
	return f.extraProperties
}

func (f *FacebookAdReportSummaryEcommerce) require(field *big.Int) {
	next := new(big.Int)
	if f.explicitFields != nil {
		next.Set(f.explicitFields)
	}
	next.Or(next, field)
	f.explicitFields = next
}

// SetAverageOrderRevenue sets the AverageOrderRevenue field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdReportSummaryEcommerce) SetAverageOrderRevenue(averageOrderRevenue *float64) {
	f.AverageOrderRevenue = averageOrderRevenue
	f.require(facebookAdReportSummaryEcommerceFieldAverageOrderRevenue)
}

// SetCurrencyCode sets the CurrencyCode field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdReportSummaryEcommerce) SetCurrencyCode(currencyCode *string) {
	f.CurrencyCode = currencyCode
	f.require(facebookAdReportSummaryEcommerceFieldCurrencyCode)
}

// SetTotalRevenue sets the TotalRevenue field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdReportSummaryEcommerce) SetTotalRevenue(totalRevenue *float64) {
	f.TotalRevenue = totalRevenue
	f.require(facebookAdReportSummaryEcommerceFieldTotalRevenue)
}

func (f *FacebookAdReportSummaryEcommerce) UnmarshalJSON(data []byte) error {
	type unmarshaler FacebookAdReportSummaryEcommerce
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*f = FacebookAdReportSummaryEcommerce(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *f)
	if err != nil {
		return err
	}
	f.extraProperties = extraProperties
	f.rawJSON = json.RawMessage(data)
	return nil
}

func (f *FacebookAdReportSummaryEcommerce) MarshalJSON() ([]byte, error) {
	type embed FacebookAdReportSummaryEcommerce
	var marshaler = struct {
		embed
	}{
		embed: embed(*f),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, f.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (f *FacebookAdReportSummaryEcommerce) String() string {
	if f == nil {
		return "<nil>"
	}
	if len(f.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(f.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(f); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", f)
}

var (
	facebookAdsFieldCanceledAt            = big.NewInt(1 << 0)
	facebookAdsFieldCreateTime            = big.NewInt(1 << 1)
	facebookAdsFieldHasSegment            = big.NewInt(1 << 2)
	facebookAdsFieldID                    = big.NewInt(1 << 3)
	facebookAdsFieldName                  = big.NewInt(1 << 4)
	facebookAdsFieldPublishedTime         = big.NewInt(1 << 5)
	facebookAdsFieldRecipients            = big.NewInt(1 << 6)
	facebookAdsFieldReportSummary         = big.NewInt(1 << 7)
	facebookAdsFieldShowReport            = big.NewInt(1 << 8)
	facebookAdsFieldStartTime             = big.NewInt(1 << 9)
	facebookAdsFieldStatus                = big.NewInt(1 << 10)
	facebookAdsFieldType                  = big.NewInt(1 << 11)
	facebookAdsFieldUpdatedAt             = big.NewInt(1 << 12)
	facebookAdsFieldWebID                 = big.NewInt(1 << 13)
	facebookAdsFieldEmailSourceName       = big.NewInt(1 << 14)
	facebookAdsFieldEndTime               = big.NewInt(1 << 15)
	facebookAdsFieldNeedsAttention        = big.NewInt(1 << 16)
	facebookAdsFieldPausedAt              = big.NewInt(1 << 17)
	facebookAdsFieldThumbnail             = big.NewInt(1 << 18)
	facebookAdsFieldWasCanceledByFacebook = big.NewInt(1 << 19)
	facebookAdsFieldAudience              = big.NewInt(1 << 20)
	facebookAdsFieldBudget                = big.NewInt(1 << 21)
	facebookAdsFieldChannel               = big.NewInt(1 << 22)
	facebookAdsFieldContent               = big.NewInt(1 << 23)
	facebookAdsFieldFeedback              = big.NewInt(1 << 24)
	facebookAdsFieldHasAudience           = big.NewInt(1 << 25)
	facebookAdsFieldHasContent            = big.NewInt(1 << 26)
	facebookAdsFieldIsConnected           = big.NewInt(1 << 27)
	facebookAdsFieldSite                  = big.NewInt(1 << 28)
	facebookAdsFieldLinks                 = big.NewInt(1 << 29)
)

type FacebookAds struct {
	// The date and time the outreach was canceled in ISO 8601 format.
	CanceledAt *time.Time `json:"canceled_at,omitempty" url:"canceled_at,omitempty"`
	// The date and time the outreach was created in ISO 8601 format.
	CreateTime *time.Time `json:"create_time,omitempty" url:"create_time,omitempty"`
	// If this outreach targets a segment of your audience.
	HasSegment *bool `json:"has_segment,omitempty" url:"has_segment,omitempty"`
	// Unique ID of an Outreach.
	ID *string `json:"id,omitempty" url:"id,omitempty"`
	// Title or name of an Outreach.
	Name *string `json:"name,omitempty" url:"name,omitempty"`
	// The date and time the outreach was (or will be) published in ISO 8601 format.
	PublishedTime *time.Time `json:"published_time,omitempty" url:"published_time,omitempty"`
	// High level audience information for who the outreach targets.
	Recipients *FacebookAdRecipients `json:"recipients,omitempty" url:"recipients,omitempty"`
	// High level reporting stats for an outreach.
	ReportSummary *FacebookAdReportSummary `json:"report_summary,omitempty" url:"report_summary,omitempty"`
	// Outreach report availability. Note: This property is hotly debated in what it _should_ convey. See [MCP-1371](https://jira.mailchimp.com/browse/MCP-1371) for more context.
	ShowReport *bool `json:"show_report,omitempty" url:"show_report,omitempty"`
	// The date and time the outreach was started in ISO 8601 format.
	StartTime *time.Time `json:"start_time,omitempty" url:"start_time,omitempty"`
	// The status of this outreach.
	Status *FacebookAdStatus `json:"status,omitempty" url:"status,omitempty"`
	// The type of outreach this object is.
	Type *FacebookAdType `json:"type,omitempty" url:"type,omitempty"`
	// The date and time the outreach was last updated in ISO 8601 format.
	UpdatedAt *time.Time `json:"updated_at,omitempty" url:"updated_at,omitempty"`
	// The ID used in the Mailchimp web application. For example, for a `regular` outreach, you can view this campaign in your Mailchimp account at `https://{dc}.admin.mailchimp.com/campaigns/show/?id={web_id}`.
	WebID           *int    `json:"web_id,omitempty" url:"web_id,omitempty"`
	EmailSourceName *string `json:"email_source_name,omitempty" url:"email_source_name,omitempty"`
	// The date and time the ad was ended in ISO 8601 format.
	EndTime *time.Time `json:"end_time,omitempty" url:"end_time,omitempty"`
	// If the ad has a problem and needs attention.
	NeedsAttention *bool `json:"needs_attention,omitempty" url:"needs_attention,omitempty"`
	// The date and time the ad was paused in ISO 8601 format.
	PausedAt *time.Time `json:"paused_at,omitempty" url:"paused_at,omitempty"`
	// The URL of the thumbnail for this outreach.
	Thumbnail             *string `json:"thumbnail,omitempty" url:"thumbnail,omitempty"`
	WasCanceledByFacebook *bool   `json:"was_canceled_by_facebook,omitempty" url:"was_canceled_by_facebook,omitempty"`
	// Audience settings
	Audience *FacebookAdsAudience `json:"audience,omitempty" url:"audience,omitempty"`
	Budget   *FacebookAdsBudget   `json:"budget,omitempty" url:"budget,omitempty"`
	// Channel settings
	Channel *FacebookAdsChannel `json:"channel,omitempty" url:"channel,omitempty"`
	Content *FacebookAdsContent `json:"content,omitempty" url:"content,omitempty"`
	// Check if this ad is connected to a facebook page
	Feedback *FacebookAdsFeedback `json:"feedback,omitempty" url:"feedback,omitempty"`
	// Check if this ad has audience setup
	HasAudience *bool `json:"has_audience,omitempty" url:"has_audience,omitempty"`
	// Check if this ad has content
	HasContent *bool `json:"has_content,omitempty" url:"has_content,omitempty"`
	// Check if this ad is connected to a facebook page
	IsConnected *bool `json:"is_connected,omitempty" url:"is_connected,omitempty"`
	// Connected Site
	Site *FacebookAdsSite `json:"site,omitempty" url:"site,omitempty"`
	// A list of link types and descriptions for the API schema documents.
	Links []*FacebookAdsLinksItem `json:"_links,omitempty" url:"_links,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (f *FacebookAds) GetCanceledAt() *time.Time {
	if f == nil {
		return nil
	}
	return f.CanceledAt
}

func (f *FacebookAds) GetCreateTime() *time.Time {
	if f == nil {
		return nil
	}
	return f.CreateTime
}

func (f *FacebookAds) GetHasSegment() *bool {
	if f == nil {
		return nil
	}
	return f.HasSegment
}

func (f *FacebookAds) GetID() *string {
	if f == nil {
		return nil
	}
	return f.ID
}

func (f *FacebookAds) GetName() *string {
	if f == nil {
		return nil
	}
	return f.Name
}

func (f *FacebookAds) GetPublishedTime() *time.Time {
	if f == nil {
		return nil
	}
	return f.PublishedTime
}

func (f *FacebookAds) GetRecipients() *FacebookAdRecipients {
	if f == nil {
		return nil
	}
	return f.Recipients
}

func (f *FacebookAds) GetReportSummary() *FacebookAdReportSummary {
	if f == nil {
		return nil
	}
	return f.ReportSummary
}

func (f *FacebookAds) GetShowReport() *bool {
	if f == nil {
		return nil
	}
	return f.ShowReport
}

func (f *FacebookAds) GetStartTime() *time.Time {
	if f == nil {
		return nil
	}
	return f.StartTime
}

func (f *FacebookAds) GetStatus() *FacebookAdStatus {
	if f == nil {
		return nil
	}
	return f.Status
}

func (f *FacebookAds) GetType() *FacebookAdType {
	if f == nil {
		return nil
	}
	return f.Type
}

func (f *FacebookAds) GetUpdatedAt() *time.Time {
	if f == nil {
		return nil
	}
	return f.UpdatedAt
}

func (f *FacebookAds) GetWebID() *int {
	if f == nil {
		return nil
	}
	return f.WebID
}

func (f *FacebookAds) GetEmailSourceName() *string {
	if f == nil {
		return nil
	}
	return f.EmailSourceName
}

func (f *FacebookAds) GetEndTime() *time.Time {
	if f == nil {
		return nil
	}
	return f.EndTime
}

func (f *FacebookAds) GetNeedsAttention() *bool {
	if f == nil {
		return nil
	}
	return f.NeedsAttention
}

func (f *FacebookAds) GetPausedAt() *time.Time {
	if f == nil {
		return nil
	}
	return f.PausedAt
}

func (f *FacebookAds) GetThumbnail() *string {
	if f == nil {
		return nil
	}
	return f.Thumbnail
}

func (f *FacebookAds) GetWasCanceledByFacebook() *bool {
	if f == nil {
		return nil
	}
	return f.WasCanceledByFacebook
}

func (f *FacebookAds) GetAudience() *FacebookAdsAudience {
	if f == nil {
		return nil
	}
	return f.Audience
}

func (f *FacebookAds) GetBudget() *FacebookAdsBudget {
	if f == nil {
		return nil
	}
	return f.Budget
}

func (f *FacebookAds) GetChannel() *FacebookAdsChannel {
	if f == nil {
		return nil
	}
	return f.Channel
}

func (f *FacebookAds) GetContent() *FacebookAdsContent {
	if f == nil {
		return nil
	}
	return f.Content
}

func (f *FacebookAds) GetFeedback() *FacebookAdsFeedback {
	if f == nil {
		return nil
	}
	return f.Feedback
}

func (f *FacebookAds) GetHasAudience() *bool {
	if f == nil {
		return nil
	}
	return f.HasAudience
}

func (f *FacebookAds) GetHasContent() *bool {
	if f == nil {
		return nil
	}
	return f.HasContent
}

func (f *FacebookAds) GetIsConnected() *bool {
	if f == nil {
		return nil
	}
	return f.IsConnected
}

func (f *FacebookAds) GetSite() *FacebookAdsSite {
	if f == nil {
		return nil
	}
	return f.Site
}

func (f *FacebookAds) GetLinks() []*FacebookAdsLinksItem {
	if f == nil {
		return nil
	}
	return f.Links
}

func (f *FacebookAds) GetExtraProperties() map[string]interface{} {
	if f == nil {
		return nil
	}
	return f.extraProperties
}

func (f *FacebookAds) require(field *big.Int) {
	next := new(big.Int)
	if f.explicitFields != nil {
		next.Set(f.explicitFields)
	}
	next.Or(next, field)
	f.explicitFields = next
}

// SetCanceledAt sets the CanceledAt field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAds) SetCanceledAt(canceledAt *time.Time) {
	f.CanceledAt = canceledAt
	f.require(facebookAdsFieldCanceledAt)
}

// SetCreateTime sets the CreateTime field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAds) SetCreateTime(createTime *time.Time) {
	f.CreateTime = createTime
	f.require(facebookAdsFieldCreateTime)
}

// SetHasSegment sets the HasSegment field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAds) SetHasSegment(hasSegment *bool) {
	f.HasSegment = hasSegment
	f.require(facebookAdsFieldHasSegment)
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAds) SetID(id *string) {
	f.ID = id
	f.require(facebookAdsFieldID)
}

// SetName sets the Name field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAds) SetName(name *string) {
	f.Name = name
	f.require(facebookAdsFieldName)
}

// SetPublishedTime sets the PublishedTime field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAds) SetPublishedTime(publishedTime *time.Time) {
	f.PublishedTime = publishedTime
	f.require(facebookAdsFieldPublishedTime)
}

// SetRecipients sets the Recipients field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAds) SetRecipients(recipients *FacebookAdRecipients) {
	f.Recipients = recipients
	f.require(facebookAdsFieldRecipients)
}

// SetReportSummary sets the ReportSummary field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAds) SetReportSummary(reportSummary *FacebookAdReportSummary) {
	f.ReportSummary = reportSummary
	f.require(facebookAdsFieldReportSummary)
}

// SetShowReport sets the ShowReport field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAds) SetShowReport(showReport *bool) {
	f.ShowReport = showReport
	f.require(facebookAdsFieldShowReport)
}

// SetStartTime sets the StartTime field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAds) SetStartTime(startTime *time.Time) {
	f.StartTime = startTime
	f.require(facebookAdsFieldStartTime)
}

// SetStatus sets the Status field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAds) SetStatus(status *FacebookAdStatus) {
	f.Status = status
	f.require(facebookAdsFieldStatus)
}

// SetType sets the Type field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAds) SetType(type_ *FacebookAdType) {
	f.Type = type_
	f.require(facebookAdsFieldType)
}

// SetUpdatedAt sets the UpdatedAt field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAds) SetUpdatedAt(updatedAt *time.Time) {
	f.UpdatedAt = updatedAt
	f.require(facebookAdsFieldUpdatedAt)
}

// SetWebID sets the WebID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAds) SetWebID(webID *int) {
	f.WebID = webID
	f.require(facebookAdsFieldWebID)
}

// SetEmailSourceName sets the EmailSourceName field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAds) SetEmailSourceName(emailSourceName *string) {
	f.EmailSourceName = emailSourceName
	f.require(facebookAdsFieldEmailSourceName)
}

// SetEndTime sets the EndTime field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAds) SetEndTime(endTime *time.Time) {
	f.EndTime = endTime
	f.require(facebookAdsFieldEndTime)
}

// SetNeedsAttention sets the NeedsAttention field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAds) SetNeedsAttention(needsAttention *bool) {
	f.NeedsAttention = needsAttention
	f.require(facebookAdsFieldNeedsAttention)
}

// SetPausedAt sets the PausedAt field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAds) SetPausedAt(pausedAt *time.Time) {
	f.PausedAt = pausedAt
	f.require(facebookAdsFieldPausedAt)
}

// SetThumbnail sets the Thumbnail field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAds) SetThumbnail(thumbnail *string) {
	f.Thumbnail = thumbnail
	f.require(facebookAdsFieldThumbnail)
}

// SetWasCanceledByFacebook sets the WasCanceledByFacebook field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAds) SetWasCanceledByFacebook(wasCanceledByFacebook *bool) {
	f.WasCanceledByFacebook = wasCanceledByFacebook
	f.require(facebookAdsFieldWasCanceledByFacebook)
}

// SetAudience sets the Audience field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAds) SetAudience(audience *FacebookAdsAudience) {
	f.Audience = audience
	f.require(facebookAdsFieldAudience)
}

// SetBudget sets the Budget field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAds) SetBudget(budget *FacebookAdsBudget) {
	f.Budget = budget
	f.require(facebookAdsFieldBudget)
}

// SetChannel sets the Channel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAds) SetChannel(channel *FacebookAdsChannel) {
	f.Channel = channel
	f.require(facebookAdsFieldChannel)
}

// SetContent sets the Content field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAds) SetContent(content *FacebookAdsContent) {
	f.Content = content
	f.require(facebookAdsFieldContent)
}

// SetFeedback sets the Feedback field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAds) SetFeedback(feedback *FacebookAdsFeedback) {
	f.Feedback = feedback
	f.require(facebookAdsFieldFeedback)
}

// SetHasAudience sets the HasAudience field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAds) SetHasAudience(hasAudience *bool) {
	f.HasAudience = hasAudience
	f.require(facebookAdsFieldHasAudience)
}

// SetHasContent sets the HasContent field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAds) SetHasContent(hasContent *bool) {
	f.HasContent = hasContent
	f.require(facebookAdsFieldHasContent)
}

// SetIsConnected sets the IsConnected field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAds) SetIsConnected(isConnected *bool) {
	f.IsConnected = isConnected
	f.require(facebookAdsFieldIsConnected)
}

// SetSite sets the Site field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAds) SetSite(site *FacebookAdsSite) {
	f.Site = site
	f.require(facebookAdsFieldSite)
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAds) SetLinks(links []*FacebookAdsLinksItem) {
	f.Links = links
	f.require(facebookAdsFieldLinks)
}

func (f *FacebookAds) UnmarshalJSON(data []byte) error {
	type embed FacebookAds
	var unmarshaler = struct {
		embed
		CanceledAt    *internal.DateTime `json:"canceled_at,omitempty"`
		CreateTime    *internal.DateTime `json:"create_time,omitempty"`
		PublishedTime *internal.DateTime `json:"published_time,omitempty"`
		StartTime     *internal.DateTime `json:"start_time,omitempty"`
		UpdatedAt     *internal.DateTime `json:"updated_at,omitempty"`
		EndTime       *internal.DateTime `json:"end_time,omitempty"`
		PausedAt      *internal.DateTime `json:"paused_at,omitempty"`
	}{
		embed: embed(*f),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*f = FacebookAds(unmarshaler.embed)
	f.CanceledAt = unmarshaler.CanceledAt.TimePtr()
	f.CreateTime = unmarshaler.CreateTime.TimePtr()
	f.PublishedTime = unmarshaler.PublishedTime.TimePtr()
	f.StartTime = unmarshaler.StartTime.TimePtr()
	f.UpdatedAt = unmarshaler.UpdatedAt.TimePtr()
	f.EndTime = unmarshaler.EndTime.TimePtr()
	f.PausedAt = unmarshaler.PausedAt.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *f)
	if err != nil {
		return err
	}
	f.extraProperties = extraProperties
	f.rawJSON = json.RawMessage(data)
	return nil
}

func (f *FacebookAds) MarshalJSON() ([]byte, error) {
	type embed FacebookAds
	var marshaler = struct {
		embed
		CanceledAt    *internal.DateTime `json:"canceled_at,omitempty"`
		CreateTime    *internal.DateTime `json:"create_time,omitempty"`
		PublishedTime *internal.DateTime `json:"published_time,omitempty"`
		StartTime     *internal.DateTime `json:"start_time,omitempty"`
		UpdatedAt     *internal.DateTime `json:"updated_at,omitempty"`
		EndTime       *internal.DateTime `json:"end_time,omitempty"`
		PausedAt      *internal.DateTime `json:"paused_at,omitempty"`
	}{
		embed:         embed(*f),
		CanceledAt:    internal.NewOptionalDateTime(f.CanceledAt),
		CreateTime:    internal.NewOptionalDateTime(f.CreateTime),
		PublishedTime: internal.NewOptionalDateTime(f.PublishedTime),
		StartTime:     internal.NewOptionalDateTime(f.StartTime),
		UpdatedAt:     internal.NewOptionalDateTime(f.UpdatedAt),
		EndTime:       internal.NewOptionalDateTime(f.EndTime),
		PausedAt:      internal.NewOptionalDateTime(f.PausedAt),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, f.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (f *FacebookAds) String() string {
	if f == nil {
		return "<nil>"
	}
	if len(f.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(f.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(f); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", f)
}

var (
	facebookAdsAudienceFieldEmailSource           = big.NewInt(1 << 0)
	facebookAdsAudienceFieldIncludeSourceInTarget = big.NewInt(1 << 1)
	facebookAdsAudienceFieldLookalikeCountryCode  = big.NewInt(1 << 2)
	facebookAdsAudienceFieldSourceType            = big.NewInt(1 << 3)
	facebookAdsAudienceFieldTargetingSpecs        = big.NewInt(1 << 4)
	facebookAdsAudienceFieldType                  = big.NewInt(1 << 5)
)

// Audience settings
type FacebookAdsAudience struct {
	EmailSource *FacebookAdsAudienceEmailSource `json:"email_source,omitempty" url:"email_source,omitempty"`
	// To include list contacts as part of audience
	IncludeSourceInTarget *bool `json:"include_source_in_target,omitempty" url:"include_source_in_target,omitempty"`
	// To find similar audience in given country
	LookalikeCountryCode *string `json:"lookalike_country_code,omitempty" url:"lookalike_country_code,omitempty"`
	// List or Facebook based audience
	SourceType     *FacebookAdsAudienceSourceType     `json:"source_type,omitempty" url:"source_type,omitempty"`
	TargetingSpecs *FacebookAdsAudienceTargetingSpecs `json:"targeting_specs,omitempty" url:"targeting_specs,omitempty"`
	// Type of the audience
	Type *FacebookAdsAudienceType `json:"type,omitempty" url:"type,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (f *FacebookAdsAudience) GetEmailSource() *FacebookAdsAudienceEmailSource {
	if f == nil {
		return nil
	}
	return f.EmailSource
}

func (f *FacebookAdsAudience) GetIncludeSourceInTarget() *bool {
	if f == nil {
		return nil
	}
	return f.IncludeSourceInTarget
}

func (f *FacebookAdsAudience) GetLookalikeCountryCode() *string {
	if f == nil {
		return nil
	}
	return f.LookalikeCountryCode
}

func (f *FacebookAdsAudience) GetSourceType() *FacebookAdsAudienceSourceType {
	if f == nil {
		return nil
	}
	return f.SourceType
}

func (f *FacebookAdsAudience) GetTargetingSpecs() *FacebookAdsAudienceTargetingSpecs {
	if f == nil {
		return nil
	}
	return f.TargetingSpecs
}

func (f *FacebookAdsAudience) GetType() *FacebookAdsAudienceType {
	if f == nil {
		return nil
	}
	return f.Type
}

func (f *FacebookAdsAudience) GetExtraProperties() map[string]interface{} {
	if f == nil {
		return nil
	}
	return f.extraProperties
}

func (f *FacebookAdsAudience) require(field *big.Int) {
	next := new(big.Int)
	if f.explicitFields != nil {
		next.Set(f.explicitFields)
	}
	next.Or(next, field)
	f.explicitFields = next
}

// SetEmailSource sets the EmailSource field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsAudience) SetEmailSource(emailSource *FacebookAdsAudienceEmailSource) {
	f.EmailSource = emailSource
	f.require(facebookAdsAudienceFieldEmailSource)
}

// SetIncludeSourceInTarget sets the IncludeSourceInTarget field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsAudience) SetIncludeSourceInTarget(includeSourceInTarget *bool) {
	f.IncludeSourceInTarget = includeSourceInTarget
	f.require(facebookAdsAudienceFieldIncludeSourceInTarget)
}

// SetLookalikeCountryCode sets the LookalikeCountryCode field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsAudience) SetLookalikeCountryCode(lookalikeCountryCode *string) {
	f.LookalikeCountryCode = lookalikeCountryCode
	f.require(facebookAdsAudienceFieldLookalikeCountryCode)
}

// SetSourceType sets the SourceType field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsAudience) SetSourceType(sourceType *FacebookAdsAudienceSourceType) {
	f.SourceType = sourceType
	f.require(facebookAdsAudienceFieldSourceType)
}

// SetTargetingSpecs sets the TargetingSpecs field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsAudience) SetTargetingSpecs(targetingSpecs *FacebookAdsAudienceTargetingSpecs) {
	f.TargetingSpecs = targetingSpecs
	f.require(facebookAdsAudienceFieldTargetingSpecs)
}

// SetType sets the Type field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsAudience) SetType(type_ *FacebookAdsAudienceType) {
	f.Type = type_
	f.require(facebookAdsAudienceFieldType)
}

func (f *FacebookAdsAudience) UnmarshalJSON(data []byte) error {
	type unmarshaler FacebookAdsAudience
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*f = FacebookAdsAudience(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *f)
	if err != nil {
		return err
	}
	f.extraProperties = extraProperties
	f.rawJSON = json.RawMessage(data)
	return nil
}

func (f *FacebookAdsAudience) MarshalJSON() ([]byte, error) {
	type embed FacebookAdsAudience
	var marshaler = struct {
		embed
	}{
		embed: embed(*f),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, f.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (f *FacebookAdsAudience) String() string {
	if f == nil {
		return "<nil>"
	}
	if len(f.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(f.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(f); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", f)
}

var (
	facebookAdsAudienceEmailSourceFieldIsSegment   = big.NewInt(1 << 0)
	facebookAdsAudienceEmailSourceFieldListName    = big.NewInt(1 << 1)
	facebookAdsAudienceEmailSourceFieldName        = big.NewInt(1 << 2)
	facebookAdsAudienceEmailSourceFieldSegmentType = big.NewInt(1 << 3)
	facebookAdsAudienceEmailSourceFieldType        = big.NewInt(1 << 4)
)

type FacebookAdsAudienceEmailSource struct {
	// Is the source reference a segment
	IsSegment *bool `json:"is_segment,omitempty" url:"is_segment,omitempty"`
	// Associated list name to the source
	ListName *string `json:"list_name,omitempty" url:"list_name,omitempty"`
	// Email source name
	Name *string `json:"name,omitempty" url:"name,omitempty"`
	// Segment type if this source is tied to a segment
	SegmentType *string `json:"segment_type,omitempty" url:"segment_type,omitempty"`
	// Type of the email source
	Type *string `json:"type,omitempty" url:"type,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (f *FacebookAdsAudienceEmailSource) GetIsSegment() *bool {
	if f == nil {
		return nil
	}
	return f.IsSegment
}

func (f *FacebookAdsAudienceEmailSource) GetListName() *string {
	if f == nil {
		return nil
	}
	return f.ListName
}

func (f *FacebookAdsAudienceEmailSource) GetName() *string {
	if f == nil {
		return nil
	}
	return f.Name
}

func (f *FacebookAdsAudienceEmailSource) GetSegmentType() *string {
	if f == nil {
		return nil
	}
	return f.SegmentType
}

func (f *FacebookAdsAudienceEmailSource) GetType() *string {
	if f == nil {
		return nil
	}
	return f.Type
}

func (f *FacebookAdsAudienceEmailSource) GetExtraProperties() map[string]interface{} {
	if f == nil {
		return nil
	}
	return f.extraProperties
}

func (f *FacebookAdsAudienceEmailSource) require(field *big.Int) {
	next := new(big.Int)
	if f.explicitFields != nil {
		next.Set(f.explicitFields)
	}
	next.Or(next, field)
	f.explicitFields = next
}

// SetIsSegment sets the IsSegment field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsAudienceEmailSource) SetIsSegment(isSegment *bool) {
	f.IsSegment = isSegment
	f.require(facebookAdsAudienceEmailSourceFieldIsSegment)
}

// SetListName sets the ListName field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsAudienceEmailSource) SetListName(listName *string) {
	f.ListName = listName
	f.require(facebookAdsAudienceEmailSourceFieldListName)
}

// SetName sets the Name field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsAudienceEmailSource) SetName(name *string) {
	f.Name = name
	f.require(facebookAdsAudienceEmailSourceFieldName)
}

// SetSegmentType sets the SegmentType field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsAudienceEmailSource) SetSegmentType(segmentType *string) {
	f.SegmentType = segmentType
	f.require(facebookAdsAudienceEmailSourceFieldSegmentType)
}

// SetType sets the Type field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsAudienceEmailSource) SetType(type_ *string) {
	f.Type = type_
	f.require(facebookAdsAudienceEmailSourceFieldType)
}

func (f *FacebookAdsAudienceEmailSource) UnmarshalJSON(data []byte) error {
	type unmarshaler FacebookAdsAudienceEmailSource
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*f = FacebookAdsAudienceEmailSource(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *f)
	if err != nil {
		return err
	}
	f.extraProperties = extraProperties
	f.rawJSON = json.RawMessage(data)
	return nil
}

func (f *FacebookAdsAudienceEmailSource) MarshalJSON() ([]byte, error) {
	type embed FacebookAdsAudienceEmailSource
	var marshaler = struct {
		embed
	}{
		embed: embed(*f),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, f.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (f *FacebookAdsAudienceEmailSource) String() string {
	if f == nil {
		return "<nil>"
	}
	if len(f.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(f.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(f); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", f)
}

// List or Facebook based audience
type FacebookAdsAudienceSourceType string

const (
	FacebookAdsAudienceSourceTypeFacebook FacebookAdsAudienceSourceType = "facebook"
	FacebookAdsAudienceSourceTypeList     FacebookAdsAudienceSourceType = "list"
)

func NewFacebookAdsAudienceSourceTypeFromString(s string) (FacebookAdsAudienceSourceType, error) {
	switch s {
	case "facebook":
		return FacebookAdsAudienceSourceTypeFacebook, nil
	case "list":
		return FacebookAdsAudienceSourceTypeList, nil
	}
	var t FacebookAdsAudienceSourceType
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (f FacebookAdsAudienceSourceType) Ptr() *FacebookAdsAudienceSourceType {
	return &f
}

var (
	facebookAdsAudienceTargetingSpecsFieldGender    = big.NewInt(1 << 0)
	facebookAdsAudienceTargetingSpecsFieldInterests = big.NewInt(1 << 1)
	facebookAdsAudienceTargetingSpecsFieldLocations = big.NewInt(1 << 2)
	facebookAdsAudienceTargetingSpecsFieldMaxAge    = big.NewInt(1 << 3)
	facebookAdsAudienceTargetingSpecsFieldMinAge    = big.NewInt(1 << 4)
)

type FacebookAdsAudienceTargetingSpecs struct {
	Gender    *int                                              `json:"gender,omitempty" url:"gender,omitempty"`
	Interests []*FacebookAdsAudienceTargetingSpecsInterestsItem `json:"interests,omitempty" url:"interests,omitempty"`
	Locations *FacebookAdsAudienceTargetingSpecsLocations       `json:"locations,omitempty" url:"locations,omitempty"`
	MaxAge    *int                                              `json:"max_age,omitempty" url:"max_age,omitempty"`
	MinAge    *int                                              `json:"min_age,omitempty" url:"min_age,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (f *FacebookAdsAudienceTargetingSpecs) GetGender() *int {
	if f == nil {
		return nil
	}
	return f.Gender
}

func (f *FacebookAdsAudienceTargetingSpecs) GetInterests() []*FacebookAdsAudienceTargetingSpecsInterestsItem {
	if f == nil {
		return nil
	}
	return f.Interests
}

func (f *FacebookAdsAudienceTargetingSpecs) GetLocations() *FacebookAdsAudienceTargetingSpecsLocations {
	if f == nil {
		return nil
	}
	return f.Locations
}

func (f *FacebookAdsAudienceTargetingSpecs) GetMaxAge() *int {
	if f == nil {
		return nil
	}
	return f.MaxAge
}

func (f *FacebookAdsAudienceTargetingSpecs) GetMinAge() *int {
	if f == nil {
		return nil
	}
	return f.MinAge
}

func (f *FacebookAdsAudienceTargetingSpecs) GetExtraProperties() map[string]interface{} {
	if f == nil {
		return nil
	}
	return f.extraProperties
}

func (f *FacebookAdsAudienceTargetingSpecs) require(field *big.Int) {
	next := new(big.Int)
	if f.explicitFields != nil {
		next.Set(f.explicitFields)
	}
	next.Or(next, field)
	f.explicitFields = next
}

// SetGender sets the Gender field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsAudienceTargetingSpecs) SetGender(gender *int) {
	f.Gender = gender
	f.require(facebookAdsAudienceTargetingSpecsFieldGender)
}

// SetInterests sets the Interests field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsAudienceTargetingSpecs) SetInterests(interests []*FacebookAdsAudienceTargetingSpecsInterestsItem) {
	f.Interests = interests
	f.require(facebookAdsAudienceTargetingSpecsFieldInterests)
}

// SetLocations sets the Locations field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsAudienceTargetingSpecs) SetLocations(locations *FacebookAdsAudienceTargetingSpecsLocations) {
	f.Locations = locations
	f.require(facebookAdsAudienceTargetingSpecsFieldLocations)
}

// SetMaxAge sets the MaxAge field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsAudienceTargetingSpecs) SetMaxAge(maxAge *int) {
	f.MaxAge = maxAge
	f.require(facebookAdsAudienceTargetingSpecsFieldMaxAge)
}

// SetMinAge sets the MinAge field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsAudienceTargetingSpecs) SetMinAge(minAge *int) {
	f.MinAge = minAge
	f.require(facebookAdsAudienceTargetingSpecsFieldMinAge)
}

func (f *FacebookAdsAudienceTargetingSpecs) UnmarshalJSON(data []byte) error {
	type unmarshaler FacebookAdsAudienceTargetingSpecs
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*f = FacebookAdsAudienceTargetingSpecs(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *f)
	if err != nil {
		return err
	}
	f.extraProperties = extraProperties
	f.rawJSON = json.RawMessage(data)
	return nil
}

func (f *FacebookAdsAudienceTargetingSpecs) MarshalJSON() ([]byte, error) {
	type embed FacebookAdsAudienceTargetingSpecs
	var marshaler = struct {
		embed
	}{
		embed: embed(*f),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, f.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (f *FacebookAdsAudienceTargetingSpecs) String() string {
	if f == nil {
		return "<nil>"
	}
	if len(f.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(f.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(f); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", f)
}

var (
	facebookAdsAudienceTargetingSpecsInterestsItemFieldName = big.NewInt(1 << 0)
)

type FacebookAdsAudienceTargetingSpecsInterestsItem struct {
	Name *string `json:"name,omitempty" url:"name,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (f *FacebookAdsAudienceTargetingSpecsInterestsItem) GetName() *string {
	if f == nil {
		return nil
	}
	return f.Name
}

func (f *FacebookAdsAudienceTargetingSpecsInterestsItem) GetExtraProperties() map[string]interface{} {
	if f == nil {
		return nil
	}
	return f.extraProperties
}

func (f *FacebookAdsAudienceTargetingSpecsInterestsItem) require(field *big.Int) {
	next := new(big.Int)
	if f.explicitFields != nil {
		next.Set(f.explicitFields)
	}
	next.Or(next, field)
	f.explicitFields = next
}

// SetName sets the Name field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsAudienceTargetingSpecsInterestsItem) SetName(name *string) {
	f.Name = name
	f.require(facebookAdsAudienceTargetingSpecsInterestsItemFieldName)
}

func (f *FacebookAdsAudienceTargetingSpecsInterestsItem) UnmarshalJSON(data []byte) error {
	type unmarshaler FacebookAdsAudienceTargetingSpecsInterestsItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*f = FacebookAdsAudienceTargetingSpecsInterestsItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *f)
	if err != nil {
		return err
	}
	f.extraProperties = extraProperties
	f.rawJSON = json.RawMessage(data)
	return nil
}

func (f *FacebookAdsAudienceTargetingSpecsInterestsItem) MarshalJSON() ([]byte, error) {
	type embed FacebookAdsAudienceTargetingSpecsInterestsItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*f),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, f.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (f *FacebookAdsAudienceTargetingSpecsInterestsItem) String() string {
	if f == nil {
		return "<nil>"
	}
	if len(f.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(f.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(f); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", f)
}

var (
	facebookAdsAudienceTargetingSpecsLocationsFieldCities    = big.NewInt(1 << 0)
	facebookAdsAudienceTargetingSpecsLocationsFieldCountries = big.NewInt(1 << 1)
	facebookAdsAudienceTargetingSpecsLocationsFieldRegions   = big.NewInt(1 << 2)
	facebookAdsAudienceTargetingSpecsLocationsFieldZips      = big.NewInt(1 << 3)
)

type FacebookAdsAudienceTargetingSpecsLocations struct {
	Cities    []string `json:"cities,omitempty" url:"cities,omitempty"`
	Countries []string `json:"countries,omitempty" url:"countries,omitempty"`
	Regions   []string `json:"regions,omitempty" url:"regions,omitempty"`
	Zips      []string `json:"zips,omitempty" url:"zips,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (f *FacebookAdsAudienceTargetingSpecsLocations) GetCities() []string {
	if f == nil {
		return nil
	}
	return f.Cities
}

func (f *FacebookAdsAudienceTargetingSpecsLocations) GetCountries() []string {
	if f == nil {
		return nil
	}
	return f.Countries
}

func (f *FacebookAdsAudienceTargetingSpecsLocations) GetRegions() []string {
	if f == nil {
		return nil
	}
	return f.Regions
}

func (f *FacebookAdsAudienceTargetingSpecsLocations) GetZips() []string {
	if f == nil {
		return nil
	}
	return f.Zips
}

func (f *FacebookAdsAudienceTargetingSpecsLocations) GetExtraProperties() map[string]interface{} {
	if f == nil {
		return nil
	}
	return f.extraProperties
}

func (f *FacebookAdsAudienceTargetingSpecsLocations) require(field *big.Int) {
	next := new(big.Int)
	if f.explicitFields != nil {
		next.Set(f.explicitFields)
	}
	next.Or(next, field)
	f.explicitFields = next
}

// SetCities sets the Cities field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsAudienceTargetingSpecsLocations) SetCities(cities []string) {
	f.Cities = cities
	f.require(facebookAdsAudienceTargetingSpecsLocationsFieldCities)
}

// SetCountries sets the Countries field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsAudienceTargetingSpecsLocations) SetCountries(countries []string) {
	f.Countries = countries
	f.require(facebookAdsAudienceTargetingSpecsLocationsFieldCountries)
}

// SetRegions sets the Regions field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsAudienceTargetingSpecsLocations) SetRegions(regions []string) {
	f.Regions = regions
	f.require(facebookAdsAudienceTargetingSpecsLocationsFieldRegions)
}

// SetZips sets the Zips field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsAudienceTargetingSpecsLocations) SetZips(zips []string) {
	f.Zips = zips
	f.require(facebookAdsAudienceTargetingSpecsLocationsFieldZips)
}

func (f *FacebookAdsAudienceTargetingSpecsLocations) UnmarshalJSON(data []byte) error {
	type unmarshaler FacebookAdsAudienceTargetingSpecsLocations
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*f = FacebookAdsAudienceTargetingSpecsLocations(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *f)
	if err != nil {
		return err
	}
	f.extraProperties = extraProperties
	f.rawJSON = json.RawMessage(data)
	return nil
}

func (f *FacebookAdsAudienceTargetingSpecsLocations) MarshalJSON() ([]byte, error) {
	type embed FacebookAdsAudienceTargetingSpecsLocations
	var marshaler = struct {
		embed
	}{
		embed: embed(*f),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, f.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (f *FacebookAdsAudienceTargetingSpecsLocations) String() string {
	if f == nil {
		return "<nil>"
	}
	if len(f.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(f.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(f); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", f)
}

// Type of the audience
type FacebookAdsAudienceType string

const (
	FacebookAdsAudienceTypeCustomAudience        FacebookAdsAudienceType = "Custom Audience"
	FacebookAdsAudienceTypeLookalikeAudience     FacebookAdsAudienceType = "Lookalike Audience"
	FacebookAdsAudienceTypeInterestBasedAudience FacebookAdsAudienceType = "Interest-based Audience"
)

func NewFacebookAdsAudienceTypeFromString(s string) (FacebookAdsAudienceType, error) {
	switch s {
	case "Custom Audience":
		return FacebookAdsAudienceTypeCustomAudience, nil
	case "Lookalike Audience":
		return FacebookAdsAudienceTypeLookalikeAudience, nil
	case "Interest-based Audience":
		return FacebookAdsAudienceTypeInterestBasedAudience, nil
	}
	var t FacebookAdsAudienceType
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (f FacebookAdsAudienceType) Ptr() *FacebookAdsAudienceType {
	return &f
}

var (
	facebookAdsBudgetFieldCurrencyCode = big.NewInt(1 << 0)
	facebookAdsBudgetFieldDuration     = big.NewInt(1 << 1)
	facebookAdsBudgetFieldTotalAmount  = big.NewInt(1 << 2)
)

type FacebookAdsBudget struct {
	// Currency code
	CurrencyCode *string `json:"currency_code,omitempty" url:"currency_code,omitempty"`
	// Duration of the ad in seconds
	Duration *int `json:"duration,omitempty" url:"duration,omitempty"`
	// Total budget of the ad
	TotalAmount *float64 `json:"total_amount,omitempty" url:"total_amount,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (f *FacebookAdsBudget) GetCurrencyCode() *string {
	if f == nil {
		return nil
	}
	return f.CurrencyCode
}

func (f *FacebookAdsBudget) GetDuration() *int {
	if f == nil {
		return nil
	}
	return f.Duration
}

func (f *FacebookAdsBudget) GetTotalAmount() *float64 {
	if f == nil {
		return nil
	}
	return f.TotalAmount
}

func (f *FacebookAdsBudget) GetExtraProperties() map[string]interface{} {
	if f == nil {
		return nil
	}
	return f.extraProperties
}

func (f *FacebookAdsBudget) require(field *big.Int) {
	next := new(big.Int)
	if f.explicitFields != nil {
		next.Set(f.explicitFields)
	}
	next.Or(next, field)
	f.explicitFields = next
}

// SetCurrencyCode sets the CurrencyCode field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsBudget) SetCurrencyCode(currencyCode *string) {
	f.CurrencyCode = currencyCode
	f.require(facebookAdsBudgetFieldCurrencyCode)
}

// SetDuration sets the Duration field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsBudget) SetDuration(duration *int) {
	f.Duration = duration
	f.require(facebookAdsBudgetFieldDuration)
}

// SetTotalAmount sets the TotalAmount field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsBudget) SetTotalAmount(totalAmount *float64) {
	f.TotalAmount = totalAmount
	f.require(facebookAdsBudgetFieldTotalAmount)
}

func (f *FacebookAdsBudget) UnmarshalJSON(data []byte) error {
	type unmarshaler FacebookAdsBudget
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*f = FacebookAdsBudget(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *f)
	if err != nil {
		return err
	}
	f.extraProperties = extraProperties
	f.rawJSON = json.RawMessage(data)
	return nil
}

func (f *FacebookAdsBudget) MarshalJSON() ([]byte, error) {
	type embed FacebookAdsBudget
	var marshaler = struct {
		embed
	}{
		embed: embed(*f),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, f.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (f *FacebookAdsBudget) String() string {
	if f == nil {
		return "<nil>"
	}
	if len(f.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(f.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(f); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", f)
}

var (
	facebookAdsChannelFieldFbPlacementAudience = big.NewInt(1 << 0)
	facebookAdsChannelFieldFbPlacementFeed     = big.NewInt(1 << 1)
	facebookAdsChannelFieldIgPlacementFeed     = big.NewInt(1 << 2)
)

// Channel settings
type FacebookAdsChannel struct {
	// Is this for facebook audience
	FbPlacementAudience *bool `json:"fb_placement_audience,omitempty" url:"fb_placement_audience,omitempty"`
	// Is this for facebook feed
	FbPlacementFeed *bool `json:"fb_placement_feed,omitempty" url:"fb_placement_feed,omitempty"`
	// Is this for instagram feed
	IgPlacementFeed *bool `json:"ig_placement_feed,omitempty" url:"ig_placement_feed,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (f *FacebookAdsChannel) GetFbPlacementAudience() *bool {
	if f == nil {
		return nil
	}
	return f.FbPlacementAudience
}

func (f *FacebookAdsChannel) GetFbPlacementFeed() *bool {
	if f == nil {
		return nil
	}
	return f.FbPlacementFeed
}

func (f *FacebookAdsChannel) GetIgPlacementFeed() *bool {
	if f == nil {
		return nil
	}
	return f.IgPlacementFeed
}

func (f *FacebookAdsChannel) GetExtraProperties() map[string]interface{} {
	if f == nil {
		return nil
	}
	return f.extraProperties
}

func (f *FacebookAdsChannel) require(field *big.Int) {
	next := new(big.Int)
	if f.explicitFields != nil {
		next.Set(f.explicitFields)
	}
	next.Or(next, field)
	f.explicitFields = next
}

// SetFbPlacementAudience sets the FbPlacementAudience field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsChannel) SetFbPlacementAudience(fbPlacementAudience *bool) {
	f.FbPlacementAudience = fbPlacementAudience
	f.require(facebookAdsChannelFieldFbPlacementAudience)
}

// SetFbPlacementFeed sets the FbPlacementFeed field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsChannel) SetFbPlacementFeed(fbPlacementFeed *bool) {
	f.FbPlacementFeed = fbPlacementFeed
	f.require(facebookAdsChannelFieldFbPlacementFeed)
}

// SetIgPlacementFeed sets the IgPlacementFeed field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsChannel) SetIgPlacementFeed(igPlacementFeed *bool) {
	f.IgPlacementFeed = igPlacementFeed
	f.require(facebookAdsChannelFieldIgPlacementFeed)
}

func (f *FacebookAdsChannel) UnmarshalJSON(data []byte) error {
	type unmarshaler FacebookAdsChannel
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*f = FacebookAdsChannel(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *f)
	if err != nil {
		return err
	}
	f.extraProperties = extraProperties
	f.rawJSON = json.RawMessage(data)
	return nil
}

func (f *FacebookAdsChannel) MarshalJSON() ([]byte, error) {
	type embed FacebookAdsChannel
	var marshaler = struct {
		embed
	}{
		embed: embed(*f),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, f.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (f *FacebookAdsChannel) String() string {
	if f == nil {
		return "<nil>"
	}
	if len(f.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(f.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(f); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", f)
}

var (
	facebookAdsContentFieldAttachments  = big.NewInt(1 << 0)
	facebookAdsContentFieldCallToAction = big.NewInt(1 << 1)
	facebookAdsContentFieldDescription  = big.NewInt(1 << 2)
	facebookAdsContentFieldImageURL     = big.NewInt(1 << 3)
	facebookAdsContentFieldLinkURL      = big.NewInt(1 << 4)
	facebookAdsContentFieldMessage      = big.NewInt(1 << 5)
	facebookAdsContentFieldTitle        = big.NewInt(1 << 6)
)

type FacebookAdsContent struct {
	Attachments  []*FacebookAdsContentAttachmentsItem `json:"attachments,omitempty" url:"attachments,omitempty"`
	CallToAction *string                              `json:"call_to_action,omitempty" url:"call_to_action,omitempty"`
	Description  *string                              `json:"description,omitempty" url:"description,omitempty"`
	ImageURL     *string                              `json:"image_url,omitempty" url:"image_url,omitempty"`
	LinkURL      *string                              `json:"link_url,omitempty" url:"link_url,omitempty"`
	Message      *string                              `json:"message,omitempty" url:"message,omitempty"`
	Title        *string                              `json:"title,omitempty" url:"title,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (f *FacebookAdsContent) GetAttachments() []*FacebookAdsContentAttachmentsItem {
	if f == nil {
		return nil
	}
	return f.Attachments
}

func (f *FacebookAdsContent) GetCallToAction() *string {
	if f == nil {
		return nil
	}
	return f.CallToAction
}

func (f *FacebookAdsContent) GetDescription() *string {
	if f == nil {
		return nil
	}
	return f.Description
}

func (f *FacebookAdsContent) GetImageURL() *string {
	if f == nil {
		return nil
	}
	return f.ImageURL
}

func (f *FacebookAdsContent) GetLinkURL() *string {
	if f == nil {
		return nil
	}
	return f.LinkURL
}

func (f *FacebookAdsContent) GetMessage() *string {
	if f == nil {
		return nil
	}
	return f.Message
}

func (f *FacebookAdsContent) GetTitle() *string {
	if f == nil {
		return nil
	}
	return f.Title
}

func (f *FacebookAdsContent) GetExtraProperties() map[string]interface{} {
	if f == nil {
		return nil
	}
	return f.extraProperties
}

func (f *FacebookAdsContent) require(field *big.Int) {
	next := new(big.Int)
	if f.explicitFields != nil {
		next.Set(f.explicitFields)
	}
	next.Or(next, field)
	f.explicitFields = next
}

// SetAttachments sets the Attachments field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsContent) SetAttachments(attachments []*FacebookAdsContentAttachmentsItem) {
	f.Attachments = attachments
	f.require(facebookAdsContentFieldAttachments)
}

// SetCallToAction sets the CallToAction field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsContent) SetCallToAction(callToAction *string) {
	f.CallToAction = callToAction
	f.require(facebookAdsContentFieldCallToAction)
}

// SetDescription sets the Description field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsContent) SetDescription(description *string) {
	f.Description = description
	f.require(facebookAdsContentFieldDescription)
}

// SetImageURL sets the ImageURL field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsContent) SetImageURL(imageURL *string) {
	f.ImageURL = imageURL
	f.require(facebookAdsContentFieldImageURL)
}

// SetLinkURL sets the LinkURL field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsContent) SetLinkURL(linkURL *string) {
	f.LinkURL = linkURL
	f.require(facebookAdsContentFieldLinkURL)
}

// SetMessage sets the Message field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsContent) SetMessage(message *string) {
	f.Message = message
	f.require(facebookAdsContentFieldMessage)
}

// SetTitle sets the Title field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsContent) SetTitle(title *string) {
	f.Title = title
	f.require(facebookAdsContentFieldTitle)
}

func (f *FacebookAdsContent) UnmarshalJSON(data []byte) error {
	type unmarshaler FacebookAdsContent
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*f = FacebookAdsContent(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *f)
	if err != nil {
		return err
	}
	f.extraProperties = extraProperties
	f.rawJSON = json.RawMessage(data)
	return nil
}

func (f *FacebookAdsContent) MarshalJSON() ([]byte, error) {
	type embed FacebookAdsContent
	var marshaler = struct {
		embed
	}{
		embed: embed(*f),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, f.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (f *FacebookAdsContent) String() string {
	if f == nil {
		return "<nil>"
	}
	if len(f.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(f.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(f); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", f)
}

var (
	facebookAdsContentAttachmentsItemFieldCallToAction = big.NewInt(1 << 0)
	facebookAdsContentAttachmentsItemFieldDescription  = big.NewInt(1 << 1)
	facebookAdsContentAttachmentsItemFieldImageURL     = big.NewInt(1 << 2)
	facebookAdsContentAttachmentsItemFieldLinkURL      = big.NewInt(1 << 3)
	facebookAdsContentAttachmentsItemFieldName         = big.NewInt(1 << 4)
)

type FacebookAdsContentAttachmentsItem struct {
	CallToAction *string `json:"call_to_action,omitempty" url:"call_to_action,omitempty"`
	Description  *string `json:"description,omitempty" url:"description,omitempty"`
	ImageURL     *string `json:"image_url,omitempty" url:"image_url,omitempty"`
	LinkURL      *string `json:"link_url,omitempty" url:"link_url,omitempty"`
	Name         *string `json:"name,omitempty" url:"name,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (f *FacebookAdsContentAttachmentsItem) GetCallToAction() *string {
	if f == nil {
		return nil
	}
	return f.CallToAction
}

func (f *FacebookAdsContentAttachmentsItem) GetDescription() *string {
	if f == nil {
		return nil
	}
	return f.Description
}

func (f *FacebookAdsContentAttachmentsItem) GetImageURL() *string {
	if f == nil {
		return nil
	}
	return f.ImageURL
}

func (f *FacebookAdsContentAttachmentsItem) GetLinkURL() *string {
	if f == nil {
		return nil
	}
	return f.LinkURL
}

func (f *FacebookAdsContentAttachmentsItem) GetName() *string {
	if f == nil {
		return nil
	}
	return f.Name
}

func (f *FacebookAdsContentAttachmentsItem) GetExtraProperties() map[string]interface{} {
	if f == nil {
		return nil
	}
	return f.extraProperties
}

func (f *FacebookAdsContentAttachmentsItem) require(field *big.Int) {
	next := new(big.Int)
	if f.explicitFields != nil {
		next.Set(f.explicitFields)
	}
	next.Or(next, field)
	f.explicitFields = next
}

// SetCallToAction sets the CallToAction field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsContentAttachmentsItem) SetCallToAction(callToAction *string) {
	f.CallToAction = callToAction
	f.require(facebookAdsContentAttachmentsItemFieldCallToAction)
}

// SetDescription sets the Description field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsContentAttachmentsItem) SetDescription(description *string) {
	f.Description = description
	f.require(facebookAdsContentAttachmentsItemFieldDescription)
}

// SetImageURL sets the ImageURL field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsContentAttachmentsItem) SetImageURL(imageURL *string) {
	f.ImageURL = imageURL
	f.require(facebookAdsContentAttachmentsItemFieldImageURL)
}

// SetLinkURL sets the LinkURL field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsContentAttachmentsItem) SetLinkURL(linkURL *string) {
	f.LinkURL = linkURL
	f.require(facebookAdsContentAttachmentsItemFieldLinkURL)
}

// SetName sets the Name field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsContentAttachmentsItem) SetName(name *string) {
	f.Name = name
	f.require(facebookAdsContentAttachmentsItemFieldName)
}

func (f *FacebookAdsContentAttachmentsItem) UnmarshalJSON(data []byte) error {
	type unmarshaler FacebookAdsContentAttachmentsItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*f = FacebookAdsContentAttachmentsItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *f)
	if err != nil {
		return err
	}
	f.extraProperties = extraProperties
	f.rawJSON = json.RawMessage(data)
	return nil
}

func (f *FacebookAdsContentAttachmentsItem) MarshalJSON() ([]byte, error) {
	type embed FacebookAdsContentAttachmentsItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*f),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, f.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (f *FacebookAdsContentAttachmentsItem) String() string {
	if f == nil {
		return "<nil>"
	}
	if len(f.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(f.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(f); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", f)
}

var (
	facebookAdsFeedbackFieldAudience   = big.NewInt(1 << 0)
	facebookAdsFeedbackFieldBudget     = big.NewInt(1 << 1)
	facebookAdsFeedbackFieldCompliance = big.NewInt(1 << 2)
	facebookAdsFeedbackFieldContent    = big.NewInt(1 << 3)
)

// Check if this ad is connected to a facebook page
type FacebookAdsFeedback struct {
	// Feedback regarding the audience of this Ad.
	Audience *string `json:"audience,omitempty" url:"audience,omitempty"`
	// Feedback regarding the budget of this Ad.
	Budget *string `json:"budget,omitempty" url:"budget,omitempty"`
	// Feedback regarding the compliance of this Ad.
	Compliance *string `json:"compliance,omitempty" url:"compliance,omitempty"`
	// Feedback regarding the content of this Ad.
	Content *string `json:"content,omitempty" url:"content,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (f *FacebookAdsFeedback) GetAudience() *string {
	if f == nil {
		return nil
	}
	return f.Audience
}

func (f *FacebookAdsFeedback) GetBudget() *string {
	if f == nil {
		return nil
	}
	return f.Budget
}

func (f *FacebookAdsFeedback) GetCompliance() *string {
	if f == nil {
		return nil
	}
	return f.Compliance
}

func (f *FacebookAdsFeedback) GetContent() *string {
	if f == nil {
		return nil
	}
	return f.Content
}

func (f *FacebookAdsFeedback) GetExtraProperties() map[string]interface{} {
	if f == nil {
		return nil
	}
	return f.extraProperties
}

func (f *FacebookAdsFeedback) require(field *big.Int) {
	next := new(big.Int)
	if f.explicitFields != nil {
		next.Set(f.explicitFields)
	}
	next.Or(next, field)
	f.explicitFields = next
}

// SetAudience sets the Audience field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsFeedback) SetAudience(audience *string) {
	f.Audience = audience
	f.require(facebookAdsFeedbackFieldAudience)
}

// SetBudget sets the Budget field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsFeedback) SetBudget(budget *string) {
	f.Budget = budget
	f.require(facebookAdsFeedbackFieldBudget)
}

// SetCompliance sets the Compliance field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsFeedback) SetCompliance(compliance *string) {
	f.Compliance = compliance
	f.require(facebookAdsFeedbackFieldCompliance)
}

// SetContent sets the Content field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsFeedback) SetContent(content *string) {
	f.Content = content
	f.require(facebookAdsFeedbackFieldContent)
}

func (f *FacebookAdsFeedback) UnmarshalJSON(data []byte) error {
	type unmarshaler FacebookAdsFeedback
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*f = FacebookAdsFeedback(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *f)
	if err != nil {
		return err
	}
	f.extraProperties = extraProperties
	f.rawJSON = json.RawMessage(data)
	return nil
}

func (f *FacebookAdsFeedback) MarshalJSON() ([]byte, error) {
	type embed FacebookAdsFeedback
	var marshaler = struct {
		embed
	}{
		embed: embed(*f),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, f.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (f *FacebookAdsFeedback) String() string {
	if f == nil {
		return "<nil>"
	}
	if len(f.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(f.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(f); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", f)
}

var (
	facebookAdsLinksItemFieldHref         = big.NewInt(1 << 0)
	facebookAdsLinksItemFieldMethod       = big.NewInt(1 << 1)
	facebookAdsLinksItemFieldRel          = big.NewInt(1 << 2)
	facebookAdsLinksItemFieldSchema       = big.NewInt(1 << 3)
	facebookAdsLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type FacebookAdsLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *FacebookAdsLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (f *FacebookAdsLinksItem) GetHref() *string {
	if f == nil {
		return nil
	}
	return f.Href
}

func (f *FacebookAdsLinksItem) GetMethod() *FacebookAdsLinksItemMethod {
	if f == nil {
		return nil
	}
	return f.Method
}

func (f *FacebookAdsLinksItem) GetRel() *string {
	if f == nil {
		return nil
	}
	return f.Rel
}

func (f *FacebookAdsLinksItem) GetSchema() *string {
	if f == nil {
		return nil
	}
	return f.Schema
}

func (f *FacebookAdsLinksItem) GetTargetSchema() *string {
	if f == nil {
		return nil
	}
	return f.TargetSchema
}

func (f *FacebookAdsLinksItem) GetExtraProperties() map[string]interface{} {
	if f == nil {
		return nil
	}
	return f.extraProperties
}

func (f *FacebookAdsLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if f.explicitFields != nil {
		next.Set(f.explicitFields)
	}
	next.Or(next, field)
	f.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsLinksItem) SetHref(href *string) {
	f.Href = href
	f.require(facebookAdsLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsLinksItem) SetMethod(method *FacebookAdsLinksItemMethod) {
	f.Method = method
	f.require(facebookAdsLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsLinksItem) SetRel(rel *string) {
	f.Rel = rel
	f.require(facebookAdsLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsLinksItem) SetSchema(schema *string) {
	f.Schema = schema
	f.require(facebookAdsLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsLinksItem) SetTargetSchema(targetSchema *string) {
	f.TargetSchema = targetSchema
	f.require(facebookAdsLinksItemFieldTargetSchema)
}

func (f *FacebookAdsLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler FacebookAdsLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*f = FacebookAdsLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *f)
	if err != nil {
		return err
	}
	f.extraProperties = extraProperties
	f.rawJSON = json.RawMessage(data)
	return nil
}

func (f *FacebookAdsLinksItem) MarshalJSON() ([]byte, error) {
	type embed FacebookAdsLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*f),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, f.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (f *FacebookAdsLinksItem) String() string {
	if f == nil {
		return "<nil>"
	}
	if len(f.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(f.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(f); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", f)
}

// The HTTP method that should be used when accessing the URL defined in 'href'.
type FacebookAdsLinksItemMethod string

const (
	FacebookAdsLinksItemMethodGet     FacebookAdsLinksItemMethod = "GET"
	FacebookAdsLinksItemMethodPost    FacebookAdsLinksItemMethod = "POST"
	FacebookAdsLinksItemMethodPut     FacebookAdsLinksItemMethod = "PUT"
	FacebookAdsLinksItemMethodPatch   FacebookAdsLinksItemMethod = "PATCH"
	FacebookAdsLinksItemMethodDelete  FacebookAdsLinksItemMethod = "DELETE"
	FacebookAdsLinksItemMethodOptions FacebookAdsLinksItemMethod = "OPTIONS"
	FacebookAdsLinksItemMethodHead    FacebookAdsLinksItemMethod = "HEAD"
)

func NewFacebookAdsLinksItemMethodFromString(s string) (FacebookAdsLinksItemMethod, error) {
	switch s {
	case "GET":
		return FacebookAdsLinksItemMethodGet, nil
	case "POST":
		return FacebookAdsLinksItemMethodPost, nil
	case "PUT":
		return FacebookAdsLinksItemMethodPut, nil
	case "PATCH":
		return FacebookAdsLinksItemMethodPatch, nil
	case "DELETE":
		return FacebookAdsLinksItemMethodDelete, nil
	case "OPTIONS":
		return FacebookAdsLinksItemMethodOptions, nil
	case "HEAD":
		return FacebookAdsLinksItemMethodHead, nil
	}
	var t FacebookAdsLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (f FacebookAdsLinksItemMethod) Ptr() *FacebookAdsLinksItemMethod {
	return &f
}

var (
	facebookAdsSiteFieldID   = big.NewInt(1 << 0)
	facebookAdsSiteFieldName = big.NewInt(1 << 1)
	facebookAdsSiteFieldURL  = big.NewInt(1 << 2)
)

// Connected Site
type FacebookAdsSite struct {
	// The ID of this connected site.
	ID *int `json:"id,omitempty" url:"id,omitempty"`
	// The name of the connected site
	Name *string `json:"name,omitempty" url:"name,omitempty"`
	// The URL for this connected site.
	URL *string `json:"url,omitempty" url:"url,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (f *FacebookAdsSite) GetID() *int {
	if f == nil {
		return nil
	}
	return f.ID
}

func (f *FacebookAdsSite) GetName() *string {
	if f == nil {
		return nil
	}
	return f.Name
}

func (f *FacebookAdsSite) GetURL() *string {
	if f == nil {
		return nil
	}
	return f.URL
}

func (f *FacebookAdsSite) GetExtraProperties() map[string]interface{} {
	if f == nil {
		return nil
	}
	return f.extraProperties
}

func (f *FacebookAdsSite) require(field *big.Int) {
	next := new(big.Int)
	if f.explicitFields != nil {
		next.Set(f.explicitFields)
	}
	next.Or(next, field)
	f.explicitFields = next
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsSite) SetID(id *int) {
	f.ID = id
	f.require(facebookAdsSiteFieldID)
}

// SetName sets the Name field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsSite) SetName(name *string) {
	f.Name = name
	f.require(facebookAdsSiteFieldName)
}

// SetURL sets the URL field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdsSite) SetURL(url *string) {
	f.URL = url
	f.require(facebookAdsSiteFieldURL)
}

func (f *FacebookAdsSite) UnmarshalJSON(data []byte) error {
	type unmarshaler FacebookAdsSite
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*f = FacebookAdsSite(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *f)
	if err != nil {
		return err
	}
	f.extraProperties = extraProperties
	f.rawJSON = json.RawMessage(data)
	return nil
}

func (f *FacebookAdsSite) MarshalJSON() ([]byte, error) {
	type embed FacebookAdsSite
	var marshaler = struct {
		embed
	}{
		embed: embed(*f),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, f.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (f *FacebookAdsSite) String() string {
	if f == nil {
		return "<nil>"
	}
	if len(f.rawJSON) > 0 {
		if value, err := internal.StringifyJSON(f.rawJSON); err == nil {
			return value
		}
	}
	if value, err := internal.StringifyJSON(f); err == nil {
		return value
	}
	return fmt.Sprintf("%#v", f)
}

type ListFacebookAdsRequestSortDir string

const (
	ListFacebookAdsRequestSortDirAsc  ListFacebookAdsRequestSortDir = "ASC"
	ListFacebookAdsRequestSortDirDesc ListFacebookAdsRequestSortDir = "DESC"
)

func NewListFacebookAdsRequestSortDirFromString(s string) (ListFacebookAdsRequestSortDir, error) {
	switch s {
	case "ASC":
		return ListFacebookAdsRequestSortDirAsc, nil
	case "DESC":
		return ListFacebookAdsRequestSortDirDesc, nil
	}
	var t ListFacebookAdsRequestSortDir
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListFacebookAdsRequestSortDir) Ptr() *ListFacebookAdsRequestSortDir {
	return &l
}

type ListFacebookAdsRequestSortField string

const (
	ListFacebookAdsRequestSortFieldCreatedAt ListFacebookAdsRequestSortField = "created_at"
	ListFacebookAdsRequestSortFieldUpdatedAt ListFacebookAdsRequestSortField = "updated_at"
	ListFacebookAdsRequestSortFieldEndTime   ListFacebookAdsRequestSortField = "end_time"
)

func NewListFacebookAdsRequestSortFieldFromString(s string) (ListFacebookAdsRequestSortField, error) {
	switch s {
	case "created_at":
		return ListFacebookAdsRequestSortFieldCreatedAt, nil
	case "updated_at":
		return ListFacebookAdsRequestSortFieldUpdatedAt, nil
	case "end_time":
		return ListFacebookAdsRequestSortFieldEndTime, nil
	}
	var t ListFacebookAdsRequestSortField
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListFacebookAdsRequestSortField) Ptr() *ListFacebookAdsRequestSortField {
	return &l
}

var (
	listFacebookAdsResponseFieldLinks       = big.NewInt(1 << 0)
	listFacebookAdsResponseFieldFacebookAds = big.NewInt(1 << 1)
	listFacebookAdsResponseFieldTotalItems  = big.NewInt(1 << 2)
)

// Contains an array of facebook ads.
type ListFacebookAdsResponse struct {
	// A list of link types and descriptions for the API schema documents.
	Links       []*ListFacebookAdsResponseLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	FacebookAds []*FacebookAds                      `json:"facebook_ads,omitempty" url:"facebook_ads,omitempty"`
	// The total number of items matching the query regardless of pagination.
	TotalItems *int `json:"total_items,omitempty" url:"total_items,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListFacebookAdsResponse) GetLinks() []*ListFacebookAdsResponseLinksItem {
	if l == nil {
		return nil
	}
	return l.Links
}

func (l *ListFacebookAdsResponse) GetFacebookAds() []*FacebookAds {
	if l == nil {
		return nil
	}
	return l.FacebookAds
}

func (l *ListFacebookAdsResponse) GetTotalItems() *int {
	if l == nil {
		return nil
	}
	return l.TotalItems
}

func (l *ListFacebookAdsResponse) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListFacebookAdsResponse) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFacebookAdsResponse) SetLinks(links []*ListFacebookAdsResponseLinksItem) {
	l.Links = links
	l.require(listFacebookAdsResponseFieldLinks)
}

// SetFacebookAds sets the FacebookAds field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFacebookAdsResponse) SetFacebookAds(facebookAds []*FacebookAds) {
	l.FacebookAds = facebookAds
	l.require(listFacebookAdsResponseFieldFacebookAds)
}

// SetTotalItems sets the TotalItems field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFacebookAdsResponse) SetTotalItems(totalItems *int) {
	l.TotalItems = totalItems
	l.require(listFacebookAdsResponseFieldTotalItems)
}

func (l *ListFacebookAdsResponse) UnmarshalJSON(data []byte) error {
	type unmarshaler ListFacebookAdsResponse
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListFacebookAdsResponse(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListFacebookAdsResponse) MarshalJSON() ([]byte, error) {
	type embed ListFacebookAdsResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListFacebookAdsResponse) String() string {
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
	listFacebookAdsResponseLinksItemFieldHref         = big.NewInt(1 << 0)
	listFacebookAdsResponseLinksItemFieldMethod       = big.NewInt(1 << 1)
	listFacebookAdsResponseLinksItemFieldRel          = big.NewInt(1 << 2)
	listFacebookAdsResponseLinksItemFieldSchema       = big.NewInt(1 << 3)
	listFacebookAdsResponseLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type ListFacebookAdsResponseLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *ListFacebookAdsResponseLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (l *ListFacebookAdsResponseLinksItem) GetHref() *string {
	if l == nil {
		return nil
	}
	return l.Href
}

func (l *ListFacebookAdsResponseLinksItem) GetMethod() *ListFacebookAdsResponseLinksItemMethod {
	if l == nil {
		return nil
	}
	return l.Method
}

func (l *ListFacebookAdsResponseLinksItem) GetRel() *string {
	if l == nil {
		return nil
	}
	return l.Rel
}

func (l *ListFacebookAdsResponseLinksItem) GetSchema() *string {
	if l == nil {
		return nil
	}
	return l.Schema
}

func (l *ListFacebookAdsResponseLinksItem) GetTargetSchema() *string {
	if l == nil {
		return nil
	}
	return l.TargetSchema
}

func (l *ListFacebookAdsResponseLinksItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListFacebookAdsResponseLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFacebookAdsResponseLinksItem) SetHref(href *string) {
	l.Href = href
	l.require(listFacebookAdsResponseLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFacebookAdsResponseLinksItem) SetMethod(method *ListFacebookAdsResponseLinksItemMethod) {
	l.Method = method
	l.require(listFacebookAdsResponseLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFacebookAdsResponseLinksItem) SetRel(rel *string) {
	l.Rel = rel
	l.require(listFacebookAdsResponseLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFacebookAdsResponseLinksItem) SetSchema(schema *string) {
	l.Schema = schema
	l.require(listFacebookAdsResponseLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFacebookAdsResponseLinksItem) SetTargetSchema(targetSchema *string) {
	l.TargetSchema = targetSchema
	l.require(listFacebookAdsResponseLinksItemFieldTargetSchema)
}

func (l *ListFacebookAdsResponseLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListFacebookAdsResponseLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListFacebookAdsResponseLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListFacebookAdsResponseLinksItem) MarshalJSON() ([]byte, error) {
	type embed ListFacebookAdsResponseLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListFacebookAdsResponseLinksItem) String() string {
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
type ListFacebookAdsResponseLinksItemMethod string

const (
	ListFacebookAdsResponseLinksItemMethodGet     ListFacebookAdsResponseLinksItemMethod = "GET"
	ListFacebookAdsResponseLinksItemMethodPost    ListFacebookAdsResponseLinksItemMethod = "POST"
	ListFacebookAdsResponseLinksItemMethodPut     ListFacebookAdsResponseLinksItemMethod = "PUT"
	ListFacebookAdsResponseLinksItemMethodPatch   ListFacebookAdsResponseLinksItemMethod = "PATCH"
	ListFacebookAdsResponseLinksItemMethodDelete  ListFacebookAdsResponseLinksItemMethod = "DELETE"
	ListFacebookAdsResponseLinksItemMethodOptions ListFacebookAdsResponseLinksItemMethod = "OPTIONS"
	ListFacebookAdsResponseLinksItemMethodHead    ListFacebookAdsResponseLinksItemMethod = "HEAD"
)

func NewListFacebookAdsResponseLinksItemMethodFromString(s string) (ListFacebookAdsResponseLinksItemMethod, error) {
	switch s {
	case "GET":
		return ListFacebookAdsResponseLinksItemMethodGet, nil
	case "POST":
		return ListFacebookAdsResponseLinksItemMethodPost, nil
	case "PUT":
		return ListFacebookAdsResponseLinksItemMethodPut, nil
	case "PATCH":
		return ListFacebookAdsResponseLinksItemMethodPatch, nil
	case "DELETE":
		return ListFacebookAdsResponseLinksItemMethodDelete, nil
	case "OPTIONS":
		return ListFacebookAdsResponseLinksItemMethodOptions, nil
	case "HEAD":
		return ListFacebookAdsResponseLinksItemMethodHead, nil
	}
	var t ListFacebookAdsResponseLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListFacebookAdsResponseLinksItemMethod) Ptr() *ListFacebookAdsResponseLinksItemMethod {
	return &l
}
