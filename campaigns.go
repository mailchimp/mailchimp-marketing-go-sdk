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
	createCampaignsRequestFieldContentType     = big.NewInt(1 << 0)
	createCampaignsRequestFieldRecipients      = big.NewInt(1 << 1)
	createCampaignsRequestFieldRssOpts         = big.NewInt(1 << 2)
	createCampaignsRequestFieldSettings        = big.NewInt(1 << 3)
	createCampaignsRequestFieldSocialCard      = big.NewInt(1 << 4)
	createCampaignsRequestFieldTracking        = big.NewInt(1 << 5)
	createCampaignsRequestFieldType            = big.NewInt(1 << 6)
	createCampaignsRequestFieldVariateSettings = big.NewInt(1 << 7)
)

type CreateCampaignsRequest struct {
	// How the campaign's content is put together. The old drag and drop editor uses 'template' while the new editor uses 'multichannel'. Defaults to template.
	ContentType *CreateCampaignsRequestContentType `json:"content_type,omitempty" url:"-"`
	// List settings for the campaign.
	Recipients *CreateCampaignsRequestRecipients `json:"recipients,omitempty" url:"-"`
	// [RSS](https://mailchimp.com/help/share-your-blog-posts-with-mailchimp/) options, specific to an RSS campaign.
	RssOpts *CreateCampaignsRequestRssOpts `json:"rss_opts,omitempty" url:"-"`
	// The settings for your campaign, including subject, from name, reply-to address, and more.
	Settings *CreateCampaignsRequestSettings `json:"settings,omitempty" url:"-"`
	// The preview for the campaign, rendered by social networks like Facebook and Twitter. [Learn more](https://mailchimp.com/help/enable-and-customize-social-cards/).
	SocialCard *CreateCampaignsRequestSocialCard `json:"social_card,omitempty" url:"-"`
	Tracking   *CampaignTrackingOptions          `json:"tracking,omitempty" url:"-"`
	// There are four types of [campaigns](https://mailchimp.com/help/getting-started-with-campaigns/) you can create in Mailchimp. A/B Split campaigns have been deprecated and variate campaigns should be used instead.
	Type CreateCampaignsRequestType `json:"type" url:"-"`
	// The settings specific to A/B test campaigns.
	VariateSettings *CreateCampaignsRequestVariateSettings `json:"variate_settings,omitempty" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (c *CreateCampaignsRequest) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetContentType sets the ContentType field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequest) SetContentType(contentType *CreateCampaignsRequestContentType) {
	c.ContentType = contentType
	c.require(createCampaignsRequestFieldContentType)
}

// SetRecipients sets the Recipients field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequest) SetRecipients(recipients *CreateCampaignsRequestRecipients) {
	c.Recipients = recipients
	c.require(createCampaignsRequestFieldRecipients)
}

// SetRssOpts sets the RssOpts field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequest) SetRssOpts(rssOpts *CreateCampaignsRequestRssOpts) {
	c.RssOpts = rssOpts
	c.require(createCampaignsRequestFieldRssOpts)
}

// SetSettings sets the Settings field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequest) SetSettings(settings *CreateCampaignsRequestSettings) {
	c.Settings = settings
	c.require(createCampaignsRequestFieldSettings)
}

// SetSocialCard sets the SocialCard field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequest) SetSocialCard(socialCard *CreateCampaignsRequestSocialCard) {
	c.SocialCard = socialCard
	c.require(createCampaignsRequestFieldSocialCard)
}

// SetTracking sets the Tracking field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequest) SetTracking(tracking *CampaignTrackingOptions) {
	c.Tracking = tracking
	c.require(createCampaignsRequestFieldTracking)
}

// SetType sets the Type field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequest) SetType(type_ CreateCampaignsRequestType) {
	c.Type = type_
	c.require(createCampaignsRequestFieldType)
}

// SetVariateSettings sets the VariateSettings field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequest) SetVariateSettings(variateSettings *CreateCampaignsRequestVariateSettings) {
	c.VariateSettings = variateSettings
	c.require(createCampaignsRequestFieldVariateSettings)
}

func (c *CreateCampaignsRequest) UnmarshalJSON(data []byte) error {
	type unmarshaler CreateCampaignsRequest
	var body unmarshaler
	if err := json.Unmarshal(data, &body); err != nil {
		return err
	}
	*c = CreateCampaignsRequest(body)
	return nil
}

func (c *CreateCampaignsRequest) MarshalJSON() ([]byte, error) {
	type embed CreateCampaignsRequest
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

var (
	createActionCancelSendCampaignsRequestFieldCampaignID = big.NewInt(1 << 0)
)

type CreateActionCancelSendCampaignsRequest struct {
	// The unique id for the campaign.
	CampaignID string `json:"-" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (c *CreateActionCancelSendCampaignsRequest) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateActionCancelSendCampaignsRequest) SetCampaignID(campaignID string) {
	c.CampaignID = campaignID
	c.require(createActionCancelSendCampaignsRequestFieldCampaignID)
}

var (
	createActionCreateResendCampaignsRequestFieldCampaignID   = big.NewInt(1 << 0)
	createActionCreateResendCampaignsRequestFieldShortcutType = big.NewInt(1 << 1)
)

type CreateActionCreateResendCampaignsRequest struct {
	// The unique id for the campaign.
	CampaignID string `json:"-" url:"-"`
	// Which campaign resend shortcut to use. Default is `to_non_openers`.
	ShortcutType *CreateActionCreateResendCampaignsRequestShortcutType `json:"shortcut_type,omitempty" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (c *CreateActionCreateResendCampaignsRequest) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateActionCreateResendCampaignsRequest) SetCampaignID(campaignID string) {
	c.CampaignID = campaignID
	c.require(createActionCreateResendCampaignsRequestFieldCampaignID)
}

// SetShortcutType sets the ShortcutType field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateActionCreateResendCampaignsRequest) SetShortcutType(shortcutType *CreateActionCreateResendCampaignsRequestShortcutType) {
	c.ShortcutType = shortcutType
	c.require(createActionCreateResendCampaignsRequestFieldShortcutType)
}

func (c *CreateActionCreateResendCampaignsRequest) UnmarshalJSON(data []byte) error {
	type unmarshaler CreateActionCreateResendCampaignsRequest
	var body unmarshaler
	if err := json.Unmarshal(data, &body); err != nil {
		return err
	}
	*c = CreateActionCreateResendCampaignsRequest(body)
	return nil
}

func (c *CreateActionCreateResendCampaignsRequest) MarshalJSON() ([]byte, error) {
	type embed CreateActionCreateResendCampaignsRequest
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

var (
	createActionPauseCampaignsRequestFieldCampaignID = big.NewInt(1 << 0)
)

type CreateActionPauseCampaignsRequest struct {
	// The unique id for the campaign.
	CampaignID string `json:"-" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (c *CreateActionPauseCampaignsRequest) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateActionPauseCampaignsRequest) SetCampaignID(campaignID string) {
	c.CampaignID = campaignID
	c.require(createActionPauseCampaignsRequestFieldCampaignID)
}

var (
	createActionReplicateCampaignsRequestFieldCampaignID = big.NewInt(1 << 0)
)

type CreateActionReplicateCampaignsRequest struct {
	// The unique id for the campaign.
	CampaignID string `json:"-" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (c *CreateActionReplicateCampaignsRequest) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateActionReplicateCampaignsRequest) SetCampaignID(campaignID string) {
	c.CampaignID = campaignID
	c.require(createActionReplicateCampaignsRequestFieldCampaignID)
}

var (
	createActionResumeCampaignsRequestFieldCampaignID = big.NewInt(1 << 0)
)

type CreateActionResumeCampaignsRequest struct {
	// The unique id for the campaign.
	CampaignID string `json:"-" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (c *CreateActionResumeCampaignsRequest) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateActionResumeCampaignsRequest) SetCampaignID(campaignID string) {
	c.CampaignID = campaignID
	c.require(createActionResumeCampaignsRequestFieldCampaignID)
}

var (
	createActionScheduleCampaignsRequestFieldCampaignID    = big.NewInt(1 << 0)
	createActionScheduleCampaignsRequestFieldBatchDelivery = big.NewInt(1 << 1)
	createActionScheduleCampaignsRequestFieldScheduleTime  = big.NewInt(1 << 2)
	createActionScheduleCampaignsRequestFieldTimewarp      = big.NewInt(1 << 3)
)

type CreateActionScheduleCampaignsRequest struct {
	// The unique id for the campaign.
	CampaignID string `json:"-" url:"-"`
	// Choose whether the campaign should use [Batch Delivery](https://mailchimp.com/help/schedule-batch-delivery/). Cannot be set to `true` for campaigns using [Timewarp](https://mailchimp.com/help/use-timewarp/).
	BatchDelivery *CreateActionScheduleCampaignsRequestBatchDelivery `json:"batch_delivery,omitempty" url:"-"`
	// The UTC date and time to schedule the campaign for delivery in ISO 8601 format. Campaigns may only be scheduled to send on the quarter-hour (:00, :15, :30, :45).
	ScheduleTime time.Time `json:"schedule_time" url:"-"`
	// Choose whether the campaign should use [Timewarp](https://mailchimp.com/help/use-timewarp/) when sending. Campaigns scheduled with Timewarp are localized based on the recipients' time zones. For example, a Timewarp campaign with a `schedule_time` of 13:00 will be sent to each recipient at 1:00pm in their local time. Cannot be set to `true` for campaigns using [Batch Delivery](https://mailchimp.com/help/schedule-batch-delivery/).
	Timewarp *bool `json:"timewarp,omitempty" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (c *CreateActionScheduleCampaignsRequest) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateActionScheduleCampaignsRequest) SetCampaignID(campaignID string) {
	c.CampaignID = campaignID
	c.require(createActionScheduleCampaignsRequestFieldCampaignID)
}

// SetBatchDelivery sets the BatchDelivery field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateActionScheduleCampaignsRequest) SetBatchDelivery(batchDelivery *CreateActionScheduleCampaignsRequestBatchDelivery) {
	c.BatchDelivery = batchDelivery
	c.require(createActionScheduleCampaignsRequestFieldBatchDelivery)
}

// SetScheduleTime sets the ScheduleTime field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateActionScheduleCampaignsRequest) SetScheduleTime(scheduleTime time.Time) {
	c.ScheduleTime = scheduleTime
	c.require(createActionScheduleCampaignsRequestFieldScheduleTime)
}

// SetTimewarp sets the Timewarp field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateActionScheduleCampaignsRequest) SetTimewarp(timewarp *bool) {
	c.Timewarp = timewarp
	c.require(createActionScheduleCampaignsRequestFieldTimewarp)
}

func (c *CreateActionScheduleCampaignsRequest) UnmarshalJSON(data []byte) error {
	type embed CreateActionScheduleCampaignsRequest
	var body = struct {
		embed
		ScheduleTime *internal.DateTime `json:"schedule_time"`
	}{
		embed: embed(*c),
	}
	if err := json.Unmarshal(data, &body); err != nil {
		return err
	}
	*c = CreateActionScheduleCampaignsRequest(body.embed)
	c.ScheduleTime = body.ScheduleTime.Time()
	return nil
}

func (c *CreateActionScheduleCampaignsRequest) MarshalJSON() ([]byte, error) {
	type embed CreateActionScheduleCampaignsRequest
	var marshaler = struct {
		embed
		ScheduleTime *internal.DateTime `json:"schedule_time"`
	}{
		embed:        embed(*c),
		ScheduleTime: internal.NewDateTime(c.ScheduleTime),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

var (
	createActionSendCampaignsRequestFieldCampaignID = big.NewInt(1 << 0)
)

type CreateActionSendCampaignsRequest struct {
	// The unique id for the campaign.
	CampaignID string `json:"-" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (c *CreateActionSendCampaignsRequest) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateActionSendCampaignsRequest) SetCampaignID(campaignID string) {
	c.CampaignID = campaignID
	c.require(createActionSendCampaignsRequestFieldCampaignID)
}

var (
	createActionTestCampaignsRequestFieldCampaignID = big.NewInt(1 << 0)
	createActionTestCampaignsRequestFieldSendType   = big.NewInt(1 << 1)
	createActionTestCampaignsRequestFieldTestEmails = big.NewInt(1 << 2)
)

type CreateActionTestCampaignsRequest struct {
	// The unique id for the campaign.
	CampaignID string `json:"-" url:"-"`
	// Choose the type of test email to send.
	SendType CreateActionTestCampaignsRequestSendType `json:"send_type" url:"-"`
	// An array of email addresses to send the test email to.
	TestEmails []string `json:"test_emails" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (c *CreateActionTestCampaignsRequest) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateActionTestCampaignsRequest) SetCampaignID(campaignID string) {
	c.CampaignID = campaignID
	c.require(createActionTestCampaignsRequestFieldCampaignID)
}

// SetSendType sets the SendType field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateActionTestCampaignsRequest) SetSendType(sendType CreateActionTestCampaignsRequestSendType) {
	c.SendType = sendType
	c.require(createActionTestCampaignsRequestFieldSendType)
}

// SetTestEmails sets the TestEmails field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateActionTestCampaignsRequest) SetTestEmails(testEmails []string) {
	c.TestEmails = testEmails
	c.require(createActionTestCampaignsRequestFieldTestEmails)
}

func (c *CreateActionTestCampaignsRequest) UnmarshalJSON(data []byte) error {
	type unmarshaler CreateActionTestCampaignsRequest
	var body unmarshaler
	if err := json.Unmarshal(data, &body); err != nil {
		return err
	}
	*c = CreateActionTestCampaignsRequest(body)
	return nil
}

func (c *CreateActionTestCampaignsRequest) MarshalJSON() ([]byte, error) {
	type embed CreateActionTestCampaignsRequest
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

var (
	createActionUnscheduleCampaignsRequestFieldCampaignID = big.NewInt(1 << 0)
)

type CreateActionUnscheduleCampaignsRequest struct {
	// The unique id for the campaign.
	CampaignID string `json:"-" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (c *CreateActionUnscheduleCampaignsRequest) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateActionUnscheduleCampaignsRequest) SetCampaignID(campaignID string) {
	c.CampaignID = campaignID
	c.require(createActionUnscheduleCampaignsRequestFieldCampaignID)
}

var (
	createFeedbackCampaignsRequestFieldCampaignID = big.NewInt(1 << 0)
	createFeedbackCampaignsRequestFieldBlockID    = big.NewInt(1 << 1)
	createFeedbackCampaignsRequestFieldIsComplete = big.NewInt(1 << 2)
	createFeedbackCampaignsRequestFieldMessage    = big.NewInt(1 << 3)
)

type CreateFeedbackCampaignsRequest struct {
	// The unique id for the campaign.
	CampaignID string `json:"-" url:"-"`
	// The block id for the editable block that the feedback addresses.
	BlockID *int `json:"block_id,omitempty" url:"-"`
	// The status of feedback.
	IsComplete *bool `json:"is_complete,omitempty" url:"-"`
	// The content of the feedback.
	Message string `json:"message" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (c *CreateFeedbackCampaignsRequest) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateFeedbackCampaignsRequest) SetCampaignID(campaignID string) {
	c.CampaignID = campaignID
	c.require(createFeedbackCampaignsRequestFieldCampaignID)
}

// SetBlockID sets the BlockID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateFeedbackCampaignsRequest) SetBlockID(blockID *int) {
	c.BlockID = blockID
	c.require(createFeedbackCampaignsRequestFieldBlockID)
}

// SetIsComplete sets the IsComplete field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateFeedbackCampaignsRequest) SetIsComplete(isComplete *bool) {
	c.IsComplete = isComplete
	c.require(createFeedbackCampaignsRequestFieldIsComplete)
}

// SetMessage sets the Message field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateFeedbackCampaignsRequest) SetMessage(message string) {
	c.Message = message
	c.require(createFeedbackCampaignsRequestFieldMessage)
}

func (c *CreateFeedbackCampaignsRequest) UnmarshalJSON(data []byte) error {
	type unmarshaler CreateFeedbackCampaignsRequest
	var body unmarshaler
	if err := json.Unmarshal(data, &body); err != nil {
		return err
	}
	*c = CreateFeedbackCampaignsRequest(body)
	return nil
}

func (c *CreateFeedbackCampaignsRequest) MarshalJSON() ([]byte, error) {
	type embed CreateFeedbackCampaignsRequest
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

var (
	deleteCampaignsRequestFieldCampaignID = big.NewInt(1 << 0)
)

type DeleteCampaignsRequest struct {
	// The unique id for the campaign.
	CampaignID string `json:"-" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (d *DeleteCampaignsRequest) require(field *big.Int) {
	next := new(big.Int)
	if d.explicitFields != nil {
		next.Set(d.explicitFields)
	}
	next.Or(next, field)
	d.explicitFields = next
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (d *DeleteCampaignsRequest) SetCampaignID(campaignID string) {
	d.CampaignID = campaignID
	d.require(deleteCampaignsRequestFieldCampaignID)
}

var (
	deleteFeedbackCampaignsRequestFieldCampaignID = big.NewInt(1 << 0)
	deleteFeedbackCampaignsRequestFieldFeedbackID = big.NewInt(1 << 1)
)

type DeleteFeedbackCampaignsRequest struct {
	// The unique id for the campaign.
	CampaignID string `json:"-" url:"-"`
	// The unique id for the feedback message.
	FeedbackID string `json:"-" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (d *DeleteFeedbackCampaignsRequest) require(field *big.Int) {
	next := new(big.Int)
	if d.explicitFields != nil {
		next.Set(d.explicitFields)
	}
	next.Or(next, field)
	d.explicitFields = next
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (d *DeleteFeedbackCampaignsRequest) SetCampaignID(campaignID string) {
	d.CampaignID = campaignID
	d.require(deleteFeedbackCampaignsRequestFieldCampaignID)
}

// SetFeedbackID sets the FeedbackID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (d *DeleteFeedbackCampaignsRequest) SetFeedbackID(feedbackID string) {
	d.FeedbackID = feedbackID
	d.require(deleteFeedbackCampaignsRequestFieldFeedbackID)
}

var (
	getCampaignsRequestFieldCampaignID                       = big.NewInt(1 << 0)
	getCampaignsRequestFieldFields                           = big.NewInt(1 << 1)
	getCampaignsRequestFieldExcludeFields                    = big.NewInt(1 << 2)
	getCampaignsRequestFieldIncludeResendShortcutEligibility = big.NewInt(1 << 3)
	getCampaignsRequestFieldIncludeResendShortcutUsage       = big.NewInt(1 << 4)
)

type GetCampaignsRequest struct {
	// The unique id for the campaign.
	CampaignID string `json:"-" url:"-"`
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`
	// Return the `resend_shortcut_eligibility` field in the response, which tells you if the campaign is eligible for the various Campaign Resend Shortcuts offered.
	IncludeResendShortcutEligibility *bool `json:"-" url:"include_resend_shortcut_eligibility,omitempty"`
	// Return the `resend_shortcut_usage` field in the response.  This includes information about campaigns related by a shortcut.
	IncludeResendShortcutUsage *bool `json:"-" url:"include_resend_shortcut_usage,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (g *GetCampaignsRequest) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetCampaignsRequest) SetCampaignID(campaignID string) {
	g.CampaignID = campaignID
	g.require(getCampaignsRequestFieldCampaignID)
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetCampaignsRequest) SetFields(fields []*string) {
	g.Fields = fields
	g.require(getCampaignsRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetCampaignsRequest) SetExcludeFields(excludeFields []*string) {
	g.ExcludeFields = excludeFields
	g.require(getCampaignsRequestFieldExcludeFields)
}

// SetIncludeResendShortcutEligibility sets the IncludeResendShortcutEligibility field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetCampaignsRequest) SetIncludeResendShortcutEligibility(includeResendShortcutEligibility *bool) {
	g.IncludeResendShortcutEligibility = includeResendShortcutEligibility
	g.require(getCampaignsRequestFieldIncludeResendShortcutEligibility)
}

// SetIncludeResendShortcutUsage sets the IncludeResendShortcutUsage field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetCampaignsRequest) SetIncludeResendShortcutUsage(includeResendShortcutUsage *bool) {
	g.IncludeResendShortcutUsage = includeResendShortcutUsage
	g.require(getCampaignsRequestFieldIncludeResendShortcutUsage)
}

var (
	getContentCampaignsRequestFieldCampaignID    = big.NewInt(1 << 0)
	getContentCampaignsRequestFieldFields        = big.NewInt(1 << 1)
	getContentCampaignsRequestFieldExcludeFields = big.NewInt(1 << 2)
)

type GetContentCampaignsRequest struct {
	// The unique id for the campaign.
	CampaignID string `json:"-" url:"-"`
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (g *GetContentCampaignsRequest) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetContentCampaignsRequest) SetCampaignID(campaignID string) {
	g.CampaignID = campaignID
	g.require(getContentCampaignsRequestFieldCampaignID)
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetContentCampaignsRequest) SetFields(fields []*string) {
	g.Fields = fields
	g.require(getContentCampaignsRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetContentCampaignsRequest) SetExcludeFields(excludeFields []*string) {
	g.ExcludeFields = excludeFields
	g.require(getContentCampaignsRequestFieldExcludeFields)
}

var (
	getFeedbackCampaignsRequestFieldCampaignID    = big.NewInt(1 << 0)
	getFeedbackCampaignsRequestFieldFeedbackID    = big.NewInt(1 << 1)
	getFeedbackCampaignsRequestFieldFields        = big.NewInt(1 << 2)
	getFeedbackCampaignsRequestFieldExcludeFields = big.NewInt(1 << 3)
)

type GetFeedbackCampaignsRequest struct {
	// The unique id for the campaign.
	CampaignID string `json:"-" url:"-"`
	// The unique id for the feedback message.
	FeedbackID string `json:"-" url:"-"`
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (g *GetFeedbackCampaignsRequest) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetFeedbackCampaignsRequest) SetCampaignID(campaignID string) {
	g.CampaignID = campaignID
	g.require(getFeedbackCampaignsRequestFieldCampaignID)
}

// SetFeedbackID sets the FeedbackID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetFeedbackCampaignsRequest) SetFeedbackID(feedbackID string) {
	g.FeedbackID = feedbackID
	g.require(getFeedbackCampaignsRequestFieldFeedbackID)
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetFeedbackCampaignsRequest) SetFields(fields []*string) {
	g.Fields = fields
	g.require(getFeedbackCampaignsRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetFeedbackCampaignsRequest) SetExcludeFields(excludeFields []*string) {
	g.ExcludeFields = excludeFields
	g.require(getFeedbackCampaignsRequestFieldExcludeFields)
}

var (
	listCampaignsRequestFieldFields                           = big.NewInt(1 << 0)
	listCampaignsRequestFieldExcludeFields                    = big.NewInt(1 << 1)
	listCampaignsRequestFieldCount                            = big.NewInt(1 << 2)
	listCampaignsRequestFieldOffset                           = big.NewInt(1 << 3)
	listCampaignsRequestFieldType                             = big.NewInt(1 << 4)
	listCampaignsRequestFieldStatus                           = big.NewInt(1 << 5)
	listCampaignsRequestFieldBeforeSendTime                   = big.NewInt(1 << 6)
	listCampaignsRequestFieldSinceSendTime                    = big.NewInt(1 << 7)
	listCampaignsRequestFieldBeforeCreateTime                 = big.NewInt(1 << 8)
	listCampaignsRequestFieldSinceCreateTime                  = big.NewInt(1 << 9)
	listCampaignsRequestFieldListID                           = big.NewInt(1 << 10)
	listCampaignsRequestFieldFolderID                         = big.NewInt(1 << 11)
	listCampaignsRequestFieldMemberID                         = big.NewInt(1 << 12)
	listCampaignsRequestFieldSortField                        = big.NewInt(1 << 13)
	listCampaignsRequestFieldSortDir                          = big.NewInt(1 << 14)
	listCampaignsRequestFieldIncludeResendShortcutEligibility = big.NewInt(1 << 15)
	listCampaignsRequestFieldIncludeResendShortcutUsage       = big.NewInt(1 << 16)
)

type ListCampaignsRequest struct {
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`
	// The number of records to return. Default value is 10. Maximum value is 1000
	Count *int `json:"-" url:"count,omitempty"`
	// Used for [pagination](https://mailchimp.com/developer/marketing/docs/methods-parameters/#pagination), this is the number of records from a collection to skip. Default value is 0.
	Offset *int `json:"-" url:"offset,omitempty"`
	// The campaign type.
	Type *ListCampaignsRequestType `json:"-" url:"type,omitempty"`
	// The status of the campaign.
	Status *ListCampaignsRequestStatus `json:"-" url:"status,omitempty"`
	// Restrict the response to campaigns sent before the set time. Uses ISO 8601 time format: 2015-10-21T15:41:36+00:00.
	BeforeSendTime *time.Time `json:"-" url:"before_send_time,omitempty"`
	// Restrict the response to campaigns sent after the set time. Uses ISO 8601 time format: 2015-10-21T15:41:36+00:00.
	SinceSendTime *time.Time `json:"-" url:"since_send_time,omitempty"`
	// Restrict the response to campaigns created before the set time. Uses ISO 8601 time format: 2015-10-21T15:41:36+00:00.
	BeforeCreateTime *time.Time `json:"-" url:"before_create_time,omitempty"`
	// Restrict the response to campaigns created after the set time. Uses ISO 8601 time format: 2015-10-21T15:41:36+00:00.
	SinceCreateTime *time.Time `json:"-" url:"since_create_time,omitempty"`
	// The unique id for the list.
	ListID *string `json:"-" url:"list_id,omitempty"`
	// The unique folder id.
	FolderID *string `json:"-" url:"folder_id,omitempty"`
	// Retrieve campaigns sent to a particular list member. Member ID is The MD5 hash of the lowercase version of the list member’s email address.
	MemberID *string `json:"-" url:"member_id,omitempty"`
	// Returns files sorted by the specified field.
	SortField *ListCampaignsRequestSortField `json:"-" url:"sort_field,omitempty"`
	// Determines the order direction for sorted results.
	SortDir *ListCampaignsRequestSortDir `json:"-" url:"sort_dir,omitempty"`
	// Return the `resend_shortcut_eligibility` field in the response, which tells you if the campaign is eligible for the various Campaign Resend Shortcuts offered.
	IncludeResendShortcutEligibility *bool `json:"-" url:"include_resend_shortcut_eligibility,omitempty"`
	// Return the `resend_shortcut_usage` field in the response.  This includes information about campaigns related by a shortcut.
	IncludeResendShortcutUsage *bool `json:"-" url:"include_resend_shortcut_usage,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (l *ListCampaignsRequest) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListCampaignsRequest) SetFields(fields []*string) {
	l.Fields = fields
	l.require(listCampaignsRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListCampaignsRequest) SetExcludeFields(excludeFields []*string) {
	l.ExcludeFields = excludeFields
	l.require(listCampaignsRequestFieldExcludeFields)
}

// SetCount sets the Count field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListCampaignsRequest) SetCount(count *int) {
	l.Count = count
	l.require(listCampaignsRequestFieldCount)
}

// SetOffset sets the Offset field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListCampaignsRequest) SetOffset(offset *int) {
	l.Offset = offset
	l.require(listCampaignsRequestFieldOffset)
}

// SetType sets the Type field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListCampaignsRequest) SetType(type_ *ListCampaignsRequestType) {
	l.Type = type_
	l.require(listCampaignsRequestFieldType)
}

// SetStatus sets the Status field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListCampaignsRequest) SetStatus(status *ListCampaignsRequestStatus) {
	l.Status = status
	l.require(listCampaignsRequestFieldStatus)
}

// SetBeforeSendTime sets the BeforeSendTime field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListCampaignsRequest) SetBeforeSendTime(beforeSendTime *time.Time) {
	l.BeforeSendTime = beforeSendTime
	l.require(listCampaignsRequestFieldBeforeSendTime)
}

// SetSinceSendTime sets the SinceSendTime field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListCampaignsRequest) SetSinceSendTime(sinceSendTime *time.Time) {
	l.SinceSendTime = sinceSendTime
	l.require(listCampaignsRequestFieldSinceSendTime)
}

// SetBeforeCreateTime sets the BeforeCreateTime field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListCampaignsRequest) SetBeforeCreateTime(beforeCreateTime *time.Time) {
	l.BeforeCreateTime = beforeCreateTime
	l.require(listCampaignsRequestFieldBeforeCreateTime)
}

// SetSinceCreateTime sets the SinceCreateTime field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListCampaignsRequest) SetSinceCreateTime(sinceCreateTime *time.Time) {
	l.SinceCreateTime = sinceCreateTime
	l.require(listCampaignsRequestFieldSinceCreateTime)
}

// SetListID sets the ListID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListCampaignsRequest) SetListID(listID *string) {
	l.ListID = listID
	l.require(listCampaignsRequestFieldListID)
}

// SetFolderID sets the FolderID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListCampaignsRequest) SetFolderID(folderID *string) {
	l.FolderID = folderID
	l.require(listCampaignsRequestFieldFolderID)
}

// SetMemberID sets the MemberID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListCampaignsRequest) SetMemberID(memberID *string) {
	l.MemberID = memberID
	l.require(listCampaignsRequestFieldMemberID)
}

// SetSortField sets the SortField field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListCampaignsRequest) SetSortField(sortField *ListCampaignsRequestSortField) {
	l.SortField = sortField
	l.require(listCampaignsRequestFieldSortField)
}

// SetSortDir sets the SortDir field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListCampaignsRequest) SetSortDir(sortDir *ListCampaignsRequestSortDir) {
	l.SortDir = sortDir
	l.require(listCampaignsRequestFieldSortDir)
}

// SetIncludeResendShortcutEligibility sets the IncludeResendShortcutEligibility field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListCampaignsRequest) SetIncludeResendShortcutEligibility(includeResendShortcutEligibility *bool) {
	l.IncludeResendShortcutEligibility = includeResendShortcutEligibility
	l.require(listCampaignsRequestFieldIncludeResendShortcutEligibility)
}

// SetIncludeResendShortcutUsage sets the IncludeResendShortcutUsage field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListCampaignsRequest) SetIncludeResendShortcutUsage(includeResendShortcutUsage *bool) {
	l.IncludeResendShortcutUsage = includeResendShortcutUsage
	l.require(listCampaignsRequestFieldIncludeResendShortcutUsage)
}

var (
	listFeedbackCampaignsRequestFieldCampaignID    = big.NewInt(1 << 0)
	listFeedbackCampaignsRequestFieldFields        = big.NewInt(1 << 1)
	listFeedbackCampaignsRequestFieldExcludeFields = big.NewInt(1 << 2)
)

type ListFeedbackCampaignsRequest struct {
	// The unique id for the campaign.
	CampaignID string `json:"-" url:"-"`
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (l *ListFeedbackCampaignsRequest) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFeedbackCampaignsRequest) SetCampaignID(campaignID string) {
	l.CampaignID = campaignID
	l.require(listFeedbackCampaignsRequestFieldCampaignID)
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFeedbackCampaignsRequest) SetFields(fields []*string) {
	l.Fields = fields
	l.require(listFeedbackCampaignsRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFeedbackCampaignsRequest) SetExcludeFields(excludeFields []*string) {
	l.ExcludeFields = excludeFields
	l.require(listFeedbackCampaignsRequestFieldExcludeFields)
}

var (
	listSendChecklistCampaignsRequestFieldCampaignID    = big.NewInt(1 << 0)
	listSendChecklistCampaignsRequestFieldFields        = big.NewInt(1 << 1)
	listSendChecklistCampaignsRequestFieldExcludeFields = big.NewInt(1 << 2)
)

type ListSendChecklistCampaignsRequest struct {
	// The unique id for the campaign.
	CampaignID string `json:"-" url:"-"`
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (l *ListSendChecklistCampaignsRequest) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListSendChecklistCampaignsRequest) SetCampaignID(campaignID string) {
	l.CampaignID = campaignID
	l.require(listSendChecklistCampaignsRequestFieldCampaignID)
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListSendChecklistCampaignsRequest) SetFields(fields []*string) {
	l.Fields = fields
	l.require(listSendChecklistCampaignsRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListSendChecklistCampaignsRequest) SetExcludeFields(excludeFields []*string) {
	l.ExcludeFields = excludeFields
	l.require(listSendChecklistCampaignsRequestFieldExcludeFields)
}

var (
	campaignContentFieldLinks           = big.NewInt(1 << 0)
	campaignContentFieldArchiveHTML     = big.NewInt(1 << 1)
	campaignContentFieldHTML            = big.NewInt(1 << 2)
	campaignContentFieldPlainText       = big.NewInt(1 << 3)
	campaignContentFieldVariateContents = big.NewInt(1 << 4)
)

// The HTML and plain-text content for a campaign.
type CampaignContent struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*CampaignContentLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// The Archive HTML for the campaign.
	ArchiveHTML *string `json:"archive_html,omitempty" url:"archive_html,omitempty"`
	// The raw HTML for the campaign.
	HTML *string `json:"html,omitempty" url:"html,omitempty"`
	// The plain-text portion of the campaign. If left unspecified, we'll generate this automatically.
	PlainText *string `json:"plain_text,omitempty" url:"plain_text,omitempty"`
	// Content options for multivariate campaigns.
	VariateContents []*CampaignContentVariateContentsItem `json:"variate_contents,omitempty" url:"variate_contents,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignContent) GetLinks() []*CampaignContentLinksItem {
	if c == nil {
		return nil
	}
	return c.Links
}

func (c *CampaignContent) GetArchiveHTML() *string {
	if c == nil {
		return nil
	}
	return c.ArchiveHTML
}

func (c *CampaignContent) GetHTML() *string {
	if c == nil {
		return nil
	}
	return c.HTML
}

func (c *CampaignContent) GetPlainText() *string {
	if c == nil {
		return nil
	}
	return c.PlainText
}

func (c *CampaignContent) GetVariateContents() []*CampaignContentVariateContentsItem {
	if c == nil {
		return nil
	}
	return c.VariateContents
}

func (c *CampaignContent) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignContent) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignContent) SetLinks(links []*CampaignContentLinksItem) {
	c.Links = links
	c.require(campaignContentFieldLinks)
}

