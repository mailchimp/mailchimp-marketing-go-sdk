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
	internal "github.com/mailchimp/mailchimp-marketing-go-sdk/internal"
	big "math/big"
)

var (
	createJourneyStepActionTriggerCustomerJourneysRequestFieldJourneyID    = big.NewInt(1 << 0)
	createJourneyStepActionTriggerCustomerJourneysRequestFieldStepID       = big.NewInt(1 << 1)
	createJourneyStepActionTriggerCustomerJourneysRequestFieldEmailAddress = big.NewInt(1 << 2)
)

type CreateJourneyStepActionTriggerCustomerJourneysRequest struct {
	// The id for the flow.
	JourneyID int `json:"-" url:"-"`
	// The id for the Step.
	StepID int `json:"-" url:"-"`
	// The list member's email address.
	EmailAddress string `json:"email_address" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (c *CreateJourneyStepActionTriggerCustomerJourneysRequest) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetJourneyID sets the JourneyID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateJourneyStepActionTriggerCustomerJourneysRequest) SetJourneyID(journeyID int) {
	c.JourneyID = journeyID
	c.require(createJourneyStepActionTriggerCustomerJourneysRequestFieldJourneyID)
}

// SetStepID sets the StepID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateJourneyStepActionTriggerCustomerJourneysRequest) SetStepID(stepID int) {
	c.StepID = stepID
	c.require(createJourneyStepActionTriggerCustomerJourneysRequestFieldStepID)
}

// SetEmailAddress sets the EmailAddress field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateJourneyStepActionTriggerCustomerJourneysRequest) SetEmailAddress(emailAddress string) {
	c.EmailAddress = emailAddress
	c.require(createJourneyStepActionTriggerCustomerJourneysRequestFieldEmailAddress)
}

func (c *CreateJourneyStepActionTriggerCustomerJourneysRequest) UnmarshalJSON(data []byte) error {
	type unmarshaler CreateJourneyStepActionTriggerCustomerJourneysRequest
	var body unmarshaler
	if err := json.Unmarshal(data, &body); err != nil {
		return err
	}
	*c = CreateJourneyStepActionTriggerCustomerJourneysRequest(body)
	return nil
}

func (c *CreateJourneyStepActionTriggerCustomerJourneysRequest) MarshalJSON() ([]byte, error) {
	type embed CreateJourneyStepActionTriggerCustomerJourneysRequest
	var marshaler = struct {
		embed
	}{
		embed: embed(*c),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, c.explicitFields)
	return json.Marshal(explicitMarshaler)
}
