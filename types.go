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
	abTestingOptionsFieldFromNameA      = big.NewInt(1 << 0)
	abTestingOptionsFieldFromNameB      = big.NewInt(1 << 1)
	abTestingOptionsFieldPickWinner     = big.NewInt(1 << 2)
	abTestingOptionsFieldReplyEmailA    = big.NewInt(1 << 3)
	abTestingOptionsFieldReplyEmailB    = big.NewInt(1 << 4)
	abTestingOptionsFieldSendTimeA      = big.NewInt(1 << 5)
	abTestingOptionsFieldSendTimeB      = big.NewInt(1 << 6)
	abTestingOptionsFieldSendTimeWinner = big.NewInt(1 << 7)
	abTestingOptionsFieldSplitSize      = big.NewInt(1 << 8)
	abTestingOptionsFieldSplitTest      = big.NewInt(1 << 9)
	abTestingOptionsFieldSubjectA       = big.NewInt(1 << 10)
	abTestingOptionsFieldSubjectB       = big.NewInt(1 << 11)
	abTestingOptionsFieldWaitTime       = big.NewInt(1 << 12)
	abTestingOptionsFieldWaitUnits      = big.NewInt(1 << 13)
)

// [A/B Testing](https://mailchimp.com/help/about-ab-tests/) options for a campaign.
type AbTestingOptions struct {
	// For campaigns split on 'From Name', the name for Group A.
	FromNameA *string `json:"from_name_a,omitempty" url:"from_name_a,omitempty"`
	// For campaigns split on 'From Name', the name for Group B.
	FromNameB *string `json:"from_name_b,omitempty" url:"from_name_b,omitempty"`
	// How we should evaluate a winner. Based on 'opens', 'clicks', or 'manual'.
	PickWinner *AbTestingOptionsPickWinner `json:"pick_winner,omitempty" url:"pick_winner,omitempty"`
	// For campaigns split on 'From Name', the reply-to address for Group A.
	ReplyEmailA *string `json:"reply_email_a,omitempty" url:"reply_email_a,omitempty"`
	// For campaigns split on 'From Name', the reply-to address for Group B.
	ReplyEmailB *string `json:"reply_email_b,omitempty" url:"reply_email_b,omitempty"`
	// The send time for Group A.
	SendTimeA *time.Time `json:"send_time_a,omitempty" url:"send_time_a,omitempty"`
	// The send time for Group B.
	SendTimeB *time.Time `json:"send_time_b,omitempty" url:"send_time_b,omitempty"`
	// The send time for the winning version.
	SendTimeWinner *string `json:"send_time_winner,omitempty" url:"send_time_winner,omitempty"`
	// The size of the split groups. Campaigns split based on 'schedule' are forced to have a 50/50 split. Valid split integers are between 1-50.
	SplitSize *int `json:"split_size,omitempty" url:"split_size,omitempty"`
	// The type of AB split to run.
	SplitTest *AbTestingOptionsSplitTest `json:"split_test,omitempty" url:"split_test,omitempty"`
	// For campaigns split on 'Subject Line', the subject line for Group A.
	SubjectA *string `json:"subject_a,omitempty" url:"subject_a,omitempty"`
	// For campaigns split on 'Subject Line', the subject line for Group B.
	SubjectB *string `json:"subject_b,omitempty" url:"subject_b,omitempty"`
	// The amount of time to wait before picking a winner. This cannot be changed after a campaign is sent.
	WaitTime *int `json:"wait_time,omitempty" url:"wait_time,omitempty"`
	// How unit of time for measuring the winner ('hours' or 'days'). This cannot be changed after a campaign is sent.
	WaitUnits *AbTestingOptionsWaitUnits `json:"wait_units,omitempty" url:"wait_units,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (a *AbTestingOptions) GetFromNameA() *string {
	if a == nil {
		return nil
	}
	return a.FromNameA
}

func (a *AbTestingOptions) GetFromNameB() *string {
	if a == nil {
		return nil
	}
	return a.FromNameB
}

func (a *AbTestingOptions) GetPickWinner() *AbTestingOptionsPickWinner {
	if a == nil {
		return nil
	}
	return a.PickWinner
}

func (a *AbTestingOptions) GetReplyEmailA() *string {
	if a == nil {
		return nil
	}
	return a.ReplyEmailA
}

func (a *AbTestingOptions) GetReplyEmailB() *string {
	if a == nil {
		return nil
	}
	return a.ReplyEmailB
}

func (a *AbTestingOptions) GetSendTimeA() *time.Time {
	if a == nil {
		return nil
	}
	return a.SendTimeA
}

func (a *AbTestingOptions) GetSendTimeB() *time.Time {
	if a == nil {
		return nil
	}
	return a.SendTimeB
}

func (a *AbTestingOptions) GetSendTimeWinner() *string {
	if a == nil {
		return nil
	}
	return a.SendTimeWinner
}

func (a *AbTestingOptions) GetSplitSize() *int {
	if a == nil {
		return nil
	}
	return a.SplitSize
}

func (a *AbTestingOptions) GetSplitTest() *AbTestingOptionsSplitTest {
	if a == nil {
		return nil
	}
	return a.SplitTest
}

func (a *AbTestingOptions) GetSubjectA() *string {
	if a == nil {
		return nil
	}
	return a.SubjectA
}

func (a *AbTestingOptions) GetSubjectB() *string {
	if a == nil {
		return nil
	}
	return a.SubjectB
}

func (a *AbTestingOptions) GetWaitTime() *int {
	if a == nil {
		return nil
	}
	return a.WaitTime
}

func (a *AbTestingOptions) GetWaitUnits() *AbTestingOptionsWaitUnits {
	if a == nil {
		return nil
	}
	return a.WaitUnits
}

func (a *AbTestingOptions) GetExtraProperties() map[string]interface{} {
	if a == nil {
		return nil
	}
	return a.extraProperties
}

func (a *AbTestingOptions) require(field *big.Int) {
	next := new(big.Int)
	if a.explicitFields != nil {
		next.Set(a.explicitFields)
	}
	next.Or(next, field)
	a.explicitFields = next
}

// SetFromNameA sets the FromNameA field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AbTestingOptions) SetFromNameA(fromNameA *string) {
	a.FromNameA = fromNameA
	a.require(abTestingOptionsFieldFromNameA)
}

// SetFromNameB sets the FromNameB field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AbTestingOptions) SetFromNameB(fromNameB *string) {
	a.FromNameB = fromNameB
	a.require(abTestingOptionsFieldFromNameB)
}

// SetPickWinner sets the PickWinner field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AbTestingOptions) SetPickWinner(pickWinner *AbTestingOptionsPickWinner) {
	a.PickWinner = pickWinner
	a.require(abTestingOptionsFieldPickWinner)
}

// SetReplyEmailA sets the ReplyEmailA field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AbTestingOptions) SetReplyEmailA(replyEmailA *string) {
	a.ReplyEmailA = replyEmailA
	a.require(abTestingOptionsFieldReplyEmailA)
}

// SetReplyEmailB sets the ReplyEmailB field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AbTestingOptions) SetReplyEmailB(replyEmailB *string) {
	a.ReplyEmailB = replyEmailB
	a.require(abTestingOptionsFieldReplyEmailB)
}

// SetSendTimeA sets the SendTimeA field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AbTestingOptions) SetSendTimeA(sendTimeA *time.Time) {
	a.SendTimeA = sendTimeA
	a.require(abTestingOptionsFieldSendTimeA)
}

// SetSendTimeB sets the SendTimeB field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AbTestingOptions) SetSendTimeB(sendTimeB *time.Time) {
	a.SendTimeB = sendTimeB
	a.require(abTestingOptionsFieldSendTimeB)
}

// SetSendTimeWinner sets the SendTimeWinner field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AbTestingOptions) SetSendTimeWinner(sendTimeWinner *string) {
	a.SendTimeWinner = sendTimeWinner
	a.require(abTestingOptionsFieldSendTimeWinner)
}

// SetSplitSize sets the SplitSize field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AbTestingOptions) SetSplitSize(splitSize *int) {
	a.SplitSize = splitSize
	a.require(abTestingOptionsFieldSplitSize)
}

// SetSplitTest sets the SplitTest field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AbTestingOptions) SetSplitTest(splitTest *AbTestingOptionsSplitTest) {
	a.SplitTest = splitTest
	a.require(abTestingOptionsFieldSplitTest)
}

// SetSubjectA sets the SubjectA field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AbTestingOptions) SetSubjectA(subjectA *string) {
	a.SubjectA = subjectA
	a.require(abTestingOptionsFieldSubjectA)
}

// SetSubjectB sets the SubjectB field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AbTestingOptions) SetSubjectB(subjectB *string) {
	a.SubjectB = subjectB
	a.require(abTestingOptionsFieldSubjectB)
}

// SetWaitTime sets the WaitTime field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AbTestingOptions) SetWaitTime(waitTime *int) {
	a.WaitTime = waitTime
	a.require(abTestingOptionsFieldWaitTime)
}

// SetWaitUnits sets the WaitUnits field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (a *AbTestingOptions) SetWaitUnits(waitUnits *AbTestingOptionsWaitUnits) {
	a.WaitUnits = waitUnits
	a.require(abTestingOptionsFieldWaitUnits)
}

func (a *AbTestingOptions) UnmarshalJSON(data []byte) error {
	type embed AbTestingOptions
	var unmarshaler = struct {
		embed
		SendTimeA *internal.DateTime `json:"send_time_a,omitempty"`
		SendTimeB *internal.DateTime `json:"send_time_b,omitempty"`
	}{
		embed: embed(*a),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*a = AbTestingOptions(unmarshaler.embed)
	a.SendTimeA = unmarshaler.SendTimeA.TimePtr()
	a.SendTimeB = unmarshaler.SendTimeB.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *a)
	if err != nil {
		return err
	}
	a.extraProperties = extraProperties
	a.rawJSON = json.RawMessage(data)
	return nil
}

func (a *AbTestingOptions) MarshalJSON() ([]byte, error) {
	type embed AbTestingOptions
	var marshaler = struct {
		embed
		SendTimeA *internal.DateTime `json:"send_time_a,omitempty"`
		SendTimeB *internal.DateTime `json:"send_time_b,omitempty"`
	}{
		embed:     embed(*a),
		SendTimeA: internal.NewOptionalDateTime(a.SendTimeA),
		SendTimeB: internal.NewOptionalDateTime(a.SendTimeB),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, a.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (a *AbTestingOptions) String() string {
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

// How we should evaluate a winner. Based on 'opens', 'clicks', or 'manual'.
type AbTestingOptionsPickWinner string

const (
	AbTestingOptionsPickWinnerOpens  AbTestingOptionsPickWinner = "opens"
	AbTestingOptionsPickWinnerClicks AbTestingOptionsPickWinner = "clicks"
	AbTestingOptionsPickWinnerManual AbTestingOptionsPickWinner = "manual"
)

func NewAbTestingOptionsPickWinnerFromString(s string) (AbTestingOptionsPickWinner, error) {
	switch s {
	case "opens":
		return AbTestingOptionsPickWinnerOpens, nil
	case "clicks":
		return AbTestingOptionsPickWinnerClicks, nil
	case "manual":
		return AbTestingOptionsPickWinnerManual, nil
	}
	var t AbTestingOptionsPickWinner
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (a AbTestingOptionsPickWinner) Ptr() *AbTestingOptionsPickWinner {
	return &a
}

// The type of AB split to run.
type AbTestingOptionsSplitTest string

const (
	AbTestingOptionsSplitTestSubject  AbTestingOptionsSplitTest = "subject"
	AbTestingOptionsSplitTestFromName AbTestingOptionsSplitTest = "from_name"
	AbTestingOptionsSplitTestSchedule AbTestingOptionsSplitTest = "schedule"
)

func NewAbTestingOptionsSplitTestFromString(s string) (AbTestingOptionsSplitTest, error) {
	switch s {
	case "subject":
		return AbTestingOptionsSplitTestSubject, nil
	case "from_name":
		return AbTestingOptionsSplitTestFromName, nil
	case "schedule":
		return AbTestingOptionsSplitTestSchedule, nil
	}
	var t AbTestingOptionsSplitTest
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (a AbTestingOptionsSplitTest) Ptr() *AbTestingOptionsSplitTest {
	return &a
}

// How unit of time for measuring the winner ('hours' or 'days'). This cannot be changed after a campaign is sent.
type AbTestingOptionsWaitUnits string

const (
	AbTestingOptionsWaitUnitsHours AbTestingOptionsWaitUnits = "hours"
	AbTestingOptionsWaitUnitsDays  AbTestingOptionsWaitUnits = "days"
)

func NewAbTestingOptionsWaitUnitsFromString(s string) (AbTestingOptionsWaitUnits, error) {
	switch s {
	case "hours":
		return AbTestingOptionsWaitUnitsHours, nil
	case "days":
		return AbTestingOptionsWaitUnitsDays, nil
	}
	var t AbTestingOptionsWaitUnits
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (a AbTestingOptionsWaitUnits) Ptr() *AbTestingOptionsWaitUnits {
	return &a
}

var (
	campaignFieldLinks             = big.NewInt(1 << 0)
	campaignFieldAbSplitOpts       = big.NewInt(1 << 1)
	campaignFieldArchiveURL        = big.NewInt(1 << 2)
	campaignFieldContentType       = big.NewInt(1 << 3)
	campaignFieldCreateTime        = big.NewInt(1 << 4)
	campaignFieldDeliveryStatus    = big.NewInt(1 << 5)
	campaignFieldEmailsSent        = big.NewInt(1 << 6)
	campaignFieldID                = big.NewInt(1 << 7)
	campaignFieldLongArchiveURL    = big.NewInt(1 << 8)
	campaignFieldNeedsBlockRefresh = big.NewInt(1 << 9)
	campaignFieldParentCampaignID  = big.NewInt(1 << 10)
	campaignFieldRecipients        = big.NewInt(1 << 11)
	campaignFieldReportSummary     = big.NewInt(1 << 12)
	campaignFieldResendable        = big.NewInt(1 << 13)
	campaignFieldRssOpts           = big.NewInt(1 << 14)
	campaignFieldSendTime          = big.NewInt(1 << 15)
	campaignFieldSettings          = big.NewInt(1 << 16)
	campaignFieldSocialCard        = big.NewInt(1 << 17)
	campaignFieldStatus            = big.NewInt(1 << 18)
	campaignFieldTracking          = big.NewInt(1 << 19)
	campaignFieldType              = big.NewInt(1 << 20)
	campaignFieldVariateSettings   = big.NewInt(1 << 21)
	campaignFieldWebID             = big.NewInt(1 << 22)
)

// A summary of an individual campaign's settings and content.
type Campaign struct {
	// A list of link types and descriptions for the API schema documents.
	Links       []*CampaignLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	AbSplitOpts *AbTestingOptions    `json:"ab_split_opts,omitempty" url:"ab_split_opts,omitempty"`
	// The link to the campaign's archive version.
	ArchiveURL *string `json:"archive_url,omitempty" url:"archive_url,omitempty"`
	// How the campaign's content is put together ('template', 'drag_and_drop', 'html', 'url').
	ContentType *string `json:"content_type,omitempty" url:"content_type,omitempty"`
	// The date and time the campaign was created in ISO 8601 format.
	CreateTime *time.Time `json:"create_time,omitempty" url:"create_time,omitempty"`
	// Updates on campaigns in the process of sending.
	DeliveryStatus *CampaignDeliveryStatus `json:"delivery_status,omitempty" url:"delivery_status,omitempty"`
	// The total number of emails sent for this campaign.
	EmailsSent *int `json:"emails_sent,omitempty" url:"emails_sent,omitempty"`
	// A string that uniquely identifies this campaign.
	ID *string `json:"id,omitempty" url:"id,omitempty"`
	// The original link to the campaign's archive version.
	LongArchiveURL *string `json:"long_archive_url,omitempty" url:"long_archive_url,omitempty"`
	// Determines if the campaign needs its blocks refreshed by opening the web-based campaign editor. Deprecated and will always return false.
	NeedsBlockRefresh *bool `json:"needs_block_refresh,omitempty" url:"needs_block_refresh,omitempty"`
	// If this campaign is the child of another campaign, this identifies the parent campaign. For Example, for RSS or Automation children.
	ParentCampaignID *string `json:"parent_campaign_id,omitempty" url:"parent_campaign_id,omitempty"`
	// List settings for the campaign.
	Recipients *CampaignRecipients `json:"recipients,omitempty" url:"recipients,omitempty"`
	// For sent campaigns, a summary of opens and clicks.
	ReportSummary *CampaignReportSummary `json:"report_summary,omitempty" url:"report_summary,omitempty"`
	// Determines if the campaign qualifies to be resent to non-openers.
	Resendable *bool `json:"resendable,omitempty" url:"resendable,omitempty"`
	// [RSS](https://mailchimp.com/help/share-your-blog-posts-with-mailchimp/) options for a campaign.
	RssOpts *CampaignRssOpts `json:"rss_opts,omitempty" url:"rss_opts,omitempty"`
	// The date and time a campaign was sent in ISO 8601 format.
	SendTime *time.Time `json:"send_time,omitempty" url:"send_time,omitempty"`
	// The settings for your campaign, including subject, from name, reply-to address, and more.
	Settings *CampaignSettings `json:"settings,omitempty" url:"settings,omitempty"`
	// The preview for the campaign, rendered by social networks like Facebook and Twitter. [Learn more](https://mailchimp.com/help/enable-and-customize-social-cards/).
	SocialCard *CampaignSocialCard `json:"social_card,omitempty" url:"social_card,omitempty"`
	// The current status of the campaign.
	Status   *CampaignStatus          `json:"status,omitempty" url:"status,omitempty"`
	Tracking *CampaignTrackingOptions `json:"tracking,omitempty" url:"tracking,omitempty"`
	// There are four types of [campaigns](https://mailchimp.com/help/getting-started-with-campaigns/) you can create in Mailchimp. A/B Split campaigns have been deprecated and variate campaigns should be used instead.
	Type CampaignType `json:"type" url:"type"`
	// The settings specific to A/B test campaigns.
	VariateSettings *CampaignVariateSettings `json:"variate_settings,omitempty" url:"variate_settings,omitempty"`
	// The ID used in the Mailchimp web application. View this campaign in your Mailchimp account at `https://{dc}.admin.mailchimp.com/campaigns/show/?id={web_id}`.
	WebID *int `json:"web_id,omitempty" url:"web_id,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *Campaign) GetLinks() []*CampaignLinksItem {
	if c == nil {
		return nil
	}
	return c.Links
}

func (c *Campaign) GetAbSplitOpts() *AbTestingOptions {
	if c == nil {
		return nil
	}
	return c.AbSplitOpts
}

func (c *Campaign) GetArchiveURL() *string {
	if c == nil {
		return nil
	}
	return c.ArchiveURL
}

func (c *Campaign) GetContentType() *string {
	if c == nil {
		return nil
	}
	return c.ContentType
}

func (c *Campaign) GetCreateTime() *time.Time {
	if c == nil {
		return nil
	}
	return c.CreateTime
}

func (c *Campaign) GetDeliveryStatus() *CampaignDeliveryStatus {
	if c == nil {
		return nil
	}
	return c.DeliveryStatus
}

func (c *Campaign) GetEmailsSent() *int {
	if c == nil {
		return nil
	}
	return c.EmailsSent
}

func (c *Campaign) GetID() *string {
	if c == nil {
		return nil
	}
	return c.ID
}

func (c *Campaign) GetLongArchiveURL() *string {
	if c == nil {
		return nil
	}
	return c.LongArchiveURL
}

func (c *Campaign) GetNeedsBlockRefresh() *bool {
	if c == nil {
		return nil
	}
	return c.NeedsBlockRefresh
}

func (c *Campaign) GetParentCampaignID() *string {
	if c == nil {
		return nil
	}
	return c.ParentCampaignID
}

func (c *Campaign) GetRecipients() *CampaignRecipients {
	if c == nil {
		return nil
	}
	return c.Recipients
}

func (c *Campaign) GetReportSummary() *CampaignReportSummary {
	if c == nil {
		return nil
	}
	return c.ReportSummary
}

func (c *Campaign) GetResendable() *bool {
	if c == nil {
		return nil
	}
	return c.Resendable
}

func (c *Campaign) GetRssOpts() *CampaignRssOpts {
	if c == nil {
		return nil
	}
	return c.RssOpts
}

func (c *Campaign) GetSendTime() *time.Time {
	if c == nil {
		return nil
	}
	return c.SendTime
}

func (c *Campaign) GetSettings() *CampaignSettings {
	if c == nil {
		return nil
	}
	return c.Settings
}

func (c *Campaign) GetSocialCard() *CampaignSocialCard {
	if c == nil {
		return nil
	}
	return c.SocialCard
}

func (c *Campaign) GetStatus() *CampaignStatus {
	if c == nil {
		return nil
	}
	return c.Status
}

func (c *Campaign) GetTracking() *CampaignTrackingOptions {
	if c == nil {
		return nil
	}
	return c.Tracking
}

func (c *Campaign) GetType() CampaignType {
	if c == nil {
		return ""
	}
	return c.Type
}

func (c *Campaign) GetVariateSettings() *CampaignVariateSettings {
	if c == nil {
		return nil
	}
	return c.VariateSettings
}

func (c *Campaign) GetWebID() *int {
	if c == nil {
		return nil
	}
	return c.WebID
}

func (c *Campaign) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *Campaign) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Campaign) SetLinks(links []*CampaignLinksItem) {
	c.Links = links
	c.require(campaignFieldLinks)
}

// SetAbSplitOpts sets the AbSplitOpts field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Campaign) SetAbSplitOpts(abSplitOpts *AbTestingOptions) {
	c.AbSplitOpts = abSplitOpts
	c.require(campaignFieldAbSplitOpts)
}

// SetArchiveURL sets the ArchiveURL field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Campaign) SetArchiveURL(archiveURL *string) {
	c.ArchiveURL = archiveURL
	c.require(campaignFieldArchiveURL)
}

// SetContentType sets the ContentType field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Campaign) SetContentType(contentType *string) {
	c.ContentType = contentType
	c.require(campaignFieldContentType)
}

// SetCreateTime sets the CreateTime field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Campaign) SetCreateTime(createTime *time.Time) {
	c.CreateTime = createTime
	c.require(campaignFieldCreateTime)
}

// SetDeliveryStatus sets the DeliveryStatus field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Campaign) SetDeliveryStatus(deliveryStatus *CampaignDeliveryStatus) {
	c.DeliveryStatus = deliveryStatus
	c.require(campaignFieldDeliveryStatus)
}

// SetEmailsSent sets the EmailsSent field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Campaign) SetEmailsSent(emailsSent *int) {
	c.EmailsSent = emailsSent
	c.require(campaignFieldEmailsSent)
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Campaign) SetID(id *string) {
	c.ID = id
	c.require(campaignFieldID)
}

// SetLongArchiveURL sets the LongArchiveURL field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Campaign) SetLongArchiveURL(longArchiveURL *string) {
	c.LongArchiveURL = longArchiveURL
	c.require(campaignFieldLongArchiveURL)
}

// SetNeedsBlockRefresh sets the NeedsBlockRefresh field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Campaign) SetNeedsBlockRefresh(needsBlockRefresh *bool) {
	c.NeedsBlockRefresh = needsBlockRefresh
	c.require(campaignFieldNeedsBlockRefresh)
}

// SetParentCampaignID sets the ParentCampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Campaign) SetParentCampaignID(parentCampaignID *string) {
	c.ParentCampaignID = parentCampaignID
	c.require(campaignFieldParentCampaignID)
}

// SetRecipients sets the Recipients field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Campaign) SetRecipients(recipients *CampaignRecipients) {
	c.Recipients = recipients
	c.require(campaignFieldRecipients)
}

// SetReportSummary sets the ReportSummary field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Campaign) SetReportSummary(reportSummary *CampaignReportSummary) {
	c.ReportSummary = reportSummary
	c.require(campaignFieldReportSummary)
}

// SetResendable sets the Resendable field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Campaign) SetResendable(resendable *bool) {
	c.Resendable = resendable
	c.require(campaignFieldResendable)
}

// SetRssOpts sets the RssOpts field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Campaign) SetRssOpts(rssOpts *CampaignRssOpts) {
	c.RssOpts = rssOpts
	c.require(campaignFieldRssOpts)
}

// SetSendTime sets the SendTime field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Campaign) SetSendTime(sendTime *time.Time) {
	c.SendTime = sendTime
	c.require(campaignFieldSendTime)
}

// SetSettings sets the Settings field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Campaign) SetSettings(settings *CampaignSettings) {
	c.Settings = settings
	c.require(campaignFieldSettings)
}

// SetSocialCard sets the SocialCard field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Campaign) SetSocialCard(socialCard *CampaignSocialCard) {
	c.SocialCard = socialCard
	c.require(campaignFieldSocialCard)
}

// SetStatus sets the Status field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Campaign) SetStatus(status *CampaignStatus) {
	c.Status = status
	c.require(campaignFieldStatus)
}

// SetTracking sets the Tracking field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Campaign) SetTracking(tracking *CampaignTrackingOptions) {
	c.Tracking = tracking
	c.require(campaignFieldTracking)
}

// SetType sets the Type field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Campaign) SetType(type_ CampaignType) {
	c.Type = type_
	c.require(campaignFieldType)
}

// SetVariateSettings sets the VariateSettings field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Campaign) SetVariateSettings(variateSettings *CampaignVariateSettings) {
	c.VariateSettings = variateSettings
	c.require(campaignFieldVariateSettings)
}

// SetWebID sets the WebID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Campaign) SetWebID(webID *int) {
	c.WebID = webID
	c.require(campaignFieldWebID)
}

func (c *Campaign) UnmarshalJSON(data []byte) error {
	type embed Campaign
	var unmarshaler = struct {
		embed
		CreateTime *internal.DateTime `json:"create_time,omitempty"`
		SendTime   *internal.DateTime `json:"send_time,omitempty"`
	}{
		embed: embed(*c),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*c = Campaign(unmarshaler.embed)
	c.CreateTime = unmarshaler.CreateTime.TimePtr()
	c.SendTime = unmarshaler.SendTime.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *Campaign) MarshalJSON() ([]byte, error) {
	type embed Campaign
	var marshaler = struct {
		embed
		CreateTime *internal.DateTime `json:"create_time,omitempty"`
		SendTime   *internal.DateTime `json:"send_time,omitempty"`
	}{
		embed:      embed(*c),
		CreateTime: internal.NewOptionalDateTime(c.CreateTime),
		SendTime:   internal.NewOptionalDateTime(c.SendTime),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *Campaign) String() string {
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
	campaignDeliveryStatusFieldCanCancel      = big.NewInt(1 << 0)
	campaignDeliveryStatusFieldEmailsCanceled = big.NewInt(1 << 1)
	campaignDeliveryStatusFieldEmailsSent     = big.NewInt(1 << 2)
	campaignDeliveryStatusFieldEnabled        = big.NewInt(1 << 3)
	campaignDeliveryStatusFieldStatus         = big.NewInt(1 << 4)
)

// Updates on campaigns in the process of sending.
type CampaignDeliveryStatus struct {
	// Whether a campaign send can be canceled.
	CanCancel *bool `json:"can_cancel,omitempty" url:"can_cancel,omitempty"`
	// The total number of emails canceled for this campaign.
	EmailsCanceled *int `json:"emails_canceled,omitempty" url:"emails_canceled,omitempty"`
	// The total number of emails confirmed sent for this campaign so far.
	EmailsSent *int `json:"emails_sent,omitempty" url:"emails_sent,omitempty"`
	// Whether Campaign Delivery Status is enabled for this account and campaign.
	Enabled *bool `json:"enabled,omitempty" url:"enabled,omitempty"`
	// The current state of a campaign delivery.
	Status *CampaignDeliveryStatusStatus `json:"status,omitempty" url:"status,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignDeliveryStatus) GetCanCancel() *bool {
	if c == nil {
		return nil
	}
	return c.CanCancel
}

func (c *CampaignDeliveryStatus) GetEmailsCanceled() *int {
	if c == nil {
		return nil
	}
	return c.EmailsCanceled
}

func (c *CampaignDeliveryStatus) GetEmailsSent() *int {
	if c == nil {
		return nil
	}
	return c.EmailsSent
}

func (c *CampaignDeliveryStatus) GetEnabled() *bool {
	if c == nil {
		return nil
	}
	return c.Enabled
}

func (c *CampaignDeliveryStatus) GetStatus() *CampaignDeliveryStatusStatus {
	if c == nil {
		return nil
	}
	return c.Status
}

func (c *CampaignDeliveryStatus) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignDeliveryStatus) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetCanCancel sets the CanCancel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignDeliveryStatus) SetCanCancel(canCancel *bool) {
	c.CanCancel = canCancel
	c.require(campaignDeliveryStatusFieldCanCancel)
}

// SetEmailsCanceled sets the EmailsCanceled field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignDeliveryStatus) SetEmailsCanceled(emailsCanceled *int) {
	c.EmailsCanceled = emailsCanceled
	c.require(campaignDeliveryStatusFieldEmailsCanceled)
}

// SetEmailsSent sets the EmailsSent field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignDeliveryStatus) SetEmailsSent(emailsSent *int) {
	c.EmailsSent = emailsSent
	c.require(campaignDeliveryStatusFieldEmailsSent)
}

// SetEnabled sets the Enabled field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignDeliveryStatus) SetEnabled(enabled *bool) {
	c.Enabled = enabled
	c.require(campaignDeliveryStatusFieldEnabled)
}

// SetStatus sets the Status field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignDeliveryStatus) SetStatus(status *CampaignDeliveryStatusStatus) {
	c.Status = status
	c.require(campaignDeliveryStatusFieldStatus)
}

func (c *CampaignDeliveryStatus) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignDeliveryStatus
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignDeliveryStatus(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignDeliveryStatus) MarshalJSON() ([]byte, error) {
	type embed CampaignDeliveryStatus
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignDeliveryStatus) String() string {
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
type CampaignDeliveryStatusStatus string

const (
	CampaignDeliveryStatusStatusDelivering CampaignDeliveryStatusStatus = "delivering"
	CampaignDeliveryStatusStatusDelivered  CampaignDeliveryStatusStatus = "delivered"
	CampaignDeliveryStatusStatusCanceling  CampaignDeliveryStatusStatus = "canceling"
	CampaignDeliveryStatusStatusCanceled   CampaignDeliveryStatusStatus = "canceled"
)

func NewCampaignDeliveryStatusStatusFromString(s string) (CampaignDeliveryStatusStatus, error) {
	switch s {
	case "delivering":
		return CampaignDeliveryStatusStatusDelivering, nil
	case "delivered":
		return CampaignDeliveryStatusStatusDelivered, nil
	case "canceling":
		return CampaignDeliveryStatusStatusCanceling, nil
	case "canceled":
		return CampaignDeliveryStatusStatusCanceled, nil
	}
	var t CampaignDeliveryStatusStatus
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (c CampaignDeliveryStatusStatus) Ptr() *CampaignDeliveryStatusStatus {
	return &c
}

var (
	campaignLinksItemFieldHref         = big.NewInt(1 << 0)
	campaignLinksItemFieldMethod       = big.NewInt(1 << 1)
	campaignLinksItemFieldRel          = big.NewInt(1 << 2)
	campaignLinksItemFieldSchema       = big.NewInt(1 << 3)
	campaignLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type CampaignLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *CampaignLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (c *CampaignLinksItem) GetHref() *string {
	if c == nil {
		return nil
	}
	return c.Href
}

func (c *CampaignLinksItem) GetMethod() *CampaignLinksItemMethod {
	if c == nil {
		return nil
	}
	return c.Method
}

func (c *CampaignLinksItem) GetRel() *string {
	if c == nil {
		return nil
	}
	return c.Rel
}

func (c *CampaignLinksItem) GetSchema() *string {
	if c == nil {
		return nil
	}
	return c.Schema
}

func (c *CampaignLinksItem) GetTargetSchema() *string {
	if c == nil {
		return nil
	}
	return c.TargetSchema
}

func (c *CampaignLinksItem) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignLinksItem) SetHref(href *string) {
	c.Href = href
	c.require(campaignLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignLinksItem) SetMethod(method *CampaignLinksItemMethod) {
	c.Method = method
	c.require(campaignLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignLinksItem) SetRel(rel *string) {
	c.Rel = rel
	c.require(campaignLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignLinksItem) SetSchema(schema *string) {
	c.Schema = schema
	c.require(campaignLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignLinksItem) SetTargetSchema(targetSchema *string) {
	c.TargetSchema = targetSchema
	c.require(campaignLinksItemFieldTargetSchema)
}

func (c *CampaignLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignLinksItem) MarshalJSON() ([]byte, error) {
	type embed CampaignLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignLinksItem) String() string {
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
type CampaignLinksItemMethod string

const (
	CampaignLinksItemMethodGet     CampaignLinksItemMethod = "GET"
	CampaignLinksItemMethodPost    CampaignLinksItemMethod = "POST"
	CampaignLinksItemMethodPut     CampaignLinksItemMethod = "PUT"
	CampaignLinksItemMethodPatch   CampaignLinksItemMethod = "PATCH"
	CampaignLinksItemMethodDelete  CampaignLinksItemMethod = "DELETE"
	CampaignLinksItemMethodOptions CampaignLinksItemMethod = "OPTIONS"
	CampaignLinksItemMethodHead    CampaignLinksItemMethod = "HEAD"
)

func NewCampaignLinksItemMethodFromString(s string) (CampaignLinksItemMethod, error) {
	switch s {
	case "GET":
		return CampaignLinksItemMethodGet, nil
	case "POST":
		return CampaignLinksItemMethodPost, nil
	case "PUT":
		return CampaignLinksItemMethodPut, nil
	case "PATCH":
		return CampaignLinksItemMethodPatch, nil
	case "DELETE":
		return CampaignLinksItemMethodDelete, nil
	case "OPTIONS":
		return CampaignLinksItemMethodOptions, nil
	case "HEAD":
		return CampaignLinksItemMethodHead, nil
	}
	var t CampaignLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (c CampaignLinksItemMethod) Ptr() *CampaignLinksItemMethod {
	return &c
}

var (
	campaignRecipientsFieldListID         = big.NewInt(1 << 0)
	campaignRecipientsFieldListName       = big.NewInt(1 << 1)
	campaignRecipientsFieldRecipientCount = big.NewInt(1 << 2)
	campaignRecipientsFieldSegmentOpts    = big.NewInt(1 << 3)
	campaignRecipientsFieldSegmentText    = big.NewInt(1 << 4)
	campaignRecipientsFieldSegments       = big.NewInt(1 << 5)
)

// List settings for the campaign.
type CampaignRecipients struct {
	// The unique list id.
	ListID string `json:"list_id" url:"list_id"`
	// The name of the list.
	ListName *string `json:"list_name,omitempty" url:"list_name,omitempty"`
	// Count of the recipients on the associated list. Formatted as an integer.
	RecipientCount *int `json:"recipient_count,omitempty" url:"recipient_count,omitempty"`
	// An object representing all segmentation options. This object should contain a `saved_segment_id` to use an existing segment, or you can create a new segment by including both `match` and `conditions` options.
	SegmentOpts *CampaignRecipientsSegmentOpts `json:"segment_opts,omitempty" url:"segment_opts,omitempty"`
	// A description of the [segment](https://mailchimp.com/help/save-and-manage-segments/) used for the campaign. Formatted as a string marked up with HTML.
	SegmentText *string `json:"segment_text,omitempty" url:"segment_text,omitempty"`
	// The segments the campaign is sent to or excludes.
	Segments *CampaignRecipientsSegments `json:"segments,omitempty" url:"segments,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignRecipients) GetListID() string {
	if c == nil {
		return ""
	}
	return c.ListID
}

func (c *CampaignRecipients) GetListName() *string {
	if c == nil {
		return nil
	}
	return c.ListName
}

func (c *CampaignRecipients) GetRecipientCount() *int {
	if c == nil {
		return nil
	}
	return c.RecipientCount
}

func (c *CampaignRecipients) GetSegmentOpts() *CampaignRecipientsSegmentOpts {
	if c == nil {
		return nil
	}
	return c.SegmentOpts
}

func (c *CampaignRecipients) GetSegmentText() *string {
	if c == nil {
		return nil
	}
	return c.SegmentText
}

func (c *CampaignRecipients) GetSegments() *CampaignRecipientsSegments {
	if c == nil {
		return nil
	}
	return c.Segments
}

func (c *CampaignRecipients) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignRecipients) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetListID sets the ListID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignRecipients) SetListID(listID string) {
	c.ListID = listID
	c.require(campaignRecipientsFieldListID)
}

// SetListName sets the ListName field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignRecipients) SetListName(listName *string) {
	c.ListName = listName
	c.require(campaignRecipientsFieldListName)
}

// SetRecipientCount sets the RecipientCount field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignRecipients) SetRecipientCount(recipientCount *int) {
	c.RecipientCount = recipientCount
	c.require(campaignRecipientsFieldRecipientCount)
}

// SetSegmentOpts sets the SegmentOpts field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignRecipients) SetSegmentOpts(segmentOpts *CampaignRecipientsSegmentOpts) {
	c.SegmentOpts = segmentOpts
	c.require(campaignRecipientsFieldSegmentOpts)
}

// SetSegmentText sets the SegmentText field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignRecipients) SetSegmentText(segmentText *string) {
	c.SegmentText = segmentText
	c.require(campaignRecipientsFieldSegmentText)
}

// SetSegments sets the Segments field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignRecipients) SetSegments(segments *CampaignRecipientsSegments) {
	c.Segments = segments
	c.require(campaignRecipientsFieldSegments)
}

func (c *CampaignRecipients) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignRecipients
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignRecipients(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignRecipients) MarshalJSON() ([]byte, error) {
	type embed CampaignRecipients
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignRecipients) String() string {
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
	campaignRecipientsSegmentOptsFieldConditions        = big.NewInt(1 << 0)
	campaignRecipientsSegmentOptsFieldMatch             = big.NewInt(1 << 1)
	campaignRecipientsSegmentOptsFieldPrebuiltSegmentID = big.NewInt(1 << 2)
	campaignRecipientsSegmentOptsFieldSavedSegmentID    = big.NewInt(1 << 3)
)

// An object representing all segmentation options. This object should contain a `saved_segment_id` to use an existing segment, or you can create a new segment by including both `match` and `conditions` options.
type CampaignRecipientsSegmentOpts struct {
	Conditions *SegmentType `json:"conditions,omitempty" url:"conditions,omitempty"`
	// Segment match type.
	Match *CampaignRecipientsSegmentOptsMatch `json:"match,omitempty" url:"match,omitempty"`
	// The prebuilt segment id, if a prebuilt segment has been designated for this campaign.
	PrebuiltSegmentID *string `json:"prebuilt_segment_id,omitempty" url:"prebuilt_segment_id,omitempty"`
	// The id for an existing saved segment.
	SavedSegmentID *CampaignRecipientsSegmentOptsSavedSegmentID `json:"saved_segment_id,omitempty" url:"saved_segment_id,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignRecipientsSegmentOpts) GetConditions() *SegmentType {
	if c == nil {
		return nil
	}
	return c.Conditions
}

func (c *CampaignRecipientsSegmentOpts) GetMatch() *CampaignRecipientsSegmentOptsMatch {
	if c == nil {
		return nil
	}
	return c.Match
}

func (c *CampaignRecipientsSegmentOpts) GetPrebuiltSegmentID() *string {
	if c == nil {
		return nil
	}
	return c.PrebuiltSegmentID
}

func (c *CampaignRecipientsSegmentOpts) GetSavedSegmentID() *CampaignRecipientsSegmentOptsSavedSegmentID {
	if c == nil {
		return nil
	}
	return c.SavedSegmentID
}

func (c *CampaignRecipientsSegmentOpts) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignRecipientsSegmentOpts) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetConditions sets the Conditions field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignRecipientsSegmentOpts) SetConditions(conditions *SegmentType) {
	c.Conditions = conditions
	c.require(campaignRecipientsSegmentOptsFieldConditions)
}

// SetMatch sets the Match field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignRecipientsSegmentOpts) SetMatch(match *CampaignRecipientsSegmentOptsMatch) {
	c.Match = match
	c.require(campaignRecipientsSegmentOptsFieldMatch)
}

// SetPrebuiltSegmentID sets the PrebuiltSegmentID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignRecipientsSegmentOpts) SetPrebuiltSegmentID(prebuiltSegmentID *string) {
	c.PrebuiltSegmentID = prebuiltSegmentID
	c.require(campaignRecipientsSegmentOptsFieldPrebuiltSegmentID)
}

// SetSavedSegmentID sets the SavedSegmentID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignRecipientsSegmentOpts) SetSavedSegmentID(savedSegmentID *CampaignRecipientsSegmentOptsSavedSegmentID) {
	c.SavedSegmentID = savedSegmentID
	c.require(campaignRecipientsSegmentOptsFieldSavedSegmentID)
}

func (c *CampaignRecipientsSegmentOpts) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignRecipientsSegmentOpts
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignRecipientsSegmentOpts(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignRecipientsSegmentOpts) MarshalJSON() ([]byte, error) {
	type embed CampaignRecipientsSegmentOpts
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignRecipientsSegmentOpts) String() string {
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

// Segment match type.
type CampaignRecipientsSegmentOptsMatch string

const (
	CampaignRecipientsSegmentOptsMatchAny CampaignRecipientsSegmentOptsMatch = "any"
	CampaignRecipientsSegmentOptsMatchAll CampaignRecipientsSegmentOptsMatch = "all"
)

func NewCampaignRecipientsSegmentOptsMatchFromString(s string) (CampaignRecipientsSegmentOptsMatch, error) {
	switch s {
	case "any":
		return CampaignRecipientsSegmentOptsMatchAny, nil
	case "all":
		return CampaignRecipientsSegmentOptsMatchAll, nil
	}
	var t CampaignRecipientsSegmentOptsMatch
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (c CampaignRecipientsSegmentOptsMatch) Ptr() *CampaignRecipientsSegmentOptsMatch {
	return &c
}

// The id for an existing saved segment.
type CampaignRecipientsSegmentOptsSavedSegmentID struct {
	Integer int
	String  string

	typ string
}

func (c *CampaignRecipientsSegmentOptsSavedSegmentID) GetInteger() int {
	if c == nil {
		return 0
	}
	return c.Integer
}

func (c *CampaignRecipientsSegmentOptsSavedSegmentID) GetString() string {
	if c == nil {
		return ""
	}
	return c.String
}

func (c *CampaignRecipientsSegmentOptsSavedSegmentID) UnmarshalJSON(data []byte) error {
	var valueInteger int
	if err := json.Unmarshal(data, &valueInteger); err == nil {
		c.typ = "Integer"
		c.Integer = valueInteger
		return nil
	}
	var valueString string
	if err := json.Unmarshal(data, &valueString); err == nil {
		c.typ = "String"
		c.String = valueString
		return nil
	}
	return fmt.Errorf("%s cannot be deserialized as a %T", data, c)
}

func (c CampaignRecipientsSegmentOptsSavedSegmentID) MarshalJSON() ([]byte, error) {
	if c.typ == "Integer" || c.Integer != 0 {
		return json.Marshal(c.Integer)
	}
	if c.typ == "String" || c.String != "" {
		return json.Marshal(c.String)
	}
	return nil, fmt.Errorf("type %T does not include a non-empty union type", c)
}

type CampaignRecipientsSegmentOptsSavedSegmentIDVisitor interface {
	VisitInteger(int) error
	VisitString(string) error
}

func (c *CampaignRecipientsSegmentOptsSavedSegmentID) Accept(visitor CampaignRecipientsSegmentOptsSavedSegmentIDVisitor) error {
	if c.typ == "Integer" || c.Integer != 0 {
		return visitor.VisitInteger(c.Integer)
	}
	if c.typ == "String" || c.String != "" {
		return visitor.VisitString(c.String)
	}
	return fmt.Errorf("type %T does not include a non-empty union type", c)
}

var (
	campaignRecipientsSegmentsFieldExcluded = big.NewInt(1 << 0)
	campaignRecipientsSegmentsFieldTargets  = big.NewInt(1 << 1)
)

// The segments the campaign is sent to or excludes.
type CampaignRecipientsSegments struct {
	// Segments whose contacts are excluded from the campaign's recipients.
	Excluded []*CampaignRecipientsSegmentsExcludedItem `json:"excluded,omitempty" url:"excluded,omitempty"`
	// Segments the campaign is sent to.
	Targets []*CampaignRecipientsSegmentsTargetsItem `json:"targets,omitempty" url:"targets,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignRecipientsSegments) GetExcluded() []*CampaignRecipientsSegmentsExcludedItem {
	if c == nil {
		return nil
	}
	return c.Excluded
}

func (c *CampaignRecipientsSegments) GetTargets() []*CampaignRecipientsSegmentsTargetsItem {
	if c == nil {
		return nil
	}
	return c.Targets
}

func (c *CampaignRecipientsSegments) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignRecipientsSegments) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetExcluded sets the Excluded field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignRecipientsSegments) SetExcluded(excluded []*CampaignRecipientsSegmentsExcludedItem) {
	c.Excluded = excluded
	c.require(campaignRecipientsSegmentsFieldExcluded)
}

// SetTargets sets the Targets field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignRecipientsSegments) SetTargets(targets []*CampaignRecipientsSegmentsTargetsItem) {
	c.Targets = targets
	c.require(campaignRecipientsSegmentsFieldTargets)
}

func (c *CampaignRecipientsSegments) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignRecipientsSegments
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignRecipientsSegments(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignRecipientsSegments) MarshalJSON() ([]byte, error) {
	type embed CampaignRecipientsSegments
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignRecipientsSegments) String() string {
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
	campaignRecipientsSegmentsExcludedItemFieldID   = big.NewInt(1 << 0)
	campaignRecipientsSegmentsExcludedItemFieldName = big.NewInt(1 << 1)
	campaignRecipientsSegmentsExcludedItemFieldType = big.NewInt(1 << 2)
)

type CampaignRecipientsSegmentsExcludedItem struct {
	// The id of the excluded segment. Advanced segments use their UUID, which can be sent back in a request; saved and static segments use their integer id as a string. Segments the API can only keep, such as `custom` conditions, have no id; send them back as listed to keep them.
	ID *string `json:"id,omitempty" url:"id,omitempty"`
	// The name of the excluded segment.
	Name *string `json:"name,omitempty" url:"name,omitempty"`
	// The kind of segment, such as `saved`, `static`, `saved_pro`, `prebuilt` or `external`.
	Type *string `json:"type,omitempty" url:"type,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignRecipientsSegmentsExcludedItem) GetID() *string {
	if c == nil {
		return nil
	}
	return c.ID
}

func (c *CampaignRecipientsSegmentsExcludedItem) GetName() *string {
	if c == nil {
		return nil
	}
	return c.Name
}

func (c *CampaignRecipientsSegmentsExcludedItem) GetType() *string {
	if c == nil {
		return nil
	}
	return c.Type
}

func (c *CampaignRecipientsSegmentsExcludedItem) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignRecipientsSegmentsExcludedItem) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignRecipientsSegmentsExcludedItem) SetID(id *string) {
	c.ID = id
	c.require(campaignRecipientsSegmentsExcludedItemFieldID)
}

// SetName sets the Name field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignRecipientsSegmentsExcludedItem) SetName(name *string) {
	c.Name = name
	c.require(campaignRecipientsSegmentsExcludedItemFieldName)
}

// SetType sets the Type field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignRecipientsSegmentsExcludedItem) SetType(type_ *string) {
	c.Type = type_
	c.require(campaignRecipientsSegmentsExcludedItemFieldType)
}

func (c *CampaignRecipientsSegmentsExcludedItem) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignRecipientsSegmentsExcludedItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignRecipientsSegmentsExcludedItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignRecipientsSegmentsExcludedItem) MarshalJSON() ([]byte, error) {
	type embed CampaignRecipientsSegmentsExcludedItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignRecipientsSegmentsExcludedItem) String() string {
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
	campaignRecipientsSegmentsTargetsItemFieldDefinition = big.NewInt(1 << 0)
	campaignRecipientsSegmentsTargetsItemFieldID         = big.NewInt(1 << 1)
	campaignRecipientsSegmentsTargetsItemFieldName       = big.NewInt(1 << 2)
	campaignRecipientsSegmentsTargetsItemFieldType       = big.NewInt(1 << 3)
)

type CampaignRecipientsSegmentsTargetsItem struct {
	// For `custom_pro` targets, the advanced conditions written for this campaign, in the shape Add Segment (`POST /3.0/segments`) takes, so they can be sent back unchanged. Other segments have an `id` instead.
	Definition map[string]any `json:"definition,omitempty" url:"definition,omitempty"`
	// The id of the segment. Advanced segments use their UUID, which can be sent back in a request; saved and static segments use their integer id as a string. Segments the API can only keep, such as `custom` conditions, have no id; send them back as listed to keep them.
	ID *string `json:"id,omitempty" url:"id,omitempty"`
	// The name of the segment.
	Name *string `json:"name,omitempty" url:"name,omitempty"`
	// The kind of segment, such as `saved`, `static`, `saved_pro`, `prebuilt`, `custom`, `custom_pro` or `external`.
	Type *string `json:"type,omitempty" url:"type,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignRecipientsSegmentsTargetsItem) GetDefinition() map[string]any {
	if c == nil {
		return nil
	}
	return c.Definition
}

func (c *CampaignRecipientsSegmentsTargetsItem) GetID() *string {
	if c == nil {
		return nil
	}
	return c.ID
}

func (c *CampaignRecipientsSegmentsTargetsItem) GetName() *string {
	if c == nil {
		return nil
	}
	return c.Name
}

func (c *CampaignRecipientsSegmentsTargetsItem) GetType() *string {
	if c == nil {
		return nil
	}
	return c.Type
}

func (c *CampaignRecipientsSegmentsTargetsItem) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignRecipientsSegmentsTargetsItem) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetDefinition sets the Definition field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignRecipientsSegmentsTargetsItem) SetDefinition(definition map[string]any) {
	c.Definition = definition
	c.require(campaignRecipientsSegmentsTargetsItemFieldDefinition)
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignRecipientsSegmentsTargetsItem) SetID(id *string) {
	c.ID = id
	c.require(campaignRecipientsSegmentsTargetsItemFieldID)
}

// SetName sets the Name field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignRecipientsSegmentsTargetsItem) SetName(name *string) {
	c.Name = name
	c.require(campaignRecipientsSegmentsTargetsItemFieldName)
}

// SetType sets the Type field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignRecipientsSegmentsTargetsItem) SetType(type_ *string) {
	c.Type = type_
	c.require(campaignRecipientsSegmentsTargetsItemFieldType)
}

func (c *CampaignRecipientsSegmentsTargetsItem) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignRecipientsSegmentsTargetsItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignRecipientsSegmentsTargetsItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignRecipientsSegmentsTargetsItem) MarshalJSON() ([]byte, error) {
	type embed CampaignRecipientsSegmentsTargetsItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignRecipientsSegmentsTargetsItem) String() string {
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
	campaignReportSummaryFieldClickRate        = big.NewInt(1 << 0)
	campaignReportSummaryFieldClicks           = big.NewInt(1 << 1)
	campaignReportSummaryFieldEcommerce        = big.NewInt(1 << 2)
	campaignReportSummaryFieldOpenRate         = big.NewInt(1 << 3)
	campaignReportSummaryFieldOpens            = big.NewInt(1 << 4)
	campaignReportSummaryFieldSubscriberClicks = big.NewInt(1 << 5)
	campaignReportSummaryFieldUniqueOpens      = big.NewInt(1 << 6)
)

// For sent campaigns, a summary of opens and clicks.
type CampaignReportSummary struct {
	// The number of unique clicks divided by the total number of successful deliveries.
	ClickRate *float64 `json:"click_rate,omitempty" url:"click_rate,omitempty"`
	// The total number of clicks for an campaign.
	Clicks *int `json:"clicks,omitempty" url:"clicks,omitempty"`
	// E-Commerce stats for a campaign.
	Ecommerce *CampaignReportSummaryEcommerce `json:"ecommerce,omitempty" url:"ecommerce,omitempty"`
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

func (c *CampaignReportSummary) GetClickRate() *float64 {
	if c == nil {
		return nil
	}
	return c.ClickRate
}

func (c *CampaignReportSummary) GetClicks() *int {
	if c == nil {
		return nil
	}
	return c.Clicks
}

func (c *CampaignReportSummary) GetEcommerce() *CampaignReportSummaryEcommerce {
	if c == nil {
		return nil
	}
	return c.Ecommerce
}

func (c *CampaignReportSummary) GetOpenRate() *float64 {
	if c == nil {
		return nil
	}
	return c.OpenRate
}

func (c *CampaignReportSummary) GetOpens() *int {
	if c == nil {
		return nil
	}
	return c.Opens
}

func (c *CampaignReportSummary) GetSubscriberClicks() *int {
	if c == nil {
		return nil
	}
	return c.SubscriberClicks
}

func (c *CampaignReportSummary) GetUniqueOpens() *int {
	if c == nil {
		return nil
	}
	return c.UniqueOpens
}

func (c *CampaignReportSummary) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignReportSummary) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetClickRate sets the ClickRate field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportSummary) SetClickRate(clickRate *float64) {
	c.ClickRate = clickRate
	c.require(campaignReportSummaryFieldClickRate)
}

// SetClicks sets the Clicks field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportSummary) SetClicks(clicks *int) {
	c.Clicks = clicks
	c.require(campaignReportSummaryFieldClicks)
}

// SetEcommerce sets the Ecommerce field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportSummary) SetEcommerce(ecommerce *CampaignReportSummaryEcommerce) {
	c.Ecommerce = ecommerce
	c.require(campaignReportSummaryFieldEcommerce)
}

// SetOpenRate sets the OpenRate field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportSummary) SetOpenRate(openRate *float64) {
	c.OpenRate = openRate
	c.require(campaignReportSummaryFieldOpenRate)
}

// SetOpens sets the Opens field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportSummary) SetOpens(opens *int) {
	c.Opens = opens
	c.require(campaignReportSummaryFieldOpens)
}

// SetSubscriberClicks sets the SubscriberClicks field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportSummary) SetSubscriberClicks(subscriberClicks *int) {
	c.SubscriberClicks = subscriberClicks
	c.require(campaignReportSummaryFieldSubscriberClicks)
}

// SetUniqueOpens sets the UniqueOpens field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportSummary) SetUniqueOpens(uniqueOpens *int) {
	c.UniqueOpens = uniqueOpens
	c.require(campaignReportSummaryFieldUniqueOpens)
}

func (c *CampaignReportSummary) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignReportSummary
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignReportSummary(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignReportSummary) MarshalJSON() ([]byte, error) {
	type embed CampaignReportSummary
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignReportSummary) String() string {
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
	campaignReportSummaryEcommerceFieldTotalOrders  = big.NewInt(1 << 0)
	campaignReportSummaryEcommerceFieldTotalRevenue = big.NewInt(1 << 1)
	campaignReportSummaryEcommerceFieldTotalSpent   = big.NewInt(1 << 2)
)

// E-Commerce stats for a campaign.
type CampaignReportSummaryEcommerce struct {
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

func (c *CampaignReportSummaryEcommerce) GetTotalOrders() *int {
	if c == nil {
		return nil
	}
	return c.TotalOrders
}

func (c *CampaignReportSummaryEcommerce) GetTotalRevenue() *float64 {
	if c == nil {
		return nil
	}
	return c.TotalRevenue
}

func (c *CampaignReportSummaryEcommerce) GetTotalSpent() *float64 {
	if c == nil {
		return nil
	}
	return c.TotalSpent
}

func (c *CampaignReportSummaryEcommerce) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignReportSummaryEcommerce) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetTotalOrders sets the TotalOrders field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportSummaryEcommerce) SetTotalOrders(totalOrders *int) {
	c.TotalOrders = totalOrders
	c.require(campaignReportSummaryEcommerceFieldTotalOrders)
}

// SetTotalRevenue sets the TotalRevenue field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportSummaryEcommerce) SetTotalRevenue(totalRevenue *float64) {
	c.TotalRevenue = totalRevenue
	c.require(campaignReportSummaryEcommerceFieldTotalRevenue)
}

// SetTotalSpent sets the TotalSpent field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignReportSummaryEcommerce) SetTotalSpent(totalSpent *float64) {
	c.TotalSpent = totalSpent
	c.require(campaignReportSummaryEcommerceFieldTotalSpent)
}

func (c *CampaignReportSummaryEcommerce) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignReportSummaryEcommerce
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignReportSummaryEcommerce(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignReportSummaryEcommerce) MarshalJSON() ([]byte, error) {
	type embed CampaignReportSummaryEcommerce
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignReportSummaryEcommerce) String() string {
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
	campaignRssOptsFieldConstrainRssImg = big.NewInt(1 << 0)
	campaignRssOptsFieldFeedURL         = big.NewInt(1 << 1)
	campaignRssOptsFieldFrequency       = big.NewInt(1 << 2)
	campaignRssOptsFieldLastSent        = big.NewInt(1 << 3)
	campaignRssOptsFieldSchedule        = big.NewInt(1 << 4)
)

// [RSS](https://mailchimp.com/help/share-your-blog-posts-with-mailchimp/) options for a campaign.
type CampaignRssOpts struct {
	// Whether to add CSS to images in the RSS feed to constrain their width in campaigns.
	ConstrainRssImg *bool `json:"constrain_rss_img,omitempty" url:"constrain_rss_img,omitempty"`
	// The URL for the RSS feed.
	FeedURL string `json:"feed_url" url:"feed_url"`
	// The frequency of the RSS Campaign.
	Frequency CampaignRssOptsFrequency `json:"frequency" url:"frequency"`
	// The date the campaign was last sent.
	LastSent *time.Time `json:"last_sent,omitempty" url:"last_sent,omitempty"`
	// The schedule for sending the RSS Campaign.
	Schedule *CampaignRssOptsSchedule `json:"schedule,omitempty" url:"schedule,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignRssOpts) GetConstrainRssImg() *bool {
	if c == nil {
		return nil
	}
	return c.ConstrainRssImg
}

func (c *CampaignRssOpts) GetFeedURL() string {
	if c == nil {
		return ""
	}
	return c.FeedURL
}

func (c *CampaignRssOpts) GetFrequency() CampaignRssOptsFrequency {
	if c == nil {
		return ""
	}
	return c.Frequency
}

func (c *CampaignRssOpts) GetLastSent() *time.Time {
	if c == nil {
		return nil
	}
	return c.LastSent
}

func (c *CampaignRssOpts) GetSchedule() *CampaignRssOptsSchedule {
	if c == nil {
		return nil
	}
	return c.Schedule
}

func (c *CampaignRssOpts) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignRssOpts) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetConstrainRssImg sets the ConstrainRssImg field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignRssOpts) SetConstrainRssImg(constrainRssImg *bool) {
	c.ConstrainRssImg = constrainRssImg
	c.require(campaignRssOptsFieldConstrainRssImg)
}

// SetFeedURL sets the FeedURL field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignRssOpts) SetFeedURL(feedURL string) {
	c.FeedURL = feedURL
	c.require(campaignRssOptsFieldFeedURL)
}

// SetFrequency sets the Frequency field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignRssOpts) SetFrequency(frequency CampaignRssOptsFrequency) {
	c.Frequency = frequency
	c.require(campaignRssOptsFieldFrequency)
}

// SetLastSent sets the LastSent field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignRssOpts) SetLastSent(lastSent *time.Time) {
	c.LastSent = lastSent
	c.require(campaignRssOptsFieldLastSent)
}

// SetSchedule sets the Schedule field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignRssOpts) SetSchedule(schedule *CampaignRssOptsSchedule) {
	c.Schedule = schedule
	c.require(campaignRssOptsFieldSchedule)
}

func (c *CampaignRssOpts) UnmarshalJSON(data []byte) error {
	type embed CampaignRssOpts
	var unmarshaler = struct {
		embed
		LastSent *internal.DateTime `json:"last_sent,omitempty"`
	}{
		embed: embed(*c),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*c = CampaignRssOpts(unmarshaler.embed)
	c.LastSent = unmarshaler.LastSent.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignRssOpts) MarshalJSON() ([]byte, error) {
	type embed CampaignRssOpts
	var marshaler = struct {
		embed
		LastSent *internal.DateTime `json:"last_sent,omitempty"`
	}{
		embed:    embed(*c),
		LastSent: internal.NewOptionalDateTime(c.LastSent),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignRssOpts) String() string {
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

// The frequency of the RSS Campaign.
type CampaignRssOptsFrequency string

const (
	CampaignRssOptsFrequencyDaily   CampaignRssOptsFrequency = "daily"
	CampaignRssOptsFrequencyWeekly  CampaignRssOptsFrequency = "weekly"
	CampaignRssOptsFrequencyMonthly CampaignRssOptsFrequency = "monthly"
)

func NewCampaignRssOptsFrequencyFromString(s string) (CampaignRssOptsFrequency, error) {
	switch s {
	case "daily":
		return CampaignRssOptsFrequencyDaily, nil
	case "weekly":
		return CampaignRssOptsFrequencyWeekly, nil
	case "monthly":
		return CampaignRssOptsFrequencyMonthly, nil
	}
	var t CampaignRssOptsFrequency
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (c CampaignRssOptsFrequency) Ptr() *CampaignRssOptsFrequency {
	return &c
}

var (
	campaignRssOptsScheduleFieldDailySend       = big.NewInt(1 << 0)
	campaignRssOptsScheduleFieldHour            = big.NewInt(1 << 1)
	campaignRssOptsScheduleFieldMonthlySendDate = big.NewInt(1 << 2)
	campaignRssOptsScheduleFieldWeeklySendDay   = big.NewInt(1 << 3)
)

// The schedule for sending the RSS Campaign.
type CampaignRssOptsSchedule struct {
	// The days of the week to send a daily RSS Campaign.
	DailySend *CampaignRssOptsScheduleDailySend `json:"daily_send,omitempty" url:"daily_send,omitempty"`
	// The hour to send the campaign in local time. Acceptable hours are 0-23. For example, '4' would be 4am in [your account's default time zone](https://mailchimp.com/help/set-account-details/).
	Hour *int `json:"hour,omitempty" url:"hour,omitempty"`
	// The day of the month to send a monthly RSS Campaign. Acceptable days are 0-31, where '0' is always the last day of a month. Months with fewer than the selected number of days will not have an RSS campaign sent out that day. For example, RSS Campaigns set to send on the 30th will not go out in February.
	MonthlySendDate *float64 `json:"monthly_send_date,omitempty" url:"monthly_send_date,omitempty"`
	// The day of the week to send a weekly RSS Campaign.
	WeeklySendDay *CampaignRssOptsScheduleWeeklySendDay `json:"weekly_send_day,omitempty" url:"weekly_send_day,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignRssOptsSchedule) GetDailySend() *CampaignRssOptsScheduleDailySend {
	if c == nil {
		return nil
	}
	return c.DailySend
}

func (c *CampaignRssOptsSchedule) GetHour() *int {
	if c == nil {
		return nil
	}
	return c.Hour
}

func (c *CampaignRssOptsSchedule) GetMonthlySendDate() *float64 {
	if c == nil {
		return nil
	}
	return c.MonthlySendDate
}

func (c *CampaignRssOptsSchedule) GetWeeklySendDay() *CampaignRssOptsScheduleWeeklySendDay {
	if c == nil {
		return nil
	}
	return c.WeeklySendDay
}

func (c *CampaignRssOptsSchedule) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignRssOptsSchedule) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetDailySend sets the DailySend field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignRssOptsSchedule) SetDailySend(dailySend *CampaignRssOptsScheduleDailySend) {
	c.DailySend = dailySend
	c.require(campaignRssOptsScheduleFieldDailySend)
}

// SetHour sets the Hour field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignRssOptsSchedule) SetHour(hour *int) {
	c.Hour = hour
	c.require(campaignRssOptsScheduleFieldHour)
}

// SetMonthlySendDate sets the MonthlySendDate field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignRssOptsSchedule) SetMonthlySendDate(monthlySendDate *float64) {
	c.MonthlySendDate = monthlySendDate
	c.require(campaignRssOptsScheduleFieldMonthlySendDate)
}

// SetWeeklySendDay sets the WeeklySendDay field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignRssOptsSchedule) SetWeeklySendDay(weeklySendDay *CampaignRssOptsScheduleWeeklySendDay) {
	c.WeeklySendDay = weeklySendDay
	c.require(campaignRssOptsScheduleFieldWeeklySendDay)
}

func (c *CampaignRssOptsSchedule) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignRssOptsSchedule
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignRssOptsSchedule(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignRssOptsSchedule) MarshalJSON() ([]byte, error) {
	type embed CampaignRssOptsSchedule
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignRssOptsSchedule) String() string {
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
	campaignRssOptsScheduleDailySendFieldFriday    = big.NewInt(1 << 0)
	campaignRssOptsScheduleDailySendFieldMonday    = big.NewInt(1 << 1)
	campaignRssOptsScheduleDailySendFieldSaturday  = big.NewInt(1 << 2)
	campaignRssOptsScheduleDailySendFieldSunday    = big.NewInt(1 << 3)
	campaignRssOptsScheduleDailySendFieldThursday  = big.NewInt(1 << 4)
	campaignRssOptsScheduleDailySendFieldTuesday   = big.NewInt(1 << 5)
	campaignRssOptsScheduleDailySendFieldWednesday = big.NewInt(1 << 6)
)

// The days of the week to send a daily RSS Campaign.
type CampaignRssOptsScheduleDailySend struct {
	// Sends the daily RSS Campaign on Fridays.
	Friday *bool `json:"friday,omitempty" url:"friday,omitempty"`
	// Sends the daily RSS Campaign on Mondays.
	Monday *bool `json:"monday,omitempty" url:"monday,omitempty"`
	// Sends the daily RSS Campaign on Saturdays.
	Saturday *bool `json:"saturday,omitempty" url:"saturday,omitempty"`
	// Sends the daily RSS Campaign on Sundays.
	Sunday *bool `json:"sunday,omitempty" url:"sunday,omitempty"`
	// Sends the daily RSS Campaign on Thursdays.
	Thursday *bool `json:"thursday,omitempty" url:"thursday,omitempty"`
	// Sends the daily RSS Campaign on Tuesdays.
	Tuesday *bool `json:"tuesday,omitempty" url:"tuesday,omitempty"`
	// Sends the daily RSS Campaign on Wednesdays.
	Wednesday *bool `json:"wednesday,omitempty" url:"wednesday,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignRssOptsScheduleDailySend) GetFriday() *bool {
	if c == nil {
		return nil
	}
	return c.Friday
}

func (c *CampaignRssOptsScheduleDailySend) GetMonday() *bool {
	if c == nil {
		return nil
	}
	return c.Monday
}

func (c *CampaignRssOptsScheduleDailySend) GetSaturday() *bool {
	if c == nil {
		return nil
	}
	return c.Saturday
}

func (c *CampaignRssOptsScheduleDailySend) GetSunday() *bool {
	if c == nil {
		return nil
	}
	return c.Sunday
}

func (c *CampaignRssOptsScheduleDailySend) GetThursday() *bool {
	if c == nil {
		return nil
	}
	return c.Thursday
}

func (c *CampaignRssOptsScheduleDailySend) GetTuesday() *bool {
	if c == nil {
		return nil
	}
	return c.Tuesday
}

func (c *CampaignRssOptsScheduleDailySend) GetWednesday() *bool {
	if c == nil {
		return nil
	}
	return c.Wednesday
}

func (c *CampaignRssOptsScheduleDailySend) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignRssOptsScheduleDailySend) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetFriday sets the Friday field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignRssOptsScheduleDailySend) SetFriday(friday *bool) {
	c.Friday = friday
	c.require(campaignRssOptsScheduleDailySendFieldFriday)
}

// SetMonday sets the Monday field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignRssOptsScheduleDailySend) SetMonday(monday *bool) {
	c.Monday = monday
	c.require(campaignRssOptsScheduleDailySendFieldMonday)
}

// SetSaturday sets the Saturday field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignRssOptsScheduleDailySend) SetSaturday(saturday *bool) {
	c.Saturday = saturday
	c.require(campaignRssOptsScheduleDailySendFieldSaturday)
}

// SetSunday sets the Sunday field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignRssOptsScheduleDailySend) SetSunday(sunday *bool) {
	c.Sunday = sunday
	c.require(campaignRssOptsScheduleDailySendFieldSunday)
}

// SetThursday sets the Thursday field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignRssOptsScheduleDailySend) SetThursday(thursday *bool) {
	c.Thursday = thursday
	c.require(campaignRssOptsScheduleDailySendFieldThursday)
}

// SetTuesday sets the Tuesday field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignRssOptsScheduleDailySend) SetTuesday(tuesday *bool) {
	c.Tuesday = tuesday
	c.require(campaignRssOptsScheduleDailySendFieldTuesday)
}

// SetWednesday sets the Wednesday field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignRssOptsScheduleDailySend) SetWednesday(wednesday *bool) {
	c.Wednesday = wednesday
	c.require(campaignRssOptsScheduleDailySendFieldWednesday)
}

func (c *CampaignRssOptsScheduleDailySend) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignRssOptsScheduleDailySend
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignRssOptsScheduleDailySend(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignRssOptsScheduleDailySend) MarshalJSON() ([]byte, error) {
	type embed CampaignRssOptsScheduleDailySend
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignRssOptsScheduleDailySend) String() string {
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

// The day of the week to send a weekly RSS Campaign.
type CampaignRssOptsScheduleWeeklySendDay string

const (
	CampaignRssOptsScheduleWeeklySendDaySunday    CampaignRssOptsScheduleWeeklySendDay = "sunday"
	CampaignRssOptsScheduleWeeklySendDayMonday    CampaignRssOptsScheduleWeeklySendDay = "monday"
	CampaignRssOptsScheduleWeeklySendDayTuesday   CampaignRssOptsScheduleWeeklySendDay = "tuesday"
	CampaignRssOptsScheduleWeeklySendDayWednesday CampaignRssOptsScheduleWeeklySendDay = "wednesday"
	CampaignRssOptsScheduleWeeklySendDayThursday  CampaignRssOptsScheduleWeeklySendDay = "thursday"
	CampaignRssOptsScheduleWeeklySendDayFriday    CampaignRssOptsScheduleWeeklySendDay = "friday"
	CampaignRssOptsScheduleWeeklySendDaySaturday  CampaignRssOptsScheduleWeeklySendDay = "saturday"
)

func NewCampaignRssOptsScheduleWeeklySendDayFromString(s string) (CampaignRssOptsScheduleWeeklySendDay, error) {
	switch s {
	case "sunday":
		return CampaignRssOptsScheduleWeeklySendDaySunday, nil
	case "monday":
		return CampaignRssOptsScheduleWeeklySendDayMonday, nil
	case "tuesday":
		return CampaignRssOptsScheduleWeeklySendDayTuesday, nil
	case "wednesday":
		return CampaignRssOptsScheduleWeeklySendDayWednesday, nil
	case "thursday":
		return CampaignRssOptsScheduleWeeklySendDayThursday, nil
	case "friday":
		return CampaignRssOptsScheduleWeeklySendDayFriday, nil
	case "saturday":
		return CampaignRssOptsScheduleWeeklySendDaySaturday, nil
	}
	var t CampaignRssOptsScheduleWeeklySendDay
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (c CampaignRssOptsScheduleWeeklySendDay) Ptr() *CampaignRssOptsScheduleWeeklySendDay {
	return &c
}

var (
	campaignSettingsFieldAuthenticate    = big.NewInt(1 << 0)
	campaignSettingsFieldAutoFbPost      = big.NewInt(1 << 1)
	campaignSettingsFieldAutoFooter      = big.NewInt(1 << 2)
	campaignSettingsFieldAutoTweet       = big.NewInt(1 << 3)
	campaignSettingsFieldDragAndDrop     = big.NewInt(1 << 4)
	campaignSettingsFieldFbComments      = big.NewInt(1 << 5)
	campaignSettingsFieldFolderID        = big.NewInt(1 << 6)
	campaignSettingsFieldFromName        = big.NewInt(1 << 7)
	campaignSettingsFieldInlineCSS       = big.NewInt(1 << 8)
	campaignSettingsFieldPreviewText     = big.NewInt(1 << 9)
	campaignSettingsFieldReplyTo         = big.NewInt(1 << 10)
	campaignSettingsFieldSubjectLine     = big.NewInt(1 << 11)
	campaignSettingsFieldTemplateID      = big.NewInt(1 << 12)
	campaignSettingsFieldTimewarp        = big.NewInt(1 << 13)
	campaignSettingsFieldTitle           = big.NewInt(1 << 14)
	campaignSettingsFieldToName          = big.NewInt(1 << 15)
	campaignSettingsFieldUseConversation = big.NewInt(1 << 16)
)

// The settings for your campaign, including subject, from name, reply-to address, and more.
type CampaignSettings struct {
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
	// If the campaign is listed in a folder, the id for that folder.
	FolderID *string `json:"folder_id,omitempty" url:"folder_id,omitempty"`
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
	// Send this campaign using [Timewarp](https://mailchimp.com/help/use-timewarp/).
	Timewarp *bool `json:"timewarp,omitempty" url:"timewarp,omitempty"`
	// The title of the campaign.
	Title *string `json:"title,omitempty" url:"title,omitempty"`
	// The campaign's custom 'To' name. Typically the first name [audience field](https://mailchimp.com/help/getting-started-with-merge-tags/).
	ToName *string `json:"to_name,omitempty" url:"to_name,omitempty"`
	// Use Mailchimp Conversation feature to manage replies.
	UseConversation *bool `json:"use_conversation,omitempty" url:"use_conversation,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignSettings) GetAuthenticate() *bool {
	if c == nil {
		return nil
	}
	return c.Authenticate
}

func (c *CampaignSettings) GetAutoFbPost() []string {
	if c == nil {
		return nil
	}
	return c.AutoFbPost
}

func (c *CampaignSettings) GetAutoFooter() *bool {
	if c == nil {
		return nil
	}
	return c.AutoFooter
}

func (c *CampaignSettings) GetAutoTweet() *bool {
	if c == nil {
		return nil
	}
	return c.AutoTweet
}

func (c *CampaignSettings) GetDragAndDrop() *bool {
	if c == nil {
		return nil
	}
	return c.DragAndDrop
}

func (c *CampaignSettings) GetFbComments() *bool {
	if c == nil {
		return nil
	}
	return c.FbComments
}

func (c *CampaignSettings) GetFolderID() *string {
	if c == nil {
		return nil
	}
	return c.FolderID
}

func (c *CampaignSettings) GetFromName() *string {
	if c == nil {
		return nil
	}
	return c.FromName
}

func (c *CampaignSettings) GetInlineCSS() *bool {
	if c == nil {
		return nil
	}
	return c.InlineCSS
}

func (c *CampaignSettings) GetPreviewText() *string {
	if c == nil {
		return nil
	}
	return c.PreviewText
}

func (c *CampaignSettings) GetReplyTo() *string {
	if c == nil {
		return nil
	}
	return c.ReplyTo
}

func (c *CampaignSettings) GetSubjectLine() *string {
	if c == nil {
		return nil
	}
	return c.SubjectLine
}

func (c *CampaignSettings) GetTemplateID() *int {
	if c == nil {
		return nil
	}
	return c.TemplateID
}

func (c *CampaignSettings) GetTimewarp() *bool {
	if c == nil {
		return nil
	}
	return c.Timewarp
}

func (c *CampaignSettings) GetTitle() *string {
	if c == nil {
		return nil
	}
	return c.Title
}

func (c *CampaignSettings) GetToName() *string {
	if c == nil {
		return nil
	}
	return c.ToName
}

func (c *CampaignSettings) GetUseConversation() *bool {
	if c == nil {
		return nil
	}
	return c.UseConversation
}

func (c *CampaignSettings) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignSettings) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetAuthenticate sets the Authenticate field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignSettings) SetAuthenticate(authenticate *bool) {
	c.Authenticate = authenticate
	c.require(campaignSettingsFieldAuthenticate)
}

// SetAutoFbPost sets the AutoFbPost field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignSettings) SetAutoFbPost(autoFbPost []string) {
	c.AutoFbPost = autoFbPost
	c.require(campaignSettingsFieldAutoFbPost)
}

// SetAutoFooter sets the AutoFooter field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignSettings) SetAutoFooter(autoFooter *bool) {
	c.AutoFooter = autoFooter
	c.require(campaignSettingsFieldAutoFooter)
}

// SetAutoTweet sets the AutoTweet field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignSettings) SetAutoTweet(autoTweet *bool) {
	c.AutoTweet = autoTweet
	c.require(campaignSettingsFieldAutoTweet)
}

// SetDragAndDrop sets the DragAndDrop field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignSettings) SetDragAndDrop(dragAndDrop *bool) {
	c.DragAndDrop = dragAndDrop
	c.require(campaignSettingsFieldDragAndDrop)
}

// SetFbComments sets the FbComments field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignSettings) SetFbComments(fbComments *bool) {
	c.FbComments = fbComments
	c.require(campaignSettingsFieldFbComments)
}

// SetFolderID sets the FolderID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignSettings) SetFolderID(folderID *string) {
	c.FolderID = folderID
	c.require(campaignSettingsFieldFolderID)
}

// SetFromName sets the FromName field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignSettings) SetFromName(fromName *string) {
	c.FromName = fromName
	c.require(campaignSettingsFieldFromName)
}

// SetInlineCSS sets the InlineCSS field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignSettings) SetInlineCSS(inlineCSS *bool) {
	c.InlineCSS = inlineCSS
	c.require(campaignSettingsFieldInlineCSS)
}

// SetPreviewText sets the PreviewText field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignSettings) SetPreviewText(previewText *string) {
	c.PreviewText = previewText
	c.require(campaignSettingsFieldPreviewText)
}

// SetReplyTo sets the ReplyTo field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignSettings) SetReplyTo(replyTo *string) {
	c.ReplyTo = replyTo
	c.require(campaignSettingsFieldReplyTo)
}

// SetSubjectLine sets the SubjectLine field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignSettings) SetSubjectLine(subjectLine *string) {
	c.SubjectLine = subjectLine
	c.require(campaignSettingsFieldSubjectLine)
}

// SetTemplateID sets the TemplateID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignSettings) SetTemplateID(templateID *int) {
	c.TemplateID = templateID
	c.require(campaignSettingsFieldTemplateID)
}

// SetTimewarp sets the Timewarp field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignSettings) SetTimewarp(timewarp *bool) {
	c.Timewarp = timewarp
	c.require(campaignSettingsFieldTimewarp)
}

// SetTitle sets the Title field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignSettings) SetTitle(title *string) {
	c.Title = title
	c.require(campaignSettingsFieldTitle)
}

// SetToName sets the ToName field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignSettings) SetToName(toName *string) {
	c.ToName = toName
	c.require(campaignSettingsFieldToName)
}

// SetUseConversation sets the UseConversation field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignSettings) SetUseConversation(useConversation *bool) {
	c.UseConversation = useConversation
	c.require(campaignSettingsFieldUseConversation)
}

func (c *CampaignSettings) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignSettings
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignSettings(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignSettings) MarshalJSON() ([]byte, error) {
	type embed CampaignSettings
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignSettings) String() string {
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
	campaignSocialCardFieldDescription = big.NewInt(1 << 0)
	campaignSocialCardFieldImageURL    = big.NewInt(1 << 1)
	campaignSocialCardFieldTitle       = big.NewInt(1 << 2)
)

// The preview for the campaign, rendered by social networks like Facebook and Twitter. [Learn more](https://mailchimp.com/help/enable-and-customize-social-cards/).
type CampaignSocialCard struct {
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

func (c *CampaignSocialCard) GetDescription() *string {
	if c == nil {
		return nil
	}
	return c.Description
}

func (c *CampaignSocialCard) GetImageURL() *string {
	if c == nil {
		return nil
	}
	return c.ImageURL
}

func (c *CampaignSocialCard) GetTitle() *string {
	if c == nil {
		return nil
	}
	return c.Title
}

func (c *CampaignSocialCard) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignSocialCard) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetDescription sets the Description field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignSocialCard) SetDescription(description *string) {
	c.Description = description
	c.require(campaignSocialCardFieldDescription)
}

// SetImageURL sets the ImageURL field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignSocialCard) SetImageURL(imageURL *string) {
	c.ImageURL = imageURL
	c.require(campaignSocialCardFieldImageURL)
}

// SetTitle sets the Title field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignSocialCard) SetTitle(title *string) {
	c.Title = title
	c.require(campaignSocialCardFieldTitle)
}

func (c *CampaignSocialCard) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignSocialCard
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignSocialCard(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignSocialCard) MarshalJSON() ([]byte, error) {
	type embed CampaignSocialCard
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignSocialCard) String() string {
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

// The current status of the campaign.
type CampaignStatus string

const (
	CampaignStatusSave      CampaignStatus = "save"
	CampaignStatusPaused    CampaignStatus = "paused"
	CampaignStatusSchedule  CampaignStatus = "schedule"
	CampaignStatusSending   CampaignStatus = "sending"
	CampaignStatusSent      CampaignStatus = "sent"
	CampaignStatusCanceled  CampaignStatus = "canceled"
	CampaignStatusCanceling CampaignStatus = "canceling"
	CampaignStatusArchived  CampaignStatus = "archived"
)

func NewCampaignStatusFromString(s string) (CampaignStatus, error) {
	switch s {
	case "save":
		return CampaignStatusSave, nil
	case "paused":
		return CampaignStatusPaused, nil
	case "schedule":
		return CampaignStatusSchedule, nil
	case "sending":
		return CampaignStatusSending, nil
	case "sent":
		return CampaignStatusSent, nil
	case "canceled":
		return CampaignStatusCanceled, nil
	case "canceling":
		return CampaignStatusCanceling, nil
	case "archived":
		return CampaignStatusArchived, nil
	}
	var t CampaignStatus
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (c CampaignStatus) Ptr() *CampaignStatus {
	return &c
}

var (
	campaignTrackingOptionsFieldCapsule         = big.NewInt(1 << 0)
	campaignTrackingOptionsFieldClicktale       = big.NewInt(1 << 1)
	campaignTrackingOptionsFieldEcomm360        = big.NewInt(1 << 2)
	campaignTrackingOptionsFieldGoalTracking    = big.NewInt(1 << 3)
	campaignTrackingOptionsFieldGoogleAnalytics = big.NewInt(1 << 4)
	campaignTrackingOptionsFieldHTMLClicks      = big.NewInt(1 << 5)
	campaignTrackingOptionsFieldOpens           = big.NewInt(1 << 6)
	campaignTrackingOptionsFieldSalesforce      = big.NewInt(1 << 7)
	campaignTrackingOptionsFieldTextClicks      = big.NewInt(1 << 8)
)

// The tracking options for a campaign.
type CampaignTrackingOptions struct {
	// Deprecated
	Capsule *CampaignTrackingOptionsCapsule `json:"capsule,omitempty" url:"capsule,omitempty"`
	// The custom slug for [ClickTale](https://mailchimp.com/help/additional-tracking-options-for-campaigns/) tracking (max of 50 bytes).
	Clicktale *string `json:"clicktale,omitempty" url:"clicktale,omitempty"`
	// Whether to enable e-commerce tracking.
	Ecomm360 *bool `json:"ecomm360,omitempty" url:"ecomm360,omitempty"`
	// Deprecated
	GoalTracking *bool `json:"goal_tracking,omitempty" url:"goal_tracking,omitempty"`
	// The custom slug for [Google Analytics](https://mailchimp.com/help/integrate-google-analytics-with-mailchimp/) tracking (max of 50 bytes).
	GoogleAnalytics *string `json:"google_analytics,omitempty" url:"google_analytics,omitempty"`
	// Whether to [track clicks](https://mailchimp.com/help/enable-and-view-click-tracking/) in the HTML version of the campaign. Defaults to `true`. Cannot be set to false for variate campaigns.
	HTMLClicks *bool `json:"html_clicks,omitempty" url:"html_clicks,omitempty"`
	// Whether to [track opens](https://mailchimp.com/help/about-open-tracking/). Defaults to `true`. Cannot be set to false for variate campaigns.
	Opens *bool `json:"opens,omitempty" url:"opens,omitempty"`
	// Deprecated
	Salesforce *CampaignTrackingOptionsSalesforce `json:"salesforce,omitempty" url:"salesforce,omitempty"`
	// Whether to [track clicks](https://mailchimp.com/help/enable-and-view-click-tracking/) in the plain-text version of the campaign. Defaults to `true`. Cannot be set to false for variate campaigns.
	TextClicks *bool `json:"text_clicks,omitempty" url:"text_clicks,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignTrackingOptions) GetCapsule() *CampaignTrackingOptionsCapsule {
	if c == nil {
		return nil
	}
	return c.Capsule
}

func (c *CampaignTrackingOptions) GetClicktale() *string {
	if c == nil {
		return nil
	}
	return c.Clicktale
}

func (c *CampaignTrackingOptions) GetEcomm360() *bool {
	if c == nil {
		return nil
	}
	return c.Ecomm360
}

func (c *CampaignTrackingOptions) GetGoalTracking() *bool {
	if c == nil {
		return nil
	}
	return c.GoalTracking
}

func (c *CampaignTrackingOptions) GetGoogleAnalytics() *string {
	if c == nil {
		return nil
	}
	return c.GoogleAnalytics
}

func (c *CampaignTrackingOptions) GetHTMLClicks() *bool {
	if c == nil {
		return nil
	}
	return c.HTMLClicks
}

func (c *CampaignTrackingOptions) GetOpens() *bool {
	if c == nil {
		return nil
	}
	return c.Opens
}

func (c *CampaignTrackingOptions) GetSalesforce() *CampaignTrackingOptionsSalesforce {
	if c == nil {
		return nil
	}
	return c.Salesforce
}

func (c *CampaignTrackingOptions) GetTextClicks() *bool {
	if c == nil {
		return nil
	}
	return c.TextClicks
}

func (c *CampaignTrackingOptions) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignTrackingOptions) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetCapsule sets the Capsule field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignTrackingOptions) SetCapsule(capsule *CampaignTrackingOptionsCapsule) {
	c.Capsule = capsule
	c.require(campaignTrackingOptionsFieldCapsule)
}

// SetClicktale sets the Clicktale field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignTrackingOptions) SetClicktale(clicktale *string) {
	c.Clicktale = clicktale
	c.require(campaignTrackingOptionsFieldClicktale)
}

// SetEcomm360 sets the Ecomm360 field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignTrackingOptions) SetEcomm360(ecomm360 *bool) {
	c.Ecomm360 = ecomm360
	c.require(campaignTrackingOptionsFieldEcomm360)
}

// SetGoalTracking sets the GoalTracking field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignTrackingOptions) SetGoalTracking(goalTracking *bool) {
	c.GoalTracking = goalTracking
	c.require(campaignTrackingOptionsFieldGoalTracking)
}

// SetGoogleAnalytics sets the GoogleAnalytics field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignTrackingOptions) SetGoogleAnalytics(googleAnalytics *string) {
	c.GoogleAnalytics = googleAnalytics
	c.require(campaignTrackingOptionsFieldGoogleAnalytics)
}

// SetHTMLClicks sets the HTMLClicks field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignTrackingOptions) SetHTMLClicks(htmlClicks *bool) {
	c.HTMLClicks = htmlClicks
	c.require(campaignTrackingOptionsFieldHTMLClicks)
}

// SetOpens sets the Opens field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignTrackingOptions) SetOpens(opens *bool) {
	c.Opens = opens
	c.require(campaignTrackingOptionsFieldOpens)
}

// SetSalesforce sets the Salesforce field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignTrackingOptions) SetSalesforce(salesforce *CampaignTrackingOptionsSalesforce) {
	c.Salesforce = salesforce
	c.require(campaignTrackingOptionsFieldSalesforce)
}

// SetTextClicks sets the TextClicks field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignTrackingOptions) SetTextClicks(textClicks *bool) {
	c.TextClicks = textClicks
	c.require(campaignTrackingOptionsFieldTextClicks)
}

func (c *CampaignTrackingOptions) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignTrackingOptions
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignTrackingOptions(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignTrackingOptions) MarshalJSON() ([]byte, error) {
	type embed CampaignTrackingOptions
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignTrackingOptions) String() string {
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
	campaignTrackingOptionsCapsuleFieldNotes = big.NewInt(1 << 0)
)

// Deprecated
type CampaignTrackingOptionsCapsule struct {
	// Update contact notes for a campaign based on subscriber email addresses.
	Notes *bool `json:"notes,omitempty" url:"notes,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignTrackingOptionsCapsule) GetNotes() *bool {
	if c == nil {
		return nil
	}
	return c.Notes
}

func (c *CampaignTrackingOptionsCapsule) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignTrackingOptionsCapsule) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetNotes sets the Notes field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignTrackingOptionsCapsule) SetNotes(notes *bool) {
	c.Notes = notes
	c.require(campaignTrackingOptionsCapsuleFieldNotes)
}

func (c *CampaignTrackingOptionsCapsule) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignTrackingOptionsCapsule
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignTrackingOptionsCapsule(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignTrackingOptionsCapsule) MarshalJSON() ([]byte, error) {
	type embed CampaignTrackingOptionsCapsule
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignTrackingOptionsCapsule) String() string {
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
	campaignTrackingOptionsSalesforceFieldCampaign = big.NewInt(1 << 0)
	campaignTrackingOptionsSalesforceFieldNotes    = big.NewInt(1 << 1)
)

// Deprecated
type CampaignTrackingOptionsSalesforce struct {
	// Create a campaign in a connected Salesforce account.
	Campaign *bool `json:"campaign,omitempty" url:"campaign,omitempty"`
	// Update contact notes for a campaign based on subscriber email addresses.
	Notes *bool `json:"notes,omitempty" url:"notes,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignTrackingOptionsSalesforce) GetCampaign() *bool {
	if c == nil {
		return nil
	}
	return c.Campaign
}

func (c *CampaignTrackingOptionsSalesforce) GetNotes() *bool {
	if c == nil {
		return nil
	}
	return c.Notes
}

func (c *CampaignTrackingOptionsSalesforce) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignTrackingOptionsSalesforce) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetCampaign sets the Campaign field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignTrackingOptionsSalesforce) SetCampaign(campaign *bool) {
	c.Campaign = campaign
	c.require(campaignTrackingOptionsSalesforceFieldCampaign)
}

// SetNotes sets the Notes field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignTrackingOptionsSalesforce) SetNotes(notes *bool) {
	c.Notes = notes
	c.require(campaignTrackingOptionsSalesforceFieldNotes)
}

func (c *CampaignTrackingOptionsSalesforce) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignTrackingOptionsSalesforce
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignTrackingOptionsSalesforce(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignTrackingOptionsSalesforce) MarshalJSON() ([]byte, error) {
	type embed CampaignTrackingOptionsSalesforce
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignTrackingOptionsSalesforce) String() string {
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

// There are four types of [campaigns](https://mailchimp.com/help/getting-started-with-campaigns/) you can create in Mailchimp. A/B Split campaigns have been deprecated and variate campaigns should be used instead.
type CampaignType string

const (
	CampaignTypeRegular   CampaignType = "regular"
	CampaignTypePlaintext CampaignType = "plaintext"
	CampaignTypeAbsplit   CampaignType = "absplit"
	CampaignTypeRss       CampaignType = "rss"
	CampaignTypeVariate   CampaignType = "variate"
)

func NewCampaignTypeFromString(s string) (CampaignType, error) {
	switch s {
	case "regular":
		return CampaignTypeRegular, nil
	case "plaintext":
		return CampaignTypePlaintext, nil
	case "absplit":
		return CampaignTypeAbsplit, nil
	case "rss":
		return CampaignTypeRss, nil
	case "variate":
		return CampaignTypeVariate, nil
	}
	var t CampaignType
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (c CampaignType) Ptr() *CampaignType {
	return &c
}

var (
	campaignVariateSettingsFieldCombinations         = big.NewInt(1 << 0)
	campaignVariateSettingsFieldContents             = big.NewInt(1 << 1)
	campaignVariateSettingsFieldFromNames            = big.NewInt(1 << 2)
	campaignVariateSettingsFieldReplyToAddresses     = big.NewInt(1 << 3)
	campaignVariateSettingsFieldSendTimes            = big.NewInt(1 << 4)
	campaignVariateSettingsFieldSubjectLines         = big.NewInt(1 << 5)
	campaignVariateSettingsFieldTestSize             = big.NewInt(1 << 6)
	campaignVariateSettingsFieldWaitTime             = big.NewInt(1 << 7)
	campaignVariateSettingsFieldWinnerCriteria       = big.NewInt(1 << 8)
	campaignVariateSettingsFieldWinningCampaignID    = big.NewInt(1 << 9)
	campaignVariateSettingsFieldWinningCombinationID = big.NewInt(1 << 10)
)

// The settings specific to A/B test campaigns.
type CampaignVariateSettings struct {
	// Combinations of possible variables used to build emails.
	Combinations []*CampaignVariateSettingsCombinationsItem `json:"combinations,omitempty" url:"combinations,omitempty"`
	// Descriptions of possible email contents. To set campaign contents, make a PUT request to /campaigns/{campaign_id}/content with the field 'variate_contents'.
	Contents []string `json:"contents,omitempty" url:"contents,omitempty"`
	// The possible from names. The number of from_names provided must match the number of reply_to_addresses. If no from_names are provided, settings.from_name will be used.
	FromNames []string `json:"from_names,omitempty" url:"from_names,omitempty"`
	// The possible reply-to addresses. The number of reply_to_addresses provided must match the number of from_names. If no reply_to_addresses are provided, settings.reply_to will be used.
	ReplyToAddresses []string `json:"reply_to_addresses,omitempty" url:"reply_to_addresses,omitempty"`
	// The possible send times to test. The times provided should be in the format YYYY-MM-DD HH:MM:SS. If send_times are provided to test, the test_size will be set to 100% and winner_criteria will be ignored.
	SendTimes []time.Time `json:"send_times,omitempty" url:"send_times,omitempty"`
	// The possible subject lines to test. If no subject lines are provided, settings.subject_line will be used.
	SubjectLines []string `json:"subject_lines,omitempty" url:"subject_lines,omitempty"`
	// The percentage of recipients to send the test combinations to, must be a value between 10 and 100.
	TestSize *int `json:"test_size,omitempty" url:"test_size,omitempty"`
	// The number of minutes to wait before choosing the winning campaign. The value of wait_time must be greater than 0 and in whole hours, specified in minutes.
	WaitTime *int `json:"wait_time,omitempty" url:"wait_time,omitempty"`
	// The combination that performs the best. This may be determined automatically by click rate, open rate, or total revenue -- or you may choose manually based on the reporting data you find the most valuable. For Multivariate Campaigns testing send_time, winner_criteria is ignored. For Multivariate Campaigns with 'manual' as the winner_criteria, the winner must be chosen in the Mailchimp web application.
	WinnerCriteria CampaignVariateSettingsWinnerCriteria `json:"winner_criteria" url:"winner_criteria"`
	// ID of the campaign that was sent to the remaining recipients based on the winning combination.
	WinningCampaignID *string `json:"winning_campaign_id,omitempty" url:"winning_campaign_id,omitempty"`
	// ID for the winning combination.
	WinningCombinationID *string `json:"winning_combination_id,omitempty" url:"winning_combination_id,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignVariateSettings) GetCombinations() []*CampaignVariateSettingsCombinationsItem {
	if c == nil {
		return nil
	}
	return c.Combinations
}

func (c *CampaignVariateSettings) GetContents() []string {
	if c == nil {
		return nil
	}
	return c.Contents
}

func (c *CampaignVariateSettings) GetFromNames() []string {
	if c == nil {
		return nil
	}
	return c.FromNames
}

func (c *CampaignVariateSettings) GetReplyToAddresses() []string {
	if c == nil {
		return nil
	}
	return c.ReplyToAddresses
}

func (c *CampaignVariateSettings) GetSendTimes() []time.Time {
	if c == nil {
		return nil
	}
	return c.SendTimes
}

func (c *CampaignVariateSettings) GetSubjectLines() []string {
	if c == nil {
		return nil
	}
	return c.SubjectLines
}

func (c *CampaignVariateSettings) GetTestSize() *int {
	if c == nil {
		return nil
	}
	return c.TestSize
}

func (c *CampaignVariateSettings) GetWaitTime() *int {
	if c == nil {
		return nil
	}
	return c.WaitTime
}

func (c *CampaignVariateSettings) GetWinnerCriteria() CampaignVariateSettingsWinnerCriteria {
	if c == nil {
		return ""
	}
	return c.WinnerCriteria
}

func (c *CampaignVariateSettings) GetWinningCampaignID() *string {
	if c == nil {
		return nil
	}
	return c.WinningCampaignID
}

func (c *CampaignVariateSettings) GetWinningCombinationID() *string {
	if c == nil {
		return nil
	}
	return c.WinningCombinationID
}

func (c *CampaignVariateSettings) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignVariateSettings) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetCombinations sets the Combinations field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignVariateSettings) SetCombinations(combinations []*CampaignVariateSettingsCombinationsItem) {
	c.Combinations = combinations
	c.require(campaignVariateSettingsFieldCombinations)
}

// SetContents sets the Contents field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignVariateSettings) SetContents(contents []string) {
	c.Contents = contents
	c.require(campaignVariateSettingsFieldContents)
}

// SetFromNames sets the FromNames field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignVariateSettings) SetFromNames(fromNames []string) {
	c.FromNames = fromNames
	c.require(campaignVariateSettingsFieldFromNames)
}

// SetReplyToAddresses sets the ReplyToAddresses field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignVariateSettings) SetReplyToAddresses(replyToAddresses []string) {
	c.ReplyToAddresses = replyToAddresses
	c.require(campaignVariateSettingsFieldReplyToAddresses)
}

// SetSendTimes sets the SendTimes field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignVariateSettings) SetSendTimes(sendTimes []time.Time) {
	c.SendTimes = sendTimes
	c.require(campaignVariateSettingsFieldSendTimes)
}

// SetSubjectLines sets the SubjectLines field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignVariateSettings) SetSubjectLines(subjectLines []string) {
	c.SubjectLines = subjectLines
	c.require(campaignVariateSettingsFieldSubjectLines)
}

// SetTestSize sets the TestSize field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignVariateSettings) SetTestSize(testSize *int) {
	c.TestSize = testSize
	c.require(campaignVariateSettingsFieldTestSize)
}

// SetWaitTime sets the WaitTime field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignVariateSettings) SetWaitTime(waitTime *int) {
	c.WaitTime = waitTime
	c.require(campaignVariateSettingsFieldWaitTime)
}

// SetWinnerCriteria sets the WinnerCriteria field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignVariateSettings) SetWinnerCriteria(winnerCriteria CampaignVariateSettingsWinnerCriteria) {
	c.WinnerCriteria = winnerCriteria
	c.require(campaignVariateSettingsFieldWinnerCriteria)
}

// SetWinningCampaignID sets the WinningCampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignVariateSettings) SetWinningCampaignID(winningCampaignID *string) {
	c.WinningCampaignID = winningCampaignID
	c.require(campaignVariateSettingsFieldWinningCampaignID)
}

// SetWinningCombinationID sets the WinningCombinationID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignVariateSettings) SetWinningCombinationID(winningCombinationID *string) {
	c.WinningCombinationID = winningCombinationID
	c.require(campaignVariateSettingsFieldWinningCombinationID)
}

func (c *CampaignVariateSettings) UnmarshalJSON(data []byte) error {
	type embed CampaignVariateSettings
	var unmarshaler = struct {
		embed
		SendTimes []*internal.DateTime `json:"send_times,omitempty"`
	}{
		embed: embed(*c),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*c = CampaignVariateSettings(unmarshaler.embed)
	c.SendTimes = internal.TimesFromDateTimeList(unmarshaler.SendTimes)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignVariateSettings) MarshalJSON() ([]byte, error) {
	type embed CampaignVariateSettings
	var marshaler = struct {
		embed
		SendTimes []*internal.DateTime `json:"send_times,omitempty"`
	}{
		embed:     embed(*c),
		SendTimes: internal.NewDateTimeList(c.SendTimes),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignVariateSettings) String() string {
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
	campaignVariateSettingsCombinationsItemFieldContentDescription = big.NewInt(1 << 0)
	campaignVariateSettingsCombinationsItemFieldFromName           = big.NewInt(1 << 1)
	campaignVariateSettingsCombinationsItemFieldID                 = big.NewInt(1 << 2)
	campaignVariateSettingsCombinationsItemFieldRecipients         = big.NewInt(1 << 3)
	campaignVariateSettingsCombinationsItemFieldReplyTo            = big.NewInt(1 << 4)
	campaignVariateSettingsCombinationsItemFieldSendTime           = big.NewInt(1 << 5)
	campaignVariateSettingsCombinationsItemFieldSubjectLine        = big.NewInt(1 << 6)
)

type CampaignVariateSettingsCombinationsItem struct {
	// The index of `variate_settings.contents` used.
	ContentDescription *int `json:"content_description,omitempty" url:"content_description,omitempty"`
	// The index of `variate_settings.from_names` used.
	FromName *int `json:"from_name,omitempty" url:"from_name,omitempty"`
	// Unique ID for the combination.
	ID *string `json:"id,omitempty" url:"id,omitempty"`
	// The number of recipients for this combination.
	Recipients *int `json:"recipients,omitempty" url:"recipients,omitempty"`
	// The index of `variate_settings.reply_to_addresses` used.
	ReplyTo *int `json:"reply_to,omitempty" url:"reply_to,omitempty"`
	// The index of `variate_settings.send_times` used.
	SendTime *int `json:"send_time,omitempty" url:"send_time,omitempty"`
	// The index of `variate_settings.subject_lines` used.
	SubjectLine *int `json:"subject_line,omitempty" url:"subject_line,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignVariateSettingsCombinationsItem) GetContentDescription() *int {
	if c == nil {
		return nil
	}
	return c.ContentDescription
}

func (c *CampaignVariateSettingsCombinationsItem) GetFromName() *int {
	if c == nil {
		return nil
	}
	return c.FromName
}

func (c *CampaignVariateSettingsCombinationsItem) GetID() *string {
	if c == nil {
		return nil
	}
	return c.ID
}

func (c *CampaignVariateSettingsCombinationsItem) GetRecipients() *int {
	if c == nil {
		return nil
	}
	return c.Recipients
}

func (c *CampaignVariateSettingsCombinationsItem) GetReplyTo() *int {
	if c == nil {
		return nil
	}
	return c.ReplyTo
}

func (c *CampaignVariateSettingsCombinationsItem) GetSendTime() *int {
	if c == nil {
		return nil
	}
	return c.SendTime
}

func (c *CampaignVariateSettingsCombinationsItem) GetSubjectLine() *int {
	if c == nil {
		return nil
	}
	return c.SubjectLine
}

func (c *CampaignVariateSettingsCombinationsItem) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignVariateSettingsCombinationsItem) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetContentDescription sets the ContentDescription field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignVariateSettingsCombinationsItem) SetContentDescription(contentDescription *int) {
	c.ContentDescription = contentDescription
	c.require(campaignVariateSettingsCombinationsItemFieldContentDescription)
}

// SetFromName sets the FromName field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignVariateSettingsCombinationsItem) SetFromName(fromName *int) {
	c.FromName = fromName
	c.require(campaignVariateSettingsCombinationsItemFieldFromName)
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignVariateSettingsCombinationsItem) SetID(id *string) {
	c.ID = id
	c.require(campaignVariateSettingsCombinationsItemFieldID)
}

// SetRecipients sets the Recipients field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignVariateSettingsCombinationsItem) SetRecipients(recipients *int) {
	c.Recipients = recipients
	c.require(campaignVariateSettingsCombinationsItemFieldRecipients)
}

// SetReplyTo sets the ReplyTo field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignVariateSettingsCombinationsItem) SetReplyTo(replyTo *int) {
	c.ReplyTo = replyTo
	c.require(campaignVariateSettingsCombinationsItemFieldReplyTo)
}

// SetSendTime sets the SendTime field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignVariateSettingsCombinationsItem) SetSendTime(sendTime *int) {
	c.SendTime = sendTime
	c.require(campaignVariateSettingsCombinationsItemFieldSendTime)
}

// SetSubjectLine sets the SubjectLine field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignVariateSettingsCombinationsItem) SetSubjectLine(subjectLine *int) {
	c.SubjectLine = subjectLine
	c.require(campaignVariateSettingsCombinationsItemFieldSubjectLine)
}

func (c *CampaignVariateSettingsCombinationsItem) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignVariateSettingsCombinationsItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignVariateSettingsCombinationsItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignVariateSettingsCombinationsItem) MarshalJSON() ([]byte, error) {
	type embed CampaignVariateSettingsCombinationsItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignVariateSettingsCombinationsItem) String() string {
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

// The combination that performs the best. This may be determined automatically by click rate, open rate, or total revenue -- or you may choose manually based on the reporting data you find the most valuable. For Multivariate Campaigns testing send_time, winner_criteria is ignored. For Multivariate Campaigns with 'manual' as the winner_criteria, the winner must be chosen in the Mailchimp web application.
type CampaignVariateSettingsWinnerCriteria string

const (
	CampaignVariateSettingsWinnerCriteriaOpens        CampaignVariateSettingsWinnerCriteria = "opens"
	CampaignVariateSettingsWinnerCriteriaClicks       CampaignVariateSettingsWinnerCriteria = "clicks"
	CampaignVariateSettingsWinnerCriteriaManual       CampaignVariateSettingsWinnerCriteria = "manual"
	CampaignVariateSettingsWinnerCriteriaTotalRevenue CampaignVariateSettingsWinnerCriteria = "total_revenue"
)

func NewCampaignVariateSettingsWinnerCriteriaFromString(s string) (CampaignVariateSettingsWinnerCriteria, error) {
	switch s {
	case "opens":
		return CampaignVariateSettingsWinnerCriteriaOpens, nil
	case "clicks":
		return CampaignVariateSettingsWinnerCriteriaClicks, nil
	case "manual":
		return CampaignVariateSettingsWinnerCriteriaManual, nil
	case "total_revenue":
		return CampaignVariateSettingsWinnerCriteriaTotalRevenue, nil
	}
	var t CampaignVariateSettingsWinnerCriteria
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (c CampaignVariateSettingsWinnerCriteria) Ptr() *CampaignVariateSettingsWinnerCriteria {
	return &c
}

var (
	campaignsFieldLinks                     = big.NewInt(1 << 0)
	campaignsFieldAbSplitOpts               = big.NewInt(1 << 1)
	campaignsFieldArchiveURL                = big.NewInt(1 << 2)
	campaignsFieldContentType               = big.NewInt(1 << 3)
	campaignsFieldCreateTime                = big.NewInt(1 << 4)
	campaignsFieldDeliveryStatus            = big.NewInt(1 << 5)
	campaignsFieldEmailsSent                = big.NewInt(1 << 6)
	campaignsFieldID                        = big.NewInt(1 << 7)
	campaignsFieldLongArchiveURL            = big.NewInt(1 << 8)
	campaignsFieldNeedsBlockRefresh         = big.NewInt(1 << 9)
	campaignsFieldParentCampaignID          = big.NewInt(1 << 10)
	campaignsFieldRecipients                = big.NewInt(1 << 11)
	campaignsFieldReportSummary             = big.NewInt(1 << 12)
	campaignsFieldResendShortcutEligibility = big.NewInt(1 << 13)
	campaignsFieldResendShortcutUsage       = big.NewInt(1 << 14)
	campaignsFieldResendable                = big.NewInt(1 << 15)
	campaignsFieldRssOpts                   = big.NewInt(1 << 16)
	campaignsFieldSendTime                  = big.NewInt(1 << 17)
	campaignsFieldSettings                  = big.NewInt(1 << 18)
	campaignsFieldSocialCard                = big.NewInt(1 << 19)
	campaignsFieldStatus                    = big.NewInt(1 << 20)
	campaignsFieldTracking                  = big.NewInt(1 << 21)
	campaignsFieldType                      = big.NewInt(1 << 22)
	campaignsFieldVariateSettings           = big.NewInt(1 << 23)
	campaignsFieldWebID                     = big.NewInt(1 << 24)
)

// A summary of an individual campaign's settings and content.
type Campaigns struct {
	// A list of link types and descriptions for the API schema documents.
	Links       []*CampaignsLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	AbSplitOpts *AbTestingOptions     `json:"ab_split_opts,omitempty" url:"ab_split_opts,omitempty"`
	// The link to the campaign's archive version in ISO 8601 format.
	ArchiveURL *string `json:"archive_url,omitempty" url:"archive_url,omitempty"`
	// How the campaign's content is put together.
	ContentType *CampaignsContentType `json:"content_type,omitempty" url:"content_type,omitempty"`
	// The date and time the campaign was created in ISO 8601 format.
	CreateTime *time.Time `json:"create_time,omitempty" url:"create_time,omitempty"`
	// Updates on campaigns in the process of sending.
	DeliveryStatus *CampaignsDeliveryStatus `json:"delivery_status,omitempty" url:"delivery_status,omitempty"`
	// The total number of emails sent for this campaign.
	EmailsSent *int `json:"emails_sent,omitempty" url:"emails_sent,omitempty"`
	// A string that uniquely identifies this campaign.
	ID *string `json:"id,omitempty" url:"id,omitempty"`
	// The original link to the campaign's archive version.
	LongArchiveURL *string `json:"long_archive_url,omitempty" url:"long_archive_url,omitempty"`
	// Determines if the campaign needs its blocks refreshed by opening the web-based campaign editor. Deprecated and will always return false.
	NeedsBlockRefresh *bool `json:"needs_block_refresh,omitempty" url:"needs_block_refresh,omitempty"`
	// If this campaign is the child of another campaign, this identifies the parent campaign. For Example, for RSS or Automation children.
	ParentCampaignID *string `json:"parent_campaign_id,omitempty" url:"parent_campaign_id,omitempty"`
	// List settings for the campaign.
	Recipients *CampaignsRecipients `json:"recipients,omitempty" url:"recipients,omitempty"`
	// For sent campaigns, a summary of opens, clicks, and e-commerce data.
	ReportSummary *CampaignsReportSummary `json:"report_summary,omitempty" url:"report_summary,omitempty"`
	// Determines if the campaign qualifies for the Campaign Resend Shortcuts. Only included when query parameter `include_resend_shortcuts` is `true`.
	ResendShortcutEligibility *CampaignsResendShortcutEligibility `json:"resend_shortcut_eligibility,omitempty" url:"resend_shortcut_eligibility,omitempty"`
	// Information about campaigns related through shortcuts.
	ResendShortcutUsage *CampaignsResendShortcutUsage `json:"resend_shortcut_usage,omitempty" url:"resend_shortcut_usage,omitempty"`
	// Determines if the campaign qualifies to be resent to non-openers.
	Resendable *bool `json:"resendable,omitempty" url:"resendable,omitempty"`
	// [RSS](https://mailchimp.com/help/share-your-blog-posts-with-mailchimp/) options for a campaign.
	RssOpts *CampaignsRssOpts `json:"rss_opts,omitempty" url:"rss_opts,omitempty"`
	// The date and time a campaign was sent.
	SendTime *time.Time `json:"send_time,omitempty" url:"send_time,omitempty"`
	// The settings for your campaign, including subject, from name, reply-to address, and more.
	Settings *CampaignsSettings `json:"settings,omitempty" url:"settings,omitempty"`
	// The preview for the campaign, rendered by social networks like Facebook and Twitter. [Learn more](https://mailchimp.com/help/enable-and-customize-social-cards/).
	SocialCard *CampaignsSocialCard `json:"social_card,omitempty" url:"social_card,omitempty"`
	// The current status of the campaign.
	Status   *CampaignsStatus         `json:"status,omitempty" url:"status,omitempty"`
	Tracking *CampaignTrackingOptions `json:"tracking,omitempty" url:"tracking,omitempty"`
	// There are four types of [campaigns](https://mailchimp.com/help/getting-started-with-campaigns/) you can create in Mailchimp. A/B Split campaigns have been deprecated and variate campaigns should be used instead.
	Type *CampaignsType `json:"type,omitempty" url:"type,omitempty"`
	// The settings specific to A/B test campaigns.
	VariateSettings *CampaignsVariateSettings `json:"variate_settings,omitempty" url:"variate_settings,omitempty"`
	// The ID used in the Mailchimp web application. View this campaign in your Mailchimp account at `https://{dc}.admin.mailchimp.com/campaigns/show/?id={web_id}`.
	WebID *int `json:"web_id,omitempty" url:"web_id,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *Campaigns) GetLinks() []*CampaignsLinksItem {
	if c == nil {
		return nil
	}
	return c.Links
}

func (c *Campaigns) GetAbSplitOpts() *AbTestingOptions {
	if c == nil {
		return nil
	}
	return c.AbSplitOpts
}

func (c *Campaigns) GetArchiveURL() *string {
	if c == nil {
		return nil
	}
	return c.ArchiveURL
}

func (c *Campaigns) GetContentType() *CampaignsContentType {
	if c == nil {
		return nil
	}
	return c.ContentType
}

func (c *Campaigns) GetCreateTime() *time.Time {
	if c == nil {
		return nil
	}
	return c.CreateTime
}

func (c *Campaigns) GetDeliveryStatus() *CampaignsDeliveryStatus {
	if c == nil {
		return nil
	}
	return c.DeliveryStatus
}

func (c *Campaigns) GetEmailsSent() *int {
	if c == nil {
		return nil
	}
	return c.EmailsSent
}

func (c *Campaigns) GetID() *string {
	if c == nil {
		return nil
	}
	return c.ID
}

func (c *Campaigns) GetLongArchiveURL() *string {
	if c == nil {
		return nil
	}
	return c.LongArchiveURL
}

func (c *Campaigns) GetNeedsBlockRefresh() *bool {
	if c == nil {
		return nil
	}
	return c.NeedsBlockRefresh
}

func (c *Campaigns) GetParentCampaignID() *string {
	if c == nil {
		return nil
	}
	return c.ParentCampaignID
}

func (c *Campaigns) GetRecipients() *CampaignsRecipients {
	if c == nil {
		return nil
	}
	return c.Recipients
}

func (c *Campaigns) GetReportSummary() *CampaignsReportSummary {
	if c == nil {
		return nil
	}
	return c.ReportSummary
}

func (c *Campaigns) GetResendShortcutEligibility() *CampaignsResendShortcutEligibility {
	if c == nil {
		return nil
	}
	return c.ResendShortcutEligibility
}

func (c *Campaigns) GetResendShortcutUsage() *CampaignsResendShortcutUsage {
	if c == nil {
		return nil
	}
	return c.ResendShortcutUsage
}

func (c *Campaigns) GetResendable() *bool {
	if c == nil {
		return nil
	}
	return c.Resendable
}

func (c *Campaigns) GetRssOpts() *CampaignsRssOpts {
	if c == nil {
		return nil
	}
	return c.RssOpts
}

func (c *Campaigns) GetSendTime() *time.Time {
	if c == nil {
		return nil
	}
	return c.SendTime
}

func (c *Campaigns) GetSettings() *CampaignsSettings {
	if c == nil {
		return nil
	}
	return c.Settings
}

func (c *Campaigns) GetSocialCard() *CampaignsSocialCard {
	if c == nil {
		return nil
	}
	return c.SocialCard
}

func (c *Campaigns) GetStatus() *CampaignsStatus {
	if c == nil {
		return nil
	}
	return c.Status
}

func (c *Campaigns) GetTracking() *CampaignTrackingOptions {
	if c == nil {
		return nil
	}
	return c.Tracking
}

func (c *Campaigns) GetType() *CampaignsType {
	if c == nil {
		return nil
	}
	return c.Type
}

func (c *Campaigns) GetVariateSettings() *CampaignsVariateSettings {
	if c == nil {
		return nil
	}
	return c.VariateSettings
}

func (c *Campaigns) GetWebID() *int {
	if c == nil {
		return nil
	}
	return c.WebID
}

func (c *Campaigns) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *Campaigns) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Campaigns) SetLinks(links []*CampaignsLinksItem) {
	c.Links = links
	c.require(campaignsFieldLinks)
}

// SetAbSplitOpts sets the AbSplitOpts field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Campaigns) SetAbSplitOpts(abSplitOpts *AbTestingOptions) {
	c.AbSplitOpts = abSplitOpts
	c.require(campaignsFieldAbSplitOpts)
}

// SetArchiveURL sets the ArchiveURL field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Campaigns) SetArchiveURL(archiveURL *string) {
	c.ArchiveURL = archiveURL
	c.require(campaignsFieldArchiveURL)
}

// SetContentType sets the ContentType field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Campaigns) SetContentType(contentType *CampaignsContentType) {
	c.ContentType = contentType
	c.require(campaignsFieldContentType)
}

// SetCreateTime sets the CreateTime field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Campaigns) SetCreateTime(createTime *time.Time) {
	c.CreateTime = createTime
	c.require(campaignsFieldCreateTime)
}

// SetDeliveryStatus sets the DeliveryStatus field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Campaigns) SetDeliveryStatus(deliveryStatus *CampaignsDeliveryStatus) {
	c.DeliveryStatus = deliveryStatus
	c.require(campaignsFieldDeliveryStatus)
}

// SetEmailsSent sets the EmailsSent field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Campaigns) SetEmailsSent(emailsSent *int) {
	c.EmailsSent = emailsSent
	c.require(campaignsFieldEmailsSent)
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Campaigns) SetID(id *string) {
	c.ID = id
	c.require(campaignsFieldID)
}

// SetLongArchiveURL sets the LongArchiveURL field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Campaigns) SetLongArchiveURL(longArchiveURL *string) {
	c.LongArchiveURL = longArchiveURL
	c.require(campaignsFieldLongArchiveURL)
}

// SetNeedsBlockRefresh sets the NeedsBlockRefresh field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Campaigns) SetNeedsBlockRefresh(needsBlockRefresh *bool) {
	c.NeedsBlockRefresh = needsBlockRefresh
	c.require(campaignsFieldNeedsBlockRefresh)
}

// SetParentCampaignID sets the ParentCampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Campaigns) SetParentCampaignID(parentCampaignID *string) {
	c.ParentCampaignID = parentCampaignID
	c.require(campaignsFieldParentCampaignID)
}

// SetRecipients sets the Recipients field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Campaigns) SetRecipients(recipients *CampaignsRecipients) {
	c.Recipients = recipients
	c.require(campaignsFieldRecipients)
}

// SetReportSummary sets the ReportSummary field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Campaigns) SetReportSummary(reportSummary *CampaignsReportSummary) {
	c.ReportSummary = reportSummary
	c.require(campaignsFieldReportSummary)
}

// SetResendShortcutEligibility sets the ResendShortcutEligibility field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Campaigns) SetResendShortcutEligibility(resendShortcutEligibility *CampaignsResendShortcutEligibility) {
	c.ResendShortcutEligibility = resendShortcutEligibility
	c.require(campaignsFieldResendShortcutEligibility)
}

// SetResendShortcutUsage sets the ResendShortcutUsage field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Campaigns) SetResendShortcutUsage(resendShortcutUsage *CampaignsResendShortcutUsage) {
	c.ResendShortcutUsage = resendShortcutUsage
	c.require(campaignsFieldResendShortcutUsage)
}

// SetResendable sets the Resendable field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Campaigns) SetResendable(resendable *bool) {
	c.Resendable = resendable
	c.require(campaignsFieldResendable)
}

// SetRssOpts sets the RssOpts field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Campaigns) SetRssOpts(rssOpts *CampaignsRssOpts) {
	c.RssOpts = rssOpts
	c.require(campaignsFieldRssOpts)
}

// SetSendTime sets the SendTime field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Campaigns) SetSendTime(sendTime *time.Time) {
	c.SendTime = sendTime
	c.require(campaignsFieldSendTime)
}

// SetSettings sets the Settings field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Campaigns) SetSettings(settings *CampaignsSettings) {
	c.Settings = settings
	c.require(campaignsFieldSettings)
}

// SetSocialCard sets the SocialCard field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Campaigns) SetSocialCard(socialCard *CampaignsSocialCard) {
	c.SocialCard = socialCard
	c.require(campaignsFieldSocialCard)
}

// SetStatus sets the Status field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Campaigns) SetStatus(status *CampaignsStatus) {
	c.Status = status
	c.require(campaignsFieldStatus)
}

// SetTracking sets the Tracking field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Campaigns) SetTracking(tracking *CampaignTrackingOptions) {
	c.Tracking = tracking
	c.require(campaignsFieldTracking)
}

// SetType sets the Type field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Campaigns) SetType(type_ *CampaignsType) {
	c.Type = type_
	c.require(campaignsFieldType)
}

// SetVariateSettings sets the VariateSettings field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Campaigns) SetVariateSettings(variateSettings *CampaignsVariateSettings) {
	c.VariateSettings = variateSettings
	c.require(campaignsFieldVariateSettings)
}

// SetWebID sets the WebID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Campaigns) SetWebID(webID *int) {
	c.WebID = webID
	c.require(campaignsFieldWebID)
}

func (c *Campaigns) UnmarshalJSON(data []byte) error {
	type embed Campaigns
	var unmarshaler = struct {
		embed
		CreateTime *internal.DateTime `json:"create_time,omitempty"`
		SendTime   *internal.DateTime `json:"send_time,omitempty"`
	}{
		embed: embed(*c),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*c = Campaigns(unmarshaler.embed)
	c.CreateTime = unmarshaler.CreateTime.TimePtr()
	c.SendTime = unmarshaler.SendTime.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *Campaigns) MarshalJSON() ([]byte, error) {
	type embed Campaigns
	var marshaler = struct {
		embed
		CreateTime *internal.DateTime `json:"create_time,omitempty"`
		SendTime   *internal.DateTime `json:"send_time,omitempty"`
	}{
		embed:      embed(*c),
		CreateTime: internal.NewOptionalDateTime(c.CreateTime),
		SendTime:   internal.NewOptionalDateTime(c.SendTime),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *Campaigns) String() string {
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

// How the campaign's content is put together.
type CampaignsContentType string

const (
	CampaignsContentTypeTemplate     CampaignsContentType = "template"
	CampaignsContentTypeHTML         CampaignsContentType = "html"
	CampaignsContentTypeURL          CampaignsContentType = "url"
	CampaignsContentTypeMultichannel CampaignsContentType = "multichannel"
)

func NewCampaignsContentTypeFromString(s string) (CampaignsContentType, error) {
	switch s {
	case "template":
		return CampaignsContentTypeTemplate, nil
	case "html":
		return CampaignsContentTypeHTML, nil
	case "url":
		return CampaignsContentTypeURL, nil
	case "multichannel":
		return CampaignsContentTypeMultichannel, nil
	}
	var t CampaignsContentType
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (c CampaignsContentType) Ptr() *CampaignsContentType {
	return &c
}

var (
	campaignsDeliveryStatusFieldCanCancel      = big.NewInt(1 << 0)
	campaignsDeliveryStatusFieldEmailsCanceled = big.NewInt(1 << 1)
	campaignsDeliveryStatusFieldEmailsSent     = big.NewInt(1 << 2)
	campaignsDeliveryStatusFieldEnabled        = big.NewInt(1 << 3)
	campaignsDeliveryStatusFieldStatus         = big.NewInt(1 << 4)
)

// Updates on campaigns in the process of sending.
type CampaignsDeliveryStatus struct {
	// Whether a campaign send can be canceled.
	CanCancel *bool `json:"can_cancel,omitempty" url:"can_cancel,omitempty"`
	// The total number of emails canceled for this campaign.
	EmailsCanceled *int `json:"emails_canceled,omitempty" url:"emails_canceled,omitempty"`
	// The total number of emails confirmed sent for this campaign so far.
	EmailsSent *int `json:"emails_sent,omitempty" url:"emails_sent,omitempty"`
	// Whether Campaign Delivery Status is enabled for this account and campaign.
	Enabled *bool `json:"enabled,omitempty" url:"enabled,omitempty"`
	// The current state of a campaign delivery.
	Status *CampaignsDeliveryStatusStatus `json:"status,omitempty" url:"status,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignsDeliveryStatus) GetCanCancel() *bool {
	if c == nil {
		return nil
	}
	return c.CanCancel
}

func (c *CampaignsDeliveryStatus) GetEmailsCanceled() *int {
	if c == nil {
		return nil
	}
	return c.EmailsCanceled
}

func (c *CampaignsDeliveryStatus) GetEmailsSent() *int {
	if c == nil {
		return nil
	}
	return c.EmailsSent
}

func (c *CampaignsDeliveryStatus) GetEnabled() *bool {
	if c == nil {
		return nil
	}
	return c.Enabled
}

func (c *CampaignsDeliveryStatus) GetStatus() *CampaignsDeliveryStatusStatus {
	if c == nil {
		return nil
	}
	return c.Status
}

func (c *CampaignsDeliveryStatus) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignsDeliveryStatus) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetCanCancel sets the CanCancel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsDeliveryStatus) SetCanCancel(canCancel *bool) {
	c.CanCancel = canCancel
	c.require(campaignsDeliveryStatusFieldCanCancel)
}

// SetEmailsCanceled sets the EmailsCanceled field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsDeliveryStatus) SetEmailsCanceled(emailsCanceled *int) {
	c.EmailsCanceled = emailsCanceled
	c.require(campaignsDeliveryStatusFieldEmailsCanceled)
}

// SetEmailsSent sets the EmailsSent field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsDeliveryStatus) SetEmailsSent(emailsSent *int) {
	c.EmailsSent = emailsSent
	c.require(campaignsDeliveryStatusFieldEmailsSent)
}

// SetEnabled sets the Enabled field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsDeliveryStatus) SetEnabled(enabled *bool) {
	c.Enabled = enabled
	c.require(campaignsDeliveryStatusFieldEnabled)
}

// SetStatus sets the Status field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsDeliveryStatus) SetStatus(status *CampaignsDeliveryStatusStatus) {
	c.Status = status
	c.require(campaignsDeliveryStatusFieldStatus)
}

func (c *CampaignsDeliveryStatus) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignsDeliveryStatus
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignsDeliveryStatus(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignsDeliveryStatus) MarshalJSON() ([]byte, error) {
	type embed CampaignsDeliveryStatus
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignsDeliveryStatus) String() string {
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
type CampaignsDeliveryStatusStatus string

const (
	CampaignsDeliveryStatusStatusDelivering CampaignsDeliveryStatusStatus = "delivering"
	CampaignsDeliveryStatusStatusDelivered  CampaignsDeliveryStatusStatus = "delivered"
	CampaignsDeliveryStatusStatusCanceling  CampaignsDeliveryStatusStatus = "canceling"
	CampaignsDeliveryStatusStatusCanceled   CampaignsDeliveryStatusStatus = "canceled"
)

func NewCampaignsDeliveryStatusStatusFromString(s string) (CampaignsDeliveryStatusStatus, error) {
	switch s {
	case "delivering":
		return CampaignsDeliveryStatusStatusDelivering, nil
	case "delivered":
		return CampaignsDeliveryStatusStatusDelivered, nil
	case "canceling":
		return CampaignsDeliveryStatusStatusCanceling, nil
	case "canceled":
		return CampaignsDeliveryStatusStatusCanceled, nil
	}
	var t CampaignsDeliveryStatusStatus
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (c CampaignsDeliveryStatusStatus) Ptr() *CampaignsDeliveryStatusStatus {
	return &c
}

var (
	campaignsLinksItemFieldHref         = big.NewInt(1 << 0)
	campaignsLinksItemFieldMethod       = big.NewInt(1 << 1)
	campaignsLinksItemFieldRel          = big.NewInt(1 << 2)
	campaignsLinksItemFieldSchema       = big.NewInt(1 << 3)
	campaignsLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type CampaignsLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *CampaignsLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (c *CampaignsLinksItem) GetHref() *string {
	if c == nil {
		return nil
	}
	return c.Href
}

func (c *CampaignsLinksItem) GetMethod() *CampaignsLinksItemMethod {
	if c == nil {
		return nil
	}
	return c.Method
}

func (c *CampaignsLinksItem) GetRel() *string {
	if c == nil {
		return nil
	}
	return c.Rel
}

func (c *CampaignsLinksItem) GetSchema() *string {
	if c == nil {
		return nil
	}
	return c.Schema
}

func (c *CampaignsLinksItem) GetTargetSchema() *string {
	if c == nil {
		return nil
	}
	return c.TargetSchema
}

func (c *CampaignsLinksItem) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignsLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsLinksItem) SetHref(href *string) {
	c.Href = href
	c.require(campaignsLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsLinksItem) SetMethod(method *CampaignsLinksItemMethod) {
	c.Method = method
	c.require(campaignsLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsLinksItem) SetRel(rel *string) {
	c.Rel = rel
	c.require(campaignsLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsLinksItem) SetSchema(schema *string) {
	c.Schema = schema
	c.require(campaignsLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsLinksItem) SetTargetSchema(targetSchema *string) {
	c.TargetSchema = targetSchema
	c.require(campaignsLinksItemFieldTargetSchema)
}

func (c *CampaignsLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignsLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignsLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignsLinksItem) MarshalJSON() ([]byte, error) {
	type embed CampaignsLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignsLinksItem) String() string {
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
type CampaignsLinksItemMethod string

const (
	CampaignsLinksItemMethodGet     CampaignsLinksItemMethod = "GET"
	CampaignsLinksItemMethodPost    CampaignsLinksItemMethod = "POST"
	CampaignsLinksItemMethodPut     CampaignsLinksItemMethod = "PUT"
	CampaignsLinksItemMethodPatch   CampaignsLinksItemMethod = "PATCH"
	CampaignsLinksItemMethodDelete  CampaignsLinksItemMethod = "DELETE"
	CampaignsLinksItemMethodOptions CampaignsLinksItemMethod = "OPTIONS"
	CampaignsLinksItemMethodHead    CampaignsLinksItemMethod = "HEAD"
)

func NewCampaignsLinksItemMethodFromString(s string) (CampaignsLinksItemMethod, error) {
	switch s {
	case "GET":
		return CampaignsLinksItemMethodGet, nil
	case "POST":
		return CampaignsLinksItemMethodPost, nil
	case "PUT":
		return CampaignsLinksItemMethodPut, nil
	case "PATCH":
		return CampaignsLinksItemMethodPatch, nil
	case "DELETE":
		return CampaignsLinksItemMethodDelete, nil
	case "OPTIONS":
		return CampaignsLinksItemMethodOptions, nil
	case "HEAD":
		return CampaignsLinksItemMethodHead, nil
	}
	var t CampaignsLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (c CampaignsLinksItemMethod) Ptr() *CampaignsLinksItemMethod {
	return &c
}

var (
	campaignsRecipientsFieldListID         = big.NewInt(1 << 0)
	campaignsRecipientsFieldListIsActive   = big.NewInt(1 << 1)
	campaignsRecipientsFieldListName       = big.NewInt(1 << 2)
	campaignsRecipientsFieldRecipientCount = big.NewInt(1 << 3)
	campaignsRecipientsFieldSegmentOpts    = big.NewInt(1 << 4)
	campaignsRecipientsFieldSegmentText    = big.NewInt(1 << 5)
	campaignsRecipientsFieldSegments       = big.NewInt(1 << 6)
)

// List settings for the campaign.
type CampaignsRecipients struct {
	// The unique list id.
	ListID *string `json:"list_id,omitempty" url:"list_id,omitempty"`
	// The status of the list used, namely if it's deleted or disabled.
	ListIsActive *bool `json:"list_is_active,omitempty" url:"list_is_active,omitempty"`
	// The name of the list.
	ListName *string `json:"list_name,omitempty" url:"list_name,omitempty"`
	// Count of the recipients on the associated list. Formatted as an integer.
	RecipientCount *int `json:"recipient_count,omitempty" url:"recipient_count,omitempty"`
	// An object representing all segmentation options. This object should contain a `saved_segment_id` to use an existing segment, or you can create a new segment by including both `match` and `conditions` options.
	SegmentOpts *CampaignsRecipientsSegmentOpts `json:"segment_opts,omitempty" url:"segment_opts,omitempty"`
	// A description of the [segment](https://mailchimp.com/help/create-and-send-to-a-segment/) used for the campaign. Formatted as a string marked up with HTML.
	SegmentText *string `json:"segment_text,omitempty" url:"segment_text,omitempty"`
	// The segments the campaign is sent to or excludes.
	Segments *CampaignsRecipientsSegments `json:"segments,omitempty" url:"segments,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignsRecipients) GetListID() *string {
	if c == nil {
		return nil
	}
	return c.ListID
}

func (c *CampaignsRecipients) GetListIsActive() *bool {
	if c == nil {
		return nil
	}
	return c.ListIsActive
}

func (c *CampaignsRecipients) GetListName() *string {
	if c == nil {
		return nil
	}
	return c.ListName
}

func (c *CampaignsRecipients) GetRecipientCount() *int {
	if c == nil {
		return nil
	}
	return c.RecipientCount
}

func (c *CampaignsRecipients) GetSegmentOpts() *CampaignsRecipientsSegmentOpts {
	if c == nil {
		return nil
	}
	return c.SegmentOpts
}

func (c *CampaignsRecipients) GetSegmentText() *string {
	if c == nil {
		return nil
	}
	return c.SegmentText
}

func (c *CampaignsRecipients) GetSegments() *CampaignsRecipientsSegments {
	if c == nil {
		return nil
	}
	return c.Segments
}

func (c *CampaignsRecipients) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignsRecipients) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetListID sets the ListID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsRecipients) SetListID(listID *string) {
	c.ListID = listID
	c.require(campaignsRecipientsFieldListID)
}

// SetListIsActive sets the ListIsActive field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsRecipients) SetListIsActive(listIsActive *bool) {
	c.ListIsActive = listIsActive
	c.require(campaignsRecipientsFieldListIsActive)
}

// SetListName sets the ListName field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsRecipients) SetListName(listName *string) {
	c.ListName = listName
	c.require(campaignsRecipientsFieldListName)
}

// SetRecipientCount sets the RecipientCount field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsRecipients) SetRecipientCount(recipientCount *int) {
	c.RecipientCount = recipientCount
	c.require(campaignsRecipientsFieldRecipientCount)
}

// SetSegmentOpts sets the SegmentOpts field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsRecipients) SetSegmentOpts(segmentOpts *CampaignsRecipientsSegmentOpts) {
	c.SegmentOpts = segmentOpts
	c.require(campaignsRecipientsFieldSegmentOpts)
}

// SetSegmentText sets the SegmentText field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsRecipients) SetSegmentText(segmentText *string) {
	c.SegmentText = segmentText
	c.require(campaignsRecipientsFieldSegmentText)
}

// SetSegments sets the Segments field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsRecipients) SetSegments(segments *CampaignsRecipientsSegments) {
	c.Segments = segments
	c.require(campaignsRecipientsFieldSegments)
}

func (c *CampaignsRecipients) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignsRecipients
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignsRecipients(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignsRecipients) MarshalJSON() ([]byte, error) {
	type embed CampaignsRecipients
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignsRecipients) String() string {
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
	campaignsRecipientsSegmentOptsFieldConditions        = big.NewInt(1 << 0)
	campaignsRecipientsSegmentOptsFieldMatch             = big.NewInt(1 << 1)
	campaignsRecipientsSegmentOptsFieldPrebuiltSegmentID = big.NewInt(1 << 2)
	campaignsRecipientsSegmentOptsFieldSavedSegmentID    = big.NewInt(1 << 3)
)

// An object representing all segmentation options. This object should contain a `saved_segment_id` to use an existing segment, or you can create a new segment by including both `match` and `conditions` options.
type CampaignsRecipientsSegmentOpts struct {
	Conditions *SegmentType `json:"conditions,omitempty" url:"conditions,omitempty"`
	// Segment match type.
	Match *CampaignsRecipientsSegmentOptsMatch `json:"match,omitempty" url:"match,omitempty"`
	// The prebuilt segment id, if a prebuilt segment has been designated for this campaign.
	PrebuiltSegmentID *string `json:"prebuilt_segment_id,omitempty" url:"prebuilt_segment_id,omitempty"`
	// The id for an existing saved segment.
	SavedSegmentID *CampaignsRecipientsSegmentOptsSavedSegmentID `json:"saved_segment_id,omitempty" url:"saved_segment_id,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignsRecipientsSegmentOpts) GetConditions() *SegmentType {
	if c == nil {
		return nil
	}
	return c.Conditions
}

func (c *CampaignsRecipientsSegmentOpts) GetMatch() *CampaignsRecipientsSegmentOptsMatch {
	if c == nil {
		return nil
	}
	return c.Match
}

func (c *CampaignsRecipientsSegmentOpts) GetPrebuiltSegmentID() *string {
	if c == nil {
		return nil
	}
	return c.PrebuiltSegmentID
}

func (c *CampaignsRecipientsSegmentOpts) GetSavedSegmentID() *CampaignsRecipientsSegmentOptsSavedSegmentID {
	if c == nil {
		return nil
	}
	return c.SavedSegmentID
}

func (c *CampaignsRecipientsSegmentOpts) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignsRecipientsSegmentOpts) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetConditions sets the Conditions field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsRecipientsSegmentOpts) SetConditions(conditions *SegmentType) {
	c.Conditions = conditions
	c.require(campaignsRecipientsSegmentOptsFieldConditions)
}

// SetMatch sets the Match field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsRecipientsSegmentOpts) SetMatch(match *CampaignsRecipientsSegmentOptsMatch) {
	c.Match = match
	c.require(campaignsRecipientsSegmentOptsFieldMatch)
}

// SetPrebuiltSegmentID sets the PrebuiltSegmentID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsRecipientsSegmentOpts) SetPrebuiltSegmentID(prebuiltSegmentID *string) {
	c.PrebuiltSegmentID = prebuiltSegmentID
	c.require(campaignsRecipientsSegmentOptsFieldPrebuiltSegmentID)
}

// SetSavedSegmentID sets the SavedSegmentID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsRecipientsSegmentOpts) SetSavedSegmentID(savedSegmentID *CampaignsRecipientsSegmentOptsSavedSegmentID) {
	c.SavedSegmentID = savedSegmentID
	c.require(campaignsRecipientsSegmentOptsFieldSavedSegmentID)
}

func (c *CampaignsRecipientsSegmentOpts) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignsRecipientsSegmentOpts
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignsRecipientsSegmentOpts(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignsRecipientsSegmentOpts) MarshalJSON() ([]byte, error) {
	type embed CampaignsRecipientsSegmentOpts
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignsRecipientsSegmentOpts) String() string {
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

// Segment match type.
type CampaignsRecipientsSegmentOptsMatch string

const (
	CampaignsRecipientsSegmentOptsMatchAny CampaignsRecipientsSegmentOptsMatch = "any"
	CampaignsRecipientsSegmentOptsMatchAll CampaignsRecipientsSegmentOptsMatch = "all"
)

func NewCampaignsRecipientsSegmentOptsMatchFromString(s string) (CampaignsRecipientsSegmentOptsMatch, error) {
	switch s {
	case "any":
		return CampaignsRecipientsSegmentOptsMatchAny, nil
	case "all":
		return CampaignsRecipientsSegmentOptsMatchAll, nil
	}
	var t CampaignsRecipientsSegmentOptsMatch
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (c CampaignsRecipientsSegmentOptsMatch) Ptr() *CampaignsRecipientsSegmentOptsMatch {
	return &c
}

// The id for an existing saved segment.
type CampaignsRecipientsSegmentOptsSavedSegmentID struct {
	Integer int
	String  string

	typ string
}

func (c *CampaignsRecipientsSegmentOptsSavedSegmentID) GetInteger() int {
	if c == nil {
		return 0
	}
	return c.Integer
}

func (c *CampaignsRecipientsSegmentOptsSavedSegmentID) GetString() string {
	if c == nil {
		return ""
	}
	return c.String
}

func (c *CampaignsRecipientsSegmentOptsSavedSegmentID) UnmarshalJSON(data []byte) error {
	var valueInteger int
	if err := json.Unmarshal(data, &valueInteger); err == nil {
		c.typ = "Integer"
		c.Integer = valueInteger
		return nil
	}
	var valueString string
	if err := json.Unmarshal(data, &valueString); err == nil {
		c.typ = "String"
		c.String = valueString
		return nil
	}
	return fmt.Errorf("%s cannot be deserialized as a %T", data, c)
}

func (c CampaignsRecipientsSegmentOptsSavedSegmentID) MarshalJSON() ([]byte, error) {
	if c.typ == "Integer" || c.Integer != 0 {
		return json.Marshal(c.Integer)
	}
	if c.typ == "String" || c.String != "" {
		return json.Marshal(c.String)
	}
	return nil, fmt.Errorf("type %T does not include a non-empty union type", c)
}

type CampaignsRecipientsSegmentOptsSavedSegmentIDVisitor interface {
	VisitInteger(int) error
	VisitString(string) error
}

func (c *CampaignsRecipientsSegmentOptsSavedSegmentID) Accept(visitor CampaignsRecipientsSegmentOptsSavedSegmentIDVisitor) error {
	if c.typ == "Integer" || c.Integer != 0 {
		return visitor.VisitInteger(c.Integer)
	}
	if c.typ == "String" || c.String != "" {
		return visitor.VisitString(c.String)
	}
	return fmt.Errorf("type %T does not include a non-empty union type", c)
}

var (
	campaignsRecipientsSegmentsFieldExcluded = big.NewInt(1 << 0)
	campaignsRecipientsSegmentsFieldTargets  = big.NewInt(1 << 1)
)

// The segments the campaign is sent to or excludes.
type CampaignsRecipientsSegments struct {
	// Segments whose contacts are excluded from the campaign's recipients.
	Excluded []*CampaignsRecipientsSegmentsExcludedItem `json:"excluded,omitempty" url:"excluded,omitempty"`
	// Segments the campaign is sent to.
	Targets []*CampaignsRecipientsSegmentsTargetsItem `json:"targets,omitempty" url:"targets,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignsRecipientsSegments) GetExcluded() []*CampaignsRecipientsSegmentsExcludedItem {
	if c == nil {
		return nil
	}
	return c.Excluded
}

func (c *CampaignsRecipientsSegments) GetTargets() []*CampaignsRecipientsSegmentsTargetsItem {
	if c == nil {
		return nil
	}
	return c.Targets
}

func (c *CampaignsRecipientsSegments) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignsRecipientsSegments) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetExcluded sets the Excluded field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsRecipientsSegments) SetExcluded(excluded []*CampaignsRecipientsSegmentsExcludedItem) {
	c.Excluded = excluded
	c.require(campaignsRecipientsSegmentsFieldExcluded)
}

// SetTargets sets the Targets field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsRecipientsSegments) SetTargets(targets []*CampaignsRecipientsSegmentsTargetsItem) {
	c.Targets = targets
	c.require(campaignsRecipientsSegmentsFieldTargets)
}

func (c *CampaignsRecipientsSegments) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignsRecipientsSegments
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignsRecipientsSegments(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignsRecipientsSegments) MarshalJSON() ([]byte, error) {
	type embed CampaignsRecipientsSegments
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignsRecipientsSegments) String() string {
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
	campaignsRecipientsSegmentsExcludedItemFieldID   = big.NewInt(1 << 0)
	campaignsRecipientsSegmentsExcludedItemFieldName = big.NewInt(1 << 1)
	campaignsRecipientsSegmentsExcludedItemFieldType = big.NewInt(1 << 2)
)

type CampaignsRecipientsSegmentsExcludedItem struct {
	// The id of the excluded segment. Advanced segments use their UUID, which can be sent back in a request; saved and static segments use their integer id as a string. Segments the API can only keep, such as `custom` conditions, have no id; send them back as listed to keep them.
	ID *string `json:"id,omitempty" url:"id,omitempty"`
	// The name of the excluded segment.
	Name *string `json:"name,omitempty" url:"name,omitempty"`
	// The kind of segment, such as `saved`, `static`, `saved_pro`, `prebuilt` or `external`.
	Type *string `json:"type,omitempty" url:"type,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignsRecipientsSegmentsExcludedItem) GetID() *string {
	if c == nil {
		return nil
	}
	return c.ID
}

func (c *CampaignsRecipientsSegmentsExcludedItem) GetName() *string {
	if c == nil {
		return nil
	}
	return c.Name
}

func (c *CampaignsRecipientsSegmentsExcludedItem) GetType() *string {
	if c == nil {
		return nil
	}
	return c.Type
}

func (c *CampaignsRecipientsSegmentsExcludedItem) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignsRecipientsSegmentsExcludedItem) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsRecipientsSegmentsExcludedItem) SetID(id *string) {
	c.ID = id
	c.require(campaignsRecipientsSegmentsExcludedItemFieldID)
}

// SetName sets the Name field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsRecipientsSegmentsExcludedItem) SetName(name *string) {
	c.Name = name
	c.require(campaignsRecipientsSegmentsExcludedItemFieldName)
}

// SetType sets the Type field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsRecipientsSegmentsExcludedItem) SetType(type_ *string) {
	c.Type = type_
	c.require(campaignsRecipientsSegmentsExcludedItemFieldType)
}

func (c *CampaignsRecipientsSegmentsExcludedItem) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignsRecipientsSegmentsExcludedItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignsRecipientsSegmentsExcludedItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignsRecipientsSegmentsExcludedItem) MarshalJSON() ([]byte, error) {
	type embed CampaignsRecipientsSegmentsExcludedItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignsRecipientsSegmentsExcludedItem) String() string {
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
	campaignsRecipientsSegmentsTargetsItemFieldDefinition = big.NewInt(1 << 0)
	campaignsRecipientsSegmentsTargetsItemFieldID         = big.NewInt(1 << 1)
	campaignsRecipientsSegmentsTargetsItemFieldName       = big.NewInt(1 << 2)
	campaignsRecipientsSegmentsTargetsItemFieldType       = big.NewInt(1 << 3)
)

type CampaignsRecipientsSegmentsTargetsItem struct {
	// For `custom_pro` targets, the advanced conditions written for this campaign, in the shape Add Segment (`POST /3.0/segments`) takes, so they can be sent back unchanged. Other segments have an `id` instead.
	Definition map[string]any `json:"definition,omitempty" url:"definition,omitempty"`
	// The id of the segment. Advanced segments use their UUID, which can be sent back in a request; saved and static segments use their integer id as a string. Segments the API can only keep, such as `custom` conditions, have no id; send them back as listed to keep them.
	ID *string `json:"id,omitempty" url:"id,omitempty"`
	// The name of the segment.
	Name *string `json:"name,omitempty" url:"name,omitempty"`
	// The kind of segment, such as `saved`, `static`, `saved_pro`, `prebuilt`, `custom`, `custom_pro` or `external`.
	Type *string `json:"type,omitempty" url:"type,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignsRecipientsSegmentsTargetsItem) GetDefinition() map[string]any {
	if c == nil {
		return nil
	}
	return c.Definition
}

func (c *CampaignsRecipientsSegmentsTargetsItem) GetID() *string {
	if c == nil {
		return nil
	}
	return c.ID
}

func (c *CampaignsRecipientsSegmentsTargetsItem) GetName() *string {
	if c == nil {
		return nil
	}
	return c.Name
}

func (c *CampaignsRecipientsSegmentsTargetsItem) GetType() *string {
	if c == nil {
		return nil
	}
	return c.Type
}

func (c *CampaignsRecipientsSegmentsTargetsItem) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignsRecipientsSegmentsTargetsItem) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetDefinition sets the Definition field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsRecipientsSegmentsTargetsItem) SetDefinition(definition map[string]any) {
	c.Definition = definition
	c.require(campaignsRecipientsSegmentsTargetsItemFieldDefinition)
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsRecipientsSegmentsTargetsItem) SetID(id *string) {
	c.ID = id
	c.require(campaignsRecipientsSegmentsTargetsItemFieldID)
}

// SetName sets the Name field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsRecipientsSegmentsTargetsItem) SetName(name *string) {
	c.Name = name
	c.require(campaignsRecipientsSegmentsTargetsItemFieldName)
}

// SetType sets the Type field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsRecipientsSegmentsTargetsItem) SetType(type_ *string) {
	c.Type = type_
	c.require(campaignsRecipientsSegmentsTargetsItemFieldType)
}

func (c *CampaignsRecipientsSegmentsTargetsItem) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignsRecipientsSegmentsTargetsItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignsRecipientsSegmentsTargetsItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignsRecipientsSegmentsTargetsItem) MarshalJSON() ([]byte, error) {
	type embed CampaignsRecipientsSegmentsTargetsItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignsRecipientsSegmentsTargetsItem) String() string {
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
	campaignsReportSummaryFieldClickRate        = big.NewInt(1 << 0)
	campaignsReportSummaryFieldClicks           = big.NewInt(1 << 1)
	campaignsReportSummaryFieldEcommerce        = big.NewInt(1 << 2)
	campaignsReportSummaryFieldOpenRate         = big.NewInt(1 << 3)
	campaignsReportSummaryFieldOpens            = big.NewInt(1 << 4)
	campaignsReportSummaryFieldSubscriberClicks = big.NewInt(1 << 5)
	campaignsReportSummaryFieldUniqueOpens      = big.NewInt(1 << 6)
)

// For sent campaigns, a summary of opens, clicks, and e-commerce data.
type CampaignsReportSummary struct {
	// The number of unique clicks divided by the total number of successful deliveries.
	ClickRate *float64 `json:"click_rate,omitempty" url:"click_rate,omitempty"`
	// The total number of clicks for an campaign.
	Clicks *int `json:"clicks,omitempty" url:"clicks,omitempty"`
	// E-Commerce stats for a campaign.
	Ecommerce *CampaignsReportSummaryEcommerce `json:"ecommerce,omitempty" url:"ecommerce,omitempty"`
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

func (c *CampaignsReportSummary) GetClickRate() *float64 {
	if c == nil {
		return nil
	}
	return c.ClickRate
}

func (c *CampaignsReportSummary) GetClicks() *int {
	if c == nil {
		return nil
	}
	return c.Clicks
}

func (c *CampaignsReportSummary) GetEcommerce() *CampaignsReportSummaryEcommerce {
	if c == nil {
		return nil
	}
	return c.Ecommerce
}

func (c *CampaignsReportSummary) GetOpenRate() *float64 {
	if c == nil {
		return nil
	}
	return c.OpenRate
}

func (c *CampaignsReportSummary) GetOpens() *int {
	if c == nil {
		return nil
	}
	return c.Opens
}

func (c *CampaignsReportSummary) GetSubscriberClicks() *int {
	if c == nil {
		return nil
	}
	return c.SubscriberClicks
}

func (c *CampaignsReportSummary) GetUniqueOpens() *int {
	if c == nil {
		return nil
	}
	return c.UniqueOpens
}

func (c *CampaignsReportSummary) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignsReportSummary) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetClickRate sets the ClickRate field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsReportSummary) SetClickRate(clickRate *float64) {
	c.ClickRate = clickRate
	c.require(campaignsReportSummaryFieldClickRate)
}

// SetClicks sets the Clicks field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsReportSummary) SetClicks(clicks *int) {
	c.Clicks = clicks
	c.require(campaignsReportSummaryFieldClicks)
}

// SetEcommerce sets the Ecommerce field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsReportSummary) SetEcommerce(ecommerce *CampaignsReportSummaryEcommerce) {
	c.Ecommerce = ecommerce
	c.require(campaignsReportSummaryFieldEcommerce)
}

// SetOpenRate sets the OpenRate field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsReportSummary) SetOpenRate(openRate *float64) {
	c.OpenRate = openRate
	c.require(campaignsReportSummaryFieldOpenRate)
}

// SetOpens sets the Opens field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsReportSummary) SetOpens(opens *int) {
	c.Opens = opens
	c.require(campaignsReportSummaryFieldOpens)
}

// SetSubscriberClicks sets the SubscriberClicks field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsReportSummary) SetSubscriberClicks(subscriberClicks *int) {
	c.SubscriberClicks = subscriberClicks
	c.require(campaignsReportSummaryFieldSubscriberClicks)
}

// SetUniqueOpens sets the UniqueOpens field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsReportSummary) SetUniqueOpens(uniqueOpens *int) {
	c.UniqueOpens = uniqueOpens
	c.require(campaignsReportSummaryFieldUniqueOpens)
}

func (c *CampaignsReportSummary) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignsReportSummary
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignsReportSummary(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignsReportSummary) MarshalJSON() ([]byte, error) {
	type embed CampaignsReportSummary
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignsReportSummary) String() string {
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
	campaignsReportSummaryEcommerceFieldTotalOrders  = big.NewInt(1 << 0)
	campaignsReportSummaryEcommerceFieldTotalRevenue = big.NewInt(1 << 1)
	campaignsReportSummaryEcommerceFieldTotalSpent   = big.NewInt(1 << 2)
)

// E-Commerce stats for a campaign.
type CampaignsReportSummaryEcommerce struct {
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

func (c *CampaignsReportSummaryEcommerce) GetTotalOrders() *int {
	if c == nil {
		return nil
	}
	return c.TotalOrders
}

func (c *CampaignsReportSummaryEcommerce) GetTotalRevenue() *float64 {
	if c == nil {
		return nil
	}
	return c.TotalRevenue
}

func (c *CampaignsReportSummaryEcommerce) GetTotalSpent() *float64 {
	if c == nil {
		return nil
	}
	return c.TotalSpent
}

func (c *CampaignsReportSummaryEcommerce) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignsReportSummaryEcommerce) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetTotalOrders sets the TotalOrders field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsReportSummaryEcommerce) SetTotalOrders(totalOrders *int) {
	c.TotalOrders = totalOrders
	c.require(campaignsReportSummaryEcommerceFieldTotalOrders)
}

// SetTotalRevenue sets the TotalRevenue field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsReportSummaryEcommerce) SetTotalRevenue(totalRevenue *float64) {
	c.TotalRevenue = totalRevenue
	c.require(campaignsReportSummaryEcommerceFieldTotalRevenue)
}

// SetTotalSpent sets the TotalSpent field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsReportSummaryEcommerce) SetTotalSpent(totalSpent *float64) {
	c.TotalSpent = totalSpent
	c.require(campaignsReportSummaryEcommerceFieldTotalSpent)
}

func (c *CampaignsReportSummaryEcommerce) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignsReportSummaryEcommerce
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignsReportSummaryEcommerce(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignsReportSummaryEcommerce) MarshalJSON() ([]byte, error) {
	type embed CampaignsReportSummaryEcommerce
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignsReportSummaryEcommerce) String() string {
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
	campaignsResendShortcutEligibilityFieldToNewSubscribers = big.NewInt(1 << 0)
	campaignsResendShortcutEligibilityFieldToNonClickers    = big.NewInt(1 << 1)
	campaignsResendShortcutEligibilityFieldToNonOpeners     = big.NewInt(1 << 2)
	campaignsResendShortcutEligibilityFieldToNonPurchasers  = big.NewInt(1 << 3)
)

// Determines if the campaign qualifies for the Campaign Resend Shortcuts. Only included when query parameter `include_resend_shortcuts` is `true`.
type CampaignsResendShortcutEligibility struct {
	// Determines if the campaign qualifies to be resent to new subscribers.
	ToNewSubscribers *CampaignsResendShortcutEligibilityToNewSubscribers `json:"to_new_subscribers,omitempty" url:"to_new_subscribers,omitempty"`
	// Determines if the campaign qualifies to be resent to non-clickers.
	ToNonClickers *CampaignsResendShortcutEligibilityToNonClickers `json:"to_non_clickers,omitempty" url:"to_non_clickers,omitempty"`
	// Determines if the campaign qualifies to be resent to non-openers.
	ToNonOpeners *CampaignsResendShortcutEligibilityToNonOpeners `json:"to_non_openers,omitempty" url:"to_non_openers,omitempty"`
	// Determines if the campaign qualifies to be resent to non-purchasers.
	ToNonPurchasers *CampaignsResendShortcutEligibilityToNonPurchasers `json:"to_non_purchasers,omitempty" url:"to_non_purchasers,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignsResendShortcutEligibility) GetToNewSubscribers() *CampaignsResendShortcutEligibilityToNewSubscribers {
	if c == nil {
		return nil
	}
	return c.ToNewSubscribers
}

func (c *CampaignsResendShortcutEligibility) GetToNonClickers() *CampaignsResendShortcutEligibilityToNonClickers {
	if c == nil {
		return nil
	}
	return c.ToNonClickers
}

func (c *CampaignsResendShortcutEligibility) GetToNonOpeners() *CampaignsResendShortcutEligibilityToNonOpeners {
	if c == nil {
		return nil
	}
	return c.ToNonOpeners
}

func (c *CampaignsResendShortcutEligibility) GetToNonPurchasers() *CampaignsResendShortcutEligibilityToNonPurchasers {
	if c == nil {
		return nil
	}
	return c.ToNonPurchasers
}

func (c *CampaignsResendShortcutEligibility) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignsResendShortcutEligibility) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetToNewSubscribers sets the ToNewSubscribers field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsResendShortcutEligibility) SetToNewSubscribers(toNewSubscribers *CampaignsResendShortcutEligibilityToNewSubscribers) {
	c.ToNewSubscribers = toNewSubscribers
	c.require(campaignsResendShortcutEligibilityFieldToNewSubscribers)
}

// SetToNonClickers sets the ToNonClickers field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsResendShortcutEligibility) SetToNonClickers(toNonClickers *CampaignsResendShortcutEligibilityToNonClickers) {
	c.ToNonClickers = toNonClickers
	c.require(campaignsResendShortcutEligibilityFieldToNonClickers)
}

// SetToNonOpeners sets the ToNonOpeners field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsResendShortcutEligibility) SetToNonOpeners(toNonOpeners *CampaignsResendShortcutEligibilityToNonOpeners) {
	c.ToNonOpeners = toNonOpeners
	c.require(campaignsResendShortcutEligibilityFieldToNonOpeners)
}

// SetToNonPurchasers sets the ToNonPurchasers field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsResendShortcutEligibility) SetToNonPurchasers(toNonPurchasers *CampaignsResendShortcutEligibilityToNonPurchasers) {
	c.ToNonPurchasers = toNonPurchasers
	c.require(campaignsResendShortcutEligibilityFieldToNonPurchasers)
}

func (c *CampaignsResendShortcutEligibility) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignsResendShortcutEligibility
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignsResendShortcutEligibility(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignsResendShortcutEligibility) MarshalJSON() ([]byte, error) {
	type embed CampaignsResendShortcutEligibility
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignsResendShortcutEligibility) String() string {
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
	campaignsResendShortcutEligibilityToNewSubscribersFieldIsEligible = big.NewInt(1 << 0)
	campaignsResendShortcutEligibilityToNewSubscribersFieldReason     = big.NewInt(1 << 1)
)

// Determines if the campaign qualifies to be resent to new subscribers.
type CampaignsResendShortcutEligibilityToNewSubscribers struct {
	// Determines if the campaign qualifies to be resent to this segment.
	IsEligible *bool `json:"is_eligible,omitempty" url:"is_eligible,omitempty"`
	// The reason the campaign is not eligible to be resent to this segment.
	Reason *string `json:"reason,omitempty" url:"reason,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignsResendShortcutEligibilityToNewSubscribers) GetIsEligible() *bool {
	if c == nil {
		return nil
	}
	return c.IsEligible
}

func (c *CampaignsResendShortcutEligibilityToNewSubscribers) GetReason() *string {
	if c == nil {
		return nil
	}
	return c.Reason
}

func (c *CampaignsResendShortcutEligibilityToNewSubscribers) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignsResendShortcutEligibilityToNewSubscribers) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetIsEligible sets the IsEligible field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsResendShortcutEligibilityToNewSubscribers) SetIsEligible(isEligible *bool) {
	c.IsEligible = isEligible
	c.require(campaignsResendShortcutEligibilityToNewSubscribersFieldIsEligible)
}

// SetReason sets the Reason field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsResendShortcutEligibilityToNewSubscribers) SetReason(reason *string) {
	c.Reason = reason
	c.require(campaignsResendShortcutEligibilityToNewSubscribersFieldReason)
}

func (c *CampaignsResendShortcutEligibilityToNewSubscribers) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignsResendShortcutEligibilityToNewSubscribers
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignsResendShortcutEligibilityToNewSubscribers(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignsResendShortcutEligibilityToNewSubscribers) MarshalJSON() ([]byte, error) {
	type embed CampaignsResendShortcutEligibilityToNewSubscribers
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignsResendShortcutEligibilityToNewSubscribers) String() string {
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
	campaignsResendShortcutEligibilityToNonClickersFieldIsEligible = big.NewInt(1 << 0)
	campaignsResendShortcutEligibilityToNonClickersFieldReason     = big.NewInt(1 << 1)
)

// Determines if the campaign qualifies to be resent to non-clickers.
type CampaignsResendShortcutEligibilityToNonClickers struct {
	// Determines if the campaign qualifies to be resent to this segment.
	IsEligible *bool `json:"is_eligible,omitempty" url:"is_eligible,omitempty"`
	// The reason the campaign is not eligible to be resent to this segment.
	Reason *string `json:"reason,omitempty" url:"reason,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignsResendShortcutEligibilityToNonClickers) GetIsEligible() *bool {
	if c == nil {
		return nil
	}
	return c.IsEligible
}

func (c *CampaignsResendShortcutEligibilityToNonClickers) GetReason() *string {
	if c == nil {
		return nil
	}
	return c.Reason
}

func (c *CampaignsResendShortcutEligibilityToNonClickers) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignsResendShortcutEligibilityToNonClickers) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetIsEligible sets the IsEligible field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsResendShortcutEligibilityToNonClickers) SetIsEligible(isEligible *bool) {
	c.IsEligible = isEligible
	c.require(campaignsResendShortcutEligibilityToNonClickersFieldIsEligible)
}

// SetReason sets the Reason field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsResendShortcutEligibilityToNonClickers) SetReason(reason *string) {
	c.Reason = reason
	c.require(campaignsResendShortcutEligibilityToNonClickersFieldReason)
}

func (c *CampaignsResendShortcutEligibilityToNonClickers) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignsResendShortcutEligibilityToNonClickers
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignsResendShortcutEligibilityToNonClickers(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignsResendShortcutEligibilityToNonClickers) MarshalJSON() ([]byte, error) {
	type embed CampaignsResendShortcutEligibilityToNonClickers
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignsResendShortcutEligibilityToNonClickers) String() string {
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
	campaignsResendShortcutEligibilityToNonOpenersFieldIsEligible = big.NewInt(1 << 0)
	campaignsResendShortcutEligibilityToNonOpenersFieldReason     = big.NewInt(1 << 1)
)

// Determines if the campaign qualifies to be resent to non-openers.
type CampaignsResendShortcutEligibilityToNonOpeners struct {
	// Determines if the campaign qualifies to be resent to this segment.
	IsEligible *bool `json:"is_eligible,omitempty" url:"is_eligible,omitempty"`
	// The reason the campaign is not eligible to be resent to this segment.
	Reason *string `json:"reason,omitempty" url:"reason,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignsResendShortcutEligibilityToNonOpeners) GetIsEligible() *bool {
	if c == nil {
		return nil
	}
	return c.IsEligible
}

func (c *CampaignsResendShortcutEligibilityToNonOpeners) GetReason() *string {
	if c == nil {
		return nil
	}
	return c.Reason
}

func (c *CampaignsResendShortcutEligibilityToNonOpeners) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignsResendShortcutEligibilityToNonOpeners) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetIsEligible sets the IsEligible field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsResendShortcutEligibilityToNonOpeners) SetIsEligible(isEligible *bool) {
	c.IsEligible = isEligible
	c.require(campaignsResendShortcutEligibilityToNonOpenersFieldIsEligible)
}

// SetReason sets the Reason field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsResendShortcutEligibilityToNonOpeners) SetReason(reason *string) {
	c.Reason = reason
	c.require(campaignsResendShortcutEligibilityToNonOpenersFieldReason)
}

func (c *CampaignsResendShortcutEligibilityToNonOpeners) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignsResendShortcutEligibilityToNonOpeners
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignsResendShortcutEligibilityToNonOpeners(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignsResendShortcutEligibilityToNonOpeners) MarshalJSON() ([]byte, error) {
	type embed CampaignsResendShortcutEligibilityToNonOpeners
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignsResendShortcutEligibilityToNonOpeners) String() string {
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
	campaignsResendShortcutEligibilityToNonPurchasersFieldIsEligible = big.NewInt(1 << 0)
	campaignsResendShortcutEligibilityToNonPurchasersFieldReason     = big.NewInt(1 << 1)
)

// Determines if the campaign qualifies to be resent to non-purchasers.
type CampaignsResendShortcutEligibilityToNonPurchasers struct {
	// Determines if the campaign qualifies to be resent to this segment.
	IsEligible *bool `json:"is_eligible,omitempty" url:"is_eligible,omitempty"`
	// The reason the campaign is not eligible to be resent to this segment.
	Reason *string `json:"reason,omitempty" url:"reason,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignsResendShortcutEligibilityToNonPurchasers) GetIsEligible() *bool {
	if c == nil {
		return nil
	}
	return c.IsEligible
}

func (c *CampaignsResendShortcutEligibilityToNonPurchasers) GetReason() *string {
	if c == nil {
		return nil
	}
	return c.Reason
}

func (c *CampaignsResendShortcutEligibilityToNonPurchasers) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignsResendShortcutEligibilityToNonPurchasers) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetIsEligible sets the IsEligible field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsResendShortcutEligibilityToNonPurchasers) SetIsEligible(isEligible *bool) {
	c.IsEligible = isEligible
	c.require(campaignsResendShortcutEligibilityToNonPurchasersFieldIsEligible)
}

// SetReason sets the Reason field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsResendShortcutEligibilityToNonPurchasers) SetReason(reason *string) {
	c.Reason = reason
	c.require(campaignsResendShortcutEligibilityToNonPurchasersFieldReason)
}

func (c *CampaignsResendShortcutEligibilityToNonPurchasers) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignsResendShortcutEligibilityToNonPurchasers
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignsResendShortcutEligibilityToNonPurchasers(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignsResendShortcutEligibilityToNonPurchasers) MarshalJSON() ([]byte, error) {
	type embed CampaignsResendShortcutEligibilityToNonPurchasers
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignsResendShortcutEligibilityToNonPurchasers) String() string {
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
	campaignsResendShortcutUsageFieldOriginalCampaign  = big.NewInt(1 << 0)
	campaignsResendShortcutUsageFieldShortcutCampaigns = big.NewInt(1 << 1)
)

// Information about campaigns related through shortcuts.
type CampaignsResendShortcutUsage struct {
	// The original campaign that was resent.
	OriginalCampaign *CampaignsResendShortcutUsageOriginalCampaign `json:"original_campaign,omitempty" url:"original_campaign,omitempty"`
	// Campaigns that were created from Campaign Resend Shortcuts for this campaign
	ShortcutCampaigns []*CampaignsResendShortcutUsageShortcutCampaignsItem `json:"shortcut_campaigns,omitempty" url:"shortcut_campaigns,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignsResendShortcutUsage) GetOriginalCampaign() *CampaignsResendShortcutUsageOriginalCampaign {
	if c == nil {
		return nil
	}
	return c.OriginalCampaign
}

func (c *CampaignsResendShortcutUsage) GetShortcutCampaigns() []*CampaignsResendShortcutUsageShortcutCampaignsItem {
	if c == nil {
		return nil
	}
	return c.ShortcutCampaigns
}

func (c *CampaignsResendShortcutUsage) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignsResendShortcutUsage) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetOriginalCampaign sets the OriginalCampaign field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsResendShortcutUsage) SetOriginalCampaign(originalCampaign *CampaignsResendShortcutUsageOriginalCampaign) {
	c.OriginalCampaign = originalCampaign
	c.require(campaignsResendShortcutUsageFieldOriginalCampaign)
}

// SetShortcutCampaigns sets the ShortcutCampaigns field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsResendShortcutUsage) SetShortcutCampaigns(shortcutCampaigns []*CampaignsResendShortcutUsageShortcutCampaignsItem) {
	c.ShortcutCampaigns = shortcutCampaigns
	c.require(campaignsResendShortcutUsageFieldShortcutCampaigns)
}

func (c *CampaignsResendShortcutUsage) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignsResendShortcutUsage
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignsResendShortcutUsage(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignsResendShortcutUsage) MarshalJSON() ([]byte, error) {
	type embed CampaignsResendShortcutUsage
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignsResendShortcutUsage) String() string {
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
	campaignsResendShortcutUsageOriginalCampaignFieldID           = big.NewInt(1 << 0)
	campaignsResendShortcutUsageOriginalCampaignFieldShortcutType = big.NewInt(1 << 1)
	campaignsResendShortcutUsageOriginalCampaignFieldTitle        = big.NewInt(1 << 2)
	campaignsResendShortcutUsageOriginalCampaignFieldWebID        = big.NewInt(1 << 3)
)

// The original campaign that was resent.
type CampaignsResendShortcutUsageOriginalCampaign struct {
	// ID for the resent campaign.
	ID *string `json:"id,omitempty" url:"id,omitempty"`
	// Which campaign resend shortcut was used.
	ShortcutType *CampaignsResendShortcutUsageOriginalCampaignShortcutType `json:"shortcut_type,omitempty" url:"shortcut_type,omitempty"`
	// The title of the original campaign.
	Title *string `json:"title,omitempty" url:"title,omitempty"`
	// The ID for the resent campaign used in the Mailchimp web application. View this campaign in your Mailchimp account at `https://{dc}.admin.mailchimp.com/campaigns/show/?id={web_id}`.
	WebID *int `json:"web_id,omitempty" url:"web_id,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignsResendShortcutUsageOriginalCampaign) GetID() *string {
	if c == nil {
		return nil
	}
	return c.ID
}

func (c *CampaignsResendShortcutUsageOriginalCampaign) GetShortcutType() *CampaignsResendShortcutUsageOriginalCampaignShortcutType {
	if c == nil {
		return nil
	}
	return c.ShortcutType
}

func (c *CampaignsResendShortcutUsageOriginalCampaign) GetTitle() *string {
	if c == nil {
		return nil
	}
	return c.Title
}

func (c *CampaignsResendShortcutUsageOriginalCampaign) GetWebID() *int {
	if c == nil {
		return nil
	}
	return c.WebID
}

func (c *CampaignsResendShortcutUsageOriginalCampaign) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignsResendShortcutUsageOriginalCampaign) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsResendShortcutUsageOriginalCampaign) SetID(id *string) {
	c.ID = id
	c.require(campaignsResendShortcutUsageOriginalCampaignFieldID)
}

// SetShortcutType sets the ShortcutType field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsResendShortcutUsageOriginalCampaign) SetShortcutType(shortcutType *CampaignsResendShortcutUsageOriginalCampaignShortcutType) {
	c.ShortcutType = shortcutType
	c.require(campaignsResendShortcutUsageOriginalCampaignFieldShortcutType)
}

// SetTitle sets the Title field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsResendShortcutUsageOriginalCampaign) SetTitle(title *string) {
	c.Title = title
	c.require(campaignsResendShortcutUsageOriginalCampaignFieldTitle)
}

// SetWebID sets the WebID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsResendShortcutUsageOriginalCampaign) SetWebID(webID *int) {
	c.WebID = webID
	c.require(campaignsResendShortcutUsageOriginalCampaignFieldWebID)
}

func (c *CampaignsResendShortcutUsageOriginalCampaign) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignsResendShortcutUsageOriginalCampaign
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignsResendShortcutUsageOriginalCampaign(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignsResendShortcutUsageOriginalCampaign) MarshalJSON() ([]byte, error) {
	type embed CampaignsResendShortcutUsageOriginalCampaign
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignsResendShortcutUsageOriginalCampaign) String() string {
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

// Which campaign resend shortcut was used.
type CampaignsResendShortcutUsageOriginalCampaignShortcutType string

const (
	CampaignsResendShortcutUsageOriginalCampaignShortcutTypeNonOpeners     CampaignsResendShortcutUsageOriginalCampaignShortcutType = "non_openers"
	CampaignsResendShortcutUsageOriginalCampaignShortcutTypeNewSubscribers CampaignsResendShortcutUsageOriginalCampaignShortcutType = "new_subscribers"
	CampaignsResendShortcutUsageOriginalCampaignShortcutTypeNonClickers    CampaignsResendShortcutUsageOriginalCampaignShortcutType = "non_clickers"
	CampaignsResendShortcutUsageOriginalCampaignShortcutTypeNonPurchasers  CampaignsResendShortcutUsageOriginalCampaignShortcutType = "non_purchasers"
)

func NewCampaignsResendShortcutUsageOriginalCampaignShortcutTypeFromString(s string) (CampaignsResendShortcutUsageOriginalCampaignShortcutType, error) {
	switch s {
	case "non_openers":
		return CampaignsResendShortcutUsageOriginalCampaignShortcutTypeNonOpeners, nil
	case "new_subscribers":
		return CampaignsResendShortcutUsageOriginalCampaignShortcutTypeNewSubscribers, nil
	case "non_clickers":
		return CampaignsResendShortcutUsageOriginalCampaignShortcutTypeNonClickers, nil
	case "non_purchasers":
		return CampaignsResendShortcutUsageOriginalCampaignShortcutTypeNonPurchasers, nil
	}
	var t CampaignsResendShortcutUsageOriginalCampaignShortcutType
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (c CampaignsResendShortcutUsageOriginalCampaignShortcutType) Ptr() *CampaignsResendShortcutUsageOriginalCampaignShortcutType {
	return &c
}

var (
	campaignsResendShortcutUsageShortcutCampaignsItemFieldID           = big.NewInt(1 << 0)
	campaignsResendShortcutUsageShortcutCampaignsItemFieldSendTime     = big.NewInt(1 << 1)
	campaignsResendShortcutUsageShortcutCampaignsItemFieldShortcutType = big.NewInt(1 << 2)
	campaignsResendShortcutUsageShortcutCampaignsItemFieldStatus       = big.NewInt(1 << 3)
	campaignsResendShortcutUsageShortcutCampaignsItemFieldWebID        = big.NewInt(1 << 4)
)

type CampaignsResendShortcutUsageShortcutCampaignsItem struct {
	// Unique ID for the resent campaign.
	ID *string `json:"id,omitempty" url:"id,omitempty"`
	// The date and time a resent campaign was sent.
	SendTime *time.Time `json:"send_time,omitempty" url:"send_time,omitempty"`
	// Which campaign resend shortcut was used.
	ShortcutType *CampaignsResendShortcutUsageShortcutCampaignsItemShortcutType `json:"shortcut_type,omitempty" url:"shortcut_type,omitempty"`
	// The current status of the campaign.
	Status *CampaignsResendShortcutUsageShortcutCampaignsItemStatus `json:"status,omitempty" url:"status,omitempty"`
	// The ID for the resent campaign used in the Mailchimp web application. View this campaign in your Mailchimp account at `https://{dc}.admin.mailchimp.com/campaigns/show/?id={web_id}`.
	WebID *int `json:"web_id,omitempty" url:"web_id,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignsResendShortcutUsageShortcutCampaignsItem) GetID() *string {
	if c == nil {
		return nil
	}
	return c.ID
}

func (c *CampaignsResendShortcutUsageShortcutCampaignsItem) GetSendTime() *time.Time {
	if c == nil {
		return nil
	}
	return c.SendTime
}

func (c *CampaignsResendShortcutUsageShortcutCampaignsItem) GetShortcutType() *CampaignsResendShortcutUsageShortcutCampaignsItemShortcutType {
	if c == nil {
		return nil
	}
	return c.ShortcutType
}

func (c *CampaignsResendShortcutUsageShortcutCampaignsItem) GetStatus() *CampaignsResendShortcutUsageShortcutCampaignsItemStatus {
	if c == nil {
		return nil
	}
	return c.Status
}

func (c *CampaignsResendShortcutUsageShortcutCampaignsItem) GetWebID() *int {
	if c == nil {
		return nil
	}
	return c.WebID
}

func (c *CampaignsResendShortcutUsageShortcutCampaignsItem) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignsResendShortcutUsageShortcutCampaignsItem) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsResendShortcutUsageShortcutCampaignsItem) SetID(id *string) {
	c.ID = id
	c.require(campaignsResendShortcutUsageShortcutCampaignsItemFieldID)
}

// SetSendTime sets the SendTime field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsResendShortcutUsageShortcutCampaignsItem) SetSendTime(sendTime *time.Time) {
	c.SendTime = sendTime
	c.require(campaignsResendShortcutUsageShortcutCampaignsItemFieldSendTime)
}

// SetShortcutType sets the ShortcutType field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsResendShortcutUsageShortcutCampaignsItem) SetShortcutType(shortcutType *CampaignsResendShortcutUsageShortcutCampaignsItemShortcutType) {
	c.ShortcutType = shortcutType
	c.require(campaignsResendShortcutUsageShortcutCampaignsItemFieldShortcutType)
}

// SetStatus sets the Status field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsResendShortcutUsageShortcutCampaignsItem) SetStatus(status *CampaignsResendShortcutUsageShortcutCampaignsItemStatus) {
	c.Status = status
	c.require(campaignsResendShortcutUsageShortcutCampaignsItemFieldStatus)
}

// SetWebID sets the WebID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsResendShortcutUsageShortcutCampaignsItem) SetWebID(webID *int) {
	c.WebID = webID
	c.require(campaignsResendShortcutUsageShortcutCampaignsItemFieldWebID)
}

func (c *CampaignsResendShortcutUsageShortcutCampaignsItem) UnmarshalJSON(data []byte) error {
	type embed CampaignsResendShortcutUsageShortcutCampaignsItem
	var unmarshaler = struct {
		embed
		SendTime *internal.DateTime `json:"send_time,omitempty"`
	}{
		embed: embed(*c),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*c = CampaignsResendShortcutUsageShortcutCampaignsItem(unmarshaler.embed)
	c.SendTime = unmarshaler.SendTime.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignsResendShortcutUsageShortcutCampaignsItem) MarshalJSON() ([]byte, error) {
	type embed CampaignsResendShortcutUsageShortcutCampaignsItem
	var marshaler = struct {
		embed
		SendTime *internal.DateTime `json:"send_time,omitempty"`
	}{
		embed:    embed(*c),
		SendTime: internal.NewOptionalDateTime(c.SendTime),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignsResendShortcutUsageShortcutCampaignsItem) String() string {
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

// Which campaign resend shortcut was used.
type CampaignsResendShortcutUsageShortcutCampaignsItemShortcutType string

const (
	CampaignsResendShortcutUsageShortcutCampaignsItemShortcutTypeNonOpeners     CampaignsResendShortcutUsageShortcutCampaignsItemShortcutType = "non_openers"
	CampaignsResendShortcutUsageShortcutCampaignsItemShortcutTypeNewSubscribers CampaignsResendShortcutUsageShortcutCampaignsItemShortcutType = "new_subscribers"
	CampaignsResendShortcutUsageShortcutCampaignsItemShortcutTypeNonClickers    CampaignsResendShortcutUsageShortcutCampaignsItemShortcutType = "non_clickers"
	CampaignsResendShortcutUsageShortcutCampaignsItemShortcutTypeNonPurchasers  CampaignsResendShortcutUsageShortcutCampaignsItemShortcutType = "non_purchasers"
)

func NewCampaignsResendShortcutUsageShortcutCampaignsItemShortcutTypeFromString(s string) (CampaignsResendShortcutUsageShortcutCampaignsItemShortcutType, error) {
	switch s {
	case "non_openers":
		return CampaignsResendShortcutUsageShortcutCampaignsItemShortcutTypeNonOpeners, nil
	case "new_subscribers":
		return CampaignsResendShortcutUsageShortcutCampaignsItemShortcutTypeNewSubscribers, nil
	case "non_clickers":
		return CampaignsResendShortcutUsageShortcutCampaignsItemShortcutTypeNonClickers, nil
	case "non_purchasers":
		return CampaignsResendShortcutUsageShortcutCampaignsItemShortcutTypeNonPurchasers, nil
	}
	var t CampaignsResendShortcutUsageShortcutCampaignsItemShortcutType
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (c CampaignsResendShortcutUsageShortcutCampaignsItemShortcutType) Ptr() *CampaignsResendShortcutUsageShortcutCampaignsItemShortcutType {
	return &c
}

// The current status of the campaign.
type CampaignsResendShortcutUsageShortcutCampaignsItemStatus string

const (
	CampaignsResendShortcutUsageShortcutCampaignsItemStatusSave      CampaignsResendShortcutUsageShortcutCampaignsItemStatus = "save"
	CampaignsResendShortcutUsageShortcutCampaignsItemStatusPaused    CampaignsResendShortcutUsageShortcutCampaignsItemStatus = "paused"
	CampaignsResendShortcutUsageShortcutCampaignsItemStatusSchedule  CampaignsResendShortcutUsageShortcutCampaignsItemStatus = "schedule"
	CampaignsResendShortcutUsageShortcutCampaignsItemStatusSending   CampaignsResendShortcutUsageShortcutCampaignsItemStatus = "sending"
	CampaignsResendShortcutUsageShortcutCampaignsItemStatusSent      CampaignsResendShortcutUsageShortcutCampaignsItemStatus = "sent"
	CampaignsResendShortcutUsageShortcutCampaignsItemStatusCanceled  CampaignsResendShortcutUsageShortcutCampaignsItemStatus = "canceled"
	CampaignsResendShortcutUsageShortcutCampaignsItemStatusCanceling CampaignsResendShortcutUsageShortcutCampaignsItemStatus = "canceling"
	CampaignsResendShortcutUsageShortcutCampaignsItemStatusArchived  CampaignsResendShortcutUsageShortcutCampaignsItemStatus = "archived"
)

func NewCampaignsResendShortcutUsageShortcutCampaignsItemStatusFromString(s string) (CampaignsResendShortcutUsageShortcutCampaignsItemStatus, error) {
	switch s {
	case "save":
		return CampaignsResendShortcutUsageShortcutCampaignsItemStatusSave, nil
	case "paused":
		return CampaignsResendShortcutUsageShortcutCampaignsItemStatusPaused, nil
	case "schedule":
		return CampaignsResendShortcutUsageShortcutCampaignsItemStatusSchedule, nil
	case "sending":
		return CampaignsResendShortcutUsageShortcutCampaignsItemStatusSending, nil
	case "sent":
		return CampaignsResendShortcutUsageShortcutCampaignsItemStatusSent, nil
	case "canceled":
		return CampaignsResendShortcutUsageShortcutCampaignsItemStatusCanceled, nil
	case "canceling":
		return CampaignsResendShortcutUsageShortcutCampaignsItemStatusCanceling, nil
	case "archived":
		return CampaignsResendShortcutUsageShortcutCampaignsItemStatusArchived, nil
	}
	var t CampaignsResendShortcutUsageShortcutCampaignsItemStatus
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (c CampaignsResendShortcutUsageShortcutCampaignsItemStatus) Ptr() *CampaignsResendShortcutUsageShortcutCampaignsItemStatus {
	return &c
}

var (
	campaignsRssOptsFieldConstrainRssImg = big.NewInt(1 << 0)
	campaignsRssOptsFieldFeedURL         = big.NewInt(1 << 1)
	campaignsRssOptsFieldFrequency       = big.NewInt(1 << 2)
	campaignsRssOptsFieldLastSent        = big.NewInt(1 << 3)
	campaignsRssOptsFieldSchedule        = big.NewInt(1 << 4)
)

// [RSS](https://mailchimp.com/help/share-your-blog-posts-with-mailchimp/) options for a campaign.
type CampaignsRssOpts struct {
	// Whether to add CSS to images in the RSS feed to constrain their width in campaigns.
	ConstrainRssImg *bool `json:"constrain_rss_img,omitempty" url:"constrain_rss_img,omitempty"`
	// The URL for the RSS feed.
	FeedURL *string `json:"feed_url,omitempty" url:"feed_url,omitempty"`
	// The frequency of the RSS Campaign.
	Frequency *CampaignsRssOptsFrequency `json:"frequency,omitempty" url:"frequency,omitempty"`
	// The date the campaign was last sent.
	LastSent *time.Time `json:"last_sent,omitempty" url:"last_sent,omitempty"`
	// The schedule for sending the RSS Campaign.
	Schedule *CampaignsRssOptsSchedule `json:"schedule,omitempty" url:"schedule,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignsRssOpts) GetConstrainRssImg() *bool {
	if c == nil {
		return nil
	}
	return c.ConstrainRssImg
}

func (c *CampaignsRssOpts) GetFeedURL() *string {
	if c == nil {
		return nil
	}
	return c.FeedURL
}

func (c *CampaignsRssOpts) GetFrequency() *CampaignsRssOptsFrequency {
	if c == nil {
		return nil
	}
	return c.Frequency
}

func (c *CampaignsRssOpts) GetLastSent() *time.Time {
	if c == nil {
		return nil
	}
	return c.LastSent
}

func (c *CampaignsRssOpts) GetSchedule() *CampaignsRssOptsSchedule {
	if c == nil {
		return nil
	}
	return c.Schedule
}

func (c *CampaignsRssOpts) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignsRssOpts) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetConstrainRssImg sets the ConstrainRssImg field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsRssOpts) SetConstrainRssImg(constrainRssImg *bool) {
	c.ConstrainRssImg = constrainRssImg
	c.require(campaignsRssOptsFieldConstrainRssImg)
}

// SetFeedURL sets the FeedURL field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsRssOpts) SetFeedURL(feedURL *string) {
	c.FeedURL = feedURL
	c.require(campaignsRssOptsFieldFeedURL)
}

// SetFrequency sets the Frequency field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsRssOpts) SetFrequency(frequency *CampaignsRssOptsFrequency) {
	c.Frequency = frequency
	c.require(campaignsRssOptsFieldFrequency)
}

// SetLastSent sets the LastSent field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsRssOpts) SetLastSent(lastSent *time.Time) {
	c.LastSent = lastSent
	c.require(campaignsRssOptsFieldLastSent)
}

// SetSchedule sets the Schedule field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsRssOpts) SetSchedule(schedule *CampaignsRssOptsSchedule) {
	c.Schedule = schedule
	c.require(campaignsRssOptsFieldSchedule)
}

func (c *CampaignsRssOpts) UnmarshalJSON(data []byte) error {
	type embed CampaignsRssOpts
	var unmarshaler = struct {
		embed
		LastSent *internal.DateTime `json:"last_sent,omitempty"`
	}{
		embed: embed(*c),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*c = CampaignsRssOpts(unmarshaler.embed)
	c.LastSent = unmarshaler.LastSent.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignsRssOpts) MarshalJSON() ([]byte, error) {
	type embed CampaignsRssOpts
	var marshaler = struct {
		embed
		LastSent *internal.DateTime `json:"last_sent,omitempty"`
	}{
		embed:    embed(*c),
		LastSent: internal.NewOptionalDateTime(c.LastSent),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignsRssOpts) String() string {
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

// The frequency of the RSS Campaign.
type CampaignsRssOptsFrequency string

const (
	CampaignsRssOptsFrequencyDaily   CampaignsRssOptsFrequency = "daily"
	CampaignsRssOptsFrequencyWeekly  CampaignsRssOptsFrequency = "weekly"
	CampaignsRssOptsFrequencyMonthly CampaignsRssOptsFrequency = "monthly"
)

func NewCampaignsRssOptsFrequencyFromString(s string) (CampaignsRssOptsFrequency, error) {
	switch s {
	case "daily":
		return CampaignsRssOptsFrequencyDaily, nil
	case "weekly":
		return CampaignsRssOptsFrequencyWeekly, nil
	case "monthly":
		return CampaignsRssOptsFrequencyMonthly, nil
	}
	var t CampaignsRssOptsFrequency
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (c CampaignsRssOptsFrequency) Ptr() *CampaignsRssOptsFrequency {
	return &c
}

var (
	campaignsRssOptsScheduleFieldDailySend       = big.NewInt(1 << 0)
	campaignsRssOptsScheduleFieldHour            = big.NewInt(1 << 1)
	campaignsRssOptsScheduleFieldMonthlySendDate = big.NewInt(1 << 2)
	campaignsRssOptsScheduleFieldWeeklySendDay   = big.NewInt(1 << 3)
)

// The schedule for sending the RSS Campaign.
type CampaignsRssOptsSchedule struct {
	// The days of the week to send a daily RSS Campaign.
	DailySend *CampaignsRssOptsScheduleDailySend `json:"daily_send,omitempty" url:"daily_send,omitempty"`
	// The hour to send the campaign in local time. Acceptable hours are 0-23. For example, '4' would be 4am in [your account's default time zone](https://mailchimp.com/help/set-account-details/).
	Hour *int `json:"hour,omitempty" url:"hour,omitempty"`
	// The day of the month to send a monthly RSS Campaign. Acceptable days are 0-31, where '0' is always the last day of a month. Months with fewer than the selected number of days will not have an RSS campaign sent out that day. For example, RSS Campaigns set to send on the 30th will not go out in February.
	MonthlySendDate *float64 `json:"monthly_send_date,omitempty" url:"monthly_send_date,omitempty"`
	// The day of the week to send a weekly RSS Campaign.
	WeeklySendDay *CampaignsRssOptsScheduleWeeklySendDay `json:"weekly_send_day,omitempty" url:"weekly_send_day,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignsRssOptsSchedule) GetDailySend() *CampaignsRssOptsScheduleDailySend {
	if c == nil {
		return nil
	}
	return c.DailySend
}

func (c *CampaignsRssOptsSchedule) GetHour() *int {
	if c == nil {
		return nil
	}
	return c.Hour
}

func (c *CampaignsRssOptsSchedule) GetMonthlySendDate() *float64 {
	if c == nil {
		return nil
	}
	return c.MonthlySendDate
}

func (c *CampaignsRssOptsSchedule) GetWeeklySendDay() *CampaignsRssOptsScheduleWeeklySendDay {
	if c == nil {
		return nil
	}
	return c.WeeklySendDay
}

func (c *CampaignsRssOptsSchedule) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignsRssOptsSchedule) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetDailySend sets the DailySend field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsRssOptsSchedule) SetDailySend(dailySend *CampaignsRssOptsScheduleDailySend) {
	c.DailySend = dailySend
	c.require(campaignsRssOptsScheduleFieldDailySend)
}

// SetHour sets the Hour field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsRssOptsSchedule) SetHour(hour *int) {
	c.Hour = hour
	c.require(campaignsRssOptsScheduleFieldHour)
}

// SetMonthlySendDate sets the MonthlySendDate field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsRssOptsSchedule) SetMonthlySendDate(monthlySendDate *float64) {
	c.MonthlySendDate = monthlySendDate
	c.require(campaignsRssOptsScheduleFieldMonthlySendDate)
}

// SetWeeklySendDay sets the WeeklySendDay field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsRssOptsSchedule) SetWeeklySendDay(weeklySendDay *CampaignsRssOptsScheduleWeeklySendDay) {
	c.WeeklySendDay = weeklySendDay
	c.require(campaignsRssOptsScheduleFieldWeeklySendDay)
}

func (c *CampaignsRssOptsSchedule) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignsRssOptsSchedule
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignsRssOptsSchedule(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignsRssOptsSchedule) MarshalJSON() ([]byte, error) {
	type embed CampaignsRssOptsSchedule
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignsRssOptsSchedule) String() string {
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
	campaignsRssOptsScheduleDailySendFieldFriday    = big.NewInt(1 << 0)
	campaignsRssOptsScheduleDailySendFieldMonday    = big.NewInt(1 << 1)
	campaignsRssOptsScheduleDailySendFieldSaturday  = big.NewInt(1 << 2)
	campaignsRssOptsScheduleDailySendFieldSunday    = big.NewInt(1 << 3)
	campaignsRssOptsScheduleDailySendFieldThursday  = big.NewInt(1 << 4)
	campaignsRssOptsScheduleDailySendFieldTuesday   = big.NewInt(1 << 5)
	campaignsRssOptsScheduleDailySendFieldWednesday = big.NewInt(1 << 6)
)

// The days of the week to send a daily RSS Campaign.
type CampaignsRssOptsScheduleDailySend struct {
	// Sends the daily RSS Campaign on Fridays.
	Friday *bool `json:"friday,omitempty" url:"friday,omitempty"`
	// Sends the daily RSS Campaign on Mondays.
	Monday *bool `json:"monday,omitempty" url:"monday,omitempty"`
	// Sends the daily RSS Campaign on Saturdays.
	Saturday *bool `json:"saturday,omitempty" url:"saturday,omitempty"`
	// Sends the daily RSS Campaign on Sundays.
	Sunday *bool `json:"sunday,omitempty" url:"sunday,omitempty"`
	// Sends the daily RSS Campaign on Thursdays.
	Thursday *bool `json:"thursday,omitempty" url:"thursday,omitempty"`
	// Sends the daily RSS Campaign on Tuesdays.
	Tuesday *bool `json:"tuesday,omitempty" url:"tuesday,omitempty"`
	// Sends the daily RSS Campaign on Wednesdays.
	Wednesday *bool `json:"wednesday,omitempty" url:"wednesday,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignsRssOptsScheduleDailySend) GetFriday() *bool {
	if c == nil {
		return nil
	}
	return c.Friday
}

func (c *CampaignsRssOptsScheduleDailySend) GetMonday() *bool {
	if c == nil {
		return nil
	}
	return c.Monday
}

func (c *CampaignsRssOptsScheduleDailySend) GetSaturday() *bool {
	if c == nil {
		return nil
	}
	return c.Saturday
}

func (c *CampaignsRssOptsScheduleDailySend) GetSunday() *bool {
	if c == nil {
		return nil
	}
	return c.Sunday
}

func (c *CampaignsRssOptsScheduleDailySend) GetThursday() *bool {
	if c == nil {
		return nil
	}
	return c.Thursday
}

func (c *CampaignsRssOptsScheduleDailySend) GetTuesday() *bool {
	if c == nil {
		return nil
	}
	return c.Tuesday
}

func (c *CampaignsRssOptsScheduleDailySend) GetWednesday() *bool {
	if c == nil {
		return nil
	}
	return c.Wednesday
}

func (c *CampaignsRssOptsScheduleDailySend) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignsRssOptsScheduleDailySend) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetFriday sets the Friday field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsRssOptsScheduleDailySend) SetFriday(friday *bool) {
	c.Friday = friday
	c.require(campaignsRssOptsScheduleDailySendFieldFriday)
}

// SetMonday sets the Monday field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsRssOptsScheduleDailySend) SetMonday(monday *bool) {
	c.Monday = monday
	c.require(campaignsRssOptsScheduleDailySendFieldMonday)
}

// SetSaturday sets the Saturday field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsRssOptsScheduleDailySend) SetSaturday(saturday *bool) {
	c.Saturday = saturday
	c.require(campaignsRssOptsScheduleDailySendFieldSaturday)
}

// SetSunday sets the Sunday field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsRssOptsScheduleDailySend) SetSunday(sunday *bool) {
	c.Sunday = sunday
	c.require(campaignsRssOptsScheduleDailySendFieldSunday)
}

// SetThursday sets the Thursday field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsRssOptsScheduleDailySend) SetThursday(thursday *bool) {
	c.Thursday = thursday
	c.require(campaignsRssOptsScheduleDailySendFieldThursday)
}

// SetTuesday sets the Tuesday field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsRssOptsScheduleDailySend) SetTuesday(tuesday *bool) {
	c.Tuesday = tuesday
	c.require(campaignsRssOptsScheduleDailySendFieldTuesday)
}

// SetWednesday sets the Wednesday field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsRssOptsScheduleDailySend) SetWednesday(wednesday *bool) {
	c.Wednesday = wednesday
	c.require(campaignsRssOptsScheduleDailySendFieldWednesday)
}

func (c *CampaignsRssOptsScheduleDailySend) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignsRssOptsScheduleDailySend
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignsRssOptsScheduleDailySend(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignsRssOptsScheduleDailySend) MarshalJSON() ([]byte, error) {
	type embed CampaignsRssOptsScheduleDailySend
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignsRssOptsScheduleDailySend) String() string {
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

// The day of the week to send a weekly RSS Campaign.
type CampaignsRssOptsScheduleWeeklySendDay string

const (
	CampaignsRssOptsScheduleWeeklySendDaySunday    CampaignsRssOptsScheduleWeeklySendDay = "sunday"
	CampaignsRssOptsScheduleWeeklySendDayMonday    CampaignsRssOptsScheduleWeeklySendDay = "monday"
	CampaignsRssOptsScheduleWeeklySendDayTuesday   CampaignsRssOptsScheduleWeeklySendDay = "tuesday"
	CampaignsRssOptsScheduleWeeklySendDayWednesday CampaignsRssOptsScheduleWeeklySendDay = "wednesday"
	CampaignsRssOptsScheduleWeeklySendDayThursday  CampaignsRssOptsScheduleWeeklySendDay = "thursday"
	CampaignsRssOptsScheduleWeeklySendDayFriday    CampaignsRssOptsScheduleWeeklySendDay = "friday"
	CampaignsRssOptsScheduleWeeklySendDaySaturday  CampaignsRssOptsScheduleWeeklySendDay = "saturday"
)

func NewCampaignsRssOptsScheduleWeeklySendDayFromString(s string) (CampaignsRssOptsScheduleWeeklySendDay, error) {
	switch s {
	case "sunday":
		return CampaignsRssOptsScheduleWeeklySendDaySunday, nil
	case "monday":
		return CampaignsRssOptsScheduleWeeklySendDayMonday, nil
	case "tuesday":
		return CampaignsRssOptsScheduleWeeklySendDayTuesday, nil
	case "wednesday":
		return CampaignsRssOptsScheduleWeeklySendDayWednesday, nil
	case "thursday":
		return CampaignsRssOptsScheduleWeeklySendDayThursday, nil
	case "friday":
		return CampaignsRssOptsScheduleWeeklySendDayFriday, nil
	case "saturday":
		return CampaignsRssOptsScheduleWeeklySendDaySaturday, nil
	}
	var t CampaignsRssOptsScheduleWeeklySendDay
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (c CampaignsRssOptsScheduleWeeklySendDay) Ptr() *CampaignsRssOptsScheduleWeeklySendDay {
	return &c
}

var (
	campaignsSettingsFieldAuthenticate    = big.NewInt(1 << 0)
	campaignsSettingsFieldAutoFbPost      = big.NewInt(1 << 1)
	campaignsSettingsFieldAutoFooter      = big.NewInt(1 << 2)
	campaignsSettingsFieldAutoTweet       = big.NewInt(1 << 3)
	campaignsSettingsFieldDragAndDrop     = big.NewInt(1 << 4)
	campaignsSettingsFieldFbComments      = big.NewInt(1 << 5)
	campaignsSettingsFieldFolderID        = big.NewInt(1 << 6)
	campaignsSettingsFieldFromName        = big.NewInt(1 << 7)
	campaignsSettingsFieldInlineCSS       = big.NewInt(1 << 8)
	campaignsSettingsFieldPreviewText     = big.NewInt(1 << 9)
	campaignsSettingsFieldReplyTo         = big.NewInt(1 << 10)
	campaignsSettingsFieldSubjectLine     = big.NewInt(1 << 11)
	campaignsSettingsFieldTemplateID      = big.NewInt(1 << 12)
	campaignsSettingsFieldTimewarp        = big.NewInt(1 << 13)
	campaignsSettingsFieldTitle           = big.NewInt(1 << 14)
	campaignsSettingsFieldToName          = big.NewInt(1 << 15)
	campaignsSettingsFieldUseConversation = big.NewInt(1 << 16)
)

// The settings for your campaign, including subject, from name, reply-to address, and more.
type CampaignsSettings struct {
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
	// If the campaign is listed in a folder, the id for that folder.
	FolderID *string `json:"folder_id,omitempty" url:"folder_id,omitempty"`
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
	// Send this campaign using [Timewarp](https://mailchimp.com/help/use-timewarp/).
	Timewarp *bool `json:"timewarp,omitempty" url:"timewarp,omitempty"`
	// The title of the campaign.
	Title *string `json:"title,omitempty" url:"title,omitempty"`
	// The campaign's custom 'To' name. Typically the first name [audience field](https://mailchimp.com/help/getting-started-with-merge-tags/).
	ToName *string `json:"to_name,omitempty" url:"to_name,omitempty"`
	// Use Mailchimp Conversation feature to manage out-of-office replies.
	UseConversation *bool `json:"use_conversation,omitempty" url:"use_conversation,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignsSettings) GetAuthenticate() *bool {
	if c == nil {
		return nil
	}
	return c.Authenticate
}

func (c *CampaignsSettings) GetAutoFbPost() []string {
	if c == nil {
		return nil
	}
	return c.AutoFbPost
}

func (c *CampaignsSettings) GetAutoFooter() *bool {
	if c == nil {
		return nil
	}
	return c.AutoFooter
}

func (c *CampaignsSettings) GetAutoTweet() *bool {
	if c == nil {
		return nil
	}
	return c.AutoTweet
}

func (c *CampaignsSettings) GetDragAndDrop() *bool {
	if c == nil {
		return nil
	}
	return c.DragAndDrop
}

func (c *CampaignsSettings) GetFbComments() *bool {
	if c == nil {
		return nil
	}
	return c.FbComments
}

func (c *CampaignsSettings) GetFolderID() *string {
	if c == nil {
		return nil
	}
	return c.FolderID
}

func (c *CampaignsSettings) GetFromName() *string {
	if c == nil {
		return nil
	}
	return c.FromName
}

func (c *CampaignsSettings) GetInlineCSS() *bool {
	if c == nil {
		return nil
	}
	return c.InlineCSS
}

func (c *CampaignsSettings) GetPreviewText() *string {
	if c == nil {
		return nil
	}
	return c.PreviewText
}

func (c *CampaignsSettings) GetReplyTo() *string {
	if c == nil {
		return nil
	}
	return c.ReplyTo
}

func (c *CampaignsSettings) GetSubjectLine() *string {
	if c == nil {
		return nil
	}
	return c.SubjectLine
}

func (c *CampaignsSettings) GetTemplateID() *int {
	if c == nil {
		return nil
	}
	return c.TemplateID
}

func (c *CampaignsSettings) GetTimewarp() *bool {
	if c == nil {
		return nil
	}
	return c.Timewarp
}

func (c *CampaignsSettings) GetTitle() *string {
	if c == nil {
		return nil
	}
	return c.Title
}

func (c *CampaignsSettings) GetToName() *string {
	if c == nil {
		return nil
	}
	return c.ToName
}

func (c *CampaignsSettings) GetUseConversation() *bool {
	if c == nil {
		return nil
	}
	return c.UseConversation
}

func (c *CampaignsSettings) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignsSettings) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetAuthenticate sets the Authenticate field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsSettings) SetAuthenticate(authenticate *bool) {
	c.Authenticate = authenticate
	c.require(campaignsSettingsFieldAuthenticate)
}

// SetAutoFbPost sets the AutoFbPost field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsSettings) SetAutoFbPost(autoFbPost []string) {
	c.AutoFbPost = autoFbPost
	c.require(campaignsSettingsFieldAutoFbPost)
}

// SetAutoFooter sets the AutoFooter field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsSettings) SetAutoFooter(autoFooter *bool) {
	c.AutoFooter = autoFooter
	c.require(campaignsSettingsFieldAutoFooter)
}

// SetAutoTweet sets the AutoTweet field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsSettings) SetAutoTweet(autoTweet *bool) {
	c.AutoTweet = autoTweet
	c.require(campaignsSettingsFieldAutoTweet)
}

// SetDragAndDrop sets the DragAndDrop field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsSettings) SetDragAndDrop(dragAndDrop *bool) {
	c.DragAndDrop = dragAndDrop
	c.require(campaignsSettingsFieldDragAndDrop)
}

// SetFbComments sets the FbComments field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsSettings) SetFbComments(fbComments *bool) {
	c.FbComments = fbComments
	c.require(campaignsSettingsFieldFbComments)
}

// SetFolderID sets the FolderID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsSettings) SetFolderID(folderID *string) {
	c.FolderID = folderID
	c.require(campaignsSettingsFieldFolderID)
}

// SetFromName sets the FromName field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsSettings) SetFromName(fromName *string) {
	c.FromName = fromName
	c.require(campaignsSettingsFieldFromName)
}

// SetInlineCSS sets the InlineCSS field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsSettings) SetInlineCSS(inlineCSS *bool) {
	c.InlineCSS = inlineCSS
	c.require(campaignsSettingsFieldInlineCSS)
}

// SetPreviewText sets the PreviewText field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsSettings) SetPreviewText(previewText *string) {
	c.PreviewText = previewText
	c.require(campaignsSettingsFieldPreviewText)
}

// SetReplyTo sets the ReplyTo field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsSettings) SetReplyTo(replyTo *string) {
	c.ReplyTo = replyTo
	c.require(campaignsSettingsFieldReplyTo)
}

// SetSubjectLine sets the SubjectLine field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsSettings) SetSubjectLine(subjectLine *string) {
	c.SubjectLine = subjectLine
	c.require(campaignsSettingsFieldSubjectLine)
}

// SetTemplateID sets the TemplateID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsSettings) SetTemplateID(templateID *int) {
	c.TemplateID = templateID
	c.require(campaignsSettingsFieldTemplateID)
}

// SetTimewarp sets the Timewarp field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsSettings) SetTimewarp(timewarp *bool) {
	c.Timewarp = timewarp
	c.require(campaignsSettingsFieldTimewarp)
}

// SetTitle sets the Title field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsSettings) SetTitle(title *string) {
	c.Title = title
	c.require(campaignsSettingsFieldTitle)
}

// SetToName sets the ToName field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsSettings) SetToName(toName *string) {
	c.ToName = toName
	c.require(campaignsSettingsFieldToName)
}

// SetUseConversation sets the UseConversation field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsSettings) SetUseConversation(useConversation *bool) {
	c.UseConversation = useConversation
	c.require(campaignsSettingsFieldUseConversation)
}

func (c *CampaignsSettings) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignsSettings
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignsSettings(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignsSettings) MarshalJSON() ([]byte, error) {
	type embed CampaignsSettings
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignsSettings) String() string {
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
	campaignsSocialCardFieldDescription = big.NewInt(1 << 0)
	campaignsSocialCardFieldImageURL    = big.NewInt(1 << 1)
	campaignsSocialCardFieldTitle       = big.NewInt(1 << 2)
)

// The preview for the campaign, rendered by social networks like Facebook and Twitter. [Learn more](https://mailchimp.com/help/enable-and-customize-social-cards/).
type CampaignsSocialCard struct {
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

func (c *CampaignsSocialCard) GetDescription() *string {
	if c == nil {
		return nil
	}
	return c.Description
}

func (c *CampaignsSocialCard) GetImageURL() *string {
	if c == nil {
		return nil
	}
	return c.ImageURL
}

func (c *CampaignsSocialCard) GetTitle() *string {
	if c == nil {
		return nil
	}
	return c.Title
}

func (c *CampaignsSocialCard) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignsSocialCard) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetDescription sets the Description field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsSocialCard) SetDescription(description *string) {
	c.Description = description
	c.require(campaignsSocialCardFieldDescription)
}

// SetImageURL sets the ImageURL field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsSocialCard) SetImageURL(imageURL *string) {
	c.ImageURL = imageURL
	c.require(campaignsSocialCardFieldImageURL)
}

// SetTitle sets the Title field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsSocialCard) SetTitle(title *string) {
	c.Title = title
	c.require(campaignsSocialCardFieldTitle)
}

func (c *CampaignsSocialCard) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignsSocialCard
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignsSocialCard(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignsSocialCard) MarshalJSON() ([]byte, error) {
	type embed CampaignsSocialCard
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignsSocialCard) String() string {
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

// The current status of the campaign.
type CampaignsStatus string

const (
	CampaignsStatusSave      CampaignsStatus = "save"
	CampaignsStatusPaused    CampaignsStatus = "paused"
	CampaignsStatusSchedule  CampaignsStatus = "schedule"
	CampaignsStatusSending   CampaignsStatus = "sending"
	CampaignsStatusSent      CampaignsStatus = "sent"
	CampaignsStatusCanceled  CampaignsStatus = "canceled"
	CampaignsStatusCanceling CampaignsStatus = "canceling"
	CampaignsStatusArchived  CampaignsStatus = "archived"
)

func NewCampaignsStatusFromString(s string) (CampaignsStatus, error) {
	switch s {
	case "save":
		return CampaignsStatusSave, nil
	case "paused":
		return CampaignsStatusPaused, nil
	case "schedule":
		return CampaignsStatusSchedule, nil
	case "sending":
		return CampaignsStatusSending, nil
	case "sent":
		return CampaignsStatusSent, nil
	case "canceled":
		return CampaignsStatusCanceled, nil
	case "canceling":
		return CampaignsStatusCanceling, nil
	case "archived":
		return CampaignsStatusArchived, nil
	}
	var t CampaignsStatus
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (c CampaignsStatus) Ptr() *CampaignsStatus {
	return &c
}

// There are four types of [campaigns](https://mailchimp.com/help/getting-started-with-campaigns/) you can create in Mailchimp. A/B Split campaigns have been deprecated and variate campaigns should be used instead.
type CampaignsType string

const (
	CampaignsTypeRegular   CampaignsType = "regular"
	CampaignsTypePlaintext CampaignsType = "plaintext"
	CampaignsTypeAbsplit   CampaignsType = "absplit"
	CampaignsTypeRss       CampaignsType = "rss"
	CampaignsTypeVariate   CampaignsType = "variate"
)

func NewCampaignsTypeFromString(s string) (CampaignsType, error) {
	switch s {
	case "regular":
		return CampaignsTypeRegular, nil
	case "plaintext":
		return CampaignsTypePlaintext, nil
	case "absplit":
		return CampaignsTypeAbsplit, nil
	case "rss":
		return CampaignsTypeRss, nil
	case "variate":
		return CampaignsTypeVariate, nil
	}
	var t CampaignsType
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (c CampaignsType) Ptr() *CampaignsType {
	return &c
}

var (
	campaignsVariateSettingsFieldCombinations         = big.NewInt(1 << 0)
	campaignsVariateSettingsFieldContents             = big.NewInt(1 << 1)
	campaignsVariateSettingsFieldFromNames            = big.NewInt(1 << 2)
	campaignsVariateSettingsFieldReplyToAddresses     = big.NewInt(1 << 3)
	campaignsVariateSettingsFieldSendTimes            = big.NewInt(1 << 4)
	campaignsVariateSettingsFieldSubjectLines         = big.NewInt(1 << 5)
	campaignsVariateSettingsFieldTestSize             = big.NewInt(1 << 6)
	campaignsVariateSettingsFieldWaitTime             = big.NewInt(1 << 7)
	campaignsVariateSettingsFieldWinnerCriteria       = big.NewInt(1 << 8)
	campaignsVariateSettingsFieldWinningCampaignID    = big.NewInt(1 << 9)
	campaignsVariateSettingsFieldWinningCombinationID = big.NewInt(1 << 10)
)

// The settings specific to A/B test campaigns.
type CampaignsVariateSettings struct {
	// Combinations of possible variables used to build emails.
	Combinations []*CampaignsVariateSettingsCombinationsItem `json:"combinations,omitempty" url:"combinations,omitempty"`
	// Descriptions of possible email contents. To set campaign contents, make a PUT request to /campaigns/{campaign_id}/content with the field 'variate_contents'.
	Contents []string `json:"contents,omitempty" url:"contents,omitempty"`
	// The possible from names. The number of from_names provided must match the number of reply_to_addresses. If no from_names are provided, settings.from_name will be used.
	FromNames []string `json:"from_names,omitempty" url:"from_names,omitempty"`
	// The possible reply-to addresses. The number of reply_to_addresses provided must match the number of from_names. If no reply_to_addresses are provided, settings.reply_to will be used.
	ReplyToAddresses []string `json:"reply_to_addresses,omitempty" url:"reply_to_addresses,omitempty"`
	// The possible send times to test. The times provided should be in the format YYYY-MM-DD HH:MM:SS. If send_times are provided to test, the test_size will be set to 100% and winner_criteria will be ignored.
	SendTimes []time.Time `json:"send_times,omitempty" url:"send_times,omitempty"`
	// The possible subject lines to test. If no subject lines are provided, settings.subject_line will be used.
	SubjectLines []string `json:"subject_lines,omitempty" url:"subject_lines,omitempty"`
	// The percentage of recipients to send the test combinations to, must be a value between 10 and 100.
	TestSize *int `json:"test_size,omitempty" url:"test_size,omitempty"`
	// The number of minutes to wait before choosing the winning campaign. The value of wait_time must be greater than 0 and in whole hours, specified in minutes.
	WaitTime *int `json:"wait_time,omitempty" url:"wait_time,omitempty"`
	// The combination that performs the best. This may be determined automatically by click rate, open rate, or total revenue -- or you may choose manually based on the reporting data you find the most valuable. For Multivariate Campaigns testing send_time, winner_criteria is ignored. For Multivariate Campaigns with 'manual' as the winner_criteria, the winner must be chosen in the Mailchimp web application.
	WinnerCriteria *CampaignsVariateSettingsWinnerCriteria `json:"winner_criteria,omitempty" url:"winner_criteria,omitempty"`
	// ID of the campaign that was sent to the remaining recipients based on the winning combination.
	WinningCampaignID *string `json:"winning_campaign_id,omitempty" url:"winning_campaign_id,omitempty"`
	// ID for the winning combination.
	WinningCombinationID *string `json:"winning_combination_id,omitempty" url:"winning_combination_id,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignsVariateSettings) GetCombinations() []*CampaignsVariateSettingsCombinationsItem {
	if c == nil {
		return nil
	}
	return c.Combinations
}

func (c *CampaignsVariateSettings) GetContents() []string {
	if c == nil {
		return nil
	}
	return c.Contents
}

func (c *CampaignsVariateSettings) GetFromNames() []string {
	if c == nil {
		return nil
	}
	return c.FromNames
}

func (c *CampaignsVariateSettings) GetReplyToAddresses() []string {
	if c == nil {
		return nil
	}
	return c.ReplyToAddresses
}

func (c *CampaignsVariateSettings) GetSendTimes() []time.Time {
	if c == nil {
		return nil
	}
	return c.SendTimes
}

func (c *CampaignsVariateSettings) GetSubjectLines() []string {
	if c == nil {
		return nil
	}
	return c.SubjectLines
}

func (c *CampaignsVariateSettings) GetTestSize() *int {
	if c == nil {
		return nil
	}
	return c.TestSize
}

func (c *CampaignsVariateSettings) GetWaitTime() *int {
	if c == nil {
		return nil
	}
	return c.WaitTime
}

func (c *CampaignsVariateSettings) GetWinnerCriteria() *CampaignsVariateSettingsWinnerCriteria {
	if c == nil {
		return nil
	}
	return c.WinnerCriteria
}

func (c *CampaignsVariateSettings) GetWinningCampaignID() *string {
	if c == nil {
		return nil
	}
	return c.WinningCampaignID
}

func (c *CampaignsVariateSettings) GetWinningCombinationID() *string {
	if c == nil {
		return nil
	}
	return c.WinningCombinationID
}

func (c *CampaignsVariateSettings) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignsVariateSettings) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetCombinations sets the Combinations field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsVariateSettings) SetCombinations(combinations []*CampaignsVariateSettingsCombinationsItem) {
	c.Combinations = combinations
	c.require(campaignsVariateSettingsFieldCombinations)
}

// SetContents sets the Contents field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsVariateSettings) SetContents(contents []string) {
	c.Contents = contents
	c.require(campaignsVariateSettingsFieldContents)
}

// SetFromNames sets the FromNames field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsVariateSettings) SetFromNames(fromNames []string) {
	c.FromNames = fromNames
	c.require(campaignsVariateSettingsFieldFromNames)
}

// SetReplyToAddresses sets the ReplyToAddresses field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsVariateSettings) SetReplyToAddresses(replyToAddresses []string) {
	c.ReplyToAddresses = replyToAddresses
	c.require(campaignsVariateSettingsFieldReplyToAddresses)
}

// SetSendTimes sets the SendTimes field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsVariateSettings) SetSendTimes(sendTimes []time.Time) {
	c.SendTimes = sendTimes
	c.require(campaignsVariateSettingsFieldSendTimes)
}

// SetSubjectLines sets the SubjectLines field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsVariateSettings) SetSubjectLines(subjectLines []string) {
	c.SubjectLines = subjectLines
	c.require(campaignsVariateSettingsFieldSubjectLines)
}

// SetTestSize sets the TestSize field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsVariateSettings) SetTestSize(testSize *int) {
	c.TestSize = testSize
	c.require(campaignsVariateSettingsFieldTestSize)
}

// SetWaitTime sets the WaitTime field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsVariateSettings) SetWaitTime(waitTime *int) {
	c.WaitTime = waitTime
	c.require(campaignsVariateSettingsFieldWaitTime)
}

// SetWinnerCriteria sets the WinnerCriteria field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsVariateSettings) SetWinnerCriteria(winnerCriteria *CampaignsVariateSettingsWinnerCriteria) {
	c.WinnerCriteria = winnerCriteria
	c.require(campaignsVariateSettingsFieldWinnerCriteria)
}

// SetWinningCampaignID sets the WinningCampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsVariateSettings) SetWinningCampaignID(winningCampaignID *string) {
	c.WinningCampaignID = winningCampaignID
	c.require(campaignsVariateSettingsFieldWinningCampaignID)
}

// SetWinningCombinationID sets the WinningCombinationID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsVariateSettings) SetWinningCombinationID(winningCombinationID *string) {
	c.WinningCombinationID = winningCombinationID
	c.require(campaignsVariateSettingsFieldWinningCombinationID)
}

func (c *CampaignsVariateSettings) UnmarshalJSON(data []byte) error {
	type embed CampaignsVariateSettings
	var unmarshaler = struct {
		embed
		SendTimes []*internal.DateTime `json:"send_times,omitempty"`
	}{
		embed: embed(*c),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*c = CampaignsVariateSettings(unmarshaler.embed)
	c.SendTimes = internal.TimesFromDateTimeList(unmarshaler.SendTimes)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignsVariateSettings) MarshalJSON() ([]byte, error) {
	type embed CampaignsVariateSettings
	var marshaler = struct {
		embed
		SendTimes []*internal.DateTime `json:"send_times,omitempty"`
	}{
		embed:     embed(*c),
		SendTimes: internal.NewDateTimeList(c.SendTimes),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignsVariateSettings) String() string {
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
	campaignsVariateSettingsCombinationsItemFieldContentDescription = big.NewInt(1 << 0)
	campaignsVariateSettingsCombinationsItemFieldFromName           = big.NewInt(1 << 1)
	campaignsVariateSettingsCombinationsItemFieldID                 = big.NewInt(1 << 2)
	campaignsVariateSettingsCombinationsItemFieldRecipients         = big.NewInt(1 << 3)
	campaignsVariateSettingsCombinationsItemFieldReplyTo            = big.NewInt(1 << 4)
	campaignsVariateSettingsCombinationsItemFieldSendTime           = big.NewInt(1 << 5)
	campaignsVariateSettingsCombinationsItemFieldSubjectLine        = big.NewInt(1 << 6)
)

type CampaignsVariateSettingsCombinationsItem struct {
	// The index of `variate_settings.contents` used.
	ContentDescription *int `json:"content_description,omitempty" url:"content_description,omitempty"`
	// The index of `variate_settings.from_names` used.
	FromName *int `json:"from_name,omitempty" url:"from_name,omitempty"`
	// Unique ID for the combination.
	ID *string `json:"id,omitempty" url:"id,omitempty"`
	// The number of recipients for this combination.
	Recipients *int `json:"recipients,omitempty" url:"recipients,omitempty"`
	// The index of `variate_settings.reply_to_addresses` used.
	ReplyTo *int `json:"reply_to,omitempty" url:"reply_to,omitempty"`
	// The index of `variate_settings.send_times` used.
	SendTime *int `json:"send_time,omitempty" url:"send_time,omitempty"`
	// The index of `variate_settings.subject_lines` used.
	SubjectLine *int `json:"subject_line,omitempty" url:"subject_line,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignsVariateSettingsCombinationsItem) GetContentDescription() *int {
	if c == nil {
		return nil
	}
	return c.ContentDescription
}

func (c *CampaignsVariateSettingsCombinationsItem) GetFromName() *int {
	if c == nil {
		return nil
	}
	return c.FromName
}

func (c *CampaignsVariateSettingsCombinationsItem) GetID() *string {
	if c == nil {
		return nil
	}
	return c.ID
}

func (c *CampaignsVariateSettingsCombinationsItem) GetRecipients() *int {
	if c == nil {
		return nil
	}
	return c.Recipients
}

func (c *CampaignsVariateSettingsCombinationsItem) GetReplyTo() *int {
	if c == nil {
		return nil
	}
	return c.ReplyTo
}

func (c *CampaignsVariateSettingsCombinationsItem) GetSendTime() *int {
	if c == nil {
		return nil
	}
	return c.SendTime
}

func (c *CampaignsVariateSettingsCombinationsItem) GetSubjectLine() *int {
	if c == nil {
		return nil
	}
	return c.SubjectLine
}

func (c *CampaignsVariateSettingsCombinationsItem) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignsVariateSettingsCombinationsItem) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetContentDescription sets the ContentDescription field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsVariateSettingsCombinationsItem) SetContentDescription(contentDescription *int) {
	c.ContentDescription = contentDescription
	c.require(campaignsVariateSettingsCombinationsItemFieldContentDescription)
}

// SetFromName sets the FromName field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsVariateSettingsCombinationsItem) SetFromName(fromName *int) {
	c.FromName = fromName
	c.require(campaignsVariateSettingsCombinationsItemFieldFromName)
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsVariateSettingsCombinationsItem) SetID(id *string) {
	c.ID = id
	c.require(campaignsVariateSettingsCombinationsItemFieldID)
}

// SetRecipients sets the Recipients field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsVariateSettingsCombinationsItem) SetRecipients(recipients *int) {
	c.Recipients = recipients
	c.require(campaignsVariateSettingsCombinationsItemFieldRecipients)
}

// SetReplyTo sets the ReplyTo field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsVariateSettingsCombinationsItem) SetReplyTo(replyTo *int) {
	c.ReplyTo = replyTo
	c.require(campaignsVariateSettingsCombinationsItemFieldReplyTo)
}

// SetSendTime sets the SendTime field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsVariateSettingsCombinationsItem) SetSendTime(sendTime *int) {
	c.SendTime = sendTime
	c.require(campaignsVariateSettingsCombinationsItemFieldSendTime)
}

// SetSubjectLine sets the SubjectLine field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignsVariateSettingsCombinationsItem) SetSubjectLine(subjectLine *int) {
	c.SubjectLine = subjectLine
	c.require(campaignsVariateSettingsCombinationsItemFieldSubjectLine)
}

func (c *CampaignsVariateSettingsCombinationsItem) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignsVariateSettingsCombinationsItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignsVariateSettingsCombinationsItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignsVariateSettingsCombinationsItem) MarshalJSON() ([]byte, error) {
	type embed CampaignsVariateSettingsCombinationsItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignsVariateSettingsCombinationsItem) String() string {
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

// The combination that performs the best. This may be determined automatically by click rate, open rate, or total revenue -- or you may choose manually based on the reporting data you find the most valuable. For Multivariate Campaigns testing send_time, winner_criteria is ignored. For Multivariate Campaigns with 'manual' as the winner_criteria, the winner must be chosen in the Mailchimp web application.
type CampaignsVariateSettingsWinnerCriteria string

const (
	CampaignsVariateSettingsWinnerCriteriaOpens        CampaignsVariateSettingsWinnerCriteria = "opens"
	CampaignsVariateSettingsWinnerCriteriaClicks       CampaignsVariateSettingsWinnerCriteria = "clicks"
	CampaignsVariateSettingsWinnerCriteriaManual       CampaignsVariateSettingsWinnerCriteria = "manual"
	CampaignsVariateSettingsWinnerCriteriaTotalRevenue CampaignsVariateSettingsWinnerCriteria = "total_revenue"
)

func NewCampaignsVariateSettingsWinnerCriteriaFromString(s string) (CampaignsVariateSettingsWinnerCriteria, error) {
	switch s {
	case "opens":
		return CampaignsVariateSettingsWinnerCriteriaOpens, nil
	case "clicks":
		return CampaignsVariateSettingsWinnerCriteriaClicks, nil
	case "manual":
		return CampaignsVariateSettingsWinnerCriteriaManual, nil
	case "total_revenue":
		return CampaignsVariateSettingsWinnerCriteriaTotalRevenue, nil
	}
	var t CampaignsVariateSettingsWinnerCriteria
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (c CampaignsVariateSettingsWinnerCriteria) Ptr() *CampaignsVariateSettingsWinnerCriteria {
	return &c
}

var (
	contentTooLargeErrorBodyFieldDetail   = big.NewInt(1 << 0)
	contentTooLargeErrorBodyFieldInstance = big.NewInt(1 << 1)
	contentTooLargeErrorBodyFieldStatus   = big.NewInt(1 << 2)
	contentTooLargeErrorBodyFieldTitle    = big.NewInt(1 << 3)
	contentTooLargeErrorBodyFieldType     = big.NewInt(1 << 4)
)

// An error generated by the Mailchimp API. The response conforms to [RFC 9457: Problem Details for HTTP APIs](https://www.rfc-editor.org/rfc/rfc9457).
type ContentTooLargeErrorBody struct {
	// A human-readable explanation specific to this occurrence of the problem. [Learn more about errors](/developer/guides/get-started-with-mailchimp-api-3/#Errors).
	Detail string `json:"detail" url:"detail"`
	// A string that identifies this specific occurrence of the problem. Please provide this ID when contacting support.
	Instance string `json:"instance" url:"instance"`
	// The HTTP status code (RFC2616, Section 6) generated by the origin server for this occurrence of the problem.
	Status int `json:"status" url:"status"`
	// A short, human-readable summary of the problem type. It shouldn't change based on the occurrence of the problem, except for purposes of localization.
	Title string `json:"title" url:"title"`
	// An absolute URI that identifies the problem type. When dereferenced, it should provide human-readable documentation for the problem type.
	Type string `json:"type" url:"type"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *ContentTooLargeErrorBody) GetDetail() string {
	if c == nil {
		return ""
	}
	return c.Detail
}

func (c *ContentTooLargeErrorBody) GetInstance() string {
	if c == nil {
		return ""
	}
	return c.Instance
}

func (c *ContentTooLargeErrorBody) GetStatus() int {
	if c == nil {
		return 0
	}
	return c.Status
}

func (c *ContentTooLargeErrorBody) GetTitle() string {
	if c == nil {
		return ""
	}
	return c.Title
}

func (c *ContentTooLargeErrorBody) GetType() string {
	if c == nil {
		return ""
	}
	return c.Type
}

func (c *ContentTooLargeErrorBody) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *ContentTooLargeErrorBody) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetDetail sets the Detail field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ContentTooLargeErrorBody) SetDetail(detail string) {
	c.Detail = detail
	c.require(contentTooLargeErrorBodyFieldDetail)
}

// SetInstance sets the Instance field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ContentTooLargeErrorBody) SetInstance(instance string) {
	c.Instance = instance
	c.require(contentTooLargeErrorBodyFieldInstance)
}

// SetStatus sets the Status field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ContentTooLargeErrorBody) SetStatus(status int) {
	c.Status = status
	c.require(contentTooLargeErrorBodyFieldStatus)
}

// SetTitle sets the Title field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ContentTooLargeErrorBody) SetTitle(title string) {
	c.Title = title
	c.require(contentTooLargeErrorBodyFieldTitle)
}

// SetType sets the Type field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ContentTooLargeErrorBody) SetType(type_ string) {
	c.Type = type_
	c.require(contentTooLargeErrorBodyFieldType)
}

func (c *ContentTooLargeErrorBody) UnmarshalJSON(data []byte) error {
	type unmarshaler ContentTooLargeErrorBody
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = ContentTooLargeErrorBody(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *ContentTooLargeErrorBody) MarshalJSON() ([]byte, error) {
	type embed ContentTooLargeErrorBody
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *ContentTooLargeErrorBody) String() string {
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
	facebookAdRecipientsFieldListID         = big.NewInt(1 << 0)
	facebookAdRecipientsFieldListIsActive   = big.NewInt(1 << 1)
	facebookAdRecipientsFieldListName       = big.NewInt(1 << 2)
	facebookAdRecipientsFieldRecipientCount = big.NewInt(1 << 3)
	facebookAdRecipientsFieldSegmentOpts    = big.NewInt(1 << 4)
	facebookAdRecipientsFieldSegments       = big.NewInt(1 << 5)
	facebookAdRecipientsFieldSegmentText    = big.NewInt(1 << 6)
)

// High level audience information for who the outreach targets.
type FacebookAdRecipients struct {
	// The unique list id.
	ListID *string `json:"list_id,omitempty" url:"list_id,omitempty"`
	// The status of the list used, namely if it's deleted or disabled.
	ListIsActive *bool `json:"list_is_active,omitempty" url:"list_is_active,omitempty"`
	// The name of the list.
	ListName *string `json:"list_name,omitempty" url:"list_name,omitempty"`
	// Count of the recipients on the associated list. Formatted as an integer.
	RecipientCount *int `json:"recipient_count,omitempty" url:"recipient_count,omitempty"`
	// An object representing all segmentation options. This object should contain a `saved_segment_id` to use an existing segment, or you can create a new segment by including both `match` and `conditions` options.
	SegmentOpts *FacebookAdRecipientsSegmentOpts `json:"segment_opts,omitempty" url:"segment_opts,omitempty"`
	// The segments the campaign is sent to or excludes.
	Segments *FacebookAdRecipientsSegments `json:"segments,omitempty" url:"segments,omitempty"`
	// A description of the [segment](https://mailchimp.com/help/save-and-manage-segments/) used for the campaign. Formatted as a string marked up with HTML.
	SegmentText *string `json:"segment_text,omitempty" url:"segment_text,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (f *FacebookAdRecipients) GetListID() *string {
	if f == nil {
		return nil
	}
	return f.ListID
}

func (f *FacebookAdRecipients) GetListIsActive() *bool {
	if f == nil {
		return nil
	}
	return f.ListIsActive
}

func (f *FacebookAdRecipients) GetListName() *string {
	if f == nil {
		return nil
	}
	return f.ListName
}

func (f *FacebookAdRecipients) GetRecipientCount() *int {
	if f == nil {
		return nil
	}
	return f.RecipientCount
}

func (f *FacebookAdRecipients) GetSegmentOpts() *FacebookAdRecipientsSegmentOpts {
	if f == nil {
		return nil
	}
	return f.SegmentOpts
}

func (f *FacebookAdRecipients) GetSegments() *FacebookAdRecipientsSegments {
	if f == nil {
		return nil
	}
	return f.Segments
}

func (f *FacebookAdRecipients) GetSegmentText() *string {
	if f == nil {
		return nil
	}
	return f.SegmentText
}

func (f *FacebookAdRecipients) GetExtraProperties() map[string]interface{} {
	if f == nil {
		return nil
	}
	return f.extraProperties
}

func (f *FacebookAdRecipients) require(field *big.Int) {
	next := new(big.Int)
	if f.explicitFields != nil {
		next.Set(f.explicitFields)
	}
	next.Or(next, field)
	f.explicitFields = next
}

// SetListID sets the ListID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdRecipients) SetListID(listID *string) {
	f.ListID = listID
	f.require(facebookAdRecipientsFieldListID)
}

// SetListIsActive sets the ListIsActive field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdRecipients) SetListIsActive(listIsActive *bool) {
	f.ListIsActive = listIsActive
	f.require(facebookAdRecipientsFieldListIsActive)
}

// SetListName sets the ListName field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdRecipients) SetListName(listName *string) {
	f.ListName = listName
	f.require(facebookAdRecipientsFieldListName)
}

// SetRecipientCount sets the RecipientCount field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdRecipients) SetRecipientCount(recipientCount *int) {
	f.RecipientCount = recipientCount
	f.require(facebookAdRecipientsFieldRecipientCount)
}

// SetSegmentOpts sets the SegmentOpts field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdRecipients) SetSegmentOpts(segmentOpts *FacebookAdRecipientsSegmentOpts) {
	f.SegmentOpts = segmentOpts
	f.require(facebookAdRecipientsFieldSegmentOpts)
}

// SetSegments sets the Segments field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdRecipients) SetSegments(segments *FacebookAdRecipientsSegments) {
	f.Segments = segments
	f.require(facebookAdRecipientsFieldSegments)
}

// SetSegmentText sets the SegmentText field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdRecipients) SetSegmentText(segmentText *string) {
	f.SegmentText = segmentText
	f.require(facebookAdRecipientsFieldSegmentText)
}

func (f *FacebookAdRecipients) UnmarshalJSON(data []byte) error {
	type unmarshaler FacebookAdRecipients
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*f = FacebookAdRecipients(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *f)
	if err != nil {
		return err
	}
	f.extraProperties = extraProperties
	f.rawJSON = json.RawMessage(data)
	return nil
}

func (f *FacebookAdRecipients) MarshalJSON() ([]byte, error) {
	type embed FacebookAdRecipients
	var marshaler = struct {
		embed
	}{
		embed: embed(*f),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, f.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (f *FacebookAdRecipients) String() string {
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
	facebookAdRecipientsSegmentOptsFieldConditions        = big.NewInt(1 << 0)
	facebookAdRecipientsSegmentOptsFieldMatch             = big.NewInt(1 << 1)
	facebookAdRecipientsSegmentOptsFieldPrebuiltSegmentID = big.NewInt(1 << 2)
	facebookAdRecipientsSegmentOptsFieldSavedSegmentID    = big.NewInt(1 << 3)
)

// An object representing all segmentation options. This object should contain a `saved_segment_id` to use an existing segment, or you can create a new segment by including both `match` and `conditions` options.
type FacebookAdRecipientsSegmentOpts struct {
	Conditions *SegmentType `json:"conditions,omitempty" url:"conditions,omitempty"`
	// Segment match type.
	Match *FacebookAdRecipientsSegmentOptsMatch `json:"match,omitempty" url:"match,omitempty"`
	// The prebuilt segment id, if a prebuilt segment has been designated for this campaign.
	PrebuiltSegmentID *string `json:"prebuilt_segment_id,omitempty" url:"prebuilt_segment_id,omitempty"`
	// The id for an existing saved segment.
	SavedSegmentID *FacebookAdRecipientsSegmentOptsSavedSegmentID `json:"saved_segment_id,omitempty" url:"saved_segment_id,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (f *FacebookAdRecipientsSegmentOpts) GetConditions() *SegmentType {
	if f == nil {
		return nil
	}
	return f.Conditions
}

func (f *FacebookAdRecipientsSegmentOpts) GetMatch() *FacebookAdRecipientsSegmentOptsMatch {
	if f == nil {
		return nil
	}
	return f.Match
}

func (f *FacebookAdRecipientsSegmentOpts) GetPrebuiltSegmentID() *string {
	if f == nil {
		return nil
	}
	return f.PrebuiltSegmentID
}

func (f *FacebookAdRecipientsSegmentOpts) GetSavedSegmentID() *FacebookAdRecipientsSegmentOptsSavedSegmentID {
	if f == nil {
		return nil
	}
	return f.SavedSegmentID
}

func (f *FacebookAdRecipientsSegmentOpts) GetExtraProperties() map[string]interface{} {
	if f == nil {
		return nil
	}
	return f.extraProperties
}

func (f *FacebookAdRecipientsSegmentOpts) require(field *big.Int) {
	next := new(big.Int)
	if f.explicitFields != nil {
		next.Set(f.explicitFields)
	}
	next.Or(next, field)
	f.explicitFields = next
}

// SetConditions sets the Conditions field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdRecipientsSegmentOpts) SetConditions(conditions *SegmentType) {
	f.Conditions = conditions
	f.require(facebookAdRecipientsSegmentOptsFieldConditions)
}

// SetMatch sets the Match field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdRecipientsSegmentOpts) SetMatch(match *FacebookAdRecipientsSegmentOptsMatch) {
	f.Match = match
	f.require(facebookAdRecipientsSegmentOptsFieldMatch)
}

// SetPrebuiltSegmentID sets the PrebuiltSegmentID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdRecipientsSegmentOpts) SetPrebuiltSegmentID(prebuiltSegmentID *string) {
	f.PrebuiltSegmentID = prebuiltSegmentID
	f.require(facebookAdRecipientsSegmentOptsFieldPrebuiltSegmentID)
}

// SetSavedSegmentID sets the SavedSegmentID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdRecipientsSegmentOpts) SetSavedSegmentID(savedSegmentID *FacebookAdRecipientsSegmentOptsSavedSegmentID) {
	f.SavedSegmentID = savedSegmentID
	f.require(facebookAdRecipientsSegmentOptsFieldSavedSegmentID)
}

func (f *FacebookAdRecipientsSegmentOpts) UnmarshalJSON(data []byte) error {
	type unmarshaler FacebookAdRecipientsSegmentOpts
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*f = FacebookAdRecipientsSegmentOpts(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *f)
	if err != nil {
		return err
	}
	f.extraProperties = extraProperties
	f.rawJSON = json.RawMessage(data)
	return nil
}

func (f *FacebookAdRecipientsSegmentOpts) MarshalJSON() ([]byte, error) {
	type embed FacebookAdRecipientsSegmentOpts
	var marshaler = struct {
		embed
	}{
		embed: embed(*f),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, f.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (f *FacebookAdRecipientsSegmentOpts) String() string {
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

// Segment match type.
type FacebookAdRecipientsSegmentOptsMatch string

const (
	FacebookAdRecipientsSegmentOptsMatchAny FacebookAdRecipientsSegmentOptsMatch = "any"
	FacebookAdRecipientsSegmentOptsMatchAll FacebookAdRecipientsSegmentOptsMatch = "all"
)

func NewFacebookAdRecipientsSegmentOptsMatchFromString(s string) (FacebookAdRecipientsSegmentOptsMatch, error) {
	switch s {
	case "any":
		return FacebookAdRecipientsSegmentOptsMatchAny, nil
	case "all":
		return FacebookAdRecipientsSegmentOptsMatchAll, nil
	}
	var t FacebookAdRecipientsSegmentOptsMatch
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (f FacebookAdRecipientsSegmentOptsMatch) Ptr() *FacebookAdRecipientsSegmentOptsMatch {
	return &f
}

// The id for an existing saved segment.
type FacebookAdRecipientsSegmentOptsSavedSegmentID struct {
	Integer int
	String  string

	typ string
}

func (f *FacebookAdRecipientsSegmentOptsSavedSegmentID) GetInteger() int {
	if f == nil {
		return 0
	}
	return f.Integer
}

func (f *FacebookAdRecipientsSegmentOptsSavedSegmentID) GetString() string {
	if f == nil {
		return ""
	}
	return f.String
}

func (f *FacebookAdRecipientsSegmentOptsSavedSegmentID) UnmarshalJSON(data []byte) error {
	var valueInteger int
	if err := json.Unmarshal(data, &valueInteger); err == nil {
		f.typ = "Integer"
		f.Integer = valueInteger
		return nil
	}
	var valueString string
	if err := json.Unmarshal(data, &valueString); err == nil {
		f.typ = "String"
		f.String = valueString
		return nil
	}
	return fmt.Errorf("%s cannot be deserialized as a %T", data, f)
}

func (f FacebookAdRecipientsSegmentOptsSavedSegmentID) MarshalJSON() ([]byte, error) {
	if f.typ == "Integer" || f.Integer != 0 {
		return json.Marshal(f.Integer)
	}
	if f.typ == "String" || f.String != "" {
		return json.Marshal(f.String)
	}
	return nil, fmt.Errorf("type %T does not include a non-empty union type", f)
}

type FacebookAdRecipientsSegmentOptsSavedSegmentIDVisitor interface {
	VisitInteger(int) error
	VisitString(string) error
}

func (f *FacebookAdRecipientsSegmentOptsSavedSegmentID) Accept(visitor FacebookAdRecipientsSegmentOptsSavedSegmentIDVisitor) error {
	if f.typ == "Integer" || f.Integer != 0 {
		return visitor.VisitInteger(f.Integer)
	}
	if f.typ == "String" || f.String != "" {
		return visitor.VisitString(f.String)
	}
	return fmt.Errorf("type %T does not include a non-empty union type", f)
}

var (
	facebookAdRecipientsSegmentsFieldExcluded = big.NewInt(1 << 0)
	facebookAdRecipientsSegmentsFieldTargets  = big.NewInt(1 << 1)
)

// The segments the campaign is sent to or excludes.
type FacebookAdRecipientsSegments struct {
	// Segments whose contacts are excluded from the campaign's recipients.
	Excluded []*FacebookAdRecipientsSegmentsExcludedItem `json:"excluded,omitempty" url:"excluded,omitempty"`
	// Segments the campaign is sent to.
	Targets []*FacebookAdRecipientsSegmentsTargetsItem `json:"targets,omitempty" url:"targets,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (f *FacebookAdRecipientsSegments) GetExcluded() []*FacebookAdRecipientsSegmentsExcludedItem {
	if f == nil {
		return nil
	}
	return f.Excluded
}

func (f *FacebookAdRecipientsSegments) GetTargets() []*FacebookAdRecipientsSegmentsTargetsItem {
	if f == nil {
		return nil
	}
	return f.Targets
}

func (f *FacebookAdRecipientsSegments) GetExtraProperties() map[string]interface{} {
	if f == nil {
		return nil
	}
	return f.extraProperties
}

func (f *FacebookAdRecipientsSegments) require(field *big.Int) {
	next := new(big.Int)
	if f.explicitFields != nil {
		next.Set(f.explicitFields)
	}
	next.Or(next, field)
	f.explicitFields = next
}

// SetExcluded sets the Excluded field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdRecipientsSegments) SetExcluded(excluded []*FacebookAdRecipientsSegmentsExcludedItem) {
	f.Excluded = excluded
	f.require(facebookAdRecipientsSegmentsFieldExcluded)
}

// SetTargets sets the Targets field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdRecipientsSegments) SetTargets(targets []*FacebookAdRecipientsSegmentsTargetsItem) {
	f.Targets = targets
	f.require(facebookAdRecipientsSegmentsFieldTargets)
}

func (f *FacebookAdRecipientsSegments) UnmarshalJSON(data []byte) error {
	type unmarshaler FacebookAdRecipientsSegments
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*f = FacebookAdRecipientsSegments(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *f)
	if err != nil {
		return err
	}
	f.extraProperties = extraProperties
	f.rawJSON = json.RawMessage(data)
	return nil
}

func (f *FacebookAdRecipientsSegments) MarshalJSON() ([]byte, error) {
	type embed FacebookAdRecipientsSegments
	var marshaler = struct {
		embed
	}{
		embed: embed(*f),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, f.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (f *FacebookAdRecipientsSegments) String() string {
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
	facebookAdRecipientsSegmentsExcludedItemFieldID   = big.NewInt(1 << 0)
	facebookAdRecipientsSegmentsExcludedItemFieldName = big.NewInt(1 << 1)
	facebookAdRecipientsSegmentsExcludedItemFieldType = big.NewInt(1 << 2)
)

type FacebookAdRecipientsSegmentsExcludedItem struct {
	// The id of the excluded segment. Advanced segments use their UUID, which can be sent back in a request; saved and static segments use their integer id as a string. Segments the API can only keep, such as `custom` conditions, have no id; send them back as listed to keep them.
	ID *string `json:"id,omitempty" url:"id,omitempty"`
	// The name of the excluded segment.
	Name *string `json:"name,omitempty" url:"name,omitempty"`
	// The kind of segment, such as `saved`, `static`, `saved_pro`, `prebuilt` or `external`.
	Type *string `json:"type,omitempty" url:"type,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (f *FacebookAdRecipientsSegmentsExcludedItem) GetID() *string {
	if f == nil {
		return nil
	}
	return f.ID
}

func (f *FacebookAdRecipientsSegmentsExcludedItem) GetName() *string {
	if f == nil {
		return nil
	}
	return f.Name
}

func (f *FacebookAdRecipientsSegmentsExcludedItem) GetType() *string {
	if f == nil {
		return nil
	}
	return f.Type
}

func (f *FacebookAdRecipientsSegmentsExcludedItem) GetExtraProperties() map[string]interface{} {
	if f == nil {
		return nil
	}
	return f.extraProperties
}

func (f *FacebookAdRecipientsSegmentsExcludedItem) require(field *big.Int) {
	next := new(big.Int)
	if f.explicitFields != nil {
		next.Set(f.explicitFields)
	}
	next.Or(next, field)
	f.explicitFields = next
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdRecipientsSegmentsExcludedItem) SetID(id *string) {
	f.ID = id
	f.require(facebookAdRecipientsSegmentsExcludedItemFieldID)
}

// SetName sets the Name field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdRecipientsSegmentsExcludedItem) SetName(name *string) {
	f.Name = name
	f.require(facebookAdRecipientsSegmentsExcludedItemFieldName)
}

// SetType sets the Type field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdRecipientsSegmentsExcludedItem) SetType(type_ *string) {
	f.Type = type_
	f.require(facebookAdRecipientsSegmentsExcludedItemFieldType)
}

func (f *FacebookAdRecipientsSegmentsExcludedItem) UnmarshalJSON(data []byte) error {
	type unmarshaler FacebookAdRecipientsSegmentsExcludedItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*f = FacebookAdRecipientsSegmentsExcludedItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *f)
	if err != nil {
		return err
	}
	f.extraProperties = extraProperties
	f.rawJSON = json.RawMessage(data)
	return nil
}

func (f *FacebookAdRecipientsSegmentsExcludedItem) MarshalJSON() ([]byte, error) {
	type embed FacebookAdRecipientsSegmentsExcludedItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*f),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, f.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (f *FacebookAdRecipientsSegmentsExcludedItem) String() string {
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
	facebookAdRecipientsSegmentsTargetsItemFieldDefinition = big.NewInt(1 << 0)
	facebookAdRecipientsSegmentsTargetsItemFieldID         = big.NewInt(1 << 1)
	facebookAdRecipientsSegmentsTargetsItemFieldName       = big.NewInt(1 << 2)
	facebookAdRecipientsSegmentsTargetsItemFieldType       = big.NewInt(1 << 3)
)

type FacebookAdRecipientsSegmentsTargetsItem struct {
	// For `custom_pro` targets, the advanced conditions written for this campaign, in the shape Add Segment (`POST /3.0/segments`) takes, so they can be sent back unchanged. Other segments have an `id` instead.
	Definition map[string]any `json:"definition,omitempty" url:"definition,omitempty"`
	// The id of the segment. Advanced segments use their UUID, which can be sent back in a request; saved and static segments use their integer id as a string. Segments the API can only keep, such as `custom` conditions, have no id; send them back as listed to keep them.
	ID *string `json:"id,omitempty" url:"id,omitempty"`
	// The name of the segment.
	Name *string `json:"name,omitempty" url:"name,omitempty"`
	// The kind of segment, such as `saved`, `static`, `saved_pro`, `prebuilt`, `custom`, `custom_pro` or `external`.
	Type *string `json:"type,omitempty" url:"type,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (f *FacebookAdRecipientsSegmentsTargetsItem) GetDefinition() map[string]any {
	if f == nil {
		return nil
	}
	return f.Definition
}

func (f *FacebookAdRecipientsSegmentsTargetsItem) GetID() *string {
	if f == nil {
		return nil
	}
	return f.ID
}

func (f *FacebookAdRecipientsSegmentsTargetsItem) GetName() *string {
	if f == nil {
		return nil
	}
	return f.Name
}

func (f *FacebookAdRecipientsSegmentsTargetsItem) GetType() *string {
	if f == nil {
		return nil
	}
	return f.Type
}

func (f *FacebookAdRecipientsSegmentsTargetsItem) GetExtraProperties() map[string]interface{} {
	if f == nil {
		return nil
	}
	return f.extraProperties
}

func (f *FacebookAdRecipientsSegmentsTargetsItem) require(field *big.Int) {
	next := new(big.Int)
	if f.explicitFields != nil {
		next.Set(f.explicitFields)
	}
	next.Or(next, field)
	f.explicitFields = next
}

// SetDefinition sets the Definition field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdRecipientsSegmentsTargetsItem) SetDefinition(definition map[string]any) {
	f.Definition = definition
	f.require(facebookAdRecipientsSegmentsTargetsItemFieldDefinition)
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdRecipientsSegmentsTargetsItem) SetID(id *string) {
	f.ID = id
	f.require(facebookAdRecipientsSegmentsTargetsItemFieldID)
}

// SetName sets the Name field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdRecipientsSegmentsTargetsItem) SetName(name *string) {
	f.Name = name
	f.require(facebookAdRecipientsSegmentsTargetsItemFieldName)
}

// SetType sets the Type field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (f *FacebookAdRecipientsSegmentsTargetsItem) SetType(type_ *string) {
	f.Type = type_
	f.require(facebookAdRecipientsSegmentsTargetsItemFieldType)
}

func (f *FacebookAdRecipientsSegmentsTargetsItem) UnmarshalJSON(data []byte) error {
	type unmarshaler FacebookAdRecipientsSegmentsTargetsItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*f = FacebookAdRecipientsSegmentsTargetsItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *f)
	if err != nil {
		return err
	}
	f.extraProperties = extraProperties
	f.rawJSON = json.RawMessage(data)
	return nil
}

func (f *FacebookAdRecipientsSegmentsTargetsItem) MarshalJSON() ([]byte, error) {
	type embed FacebookAdRecipientsSegmentsTargetsItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*f),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, f.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (f *FacebookAdRecipientsSegmentsTargetsItem) String() string {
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

// The status of this outreach.
type FacebookAdStatus string

const (
	FacebookAdStatusSave            FacebookAdStatus = "save"
	FacebookAdStatusPaused          FacebookAdStatus = "paused"
	FacebookAdStatusSchedule        FacebookAdStatus = "schedule"
	FacebookAdStatusScheduled       FacebookAdStatus = "scheduled"
	FacebookAdStatusSending         FacebookAdStatus = "sending"
	FacebookAdStatusSent            FacebookAdStatus = "sent"
	FacebookAdStatusCanceled        FacebookAdStatus = "canceled"
	FacebookAdStatusCanceling       FacebookAdStatus = "canceling"
	FacebookAdStatusActive          FacebookAdStatus = "active"
	FacebookAdStatusDisconnected    FacebookAdStatus = "disconnected"
	FacebookAdStatusSomepaused      FacebookAdStatus = "somepaused"
	FacebookAdStatusDraft           FacebookAdStatus = "draft"
	FacebookAdStatusCompleted       FacebookAdStatus = "completed"
	FacebookAdStatusPartialRejected FacebookAdStatus = "partialRejected"
	FacebookAdStatusPending         FacebookAdStatus = "pending"
	FacebookAdStatusRejected        FacebookAdStatus = "rejected"
	FacebookAdStatusPublished       FacebookAdStatus = "published"
	FacebookAdStatusUnpublished     FacebookAdStatus = "unpublished"
)

func NewFacebookAdStatusFromString(s string) (FacebookAdStatus, error) {
	switch s {
	case "save":
		return FacebookAdStatusSave, nil
	case "paused":
		return FacebookAdStatusPaused, nil
	case "schedule":
		return FacebookAdStatusSchedule, nil
	case "scheduled":
		return FacebookAdStatusScheduled, nil
	case "sending":
		return FacebookAdStatusSending, nil
	case "sent":
		return FacebookAdStatusSent, nil
	case "canceled":
		return FacebookAdStatusCanceled, nil
	case "canceling":
		return FacebookAdStatusCanceling, nil
	case "active":
		return FacebookAdStatusActive, nil
	case "disconnected":
		return FacebookAdStatusDisconnected, nil
	case "somepaused":
		return FacebookAdStatusSomepaused, nil
	case "draft":
		return FacebookAdStatusDraft, nil
	case "completed":
		return FacebookAdStatusCompleted, nil
	case "partialRejected":
		return FacebookAdStatusPartialRejected, nil
	case "pending":
		return FacebookAdStatusPending, nil
	case "rejected":
		return FacebookAdStatusRejected, nil
	case "published":
		return FacebookAdStatusPublished, nil
	case "unpublished":
		return FacebookAdStatusUnpublished, nil
	}
	var t FacebookAdStatus
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (f FacebookAdStatus) Ptr() *FacebookAdStatus {
	return &f
}

// The type of outreach this object is.
type FacebookAdType string

const (
	FacebookAdTypeRegular         FacebookAdType = "regular"
	FacebookAdTypeEmailTouchpoint FacebookAdType = "email-touchpoint"
	FacebookAdTypePlaintext       FacebookAdType = "plaintext"
	FacebookAdTypeRss             FacebookAdType = "rss"
	FacebookAdTypeReconfirm       FacebookAdType = "reconfirm"
	FacebookAdTypeVariate         FacebookAdType = "variate"
	FacebookAdTypeAbsplit         FacebookAdType = "absplit"
	FacebookAdTypeAutomation      FacebookAdType = "automation"
	FacebookAdTypeFacebook        FacebookAdType = "facebook"
	FacebookAdTypeGoogle          FacebookAdType = "google"
	FacebookAdTypeAutoresponder   FacebookAdType = "autoresponder"
	FacebookAdTypeTransactional   FacebookAdType = "transactional"
	FacebookAdTypePage            FacebookAdType = "page"
	FacebookAdTypeWebsite         FacebookAdType = "website"
	FacebookAdTypeSocialPost      FacebookAdType = "social_post"
	FacebookAdTypeSurvey          FacebookAdType = "survey"
	FacebookAdTypeCustomerJourney FacebookAdType = "customer_journey"
	FacebookAdTypeSms             FacebookAdType = "sms"
)

func NewFacebookAdTypeFromString(s string) (FacebookAdType, error) {
	switch s {
	case "regular":
		return FacebookAdTypeRegular, nil
	case "email-touchpoint":
		return FacebookAdTypeEmailTouchpoint, nil
	case "plaintext":
		return FacebookAdTypePlaintext, nil
	case "rss":
		return FacebookAdTypeRss, nil
	case "reconfirm":
		return FacebookAdTypeReconfirm, nil
	case "variate":
		return FacebookAdTypeVariate, nil
	case "absplit":
		return FacebookAdTypeAbsplit, nil
	case "automation":
		return FacebookAdTypeAutomation, nil
	case "facebook":
		return FacebookAdTypeFacebook, nil
	case "google":
		return FacebookAdTypeGoogle, nil
	case "autoresponder":
		return FacebookAdTypeAutoresponder, nil
	case "transactional":
		return FacebookAdTypeTransactional, nil
	case "page":
		return FacebookAdTypePage, nil
	case "website":
		return FacebookAdTypeWebsite, nil
	case "social_post":
		return FacebookAdTypeSocialPost, nil
	case "survey":
		return FacebookAdTypeSurvey, nil
	case "customer_journey":
		return FacebookAdTypeCustomerJourney, nil
	case "sms":
		return FacebookAdTypeSms, nil
	}
	var t FacebookAdType
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (f FacebookAdType) Ptr() *FacebookAdType {
	return &f
}

var (
	listMembersFieldLinks                       = big.NewInt(1 << 0)
	listMembersFieldConsentsToOneToOneMessaging = big.NewInt(1 << 1)
	listMembersFieldContactID                   = big.NewInt(1 << 2)
	listMembersFieldDateAdded                   = big.NewInt(1 << 3)
	listMembersFieldEmailAddress                = big.NewInt(1 << 4)
	listMembersFieldEmailClient                 = big.NewInt(1 << 5)
	listMembersFieldEmailType                   = big.NewInt(1 << 6)
	listMembersFieldID                          = big.NewInt(1 << 7)
	listMembersFieldInterests                   = big.NewInt(1 << 8)
	listMembersFieldIPOpt                       = big.NewInt(1 << 9)
	listMembersFieldIPSignup                    = big.NewInt(1 << 10)
	listMembersFieldLanguage                    = big.NewInt(1 << 11)
	listMembersFieldLastChanged                 = big.NewInt(1 << 12)
	listMembersFieldLastNote                    = big.NewInt(1 << 13)
	listMembersFieldListID                      = big.NewInt(1 << 14)
	listMembersFieldLocation                    = big.NewInt(1 << 15)
	listMembersFieldMarketingPermissions        = big.NewInt(1 << 16)
	listMembersFieldMemberRating                = big.NewInt(1 << 17)
	listMembersFieldMergeFields                 = big.NewInt(1 << 18)
	listMembersFieldSmsPhoneNumber              = big.NewInt(1 << 19)
	listMembersFieldSmsSubscriptionLastUpdated  = big.NewInt(1 << 20)
	listMembersFieldSmsSubscriptionStatus       = big.NewInt(1 << 21)
	listMembersFieldSource                      = big.NewInt(1 << 22)
	listMembersFieldStats                       = big.NewInt(1 << 23)
	listMembersFieldStatus                      = big.NewInt(1 << 24)
	listMembersFieldTags                        = big.NewInt(1 << 25)
	listMembersFieldTagsCount                   = big.NewInt(1 << 26)
	listMembersFieldTimestampOpt                = big.NewInt(1 << 27)
	listMembersFieldTimestampSignup             = big.NewInt(1 << 28)
	listMembersFieldUniqueEmailID               = big.NewInt(1 << 29)
	listMembersFieldUnsubscribeReason           = big.NewInt(1 << 30)
	listMembersFieldVip                         = big.NewInt(1 << 31)
	listMembersFieldWebID                       = big.NewInt(1 << 32)
)

// Individuals who are currently or have been previously subscribed to this list, including members who have bounced or unsubscribed.
type ListMembers struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*ListMembersLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// Indicates whether a contact consents to 1:1 messaging.
	ConsentsToOneToOneMessaging *bool `json:"consents_to_one_to_one_messaging,omitempty" url:"consents_to_one_to_one_messaging,omitempty"`
	// As Mailchimp evolves beyond email, you may eventually have contacts without email addresses. While the `id` is the MD5 hash of their email address, this `contact_id` is agnostic of contact’s inclusion of an email address.
	ContactID *string `json:"contact_id,omitempty" url:"contact_id,omitempty"`
	// The date and time the contact was added to the audience, in ISO 8601 format. This value does not change when the opt-in or signup timestamp is updated.
	DateAdded *time.Time `json:"date_added,omitempty" url:"date_added,omitempty"`
	// Email address for a subscriber.
	EmailAddress *string `json:"email_address,omitempty" url:"email_address,omitempty"`
	// The list member's email client.
	EmailClient *string `json:"email_client,omitempty" url:"email_client,omitempty"`
	// Type of email this member asked to get ('html' or 'text').
	EmailType any `json:"email_type,omitempty" url:"email_type,omitempty"`
	// The MD5 hash of the lowercase version of the list member's email address.
	ID *string `json:"id,omitempty" url:"id,omitempty"`
	// The key of this object's properties is the ID of the interest in question.
	Interests map[string]bool `json:"interests,omitempty" url:"interests,omitempty"`
	// The IP address the subscriber used to confirm their opt-in status.
	IPOpt *string `json:"ip_opt,omitempty" url:"ip_opt,omitempty"`
	// IP address the subscriber signed up from.
	IPSignup *string `json:"ip_signup,omitempty" url:"ip_signup,omitempty"`
	// If set/detected, the [subscriber's language](https://mailchimp.com/help/view-and-edit-contact-languages/).
	Language *string `json:"language,omitempty" url:"language,omitempty"`
	// The date and time the member's info was last changed in ISO 8601 format.
	LastChanged *time.Time `json:"last_changed,omitempty" url:"last_changed,omitempty"`
	// The most recent Note added about this member.
	LastNote *ListMembersLastNote `json:"last_note,omitempty" url:"last_note,omitempty"`
	// The list id.
	ListID *string `json:"list_id,omitempty" url:"list_id,omitempty"`
	// Subscriber location information.
	Location *ListMembersLocation `json:"location,omitempty" url:"location,omitempty"`
	// The marketing permissions for the subscriber.
	MarketingPermissions []*ListMembersMarketingPermissionsItem `json:"marketing_permissions,omitempty" url:"marketing_permissions,omitempty"`
	// Star rating for this member, between 1 and 5.
	MemberRating *int `json:"member_rating,omitempty" url:"member_rating,omitempty"`
	// A dictionary of merge fields where the keys are the merge tags. See the [Merge Fields documentation](https://mailchimp.com/developer/marketing/docs/merge-fields/#structure) for more about the structure.
	MergeFields map[string]*ListMembersMergeFieldsValue `json:"merge_fields,omitempty" url:"merge_fields,omitempty"`
	// A US phone number for SMS contact.
	SmsPhoneNumber *string `json:"sms_phone_number,omitempty" url:"sms_phone_number,omitempty"`
	// The datetime when the SMS subscription was last updated
	SmsSubscriptionLastUpdated *string `json:"sms_subscription_last_updated,omitempty" url:"sms_subscription_last_updated,omitempty"`
	// The status of an SMS subscription.
	SmsSubscriptionStatus *ListMembersSmsSubscriptionStatus `json:"sms_subscription_status,omitempty" url:"sms_subscription_status,omitempty"`
	// The source from which the subscriber was added to this list.
	Source *string `json:"source,omitempty" url:"source,omitempty"`
	// Open and click rates for this subscriber.
	Stats *ListMembersStats `json:"stats,omitempty" url:"stats,omitempty"`
	// Subscriber's current status.
	Status *ListMembersStatus `json:"status,omitempty" url:"status,omitempty"`
	// Returns up to 50 tags applied to this member. To retrieve all tags see [Member Tags](https://mailchimp.com/developer/marketing/api/list-member-tags/).
	Tags []*ListMembersTagsItem `json:"tags,omitempty" url:"tags,omitempty"`
	// The number of tags applied to this member.
	TagsCount *int `json:"tags_count,omitempty" url:"tags_count,omitempty"`
	// The date and time the subscriber confirmed their opt-in status in ISO 8601 format.
	TimestampOpt *time.Time `json:"timestamp_opt,omitempty" url:"timestamp_opt,omitempty"`
	// The date and time the subscriber signed up for the list in ISO 8601 format.
	TimestampSignup *time.Time `json:"timestamp_signup,omitempty" url:"timestamp_signup,omitempty"`
	// An identifier for the address across all of Mailchimp.
	UniqueEmailID *string `json:"unique_email_id,omitempty" url:"unique_email_id,omitempty"`
	// A subscriber's reason for unsubscribing.
	UnsubscribeReason *string `json:"unsubscribe_reason,omitempty" url:"unsubscribe_reason,omitempty"`
	// [VIP status](https://mailchimp.com/help/designate-and-send-to-vip-contacts/) for subscriber.
	Vip *bool `json:"vip,omitempty" url:"vip,omitempty"`
	// The ID used in the Mailchimp web application. View this member in your Mailchimp account at `https://{dc}.admin.mailchimp.com/lists/members/view?id={web_id}`.
	WebID *int `json:"web_id,omitempty" url:"web_id,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListMembers) GetLinks() []*ListMembersLinksItem {
	if l == nil {
		return nil
	}
	return l.Links
}

func (l *ListMembers) GetConsentsToOneToOneMessaging() *bool {
	if l == nil {
		return nil
	}
	return l.ConsentsToOneToOneMessaging
}

func (l *ListMembers) GetContactID() *string {
	if l == nil {
		return nil
	}
	return l.ContactID
}

func (l *ListMembers) GetDateAdded() *time.Time {
	if l == nil {
		return nil
	}
	return l.DateAdded
}

func (l *ListMembers) GetEmailAddress() *string {
	if l == nil {
		return nil
	}
	return l.EmailAddress
}

func (l *ListMembers) GetEmailClient() *string {
	if l == nil {
		return nil
	}
	return l.EmailClient
}

func (l *ListMembers) GetEmailType() any {
	if l == nil {
		return nil
	}
	return l.EmailType
}

func (l *ListMembers) GetID() *string {
	if l == nil {
		return nil
	}
	return l.ID
}

func (l *ListMembers) GetInterests() map[string]bool {
	if l == nil {
		return nil
	}
	return l.Interests
}

func (l *ListMembers) GetIPOpt() *string {
	if l == nil {
		return nil
	}
	return l.IPOpt
}

func (l *ListMembers) GetIPSignup() *string {
	if l == nil {
		return nil
	}
	return l.IPSignup
}

func (l *ListMembers) GetLanguage() *string {
	if l == nil {
		return nil
	}
	return l.Language
}

func (l *ListMembers) GetLastChanged() *time.Time {
	if l == nil {
		return nil
	}
	return l.LastChanged
}

func (l *ListMembers) GetLastNote() *ListMembersLastNote {
	if l == nil {
		return nil
	}
	return l.LastNote
}

func (l *ListMembers) GetListID() *string {
	if l == nil {
		return nil
	}
	return l.ListID
}

func (l *ListMembers) GetLocation() *ListMembersLocation {
	if l == nil {
		return nil
	}
	return l.Location
}

func (l *ListMembers) GetMarketingPermissions() []*ListMembersMarketingPermissionsItem {
	if l == nil {
		return nil
	}
	return l.MarketingPermissions
}

func (l *ListMembers) GetMemberRating() *int {
	if l == nil {
		return nil
	}
	return l.MemberRating
}

func (l *ListMembers) GetMergeFields() map[string]*ListMembersMergeFieldsValue {
	if l == nil {
		return nil
	}
	return l.MergeFields
}

func (l *ListMembers) GetSmsPhoneNumber() *string {
	if l == nil {
		return nil
	}
	return l.SmsPhoneNumber
}

func (l *ListMembers) GetSmsSubscriptionLastUpdated() *string {
	if l == nil {
		return nil
	}
	return l.SmsSubscriptionLastUpdated
}

func (l *ListMembers) GetSmsSubscriptionStatus() *ListMembersSmsSubscriptionStatus {
	if l == nil {
		return nil
	}
	return l.SmsSubscriptionStatus
}

func (l *ListMembers) GetSource() *string {
	if l == nil {
		return nil
	}
	return l.Source
}

func (l *ListMembers) GetStats() *ListMembersStats {
	if l == nil {
		return nil
	}
	return l.Stats
}

func (l *ListMembers) GetStatus() *ListMembersStatus {
	if l == nil {
		return nil
	}
	return l.Status
}

func (l *ListMembers) GetTags() []*ListMembersTagsItem {
	if l == nil {
		return nil
	}
	return l.Tags
}

func (l *ListMembers) GetTagsCount() *int {
	if l == nil {
		return nil
	}
	return l.TagsCount
}

func (l *ListMembers) GetTimestampOpt() *time.Time {
	if l == nil {
		return nil
	}
	return l.TimestampOpt
}

func (l *ListMembers) GetTimestampSignup() *time.Time {
	if l == nil {
		return nil
	}
	return l.TimestampSignup
}

func (l *ListMembers) GetUniqueEmailID() *string {
	if l == nil {
		return nil
	}
	return l.UniqueEmailID
}

func (l *ListMembers) GetUnsubscribeReason() *string {
	if l == nil {
		return nil
	}
	return l.UnsubscribeReason
}

func (l *ListMembers) GetVip() *bool {
	if l == nil {
		return nil
	}
	return l.Vip
}

func (l *ListMembers) GetWebID() *int {
	if l == nil {
		return nil
	}
	return l.WebID
}

func (l *ListMembers) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListMembers) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembers) SetLinks(links []*ListMembersLinksItem) {
	l.Links = links
	l.require(listMembersFieldLinks)
}

// SetConsentsToOneToOneMessaging sets the ConsentsToOneToOneMessaging field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembers) SetConsentsToOneToOneMessaging(consentsToOneToOneMessaging *bool) {
	l.ConsentsToOneToOneMessaging = consentsToOneToOneMessaging
	l.require(listMembersFieldConsentsToOneToOneMessaging)
}

// SetContactID sets the ContactID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembers) SetContactID(contactID *string) {
	l.ContactID = contactID
	l.require(listMembersFieldContactID)
}

// SetDateAdded sets the DateAdded field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembers) SetDateAdded(dateAdded *time.Time) {
	l.DateAdded = dateAdded
	l.require(listMembersFieldDateAdded)
}

// SetEmailAddress sets the EmailAddress field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembers) SetEmailAddress(emailAddress *string) {
	l.EmailAddress = emailAddress
	l.require(listMembersFieldEmailAddress)
}

// SetEmailClient sets the EmailClient field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembers) SetEmailClient(emailClient *string) {
	l.EmailClient = emailClient
	l.require(listMembersFieldEmailClient)
}

// SetEmailType sets the EmailType field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembers) SetEmailType(emailType any) {
	l.EmailType = emailType
	l.require(listMembersFieldEmailType)
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembers) SetID(id *string) {
	l.ID = id
	l.require(listMembersFieldID)
}

// SetInterests sets the Interests field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembers) SetInterests(interests map[string]bool) {
	l.Interests = interests
	l.require(listMembersFieldInterests)
}

// SetIPOpt sets the IPOpt field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembers) SetIPOpt(ipOpt *string) {
	l.IPOpt = ipOpt
	l.require(listMembersFieldIPOpt)
}

// SetIPSignup sets the IPSignup field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembers) SetIPSignup(ipSignup *string) {
	l.IPSignup = ipSignup
	l.require(listMembersFieldIPSignup)
}

// SetLanguage sets the Language field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembers) SetLanguage(language *string) {
	l.Language = language
	l.require(listMembersFieldLanguage)
}

// SetLastChanged sets the LastChanged field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembers) SetLastChanged(lastChanged *time.Time) {
	l.LastChanged = lastChanged
	l.require(listMembersFieldLastChanged)
}

// SetLastNote sets the LastNote field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembers) SetLastNote(lastNote *ListMembersLastNote) {
	l.LastNote = lastNote
	l.require(listMembersFieldLastNote)
}

// SetListID sets the ListID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembers) SetListID(listID *string) {
	l.ListID = listID
	l.require(listMembersFieldListID)
}

// SetLocation sets the Location field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembers) SetLocation(location *ListMembersLocation) {
	l.Location = location
	l.require(listMembersFieldLocation)
}

// SetMarketingPermissions sets the MarketingPermissions field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembers) SetMarketingPermissions(marketingPermissions []*ListMembersMarketingPermissionsItem) {
	l.MarketingPermissions = marketingPermissions
	l.require(listMembersFieldMarketingPermissions)
}

// SetMemberRating sets the MemberRating field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembers) SetMemberRating(memberRating *int) {
	l.MemberRating = memberRating
	l.require(listMembersFieldMemberRating)
}

// SetMergeFields sets the MergeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembers) SetMergeFields(mergeFields map[string]*ListMembersMergeFieldsValue) {
	l.MergeFields = mergeFields
	l.require(listMembersFieldMergeFields)
}

// SetSmsPhoneNumber sets the SmsPhoneNumber field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembers) SetSmsPhoneNumber(smsPhoneNumber *string) {
	l.SmsPhoneNumber = smsPhoneNumber
	l.require(listMembersFieldSmsPhoneNumber)
}

// SetSmsSubscriptionLastUpdated sets the SmsSubscriptionLastUpdated field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembers) SetSmsSubscriptionLastUpdated(smsSubscriptionLastUpdated *string) {
	l.SmsSubscriptionLastUpdated = smsSubscriptionLastUpdated
	l.require(listMembersFieldSmsSubscriptionLastUpdated)
}

// SetSmsSubscriptionStatus sets the SmsSubscriptionStatus field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembers) SetSmsSubscriptionStatus(smsSubscriptionStatus *ListMembersSmsSubscriptionStatus) {
	l.SmsSubscriptionStatus = smsSubscriptionStatus
	l.require(listMembersFieldSmsSubscriptionStatus)
}

// SetSource sets the Source field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembers) SetSource(source *string) {
	l.Source = source
	l.require(listMembersFieldSource)
}

// SetStats sets the Stats field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembers) SetStats(stats *ListMembersStats) {
	l.Stats = stats
	l.require(listMembersFieldStats)
}

// SetStatus sets the Status field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembers) SetStatus(status *ListMembersStatus) {
	l.Status = status
	l.require(listMembersFieldStatus)
}

// SetTags sets the Tags field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembers) SetTags(tags []*ListMembersTagsItem) {
	l.Tags = tags
	l.require(listMembersFieldTags)
}

// SetTagsCount sets the TagsCount field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembers) SetTagsCount(tagsCount *int) {
	l.TagsCount = tagsCount
	l.require(listMembersFieldTagsCount)
}

// SetTimestampOpt sets the TimestampOpt field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembers) SetTimestampOpt(timestampOpt *time.Time) {
	l.TimestampOpt = timestampOpt
	l.require(listMembersFieldTimestampOpt)
}

// SetTimestampSignup sets the TimestampSignup field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembers) SetTimestampSignup(timestampSignup *time.Time) {
	l.TimestampSignup = timestampSignup
	l.require(listMembersFieldTimestampSignup)
}

// SetUniqueEmailID sets the UniqueEmailID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembers) SetUniqueEmailID(uniqueEmailID *string) {
	l.UniqueEmailID = uniqueEmailID
	l.require(listMembersFieldUniqueEmailID)
}

// SetUnsubscribeReason sets the UnsubscribeReason field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembers) SetUnsubscribeReason(unsubscribeReason *string) {
	l.UnsubscribeReason = unsubscribeReason
	l.require(listMembersFieldUnsubscribeReason)
}

// SetVip sets the Vip field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembers) SetVip(vip *bool) {
	l.Vip = vip
	l.require(listMembersFieldVip)
}

// SetWebID sets the WebID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembers) SetWebID(webID *int) {
	l.WebID = webID
	l.require(listMembersFieldWebID)
}

func (l *ListMembers) UnmarshalJSON(data []byte) error {
	type embed ListMembers
	var unmarshaler = struct {
		embed
		DateAdded       *internal.DateTime `json:"date_added,omitempty"`
		LastChanged     *internal.DateTime `json:"last_changed,omitempty"`
		TimestampOpt    *internal.DateTime `json:"timestamp_opt,omitempty"`
		TimestampSignup *internal.DateTime `json:"timestamp_signup,omitempty"`
	}{
		embed: embed(*l),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*l = ListMembers(unmarshaler.embed)
	l.DateAdded = unmarshaler.DateAdded.TimePtr()
	l.LastChanged = unmarshaler.LastChanged.TimePtr()
	l.TimestampOpt = unmarshaler.TimestampOpt.TimePtr()
	l.TimestampSignup = unmarshaler.TimestampSignup.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListMembers) MarshalJSON() ([]byte, error) {
	type embed ListMembers
	var marshaler = struct {
		embed
		DateAdded       *internal.DateTime `json:"date_added,omitempty"`
		LastChanged     *internal.DateTime `json:"last_changed,omitempty"`
		TimestampOpt    *internal.DateTime `json:"timestamp_opt,omitempty"`
		TimestampSignup *internal.DateTime `json:"timestamp_signup,omitempty"`
	}{
		embed:           embed(*l),
		DateAdded:       internal.NewOptionalDateTime(l.DateAdded),
		LastChanged:     internal.NewOptionalDateTime(l.LastChanged),
		TimestampOpt:    internal.NewOptionalDateTime(l.TimestampOpt),
		TimestampSignup: internal.NewOptionalDateTime(l.TimestampSignup),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListMembers) String() string {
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
	listMembersLastNoteFieldCreatedAt = big.NewInt(1 << 0)
	listMembersLastNoteFieldCreatedBy = big.NewInt(1 << 1)
	listMembersLastNoteFieldNote      = big.NewInt(1 << 2)
	listMembersLastNoteFieldNoteID    = big.NewInt(1 << 3)
)

// The most recent Note added about this member.
type ListMembersLastNote struct {
	// The date and time the note was created in ISO 8601 format.
	CreatedAt *time.Time `json:"created_at,omitempty" url:"created_at,omitempty"`
	// The author of the note.
	CreatedBy *string `json:"created_by,omitempty" url:"created_by,omitempty"`
	// The content of the note.
	Note *string `json:"note,omitempty" url:"note,omitempty"`
	// The note id.
	NoteID *int `json:"note_id,omitempty" url:"note_id,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListMembersLastNote) GetCreatedAt() *time.Time {
	if l == nil {
		return nil
	}
	return l.CreatedAt
}

func (l *ListMembersLastNote) GetCreatedBy() *string {
	if l == nil {
		return nil
	}
	return l.CreatedBy
}

func (l *ListMembersLastNote) GetNote() *string {
	if l == nil {
		return nil
	}
	return l.Note
}

func (l *ListMembersLastNote) GetNoteID() *int {
	if l == nil {
		return nil
	}
	return l.NoteID
}

func (l *ListMembersLastNote) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListMembersLastNote) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetCreatedAt sets the CreatedAt field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembersLastNote) SetCreatedAt(createdAt *time.Time) {
	l.CreatedAt = createdAt
	l.require(listMembersLastNoteFieldCreatedAt)
}

// SetCreatedBy sets the CreatedBy field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembersLastNote) SetCreatedBy(createdBy *string) {
	l.CreatedBy = createdBy
	l.require(listMembersLastNoteFieldCreatedBy)
}

// SetNote sets the Note field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembersLastNote) SetNote(note *string) {
	l.Note = note
	l.require(listMembersLastNoteFieldNote)
}

// SetNoteID sets the NoteID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembersLastNote) SetNoteID(noteID *int) {
	l.NoteID = noteID
	l.require(listMembersLastNoteFieldNoteID)
}

func (l *ListMembersLastNote) UnmarshalJSON(data []byte) error {
	type embed ListMembersLastNote
	var unmarshaler = struct {
		embed
		CreatedAt *internal.DateTime `json:"created_at,omitempty"`
	}{
		embed: embed(*l),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*l = ListMembersLastNote(unmarshaler.embed)
	l.CreatedAt = unmarshaler.CreatedAt.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListMembersLastNote) MarshalJSON() ([]byte, error) {
	type embed ListMembersLastNote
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

func (l *ListMembersLastNote) String() string {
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
	listMembersLinksItemFieldHref         = big.NewInt(1 << 0)
	listMembersLinksItemFieldMethod       = big.NewInt(1 << 1)
	listMembersLinksItemFieldRel          = big.NewInt(1 << 2)
	listMembersLinksItemFieldSchema       = big.NewInt(1 << 3)
	listMembersLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type ListMembersLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *ListMembersLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (l *ListMembersLinksItem) GetHref() *string {
	if l == nil {
		return nil
	}
	return l.Href
}

func (l *ListMembersLinksItem) GetMethod() *ListMembersLinksItemMethod {
	if l == nil {
		return nil
	}
	return l.Method
}

func (l *ListMembersLinksItem) GetRel() *string {
	if l == nil {
		return nil
	}
	return l.Rel
}

func (l *ListMembersLinksItem) GetSchema() *string {
	if l == nil {
		return nil
	}
	return l.Schema
}

func (l *ListMembersLinksItem) GetTargetSchema() *string {
	if l == nil {
		return nil
	}
	return l.TargetSchema
}

func (l *ListMembersLinksItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListMembersLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembersLinksItem) SetHref(href *string) {
	l.Href = href
	l.require(listMembersLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembersLinksItem) SetMethod(method *ListMembersLinksItemMethod) {
	l.Method = method
	l.require(listMembersLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembersLinksItem) SetRel(rel *string) {
	l.Rel = rel
	l.require(listMembersLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembersLinksItem) SetSchema(schema *string) {
	l.Schema = schema
	l.require(listMembersLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembersLinksItem) SetTargetSchema(targetSchema *string) {
	l.TargetSchema = targetSchema
	l.require(listMembersLinksItemFieldTargetSchema)
}

func (l *ListMembersLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListMembersLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListMembersLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListMembersLinksItem) MarshalJSON() ([]byte, error) {
	type embed ListMembersLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListMembersLinksItem) String() string {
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
type ListMembersLinksItemMethod string

const (
	ListMembersLinksItemMethodGet     ListMembersLinksItemMethod = "GET"
	ListMembersLinksItemMethodPost    ListMembersLinksItemMethod = "POST"
	ListMembersLinksItemMethodPut     ListMembersLinksItemMethod = "PUT"
	ListMembersLinksItemMethodPatch   ListMembersLinksItemMethod = "PATCH"
	ListMembersLinksItemMethodDelete  ListMembersLinksItemMethod = "DELETE"
	ListMembersLinksItemMethodOptions ListMembersLinksItemMethod = "OPTIONS"
	ListMembersLinksItemMethodHead    ListMembersLinksItemMethod = "HEAD"
)

func NewListMembersLinksItemMethodFromString(s string) (ListMembersLinksItemMethod, error) {
	switch s {
	case "GET":
		return ListMembersLinksItemMethodGet, nil
	case "POST":
		return ListMembersLinksItemMethodPost, nil
	case "PUT":
		return ListMembersLinksItemMethodPut, nil
	case "PATCH":
		return ListMembersLinksItemMethodPatch, nil
	case "DELETE":
		return ListMembersLinksItemMethodDelete, nil
	case "OPTIONS":
		return ListMembersLinksItemMethodOptions, nil
	case "HEAD":
		return ListMembersLinksItemMethodHead, nil
	}
	var t ListMembersLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListMembersLinksItemMethod) Ptr() *ListMembersLinksItemMethod {
	return &l
}

var (
	listMembersLocationFieldCountryCode = big.NewInt(1 << 0)
	listMembersLocationFieldDstoff      = big.NewInt(1 << 1)
	listMembersLocationFieldGmtoff      = big.NewInt(1 << 2)
	listMembersLocationFieldLatitude    = big.NewInt(1 << 3)
	listMembersLocationFieldLongitude   = big.NewInt(1 << 4)
	listMembersLocationFieldRegion      = big.NewInt(1 << 5)
	listMembersLocationFieldTimezone    = big.NewInt(1 << 6)
)

// Subscriber location information.
type ListMembersLocation struct {
	// The unique code for the location country.
	CountryCode *string `json:"country_code,omitempty" url:"country_code,omitempty"`
	// The offset for timezones where daylight saving time is observed.
	Dstoff *int `json:"dstoff,omitempty" url:"dstoff,omitempty"`
	// The time difference in hours from GMT.
	Gmtoff *int `json:"gmtoff,omitempty" url:"gmtoff,omitempty"`
	// The location latitude.
	Latitude *float64 `json:"latitude,omitempty" url:"latitude,omitempty"`
	// The location longitude.
	Longitude *float64 `json:"longitude,omitempty" url:"longitude,omitempty"`
	// The region for the location.
	Region *string `json:"region,omitempty" url:"region,omitempty"`
	// The timezone for the location.
	Timezone *string `json:"timezone,omitempty" url:"timezone,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListMembersLocation) GetCountryCode() *string {
	if l == nil {
		return nil
	}
	return l.CountryCode
}

func (l *ListMembersLocation) GetDstoff() *int {
	if l == nil {
		return nil
	}
	return l.Dstoff
}

func (l *ListMembersLocation) GetGmtoff() *int {
	if l == nil {
		return nil
	}
	return l.Gmtoff
}

func (l *ListMembersLocation) GetLatitude() *float64 {
	if l == nil {
		return nil
	}
	return l.Latitude
}

func (l *ListMembersLocation) GetLongitude() *float64 {
	if l == nil {
		return nil
	}
	return l.Longitude
}

func (l *ListMembersLocation) GetRegion() *string {
	if l == nil {
		return nil
	}
	return l.Region
}

func (l *ListMembersLocation) GetTimezone() *string {
	if l == nil {
		return nil
	}
	return l.Timezone
}

func (l *ListMembersLocation) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListMembersLocation) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetCountryCode sets the CountryCode field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembersLocation) SetCountryCode(countryCode *string) {
	l.CountryCode = countryCode
	l.require(listMembersLocationFieldCountryCode)
}

// SetDstoff sets the Dstoff field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembersLocation) SetDstoff(dstoff *int) {
	l.Dstoff = dstoff
	l.require(listMembersLocationFieldDstoff)
}

// SetGmtoff sets the Gmtoff field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembersLocation) SetGmtoff(gmtoff *int) {
	l.Gmtoff = gmtoff
	l.require(listMembersLocationFieldGmtoff)
}

// SetLatitude sets the Latitude field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembersLocation) SetLatitude(latitude *float64) {
	l.Latitude = latitude
	l.require(listMembersLocationFieldLatitude)
}

// SetLongitude sets the Longitude field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembersLocation) SetLongitude(longitude *float64) {
	l.Longitude = longitude
	l.require(listMembersLocationFieldLongitude)
}

// SetRegion sets the Region field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembersLocation) SetRegion(region *string) {
	l.Region = region
	l.require(listMembersLocationFieldRegion)
}

// SetTimezone sets the Timezone field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembersLocation) SetTimezone(timezone *string) {
	l.Timezone = timezone
	l.require(listMembersLocationFieldTimezone)
}

func (l *ListMembersLocation) UnmarshalJSON(data []byte) error {
	type unmarshaler ListMembersLocation
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListMembersLocation(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListMembersLocation) MarshalJSON() ([]byte, error) {
	type embed ListMembersLocation
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListMembersLocation) String() string {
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
	listMembersMarketingPermissionsItemFieldEnabled               = big.NewInt(1 << 0)
	listMembersMarketingPermissionsItemFieldMarketingPermissionID = big.NewInt(1 << 1)
	listMembersMarketingPermissionsItemFieldText                  = big.NewInt(1 << 2)
)

// A single marketing permission a subscriber has either opted-in to or opted-out of.
type ListMembersMarketingPermissionsItem struct {
	// If the subscriber has opted-in to the marketing permission.
	Enabled *bool `json:"enabled,omitempty" url:"enabled,omitempty"`
	// The id for the marketing permission on the list
	MarketingPermissionID *string `json:"marketing_permission_id,omitempty" url:"marketing_permission_id,omitempty"`
	// The text of the marketing permission.
	Text *string `json:"text,omitempty" url:"text,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListMembersMarketingPermissionsItem) GetEnabled() *bool {
	if l == nil {
		return nil
	}
	return l.Enabled
}

func (l *ListMembersMarketingPermissionsItem) GetMarketingPermissionID() *string {
	if l == nil {
		return nil
	}
	return l.MarketingPermissionID
}

func (l *ListMembersMarketingPermissionsItem) GetText() *string {
	if l == nil {
		return nil
	}
	return l.Text
}

func (l *ListMembersMarketingPermissionsItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListMembersMarketingPermissionsItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetEnabled sets the Enabled field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembersMarketingPermissionsItem) SetEnabled(enabled *bool) {
	l.Enabled = enabled
	l.require(listMembersMarketingPermissionsItemFieldEnabled)
}

// SetMarketingPermissionID sets the MarketingPermissionID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembersMarketingPermissionsItem) SetMarketingPermissionID(marketingPermissionID *string) {
	l.MarketingPermissionID = marketingPermissionID
	l.require(listMembersMarketingPermissionsItemFieldMarketingPermissionID)
}

// SetText sets the Text field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembersMarketingPermissionsItem) SetText(text *string) {
	l.Text = text
	l.require(listMembersMarketingPermissionsItemFieldText)
}

func (l *ListMembersMarketingPermissionsItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListMembersMarketingPermissionsItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListMembersMarketingPermissionsItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListMembersMarketingPermissionsItem) MarshalJSON() ([]byte, error) {
	type embed ListMembersMarketingPermissionsItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListMembersMarketingPermissionsItem) String() string {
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

// This object's keys are merge tags (like FNAME). It's values are the values to be added to the merge field.
type ListMembersMergeFieldsValue struct {
	ListMembersMergeFieldsValueAddr1 *ListMembersMergeFieldsValueAddr1
	String                           string
	Double                           float64

	typ string
}

func (l *ListMembersMergeFieldsValue) GetListMembersMergeFieldsValueAddr1() *ListMembersMergeFieldsValueAddr1 {
	if l == nil {
		return nil
	}
	return l.ListMembersMergeFieldsValueAddr1
}

func (l *ListMembersMergeFieldsValue) GetString() string {
	if l == nil {
		return ""
	}
	return l.String
}

func (l *ListMembersMergeFieldsValue) GetDouble() float64 {
	if l == nil {
		return 0
	}
	return l.Double
}

func (l *ListMembersMergeFieldsValue) UnmarshalJSON(data []byte) error {
	if internal.MatchesObjectKeys(data, []string{"addr1", "addr2", "city", "state", "zip", "country"}, []string{"addr1", "city", "state", "zip"}) {
		valueListMembersMergeFieldsValueAddr1 := new(ListMembersMergeFieldsValueAddr1)
		if err := json.Unmarshal(data, &valueListMembersMergeFieldsValueAddr1); err == nil {
			l.typ = "ListMembersMergeFieldsValueAddr1"
			l.ListMembersMergeFieldsValueAddr1 = valueListMembersMergeFieldsValueAddr1
			return nil
		}
	}
	var valueString string
	if err := json.Unmarshal(data, &valueString); err == nil {
		l.typ = "String"
		l.String = valueString
		return nil
	}
	var valueDouble float64
	if err := json.Unmarshal(data, &valueDouble); err == nil {
		l.typ = "Double"
		l.Double = valueDouble
		return nil
	}
	if internal.HasObjectKeys(data, []string{"addr1", "city", "state", "zip"}) {
		valueListMembersMergeFieldsValueAddr1 := new(ListMembersMergeFieldsValueAddr1)
		if err := json.Unmarshal(data, &valueListMembersMergeFieldsValueAddr1); err == nil {
			l.typ = "ListMembersMergeFieldsValueAddr1"
			l.ListMembersMergeFieldsValueAddr1 = valueListMembersMergeFieldsValueAddr1
			return nil
		}
	}
	valueListMembersMergeFieldsValueAddr1 := new(ListMembersMergeFieldsValueAddr1)
	if err := json.Unmarshal(data, &valueListMembersMergeFieldsValueAddr1); err == nil {
		l.typ = "ListMembersMergeFieldsValueAddr1"
		l.ListMembersMergeFieldsValueAddr1 = valueListMembersMergeFieldsValueAddr1
		return nil
	}
	return fmt.Errorf("%s cannot be deserialized as a %T", data, l)
}

func (l ListMembersMergeFieldsValue) MarshalJSON() ([]byte, error) {
	if l.typ == "ListMembersMergeFieldsValueAddr1" || l.ListMembersMergeFieldsValueAddr1 != nil {
		return json.Marshal(l.ListMembersMergeFieldsValueAddr1)
	}
	if l.typ == "String" || l.String != "" {
		return json.Marshal(l.String)
	}
	if l.typ == "Double" || l.Double != 0 {
		return json.Marshal(l.Double)
	}
	return nil, fmt.Errorf("type %T does not include a non-empty union type", l)
}

type ListMembersMergeFieldsValueVisitor interface {
	VisitListMembersMergeFieldsValueAddr1(*ListMembersMergeFieldsValueAddr1) error
	VisitString(string) error
	VisitDouble(float64) error
}

func (l *ListMembersMergeFieldsValue) Accept(visitor ListMembersMergeFieldsValueVisitor) error {
	if l.typ == "ListMembersMergeFieldsValueAddr1" || l.ListMembersMergeFieldsValueAddr1 != nil {
		return visitor.VisitListMembersMergeFieldsValueAddr1(l.ListMembersMergeFieldsValueAddr1)
	}
	if l.typ == "String" || l.String != "" {
		return visitor.VisitString(l.String)
	}
	if l.typ == "Double" || l.Double != 0 {
		return visitor.VisitDouble(l.Double)
	}
	return fmt.Errorf("type %T does not include a non-empty union type", l)
}

var (
	listMembersMergeFieldsValueAddr1FieldAddr1   = big.NewInt(1 << 0)
	listMembersMergeFieldsValueAddr1FieldAddr2   = big.NewInt(1 << 1)
	listMembersMergeFieldsValueAddr1FieldCity    = big.NewInt(1 << 2)
	listMembersMergeFieldsValueAddr1FieldState   = big.NewInt(1 << 3)
	listMembersMergeFieldsValueAddr1FieldZip     = big.NewInt(1 << 4)
	listMembersMergeFieldsValueAddr1FieldCountry = big.NewInt(1 << 5)
)

type ListMembersMergeFieldsValueAddr1 struct {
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

func (l *ListMembersMergeFieldsValueAddr1) GetAddr1() string {
	if l == nil {
		return ""
	}
	return l.Addr1
}

func (l *ListMembersMergeFieldsValueAddr1) GetAddr2() *string {
	if l == nil {
		return nil
	}
	return l.Addr2
}

func (l *ListMembersMergeFieldsValueAddr1) GetCity() string {
	if l == nil {
		return ""
	}
	return l.City
}

func (l *ListMembersMergeFieldsValueAddr1) GetState() string {
	if l == nil {
		return ""
	}
	return l.State
}

func (l *ListMembersMergeFieldsValueAddr1) GetZip() string {
	if l == nil {
		return ""
	}
	return l.Zip
}

func (l *ListMembersMergeFieldsValueAddr1) GetCountry() *string {
	if l == nil {
		return nil
	}
	return l.Country
}

func (l *ListMembersMergeFieldsValueAddr1) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListMembersMergeFieldsValueAddr1) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetAddr1 sets the Addr1 field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembersMergeFieldsValueAddr1) SetAddr1(addr1 string) {
	l.Addr1 = addr1
	l.require(listMembersMergeFieldsValueAddr1FieldAddr1)
}

// SetAddr2 sets the Addr2 field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembersMergeFieldsValueAddr1) SetAddr2(addr2 *string) {
	l.Addr2 = addr2
	l.require(listMembersMergeFieldsValueAddr1FieldAddr2)
}

// SetCity sets the City field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembersMergeFieldsValueAddr1) SetCity(city string) {
	l.City = city
	l.require(listMembersMergeFieldsValueAddr1FieldCity)
}

// SetState sets the State field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembersMergeFieldsValueAddr1) SetState(state string) {
	l.State = state
	l.require(listMembersMergeFieldsValueAddr1FieldState)
}

// SetZip sets the Zip field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembersMergeFieldsValueAddr1) SetZip(zip string) {
	l.Zip = zip
	l.require(listMembersMergeFieldsValueAddr1FieldZip)
}

// SetCountry sets the Country field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembersMergeFieldsValueAddr1) SetCountry(country *string) {
	l.Country = country
	l.require(listMembersMergeFieldsValueAddr1FieldCountry)
}

func (l *ListMembersMergeFieldsValueAddr1) UnmarshalJSON(data []byte) error {
	type unmarshaler ListMembersMergeFieldsValueAddr1
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListMembersMergeFieldsValueAddr1(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListMembersMergeFieldsValueAddr1) MarshalJSON() ([]byte, error) {
	type embed ListMembersMergeFieldsValueAddr1
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListMembersMergeFieldsValueAddr1) String() string {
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

// The status of an SMS subscription.
type ListMembersSmsSubscriptionStatus string

const (
	ListMembersSmsSubscriptionStatusSubscribed    ListMembersSmsSubscriptionStatus = "subscribed"
	ListMembersSmsSubscriptionStatusUnsubscribed  ListMembersSmsSubscriptionStatus = "unsubscribed"
	ListMembersSmsSubscriptionStatusNonsubscribed ListMembersSmsSubscriptionStatus = "nonsubscribed"
	ListMembersSmsSubscriptionStatusPending       ListMembersSmsSubscriptionStatus = "pending"
)

func NewListMembersSmsSubscriptionStatusFromString(s string) (ListMembersSmsSubscriptionStatus, error) {
	switch s {
	case "subscribed":
		return ListMembersSmsSubscriptionStatusSubscribed, nil
	case "unsubscribed":
		return ListMembersSmsSubscriptionStatusUnsubscribed, nil
	case "nonsubscribed":
		return ListMembersSmsSubscriptionStatusNonsubscribed, nil
	case "pending":
		return ListMembersSmsSubscriptionStatusPending, nil
	}
	var t ListMembersSmsSubscriptionStatus
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListMembersSmsSubscriptionStatus) Ptr() *ListMembersSmsSubscriptionStatus {
	return &l
}

var (
	listMembersStatsFieldAvgClickRate  = big.NewInt(1 << 0)
	listMembersStatsFieldAvgOpenRate   = big.NewInt(1 << 1)
	listMembersStatsFieldEcommerceData = big.NewInt(1 << 2)
)

// Open and click rates for this subscriber.
type ListMembersStats struct {
	// A subscriber's average clickthrough rate.
	AvgClickRate *float64 `json:"avg_click_rate,omitempty" url:"avg_click_rate,omitempty"`
	// A subscriber's average open rate.
	AvgOpenRate *float64 `json:"avg_open_rate,omitempty" url:"avg_open_rate,omitempty"`
	// Ecommerce stats for the list member if the list is attached to a store.
	EcommerceData *ListMembersStatsEcommerceData `json:"ecommerce_data,omitempty" url:"ecommerce_data,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListMembersStats) GetAvgClickRate() *float64 {
	if l == nil {
		return nil
	}
	return l.AvgClickRate
}

func (l *ListMembersStats) GetAvgOpenRate() *float64 {
	if l == nil {
		return nil
	}
	return l.AvgOpenRate
}

func (l *ListMembersStats) GetEcommerceData() *ListMembersStatsEcommerceData {
	if l == nil {
		return nil
	}
	return l.EcommerceData
}

func (l *ListMembersStats) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListMembersStats) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetAvgClickRate sets the AvgClickRate field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembersStats) SetAvgClickRate(avgClickRate *float64) {
	l.AvgClickRate = avgClickRate
	l.require(listMembersStatsFieldAvgClickRate)
}

// SetAvgOpenRate sets the AvgOpenRate field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembersStats) SetAvgOpenRate(avgOpenRate *float64) {
	l.AvgOpenRate = avgOpenRate
	l.require(listMembersStatsFieldAvgOpenRate)
}

// SetEcommerceData sets the EcommerceData field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembersStats) SetEcommerceData(ecommerceData *ListMembersStatsEcommerceData) {
	l.EcommerceData = ecommerceData
	l.require(listMembersStatsFieldEcommerceData)
}

func (l *ListMembersStats) UnmarshalJSON(data []byte) error {
	type unmarshaler ListMembersStats
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListMembersStats(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListMembersStats) MarshalJSON() ([]byte, error) {
	type embed ListMembersStats
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListMembersStats) String() string {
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
	listMembersStatsEcommerceDataFieldCurrencyCode   = big.NewInt(1 << 0)
	listMembersStatsEcommerceDataFieldNumberOfOrders = big.NewInt(1 << 1)
	listMembersStatsEcommerceDataFieldTotalRevenue   = big.NewInt(1 << 2)
)

// Ecommerce stats for the list member if the list is attached to a store.
type ListMembersStatsEcommerceData struct {
	// The three-letter ISO 4217 code for the currency that the store accepts.
	CurrencyCode *string `json:"currency_code,omitempty" url:"currency_code,omitempty"`
	// The total number of orders placed by the list member.
	NumberOfOrders *float64 `json:"number_of_orders,omitempty" url:"number_of_orders,omitempty"`
	// The total revenue the list member has brought in.
	TotalRevenue *float64 `json:"total_revenue,omitempty" url:"total_revenue,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListMembersStatsEcommerceData) GetCurrencyCode() *string {
	if l == nil {
		return nil
	}
	return l.CurrencyCode
}

func (l *ListMembersStatsEcommerceData) GetNumberOfOrders() *float64 {
	if l == nil {
		return nil
	}
	return l.NumberOfOrders
}

func (l *ListMembersStatsEcommerceData) GetTotalRevenue() *float64 {
	if l == nil {
		return nil
	}
	return l.TotalRevenue
}

func (l *ListMembersStatsEcommerceData) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListMembersStatsEcommerceData) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetCurrencyCode sets the CurrencyCode field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembersStatsEcommerceData) SetCurrencyCode(currencyCode *string) {
	l.CurrencyCode = currencyCode
	l.require(listMembersStatsEcommerceDataFieldCurrencyCode)
}

// SetNumberOfOrders sets the NumberOfOrders field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembersStatsEcommerceData) SetNumberOfOrders(numberOfOrders *float64) {
	l.NumberOfOrders = numberOfOrders
	l.require(listMembersStatsEcommerceDataFieldNumberOfOrders)
}

// SetTotalRevenue sets the TotalRevenue field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembersStatsEcommerceData) SetTotalRevenue(totalRevenue *float64) {
	l.TotalRevenue = totalRevenue
	l.require(listMembersStatsEcommerceDataFieldTotalRevenue)
}

func (l *ListMembersStatsEcommerceData) UnmarshalJSON(data []byte) error {
	type unmarshaler ListMembersStatsEcommerceData
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListMembersStatsEcommerceData(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListMembersStatsEcommerceData) MarshalJSON() ([]byte, error) {
	type embed ListMembersStatsEcommerceData
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListMembersStatsEcommerceData) String() string {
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

// Subscriber's current status.
type ListMembersStatus string

const (
	ListMembersStatusSubscribed    ListMembersStatus = "subscribed"
	ListMembersStatusUnsubscribed  ListMembersStatus = "unsubscribed"
	ListMembersStatusCleaned       ListMembersStatus = "cleaned"
	ListMembersStatusPending       ListMembersStatus = "pending"
	ListMembersStatusTransactional ListMembersStatus = "transactional"
	ListMembersStatusArchived      ListMembersStatus = "archived"
)

func NewListMembersStatusFromString(s string) (ListMembersStatus, error) {
	switch s {
	case "subscribed":
		return ListMembersStatusSubscribed, nil
	case "unsubscribed":
		return ListMembersStatusUnsubscribed, nil
	case "cleaned":
		return ListMembersStatusCleaned, nil
	case "pending":
		return ListMembersStatusPending, nil
	case "transactional":
		return ListMembersStatusTransactional, nil
	case "archived":
		return ListMembersStatusArchived, nil
	}
	var t ListMembersStatus
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListMembersStatus) Ptr() *ListMembersStatus {
	return &l
}

var (
	listMembersTagsItemFieldID   = big.NewInt(1 << 0)
	listMembersTagsItemFieldName = big.NewInt(1 << 1)
)

type ListMembersTagsItem struct {
	// The tag id.
	ID *int `json:"id,omitempty" url:"id,omitempty"`
	// The name of the tag
	Name *string `json:"name,omitempty" url:"name,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListMembersTagsItem) GetID() *int {
	if l == nil {
		return nil
	}
	return l.ID
}

func (l *ListMembersTagsItem) GetName() *string {
	if l == nil {
		return nil
	}
	return l.Name
}

func (l *ListMembersTagsItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListMembersTagsItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembersTagsItem) SetID(id *int) {
	l.ID = id
	l.require(listMembersTagsItemFieldID)
}

// SetName sets the Name field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMembersTagsItem) SetName(name *string) {
	l.Name = name
	l.require(listMembersTagsItemFieldName)
}

func (l *ListMembersTagsItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListMembersTagsItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListMembersTagsItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListMembersTagsItem) MarshalJSON() ([]byte, error) {
	type embed ListMembersTagsItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListMembersTagsItem) String() string {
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

// Segment match conditions. There are multiple possible types, see the [condition types documentation](https://mailchimp.com/developer/marketing/docs/alternative-schemas/#segment-condition-schemas).
type SegmentType = []*SegmentTypeItem

type SegmentTypeItem struct {
	ConditionType string
	// Segment by interaction with a specific campaign.
	Aim *SegmentTypeItemAim
	// Segment by interaction with an Automation workflow.
	Automation *SegmentTypeItemAutomation
	// Segment by poll activity.
	CampaignPoll *SegmentTypeItemCampaignPoll
	// Segment by interaction with a campaign via Conversations.
	Conversation *SegmentTypeItemConversation
	// Segment by a specific date field.
	Date *SegmentTypeItemDate
	// Segment by use of a particular email client.
	EmailClient *SegmentTypeItemEmailClient
	// Segment by language.
	Language *SegmentTypeItemLanguage
	// Segment by member rating.
	MemberRating *SegmentTypeItemMemberRating
	// Segment by signup source.
	SignupSource *SegmentTypeItemSignupSource
	// Segment by interaction with a SurveyMonkey survey.
	SurveyMonkey *SegmentTypeItemSurveyMonkey
	// Segment by VIP status.
	Vip *SegmentTypeItemVip
	// Segment by an interest group merge field.
	Interests *SegmentTypeItemInterests
	// Segment by purchases in specific items or categories.
	EcommCategory *SegmentTypeItemEcommCategory
	// Segment by average spent total, number of orders, total number of products purchased, or average number of products per order.
	EcommNumber *SegmentTypeItemEcommNumber
	// Segment by whether someone has purchased anything.
	EcommPurchased *SegmentTypeItemEcommPurchased
	// Segment by amount spent on a single order or across all orders.
	EcommSpent *SegmentTypeItemEcommSpent
	// Segment by purchases from a specific store.
	EcommStore *SegmentTypeItemEcommStore
	// Segment by Goal activity.
	GoalActivity *SegmentTypeItemGoalActivity
	// Segment by most recent interaction with a website.
	GoalTimestamp *SegmentTypeItemGoalTimestamp
	// Segment by similar subscribers.
	FuzzySegment *SegmentTypeItemFuzzySegment
	// Segment by a given static segment.
	StaticSegment *SegmentTypeItemStaticSegment
	// Segment by a specific country or US state.
	IPGeoCountryState *SegmentTypeItemIPGeoCountryState
	// Segment by a specific geographic region.
	IPGeoIn *SegmentTypeItemIPGeoIn
	// Segment by a specific US ZIP code.
	IPGeoInZip *SegmentTypeItemIPGeoInZip
	// Segment members whose location information is unknown.
	IPGeoUnknown *SegmentTypeItemIPGeoUnknown
	// Segment by a specific US ZIP code.
	IPGeoZip *SegmentTypeItemIPGeoZip
	// Segment by age ranges in Social Profiles data.
	SocialAge *SegmentTypeItemSocialAge
	// Segment by listed gender in Social Profiles data.
	SocialGender *SegmentTypeItemSocialGender
	// Segment by influence rating in Social Profiles data.
	SocialInfluence *SegmentTypeItemSocialInfluence
	// Segment by social network in Social Profiles data.
	SocialNetworkMember *SegmentTypeItemSocialNetworkMember
	// Segment by social network in Social Profiles data.
	SocialNetworkFollow *SegmentTypeItemSocialNetworkFollow
	// Segment by an address-type merge field.
	AddressMerge *SegmentTypeItemAddressMerge
	// Segment by an address-type merge field within a given distance.
	ZipMerge *SegmentTypeItemZipMerge
	// Segment by a contact's birthday.
	BirthdayMerge *SegmentTypeItemBirthdayMerge
	// Segment by a given date merge field.
	DateMerge *SegmentTypeItemDateMerge
	// An individual segment condition
	SelectMerge *SegmentTypeItemSelectMerge
	// Segment by a given text or number merge field.
	TextMerge *SegmentTypeItemTextMerge
	// Segment by email address.
	EmailAddress *SegmentTypeItemEmailAddress
	// Segment by predicted gender.
	PredictedGender *SegmentTypeItemPredictedGender
	// Segment by predicted age.
	PredictedAge *SegmentTypeItemPredictedAge
	// Segment by when people subscribed.
	NewSubscribers *SegmentTypeItemNewSubscribers

	rawJSON json.RawMessage
}

func (s *SegmentTypeItem) GetConditionType() string {
	if s == nil {
		return ""
	}
	return s.ConditionType
}

func (s *SegmentTypeItem) GetAim() *SegmentTypeItemAim {
	if s == nil {
		return nil
	}
	return s.Aim
}

func (s *SegmentTypeItem) GetAutomation() *SegmentTypeItemAutomation {
	if s == nil {
		return nil
	}
	return s.Automation
}

func (s *SegmentTypeItem) GetCampaignPoll() *SegmentTypeItemCampaignPoll {
	if s == nil {
		return nil
	}
	return s.CampaignPoll
}

func (s *SegmentTypeItem) GetConversation() *SegmentTypeItemConversation {
	if s == nil {
		return nil
	}
	return s.Conversation
}

func (s *SegmentTypeItem) GetDate() *SegmentTypeItemDate {
	if s == nil {
		return nil
	}
	return s.Date
}

func (s *SegmentTypeItem) GetEmailClient() *SegmentTypeItemEmailClient {
	if s == nil {
		return nil
	}
	return s.EmailClient
}

func (s *SegmentTypeItem) GetLanguage() *SegmentTypeItemLanguage {
	if s == nil {
		return nil
	}
	return s.Language
}

func (s *SegmentTypeItem) GetMemberRating() *SegmentTypeItemMemberRating {
	if s == nil {
		return nil
	}
	return s.MemberRating
}

func (s *SegmentTypeItem) GetSignupSource() *SegmentTypeItemSignupSource {
	if s == nil {
		return nil
	}
	return s.SignupSource
}

func (s *SegmentTypeItem) GetSurveyMonkey() *SegmentTypeItemSurveyMonkey {
	if s == nil {
		return nil
	}
	return s.SurveyMonkey
}

func (s *SegmentTypeItem) GetVip() *SegmentTypeItemVip {
	if s == nil {
		return nil
	}
	return s.Vip
}

func (s *SegmentTypeItem) GetInterests() *SegmentTypeItemInterests {
	if s == nil {
		return nil
	}
	return s.Interests
}

func (s *SegmentTypeItem) GetEcommCategory() *SegmentTypeItemEcommCategory {
	if s == nil {
		return nil
	}
	return s.EcommCategory
}

func (s *SegmentTypeItem) GetEcommNumber() *SegmentTypeItemEcommNumber {
	if s == nil {
		return nil
	}
	return s.EcommNumber
}

func (s *SegmentTypeItem) GetEcommPurchased() *SegmentTypeItemEcommPurchased {
	if s == nil {
		return nil
	}
	return s.EcommPurchased
}

func (s *SegmentTypeItem) GetEcommSpent() *SegmentTypeItemEcommSpent {
	if s == nil {
		return nil
	}
	return s.EcommSpent
}

func (s *SegmentTypeItem) GetEcommStore() *SegmentTypeItemEcommStore {
	if s == nil {
		return nil
	}
	return s.EcommStore
}

func (s *SegmentTypeItem) GetGoalActivity() *SegmentTypeItemGoalActivity {
	if s == nil {
		return nil
	}
	return s.GoalActivity
}

func (s *SegmentTypeItem) GetGoalTimestamp() *SegmentTypeItemGoalTimestamp {
	if s == nil {
		return nil
	}
	return s.GoalTimestamp
}

func (s *SegmentTypeItem) GetFuzzySegment() *SegmentTypeItemFuzzySegment {
	if s == nil {
		return nil
	}
	return s.FuzzySegment
}

func (s *SegmentTypeItem) GetStaticSegment() *SegmentTypeItemStaticSegment {
	if s == nil {
		return nil
	}
	return s.StaticSegment
}

func (s *SegmentTypeItem) GetIPGeoCountryState() *SegmentTypeItemIPGeoCountryState {
	if s == nil {
		return nil
	}
	return s.IPGeoCountryState
}

func (s *SegmentTypeItem) GetIPGeoIn() *SegmentTypeItemIPGeoIn {
	if s == nil {
		return nil
	}
	return s.IPGeoIn
}

func (s *SegmentTypeItem) GetIPGeoInZip() *SegmentTypeItemIPGeoInZip {
	if s == nil {
		return nil
	}
	return s.IPGeoInZip
}

func (s *SegmentTypeItem) GetIPGeoUnknown() *SegmentTypeItemIPGeoUnknown {
	if s == nil {
		return nil
	}
	return s.IPGeoUnknown
}

func (s *SegmentTypeItem) GetIPGeoZip() *SegmentTypeItemIPGeoZip {
	if s == nil {
		return nil
	}
	return s.IPGeoZip
}

func (s *SegmentTypeItem) GetSocialAge() *SegmentTypeItemSocialAge {
	if s == nil {
		return nil
	}
	return s.SocialAge
}

func (s *SegmentTypeItem) GetSocialGender() *SegmentTypeItemSocialGender {
	if s == nil {
		return nil
	}
	return s.SocialGender
}

func (s *SegmentTypeItem) GetSocialInfluence() *SegmentTypeItemSocialInfluence {
	if s == nil {
		return nil
	}
	return s.SocialInfluence
}

func (s *SegmentTypeItem) GetSocialNetworkMember() *SegmentTypeItemSocialNetworkMember {
	if s == nil {
		return nil
	}
	return s.SocialNetworkMember
}

func (s *SegmentTypeItem) GetSocialNetworkFollow() *SegmentTypeItemSocialNetworkFollow {
	if s == nil {
		return nil
	}
	return s.SocialNetworkFollow
}

func (s *SegmentTypeItem) GetAddressMerge() *SegmentTypeItemAddressMerge {
	if s == nil {
		return nil
	}
	return s.AddressMerge
}

func (s *SegmentTypeItem) GetZipMerge() *SegmentTypeItemZipMerge {
	if s == nil {
		return nil
	}
	return s.ZipMerge
}

func (s *SegmentTypeItem) GetBirthdayMerge() *SegmentTypeItemBirthdayMerge {
	if s == nil {
		return nil
	}
	return s.BirthdayMerge
}

func (s *SegmentTypeItem) GetDateMerge() *SegmentTypeItemDateMerge {
	if s == nil {
		return nil
	}
	return s.DateMerge
}

func (s *SegmentTypeItem) GetSelectMerge() *SegmentTypeItemSelectMerge {
	if s == nil {
		return nil
	}
	return s.SelectMerge
}

func (s *SegmentTypeItem) GetTextMerge() *SegmentTypeItemTextMerge {
	if s == nil {
		return nil
	}
	return s.TextMerge
}

func (s *SegmentTypeItem) GetEmailAddress() *SegmentTypeItemEmailAddress {
	if s == nil {
		return nil
	}
	return s.EmailAddress
}

func (s *SegmentTypeItem) GetPredictedGender() *SegmentTypeItemPredictedGender {
	if s == nil {
		return nil
	}
	return s.PredictedGender
}

func (s *SegmentTypeItem) GetPredictedAge() *SegmentTypeItemPredictedAge {
	if s == nil {
		return nil
	}
	return s.PredictedAge
}

func (s *SegmentTypeItem) GetNewSubscribers() *SegmentTypeItemNewSubscribers {
	if s == nil {
		return nil
	}
	return s.NewSubscribers
}

func (s *SegmentTypeItem) UnmarshalJSON(data []byte) error {
	var unmarshaler struct {
		ConditionType string `json:"condition_type"`
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	s.ConditionType = unmarshaler.ConditionType
	if unmarshaler.ConditionType == "" {
		return fmt.Errorf("%T did not include discriminant condition_type", s)
	}
	switch unmarshaler.ConditionType {
	case "Aim":
		value := new(SegmentTypeItemAim)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		s.Aim = value
	case "Automation":
		value := new(SegmentTypeItemAutomation)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		s.Automation = value
	case "CampaignPoll":
		value := new(SegmentTypeItemCampaignPoll)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		s.CampaignPoll = value
	case "Conversation":
		value := new(SegmentTypeItemConversation)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		s.Conversation = value
	case "Date":
		value := new(SegmentTypeItemDate)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		s.Date = value
	case "EmailClient":
		value := new(SegmentTypeItemEmailClient)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		s.EmailClient = value
	case "Language":
		value := new(SegmentTypeItemLanguage)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		s.Language = value
	case "MemberRating":
		value := new(SegmentTypeItemMemberRating)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		s.MemberRating = value
	case "SignupSource":
		value := new(SegmentTypeItemSignupSource)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		s.SignupSource = value
	case "SurveyMonkey":
		value := new(SegmentTypeItemSurveyMonkey)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		s.SurveyMonkey = value
	case "VIP":
		value := new(SegmentTypeItemVip)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		s.Vip = value
	case "Interests":
		value := new(SegmentTypeItemInterests)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		s.Interests = value
	case "EcommCategory":
		value := new(SegmentTypeItemEcommCategory)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		s.EcommCategory = value
	case "EcommNumber":
		value := new(SegmentTypeItemEcommNumber)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		s.EcommNumber = value
	case "EcommPurchased":
		value := new(SegmentTypeItemEcommPurchased)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		s.EcommPurchased = value
	case "EcommSpent":
		value := new(SegmentTypeItemEcommSpent)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		s.EcommSpent = value
	case "EcommStore":
		value := new(SegmentTypeItemEcommStore)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		s.EcommStore = value
	case "GoalActivity":
		value := new(SegmentTypeItemGoalActivity)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		s.GoalActivity = value
	case "GoalTimestamp":
		value := new(SegmentTypeItemGoalTimestamp)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		s.GoalTimestamp = value
	case "FuzzySegment":
		value := new(SegmentTypeItemFuzzySegment)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		s.FuzzySegment = value
	case "StaticSegment":
		value := new(SegmentTypeItemStaticSegment)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		s.StaticSegment = value
	case "IPGeoCountryState":
		value := new(SegmentTypeItemIPGeoCountryState)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		s.IPGeoCountryState = value
	case "IPGeoIn":
		value := new(SegmentTypeItemIPGeoIn)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		s.IPGeoIn = value
	case "IPGeoInZip":
		value := new(SegmentTypeItemIPGeoInZip)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		s.IPGeoInZip = value
	case "IPGeoUnknown":
		value := new(SegmentTypeItemIPGeoUnknown)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		s.IPGeoUnknown = value
	case "IPGeoZip":
		value := new(SegmentTypeItemIPGeoZip)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		s.IPGeoZip = value
	case "SocialAge":
		value := new(SegmentTypeItemSocialAge)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		s.SocialAge = value
	case "SocialGender":
		value := new(SegmentTypeItemSocialGender)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		s.SocialGender = value
	case "SocialInfluence":
		value := new(SegmentTypeItemSocialInfluence)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		s.SocialInfluence = value
	case "SocialNetworkMember":
		value := new(SegmentTypeItemSocialNetworkMember)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		s.SocialNetworkMember = value
	case "SocialNetworkFollow":
		value := new(SegmentTypeItemSocialNetworkFollow)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		s.SocialNetworkFollow = value
	case "AddressMerge":
		value := new(SegmentTypeItemAddressMerge)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		s.AddressMerge = value
	case "ZipMerge":
		value := new(SegmentTypeItemZipMerge)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		s.ZipMerge = value
	case "BirthdayMerge":
		value := new(SegmentTypeItemBirthdayMerge)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		s.BirthdayMerge = value
	case "DateMerge":
		value := new(SegmentTypeItemDateMerge)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		s.DateMerge = value
	case "SelectMerge":
		value := new(SegmentTypeItemSelectMerge)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		s.SelectMerge = value
	case "TextMerge":
		value := new(SegmentTypeItemTextMerge)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		s.TextMerge = value
	case "EmailAddress":
		value := new(SegmentTypeItemEmailAddress)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		s.EmailAddress = value
	case "PredictedGender":
		value := new(SegmentTypeItemPredictedGender)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		s.PredictedGender = value
	case "PredictedAge":
		value := new(SegmentTypeItemPredictedAge)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		s.PredictedAge = value
	case "NewSubscribers":
		value := new(SegmentTypeItemNewSubscribers)
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		s.NewSubscribers = value
	}
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s SegmentTypeItem) MarshalJSON() ([]byte, error) {
	if err := s.validate(); err != nil {
		return nil, err
	}
	if s.Aim != nil {
		return internal.MarshalJSONWithExtraProperty(s.Aim, "condition_type", "Aim")
	}
	if s.Automation != nil {
		return internal.MarshalJSONWithExtraProperty(s.Automation, "condition_type", "Automation")
	}
	if s.CampaignPoll != nil {
		return internal.MarshalJSONWithExtraProperty(s.CampaignPoll, "condition_type", "CampaignPoll")
	}
	if s.Conversation != nil {
		return internal.MarshalJSONWithExtraProperty(s.Conversation, "condition_type", "Conversation")
	}
	if s.Date != nil {
		return internal.MarshalJSONWithExtraProperty(s.Date, "condition_type", "Date")
	}
	if s.EmailClient != nil {
		return internal.MarshalJSONWithExtraProperty(s.EmailClient, "condition_type", "EmailClient")
	}
	if s.Language != nil {
		return internal.MarshalJSONWithExtraProperty(s.Language, "condition_type", "Language")
	}
	if s.MemberRating != nil {
		return internal.MarshalJSONWithExtraProperty(s.MemberRating, "condition_type", "MemberRating")
	}
	if s.SignupSource != nil {
		return internal.MarshalJSONWithExtraProperty(s.SignupSource, "condition_type", "SignupSource")
	}
	if s.SurveyMonkey != nil {
		return internal.MarshalJSONWithExtraProperty(s.SurveyMonkey, "condition_type", "SurveyMonkey")
	}
	if s.Vip != nil {
		return internal.MarshalJSONWithExtraProperty(s.Vip, "condition_type", "VIP")
	}
	if s.Interests != nil {
		return internal.MarshalJSONWithExtraProperty(s.Interests, "condition_type", "Interests")
	}
	if s.EcommCategory != nil {
		return internal.MarshalJSONWithExtraProperty(s.EcommCategory, "condition_type", "EcommCategory")
	}
	if s.EcommNumber != nil {
		return internal.MarshalJSONWithExtraProperty(s.EcommNumber, "condition_type", "EcommNumber")
	}
	if s.EcommPurchased != nil {
		return internal.MarshalJSONWithExtraProperty(s.EcommPurchased, "condition_type", "EcommPurchased")
	}
	if s.EcommSpent != nil {
		return internal.MarshalJSONWithExtraProperty(s.EcommSpent, "condition_type", "EcommSpent")
	}
	if s.EcommStore != nil {
		return internal.MarshalJSONWithExtraProperty(s.EcommStore, "condition_type", "EcommStore")
	}
	if s.GoalActivity != nil {
		return internal.MarshalJSONWithExtraProperty(s.GoalActivity, "condition_type", "GoalActivity")
	}
	if s.GoalTimestamp != nil {
		return internal.MarshalJSONWithExtraProperty(s.GoalTimestamp, "condition_type", "GoalTimestamp")
	}
	if s.FuzzySegment != nil {
		return internal.MarshalJSONWithExtraProperty(s.FuzzySegment, "condition_type", "FuzzySegment")
	}
	if s.StaticSegment != nil {
		return internal.MarshalJSONWithExtraProperty(s.StaticSegment, "condition_type", "StaticSegment")
	}
	if s.IPGeoCountryState != nil {
		return internal.MarshalJSONWithExtraProperty(s.IPGeoCountryState, "condition_type", "IPGeoCountryState")
	}
	if s.IPGeoIn != nil {
		return internal.MarshalJSONWithExtraProperty(s.IPGeoIn, "condition_type", "IPGeoIn")
	}
	if s.IPGeoInZip != nil {
		return internal.MarshalJSONWithExtraProperty(s.IPGeoInZip, "condition_type", "IPGeoInZip")
	}
	if s.IPGeoUnknown != nil {
		return internal.MarshalJSONWithExtraProperty(s.IPGeoUnknown, "condition_type", "IPGeoUnknown")
	}
	if s.IPGeoZip != nil {
		return internal.MarshalJSONWithExtraProperty(s.IPGeoZip, "condition_type", "IPGeoZip")
	}
	if s.SocialAge != nil {
		return internal.MarshalJSONWithExtraProperty(s.SocialAge, "condition_type", "SocialAge")
	}
	if s.SocialGender != nil {
		return internal.MarshalJSONWithExtraProperty(s.SocialGender, "condition_type", "SocialGender")
	}
	if s.SocialInfluence != nil {
		return internal.MarshalJSONWithExtraProperty(s.SocialInfluence, "condition_type", "SocialInfluence")
	}
	if s.SocialNetworkMember != nil {
		return internal.MarshalJSONWithExtraProperty(s.SocialNetworkMember, "condition_type", "SocialNetworkMember")
	}
	if s.SocialNetworkFollow != nil {
		return internal.MarshalJSONWithExtraProperty(s.SocialNetworkFollow, "condition_type", "SocialNetworkFollow")
	}
	if s.AddressMerge != nil {
		return internal.MarshalJSONWithExtraProperty(s.AddressMerge, "condition_type", "AddressMerge")
	}
	if s.ZipMerge != nil {
		return internal.MarshalJSONWithExtraProperty(s.ZipMerge, "condition_type", "ZipMerge")
	}
	if s.BirthdayMerge != nil {
		return internal.MarshalJSONWithExtraProperty(s.BirthdayMerge, "condition_type", "BirthdayMerge")
	}
	if s.DateMerge != nil {
		return internal.MarshalJSONWithExtraProperty(s.DateMerge, "condition_type", "DateMerge")
	}
	if s.SelectMerge != nil {
		return internal.MarshalJSONWithExtraProperty(s.SelectMerge, "condition_type", "SelectMerge")
	}
	if s.TextMerge != nil {
		return internal.MarshalJSONWithExtraProperty(s.TextMerge, "condition_type", "TextMerge")
	}
	if s.EmailAddress != nil {
		return internal.MarshalJSONWithExtraProperty(s.EmailAddress, "condition_type", "EmailAddress")
	}
	if s.PredictedGender != nil {
		return internal.MarshalJSONWithExtraProperty(s.PredictedGender, "condition_type", "PredictedGender")
	}
	if s.PredictedAge != nil {
		return internal.MarshalJSONWithExtraProperty(s.PredictedAge, "condition_type", "PredictedAge")
	}
	if s.NewSubscribers != nil {
		return internal.MarshalJSONWithExtraProperty(s.NewSubscribers, "condition_type", "NewSubscribers")
	}
	if len(s.rawJSON) > 0 {
		return s.rawJSON, nil
	}
	return nil, fmt.Errorf("type %T does not define a non-empty union type", s)
}

type SegmentTypeItemVisitor interface {
	VisitAim(*SegmentTypeItemAim) error
	VisitAutomation(*SegmentTypeItemAutomation) error
	VisitCampaignPoll(*SegmentTypeItemCampaignPoll) error
	VisitConversation(*SegmentTypeItemConversation) error
	VisitDate(*SegmentTypeItemDate) error
	VisitEmailClient(*SegmentTypeItemEmailClient) error
	VisitLanguage(*SegmentTypeItemLanguage) error
	VisitMemberRating(*SegmentTypeItemMemberRating) error
	VisitSignupSource(*SegmentTypeItemSignupSource) error
	VisitSurveyMonkey(*SegmentTypeItemSurveyMonkey) error
	VisitVip(*SegmentTypeItemVip) error
	VisitInterests(*SegmentTypeItemInterests) error
	VisitEcommCategory(*SegmentTypeItemEcommCategory) error
	VisitEcommNumber(*SegmentTypeItemEcommNumber) error
	VisitEcommPurchased(*SegmentTypeItemEcommPurchased) error
	VisitEcommSpent(*SegmentTypeItemEcommSpent) error
	VisitEcommStore(*SegmentTypeItemEcommStore) error
	VisitGoalActivity(*SegmentTypeItemGoalActivity) error
	VisitGoalTimestamp(*SegmentTypeItemGoalTimestamp) error
	VisitFuzzySegment(*SegmentTypeItemFuzzySegment) error
	VisitStaticSegment(*SegmentTypeItemStaticSegment) error
	VisitIPGeoCountryState(*SegmentTypeItemIPGeoCountryState) error
	VisitIPGeoIn(*SegmentTypeItemIPGeoIn) error
	VisitIPGeoInZip(*SegmentTypeItemIPGeoInZip) error
	VisitIPGeoUnknown(*SegmentTypeItemIPGeoUnknown) error
	VisitIPGeoZip(*SegmentTypeItemIPGeoZip) error
	VisitSocialAge(*SegmentTypeItemSocialAge) error
	VisitSocialGender(*SegmentTypeItemSocialGender) error
	VisitSocialInfluence(*SegmentTypeItemSocialInfluence) error
	VisitSocialNetworkMember(*SegmentTypeItemSocialNetworkMember) error
	VisitSocialNetworkFollow(*SegmentTypeItemSocialNetworkFollow) error
	VisitAddressMerge(*SegmentTypeItemAddressMerge) error
	VisitZipMerge(*SegmentTypeItemZipMerge) error
	VisitBirthdayMerge(*SegmentTypeItemBirthdayMerge) error
	VisitDateMerge(*SegmentTypeItemDateMerge) error
	VisitSelectMerge(*SegmentTypeItemSelectMerge) error
	VisitTextMerge(*SegmentTypeItemTextMerge) error
	VisitEmailAddress(*SegmentTypeItemEmailAddress) error
	VisitPredictedGender(*SegmentTypeItemPredictedGender) error
	VisitPredictedAge(*SegmentTypeItemPredictedAge) error
	VisitNewSubscribers(*SegmentTypeItemNewSubscribers) error
}

func (s *SegmentTypeItem) Accept(visitor SegmentTypeItemVisitor) error {
	if s.Aim != nil {
		return visitor.VisitAim(s.Aim)
	}
	if s.Automation != nil {
		return visitor.VisitAutomation(s.Automation)
	}
	if s.CampaignPoll != nil {
		return visitor.VisitCampaignPoll(s.CampaignPoll)
	}
	if s.Conversation != nil {
		return visitor.VisitConversation(s.Conversation)
	}
	if s.Date != nil {
		return visitor.VisitDate(s.Date)
	}
	if s.EmailClient != nil {
		return visitor.VisitEmailClient(s.EmailClient)
	}
	if s.Language != nil {
		return visitor.VisitLanguage(s.Language)
	}
	if s.MemberRating != nil {
		return visitor.VisitMemberRating(s.MemberRating)
	}
	if s.SignupSource != nil {
		return visitor.VisitSignupSource(s.SignupSource)
	}
	if s.SurveyMonkey != nil {
		return visitor.VisitSurveyMonkey(s.SurveyMonkey)
	}
	if s.Vip != nil {
		return visitor.VisitVip(s.Vip)
	}
	if s.Interests != nil {
		return visitor.VisitInterests(s.Interests)
	}
	if s.EcommCategory != nil {
		return visitor.VisitEcommCategory(s.EcommCategory)
	}
	if s.EcommNumber != nil {
		return visitor.VisitEcommNumber(s.EcommNumber)
	}
	if s.EcommPurchased != nil {
		return visitor.VisitEcommPurchased(s.EcommPurchased)
	}
	if s.EcommSpent != nil {
		return visitor.VisitEcommSpent(s.EcommSpent)
	}
	if s.EcommStore != nil {
		return visitor.VisitEcommStore(s.EcommStore)
	}
	if s.GoalActivity != nil {
		return visitor.VisitGoalActivity(s.GoalActivity)
	}
	if s.GoalTimestamp != nil {
		return visitor.VisitGoalTimestamp(s.GoalTimestamp)
	}
	if s.FuzzySegment != nil {
		return visitor.VisitFuzzySegment(s.FuzzySegment)
	}
	if s.StaticSegment != nil {
		return visitor.VisitStaticSegment(s.StaticSegment)
	}
	if s.IPGeoCountryState != nil {
		return visitor.VisitIPGeoCountryState(s.IPGeoCountryState)
	}
	if s.IPGeoIn != nil {
		return visitor.VisitIPGeoIn(s.IPGeoIn)
	}
	if s.IPGeoInZip != nil {
		return visitor.VisitIPGeoInZip(s.IPGeoInZip)
	}
	if s.IPGeoUnknown != nil {
		return visitor.VisitIPGeoUnknown(s.IPGeoUnknown)
	}
	if s.IPGeoZip != nil {
		return visitor.VisitIPGeoZip(s.IPGeoZip)
	}
	if s.SocialAge != nil {
		return visitor.VisitSocialAge(s.SocialAge)
	}
	if s.SocialGender != nil {
		return visitor.VisitSocialGender(s.SocialGender)
	}
	if s.SocialInfluence != nil {
		return visitor.VisitSocialInfluence(s.SocialInfluence)
	}
	if s.SocialNetworkMember != nil {
		return visitor.VisitSocialNetworkMember(s.SocialNetworkMember)
	}
	if s.SocialNetworkFollow != nil {
		return visitor.VisitSocialNetworkFollow(s.SocialNetworkFollow)
	}
	if s.AddressMerge != nil {
		return visitor.VisitAddressMerge(s.AddressMerge)
	}
	if s.ZipMerge != nil {
		return visitor.VisitZipMerge(s.ZipMerge)
	}
	if s.BirthdayMerge != nil {
		return visitor.VisitBirthdayMerge(s.BirthdayMerge)
	}
	if s.DateMerge != nil {
		return visitor.VisitDateMerge(s.DateMerge)
	}
	if s.SelectMerge != nil {
		return visitor.VisitSelectMerge(s.SelectMerge)
	}
	if s.TextMerge != nil {
		return visitor.VisitTextMerge(s.TextMerge)
	}
	if s.EmailAddress != nil {
		return visitor.VisitEmailAddress(s.EmailAddress)
	}
	if s.PredictedGender != nil {
		return visitor.VisitPredictedGender(s.PredictedGender)
	}
	if s.PredictedAge != nil {
		return visitor.VisitPredictedAge(s.PredictedAge)
	}
	if s.NewSubscribers != nil {
		return visitor.VisitNewSubscribers(s.NewSubscribers)
	}
	return fmt.Errorf("type %T does not define a non-empty union type", s)
}

func (s *SegmentTypeItem) validate() error {
	if s == nil {
		return fmt.Errorf("type %T is nil", s)
	}
	var fields []string
	if s.Aim != nil {
		fields = append(fields, "Aim")
	}
	if s.Automation != nil {
		fields = append(fields, "Automation")
	}
	if s.CampaignPoll != nil {
		fields = append(fields, "CampaignPoll")
	}
	if s.Conversation != nil {
		fields = append(fields, "Conversation")
	}
	if s.Date != nil {
		fields = append(fields, "Date")
	}
	if s.EmailClient != nil {
		fields = append(fields, "EmailClient")
	}
	if s.Language != nil {
		fields = append(fields, "Language")
	}
	if s.MemberRating != nil {
		fields = append(fields, "MemberRating")
	}
	if s.SignupSource != nil {
		fields = append(fields, "SignupSource")
	}
	if s.SurveyMonkey != nil {
		fields = append(fields, "SurveyMonkey")
	}
	if s.Vip != nil {
		fields = append(fields, "VIP")
	}
	if s.Interests != nil {
		fields = append(fields, "Interests")
	}
	if s.EcommCategory != nil {
		fields = append(fields, "EcommCategory")
	}
	if s.EcommNumber != nil {
		fields = append(fields, "EcommNumber")
	}
	if s.EcommPurchased != nil {
		fields = append(fields, "EcommPurchased")
	}
	if s.EcommSpent != nil {
		fields = append(fields, "EcommSpent")
	}
	if s.EcommStore != nil {
		fields = append(fields, "EcommStore")
	}
	if s.GoalActivity != nil {
		fields = append(fields, "GoalActivity")
	}
	if s.GoalTimestamp != nil {
		fields = append(fields, "GoalTimestamp")
	}
	if s.FuzzySegment != nil {
		fields = append(fields, "FuzzySegment")
	}
	if s.StaticSegment != nil {
		fields = append(fields, "StaticSegment")
	}
	if s.IPGeoCountryState != nil {
		fields = append(fields, "IPGeoCountryState")
	}
	if s.IPGeoIn != nil {
		fields = append(fields, "IPGeoIn")
	}
	if s.IPGeoInZip != nil {
		fields = append(fields, "IPGeoInZip")
	}
	if s.IPGeoUnknown != nil {
		fields = append(fields, "IPGeoUnknown")
	}
	if s.IPGeoZip != nil {
		fields = append(fields, "IPGeoZip")
	}
	if s.SocialAge != nil {
		fields = append(fields, "SocialAge")
	}
	if s.SocialGender != nil {
		fields = append(fields, "SocialGender")
	}
	if s.SocialInfluence != nil {
		fields = append(fields, "SocialInfluence")
	}
	if s.SocialNetworkMember != nil {
		fields = append(fields, "SocialNetworkMember")
	}
	if s.SocialNetworkFollow != nil {
		fields = append(fields, "SocialNetworkFollow")
	}
	if s.AddressMerge != nil {
		fields = append(fields, "AddressMerge")
	}
	if s.ZipMerge != nil {
		fields = append(fields, "ZipMerge")
	}
	if s.BirthdayMerge != nil {
		fields = append(fields, "BirthdayMerge")
	}
	if s.DateMerge != nil {
		fields = append(fields, "DateMerge")
	}
	if s.SelectMerge != nil {
		fields = append(fields, "SelectMerge")
	}
	if s.TextMerge != nil {
		fields = append(fields, "TextMerge")
	}
	if s.EmailAddress != nil {
		fields = append(fields, "EmailAddress")
	}
	if s.PredictedGender != nil {
		fields = append(fields, "PredictedGender")
	}
	if s.PredictedAge != nil {
		fields = append(fields, "PredictedAge")
	}
	if s.NewSubscribers != nil {
		fields = append(fields, "NewSubscribers")
	}
	if len(fields) == 0 {
		if s.ConditionType != "" {
			if len(s.rawJSON) > 0 {
				return nil
			}
			return fmt.Errorf("type %T defines a discriminant set to %q but the field is not set", s, s.ConditionType)
		}
		return fmt.Errorf("type %T is empty", s)
	}
	if len(fields) > 1 {
		return fmt.Errorf("type %T defines values for %s, but only one value is allowed", s, fields)
	}
	if s.ConditionType != "" {
		field := fields[0]
		if s.ConditionType != field {
			return fmt.Errorf(
				"type %T defines a discriminant set to %q, but it does not match the %T field; either remove or update the discriminant to match",
				s,
				s.ConditionType,
				s,
			)
		}
	}
	return nil
}

var (
	segmentTypeItemAddressMergeFieldField = big.NewInt(1 << 0)
	segmentTypeItemAddressMergeFieldOp    = big.NewInt(1 << 1)
	segmentTypeItemAddressMergeFieldValue = big.NewInt(1 << 2)
)

// Segment by an address-type merge field.
type SegmentTypeItemAddressMerge struct {
	// An address-type merge field to segment.
	Field string `json:"field" url:"field"`
	// Whether the member's address merge field contains/does not contain a value or is/is not blank.
	Op SegmentTypeItemAddressMergeOp `json:"op" url:"op"`
	// The value to segment a text merge field with.
	Value *string `json:"value,omitempty" url:"value,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentTypeItemAddressMerge) GetField() string {
	if s == nil {
		return ""
	}
	return s.Field
}

func (s *SegmentTypeItemAddressMerge) GetOp() SegmentTypeItemAddressMergeOp {
	if s == nil {
		return ""
	}
	return s.Op
}

func (s *SegmentTypeItemAddressMerge) GetValue() *string {
	if s == nil {
		return nil
	}
	return s.Value
}

func (s *SegmentTypeItemAddressMerge) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentTypeItemAddressMerge) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetField sets the Field field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemAddressMerge) SetField(field string) {
	s.Field = field
	s.require(segmentTypeItemAddressMergeFieldField)
}

// SetOp sets the Op field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemAddressMerge) SetOp(op SegmentTypeItemAddressMergeOp) {
	s.Op = op
	s.require(segmentTypeItemAddressMergeFieldOp)
}

// SetValue sets the Value field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemAddressMerge) SetValue(value *string) {
	s.Value = value
	s.require(segmentTypeItemAddressMergeFieldValue)
}

func (s *SegmentTypeItemAddressMerge) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentTypeItemAddressMerge
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentTypeItemAddressMerge(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentTypeItemAddressMerge) MarshalJSON() ([]byte, error) {
	type embed SegmentTypeItemAddressMerge
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentTypeItemAddressMerge) String() string {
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

// Whether the member's address merge field contains/does not contain a value or is/is not blank.
type SegmentTypeItemAddressMergeOp string

const (
	SegmentTypeItemAddressMergeOpContains   SegmentTypeItemAddressMergeOp = "contains"
	SegmentTypeItemAddressMergeOpNotcontain SegmentTypeItemAddressMergeOp = "notcontain"
	SegmentTypeItemAddressMergeOpBlank      SegmentTypeItemAddressMergeOp = "blank"
	SegmentTypeItemAddressMergeOpBlankNot   SegmentTypeItemAddressMergeOp = "blank_not"
)

func NewSegmentTypeItemAddressMergeOpFromString(s string) (SegmentTypeItemAddressMergeOp, error) {
	switch s {
	case "contains":
		return SegmentTypeItemAddressMergeOpContains, nil
	case "notcontain":
		return SegmentTypeItemAddressMergeOpNotcontain, nil
	case "blank":
		return SegmentTypeItemAddressMergeOpBlank, nil
	case "blank_not":
		return SegmentTypeItemAddressMergeOpBlankNot, nil
	}
	var t SegmentTypeItemAddressMergeOp
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemAddressMergeOp) Ptr() *SegmentTypeItemAddressMergeOp {
	return &s
}

var (
	segmentTypeItemAimFieldField = big.NewInt(1 << 0)
	segmentTypeItemAimFieldOp    = big.NewInt(1 << 1)
	segmentTypeItemAimFieldValue = big.NewInt(1 << 2)
)

// Segment by interaction with a specific campaign.
type SegmentTypeItemAim struct {
	// Segment by interaction with a specific campaign.
	Field *SegmentTypeItemAimField `json:"field,omitempty" url:"field,omitempty"`
	// The status of the member with regard to their campaign interaction. One of the following: opened, clicked, was sent, didn't open, didn't click, or was not sent.
	Op *SegmentTypeItemAimOp `json:"op,omitempty" url:"op,omitempty"`
	// Either the web id value for a specific campaign or 'any' to account for subscribers who have/have not interacted with any campaigns.
	Value *string `json:"value,omitempty" url:"value,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentTypeItemAim) GetField() *SegmentTypeItemAimField {
	if s == nil {
		return nil
	}
	return s.Field
}

func (s *SegmentTypeItemAim) GetOp() *SegmentTypeItemAimOp {
	if s == nil {
		return nil
	}
	return s.Op
}

func (s *SegmentTypeItemAim) GetValue() *string {
	if s == nil {
		return nil
	}
	return s.Value
}

func (s *SegmentTypeItemAim) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentTypeItemAim) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetField sets the Field field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemAim) SetField(field *SegmentTypeItemAimField) {
	s.Field = field
	s.require(segmentTypeItemAimFieldField)
}

// SetOp sets the Op field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemAim) SetOp(op *SegmentTypeItemAimOp) {
	s.Op = op
	s.require(segmentTypeItemAimFieldOp)
}

// SetValue sets the Value field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemAim) SetValue(value *string) {
	s.Value = value
	s.require(segmentTypeItemAimFieldValue)
}

func (s *SegmentTypeItemAim) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentTypeItemAim
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentTypeItemAim(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentTypeItemAim) MarshalJSON() ([]byte, error) {
	type embed SegmentTypeItemAim
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentTypeItemAim) String() string {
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

// Segment by interaction with a specific campaign.
type SegmentTypeItemAimField string

const (
	SegmentTypeItemAimFieldAim SegmentTypeItemAimField = "aim"
)

func NewSegmentTypeItemAimFieldFromString(s string) (SegmentTypeItemAimField, error) {
	switch s {
	case "aim":
		return SegmentTypeItemAimFieldAim, nil
	}
	var t SegmentTypeItemAimField
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemAimField) Ptr() *SegmentTypeItemAimField {
	return &s
}

// The status of the member with regard to their campaign interaction. One of the following: opened, clicked, was sent, didn't open, didn't click, or was not sent.
type SegmentTypeItemAimOp string

const (
	SegmentTypeItemAimOpOpen    SegmentTypeItemAimOp = "open"
	SegmentTypeItemAimOpClick   SegmentTypeItemAimOp = "click"
	SegmentTypeItemAimOpSent    SegmentTypeItemAimOp = "sent"
	SegmentTypeItemAimOpNoopen  SegmentTypeItemAimOp = "noopen"
	SegmentTypeItemAimOpNoclick SegmentTypeItemAimOp = "noclick"
	SegmentTypeItemAimOpNosent  SegmentTypeItemAimOp = "nosent"
)

func NewSegmentTypeItemAimOpFromString(s string) (SegmentTypeItemAimOp, error) {
	switch s {
	case "open":
		return SegmentTypeItemAimOpOpen, nil
	case "click":
		return SegmentTypeItemAimOpClick, nil
	case "sent":
		return SegmentTypeItemAimOpSent, nil
	case "noopen":
		return SegmentTypeItemAimOpNoopen, nil
	case "noclick":
		return SegmentTypeItemAimOpNoclick, nil
	case "nosent":
		return SegmentTypeItemAimOpNosent, nil
	}
	var t SegmentTypeItemAimOp
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemAimOp) Ptr() *SegmentTypeItemAimOp {
	return &s
}

var (
	segmentTypeItemAutomationFieldField = big.NewInt(1 << 0)
	segmentTypeItemAutomationFieldOp    = big.NewInt(1 << 1)
	segmentTypeItemAutomationFieldValue = big.NewInt(1 << 2)
)

// Segment by interaction with an Automation workflow.
type SegmentTypeItemAutomation struct {
	// Segment by interaction with an Automation workflow.
	Field SegmentTypeItemAutomationField `json:"field" url:"field"`
	// The status of the member with regard to the automation workflow. One of the following: has started the workflow, has completed the workflow, has not started the workflow, or has not completed the workflow.
	Op SegmentTypeItemAutomationOp `json:"op" url:"op"`
	// The web id for the automation workflow to segment against.
	Value string `json:"value" url:"value"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentTypeItemAutomation) GetField() SegmentTypeItemAutomationField {
	if s == nil {
		return ""
	}
	return s.Field
}

func (s *SegmentTypeItemAutomation) GetOp() SegmentTypeItemAutomationOp {
	if s == nil {
		return ""
	}
	return s.Op
}

func (s *SegmentTypeItemAutomation) GetValue() string {
	if s == nil {
		return ""
	}
	return s.Value
}

func (s *SegmentTypeItemAutomation) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentTypeItemAutomation) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetField sets the Field field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemAutomation) SetField(field SegmentTypeItemAutomationField) {
	s.Field = field
	s.require(segmentTypeItemAutomationFieldField)
}

// SetOp sets the Op field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemAutomation) SetOp(op SegmentTypeItemAutomationOp) {
	s.Op = op
	s.require(segmentTypeItemAutomationFieldOp)
}

// SetValue sets the Value field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemAutomation) SetValue(value string) {
	s.Value = value
	s.require(segmentTypeItemAutomationFieldValue)
}

func (s *SegmentTypeItemAutomation) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentTypeItemAutomation
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentTypeItemAutomation(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentTypeItemAutomation) MarshalJSON() ([]byte, error) {
	type embed SegmentTypeItemAutomation
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentTypeItemAutomation) String() string {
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

// Segment by interaction with an Automation workflow.
type SegmentTypeItemAutomationField string

const (
	SegmentTypeItemAutomationFieldAutomation SegmentTypeItemAutomationField = "automation"
)

func NewSegmentTypeItemAutomationFieldFromString(s string) (SegmentTypeItemAutomationField, error) {
	switch s {
	case "automation":
		return SegmentTypeItemAutomationFieldAutomation, nil
	}
	var t SegmentTypeItemAutomationField
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemAutomationField) Ptr() *SegmentTypeItemAutomationField {
	return &s
}

// The status of the member with regard to the automation workflow. One of the following: has started the workflow, has completed the workflow, has not started the workflow, or has not completed the workflow.
type SegmentTypeItemAutomationOp string

const (
	SegmentTypeItemAutomationOpStarted      SegmentTypeItemAutomationOp = "started"
	SegmentTypeItemAutomationOpCompleted    SegmentTypeItemAutomationOp = "completed"
	SegmentTypeItemAutomationOpNotStarted   SegmentTypeItemAutomationOp = "not_started"
	SegmentTypeItemAutomationOpNotCompleted SegmentTypeItemAutomationOp = "not_completed"
)

func NewSegmentTypeItemAutomationOpFromString(s string) (SegmentTypeItemAutomationOp, error) {
	switch s {
	case "started":
		return SegmentTypeItemAutomationOpStarted, nil
	case "completed":
		return SegmentTypeItemAutomationOpCompleted, nil
	case "not_started":
		return SegmentTypeItemAutomationOpNotStarted, nil
	case "not_completed":
		return SegmentTypeItemAutomationOpNotCompleted, nil
	}
	var t SegmentTypeItemAutomationOp
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemAutomationOp) Ptr() *SegmentTypeItemAutomationOp {
	return &s
}

var (
	segmentTypeItemBirthdayMergeFieldField = big.NewInt(1 << 0)
	segmentTypeItemBirthdayMergeFieldOp    = big.NewInt(1 << 1)
	segmentTypeItemBirthdayMergeFieldValue = big.NewInt(1 << 2)
)

// Segment by a contact's birthday.
type SegmentTypeItemBirthdayMerge struct {
	// A date merge field to segment.
	Field string `json:"field" url:"field"`
	// Whether the member's birthday merge information is/is not a certain date or is/is not blank.
	Op SegmentTypeItemBirthdayMergeOp `json:"op" url:"op"`
	// A date to segment against (mm/dd).
	Value *string `json:"value,omitempty" url:"value,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentTypeItemBirthdayMerge) GetField() string {
	if s == nil {
		return ""
	}
	return s.Field
}

func (s *SegmentTypeItemBirthdayMerge) GetOp() SegmentTypeItemBirthdayMergeOp {
	if s == nil {
		return ""
	}
	return s.Op
}

func (s *SegmentTypeItemBirthdayMerge) GetValue() *string {
	if s == nil {
		return nil
	}
	return s.Value
}

func (s *SegmentTypeItemBirthdayMerge) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentTypeItemBirthdayMerge) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetField sets the Field field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemBirthdayMerge) SetField(field string) {
	s.Field = field
	s.require(segmentTypeItemBirthdayMergeFieldField)
}

// SetOp sets the Op field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemBirthdayMerge) SetOp(op SegmentTypeItemBirthdayMergeOp) {
	s.Op = op
	s.require(segmentTypeItemBirthdayMergeFieldOp)
}

// SetValue sets the Value field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemBirthdayMerge) SetValue(value *string) {
	s.Value = value
	s.require(segmentTypeItemBirthdayMergeFieldValue)
}

func (s *SegmentTypeItemBirthdayMerge) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentTypeItemBirthdayMerge
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentTypeItemBirthdayMerge(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentTypeItemBirthdayMerge) MarshalJSON() ([]byte, error) {
	type embed SegmentTypeItemBirthdayMerge
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentTypeItemBirthdayMerge) String() string {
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

// Whether the member's birthday merge information is/is not a certain date or is/is not blank.
type SegmentTypeItemBirthdayMergeOp string

const (
	SegmentTypeItemBirthdayMergeOpIs       SegmentTypeItemBirthdayMergeOp = "is"
	SegmentTypeItemBirthdayMergeOpNot      SegmentTypeItemBirthdayMergeOp = "not"
	SegmentTypeItemBirthdayMergeOpBlank    SegmentTypeItemBirthdayMergeOp = "blank"
	SegmentTypeItemBirthdayMergeOpBlankNot SegmentTypeItemBirthdayMergeOp = "blank_not"
)

func NewSegmentTypeItemBirthdayMergeOpFromString(s string) (SegmentTypeItemBirthdayMergeOp, error) {
	switch s {
	case "is":
		return SegmentTypeItemBirthdayMergeOpIs, nil
	case "not":
		return SegmentTypeItemBirthdayMergeOpNot, nil
	case "blank":
		return SegmentTypeItemBirthdayMergeOpBlank, nil
	case "blank_not":
		return SegmentTypeItemBirthdayMergeOpBlankNot, nil
	}
	var t SegmentTypeItemBirthdayMergeOp
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemBirthdayMergeOp) Ptr() *SegmentTypeItemBirthdayMergeOp {
	return &s
}

var (
	segmentTypeItemCampaignPollFieldField = big.NewInt(1 << 0)
	segmentTypeItemCampaignPollFieldOp    = big.NewInt(1 << 1)
	segmentTypeItemCampaignPollFieldValue = big.NewInt(1 << 2)
)

// Segment by poll activity.
type SegmentTypeItemCampaignPoll struct {
	// Segment by poll activity.
	Field SegmentTypeItemCampaignPollField `json:"field" url:"field"`
	// Members have/have not interacted with a specific poll in a Mailchimp email.
	Op SegmentTypeItemCampaignPollOp `json:"op" url:"op"`
	// The id for the poll.
	Value float64 `json:"value" url:"value"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentTypeItemCampaignPoll) GetField() SegmentTypeItemCampaignPollField {
	if s == nil {
		return ""
	}
	return s.Field
}

func (s *SegmentTypeItemCampaignPoll) GetOp() SegmentTypeItemCampaignPollOp {
	if s == nil {
		return ""
	}
	return s.Op
}

func (s *SegmentTypeItemCampaignPoll) GetValue() float64 {
	if s == nil {
		return 0
	}
	return s.Value
}

func (s *SegmentTypeItemCampaignPoll) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentTypeItemCampaignPoll) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetField sets the Field field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemCampaignPoll) SetField(field SegmentTypeItemCampaignPollField) {
	s.Field = field
	s.require(segmentTypeItemCampaignPollFieldField)
}

// SetOp sets the Op field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemCampaignPoll) SetOp(op SegmentTypeItemCampaignPollOp) {
	s.Op = op
	s.require(segmentTypeItemCampaignPollFieldOp)
}

// SetValue sets the Value field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemCampaignPoll) SetValue(value float64) {
	s.Value = value
	s.require(segmentTypeItemCampaignPollFieldValue)
}

func (s *SegmentTypeItemCampaignPoll) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentTypeItemCampaignPoll
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentTypeItemCampaignPoll(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentTypeItemCampaignPoll) MarshalJSON() ([]byte, error) {
	type embed SegmentTypeItemCampaignPoll
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentTypeItemCampaignPoll) String() string {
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

// Segment by poll activity.
type SegmentTypeItemCampaignPollField string

const (
	SegmentTypeItemCampaignPollFieldPoll SegmentTypeItemCampaignPollField = "poll"
)

func NewSegmentTypeItemCampaignPollFieldFromString(s string) (SegmentTypeItemCampaignPollField, error) {
	switch s {
	case "poll":
		return SegmentTypeItemCampaignPollFieldPoll, nil
	}
	var t SegmentTypeItemCampaignPollField
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemCampaignPollField) Ptr() *SegmentTypeItemCampaignPollField {
	return &s
}

// Members have/have not interacted with a specific poll in a Mailchimp email.
type SegmentTypeItemCampaignPollOp string

const (
	SegmentTypeItemCampaignPollOpMember    SegmentTypeItemCampaignPollOp = "member"
	SegmentTypeItemCampaignPollOpNotmember SegmentTypeItemCampaignPollOp = "notmember"
)

func NewSegmentTypeItemCampaignPollOpFromString(s string) (SegmentTypeItemCampaignPollOp, error) {
	switch s {
	case "member":
		return SegmentTypeItemCampaignPollOpMember, nil
	case "notmember":
		return SegmentTypeItemCampaignPollOpNotmember, nil
	}
	var t SegmentTypeItemCampaignPollOp
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemCampaignPollOp) Ptr() *SegmentTypeItemCampaignPollOp {
	return &s
}

var (
	segmentTypeItemConversationFieldField = big.NewInt(1 << 0)
	segmentTypeItemConversationFieldOp    = big.NewInt(1 << 1)
	segmentTypeItemConversationFieldValue = big.NewInt(1 << 2)
)

// Segment by interaction with a campaign via Conversations.
type SegmentTypeItemConversation struct {
	// Segment by interaction with a campaign via Conversations.
	Field SegmentTypeItemConversationField `json:"field" url:"field"`
	// The status of a member's interaction with a conversation. One of the following: has replied or has not replied.
	Op SegmentTypeItemConversationOp `json:"op" url:"op"`
	// The web id value for a specific campaign or 'any' to account for subscribers who have/have not interacted with any campaigns.
	Value string `json:"value" url:"value"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentTypeItemConversation) GetField() SegmentTypeItemConversationField {
	if s == nil {
		return ""
	}
	return s.Field
}

func (s *SegmentTypeItemConversation) GetOp() SegmentTypeItemConversationOp {
	if s == nil {
		return ""
	}
	return s.Op
}

func (s *SegmentTypeItemConversation) GetValue() string {
	if s == nil {
		return ""
	}
	return s.Value
}

func (s *SegmentTypeItemConversation) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentTypeItemConversation) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetField sets the Field field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemConversation) SetField(field SegmentTypeItemConversationField) {
	s.Field = field
	s.require(segmentTypeItemConversationFieldField)
}

// SetOp sets the Op field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemConversation) SetOp(op SegmentTypeItemConversationOp) {
	s.Op = op
	s.require(segmentTypeItemConversationFieldOp)
}

// SetValue sets the Value field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemConversation) SetValue(value string) {
	s.Value = value
	s.require(segmentTypeItemConversationFieldValue)
}

func (s *SegmentTypeItemConversation) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentTypeItemConversation
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentTypeItemConversation(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentTypeItemConversation) MarshalJSON() ([]byte, error) {
	type embed SegmentTypeItemConversation
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentTypeItemConversation) String() string {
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

// Segment by interaction with a campaign via Conversations.
type SegmentTypeItemConversationField string

const (
	SegmentTypeItemConversationFieldConversation SegmentTypeItemConversationField = "conversation"
)

func NewSegmentTypeItemConversationFieldFromString(s string) (SegmentTypeItemConversationField, error) {
	switch s {
	case "conversation":
		return SegmentTypeItemConversationFieldConversation, nil
	}
	var t SegmentTypeItemConversationField
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemConversationField) Ptr() *SegmentTypeItemConversationField {
	return &s
}

// The status of a member's interaction with a conversation. One of the following: has replied or has not replied.
type SegmentTypeItemConversationOp string

const (
	SegmentTypeItemConversationOpMember    SegmentTypeItemConversationOp = "member"
	SegmentTypeItemConversationOpNotmember SegmentTypeItemConversationOp = "notmember"
)

func NewSegmentTypeItemConversationOpFromString(s string) (SegmentTypeItemConversationOp, error) {
	switch s {
	case "member":
		return SegmentTypeItemConversationOpMember, nil
	case "notmember":
		return SegmentTypeItemConversationOpNotmember, nil
	}
	var t SegmentTypeItemConversationOp
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemConversationOp) Ptr() *SegmentTypeItemConversationOp {
	return &s
}

var (
	segmentTypeItemDateFieldExtra = big.NewInt(1 << 0)
	segmentTypeItemDateFieldField = big.NewInt(1 << 1)
	segmentTypeItemDateFieldOp    = big.NewInt(1 << 2)
	segmentTypeItemDateFieldValue = big.NewInt(1 << 3)
)

// Segment by a specific date field.
type SegmentTypeItemDate struct {
	// When segmenting on 'date' or 'campaign', the date for the segment formatted as YYYY-MM-DD or the web id for the campaign.
	Extra *string `json:"extra,omitempty" url:"extra,omitempty"`
	// The type of date field to segment on: The opt-in time for a signup, the date the subscriber was last updated, or the date of their last ecomm purchase.
	Field SegmentTypeItemDateField `json:"field" url:"field"`
	// When the event took place:  Before, after, is a specific date, is not a specific date, is blank, or is not blank.
	Op SegmentTypeItemDateOp `json:"op" url:"op"`
	// What type of data to segment on: a specific date, a specific campaign, or the last campaign sent.
	Value string `json:"value" url:"value"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentTypeItemDate) GetExtra() *string {
	if s == nil {
		return nil
	}
	return s.Extra
}

func (s *SegmentTypeItemDate) GetField() SegmentTypeItemDateField {
	if s == nil {
		return ""
	}
	return s.Field
}

func (s *SegmentTypeItemDate) GetOp() SegmentTypeItemDateOp {
	if s == nil {
		return ""
	}
	return s.Op
}

func (s *SegmentTypeItemDate) GetValue() string {
	if s == nil {
		return ""
	}
	return s.Value
}

func (s *SegmentTypeItemDate) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentTypeItemDate) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetExtra sets the Extra field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemDate) SetExtra(extra *string) {
	s.Extra = extra
	s.require(segmentTypeItemDateFieldExtra)
}

// SetField sets the Field field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemDate) SetField(field SegmentTypeItemDateField) {
	s.Field = field
	s.require(segmentTypeItemDateFieldField)
}

// SetOp sets the Op field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemDate) SetOp(op SegmentTypeItemDateOp) {
	s.Op = op
	s.require(segmentTypeItemDateFieldOp)
}

// SetValue sets the Value field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemDate) SetValue(value string) {
	s.Value = value
	s.require(segmentTypeItemDateFieldValue)
}

func (s *SegmentTypeItemDate) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentTypeItemDate
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentTypeItemDate(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentTypeItemDate) MarshalJSON() ([]byte, error) {
	type embed SegmentTypeItemDate
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentTypeItemDate) String() string {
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

// The type of date field to segment on: The opt-in time for a signup, the date the subscriber was last updated, or the date of their last ecomm purchase.
type SegmentTypeItemDateField string

const (
	SegmentTypeItemDateFieldTimestampOpt SegmentTypeItemDateField = "timestamp_opt"
	SegmentTypeItemDateFieldInfoChanged  SegmentTypeItemDateField = "info_changed"
	SegmentTypeItemDateFieldEcommDate    SegmentTypeItemDateField = "ecomm_date"
)

func NewSegmentTypeItemDateFieldFromString(s string) (SegmentTypeItemDateField, error) {
	switch s {
	case "timestamp_opt":
		return SegmentTypeItemDateFieldTimestampOpt, nil
	case "info_changed":
		return SegmentTypeItemDateFieldInfoChanged, nil
	case "ecomm_date":
		return SegmentTypeItemDateFieldEcommDate, nil
	}
	var t SegmentTypeItemDateField
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemDateField) Ptr() *SegmentTypeItemDateField {
	return &s
}

var (
	segmentTypeItemDateMergeFieldField = big.NewInt(1 << 0)
	segmentTypeItemDateMergeFieldOp    = big.NewInt(1 << 1)
	segmentTypeItemDateMergeFieldValue = big.NewInt(1 << 2)
)

// Segment by a given date merge field.
type SegmentTypeItemDateMerge struct {
	// A date merge field to segment.
	Field string `json:"field" url:"field"`
	// Whether the member's merge information is/is not, is greater/less than a value or is/is not blank.
	Op SegmentTypeItemDateMergeOp `json:"op" url:"op"`
	// A date to segment against.
	Value *string `json:"value,omitempty" url:"value,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentTypeItemDateMerge) GetField() string {
	if s == nil {
		return ""
	}
	return s.Field
}

func (s *SegmentTypeItemDateMerge) GetOp() SegmentTypeItemDateMergeOp {
	if s == nil {
		return ""
	}
	return s.Op
}

func (s *SegmentTypeItemDateMerge) GetValue() *string {
	if s == nil {
		return nil
	}
	return s.Value
}

func (s *SegmentTypeItemDateMerge) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentTypeItemDateMerge) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetField sets the Field field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemDateMerge) SetField(field string) {
	s.Field = field
	s.require(segmentTypeItemDateMergeFieldField)
}

// SetOp sets the Op field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemDateMerge) SetOp(op SegmentTypeItemDateMergeOp) {
	s.Op = op
	s.require(segmentTypeItemDateMergeFieldOp)
}

// SetValue sets the Value field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemDateMerge) SetValue(value *string) {
	s.Value = value
	s.require(segmentTypeItemDateMergeFieldValue)
}

func (s *SegmentTypeItemDateMerge) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentTypeItemDateMerge
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentTypeItemDateMerge(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentTypeItemDateMerge) MarshalJSON() ([]byte, error) {
	type embed SegmentTypeItemDateMerge
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentTypeItemDateMerge) String() string {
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

// Whether the member's merge information is/is not, is greater/less than a value or is/is not blank.
type SegmentTypeItemDateMergeOp string

const (
	SegmentTypeItemDateMergeOpIs       SegmentTypeItemDateMergeOp = "is"
	SegmentTypeItemDateMergeOpNot      SegmentTypeItemDateMergeOp = "not"
	SegmentTypeItemDateMergeOpLess     SegmentTypeItemDateMergeOp = "less"
	SegmentTypeItemDateMergeOpBlank    SegmentTypeItemDateMergeOp = "blank"
	SegmentTypeItemDateMergeOpBlankNot SegmentTypeItemDateMergeOp = "blank_not"
	SegmentTypeItemDateMergeOpGreater  SegmentTypeItemDateMergeOp = "greater"
)

func NewSegmentTypeItemDateMergeOpFromString(s string) (SegmentTypeItemDateMergeOp, error) {
	switch s {
	case "is":
		return SegmentTypeItemDateMergeOpIs, nil
	case "not":
		return SegmentTypeItemDateMergeOpNot, nil
	case "less":
		return SegmentTypeItemDateMergeOpLess, nil
	case "blank":
		return SegmentTypeItemDateMergeOpBlank, nil
	case "blank_not":
		return SegmentTypeItemDateMergeOpBlankNot, nil
	case "greater":
		return SegmentTypeItemDateMergeOpGreater, nil
	}
	var t SegmentTypeItemDateMergeOp
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemDateMergeOp) Ptr() *SegmentTypeItemDateMergeOp {
	return &s
}

// When the event took place:  Before, after, is a specific date, is not a specific date, is blank, or is not blank.
type SegmentTypeItemDateOp string

const (
	SegmentTypeItemDateOpGreater   SegmentTypeItemDateOp = "greater"
	SegmentTypeItemDateOpLess      SegmentTypeItemDateOp = "less"
	SegmentTypeItemDateOpIs        SegmentTypeItemDateOp = "is"
	SegmentTypeItemDateOpNot       SegmentTypeItemDateOp = "not"
	SegmentTypeItemDateOpBlank     SegmentTypeItemDateOp = "blank"
	SegmentTypeItemDateOpBlankNot  SegmentTypeItemDateOp = "blank_not"
	SegmentTypeItemDateOpWithin    SegmentTypeItemDateOp = "within"
	SegmentTypeItemDateOpNotwithin SegmentTypeItemDateOp = "notwithin"
)

func NewSegmentTypeItemDateOpFromString(s string) (SegmentTypeItemDateOp, error) {
	switch s {
	case "greater":
		return SegmentTypeItemDateOpGreater, nil
	case "less":
		return SegmentTypeItemDateOpLess, nil
	case "is":
		return SegmentTypeItemDateOpIs, nil
	case "not":
		return SegmentTypeItemDateOpNot, nil
	case "blank":
		return SegmentTypeItemDateOpBlank, nil
	case "blank_not":
		return SegmentTypeItemDateOpBlankNot, nil
	case "within":
		return SegmentTypeItemDateOpWithin, nil
	case "notwithin":
		return SegmentTypeItemDateOpNotwithin, nil
	}
	var t SegmentTypeItemDateOp
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemDateOp) Ptr() *SegmentTypeItemDateOp {
	return &s
}

var (
	segmentTypeItemEcommCategoryFieldField = big.NewInt(1 << 0)
	segmentTypeItemEcommCategoryFieldOp    = big.NewInt(1 << 1)
	segmentTypeItemEcommCategoryFieldValue = big.NewInt(1 << 2)
)

// Segment by purchases in specific items or categories.
type SegmentTypeItemEcommCategory struct {
	// Segment by purchases in specific items or categories.
	Field *SegmentTypeItemEcommCategoryField `json:"field,omitempty" url:"field,omitempty"`
	// A member who has purchased from a category/specific item that is/is not a specific name, where the category/item name contains/doesn't contain a specific phrase or string, or a category/item name that starts/ends with a string.
	Op *SegmentTypeItemEcommCategoryOp `json:"op,omitempty" url:"op,omitempty"`
	// The ecommerce category/item information.
	Value *string `json:"value,omitempty" url:"value,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentTypeItemEcommCategory) GetField() *SegmentTypeItemEcommCategoryField {
	if s == nil {
		return nil
	}
	return s.Field
}

func (s *SegmentTypeItemEcommCategory) GetOp() *SegmentTypeItemEcommCategoryOp {
	if s == nil {
		return nil
	}
	return s.Op
}

func (s *SegmentTypeItemEcommCategory) GetValue() *string {
	if s == nil {
		return nil
	}
	return s.Value
}

func (s *SegmentTypeItemEcommCategory) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentTypeItemEcommCategory) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetField sets the Field field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemEcommCategory) SetField(field *SegmentTypeItemEcommCategoryField) {
	s.Field = field
	s.require(segmentTypeItemEcommCategoryFieldField)
}

// SetOp sets the Op field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemEcommCategory) SetOp(op *SegmentTypeItemEcommCategoryOp) {
	s.Op = op
	s.require(segmentTypeItemEcommCategoryFieldOp)
}

// SetValue sets the Value field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemEcommCategory) SetValue(value *string) {
	s.Value = value
	s.require(segmentTypeItemEcommCategoryFieldValue)
}

func (s *SegmentTypeItemEcommCategory) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentTypeItemEcommCategory
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentTypeItemEcommCategory(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentTypeItemEcommCategory) MarshalJSON() ([]byte, error) {
	type embed SegmentTypeItemEcommCategory
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentTypeItemEcommCategory) String() string {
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

// Segment by purchases in specific items or categories.
type SegmentTypeItemEcommCategoryField string

const (
	SegmentTypeItemEcommCategoryFieldEcommCat  SegmentTypeItemEcommCategoryField = "ecomm_cat"
	SegmentTypeItemEcommCategoryFieldEcommProd SegmentTypeItemEcommCategoryField = "ecomm_prod"
)

func NewSegmentTypeItemEcommCategoryFieldFromString(s string) (SegmentTypeItemEcommCategoryField, error) {
	switch s {
	case "ecomm_cat":
		return SegmentTypeItemEcommCategoryFieldEcommCat, nil
	case "ecomm_prod":
		return SegmentTypeItemEcommCategoryFieldEcommProd, nil
	}
	var t SegmentTypeItemEcommCategoryField
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemEcommCategoryField) Ptr() *SegmentTypeItemEcommCategoryField {
	return &s
}

// A member who has purchased from a category/specific item that is/is not a specific name, where the category/item name contains/doesn't contain a specific phrase or string, or a category/item name that starts/ends with a string.
type SegmentTypeItemEcommCategoryOp string

const (
	SegmentTypeItemEcommCategoryOpIs         SegmentTypeItemEcommCategoryOp = "is"
	SegmentTypeItemEcommCategoryOpNot        SegmentTypeItemEcommCategoryOp = "not"
	SegmentTypeItemEcommCategoryOpContains   SegmentTypeItemEcommCategoryOp = "contains"
	SegmentTypeItemEcommCategoryOpNotcontain SegmentTypeItemEcommCategoryOp = "notcontain"
	SegmentTypeItemEcommCategoryOpStarts     SegmentTypeItemEcommCategoryOp = "starts"
	SegmentTypeItemEcommCategoryOpEnds       SegmentTypeItemEcommCategoryOp = "ends"
)

func NewSegmentTypeItemEcommCategoryOpFromString(s string) (SegmentTypeItemEcommCategoryOp, error) {
	switch s {
	case "is":
		return SegmentTypeItemEcommCategoryOpIs, nil
	case "not":
		return SegmentTypeItemEcommCategoryOpNot, nil
	case "contains":
		return SegmentTypeItemEcommCategoryOpContains, nil
	case "notcontain":
		return SegmentTypeItemEcommCategoryOpNotcontain, nil
	case "starts":
		return SegmentTypeItemEcommCategoryOpStarts, nil
	case "ends":
		return SegmentTypeItemEcommCategoryOpEnds, nil
	}
	var t SegmentTypeItemEcommCategoryOp
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemEcommCategoryOp) Ptr() *SegmentTypeItemEcommCategoryOp {
	return &s
}

var (
	segmentTypeItemEcommNumberFieldField = big.NewInt(1 << 0)
	segmentTypeItemEcommNumberFieldOp    = big.NewInt(1 << 1)
	segmentTypeItemEcommNumberFieldValue = big.NewInt(1 << 2)
)

// Segment by average spent total, number of orders, total number of products purchased, or average number of products per order.
type SegmentTypeItemEcommNumber struct {
	// Segment by average spent total, number of orders, total number of products purchased, or average number of products per order.
	Field SegmentTypeItemEcommNumberField `json:"field" url:"field"`
	// Members who have spent exactly, have not spent exactly, spent more, or spent less than the segment value.
	Op    SegmentTypeItemEcommNumberOp     `json:"op" url:"op"`
	Value *SegmentTypeItemEcommNumberValue `json:"value" url:"value"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentTypeItemEcommNumber) GetField() SegmentTypeItemEcommNumberField {
	if s == nil {
		return ""
	}
	return s.Field
}

func (s *SegmentTypeItemEcommNumber) GetOp() SegmentTypeItemEcommNumberOp {
	if s == nil {
		return ""
	}
	return s.Op
}

func (s *SegmentTypeItemEcommNumber) GetValue() *SegmentTypeItemEcommNumberValue {
	if s == nil {
		return nil
	}
	return s.Value
}

func (s *SegmentTypeItemEcommNumber) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentTypeItemEcommNumber) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetField sets the Field field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemEcommNumber) SetField(field SegmentTypeItemEcommNumberField) {
	s.Field = field
	s.require(segmentTypeItemEcommNumberFieldField)
}

// SetOp sets the Op field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemEcommNumber) SetOp(op SegmentTypeItemEcommNumberOp) {
	s.Op = op
	s.require(segmentTypeItemEcommNumberFieldOp)
}

// SetValue sets the Value field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemEcommNumber) SetValue(value *SegmentTypeItemEcommNumberValue) {
	s.Value = value
	s.require(segmentTypeItemEcommNumberFieldValue)
}

func (s *SegmentTypeItemEcommNumber) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentTypeItemEcommNumber
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentTypeItemEcommNumber(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentTypeItemEcommNumber) MarshalJSON() ([]byte, error) {
	type embed SegmentTypeItemEcommNumber
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentTypeItemEcommNumber) String() string {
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

// Segment by average spent total, number of orders, total number of products purchased, or average number of products per order.
type SegmentTypeItemEcommNumberField string

const (
	SegmentTypeItemEcommNumberFieldEcommSpentAvg SegmentTypeItemEcommNumberField = "ecomm_spent_avg"
	SegmentTypeItemEcommNumberFieldEcommOrders   SegmentTypeItemEcommNumberField = "ecomm_orders"
	SegmentTypeItemEcommNumberFieldEcommProdAll  SegmentTypeItemEcommNumberField = "ecomm_prod_all"
	SegmentTypeItemEcommNumberFieldEcommAvgOrd   SegmentTypeItemEcommNumberField = "ecomm_avg_ord"
)

func NewSegmentTypeItemEcommNumberFieldFromString(s string) (SegmentTypeItemEcommNumberField, error) {
	switch s {
	case "ecomm_spent_avg":
		return SegmentTypeItemEcommNumberFieldEcommSpentAvg, nil
	case "ecomm_orders":
		return SegmentTypeItemEcommNumberFieldEcommOrders, nil
	case "ecomm_prod_all":
		return SegmentTypeItemEcommNumberFieldEcommProdAll, nil
	case "ecomm_avg_ord":
		return SegmentTypeItemEcommNumberFieldEcommAvgOrd, nil
	}
	var t SegmentTypeItemEcommNumberField
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemEcommNumberField) Ptr() *SegmentTypeItemEcommNumberField {
	return &s
}

// Members who have spent exactly, have not spent exactly, spent more, or spent less than the segment value.
type SegmentTypeItemEcommNumberOp string

const (
	SegmentTypeItemEcommNumberOpIs      SegmentTypeItemEcommNumberOp = "is"
	SegmentTypeItemEcommNumberOpNot     SegmentTypeItemEcommNumberOp = "not"
	SegmentTypeItemEcommNumberOpGreater SegmentTypeItemEcommNumberOp = "greater"
	SegmentTypeItemEcommNumberOpLess    SegmentTypeItemEcommNumberOp = "less"
)

func NewSegmentTypeItemEcommNumberOpFromString(s string) (SegmentTypeItemEcommNumberOp, error) {
	switch s {
	case "is":
		return SegmentTypeItemEcommNumberOpIs, nil
	case "not":
		return SegmentTypeItemEcommNumberOpNot, nil
	case "greater":
		return SegmentTypeItemEcommNumberOpGreater, nil
	case "less":
		return SegmentTypeItemEcommNumberOpLess, nil
	}
	var t SegmentTypeItemEcommNumberOp
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemEcommNumberOp) Ptr() *SegmentTypeItemEcommNumberOp {
	return &s
}

type SegmentTypeItemEcommNumberValue struct {
	Double float64
	String string

	typ string
}

func (s *SegmentTypeItemEcommNumberValue) GetDouble() float64 {
	if s == nil {
		return 0
	}
	return s.Double
}

func (s *SegmentTypeItemEcommNumberValue) GetString() string {
	if s == nil {
		return ""
	}
	return s.String
}

func (s *SegmentTypeItemEcommNumberValue) UnmarshalJSON(data []byte) error {
	var valueDouble float64
	if err := json.Unmarshal(data, &valueDouble); err == nil {
		s.typ = "Double"
		s.Double = valueDouble
		return nil
	}
	var valueString string
	if err := json.Unmarshal(data, &valueString); err == nil {
		s.typ = "String"
		s.String = valueString
		return nil
	}
	return fmt.Errorf("%s cannot be deserialized as a %T", data, s)
}

func (s SegmentTypeItemEcommNumberValue) MarshalJSON() ([]byte, error) {
	if s.typ == "Double" || s.Double != 0 {
		return json.Marshal(s.Double)
	}
	if s.typ == "String" || s.String != "" {
		return json.Marshal(s.String)
	}
	return nil, fmt.Errorf("type %T does not include a non-empty union type", s)
}

type SegmentTypeItemEcommNumberValueVisitor interface {
	VisitDouble(float64) error
	VisitString(string) error
}

func (s *SegmentTypeItemEcommNumberValue) Accept(visitor SegmentTypeItemEcommNumberValueVisitor) error {
	if s.typ == "Double" || s.Double != 0 {
		return visitor.VisitDouble(s.Double)
	}
	if s.typ == "String" || s.String != "" {
		return visitor.VisitString(s.String)
	}
	return fmt.Errorf("type %T does not include a non-empty union type", s)
}

var (
	segmentTypeItemEcommPurchasedFieldField = big.NewInt(1 << 0)
	segmentTypeItemEcommPurchasedFieldOp    = big.NewInt(1 << 1)
)

// Segment by whether someone has purchased anything.
type SegmentTypeItemEcommPurchased struct {
	// Segment by whether someone has purchased anything.
	Field *SegmentTypeItemEcommPurchasedField `json:"field,omitempty" url:"field,omitempty"`
	// Members who have have ('member') or have not ('notmember') purchased.
	Op *SegmentTypeItemEcommPurchasedOp `json:"op,omitempty" url:"op,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentTypeItemEcommPurchased) GetField() *SegmentTypeItemEcommPurchasedField {
	if s == nil {
		return nil
	}
	return s.Field
}

func (s *SegmentTypeItemEcommPurchased) GetOp() *SegmentTypeItemEcommPurchasedOp {
	if s == nil {
		return nil
	}
	return s.Op
}

func (s *SegmentTypeItemEcommPurchased) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentTypeItemEcommPurchased) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetField sets the Field field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemEcommPurchased) SetField(field *SegmentTypeItemEcommPurchasedField) {
	s.Field = field
	s.require(segmentTypeItemEcommPurchasedFieldField)
}

// SetOp sets the Op field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemEcommPurchased) SetOp(op *SegmentTypeItemEcommPurchasedOp) {
	s.Op = op
	s.require(segmentTypeItemEcommPurchasedFieldOp)
}

func (s *SegmentTypeItemEcommPurchased) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentTypeItemEcommPurchased
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentTypeItemEcommPurchased(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentTypeItemEcommPurchased) MarshalJSON() ([]byte, error) {
	type embed SegmentTypeItemEcommPurchased
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentTypeItemEcommPurchased) String() string {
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

// Segment by whether someone has purchased anything.
type SegmentTypeItemEcommPurchasedField string

const (
	SegmentTypeItemEcommPurchasedFieldEcommPurchased SegmentTypeItemEcommPurchasedField = "ecomm_purchased"
)

func NewSegmentTypeItemEcommPurchasedFieldFromString(s string) (SegmentTypeItemEcommPurchasedField, error) {
	switch s {
	case "ecomm_purchased":
		return SegmentTypeItemEcommPurchasedFieldEcommPurchased, nil
	}
	var t SegmentTypeItemEcommPurchasedField
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemEcommPurchasedField) Ptr() *SegmentTypeItemEcommPurchasedField {
	return &s
}

// Members who have have ('member') or have not ('notmember') purchased.
type SegmentTypeItemEcommPurchasedOp string

const (
	SegmentTypeItemEcommPurchasedOpMember    SegmentTypeItemEcommPurchasedOp = "member"
	SegmentTypeItemEcommPurchasedOpNotmember SegmentTypeItemEcommPurchasedOp = "notmember"
)

func NewSegmentTypeItemEcommPurchasedOpFromString(s string) (SegmentTypeItemEcommPurchasedOp, error) {
	switch s {
	case "member":
		return SegmentTypeItemEcommPurchasedOpMember, nil
	case "notmember":
		return SegmentTypeItemEcommPurchasedOpNotmember, nil
	}
	var t SegmentTypeItemEcommPurchasedOp
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemEcommPurchasedOp) Ptr() *SegmentTypeItemEcommPurchasedOp {
	return &s
}

var (
	segmentTypeItemEcommSpentFieldField = big.NewInt(1 << 0)
	segmentTypeItemEcommSpentFieldOp    = big.NewInt(1 << 1)
	segmentTypeItemEcommSpentFieldValue = big.NewInt(1 << 2)
)

// Segment by amount spent on a single order or across all orders.
type SegmentTypeItemEcommSpent struct {
	// Segment by amount spent on a single order or across all orders.
	Field *SegmentTypeItemEcommSpentField `json:"field,omitempty" url:"field,omitempty"`
	// Members who have spent 'more' or 'less' than then specified value.
	Op    *SegmentTypeItemEcommSpentOp    `json:"op,omitempty" url:"op,omitempty"`
	Value *SegmentTypeItemEcommSpentValue `json:"value,omitempty" url:"value,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentTypeItemEcommSpent) GetField() *SegmentTypeItemEcommSpentField {
	if s == nil {
		return nil
	}
	return s.Field
}

func (s *SegmentTypeItemEcommSpent) GetOp() *SegmentTypeItemEcommSpentOp {
	if s == nil {
		return nil
	}
	return s.Op
}

func (s *SegmentTypeItemEcommSpent) GetValue() *SegmentTypeItemEcommSpentValue {
	if s == nil {
		return nil
	}
	return s.Value
}

func (s *SegmentTypeItemEcommSpent) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentTypeItemEcommSpent) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetField sets the Field field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemEcommSpent) SetField(field *SegmentTypeItemEcommSpentField) {
	s.Field = field
	s.require(segmentTypeItemEcommSpentFieldField)
}

// SetOp sets the Op field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemEcommSpent) SetOp(op *SegmentTypeItemEcommSpentOp) {
	s.Op = op
	s.require(segmentTypeItemEcommSpentFieldOp)
}

// SetValue sets the Value field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemEcommSpent) SetValue(value *SegmentTypeItemEcommSpentValue) {
	s.Value = value
	s.require(segmentTypeItemEcommSpentFieldValue)
}

func (s *SegmentTypeItemEcommSpent) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentTypeItemEcommSpent
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentTypeItemEcommSpent(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentTypeItemEcommSpent) MarshalJSON() ([]byte, error) {
	type embed SegmentTypeItemEcommSpent
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentTypeItemEcommSpent) String() string {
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

// Segment by amount spent on a single order or across all orders.
type SegmentTypeItemEcommSpentField string

const (
	SegmentTypeItemEcommSpentFieldEcommSpentOne SegmentTypeItemEcommSpentField = "ecomm_spent_one"
	SegmentTypeItemEcommSpentFieldEcommSpentAll SegmentTypeItemEcommSpentField = "ecomm_spent_all"
)

func NewSegmentTypeItemEcommSpentFieldFromString(s string) (SegmentTypeItemEcommSpentField, error) {
	switch s {
	case "ecomm_spent_one":
		return SegmentTypeItemEcommSpentFieldEcommSpentOne, nil
	case "ecomm_spent_all":
		return SegmentTypeItemEcommSpentFieldEcommSpentAll, nil
	}
	var t SegmentTypeItemEcommSpentField
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemEcommSpentField) Ptr() *SegmentTypeItemEcommSpentField {
	return &s
}

// Members who have spent 'more' or 'less' than then specified value.
type SegmentTypeItemEcommSpentOp string

const (
	SegmentTypeItemEcommSpentOpGreater SegmentTypeItemEcommSpentOp = "greater"
	SegmentTypeItemEcommSpentOpLess    SegmentTypeItemEcommSpentOp = "less"
)

func NewSegmentTypeItemEcommSpentOpFromString(s string) (SegmentTypeItemEcommSpentOp, error) {
	switch s {
	case "greater":
		return SegmentTypeItemEcommSpentOpGreater, nil
	case "less":
		return SegmentTypeItemEcommSpentOpLess, nil
	}
	var t SegmentTypeItemEcommSpentOp
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemEcommSpentOp) Ptr() *SegmentTypeItemEcommSpentOp {
	return &s
}

type SegmentTypeItemEcommSpentValue struct {
	Double float64
	String string

	typ string
}

func (s *SegmentTypeItemEcommSpentValue) GetDouble() float64 {
	if s == nil {
		return 0
	}
	return s.Double
}

func (s *SegmentTypeItemEcommSpentValue) GetString() string {
	if s == nil {
		return ""
	}
	return s.String
}

func (s *SegmentTypeItemEcommSpentValue) UnmarshalJSON(data []byte) error {
	var valueDouble float64
	if err := json.Unmarshal(data, &valueDouble); err == nil {
		s.typ = "Double"
		s.Double = valueDouble
		return nil
	}
	var valueString string
	if err := json.Unmarshal(data, &valueString); err == nil {
		s.typ = "String"
		s.String = valueString
		return nil
	}
	return fmt.Errorf("%s cannot be deserialized as a %T", data, s)
}

func (s SegmentTypeItemEcommSpentValue) MarshalJSON() ([]byte, error) {
	if s.typ == "Double" || s.Double != 0 {
		return json.Marshal(s.Double)
	}
	if s.typ == "String" || s.String != "" {
		return json.Marshal(s.String)
	}
	return nil, fmt.Errorf("type %T does not include a non-empty union type", s)
}

type SegmentTypeItemEcommSpentValueVisitor interface {
	VisitDouble(float64) error
	VisitString(string) error
}

func (s *SegmentTypeItemEcommSpentValue) Accept(visitor SegmentTypeItemEcommSpentValueVisitor) error {
	if s.typ == "Double" || s.Double != 0 {
		return visitor.VisitDouble(s.Double)
	}
	if s.typ == "String" || s.String != "" {
		return visitor.VisitString(s.String)
	}
	return fmt.Errorf("type %T does not include a non-empty union type", s)
}

var (
	segmentTypeItemEcommStoreFieldField = big.NewInt(1 << 0)
	segmentTypeItemEcommStoreFieldOp    = big.NewInt(1 << 1)
	segmentTypeItemEcommStoreFieldValue = big.NewInt(1 << 2)
)

// Segment by purchases from a specific store.
type SegmentTypeItemEcommStore struct {
	// Segment by purchases from a specific store.
	Field *SegmentTypeItemEcommStoreField `json:"field,omitempty" url:"field,omitempty"`
	// Members who have or have not purchased from a specific store.
	Op *SegmentTypeItemEcommStoreOp `json:"op,omitempty" url:"op,omitempty"`
	// The store id to segment against.
	Value *string `json:"value,omitempty" url:"value,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentTypeItemEcommStore) GetField() *SegmentTypeItemEcommStoreField {
	if s == nil {
		return nil
	}
	return s.Field
}

func (s *SegmentTypeItemEcommStore) GetOp() *SegmentTypeItemEcommStoreOp {
	if s == nil {
		return nil
	}
	return s.Op
}

func (s *SegmentTypeItemEcommStore) GetValue() *string {
	if s == nil {
		return nil
	}
	return s.Value
}

func (s *SegmentTypeItemEcommStore) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentTypeItemEcommStore) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetField sets the Field field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemEcommStore) SetField(field *SegmentTypeItemEcommStoreField) {
	s.Field = field
	s.require(segmentTypeItemEcommStoreFieldField)
}

// SetOp sets the Op field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemEcommStore) SetOp(op *SegmentTypeItemEcommStoreOp) {
	s.Op = op
	s.require(segmentTypeItemEcommStoreFieldOp)
}

// SetValue sets the Value field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemEcommStore) SetValue(value *string) {
	s.Value = value
	s.require(segmentTypeItemEcommStoreFieldValue)
}

func (s *SegmentTypeItemEcommStore) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentTypeItemEcommStore
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentTypeItemEcommStore(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentTypeItemEcommStore) MarshalJSON() ([]byte, error) {
	type embed SegmentTypeItemEcommStore
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentTypeItemEcommStore) String() string {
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

// Segment by purchases from a specific store.
type SegmentTypeItemEcommStoreField string

const (
	SegmentTypeItemEcommStoreFieldEcommStore SegmentTypeItemEcommStoreField = "ecomm_store"
)

func NewSegmentTypeItemEcommStoreFieldFromString(s string) (SegmentTypeItemEcommStoreField, error) {
	switch s {
	case "ecomm_store":
		return SegmentTypeItemEcommStoreFieldEcommStore, nil
	}
	var t SegmentTypeItemEcommStoreField
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemEcommStoreField) Ptr() *SegmentTypeItemEcommStoreField {
	return &s
}

// Members who have or have not purchased from a specific store.
type SegmentTypeItemEcommStoreOp string

const (
	SegmentTypeItemEcommStoreOpIs  SegmentTypeItemEcommStoreOp = "is"
	SegmentTypeItemEcommStoreOpNot SegmentTypeItemEcommStoreOp = "not"
)

func NewSegmentTypeItemEcommStoreOpFromString(s string) (SegmentTypeItemEcommStoreOp, error) {
	switch s {
	case "is":
		return SegmentTypeItemEcommStoreOpIs, nil
	case "not":
		return SegmentTypeItemEcommStoreOpNot, nil
	}
	var t SegmentTypeItemEcommStoreOp
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemEcommStoreOp) Ptr() *SegmentTypeItemEcommStoreOp {
	return &s
}

var (
	segmentTypeItemEmailAddressFieldField = big.NewInt(1 << 0)
	segmentTypeItemEmailAddressFieldOp    = big.NewInt(1 << 1)
	segmentTypeItemEmailAddressFieldValue = big.NewInt(1 << 2)
)

// Segment by email address.
type SegmentTypeItemEmailAddress struct {
	// Segmenting based off of a subscriber's email address.
	Field SegmentTypeItemEmailAddressField `json:"field" url:"field"`
	// Whether the email address is/not exactly, contains/doesn't contain, starts/ends with a string.
	Op SegmentTypeItemEmailAddressOp `json:"op" url:"op"`
	// The value to compare the email against.
	Value *string `json:"value,omitempty" url:"value,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentTypeItemEmailAddress) GetField() SegmentTypeItemEmailAddressField {
	if s == nil {
		return ""
	}
	return s.Field
}

func (s *SegmentTypeItemEmailAddress) GetOp() SegmentTypeItemEmailAddressOp {
	if s == nil {
		return ""
	}
	return s.Op
}

func (s *SegmentTypeItemEmailAddress) GetValue() *string {
	if s == nil {
		return nil
	}
	return s.Value
}

func (s *SegmentTypeItemEmailAddress) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentTypeItemEmailAddress) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetField sets the Field field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemEmailAddress) SetField(field SegmentTypeItemEmailAddressField) {
	s.Field = field
	s.require(segmentTypeItemEmailAddressFieldField)
}

// SetOp sets the Op field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemEmailAddress) SetOp(op SegmentTypeItemEmailAddressOp) {
	s.Op = op
	s.require(segmentTypeItemEmailAddressFieldOp)
}

// SetValue sets the Value field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemEmailAddress) SetValue(value *string) {
	s.Value = value
	s.require(segmentTypeItemEmailAddressFieldValue)
}

func (s *SegmentTypeItemEmailAddress) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentTypeItemEmailAddress
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentTypeItemEmailAddress(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentTypeItemEmailAddress) MarshalJSON() ([]byte, error) {
	type embed SegmentTypeItemEmailAddress
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentTypeItemEmailAddress) String() string {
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

// Segmenting based off of a subscriber's email address.
type SegmentTypeItemEmailAddressField string

const (
	SegmentTypeItemEmailAddressFieldMerge0 SegmentTypeItemEmailAddressField = "merge0"
	SegmentTypeItemEmailAddressFieldEmail  SegmentTypeItemEmailAddressField = "EMAIL"
)

func NewSegmentTypeItemEmailAddressFieldFromString(s string) (SegmentTypeItemEmailAddressField, error) {
	switch s {
	case "merge0":
		return SegmentTypeItemEmailAddressFieldMerge0, nil
	case "EMAIL":
		return SegmentTypeItemEmailAddressFieldEmail, nil
	}
	var t SegmentTypeItemEmailAddressField
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemEmailAddressField) Ptr() *SegmentTypeItemEmailAddressField {
	return &s
}

// Whether the email address is/not exactly, contains/doesn't contain, starts/ends with a string.
type SegmentTypeItemEmailAddressOp string

const (
	SegmentTypeItemEmailAddressOpIs         SegmentTypeItemEmailAddressOp = "is"
	SegmentTypeItemEmailAddressOpNot        SegmentTypeItemEmailAddressOp = "not"
	SegmentTypeItemEmailAddressOpContains   SegmentTypeItemEmailAddressOp = "contains"
	SegmentTypeItemEmailAddressOpNotcontain SegmentTypeItemEmailAddressOp = "notcontain"
	SegmentTypeItemEmailAddressOpStarts     SegmentTypeItemEmailAddressOp = "starts"
	SegmentTypeItemEmailAddressOpEnds       SegmentTypeItemEmailAddressOp = "ends"
	SegmentTypeItemEmailAddressOpGreater    SegmentTypeItemEmailAddressOp = "greater"
	SegmentTypeItemEmailAddressOpLess       SegmentTypeItemEmailAddressOp = "less"
)

func NewSegmentTypeItemEmailAddressOpFromString(s string) (SegmentTypeItemEmailAddressOp, error) {
	switch s {
	case "is":
		return SegmentTypeItemEmailAddressOpIs, nil
	case "not":
		return SegmentTypeItemEmailAddressOpNot, nil
	case "contains":
		return SegmentTypeItemEmailAddressOpContains, nil
	case "notcontain":
		return SegmentTypeItemEmailAddressOpNotcontain, nil
	case "starts":
		return SegmentTypeItemEmailAddressOpStarts, nil
	case "ends":
		return SegmentTypeItemEmailAddressOpEnds, nil
	case "greater":
		return SegmentTypeItemEmailAddressOpGreater, nil
	case "less":
		return SegmentTypeItemEmailAddressOpLess, nil
	}
	var t SegmentTypeItemEmailAddressOp
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemEmailAddressOp) Ptr() *SegmentTypeItemEmailAddressOp {
	return &s
}

var (
	segmentTypeItemEmailClientFieldField = big.NewInt(1 << 0)
	segmentTypeItemEmailClientFieldOp    = big.NewInt(1 << 1)
	segmentTypeItemEmailClientFieldValue = big.NewInt(1 << 2)
)

// Segment by use of a particular email client.
type SegmentTypeItemEmailClient struct {
	// Segment by use of a particular email client.
	Field SegmentTypeItemEmailClientField `json:"field" url:"field"`
	// The operation to determine whether we select clients that match the value, or clients that do not match the value.
	Op SegmentTypeItemEmailClientOp `json:"op" url:"op"`
	// The name of the email client.
	Value string `json:"value" url:"value"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentTypeItemEmailClient) GetField() SegmentTypeItemEmailClientField {
	if s == nil {
		return ""
	}
	return s.Field
}

func (s *SegmentTypeItemEmailClient) GetOp() SegmentTypeItemEmailClientOp {
	if s == nil {
		return ""
	}
	return s.Op
}

func (s *SegmentTypeItemEmailClient) GetValue() string {
	if s == nil {
		return ""
	}
	return s.Value
}

func (s *SegmentTypeItemEmailClient) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentTypeItemEmailClient) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetField sets the Field field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemEmailClient) SetField(field SegmentTypeItemEmailClientField) {
	s.Field = field
	s.require(segmentTypeItemEmailClientFieldField)
}

// SetOp sets the Op field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemEmailClient) SetOp(op SegmentTypeItemEmailClientOp) {
	s.Op = op
	s.require(segmentTypeItemEmailClientFieldOp)
}

// SetValue sets the Value field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemEmailClient) SetValue(value string) {
	s.Value = value
	s.require(segmentTypeItemEmailClientFieldValue)
}

func (s *SegmentTypeItemEmailClient) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentTypeItemEmailClient
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentTypeItemEmailClient(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentTypeItemEmailClient) MarshalJSON() ([]byte, error) {
	type embed SegmentTypeItemEmailClient
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentTypeItemEmailClient) String() string {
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

// Segment by use of a particular email client.
type SegmentTypeItemEmailClientField string

const (
	SegmentTypeItemEmailClientFieldEmailClient SegmentTypeItemEmailClientField = "email_client"
)

func NewSegmentTypeItemEmailClientFieldFromString(s string) (SegmentTypeItemEmailClientField, error) {
	switch s {
	case "email_client":
		return SegmentTypeItemEmailClientFieldEmailClient, nil
	}
	var t SegmentTypeItemEmailClientField
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemEmailClientField) Ptr() *SegmentTypeItemEmailClientField {
	return &s
}

// The operation to determine whether we select clients that match the value, or clients that do not match the value.
type SegmentTypeItemEmailClientOp string

const (
	SegmentTypeItemEmailClientOpClientIs  SegmentTypeItemEmailClientOp = "client_is"
	SegmentTypeItemEmailClientOpClientNot SegmentTypeItemEmailClientOp = "client_not"
)

func NewSegmentTypeItemEmailClientOpFromString(s string) (SegmentTypeItemEmailClientOp, error) {
	switch s {
	case "client_is":
		return SegmentTypeItemEmailClientOpClientIs, nil
	case "client_not":
		return SegmentTypeItemEmailClientOpClientNot, nil
	}
	var t SegmentTypeItemEmailClientOp
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemEmailClientOp) Ptr() *SegmentTypeItemEmailClientOp {
	return &s
}

var (
	segmentTypeItemFuzzySegmentFieldField = big.NewInt(1 << 0)
	segmentTypeItemFuzzySegmentFieldOp    = big.NewInt(1 << 1)
	segmentTypeItemFuzzySegmentFieldValue = big.NewInt(1 << 2)
)

// Segment by similar subscribers.
type SegmentTypeItemFuzzySegment struct {
	// Segment by similar subscribers.
	Field SegmentTypeItemFuzzySegmentField `json:"field" url:"field"`
	// Members who are/are not apart of a 'similar subscribers' segment.
	Op    SegmentTypeItemFuzzySegmentOp     `json:"op" url:"op"`
	Value *SegmentTypeItemFuzzySegmentValue `json:"value" url:"value"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentTypeItemFuzzySegment) GetField() SegmentTypeItemFuzzySegmentField {
	if s == nil {
		return ""
	}
	return s.Field
}

func (s *SegmentTypeItemFuzzySegment) GetOp() SegmentTypeItemFuzzySegmentOp {
	if s == nil {
		return ""
	}
	return s.Op
}

func (s *SegmentTypeItemFuzzySegment) GetValue() *SegmentTypeItemFuzzySegmentValue {
	if s == nil {
		return nil
	}
	return s.Value
}

func (s *SegmentTypeItemFuzzySegment) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentTypeItemFuzzySegment) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetField sets the Field field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemFuzzySegment) SetField(field SegmentTypeItemFuzzySegmentField) {
	s.Field = field
	s.require(segmentTypeItemFuzzySegmentFieldField)
}

// SetOp sets the Op field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemFuzzySegment) SetOp(op SegmentTypeItemFuzzySegmentOp) {
	s.Op = op
	s.require(segmentTypeItemFuzzySegmentFieldOp)
}

// SetValue sets the Value field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemFuzzySegment) SetValue(value *SegmentTypeItemFuzzySegmentValue) {
	s.Value = value
	s.require(segmentTypeItemFuzzySegmentFieldValue)
}

func (s *SegmentTypeItemFuzzySegment) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentTypeItemFuzzySegment
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentTypeItemFuzzySegment(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentTypeItemFuzzySegment) MarshalJSON() ([]byte, error) {
	type embed SegmentTypeItemFuzzySegment
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentTypeItemFuzzySegment) String() string {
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

// Segment by similar subscribers.
type SegmentTypeItemFuzzySegmentField string

const (
	SegmentTypeItemFuzzySegmentFieldFuzzySegment SegmentTypeItemFuzzySegmentField = "fuzzy_segment"
)

func NewSegmentTypeItemFuzzySegmentFieldFromString(s string) (SegmentTypeItemFuzzySegmentField, error) {
	switch s {
	case "fuzzy_segment":
		return SegmentTypeItemFuzzySegmentFieldFuzzySegment, nil
	}
	var t SegmentTypeItemFuzzySegmentField
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemFuzzySegmentField) Ptr() *SegmentTypeItemFuzzySegmentField {
	return &s
}

// Members who are/are not apart of a 'similar subscribers' segment.
type SegmentTypeItemFuzzySegmentOp string

const (
	SegmentTypeItemFuzzySegmentOpFuzzyIs  SegmentTypeItemFuzzySegmentOp = "fuzzy_is"
	SegmentTypeItemFuzzySegmentOpFuzzyNot SegmentTypeItemFuzzySegmentOp = "fuzzy_not"
)

func NewSegmentTypeItemFuzzySegmentOpFromString(s string) (SegmentTypeItemFuzzySegmentOp, error) {
	switch s {
	case "fuzzy_is":
		return SegmentTypeItemFuzzySegmentOpFuzzyIs, nil
	case "fuzzy_not":
		return SegmentTypeItemFuzzySegmentOpFuzzyNot, nil
	}
	var t SegmentTypeItemFuzzySegmentOp
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemFuzzySegmentOp) Ptr() *SegmentTypeItemFuzzySegmentOp {
	return &s
}

type SegmentTypeItemFuzzySegmentValue struct {
	Double float64
	String string

	typ string
}

func (s *SegmentTypeItemFuzzySegmentValue) GetDouble() float64 {
	if s == nil {
		return 0
	}
	return s.Double
}

func (s *SegmentTypeItemFuzzySegmentValue) GetString() string {
	if s == nil {
		return ""
	}
	return s.String
}

func (s *SegmentTypeItemFuzzySegmentValue) UnmarshalJSON(data []byte) error {
	var valueDouble float64
	if err := json.Unmarshal(data, &valueDouble); err == nil {
		s.typ = "Double"
		s.Double = valueDouble
		return nil
	}
	var valueString string
	if err := json.Unmarshal(data, &valueString); err == nil {
		s.typ = "String"
		s.String = valueString
		return nil
	}
	return fmt.Errorf("%s cannot be deserialized as a %T", data, s)
}

func (s SegmentTypeItemFuzzySegmentValue) MarshalJSON() ([]byte, error) {
	if s.typ == "Double" || s.Double != 0 {
		return json.Marshal(s.Double)
	}
	if s.typ == "String" || s.String != "" {
		return json.Marshal(s.String)
	}
	return nil, fmt.Errorf("type %T does not include a non-empty union type", s)
}

type SegmentTypeItemFuzzySegmentValueVisitor interface {
	VisitDouble(float64) error
	VisitString(string) error
}

func (s *SegmentTypeItemFuzzySegmentValue) Accept(visitor SegmentTypeItemFuzzySegmentValueVisitor) error {
	if s.typ == "Double" || s.Double != 0 {
		return visitor.VisitDouble(s.Double)
	}
	if s.typ == "String" || s.String != "" {
		return visitor.VisitString(s.String)
	}
	return fmt.Errorf("type %T does not include a non-empty union type", s)
}

var (
	segmentTypeItemGoalActivityFieldField = big.NewInt(1 << 0)
	segmentTypeItemGoalActivityFieldOp    = big.NewInt(1 << 1)
	segmentTypeItemGoalActivityFieldValue = big.NewInt(1 << 2)
)

// Segment by Goal activity.
type SegmentTypeItemGoalActivity struct {
	// Segment by Goal activity.
	Field SegmentTypeItemGoalActivityField `json:"field" url:"field"`
	// Whether the website URL is/not exactly, contains/doesn't contain, starts with/ends with a string.
	Op SegmentTypeItemGoalActivityOp `json:"op" url:"op"`
	// The URL to check Goal activity against.
	Value string `json:"value" url:"value"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentTypeItemGoalActivity) GetField() SegmentTypeItemGoalActivityField {
	if s == nil {
		return ""
	}
	return s.Field
}

func (s *SegmentTypeItemGoalActivity) GetOp() SegmentTypeItemGoalActivityOp {
	if s == nil {
		return ""
	}
	return s.Op
}

func (s *SegmentTypeItemGoalActivity) GetValue() string {
	if s == nil {
		return ""
	}
	return s.Value
}

func (s *SegmentTypeItemGoalActivity) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentTypeItemGoalActivity) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetField sets the Field field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemGoalActivity) SetField(field SegmentTypeItemGoalActivityField) {
	s.Field = field
	s.require(segmentTypeItemGoalActivityFieldField)
}

// SetOp sets the Op field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemGoalActivity) SetOp(op SegmentTypeItemGoalActivityOp) {
	s.Op = op
	s.require(segmentTypeItemGoalActivityFieldOp)
}

// SetValue sets the Value field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemGoalActivity) SetValue(value string) {
	s.Value = value
	s.require(segmentTypeItemGoalActivityFieldValue)
}

func (s *SegmentTypeItemGoalActivity) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentTypeItemGoalActivity
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentTypeItemGoalActivity(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentTypeItemGoalActivity) MarshalJSON() ([]byte, error) {
	type embed SegmentTypeItemGoalActivity
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentTypeItemGoalActivity) String() string {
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

// Segment by Goal activity.
type SegmentTypeItemGoalActivityField string

const (
	SegmentTypeItemGoalActivityFieldGoal SegmentTypeItemGoalActivityField = "goal"
)

func NewSegmentTypeItemGoalActivityFieldFromString(s string) (SegmentTypeItemGoalActivityField, error) {
	switch s {
	case "goal":
		return SegmentTypeItemGoalActivityFieldGoal, nil
	}
	var t SegmentTypeItemGoalActivityField
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemGoalActivityField) Ptr() *SegmentTypeItemGoalActivityField {
	return &s
}

// Whether the website URL is/not exactly, contains/doesn't contain, starts with/ends with a string.
type SegmentTypeItemGoalActivityOp string

const (
	SegmentTypeItemGoalActivityOpIs             SegmentTypeItemGoalActivityOp = "is"
	SegmentTypeItemGoalActivityOpGoalNot        SegmentTypeItemGoalActivityOp = "goal_not"
	SegmentTypeItemGoalActivityOpContains       SegmentTypeItemGoalActivityOp = "contains"
	SegmentTypeItemGoalActivityOpGoalNotcontain SegmentTypeItemGoalActivityOp = "goal_notcontain"
	SegmentTypeItemGoalActivityOpStarts         SegmentTypeItemGoalActivityOp = "starts"
	SegmentTypeItemGoalActivityOpEnds           SegmentTypeItemGoalActivityOp = "ends"
)

func NewSegmentTypeItemGoalActivityOpFromString(s string) (SegmentTypeItemGoalActivityOp, error) {
	switch s {
	case "is":
		return SegmentTypeItemGoalActivityOpIs, nil
	case "goal_not":
		return SegmentTypeItemGoalActivityOpGoalNot, nil
	case "contains":
		return SegmentTypeItemGoalActivityOpContains, nil
	case "goal_notcontain":
		return SegmentTypeItemGoalActivityOpGoalNotcontain, nil
	case "starts":
		return SegmentTypeItemGoalActivityOpStarts, nil
	case "ends":
		return SegmentTypeItemGoalActivityOpEnds, nil
	}
	var t SegmentTypeItemGoalActivityOp
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemGoalActivityOp) Ptr() *SegmentTypeItemGoalActivityOp {
	return &s
}

var (
	segmentTypeItemGoalTimestampFieldField = big.NewInt(1 << 0)
	segmentTypeItemGoalTimestampFieldOp    = big.NewInt(1 << 1)
	segmentTypeItemGoalTimestampFieldValue = big.NewInt(1 << 2)
)

// Segment by most recent interaction with a website.
type SegmentTypeItemGoalTimestamp struct {
	// Segment by most recent interaction with a website.
	Field SegmentTypeItemGoalTimestampField `json:"field" url:"field"`
	// Whether the website activity happened after, before, or at a given timestamp.
	Op SegmentTypeItemGoalTimestampOp `json:"op" url:"op"`
	// The date to check Goal activity against.
	Value string `json:"value" url:"value"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentTypeItemGoalTimestamp) GetField() SegmentTypeItemGoalTimestampField {
	if s == nil {
		return ""
	}
	return s.Field
}

func (s *SegmentTypeItemGoalTimestamp) GetOp() SegmentTypeItemGoalTimestampOp {
	if s == nil {
		return ""
	}
	return s.Op
}

func (s *SegmentTypeItemGoalTimestamp) GetValue() string {
	if s == nil {
		return ""
	}
	return s.Value
}

func (s *SegmentTypeItemGoalTimestamp) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentTypeItemGoalTimestamp) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetField sets the Field field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemGoalTimestamp) SetField(field SegmentTypeItemGoalTimestampField) {
	s.Field = field
	s.require(segmentTypeItemGoalTimestampFieldField)
}

// SetOp sets the Op field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemGoalTimestamp) SetOp(op SegmentTypeItemGoalTimestampOp) {
	s.Op = op
	s.require(segmentTypeItemGoalTimestampFieldOp)
}

// SetValue sets the Value field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemGoalTimestamp) SetValue(value string) {
	s.Value = value
	s.require(segmentTypeItemGoalTimestampFieldValue)
}

func (s *SegmentTypeItemGoalTimestamp) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentTypeItemGoalTimestamp
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentTypeItemGoalTimestamp(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentTypeItemGoalTimestamp) MarshalJSON() ([]byte, error) {
	type embed SegmentTypeItemGoalTimestamp
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentTypeItemGoalTimestamp) String() string {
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

// Segment by most recent interaction with a website.
type SegmentTypeItemGoalTimestampField string

const (
	SegmentTypeItemGoalTimestampFieldGoalLastVisited SegmentTypeItemGoalTimestampField = "goal_last_visited"
)

func NewSegmentTypeItemGoalTimestampFieldFromString(s string) (SegmentTypeItemGoalTimestampField, error) {
	switch s {
	case "goal_last_visited":
		return SegmentTypeItemGoalTimestampFieldGoalLastVisited, nil
	}
	var t SegmentTypeItemGoalTimestampField
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemGoalTimestampField) Ptr() *SegmentTypeItemGoalTimestampField {
	return &s
}

// Whether the website activity happened after, before, or at a given timestamp.
type SegmentTypeItemGoalTimestampOp string

const (
	SegmentTypeItemGoalTimestampOpGreater SegmentTypeItemGoalTimestampOp = "greater"
	SegmentTypeItemGoalTimestampOpLess    SegmentTypeItemGoalTimestampOp = "less"
	SegmentTypeItemGoalTimestampOpIs      SegmentTypeItemGoalTimestampOp = "is"
)

func NewSegmentTypeItemGoalTimestampOpFromString(s string) (SegmentTypeItemGoalTimestampOp, error) {
	switch s {
	case "greater":
		return SegmentTypeItemGoalTimestampOpGreater, nil
	case "less":
		return SegmentTypeItemGoalTimestampOpLess, nil
	case "is":
		return SegmentTypeItemGoalTimestampOpIs, nil
	}
	var t SegmentTypeItemGoalTimestampOp
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemGoalTimestampOp) Ptr() *SegmentTypeItemGoalTimestampOp {
	return &s
}

var (
	segmentTypeItemInterestsFieldField = big.NewInt(1 << 0)
	segmentTypeItemInterestsFieldOp    = big.NewInt(1 << 1)
	segmentTypeItemInterestsFieldValue = big.NewInt(1 << 2)
)

// Segment by an interest group merge field.
type SegmentTypeItemInterests struct {
	// Segmenting based on interest group information. This should start with 'interests-' followed by the grouping id. Ex. 'interests-123'.
	Field *string `json:"field,omitempty" url:"field,omitempty"`
	// Whether the member is a part of one, all, or none of the groups.
	Op *SegmentTypeItemInterestsOp `json:"op,omitempty" url:"op,omitempty"`
	// An array containing strings, each representing a group id.
	Value []string `json:"value,omitempty" url:"value,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentTypeItemInterests) GetField() *string {
	if s == nil {
		return nil
	}
	return s.Field
}

func (s *SegmentTypeItemInterests) GetOp() *SegmentTypeItemInterestsOp {
	if s == nil {
		return nil
	}
	return s.Op
}

func (s *SegmentTypeItemInterests) GetValue() []string {
	if s == nil {
		return nil
	}
	return s.Value
}

func (s *SegmentTypeItemInterests) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentTypeItemInterests) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetField sets the Field field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemInterests) SetField(field *string) {
	s.Field = field
	s.require(segmentTypeItemInterestsFieldField)
}

// SetOp sets the Op field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemInterests) SetOp(op *SegmentTypeItemInterestsOp) {
	s.Op = op
	s.require(segmentTypeItemInterestsFieldOp)
}

// SetValue sets the Value field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemInterests) SetValue(value []string) {
	s.Value = value
	s.require(segmentTypeItemInterestsFieldValue)
}

func (s *SegmentTypeItemInterests) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentTypeItemInterests
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentTypeItemInterests(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentTypeItemInterests) MarshalJSON() ([]byte, error) {
	type embed SegmentTypeItemInterests
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentTypeItemInterests) String() string {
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

// Whether the member is a part of one, all, or none of the groups.
type SegmentTypeItemInterestsOp string

const (
	SegmentTypeItemInterestsOpInterestcontains    SegmentTypeItemInterestsOp = "interestcontains"
	SegmentTypeItemInterestsOpInterestcontainsall SegmentTypeItemInterestsOp = "interestcontainsall"
	SegmentTypeItemInterestsOpInterestnotcontains SegmentTypeItemInterestsOp = "interestnotcontains"
)

func NewSegmentTypeItemInterestsOpFromString(s string) (SegmentTypeItemInterestsOp, error) {
	switch s {
	case "interestcontains":
		return SegmentTypeItemInterestsOpInterestcontains, nil
	case "interestcontainsall":
		return SegmentTypeItemInterestsOpInterestcontainsall, nil
	case "interestnotcontains":
		return SegmentTypeItemInterestsOpInterestnotcontains, nil
	}
	var t SegmentTypeItemInterestsOp
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemInterestsOp) Ptr() *SegmentTypeItemInterestsOp {
	return &s
}

var (
	segmentTypeItemIPGeoCountryStateFieldField = big.NewInt(1 << 0)
	segmentTypeItemIPGeoCountryStateFieldOp    = big.NewInt(1 << 1)
	segmentTypeItemIPGeoCountryStateFieldValue = big.NewInt(1 << 2)
)

// Segment by a specific country or US state.
type SegmentTypeItemIPGeoCountryState struct {
	// Segmenting subscribers who are within a specific location.
	Field SegmentTypeItemIPGeoCountryStateField `json:"field" url:"field"`
	// Segment members who are within a specific country or US state.
	Op SegmentTypeItemIPGeoCountryStateOp `json:"op" url:"op"`
	// The two-letter country code or US state abbreviation.
	Value string `json:"value" url:"value"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentTypeItemIPGeoCountryState) GetField() SegmentTypeItemIPGeoCountryStateField {
	if s == nil {
		return ""
	}
	return s.Field
}

func (s *SegmentTypeItemIPGeoCountryState) GetOp() SegmentTypeItemIPGeoCountryStateOp {
	if s == nil {
		return ""
	}
	return s.Op
}

func (s *SegmentTypeItemIPGeoCountryState) GetValue() string {
	if s == nil {
		return ""
	}
	return s.Value
}

func (s *SegmentTypeItemIPGeoCountryState) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentTypeItemIPGeoCountryState) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetField sets the Field field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemIPGeoCountryState) SetField(field SegmentTypeItemIPGeoCountryStateField) {
	s.Field = field
	s.require(segmentTypeItemIPGeoCountryStateFieldField)
}

// SetOp sets the Op field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemIPGeoCountryState) SetOp(op SegmentTypeItemIPGeoCountryStateOp) {
	s.Op = op
	s.require(segmentTypeItemIPGeoCountryStateFieldOp)
}

// SetValue sets the Value field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemIPGeoCountryState) SetValue(value string) {
	s.Value = value
	s.require(segmentTypeItemIPGeoCountryStateFieldValue)
}

func (s *SegmentTypeItemIPGeoCountryState) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentTypeItemIPGeoCountryState
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentTypeItemIPGeoCountryState(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentTypeItemIPGeoCountryState) MarshalJSON() ([]byte, error) {
	type embed SegmentTypeItemIPGeoCountryState
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentTypeItemIPGeoCountryState) String() string {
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

// Segmenting subscribers who are within a specific location.
type SegmentTypeItemIPGeoCountryStateField string

const (
	SegmentTypeItemIPGeoCountryStateFieldIpgeo SegmentTypeItemIPGeoCountryStateField = "ipgeo"
)

func NewSegmentTypeItemIPGeoCountryStateFieldFromString(s string) (SegmentTypeItemIPGeoCountryStateField, error) {
	switch s {
	case "ipgeo":
		return SegmentTypeItemIPGeoCountryStateFieldIpgeo, nil
	}
	var t SegmentTypeItemIPGeoCountryStateField
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemIPGeoCountryStateField) Ptr() *SegmentTypeItemIPGeoCountryStateField {
	return &s
}

// Segment members who are within a specific country or US state.
type SegmentTypeItemIPGeoCountryStateOp string

const (
	SegmentTypeItemIPGeoCountryStateOpIpgeocountry    SegmentTypeItemIPGeoCountryStateOp = "ipgeocountry"
	SegmentTypeItemIPGeoCountryStateOpIpgeonotcountry SegmentTypeItemIPGeoCountryStateOp = "ipgeonotcountry"
	SegmentTypeItemIPGeoCountryStateOpIpgeostate      SegmentTypeItemIPGeoCountryStateOp = "ipgeostate"
	SegmentTypeItemIPGeoCountryStateOpIpgeonotstate   SegmentTypeItemIPGeoCountryStateOp = "ipgeonotstate"
)

func NewSegmentTypeItemIPGeoCountryStateOpFromString(s string) (SegmentTypeItemIPGeoCountryStateOp, error) {
	switch s {
	case "ipgeocountry":
		return SegmentTypeItemIPGeoCountryStateOpIpgeocountry, nil
	case "ipgeonotcountry":
		return SegmentTypeItemIPGeoCountryStateOpIpgeonotcountry, nil
	case "ipgeostate":
		return SegmentTypeItemIPGeoCountryStateOpIpgeostate, nil
	case "ipgeonotstate":
		return SegmentTypeItemIPGeoCountryStateOpIpgeonotstate, nil
	}
	var t SegmentTypeItemIPGeoCountryStateOp
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemIPGeoCountryStateOp) Ptr() *SegmentTypeItemIPGeoCountryStateOp {
	return &s
}

var (
	segmentTypeItemIPGeoInFieldAddr  = big.NewInt(1 << 0)
	segmentTypeItemIPGeoInFieldField = big.NewInt(1 << 1)
	segmentTypeItemIPGeoInFieldLat   = big.NewInt(1 << 2)
	segmentTypeItemIPGeoInFieldLng   = big.NewInt(1 << 3)
	segmentTypeItemIPGeoInFieldOp    = big.NewInt(1 << 4)
	segmentTypeItemIPGeoInFieldValue = big.NewInt(1 << 5)
)

// Segment by a specific geographic region.
type SegmentTypeItemIPGeoIn struct {
	// The address of the target location.
	Addr string `json:"addr" url:"addr"`
	// Segmenting subscribers who are within a specific location.
	Field SegmentTypeItemIPGeoInField `json:"field" url:"field"`
	// The latitude of the target location.
	Lat string `json:"lat" url:"lat"`
	// The longitude of the target location.
	Lng string `json:"lng" url:"lng"`
	// Segment members who are within a specific geographic region.
	Op SegmentTypeItemIPGeoInOp `json:"op" url:"op"`
	// The radius of the target location.
	Value int `json:"value" url:"value"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentTypeItemIPGeoIn) GetAddr() string {
	if s == nil {
		return ""
	}
	return s.Addr
}

func (s *SegmentTypeItemIPGeoIn) GetField() SegmentTypeItemIPGeoInField {
	if s == nil {
		return ""
	}
	return s.Field
}

func (s *SegmentTypeItemIPGeoIn) GetLat() string {
	if s == nil {
		return ""
	}
	return s.Lat
}

func (s *SegmentTypeItemIPGeoIn) GetLng() string {
	if s == nil {
		return ""
	}
	return s.Lng
}

func (s *SegmentTypeItemIPGeoIn) GetOp() SegmentTypeItemIPGeoInOp {
	if s == nil {
		return ""
	}
	return s.Op
}

func (s *SegmentTypeItemIPGeoIn) GetValue() int {
	if s == nil {
		return 0
	}
	return s.Value
}

func (s *SegmentTypeItemIPGeoIn) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentTypeItemIPGeoIn) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetAddr sets the Addr field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemIPGeoIn) SetAddr(addr string) {
	s.Addr = addr
	s.require(segmentTypeItemIPGeoInFieldAddr)
}

// SetField sets the Field field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemIPGeoIn) SetField(field SegmentTypeItemIPGeoInField) {
	s.Field = field
	s.require(segmentTypeItemIPGeoInFieldField)
}

// SetLat sets the Lat field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemIPGeoIn) SetLat(lat string) {
	s.Lat = lat
	s.require(segmentTypeItemIPGeoInFieldLat)
}

// SetLng sets the Lng field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemIPGeoIn) SetLng(lng string) {
	s.Lng = lng
	s.require(segmentTypeItemIPGeoInFieldLng)
}

// SetOp sets the Op field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemIPGeoIn) SetOp(op SegmentTypeItemIPGeoInOp) {
	s.Op = op
	s.require(segmentTypeItemIPGeoInFieldOp)
}

// SetValue sets the Value field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemIPGeoIn) SetValue(value int) {
	s.Value = value
	s.require(segmentTypeItemIPGeoInFieldValue)
}

func (s *SegmentTypeItemIPGeoIn) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentTypeItemIPGeoIn
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentTypeItemIPGeoIn(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentTypeItemIPGeoIn) MarshalJSON() ([]byte, error) {
	type embed SegmentTypeItemIPGeoIn
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentTypeItemIPGeoIn) String() string {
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

// Segmenting subscribers who are within a specific location.
type SegmentTypeItemIPGeoInField string

const (
	SegmentTypeItemIPGeoInFieldIpgeo SegmentTypeItemIPGeoInField = "ipgeo"
)

func NewSegmentTypeItemIPGeoInFieldFromString(s string) (SegmentTypeItemIPGeoInField, error) {
	switch s {
	case "ipgeo":
		return SegmentTypeItemIPGeoInFieldIpgeo, nil
	}
	var t SegmentTypeItemIPGeoInField
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemIPGeoInField) Ptr() *SegmentTypeItemIPGeoInField {
	return &s
}

// Segment members who are within a specific geographic region.
type SegmentTypeItemIPGeoInOp string

const (
	SegmentTypeItemIPGeoInOpIpgeoin    SegmentTypeItemIPGeoInOp = "ipgeoin"
	SegmentTypeItemIPGeoInOpIpgeonotin SegmentTypeItemIPGeoInOp = "ipgeonotin"
)

func NewSegmentTypeItemIPGeoInOpFromString(s string) (SegmentTypeItemIPGeoInOp, error) {
	switch s {
	case "ipgeoin":
		return SegmentTypeItemIPGeoInOpIpgeoin, nil
	case "ipgeonotin":
		return SegmentTypeItemIPGeoInOpIpgeonotin, nil
	}
	var t SegmentTypeItemIPGeoInOp
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemIPGeoInOp) Ptr() *SegmentTypeItemIPGeoInOp {
	return &s
}

var (
	segmentTypeItemIPGeoInZipFieldExtra = big.NewInt(1 << 0)
	segmentTypeItemIPGeoInZipFieldField = big.NewInt(1 << 1)
	segmentTypeItemIPGeoInZipFieldOp    = big.NewInt(1 << 2)
	segmentTypeItemIPGeoInZipFieldValue = big.NewInt(1 << 3)
)

// Segment by a specific US ZIP code.
type SegmentTypeItemIPGeoInZip struct {
	// The zip code to segment against.
	Extra int `json:"extra" url:"extra"`
	// Segmenting subscribers who are within a specific location.
	Field SegmentTypeItemIPGeoInZipField `json:"field" url:"field"`
	// Segment members who are within a specific US zip code.
	Op SegmentTypeItemIPGeoInZipOp `json:"op" url:"op"`
	// The radius of the target location.
	Value int `json:"value" url:"value"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentTypeItemIPGeoInZip) GetExtra() int {
	if s == nil {
		return 0
	}
	return s.Extra
}

func (s *SegmentTypeItemIPGeoInZip) GetField() SegmentTypeItemIPGeoInZipField {
	if s == nil {
		return ""
	}
	return s.Field
}

func (s *SegmentTypeItemIPGeoInZip) GetOp() SegmentTypeItemIPGeoInZipOp {
	if s == nil {
		return ""
	}
	return s.Op
}

func (s *SegmentTypeItemIPGeoInZip) GetValue() int {
	if s == nil {
		return 0
	}
	return s.Value
}

func (s *SegmentTypeItemIPGeoInZip) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentTypeItemIPGeoInZip) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetExtra sets the Extra field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemIPGeoInZip) SetExtra(extra int) {
	s.Extra = extra
	s.require(segmentTypeItemIPGeoInZipFieldExtra)
}

// SetField sets the Field field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemIPGeoInZip) SetField(field SegmentTypeItemIPGeoInZipField) {
	s.Field = field
	s.require(segmentTypeItemIPGeoInZipFieldField)
}

// SetOp sets the Op field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemIPGeoInZip) SetOp(op SegmentTypeItemIPGeoInZipOp) {
	s.Op = op
	s.require(segmentTypeItemIPGeoInZipFieldOp)
}

// SetValue sets the Value field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemIPGeoInZip) SetValue(value int) {
	s.Value = value
	s.require(segmentTypeItemIPGeoInZipFieldValue)
}

func (s *SegmentTypeItemIPGeoInZip) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentTypeItemIPGeoInZip
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentTypeItemIPGeoInZip(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentTypeItemIPGeoInZip) MarshalJSON() ([]byte, error) {
	type embed SegmentTypeItemIPGeoInZip
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentTypeItemIPGeoInZip) String() string {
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

// Segmenting subscribers who are within a specific location.
type SegmentTypeItemIPGeoInZipField string

const (
	SegmentTypeItemIPGeoInZipFieldIpgeo SegmentTypeItemIPGeoInZipField = "ipgeo"
)

func NewSegmentTypeItemIPGeoInZipFieldFromString(s string) (SegmentTypeItemIPGeoInZipField, error) {
	switch s {
	case "ipgeo":
		return SegmentTypeItemIPGeoInZipFieldIpgeo, nil
	}
	var t SegmentTypeItemIPGeoInZipField
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemIPGeoInZipField) Ptr() *SegmentTypeItemIPGeoInZipField {
	return &s
}

// Segment members who are within a specific US zip code.
type SegmentTypeItemIPGeoInZipOp string

const (
	SegmentTypeItemIPGeoInZipOpIpgeoinzip SegmentTypeItemIPGeoInZipOp = "ipgeoinzip"
)

func NewSegmentTypeItemIPGeoInZipOpFromString(s string) (SegmentTypeItemIPGeoInZipOp, error) {
	switch s {
	case "ipgeoinzip":
		return SegmentTypeItemIPGeoInZipOpIpgeoinzip, nil
	}
	var t SegmentTypeItemIPGeoInZipOp
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemIPGeoInZipOp) Ptr() *SegmentTypeItemIPGeoInZipOp {
	return &s
}

var (
	segmentTypeItemIPGeoUnknownFieldField = big.NewInt(1 << 0)
	segmentTypeItemIPGeoUnknownFieldOp    = big.NewInt(1 << 1)
)

// Segment members whose location information is unknown.
type SegmentTypeItemIPGeoUnknown struct {
	// Segmenting subscribers who are within a specific location.
	Field SegmentTypeItemIPGeoUnknownField `json:"field" url:"field"`
	// Segment members for which location information is unknown.
	Op SegmentTypeItemIPGeoUnknownOp `json:"op" url:"op"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentTypeItemIPGeoUnknown) GetField() SegmentTypeItemIPGeoUnknownField {
	if s == nil {
		return ""
	}
	return s.Field
}

func (s *SegmentTypeItemIPGeoUnknown) GetOp() SegmentTypeItemIPGeoUnknownOp {
	if s == nil {
		return ""
	}
	return s.Op
}

func (s *SegmentTypeItemIPGeoUnknown) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentTypeItemIPGeoUnknown) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetField sets the Field field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemIPGeoUnknown) SetField(field SegmentTypeItemIPGeoUnknownField) {
	s.Field = field
	s.require(segmentTypeItemIPGeoUnknownFieldField)
}

// SetOp sets the Op field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemIPGeoUnknown) SetOp(op SegmentTypeItemIPGeoUnknownOp) {
	s.Op = op
	s.require(segmentTypeItemIPGeoUnknownFieldOp)
}

func (s *SegmentTypeItemIPGeoUnknown) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentTypeItemIPGeoUnknown
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentTypeItemIPGeoUnknown(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentTypeItemIPGeoUnknown) MarshalJSON() ([]byte, error) {
	type embed SegmentTypeItemIPGeoUnknown
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentTypeItemIPGeoUnknown) String() string {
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

// Segmenting subscribers who are within a specific location.
type SegmentTypeItemIPGeoUnknownField string

const (
	SegmentTypeItemIPGeoUnknownFieldIpgeo SegmentTypeItemIPGeoUnknownField = "ipgeo"
)

func NewSegmentTypeItemIPGeoUnknownFieldFromString(s string) (SegmentTypeItemIPGeoUnknownField, error) {
	switch s {
	case "ipgeo":
		return SegmentTypeItemIPGeoUnknownFieldIpgeo, nil
	}
	var t SegmentTypeItemIPGeoUnknownField
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemIPGeoUnknownField) Ptr() *SegmentTypeItemIPGeoUnknownField {
	return &s
}

// Segment members for which location information is unknown.
type SegmentTypeItemIPGeoUnknownOp string

const (
	SegmentTypeItemIPGeoUnknownOpIpgeounknown SegmentTypeItemIPGeoUnknownOp = "ipgeounknown"
)

func NewSegmentTypeItemIPGeoUnknownOpFromString(s string) (SegmentTypeItemIPGeoUnknownOp, error) {
	switch s {
	case "ipgeounknown":
		return SegmentTypeItemIPGeoUnknownOpIpgeounknown, nil
	}
	var t SegmentTypeItemIPGeoUnknownOp
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemIPGeoUnknownOp) Ptr() *SegmentTypeItemIPGeoUnknownOp {
	return &s
}

var (
	segmentTypeItemIPGeoZipFieldField = big.NewInt(1 << 0)
	segmentTypeItemIPGeoZipFieldOp    = big.NewInt(1 << 1)
	segmentTypeItemIPGeoZipFieldValue = big.NewInt(1 << 2)
)

// Segment by a specific US ZIP code.
type SegmentTypeItemIPGeoZip struct {
	// Segmenting subscribers who are within a specific location.
	Field SegmentTypeItemIPGeoZipField `json:"field" url:"field"`
	// Segment members who are/are not within a specific US zip code.
	Op SegmentTypeItemIPGeoZipOp `json:"op" url:"op"`
	// The 5-digit zip code.
	Value int `json:"value" url:"value"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentTypeItemIPGeoZip) GetField() SegmentTypeItemIPGeoZipField {
	if s == nil {
		return ""
	}
	return s.Field
}

func (s *SegmentTypeItemIPGeoZip) GetOp() SegmentTypeItemIPGeoZipOp {
	if s == nil {
		return ""
	}
	return s.Op
}

func (s *SegmentTypeItemIPGeoZip) GetValue() int {
	if s == nil {
		return 0
	}
	return s.Value
}

func (s *SegmentTypeItemIPGeoZip) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentTypeItemIPGeoZip) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetField sets the Field field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemIPGeoZip) SetField(field SegmentTypeItemIPGeoZipField) {
	s.Field = field
	s.require(segmentTypeItemIPGeoZipFieldField)
}

// SetOp sets the Op field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemIPGeoZip) SetOp(op SegmentTypeItemIPGeoZipOp) {
	s.Op = op
	s.require(segmentTypeItemIPGeoZipFieldOp)
}

// SetValue sets the Value field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemIPGeoZip) SetValue(value int) {
	s.Value = value
	s.require(segmentTypeItemIPGeoZipFieldValue)
}

func (s *SegmentTypeItemIPGeoZip) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentTypeItemIPGeoZip
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentTypeItemIPGeoZip(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentTypeItemIPGeoZip) MarshalJSON() ([]byte, error) {
	type embed SegmentTypeItemIPGeoZip
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentTypeItemIPGeoZip) String() string {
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

// Segmenting subscribers who are within a specific location.
type SegmentTypeItemIPGeoZipField string

const (
	SegmentTypeItemIPGeoZipFieldIpgeo SegmentTypeItemIPGeoZipField = "ipgeo"
)

func NewSegmentTypeItemIPGeoZipFieldFromString(s string) (SegmentTypeItemIPGeoZipField, error) {
	switch s {
	case "ipgeo":
		return SegmentTypeItemIPGeoZipFieldIpgeo, nil
	}
	var t SegmentTypeItemIPGeoZipField
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemIPGeoZipField) Ptr() *SegmentTypeItemIPGeoZipField {
	return &s
}

// Segment members who are/are not within a specific US zip code.
type SegmentTypeItemIPGeoZipOp string

const (
	SegmentTypeItemIPGeoZipOpIpgeoiszip  SegmentTypeItemIPGeoZipOp = "ipgeoiszip"
	SegmentTypeItemIPGeoZipOpIpgeonotzip SegmentTypeItemIPGeoZipOp = "ipgeonotzip"
)

func NewSegmentTypeItemIPGeoZipOpFromString(s string) (SegmentTypeItemIPGeoZipOp, error) {
	switch s {
	case "ipgeoiszip":
		return SegmentTypeItemIPGeoZipOpIpgeoiszip, nil
	case "ipgeonotzip":
		return SegmentTypeItemIPGeoZipOpIpgeonotzip, nil
	}
	var t SegmentTypeItemIPGeoZipOp
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemIPGeoZipOp) Ptr() *SegmentTypeItemIPGeoZipOp {
	return &s
}

var (
	segmentTypeItemLanguageFieldField = big.NewInt(1 << 0)
	segmentTypeItemLanguageFieldOp    = big.NewInt(1 << 1)
	segmentTypeItemLanguageFieldValue = big.NewInt(1 << 2)
)

// Segment by language.
type SegmentTypeItemLanguage struct {
	// Segmenting based off of a subscriber's language.
	Field SegmentTypeItemLanguageField `json:"field" url:"field"`
	// Whether the member's language is or is not set to a specific language.
	Op SegmentTypeItemLanguageOp `json:"op" url:"op"`
	// A two-letter language identifier.
	Value string `json:"value" url:"value"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentTypeItemLanguage) GetField() SegmentTypeItemLanguageField {
	if s == nil {
		return ""
	}
	return s.Field
}

func (s *SegmentTypeItemLanguage) GetOp() SegmentTypeItemLanguageOp {
	if s == nil {
		return ""
	}
	return s.Op
}

func (s *SegmentTypeItemLanguage) GetValue() string {
	if s == nil {
		return ""
	}
	return s.Value
}

func (s *SegmentTypeItemLanguage) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentTypeItemLanguage) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetField sets the Field field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemLanguage) SetField(field SegmentTypeItemLanguageField) {
	s.Field = field
	s.require(segmentTypeItemLanguageFieldField)
}

// SetOp sets the Op field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemLanguage) SetOp(op SegmentTypeItemLanguageOp) {
	s.Op = op
	s.require(segmentTypeItemLanguageFieldOp)
}

// SetValue sets the Value field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemLanguage) SetValue(value string) {
	s.Value = value
	s.require(segmentTypeItemLanguageFieldValue)
}

func (s *SegmentTypeItemLanguage) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentTypeItemLanguage
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentTypeItemLanguage(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentTypeItemLanguage) MarshalJSON() ([]byte, error) {
	type embed SegmentTypeItemLanguage
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentTypeItemLanguage) String() string {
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

// Segmenting based off of a subscriber's language.
type SegmentTypeItemLanguageField string

const (
	SegmentTypeItemLanguageFieldLanguage SegmentTypeItemLanguageField = "language"
)

func NewSegmentTypeItemLanguageFieldFromString(s string) (SegmentTypeItemLanguageField, error) {
	switch s {
	case "language":
		return SegmentTypeItemLanguageFieldLanguage, nil
	}
	var t SegmentTypeItemLanguageField
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemLanguageField) Ptr() *SegmentTypeItemLanguageField {
	return &s
}

// Whether the member's language is or is not set to a specific language.
type SegmentTypeItemLanguageOp string

const (
	SegmentTypeItemLanguageOpIs  SegmentTypeItemLanguageOp = "is"
	SegmentTypeItemLanguageOpNot SegmentTypeItemLanguageOp = "not"
)

func NewSegmentTypeItemLanguageOpFromString(s string) (SegmentTypeItemLanguageOp, error) {
	switch s {
	case "is":
		return SegmentTypeItemLanguageOpIs, nil
	case "not":
		return SegmentTypeItemLanguageOpNot, nil
	}
	var t SegmentTypeItemLanguageOp
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemLanguageOp) Ptr() *SegmentTypeItemLanguageOp {
	return &s
}

var (
	segmentTypeItemMemberRatingFieldField = big.NewInt(1 << 0)
	segmentTypeItemMemberRatingFieldOp    = big.NewInt(1 << 1)
	segmentTypeItemMemberRatingFieldValue = big.NewInt(1 << 2)
)

// Segment by member rating.
type SegmentTypeItemMemberRating struct {
	// Segment by member rating.
	Field SegmentTypeItemMemberRatingField `json:"field" url:"field"`
	// Members who have have a rating that is/not exactly a given number or members who have a rating greater/less than a given number.
	Op    SegmentTypeItemMemberRatingOp     `json:"op" url:"op"`
	Value *SegmentTypeItemMemberRatingValue `json:"value" url:"value"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentTypeItemMemberRating) GetField() SegmentTypeItemMemberRatingField {
	if s == nil {
		return ""
	}
	return s.Field
}

func (s *SegmentTypeItemMemberRating) GetOp() SegmentTypeItemMemberRatingOp {
	if s == nil {
		return ""
	}
	return s.Op
}

func (s *SegmentTypeItemMemberRating) GetValue() *SegmentTypeItemMemberRatingValue {
	if s == nil {
		return nil
	}
	return s.Value
}

func (s *SegmentTypeItemMemberRating) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentTypeItemMemberRating) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetField sets the Field field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemMemberRating) SetField(field SegmentTypeItemMemberRatingField) {
	s.Field = field
	s.require(segmentTypeItemMemberRatingFieldField)
}

// SetOp sets the Op field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemMemberRating) SetOp(op SegmentTypeItemMemberRatingOp) {
	s.Op = op
	s.require(segmentTypeItemMemberRatingFieldOp)
}

// SetValue sets the Value field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemMemberRating) SetValue(value *SegmentTypeItemMemberRatingValue) {
	s.Value = value
	s.require(segmentTypeItemMemberRatingFieldValue)
}

func (s *SegmentTypeItemMemberRating) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentTypeItemMemberRating
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentTypeItemMemberRating(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentTypeItemMemberRating) MarshalJSON() ([]byte, error) {
	type embed SegmentTypeItemMemberRating
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentTypeItemMemberRating) String() string {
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

// Segment by member rating.
type SegmentTypeItemMemberRatingField string

const (
	SegmentTypeItemMemberRatingFieldRating SegmentTypeItemMemberRatingField = "rating"
)

func NewSegmentTypeItemMemberRatingFieldFromString(s string) (SegmentTypeItemMemberRatingField, error) {
	switch s {
	case "rating":
		return SegmentTypeItemMemberRatingFieldRating, nil
	}
	var t SegmentTypeItemMemberRatingField
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemMemberRatingField) Ptr() *SegmentTypeItemMemberRatingField {
	return &s
}

// Members who have have a rating that is/not exactly a given number or members who have a rating greater/less than a given number.
type SegmentTypeItemMemberRatingOp string

const (
	SegmentTypeItemMemberRatingOpIs      SegmentTypeItemMemberRatingOp = "is"
	SegmentTypeItemMemberRatingOpNot     SegmentTypeItemMemberRatingOp = "not"
	SegmentTypeItemMemberRatingOpGreater SegmentTypeItemMemberRatingOp = "greater"
	SegmentTypeItemMemberRatingOpLess    SegmentTypeItemMemberRatingOp = "less"
)

func NewSegmentTypeItemMemberRatingOpFromString(s string) (SegmentTypeItemMemberRatingOp, error) {
	switch s {
	case "is":
		return SegmentTypeItemMemberRatingOpIs, nil
	case "not":
		return SegmentTypeItemMemberRatingOpNot, nil
	case "greater":
		return SegmentTypeItemMemberRatingOpGreater, nil
	case "less":
		return SegmentTypeItemMemberRatingOpLess, nil
	}
	var t SegmentTypeItemMemberRatingOp
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemMemberRatingOp) Ptr() *SegmentTypeItemMemberRatingOp {
	return &s
}

type SegmentTypeItemMemberRatingValue struct {
	Double float64
	String string

	typ string
}

func (s *SegmentTypeItemMemberRatingValue) GetDouble() float64 {
	if s == nil {
		return 0
	}
	return s.Double
}

func (s *SegmentTypeItemMemberRatingValue) GetString() string {
	if s == nil {
		return ""
	}
	return s.String
}

func (s *SegmentTypeItemMemberRatingValue) UnmarshalJSON(data []byte) error {
	var valueDouble float64
	if err := json.Unmarshal(data, &valueDouble); err == nil {
		s.typ = "Double"
		s.Double = valueDouble
		return nil
	}
	var valueString string
	if err := json.Unmarshal(data, &valueString); err == nil {
		s.typ = "String"
		s.String = valueString
		return nil
	}
	return fmt.Errorf("%s cannot be deserialized as a %T", data, s)
}

func (s SegmentTypeItemMemberRatingValue) MarshalJSON() ([]byte, error) {
	if s.typ == "Double" || s.Double != 0 {
		return json.Marshal(s.Double)
	}
	if s.typ == "String" || s.String != "" {
		return json.Marshal(s.String)
	}
	return nil, fmt.Errorf("type %T does not include a non-empty union type", s)
}

type SegmentTypeItemMemberRatingValueVisitor interface {
	VisitDouble(float64) error
	VisitString(string) error
}

func (s *SegmentTypeItemMemberRatingValue) Accept(visitor SegmentTypeItemMemberRatingValueVisitor) error {
	if s.typ == "Double" || s.Double != 0 {
		return visitor.VisitDouble(s.Double)
	}
	if s.typ == "String" || s.String != "" {
		return visitor.VisitString(s.String)
	}
	return fmt.Errorf("type %T does not include a non-empty union type", s)
}

var (
	segmentTypeItemNewSubscribersFieldField = big.NewInt(1 << 0)
	segmentTypeItemNewSubscribersFieldOp    = big.NewInt(1 << 1)
	segmentTypeItemNewSubscribersFieldValue = big.NewInt(1 << 2)
)

// Segment by when people subscribed.
type SegmentTypeItemNewSubscribers struct {
	// Segment by when people subscribed.
	Field *SegmentTypeItemNewSubscribersField `json:"field,omitempty" url:"field,omitempty"`
	// Whe the event took place, namely within a time frame.
	Op *SegmentTypeItemNewSubscribersOp `json:"op,omitempty" url:"op,omitempty"`
	// What type of data to segment on: a specific date, a specific campaign, or the last campaign sent.
	Value *string `json:"value,omitempty" url:"value,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentTypeItemNewSubscribers) GetField() *SegmentTypeItemNewSubscribersField {
	if s == nil {
		return nil
	}
	return s.Field
}

func (s *SegmentTypeItemNewSubscribers) GetOp() *SegmentTypeItemNewSubscribersOp {
	if s == nil {
		return nil
	}
	return s.Op
}

func (s *SegmentTypeItemNewSubscribers) GetValue() *string {
	if s == nil {
		return nil
	}
	return s.Value
}

func (s *SegmentTypeItemNewSubscribers) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentTypeItemNewSubscribers) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetField sets the Field field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemNewSubscribers) SetField(field *SegmentTypeItemNewSubscribersField) {
	s.Field = field
	s.require(segmentTypeItemNewSubscribersFieldField)
}

// SetOp sets the Op field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemNewSubscribers) SetOp(op *SegmentTypeItemNewSubscribersOp) {
	s.Op = op
	s.require(segmentTypeItemNewSubscribersFieldOp)
}

// SetValue sets the Value field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemNewSubscribers) SetValue(value *string) {
	s.Value = value
	s.require(segmentTypeItemNewSubscribersFieldValue)
}

func (s *SegmentTypeItemNewSubscribers) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentTypeItemNewSubscribers
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentTypeItemNewSubscribers(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentTypeItemNewSubscribers) MarshalJSON() ([]byte, error) {
	type embed SegmentTypeItemNewSubscribers
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentTypeItemNewSubscribers) String() string {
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

// Segment by when people subscribed.
type SegmentTypeItemNewSubscribersField string

const (
	SegmentTypeItemNewSubscribersFieldTimestampOpt SegmentTypeItemNewSubscribersField = "timestamp_opt"
)

func NewSegmentTypeItemNewSubscribersFieldFromString(s string) (SegmentTypeItemNewSubscribersField, error) {
	switch s {
	case "timestamp_opt":
		return SegmentTypeItemNewSubscribersFieldTimestampOpt, nil
	}
	var t SegmentTypeItemNewSubscribersField
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemNewSubscribersField) Ptr() *SegmentTypeItemNewSubscribersField {
	return &s
}

// Whe the event took place, namely within a time frame.
type SegmentTypeItemNewSubscribersOp string

const (
	SegmentTypeItemNewSubscribersOpDateWithin SegmentTypeItemNewSubscribersOp = "date_within"
)

func NewSegmentTypeItemNewSubscribersOpFromString(s string) (SegmentTypeItemNewSubscribersOp, error) {
	switch s {
	case "date_within":
		return SegmentTypeItemNewSubscribersOpDateWithin, nil
	}
	var t SegmentTypeItemNewSubscribersOp
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemNewSubscribersOp) Ptr() *SegmentTypeItemNewSubscribersOp {
	return &s
}

var (
	segmentTypeItemPredictedAgeFieldField = big.NewInt(1 << 0)
	segmentTypeItemPredictedAgeFieldOp    = big.NewInt(1 << 1)
	segmentTypeItemPredictedAgeFieldValue = big.NewInt(1 << 2)
)

// Segment by predicted age.
type SegmentTypeItemPredictedAge struct {
	// Segment by predicted age.
	Field SegmentTypeItemPredictedAgeField `json:"field" url:"field"`
	// Members who are/not the exact criteria listed.
	Op SegmentTypeItemPredictedAgeOp `json:"op" url:"op"`
	// The predicted age to segment.
	Value SegmentTypeItemPredictedAgeValue `json:"value" url:"value"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentTypeItemPredictedAge) GetField() SegmentTypeItemPredictedAgeField {
	if s == nil {
		return ""
	}
	return s.Field
}

func (s *SegmentTypeItemPredictedAge) GetOp() SegmentTypeItemPredictedAgeOp {
	if s == nil {
		return ""
	}
	return s.Op
}

func (s *SegmentTypeItemPredictedAge) GetValue() SegmentTypeItemPredictedAgeValue {
	if s == nil {
		return ""
	}
	return s.Value
}

func (s *SegmentTypeItemPredictedAge) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentTypeItemPredictedAge) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetField sets the Field field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemPredictedAge) SetField(field SegmentTypeItemPredictedAgeField) {
	s.Field = field
	s.require(segmentTypeItemPredictedAgeFieldField)
}

// SetOp sets the Op field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemPredictedAge) SetOp(op SegmentTypeItemPredictedAgeOp) {
	s.Op = op
	s.require(segmentTypeItemPredictedAgeFieldOp)
}

// SetValue sets the Value field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemPredictedAge) SetValue(value SegmentTypeItemPredictedAgeValue) {
	s.Value = value
	s.require(segmentTypeItemPredictedAgeFieldValue)
}

func (s *SegmentTypeItemPredictedAge) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentTypeItemPredictedAge
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentTypeItemPredictedAge(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentTypeItemPredictedAge) MarshalJSON() ([]byte, error) {
	type embed SegmentTypeItemPredictedAge
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentTypeItemPredictedAge) String() string {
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

// Segment by predicted age.
type SegmentTypeItemPredictedAgeField string

const (
	SegmentTypeItemPredictedAgeFieldPredictedAgeRange SegmentTypeItemPredictedAgeField = "predicted_age_range"
)

func NewSegmentTypeItemPredictedAgeFieldFromString(s string) (SegmentTypeItemPredictedAgeField, error) {
	switch s {
	case "predicted_age_range":
		return SegmentTypeItemPredictedAgeFieldPredictedAgeRange, nil
	}
	var t SegmentTypeItemPredictedAgeField
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemPredictedAgeField) Ptr() *SegmentTypeItemPredictedAgeField {
	return &s
}

// Members who are/not the exact criteria listed.
type SegmentTypeItemPredictedAgeOp string

const (
	SegmentTypeItemPredictedAgeOpIs SegmentTypeItemPredictedAgeOp = "is"
)

func NewSegmentTypeItemPredictedAgeOpFromString(s string) (SegmentTypeItemPredictedAgeOp, error) {
	switch s {
	case "is":
		return SegmentTypeItemPredictedAgeOpIs, nil
	}
	var t SegmentTypeItemPredictedAgeOp
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemPredictedAgeOp) Ptr() *SegmentTypeItemPredictedAgeOp {
	return &s
}

// The predicted age to segment.
type SegmentTypeItemPredictedAgeValue string

const (
	SegmentTypeItemPredictedAgeValueEighteen24   SegmentTypeItemPredictedAgeValue = "18-24"
	SegmentTypeItemPredictedAgeValueTwentyFive34 SegmentTypeItemPredictedAgeValue = "25-34"
	SegmentTypeItemPredictedAgeValueThirtyFive44 SegmentTypeItemPredictedAgeValue = "35-44"
	SegmentTypeItemPredictedAgeValueFortyFive54  SegmentTypeItemPredictedAgeValue = "45-54"
	SegmentTypeItemPredictedAgeValueFiftyFive64  SegmentTypeItemPredictedAgeValue = "55-64"
	SegmentTypeItemPredictedAgeValueSixtyFive    SegmentTypeItemPredictedAgeValue = "65+"
)

func NewSegmentTypeItemPredictedAgeValueFromString(s string) (SegmentTypeItemPredictedAgeValue, error) {
	switch s {
	case "18-24":
		return SegmentTypeItemPredictedAgeValueEighteen24, nil
	case "25-34":
		return SegmentTypeItemPredictedAgeValueTwentyFive34, nil
	case "35-44":
		return SegmentTypeItemPredictedAgeValueThirtyFive44, nil
	case "45-54":
		return SegmentTypeItemPredictedAgeValueFortyFive54, nil
	case "55-64":
		return SegmentTypeItemPredictedAgeValueFiftyFive64, nil
	case "65+":
		return SegmentTypeItemPredictedAgeValueSixtyFive, nil
	}
	var t SegmentTypeItemPredictedAgeValue
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemPredictedAgeValue) Ptr() *SegmentTypeItemPredictedAgeValue {
	return &s
}

var (
	segmentTypeItemPredictedGenderFieldField = big.NewInt(1 << 0)
	segmentTypeItemPredictedGenderFieldOp    = big.NewInt(1 << 1)
	segmentTypeItemPredictedGenderFieldValue = big.NewInt(1 << 2)
)

// Segment by predicted gender.
type SegmentTypeItemPredictedGender struct {
	// Segment by predicted gender.
	Field SegmentTypeItemPredictedGenderField `json:"field" url:"field"`
	// Members who are/not the exact criteria listed.
	Op SegmentTypeItemPredictedGenderOp `json:"op" url:"op"`
	// The predicted gender to segment.
	Value SegmentTypeItemPredictedGenderValue `json:"value" url:"value"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentTypeItemPredictedGender) GetField() SegmentTypeItemPredictedGenderField {
	if s == nil {
		return ""
	}
	return s.Field
}

func (s *SegmentTypeItemPredictedGender) GetOp() SegmentTypeItemPredictedGenderOp {
	if s == nil {
		return ""
	}
	return s.Op
}

func (s *SegmentTypeItemPredictedGender) GetValue() SegmentTypeItemPredictedGenderValue {
	if s == nil {
		return ""
	}
	return s.Value
}

func (s *SegmentTypeItemPredictedGender) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentTypeItemPredictedGender) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetField sets the Field field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemPredictedGender) SetField(field SegmentTypeItemPredictedGenderField) {
	s.Field = field
	s.require(segmentTypeItemPredictedGenderFieldField)
}

// SetOp sets the Op field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemPredictedGender) SetOp(op SegmentTypeItemPredictedGenderOp) {
	s.Op = op
	s.require(segmentTypeItemPredictedGenderFieldOp)
}

// SetValue sets the Value field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemPredictedGender) SetValue(value SegmentTypeItemPredictedGenderValue) {
	s.Value = value
	s.require(segmentTypeItemPredictedGenderFieldValue)
}

func (s *SegmentTypeItemPredictedGender) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentTypeItemPredictedGender
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentTypeItemPredictedGender(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentTypeItemPredictedGender) MarshalJSON() ([]byte, error) {
	type embed SegmentTypeItemPredictedGender
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentTypeItemPredictedGender) String() string {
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

// Segment by predicted gender.
type SegmentTypeItemPredictedGenderField string

const (
	SegmentTypeItemPredictedGenderFieldPredictedGender SegmentTypeItemPredictedGenderField = "predicted_gender"
)

func NewSegmentTypeItemPredictedGenderFieldFromString(s string) (SegmentTypeItemPredictedGenderField, error) {
	switch s {
	case "predicted_gender":
		return SegmentTypeItemPredictedGenderFieldPredictedGender, nil
	}
	var t SegmentTypeItemPredictedGenderField
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemPredictedGenderField) Ptr() *SegmentTypeItemPredictedGenderField {
	return &s
}

// Members who are/not the exact criteria listed.
type SegmentTypeItemPredictedGenderOp string

const (
	SegmentTypeItemPredictedGenderOpIs  SegmentTypeItemPredictedGenderOp = "is"
	SegmentTypeItemPredictedGenderOpNot SegmentTypeItemPredictedGenderOp = "not"
)

func NewSegmentTypeItemPredictedGenderOpFromString(s string) (SegmentTypeItemPredictedGenderOp, error) {
	switch s {
	case "is":
		return SegmentTypeItemPredictedGenderOpIs, nil
	case "not":
		return SegmentTypeItemPredictedGenderOpNot, nil
	}
	var t SegmentTypeItemPredictedGenderOp
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemPredictedGenderOp) Ptr() *SegmentTypeItemPredictedGenderOp {
	return &s
}

// The predicted gender to segment.
type SegmentTypeItemPredictedGenderValue string

const (
	SegmentTypeItemPredictedGenderValueMale   SegmentTypeItemPredictedGenderValue = "male"
	SegmentTypeItemPredictedGenderValueFemale SegmentTypeItemPredictedGenderValue = "female"
)

func NewSegmentTypeItemPredictedGenderValueFromString(s string) (SegmentTypeItemPredictedGenderValue, error) {
	switch s {
	case "male":
		return SegmentTypeItemPredictedGenderValueMale, nil
	case "female":
		return SegmentTypeItemPredictedGenderValueFemale, nil
	}
	var t SegmentTypeItemPredictedGenderValue
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemPredictedGenderValue) Ptr() *SegmentTypeItemPredictedGenderValue {
	return &s
}

var (
	segmentTypeItemSelectMergeFieldField = big.NewInt(1 << 0)
	segmentTypeItemSelectMergeFieldOp    = big.NewInt(1 << 1)
	segmentTypeItemSelectMergeFieldValue = big.NewInt(1 << 2)
)

// An individual segment condition
type SegmentTypeItemSelectMerge struct {
	// A merge field to segment.
	Field string `json:"field" url:"field"`
	// Whether the member's merge information is/is not a value or is/is not blank.
	Op SegmentTypeItemSelectMergeOp `json:"op" url:"op"`
	// The value to segment a text merge field with.
	Value *string `json:"value,omitempty" url:"value,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentTypeItemSelectMerge) GetField() string {
	if s == nil {
		return ""
	}
	return s.Field
}

func (s *SegmentTypeItemSelectMerge) GetOp() SegmentTypeItemSelectMergeOp {
	if s == nil {
		return ""
	}
	return s.Op
}

func (s *SegmentTypeItemSelectMerge) GetValue() *string {
	if s == nil {
		return nil
	}
	return s.Value
}

func (s *SegmentTypeItemSelectMerge) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentTypeItemSelectMerge) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetField sets the Field field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemSelectMerge) SetField(field string) {
	s.Field = field
	s.require(segmentTypeItemSelectMergeFieldField)
}

// SetOp sets the Op field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemSelectMerge) SetOp(op SegmentTypeItemSelectMergeOp) {
	s.Op = op
	s.require(segmentTypeItemSelectMergeFieldOp)
}

// SetValue sets the Value field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemSelectMerge) SetValue(value *string) {
	s.Value = value
	s.require(segmentTypeItemSelectMergeFieldValue)
}

func (s *SegmentTypeItemSelectMerge) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentTypeItemSelectMerge
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentTypeItemSelectMerge(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentTypeItemSelectMerge) MarshalJSON() ([]byte, error) {
	type embed SegmentTypeItemSelectMerge
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentTypeItemSelectMerge) String() string {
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

// Whether the member's merge information is/is not a value or is/is not blank.
type SegmentTypeItemSelectMergeOp string

const (
	SegmentTypeItemSelectMergeOpIs         SegmentTypeItemSelectMergeOp = "is"
	SegmentTypeItemSelectMergeOpNot        SegmentTypeItemSelectMergeOp = "not"
	SegmentTypeItemSelectMergeOpBlank      SegmentTypeItemSelectMergeOp = "blank"
	SegmentTypeItemSelectMergeOpBlankNot   SegmentTypeItemSelectMergeOp = "blank_not"
	SegmentTypeItemSelectMergeOpNotcontain SegmentTypeItemSelectMergeOp = "notcontain"
	SegmentTypeItemSelectMergeOpContains   SegmentTypeItemSelectMergeOp = "contains"
)

func NewSegmentTypeItemSelectMergeOpFromString(s string) (SegmentTypeItemSelectMergeOp, error) {
	switch s {
	case "is":
		return SegmentTypeItemSelectMergeOpIs, nil
	case "not":
		return SegmentTypeItemSelectMergeOpNot, nil
	case "blank":
		return SegmentTypeItemSelectMergeOpBlank, nil
	case "blank_not":
		return SegmentTypeItemSelectMergeOpBlankNot, nil
	case "notcontain":
		return SegmentTypeItemSelectMergeOpNotcontain, nil
	case "contains":
		return SegmentTypeItemSelectMergeOpContains, nil
	}
	var t SegmentTypeItemSelectMergeOp
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemSelectMergeOp) Ptr() *SegmentTypeItemSelectMergeOp {
	return &s
}

var (
	segmentTypeItemSignupSourceFieldField = big.NewInt(1 << 0)
	segmentTypeItemSignupSourceFieldOp    = big.NewInt(1 << 1)
	segmentTypeItemSignupSourceFieldValue = big.NewInt(1 << 2)
)

// Segment by signup source.
type SegmentTypeItemSignupSource struct {
	Field SegmentTypeItemSignupSourceField `json:"field" url:"field"`
	// Whether the member's signup source was/was not a particular value.
	Op SegmentTypeItemSignupSourceOp `json:"op" url:"op"`
	// The signup source.
	Value *string `json:"value,omitempty" url:"value,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentTypeItemSignupSource) GetField() SegmentTypeItemSignupSourceField {
	if s == nil {
		return ""
	}
	return s.Field
}

func (s *SegmentTypeItemSignupSource) GetOp() SegmentTypeItemSignupSourceOp {
	if s == nil {
		return ""
	}
	return s.Op
}

func (s *SegmentTypeItemSignupSource) GetValue() *string {
	if s == nil {
		return nil
	}
	return s.Value
}

func (s *SegmentTypeItemSignupSource) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentTypeItemSignupSource) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetField sets the Field field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemSignupSource) SetField(field SegmentTypeItemSignupSourceField) {
	s.Field = field
	s.require(segmentTypeItemSignupSourceFieldField)
}

// SetOp sets the Op field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemSignupSource) SetOp(op SegmentTypeItemSignupSourceOp) {
	s.Op = op
	s.require(segmentTypeItemSignupSourceFieldOp)
}

// SetValue sets the Value field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemSignupSource) SetValue(value *string) {
	s.Value = value
	s.require(segmentTypeItemSignupSourceFieldValue)
}

func (s *SegmentTypeItemSignupSource) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentTypeItemSignupSource
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentTypeItemSignupSource(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentTypeItemSignupSource) MarshalJSON() ([]byte, error) {
	type embed SegmentTypeItemSignupSource
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentTypeItemSignupSource) String() string {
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

type SegmentTypeItemSignupSourceField string

const (
	SegmentTypeItemSignupSourceFieldSource SegmentTypeItemSignupSourceField = "source"
)

func NewSegmentTypeItemSignupSourceFieldFromString(s string) (SegmentTypeItemSignupSourceField, error) {
	switch s {
	case "source":
		return SegmentTypeItemSignupSourceFieldSource, nil
	}
	var t SegmentTypeItemSignupSourceField
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemSignupSourceField) Ptr() *SegmentTypeItemSignupSourceField {
	return &s
}

// Whether the member's signup source was/was not a particular value.
type SegmentTypeItemSignupSourceOp string

const (
	SegmentTypeItemSignupSourceOpSourceIs  SegmentTypeItemSignupSourceOp = "source_is"
	SegmentTypeItemSignupSourceOpSourceNot SegmentTypeItemSignupSourceOp = "source_not"
)

func NewSegmentTypeItemSignupSourceOpFromString(s string) (SegmentTypeItemSignupSourceOp, error) {
	switch s {
	case "source_is":
		return SegmentTypeItemSignupSourceOpSourceIs, nil
	case "source_not":
		return SegmentTypeItemSignupSourceOpSourceNot, nil
	}
	var t SegmentTypeItemSignupSourceOp
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemSignupSourceOp) Ptr() *SegmentTypeItemSignupSourceOp {
	return &s
}

var (
	segmentTypeItemSocialAgeFieldField = big.NewInt(1 << 0)
	segmentTypeItemSocialAgeFieldOp    = big.NewInt(1 << 1)
	segmentTypeItemSocialAgeFieldValue = big.NewInt(1 << 2)
)

// Segment by age ranges in Social Profiles data.
type SegmentTypeItemSocialAge struct {
	// Segment by age ranges in Social Profiles data.
	Field SegmentTypeItemSocialAgeField `json:"field" url:"field"`
	// Members who are/not the exact criteria listed.
	Op SegmentTypeItemSocialAgeOp `json:"op" url:"op"`
	// The age range to segment.
	Value SegmentTypeItemSocialAgeValue `json:"value" url:"value"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentTypeItemSocialAge) GetField() SegmentTypeItemSocialAgeField {
	if s == nil {
		return ""
	}
	return s.Field
}

func (s *SegmentTypeItemSocialAge) GetOp() SegmentTypeItemSocialAgeOp {
	if s == nil {
		return ""
	}
	return s.Op
}

func (s *SegmentTypeItemSocialAge) GetValue() SegmentTypeItemSocialAgeValue {
	if s == nil {
		return ""
	}
	return s.Value
}

func (s *SegmentTypeItemSocialAge) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentTypeItemSocialAge) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetField sets the Field field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemSocialAge) SetField(field SegmentTypeItemSocialAgeField) {
	s.Field = field
	s.require(segmentTypeItemSocialAgeFieldField)
}

// SetOp sets the Op field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemSocialAge) SetOp(op SegmentTypeItemSocialAgeOp) {
	s.Op = op
	s.require(segmentTypeItemSocialAgeFieldOp)
}

// SetValue sets the Value field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemSocialAge) SetValue(value SegmentTypeItemSocialAgeValue) {
	s.Value = value
	s.require(segmentTypeItemSocialAgeFieldValue)
}

func (s *SegmentTypeItemSocialAge) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentTypeItemSocialAge
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentTypeItemSocialAge(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentTypeItemSocialAge) MarshalJSON() ([]byte, error) {
	type embed SegmentTypeItemSocialAge
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentTypeItemSocialAge) String() string {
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

// Segment by age ranges in Social Profiles data.
type SegmentTypeItemSocialAgeField string

const (
	SegmentTypeItemSocialAgeFieldSocialAge SegmentTypeItemSocialAgeField = "social_age"
)

func NewSegmentTypeItemSocialAgeFieldFromString(s string) (SegmentTypeItemSocialAgeField, error) {
	switch s {
	case "social_age":
		return SegmentTypeItemSocialAgeFieldSocialAge, nil
	}
	var t SegmentTypeItemSocialAgeField
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemSocialAgeField) Ptr() *SegmentTypeItemSocialAgeField {
	return &s
}

// Members who are/not the exact criteria listed.
type SegmentTypeItemSocialAgeOp string

const (
	SegmentTypeItemSocialAgeOpIs  SegmentTypeItemSocialAgeOp = "is"
	SegmentTypeItemSocialAgeOpNot SegmentTypeItemSocialAgeOp = "not"
)

func NewSegmentTypeItemSocialAgeOpFromString(s string) (SegmentTypeItemSocialAgeOp, error) {
	switch s {
	case "is":
		return SegmentTypeItemSocialAgeOpIs, nil
	case "not":
		return SegmentTypeItemSocialAgeOpNot, nil
	}
	var t SegmentTypeItemSocialAgeOp
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemSocialAgeOp) Ptr() *SegmentTypeItemSocialAgeOp {
	return &s
}

// The age range to segment.
type SegmentTypeItemSocialAgeValue string

const (
	SegmentTypeItemSocialAgeValueEighteen24   SegmentTypeItemSocialAgeValue = "18-24"
	SegmentTypeItemSocialAgeValueTwentyFive34 SegmentTypeItemSocialAgeValue = "25-34"
	SegmentTypeItemSocialAgeValueThirtyFive54 SegmentTypeItemSocialAgeValue = "35-54"
	SegmentTypeItemSocialAgeValueFiftyFive    SegmentTypeItemSocialAgeValue = "55+"
)

func NewSegmentTypeItemSocialAgeValueFromString(s string) (SegmentTypeItemSocialAgeValue, error) {
	switch s {
	case "18-24":
		return SegmentTypeItemSocialAgeValueEighteen24, nil
	case "25-34":
		return SegmentTypeItemSocialAgeValueTwentyFive34, nil
	case "35-54":
		return SegmentTypeItemSocialAgeValueThirtyFive54, nil
	case "55+":
		return SegmentTypeItemSocialAgeValueFiftyFive, nil
	}
	var t SegmentTypeItemSocialAgeValue
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemSocialAgeValue) Ptr() *SegmentTypeItemSocialAgeValue {
	return &s
}

var (
	segmentTypeItemSocialGenderFieldField = big.NewInt(1 << 0)
	segmentTypeItemSocialGenderFieldOp    = big.NewInt(1 << 1)
	segmentTypeItemSocialGenderFieldValue = big.NewInt(1 << 2)
)

// Segment by listed gender in Social Profiles data.
type SegmentTypeItemSocialGender struct {
	// Segment by listed gender in Social Profiles data.
	Field SegmentTypeItemSocialGenderField `json:"field" url:"field"`
	// Members who are/not the exact criteria listed.
	Op SegmentTypeItemSocialGenderOp `json:"op" url:"op"`
	// The Social Profiles gender to segment.
	Value SegmentTypeItemSocialGenderValue `json:"value" url:"value"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentTypeItemSocialGender) GetField() SegmentTypeItemSocialGenderField {
	if s == nil {
		return ""
	}
	return s.Field
}

func (s *SegmentTypeItemSocialGender) GetOp() SegmentTypeItemSocialGenderOp {
	if s == nil {
		return ""
	}
	return s.Op
}

func (s *SegmentTypeItemSocialGender) GetValue() SegmentTypeItemSocialGenderValue {
	if s == nil {
		return ""
	}
	return s.Value
}

func (s *SegmentTypeItemSocialGender) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentTypeItemSocialGender) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetField sets the Field field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemSocialGender) SetField(field SegmentTypeItemSocialGenderField) {
	s.Field = field
	s.require(segmentTypeItemSocialGenderFieldField)
}

// SetOp sets the Op field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemSocialGender) SetOp(op SegmentTypeItemSocialGenderOp) {
	s.Op = op
	s.require(segmentTypeItemSocialGenderFieldOp)
}

// SetValue sets the Value field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemSocialGender) SetValue(value SegmentTypeItemSocialGenderValue) {
	s.Value = value
	s.require(segmentTypeItemSocialGenderFieldValue)
}

func (s *SegmentTypeItemSocialGender) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentTypeItemSocialGender
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentTypeItemSocialGender(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentTypeItemSocialGender) MarshalJSON() ([]byte, error) {
	type embed SegmentTypeItemSocialGender
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentTypeItemSocialGender) String() string {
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

// Segment by listed gender in Social Profiles data.
type SegmentTypeItemSocialGenderField string

const (
	SegmentTypeItemSocialGenderFieldSocialGender SegmentTypeItemSocialGenderField = "social_gender"
)

func NewSegmentTypeItemSocialGenderFieldFromString(s string) (SegmentTypeItemSocialGenderField, error) {
	switch s {
	case "social_gender":
		return SegmentTypeItemSocialGenderFieldSocialGender, nil
	}
	var t SegmentTypeItemSocialGenderField
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemSocialGenderField) Ptr() *SegmentTypeItemSocialGenderField {
	return &s
}

// Members who are/not the exact criteria listed.
type SegmentTypeItemSocialGenderOp string

const (
	SegmentTypeItemSocialGenderOpIs  SegmentTypeItemSocialGenderOp = "is"
	SegmentTypeItemSocialGenderOpNot SegmentTypeItemSocialGenderOp = "not"
)

func NewSegmentTypeItemSocialGenderOpFromString(s string) (SegmentTypeItemSocialGenderOp, error) {
	switch s {
	case "is":
		return SegmentTypeItemSocialGenderOpIs, nil
	case "not":
		return SegmentTypeItemSocialGenderOpNot, nil
	}
	var t SegmentTypeItemSocialGenderOp
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemSocialGenderOp) Ptr() *SegmentTypeItemSocialGenderOp {
	return &s
}

// The Social Profiles gender to segment.
type SegmentTypeItemSocialGenderValue string

const (
	SegmentTypeItemSocialGenderValueMale   SegmentTypeItemSocialGenderValue = "male"
	SegmentTypeItemSocialGenderValueFemale SegmentTypeItemSocialGenderValue = "female"
)

func NewSegmentTypeItemSocialGenderValueFromString(s string) (SegmentTypeItemSocialGenderValue, error) {
	switch s {
	case "male":
		return SegmentTypeItemSocialGenderValueMale, nil
	case "female":
		return SegmentTypeItemSocialGenderValueFemale, nil
	}
	var t SegmentTypeItemSocialGenderValue
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemSocialGenderValue) Ptr() *SegmentTypeItemSocialGenderValue {
	return &s
}

var (
	segmentTypeItemSocialInfluenceFieldField = big.NewInt(1 << 0)
	segmentTypeItemSocialInfluenceFieldOp    = big.NewInt(1 << 1)
	segmentTypeItemSocialInfluenceFieldValue = big.NewInt(1 << 2)
)

// Segment by influence rating in Social Profiles data.
type SegmentTypeItemSocialInfluence struct {
	// Segment by influence rating in Social Profiles data.
	Field SegmentTypeItemSocialInfluenceField `json:"field" url:"field"`
	// Members who have a rating that is/not or greater/less than the rating provided.
	Op SegmentTypeItemSocialInfluenceOp `json:"op" url:"op"`
	// The Social Profiles influence rating to segment.
	Value float64 `json:"value" url:"value"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentTypeItemSocialInfluence) GetField() SegmentTypeItemSocialInfluenceField {
	if s == nil {
		return ""
	}
	return s.Field
}

func (s *SegmentTypeItemSocialInfluence) GetOp() SegmentTypeItemSocialInfluenceOp {
	if s == nil {
		return ""
	}
	return s.Op
}

func (s *SegmentTypeItemSocialInfluence) GetValue() float64 {
	if s == nil {
		return 0
	}
	return s.Value
}

func (s *SegmentTypeItemSocialInfluence) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentTypeItemSocialInfluence) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetField sets the Field field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemSocialInfluence) SetField(field SegmentTypeItemSocialInfluenceField) {
	s.Field = field
	s.require(segmentTypeItemSocialInfluenceFieldField)
}

// SetOp sets the Op field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemSocialInfluence) SetOp(op SegmentTypeItemSocialInfluenceOp) {
	s.Op = op
	s.require(segmentTypeItemSocialInfluenceFieldOp)
}

// SetValue sets the Value field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemSocialInfluence) SetValue(value float64) {
	s.Value = value
	s.require(segmentTypeItemSocialInfluenceFieldValue)
}

func (s *SegmentTypeItemSocialInfluence) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentTypeItemSocialInfluence
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentTypeItemSocialInfluence(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentTypeItemSocialInfluence) MarshalJSON() ([]byte, error) {
	type embed SegmentTypeItemSocialInfluence
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentTypeItemSocialInfluence) String() string {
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

// Segment by influence rating in Social Profiles data.
type SegmentTypeItemSocialInfluenceField string

const (
	SegmentTypeItemSocialInfluenceFieldSocialInfluence SegmentTypeItemSocialInfluenceField = "social_influence"
)

func NewSegmentTypeItemSocialInfluenceFieldFromString(s string) (SegmentTypeItemSocialInfluenceField, error) {
	switch s {
	case "social_influence":
		return SegmentTypeItemSocialInfluenceFieldSocialInfluence, nil
	}
	var t SegmentTypeItemSocialInfluenceField
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemSocialInfluenceField) Ptr() *SegmentTypeItemSocialInfluenceField {
	return &s
}

// Members who have a rating that is/not or greater/less than the rating provided.
type SegmentTypeItemSocialInfluenceOp string

const (
	SegmentTypeItemSocialInfluenceOpIs      SegmentTypeItemSocialInfluenceOp = "is"
	SegmentTypeItemSocialInfluenceOpNot     SegmentTypeItemSocialInfluenceOp = "not"
	SegmentTypeItemSocialInfluenceOpGreater SegmentTypeItemSocialInfluenceOp = "greater"
	SegmentTypeItemSocialInfluenceOpLess    SegmentTypeItemSocialInfluenceOp = "less"
)

func NewSegmentTypeItemSocialInfluenceOpFromString(s string) (SegmentTypeItemSocialInfluenceOp, error) {
	switch s {
	case "is":
		return SegmentTypeItemSocialInfluenceOpIs, nil
	case "not":
		return SegmentTypeItemSocialInfluenceOpNot, nil
	case "greater":
		return SegmentTypeItemSocialInfluenceOpGreater, nil
	case "less":
		return SegmentTypeItemSocialInfluenceOpLess, nil
	}
	var t SegmentTypeItemSocialInfluenceOp
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemSocialInfluenceOp) Ptr() *SegmentTypeItemSocialInfluenceOp {
	return &s
}

var (
	segmentTypeItemSocialNetworkFollowFieldField = big.NewInt(1 << 0)
	segmentTypeItemSocialNetworkFollowFieldOp    = big.NewInt(1 << 1)
	segmentTypeItemSocialNetworkFollowFieldValue = big.NewInt(1 << 2)
)

// Segment by social network in Social Profiles data.
type SegmentTypeItemSocialNetworkFollow struct {
	// Segment by social network in Social Profiles data.
	Field SegmentTypeItemSocialNetworkFollowField `json:"field" url:"field"`
	// Members who are/not following a linked account on a given social network.
	Op SegmentTypeItemSocialNetworkFollowOp `json:"op" url:"op"`
	// The social network to segment against.
	Value SegmentTypeItemSocialNetworkFollowValue `json:"value" url:"value"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentTypeItemSocialNetworkFollow) GetField() SegmentTypeItemSocialNetworkFollowField {
	if s == nil {
		return ""
	}
	return s.Field
}

func (s *SegmentTypeItemSocialNetworkFollow) GetOp() SegmentTypeItemSocialNetworkFollowOp {
	if s == nil {
		return ""
	}
	return s.Op
}

func (s *SegmentTypeItemSocialNetworkFollow) GetValue() SegmentTypeItemSocialNetworkFollowValue {
	if s == nil {
		return ""
	}
	return s.Value
}

func (s *SegmentTypeItemSocialNetworkFollow) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentTypeItemSocialNetworkFollow) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetField sets the Field field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemSocialNetworkFollow) SetField(field SegmentTypeItemSocialNetworkFollowField) {
	s.Field = field
	s.require(segmentTypeItemSocialNetworkFollowFieldField)
}

// SetOp sets the Op field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemSocialNetworkFollow) SetOp(op SegmentTypeItemSocialNetworkFollowOp) {
	s.Op = op
	s.require(segmentTypeItemSocialNetworkFollowFieldOp)
}

// SetValue sets the Value field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemSocialNetworkFollow) SetValue(value SegmentTypeItemSocialNetworkFollowValue) {
	s.Value = value
	s.require(segmentTypeItemSocialNetworkFollowFieldValue)
}

func (s *SegmentTypeItemSocialNetworkFollow) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentTypeItemSocialNetworkFollow
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentTypeItemSocialNetworkFollow(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentTypeItemSocialNetworkFollow) MarshalJSON() ([]byte, error) {
	type embed SegmentTypeItemSocialNetworkFollow
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentTypeItemSocialNetworkFollow) String() string {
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

// Segment by social network in Social Profiles data.
type SegmentTypeItemSocialNetworkFollowField string

const (
	SegmentTypeItemSocialNetworkFollowFieldSocialNetwork SegmentTypeItemSocialNetworkFollowField = "social_network"
)

func NewSegmentTypeItemSocialNetworkFollowFieldFromString(s string) (SegmentTypeItemSocialNetworkFollowField, error) {
	switch s {
	case "social_network":
		return SegmentTypeItemSocialNetworkFollowFieldSocialNetwork, nil
	}
	var t SegmentTypeItemSocialNetworkFollowField
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemSocialNetworkFollowField) Ptr() *SegmentTypeItemSocialNetworkFollowField {
	return &s
}

// Members who are/not following a linked account on a given social network.
type SegmentTypeItemSocialNetworkFollowOp string

const (
	SegmentTypeItemSocialNetworkFollowOpFollow    SegmentTypeItemSocialNetworkFollowOp = "follow"
	SegmentTypeItemSocialNetworkFollowOpNotfollow SegmentTypeItemSocialNetworkFollowOp = "notfollow"
)

func NewSegmentTypeItemSocialNetworkFollowOpFromString(s string) (SegmentTypeItemSocialNetworkFollowOp, error) {
	switch s {
	case "follow":
		return SegmentTypeItemSocialNetworkFollowOpFollow, nil
	case "notfollow":
		return SegmentTypeItemSocialNetworkFollowOpNotfollow, nil
	}
	var t SegmentTypeItemSocialNetworkFollowOp
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemSocialNetworkFollowOp) Ptr() *SegmentTypeItemSocialNetworkFollowOp {
	return &s
}

// The social network to segment against.
type SegmentTypeItemSocialNetworkFollowValue string

const (
	SegmentTypeItemSocialNetworkFollowValueTwitterFollow SegmentTypeItemSocialNetworkFollowValue = "twitter_follow"
)

func NewSegmentTypeItemSocialNetworkFollowValueFromString(s string) (SegmentTypeItemSocialNetworkFollowValue, error) {
	switch s {
	case "twitter_follow":
		return SegmentTypeItemSocialNetworkFollowValueTwitterFollow, nil
	}
	var t SegmentTypeItemSocialNetworkFollowValue
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemSocialNetworkFollowValue) Ptr() *SegmentTypeItemSocialNetworkFollowValue {
	return &s
}

var (
	segmentTypeItemSocialNetworkMemberFieldField = big.NewInt(1 << 0)
	segmentTypeItemSocialNetworkMemberFieldOp    = big.NewInt(1 << 1)
	segmentTypeItemSocialNetworkMemberFieldValue = big.NewInt(1 << 2)
)

// Segment by social network in Social Profiles data.
type SegmentTypeItemSocialNetworkMember struct {
	// Segment by social network in Social Profiles data.
	Field SegmentTypeItemSocialNetworkMemberField `json:"field" url:"field"`
	// Members who are/not on a given social network.
	Op SegmentTypeItemSocialNetworkMemberOp `json:"op" url:"op"`
	// The social network to segment against.
	Value SegmentTypeItemSocialNetworkMemberValue `json:"value" url:"value"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentTypeItemSocialNetworkMember) GetField() SegmentTypeItemSocialNetworkMemberField {
	if s == nil {
		return ""
	}
	return s.Field
}

func (s *SegmentTypeItemSocialNetworkMember) GetOp() SegmentTypeItemSocialNetworkMemberOp {
	if s == nil {
		return ""
	}
	return s.Op
}

func (s *SegmentTypeItemSocialNetworkMember) GetValue() SegmentTypeItemSocialNetworkMemberValue {
	if s == nil {
		return ""
	}
	return s.Value
}

func (s *SegmentTypeItemSocialNetworkMember) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentTypeItemSocialNetworkMember) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetField sets the Field field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemSocialNetworkMember) SetField(field SegmentTypeItemSocialNetworkMemberField) {
	s.Field = field
	s.require(segmentTypeItemSocialNetworkMemberFieldField)
}

// SetOp sets the Op field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemSocialNetworkMember) SetOp(op SegmentTypeItemSocialNetworkMemberOp) {
	s.Op = op
	s.require(segmentTypeItemSocialNetworkMemberFieldOp)
}

// SetValue sets the Value field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemSocialNetworkMember) SetValue(value SegmentTypeItemSocialNetworkMemberValue) {
	s.Value = value
	s.require(segmentTypeItemSocialNetworkMemberFieldValue)
}

func (s *SegmentTypeItemSocialNetworkMember) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentTypeItemSocialNetworkMember
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentTypeItemSocialNetworkMember(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentTypeItemSocialNetworkMember) MarshalJSON() ([]byte, error) {
	type embed SegmentTypeItemSocialNetworkMember
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentTypeItemSocialNetworkMember) String() string {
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

// Segment by social network in Social Profiles data.
type SegmentTypeItemSocialNetworkMemberField string

const (
	SegmentTypeItemSocialNetworkMemberFieldSocialNetwork SegmentTypeItemSocialNetworkMemberField = "social_network"
)

func NewSegmentTypeItemSocialNetworkMemberFieldFromString(s string) (SegmentTypeItemSocialNetworkMemberField, error) {
	switch s {
	case "social_network":
		return SegmentTypeItemSocialNetworkMemberFieldSocialNetwork, nil
	}
	var t SegmentTypeItemSocialNetworkMemberField
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemSocialNetworkMemberField) Ptr() *SegmentTypeItemSocialNetworkMemberField {
	return &s
}

// Members who are/not on a given social network.
type SegmentTypeItemSocialNetworkMemberOp string

const (
	SegmentTypeItemSocialNetworkMemberOpMember    SegmentTypeItemSocialNetworkMemberOp = "member"
	SegmentTypeItemSocialNetworkMemberOpNotmember SegmentTypeItemSocialNetworkMemberOp = "notmember"
)

func NewSegmentTypeItemSocialNetworkMemberOpFromString(s string) (SegmentTypeItemSocialNetworkMemberOp, error) {
	switch s {
	case "member":
		return SegmentTypeItemSocialNetworkMemberOpMember, nil
	case "notmember":
		return SegmentTypeItemSocialNetworkMemberOpNotmember, nil
	}
	var t SegmentTypeItemSocialNetworkMemberOp
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemSocialNetworkMemberOp) Ptr() *SegmentTypeItemSocialNetworkMemberOp {
	return &s
}

// The social network to segment against.
type SegmentTypeItemSocialNetworkMemberValue string

const (
	SegmentTypeItemSocialNetworkMemberValueTwitter    SegmentTypeItemSocialNetworkMemberValue = "twitter"
	SegmentTypeItemSocialNetworkMemberValueFacebook   SegmentTypeItemSocialNetworkMemberValue = "facebook"
	SegmentTypeItemSocialNetworkMemberValueLinkedin   SegmentTypeItemSocialNetworkMemberValue = "linkedin"
	SegmentTypeItemSocialNetworkMemberValueFlickr     SegmentTypeItemSocialNetworkMemberValue = "flickr"
	SegmentTypeItemSocialNetworkMemberValueFoursquare SegmentTypeItemSocialNetworkMemberValue = "foursquare"
	SegmentTypeItemSocialNetworkMemberValueLastfm     SegmentTypeItemSocialNetworkMemberValue = "lastfm"
	SegmentTypeItemSocialNetworkMemberValueMyspace    SegmentTypeItemSocialNetworkMemberValue = "myspace"
	SegmentTypeItemSocialNetworkMemberValueQuora      SegmentTypeItemSocialNetworkMemberValue = "quora"
	SegmentTypeItemSocialNetworkMemberValueVimeo      SegmentTypeItemSocialNetworkMemberValue = "vimeo"
	SegmentTypeItemSocialNetworkMemberValueYelp       SegmentTypeItemSocialNetworkMemberValue = "yelp"
	SegmentTypeItemSocialNetworkMemberValueYoutube    SegmentTypeItemSocialNetworkMemberValue = "youtube"
)

func NewSegmentTypeItemSocialNetworkMemberValueFromString(s string) (SegmentTypeItemSocialNetworkMemberValue, error) {
	switch s {
	case "twitter":
		return SegmentTypeItemSocialNetworkMemberValueTwitter, nil
	case "facebook":
		return SegmentTypeItemSocialNetworkMemberValueFacebook, nil
	case "linkedin":
		return SegmentTypeItemSocialNetworkMemberValueLinkedin, nil
	case "flickr":
		return SegmentTypeItemSocialNetworkMemberValueFlickr, nil
	case "foursquare":
		return SegmentTypeItemSocialNetworkMemberValueFoursquare, nil
	case "lastfm":
		return SegmentTypeItemSocialNetworkMemberValueLastfm, nil
	case "myspace":
		return SegmentTypeItemSocialNetworkMemberValueMyspace, nil
	case "quora":
		return SegmentTypeItemSocialNetworkMemberValueQuora, nil
	case "vimeo":
		return SegmentTypeItemSocialNetworkMemberValueVimeo, nil
	case "yelp":
		return SegmentTypeItemSocialNetworkMemberValueYelp, nil
	case "youtube":
		return SegmentTypeItemSocialNetworkMemberValueYoutube, nil
	}
	var t SegmentTypeItemSocialNetworkMemberValue
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemSocialNetworkMemberValue) Ptr() *SegmentTypeItemSocialNetworkMemberValue {
	return &s
}

var (
	segmentTypeItemStaticSegmentFieldField = big.NewInt(1 << 0)
	segmentTypeItemStaticSegmentFieldOp    = big.NewInt(1 << 1)
	segmentTypeItemStaticSegmentFieldValue = big.NewInt(1 << 2)
)

// Segment by a given static segment.
type SegmentTypeItemStaticSegment struct {
	// Segment by a given static segment.
	Field SegmentTypeItemStaticSegmentField `json:"field" url:"field"`
	// Members who are/are not apart of a static segment.
	Op    SegmentTypeItemStaticSegmentOp     `json:"op" url:"op"`
	Value *SegmentTypeItemStaticSegmentValue `json:"value" url:"value"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentTypeItemStaticSegment) GetField() SegmentTypeItemStaticSegmentField {
	if s == nil {
		return ""
	}
	return s.Field
}

func (s *SegmentTypeItemStaticSegment) GetOp() SegmentTypeItemStaticSegmentOp {
	if s == nil {
		return ""
	}
	return s.Op
}

func (s *SegmentTypeItemStaticSegment) GetValue() *SegmentTypeItemStaticSegmentValue {
	if s == nil {
		return nil
	}
	return s.Value
}

func (s *SegmentTypeItemStaticSegment) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentTypeItemStaticSegment) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetField sets the Field field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemStaticSegment) SetField(field SegmentTypeItemStaticSegmentField) {
	s.Field = field
	s.require(segmentTypeItemStaticSegmentFieldField)
}

// SetOp sets the Op field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemStaticSegment) SetOp(op SegmentTypeItemStaticSegmentOp) {
	s.Op = op
	s.require(segmentTypeItemStaticSegmentFieldOp)
}

// SetValue sets the Value field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemStaticSegment) SetValue(value *SegmentTypeItemStaticSegmentValue) {
	s.Value = value
	s.require(segmentTypeItemStaticSegmentFieldValue)
}

func (s *SegmentTypeItemStaticSegment) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentTypeItemStaticSegment
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentTypeItemStaticSegment(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentTypeItemStaticSegment) MarshalJSON() ([]byte, error) {
	type embed SegmentTypeItemStaticSegment
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentTypeItemStaticSegment) String() string {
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

// Segment by a given static segment.
type SegmentTypeItemStaticSegmentField string

const (
	SegmentTypeItemStaticSegmentFieldStaticSegment SegmentTypeItemStaticSegmentField = "static_segment"
)

func NewSegmentTypeItemStaticSegmentFieldFromString(s string) (SegmentTypeItemStaticSegmentField, error) {
	switch s {
	case "static_segment":
		return SegmentTypeItemStaticSegmentFieldStaticSegment, nil
	}
	var t SegmentTypeItemStaticSegmentField
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemStaticSegmentField) Ptr() *SegmentTypeItemStaticSegmentField {
	return &s
}

// Members who are/are not apart of a static segment.
type SegmentTypeItemStaticSegmentOp string

const (
	SegmentTypeItemStaticSegmentOpStaticIs  SegmentTypeItemStaticSegmentOp = "static_is"
	SegmentTypeItemStaticSegmentOpStaticNot SegmentTypeItemStaticSegmentOp = "static_not"
)

func NewSegmentTypeItemStaticSegmentOpFromString(s string) (SegmentTypeItemStaticSegmentOp, error) {
	switch s {
	case "static_is":
		return SegmentTypeItemStaticSegmentOpStaticIs, nil
	case "static_not":
		return SegmentTypeItemStaticSegmentOpStaticNot, nil
	}
	var t SegmentTypeItemStaticSegmentOp
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemStaticSegmentOp) Ptr() *SegmentTypeItemStaticSegmentOp {
	return &s
}

type SegmentTypeItemStaticSegmentValue struct {
	Double float64
	String string

	typ string
}

func (s *SegmentTypeItemStaticSegmentValue) GetDouble() float64 {
	if s == nil {
		return 0
	}
	return s.Double
}

func (s *SegmentTypeItemStaticSegmentValue) GetString() string {
	if s == nil {
		return ""
	}
	return s.String
}

func (s *SegmentTypeItemStaticSegmentValue) UnmarshalJSON(data []byte) error {
	var valueDouble float64
	if err := json.Unmarshal(data, &valueDouble); err == nil {
		s.typ = "Double"
		s.Double = valueDouble
		return nil
	}
	var valueString string
	if err := json.Unmarshal(data, &valueString); err == nil {
		s.typ = "String"
		s.String = valueString
		return nil
	}
	return fmt.Errorf("%s cannot be deserialized as a %T", data, s)
}

func (s SegmentTypeItemStaticSegmentValue) MarshalJSON() ([]byte, error) {
	if s.typ == "Double" || s.Double != 0 {
		return json.Marshal(s.Double)
	}
	if s.typ == "String" || s.String != "" {
		return json.Marshal(s.String)
	}
	return nil, fmt.Errorf("type %T does not include a non-empty union type", s)
}

type SegmentTypeItemStaticSegmentValueVisitor interface {
	VisitDouble(float64) error
	VisitString(string) error
}

func (s *SegmentTypeItemStaticSegmentValue) Accept(visitor SegmentTypeItemStaticSegmentValueVisitor) error {
	if s.typ == "Double" || s.Double != 0 {
		return visitor.VisitDouble(s.Double)
	}
	if s.typ == "String" || s.String != "" {
		return visitor.VisitString(s.String)
	}
	return fmt.Errorf("type %T does not include a non-empty union type", s)
}

var (
	segmentTypeItemSurveyMonkeyFieldField = big.NewInt(1 << 0)
	segmentTypeItemSurveyMonkeyFieldOp    = big.NewInt(1 << 1)
	segmentTypeItemSurveyMonkeyFieldValue = big.NewInt(1 << 2)
)

// Segment by interaction with a SurveyMonkey survey.
type SegmentTypeItemSurveyMonkey struct {
	// Segment by interaction with a SurveyMonkey survey.
	Field SegmentTypeItemSurveyMonkeyField `json:"field" url:"field"`
	// The status of the member with regard to the survey.One of the following: has started the survey, has completed the survey, has not started the survey, or has not completed the survey.
	Op SegmentTypeItemSurveyMonkeyOp `json:"op" url:"op"`
	// The unique ID of the survey monkey survey.
	Value string `json:"value" url:"value"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentTypeItemSurveyMonkey) GetField() SegmentTypeItemSurveyMonkeyField {
	if s == nil {
		return ""
	}
	return s.Field
}

func (s *SegmentTypeItemSurveyMonkey) GetOp() SegmentTypeItemSurveyMonkeyOp {
	if s == nil {
		return ""
	}
	return s.Op
}

func (s *SegmentTypeItemSurveyMonkey) GetValue() string {
	if s == nil {
		return ""
	}
	return s.Value
}

func (s *SegmentTypeItemSurveyMonkey) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentTypeItemSurveyMonkey) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetField sets the Field field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemSurveyMonkey) SetField(field SegmentTypeItemSurveyMonkeyField) {
	s.Field = field
	s.require(segmentTypeItemSurveyMonkeyFieldField)
}

// SetOp sets the Op field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemSurveyMonkey) SetOp(op SegmentTypeItemSurveyMonkeyOp) {
	s.Op = op
	s.require(segmentTypeItemSurveyMonkeyFieldOp)
}

// SetValue sets the Value field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemSurveyMonkey) SetValue(value string) {
	s.Value = value
	s.require(segmentTypeItemSurveyMonkeyFieldValue)
}

func (s *SegmentTypeItemSurveyMonkey) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentTypeItemSurveyMonkey
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentTypeItemSurveyMonkey(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentTypeItemSurveyMonkey) MarshalJSON() ([]byte, error) {
	type embed SegmentTypeItemSurveyMonkey
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentTypeItemSurveyMonkey) String() string {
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

// Segment by interaction with a SurveyMonkey survey.
type SegmentTypeItemSurveyMonkeyField string

const (
	SegmentTypeItemSurveyMonkeyFieldSurveyMonkey SegmentTypeItemSurveyMonkeyField = "survey_monkey"
)

func NewSegmentTypeItemSurveyMonkeyFieldFromString(s string) (SegmentTypeItemSurveyMonkeyField, error) {
	switch s {
	case "survey_monkey":
		return SegmentTypeItemSurveyMonkeyFieldSurveyMonkey, nil
	}
	var t SegmentTypeItemSurveyMonkeyField
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemSurveyMonkeyField) Ptr() *SegmentTypeItemSurveyMonkeyField {
	return &s
}

// The status of the member with regard to the survey.One of the following: has started the survey, has completed the survey, has not started the survey, or has not completed the survey.
type SegmentTypeItemSurveyMonkeyOp string

const (
	SegmentTypeItemSurveyMonkeyOpStarted      SegmentTypeItemSurveyMonkeyOp = "started"
	SegmentTypeItemSurveyMonkeyOpCompleted    SegmentTypeItemSurveyMonkeyOp = "completed"
	SegmentTypeItemSurveyMonkeyOpNotStarted   SegmentTypeItemSurveyMonkeyOp = "not_started"
	SegmentTypeItemSurveyMonkeyOpNotCompleted SegmentTypeItemSurveyMonkeyOp = "not_completed"
)

func NewSegmentTypeItemSurveyMonkeyOpFromString(s string) (SegmentTypeItemSurveyMonkeyOp, error) {
	switch s {
	case "started":
		return SegmentTypeItemSurveyMonkeyOpStarted, nil
	case "completed":
		return SegmentTypeItemSurveyMonkeyOpCompleted, nil
	case "not_started":
		return SegmentTypeItemSurveyMonkeyOpNotStarted, nil
	case "not_completed":
		return SegmentTypeItemSurveyMonkeyOpNotCompleted, nil
	}
	var t SegmentTypeItemSurveyMonkeyOp
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemSurveyMonkeyOp) Ptr() *SegmentTypeItemSurveyMonkeyOp {
	return &s
}

var (
	segmentTypeItemTextMergeFieldField = big.NewInt(1 << 0)
	segmentTypeItemTextMergeFieldOp    = big.NewInt(1 << 1)
	segmentTypeItemTextMergeFieldValue = big.NewInt(1 << 2)
)

// Segment by a given text or number merge field.
type SegmentTypeItemTextMerge struct {
	// A text or number merge field to segment.
	Field string `json:"field" url:"field"`
	// Whether the member's merge information is/is not, contains/does not contain, starts/ends with, or is greater/less than a value
	Op SegmentTypeItemTextMergeOp `json:"op" url:"op"`
	// The value to segment a text or number merge field with.
	Value *string `json:"value,omitempty" url:"value,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentTypeItemTextMerge) GetField() string {
	if s == nil {
		return ""
	}
	return s.Field
}

func (s *SegmentTypeItemTextMerge) GetOp() SegmentTypeItemTextMergeOp {
	if s == nil {
		return ""
	}
	return s.Op
}

func (s *SegmentTypeItemTextMerge) GetValue() *string {
	if s == nil {
		return nil
	}
	return s.Value
}

func (s *SegmentTypeItemTextMerge) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentTypeItemTextMerge) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetField sets the Field field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemTextMerge) SetField(field string) {
	s.Field = field
	s.require(segmentTypeItemTextMergeFieldField)
}

// SetOp sets the Op field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemTextMerge) SetOp(op SegmentTypeItemTextMergeOp) {
	s.Op = op
	s.require(segmentTypeItemTextMergeFieldOp)
}

// SetValue sets the Value field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemTextMerge) SetValue(value *string) {
	s.Value = value
	s.require(segmentTypeItemTextMergeFieldValue)
}

func (s *SegmentTypeItemTextMerge) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentTypeItemTextMerge
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentTypeItemTextMerge(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentTypeItemTextMerge) MarshalJSON() ([]byte, error) {
	type embed SegmentTypeItemTextMerge
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentTypeItemTextMerge) String() string {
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

// Whether the member's merge information is/is not, contains/does not contain, starts/ends with, or is greater/less than a value
type SegmentTypeItemTextMergeOp string

const (
	SegmentTypeItemTextMergeOpIs         SegmentTypeItemTextMergeOp = "is"
	SegmentTypeItemTextMergeOpNot        SegmentTypeItemTextMergeOp = "not"
	SegmentTypeItemTextMergeOpContains   SegmentTypeItemTextMergeOp = "contains"
	SegmentTypeItemTextMergeOpNotcontain SegmentTypeItemTextMergeOp = "notcontain"
	SegmentTypeItemTextMergeOpStarts     SegmentTypeItemTextMergeOp = "starts"
	SegmentTypeItemTextMergeOpEnds       SegmentTypeItemTextMergeOp = "ends"
	SegmentTypeItemTextMergeOpGreater    SegmentTypeItemTextMergeOp = "greater"
	SegmentTypeItemTextMergeOpLess       SegmentTypeItemTextMergeOp = "less"
	SegmentTypeItemTextMergeOpBlank      SegmentTypeItemTextMergeOp = "blank"
	SegmentTypeItemTextMergeOpBlankNot   SegmentTypeItemTextMergeOp = "blank_not"
)

func NewSegmentTypeItemTextMergeOpFromString(s string) (SegmentTypeItemTextMergeOp, error) {
	switch s {
	case "is":
		return SegmentTypeItemTextMergeOpIs, nil
	case "not":
		return SegmentTypeItemTextMergeOpNot, nil
	case "contains":
		return SegmentTypeItemTextMergeOpContains, nil
	case "notcontain":
		return SegmentTypeItemTextMergeOpNotcontain, nil
	case "starts":
		return SegmentTypeItemTextMergeOpStarts, nil
	case "ends":
		return SegmentTypeItemTextMergeOpEnds, nil
	case "greater":
		return SegmentTypeItemTextMergeOpGreater, nil
	case "less":
		return SegmentTypeItemTextMergeOpLess, nil
	case "blank":
		return SegmentTypeItemTextMergeOpBlank, nil
	case "blank_not":
		return SegmentTypeItemTextMergeOpBlankNot, nil
	}
	var t SegmentTypeItemTextMergeOp
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemTextMergeOp) Ptr() *SegmentTypeItemTextMergeOp {
	return &s
}

var (
	segmentTypeItemVipFieldField = big.NewInt(1 << 0)
	segmentTypeItemVipFieldOp    = big.NewInt(1 << 1)
)

// Segment by VIP status.
type SegmentTypeItemVip struct {
	// Segment by VIP status.
	Field SegmentTypeItemVipField `json:"field" url:"field"`
	// Whether the member is or is not marked as VIP.
	Op SegmentTypeItemVipOp `json:"op" url:"op"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentTypeItemVip) GetField() SegmentTypeItemVipField {
	if s == nil {
		return ""
	}
	return s.Field
}

func (s *SegmentTypeItemVip) GetOp() SegmentTypeItemVipOp {
	if s == nil {
		return ""
	}
	return s.Op
}

func (s *SegmentTypeItemVip) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentTypeItemVip) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetField sets the Field field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemVip) SetField(field SegmentTypeItemVipField) {
	s.Field = field
	s.require(segmentTypeItemVipFieldField)
}

// SetOp sets the Op field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemVip) SetOp(op SegmentTypeItemVipOp) {
	s.Op = op
	s.require(segmentTypeItemVipFieldOp)
}

func (s *SegmentTypeItemVip) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentTypeItemVip
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentTypeItemVip(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentTypeItemVip) MarshalJSON() ([]byte, error) {
	type embed SegmentTypeItemVip
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentTypeItemVip) String() string {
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

// Segment by VIP status.
type SegmentTypeItemVipField string

const (
	SegmentTypeItemVipFieldGmonkey SegmentTypeItemVipField = "gmonkey"
)

func NewSegmentTypeItemVipFieldFromString(s string) (SegmentTypeItemVipField, error) {
	switch s {
	case "gmonkey":
		return SegmentTypeItemVipFieldGmonkey, nil
	}
	var t SegmentTypeItemVipField
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemVipField) Ptr() *SegmentTypeItemVipField {
	return &s
}

// Whether the member is or is not marked as VIP.
type SegmentTypeItemVipOp string

const (
	SegmentTypeItemVipOpMember    SegmentTypeItemVipOp = "member"
	SegmentTypeItemVipOpNotmember SegmentTypeItemVipOp = "notmember"
)

func NewSegmentTypeItemVipOpFromString(s string) (SegmentTypeItemVipOp, error) {
	switch s {
	case "member":
		return SegmentTypeItemVipOpMember, nil
	case "notmember":
		return SegmentTypeItemVipOpNotmember, nil
	}
	var t SegmentTypeItemVipOp
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemVipOp) Ptr() *SegmentTypeItemVipOp {
	return &s
}

var (
	segmentTypeItemZipMergeFieldExtra = big.NewInt(1 << 0)
	segmentTypeItemZipMergeFieldField = big.NewInt(1 << 1)
	segmentTypeItemZipMergeFieldOp    = big.NewInt(1 << 2)
	segmentTypeItemZipMergeFieldValue = big.NewInt(1 << 3)
)

// Segment by an address-type merge field within a given distance.
type SegmentTypeItemZipMerge struct {
	// The city or the zip being used to segment against.
	Extra string `json:"extra" url:"extra"`
	// An address or zip-type merge field to segment.
	Field string `json:"field" url:"field"`
	// Whether the member's address merge field is within a given distance from a city or zip.
	Op SegmentTypeItemZipMergeOp `json:"op" url:"op"`
	// The distance from the city/zip.
	Value string `json:"value" url:"value"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (s *SegmentTypeItemZipMerge) GetExtra() string {
	if s == nil {
		return ""
	}
	return s.Extra
}

func (s *SegmentTypeItemZipMerge) GetField() string {
	if s == nil {
		return ""
	}
	return s.Field
}

func (s *SegmentTypeItemZipMerge) GetOp() SegmentTypeItemZipMergeOp {
	if s == nil {
		return ""
	}
	return s.Op
}

func (s *SegmentTypeItemZipMerge) GetValue() string {
	if s == nil {
		return ""
	}
	return s.Value
}

func (s *SegmentTypeItemZipMerge) GetExtraProperties() map[string]interface{} {
	if s == nil {
		return nil
	}
	return s.extraProperties
}

func (s *SegmentTypeItemZipMerge) require(field *big.Int) {
	next := new(big.Int)
	if s.explicitFields != nil {
		next.Set(s.explicitFields)
	}
	next.Or(next, field)
	s.explicitFields = next
}

// SetExtra sets the Extra field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemZipMerge) SetExtra(extra string) {
	s.Extra = extra
	s.require(segmentTypeItemZipMergeFieldExtra)
}

// SetField sets the Field field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemZipMerge) SetField(field string) {
	s.Field = field
	s.require(segmentTypeItemZipMergeFieldField)
}

// SetOp sets the Op field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemZipMerge) SetOp(op SegmentTypeItemZipMergeOp) {
	s.Op = op
	s.require(segmentTypeItemZipMergeFieldOp)
}

// SetValue sets the Value field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (s *SegmentTypeItemZipMerge) SetValue(value string) {
	s.Value = value
	s.require(segmentTypeItemZipMergeFieldValue)
}

func (s *SegmentTypeItemZipMerge) UnmarshalJSON(data []byte) error {
	type unmarshaler SegmentTypeItemZipMerge
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*s = SegmentTypeItemZipMerge(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *s)
	if err != nil {
		return err
	}
	s.extraProperties = extraProperties
	s.rawJSON = json.RawMessage(data)
	return nil
}

func (s *SegmentTypeItemZipMerge) MarshalJSON() ([]byte, error) {
	type embed SegmentTypeItemZipMerge
	var marshaler = struct {
		embed
	}{
		embed: embed(*s),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, s.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (s *SegmentTypeItemZipMerge) String() string {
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

// Whether the member's address merge field is within a given distance from a city or zip.
type SegmentTypeItemZipMergeOp string

const (
	SegmentTypeItemZipMergeOpGeoin SegmentTypeItemZipMergeOp = "geoin"
)

func NewSegmentTypeItemZipMergeOpFromString(s string) (SegmentTypeItemZipMergeOp, error) {
	switch s {
	case "geoin":
		return SegmentTypeItemZipMergeOpGeoin, nil
	}
	var t SegmentTypeItemZipMergeOp
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (s SegmentTypeItemZipMergeOp) Ptr() *SegmentTypeItemZipMergeOp {
	return &s
}