// SetArchiveHTML sets the ArchiveHTML field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignContent) SetArchiveHTML(archiveHTML *string) {
	c.ArchiveHTML = archiveHTML
	c.require(campaignContentFieldArchiveHTML)
}

// SetHTML sets the HTML field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignContent) SetHTML(html *string) {
	c.HTML = html
	c.require(campaignContentFieldHTML)
}

// SetPlainText sets the PlainText field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignContent) SetPlainText(plainText *string) {
	c.PlainText = plainText
	c.require(campaignContentFieldPlainText)
}

// SetVariateContents sets the VariateContents field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignContent) SetVariateContents(variateContents []*CampaignContentVariateContentsItem) {
	c.VariateContents = variateContents
	c.require(campaignContentFieldVariateContents)
}

func (c *CampaignContent) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignContent
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignContent(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignContent) MarshalJSON() ([]byte, error) {
	type embed CampaignContent
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignContent) String() string {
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
	campaignContentLinksItemFieldHref         = big.NewInt(1 << 0)
	campaignContentLinksItemFieldMethod       = big.NewInt(1 << 1)
	campaignContentLinksItemFieldRel          = big.NewInt(1 << 2)
	campaignContentLinksItemFieldSchema       = big.NewInt(1 << 3)
	campaignContentLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type CampaignContentLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *CampaignContentLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (c *CampaignContentLinksItem) GetHref() *string {
	if c == nil {
		return nil
	}
	return c.Href
}

func (c *CampaignContentLinksItem) GetMethod() *CampaignContentLinksItemMethod {
	if c == nil {
		return nil
	}
	return c.Method
}

func (c *CampaignContentLinksItem) GetRel() *string {
	if c == nil {
		return nil
	}
	return c.Rel
}

func (c *CampaignContentLinksItem) GetSchema() *string {
	if c == nil {
		return nil
	}
	return c.Schema
}

func (c *CampaignContentLinksItem) GetTargetSchema() *string {
	if c == nil {
		return nil
	}
	return c.TargetSchema
}

func (c *CampaignContentLinksItem) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignContentLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignContentLinksItem) SetHref(href *string) {
	c.Href = href
	c.require(campaignContentLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignContentLinksItem) SetMethod(method *CampaignContentLinksItemMethod) {
	c.Method = method
	c.require(campaignContentLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignContentLinksItem) SetRel(rel *string) {
	c.Rel = rel
	c.require(campaignContentLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignContentLinksItem) SetSchema(schema *string) {
	c.Schema = schema
	c.require(campaignContentLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignContentLinksItem) SetTargetSchema(targetSchema *string) {
	c.TargetSchema = targetSchema
	c.require(campaignContentLinksItemFieldTargetSchema)
}

func (c *CampaignContentLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignContentLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignContentLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignContentLinksItem) MarshalJSON() ([]byte, error) {
	type embed CampaignContentLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignContentLinksItem) String() string {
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
type CampaignContentLinksItemMethod string

const (
	CampaignContentLinksItemMethodGet     CampaignContentLinksItemMethod = "GET"
	CampaignContentLinksItemMethodPost    CampaignContentLinksItemMethod = "POST"
	CampaignContentLinksItemMethodPut     CampaignContentLinksItemMethod = "PUT"
	CampaignContentLinksItemMethodPatch   CampaignContentLinksItemMethod = "PATCH"
	CampaignContentLinksItemMethodDelete  CampaignContentLinksItemMethod = "DELETE"
	CampaignContentLinksItemMethodOptions CampaignContentLinksItemMethod = "OPTIONS"
	CampaignContentLinksItemMethodHead    CampaignContentLinksItemMethod = "HEAD"
)

func NewCampaignContentLinksItemMethodFromString(s string) (CampaignContentLinksItemMethod, error) {
	switch s {
	case "GET":
		return CampaignContentLinksItemMethodGet, nil
	case "POST":
		return CampaignContentLinksItemMethodPost, nil
	case "PUT":
		return CampaignContentLinksItemMethodPut, nil
	case "PATCH":
		return CampaignContentLinksItemMethodPatch, nil
	case "DELETE":
		return CampaignContentLinksItemMethodDelete, nil
	case "OPTIONS":
		return CampaignContentLinksItemMethodOptions, nil
	case "HEAD":
		return CampaignContentLinksItemMethodHead, nil
	}
	var t CampaignContentLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (c CampaignContentLinksItemMethod) Ptr() *CampaignContentLinksItemMethod {
	return &c
}

var (
	campaignContentVariateContentsItemFieldContentLabel = big.NewInt(1 << 0)
	campaignContentVariateContentsItemFieldHTML         = big.NewInt(1 << 1)
	campaignContentVariateContentsItemFieldPlainText    = big.NewInt(1 << 2)
)

type CampaignContentVariateContentsItem struct {
	// Label used to identify the content option.
	ContentLabel *string `json:"content_label,omitempty" url:"content_label,omitempty"`
	// The raw HTML for the campaign.
	HTML *string `json:"html,omitempty" url:"html,omitempty"`
	// The plain-text portion of the campaign. If left unspecified, we'll generate this automatically.
	PlainText *string `json:"plain_text,omitempty" url:"plain_text,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignContentVariateContentsItem) GetContentLabel() *string {
	if c == nil {
		return nil
	}
	return c.ContentLabel
}

func (c *CampaignContentVariateContentsItem) GetHTML() *string {
	if c == nil {
		return nil
	}
	return c.HTML
}

func (c *CampaignContentVariateContentsItem) GetPlainText() *string {
	if c == nil {
		return nil
	}
	return c.PlainText
}

func (c *CampaignContentVariateContentsItem) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignContentVariateContentsItem) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetContentLabel sets the ContentLabel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignContentVariateContentsItem) SetContentLabel(contentLabel *string) {
	c.ContentLabel = contentLabel
	c.require(campaignContentVariateContentsItemFieldContentLabel)
}

// SetHTML sets the HTML field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignContentVariateContentsItem) SetHTML(html *string) {
	c.HTML = html
	c.require(campaignContentVariateContentsItemFieldHTML)
}

// SetPlainText sets the PlainText field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignContentVariateContentsItem) SetPlainText(plainText *string) {
	c.PlainText = plainText
	c.require(campaignContentVariateContentsItemFieldPlainText)
}

func (c *CampaignContentVariateContentsItem) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignContentVariateContentsItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignContentVariateContentsItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignContentVariateContentsItem) MarshalJSON() ([]byte, error) {
	type embed CampaignContentVariateContentsItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignContentVariateContentsItem) String() string {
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
	campaignFeedbackFieldLinks      = big.NewInt(1 << 0)
	campaignFeedbackFieldBlockID    = big.NewInt(1 << 1)
	campaignFeedbackFieldCampaignID = big.NewInt(1 << 2)
	campaignFeedbackFieldCreatedAt  = big.NewInt(1 << 3)
	campaignFeedbackFieldCreatedBy  = big.NewInt(1 << 4)
	campaignFeedbackFieldFeedbackID = big.NewInt(1 << 5)
	campaignFeedbackFieldIsComplete = big.NewInt(1 << 6)
	campaignFeedbackFieldMessage    = big.NewInt(1 << 7)
	campaignFeedbackFieldParentID   = big.NewInt(1 << 8)
	campaignFeedbackFieldSource     = big.NewInt(1 << 9)
	campaignFeedbackFieldUpdatedAt  = big.NewInt(1 << 10)
)

// A specific feedback message from a specific campaign.
type CampaignFeedback struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*CampaignFeedbackLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// The block id for the editable block that the feedback addresses.
	BlockID *int `json:"block_id,omitempty" url:"block_id,omitempty"`
	// The unique id for the campaign.
	CampaignID *string `json:"campaign_id,omitempty" url:"campaign_id,omitempty"`
	// The date and time the feedback item was created in ISO 8601 format.
	CreatedAt *time.Time `json:"created_at,omitempty" url:"created_at,omitempty"`
	// The login name of the user who created the feedback.
	CreatedBy *string `json:"created_by,omitempty" url:"created_by,omitempty"`
	// The individual id for the feedback item.
	FeedbackID *int `json:"feedback_id,omitempty" url:"feedback_id,omitempty"`
	// The status of feedback.
	IsComplete *bool `json:"is_complete,omitempty" url:"is_complete,omitempty"`
	// The content of the feedback.
	Message *string `json:"message,omitempty" url:"message,omitempty"`
	// If a reply, the id of the parent feedback item.
	ParentID *int `json:"parent_id,omitempty" url:"parent_id,omitempty"`
	// The source of the feedback.
	Source *CampaignFeedbackSource `json:"source,omitempty" url:"source,omitempty"`
	// The date and time the feedback was last updated in ISO 8601 format.
	UpdatedAt *time.Time `json:"updated_at,omitempty" url:"updated_at,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CampaignFeedback) GetLinks() []*CampaignFeedbackLinksItem {
	if c == nil {
		return nil
	}
	return c.Links
}

func (c *CampaignFeedback) GetBlockID() *int {
	if c == nil {
		return nil
	}
	return c.BlockID
}

func (c *CampaignFeedback) GetCampaignID() *string {
	if c == nil {
		return nil
	}
	return c.CampaignID
}

func (c *CampaignFeedback) GetCreatedAt() *time.Time {
	if c == nil {
		return nil
	}
	return c.CreatedAt
}

func (c *CampaignFeedback) GetCreatedBy() *string {
	if c == nil {
		return nil
	}
	return c.CreatedBy
}

func (c *CampaignFeedback) GetFeedbackID() *int {
	if c == nil {
		return nil
	}
	return c.FeedbackID
}

func (c *CampaignFeedback) GetIsComplete() *bool {
	if c == nil {
		return nil
	}
	return c.IsComplete
}

func (c *CampaignFeedback) GetMessage() *string {
	if c == nil {
		return nil
	}
	return c.Message
}

func (c *CampaignFeedback) GetParentID() *int {
	if c == nil {
		return nil
	}
	return c.ParentID
}

func (c *CampaignFeedback) GetSource() *CampaignFeedbackSource {
	if c == nil {
		return nil
	}
	return c.Source
}

func (c *CampaignFeedback) GetUpdatedAt() *time.Time {
	if c == nil {
		return nil
	}
	return c.UpdatedAt
}

func (c *CampaignFeedback) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignFeedback) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignFeedback) SetLinks(links []*CampaignFeedbackLinksItem) {
	c.Links = links
	c.require(campaignFeedbackFieldLinks)
}

// SetBlockID sets the BlockID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignFeedback) SetBlockID(blockID *int) {
	c.BlockID = blockID
	c.require(campaignFeedbackFieldBlockID)
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignFeedback) SetCampaignID(campaignID *string) {
	c.CampaignID = campaignID
	c.require(campaignFeedbackFieldCampaignID)
}

// SetCreatedAt sets the CreatedAt field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignFeedback) SetCreatedAt(createdAt *time.Time) {
	c.CreatedAt = createdAt
	c.require(campaignFeedbackFieldCreatedAt)
}

// SetCreatedBy sets the CreatedBy field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignFeedback) SetCreatedBy(createdBy *string) {
	c.CreatedBy = createdBy
	c.require(campaignFeedbackFieldCreatedBy)
}

// SetFeedbackID sets the FeedbackID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignFeedback) SetFeedbackID(feedbackID *int) {
	c.FeedbackID = feedbackID
	c.require(campaignFeedbackFieldFeedbackID)
}

// SetIsComplete sets the IsComplete field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignFeedback) SetIsComplete(isComplete *bool) {
	c.IsComplete = isComplete
	c.require(campaignFeedbackFieldIsComplete)
}

// SetMessage sets the Message field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignFeedback) SetMessage(message *string) {
	c.Message = message
	c.require(campaignFeedbackFieldMessage)
}

// SetParentID sets the ParentID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignFeedback) SetParentID(parentID *int) {
	c.ParentID = parentID
	c.require(campaignFeedbackFieldParentID)
}

// SetSource sets the Source field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignFeedback) SetSource(source *CampaignFeedbackSource) {
	c.Source = source
	c.require(campaignFeedbackFieldSource)
}

// SetUpdatedAt sets the UpdatedAt field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignFeedback) SetUpdatedAt(updatedAt *time.Time) {
	c.UpdatedAt = updatedAt
	c.require(campaignFeedbackFieldUpdatedAt)
}

