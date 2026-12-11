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
	big "math/big"
)

var (
	createListSurveyActionCreateEmailSurveysRequestFieldListID   = big.NewInt(1 << 0)
	createListSurveyActionCreateEmailSurveysRequestFieldSurveyID = big.NewInt(1 << 1)
)

type CreateListSurveyActionCreateEmailSurveysRequest struct {
	// The unique ID for the list.
	ListID string `json:"-" url:"-"`
	// The ID of the survey.
	SurveyID string `json:"-" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (c *CreateListSurveyActionCreateEmailSurveysRequest) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetListID sets the ListID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateListSurveyActionCreateEmailSurveysRequest) SetListID(listID string) {
	c.ListID = listID
	c.require(createListSurveyActionCreateEmailSurveysRequestFieldListID)
}

// SetSurveyID sets the SurveyID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateListSurveyActionCreateEmailSurveysRequest) SetSurveyID(surveyID string) {
	c.SurveyID = surveyID
	c.require(createListSurveyActionCreateEmailSurveysRequestFieldSurveyID)
}

var (
	createListSurveyActionPublishSurveysRequestFieldListID   = big.NewInt(1 << 0)
	createListSurveyActionPublishSurveysRequestFieldSurveyID = big.NewInt(1 << 1)
)

type CreateListSurveyActionPublishSurveysRequest struct {
	// The unique ID for the list.
	ListID string `json:"-" url:"-"`
	// The ID of the survey.
	SurveyID string `json:"-" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (c *CreateListSurveyActionPublishSurveysRequest) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetListID sets the ListID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateListSurveyActionPublishSurveysRequest) SetListID(listID string) {
	c.ListID = listID
	c.require(createListSurveyActionPublishSurveysRequestFieldListID)
}

// SetSurveyID sets the SurveyID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateListSurveyActionPublishSurveysRequest) SetSurveyID(surveyID string) {
	c.SurveyID = surveyID
	c.require(createListSurveyActionPublishSurveysRequestFieldSurveyID)
}

var (
	createListSurveyActionUnpublishSurveysRequestFieldListID   = big.NewInt(1 << 0)
	createListSurveyActionUnpublishSurveysRequestFieldSurveyID = big.NewInt(1 << 1)
)

type CreateListSurveyActionUnpublishSurveysRequest struct {
	// The unique ID for the list.
	ListID string `json:"-" url:"-"`
	// The ID of the survey.
	SurveyID string `json:"-" url:"-"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (c *CreateListSurveyActionUnpublishSurveysRequest) require(field *big.Int) {
	next := new(big.Int)
	if c.explicitFields != nil {
		next.Set(c.explicitFields)
	}
	next.Or(next, field)
	c.explicitFields = next
}

// SetListID sets the ListID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateListSurveyActionUnpublishSurveysRequest) SetListID(listID string) {
	c.ListID = listID
	c.require(createListSurveyActionUnpublishSurveysRequestFieldListID)
}

// SetSurveyID sets the SurveyID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (c *CreateListSurveyActionUnpublishSurveysRequest) SetSurveyID(surveyID string) {
	c.SurveyID = surveyID
	c.require(createListSurveyActionUnpublishSurveysRequestFieldSurveyID)
}
