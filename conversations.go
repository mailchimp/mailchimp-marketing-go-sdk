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
	getConversationsRequestFieldConversationID = big.NewInt(1 << 0)
	getConversationsRequestFieldFields         = big.NewInt(1 << 1)
	getConversationsRequestFieldExcludeFields  = big.NewInt(1 << 2)
)

type GetConversationsRequest struct {
	// The unique id for the conversation.
	ConversationID string `json:"-" url:"-"`
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (g *GetConversationsRequest) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetConversationID sets the ConversationID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetConversationsRequest) SetConversationID(conversationID string) {
	g.ConversationID = conversationID
	g.require(getConversationsRequestFieldConversationID)
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetConversationsRequest) SetFields(fields []*string) {
	g.Fields = fields
	g.require(getConversationsRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetConversationsRequest) SetExcludeFields(excludeFields []*string) {
	g.ExcludeFields = excludeFields
	g.require(getConversationsRequestFieldExcludeFields)
}

var (
	getMessageConversationsRequestFieldConversationID = big.NewInt(1 << 0)
	getMessageConversationsRequestFieldMessageID      = big.NewInt(1 << 1)
	getMessageConversationsRequestFieldFields         = big.NewInt(1 << 2)
	getMessageConversationsRequestFieldExcludeFields  = big.NewInt(1 << 3)
)

type GetMessageConversationsRequest struct {
	// The unique id for the conversation.
	ConversationID string `json:"-" url:"-"`
	// The unique id for the conversation message.
	MessageID string `json:"-" url:"-"`
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (g *GetMessageConversationsRequest) require(field *big.Int) {
	next := new(big.Int)
	if g.explicitFields != nil {
		next.Set(g.explicitFields)
	}
	next.Or(next, field)
	g.explicitFields = next
}

// SetConversationID sets the ConversationID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetMessageConversationsRequest) SetConversationID(conversationID string) {
	g.ConversationID = conversationID
	g.require(getMessageConversationsRequestFieldConversationID)
}

// SetMessageID sets the MessageID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetMessageConversationsRequest) SetMessageID(messageID string) {
	g.MessageID = messageID
	g.require(getMessageConversationsRequestFieldMessageID)
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetMessageConversationsRequest) SetFields(fields []*string) {
	g.Fields = fields
	g.require(getMessageConversationsRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (g *GetMessageConversationsRequest) SetExcludeFields(excludeFields []*string) {
	g.ExcludeFields = excludeFields
	g.require(getMessageConversationsRequestFieldExcludeFields)
}

var (
	listConversationsRequestFieldFields            = big.NewInt(1 << 0)
	listConversationsRequestFieldExcludeFields     = big.NewInt(1 << 1)
	listConversationsRequestFieldCount             = big.NewInt(1 << 2)
	listConversationsRequestFieldOffset            = big.NewInt(1 << 3)
	listConversationsRequestFieldHasUnreadMessages = big.NewInt(1 << 4)
	listConversationsRequestFieldListID            = big.NewInt(1 << 5)
	listConversationsRequestFieldCampaignID        = big.NewInt(1 << 6)
)

type ListConversationsRequest struct {
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`
	// The number of records to return. Default value is 10. Maximum value is 1000
	Count *int `json:"-" url:"count,omitempty"`
	// Used for [pagination](https://mailchimp.com/developer/marketing/docs/methods-parameters/#pagination), this is the number of records from a collection to skip. Default value is 0.
	Offset *int `json:"-" url:"offset,omitempty"`
	// Whether the conversation has any unread messages.
	HasUnreadMessages *ListConversationsRequestHasUnreadMessages `json:"-" url:"has_unread_messages,omitempty"`
	// The unique id for the list.
	ListID *string `json:"-" url:"list_id,omitempty"`
	// The unique id for the campaign.
	CampaignID *string `json:"-" url:"campaign_id,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (l *ListConversationsRequest) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListConversationsRequest) SetFields(fields []*string) {
	l.Fields = fields
	l.require(listConversationsRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListConversationsRequest) SetExcludeFields(excludeFields []*string) {
	l.ExcludeFields = excludeFields
	l.require(listConversationsRequestFieldExcludeFields)
}

// SetCount sets the Count field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListConversationsRequest) SetCount(count *int) {
	l.Count = count
	l.require(listConversationsRequestFieldCount)
}

// SetOffset sets the Offset field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListConversationsRequest) SetOffset(offset *int) {
	l.Offset = offset
	l.require(listConversationsRequestFieldOffset)
}

// SetHasUnreadMessages sets the HasUnreadMessages field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListConversationsRequest) SetHasUnreadMessages(hasUnreadMessages *ListConversationsRequestHasUnreadMessages) {
	l.HasUnreadMessages = hasUnreadMessages
	l.require(listConversationsRequestFieldHasUnreadMessages)
}

// SetListID sets the ListID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListConversationsRequest) SetListID(listID *string) {
	l.ListID = listID
	l.require(listConversationsRequestFieldListID)
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListConversationsRequest) SetCampaignID(campaignID *string) {
	l.CampaignID = campaignID
	l.require(listConversationsRequestFieldCampaignID)
}

var (
	listMessagesConversationsRequestFieldConversationID  = big.NewInt(1 << 0)
	listMessagesConversationsRequestFieldFields          = big.NewInt(1 << 1)
	listMessagesConversationsRequestFieldExcludeFields   = big.NewInt(1 << 2)
	listMessagesConversationsRequestFieldIsRead          = big.NewInt(1 << 3)
	listMessagesConversationsRequestFieldBeforeTimestamp = big.NewInt(1 << 4)
	listMessagesConversationsRequestFieldSinceTimestamp  = big.NewInt(1 << 5)
)