func (c *CampaignFeedback) UnmarshalJSON(data []byte) error {
	type embed CampaignFeedback
	var unmarshaler = struct {
		embed
		CreatedAt *internal.DateTime `json:"created_at,omitempty"`
		UpdatedAt *internal.DateTime `json:"updated_at,omitempty"`
	}{
		embed: embed(*c),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*c = CampaignFeedback(unmarshaler.embed)
	c.CreatedAt = unmarshaler.CreatedAt.TimePtr()
	c.UpdatedAt = unmarshaler.UpdatedAt.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignFeedback) MarshalJSON() ([]byte, error) {
	type embed CampaignFeedback
	var marshaler = struct {
		embed
		CreatedAt *internal.DateTime `json:"created_at,omitempty"`
		UpdatedAt *internal.DateTime `json:"updated_at,omitempty"`
	}{
		embed:     embed(*c),
		CreatedAt: internal.NewOptionalDateTime(c.CreatedAt),
		UpdatedAt: internal.NewOptionalDateTime(c.UpdatedAt),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignFeedback) String() string {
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
	campaignFeedbackLinksItemFieldHref         = big.NewInt(1 << 0)
	campaignFeedbackLinksItemFieldMethod       = big.NewInt(1 << 1)
	campaignFeedbackLinksItemFieldRel          = big.NewInt(1 << 2)
	campaignFeedbackLinksItemFieldSchema       = big.NewInt(1 << 3)
	campaignFeedbackLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type CampaignFeedbackLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *CampaignFeedbackLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (c *CampaignFeedbackLinksItem) GetHref() *string {
	if c == nil {
		return nil
	}
	return c.Href
}

func (c *CampaignFeedbackLinksItem) GetMethod() *CampaignFeedbackLinksItemMethod {
	if c == nil {
		return nil
	}
	return c.Method
}

func (c *CampaignFeedbackLinksItem) GetRel() *string {
	if c == nil {
		return nil
	}
	return c.Rel
}

func (c *CampaignFeedbackLinksItem) GetSchema() *string {
	if c == nil {
		return nil
	}
	return c.Schema
}

func (c *CampaignFeedbackLinksItem) GetTargetSchema() *string {
	if c == nil {
		return nil
	}
	return c.TargetSchema
}

func (c *CampaignFeedbackLinksItem) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CampaignFeedbackLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignFeedbackLinksItem) SetHref(href *string) {
	c.Href = href
	c.require(campaignFeedbackLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignFeedbackLinksItem) SetMethod(method *CampaignFeedbackLinksItemMethod) {
	c.Method = method
	c.require(campaignFeedbackLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignFeedbackLinksItem) SetRel(rel *string) {
	c.Rel = rel
	c.require(campaignFeedbackLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignFeedbackLinksItem) SetSchema(schema *string) {
	c.Schema = schema
	c.require(campaignFeedbackLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CampaignFeedbackLinksItem) SetTargetSchema(targetSchema *string) {
	c.TargetSchema = targetSchema
	c.require(campaignFeedbackLinksItemFieldTargetSchema)
}

func (c *CampaignFeedbackLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler CampaignFeedbackLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CampaignFeedbackLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CampaignFeedbackLinksItem) MarshalJSON() ([]byte, error) {
	type embed CampaignFeedbackLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CampaignFeedbackLinksItem) String() string {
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
type CampaignFeedbackLinksItemMethod string

const (
	CampaignFeedbackLinksItemMethodGet     CampaignFeedbackLinksItemMethod = "GET"
	CampaignFeedbackLinksItemMethodPost    CampaignFeedbackLinksItemMethod = "POST"
	CampaignFeedbackLinksItemMethodPut     CampaignFeedbackLinksItemMethod = "PUT"
	CampaignFeedbackLinksItemMethodPatch   CampaignFeedbackLinksItemMethod = "PATCH"
	CampaignFeedbackLinksItemMethodDelete  CampaignFeedbackLinksItemMethod = "DELETE"
	CampaignFeedbackLinksItemMethodOptions CampaignFeedbackLinksItemMethod = "OPTIONS"
	CampaignFeedbackLinksItemMethodHead    CampaignFeedbackLinksItemMethod = "HEAD"
)

func NewCampaignFeedbackLinksItemMethodFromString(s string) (CampaignFeedbackLinksItemMethod, error) {
	switch s {
	case "GET":
		return CampaignFeedbackLinksItemMethodGet, nil
	case "POST":
		return CampaignFeedbackLinksItemMethodPost, nil
	case "PUT":
		return CampaignFeedbackLinksItemMethodPut, nil
	case "PATCH":
		return CampaignFeedbackLinksItemMethodPatch, nil
	case "DELETE":
		return CampaignFeedbackLinksItemMethodDelete, nil
	case "OPTIONS":
		return CampaignFeedbackLinksItemMethodOptions, nil
	case "HEAD":
		return CampaignFeedbackLinksItemMethodHead, nil
	}
	var t CampaignFeedbackLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (c CampaignFeedbackLinksItemMethod) Ptr() *CampaignFeedbackLinksItemMethod {
	return &c
}

// The source of the feedback.
type CampaignFeedbackSource string

const (
	CampaignFeedbackSourceAPI     CampaignFeedbackSource = "api"
	CampaignFeedbackSourceEmail   CampaignFeedbackSource = "email"
	CampaignFeedbackSourceSms     CampaignFeedbackSource = "sms"
	CampaignFeedbackSourceWeb     CampaignFeedbackSource = "web"
	CampaignFeedbackSourceIos     CampaignFeedbackSource = "ios"
	CampaignFeedbackSourceAndroid CampaignFeedbackSource = "android"
)

func NewCampaignFeedbackSourceFromString(s string) (CampaignFeedbackSource, error) {
	switch s {
	case "api":
		return CampaignFeedbackSourceAPI, nil
	case "email":
		return CampaignFeedbackSourceEmail, nil
	case "sms":
		return CampaignFeedbackSourceSms, nil
	case "web":
		return CampaignFeedbackSourceWeb, nil
	case "ios":
		return CampaignFeedbackSourceIos, nil
	case "android":
		return CampaignFeedbackSourceAndroid, nil
	}
	var t CampaignFeedbackSource
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (c CampaignFeedbackSource) Ptr() *CampaignFeedbackSource {
	return &c
}

// Which campaign resend shortcut to use. Default is `to_non_openers`.
type CreateActionCreateResendCampaignsRequestShortcutType string

const (
	CreateActionCreateResendCampaignsRequestShortcutTypeToNonOpeners     CreateActionCreateResendCampaignsRequestShortcutType = "to_non_openers"
	CreateActionCreateResendCampaignsRequestShortcutTypeToNewSubscribers CreateActionCreateResendCampaignsRequestShortcutType = "to_new_subscribers"
	CreateActionCreateResendCampaignsRequestShortcutTypeToNonClickers    CreateActionCreateResendCampaignsRequestShortcutType = "to_non_clickers"
	CreateActionCreateResendCampaignsRequestShortcutTypeToNonPurchasers  CreateActionCreateResendCampaignsRequestShortcutType = "to_non_purchasers"
)

func NewCreateActionCreateResendCampaignsRequestShortcutTypeFromString(s string) (CreateActionCreateResendCampaignsRequestShortcutType, error) {
	switch s {
	case "to_non_openers":
		return CreateActionCreateResendCampaignsRequestShortcutTypeToNonOpeners, nil
	case "to_new_subscribers":
		return CreateActionCreateResendCampaignsRequestShortcutTypeToNewSubscribers, nil
	case "to_non_clickers":
		return CreateActionCreateResendCampaignsRequestShortcutTypeToNonClickers, nil
	case "to_non_purchasers":
		return CreateActionCreateResendCampaignsRequestShortcutTypeToNonPurchasers, nil
	}
	var t CreateActionCreateResendCampaignsRequestShortcutType
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (c CreateActionCreateResendCampaignsRequestShortcutType) Ptr() *CreateActionCreateResendCampaignsRequestShortcutType {
	return &c
}

var (
	createActionScheduleCampaignsRequestBatchDeliveryFieldBatchCount = big.NewInt(1 << 0)
	createActionScheduleCampaignsRequestBatchDeliveryFieldBatchDelay = big.NewInt(1 << 1)
)

// Choose whether the campaign should use [Batch Delivery](https://mailchimp.com/help/schedule-batch-delivery/). Cannot be set to `true` for campaigns using [Timewarp](https://mailchimp.com/help/use-timewarp/).
type CreateActionScheduleCampaignsRequestBatchDelivery struct {
	// The number of batches for the campaign send.
	BatchCount int `json:"batch_count" url:"batch_count"`
	// The delay, in minutes, between batches.
	BatchDelay int `json:"batch_delay" url:"batch_delay"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CreateActionScheduleCampaignsRequestBatchDelivery) GetBatchCount() int {
	if c == nil {
		return 0
	}
	return c.BatchCount
}

func (c *CreateActionScheduleCampaignsRequestBatchDelivery) GetBatchDelay() int {
	if c == nil {
		return 0
	}
	return c.BatchDelay
}

func (c *CreateActionScheduleCampaignsRequestBatchDelivery) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CreateActionScheduleCampaignsRequestBatchDelivery) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetBatchCount sets the BatchCount field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateActionScheduleCampaignsRequestBatchDelivery) SetBatchCount(batchCount int) {
	c.BatchCount = batchCount
	c.require(createActionScheduleCampaignsRequestBatchDeliveryFieldBatchCount)
}

// SetBatchDelay sets the BatchDelay field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateActionScheduleCampaignsRequestBatchDelivery) SetBatchDelay(batchDelay int) {
	c.BatchDelay = batchDelay
	c.require(createActionScheduleCampaignsRequestBatchDeliveryFieldBatchDelay)
}

func (c *CreateActionScheduleCampaignsRequestBatchDelivery) UnmarshalJSON(data []byte) error {
	type unmarshaler CreateActionScheduleCampaignsRequestBatchDelivery
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CreateActionScheduleCampaignsRequestBatchDelivery(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CreateActionScheduleCampaignsRequestBatchDelivery) MarshalJSON() ([]byte, error) {
	type embed CreateActionScheduleCampaignsRequestBatchDelivery
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CreateActionScheduleCampaignsRequestBatchDelivery) String() string {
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

// Choose the type of test email to send.
type CreateActionTestCampaignsRequestSendType string

const (
	CreateActionTestCampaignsRequestSendTypeHTML      CreateActionTestCampaignsRequestSendType = "html"
	CreateActionTestCampaignsRequestSendTypePlaintext CreateActionTestCampaignsRequestSendType = "plaintext"
)

func NewCreateActionTestCampaignsRequestSendTypeFromString(s string) (CreateActionTestCampaignsRequestSendType, error) {
	switch s {
	case "html":
		return CreateActionTestCampaignsRequestSendTypeHTML, nil
	case "plaintext":
		return CreateActionTestCampaignsRequestSendTypePlaintext, nil
	}
	var t CreateActionTestCampaignsRequestSendType
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (c CreateActionTestCampaignsRequestSendType) Ptr() *CreateActionTestCampaignsRequestSendType {
	return &c
}

// How the campaign's content is put together. The old drag and drop editor uses 'template' while the new editor uses 'multichannel'. Defaults to template.
type CreateCampaignsRequestContentType string

const (
	CreateCampaignsRequestContentTypeTemplate     CreateCampaignsRequestContentType = "template"
	CreateCampaignsRequestContentTypeMultichannel CreateCampaignsRequestContentType = "multichannel"
)

func NewCreateCampaignsRequestContentTypeFromString(s string) (CreateCampaignsRequestContentType, error) {
	switch s {
	case "template":
		return CreateCampaignsRequestContentTypeTemplate, nil
	case "multichannel":
		return CreateCampaignsRequestContentTypeMultichannel, nil
	}
	var t CreateCampaignsRequestContentType
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (c CreateCampaignsRequestContentType) Ptr() *CreateCampaignsRequestContentType {
	return &c
}

var (
	createCampaignsRequestRecipientsFieldListID      = big.NewInt(1 << 0)
	createCampaignsRequestRecipientsFieldSegmentOpts = big.NewInt(1 << 1)
	createCampaignsRequestRecipientsFieldSegments    = big.NewInt(1 << 2)
)

// List settings for the campaign.
type CreateCampaignsRequestRecipients struct {
	// The unique list id.
	ListID string `json:"list_id" url:"list_id"`
	// An object representing all segmentation options. This object should contain a `saved_segment_id` to use an existing segment, or you can create a new segment by including both `match` and `conditions` options.
	SegmentOpts *CreateCampaignsRequestRecipientsSegmentOpts `json:"segment_opts,omitempty" url:"segment_opts,omitempty"`
	// The target and excluded segments for the new campaign. If `segment_opts` is sent too, as when another campaign's GET recipients are copied, it must describe the target these segments give the campaign, or the request returns an error. Up to 10 segments in each list.
	Segments *CreateCampaignsRequestRecipientsSegments `json:"segments,omitempty" url:"segments,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CreateCampaignsRequestRecipients) GetListID() string {
	if c == nil {
		return ""
	}
	return c.ListID
}

func (c *CreateCampaignsRequestRecipients) GetSegmentOpts() *CreateCampaignsRequestRecipientsSegmentOpts {
	if c == nil {
		return nil
	}
	return c.SegmentOpts
}

func (c *CreateCampaignsRequestRecipients) GetSegments() *CreateCampaignsRequestRecipientsSegments {
	if c == nil {
		return nil
	}
	return c.Segments
}

func (c *CreateCampaignsRequestRecipients) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CreateCampaignsRequestRecipients) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetListID sets the ListID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequestRecipients) SetListID(listID string) {
	c.ListID = listID
	c.require(createCampaignsRequestRecipientsFieldListID)
}

// SetSegmentOpts sets the SegmentOpts field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequestRecipients) SetSegmentOpts(segmentOpts *CreateCampaignsRequestRecipientsSegmentOpts) {
	c.SegmentOpts = segmentOpts
	c.require(createCampaignsRequestRecipientsFieldSegmentOpts)
}

// SetSegments sets the Segments field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequestRecipients) SetSegments(segments *CreateCampaignsRequestRecipientsSegments) {
	c.Segments = segments
	c.require(createCampaignsRequestRecipientsFieldSegments)
}

func (c *CreateCampaignsRequestRecipients) UnmarshalJSON(data []byte) error {
	type unmarshaler CreateCampaignsRequestRecipients
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CreateCampaignsRequestRecipients(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CreateCampaignsRequestRecipients) MarshalJSON() ([]byte, error) {
	type embed CreateCampaignsRequestRecipients
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CreateCampaignsRequestRecipients) String() string {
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
	createCampaignsRequestRecipientsSegmentOptsFieldConditions     = big.NewInt(1 << 0)
	createCampaignsRequestRecipientsSegmentOptsFieldMatch          = big.NewInt(1 << 1)
	createCampaignsRequestRecipientsSegmentOptsFieldSavedSegmentID = big.NewInt(1 << 2)
)

// An object representing all segmentation options. This object should contain a `saved_segment_id` to use an existing segment, or you can create a new segment by including both `match` and `conditions` options.
type CreateCampaignsRequestRecipientsSegmentOpts struct {
	Conditions *SegmentType `json:"conditions,omitempty" url:"conditions,omitempty"`
	// Segment match type.
	Match *CreateCampaignsRequestRecipientsSegmentOptsMatch `json:"match,omitempty" url:"match,omitempty"`
	// The id for an existing saved segment.
	SavedSegmentID *int `json:"saved_segment_id,omitempty" url:"saved_segment_id,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CreateCampaignsRequestRecipientsSegmentOpts) GetConditions() *SegmentType {
	if c == nil {
		return nil
	}
	return c.Conditions
}

func (c *CreateCampaignsRequestRecipientsSegmentOpts) GetMatch() *CreateCampaignsRequestRecipientsSegmentOptsMatch {
	if c == nil {
		return nil
	}
	return c.Match
}

func (c *CreateCampaignsRequestRecipientsSegmentOpts) GetSavedSegmentID() *int {
	if c == nil {
		return nil
	}
	return c.SavedSegmentID
}

func (c *CreateCampaignsRequestRecipientsSegmentOpts) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CreateCampaignsRequestRecipientsSegmentOpts) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetConditions sets the Conditions field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequestRecipientsSegmentOpts) SetConditions(conditions *SegmentType) {
	c.Conditions = conditions
	c.require(createCampaignsRequestRecipientsSegmentOptsFieldConditions)
}

// SetMatch sets the Match field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequestRecipientsSegmentOpts) SetMatch(match *CreateCampaignsRequestRecipientsSegmentOptsMatch) {
	c.Match = match
	c.require(createCampaignsRequestRecipientsSegmentOptsFieldMatch)
}

// SetSavedSegmentID sets the SavedSegmentID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequestRecipientsSegmentOpts) SetSavedSegmentID(savedSegmentID *int) {
	c.SavedSegmentID = savedSegmentID
	c.require(createCampaignsRequestRecipientsSegmentOptsFieldSavedSegmentID)
}

func (c *CreateCampaignsRequestRecipientsSegmentOpts) UnmarshalJSON(data []byte) error {
	type unmarshaler CreateCampaignsRequestRecipientsSegmentOpts
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CreateCampaignsRequestRecipientsSegmentOpts(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CreateCampaignsRequestRecipientsSegmentOpts) MarshalJSON() ([]byte, error) {
	type embed CreateCampaignsRequestRecipientsSegmentOpts
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CreateCampaignsRequestRecipientsSegmentOpts) String() string {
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
type CreateCampaignsRequestRecipientsSegmentOptsMatch string

const (
	CreateCampaignsRequestRecipientsSegmentOptsMatchAny CreateCampaignsRequestRecipientsSegmentOptsMatch = "any"
	CreateCampaignsRequestRecipientsSegmentOptsMatchAll CreateCampaignsRequestRecipientsSegmentOptsMatch = "all"
)

func NewCreateCampaignsRequestRecipientsSegmentOptsMatchFromString(s string) (CreateCampaignsRequestRecipientsSegmentOptsMatch, error) {
	switch s {
	case "any":
		return CreateCampaignsRequestRecipientsSegmentOptsMatchAny, nil
	case "all":
		return CreateCampaignsRequestRecipientsSegmentOptsMatchAll, nil
	}
	var t CreateCampaignsRequestRecipientsSegmentOptsMatch
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (c CreateCampaignsRequestRecipientsSegmentOptsMatch) Ptr() *CreateCampaignsRequestRecipientsSegmentOptsMatch {
	return &c
}

var (
	createCampaignsRequestRecipientsSegmentsFieldExcluded = big.NewInt(1 << 0)
	createCampaignsRequestRecipientsSegmentsFieldTargets  = big.NewInt(1 << 1)
)

// The target and excluded segments for the new campaign. If `segment_opts` is sent too, as when another campaign's GET recipients are copied, it must describe the target these segments give the campaign, or the request returns an error. Up to 10 segments in each list.
type CreateCampaignsRequestRecipientsSegments struct {
	// Segments whose contacts are excluded. At most 10.
	Excluded []any `json:"excluded,omitempty" url:"excluded,omitempty"`
	// Segments to send to. At most 10.
	Targets []any `json:"targets,omitempty" url:"targets,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CreateCampaignsRequestRecipientsSegments) GetExcluded() []any {
	if c == nil {
		return nil
	}
	return c.Excluded
}

func (c *CreateCampaignsRequestRecipientsSegments) GetTargets() []any {
	if c == nil {
		return nil
	}
	return c.Targets
}

func (c *CreateCampaignsRequestRecipientsSegments) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CreateCampaignsRequestRecipientsSegments) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetExcluded sets the Excluded field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequestRecipientsSegments) SetExcluded(excluded []any) {
	c.Excluded = excluded
	c.require(createCampaignsRequestRecipientsSegmentsFieldExcluded)
}

// SetTargets sets the Targets field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequestRecipientsSegments) SetTargets(targets []any) {
	c.Targets = targets
	c.require(createCampaignsRequestRecipientsSegmentsFieldTargets)
}

func (c *CreateCampaignsRequestRecipientsSegments) UnmarshalJSON(data []byte) error {
	type unmarshaler CreateCampaignsRequestRecipientsSegments
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CreateCampaignsRequestRecipientsSegments(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CreateCampaignsRequestRecipientsSegments) MarshalJSON() ([]byte, error) {
	type embed CreateCampaignsRequestRecipientsSegments
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CreateCampaignsRequestRecipientsSegments) String() string {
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
	createCampaignsRequestRssOptsFieldConstrainRssImg = big.NewInt(1 << 0)
	createCampaignsRequestRssOptsFieldFeedURL         = big.NewInt(1 << 1)
	createCampaignsRequestRssOptsFieldFrequency       = big.NewInt(1 << 2)
	createCampaignsRequestRssOptsFieldSchedule        = big.NewInt(1 << 3)
)

// [RSS](https://mailchimp.com/help/share-your-blog-posts-with-mailchimp/) options, specific to an RSS campaign.
type CreateCampaignsRequestRssOpts struct {
	// Whether to add CSS to images in the RSS feed to constrain their width in campaigns.
	ConstrainRssImg *bool `json:"constrain_rss_img,omitempty" url:"constrain_rss_img,omitempty"`
	// The URL for the RSS feed.
	FeedURL string `json:"feed_url" url:"feed_url"`
	// The frequency of the RSS Campaign.
	Frequency CreateCampaignsRequestRssOptsFrequency `json:"frequency" url:"frequency"`
	// The schedule for sending the RSS Campaign.
	Schedule *CreateCampaignsRequestRssOptsSchedule `json:"schedule,omitempty" url:"schedule,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CreateCampaignsRequestRssOpts) GetConstrainRssImg() *bool {
	if c == nil {
		return nil
	}
	return c.ConstrainRssImg
}

func (c *CreateCampaignsRequestRssOpts) GetFeedURL() string {
	if c == nil {
		return ""
	}
	return c.FeedURL
}

func (c *CreateCampaignsRequestRssOpts) GetFrequency() CreateCampaignsRequestRssOptsFrequency {
	if c == nil {
		return ""
	}
	return c.Frequency
}

func (c *CreateCampaignsRequestRssOpts) GetSchedule() *CreateCampaignsRequestRssOptsSchedule {
	if c == nil {
		return nil
	}
	return c.Schedule
}

func (c *CreateCampaignsRequestRssOpts) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CreateCampaignsRequestRssOpts) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetConstrainRssImg sets the ConstrainRssImg field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequestRssOpts) SetConstrainRssImg(constrainRssImg *bool) {
	c.ConstrainRssImg = constrainRssImg
	c.require(createCampaignsRequestRssOptsFieldConstrainRssImg)
}

// SetFeedURL sets the FeedURL field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequestRssOpts) SetFeedURL(feedURL string) {
	c.FeedURL = feedURL
	c.require(createCampaignsRequestRssOptsFieldFeedURL)
}

// SetFrequency sets the Frequency field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequestRssOpts) SetFrequency(frequency CreateCampaignsRequestRssOptsFrequency) {
	c.Frequency = frequency
	c.require(createCampaignsRequestRssOptsFieldFrequency)
}

// SetSchedule sets the Schedule field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequestRssOpts) SetSchedule(schedule *CreateCampaignsRequestRssOptsSchedule) {
	c.Schedule = schedule
	c.require(createCampaignsRequestRssOptsFieldSchedule)
}

func (c *CreateCampaignsRequestRssOpts) UnmarshalJSON(data []byte) error {
	type unmarshaler CreateCampaignsRequestRssOpts
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CreateCampaignsRequestRssOpts(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CreateCampaignsRequestRssOpts) MarshalJSON() ([]byte, error) {
	type embed CreateCampaignsRequestRssOpts
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CreateCampaignsRequestRssOpts) String() string {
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
type CreateCampaignsRequestRssOptsFrequency string

const (
	CreateCampaignsRequestRssOptsFrequencyDaily   CreateCampaignsRequestRssOptsFrequency = "daily"
	CreateCampaignsRequestRssOptsFrequencyWeekly  CreateCampaignsRequestRssOptsFrequency = "weekly"
	CreateCampaignsRequestRssOptsFrequencyMonthly CreateCampaignsRequestRssOptsFrequency = "monthly"
)

func NewCreateCampaignsRequestRssOptsFrequencyFromString(s string) (CreateCampaignsRequestRssOptsFrequency, error) {
	switch s {
	case "daily":
		return CreateCampaignsRequestRssOptsFrequencyDaily, nil
	case "weekly":
		return CreateCampaignsRequestRssOptsFrequencyWeekly, nil
	case "monthly":
		return CreateCampaignsRequestRssOptsFrequencyMonthly, nil
	}
	var t CreateCampaignsRequestRssOptsFrequency
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (c CreateCampaignsRequestRssOptsFrequency) Ptr() *CreateCampaignsRequestRssOptsFrequency {
	return &c
}

var (
	createCampaignsRequestRssOptsScheduleFieldDailySend       = big.NewInt(1 << 0)
	createCampaignsRequestRssOptsScheduleFieldHour            = big.NewInt(1 << 1)
	createCampaignsRequestRssOptsScheduleFieldMonthlySendDate = big.NewInt(1 << 2)
	createCampaignsRequestRssOptsScheduleFieldWeeklySendDay   = big.NewInt(1 << 3)
)

// The schedule for sending the RSS Campaign.
type CreateCampaignsRequestRssOptsSchedule struct {
	// The days of the week to send a daily RSS Campaign.
	DailySend *CreateCampaignsRequestRssOptsScheduleDailySend `json:"daily_send,omitempty" url:"daily_send,omitempty"`
	// The hour to send the campaign in local time. Acceptable hours are 0-23. For example, '4' would be 4am in [your account's default time zone](https://mailchimp.com/help/set-account-details/).
	Hour *int `json:"hour,omitempty" url:"hour,omitempty"`
	// The day of the month to send a monthly RSS Campaign. Acceptable days are 0-31, where '0' is always the last day of a month. Months with fewer than the selected number of days will not have an RSS campaign sent out that day. For example, RSS Campaigns set to send on the 30th will not go out in February.
	MonthlySendDate *float64 `json:"monthly_send_date,omitempty" url:"monthly_send_date,omitempty"`
	// The day of the week to send a weekly RSS Campaign.
	WeeklySendDay *CreateCampaignsRequestRssOptsScheduleWeeklySendDay `json:"weekly_send_day,omitempty" url:"weekly_send_day,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CreateCampaignsRequestRssOptsSchedule) GetDailySend() *CreateCampaignsRequestRssOptsScheduleDailySend {
	if c == nil {
		return nil
	}
	return c.DailySend
}

func (c *CreateCampaignsRequestRssOptsSchedule) GetHour() *int {
	if c == nil {
		return nil
	}
	return c.Hour
}

func (c *CreateCampaignsRequestRssOptsSchedule) GetMonthlySendDate() *float64 {
	if c == nil {
		return nil
	}
	return c.MonthlySendDate
}

func (c *CreateCampaignsRequestRssOptsSchedule) GetWeeklySendDay() *CreateCampaignsRequestRssOptsScheduleWeeklySendDay {
	if c == nil {
		return nil
	}
	return c.WeeklySendDay
}

func (c *CreateCampaignsRequestRssOptsSchedule) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CreateCampaignsRequestRssOptsSchedule) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetDailySend sets the DailySend field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequestRssOptsSchedule) SetDailySend(dailySend *CreateCampaignsRequestRssOptsScheduleDailySend) {
	c.DailySend = dailySend
	c.require(createCampaignsRequestRssOptsScheduleFieldDailySend)
}

// SetHour sets the Hour field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequestRssOptsSchedule) SetHour(hour *int) {
	c.Hour = hour
	c.require(createCampaignsRequestRssOptsScheduleFieldHour)
}

// SetMonthlySendDate sets the MonthlySendDate field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequestRssOptsSchedule) SetMonthlySendDate(monthlySendDate *float64) {
	c.MonthlySendDate = monthlySendDate
	c.require(createCampaignsRequestRssOptsScheduleFieldMonthlySendDate)
}

// SetWeeklySendDay sets the WeeklySendDay field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequestRssOptsSchedule) SetWeeklySendDay(weeklySendDay *CreateCampaignsRequestRssOptsScheduleWeeklySendDay) {
	c.WeeklySendDay = weeklySendDay
	c.require(createCampaignsRequestRssOptsScheduleFieldWeeklySendDay)
}

func (c *CreateCampaignsRequestRssOptsSchedule) UnmarshalJSON(data []byte) error {
	type unmarshaler CreateCampaignsRequestRssOptsSchedule
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CreateCampaignsRequestRssOptsSchedule(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CreateCampaignsRequestRssOptsSchedule) MarshalJSON() ([]byte, error) {
	type embed CreateCampaignsRequestRssOptsSchedule
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CreateCampaignsRequestRssOptsSchedule) String() string {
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
	createCampaignsRequestRssOptsScheduleDailySendFieldFriday    = big.NewInt(1 << 0)
	createCampaignsRequestRssOptsScheduleDailySendFieldMonday    = big.NewInt(1 << 1)
	createCampaignsRequestRssOptsScheduleDailySendFieldSaturday  = big.NewInt(1 << 2)
	createCampaignsRequestRssOptsScheduleDailySendFieldSunday    = big.NewInt(1 << 3)
	createCampaignsRequestRssOptsScheduleDailySendFieldThursday  = big.NewInt(1 << 4)
	createCampaignsRequestRssOptsScheduleDailySendFieldTuesday   = big.NewInt(1 << 5)
	createCampaignsRequestRssOptsScheduleDailySendFieldWednesday = big.NewInt(1 << 6)
)

// The days of the week to send a daily RSS Campaign.
type CreateCampaignsRequestRssOptsScheduleDailySend struct {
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

func (c *CreateCampaignsRequestRssOptsScheduleDailySend) GetFriday() *bool {
	if c == nil {
		return nil
	}
	return c.Friday
}

func (c *CreateCampaignsRequestRssOptsScheduleDailySend) GetMonday() *bool {
	if c == nil {
		return nil
	}
	return c.Monday
}

func (c *CreateCampaignsRequestRssOptsScheduleDailySend) GetSaturday() *bool {
	if c == nil {
		return nil
	}
	return c.Saturday
}

func (c *CreateCampaignsRequestRssOptsScheduleDailySend) GetSunday() *bool {
	if c == nil {
		return nil
	}
	return c.Sunday
}

func (c *CreateCampaignsRequestRssOptsScheduleDailySend) GetThursday() *bool {
	if c == nil {
		return nil
	}
	return c.Thursday
}

func (c *CreateCampaignsRequestRssOptsScheduleDailySend) GetTuesday() *bool {
	if c == nil {
		return nil
	}
	return c.Tuesday
}

func (c *CreateCampaignsRequestRssOptsScheduleDailySend) GetWednesday() *bool {
	if c == nil {
		return nil
	}
	return c.Wednesday
}

func (c *CreateCampaignsRequestRssOptsScheduleDailySend) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CreateCampaignsRequestRssOptsScheduleDailySend) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetFriday sets the Friday field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequestRssOptsScheduleDailySend) SetFriday(friday *bool) {
	c.Friday = friday
	c.require(createCampaignsRequestRssOptsScheduleDailySendFieldFriday)
}

// SetMonday sets the Monday field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequestRssOptsScheduleDailySend) SetMonday(monday *bool) {
	c.Monday = monday
	c.require(createCampaignsRequestRssOptsScheduleDailySendFieldMonday)
}

// SetSaturday sets the Saturday field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequestRssOptsScheduleDailySend) SetSaturday(saturday *bool) {
	c.Saturday = saturday
	c.require(createCampaignsRequestRssOptsScheduleDailySendFieldSaturday)
}

// SetSunday sets the Sunday field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequestRssOptsScheduleDailySend) SetSunday(sunday *bool) {
	c.Sunday = sunday
	c.require(createCampaignsRequestRssOptsScheduleDailySendFieldSunday)
}

// SetThursday sets the Thursday field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequestRssOptsScheduleDailySend) SetThursday(thursday *bool) {
	c.Thursday = thursday
	c.require(createCampaignsRequestRssOptsScheduleDailySendFieldThursday)
}

// SetTuesday sets the Tuesday field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequestRssOptsScheduleDailySend) SetTuesday(tuesday *bool) {
	c.Tuesday = tuesday
	c.require(createCampaignsRequestRssOptsScheduleDailySendFieldTuesday)
}

// SetWednesday sets the Wednesday field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequestRssOptsScheduleDailySend) SetWednesday(wednesday *bool) {
	c.Wednesday = wednesday
	c.require(createCampaignsRequestRssOptsScheduleDailySendFieldWednesday)
}

func (c *CreateCampaignsRequestRssOptsScheduleDailySend) UnmarshalJSON(data []byte) error {
	type unmarshaler CreateCampaignsRequestRssOptsScheduleDailySend
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CreateCampaignsRequestRssOptsScheduleDailySend(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CreateCampaignsRequestRssOptsScheduleDailySend) MarshalJSON() ([]byte, error) {
	type embed CreateCampaignsRequestRssOptsScheduleDailySend
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CreateCampaignsRequestRssOptsScheduleDailySend) String() string {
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
type CreateCampaignsRequestRssOptsScheduleWeeklySendDay string

const (
	CreateCampaignsRequestRssOptsScheduleWeeklySendDaySunday    CreateCampaignsRequestRssOptsScheduleWeeklySendDay = "sunday"
	CreateCampaignsRequestRssOptsScheduleWeeklySendDayMonday    CreateCampaignsRequestRssOptsScheduleWeeklySendDay = "monday"
	CreateCampaignsRequestRssOptsScheduleWeeklySendDayTuesday   CreateCampaignsRequestRssOptsScheduleWeeklySendDay = "tuesday"
	CreateCampaignsRequestRssOptsScheduleWeeklySendDayWednesday CreateCampaignsRequestRssOptsScheduleWeeklySendDay = "wednesday"
	CreateCampaignsRequestRssOptsScheduleWeeklySendDayThursday  CreateCampaignsRequestRssOptsScheduleWeeklySendDay = "thursday"
	CreateCampaignsRequestRssOptsScheduleWeeklySendDayFriday    CreateCampaignsRequestRssOptsScheduleWeeklySendDay = "friday"
	CreateCampaignsRequestRssOptsScheduleWeeklySendDaySaturday  CreateCampaignsRequestRssOptsScheduleWeeklySendDay = "saturday"
)

func NewCreateCampaignsRequestRssOptsScheduleWeeklySendDayFromString(s string) (CreateCampaignsRequestRssOptsScheduleWeeklySendDay, error) {
	switch s {
	case "sunday":
		return CreateCampaignsRequestRssOptsScheduleWeeklySendDaySunday, nil
	case "monday":
		return CreateCampaignsRequestRssOptsScheduleWeeklySendDayMonday, nil
	case "tuesday":
		return CreateCampaignsRequestRssOptsScheduleWeeklySendDayTuesday, nil
	case "wednesday":
		return CreateCampaignsRequestRssOptsScheduleWeeklySendDayWednesday, nil
	case "thursday":
		return CreateCampaignsRequestRssOptsScheduleWeeklySendDayThursday, nil
	case "friday":
		return CreateCampaignsRequestRssOptsScheduleWeeklySendDayFriday, nil
	case "saturday":
		return CreateCampaignsRequestRssOptsScheduleWeeklySendDaySaturday, nil
	}
	var t CreateCampaignsRequestRssOptsScheduleWeeklySendDay
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (c CreateCampaignsRequestRssOptsScheduleWeeklySendDay) Ptr() *CreateCampaignsRequestRssOptsScheduleWeeklySendDay {
	return &c
}

var (
	createCampaignsRequestSettingsFieldAuthenticate    = big.NewInt(1 << 0)
	createCampaignsRequestSettingsFieldAutoFbPost      = big.NewInt(1 << 1)
	createCampaignsRequestSettingsFieldAutoFooter      = big.NewInt(1 << 2)
	createCampaignsRequestSettingsFieldAutoTweet       = big.NewInt(1 << 3)
	createCampaignsRequestSettingsFieldFbComments      = big.NewInt(1 << 4)
	createCampaignsRequestSettingsFieldFolderID        = big.NewInt(1 << 5)
	createCampaignsRequestSettingsFieldFromName        = big.NewInt(1 << 6)
	createCampaignsRequestSettingsFieldInlineCSS       = big.NewInt(1 << 7)
	createCampaignsRequestSettingsFieldPreviewText     = big.NewInt(1 << 8)
	createCampaignsRequestSettingsFieldReplyTo         = big.NewInt(1 << 9)
	createCampaignsRequestSettingsFieldSubjectLine     = big.NewInt(1 << 10)
	createCampaignsRequestSettingsFieldTemplateID      = big.NewInt(1 << 11)
	createCampaignsRequestSettingsFieldTitle           = big.NewInt(1 << 12)
	createCampaignsRequestSettingsFieldToName          = big.NewInt(1 << 13)
	createCampaignsRequestSettingsFieldUseConversation = big.NewInt(1 << 14)
)

// The settings for your campaign, including subject, from name, reply-to address, and more.
type CreateCampaignsRequestSettings struct {
	// Whether Mailchimp [authenticated](https://mailchimp.com/help/about-email-authentication/) the campaign. Defaults to `true`.
	Authenticate *bool `json:"authenticate,omitempty" url:"authenticate,omitempty"`
	// An array of [Facebook](https://mailchimp.com/help/connect-or-disconnect-the-facebook-integration/) page ids to auto-post to.
	AutoFbPost []string `json:"auto_fb_post,omitempty" url:"auto_fb_post,omitempty"`
	// Automatically append Mailchimp's [default footer](https://mailchimp.com/help/about-campaign-footers/) to the campaign.
	AutoFooter *bool `json:"auto_footer,omitempty" url:"auto_footer,omitempty"`
	// Automatically tweet a link to the [campaign archive](https://mailchimp.com/help/about-email-campaign-archives-and-pages/) page when the campaign is sent.
	AutoTweet *bool `json:"auto_tweet,omitempty" url:"auto_tweet,omitempty"`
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
	// The reply-to email address for the campaign. Note: while this field is not required for campaign creation, it is required for sending.
	ReplyTo *string `json:"reply_to,omitempty" url:"reply_to,omitempty"`
	// The subject line for the campaign.
	SubjectLine *string `json:"subject_line,omitempty" url:"subject_line,omitempty"`
	// The id of the template to use.
	TemplateID *int `json:"template_id,omitempty" url:"template_id,omitempty"`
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

func (c *CreateCampaignsRequestSettings) GetAuthenticate() *bool {
	if c == nil {
		return nil
	}
	return c.Authenticate
}

func (c *CreateCampaignsRequestSettings) GetAutoFbPost() []string {
	if c == nil {
		return nil
	}
	return c.AutoFbPost
}

func (c *CreateCampaignsRequestSettings) GetAutoFooter() *bool {
	if c == nil {
		return nil
	}
	return c.AutoFooter
}

func (c *CreateCampaignsRequestSettings) GetAutoTweet() *bool {
	if c == nil {
		return nil
	}
	return c.AutoTweet
}

func (c *CreateCampaignsRequestSettings) GetFbComments() *bool {
	if c == nil {
		return nil
	}
	return c.FbComments
}

func (c *CreateCampaignsRequestSettings) GetFolderID() *string {
	if c == nil {
		return nil
	}
	return c.FolderID
}

func (c *CreateCampaignsRequestSettings) GetFromName() *string {
	if c == nil {
		return nil
	}
	return c.FromName
}

func (c *CreateCampaignsRequestSettings) GetInlineCSS() *bool {
	if c == nil {
		return nil
	}
	return c.InlineCSS
}

func (c *CreateCampaignsRequestSettings) GetPreviewText() *string {
	if c == nil {
		return nil
	}
	return c.PreviewText
}

func (c *CreateCampaignsRequestSettings) GetReplyTo() *string {
	if c == nil {
		return nil
	}
	return c.ReplyTo
}

func (c *CreateCampaignsRequestSettings) GetSubjectLine() *string {
	if c == nil {
		return nil
	}
	return c.SubjectLine
}

func (c *CreateCampaignsRequestSettings) GetTemplateID() *int {
	if c == nil {
		return nil
	}
	return c.TemplateID
}

func (c *CreateCampaignsRequestSettings) GetTitle() *string {
	if c == nil {
		return nil
	}
	return c.Title
}

func (c *CreateCampaignsRequestSettings) GetToName() *string {
	if c == nil {
		return nil
	}
	return c.ToName
}

func (c *CreateCampaignsRequestSettings) GetUseConversation() *bool {
	if c == nil {
		return nil
	}
	return c.UseConversation
}

func (c *CreateCampaignsRequestSettings) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CreateCampaignsRequestSettings) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetAuthenticate sets the Authenticate field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequestSettings) SetAuthenticate(authenticate *bool) {
	c.Authenticate = authenticate
	c.require(createCampaignsRequestSettingsFieldAuthenticate)
}

// SetAutoFbPost sets the AutoFbPost field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequestSettings) SetAutoFbPost(autoFbPost []string) {
	c.AutoFbPost = autoFbPost
	c.require(createCampaignsRequestSettingsFieldAutoFbPost)
}

// SetAutoFooter sets the AutoFooter field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequestSettings) SetAutoFooter(autoFooter *bool) {
	c.AutoFooter = autoFooter
	c.require(createCampaignsRequestSettingsFieldAutoFooter)
}

// SetAutoTweet sets the AutoTweet field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequestSettings) SetAutoTweet(autoTweet *bool) {
	c.AutoTweet = autoTweet
	c.require(createCampaignsRequestSettingsFieldAutoTweet)
}

// SetFbComments sets the FbComments field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequestSettings) SetFbComments(fbComments *bool) {
	c.FbComments = fbComments
	c.require(createCampaignsRequestSettingsFieldFbComments)
}

// SetFolderID sets the FolderID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequestSettings) SetFolderID(folderID *string) {
	c.FolderID = folderID
	c.require(createCampaignsRequestSettingsFieldFolderID)
}

// SetFromName sets the FromName field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequestSettings) SetFromName(fromName *string) {
	c.FromName = fromName
	c.require(createCampaignsRequestSettingsFieldFromName)
}

// SetInlineCSS sets the InlineCSS field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequestSettings) SetInlineCSS(inlineCSS *bool) {
	c.InlineCSS = inlineCSS
	c.require(createCampaignsRequestSettingsFieldInlineCSS)
}

// SetPreviewText sets the PreviewText field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequestSettings) SetPreviewText(previewText *string) {
	c.PreviewText = previewText
	c.require(createCampaignsRequestSettingsFieldPreviewText)
}

// SetReplyTo sets the ReplyTo field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequestSettings) SetReplyTo(replyTo *string) {
	c.ReplyTo = replyTo
	c.require(createCampaignsRequestSettingsFieldReplyTo)
}

// SetSubjectLine sets the SubjectLine field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequestSettings) SetSubjectLine(subjectLine *string) {
	c.SubjectLine = subjectLine
	c.require(createCampaignsRequestSettingsFieldSubjectLine)
}

// SetTemplateID sets the TemplateID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequestSettings) SetTemplateID(templateID *int) {
	c.TemplateID = templateID
	c.require(createCampaignsRequestSettingsFieldTemplateID)
}

// SetTitle sets the Title field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequestSettings) SetTitle(title *string) {
	c.Title = title
	c.require(createCampaignsRequestSettingsFieldTitle)
}

// SetToName sets the ToName field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequestSettings) SetToName(toName *string) {
	c.ToName = toName
	c.require(createCampaignsRequestSettingsFieldToName)
}

// SetUseConversation sets the UseConversation field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequestSettings) SetUseConversation(useConversation *bool) {
	c.UseConversation = useConversation
	c.require(createCampaignsRequestSettingsFieldUseConversation)
}

func (c *CreateCampaignsRequestSettings) UnmarshalJSON(data []byte) error {
	type unmarshaler CreateCampaignsRequestSettings
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CreateCampaignsRequestSettings(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CreateCampaignsRequestSettings) MarshalJSON() ([]byte, error) {
	type embed CreateCampaignsRequestSettings
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CreateCampaignsRequestSettings) String() string {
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
	createCampaignsRequestSocialCardFieldDescription = big.NewInt(1 << 0)
	createCampaignsRequestSocialCardFieldImageURL    = big.NewInt(1 << 1)
	createCampaignsRequestSocialCardFieldTitle       = big.NewInt(1 << 2)
)

// The preview for the campaign, rendered by social networks like Facebook and Twitter. [Learn more](https://mailchimp.com/help/enable-and-customize-social-cards/).
type CreateCampaignsRequestSocialCard struct {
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

func (c *CreateCampaignsRequestSocialCard) GetDescription() *string {
	if c == nil {
		return nil
	}
	return c.Description
}

func (c *CreateCampaignsRequestSocialCard) GetImageURL() *string {
	if c == nil {
		return nil
	}
	return c.ImageURL
}

func (c *CreateCampaignsRequestSocialCard) GetTitle() *string {
	if c == nil {
		return nil
	}
	return c.Title
}

func (c *CreateCampaignsRequestSocialCard) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CreateCampaignsRequestSocialCard) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetDescription sets the Description field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequestSocialCard) SetDescription(description *string) {
	c.Description = description
	c.require(createCampaignsRequestSocialCardFieldDescription)
}

// SetImageURL sets the ImageURL field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequestSocialCard) SetImageURL(imageURL *string) {
	c.ImageURL = imageURL
	c.require(createCampaignsRequestSocialCardFieldImageURL)
}

// SetTitle sets the Title field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequestSocialCard) SetTitle(title *string) {
	c.Title = title
	c.require(createCampaignsRequestSocialCardFieldTitle)
}

func (c *CreateCampaignsRequestSocialCard) UnmarshalJSON(data []byte) error {
	type unmarshaler CreateCampaignsRequestSocialCard
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CreateCampaignsRequestSocialCard(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CreateCampaignsRequestSocialCard) MarshalJSON() ([]byte, error) {
	type embed CreateCampaignsRequestSocialCard
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CreateCampaignsRequestSocialCard) String() string {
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
type CreateCampaignsRequestType string

const (
	CreateCampaignsRequestTypeRegular   CreateCampaignsRequestType = "regular"
	CreateCampaignsRequestTypePlaintext CreateCampaignsRequestType = "plaintext"
	CreateCampaignsRequestTypeAbsplit   CreateCampaignsRequestType = "absplit"
	CreateCampaignsRequestTypeRss       CreateCampaignsRequestType = "rss"
	CreateCampaignsRequestTypeVariate   CreateCampaignsRequestType = "variate"
)

func NewCreateCampaignsRequestTypeFromString(s string) (CreateCampaignsRequestType, error) {
	switch s {
	case "regular":
		return CreateCampaignsRequestTypeRegular, nil
	case "plaintext":
		return CreateCampaignsRequestTypePlaintext, nil
	case "absplit":
		return CreateCampaignsRequestTypeAbsplit, nil
	case "rss":
		return CreateCampaignsRequestTypeRss, nil
	case "variate":
		return CreateCampaignsRequestTypeVariate, nil
	}
	var t CreateCampaignsRequestType
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (c CreateCampaignsRequestType) Ptr() *CreateCampaignsRequestType {
	return &c
}

var (
	createCampaignsRequestVariateSettingsFieldFromNames        = big.NewInt(1 << 0)
	createCampaignsRequestVariateSettingsFieldReplyToAddresses = big.NewInt(1 << 1)
	createCampaignsRequestVariateSettingsFieldSendTimes        = big.NewInt(1 << 2)
	createCampaignsRequestVariateSettingsFieldSubjectLines     = big.NewInt(1 << 3)
	createCampaignsRequestVariateSettingsFieldTestSize         = big.NewInt(1 << 4)
	createCampaignsRequestVariateSettingsFieldWaitTime         = big.NewInt(1 << 5)
	createCampaignsRequestVariateSettingsFieldWinnerCriteria   = big.NewInt(1 << 6)
)

// The settings specific to A/B test campaigns.
type CreateCampaignsRequestVariateSettings struct {
	// The possible from names. The number of from_names provided must match the number of reply_to_addresses. If no from_names are provided, settings.from_name will be used.
	FromNames []string `json:"from_names,omitempty" url:"from_names,omitempty"`
	// The possible reply-to addresses. The number of reply_to_addresses provided must match the number of from_names. If no reply_to_addresses are provided, settings.reply_to will be used.
	ReplyToAddresses []string `json:"reply_to_addresses,omitempty" url:"reply_to_addresses,omitempty"`
	// The possible send times to test. The times provided should be in the format YYYY-MM-DD HH:MM:SS or ISO 8601 date-time format. If send_times are provided to test, the test_size will be set to 100% and winner_criteria will be ignored.
	SendTimes []*CreateCampaignsRequestVariateSettingsSendTimesItem `json:"send_times,omitempty" url:"send_times,omitempty"`
	// The possible subject lines to test. If no subject lines are provided, settings.subject_line will be used.
	SubjectLines []string `json:"subject_lines,omitempty" url:"subject_lines,omitempty"`
	// The percentage of recipients to send the test combinations to, must be a value between 10 and 100.
	TestSize *int `json:"test_size,omitempty" url:"test_size,omitempty"`
	// The number of minutes to wait before choosing the winning campaign. The value of wait_time must be greater than 0 and in whole hours, specified in minutes.
	WaitTime *int `json:"wait_time,omitempty" url:"wait_time,omitempty"`
	// The combination that performs the best. This may be determined automatically by click rate, open rate, or total revenue -- or you may choose manually based on the reporting data you find the most valuable. For Multivariate Campaigns testing send_time, winner_criteria is ignored. For Multivariate Campaigns with 'manual' as the winner_criteria, the winner must be chosen in the Mailchimp web application.
	WinnerCriteria CreateCampaignsRequestVariateSettingsWinnerCriteria `json:"winner_criteria" url:"winner_criteria"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CreateCampaignsRequestVariateSettings) GetFromNames() []string {
	if c == nil {
		return nil
	}
	return c.FromNames
}

func (c *CreateCampaignsRequestVariateSettings) GetReplyToAddresses() []string {
	if c == nil {
		return nil
	}
	return c.ReplyToAddresses
}

func (c *CreateCampaignsRequestVariateSettings) GetSendTimes() []*CreateCampaignsRequestVariateSettingsSendTimesItem {
	if c == nil {
		return nil
	}
	return c.SendTimes
}

func (c *CreateCampaignsRequestVariateSettings) GetSubjectLines() []string {
	if c == nil {
		return nil
	}
	return c.SubjectLines
}

func (c *CreateCampaignsRequestVariateSettings) GetTestSize() *int {
	if c == nil {
		return nil
	}
	return c.TestSize
}

func (c *CreateCampaignsRequestVariateSettings) GetWaitTime() *int {
	if c == nil {
		return nil
	}
	return c.WaitTime
}

func (c *CreateCampaignsRequestVariateSettings) GetWinnerCriteria() CreateCampaignsRequestVariateSettingsWinnerCriteria {
	if c == nil {
		return ""
	}
	return c.WinnerCriteria
}

func (c *CreateCampaignsRequestVariateSettings) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CreateCampaignsRequestVariateSettings) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetFromNames sets the FromNames field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequestVariateSettings) SetFromNames(fromNames []string) {
	c.FromNames = fromNames
	c.require(createCampaignsRequestVariateSettingsFieldFromNames)
}

// SetReplyToAddresses sets the ReplyToAddresses field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequestVariateSettings) SetReplyToAddresses(replyToAddresses []string) {
	c.ReplyToAddresses = replyToAddresses
	c.require(createCampaignsRequestVariateSettingsFieldReplyToAddresses)
}

// SetSendTimes sets the SendTimes field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequestVariateSettings) SetSendTimes(sendTimes []*CreateCampaignsRequestVariateSettingsSendTimesItem) {
	c.SendTimes = sendTimes
	c.require(createCampaignsRequestVariateSettingsFieldSendTimes)
}

// SetSubjectLines sets the SubjectLines field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequestVariateSettings) SetSubjectLines(subjectLines []string) {
	c.SubjectLines = subjectLines
	c.require(createCampaignsRequestVariateSettingsFieldSubjectLines)
}

// SetTestSize sets the TestSize field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequestVariateSettings) SetTestSize(testSize *int) {
	c.TestSize = testSize
	c.require(createCampaignsRequestVariateSettingsFieldTestSize)
}

// SetWaitTime sets the WaitTime field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequestVariateSettings) SetWaitTime(waitTime *int) {
	c.WaitTime = waitTime
	c.require(createCampaignsRequestVariateSettingsFieldWaitTime)
}

// SetWinnerCriteria sets the WinnerCriteria field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateCampaignsRequestVariateSettings) SetWinnerCriteria(winnerCriteria CreateCampaignsRequestVariateSettingsWinnerCriteria) {
	c.WinnerCriteria = winnerCriteria
	c.require(createCampaignsRequestVariateSettingsFieldWinnerCriteria)
}

func (c *CreateCampaignsRequestVariateSettings) UnmarshalJSON(data []byte) error {
	type unmarshaler CreateCampaignsRequestVariateSettings
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CreateCampaignsRequestVariateSettings(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CreateCampaignsRequestVariateSettings) MarshalJSON() ([]byte, error) {
	type embed CreateCampaignsRequestVariateSettings
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CreateCampaignsRequestVariateSettings) String() string {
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

type CreateCampaignsRequestVariateSettingsSendTimesItem struct {
	DateTime time.Time
	String   string

	typ string
}

func (c *CreateCampaignsRequestVariateSettingsSendTimesItem) GetDateTime() time.Time {
	if c == nil {
		return time.Time{}
	}
	return c.DateTime
}

func (c *CreateCampaignsRequestVariateSettingsSendTimesItem) GetString() string {
	if c == nil {
		return ""
	}
	return c.String
}

func (c *CreateCampaignsRequestVariateSettingsSendTimesItem) UnmarshalJSON(data []byte) error {
	var valueDateTime *internal.DateTime
	if err := json.Unmarshal(data, &valueDateTime); err == nil {
		c.typ = "DateTime"
		c.DateTime = valueDateTime.Time()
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

func (c CreateCampaignsRequestVariateSettingsSendTimesItem) MarshalJSON() ([]byte, error) {
	if c.typ == "DateTime" || !c.DateTime.IsZero() {
		return json.Marshal(internal.NewDateTime(c.DateTime))
	}
	if c.typ == "String" || c.String != "" {
		return json.Marshal(c.String)
	}
	return nil, fmt.Errorf("type %T does not include a non-empty union type", c)
}

type CreateCampaignsRequestVariateSettingsSendTimesItemVisitor interface {
	VisitDateTime(time.Time) error
	VisitString(string) error
}

func (c *CreateCampaignsRequestVariateSettingsSendTimesItem) Accept(visitor CreateCampaignsRequestVariateSettingsSendTimesItemVisitor) error {
	if c.typ == "DateTime" || !c.DateTime.IsZero() {
		return visitor.VisitDateTime(c.DateTime)
	}
	if c.typ == "String" || c.String != "" {
		return visitor.VisitString(c.String)
	}
	return fmt.Errorf("type %T does not include a non-empty union type", c)
}

// The combination that performs the best. This may be determined automatically by click rate, open rate, or total revenue -- or you may choose manually based on the reporting data you find the most valuable. For Multivariate Campaigns testing send_time, winner_criteria is ignored. For Multivariate Campaigns with 'manual' as the winner_criteria, the winner must be chosen in the Mailchimp web application.
type CreateCampaignsRequestVariateSettingsWinnerCriteria string

const (
	CreateCampaignsRequestVariateSettingsWinnerCriteriaOpens        CreateCampaignsRequestVariateSettingsWinnerCriteria = "opens"
	CreateCampaignsRequestVariateSettingsWinnerCriteriaClicks       CreateCampaignsRequestVariateSettingsWinnerCriteria = "clicks"
	CreateCampaignsRequestVariateSettingsWinnerCriteriaManual       CreateCampaignsRequestVariateSettingsWinnerCriteria = "manual"
	CreateCampaignsRequestVariateSettingsWinnerCriteriaTotalRevenue CreateCampaignsRequestVariateSettingsWinnerCriteria = "total_revenue"
)

func NewCreateCampaignsRequestVariateSettingsWinnerCriteriaFromString(s string) (CreateCampaignsRequestVariateSettingsWinnerCriteria, error) {
	switch s {
	case "opens":
		return CreateCampaignsRequestVariateSettingsWinnerCriteriaOpens, nil
	case "clicks":
		return CreateCampaignsRequestVariateSettingsWinnerCriteriaClicks, nil
	case "manual":
		return CreateCampaignsRequestVariateSettingsWinnerCriteriaManual, nil
	case "total_revenue":
		return CreateCampaignsRequestVariateSettingsWinnerCriteriaTotalRevenue, nil
	}
	var t CreateCampaignsRequestVariateSettingsWinnerCriteria
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (c CreateCampaignsRequestVariateSettingsWinnerCriteria) Ptr() *CreateCampaignsRequestVariateSettingsWinnerCriteria {
	return &c
}

var (
	createFeedbackCampaignsResponseFieldBlockID    = big.NewInt(1 << 0)
	createFeedbackCampaignsResponseFieldIsComplete = big.NewInt(1 << 1)
	createFeedbackCampaignsResponseFieldMessage    = big.NewInt(1 << 2)
)

// A specific feedback message from a specific campaign.
type CreateFeedbackCampaignsResponse struct {
	// The block id for the editable block that the feedback addresses.
	BlockID *int `json:"block_id,omitempty" url:"block_id,omitempty"`
	// The status of feedback.
	IsComplete *bool `json:"is_complete,omitempty" url:"is_complete,omitempty"`
	// The content of the feedback.
	Message string `json:"message" url:"message"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *CreateFeedbackCampaignsResponse) GetBlockID() *int {
	if c == nil {
		return nil
	}
	return c.BlockID
}

func (c *CreateFeedbackCampaignsResponse) GetIsComplete() *bool {
	if c == nil {
		return nil
	}
	return c.IsComplete
}

func (c *CreateFeedbackCampaignsResponse) GetMessage() string {
	if c == nil {
		return ""
	}
	return c.Message
}

func (c *CreateFeedbackCampaignsResponse) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *CreateFeedbackCampaignsResponse) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetBlockID sets the BlockID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateFeedbackCampaignsResponse) SetBlockID(blockID *int) {
	c.BlockID = blockID
	c.require(createFeedbackCampaignsResponseFieldBlockID)
}

// SetIsComplete sets the IsComplete field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateFeedbackCampaignsResponse) SetIsComplete(isComplete *bool) {
	c.IsComplete = isComplete
	c.require(createFeedbackCampaignsResponseFieldIsComplete)
}

// SetMessage sets the Message field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateFeedbackCampaignsResponse) SetMessage(message string) {
	c.Message = message
	c.require(createFeedbackCampaignsResponseFieldMessage)
}