type ListMessagesConversationsRequest struct {
	// The unique id for the conversation.
	ConversationID string `json:"-" url:"-"`
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`
	// Whether a conversation message has been marked as read.
	IsRead *ListMessagesConversationsRequestIsRead `json:"-" url:"is_read,omitempty"`
	// Restrict the response to messages created before the set time. Uses ISO 8601 time format: 2015-10-21T15:41:36+00:00.
	BeforeTimestamp *time.Time `json:"-" url:"before_timestamp,omitempty"`
	// Restrict the response to messages created after the set time. Uses ISO 8601 time format: 2015-10-21T15:41:36+00:00.
	SinceTimestamp *time.Time `json:"-" url:"since_timestamp,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (l *ListMessagesConversationsRequest) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetConversationID sets the ConversationID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMessagesConversationsRequest) SetConversationID(conversationID string) {
	l.ConversationID = conversationID
	l.require(listMessagesConversationsRequestFieldConversationID)
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMessagesConversationsRequest) SetFields(fields []*string) {
	l.Fields = fields
	l.require(listMessagesConversationsRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMessagesConversationsRequest) SetExcludeFields(excludeFields []*string) {
	l.ExcludeFields = excludeFields
	l.require(listMessagesConversationsRequestFieldExcludeFields)
}

// SetIsRead sets the IsRead field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMessagesConversationsRequest) SetIsRead(isRead *ListMessagesConversationsRequestIsRead) {
	l.IsRead = isRead
	l.require(listMessagesConversationsRequestFieldIsRead)
}

// SetBeforeTimestamp sets the BeforeTimestamp field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMessagesConversationsRequest) SetBeforeTimestamp(beforeTimestamp *time.Time) {
	l.BeforeTimestamp = beforeTimestamp
	l.require(listMessagesConversationsRequestFieldBeforeTimestamp)
}

// SetSinceTimestamp sets the SinceTimestamp field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMessagesConversationsRequest) SetSinceTimestamp(sinceTimestamp *time.Time) {
	l.SinceTimestamp = sinceTimestamp
	l.require(listMessagesConversationsRequestFieldSinceTimestamp)
}

var (
	conversationFieldLinks          = big.NewInt(1 << 0)
	conversationFieldCampaignID     = big.NewInt(1 << 1)
	conversationFieldFromEmail      = big.NewInt(1 << 2)
	conversationFieldFromLabel      = big.NewInt(1 << 3)
	conversationFieldID             = big.NewInt(1 << 4)
	conversationFieldLastMessage    = big.NewInt(1 << 5)
	conversationFieldListID         = big.NewInt(1 << 6)
	conversationFieldMessageCount   = big.NewInt(1 << 7)
	conversationFieldSubject        = big.NewInt(1 << 8)
	conversationFieldUnreadMessages = big.NewInt(1 << 9)
)