func (c *CreateFeedbackCampaignsResponse) UnmarshalJSON(data []byte) error {
	type unmarshaler CreateFeedbackCampaignsResponse
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = CreateFeedbackCampaignsResponse(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *CreateFeedbackCampaignsResponse) MarshalJSON() ([]byte, error) {
	type embed CreateFeedbackCampaignsResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *CreateFeedbackCampaignsResponse) String() string {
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

type ListCampaignsRequestSortDir string

const (
	ListCampaignsRequestSortDirAsc  ListCampaignsRequestSortDir = "ASC"
	ListCampaignsRequestSortDirDesc ListCampaignsRequestSortDir = "DESC"
)

func NewListCampaignsRequestSortDirFromString(s string) (ListCampaignsRequestSortDir, error) {
	switch s {
	case "ASC":
		return ListCampaignsRequestSortDirAsc, nil
	case "DESC":
		return ListCampaignsRequestSortDirDesc, nil
	}
	var t ListCampaignsRequestSortDir
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListCampaignsRequestSortDir) Ptr() *ListCampaignsRequestSortDir {
	return &l
}

type ListCampaignsRequestSortField string

const (
	ListCampaignsRequestSortFieldCreateTime ListCampaignsRequestSortField = "create_time"
	ListCampaignsRequestSortFieldSendTime   ListCampaignsRequestSortField = "send_time"
)

func NewListCampaignsRequestSortFieldFromString(s string) (ListCampaignsRequestSortField, error) {
	switch s {
	case "create_time":
		return ListCampaignsRequestSortFieldCreateTime, nil
	case "send_time":
		return ListCampaignsRequestSortFieldSendTime, nil
	}
	var t ListCampaignsRequestSortField
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListCampaignsRequestSortField) Ptr() *ListCampaignsRequestSortField {
	return &l
}

type ListCampaignsRequestStatus string

const (
	ListCampaignsRequestStatusSave     ListCampaignsRequestStatus = "save"
	ListCampaignsRequestStatusPaused   ListCampaignsRequestStatus = "paused"
	ListCampaignsRequestStatusSchedule ListCampaignsRequestStatus = "schedule"
	ListCampaignsRequestStatusSending  ListCampaignsRequestStatus = "sending"
	ListCampaignsRequestStatusSent     ListCampaignsRequestStatus = "sent"
)

func NewListCampaignsRequestStatusFromString(s string) (ListCampaignsRequestStatus, error) {
	switch s {
	case "save":
		return ListCampaignsRequestStatusSave, nil
	case "paused":
		return ListCampaignsRequestStatusPaused, nil
	case "schedule":
		return ListCampaignsRequestStatusSchedule, nil
	case "sending":
		return ListCampaignsRequestStatusSending, nil
	case "sent":
		return ListCampaignsRequestStatusSent, nil
	}
	var t ListCampaignsRequestStatus
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListCampaignsRequestStatus) Ptr() *ListCampaignsRequestStatus {
	return &l
}

type ListCampaignsRequestType string

const (
	ListCampaignsRequestTypeRegular   ListCampaignsRequestType = "regular"
	ListCampaignsRequestTypePlaintext ListCampaignsRequestType = "plaintext"
	ListCampaignsRequestTypeAbsplit   ListCampaignsRequestType = "absplit"
	ListCampaignsRequestTypeRss       ListCampaignsRequestType = "rss"
	ListCampaignsRequestTypeVariate   ListCampaignsRequestType = "variate"
)

func NewListCampaignsRequestTypeFromString(s string) (ListCampaignsRequestType, error) {
	switch s {
	case "regular":
		return ListCampaignsRequestTypeRegular, nil
	case "plaintext":
		return ListCampaignsRequestTypePlaintext, nil
	case "absplit":
		return ListCampaignsRequestTypeAbsplit, nil
	case "rss":
		return ListCampaignsRequestTypeRss, nil
	case "variate":
		return ListCampaignsRequestTypeVariate, nil
	}
	var t ListCampaignsRequestType
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListCampaignsRequestType) Ptr() *ListCampaignsRequestType {
	return &l
}

var (
	listCampaignsResponseFieldLinks      = big.NewInt(1 << 0)
	listCampaignsResponseFieldCampaigns  = big.NewInt(1 << 1)
	listCampaignsResponseFieldTotalItems = big.NewInt(1 << 2)
)

// An array of campaigns.
type ListCampaignsResponse struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*ListCampaignsResponseLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// An array of campaigns.
	Campaigns []*Campaigns `json:"campaigns,omitempty" url:"campaigns,omitempty"`
	// The total number of items matching the query regardless of pagination.
	TotalItems *int `json:"total_items,omitempty" url:"total_items,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListCampaignsResponse) GetLinks() []*ListCampaignsResponseLinksItem {
	if l == nil {
		return nil
	}
	return l.Links
}

func (l *ListCampaignsResponse) GetCampaigns() []*Campaigns {
	if l == nil {
		return nil
	}
	return l.Campaigns
}

func (l *ListCampaignsResponse) GetTotalItems() *int {
	if l == nil {
		return nil
	}
	return l.TotalItems
}

func (l *ListCampaignsResponse) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListCampaignsResponse) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListCampaignsResponse) SetLinks(links []*ListCampaignsResponseLinksItem) {
	l.Links = links
	l.require(listCampaignsResponseFieldLinks)
}

// SetCampaigns sets the Campaigns field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListCampaignsResponse) SetCampaigns(campaigns []*Campaigns) {
	l.Campaigns = campaigns
	l.require(listCampaignsResponseFieldCampaigns)
}

// SetTotalItems sets the TotalItems field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListCampaignsResponse) SetTotalItems(totalItems *int) {
	l.TotalItems = totalItems
	l.require(listCampaignsResponseFieldTotalItems)
}

func (l *ListCampaignsResponse) UnmarshalJSON(data []byte) error {
	type unmarshaler ListCampaignsResponse
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListCampaignsResponse(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListCampaignsResponse) MarshalJSON() ([]byte, error) {
	type embed ListCampaignsResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListCampaignsResponse) String() string {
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
	listCampaignsResponseLinksItemFieldHref         = big.NewInt(1 << 0)
	listCampaignsResponseLinksItemFieldMethod       = big.NewInt(1 << 1)
	listCampaignsResponseLinksItemFieldRel          = big.NewInt(1 << 2)
	listCampaignsResponseLinksItemFieldSchema       = big.NewInt(1 << 3)
	listCampaignsResponseLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type ListCampaignsResponseLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *ListCampaignsResponseLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (l *ListCampaignsResponseLinksItem) GetHref() *string {
	if l == nil {
		return nil
	}
	return l.Href
}

func (l *ListCampaignsResponseLinksItem) GetMethod() *ListCampaignsResponseLinksItemMethod {
	if l == nil {
		return nil
	}
	return l.Method
}

func (l *ListCampaignsResponseLinksItem) GetRel() *string {
	if l == nil {
		return nil
	}
	return l.Rel
}

func (l *ListCampaignsResponseLinksItem) GetSchema() *string {
	if l == nil {
		return nil
	}
	return l.Schema
}

func (l *ListCampaignsResponseLinksItem) GetTargetSchema() *string {
	if l == nil {
		return nil
	}
	return l.TargetSchema
}

func (l *ListCampaignsResponseLinksItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListCampaignsResponseLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListCampaignsResponseLinksItem) SetHref(href *string) {
	l.Href = href
	l.require(listCampaignsResponseLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListCampaignsResponseLinksItem) SetMethod(method *ListCampaignsResponseLinksItemMethod) {
	l.Method = method
	l.require(listCampaignsResponseLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListCampaignsResponseLinksItem) SetRel(rel *string) {
	l.Rel = rel
	l.require(listCampaignsResponseLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListCampaignsResponseLinksItem) SetSchema(schema *string) {
	l.Schema = schema
	l.require(listCampaignsResponseLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListCampaignsResponseLinksItem) SetTargetSchema(targetSchema *string) {
	l.TargetSchema = targetSchema
	l.require(listCampaignsResponseLinksItemFieldTargetSchema)
}

func (l *ListCampaignsResponseLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListCampaignsResponseLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListCampaignsResponseLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListCampaignsResponseLinksItem) MarshalJSON() ([]byte, error) {
	type embed ListCampaignsResponseLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListCampaignsResponseLinksItem) String() string {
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
type ListCampaignsResponseLinksItemMethod string

const (
	ListCampaignsResponseLinksItemMethodGet     ListCampaignsResponseLinksItemMethod = "GET"
	ListCampaignsResponseLinksItemMethodPost    ListCampaignsResponseLinksItemMethod = "POST"
	ListCampaignsResponseLinksItemMethodPut     ListCampaignsResponseLinksItemMethod = "PUT"
	ListCampaignsResponseLinksItemMethodPatch   ListCampaignsResponseLinksItemMethod = "PATCH"
	ListCampaignsResponseLinksItemMethodDelete  ListCampaignsResponseLinksItemMethod = "DELETE"
	ListCampaignsResponseLinksItemMethodOptions ListCampaignsResponseLinksItemMethod = "OPTIONS"
	ListCampaignsResponseLinksItemMethodHead    ListCampaignsResponseLinksItemMethod = "HEAD"
)

func NewListCampaignsResponseLinksItemMethodFromString(s string) (ListCampaignsResponseLinksItemMethod, error) {
	switch s {
	case "GET":
		return ListCampaignsResponseLinksItemMethodGet, nil
	case "POST":
		return ListCampaignsResponseLinksItemMethodPost, nil
	case "PUT":
		return ListCampaignsResponseLinksItemMethodPut, nil
	case "PATCH":
		return ListCampaignsResponseLinksItemMethodPatch, nil
	case "DELETE":
		return ListCampaignsResponseLinksItemMethodDelete, nil
	case "OPTIONS":
		return ListCampaignsResponseLinksItemMethodOptions, nil
	case "HEAD":
		return ListCampaignsResponseLinksItemMethodHead, nil
	}
	var t ListCampaignsResponseLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListCampaignsResponseLinksItemMethod) Ptr() *ListCampaignsResponseLinksItemMethod {
	return &l
}

var (
	listFeedbackCampaignsResponseFieldLinks      = big.NewInt(1 << 0)
	listFeedbackCampaignsResponseFieldCampaignID = big.NewInt(1 << 1)
	listFeedbackCampaignsResponseFieldFeedback   = big.NewInt(1 << 2)
	listFeedbackCampaignsResponseFieldTotalItems = big.NewInt(1 << 3)
)

// A summary of the comment feedback for a specific campaign.
type ListFeedbackCampaignsResponse struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*ListFeedbackCampaignsResponseLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// The unique id for the campaign.
	CampaignID *string `json:"campaign_id,omitempty" url:"campaign_id,omitempty"`
	// A collection of feedback items for a campaign.
	Feedback []*ListFeedbackCampaignsResponseFeedbackItem `json:"feedback,omitempty" url:"feedback,omitempty"`
	// The total number of items matching the query regardless of pagination.
	TotalItems *int `json:"total_items,omitempty" url:"total_items,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListFeedbackCampaignsResponse) GetLinks() []*ListFeedbackCampaignsResponseLinksItem {
	if l == nil {
		return nil
	}
	return l.Links
}

func (l *ListFeedbackCampaignsResponse) GetCampaignID() *string {
	if l == nil {
		return nil
	}
	return l.CampaignID
}

func (l *ListFeedbackCampaignsResponse) GetFeedback() []*ListFeedbackCampaignsResponseFeedbackItem {
	if l == nil {
		return nil
	}
	return l.Feedback
}

func (l *ListFeedbackCampaignsResponse) GetTotalItems() *int {
	if l == nil {
		return nil
	}
	return l.TotalItems
}

func (l *ListFeedbackCampaignsResponse) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListFeedbackCampaignsResponse) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFeedbackCampaignsResponse) SetLinks(links []*ListFeedbackCampaignsResponseLinksItem) {
	l.Links = links
	l.require(listFeedbackCampaignsResponseFieldLinks)
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFeedbackCampaignsResponse) SetCampaignID(campaignID *string) {
	l.CampaignID = campaignID
	l.require(listFeedbackCampaignsResponseFieldCampaignID)
}

// SetFeedback sets the Feedback field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFeedbackCampaignsResponse) SetFeedback(feedback []*ListFeedbackCampaignsResponseFeedbackItem) {
	l.Feedback = feedback
	l.require(listFeedbackCampaignsResponseFieldFeedback)
}

// SetTotalItems sets the TotalItems field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFeedbackCampaignsResponse) SetTotalItems(totalItems *int) {
	l.TotalItems = totalItems
	l.require(listFeedbackCampaignsResponseFieldTotalItems)
}

func (l *ListFeedbackCampaignsResponse) UnmarshalJSON(data []byte) error {
	type unmarshaler ListFeedbackCampaignsResponse
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListFeedbackCampaignsResponse(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListFeedbackCampaignsResponse) MarshalJSON() ([]byte, error) {
	type embed ListFeedbackCampaignsResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListFeedbackCampaignsResponse) String() string {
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
	listFeedbackCampaignsResponseFeedbackItemFieldLinks      = big.NewInt(1 << 0)
	listFeedbackCampaignsResponseFeedbackItemFieldBlockID    = big.NewInt(1 << 1)
	listFeedbackCampaignsResponseFeedbackItemFieldCampaignID = big.NewInt(1 << 2)
	listFeedbackCampaignsResponseFeedbackItemFieldCreatedAt  = big.NewInt(1 << 3)
	listFeedbackCampaignsResponseFeedbackItemFieldCreatedBy  = big.NewInt(1 << 4)
	listFeedbackCampaignsResponseFeedbackItemFieldFeedbackID = big.NewInt(1 << 5)
	listFeedbackCampaignsResponseFeedbackItemFieldIsComplete = big.NewInt(1 << 6)
	listFeedbackCampaignsResponseFeedbackItemFieldMessage    = big.NewInt(1 << 7)
	listFeedbackCampaignsResponseFeedbackItemFieldParentID   = big.NewInt(1 << 8)
	listFeedbackCampaignsResponseFeedbackItemFieldSource     = big.NewInt(1 << 9)
	listFeedbackCampaignsResponseFeedbackItemFieldUpdatedAt  = big.NewInt(1 << 10)
)

// A specific feedback message from a specific campaign.
type ListFeedbackCampaignsResponseFeedbackItem struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*ListFeedbackCampaignsResponseFeedbackItemLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// The block id for the editable block that the feedback addresses.
	BlockID *int `json:"block_id,omitempty" url:"block_id,omitempty"`
	// The unique id for the campaign.
	CampaignID *string `json:"campaign_id,omitempty" url:"campaign_id,omitempty"`
	// The date and time the feedback item was created in ISO 8601 format.
	CreatedAt *time.Time `json:"created_at,omitempty" url:"created_at,omitempty"`
	// The login name of the user who created the feedback.
	CreatedBy *string `json:"created_by,omitempty" url:"created_by,omitempty"`
	// The individual id for the feedback item.
	FeedbackID *int `json:"feedback_id,omitempty" url:"feedback_id,omitempty"`
	// The status of feedback.
	IsComplete *bool `json:"is_complete,omitempty" url:"is_complete,omitempty"`
	// The content of the feedback.
	Message string `json:"message" url:"message"`
	// If a reply, the id of the parent feedback item.
	ParentID *int `json:"parent_id,omitempty" url:"parent_id,omitempty"`
	// The source of the feedback.
	Source *ListFeedbackCampaignsResponseFeedbackItemSource `json:"source,omitempty" url:"source,omitempty"`
	// The date and time the feedback was last updated in ISO 8601 format.
	UpdatedAt *time.Time `json:"updated_at,omitempty" url:"updated_at,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListFeedbackCampaignsResponseFeedbackItem) GetLinks() []*ListFeedbackCampaignsResponseFeedbackItemLinksItem {
	if l == nil {
		return nil
	}
	return l.Links
}

func (l *ListFeedbackCampaignsResponseFeedbackItem) GetBlockID() *int {
	if l == nil {
		return nil
	}
	return l.BlockID
}

func (l *ListFeedbackCampaignsResponseFeedbackItem) GetCampaignID() *string {
	if l == nil {
		return nil
	}
	return l.CampaignID
}

func (l *ListFeedbackCampaignsResponseFeedbackItem) GetCreatedAt() *time.Time {
	if l == nil {
		return nil
	}
	return l.CreatedAt
}

func (l *ListFeedbackCampaignsResponseFeedbackItem) GetCreatedBy() *string {
	if l == nil {
		return nil
	}
	return l.CreatedBy
}

func (l *ListFeedbackCampaignsResponseFeedbackItem) GetFeedbackID() *int {
	if l == nil {
		return nil
	}
	return l.FeedbackID
}

func (l *ListFeedbackCampaignsResponseFeedbackItem) GetIsComplete() *bool {
	if l == nil {
		return nil
	}
	return l.IsComplete
}

func (l *ListFeedbackCampaignsResponseFeedbackItem) GetMessage() string {
	if l == nil {
		return ""
	}
	return l.Message
}

func (l *ListFeedbackCampaignsResponseFeedbackItem) GetParentID() *int {
	if l == nil {
		return nil
	}
	return l.ParentID
}

func (l *ListFeedbackCampaignsResponseFeedbackItem) GetSource() *ListFeedbackCampaignsResponseFeedbackItemSource {
	if l == nil {
		return nil
	}
	return l.Source
}

func (l *ListFeedbackCampaignsResponseFeedbackItem) GetUpdatedAt() *time.Time {
	if l == nil {
		return nil
	}
	return l.UpdatedAt
}

func (l *ListFeedbackCampaignsResponseFeedbackItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListFeedbackCampaignsResponseFeedbackItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFeedbackCampaignsResponseFeedbackItem) SetLinks(links []*ListFeedbackCampaignsResponseFeedbackItemLinksItem) {
	l.Links = links
	l.require(listFeedbackCampaignsResponseFeedbackItemFieldLinks)
}

// SetBlockID sets the BlockID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFeedbackCampaignsResponseFeedbackItem) SetBlockID(blockID *int) {
	l.BlockID = blockID
	l.require(listFeedbackCampaignsResponseFeedbackItemFieldBlockID)
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFeedbackCampaignsResponseFeedbackItem) SetCampaignID(campaignID *string) {
	l.CampaignID = campaignID
	l.require(listFeedbackCampaignsResponseFeedbackItemFieldCampaignID)
}

// SetCreatedAt sets the CreatedAt field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFeedbackCampaignsResponseFeedbackItem) SetCreatedAt(createdAt *time.Time) {
	l.CreatedAt = createdAt
	l.require(listFeedbackCampaignsResponseFeedbackItemFieldCreatedAt)
}

// SetCreatedBy sets the CreatedBy field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFeedbackCampaignsResponseFeedbackItem) SetCreatedBy(createdBy *string) {
	l.CreatedBy = createdBy
	l.require(listFeedbackCampaignsResponseFeedbackItemFieldCreatedBy)
}

// SetFeedbackID sets the FeedbackID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFeedbackCampaignsResponseFeedbackItem) SetFeedbackID(feedbackID *int) {
	l.FeedbackID = feedbackID
	l.require(listFeedbackCampaignsResponseFeedbackItemFieldFeedbackID)
}

// SetIsComplete sets the IsComplete field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFeedbackCampaignsResponseFeedbackItem) SetIsComplete(isComplete *bool) {
	l.IsComplete = isComplete
	l.require(listFeedbackCampaignsResponseFeedbackItemFieldIsComplete)
}

// SetMessage sets the Message field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFeedbackCampaignsResponseFeedbackItem) SetMessage(message string) {
	l.Message = message
	l.require(listFeedbackCampaignsResponseFeedbackItemFieldMessage)
}

// SetParentID sets the ParentID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFeedbackCampaignsResponseFeedbackItem) SetParentID(parentID *int) {
	l.ParentID = parentID
	l.require(listFeedbackCampaignsResponseFeedbackItemFieldParentID)
}

// SetSource sets the Source field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFeedbackCampaignsResponseFeedbackItem) SetSource(source *ListFeedbackCampaignsResponseFeedbackItemSource) {
	l.Source = source
	l.require(listFeedbackCampaignsResponseFeedbackItemFieldSource)
}

// SetUpdatedAt sets the UpdatedAt field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFeedbackCampaignsResponseFeedbackItem) SetUpdatedAt(updatedAt *time.Time) {
	l.UpdatedAt = updatedAt
	l.require(listFeedbackCampaignsResponseFeedbackItemFieldUpdatedAt)
}

func (l *ListFeedbackCampaignsResponseFeedbackItem) UnmarshalJSON(data []byte) error {
	type embed ListFeedbackCampaignsResponseFeedbackItem
	var unmarshaler = struct {
		embed
		CreatedAt *internal.DateTime `json:"created_at,omitempty"`
		UpdatedAt *internal.DateTime `json:"updated_at,omitempty"`
	}{
		embed: embed(*l),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*l = ListFeedbackCampaignsResponseFeedbackItem(unmarshaler.embed)
	l.CreatedAt = unmarshaler.CreatedAt.TimePtr()
	l.UpdatedAt = unmarshaler.UpdatedAt.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListFeedbackCampaignsResponseFeedbackItem) MarshalJSON() ([]byte, error) {
	type embed ListFeedbackCampaignsResponseFeedbackItem
	var marshaler = struct {
		embed
		CreatedAt *internal.DateTime `json:"created_at,omitempty"`
		UpdatedAt *internal.DateTime `json:"updated_at,omitempty"`
	}{
		embed:     embed(*l),
		CreatedAt: internal.NewOptionalDateTime(l.CreatedAt),
		UpdatedAt: internal.NewOptionalDateTime(l.UpdatedAt),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListFeedbackCampaignsResponseFeedbackItem) String() string {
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
	listFeedbackCampaignsResponseFeedbackItemLinksItemFieldHref         = big.NewInt(1 << 0)
	listFeedbackCampaignsResponseFeedbackItemLinksItemFieldMethod       = big.NewInt(1 << 1)
	listFeedbackCampaignsResponseFeedbackItemLinksItemFieldRel          = big.NewInt(1 << 2)
	listFeedbackCampaignsResponseFeedbackItemLinksItemFieldSchema       = big.NewInt(1 << 3)
	listFeedbackCampaignsResponseFeedbackItemLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type ListFeedbackCampaignsResponseFeedbackItemLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *ListFeedbackCampaignsResponseFeedbackItemLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (l *ListFeedbackCampaignsResponseFeedbackItemLinksItem) GetHref() *string {
	if l == nil {
		return nil
	}
	return l.Href
}

func (l *ListFeedbackCampaignsResponseFeedbackItemLinksItem) GetMethod() *ListFeedbackCampaignsResponseFeedbackItemLinksItemMethod {
	if l == nil {
		return nil
	}
	return l.Method
}

func (l *ListFeedbackCampaignsResponseFeedbackItemLinksItem) GetRel() *string {
	if l == nil {
		return nil
	}
	return l.Rel
}

func (l *ListFeedbackCampaignsResponseFeedbackItemLinksItem) GetSchema() *string {
	if l == nil {
		return nil
	}
	return l.Schema
}

func (l *ListFeedbackCampaignsResponseFeedbackItemLinksItem) GetTargetSchema() *string {
	if l == nil {
		return nil
	}
	return l.TargetSchema
}

func (l *ListFeedbackCampaignsResponseFeedbackItemLinksItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListFeedbackCampaignsResponseFeedbackItemLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFeedbackCampaignsResponseFeedbackItemLinksItem) SetHref(href *string) {
	l.Href = href
	l.require(listFeedbackCampaignsResponseFeedbackItemLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFeedbackCampaignsResponseFeedbackItemLinksItem) SetMethod(method *ListFeedbackCampaignsResponseFeedbackItemLinksItemMethod) {
	l.Method = method
	l.require(listFeedbackCampaignsResponseFeedbackItemLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFeedbackCampaignsResponseFeedbackItemLinksItem) SetRel(rel *string) {
	l.Rel = rel
	l.require(listFeedbackCampaignsResponseFeedbackItemLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFeedbackCampaignsResponseFeedbackItemLinksItem) SetSchema(schema *string) {
	l.Schema = schema
	l.require(listFeedbackCampaignsResponseFeedbackItemLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFeedbackCampaignsResponseFeedbackItemLinksItem) SetTargetSchema(targetSchema *string) {
	l.TargetSchema = targetSchema
	l.require(listFeedbackCampaignsResponseFeedbackItemLinksItemFieldTargetSchema)
}

func (l *ListFeedbackCampaignsResponseFeedbackItemLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListFeedbackCampaignsResponseFeedbackItemLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListFeedbackCampaignsResponseFeedbackItemLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListFeedbackCampaignsResponseFeedbackItemLinksItem) MarshalJSON() ([]byte, error) {
	type embed ListFeedbackCampaignsResponseFeedbackItemLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListFeedbackCampaignsResponseFeedbackItemLinksItem) String() string {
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
type ListFeedbackCampaignsResponseFeedbackItemLinksItemMethod string

const (
	ListFeedbackCampaignsResponseFeedbackItemLinksItemMethodGet     ListFeedbackCampaignsResponseFeedbackItemLinksItemMethod = "GET"
	ListFeedbackCampaignsResponseFeedbackItemLinksItemMethodPost    ListFeedbackCampaignsResponseFeedbackItemLinksItemMethod = "POST"
	ListFeedbackCampaignsResponseFeedbackItemLinksItemMethodPut     ListFeedbackCampaignsResponseFeedbackItemLinksItemMethod = "PUT"
	ListFeedbackCampaignsResponseFeedbackItemLinksItemMethodPatch   ListFeedbackCampaignsResponseFeedbackItemLinksItemMethod = "PATCH"
	ListFeedbackCampaignsResponseFeedbackItemLinksItemMethodDelete  ListFeedbackCampaignsResponseFeedbackItemLinksItemMethod = "DELETE"
	ListFeedbackCampaignsResponseFeedbackItemLinksItemMethodOptions ListFeedbackCampaignsResponseFeedbackItemLinksItemMethod = "OPTIONS"
	ListFeedbackCampaignsResponseFeedbackItemLinksItemMethodHead    ListFeedbackCampaignsResponseFeedbackItemLinksItemMethod = "HEAD"
)

func NewListFeedbackCampaignsResponseFeedbackItemLinksItemMethodFromString(s string) (ListFeedbackCampaignsResponseFeedbackItemLinksItemMethod, error) {
	switch s {
	case "GET":
		return ListFeedbackCampaignsResponseFeedbackItemLinksItemMethodGet, nil
	case "POST":
		return ListFeedbackCampaignsResponseFeedbackItemLinksItemMethodPost, nil
	case "PUT":
		return ListFeedbackCampaignsResponseFeedbackItemLinksItemMethodPut, nil
	case "PATCH":
		return ListFeedbackCampaignsResponseFeedbackItemLinksItemMethodPatch, nil
	case "DELETE":
		return ListFeedbackCampaignsResponseFeedbackItemLinksItemMethodDelete, nil
	case "OPTIONS":
		return ListFeedbackCampaignsResponseFeedbackItemLinksItemMethodOptions, nil
	case "HEAD":
		return ListFeedbackCampaignsResponseFeedbackItemLinksItemMethodHead, nil
	}
	var t ListFeedbackCampaignsResponseFeedbackItemLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListFeedbackCampaignsResponseFeedbackItemLinksItemMethod) Ptr() *ListFeedbackCampaignsResponseFeedbackItemLinksItemMethod {
	return &l
}

// The source of the feedback.
type ListFeedbackCampaignsResponseFeedbackItemSource string

const (
	ListFeedbackCampaignsResponseFeedbackItemSourceAPI     ListFeedbackCampaignsResponseFeedbackItemSource = "api"
	ListFeedbackCampaignsResponseFeedbackItemSourceEmail   ListFeedbackCampaignsResponseFeedbackItemSource = "email"
	ListFeedbackCampaignsResponseFeedbackItemSourceSms     ListFeedbackCampaignsResponseFeedbackItemSource = "sms"
	ListFeedbackCampaignsResponseFeedbackItemSourceWeb     ListFeedbackCampaignsResponseFeedbackItemSource = "web"
	ListFeedbackCampaignsResponseFeedbackItemSourceIos     ListFeedbackCampaignsResponseFeedbackItemSource = "ios"
	ListFeedbackCampaignsResponseFeedbackItemSourceAndroid ListFeedbackCampaignsResponseFeedbackItemSource = "android"
)

func NewListFeedbackCampaignsResponseFeedbackItemSourceFromString(s string) (ListFeedbackCampaignsResponseFeedbackItemSource, error) {
	switch s {
	case "api":
		return ListFeedbackCampaignsResponseFeedbackItemSourceAPI, nil
	case "email":
		return ListFeedbackCampaignsResponseFeedbackItemSourceEmail, nil
	case "sms":
		return ListFeedbackCampaignsResponseFeedbackItemSourceSms, nil
	case "web":
		return ListFeedbackCampaignsResponseFeedbackItemSourceWeb, nil
	case "ios":
		return ListFeedbackCampaignsResponseFeedbackItemSourceIos, nil
	case "android":
		return ListFeedbackCampaignsResponseFeedbackItemSourceAndroid, nil
	}
	var t ListFeedbackCampaignsResponseFeedbackItemSource
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListFeedbackCampaignsResponseFeedbackItemSource) Ptr() *ListFeedbackCampaignsResponseFeedbackItemSource {
	return &l
}

var (
	listFeedbackCampaignsResponseLinksItemFieldHref         = big.NewInt(1 << 0)
	listFeedbackCampaignsResponseLinksItemFieldMethod       = big.NewInt(1 << 1)
	listFeedbackCampaignsResponseLinksItemFieldRel          = big.NewInt(1 << 2)
	listFeedbackCampaignsResponseLinksItemFieldSchema       = big.NewInt(1 << 3)
	listFeedbackCampaignsResponseLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type ListFeedbackCampaignsResponseLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *ListFeedbackCampaignsResponseLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (l *ListFeedbackCampaignsResponseLinksItem) GetHref() *string {
	if l == nil {
		return nil
	}
	return l.Href
}

func (l *ListFeedbackCampaignsResponseLinksItem) GetMethod() *ListFeedbackCampaignsResponseLinksItemMethod {
	if l == nil {
		return nil
	}
	return l.Method
}

func (l *ListFeedbackCampaignsResponseLinksItem) GetRel() *string {
	if l == nil {
		return nil
	}
	return l.Rel
}

func (l *ListFeedbackCampaignsResponseLinksItem) GetSchema() *string {
	if l == nil {
		return nil
	}
	return l.Schema
}

func (l *ListFeedbackCampaignsResponseLinksItem) GetTargetSchema() *string {
	if l == nil {
		return nil
	}
	return l.TargetSchema
}

func (l *ListFeedbackCampaignsResponseLinksItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListFeedbackCampaignsResponseLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFeedbackCampaignsResponseLinksItem) SetHref(href *string) {
	l.Href = href
	l.require(listFeedbackCampaignsResponseLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFeedbackCampaignsResponseLinksItem) SetMethod(method *ListFeedbackCampaignsResponseLinksItemMethod) {
	l.Method = method
	l.require(listFeedbackCampaignsResponseLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFeedbackCampaignsResponseLinksItem) SetRel(rel *string) {
	l.Rel = rel
	l.require(listFeedbackCampaignsResponseLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFeedbackCampaignsResponseLinksItem) SetSchema(schema *string) {
	l.Schema = schema
	l.require(listFeedbackCampaignsResponseLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListFeedbackCampaignsResponseLinksItem) SetTargetSchema(targetSchema *string) {
	l.TargetSchema = targetSchema
	l.require(listFeedbackCampaignsResponseLinksItemFieldTargetSchema)
}

func (l *ListFeedbackCampaignsResponseLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListFeedbackCampaignsResponseLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListFeedbackCampaignsResponseLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListFeedbackCampaignsResponseLinksItem) MarshalJSON() ([]byte, error) {
	type embed ListFeedbackCampaignsResponseLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListFeedbackCampaignsResponseLinksItem) String() string {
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
type ListFeedbackCampaignsResponseLinksItemMethod string

const (
	ListFeedbackCampaignsResponseLinksItemMethodGet     ListFeedbackCampaignsResponseLinksItemMethod = "GET"
	ListFeedbackCampaignsResponseLinksItemMethodPost    ListFeedbackCampaignsResponseLinksItemMethod = "POST"
	ListFeedbackCampaignsResponseLinksItemMethodPut     ListFeedbackCampaignsResponseLinksItemMethod = "PUT"
	ListFeedbackCampaignsResponseLinksItemMethodPatch   ListFeedbackCampaignsResponseLinksItemMethod = "PATCH"
	ListFeedbackCampaignsResponseLinksItemMethodDelete  ListFeedbackCampaignsResponseLinksItemMethod = "DELETE"
	ListFeedbackCampaignsResponseLinksItemMethodOptions ListFeedbackCampaignsResponseLinksItemMethod = "OPTIONS"
	ListFeedbackCampaignsResponseLinksItemMethodHead    ListFeedbackCampaignsResponseLinksItemMethod = "HEAD"
)

func NewListFeedbackCampaignsResponseLinksItemMethodFromString(s string) (ListFeedbackCampaignsResponseLinksItemMethod, error) {
	switch s {
	case "GET":
		return ListFeedbackCampaignsResponseLinksItemMethodGet, nil
	case "POST":
		return ListFeedbackCampaignsResponseLinksItemMethodPost, nil
	case "PUT":
		return ListFeedbackCampaignsResponseLinksItemMethodPut, nil
	case "PATCH":
		return ListFeedbackCampaignsResponseLinksItemMethodPatch, nil
	case "DELETE":
		return ListFeedbackCampaignsResponseLinksItemMethodDelete, nil
	case "OPTIONS":
		return ListFeedbackCampaignsResponseLinksItemMethodOptions, nil
	case "HEAD":
		return ListFeedbackCampaignsResponseLinksItemMethodHead, nil
	}
	var t ListFeedbackCampaignsResponseLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListFeedbackCampaignsResponseLinksItemMethod) Ptr() *ListFeedbackCampaignsResponseLinksItemMethod {
	return &l
}

var (
	listSendChecklistCampaignsResponseFieldLinks   = big.NewInt(1 << 0)
	listSendChecklistCampaignsResponseFieldIsReady = big.NewInt(1 << 1)
	listSendChecklistCampaignsResponseFieldItems   = big.NewInt(1 << 2)
)

// The send checklist for the campaign.
type ListSendChecklistCampaignsResponse struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*ListSendChecklistCampaignsResponseLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// Whether the campaign is ready to send.
	IsReady *bool `json:"is_ready,omitempty" url:"is_ready,omitempty"`
	// A list of feedback items to review before sending your campaign.
	Items []*ListSendChecklistCampaignsResponseItemsItem `json:"items,omitempty" url:"items,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListSendChecklistCampaignsResponse) GetLinks() []*ListSendChecklistCampaignsResponseLinksItem {
	if l == nil {
		return nil
	}
	return l.Links
}

func (l *ListSendChecklistCampaignsResponse) GetIsReady() *bool {
	if l == nil {
		return nil
	}
	return l.IsReady
}

func (l *ListSendChecklistCampaignsResponse) GetItems() []*ListSendChecklistCampaignsResponseItemsItem {
	if l == nil {
		return nil
	}
	return l.Items
}

func (l *ListSendChecklistCampaignsResponse) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListSendChecklistCampaignsResponse) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListSendChecklistCampaignsResponse) SetLinks(links []*ListSendChecklistCampaignsResponseLinksItem) {
	l.Links = links
	l.require(listSendChecklistCampaignsResponseFieldLinks)
}

// SetIsReady sets the IsReady field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListSendChecklistCampaignsResponse) SetIsReady(isReady *bool) {
	l.IsReady = isReady
	l.require(listSendChecklistCampaignsResponseFieldIsReady)
}

// SetItems sets the Items field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListSendChecklistCampaignsResponse) SetItems(items []*ListSendChecklistCampaignsResponseItemsItem) {
	l.Items = items
	l.require(listSendChecklistCampaignsResponseFieldItems)
}

func (l *ListSendChecklistCampaignsResponse) UnmarshalJSON(data []byte) error {
	type unmarshaler ListSendChecklistCampaignsResponse
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListSendChecklistCampaignsResponse(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListSendChecklistCampaignsResponse) MarshalJSON() ([]byte, error) {
	type embed ListSendChecklistCampaignsResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListSendChecklistCampaignsResponse) String() string {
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
	listSendChecklistCampaignsResponseItemsItemFieldDetails = big.NewInt(1 << 0)
	listSendChecklistCampaignsResponseItemsItemFieldHeading = big.NewInt(1 << 1)
	listSendChecklistCampaignsResponseItemsItemFieldID      = big.NewInt(1 << 2)
	listSendChecklistCampaignsResponseItemsItemFieldType    = big.NewInt(1 << 3)
)

type ListSendChecklistCampaignsResponseItemsItem struct {
	// Details about the specific feedback item.
	Details *string `json:"details,omitempty" url:"details,omitempty"`
	// The heading for the specific item.
	Heading *string `json:"heading,omitempty" url:"heading,omitempty"`
	// The ID for the specific item.
	ID *int `json:"id,omitempty" url:"id,omitempty"`
	// The item type.
	Type *ListSendChecklistCampaignsResponseItemsItemType `json:"type,omitempty" url:"type,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListSendChecklistCampaignsResponseItemsItem) GetDetails() *string {
	if l == nil {
		return nil
	}
	return l.Details
}

func (l *ListSendChecklistCampaignsResponseItemsItem) GetHeading() *string {
	if l == nil {
		return nil
	}
	return l.Heading
}

func (l *ListSendChecklistCampaignsResponseItemsItem) GetID() *int {
	if l == nil {
		return nil
	}
	return l.ID
}

func (l *ListSendChecklistCampaignsResponseItemsItem) GetType() *ListSendChecklistCampaignsResponseItemsItemType {
	if l == nil {
		return nil
	}
	return l.Type
}

func (l *ListSendChecklistCampaignsResponseItemsItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListSendChecklistCampaignsResponseItemsItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetDetails sets the Details field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListSendChecklistCampaignsResponseItemsItem) SetDetails(details *string) {
	l.Details = details
	l.require(listSendChecklistCampaignsResponseItemsItemFieldDetails)
}

// SetHeading sets the Heading field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListSendChecklistCampaignsResponseItemsItem) SetHeading(heading *string) {
	l.Heading = heading
	l.require(listSendChecklistCampaignsResponseItemsItemFieldHeading)
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListSendChecklistCampaignsResponseItemsItem) SetID(id *int) {
	l.ID = id
	l.require(listSendChecklistCampaignsResponseItemsItemFieldID)
}

// SetType sets the Type field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListSendChecklistCampaignsResponseItemsItem) SetType(type_ *ListSendChecklistCampaignsResponseItemsItemType) {
	l.Type = type_
	l.require(listSendChecklistCampaignsResponseItemsItemFieldType)
}

func (l *ListSendChecklistCampaignsResponseItemsItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListSendChecklistCampaignsResponseItemsItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListSendChecklistCampaignsResponseItemsItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListSendChecklistCampaignsResponseItemsItem) MarshalJSON() ([]byte, error) {
	type embed ListSendChecklistCampaignsResponseItemsItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListSendChecklistCampaignsResponseItemsItem) String() string {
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

// The item type.
type ListSendChecklistCampaignsResponseItemsItemType string

const (
	ListSendChecklistCampaignsResponseItemsItemTypeSuccess ListSendChecklistCampaignsResponseItemsItemType = "success"
	ListSendChecklistCampaignsResponseItemsItemTypeWarning ListSendChecklistCampaignsResponseItemsItemType = "warning"
	ListSendChecklistCampaignsResponseItemsItemTypeError   ListSendChecklistCampaignsResponseItemsItemType = "error"
)

func NewListSendChecklistCampaignsResponseItemsItemTypeFromString(s string) (ListSendChecklistCampaignsResponseItemsItemType, error) {
	switch s {
	case "success":
		return ListSendChecklistCampaignsResponseItemsItemTypeSuccess, nil
	case "warning":
		return ListSendChecklistCampaignsResponseItemsItemTypeWarning, nil
	case "error":
		return ListSendChecklistCampaignsResponseItemsItemTypeError, nil
	}
	var t ListSendChecklistCampaignsResponseItemsItemType
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListSendChecklistCampaignsResponseItemsItemType) Ptr() *ListSendChecklistCampaignsResponseItemsItemType {
	return &l
}

var (
	listSendChecklistCampaignsResponseLinksItemFieldHref         = big.NewInt(1 << 0)
	listSendChecklistCampaignsResponseLinksItemFieldMethod       = big.NewInt(1 << 1)
	listSendChecklistCampaignsResponseLinksItemFieldRel          = big.NewInt(1 << 2)
	listSendChecklistCampaignsResponseLinksItemFieldSchema       = big.NewInt(1 << 3)
	listSendChecklistCampaignsResponseLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type ListSendChecklistCampaignsResponseLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *ListSendChecklistCampaignsResponseLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (l *ListSendChecklistCampaignsResponseLinksItem) GetHref() *string {
	if l == nil {
		return nil
	}
	return l.Href
}

func (l *ListSendChecklistCampaignsResponseLinksItem) GetMethod() *ListSendChecklistCampaignsResponseLinksItemMethod {
	if l == nil {
		return nil
	}
	return l.Method
}

func (l *ListSendChecklistCampaignsResponseLinksItem) GetRel() *string {
	if l == nil {
		return nil
	}
	return l.Rel
}

func (l *ListSendChecklistCampaignsResponseLinksItem) GetSchema() *string {
	if l == nil {
		return nil
	}
	return l.Schema
}

func (l *ListSendChecklistCampaignsResponseLinksItem) GetTargetSchema() *string {
	if l == nil {
		return nil
	}
	return l.TargetSchema
}

func (l *ListSendChecklistCampaignsResponseLinksItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListSendChecklistCampaignsResponseLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListSendChecklistCampaignsResponseLinksItem) SetHref(href *string) {
	l.Href = href
	l.require(listSendChecklistCampaignsResponseLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListSendChecklistCampaignsResponseLinksItem) SetMethod(method *ListSendChecklistCampaignsResponseLinksItemMethod) {
	l.Method = method
	l.require(listSendChecklistCampaignsResponseLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListSendChecklistCampaignsResponseLinksItem) SetRel(rel *string) {
	l.Rel = rel
	l.require(listSendChecklistCampaignsResponseLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListSendChecklistCampaignsResponseLinksItem) SetSchema(schema *string) {
	l.Schema = schema
	l.require(listSendChecklistCampaignsResponseLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListSendChecklistCampaignsResponseLinksItem) SetTargetSchema(targetSchema *string) {
	l.TargetSchema = targetSchema
	l.require(listSendChecklistCampaignsResponseLinksItemFieldTargetSchema)
}

func (l *ListSendChecklistCampaignsResponseLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListSendChecklistCampaignsResponseLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListSendChecklistCampaignsResponseLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListSendChecklistCampaignsResponseLinksItem) MarshalJSON() ([]byte, error) {
	type embed ListSendChecklistCampaignsResponseLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListSendChecklistCampaignsResponseLinksItem) String() string {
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
type ListSendChecklistCampaignsResponseLinksItemMethod string

const (
	ListSendChecklistCampaignsResponseLinksItemMethodGet     ListSendChecklistCampaignsResponseLinksItemMethod = "GET"
	ListSendChecklistCampaignsResponseLinksItemMethodPost    ListSendChecklistCampaignsResponseLinksItemMethod = "POST"
	ListSendChecklistCampaignsResponseLinksItemMethodPut     ListSendChecklistCampaignsResponseLinksItemMethod = "PUT"
	ListSendChecklistCampaignsResponseLinksItemMethodPatch   ListSendChecklistCampaignsResponseLinksItemMethod = "PATCH"
	ListSendChecklistCampaignsResponseLinksItemMethodDelete  ListSendChecklistCampaignsResponseLinksItemMethod = "DELETE"
	ListSendChecklistCampaignsResponseLinksItemMethodOptions ListSendChecklistCampaignsResponseLinksItemMethod = "OPTIONS"
	ListSendChecklistCampaignsResponseLinksItemMethodHead    ListSendChecklistCampaignsResponseLinksItemMethod = "HEAD"
)

func NewListSendChecklistCampaignsResponseLinksItemMethodFromString(s string) (ListSendChecklistCampaignsResponseLinksItemMethod, error) {
	switch s {
	case "GET":
		return ListSendChecklistCampaignsResponseLinksItemMethodGet, nil
	case "POST":
		return ListSendChecklistCampaignsResponseLinksItemMethodPost, nil
	case "PUT":
		return ListSendChecklistCampaignsResponseLinksItemMethodPut, nil
	case "PATCH":
		return ListSendChecklistCampaignsResponseLinksItemMethodPatch, nil
	case "DELETE":
		return ListSendChecklistCampaignsResponseLinksItemMethodDelete, nil
	case "OPTIONS":
		return ListSendChecklistCampaignsResponseLinksItemMethodOptions, nil
	case "HEAD":
		return ListSendChecklistCampaignsResponseLinksItemMethodHead, nil
	}
	var t ListSendChecklistCampaignsResponseLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListSendChecklistCampaignsResponseLinksItemMethod) Ptr() *ListSendChecklistCampaignsResponseLinksItemMethod {
	return &l
}

var (
	updateCampaignsRequestRecipientsFieldListID      = big.NewInt(1 << 0)
	updateCampaignsRequestRecipientsFieldSegmentOpts = big.NewInt(1 << 1)
	updateCampaignsRequestRecipientsFieldSegments    = big.NewInt(1 << 2)
)

// List settings for the campaign.
type UpdateCampaignsRequestRecipients struct {
	// The unique list id.
	ListID *string `json:"list_id,omitempty" url:"list_id,omitempty"`
	// An object representing all segmentation options. This object should contain a `saved_segment_id` to use an existing segment, or you can create a new segment by including both `match` and `conditions` options.
	SegmentOpts *UpdateCampaignsRequestRecipientsSegmentOpts `json:"segment_opts,omitempty" url:"segment_opts,omitempty"`
	// The target and excluded segments for the campaign. A list you leave out keeps its current segments, unless `list_id` changes in the same request, which clears both. A GET response can be sent back with either `segments` or `segment_opts` edited: the one sent back unchanged is not written. Changing both in one request returns an error. A `segment_opts` change describes one target, so it replaces every current target and keeps the exclusions, except an exclusion of the new target, which is removed. Up to 10 segments in each list.
	Segments *UpdateCampaignsRequestRecipientsSegments `json:"segments,omitempty" url:"segments,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (u *UpdateCampaignsRequestRecipients) GetListID() *string {
	if u == nil {
		return nil
	}
	return u.ListID
}

func (u *UpdateCampaignsRequestRecipients) GetSegmentOpts() *UpdateCampaignsRequestRecipientsSegmentOpts {
	if u == nil {
		return nil
	}
	return u.SegmentOpts
}

func (u *UpdateCampaignsRequestRecipients) GetSegments() *UpdateCampaignsRequestRecipientsSegments {
	if u == nil {
		return nil
	}
	return u.Segments
}

func (u *UpdateCampaignsRequestRecipients) GetExtraProperties() map[string]interface{} {
	if u == nil {
		return nil
	}
	return u.extraProperties
}

func (u *UpdateCampaignsRequestRecipients) require(field *big.Int) {
	next := new(big.Int)
	if u.explicitFields != nil {
		next.Set(u.explicitFields)
	}
	next.Or(next, field)
	u.explicitFields = next
}

// SetListID sets the ListID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequestRecipients) SetListID(listID *string) {
	u.ListID = listID
	u.require(updateCampaignsRequestRecipientsFieldListID)
}

// SetSegmentOpts sets the SegmentOpts field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequestRecipients) SetSegmentOpts(segmentOpts *UpdateCampaignsRequestRecipientsSegmentOpts) {
	u.SegmentOpts = segmentOpts
	u.require(updateCampaignsRequestRecipientsFieldSegmentOpts)
}

// SetSegments sets the Segments field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequestRecipients) SetSegments(segments *UpdateCampaignsRequestRecipientsSegments) {
	u.Segments = segments
	u.require(updateCampaignsRequestRecipientsFieldSegments)
}

func (u *UpdateCampaignsRequestRecipients) UnmarshalJSON(data []byte) error {
	type unmarshaler UpdateCampaignsRequestRecipients
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*u = UpdateCampaignsRequestRecipients(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *u)
	if err != nil {
		return err
	}
	u.extraProperties = extraProperties
	u.rawJSON = json.RawMessage(data)
	return nil
}

func (u *UpdateCampaignsRequestRecipients) MarshalJSON() ([]byte, error) {
	type embed UpdateCampaignsRequestRecipients
	var marshaler = struct {
		embed
	}{
		embed: embed(*u),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, u.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (u *UpdateCampaignsRequestRecipients) String() string {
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
	updateCampaignsRequestRecipientsSegmentOptsFieldConditions        = big.NewInt(1 << 0)
	updateCampaignsRequestRecipientsSegmentOptsFieldMatch             = big.NewInt(1 << 1)
	updateCampaignsRequestRecipientsSegmentOptsFieldPrebuiltSegmentID = big.NewInt(1 << 2)
	updateCampaignsRequestRecipientsSegmentOptsFieldSavedSegmentID    = big.NewInt(1 << 3)
)

// An object representing all segmentation options. This object should contain a `saved_segment_id` to use an existing segment, or you can create a new segment by including both `match` and `conditions` options.
type UpdateCampaignsRequestRecipientsSegmentOpts struct {
	Conditions *SegmentType `json:"conditions,omitempty" url:"conditions,omitempty"`
	// Segment match type.
	Match *UpdateCampaignsRequestRecipientsSegmentOptsMatch `json:"match,omitempty" url:"match,omitempty"`
	// The prebuilt segment id, if a prebuilt segment has been designated for this campaign.
	PrebuiltSegmentID *string `json:"prebuilt_segment_id,omitempty" url:"prebuilt_segment_id,omitempty"`
	// The id for an existing saved segment.
	SavedSegmentID *UpdateCampaignsRequestRecipientsSegmentOptsSavedSegmentID `json:"saved_segment_id,omitempty" url:"saved_segment_id,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (u *UpdateCampaignsRequestRecipientsSegmentOpts) GetConditions() *SegmentType {
	if u == nil {
		return nil
	}
	return u.Conditions
}

func (u *UpdateCampaignsRequestRecipientsSegmentOpts) GetMatch() *UpdateCampaignsRequestRecipientsSegmentOptsMatch {
	if u == nil {
		return nil
	}
	return u.Match
}

func (u *UpdateCampaignsRequestRecipientsSegmentOpts) GetPrebuiltSegmentID() *string {
	if u == nil {
		return nil
	}
	return u.PrebuiltSegmentID
}

func (u *UpdateCampaignsRequestRecipientsSegmentOpts) GetSavedSegmentID() *UpdateCampaignsRequestRecipientsSegmentOptsSavedSegmentID {
	if u == nil {
		return nil
	}
	return u.SavedSegmentID
}

func (u *UpdateCampaignsRequestRecipientsSegmentOpts) GetExtraProperties() map[string]interface{} {
	if u == nil {
		return nil
	}
	return u.extraProperties
}

func (u *UpdateCampaignsRequestRecipientsSegmentOpts) require(field *big.Int) {
	next := new(big.Int)
	if u.explicitFields != nil {
		next.Set(u.explicitFields)
	}
	next.Or(next, field)
	u.explicitFields = next
}

// SetConditions sets the Conditions field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequestRecipientsSegmentOpts) SetConditions(conditions *SegmentType) {
	u.Conditions = conditions
	u.require(updateCampaignsRequestRecipientsSegmentOptsFieldConditions)
}

// SetMatch sets the Match field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequestRecipientsSegmentOpts) SetMatch(match *UpdateCampaignsRequestRecipientsSegmentOptsMatch) {
	u.Match = match
	u.require(updateCampaignsRequestRecipientsSegmentOptsFieldMatch)
}

// SetPrebuiltSegmentID sets the PrebuiltSegmentID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequestRecipientsSegmentOpts) SetPrebuiltSegmentID(prebuiltSegmentID *string) {
	u.PrebuiltSegmentID = prebuiltSegmentID
	u.require(updateCampaignsRequestRecipientsSegmentOptsFieldPrebuiltSegmentID)
}

// SetSavedSegmentID sets the SavedSegmentID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequestRecipientsSegmentOpts) SetSavedSegmentID(savedSegmentID *UpdateCampaignsRequestRecipientsSegmentOptsSavedSegmentID) {
	u.SavedSegmentID = savedSegmentID
	u.require(updateCampaignsRequestRecipientsSegmentOptsFieldSavedSegmentID)
}

func (u *UpdateCampaignsRequestRecipientsSegmentOpts) UnmarshalJSON(data []byte) error {
	type unmarshaler UpdateCampaignsRequestRecipientsSegmentOpts
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*u = UpdateCampaignsRequestRecipientsSegmentOpts(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *u)
	if err != nil {
		return err
	}
	u.extraProperties = extraProperties
	u.rawJSON = json.RawMessage(data)
	return nil
}

func (u *UpdateCampaignsRequestRecipientsSegmentOpts) MarshalJSON() ([]byte, error) {
	type embed UpdateCampaignsRequestRecipientsSegmentOpts
	var marshaler = struct {
		embed
	}{
		embed: embed(*u),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, u.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (u *UpdateCampaignsRequestRecipientsSegmentOpts) String() string {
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

// Segment match type.
type UpdateCampaignsRequestRecipientsSegmentOptsMatch string

const (
	UpdateCampaignsRequestRecipientsSegmentOptsMatchAny UpdateCampaignsRequestRecipientsSegmentOptsMatch = "any"
	UpdateCampaignsRequestRecipientsSegmentOptsMatchAll UpdateCampaignsRequestRecipientsSegmentOptsMatch = "all"
)

func NewUpdateCampaignsRequestRecipientsSegmentOptsMatchFromString(s string) (UpdateCampaignsRequestRecipientsSegmentOptsMatch, error) {
	switch s {
	case "any":
		return UpdateCampaignsRequestRecipientsSegmentOptsMatchAny, nil
	case "all":
		return UpdateCampaignsRequestRecipientsSegmentOptsMatchAll, nil
	}
	var t UpdateCampaignsRequestRecipientsSegmentOptsMatch
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (u UpdateCampaignsRequestRecipientsSegmentOptsMatch) Ptr() *UpdateCampaignsRequestRecipientsSegmentOptsMatch {
	return &u
}

// The id for an existing saved segment.
type UpdateCampaignsRequestRecipientsSegmentOptsSavedSegmentID struct {
	Integer int
	String  string

	typ string
}

func (u *UpdateCampaignsRequestRecipientsSegmentOptsSavedSegmentID) GetInteger() int {
	if u == nil {
		return 0
	}
	return u.Integer
}

func (u *UpdateCampaignsRequestRecipientsSegmentOptsSavedSegmentID) GetString() string {
	if u == nil {
		return ""
	}
	return u.String
}

func (u *UpdateCampaignsRequestRecipientsSegmentOptsSavedSegmentID) UnmarshalJSON(data []byte) error {
	var valueInteger int
	if err := json.Unmarshal(data, &valueInteger); err == nil {
		u.typ = "Integer"
		u.Integer = valueInteger
		return nil
	}
	var valueString string
	if err := json.Unmarshal(data, &valueString); err == nil {
		u.typ = "String"
		u.String = valueString
		return nil
	}
	return fmt.Errorf("%s cannot be deserialized as a %T", data, u)
}

func (u UpdateCampaignsRequestRecipientsSegmentOptsSavedSegmentID) MarshalJSON() ([]byte, error) {
	if u.typ == "Integer" || u.Integer != 0 {
		return json.Marshal(u.Integer)
	}
	if u.typ == "String" || u.String != "" {
		return json.Marshal(u.String)
	}
	return nil, fmt.Errorf("type %T does not include a non-empty union type", u)
}

type UpdateCampaignsRequestRecipientsSegmentOptsSavedSegmentIDVisitor interface {
	VisitInteger(int) error
	VisitString(string) error
}

func (u *UpdateCampaignsRequestRecipientsSegmentOptsSavedSegmentID) Accept(visitor UpdateCampaignsRequestRecipientsSegmentOptsSavedSegmentIDVisitor) error {
	if u.typ == "Integer" || u.Integer != 0 {
		return visitor.VisitInteger(u.Integer)
	}
	if u.typ == "String" || u.String != "" {
		return visitor.VisitString(u.String)
	}
	return fmt.Errorf("type %T does not include a non-empty union type", u)
}

var (
	updateCampaignsRequestRecipientsSegmentsFieldExcluded = big.NewInt(1 << 0)
	updateCampaignsRequestRecipientsSegmentsFieldTargets  = big.NewInt(1 << 1)
)

// The target and excluded segments for the campaign. A list you leave out keeps its current segments, unless `list_id` changes in the same request, which clears both. A GET response can be sent back with either `segments` or `segment_opts` edited: the one sent back unchanged is not written. Changing both in one request returns an error. A `segment_opts` change describes one target, so it replaces every current target and keeps the exclusions, except an exclusion of the new target, which is removed. Up to 10 segments in each list.
type UpdateCampaignsRequestRecipientsSegments struct {
	// Segments whose contacts are excluded. At most 10.
	Excluded []any `json:"excluded,omitempty" url:"excluded,omitempty"`
	// Segments to send to. At most 10.
	Targets []any `json:"targets,omitempty" url:"targets,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (u *UpdateCampaignsRequestRecipientsSegments) GetExcluded() []any {
	if u == nil {
		return nil
	}
	return u.Excluded
}

func (u *UpdateCampaignsRequestRecipientsSegments) GetTargets() []any {
	if u == nil {
		return nil
	}
	return u.Targets
}

func (u *UpdateCampaignsRequestRecipientsSegments) GetExtraProperties() map[string]interface{} {
	if u == nil {
		return nil
	}
	return u.extraProperties
}

func (u *UpdateCampaignsRequestRecipientsSegments) require(field *big.Int) {
	next := new(big.Int)
	if u.explicitFields != nil {
		next.Set(u.explicitFields)
	}
	next.Or(next, field)
	u.explicitFields = next
}

// SetExcluded sets the Excluded field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequestRecipientsSegments) SetExcluded(excluded []any) {
	u.Excluded = excluded
	u.require(updateCampaignsRequestRecipientsSegmentsFieldExcluded)
}

// SetTargets sets the Targets field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequestRecipientsSegments) SetTargets(targets []any) {
	u.Targets = targets
	u.require(updateCampaignsRequestRecipientsSegmentsFieldTargets)
}