// Details about an individual conversation. Conversation tracking is a feature available to paid accounts that lets you view replies to your campaigns in your Mailchimp account.
type Conversation struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*ConversationLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// The unique identifier of the campaign for this conversation.
	CampaignID *string `json:"campaign_id,omitempty" url:"campaign_id,omitempty"`
	// A label representing the email of the sender of this message.
	FromEmail *string `json:"from_email,omitempty" url:"from_email,omitempty"`
	// A label representing the sender of this message.
	FromLabel *string `json:"from_label,omitempty" url:"from_label,omitempty"`
	// A string that uniquely identifies this conversation.
	ID *string `json:"id,omitempty" url:"id,omitempty"`
	// The most recent message in the conversation.
	LastMessage *ConversationLastMessage `json:"last_message,omitempty" url:"last_message,omitempty"`
	// The unique identifier of the list for this conversation.
	ListID *string `json:"list_id,omitempty" url:"list_id,omitempty"`
	// The total number of messages in this conversation.
	MessageCount *int `json:"message_count,omitempty" url:"message_count,omitempty"`
	// The subject of the message.
	Subject *string `json:"subject,omitempty" url:"subject,omitempty"`
	// The number of unread messages in this conversation.
	UnreadMessages *int `json:"unread_messages,omitempty" url:"unread_messages,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *Conversation) GetLinks() []*ConversationLinksItem {
	if c == nil {
		return nil
	}
	return c.Links
}

func (c *Conversation) GetCampaignID() *string {
	if c == nil {
		return nil
	}
	return c.CampaignID
}

func (c *Conversation) GetFromEmail() *string {
	if c == nil {
		return nil
	}
	return c.FromEmail
}

func (c *Conversation) GetFromLabel() *string {
	if c == nil {
		return nil
	}
	return c.FromLabel
}

func (c *Conversation) GetID() *string {
	if c == nil {
		return nil
	}
	return c.ID
}

func (c *Conversation) GetLastMessage() *ConversationLastMessage {
	if c == nil {
		return nil
	}
	return c.LastMessage
}

func (c *Conversation) GetListID() *string {
	if c == nil {
		return nil
	}
	return c.ListID
}

func (c *Conversation) GetMessageCount() *int {
	if c == nil {
		return nil
	}
	return c.MessageCount
}

func (c *Conversation) GetSubject() *string {
	if c == nil {
		return nil
	}
	return c.Subject
}

func (c *Conversation) GetUnreadMessages() *int {
	if c == nil {
		return nil
	}
	return c.UnreadMessages
}

func (c *Conversation) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *Conversation) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Conversation) SetLinks(links []*ConversationLinksItem) {
	c.Links = links
	c.require(conversationFieldLinks)
}

// SetCampaignID sets the CampaignID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Conversation) SetCampaignID(campaignID *string) {
	c.CampaignID = campaignID
	c.require(conversationFieldCampaignID)
}

// SetFromEmail sets the FromEmail field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Conversation) SetFromEmail(fromEmail *string) {
	c.FromEmail = fromEmail
	c.require(conversationFieldFromEmail)
}

// SetFromLabel sets the FromLabel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Conversation) SetFromLabel(fromLabel *string) {
	c.FromLabel = fromLabel
	c.require(conversationFieldFromLabel)
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Conversation) SetID(id *string) {
	c.ID = id
	c.require(conversationFieldID)
}

// SetLastMessage sets the LastMessage field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Conversation) SetLastMessage(lastMessage *ConversationLastMessage) {
	c.LastMessage = lastMessage
	c.require(conversationFieldLastMessage)
}

// SetListID sets the ListID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Conversation) SetListID(listID *string) {
	c.ListID = listID
	c.require(conversationFieldListID)
}

// SetMessageCount sets the MessageCount field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Conversation) SetMessageCount(messageCount *int) {
	c.MessageCount = messageCount
	c.require(conversationFieldMessageCount)
}

// SetSubject sets the Subject field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Conversation) SetSubject(subject *string) {
	c.Subject = subject
	c.require(conversationFieldSubject)
}

// SetUnreadMessages sets the UnreadMessages field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *Conversation) SetUnreadMessages(unreadMessages *int) {
	c.UnreadMessages = unreadMessages
	c.require(conversationFieldUnreadMessages)
}

func (c *Conversation) UnmarshalJSON(data []byte) error {
	type unmarshaler Conversation
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = Conversation(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *Conversation) MarshalJSON() ([]byte, error) {
	type embed Conversation
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *Conversation) String() string {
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
	conversationLastMessageFieldFromEmail = big.NewInt(1 << 0)
	conversationLastMessageFieldFromLabel = big.NewInt(1 << 1)
	conversationLastMessageFieldMessage   = big.NewInt(1 << 2)
	conversationLastMessageFieldRead      = big.NewInt(1 << 3)
	conversationLastMessageFieldSubject   = big.NewInt(1 << 4)
	conversationLastMessageFieldTimestamp = big.NewInt(1 << 5)
)

// The most recent message in the conversation.
type ConversationLastMessage struct {
	// A label representing the email of the sender of this message.
	FromEmail *string `json:"from_email,omitempty" url:"from_email,omitempty"`
	// A label representing the sender of this message.
	FromLabel *string `json:"from_label,omitempty" url:"from_label,omitempty"`
	// The plain-text content of the message.
	Message *string `json:"message,omitempty" url:"message,omitempty"`
	// Whether this message has been marked as read.
	Read *bool `json:"read,omitempty" url:"read,omitempty"`
	// The subject of this message.
	Subject *string `json:"subject,omitempty" url:"subject,omitempty"`
	// The date and time the message was either sent or received in ISO 8601 format.
	Timestamp *time.Time `json:"timestamp,omitempty" url:"timestamp,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *ConversationLastMessage) GetFromEmail() *string {
	if c == nil {
		return nil
	}
	return c.FromEmail
}

func (c *ConversationLastMessage) GetFromLabel() *string {
	if c == nil {
		return nil
	}
	return c.FromLabel
}

func (c *ConversationLastMessage) GetMessage() *string {
	if c == nil {
		return nil
	}
	return c.Message
}

func (c *ConversationLastMessage) GetRead() *bool {
	if c == nil {
		return nil
	}
	return c.Read
}

func (c *ConversationLastMessage) GetSubject() *string {
	if c == nil {
		return nil
	}
	return c.Subject
}

func (c *ConversationLastMessage) GetTimestamp() *time.Time {
	if c == nil {
		return nil
	}
	return c.Timestamp
}

func (c *ConversationLastMessage) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *ConversationLastMessage) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetFromEmail sets the FromEmail field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ConversationLastMessage) SetFromEmail(fromEmail *string) {
	c.FromEmail = fromEmail
	c.require(conversationLastMessageFieldFromEmail)
}

// SetFromLabel sets the FromLabel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ConversationLastMessage) SetFromLabel(fromLabel *string) {
	c.FromLabel = fromLabel
	c.require(conversationLastMessageFieldFromLabel)
}

// SetMessage sets the Message field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ConversationLastMessage) SetMessage(message *string) {
	c.Message = message
	c.require(conversationLastMessageFieldMessage)
}

// SetRead sets the Read field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ConversationLastMessage) SetRead(read *bool) {
	c.Read = read
	c.require(conversationLastMessageFieldRead)
}

// SetSubject sets the Subject field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ConversationLastMessage) SetSubject(subject *string) {
	c.Subject = subject
	c.require(conversationLastMessageFieldSubject)
}

// SetTimestamp sets the Timestamp field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ConversationLastMessage) SetTimestamp(timestamp *time.Time) {
	c.Timestamp = timestamp
	c.require(conversationLastMessageFieldTimestamp)
}