func (u *UpdateCampaignsRequestRecipientsSegments) UnmarshalJSON(data []byte) error {
	type unmarshaler UpdateCampaignsRequestRecipientsSegments
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*u = UpdateCampaignsRequestRecipientsSegments(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *u)
	if err != nil {
		return err
	}
	u.extraProperties = extraProperties
	u.rawJSON = json.RawMessage(data)
	return nil
}

func (u *UpdateCampaignsRequestRecipientsSegments) MarshalJSON() ([]byte, error) {
	type embed UpdateCampaignsRequestRecipientsSegments
	var marshaler = struct {
		embed
	}{
		embed: embed(*u),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, u.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (u *UpdateCampaignsRequestRecipientsSegments) String() string {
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
	updateCampaignsRequestRssOptsFieldConstrainRssImg = big.NewInt(1 << 0)
	updateCampaignsRequestRssOptsFieldFeedURL         = big.NewInt(1 << 1)
	updateCampaignsRequestRssOptsFieldFrequency       = big.NewInt(1 << 2)
	updateCampaignsRequestRssOptsFieldSchedule        = big.NewInt(1 << 3)
)

// [RSS](https://mailchimp.com/help/share-your-blog-posts-with-mailchimp/) options for a campaign.
type UpdateCampaignsRequestRssOpts struct {
	// Whether to add CSS to images in the RSS feed to constrain their width in campaigns.
	ConstrainRssImg *bool `json:"constrain_rss_img,omitempty" url:"constrain_rss_img,omitempty"`
	// The URL for the RSS feed.
	FeedURL *string `json:"feed_url,omitempty" url:"feed_url,omitempty"`
	// The frequency of the RSS Campaign.
	Frequency *UpdateCampaignsRequestRssOptsFrequency `json:"frequency,omitempty" url:"frequency,omitempty"`
	// The schedule for sending the RSS Campaign.
	Schedule *UpdateCampaignsRequestRssOptsSchedule `json:"schedule,omitempty" url:"schedule,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (u *UpdateCampaignsRequestRssOpts) GetConstrainRssImg() *bool {
	if u == nil {
		return nil
	}
	return u.ConstrainRssImg
}

func (u *UpdateCampaignsRequestRssOpts) GetFeedURL() *string {
	if u == nil {
		return nil
	}
	return u.FeedURL
}

func (u *UpdateCampaignsRequestRssOpts) GetFrequency() *UpdateCampaignsRequestRssOptsFrequency {
	if u == nil {
		return nil
	}
	return u.Frequency
}

func (u *UpdateCampaignsRequestRssOpts) GetSchedule() *UpdateCampaignsRequestRssOptsSchedule {
	if u == nil {
		return nil
	}
	return u.Schedule
}

func (u *UpdateCampaignsRequestRssOpts) GetExtraProperties() map[string]interface{} {
	if u == nil {
		return nil
	}
	return u.extraProperties
}

func (u *UpdateCampaignsRequestRssOpts) require(field *big.Int) {
	next := new(big.Int)
	if u.explicitFields != nil {
		next.Set(u.explicitFields)
	}
	next.Or(next, field)
	u.explicitFields = next
}

// SetConstrainRssImg sets the ConstrainRssImg field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequestRssOpts) SetConstrainRssImg(constrainRssImg *bool) {
	u.ConstrainRssImg = constrainRssImg
	u.require(updateCampaignsRequestRssOptsFieldConstrainRssImg)
}

// SetFeedURL sets the FeedURL field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequestRssOpts) SetFeedURL(feedURL *string) {
	u.FeedURL = feedURL
	u.require(updateCampaignsRequestRssOptsFieldFeedURL)
}

// SetFrequency sets the Frequency field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequestRssOpts) SetFrequency(frequency *UpdateCampaignsRequestRssOptsFrequency) {
	u.Frequency = frequency
	u.require(updateCampaignsRequestRssOptsFieldFrequency)
}

// SetSchedule sets the Schedule field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequestRssOpts) SetSchedule(schedule *UpdateCampaignsRequestRssOptsSchedule) {
	u.Schedule = schedule
	u.require(updateCampaignsRequestRssOptsFieldSchedule)
}

func (u *UpdateCampaignsRequestRssOpts) UnmarshalJSON(data []byte) error {
	type unmarshaler UpdateCampaignsRequestRssOpts
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*u = UpdateCampaignsRequestRssOpts(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *u)
	if err != nil {
		return err
	}
	u.extraProperties = extraProperties
	u.rawJSON = json.RawMessage(data)
	return nil
}

func (u *UpdateCampaignsRequestRssOpts) MarshalJSON() ([]byte, error) {
	type embed UpdateCampaignsRequestRssOpts
	var marshaler = struct {
		embed
	}{
		embed: embed(*u),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, u.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (u *UpdateCampaignsRequestRssOpts) String() string {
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

// The frequency of the RSS Campaign.
type UpdateCampaignsRequestRssOptsFrequency string

const (
	UpdateCampaignsRequestRssOptsFrequencyDaily   UpdateCampaignsRequestRssOptsFrequency = "daily"
	UpdateCampaignsRequestRssOptsFrequencyWeekly  UpdateCampaignsRequestRssOptsFrequency = "weekly"
	UpdateCampaignsRequestRssOptsFrequencyMonthly UpdateCampaignsRequestRssOptsFrequency = "monthly"
)

func NewUpdateCampaignsRequestRssOptsFrequencyFromString(s string) (UpdateCampaignsRequestRssOptsFrequency, error) {
	switch s {
	case "daily":
		return UpdateCampaignsRequestRssOptsFrequencyDaily, nil
	case "weekly":
		return UpdateCampaignsRequestRssOptsFrequencyWeekly, nil
	case "monthly":
		return UpdateCampaignsRequestRssOptsFrequencyMonthly, nil
	}
	var t UpdateCampaignsRequestRssOptsFrequency
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (u UpdateCampaignsRequestRssOptsFrequency) Ptr() *UpdateCampaignsRequestRssOptsFrequency {
	return &u
}

var (
	updateCampaignsRequestRssOptsScheduleFieldDailySend       = big.NewInt(1 << 0)
	updateCampaignsRequestRssOptsScheduleFieldHour            = big.NewInt(1 << 1)
	updateCampaignsRequestRssOptsScheduleFieldMonthlySendDate = big.NewInt(1 << 2)
	updateCampaignsRequestRssOptsScheduleFieldWeeklySendDay   = big.NewInt(1 << 3)
)

// The schedule for sending the RSS Campaign.
type UpdateCampaignsRequestRssOptsSchedule struct {
	// The days of the week to send a daily RSS Campaign.
	DailySend *UpdateCampaignsRequestRssOptsScheduleDailySend `json:"daily_send,omitempty" url:"daily_send,omitempty"`
	// The hour to send the campaign in local time. Acceptable hours are 0-23. For example, '4' would be 4am in [your account's default time zone](https://mailchimp.com/help/set-account-details/).
	Hour *int `json:"hour,omitempty" url:"hour,omitempty"`
	// The day of the month to send a monthly RSS Campaign. Acceptable days are 0-31, where '0' is always the last day of a month. Months with fewer than the selected number of days will not have an RSS campaign sent out that day. For example, RSS Campaigns set to send on the 30th will not go out in February.
	MonthlySendDate *float64 `json:"monthly_send_date,omitempty" url:"monthly_send_date,omitempty"`
	// The day of the week to send a weekly RSS Campaign.
	WeeklySendDay *UpdateCampaignsRequestRssOptsScheduleWeeklySendDay `json:"weekly_send_day,omitempty" url:"weekly_send_day,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (u *UpdateCampaignsRequestRssOptsSchedule) GetDailySend() *UpdateCampaignsRequestRssOptsScheduleDailySend {
	if u == nil {
		return nil
	}
	return u.DailySend
}

func (u *UpdateCampaignsRequestRssOptsSchedule) GetHour() *int {
	if u == nil {
		return nil
	}
	return u.Hour
}

func (u *UpdateCampaignsRequestRssOptsSchedule) GetMonthlySendDate() *float64 {
	if u == nil {
		return nil
	}
	return u.MonthlySendDate
}

func (u *UpdateCampaignsRequestRssOptsSchedule) GetWeeklySendDay() *UpdateCampaignsRequestRssOptsScheduleWeeklySendDay {
	if u == nil {
		return nil
	}
	return u.WeeklySendDay
}

func (u *UpdateCampaignsRequestRssOptsSchedule) GetExtraProperties() map[string]interface{} {
	if u == nil {
		return nil
	}
	return u.extraProperties
}

func (u *UpdateCampaignsRequestRssOptsSchedule) require(field *big.Int) {
	next := new(big.Int)
	if u.explicitFields != nil {
		next.Set(u.explicitFields)
	}
	next.Or(next, field)
	u.explicitFields = next
}

// SetDailySend sets the DailySend field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequestRssOptsSchedule) SetDailySend(dailySend *UpdateCampaignsRequestRssOptsScheduleDailySend) {
	u.DailySend = dailySend
	u.require(updateCampaignsRequestRssOptsScheduleFieldDailySend)
}

// SetHour sets the Hour field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequestRssOptsSchedule) SetHour(hour *int) {
	u.Hour = hour
	u.require(updateCampaignsRequestRssOptsScheduleFieldHour)
}

// SetMonthlySendDate sets the MonthlySendDate field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequestRssOptsSchedule) SetMonthlySendDate(monthlySendDate *float64) {
	u.MonthlySendDate = monthlySendDate
	u.require(updateCampaignsRequestRssOptsScheduleFieldMonthlySendDate)
}

// SetWeeklySendDay sets the WeeklySendDay field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequestRssOptsSchedule) SetWeeklySendDay(weeklySendDay *UpdateCampaignsRequestRssOptsScheduleWeeklySendDay) {
	u.WeeklySendDay = weeklySendDay
	u.require(updateCampaignsRequestRssOptsScheduleFieldWeeklySendDay)
}

func (u *UpdateCampaignsRequestRssOptsSchedule) UnmarshalJSON(data []byte) error {
	type unmarshaler UpdateCampaignsRequestRssOptsSchedule
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*u = UpdateCampaignsRequestRssOptsSchedule(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *u)
	if err != nil {
		return err
	}
	u.extraProperties = extraProperties
	u.rawJSON = json.RawMessage(data)
	return nil
}

func (u *UpdateCampaignsRequestRssOptsSchedule) MarshalJSON() ([]byte, error) {
	type embed UpdateCampaignsRequestRssOptsSchedule
	var marshaler = struct {
		embed
	}{
		embed: embed(*u),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, u.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (u *UpdateCampaignsRequestRssOptsSchedule) String() string {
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
	updateCampaignsRequestRssOptsScheduleDailySendFieldFriday    = big.NewInt(1 << 0)
	updateCampaignsRequestRssOptsScheduleDailySendFieldMonday    = big.NewInt(1 << 1)
	updateCampaignsRequestRssOptsScheduleDailySendFieldSaturday  = big.NewInt(1 << 2)
	updateCampaignsRequestRssOptsScheduleDailySendFieldSunday    = big.NewInt(1 << 3)
	updateCampaignsRequestRssOptsScheduleDailySendFieldThursday  = big.NewInt(1 << 4)
	updateCampaignsRequestRssOptsScheduleDailySendFieldTuesday   = big.NewInt(1 << 5)
	updateCampaignsRequestRssOptsScheduleDailySendFieldWednesday = big.NewInt(1 << 6)
)

// The days of the week to send a daily RSS Campaign.
type UpdateCampaignsRequestRssOptsScheduleDailySend struct {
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

func (u *UpdateCampaignsRequestRssOptsScheduleDailySend) GetFriday() *bool {
	if u == nil {
		return nil
	}
	return u.Friday
}

func (u *UpdateCampaignsRequestRssOptsScheduleDailySend) GetMonday() *bool {
	if u == nil {
		return nil
	}
	return u.Monday
}

func (u *UpdateCampaignsRequestRssOptsScheduleDailySend) GetSaturday() *bool {
	if u == nil {
		return nil
	}
	return u.Saturday
}

func (u *UpdateCampaignsRequestRssOptsScheduleDailySend) GetSunday() *bool {
	if u == nil {
		return nil
	}
	return u.Sunday
}

func (u *UpdateCampaignsRequestRssOptsScheduleDailySend) GetThursday() *bool {
	if u == nil {
		return nil
	}
	return u.Thursday
}

func (u *UpdateCampaignsRequestRssOptsScheduleDailySend) GetTuesday() *bool {
	if u == nil {
		return nil
	}
	return u.Tuesday
}

func (u *UpdateCampaignsRequestRssOptsScheduleDailySend) GetWednesday() *bool {
	if u == nil {
		return nil
	}
	return u.Wednesday
}

func (u *UpdateCampaignsRequestRssOptsScheduleDailySend) GetExtraProperties() map[string]interface{} {
	if u == nil {
		return nil
	}
	return u.extraProperties
}

func (u *UpdateCampaignsRequestRssOptsScheduleDailySend) require(field *big.Int) {
	next := new(big.Int)
	if u.explicitFields != nil {
		next.Set(u.explicitFields)
	}
	next.Or(next, field)
	u.explicitFields = next
}

// SetFriday sets the Friday field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequestRssOptsScheduleDailySend) SetFriday(friday *bool) {
	u.Friday = friday
	u.require(updateCampaignsRequestRssOptsScheduleDailySendFieldFriday)
}

// SetMonday sets the Monday field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequestRssOptsScheduleDailySend) SetMonday(monday *bool) {
	u.Monday = monday
	u.require(updateCampaignsRequestRssOptsScheduleDailySendFieldMonday)
}

// SetSaturday sets the Saturday field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequestRssOptsScheduleDailySend) SetSaturday(saturday *bool) {
	u.Saturday = saturday
	u.require(updateCampaignsRequestRssOptsScheduleDailySendFieldSaturday)
}

// SetSunday sets the Sunday field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequestRssOptsScheduleDailySend) SetSunday(sunday *bool) {
	u.Sunday = sunday
	u.require(updateCampaignsRequestRssOptsScheduleDailySendFieldSunday)
}

// SetThursday sets the Thursday field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequestRssOptsScheduleDailySend) SetThursday(thursday *bool) {
	u.Thursday = thursday
	u.require(updateCampaignsRequestRssOptsScheduleDailySendFieldThursday)
}

// SetTuesday sets the Tuesday field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequestRssOptsScheduleDailySend) SetTuesday(tuesday *bool) {
	u.Tuesday = tuesday
	u.require(updateCampaignsRequestRssOptsScheduleDailySendFieldTuesday)
}

// SetWednesday sets the Wednesday field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequestRssOptsScheduleDailySend) SetWednesday(wednesday *bool) {
	u.Wednesday = wednesday
	u.require(updateCampaignsRequestRssOptsScheduleDailySendFieldWednesday)
}

func (u *UpdateCampaignsRequestRssOptsScheduleDailySend) UnmarshalJSON(data []byte) error {
	type unmarshaler UpdateCampaignsRequestRssOptsScheduleDailySend
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*u = UpdateCampaignsRequestRssOptsScheduleDailySend(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *u)
	if err != nil {
		return err
	}
	u.extraProperties = extraProperties
	u.rawJSON = json.RawMessage(data)
	return nil
}

func (u *UpdateCampaignsRequestRssOptsScheduleDailySend) MarshalJSON() ([]byte, error) {
	type embed UpdateCampaignsRequestRssOptsScheduleDailySend
	var marshaler = struct {
		embed
	}{
		embed: embed(*u),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, u.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (u *UpdateCampaignsRequestRssOptsScheduleDailySend) String() string {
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

// The day of the week to send a weekly RSS Campaign.
type UpdateCampaignsRequestRssOptsScheduleWeeklySendDay string

const (
	UpdateCampaignsRequestRssOptsScheduleWeeklySendDaySunday    UpdateCampaignsRequestRssOptsScheduleWeeklySendDay = "sunday"
	UpdateCampaignsRequestRssOptsScheduleWeeklySendDayMonday    UpdateCampaignsRequestRssOptsScheduleWeeklySendDay = "monday"
	UpdateCampaignsRequestRssOptsScheduleWeeklySendDayTuesday   UpdateCampaignsRequestRssOptsScheduleWeeklySendDay = "tuesday"
	UpdateCampaignsRequestRssOptsScheduleWeeklySendDayWednesday UpdateCampaignsRequestRssOptsScheduleWeeklySendDay = "wednesday"
	UpdateCampaignsRequestRssOptsScheduleWeeklySendDayThursday  UpdateCampaignsRequestRssOptsScheduleWeeklySendDay = "thursday"
	UpdateCampaignsRequestRssOptsScheduleWeeklySendDayFriday    UpdateCampaignsRequestRssOptsScheduleWeeklySendDay = "friday"
	UpdateCampaignsRequestRssOptsScheduleWeeklySendDaySaturday  UpdateCampaignsRequestRssOptsScheduleWeeklySendDay = "saturday"
)

func NewUpdateCampaignsRequestRssOptsScheduleWeeklySendDayFromString(s string) (UpdateCampaignsRequestRssOptsScheduleWeeklySendDay, error) {
	switch s {
	case "sunday":
		return UpdateCampaignsRequestRssOptsScheduleWeeklySendDaySunday, nil
	case "monday":
		return UpdateCampaignsRequestRssOptsScheduleWeeklySendDayMonday, nil
	case "tuesday":
		return UpdateCampaignsRequestRssOptsScheduleWeeklySendDayTuesday, nil
	case "wednesday":
		return UpdateCampaignsRequestRssOptsScheduleWeeklySendDayWednesday, nil
	case "thursday":
		return UpdateCampaignsRequestRssOptsScheduleWeeklySendDayThursday, nil
	case "friday":
		return UpdateCampaignsRequestRssOptsScheduleWeeklySendDayFriday, nil
	case "saturday":
		return UpdateCampaignsRequestRssOptsScheduleWeeklySendDaySaturday, nil
	}
	var t UpdateCampaignsRequestRssOptsScheduleWeeklySendDay
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (u UpdateCampaignsRequestRssOptsScheduleWeeklySendDay) Ptr() *UpdateCampaignsRequestRssOptsScheduleWeeklySendDay {
	return &u
}

var (
	updateCampaignsRequestSettingsFieldAuthenticate    = big.NewInt(1 << 0)
	updateCampaignsRequestSettingsFieldAutoFbPost      = big.NewInt(1 << 1)
	updateCampaignsRequestSettingsFieldAutoFooter      = big.NewInt(1 << 2)
	updateCampaignsRequestSettingsFieldAutoTweet       = big.NewInt(1 << 3)
	updateCampaignsRequestSettingsFieldFbComments      = big.NewInt(1 << 4)
	updateCampaignsRequestSettingsFieldFolderID        = big.NewInt(1 << 5)
	updateCampaignsRequestSettingsFieldFromName        = big.NewInt(1 << 6)
	updateCampaignsRequestSettingsFieldInlineCSS       = big.NewInt(1 << 7)
	updateCampaignsRequestSettingsFieldPreviewText     = big.NewInt(1 << 8)
	updateCampaignsRequestSettingsFieldReplyTo         = big.NewInt(1 << 9)
	updateCampaignsRequestSettingsFieldSubjectLine     = big.NewInt(1 << 10)
	updateCampaignsRequestSettingsFieldTemplateID      = big.NewInt(1 << 11)
	updateCampaignsRequestSettingsFieldTitle           = big.NewInt(1 << 12)
	updateCampaignsRequestSettingsFieldToName          = big.NewInt(1 << 13)
	updateCampaignsRequestSettingsFieldUseConversation = big.NewInt(1 << 14)
)

// The settings for your campaign, including subject, from name, reply-to address, and more.
type UpdateCampaignsRequestSettings struct {
	// Whether Mailchimp [authenticated](https://mailchimp.com/help/about-email-authentication/) the campaign. Defaults to `true`.
	Authenticate *bool `json:"authenticate,omitempty" url:"authenticate,omitempty"`
	// An array of [Facebook](https://mailchimp.com/help/connect-or-disconnect-the-facebook-integration/) page ids to auto-post to.
	AutoFbPost []string `json:"auto_fb_post,omitempty" url:"auto_fb_post,omitempty"`
	// Automatically append Mailchimp's [default footer](https://mailchimp.com/help/about-campaign-footers/) to the campaign.
	AutoFooter *bool `json:"auto_footer,omitempty" url:"auto_footer,omitempty"`
	// Automatically tweet a link to the [campaign archive](https://mailchimp.com/help/about-email-campaign-archives-and-pages/) page when the campaign is sent.
	AutoTweet *bool `json:"auto_tweet,omitempty" url:"auto_tweet,omitempty"`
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
	// The id of the template to use.
	TemplateID *int `json:"template_id,omitempty" url:"template_id,omitempty"`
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

func (u *UpdateCampaignsRequestSettings) GetAuthenticate() *bool {
	if u == nil {
		return nil
	}
	return u.Authenticate
}

func (u *UpdateCampaignsRequestSettings) GetAutoFbPost() []string {
	if u == nil {
		return nil
	}
	return u.AutoFbPost
}

func (u *UpdateCampaignsRequestSettings) GetAutoFooter() *bool {
	if u == nil {
		return nil
	}
	return u.AutoFooter
}

func (u *UpdateCampaignsRequestSettings) GetAutoTweet() *bool {
	if u == nil {
		return nil
	}
	return u.AutoTweet
}

func (u *UpdateCampaignsRequestSettings) GetFbComments() *bool {
	if u == nil {
		return nil
	}
	return u.FbComments
}

func (u *UpdateCampaignsRequestSettings) GetFolderID() *string {
	if u == nil {
		return nil
	}
	return u.FolderID
}

func (u *UpdateCampaignsRequestSettings) GetFromName() *string {
	if u == nil {
		return nil
	}
	return u.FromName
}

func (u *UpdateCampaignsRequestSettings) GetInlineCSS() *bool {
	if u == nil {
		return nil
	}
	return u.InlineCSS
}

func (u *UpdateCampaignsRequestSettings) GetPreviewText() *string {
	if u == nil {
		return nil
	}
	return u.PreviewText
}

func (u *UpdateCampaignsRequestSettings) GetReplyTo() *string {
	if u == nil {
		return nil
	}
	return u.ReplyTo
}

func (u *UpdateCampaignsRequestSettings) GetSubjectLine() *string {
	if u == nil {
		return nil
	}
	return u.SubjectLine
}

func (u *UpdateCampaignsRequestSettings) GetTemplateID() *int {
	if u == nil {
		return nil
	}
	return u.TemplateID
}

func (u *UpdateCampaignsRequestSettings) GetTitle() *string {
	if u == nil {
		return nil
	}
	return u.Title
}

func (u *UpdateCampaignsRequestSettings) GetToName() *string {
	if u == nil {
		return nil
	}
	return u.ToName
}

func (u *UpdateCampaignsRequestSettings) GetUseConversation() *bool {
	if u == nil {
		return nil
	}
	return u.UseConversation
}

func (u *UpdateCampaignsRequestSettings) GetExtraProperties() map[string]interface{} {
	if u == nil {
		return nil
	}
	return u.extraProperties
}

func (u *UpdateCampaignsRequestSettings) require(field *big.Int) {
	next := new(big.Int)
	if u.explicitFields != nil {
		next.Set(u.explicitFields)
	}
	next.Or(next, field)
	u.explicitFields = next
}

// SetAuthenticate sets the Authenticate field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequestSettings) SetAuthenticate(authenticate *bool) {
	u.Authenticate = authenticate
	u.require(updateCampaignsRequestSettingsFieldAuthenticate)
}

// SetAutoFbPost sets the AutoFbPost field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequestSettings) SetAutoFbPost(autoFbPost []string) {
	u.AutoFbPost = autoFbPost
	u.require(updateCampaignsRequestSettingsFieldAutoFbPost)
}

// SetAutoFooter sets the AutoFooter field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequestSettings) SetAutoFooter(autoFooter *bool) {
	u.AutoFooter = autoFooter
	u.require(updateCampaignsRequestSettingsFieldAutoFooter)
}

// SetAutoTweet sets the AutoTweet field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequestSettings) SetAutoTweet(autoTweet *bool) {
	u.AutoTweet = autoTweet
	u.require(updateCampaignsRequestSettingsFieldAutoTweet)
}

// SetFbComments sets the FbComments field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequestSettings) SetFbComments(fbComments *bool) {
	u.FbComments = fbComments
	u.require(updateCampaignsRequestSettingsFieldFbComments)
}

// SetFolderID sets the FolderID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequestSettings) SetFolderID(folderID *string) {
	u.FolderID = folderID
	u.require(updateCampaignsRequestSettingsFieldFolderID)
}

// SetFromName sets the FromName field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequestSettings) SetFromName(fromName *string) {
	u.FromName = fromName
	u.require(updateCampaignsRequestSettingsFieldFromName)
}

// SetInlineCSS sets the InlineCSS field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequestSettings) SetInlineCSS(inlineCSS *bool) {
	u.InlineCSS = inlineCSS
	u.require(updateCampaignsRequestSettingsFieldInlineCSS)
}

// SetPreviewText sets the PreviewText field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequestSettings) SetPreviewText(previewText *string) {
	u.PreviewText = previewText
	u.require(updateCampaignsRequestSettingsFieldPreviewText)
}

// SetReplyTo sets the ReplyTo field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequestSettings) SetReplyTo(replyTo *string) {
	u.ReplyTo = replyTo
	u.require(updateCampaignsRequestSettingsFieldReplyTo)
}

// SetSubjectLine sets the SubjectLine field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequestSettings) SetSubjectLine(subjectLine *string) {
	u.SubjectLine = subjectLine
	u.require(updateCampaignsRequestSettingsFieldSubjectLine)
}

// SetTemplateID sets the TemplateID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequestSettings) SetTemplateID(templateID *int) {
	u.TemplateID = templateID
	u.require(updateCampaignsRequestSettingsFieldTemplateID)
}

// SetTitle sets the Title field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequestSettings) SetTitle(title *string) {
	u.Title = title
	u.require(updateCampaignsRequestSettingsFieldTitle)
}

// SetToName sets the ToName field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequestSettings) SetToName(toName *string) {
	u.ToName = toName
	u.require(updateCampaignsRequestSettingsFieldToName)
}

// SetUseConversation sets the UseConversation field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequestSettings) SetUseConversation(useConversation *bool) {
	u.UseConversation = useConversation
	u.require(updateCampaignsRequestSettingsFieldUseConversation)
}

func (u *UpdateCampaignsRequestSettings) UnmarshalJSON(data []byte) error {
	type unmarshaler UpdateCampaignsRequestSettings
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*u = UpdateCampaignsRequestSettings(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *u)
	if err != nil {
		return err
	}
	u.extraProperties = extraProperties
	u.rawJSON = json.RawMessage(data)
	return nil
}

func (u *UpdateCampaignsRequestSettings) MarshalJSON() ([]byte, error) {
	type embed UpdateCampaignsRequestSettings
	var marshaler = struct {
		embed
	}{
		embed: embed(*u),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, u.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (u *UpdateCampaignsRequestSettings) String() string {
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
	updateCampaignsRequestSocialCardFieldDescription = big.NewInt(1 << 0)
	updateCampaignsRequestSocialCardFieldImageURL    = big.NewInt(1 << 1)
	updateCampaignsRequestSocialCardFieldTitle       = big.NewInt(1 << 2)
)

// The preview for the campaign, rendered by social networks like Facebook and Twitter. [Learn more](https://mailchimp.com/help/enable-and-customize-social-cards/).
type UpdateCampaignsRequestSocialCard struct {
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

func (u *UpdateCampaignsRequestSocialCard) GetDescription() *string {
	if u == nil {
		return nil
	}
	return u.Description
}

func (u *UpdateCampaignsRequestSocialCard) GetImageURL() *string {
	if u == nil {
		return nil
	}
	return u.ImageURL
}

func (u *UpdateCampaignsRequestSocialCard) GetTitle() *string {
	if u == nil {
		return nil
	}
	return u.Title
}

func (u *UpdateCampaignsRequestSocialCard) GetExtraProperties() map[string]interface{} {
	if u == nil {
		return nil
	}
	return u.extraProperties
}

func (u *UpdateCampaignsRequestSocialCard) require(field *big.Int) {
	next := new(big.Int)
	if u.explicitFields != nil {
		next.Set(u.explicitFields)
	}
	next.Or(next, field)
	u.explicitFields = next
}

// SetDescription sets the Description field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequestSocialCard) SetDescription(description *string) {
	u.Description = description
	u.require(updateCampaignsRequestSocialCardFieldDescription)
}

// SetImageURL sets the ImageURL field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequestSocialCard) SetImageURL(imageURL *string) {
	u.ImageURL = imageURL
	u.require(updateCampaignsRequestSocialCardFieldImageURL)
}

// SetTitle sets the Title field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequestSocialCard) SetTitle(title *string) {
	u.Title = title
	u.require(updateCampaignsRequestSocialCardFieldTitle)
}

func (u *UpdateCampaignsRequestSocialCard) UnmarshalJSON(data []byte) error {
	type unmarshaler UpdateCampaignsRequestSocialCard
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*u = UpdateCampaignsRequestSocialCard(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *u)
	if err != nil {
		return err
	}
	u.extraProperties = extraProperties
	u.rawJSON = json.RawMessage(data)
	return nil
}

func (u *UpdateCampaignsRequestSocialCard) MarshalJSON() ([]byte, error) {
	type embed UpdateCampaignsRequestSocialCard
	var marshaler = struct {
		embed
	}{
		embed: embed(*u),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, u.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (u *UpdateCampaignsRequestSocialCard) String() string {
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
	updateCampaignsRequestVariateSettingsFieldFromNames        = big.NewInt(1 << 0)
	updateCampaignsRequestVariateSettingsFieldReplyToAddresses = big.NewInt(1 << 1)
	updateCampaignsRequestVariateSettingsFieldSendTimes        = big.NewInt(1 << 2)
	updateCampaignsRequestVariateSettingsFieldSubjectLines     = big.NewInt(1 << 3)
	updateCampaignsRequestVariateSettingsFieldTestSize         = big.NewInt(1 << 4)
	updateCampaignsRequestVariateSettingsFieldWaitTime         = big.NewInt(1 << 5)
	updateCampaignsRequestVariateSettingsFieldWinnerCriteria   = big.NewInt(1 << 6)
)

// The settings specific to A/B test campaigns.
type UpdateCampaignsRequestVariateSettings struct {
	// The possible from names. The number of from_names provided must match the number of reply_to_addresses. If no from_names are provided, settings.from_name will be used.
	FromNames []string `json:"from_names,omitempty" url:"from_names,omitempty"`
	// The possible reply-to addresses. The number of reply_to_addresses provided must match the number of from_names. If no reply_to_addresses are provided, settings.reply_to will be used.
	ReplyToAddresses []string `json:"reply_to_addresses,omitempty" url:"reply_to_addresses,omitempty"`
	// The possible send times to test. The times provided should be in the format YYYY-MM-DD HH:MM:SS or ISO 8601 date-time format. If send_times are provided to test, the test_size will be set to 100% and winner_criteria will be ignored.
	SendTimes []*UpdateCampaignsRequestVariateSettingsSendTimesItem `json:"send_times,omitempty" url:"send_times,omitempty"`
	// The possible subject lines to test. If no subject lines are provided, settings.subject_line will be used.
	SubjectLines []string `json:"subject_lines,omitempty" url:"subject_lines,omitempty"`
	// The percentage of recipients to send the test combinations to, must be a value between 10 and 100.
	TestSize *int `json:"test_size,omitempty" url:"test_size,omitempty"`
	// The number of minutes to wait before choosing the winning campaign. The value of wait_time must be greater than 0 and in whole hours, specified in minutes.
	WaitTime *int `json:"wait_time,omitempty" url:"wait_time,omitempty"`
	// The combination that performs the best. This may be determined automatically by click rate, open rate, or total revenue -- or you may choose manually based on the reporting data you find the most valuable. For Multivariate Campaigns testing send_time, winner_criteria is ignored. For Multivariate Campaigns with 'manual' as the winner_criteria, the winner must be chosen in the Mailchimp web application.
	WinnerCriteria *UpdateCampaignsRequestVariateSettingsWinnerCriteria `json:"winner_criteria,omitempty" url:"winner_criteria,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (u *UpdateCampaignsRequestVariateSettings) GetFromNames() []string {
	if u == nil {
		return nil
	}
	return u.FromNames
}

func (u *UpdateCampaignsRequestVariateSettings) GetReplyToAddresses() []string {
	if u == nil {
		return nil
	}
	return u.ReplyToAddresses
}

func (u *UpdateCampaignsRequestVariateSettings) GetSendTimes() []*UpdateCampaignsRequestVariateSettingsSendTimesItem {
	if u == nil {
		return nil
	}
	return u.SendTimes
}

func (u *UpdateCampaignsRequestVariateSettings) GetSubjectLines() []string {
	if u == nil {
		return nil
	}
	return u.SubjectLines
}

func (u *UpdateCampaignsRequestVariateSettings) GetTestSize() *int {
	if u == nil {
		return nil
	}
	return u.TestSize
}

func (u *UpdateCampaignsRequestVariateSettings) GetWaitTime() *int {
	if u == nil {
		return nil
	}
	return u.WaitTime
}

func (u *UpdateCampaignsRequestVariateSettings) GetWinnerCriteria() *UpdateCampaignsRequestVariateSettingsWinnerCriteria {
	if u == nil {
		return nil
	}
	return u.WinnerCriteria
}

func (u *UpdateCampaignsRequestVariateSettings) GetExtraProperties() map[string]interface{} {
	if u == nil {
		return nil
	}
	return u.extraProperties
}

func (u *UpdateCampaignsRequestVariateSettings) require(field *big.Int) {
	next := new(big.Int)
	if u.explicitFields != nil {
		next.Set(u.explicitFields)
	}
	next.Or(next, field)
	u.explicitFields = next
}

// SetFromNames sets the FromNames field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequestVariateSettings) SetFromNames(fromNames []string) {
	u.FromNames = fromNames
	u.require(updateCampaignsRequestVariateSettingsFieldFromNames)
}

// SetReplyToAddresses sets the ReplyToAddresses field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequestVariateSettings) SetReplyToAddresses(replyToAddresses []string) {
	u.ReplyToAddresses = replyToAddresses
	u.require(updateCampaignsRequestVariateSettingsFieldReplyToAddresses)
}

// SetSendTimes sets the SendTimes field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequestVariateSettings) SetSendTimes(sendTimes []*UpdateCampaignsRequestVariateSettingsSendTimesItem) {
	u.SendTimes = sendTimes
	u.require(updateCampaignsRequestVariateSettingsFieldSendTimes)
}

// SetSubjectLines sets the SubjectLines field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequestVariateSettings) SetSubjectLines(subjectLines []string) {
	u.SubjectLines = subjectLines
	u.require(updateCampaignsRequestVariateSettingsFieldSubjectLines)
}

// SetTestSize sets the TestSize field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequestVariateSettings) SetTestSize(testSize *int) {
	u.TestSize = testSize
	u.require(updateCampaignsRequestVariateSettingsFieldTestSize)
}

// SetWaitTime sets the WaitTime field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequestVariateSettings) SetWaitTime(waitTime *int) {
	u.WaitTime = waitTime
	u.require(updateCampaignsRequestVariateSettingsFieldWaitTime)
}

// SetWinnerCriteria sets the WinnerCriteria field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequestVariateSettings) SetWinnerCriteria(winnerCriteria *UpdateCampaignsRequestVariateSettingsWinnerCriteria) {
	u.WinnerCriteria = winnerCriteria
	u.require(updateCampaignsRequestVariateSettingsFieldWinnerCriteria)
}

func (u *UpdateCampaignsRequestVariateSettings) UnmarshalJSON(data []byte) error {
	type unmarshaler UpdateCampaignsRequestVariateSettings
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*u = UpdateCampaignsRequestVariateSettings(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *u)
	if err != nil {
		return err
	}
	u.extraProperties = extraProperties
	u.rawJSON = json.RawMessage(data)
	return nil
}

func (u *UpdateCampaignsRequestVariateSettings) MarshalJSON() ([]byte, error) {
	type embed UpdateCampaignsRequestVariateSettings
	var marshaler = struct {
		embed
	}{
		embed: embed(*u),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, u.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (u *UpdateCampaignsRequestVariateSettings) String() string {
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

type UpdateCampaignsRequestVariateSettingsSendTimesItem struct {
	DateTime time.Time
	String   string

	typ string
}

func (u *UpdateCampaignsRequestVariateSettingsSendTimesItem) GetDateTime() time.Time {
	if u == nil {
		return time.Time{}
	}
	return u.DateTime
}

func (u *UpdateCampaignsRequestVariateSettingsSendTimesItem) GetString() string {
	if u == nil {
		return ""
	}
	return u.String
}

func (u *UpdateCampaignsRequestVariateSettingsSendTimesItem) UnmarshalJSON(data []byte) error {
	var valueDateTime *internal.DateTime
	if err := json.Unmarshal(data, &valueDateTime); err == nil {
		u.typ = "DateTime"
		u.DateTime = valueDateTime.Time()
		return nil
	}
	var valueString string
	if err := json.Unmarshal(data, &valueString); err == nil {
		u.typ = "String"
		u.String = valueString
		return nil
	}
	return fmt.Errorf("%s cannot be deserialized as a %T", data, u)
}

func (u UpdateCampaignsRequestVariateSettingsSendTimesItem) MarshalJSON() ([]byte, error) {
	if u.typ == "DateTime" || !u.DateTime.IsZero() {
		return json.Marshal(internal.NewDateTime(u.DateTime))
	}
	if u.typ == "String" || u.String != "" {
		return json.Marshal(u.String)
	}
	return nil, fmt.Errorf("type %T does not include a non-empty union type", u)
}

type UpdateCampaignsRequestVariateSettingsSendTimesItemVisitor interface {
	VisitDateTime(time.Time) error
	VisitString(string) error
}

func (u *UpdateCampaignsRequestVariateSettingsSendTimesItem) Accept(visitor UpdateCampaignsRequestVariateSettingsSendTimesItemVisitor) error {
	if u.typ == "DateTime" || !u.DateTime.IsZero() {
		return visitor.VisitDateTime(u.DateTime)
	}
	if u.typ == "String" || u.String != "" {
		return visitor.VisitString(u.String)
	}
	return fmt.Errorf("type %T does not include a non-empty union type", u)
}

// The combination that performs the best. This may be determined automatically by click rate, open rate, or total revenue -- or you may choose manually based on the reporting data you find the most valuable. For Multivariate Campaigns testing send_time, winner_criteria is ignored. For Multivariate Campaigns with 'manual' as the winner_criteria, the winner must be chosen in the Mailchimp web application.
type UpdateCampaignsRequestVariateSettingsWinnerCriteria string

const (
	UpdateCampaignsRequestVariateSettingsWinnerCriteriaOpens        UpdateCampaignsRequestVariateSettingsWinnerCriteria = "opens"
	UpdateCampaignsRequestVariateSettingsWinnerCriteriaClicks       UpdateCampaignsRequestVariateSettingsWinnerCriteria = "clicks"
	UpdateCampaignsRequestVariateSettingsWinnerCriteriaManual       UpdateCampaignsRequestVariateSettingsWinnerCriteria = "manual"
	UpdateCampaignsRequestVariateSettingsWinnerCriteriaTotalRevenue UpdateCampaignsRequestVariateSettingsWinnerCriteria = "total_revenue"
)

func NewUpdateCampaignsRequestVariateSettingsWinnerCriteriaFromString(s string) (UpdateCampaignsRequestVariateSettingsWinnerCriteria, error) {
	switch s {
	case "opens":
		return UpdateCampaignsRequestVariateSettingsWinnerCriteriaOpens, nil
	case "clicks":
		return UpdateCampaignsRequestVariateSettingsWinnerCriteriaClicks, nil
	case "manual":
		return UpdateCampaignsRequestVariateSettingsWinnerCriteriaManual, nil
	case "total_revenue":
		return UpdateCampaignsRequestVariateSettingsWinnerCriteriaTotalRevenue, nil
	}
	var t UpdateCampaignsRequestVariateSettingsWinnerCriteria
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (u UpdateCampaignsRequestVariateSettingsWinnerCriteria) Ptr() *UpdateCampaignsRequestVariateSettingsWinnerCriteria {
	return &u
}

var (
	updateCampaignsRequestFieldCampaignID      = big.NewInt(1 << 0)
	updateCampaignsRequestFieldRecipients      = big.NewInt(1 << 1)
	updateCampaignsRequestFieldRssOpts         = big.NewInt(1 << 2)
	updateCampaignsRequestFieldSettings        = big.NewInt(1 << 3)
	updateCampaignsRequestFieldSocialCard      = big.NewInt(1 << 4)
	updateCampaignsRequestFieldTracking        = big.NewInt(1 << 5)
	updateCampaignsRequestFieldVariateSettings = big.NewInt(1 << 6)
)

type UpdateCampaignsRequest struct {
	// The unique id for the campaign.
	CampaignID string `json:"-" url:"-"`
	// List settings for the campaign.
	Recipients *UpdateCampaignsRequestRecipients `json:"recipients,omitempty" url:"-"`
	// [RSS](https://mailchimp.com/help/share-your-blog-posts-with-mailchimp/) options for a campaign.
	RssOpts *UpdateCampaignsRequestRssOpts `json:"rss_opts,omitempty" url:"-"`
	// The settings for your campaign, including subject, from name, reply-to address, and more.
	Settings *UpdateCampaignsRequestSettings `json:"settings,omitempty" url:"-"`
	// The preview for the campaign, rendered by social networks like Facebook and Twitter. [Learn more](https://mailchimp.com/help/enable-and-customize-social-cards/).
	SocialCard *UpdateCampaignsRequestSocialCard `json:"social_card,omitempty" url:"-"`
	Tracking   *CampaignTrackingOptions          `json:"tracking,omitempty" url:"-"`
	// The settings specific to A/B test campaigns.
	VariateSettings *UpdateCampaignsRequestVariateSettings `json:"variate_settings,omitempty" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (u *UpdateCampaignsRequest) require(field *big.Int) {
	next := new(big.Int)
	if u.explicitFields != nil {
		next.Set(u.explicitFields)
	}
	next.Or(next, field)
	u.explicitFields = next
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequest) SetCampaignID(campaignID string) {
	u.CampaignID = campaignID
	u.require(updateCampaignsRequestFieldCampaignID)
}

// SetRecipients sets the Recipients field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequest) SetRecipients(recipients *UpdateCampaignsRequestRecipients) {
	u.Recipients = recipients
	u.require(updateCampaignsRequestFieldRecipients)
}

// SetRssOpts sets the RssOpts field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequest) SetRssOpts(rssOpts *UpdateCampaignsRequestRssOpts) {
	u.RssOpts = rssOpts
	u.require(updateCampaignsRequestFieldRssOpts)
}

// SetSettings sets the Settings field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequest) SetSettings(settings *UpdateCampaignsRequestSettings) {
	u.Settings = settings
	u.require(updateCampaignsRequestFieldSettings)
}

// SetSocialCard sets the SocialCard field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequest) SetSocialCard(socialCard *UpdateCampaignsRequestSocialCard) {
	u.SocialCard = socialCard
	u.require(updateCampaignsRequestFieldSocialCard)
}

// SetTracking sets the Tracking field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequest) SetTracking(tracking *CampaignTrackingOptions) {
	u.Tracking = tracking
	u.require(updateCampaignsRequestFieldTracking)
}

// SetVariateSettings sets the VariateSettings field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateCampaignsRequest) SetVariateSettings(variateSettings *UpdateCampaignsRequestVariateSettings) {
	u.VariateSettings = variateSettings
	u.require(updateCampaignsRequestFieldVariateSettings)
}

func (u *UpdateCampaignsRequest) UnmarshalJSON(data []byte) error {
	type unmarshaler UpdateCampaignsRequest
	var body unmarshaler
	if err := json.Unmarshal(data, &body); err != nil {
		return err
	}
	*u = UpdateCampaignsRequest(body)
	return nil
}

func (u *UpdateCampaignsRequest) MarshalJSON() ([]byte, error) {
	type embed UpdateCampaignsRequest
	var marshaler = struct {
		embed
	}{
		embed: embed(*u),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, u.explicitFields)
	return json.Marshal(explicitMarshaler)
}

var (
	updateFeedbackCampaignsRequestFieldCampaignID = big.NewInt(1 << 0)
	updateFeedbackCampaignsRequestFieldFeedbackID = big.NewInt(1 << 1)
	updateFeedbackCampaignsRequestFieldBlockID    = big.NewInt(1 << 2)
	updateFeedbackCampaignsRequestFieldIsComplete = big.NewInt(1 << 3)
	updateFeedbackCampaignsRequestFieldMessage    = big.NewInt(1 << 4)
)

type UpdateFeedbackCampaignsRequest struct {
	// The unique id for the campaign.
	CampaignID string `json:"-" url:"-"`
	// The unique id for the feedback message.
	FeedbackID string `json:"-" url:"-"`
	// The block id for the editable block that the feedback addresses.
	BlockID *int `json:"block_id,omitempty" url:"-"`
	// The status of feedback.
	IsComplete *bool `json:"is_complete,omitempty" url:"-"`
	// The content of the feedback.
	Message *string `json:"message,omitempty" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (u *UpdateFeedbackCampaignsRequest) require(field *big.Int) {
	next := new(big.Int)
	if u.explicitFields != nil {
		next.Set(u.explicitFields)
	}
	next.Or(next, field)
	u.explicitFields = next
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateFeedbackCampaignsRequest) SetCampaignID(campaignID string) {
	u.CampaignID = campaignID
	u.require(updateFeedbackCampaignsRequestFieldCampaignID)
}

// SetFeedbackID sets the FeedbackID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateFeedbackCampaignsRequest) SetFeedbackID(feedbackID string) {
	u.FeedbackID = feedbackID
	u.require(updateFeedbackCampaignsRequestFieldFeedbackID)
}

// SetBlockID sets the BlockID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateFeedbackCampaignsRequest) SetBlockID(blockID *int) {
	u.BlockID = blockID
	u.require(updateFeedbackCampaignsRequestFieldBlockID)
}

// SetIsComplete sets the IsComplete field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateFeedbackCampaignsRequest) SetIsComplete(isComplete *bool) {
	u.IsComplete = isComplete
	u.require(updateFeedbackCampaignsRequestFieldIsComplete)
}

// SetMessage sets the Message field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpdateFeedbackCampaignsRequest) SetMessage(message *string) {
	u.Message = message
	u.require(updateFeedbackCampaignsRequestFieldMessage)
}

func (u *UpdateFeedbackCampaignsRequest) UnmarshalJSON(data []byte) error {
	type unmarshaler UpdateFeedbackCampaignsRequest
	var body unmarshaler
	if err := json.Unmarshal(data, &body); err != nil {
		return err
	}
	*u = UpdateFeedbackCampaignsRequest(body)
	return nil
}

func (u *UpdateFeedbackCampaignsRequest) MarshalJSON() ([]byte, error) {
	type embed UpdateFeedbackCampaignsRequest
	var marshaler = struct {
		embed
	}{
		embed: embed(*u),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, u.explicitFields)
	return json.Marshal(explicitMarshaler)
}

var (
	upsertContentCampaignsRequestFieldCampaignID = big.NewInt(1 << 0)
)

type UpsertContentCampaignsRequest struct {
	// The unique id for the campaign.
	CampaignID string           `json:"-" url:"-"`
	Body       *CampaignContent `json:"-" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (u *UpsertContentCampaignsRequest) require(field *big.Int) {
	next := new(big.Int)
	if u.explicitFields != nil {
		next.Set(u.explicitFields)
	}
	next.Or(next, field)
	u.explicitFields = next
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (u *UpsertContentCampaignsRequest) SetCampaignID(campaignID string) {
	u.CampaignID = campaignID
	u.require(upsertContentCampaignsRequestFieldCampaignID)
}

func (u *UpsertContentCampaignsRequest) UnmarshalJSON(data []byte) error {
	body := new(CampaignContent)
	if err := json.Unmarshal(data, &body); err != nil {
		return err
	}
	u.Body = body
	return nil
}

func (u *UpsertContentCampaignsRequest) MarshalJSON() ([]byte, error) {
	return json.Marshal(u.Body)
}