func (c *ConversationLastMessage) UnmarshalJSON(data []byte) error {
	type embed ConversationLastMessage
	var unmarshaler = struct {
		embed
		Timestamp *internal.DateTime `json:"timestamp,omitempty"`
	}{
		embed: embed(*c),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*c = ConversationLastMessage(unmarshaler.embed)
	c.Timestamp = unmarshaler.Timestamp.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *ConversationLastMessage) MarshalJSON() ([]byte, error) {
	type embed ConversationLastMessage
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

func (c *ConversationLastMessage) String() string {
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
	conversationLinksItemFieldHref         = big.NewInt(1 << 0)
	conversationLinksItemFieldMethod       = big.NewInt(1 << 1)
	conversationLinksItemFieldRel          = big.NewInt(1 << 2)
	conversationLinksItemFieldSchema       = big.NewInt(1 << 3)
	conversationLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type ConversationLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *ConversationLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (c *ConversationLinksItem) GetHref() *string {
	if c == nil {
		return nil
	}
	return c.Href
}

func (c *ConversationLinksItem) GetMethod() *ConversationLinksItemMethod {
	if c == nil {
		return nil
	}
	return c.Method
}

func (c *ConversationLinksItem) GetRel() *string {
	if c == nil {
		return nil
	}
	return c.Rel
}

func (c *ConversationLinksItem) GetSchema() *string {
	if c == nil {
		return nil
	}
	return c.Schema
}

func (c *ConversationLinksItem) GetTargetSchema() *string {
	if c == nil {
		return nil
	}
	return c.TargetSchema
}

func (c *ConversationLinksItem) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *ConversationLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ConversationLinksItem) SetHref(href *string) {
	c.Href = href
	c.require(conversationLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ConversationLinksItem) SetMethod(method *ConversationLinksItemMethod) {
	c.Method = method
	c.require(conversationLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ConversationLinksItem) SetRel(rel *string) {
	c.Rel = rel
	c.require(conversationLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ConversationLinksItem) SetSchema(schema *string) {
	c.Schema = schema
	c.require(conversationLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ConversationLinksItem) SetTargetSchema(targetSchema *string) {
	c.TargetSchema = targetSchema
	c.require(conversationLinksItemFieldTargetSchema)
}

func (c *ConversationLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ConversationLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = ConversationLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *ConversationLinksItem) MarshalJSON() ([]byte, error) {
	type embed ConversationLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *ConversationLinksItem) String() string {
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
type ConversationLinksItemMethod string

const (
	ConversationLinksItemMethodGet     ConversationLinksItemMethod = "GET"
	ConversationLinksItemMethodPost    ConversationLinksItemMethod = "POST"
	ConversationLinksItemMethodPut     ConversationLinksItemMethod = "PUT"
	ConversationLinksItemMethodPatch   ConversationLinksItemMethod = "PATCH"
	ConversationLinksItemMethodDelete  ConversationLinksItemMethod = "DELETE"
	ConversationLinksItemMethodOptions ConversationLinksItemMethod = "OPTIONS"
	ConversationLinksItemMethodHead    ConversationLinksItemMethod = "HEAD"
)

func NewConversationLinksItemMethodFromString(s string) (ConversationLinksItemMethod, error) {
	switch s {
	case "GET":
		return ConversationLinksItemMethodGet, nil
	case "POST":
		return ConversationLinksItemMethodPost, nil
	case "PUT":
		return ConversationLinksItemMethodPut, nil
	case "PATCH":
		return ConversationLinksItemMethodPatch, nil
	case "DELETE":
		return ConversationLinksItemMethodDelete, nil
	case "OPTIONS":
		return ConversationLinksItemMethodOptions, nil
	case "HEAD":
		return ConversationLinksItemMethodHead, nil
	}
	var t ConversationLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (c ConversationLinksItemMethod) Ptr() *ConversationLinksItemMethod {
	return &c
}

var (
	conversationMessageFieldLinks          = big.NewInt(1 << 0)
	conversationMessageFieldConversationID = big.NewInt(1 << 1)
	conversationMessageFieldFromEmail      = big.NewInt(1 << 2)
	conversationMessageFieldFromLabel      = big.NewInt(1 << 3)
	conversationMessageFieldID             = big.NewInt(1 << 4)
	conversationMessageFieldListID         = big.NewInt(1 << 5)
	conversationMessageFieldMessage        = big.NewInt(1 << 6)
	conversationMessageFieldRead           = big.NewInt(1 << 7)
	conversationMessageFieldSubject        = big.NewInt(1 << 8)
	conversationMessageFieldTimestamp      = big.NewInt(1 << 9)
)

// An individual message in a conversation. Conversation tracking is a feature available to paid accounts that lets you view replies to your campaigns in your Mailchimp account.
type ConversationMessage struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*ConversationMessageLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// A string that identifies this message's conversation
	ConversationID *string `json:"conversation_id,omitempty" url:"conversation_id,omitempty"`
	// A label representing the email of the sender of this message
	FromEmail *string `json:"from_email,omitempty" url:"from_email,omitempty"`
	// A label representing the sender of this message
	FromLabel *string `json:"from_label,omitempty" url:"from_label,omitempty"`
	// A string that uniquely identifies this message
	ID *string `json:"id,omitempty" url:"id,omitempty"`
	// The list's web ID
	ListID *int `json:"list_id,omitempty" url:"list_id,omitempty"`
	// The plain-text content of the message
	Message *string `json:"message,omitempty" url:"message,omitempty"`
	// Whether this message has been marked as read
	Read *bool `json:"read,omitempty" url:"read,omitempty"`
	// The subject of this message
	Subject *string `json:"subject,omitempty" url:"subject,omitempty"`
	// The date and time the message was either sent or received in ISO 8601 format.
	Timestamp *time.Time `json:"timestamp,omitempty" url:"timestamp,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (c *ConversationMessage) GetLinks() []*ConversationMessageLinksItem {
	if c == nil {
		return nil
	}
	return c.Links
}

func (c *ConversationMessage) GetConversationID() *string {
	if c == nil {
		return nil
	}
	return c.ConversationID
}

func (c *ConversationMessage) GetFromEmail() *string {
	if c == nil {
		return nil
	}
	return c.FromEmail
}

func (c *ConversationMessage) GetFromLabel() *string {
	if c == nil {
		return nil
	}
	return c.FromLabel
}

func (c *ConversationMessage) GetID() *string {
	if c == nil {
		return nil
	}
	return c.ID
}

func (c *ConversationMessage) GetListID() *int {
	if c == nil {
		return nil
	}
	return c.ListID
}

func (c *ConversationMessage) GetMessage() *string {
	if c == nil {
		return nil
	}
	return c.Message
}

func (c *ConversationMessage) GetRead() *bool {
	if c == nil {
		return nil
	}
	return c.Read
}

func (c *ConversationMessage) GetSubject() *string {
	if c == nil {
		return nil
	}
	return c.Subject
}

func (c *ConversationMessage) GetTimestamp() *time.Time {
	if c == nil {
		return nil
	}
	return c.Timestamp
}

func (c *ConversationMessage) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *ConversationMessage) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ConversationMessage) SetLinks(links []*ConversationMessageLinksItem) {
	c.Links = links
	c.require(conversationMessageFieldLinks)
}

// SetConversationID sets the ConversationID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ConversationMessage) SetConversationID(conversationID *string) {
	c.ConversationID = conversationID
	c.require(conversationMessageFieldConversationID)
}

// SetFromEmail sets the FromEmail field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ConversationMessage) SetFromEmail(fromEmail *string) {
	c.FromEmail = fromEmail
	c.require(conversationMessageFieldFromEmail)
}

// SetFromLabel sets the FromLabel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ConversationMessage) SetFromLabel(fromLabel *string) {
	c.FromLabel = fromLabel
	c.require(conversationMessageFieldFromLabel)
}

// SetID sets the ID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ConversationMessage) SetID(id *string) {
	c.ID = id
	c.require(conversationMessageFieldID)
}

// SetListID sets the ListID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ConversationMessage) SetListID(listID *int) {
	c.ListID = listID
	c.require(conversationMessageFieldListID)
}

// SetMessage sets the Message field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ConversationMessage) SetMessage(message *string) {
	c.Message = message
	c.require(conversationMessageFieldMessage)
}

// SetRead sets the Read field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ConversationMessage) SetRead(read *bool) {
	c.Read = read
	c.require(conversationMessageFieldRead)
}

// SetSubject sets the Subject field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ConversationMessage) SetSubject(subject *string) {
	c.Subject = subject
	c.require(conversationMessageFieldSubject)
}

// SetTimestamp sets the Timestamp field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ConversationMessage) SetTimestamp(timestamp *time.Time) {
	c.Timestamp = timestamp
	c.require(conversationMessageFieldTimestamp)
}

func (c *ConversationMessage) UnmarshalJSON(data []byte) error {
	type embed ConversationMessage
	var unmarshaler = struct {
		embed
		Timestamp *internal.DateTime `json:"timestamp,omitempty"`
	}{
		embed: embed(*c),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*c = ConversationMessage(unmarshaler.embed)
	c.Timestamp = unmarshaler.Timestamp.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *ConversationMessage) MarshalJSON() ([]byte, error) {
	type embed ConversationMessage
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

func (c *ConversationMessage) String() string {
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
	conversationMessageLinksItemFieldHref         = big.NewInt(1 << 0)
	conversationMessageLinksItemFieldMethod       = big.NewInt(1 << 1)
	conversationMessageLinksItemFieldRel          = big.NewInt(1 << 2)
	conversationMessageLinksItemFieldSchema       = big.NewInt(1 << 3)
	conversationMessageLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type ConversationMessageLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *ConversationMessageLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (c *ConversationMessageLinksItem) GetHref() *string {
	if c == nil {
		return nil
	}
	return c.Href
}

func (c *ConversationMessageLinksItem) GetMethod() *ConversationMessageLinksItemMethod {
	if c == nil {
		return nil
	}
	return c.Method
}

func (c *ConversationMessageLinksItem) GetRel() *string {
	if c == nil {
		return nil
	}
	return c.Rel
}

func (c *ConversationMessageLinksItem) GetSchema() *string {
	if c == nil {
		return nil
	}
	return c.Schema
}

func (c *ConversationMessageLinksItem) GetTargetSchema() *string {
	if c == nil {
		return nil
	}
	return c.TargetSchema
}

func (c *ConversationMessageLinksItem) GetExtraProperties() map[string]interface{} {
	if c == nil {
		return nil
	}
	return c.extraProperties
}

func (c *ConversationMessageLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ConversationMessageLinksItem) SetHref(href *string) {
	c.Href = href
	c.require(conversationMessageLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ConversationMessageLinksItem) SetMethod(method *ConversationMessageLinksItemMethod) {
	c.Method = method
	c.require(conversationMessageLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ConversationMessageLinksItem) SetRel(rel *string) {
	c.Rel = rel
	c.require(conversationMessageLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ConversationMessageLinksItem) SetSchema(schema *string) {
	c.Schema = schema
	c.require(conversationMessageLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *ConversationMessageLinksItem) SetTargetSchema(targetSchema *string) {
	c.TargetSchema = targetSchema
	c.require(conversationMessageLinksItemFieldTargetSchema)
}

func (c *ConversationMessageLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ConversationMessageLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*c = ConversationMessageLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *c)
	if err != nil {
		return err
	}
	c.extraProperties = extraProperties
	c.rawJSON = json.RawMessage(data)
	return nil
}

func (c *ConversationMessageLinksItem) MarshalJSON() ([]byte, error) {
	type embed ConversationMessageLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (c *ConversationMessageLinksItem) String() string {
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
type ConversationMessageLinksItemMethod string

const (
	ConversationMessageLinksItemMethodGet     ConversationMessageLinksItemMethod = "GET"
	ConversationMessageLinksItemMethodPost    ConversationMessageLinksItemMethod = "POST"
	ConversationMessageLinksItemMethodPut     ConversationMessageLinksItemMethod = "PUT"
	ConversationMessageLinksItemMethodPatch   ConversationMessageLinksItemMethod = "PATCH"
	ConversationMessageLinksItemMethodDelete  ConversationMessageLinksItemMethod = "DELETE"
	ConversationMessageLinksItemMethodOptions ConversationMessageLinksItemMethod = "OPTIONS"
	ConversationMessageLinksItemMethodHead    ConversationMessageLinksItemMethod = "HEAD"
)

func NewConversationMessageLinksItemMethodFromString(s string) (ConversationMessageLinksItemMethod, error) {
	switch s {
	case "GET":
		return ConversationMessageLinksItemMethodGet, nil
	case "POST":
		return ConversationMessageLinksItemMethodPost, nil
	case "PUT":
		return ConversationMessageLinksItemMethodPut, nil
	case "PATCH":
		return ConversationMessageLinksItemMethodPatch, nil
	case "DELETE":
		return ConversationMessageLinksItemMethodDelete, nil
	case "OPTIONS":
		return ConversationMessageLinksItemMethodOptions, nil
	case "HEAD":
		return ConversationMessageLinksItemMethodHead, nil
	}
	var t ConversationMessageLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (c ConversationMessageLinksItemMethod) Ptr() *ConversationMessageLinksItemMethod {
	return &c
}

type ListConversationsRequestHasUnreadMessages string

const (
	ListConversationsRequestHasUnreadMessagesTrue  ListConversationsRequestHasUnreadMessages = "true"
	ListConversationsRequestHasUnreadMessagesFalse ListConversationsRequestHasUnreadMessages = "false"
)

func NewListConversationsRequestHasUnreadMessagesFromString(s string) (ListConversationsRequestHasUnreadMessages, error) {
	switch s {
	case "true":
		return ListConversationsRequestHasUnreadMessagesTrue, nil
	case "false":
		return ListConversationsRequestHasUnreadMessagesFalse, nil
	}
	var t ListConversationsRequestHasUnreadMessages
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListConversationsRequestHasUnreadMessages) Ptr() *ListConversationsRequestHasUnreadMessages {
	return &l
}

var (
	listConversationsResponseFieldLinks         = big.NewInt(1 << 0)
	listConversationsResponseFieldConversations = big.NewInt(1 << 1)
	listConversationsResponseFieldTotalItems    = big.NewInt(1 << 2)
)

// A collection of this account's tracked conversations.
type ListConversationsResponse struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*ListConversationsResponseLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// A list of conversations.
	Conversations []*Conversation `json:"conversations,omitempty" url:"conversations,omitempty"`
	// The total number of items matching the query regardless of pagination.
	TotalItems *int `json:"total_items,omitempty" url:"total_items,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListConversationsResponse) GetLinks() []*ListConversationsResponseLinksItem {
	if l == nil {
		return nil
	}
	return l.Links
}

func (l *ListConversationsResponse) GetConversations() []*Conversation {
	if l == nil {
		return nil
	}
	return l.Conversations
}

func (l *ListConversationsResponse) GetTotalItems() *int {
	if l == nil {
		return nil
	}
	return l.TotalItems
}

func (l *ListConversationsResponse) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListConversationsResponse) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListConversationsResponse) SetLinks(links []*ListConversationsResponseLinksItem) {
	l.Links = links
	l.require(listConversationsResponseFieldLinks)
}

// SetConversations sets the Conversations field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListConversationsResponse) SetConversations(conversations []*Conversation) {
	l.Conversations = conversations
	l.require(listConversationsResponseFieldConversations)
}

// SetTotalItems sets the TotalItems field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListConversationsResponse) SetTotalItems(totalItems *int) {
	l.TotalItems = totalItems
	l.require(listConversationsResponseFieldTotalItems)
}

func (l *ListConversationsResponse) UnmarshalJSON(data []byte) error {
	type unmarshaler ListConversationsResponse
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListConversationsResponse(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListConversationsResponse) MarshalJSON() ([]byte, error) {
	type embed ListConversationsResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListConversationsResponse) String() string {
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
	listConversationsResponseLinksItemFieldHref         = big.NewInt(1 << 0)
	listConversationsResponseLinksItemFieldMethod       = big.NewInt(1 << 1)
	listConversationsResponseLinksItemFieldRel          = big.NewInt(1 << 2)
	listConversationsResponseLinksItemFieldSchema       = big.NewInt(1 << 3)
	listConversationsResponseLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type ListConversationsResponseLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *ListConversationsResponseLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (l *ListConversationsResponseLinksItem) GetHref() *string {
	if l == nil {
		return nil
	}
	return l.Href
}

func (l *ListConversationsResponseLinksItem) GetMethod() *ListConversationsResponseLinksItemMethod {
	if l == nil {
		return nil
	}
	return l.Method
}

func (l *ListConversationsResponseLinksItem) GetRel() *string {
	if l == nil {
		return nil
	}
	return l.Rel
}

func (l *ListConversationsResponseLinksItem) GetSchema() *string {
	if l == nil {
		return nil
	}
	return l.Schema
}

func (l *ListConversationsResponseLinksItem) GetTargetSchema() *string {
	if l == nil {
		return nil
	}
	return l.TargetSchema
}

func (l *ListConversationsResponseLinksItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListConversationsResponseLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListConversationsResponseLinksItem) SetHref(href *string) {
	l.Href = href
	l.require(listConversationsResponseLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListConversationsResponseLinksItem) SetMethod(method *ListConversationsResponseLinksItemMethod) {
	l.Method = method
	l.require(listConversationsResponseLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListConversationsResponseLinksItem) SetRel(rel *string) {
	l.Rel = rel
	l.require(listConversationsResponseLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListConversationsResponseLinksItem) SetSchema(schema *string) {
	l.Schema = schema
	l.require(listConversationsResponseLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListConversationsResponseLinksItem) SetTargetSchema(targetSchema *string) {
	l.TargetSchema = targetSchema
	l.require(listConversationsResponseLinksItemFieldTargetSchema)
}

func (l *ListConversationsResponseLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListConversationsResponseLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListConversationsResponseLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListConversationsResponseLinksItem) MarshalJSON() ([]byte, error) {
	type embed ListConversationsResponseLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListConversationsResponseLinksItem) String() string {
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
type ListConversationsResponseLinksItemMethod string

const (
	ListConversationsResponseLinksItemMethodGet     ListConversationsResponseLinksItemMethod = "GET"
	ListConversationsResponseLinksItemMethodPost    ListConversationsResponseLinksItemMethod = "POST"
	ListConversationsResponseLinksItemMethodPut     ListConversationsResponseLinksItemMethod = "PUT"
	ListConversationsResponseLinksItemMethodPatch   ListConversationsResponseLinksItemMethod = "PATCH"
	ListConversationsResponseLinksItemMethodDelete  ListConversationsResponseLinksItemMethod = "DELETE"
	ListConversationsResponseLinksItemMethodOptions ListConversationsResponseLinksItemMethod = "OPTIONS"
	ListConversationsResponseLinksItemMethodHead    ListConversationsResponseLinksItemMethod = "HEAD"
)

func NewListConversationsResponseLinksItemMethodFromString(s string) (ListConversationsResponseLinksItemMethod, error) {
	switch s {
	case "GET":
		return ListConversationsResponseLinksItemMethodGet, nil
	case "POST":
		return ListConversationsResponseLinksItemMethodPost, nil
	case "PUT":
		return ListConversationsResponseLinksItemMethodPut, nil
	case "PATCH":
		return ListConversationsResponseLinksItemMethodPatch, nil
	case "DELETE":
		return ListConversationsResponseLinksItemMethodDelete, nil
	case "OPTIONS":
		return ListConversationsResponseLinksItemMethodOptions, nil
	case "HEAD":
		return ListConversationsResponseLinksItemMethodHead, nil
	}
	var t ListConversationsResponseLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListConversationsResponseLinksItemMethod) Ptr() *ListConversationsResponseLinksItemMethod {
	return &l
}

type ListMessagesConversationsRequestIsRead string

const (
	ListMessagesConversationsRequestIsReadTrue  ListMessagesConversationsRequestIsRead = "true"
	ListMessagesConversationsRequestIsReadFalse ListMessagesConversationsRequestIsRead = "false"
)

func NewListMessagesConversationsRequestIsReadFromString(s string) (ListMessagesConversationsRequestIsRead, error) {
	switch s {
	case "true":
		return ListMessagesConversationsRequestIsReadTrue, nil
	case "false":
		return ListMessagesConversationsRequestIsReadFalse, nil
	}
	var t ListMessagesConversationsRequestIsRead
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListMessagesConversationsRequestIsRead) Ptr() *ListMessagesConversationsRequestIsRead {
	return &l
}

var (
	listMessagesConversationsResponseFieldLinks                = big.NewInt(1 << 0)
	listMessagesConversationsResponseFieldConversationID       = big.NewInt(1 << 1)
	listMessagesConversationsResponseFieldConversationMessages = big.NewInt(1 << 2)
	listMessagesConversationsResponseFieldTotalItems           = big.NewInt(1 << 3)
)

// Messages from a specific conversation.
type ListMessagesConversationsResponse struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*ListMessagesConversationsResponseLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// A string that identifies this conversation.
	ConversationID *string `json:"conversation_id,omitempty" url:"conversation_id,omitempty"`
	// An array of objects, each representing a conversation messages resources.
	ConversationMessages []*ConversationMessage `json:"conversation_messages,omitempty" url:"conversation_messages,omitempty"`
	// The total number of items matching the query regardless of pagination.
	TotalItems *int `json:"total_items,omitempty" url:"total_items,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListMessagesConversationsResponse) GetLinks() []*ListMessagesConversationsResponseLinksItem {
	if l == nil {
		return nil
	}
	return l.Links
}

func (l *ListMessagesConversationsResponse) GetConversationID() *string {
	if l == nil {
		return nil
	}
	return l.ConversationID
}

func (l *ListMessagesConversationsResponse) GetConversationMessages() []*ConversationMessage {
	if l == nil {
		return nil
	}
	return l.ConversationMessages
}

func (l *ListMessagesConversationsResponse) GetTotalItems() *int {
	if l == nil {
		return nil
	}
	return l.TotalItems
}

func (l *ListMessagesConversationsResponse) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListMessagesConversationsResponse) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMessagesConversationsResponse) SetLinks(links []*ListMessagesConversationsResponseLinksItem) {
	l.Links = links
	l.require(listMessagesConversationsResponseFieldLinks)
}

// SetConversationID sets the ConversationID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMessagesConversationsResponse) SetConversationID(conversationID *string) {
	l.ConversationID = conversationID
	l.require(listMessagesConversationsResponseFieldConversationID)
}

// SetConversationMessages sets the ConversationMessages field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMessagesConversationsResponse) SetConversationMessages(conversationMessages []*ConversationMessage) {
	l.ConversationMessages = conversationMessages
	l.require(listMessagesConversationsResponseFieldConversationMessages)
}

// SetTotalItems sets the TotalItems field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMessagesConversationsResponse) SetTotalItems(totalItems *int) {
	l.TotalItems = totalItems
	l.require(listMessagesConversationsResponseFieldTotalItems)
}

func (l *ListMessagesConversationsResponse) UnmarshalJSON(data []byte) error {
	type unmarshaler ListMessagesConversationsResponse
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListMessagesConversationsResponse(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListMessagesConversationsResponse) MarshalJSON() ([]byte, error) {
	type embed ListMessagesConversationsResponse
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListMessagesConversationsResponse) String() string {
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
	listMessagesConversationsResponseLinksItemFieldHref         = big.NewInt(1 << 0)
	listMessagesConversationsResponseLinksItemFieldMethod       = big.NewInt(1 << 1)
	listMessagesConversationsResponseLinksItemFieldRel          = big.NewInt(1 << 2)
	listMessagesConversationsResponseLinksItemFieldSchema       = big.NewInt(1 << 3)
	listMessagesConversationsResponseLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type ListMessagesConversationsResponseLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *ListMessagesConversationsResponseLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (l *ListMessagesConversationsResponseLinksItem) GetHref() *string {
	if l == nil {
		return nil
	}
	return l.Href
}

func (l *ListMessagesConversationsResponseLinksItem) GetMethod() *ListMessagesConversationsResponseLinksItemMethod {
	if l == nil {
		return nil
	}
	return l.Method
}

func (l *ListMessagesConversationsResponseLinksItem) GetRel() *string {
	if l == nil {
		return nil
	}
	return l.Rel
}

func (l *ListMessagesConversationsResponseLinksItem) GetSchema() *string {
	if l == nil {
		return nil
	}
	return l.Schema
}

func (l *ListMessagesConversationsResponseLinksItem) GetTargetSchema() *string {
	if l == nil {
		return nil
	}
	return l.TargetSchema
}

func (l *ListMessagesConversationsResponseLinksItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListMessagesConversationsResponseLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMessagesConversationsResponseLinksItem) SetHref(href *string) {
	l.Href = href
	l.require(listMessagesConversationsResponseLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMessagesConversationsResponseLinksItem) SetMethod(method *ListMessagesConversationsResponseLinksItemMethod) {
	l.Method = method
	l.require(listMessagesConversationsResponseLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMessagesConversationsResponseLinksItem) SetRel(rel *string) {
	l.Rel = rel
	l.require(listMessagesConversationsResponseLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMessagesConversationsResponseLinksItem) SetSchema(schema *string) {
	l.Schema = schema
	l.require(listMessagesConversationsResponseLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListMessagesConversationsResponseLinksItem) SetTargetSchema(targetSchema *string) {
	l.TargetSchema = targetSchema
	l.require(listMessagesConversationsResponseLinksItemFieldTargetSchema)
}

func (l *ListMessagesConversationsResponseLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListMessagesConversationsResponseLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListMessagesConversationsResponseLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListMessagesConversationsResponseLinksItem) MarshalJSON() ([]byte, error) {
	type embed ListMessagesConversationsResponseLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListMessagesConversationsResponseLinksItem) String() string {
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
type ListMessagesConversationsResponseLinksItemMethod string

const (
	ListMessagesConversationsResponseLinksItemMethodGet     ListMessagesConversationsResponseLinksItemMethod = "GET"
	ListMessagesConversationsResponseLinksItemMethodPost    ListMessagesConversationsResponseLinksItemMethod = "POST"
	ListMessagesConversationsResponseLinksItemMethodPut     ListMessagesConversationsResponseLinksItemMethod = "PUT"
	ListMessagesConversationsResponseLinksItemMethodPatch   ListMessagesConversationsResponseLinksItemMethod = "PATCH"
	ListMessagesConversationsResponseLinksItemMethodDelete  ListMessagesConversationsResponseLinksItemMethod = "DELETE"
	ListMessagesConversationsResponseLinksItemMethodOptions ListMessagesConversationsResponseLinksItemMethod = "OPTIONS"
	ListMessagesConversationsResponseLinksItemMethodHead    ListMessagesConversationsResponseLinksItemMethod = "HEAD"
)

func NewListMessagesConversationsResponseLinksItemMethodFromString(s string) (ListMessagesConversationsResponseLinksItemMethod, error) {
	switch s {
	case "GET":
		return ListMessagesConversationsResponseLinksItemMethodGet, nil
	case "POST":
		return ListMessagesConversationsResponseLinksItemMethodPost, nil
	case "PUT":
		return ListMessagesConversationsResponseLinksItemMethodPut, nil
	case "PATCH":
		return ListMessagesConversationsResponseLinksItemMethodPatch, nil
	case "DELETE":
		return ListMessagesConversationsResponseLinksItemMethodDelete, nil
	case "OPTIONS":
		return ListMessagesConversationsResponseLinksItemMethodOptions, nil
	case "HEAD":
		return ListMessagesConversationsResponseLinksItemMethodHead, nil
	}
	var t ListMessagesConversationsResponseLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListMessagesConversationsResponseLinksItemMethod) Ptr() *ListMessagesConversationsResponseLinksItemMethod {
	return &l
}
