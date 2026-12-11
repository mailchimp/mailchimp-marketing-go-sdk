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
	assert "github.com/stretchr/testify/assert"
	require "github.com/stretchr/testify/require"
	testing "testing"
	time "time"
)

func TestSettersCreateCampaignsRequest(t *testing.T) {
	t.Run("SetContentType", func(t *testing.T) {
		obj := &CreateCampaignsRequest{}
		var fernTestValueContentType *CreateCampaignsRequestContentType
		obj.SetContentType(fernTestValueContentType)
		assert.Equal(t, fernTestValueContentType, obj.ContentType)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetRecipients", func(t *testing.T) {
		obj := &CreateCampaignsRequest{}
		var fernTestValueRecipients *CreateCampaignsRequestRecipients
		obj.SetRecipients(fernTestValueRecipients)
		assert.Equal(t, fernTestValueRecipients, obj.Recipients)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetRssOpts", func(t *testing.T) {
		obj := &CreateCampaignsRequest{}
		var fernTestValueRssOpts *CreateCampaignsRequestRssOpts
		obj.SetRssOpts(fernTestValueRssOpts)
		assert.Equal(t, fernTestValueRssOpts, obj.RssOpts)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSettings", func(t *testing.T) {
		obj := &CreateCampaignsRequest{}
		var fernTestValueSettings *CreateCampaignsRequestSettings
		obj.SetSettings(fernTestValueSettings)
		assert.Equal(t, fernTestValueSettings, obj.Settings)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSocialCard", func(t *testing.T) {
		obj := &CreateCampaignsRequest{}
		var fernTestValueSocialCard *CreateCampaignsRequestSocialCard
		obj.SetSocialCard(fernTestValueSocialCard)
		assert.Equal(t, fernTestValueSocialCard, obj.SocialCard)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetTracking", func(t *testing.T) {
		obj := &CreateCampaignsRequest{}
		var fernTestValueTracking *CampaignTrackingOptions
		obj.SetTracking(fernTestValueTracking)
		assert.Equal(t, fernTestValueTracking, obj.Tracking)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetType", func(t *testing.T) {
		obj := &CreateCampaignsRequest{}
		var fernTestValueType CreateCampaignsRequestType
		obj.SetType(fernTestValueType)
		assert.Equal(t, fernTestValueType, obj.Type)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetVariateSettings", func(t *testing.T) {
		obj := &CreateCampaignsRequest{}
		var fernTestValueVariateSettings *CreateCampaignsRequestVariateSettings
		obj.SetVariateSettings(fernTestValueVariateSettings)
		assert.Equal(t, fernTestValueVariateSettings, obj.VariateSettings)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestSettersMarkExplicitCreateCampaignsRequest(t *testing.T) {
	t.Run("SetContentType_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequest{}
		var fernTestValueContentType *CreateCampaignsRequestContentType

		// Act
		obj.SetContentType(fernTestValueContentType)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetRecipients_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequest{}
		var fernTestValueRecipients *CreateCampaignsRequestRecipients

		// Act
		obj.SetRecipients(fernTestValueRecipients)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetRssOpts_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequest{}
		var fernTestValueRssOpts *CreateCampaignsRequestRssOpts

		// Act
		obj.SetRssOpts(fernTestValueRssOpts)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetSettings_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequest{}
		var fernTestValueSettings *CreateCampaignsRequestSettings

		// Act
		obj.SetSettings(fernTestValueSettings)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetSocialCard_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequest{}
		var fernTestValueSocialCard *CreateCampaignsRequestSocialCard

		// Act
		obj.SetSocialCard(fernTestValueSocialCard)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetTracking_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequest{}
		var fernTestValueTracking *CampaignTrackingOptions

		// Act
		obj.SetTracking(fernTestValueTracking)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetType_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequest{}
		var fernTestValueType CreateCampaignsRequestType

		// Act
		obj.SetType(fernTestValueType)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetVariateSettings_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequest{}
		var fernTestValueVariateSettings *CreateCampaignsRequestVariateSettings

		// Act
		obj.SetVariateSettings(fernTestValueVariateSettings)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersCreateActionCancelSendCampaignsRequest(t *testing.T) {
	t.Run("SetCampaignID", func(t *testing.T) {
		obj := &CreateActionCancelSendCampaignsRequest{}
		var fernTestValueCampaignID string
		obj.SetCampaignID(fernTestValueCampaignID)
		assert.Equal(t, fernTestValueCampaignID, obj.CampaignID)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestSettersMarkExplicitCreateActionCancelSendCampaignsRequest(t *testing.T) {
	t.Run("SetCampaignID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateActionCancelSendCampaignsRequest{}
		var fernTestValueCampaignID string

		// Act
		obj.SetCampaignID(fernTestValueCampaignID)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersCreateActionCreateResendCampaignsRequest(t *testing.T) {
	t.Run("SetCampaignID", func(t *testing.T) {
		obj := &CreateActionCreateResendCampaignsRequest{}
		var fernTestValueCampaignID string
		obj.SetCampaignID(fernTestValueCampaignID)
		assert.Equal(t, fernTestValueCampaignID, obj.CampaignID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetShortcutType", func(t *testing.T) {
		obj := &CreateActionCreateResendCampaignsRequest{}
		var fernTestValueShortcutType *CreateActionCreateResendCampaignsRequestShortcutType
		obj.SetShortcutType(fernTestValueShortcutType)
		assert.Equal(t, fernTestValueShortcutType, obj.ShortcutType)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestSettersMarkExplicitCreateActionCreateResendCampaignsRequest(t *testing.T) {
	t.Run("SetCampaignID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateActionCreateResendCampaignsRequest{}
		var fernTestValueCampaignID string

		// Act
		obj.SetCampaignID(fernTestValueCampaignID)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetShortcutType_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateActionCreateResendCampaignsRequest{}
		var fernTestValueShortcutType *CreateActionCreateResendCampaignsRequestShortcutType

		// Act
		obj.SetShortcutType(fernTestValueShortcutType)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersCreateActionPauseCampaignsRequest(t *testing.T) {
	t.Run("SetCampaignID", func(t *testing.T) {
		obj := &CreateActionPauseCampaignsRequest{}
		var fernTestValueCampaignID string
		obj.SetCampaignID(fernTestValueCampaignID)
		assert.Equal(t, fernTestValueCampaignID, obj.CampaignID)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestSettersMarkExplicitCreateActionPauseCampaignsRequest(t *testing.T) {
	t.Run("SetCampaignID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateActionPauseCampaignsRequest{}
		var fernTestValueCampaignID string

		// Act
		obj.SetCampaignID(fernTestValueCampaignID)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersCreateActionReplicateCampaignsRequest(t *testing.T) {
	t.Run("SetCampaignID", func(t *testing.T) {
		obj := &CreateActionReplicateCampaignsRequest{}
		var fernTestValueCampaignID string
		obj.SetCampaignID(fernTestValueCampaignID)
		assert.Equal(t, fernTestValueCampaignID, obj.CampaignID)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestSettersMarkExplicitCreateActionReplicateCampaignsRequest(t *testing.T) {
	t.Run("SetCampaignID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateActionReplicateCampaignsRequest{}
		var fernTestValueCampaignID string

		// Act
		obj.SetCampaignID(fernTestValueCampaignID)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersCreateActionResumeCampaignsRequest(t *testing.T) {
	t.Run("SetCampaignID", func(t *testing.T) {
		obj := &CreateActionResumeCampaignsRequest{}
		var fernTestValueCampaignID string
		obj.SetCampaignID(fernTestValueCampaignID)
		assert.Equal(t, fernTestValueCampaignID, obj.CampaignID)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestSettersMarkExplicitCreateActionResumeCampaignsRequest(t *testing.T) {
	t.Run("SetCampaignID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateActionResumeCampaignsRequest{}
		var fernTestValueCampaignID string

		// Act
		obj.SetCampaignID(fernTestValueCampaignID)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersCreateActionScheduleCampaignsRequest(t *testing.T) {
	t.Run("SetCampaignID", func(t *testing.T) {
		obj := &CreateActionScheduleCampaignsRequest{}
		var fernTestValueCampaignID string
		obj.SetCampaignID(fernTestValueCampaignID)
		assert.Equal(t, fernTestValueCampaignID, obj.CampaignID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetBatchDelivery", func(t *testing.T) {
		obj := &CreateActionScheduleCampaignsRequest{}
		var fernTestValueBatchDelivery *CreateActionScheduleCampaignsRequestBatchDelivery
		obj.SetBatchDelivery(fernTestValueBatchDelivery)
		assert.Equal(t, fernTestValueBatchDelivery, obj.BatchDelivery)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetScheduleTime", func(t *testing.T) {
		obj := &CreateActionScheduleCampaignsRequest{}
		var fernTestValueScheduleTime time.Time
		obj.SetScheduleTime(fernTestValueScheduleTime)
		assert.Equal(t, fernTestValueScheduleTime, obj.ScheduleTime)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetTimewarp", func(t *testing.T) {
		obj := &CreateActionScheduleCampaignsRequest{}
		var fernTestValueTimewarp *bool
		obj.SetTimewarp(fernTestValueTimewarp)
		assert.Equal(t, fernTestValueTimewarp, obj.Timewarp)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestSettersMarkExplicitCreateActionScheduleCampaignsRequest(t *testing.T) {
	t.Run("SetCampaignID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateActionScheduleCampaignsRequest{}
		var fernTestValueCampaignID string

		// Act
		obj.SetCampaignID(fernTestValueCampaignID)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetBatchDelivery_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateActionScheduleCampaignsRequest{}
		var fernTestValueBatchDelivery *CreateActionScheduleCampaignsRequestBatchDelivery

		// Act
		obj.SetBatchDelivery(fernTestValueBatchDelivery)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetScheduleTime_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateActionScheduleCampaignsRequest{}
		var fernTestValueScheduleTime time.Time

		// Act
		obj.SetScheduleTime(fernTestValueScheduleTime)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetTimewarp_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateActionScheduleCampaignsRequest{}
		var fernTestValueTimewarp *bool

		// Act
		obj.SetTimewarp(fernTestValueTimewarp)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersCreateActionSendCampaignsRequest(t *testing.T) {
	t.Run("SetCampaignID", func(t *testing.T) {
		obj := &CreateActionSendCampaignsRequest{}
		var fernTestValueCampaignID string
		obj.SetCampaignID(fernTestValueCampaignID)
		assert.Equal(t, fernTestValueCampaignID, obj.CampaignID)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestSettersMarkExplicitCreateActionSendCampaignsRequest(t *testing.T) {
	t.Run("SetCampaignID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateActionSendCampaignsRequest{}
		var fernTestValueCampaignID string

		// Act
		obj.SetCampaignID(fernTestValueCampaignID)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersCreateActionTestCampaignsRequest(t *testing.T) {
	t.Run("SetCampaignID", func(t *testing.T) {
		obj := &CreateActionTestCampaignsRequest{}
		var fernTestValueCampaignID string
		obj.SetCampaignID(fernTestValueCampaignID)
		assert.Equal(t, fernTestValueCampaignID, obj.CampaignID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSendType", func(t *testing.T) {
		obj := &CreateActionTestCampaignsRequest{}
		var fernTestValueSendType CreateActionTestCampaignsRequestSendType
		obj.SetSendType(fernTestValueSendType)
		assert.Equal(t, fernTestValueSendType, obj.SendType)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetTestEmails", func(t *testing.T) {
		obj := &CreateActionTestCampaignsRequest{}
		var fernTestValueTestEmails []string
		obj.SetTestEmails(fernTestValueTestEmails)
		assert.Equal(t, fernTestValueTestEmails, obj.TestEmails)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestSettersMarkExplicitCreateActionTestCampaignsRequest(t *testing.T) {
	t.Run("SetCampaignID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateActionTestCampaignsRequest{}
		var fernTestValueCampaignID string

		// Act
		obj.SetCampaignID(fernTestValueCampaignID)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetSendType_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateActionTestCampaignsRequest{}
		var fernTestValueSendType CreateActionTestCampaignsRequestSendType

		// Act
		obj.SetSendType(fernTestValueSendType)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetTestEmails_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateActionTestCampaignsRequest{}
		var fernTestValueTestEmails []string

		// Act
		obj.SetTestEmails(fernTestValueTestEmails)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersCreateActionUnscheduleCampaignsRequest(t *testing.T) {
	t.Run("SetCampaignID", func(t *testing.T) {
		obj := &CreateActionUnscheduleCampaignsRequest{}
		var fernTestValueCampaignID string
		obj.SetCampaignID(fernTestValueCampaignID)
		assert.Equal(t, fernTestValueCampaignID, obj.CampaignID)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestSettersMarkExplicitCreateActionUnscheduleCampaignsRequest(t *testing.T) {
	t.Run("SetCampaignID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateActionUnscheduleCampaignsRequest{}
		var fernTestValueCampaignID string

		// Act
		obj.SetCampaignID(fernTestValueCampaignID)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersCreateFeedbackCampaignsRequest(t *testing.T) {
	t.Run("SetCampaignID", func(t *testing.T) {
		obj := &CreateFeedbackCampaignsRequest{}
		var fernTestValueCampaignID string
		obj.SetCampaignID(fernTestValueCampaignID)
		assert.Equal(t, fernTestValueCampaignID, obj.CampaignID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetBlockID", func(t *testing.T) {
		obj := &CreateFeedbackCampaignsRequest{}
		var fernTestValueBlockID *int
		obj.SetBlockID(fernTestValueBlockID)
		assert.Equal(t, fernTestValueBlockID, obj.BlockID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetIsComplete", func(t *testing.T) {
		obj := &CreateFeedbackCampaignsRequest{}
		var fernTestValueIsComplete *bool
		obj.SetIsComplete(fernTestValueIsComplete)
		assert.Equal(t, fernTestValueIsComplete, obj.IsComplete)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetMessage", func(t *testing.T) {
		obj := &CreateFeedbackCampaignsRequest{}
		var fernTestValueMessage string
		obj.SetMessage(fernTestValueMessage)
		assert.Equal(t, fernTestValueMessage, obj.Message)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestSettersMarkExplicitCreateFeedbackCampaignsRequest(t *testing.T) {
	t.Run("SetCampaignID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateFeedbackCampaignsRequest{}
		var fernTestValueCampaignID string

		// Act
		obj.SetCampaignID(fernTestValueCampaignID)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetBlockID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateFeedbackCampaignsRequest{}
		var fernTestValueBlockID *int

		// Act
		obj.SetBlockID(fernTestValueBlockID)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetIsComplete_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateFeedbackCampaignsRequest{}
		var fernTestValueIsComplete *bool

		// Act
		obj.SetIsComplete(fernTestValueIsComplete)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetMessage_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateFeedbackCampaignsRequest{}
		var fernTestValueMessage string

		// Act
		obj.SetMessage(fernTestValueMessage)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersDeleteCampaignsRequest(t *testing.T) {
	t.Run("SetCampaignID", func(t *testing.T) {
		obj := &DeleteCampaignsRequest{}
		var fernTestValueCampaignID string
		obj.SetCampaignID(fernTestValueCampaignID)
		assert.Equal(t, fernTestValueCampaignID, obj.CampaignID)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestSettersMarkExplicitDeleteCampaignsRequest(t *testing.T) {
	t.Run("SetCampaignID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &DeleteCampaignsRequest{}
		var fernTestValueCampaignID string

		// Act
		obj.SetCampaignID(fernTestValueCampaignID)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersDeleteFeedbackCampaignsRequest(t *testing.T) {
	t.Run("SetCampaignID", func(t *testing.T) {
		obj := &DeleteFeedbackCampaignsRequest{}
		var fernTestValueCampaignID string
		obj.SetCampaignID(fernTestValueCampaignID)
		assert.Equal(t, fernTestValueCampaignID, obj.CampaignID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetFeedbackID", func(t *testing.T) {
		obj := &DeleteFeedbackCampaignsRequest{}
		var fernTestValueFeedbackID string
		obj.SetFeedbackID(fernTestValueFeedbackID)
		assert.Equal(t, fernTestValueFeedbackID, obj.FeedbackID)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestSettersMarkExplicitDeleteFeedbackCampaignsRequest(t *testing.T) {
	t.Run("SetCampaignID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &DeleteFeedbackCampaignsRequest{}
		var fernTestValueCampaignID string

		// Act
		obj.SetCampaignID(fernTestValueCampaignID)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetFeedbackID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &DeleteFeedbackCampaignsRequest{}
		var fernTestValueFeedbackID string

		// Act
		obj.SetFeedbackID(fernTestValueFeedbackID)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersGetCampaignsRequest(t *testing.T) {
	t.Run("SetCampaignID", func(t *testing.T) {
		obj := &GetCampaignsRequest{}
		var fernTestValueCampaignID string
		obj.SetCampaignID(fernTestValueCampaignID)
		assert.Equal(t, fernTestValueCampaignID, obj.CampaignID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetFields", func(t *testing.T) {
		obj := &GetCampaignsRequest{}
		var fernTestValueFields []*string
		obj.SetFields(fernTestValueFields)
		assert.Equal(t, fernTestValueFields, obj.Fields)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetExcludeFields", func(t *testing.T) {
		obj := &GetCampaignsRequest{}
		var fernTestValueExcludeFields []*string
		obj.SetExcludeFields(fernTestValueExcludeFields)
		assert.Equal(t, fernTestValueExcludeFields, obj.ExcludeFields)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetIncludeResendShortcutEligibility", func(t *testing.T) {
		obj := &GetCampaignsRequest{}
		var fernTestValueIncludeResendShortcutEligibility *bool
		obj.SetIncludeResendShortcutEligibility(fernTestValueIncludeResendShortcutEligibility)
		assert.Equal(t, fernTestValueIncludeResendShortcutEligibility, obj.IncludeResendShortcutEligibility)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetIncludeResendShortcutUsage", func(t *testing.T) {
		obj := &GetCampaignsRequest{}
		var fernTestValueIncludeResendShortcutUsage *bool
		obj.SetIncludeResendShortcutUsage(fernTestValueIncludeResendShortcutUsage)
		assert.Equal(t, fernTestValueIncludeResendShortcutUsage, obj.IncludeResendShortcutUsage)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestSettersMarkExplicitGetCampaignsRequest(t *testing.T) {
	t.Run("SetCampaignID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &GetCampaignsRequest{}
		var fernTestValueCampaignID string

		// Act
		obj.SetCampaignID(fernTestValueCampaignID)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetFields_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &GetCampaignsRequest{}
		var fernTestValueFields []*string

		// Act
		obj.SetFields(fernTestValueFields)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetExcludeFields_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &GetCampaignsRequest{}
		var fernTestValueExcludeFields []*string

		// Act
		obj.SetExcludeFields(fernTestValueExcludeFields)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetIncludeResendShortcutEligibility_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &GetCampaignsRequest{}
		var fernTestValueIncludeResendShortcutEligibility *bool

		// Act
		obj.SetIncludeResendShortcutEligibility(fernTestValueIncludeResendShortcutEligibility)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetIncludeResendShortcutUsage_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &GetCampaignsRequest{}
		var fernTestValueIncludeResendShortcutUsage *bool

		// Act
		obj.SetIncludeResendShortcutUsage(fernTestValueIncludeResendShortcutUsage)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersGetContentCampaignsRequest(t *testing.T) {
	t.Run("SetCampaignID", func(t *testing.T) {
		obj := &GetContentCampaignsRequest{}
		var fernTestValueCampaignID string
		obj.SetCampaignID(fernTestValueCampaignID)
		assert.Equal(t, fernTestValueCampaignID, obj.CampaignID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetFields", func(t *testing.T) {
		obj := &GetContentCampaignsRequest{}
		var fernTestValueFields []*string
		obj.SetFields(fernTestValueFields)
		assert.Equal(t, fernTestValueFields, obj.Fields)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetExcludeFields", func(t *testing.T) {
		obj := &GetContentCampaignsRequest{}
		var fernTestValueExcludeFields []*string
		obj.SetExcludeFields(fernTestValueExcludeFields)
		assert.Equal(t, fernTestValueExcludeFields, obj.ExcludeFields)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestSettersMarkExplicitGetContentCampaignsRequest(t *testing.T) {
	t.Run("SetCampaignID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &GetContentCampaignsRequest{}
		var fernTestValueCampaignID string

		// Act
		obj.SetCampaignID(fernTestValueCampaignID)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetFields_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &GetContentCampaignsRequest{}
		var fernTestValueFields []*string

		// Act
		obj.SetFields(fernTestValueFields)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetExcludeFields_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &GetContentCampaignsRequest{}
		var fernTestValueExcludeFields []*string

		// Act
		obj.SetExcludeFields(fernTestValueExcludeFields)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersGetFeedbackCampaignsRequest(t *testing.T) {
	t.Run("SetCampaignID", func(t *testing.T) {
		obj := &GetFeedbackCampaignsRequest{}
		var fernTestValueCampaignID string
		obj.SetCampaignID(fernTestValueCampaignID)
		assert.Equal(t, fernTestValueCampaignID, obj.CampaignID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetFeedbackID", func(t *testing.T) {
		obj := &GetFeedbackCampaignsRequest{}
		var fernTestValueFeedbackID string
		obj.SetFeedbackID(fernTestValueFeedbackID)
		assert.Equal(t, fernTestValueFeedbackID, obj.FeedbackID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetFields", func(t *testing.T) {
		obj := &GetFeedbackCampaignsRequest{}
		var fernTestValueFields []*string
		obj.SetFields(fernTestValueFields)
		assert.Equal(t, fernTestValueFields, obj.Fields)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetExcludeFields", func(t *testing.T) {
		obj := &GetFeedbackCampaignsRequest{}
		var fernTestValueExcludeFields []*string
		obj.SetExcludeFields(fernTestValueExcludeFields)
		assert.Equal(t, fernTestValueExcludeFields, obj.ExcludeFields)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestSettersMarkExplicitGetFeedbackCampaignsRequest(t *testing.T) {
	t.Run("SetCampaignID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &GetFeedbackCampaignsRequest{}
		var fernTestValueCampaignID string

		// Act
		obj.SetCampaignID(fernTestValueCampaignID)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetFeedbackID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &GetFeedbackCampaignsRequest{}
		var fernTestValueFeedbackID string

		// Act
		obj.SetFeedbackID(fernTestValueFeedbackID)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetFields_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &GetFeedbackCampaignsRequest{}
		var fernTestValueFields []*string

		// Act
		obj.SetFields(fernTestValueFields)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetExcludeFields_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &GetFeedbackCampaignsRequest{}
		var fernTestValueExcludeFields []*string

		// Act
		obj.SetExcludeFields(fernTestValueExcludeFields)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersListCampaignsRequest(t *testing.T) {
	t.Run("SetFields", func(t *testing.T) {
		obj := &ListCampaignsRequest{}
		var fernTestValueFields []*string
		obj.SetFields(fernTestValueFields)
		assert.Equal(t, fernTestValueFields, obj.Fields)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetExcludeFields", func(t *testing.T) {
		obj := &ListCampaignsRequest{}
		var fernTestValueExcludeFields []*string
		obj.SetExcludeFields(fernTestValueExcludeFields)
		assert.Equal(t, fernTestValueExcludeFields, obj.ExcludeFields)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetCount", func(t *testing.T) {
		obj := &ListCampaignsRequest{}
		var fernTestValueCount *int
		obj.SetCount(fernTestValueCount)
		assert.Equal(t, fernTestValueCount, obj.Count)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetOffset", func(t *testing.T) {
		obj := &ListCampaignsRequest{}
		var fernTestValueOffset *int
		obj.SetOffset(fernTestValueOffset)
		assert.Equal(t, fernTestValueOffset, obj.Offset)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetType", func(t *testing.T) {
		obj := &ListCampaignsRequest{}
		var fernTestValueType *ListCampaignsRequestType
		obj.SetType(fernTestValueType)
		assert.Equal(t, fernTestValueType, obj.Type)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetStatus", func(t *testing.T) {
		obj := &ListCampaignsRequest{}
		var fernTestValueStatus *ListCampaignsRequestStatus
		obj.SetStatus(fernTestValueStatus)
		assert.Equal(t, fernTestValueStatus, obj.Status)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetBeforeSendTime", func(t *testing.T) {
		obj := &ListCampaignsRequest{}
		var fernTestValueBeforeSendTime *time.Time
		obj.SetBeforeSendTime(fernTestValueBeforeSendTime)
		assert.Equal(t, fernTestValueBeforeSendTime, obj.BeforeSendTime)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSinceSendTime", func(t *testing.T) {
		obj := &ListCampaignsRequest{}
		var fernTestValueSinceSendTime *time.Time
		obj.SetSinceSendTime(fernTestValueSinceSendTime)
		assert.Equal(t, fernTestValueSinceSendTime, obj.SinceSendTime)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetBeforeCreateTime", func(t *testing.T) {
		obj := &ListCampaignsRequest{}
		var fernTestValueBeforeCreateTime *time.Time
		obj.SetBeforeCreateTime(fernTestValueBeforeCreateTime)
		assert.Equal(t, fernTestValueBeforeCreateTime, obj.BeforeCreateTime)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSinceCreateTime", func(t *testing.T) {
		obj := &ListCampaignsRequest{}
		var fernTestValueSinceCreateTime *time.Time
		obj.SetSinceCreateTime(fernTestValueSinceCreateTime)
		assert.Equal(t, fernTestValueSinceCreateTime, obj.SinceCreateTime)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetListID", func(t *testing.T) {
		obj := &ListCampaignsRequest{}
		var fernTestValueListID *string
		obj.SetListID(fernTestValueListID)
		assert.Equal(t, fernTestValueListID, obj.ListID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetFolderID", func(t *testing.T) {
		obj := &ListCampaignsRequest{}
		var fernTestValueFolderID *string
		obj.SetFolderID(fernTestValueFolderID)
		assert.Equal(t, fernTestValueFolderID, obj.FolderID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetMemberID", func(t *testing.T) {
		obj := &ListCampaignsRequest{}
		var fernTestValueMemberID *string
		obj.SetMemberID(fernTestValueMemberID)
		assert.Equal(t, fernTestValueMemberID, obj.MemberID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSortField", func(t *testing.T) {
		obj := &ListCampaignsRequest{}
		var fernTestValueSortField *ListCampaignsRequestSortField
		obj.SetSortField(fernTestValueSortField)
		assert.Equal(t, fernTestValueSortField, obj.SortField)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSortDir", func(t *testing.T) {
		obj := &ListCampaignsRequest{}
		var fernTestValueSortDir *ListCampaignsRequestSortDir
		obj.SetSortDir(fernTestValueSortDir)
		assert.Equal(t, fernTestValueSortDir, obj.SortDir)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetIncludeResendShortcutEligibility", func(t *testing.T) {
		obj := &ListCampaignsRequest{}
		var fernTestValueIncludeResendShortcutEligibility *bool
		obj.SetIncludeResendShortcutEligibility(fernTestValueIncludeResendShortcutEligibility)
		assert.Equal(t, fernTestValueIncludeResendShortcutEligibility, obj.IncludeResendShortcutEligibility)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetIncludeResendShortcutUsage", func(t *testing.T) {
		obj := &ListCampaignsRequest{}
		var fernTestValueIncludeResendShortcutUsage *bool
		obj.SetIncludeResendShortcutUsage(fernTestValueIncludeResendShortcutUsage)
		assert.Equal(t, fernTestValueIncludeResendShortcutUsage, obj.IncludeResendShortcutUsage)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestSettersMarkExplicitListCampaignsRequest(t *testing.T) {
	t.Run("SetFields_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListCampaignsRequest{}
		var fernTestValueFields []*string

		// Act
		obj.SetFields(fernTestValueFields)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetExcludeFields_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListCampaignsRequest{}
		var fernTestValueExcludeFields []*string

		// Act
		obj.SetExcludeFields(fernTestValueExcludeFields)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetCount_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListCampaignsRequest{}
		var fernTestValueCount *int

		// Act
		obj.SetCount(fernTestValueCount)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetOffset_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListCampaignsRequest{}
		var fernTestValueOffset *int

		// Act
		obj.SetOffset(fernTestValueOffset)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetType_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListCampaignsRequest{}
		var fernTestValueType *ListCampaignsRequestType

		// Act
		obj.SetType(fernTestValueType)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetStatus_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListCampaignsRequest{}
		var fernTestValueStatus *ListCampaignsRequestStatus

		// Act
		obj.SetStatus(fernTestValueStatus)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetBeforeSendTime_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListCampaignsRequest{}
		var fernTestValueBeforeSendTime *time.Time

		// Act
		obj.SetBeforeSendTime(fernTestValueBeforeSendTime)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetSinceSendTime_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListCampaignsRequest{}
		var fernTestValueSinceSendTime *time.Time

		// Act
		obj.SetSinceSendTime(fernTestValueSinceSendTime)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetBeforeCreateTime_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListCampaignsRequest{}
		var fernTestValueBeforeCreateTime *time.Time

		// Act
		obj.SetBeforeCreateTime(fernTestValueBeforeCreateTime)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetSinceCreateTime_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListCampaignsRequest{}
		var fernTestValueSinceCreateTime *time.Time

		// Act
		obj.SetSinceCreateTime(fernTestValueSinceCreateTime)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetListID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListCampaignsRequest{}
		var fernTestValueListID *string

		// Act
		obj.SetListID(fernTestValueListID)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetFolderID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListCampaignsRequest{}
		var fernTestValueFolderID *string

		// Act
		obj.SetFolderID(fernTestValueFolderID)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetMemberID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListCampaignsRequest{}
		var fernTestValueMemberID *string

		// Act
		obj.SetMemberID(fernTestValueMemberID)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetSortField_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListCampaignsRequest{}
		var fernTestValueSortField *ListCampaignsRequestSortField

		// Act
		obj.SetSortField(fernTestValueSortField)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetSortDir_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListCampaignsRequest{}
		var fernTestValueSortDir *ListCampaignsRequestSortDir

		// Act
		obj.SetSortDir(fernTestValueSortDir)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetIncludeResendShortcutEligibility_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListCampaignsRequest{}
		var fernTestValueIncludeResendShortcutEligibility *bool

		// Act
		obj.SetIncludeResendShortcutEligibility(fernTestValueIncludeResendShortcutEligibility)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetIncludeResendShortcutUsage_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListCampaignsRequest{}
		var fernTestValueIncludeResendShortcutUsage *bool

		// Act
		obj.SetIncludeResendShortcutUsage(fernTestValueIncludeResendShortcutUsage)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersListFeedbackCampaignsRequest(t *testing.T) {
	t.Run("SetCampaignID", func(t *testing.T) {
		obj := &ListFeedbackCampaignsRequest{}
		var fernTestValueCampaignID string
		obj.SetCampaignID(fernTestValueCampaignID)
		assert.Equal(t, fernTestValueCampaignID, obj.CampaignID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetFields", func(t *testing.T) {
		obj := &ListFeedbackCampaignsRequest{}
		var fernTestValueFields []*string
		obj.SetFields(fernTestValueFields)
		assert.Equal(t, fernTestValueFields, obj.Fields)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetExcludeFields", func(t *testing.T) {
		obj := &ListFeedbackCampaignsRequest{}
		var fernTestValueExcludeFields []*string
		obj.SetExcludeFields(fernTestValueExcludeFields)
		assert.Equal(t, fernTestValueExcludeFields, obj.ExcludeFields)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestSettersMarkExplicitListFeedbackCampaignsRequest(t *testing.T) {
	t.Run("SetCampaignID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsRequest{}
		var fernTestValueCampaignID string

		// Act
		obj.SetCampaignID(fernTestValueCampaignID)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetFields_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsRequest{}
		var fernTestValueFields []*string

		// Act
		obj.SetFields(fernTestValueFields)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetExcludeFields_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsRequest{}
		var fernTestValueExcludeFields []*string

		// Act
		obj.SetExcludeFields(fernTestValueExcludeFields)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersListSendChecklistCampaignsRequest(t *testing.T) {
	t.Run("SetCampaignID", func(t *testing.T) {
		obj := &ListSendChecklistCampaignsRequest{}
		var fernTestValueCampaignID string
		obj.SetCampaignID(fernTestValueCampaignID)
		assert.Equal(t, fernTestValueCampaignID, obj.CampaignID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetFields", func(t *testing.T) {
		obj := &ListSendChecklistCampaignsRequest{}
		var fernTestValueFields []*string
		obj.SetFields(fernTestValueFields)
		assert.Equal(t, fernTestValueFields, obj.Fields)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetExcludeFields", func(t *testing.T) {
		obj := &ListSendChecklistCampaignsRequest{}
		var fernTestValueExcludeFields []*string
		obj.SetExcludeFields(fernTestValueExcludeFields)
		assert.Equal(t, fernTestValueExcludeFields, obj.ExcludeFields)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestSettersMarkExplicitListSendChecklistCampaignsRequest(t *testing.T) {
	t.Run("SetCampaignID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListSendChecklistCampaignsRequest{}
		var fernTestValueCampaignID string

		// Act
		obj.SetCampaignID(fernTestValueCampaignID)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetFields_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListSendChecklistCampaignsRequest{}
		var fernTestValueFields []*string

		// Act
		obj.SetFields(fernTestValueFields)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetExcludeFields_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListSendChecklistCampaignsRequest{}
		var fernTestValueExcludeFields []*string

		// Act
		obj.SetExcludeFields(fernTestValueExcludeFields)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersCampaignContent(t *testing.T) {
	t.Run("SetLinks", func(t *testing.T) {
		obj := &CampaignContent{}
		var fernTestValueLinks []*CampaignContentLinksItem
		obj.SetLinks(fernTestValueLinks)
		assert.Equal(t, fernTestValueLinks, obj.Links)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetArchiveHTML", func(t *testing.T) {
		obj := &CampaignContent{}
		var fernTestValueArchiveHTML *string
		obj.SetArchiveHTML(fernTestValueArchiveHTML)
		assert.Equal(t, fernTestValueArchiveHTML, obj.ArchiveHTML)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetHTML", func(t *testing.T) {
		obj := &CampaignContent{}
		var fernTestValueHTML *string
		obj.SetHTML(fernTestValueHTML)
		assert.Equal(t, fernTestValueHTML, obj.HTML)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetPlainText", func(t *testing.T) {
		obj := &CampaignContent{}
		var fernTestValuePlainText *string
		obj.SetPlainText(fernTestValuePlainText)
		assert.Equal(t, fernTestValuePlainText, obj.PlainText)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetVariateContents", func(t *testing.T) {
		obj := &CampaignContent{}
		var fernTestValueVariateContents []*CampaignContentVariateContentsItem
		obj.SetVariateContents(fernTestValueVariateContents)
		assert.Equal(t, fernTestValueVariateContents, obj.VariateContents)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersCampaignContent(t *testing.T) {
	t.Run("GetLinks", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignContent{}
		var expected []*CampaignContentLinksItem
		obj.Links = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetLinks(), "getter should return the property value")
	})

	t.Run("GetLinks_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignContent{}
		obj.Links = nil

		// Act & Assert
		assert.Nil(t, obj.GetLinks(), "getter should return nil when property is nil")
	})

	t.Run("GetLinks_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CampaignContent
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetLinks() // Should return zero value
	})

	t.Run("GetArchiveHTML", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignContent{}
		var expected *string
		obj.ArchiveHTML = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetArchiveHTML(), "getter should return the property value")
	})

	t.Run("GetArchiveHTML_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignContent{}
		obj.ArchiveHTML = nil

		// Act & Assert
		assert.Nil(t, obj.GetArchiveHTML(), "getter should return nil when property is nil")
	})

	t.Run("GetArchiveHTML_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CampaignContent
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetArchiveHTML() // Should return zero value
	})

	t.Run("GetHTML", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignContent{}
		var expected *string
		obj.HTML = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetHTML(), "getter should return the property value")
	})

	t.Run("GetHTML_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignContent{}
		obj.HTML = nil

		// Act & Assert
		assert.Nil(t, obj.GetHTML(), "getter should return nil when property is nil")
	})

	t.Run("GetHTML_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CampaignContent
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetHTML() // Should return zero value
	})

	t.Run("GetPlainText", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignContent{}
		var expected *string
		obj.PlainText = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetPlainText(), "getter should return the property value")
	})

	t.Run("GetPlainText_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignContent{}
		obj.PlainText = nil

		// Act & Assert
		assert.Nil(t, obj.GetPlainText(), "getter should return nil when property is nil")
	})

	t.Run("GetPlainText_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CampaignContent
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetPlainText() // Should return zero value
	})

	t.Run("GetVariateContents", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignContent{}
		var expected []*CampaignContentVariateContentsItem
		obj.VariateContents = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetVariateContents(), "getter should return the property value")
	})

	t.Run("GetVariateContents_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignContent{}
		obj.VariateContents = nil

		// Act & Assert
		assert.Nil(t, obj.GetVariateContents(), "getter should return nil when property is nil")
	})

	t.Run("GetVariateContents_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CampaignContent
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetVariateContents() // Should return zero value
	})

}

func TestSettersMarkExplicitCampaignContent(t *testing.T) {
	t.Run("SetLinks_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignContent{}
		var fernTestValueLinks []*CampaignContentLinksItem

		// Act
		obj.SetLinks(fernTestValueLinks)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetArchiveHTML_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignContent{}
		var fernTestValueArchiveHTML *string

		// Act
		obj.SetArchiveHTML(fernTestValueArchiveHTML)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetHTML_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignContent{}
		var fernTestValueHTML *string

		// Act
		obj.SetHTML(fernTestValueHTML)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetPlainText_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignContent{}
		var fernTestValuePlainText *string

		// Act
		obj.SetPlainText(fernTestValuePlainText)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetVariateContents_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignContent{}
		var fernTestValueVariateContents []*CampaignContentVariateContentsItem

		// Act
		obj.SetVariateContents(fernTestValueVariateContents)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersCampaignContentLinksItem(t *testing.T) {
	t.Run("SetHref", func(t *testing.T) {
		obj := &CampaignContentLinksItem{}
		var fernTestValueHref *string
		obj.SetHref(fernTestValueHref)
		assert.Equal(t, fernTestValueHref, obj.Href)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetMethod", func(t *testing.T) {
		obj := &CampaignContentLinksItem{}
		var fernTestValueMethod *CampaignContentLinksItemMethod
		obj.SetMethod(fernTestValueMethod)
		assert.Equal(t, fernTestValueMethod, obj.Method)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetRel", func(t *testing.T) {
		obj := &CampaignContentLinksItem{}
		var fernTestValueRel *string
		obj.SetRel(fernTestValueRel)
		assert.Equal(t, fernTestValueRel, obj.Rel)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSchema", func(t *testing.T) {
		obj := &CampaignContentLinksItem{}
		var fernTestValueSchema *string
		obj.SetSchema(fernTestValueSchema)
		assert.Equal(t, fernTestValueSchema, obj.Schema)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetTargetSchema", func(t *testing.T) {
		obj := &CampaignContentLinksItem{}
		var fernTestValueTargetSchema *string
		obj.SetTargetSchema(fernTestValueTargetSchema)
		assert.Equal(t, fernTestValueTargetSchema, obj.TargetSchema)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersCampaignContentLinksItem(t *testing.T) {
	t.Run("GetHref", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignContentLinksItem{}
		var expected *string
		obj.Href = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetHref(), "getter should return the property value")
	})

	t.Run("GetHref_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignContentLinksItem{}
		obj.Href = nil

		// Act & Assert
		assert.Nil(t, obj.GetHref(), "getter should return nil when property is nil")
	})

	t.Run("GetHref_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CampaignContentLinksItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetHref() // Should return zero value
	})

	t.Run("GetMethod", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignContentLinksItem{}
		var expected *CampaignContentLinksItemMethod
		obj.Method = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetMethod(), "getter should return the property value")
	})

	t.Run("GetMethod_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignContentLinksItem{}
		obj.Method = nil

		// Act & Assert
		assert.Nil(t, obj.GetMethod(), "getter should return nil when property is nil")
	})

	t.Run("GetMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CampaignContentLinksItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetMethod() // Should return zero value
	})

	t.Run("GetRel", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignContentLinksItem{}
		var expected *string
		obj.Rel = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetRel(), "getter should return the property value")
	})

	t.Run("GetRel_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignContentLinksItem{}
		obj.Rel = nil

		// Act & Assert
		assert.Nil(t, obj.GetRel(), "getter should return nil when property is nil")
	})

	t.Run("GetRel_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CampaignContentLinksItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetRel() // Should return zero value
	})

	t.Run("GetSchema", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignContentLinksItem{}
		var expected *string
		obj.Schema = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetSchema(), "getter should return the property value")
	})

	t.Run("GetSchema_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignContentLinksItem{}
		obj.Schema = nil

		// Act & Assert
		assert.Nil(t, obj.GetSchema(), "getter should return nil when property is nil")
	})

	t.Run("GetSchema_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CampaignContentLinksItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetSchema() // Should return zero value
	})

	t.Run("GetTargetSchema", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignContentLinksItem{}
		var expected *string
		obj.TargetSchema = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetTargetSchema(), "getter should return the property value")
	})

	t.Run("GetTargetSchema_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignContentLinksItem{}
		obj.TargetSchema = nil

		// Act & Assert
		assert.Nil(t, obj.GetTargetSchema(), "getter should return nil when property is nil")
	})

	t.Run("GetTargetSchema_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CampaignContentLinksItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetTargetSchema() // Should return zero value
	})

}

func TestSettersMarkExplicitCampaignContentLinksItem(t *testing.T) {
	t.Run("SetHref_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignContentLinksItem{}
		var fernTestValueHref *string

		// Act
		obj.SetHref(fernTestValueHref)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetMethod_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignContentLinksItem{}
		var fernTestValueMethod *CampaignContentLinksItemMethod

		// Act
		obj.SetMethod(fernTestValueMethod)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetRel_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignContentLinksItem{}
		var fernTestValueRel *string

		// Act
		obj.SetRel(fernTestValueRel)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetSchema_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignContentLinksItem{}
		var fernTestValueSchema *string

		// Act
		obj.SetSchema(fernTestValueSchema)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetTargetSchema_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignContentLinksItem{}
		var fernTestValueTargetSchema *string

		// Act
		obj.SetTargetSchema(fernTestValueTargetSchema)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersCampaignContentVariateContentsItem(t *testing.T) {
	t.Run("SetContentLabel", func(t *testing.T) {
		obj := &CampaignContentVariateContentsItem{}
		var fernTestValueContentLabel *string
		obj.SetContentLabel(fernTestValueContentLabel)
		assert.Equal(t, fernTestValueContentLabel, obj.ContentLabel)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetHTML", func(t *testing.T) {
		obj := &CampaignContentVariateContentsItem{}
		var fernTestValueHTML *string
		obj.SetHTML(fernTestValueHTML)
		assert.Equal(t, fernTestValueHTML, obj.HTML)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetPlainText", func(t *testing.T) {
		obj := &CampaignContentVariateContentsItem{}
		var fernTestValuePlainText *string
		obj.SetPlainText(fernTestValuePlainText)
		assert.Equal(t, fernTestValuePlainText, obj.PlainText)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersCampaignContentVariateContentsItem(t *testing.T) {
	t.Run("GetContentLabel", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignContentVariateContentsItem{}
		var expected *string
		obj.ContentLabel = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetContentLabel(), "getter should return the property value")
	})

	t.Run("GetContentLabel_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignContentVariateContentsItem{}
		obj.ContentLabel = nil

		// Act & Assert
		assert.Nil(t, obj.GetContentLabel(), "getter should return nil when property is nil")
	})

	t.Run("GetContentLabel_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CampaignContentVariateContentsItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetContentLabel() // Should return zero value
	})

	t.Run("GetHTML", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignContentVariateContentsItem{}
		var expected *string
		obj.HTML = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetHTML(), "getter should return the property value")
	})

	t.Run("GetHTML_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignContentVariateContentsItem{}
		obj.HTML = nil

		// Act & Assert
		assert.Nil(t, obj.GetHTML(), "getter should return nil when property is nil")
	})

	t.Run("GetHTML_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CampaignContentVariateContentsItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetHTML() // Should return zero value
	})

	t.Run("GetPlainText", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignContentVariateContentsItem{}
		var expected *string
		obj.PlainText = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetPlainText(), "getter should return the property value")
	})

	t.Run("GetPlainText_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignContentVariateContentsItem{}
		obj.PlainText = nil

		// Act & Assert
		assert.Nil(t, obj.GetPlainText(), "getter should return nil when property is nil")
	})

	t.Run("GetPlainText_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CampaignContentVariateContentsItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetPlainText() // Should return zero value
	})

}

func TestSettersMarkExplicitCampaignContentVariateContentsItem(t *testing.T) {
	t.Run("SetContentLabel_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignContentVariateContentsItem{}
		var fernTestValueContentLabel *string

		// Act
		obj.SetContentLabel(fernTestValueContentLabel)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetHTML_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignContentVariateContentsItem{}
		var fernTestValueHTML *string

		// Act
		obj.SetHTML(fernTestValueHTML)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetPlainText_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignContentVariateContentsItem{}
		var fernTestValuePlainText *string

		// Act
		obj.SetPlainText(fernTestValuePlainText)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersCampaignFeedback(t *testing.T) {
	t.Run("SetLinks", func(t *testing.T) {
		obj := &CampaignFeedback{}
		var fernTestValueLinks []*CampaignFeedbackLinksItem
		obj.SetLinks(fernTestValueLinks)
		assert.Equal(t, fernTestValueLinks, obj.Links)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetBlockID", func(t *testing.T) {
		obj := &CampaignFeedback{}
		var fernTestValueBlockID *int
		obj.SetBlockID(fernTestValueBlockID)
		assert.Equal(t, fernTestValueBlockID, obj.BlockID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetCampaignID", func(t *testing.T) {
		obj := &CampaignFeedback{}
		var fernTestValueCampaignID *string
		obj.SetCampaignID(fernTestValueCampaignID)
		assert.Equal(t, fernTestValueCampaignID, obj.CampaignID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetCreatedAt", func(t *testing.T) {
		obj := &CampaignFeedback{}
		var fernTestValueCreatedAt *time.Time
		obj.SetCreatedAt(fernTestValueCreatedAt)
		assert.Equal(t, fernTestValueCreatedAt, obj.CreatedAt)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetCreatedBy", func(t *testing.T) {
		obj := &CampaignFeedback{}
		var fernTestValueCreatedBy *string
		obj.SetCreatedBy(fernTestValueCreatedBy)
		assert.Equal(t, fernTestValueCreatedBy, obj.CreatedBy)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetFeedbackID", func(t *testing.T) {
		obj := &CampaignFeedback{}
		var fernTestValueFeedbackID *int
		obj.SetFeedbackID(fernTestValueFeedbackID)
		assert.Equal(t, fernTestValueFeedbackID, obj.FeedbackID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetIsComplete", func(t *testing.T) {
		obj := &CampaignFeedback{}
		var fernTestValueIsComplete *bool
		obj.SetIsComplete(fernTestValueIsComplete)
		assert.Equal(t, fernTestValueIsComplete, obj.IsComplete)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetMessage", func(t *testing.T) {
		obj := &CampaignFeedback{}
		var fernTestValueMessage *string
		obj.SetMessage(fernTestValueMessage)
		assert.Equal(t, fernTestValueMessage, obj.Message)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetParentID", func(t *testing.T) {
		obj := &CampaignFeedback{}
		var fernTestValueParentID *int
		obj.SetParentID(fernTestValueParentID)
		assert.Equal(t, fernTestValueParentID, obj.ParentID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSource", func(t *testing.T) {
		obj := &CampaignFeedback{}
		var fernTestValueSource *CampaignFeedbackSource
		obj.SetSource(fernTestValueSource)
		assert.Equal(t, fernTestValueSource, obj.Source)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetUpdatedAt", func(t *testing.T) {
		obj := &CampaignFeedback{}
		var fernTestValueUpdatedAt *time.Time
		obj.SetUpdatedAt(fernTestValueUpdatedAt)
		assert.Equal(t, fernTestValueUpdatedAt, obj.UpdatedAt)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersCampaignFeedback(t *testing.T) {
	t.Run("GetLinks", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignFeedback{}
		var expected []*CampaignFeedbackLinksItem
		obj.Links = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetLinks(), "getter should return the property value")
	})

	t.Run("GetLinks_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignFeedback{}
		obj.Links = nil

		// Act & Assert
		assert.Nil(t, obj.GetLinks(), "getter should return nil when property is nil")
	})

	t.Run("GetLinks_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CampaignFeedback
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetLinks() // Should return zero value
	})

	t.Run("GetBlockID", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignFeedback{}
		var expected *int
		obj.BlockID = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetBlockID(), "getter should return the property value")
	})

	t.Run("GetBlockID_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignFeedback{}
		obj.BlockID = nil

		// Act & Assert
		assert.Nil(t, obj.GetBlockID(), "getter should return nil when property is nil")
	})

	t.Run("GetBlockID_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CampaignFeedback
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetBlockID() // Should return zero value
	})

	t.Run("GetCampaignID", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignFeedback{}
		var expected *string
		obj.CampaignID = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetCampaignID(), "getter should return the property value")
	})

	t.Run("GetCampaignID_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignFeedback{}
		obj.CampaignID = nil

		// Act & Assert
		assert.Nil(t, obj.GetCampaignID(), "getter should return nil when property is nil")
	})

	t.Run("GetCampaignID_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CampaignFeedback
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetCampaignID() // Should return zero value
	})

	t.Run("GetCreatedAt", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignFeedback{}
		var expected *time.Time
		obj.CreatedAt = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetCreatedAt(), "getter should return the property value")
	})

	t.Run("GetCreatedAt_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignFeedback{}
		obj.CreatedAt = nil

		// Act & Assert
		assert.Nil(t, obj.GetCreatedAt(), "getter should return nil when property is nil")
	})

	t.Run("GetCreatedAt_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CampaignFeedback
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetCreatedAt() // Should return zero value
	})

	t.Run("GetCreatedBy", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignFeedback{}
		var expected *string
		obj.CreatedBy = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetCreatedBy(), "getter should return the property value")
	})

	t.Run("GetCreatedBy_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignFeedback{}
		obj.CreatedBy = nil

		// Act & Assert
		assert.Nil(t, obj.GetCreatedBy(), "getter should return nil when property is nil")
	})

	t.Run("GetCreatedBy_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CampaignFeedback
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetCreatedBy() // Should return zero value
	})

	t.Run("GetFeedbackID", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignFeedback{}
		var expected *int
		obj.FeedbackID = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetFeedbackID(), "getter should return the property value")
	})

	t.Run("GetFeedbackID_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignFeedback{}
		obj.FeedbackID = nil

		// Act & Assert
		assert.Nil(t, obj.GetFeedbackID(), "getter should return nil when property is nil")
	})

	t.Run("GetFeedbackID_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CampaignFeedback
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetFeedbackID() // Should return zero value
	})

	t.Run("GetIsComplete", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignFeedback{}
		var expected *bool
		obj.IsComplete = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetIsComplete(), "getter should return the property value")
	})

	t.Run("GetIsComplete_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignFeedback{}
		obj.IsComplete = nil

		// Act & Assert
		assert.Nil(t, obj.GetIsComplete(), "getter should return nil when property is nil")
	})

	t.Run("GetIsComplete_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CampaignFeedback
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetIsComplete() // Should return zero value
	})

	t.Run("GetMessage", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignFeedback{}
		var expected *string
		obj.Message = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetMessage(), "getter should return the property value")
	})

	t.Run("GetMessage_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignFeedback{}
		obj.Message = nil

		// Act & Assert
		assert.Nil(t, obj.GetMessage(), "getter should return nil when property is nil")
	})

	t.Run("GetMessage_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CampaignFeedback
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetMessage() // Should return zero value
	})

	t.Run("GetParentID", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignFeedback{}
		var expected *int
		obj.ParentID = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetParentID(), "getter should return the property value")
	})

	t.Run("GetParentID_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignFeedback{}
		obj.ParentID = nil

		// Act & Assert
		assert.Nil(t, obj.GetParentID(), "getter should return nil when property is nil")
	})

	t.Run("GetParentID_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CampaignFeedback
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetParentID() // Should return zero value
	})

	t.Run("GetSource", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignFeedback{}
		var expected *CampaignFeedbackSource
		obj.Source = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetSource(), "getter should return the property value")
	})

	t.Run("GetSource_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignFeedback{}
		obj.Source = nil

		// Act & Assert
		assert.Nil(t, obj.GetSource(), "getter should return nil when property is nil")
	})

	t.Run("GetSource_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CampaignFeedback
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetSource() // Should return zero value
	})

	t.Run("GetUpdatedAt", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignFeedback{}
		var expected *time.Time
		obj.UpdatedAt = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetUpdatedAt(), "getter should return the property value")
	})

	t.Run("GetUpdatedAt_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignFeedback{}
		obj.UpdatedAt = nil

		// Act & Assert
		assert.Nil(t, obj.GetUpdatedAt(), "getter should return nil when property is nil")
	})

	t.Run("GetUpdatedAt_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CampaignFeedback
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetUpdatedAt() // Should return zero value
	})

}

func TestSettersMarkExplicitCampaignFeedback(t *testing.T) {
	t.Run("SetLinks_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignFeedback{}
		var fernTestValueLinks []*CampaignFeedbackLinksItem

		// Act
		obj.SetLinks(fernTestValueLinks)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetBlockID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignFeedback{}
		var fernTestValueBlockID *int

		// Act
		obj.SetBlockID(fernTestValueBlockID)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetCampaignID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignFeedback{}
		var fernTestValueCampaignID *string

		// Act
		obj.SetCampaignID(fernTestValueCampaignID)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetCreatedAt_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignFeedback{}
		var fernTestValueCreatedAt *time.Time

		// Act
		obj.SetCreatedAt(fernTestValueCreatedAt)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetCreatedBy_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignFeedback{}
		var fernTestValueCreatedBy *string

		// Act
		obj.SetCreatedBy(fernTestValueCreatedBy)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetFeedbackID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignFeedback{}
		var fernTestValueFeedbackID *int

		// Act
		obj.SetFeedbackID(fernTestValueFeedbackID)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetIsComplete_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignFeedback{}
		var fernTestValueIsComplete *bool

		// Act
		obj.SetIsComplete(fernTestValueIsComplete)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetMessage_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignFeedback{}
		var fernTestValueMessage *string

		// Act
		obj.SetMessage(fernTestValueMessage)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetParentID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignFeedback{}
		var fernTestValueParentID *int

		// Act
		obj.SetParentID(fernTestValueParentID)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetSource_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignFeedback{}
		var fernTestValueSource *CampaignFeedbackSource

		// Act
		obj.SetSource(fernTestValueSource)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetUpdatedAt_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignFeedback{}
		var fernTestValueUpdatedAt *time.Time

		// Act
		obj.SetUpdatedAt(fernTestValueUpdatedAt)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersCampaignFeedbackLinksItem(t *testing.T) {
	t.Run("SetHref", func(t *testing.T) {
		obj := &CampaignFeedbackLinksItem{}
		var fernTestValueHref *string
		obj.SetHref(fernTestValueHref)
		assert.Equal(t, fernTestValueHref, obj.Href)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetMethod", func(t *testing.T) {
		obj := &CampaignFeedbackLinksItem{}
		var fernTestValueMethod *CampaignFeedbackLinksItemMethod
		obj.SetMethod(fernTestValueMethod)
		assert.Equal(t, fernTestValueMethod, obj.Method)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetRel", func(t *testing.T) {
		obj := &CampaignFeedbackLinksItem{}
		var fernTestValueRel *string
		obj.SetRel(fernTestValueRel)
		assert.Equal(t, fernTestValueRel, obj.Rel)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSchema", func(t *testing.T) {
		obj := &CampaignFeedbackLinksItem{}
		var fernTestValueSchema *string
		obj.SetSchema(fernTestValueSchema)
		assert.Equal(t, fernTestValueSchema, obj.Schema)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetTargetSchema", func(t *testing.T) {
		obj := &CampaignFeedbackLinksItem{}
		var fernTestValueTargetSchema *string
		obj.SetTargetSchema(fernTestValueTargetSchema)
		assert.Equal(t, fernTestValueTargetSchema, obj.TargetSchema)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersCampaignFeedbackLinksItem(t *testing.T) {
	t.Run("GetHref", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignFeedbackLinksItem{}
		var expected *string
		obj.Href = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetHref(), "getter should return the property value")
	})

	t.Run("GetHref_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignFeedbackLinksItem{}
		obj.Href = nil

		// Act & Assert
		assert.Nil(t, obj.GetHref(), "getter should return nil when property is nil")
	})

	t.Run("GetHref_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CampaignFeedbackLinksItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetHref() // Should return zero value
	})

	t.Run("GetMethod", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignFeedbackLinksItem{}
		var expected *CampaignFeedbackLinksItemMethod
		obj.Method = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetMethod(), "getter should return the property value")
	})

	t.Run("GetMethod_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignFeedbackLinksItem{}
		obj.Method = nil

		// Act & Assert
		assert.Nil(t, obj.GetMethod(), "getter should return nil when property is nil")
	})

	t.Run("GetMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CampaignFeedbackLinksItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetMethod() // Should return zero value
	})

	t.Run("GetRel", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignFeedbackLinksItem{}
		var expected *string
		obj.Rel = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetRel(), "getter should return the property value")
	})

	t.Run("GetRel_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignFeedbackLinksItem{}
		obj.Rel = nil

		// Act & Assert
		assert.Nil(t, obj.GetRel(), "getter should return nil when property is nil")
	})

	t.Run("GetRel_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CampaignFeedbackLinksItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetRel() // Should return zero value
	})

	t.Run("GetSchema", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignFeedbackLinksItem{}
		var expected *string
		obj.Schema = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetSchema(), "getter should return the property value")
	})

	t.Run("GetSchema_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignFeedbackLinksItem{}
		obj.Schema = nil

		// Act & Assert
		assert.Nil(t, obj.GetSchema(), "getter should return nil when property is nil")
	})

	t.Run("GetSchema_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CampaignFeedbackLinksItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetSchema() // Should return zero value
	})

	t.Run("GetTargetSchema", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignFeedbackLinksItem{}
		var expected *string
		obj.TargetSchema = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetTargetSchema(), "getter should return the property value")
	})

	t.Run("GetTargetSchema_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignFeedbackLinksItem{}
		obj.TargetSchema = nil

		// Act & Assert
		assert.Nil(t, obj.GetTargetSchema(), "getter should return nil when property is nil")
	})

	t.Run("GetTargetSchema_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CampaignFeedbackLinksItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetTargetSchema() // Should return zero value
	})

}

func TestSettersMarkExplicitCampaignFeedbackLinksItem(t *testing.T) {
	t.Run("SetHref_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignFeedbackLinksItem{}
		var fernTestValueHref *string

		// Act
		obj.SetHref(fernTestValueHref)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetMethod_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignFeedbackLinksItem{}
		var fernTestValueMethod *CampaignFeedbackLinksItemMethod

		// Act
		obj.SetMethod(fernTestValueMethod)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetRel_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignFeedbackLinksItem{}
		var fernTestValueRel *string

		// Act
		obj.SetRel(fernTestValueRel)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetSchema_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignFeedbackLinksItem{}
		var fernTestValueSchema *string

		// Act
		obj.SetSchema(fernTestValueSchema)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetTargetSchema_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignFeedbackLinksItem{}
		var fernTestValueTargetSchema *string

		// Act
		obj.SetTargetSchema(fernTestValueTargetSchema)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersCreateActionScheduleCampaignsRequestBatchDelivery(t *testing.T) {
	t.Run("SetBatchCount", func(t *testing.T) {
		obj := &CreateActionScheduleCampaignsRequestBatchDelivery{}
		var fernTestValueBatchCount int
		obj.SetBatchCount(fernTestValueBatchCount)
		assert.Equal(t, fernTestValueBatchCount, obj.BatchCount)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetBatchDelay", func(t *testing.T) {
		obj := &CreateActionScheduleCampaignsRequestBatchDelivery{}
		var fernTestValueBatchDelay int
		obj.SetBatchDelay(fernTestValueBatchDelay)
		assert.Equal(t, fernTestValueBatchDelay, obj.BatchDelay)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersCreateActionScheduleCampaignsRequestBatchDelivery(t *testing.T) {
	t.Run("GetBatchCount", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateActionScheduleCampaignsRequestBatchDelivery{}
		var expected int
		obj.BatchCount = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetBatchCount(), "getter should return the property value")
	})

	t.Run("GetBatchCount_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateActionScheduleCampaignsRequestBatchDelivery
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetBatchCount() // Should return zero value
	})

	t.Run("GetBatchDelay", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateActionScheduleCampaignsRequestBatchDelivery{}
		var expected int
		obj.BatchDelay = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetBatchDelay(), "getter should return the property value")
	})

	t.Run("GetBatchDelay_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateActionScheduleCampaignsRequestBatchDelivery
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetBatchDelay() // Should return zero value
	})

}

func TestSettersMarkExplicitCreateActionScheduleCampaignsRequestBatchDelivery(t *testing.T) {
	t.Run("SetBatchCount_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateActionScheduleCampaignsRequestBatchDelivery{}
		var fernTestValueBatchCount int

		// Act
		obj.SetBatchCount(fernTestValueBatchCount)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetBatchDelay_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateActionScheduleCampaignsRequestBatchDelivery{}
		var fernTestValueBatchDelay int

		// Act
		obj.SetBatchDelay(fernTestValueBatchDelay)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersCreateCampaignsRequestRecipients(t *testing.T) {
	t.Run("SetListID", func(t *testing.T) {
		obj := &CreateCampaignsRequestRecipients{}
		var fernTestValueListID string
		obj.SetListID(fernTestValueListID)
		assert.Equal(t, fernTestValueListID, obj.ListID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSegmentOpts", func(t *testing.T) {
		obj := &CreateCampaignsRequestRecipients{}
		var fernTestValueSegmentOpts *CreateCampaignsRequestRecipientsSegmentOpts
		obj.SetSegmentOpts(fernTestValueSegmentOpts)
		assert.Equal(t, fernTestValueSegmentOpts, obj.SegmentOpts)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSegments", func(t *testing.T) {
		obj := &CreateCampaignsRequestRecipients{}
		var fernTestValueSegments *CreateCampaignsRequestRecipientsSegments
		obj.SetSegments(fernTestValueSegments)
		assert.Equal(t, fernTestValueSegments, obj.Segments)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersCreateCampaignsRequestRecipients(t *testing.T) {
	t.Run("GetListID", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRecipients{}
		var expected string
		obj.ListID = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetListID(), "getter should return the property value")
	})

	t.Run("GetListID_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestRecipients
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetListID() // Should return zero value
	})

	t.Run("GetSegmentOpts", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRecipients{}
		var expected *CreateCampaignsRequestRecipientsSegmentOpts
		obj.SegmentOpts = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetSegmentOpts(), "getter should return the property value")
	})

	t.Run("GetSegmentOpts_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRecipients{}
		obj.SegmentOpts = nil

		// Act & Assert
		assert.Nil(t, obj.GetSegmentOpts(), "getter should return nil when property is nil")
	})

	t.Run("GetSegmentOpts_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestRecipients
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetSegmentOpts() // Should return zero value
	})

	t.Run("GetSegments", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRecipients{}
		var expected *CreateCampaignsRequestRecipientsSegments
		obj.Segments = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetSegments(), "getter should return the property value")
	})

	t.Run("GetSegments_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRecipients{}
		obj.Segments = nil

		// Act & Assert
		assert.Nil(t, obj.GetSegments(), "getter should return nil when property is nil")
	})

	t.Run("GetSegments_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestRecipients
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetSegments() // Should return zero value
	})

}

func TestSettersMarkExplicitCreateCampaignsRequestRecipients(t *testing.T) {
	t.Run("SetListID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRecipients{}
		var fernTestValueListID string

		// Act
		obj.SetListID(fernTestValueListID)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetSegmentOpts_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRecipients{}
		var fernTestValueSegmentOpts *CreateCampaignsRequestRecipientsSegmentOpts

		// Act
		obj.SetSegmentOpts(fernTestValueSegmentOpts)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetSegments_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRecipients{}
		var fernTestValueSegments *CreateCampaignsRequestRecipientsSegments

		// Act
		obj.SetSegments(fernTestValueSegments)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersCreateCampaignsRequestRecipientsSegmentOpts(t *testing.T) {
	t.Run("SetConditions", func(t *testing.T) {
		obj := &CreateCampaignsRequestRecipientsSegmentOpts{}
		var fernTestValueConditions *SegmentType
		obj.SetConditions(fernTestValueConditions)
		assert.Equal(t, fernTestValueConditions, obj.Conditions)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetMatch", func(t *testing.T) {
		obj := &CreateCampaignsRequestRecipientsSegmentOpts{}
		var fernTestValueMatch *CreateCampaignsRequestRecipientsSegmentOptsMatch
		obj.SetMatch(fernTestValueMatch)
		assert.Equal(t, fernTestValueMatch, obj.Match)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSavedSegmentID", func(t *testing.T) {
		obj := &CreateCampaignsRequestRecipientsSegmentOpts{}
		var fernTestValueSavedSegmentID *int
		obj.SetSavedSegmentID(fernTestValueSavedSegmentID)
		assert.Equal(t, fernTestValueSavedSegmentID, obj.SavedSegmentID)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersCreateCampaignsRequestRecipientsSegmentOpts(t *testing.T) {
	t.Run("GetConditions", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRecipientsSegmentOpts{}
		var expected *SegmentType
		obj.Conditions = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetConditions(), "getter should return the property value")
	})

	t.Run("GetConditions_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRecipientsSegmentOpts{}
		obj.Conditions = nil

		// Act & Assert
		assert.Nil(t, obj.GetConditions(), "getter should return nil when property is nil")
	})

	t.Run("GetConditions_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestRecipientsSegmentOpts
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetConditions() // Should return zero value
	})

	t.Run("GetMatch", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRecipientsSegmentOpts{}
		var expected *CreateCampaignsRequestRecipientsSegmentOptsMatch
		obj.Match = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetMatch(), "getter should return the property value")
	})

	t.Run("GetMatch_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRecipientsSegmentOpts{}
		obj.Match = nil

		// Act & Assert
		assert.Nil(t, obj.GetMatch(), "getter should return nil when property is nil")
	})

	t.Run("GetMatch_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestRecipientsSegmentOpts
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetMatch() // Should return zero value
	})

	t.Run("GetSavedSegmentID", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRecipientsSegmentOpts{}
		var expected *int
		obj.SavedSegmentID = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetSavedSegmentID(), "getter should return the property value")
	})

	t.Run("GetSavedSegmentID_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRecipientsSegmentOpts{}
		obj.SavedSegmentID = nil

		// Act & Assert
		assert.Nil(t, obj.GetSavedSegmentID(), "getter should return nil when property is nil")
	})

	t.Run("GetSavedSegmentID_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestRecipientsSegmentOpts
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetSavedSegmentID() // Should return zero value
	})

}

func TestSettersMarkExplicitCreateCampaignsRequestRecipientsSegmentOpts(t *testing.T) {
	t.Run("SetConditions_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRecipientsSegmentOpts{}
		var fernTestValueConditions *SegmentType

		// Act
		obj.SetConditions(fernTestValueConditions)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetMatch_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRecipientsSegmentOpts{}
		var fernTestValueMatch *CreateCampaignsRequestRecipientsSegmentOptsMatch

		// Act
		obj.SetMatch(fernTestValueMatch)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetSavedSegmentID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRecipientsSegmentOpts{}
		var fernTestValueSavedSegmentID *int

		// Act
		obj.SetSavedSegmentID(fernTestValueSavedSegmentID)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersCreateCampaignsRequestRecipientsSegments(t *testing.T) {
	t.Run("SetExcluded", func(t *testing.T) {
		obj := &CreateCampaignsRequestRecipientsSegments{}
		var fernTestValueExcluded []any
		obj.SetExcluded(fernTestValueExcluded)
		assert.Equal(t, fernTestValueExcluded, obj.Excluded)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetTargets", func(t *testing.T) {
		obj := &CreateCampaignsRequestRecipientsSegments{}
		var fernTestValueTargets []any
		obj.SetTargets(fernTestValueTargets)
		assert.Equal(t, fernTestValueTargets, obj.Targets)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersCreateCampaignsRequestRecipientsSegments(t *testing.T) {
	t.Run("GetExcluded", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRecipientsSegments{}
		var expected []any
		obj.Excluded = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetExcluded(), "getter should return the property value")
	})

	t.Run("GetExcluded_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRecipientsSegments{}
		obj.Excluded = nil

		// Act & Assert
		assert.Nil(t, obj.GetExcluded(), "getter should return nil when property is nil")
	})

	t.Run("GetExcluded_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestRecipientsSegments
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetExcluded() // Should return zero value
	})

	t.Run("GetTargets", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRecipientsSegments{}
		var expected []any
		obj.Targets = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetTargets(), "getter should return the property value")
	})

	t.Run("GetTargets_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRecipientsSegments{}
		obj.Targets = nil

		// Act & Assert
		assert.Nil(t, obj.GetTargets(), "getter should return nil when property is nil")
	})

	t.Run("GetTargets_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestRecipientsSegments
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetTargets() // Should return zero value
	})

}

func TestSettersMarkExplicitCreateCampaignsRequestRecipientsSegments(t *testing.T) {
	t.Run("SetExcluded_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRecipientsSegments{}
		var fernTestValueExcluded []any

		// Act
		obj.SetExcluded(fernTestValueExcluded)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetTargets_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRecipientsSegments{}
		var fernTestValueTargets []any

		// Act
		obj.SetTargets(fernTestValueTargets)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersCreateCampaignsRequestRssOpts(t *testing.T) {
	t.Run("SetConstrainRssImg", func(t *testing.T) {
		obj := &CreateCampaignsRequestRssOpts{}
		var fernTestValueConstrainRssImg *bool
		obj.SetConstrainRssImg(fernTestValueConstrainRssImg)
		assert.Equal(t, fernTestValueConstrainRssImg, obj.ConstrainRssImg)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetFeedURL", func(t *testing.T) {
		obj := &CreateCampaignsRequestRssOpts{}
		var fernTestValueFeedURL string
		obj.SetFeedURL(fernTestValueFeedURL)
		assert.Equal(t, fernTestValueFeedURL, obj.FeedURL)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetFrequency", func(t *testing.T) {
		obj := &CreateCampaignsRequestRssOpts{}
		var fernTestValueFrequency CreateCampaignsRequestRssOptsFrequency
		obj.SetFrequency(fernTestValueFrequency)
		assert.Equal(t, fernTestValueFrequency, obj.Frequency)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSchedule", func(t *testing.T) {
		obj := &CreateCampaignsRequestRssOpts{}
		var fernTestValueSchedule *CreateCampaignsRequestRssOptsSchedule
		obj.SetSchedule(fernTestValueSchedule)
		assert.Equal(t, fernTestValueSchedule, obj.Schedule)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersCreateCampaignsRequestRssOpts(t *testing.T) {
	t.Run("GetConstrainRssImg", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRssOpts{}
		var expected *bool
		obj.ConstrainRssImg = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetConstrainRssImg(), "getter should return the property value")
	})

	t.Run("GetConstrainRssImg_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRssOpts{}
		obj.ConstrainRssImg = nil

		// Act & Assert
		assert.Nil(t, obj.GetConstrainRssImg(), "getter should return nil when property is nil")
	})

	t.Run("GetConstrainRssImg_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestRssOpts
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetConstrainRssImg() // Should return zero value
	})

	t.Run("GetFeedURL", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRssOpts{}
		var expected string
		obj.FeedURL = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetFeedURL(), "getter should return the property value")
	})

	t.Run("GetFeedURL_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestRssOpts
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetFeedURL() // Should return zero value
	})

	t.Run("GetFrequency", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRssOpts{}
		var expected CreateCampaignsRequestRssOptsFrequency
		obj.Frequency = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetFrequency(), "getter should return the property value")
	})

	t.Run("GetFrequency_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestRssOpts
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetFrequency() // Should return zero value
	})

	t.Run("GetSchedule", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRssOpts{}
		var expected *CreateCampaignsRequestRssOptsSchedule
		obj.Schedule = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetSchedule(), "getter should return the property value")
	})

	t.Run("GetSchedule_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRssOpts{}
		obj.Schedule = nil

		// Act & Assert
		assert.Nil(t, obj.GetSchedule(), "getter should return nil when property is nil")
	})

	t.Run("GetSchedule_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestRssOpts
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetSchedule() // Should return zero value
	})

}

func TestSettersMarkExplicitCreateCampaignsRequestRssOpts(t *testing.T) {
	t.Run("SetConstrainRssImg_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRssOpts{}
		var fernTestValueConstrainRssImg *bool

		// Act
		obj.SetConstrainRssImg(fernTestValueConstrainRssImg)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetFeedURL_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRssOpts{}
		var fernTestValueFeedURL string

		// Act
		obj.SetFeedURL(fernTestValueFeedURL)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetFrequency_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRssOpts{}
		var fernTestValueFrequency CreateCampaignsRequestRssOptsFrequency

		// Act
		obj.SetFrequency(fernTestValueFrequency)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetSchedule_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRssOpts{}
		var fernTestValueSchedule *CreateCampaignsRequestRssOptsSchedule

		// Act
		obj.SetSchedule(fernTestValueSchedule)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersCreateCampaignsRequestRssOptsSchedule(t *testing.T) {
	t.Run("SetDailySend", func(t *testing.T) {
		obj := &CreateCampaignsRequestRssOptsSchedule{}
		var fernTestValueDailySend *CreateCampaignsRequestRssOptsScheduleDailySend
		obj.SetDailySend(fernTestValueDailySend)
		assert.Equal(t, fernTestValueDailySend, obj.DailySend)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetHour", func(t *testing.T) {
		obj := &CreateCampaignsRequestRssOptsSchedule{}
		var fernTestValueHour *int
		obj.SetHour(fernTestValueHour)
		assert.Equal(t, fernTestValueHour, obj.Hour)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetMonthlySendDate", func(t *testing.T) {
		obj := &CreateCampaignsRequestRssOptsSchedule{}
		var fernTestValueMonthlySendDate *float64
		obj.SetMonthlySendDate(fernTestValueMonthlySendDate)
		assert.Equal(t, fernTestValueMonthlySendDate, obj.MonthlySendDate)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetWeeklySendDay", func(t *testing.T) {
		obj := &CreateCampaignsRequestRssOptsSchedule{}
		var fernTestValueWeeklySendDay *CreateCampaignsRequestRssOptsScheduleWeeklySendDay
		obj.SetWeeklySendDay(fernTestValueWeeklySendDay)
		assert.Equal(t, fernTestValueWeeklySendDay, obj.WeeklySendDay)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersCreateCampaignsRequestRssOptsSchedule(t *testing.T) {
	t.Run("GetDailySend", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRssOptsSchedule{}
		var expected *CreateCampaignsRequestRssOptsScheduleDailySend
		obj.DailySend = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetDailySend(), "getter should return the property value")
	})

	t.Run("GetDailySend_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRssOptsSchedule{}
		obj.DailySend = nil

		// Act & Assert
		assert.Nil(t, obj.GetDailySend(), "getter should return nil when property is nil")
	})

	t.Run("GetDailySend_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestRssOptsSchedule
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetDailySend() // Should return zero value
	})

	t.Run("GetHour", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRssOptsSchedule{}
		var expected *int
		obj.Hour = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetHour(), "getter should return the property value")
	})

	t.Run("GetHour_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRssOptsSchedule{}
		obj.Hour = nil

		// Act & Assert
		assert.Nil(t, obj.GetHour(), "getter should return nil when property is nil")
	})

	t.Run("GetHour_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestRssOptsSchedule
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetHour() // Should return zero value
	})

	t.Run("GetMonthlySendDate", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRssOptsSchedule{}
		var expected *float64
		obj.MonthlySendDate = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetMonthlySendDate(), "getter should return the property value")
	})

	t.Run("GetMonthlySendDate_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRssOptsSchedule{}
		obj.MonthlySendDate = nil

		// Act & Assert
		assert.Nil(t, obj.GetMonthlySendDate(), "getter should return nil when property is nil")
	})

	t.Run("GetMonthlySendDate_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestRssOptsSchedule
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetMonthlySendDate() // Should return zero value
	})

	t.Run("GetWeeklySendDay", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRssOptsSchedule{}
		var expected *CreateCampaignsRequestRssOptsScheduleWeeklySendDay
		obj.WeeklySendDay = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetWeeklySendDay(), "getter should return the property value")
	})

	t.Run("GetWeeklySendDay_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRssOptsSchedule{}
		obj.WeeklySendDay = nil

		// Act & Assert
		assert.Nil(t, obj.GetWeeklySendDay(), "getter should return nil when property is nil")
	})

	t.Run("GetWeeklySendDay_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestRssOptsSchedule
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetWeeklySendDay() // Should return zero value
	})

}

func TestSettersMarkExplicitCreateCampaignsRequestRssOptsSchedule(t *testing.T) {
	t.Run("SetDailySend_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRssOptsSchedule{}
		var fernTestValueDailySend *CreateCampaignsRequestRssOptsScheduleDailySend

		// Act
		obj.SetDailySend(fernTestValueDailySend)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetHour_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRssOptsSchedule{}
		var fernTestValueHour *int

		// Act
		obj.SetHour(fernTestValueHour)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetMonthlySendDate_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRssOptsSchedule{}
		var fernTestValueMonthlySendDate *float64

		// Act
		obj.SetMonthlySendDate(fernTestValueMonthlySendDate)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetWeeklySendDay_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRssOptsSchedule{}
		var fernTestValueWeeklySendDay *CreateCampaignsRequestRssOptsScheduleWeeklySendDay

		// Act
		obj.SetWeeklySendDay(fernTestValueWeeklySendDay)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersCreateCampaignsRequestRssOptsScheduleDailySend(t *testing.T) {
	t.Run("SetFriday", func(t *testing.T) {
		obj := &CreateCampaignsRequestRssOptsScheduleDailySend{}
		var fernTestValueFriday *bool
		obj.SetFriday(fernTestValueFriday)
		assert.Equal(t, fernTestValueFriday, obj.Friday)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetMonday", func(t *testing.T) {
		obj := &CreateCampaignsRequestRssOptsScheduleDailySend{}
		var fernTestValueMonday *bool
		obj.SetMonday(fernTestValueMonday)
		assert.Equal(t, fernTestValueMonday, obj.Monday)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSaturday", func(t *testing.T) {
		obj := &CreateCampaignsRequestRssOptsScheduleDailySend{}
		var fernTestValueSaturday *bool
		obj.SetSaturday(fernTestValueSaturday)
		assert.Equal(t, fernTestValueSaturday, obj.Saturday)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSunday", func(t *testing.T) {
		obj := &CreateCampaignsRequestRssOptsScheduleDailySend{}
		var fernTestValueSunday *bool
		obj.SetSunday(fernTestValueSunday)
		assert.Equal(t, fernTestValueSunday, obj.Sunday)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetThursday", func(t *testing.T) {
		obj := &CreateCampaignsRequestRssOptsScheduleDailySend{}
		var fernTestValueThursday *bool
		obj.SetThursday(fernTestValueThursday)
		assert.Equal(t, fernTestValueThursday, obj.Thursday)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetTuesday", func(t *testing.T) {
		obj := &CreateCampaignsRequestRssOptsScheduleDailySend{}
		var fernTestValueTuesday *bool
		obj.SetTuesday(fernTestValueTuesday)
		assert.Equal(t, fernTestValueTuesday, obj.Tuesday)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetWednesday", func(t *testing.T) {
		obj := &CreateCampaignsRequestRssOptsScheduleDailySend{}
		var fernTestValueWednesday *bool
		obj.SetWednesday(fernTestValueWednesday)
		assert.Equal(t, fernTestValueWednesday, obj.Wednesday)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersCreateCampaignsRequestRssOptsScheduleDailySend(t *testing.T) {
	t.Run("GetFriday", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRssOptsScheduleDailySend{}
		var expected *bool
		obj.Friday = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetFriday(), "getter should return the property value")
	})

	t.Run("GetFriday_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRssOptsScheduleDailySend{}
		obj.Friday = nil

		// Act & Assert
		assert.Nil(t, obj.GetFriday(), "getter should return nil when property is nil")
	})

	t.Run("GetFriday_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestRssOptsScheduleDailySend
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetFriday() // Should return zero value
	})

	t.Run("GetMonday", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRssOptsScheduleDailySend{}
		var expected *bool
		obj.Monday = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetMonday(), "getter should return the property value")
	})

	t.Run("GetMonday_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRssOptsScheduleDailySend{}
		obj.Monday = nil

		// Act & Assert
		assert.Nil(t, obj.GetMonday(), "getter should return nil when property is nil")
	})

	t.Run("GetMonday_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestRssOptsScheduleDailySend
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetMonday() // Should return zero value
	})

	t.Run("GetSaturday", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRssOptsScheduleDailySend{}
		var expected *bool
		obj.Saturday = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetSaturday(), "getter should return the property value")
	})

	t.Run("GetSaturday_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRssOptsScheduleDailySend{}
		obj.Saturday = nil

		// Act & Assert
		assert.Nil(t, obj.GetSaturday(), "getter should return nil when property is nil")
	})

	t.Run("GetSaturday_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestRssOptsScheduleDailySend
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetSaturday() // Should return zero value
	})

	t.Run("GetSunday", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRssOptsScheduleDailySend{}
		var expected *bool
		obj.Sunday = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetSunday(), "getter should return the property value")
	})

	t.Run("GetSunday_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRssOptsScheduleDailySend{}
		obj.Sunday = nil

		// Act & Assert
		assert.Nil(t, obj.GetSunday(), "getter should return nil when property is nil")
	})

	t.Run("GetSunday_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestRssOptsScheduleDailySend
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetSunday() // Should return zero value
	})

	t.Run("GetThursday", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRssOptsScheduleDailySend{}
		var expected *bool
		obj.Thursday = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetThursday(), "getter should return the property value")
	})

	t.Run("GetThursday_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRssOptsScheduleDailySend{}
		obj.Thursday = nil

		// Act & Assert
		assert.Nil(t, obj.GetThursday(), "getter should return nil when property is nil")
	})

	t.Run("GetThursday_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestRssOptsScheduleDailySend
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetThursday() // Should return zero value
	})

	t.Run("GetTuesday", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRssOptsScheduleDailySend{}
		var expected *bool
		obj.Tuesday = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetTuesday(), "getter should return the property value")
	})

	t.Run("GetTuesday_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRssOptsScheduleDailySend{}
		obj.Tuesday = nil

		// Act & Assert
		assert.Nil(t, obj.GetTuesday(), "getter should return nil when property is nil")
	})

	t.Run("GetTuesday_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestRssOptsScheduleDailySend
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetTuesday() // Should return zero value
	})

	t.Run("GetWednesday", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRssOptsScheduleDailySend{}
		var expected *bool
		obj.Wednesday = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetWednesday(), "getter should return the property value")
	})

	t.Run("GetWednesday_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRssOptsScheduleDailySend{}
		obj.Wednesday = nil

		// Act & Assert
		assert.Nil(t, obj.GetWednesday(), "getter should return nil when property is nil")
	})

	t.Run("GetWednesday_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestRssOptsScheduleDailySend
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetWednesday() // Should return zero value
	})

}

func TestSettersMarkExplicitCreateCampaignsRequestRssOptsScheduleDailySend(t *testing.T) {
	t.Run("SetFriday_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRssOptsScheduleDailySend{}
		var fernTestValueFriday *bool

		// Act
		obj.SetFriday(fernTestValueFriday)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetMonday_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRssOptsScheduleDailySend{}
		var fernTestValueMonday *bool

		// Act
		obj.SetMonday(fernTestValueMonday)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetSaturday_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRssOptsScheduleDailySend{}
		var fernTestValueSaturday *bool

		// Act
		obj.SetSaturday(fernTestValueSaturday)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetSunday_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRssOptsScheduleDailySend{}
		var fernTestValueSunday *bool

		// Act
		obj.SetSunday(fernTestValueSunday)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetThursday_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRssOptsScheduleDailySend{}
		var fernTestValueThursday *bool

		// Act
		obj.SetThursday(fernTestValueThursday)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetTuesday_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRssOptsScheduleDailySend{}
		var fernTestValueTuesday *bool

		// Act
		obj.SetTuesday(fernTestValueTuesday)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetWednesday_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRssOptsScheduleDailySend{}
		var fernTestValueWednesday *bool

		// Act
		obj.SetWednesday(fernTestValueWednesday)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersCreateCampaignsRequestSettings(t *testing.T) {
	t.Run("SetAuthenticate", func(t *testing.T) {
		obj := &CreateCampaignsRequestSettings{}
		var fernTestValueAuthenticate *bool
		obj.SetAuthenticate(fernTestValueAuthenticate)
		assert.Equal(t, fernTestValueAuthenticate, obj.Authenticate)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetAutoFbPost", func(t *testing.T) {
		obj := &CreateCampaignsRequestSettings{}
		var fernTestValueAutoFbPost []string
		obj.SetAutoFbPost(fernTestValueAutoFbPost)
		assert.Equal(t, fernTestValueAutoFbPost, obj.AutoFbPost)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetAutoFooter", func(t *testing.T) {
		obj := &CreateCampaignsRequestSettings{}
		var fernTestValueAutoFooter *bool
		obj.SetAutoFooter(fernTestValueAutoFooter)
		assert.Equal(t, fernTestValueAutoFooter, obj.AutoFooter)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetAutoTweet", func(t *testing.T) {
		obj := &CreateCampaignsRequestSettings{}
		var fernTestValueAutoTweet *bool
		obj.SetAutoTweet(fernTestValueAutoTweet)
		assert.Equal(t, fernTestValueAutoTweet, obj.AutoTweet)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetFbComments", func(t *testing.T) {
		obj := &CreateCampaignsRequestSettings{}
		var fernTestValueFbComments *bool
		obj.SetFbComments(fernTestValueFbComments)
		assert.Equal(t, fernTestValueFbComments, obj.FbComments)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetFolderID", func(t *testing.T) {
		obj := &CreateCampaignsRequestSettings{}
		var fernTestValueFolderID *string
		obj.SetFolderID(fernTestValueFolderID)
		assert.Equal(t, fernTestValueFolderID, obj.FolderID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetFromName", func(t *testing.T) {
		obj := &CreateCampaignsRequestSettings{}
		var fernTestValueFromName *string
		obj.SetFromName(fernTestValueFromName)
		assert.Equal(t, fernTestValueFromName, obj.FromName)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetInlineCSS", func(t *testing.T) {
		obj := &CreateCampaignsRequestSettings{}
		var fernTestValueInlineCSS *bool
		obj.SetInlineCSS(fernTestValueInlineCSS)
		assert.Equal(t, fernTestValueInlineCSS, obj.InlineCSS)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetPreviewText", func(t *testing.T) {
		obj := &CreateCampaignsRequestSettings{}
		var fernTestValuePreviewText *string
		obj.SetPreviewText(fernTestValuePreviewText)
		assert.Equal(t, fernTestValuePreviewText, obj.PreviewText)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetReplyTo", func(t *testing.T) {
		obj := &CreateCampaignsRequestSettings{}
		var fernTestValueReplyTo *string
		obj.SetReplyTo(fernTestValueReplyTo)
		assert.Equal(t, fernTestValueReplyTo, obj.ReplyTo)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSubjectLine", func(t *testing.T) {
		obj := &CreateCampaignsRequestSettings{}
		var fernTestValueSubjectLine *string
		obj.SetSubjectLine(fernTestValueSubjectLine)
		assert.Equal(t, fernTestValueSubjectLine, obj.SubjectLine)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetTemplateID", func(t *testing.T) {
		obj := &CreateCampaignsRequestSettings{}
		var fernTestValueTemplateID *int
		obj.SetTemplateID(fernTestValueTemplateID)
		assert.Equal(t, fernTestValueTemplateID, obj.TemplateID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetTitle", func(t *testing.T) {
		obj := &CreateCampaignsRequestSettings{}
		var fernTestValueTitle *string
		obj.SetTitle(fernTestValueTitle)
		assert.Equal(t, fernTestValueTitle, obj.Title)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetToName", func(t *testing.T) {
		obj := &CreateCampaignsRequestSettings{}
		var fernTestValueToName *string
		obj.SetToName(fernTestValueToName)
		assert.Equal(t, fernTestValueToName, obj.ToName)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetUseConversation", func(t *testing.T) {
		obj := &CreateCampaignsRequestSettings{}
		var fernTestValueUseConversation *bool
		obj.SetUseConversation(fernTestValueUseConversation)
		assert.Equal(t, fernTestValueUseConversation, obj.UseConversation)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersCreateCampaignsRequestSettings(t *testing.T) {
	t.Run("GetAuthenticate", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSettings{}
		var expected *bool
		obj.Authenticate = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetAuthenticate(), "getter should return the property value")
	})

	t.Run("GetAuthenticate_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSettings{}
		obj.Authenticate = nil

		// Act & Assert
		assert.Nil(t, obj.GetAuthenticate(), "getter should return nil when property is nil")
	})

	t.Run("GetAuthenticate_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetAuthenticate() // Should return zero value
	})

	t.Run("GetAutoFbPost", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSettings{}
		var expected []string
		obj.AutoFbPost = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetAutoFbPost(), "getter should return the property value")
	})

	t.Run("GetAutoFbPost_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSettings{}
		obj.AutoFbPost = nil

		// Act & Assert
		assert.Nil(t, obj.GetAutoFbPost(), "getter should return nil when property is nil")
	})

	t.Run("GetAutoFbPost_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetAutoFbPost() // Should return zero value
	})

	t.Run("GetAutoFooter", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSettings{}
		var expected *bool
		obj.AutoFooter = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetAutoFooter(), "getter should return the property value")
	})

	t.Run("GetAutoFooter_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSettings{}
		obj.AutoFooter = nil

		// Act & Assert
		assert.Nil(t, obj.GetAutoFooter(), "getter should return nil when property is nil")
	})

	t.Run("GetAutoFooter_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetAutoFooter() // Should return zero value
	})

	t.Run("GetAutoTweet", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSettings{}
		var expected *bool
		obj.AutoTweet = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetAutoTweet(), "getter should return the property value")
	})

	t.Run("GetAutoTweet_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSettings{}
		obj.AutoTweet = nil

		// Act & Assert
		assert.Nil(t, obj.GetAutoTweet(), "getter should return nil when property is nil")
	})

	t.Run("GetAutoTweet_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetAutoTweet() // Should return zero value
	})

	t.Run("GetFbComments", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSettings{}
		var expected *bool
		obj.FbComments = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetFbComments(), "getter should return the property value")
	})

	t.Run("GetFbComments_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSettings{}
		obj.FbComments = nil

		// Act & Assert
		assert.Nil(t, obj.GetFbComments(), "getter should return nil when property is nil")
	})

	t.Run("GetFbComments_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetFbComments() // Should return zero value
	})

	t.Run("GetFolderID", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSettings{}
		var expected *string
		obj.FolderID = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetFolderID(), "getter should return the property value")
	})

	t.Run("GetFolderID_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSettings{}
		obj.FolderID = nil

		// Act & Assert
		assert.Nil(t, obj.GetFolderID(), "getter should return nil when property is nil")
	})

	t.Run("GetFolderID_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetFolderID() // Should return zero value
	})

	t.Run("GetFromName", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSettings{}
		var expected *string
		obj.FromName = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetFromName(), "getter should return the property value")
	})

	t.Run("GetFromName_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSettings{}
		obj.FromName = nil

		// Act & Assert
		assert.Nil(t, obj.GetFromName(), "getter should return nil when property is nil")
	})

	t.Run("GetFromName_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetFromName() // Should return zero value
	})

	t.Run("GetInlineCSS", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSettings{}
		var expected *bool
		obj.InlineCSS = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetInlineCSS(), "getter should return the property value")
	})

	t.Run("GetInlineCSS_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSettings{}
		obj.InlineCSS = nil

		// Act & Assert
		assert.Nil(t, obj.GetInlineCSS(), "getter should return nil when property is nil")
	})

	t.Run("GetInlineCSS_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetInlineCSS() // Should return zero value
	})

	t.Run("GetPreviewText", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSettings{}
		var expected *string
		obj.PreviewText = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetPreviewText(), "getter should return the property value")
	})

	t.Run("GetPreviewText_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSettings{}
		obj.PreviewText = nil

		// Act & Assert
		assert.Nil(t, obj.GetPreviewText(), "getter should return nil when property is nil")
	})

	t.Run("GetPreviewText_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetPreviewText() // Should return zero value
	})

	t.Run("GetReplyTo", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSettings{}
		var expected *string
		obj.ReplyTo = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetReplyTo(), "getter should return the property value")
	})

	t.Run("GetReplyTo_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSettings{}
		obj.ReplyTo = nil

		// Act & Assert
		assert.Nil(t, obj.GetReplyTo(), "getter should return nil when property is nil")
	})

	t.Run("GetReplyTo_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetReplyTo() // Should return zero value
	})

	t.Run("GetSubjectLine", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSettings{}
		var expected *string
		obj.SubjectLine = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetSubjectLine(), "getter should return the property value")
	})

	t.Run("GetSubjectLine_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSettings{}
		obj.SubjectLine = nil

		// Act & Assert
		assert.Nil(t, obj.GetSubjectLine(), "getter should return nil when property is nil")
	})

	t.Run("GetSubjectLine_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetSubjectLine() // Should return zero value
	})

	t.Run("GetTemplateID", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSettings{}
		var expected *int
		obj.TemplateID = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetTemplateID(), "getter should return the property value")
	})

	t.Run("GetTemplateID_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSettings{}
		obj.TemplateID = nil

		// Act & Assert
		assert.Nil(t, obj.GetTemplateID(), "getter should return nil when property is nil")
	})

	t.Run("GetTemplateID_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetTemplateID() // Should return zero value
	})

	t.Run("GetTitle", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSettings{}
		var expected *string
		obj.Title = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetTitle(), "getter should return the property value")
	})

	t.Run("GetTitle_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSettings{}
		obj.Title = nil

		// Act & Assert
		assert.Nil(t, obj.GetTitle(), "getter should return nil when property is nil")
	})

	t.Run("GetTitle_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetTitle() // Should return zero value
	})

	t.Run("GetToName", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSettings{}
		var expected *string
		obj.ToName = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetToName(), "getter should return the property value")
	})

	t.Run("GetToName_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSettings{}
		obj.ToName = nil

		// Act & Assert
		assert.Nil(t, obj.GetToName(), "getter should return nil when property is nil")
	})

	t.Run("GetToName_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetToName() // Should return zero value
	})

	t.Run("GetUseConversation", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSettings{}
		var expected *bool
		obj.UseConversation = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetUseConversation(), "getter should return the property value")
	})

	t.Run("GetUseConversation_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSettings{}
		obj.UseConversation = nil

		// Act & Assert
		assert.Nil(t, obj.GetUseConversation(), "getter should return nil when property is nil")
	})

	t.Run("GetUseConversation_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetUseConversation() // Should return zero value
	})

}

func TestSettersMarkExplicitCreateCampaignsRequestSettings(t *testing.T) {
	t.Run("SetAuthenticate_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSettings{}
		var fernTestValueAuthenticate *bool

		// Act
		obj.SetAuthenticate(fernTestValueAuthenticate)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetAutoFbPost_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSettings{}
		var fernTestValueAutoFbPost []string

		// Act
		obj.SetAutoFbPost(fernTestValueAutoFbPost)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetAutoFooter_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSettings{}
		var fernTestValueAutoFooter *bool

		// Act
		obj.SetAutoFooter(fernTestValueAutoFooter)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetAutoTweet_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSettings{}
		var fernTestValueAutoTweet *bool

		// Act
		obj.SetAutoTweet(fernTestValueAutoTweet)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetFbComments_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSettings{}
		var fernTestValueFbComments *bool

		// Act
		obj.SetFbComments(fernTestValueFbComments)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetFolderID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSettings{}
		var fernTestValueFolderID *string

		// Act
		obj.SetFolderID(fernTestValueFolderID)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetFromName_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSettings{}
		var fernTestValueFromName *string

		// Act
		obj.SetFromName(fernTestValueFromName)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetInlineCSS_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSettings{}
		var fernTestValueInlineCSS *bool

		// Act
		obj.SetInlineCSS(fernTestValueInlineCSS)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetPreviewText_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSettings{}
		var fernTestValuePreviewText *string

		// Act
		obj.SetPreviewText(fernTestValuePreviewText)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetReplyTo_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSettings{}
		var fernTestValueReplyTo *string

		// Act
		obj.SetReplyTo(fernTestValueReplyTo)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetSubjectLine_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSettings{}
		var fernTestValueSubjectLine *string

		// Act
		obj.SetSubjectLine(fernTestValueSubjectLine)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetTemplateID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSettings{}
		var fernTestValueTemplateID *int

		// Act
		obj.SetTemplateID(fernTestValueTemplateID)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetTitle_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSettings{}
		var fernTestValueTitle *string

		// Act
		obj.SetTitle(fernTestValueTitle)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetToName_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSettings{}
		var fernTestValueToName *string

		// Act
		obj.SetToName(fernTestValueToName)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetUseConversation_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSettings{}
		var fernTestValueUseConversation *bool

		// Act
		obj.SetUseConversation(fernTestValueUseConversation)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersCreateCampaignsRequestSocialCard(t *testing.T) {
	t.Run("SetDescription", func(t *testing.T) {
		obj := &CreateCampaignsRequestSocialCard{}
		var fernTestValueDescription *string
		obj.SetDescription(fernTestValueDescription)
		assert.Equal(t, fernTestValueDescription, obj.Description)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetImageURL", func(t *testing.T) {
		obj := &CreateCampaignsRequestSocialCard{}
		var fernTestValueImageURL *string
		obj.SetImageURL(fernTestValueImageURL)
		assert.Equal(t, fernTestValueImageURL, obj.ImageURL)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetTitle", func(t *testing.T) {
		obj := &CreateCampaignsRequestSocialCard{}
		var fernTestValueTitle *string
		obj.SetTitle(fernTestValueTitle)
		assert.Equal(t, fernTestValueTitle, obj.Title)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersCreateCampaignsRequestSocialCard(t *testing.T) {
	t.Run("GetDescription", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSocialCard{}
		var expected *string
		obj.Description = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetDescription(), "getter should return the property value")
	})

	t.Run("GetDescription_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSocialCard{}
		obj.Description = nil

		// Act & Assert
		assert.Nil(t, obj.GetDescription(), "getter should return nil when property is nil")
	})

	t.Run("GetDescription_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestSocialCard
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetDescription() // Should return zero value
	})

	t.Run("GetImageURL", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSocialCard{}
		var expected *string
		obj.ImageURL = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetImageURL(), "getter should return the property value")
	})

	t.Run("GetImageURL_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSocialCard{}
		obj.ImageURL = nil

		// Act & Assert
		assert.Nil(t, obj.GetImageURL(), "getter should return nil when property is nil")
	})

	t.Run("GetImageURL_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestSocialCard
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetImageURL() // Should return zero value
	})

	t.Run("GetTitle", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSocialCard{}
		var expected *string
		obj.Title = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetTitle(), "getter should return the property value")
	})

	t.Run("GetTitle_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSocialCard{}
		obj.Title = nil

		// Act & Assert
		assert.Nil(t, obj.GetTitle(), "getter should return nil when property is nil")
	})

	t.Run("GetTitle_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestSocialCard
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetTitle() // Should return zero value
	})

}

func TestSettersMarkExplicitCreateCampaignsRequestSocialCard(t *testing.T) {
	t.Run("SetDescription_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSocialCard{}
		var fernTestValueDescription *string

		// Act
		obj.SetDescription(fernTestValueDescription)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetImageURL_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSocialCard{}
		var fernTestValueImageURL *string

		// Act
		obj.SetImageURL(fernTestValueImageURL)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetTitle_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSocialCard{}
		var fernTestValueTitle *string

		// Act
		obj.SetTitle(fernTestValueTitle)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersCreateCampaignsRequestVariateSettings(t *testing.T) {
	t.Run("SetFromNames", func(t *testing.T) {
		obj := &CreateCampaignsRequestVariateSettings{}
		var fernTestValueFromNames []string
		obj.SetFromNames(fernTestValueFromNames)
		assert.Equal(t, fernTestValueFromNames, obj.FromNames)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetReplyToAddresses", func(t *testing.T) {
		obj := &CreateCampaignsRequestVariateSettings{}
		var fernTestValueReplyToAddresses []string
		obj.SetReplyToAddresses(fernTestValueReplyToAddresses)
		assert.Equal(t, fernTestValueReplyToAddresses, obj.ReplyToAddresses)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSendTimes", func(t *testing.T) {
		obj := &CreateCampaignsRequestVariateSettings{}
		var fernTestValueSendTimes []*CreateCampaignsRequestVariateSettingsSendTimesItem
		obj.SetSendTimes(fernTestValueSendTimes)
		assert.Equal(t, fernTestValueSendTimes, obj.SendTimes)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSubjectLines", func(t *testing.T) {
		obj := &CreateCampaignsRequestVariateSettings{}
		var fernTestValueSubjectLines []string
		obj.SetSubjectLines(fernTestValueSubjectLines)
		assert.Equal(t, fernTestValueSubjectLines, obj.SubjectLines)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetTestSize", func(t *testing.T) {
		obj := &CreateCampaignsRequestVariateSettings{}
		var fernTestValueTestSize *int
		obj.SetTestSize(fernTestValueTestSize)
		assert.Equal(t, fernTestValueTestSize, obj.TestSize)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetWaitTime", func(t *testing.T) {
		obj := &CreateCampaignsRequestVariateSettings{}
		var fernTestValueWaitTime *int
		obj.SetWaitTime(fernTestValueWaitTime)
		assert.Equal(t, fernTestValueWaitTime, obj.WaitTime)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetWinnerCriteria", func(t *testing.T) {
		obj := &CreateCampaignsRequestVariateSettings{}
		var fernTestValueWinnerCriteria CreateCampaignsRequestVariateSettingsWinnerCriteria
		obj.SetWinnerCriteria(fernTestValueWinnerCriteria)
		assert.Equal(t, fernTestValueWinnerCriteria, obj.WinnerCriteria)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersCreateCampaignsRequestVariateSettings(t *testing.T) {
	t.Run("GetFromNames", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestVariateSettings{}
		var expected []string
		obj.FromNames = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetFromNames(), "getter should return the property value")
	})

	t.Run("GetFromNames_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestVariateSettings{}
		obj.FromNames = nil

		// Act & Assert
		assert.Nil(t, obj.GetFromNames(), "getter should return nil when property is nil")
	})

	t.Run("GetFromNames_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestVariateSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetFromNames() // Should return zero value
	})

	t.Run("GetReplyToAddresses", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestVariateSettings{}
		var expected []string
		obj.ReplyToAddresses = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetReplyToAddresses(), "getter should return the property value")
	})

	t.Run("GetReplyToAddresses_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestVariateSettings{}
		obj.ReplyToAddresses = nil

		// Act & Assert
		assert.Nil(t, obj.GetReplyToAddresses(), "getter should return nil when property is nil")
	})

	t.Run("GetReplyToAddresses_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestVariateSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetReplyToAddresses() // Should return zero value
	})

	t.Run("GetSendTimes", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestVariateSettings{}
		var expected []*CreateCampaignsRequestVariateSettingsSendTimesItem
		obj.SendTimes = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetSendTimes(), "getter should return the property value")
	})

	t.Run("GetSendTimes_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestVariateSettings{}
		obj.SendTimes = nil

		// Act & Assert
		assert.Nil(t, obj.GetSendTimes(), "getter should return nil when property is nil")
	})

	t.Run("GetSendTimes_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestVariateSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetSendTimes() // Should return zero value
	})

	t.Run("GetSubjectLines", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestVariateSettings{}
		var expected []string
		obj.SubjectLines = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetSubjectLines(), "getter should return the property value")
	})

	t.Run("GetSubjectLines_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestVariateSettings{}
		obj.SubjectLines = nil

		// Act & Assert
		assert.Nil(t, obj.GetSubjectLines(), "getter should return nil when property is nil")
	})

	t.Run("GetSubjectLines_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestVariateSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetSubjectLines() // Should return zero value
	})

	t.Run("GetTestSize", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestVariateSettings{}
		var expected *int
		obj.TestSize = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetTestSize(), "getter should return the property value")
	})

	t.Run("GetTestSize_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestVariateSettings{}
		obj.TestSize = nil

		// Act & Assert
		assert.Nil(t, obj.GetTestSize(), "getter should return nil when property is nil")
	})

	t.Run("GetTestSize_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestVariateSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetTestSize() // Should return zero value
	})

	t.Run("GetWaitTime", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestVariateSettings{}
		var expected *int
		obj.WaitTime = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetWaitTime(), "getter should return the property value")
	})

	t.Run("GetWaitTime_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestVariateSettings{}
		obj.WaitTime = nil

		// Act & Assert
		assert.Nil(t, obj.GetWaitTime(), "getter should return nil when property is nil")
	})

	t.Run("GetWaitTime_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestVariateSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetWaitTime() // Should return zero value
	})

	t.Run("GetWinnerCriteria", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestVariateSettings{}
		var expected CreateCampaignsRequestVariateSettingsWinnerCriteria
		obj.WinnerCriteria = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetWinnerCriteria(), "getter should return the property value")
	})

	t.Run("GetWinnerCriteria_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestVariateSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetWinnerCriteria() // Should return zero value
	})

}

func TestSettersMarkExplicitCreateCampaignsRequestVariateSettings(t *testing.T) {
	t.Run("SetFromNames_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestVariateSettings{}
		var fernTestValueFromNames []string

		// Act
		obj.SetFromNames(fernTestValueFromNames)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetReplyToAddresses_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestVariateSettings{}
		var fernTestValueReplyToAddresses []string

		// Act
		obj.SetReplyToAddresses(fernTestValueReplyToAddresses)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetSendTimes_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestVariateSettings{}
		var fernTestValueSendTimes []*CreateCampaignsRequestVariateSettingsSendTimesItem

		// Act
		obj.SetSendTimes(fernTestValueSendTimes)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetSubjectLines_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestVariateSettings{}
		var fernTestValueSubjectLines []string

		// Act
		obj.SetSubjectLines(fernTestValueSubjectLines)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetTestSize_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestVariateSettings{}
		var fernTestValueTestSize *int

		// Act
		obj.SetTestSize(fernTestValueTestSize)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetWaitTime_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestVariateSettings{}
		var fernTestValueWaitTime *int

		// Act
		obj.SetWaitTime(fernTestValueWaitTime)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetWinnerCriteria_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestVariateSettings{}
		var fernTestValueWinnerCriteria CreateCampaignsRequestVariateSettingsWinnerCriteria

		// Act
		obj.SetWinnerCriteria(fernTestValueWinnerCriteria)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestGettersCreateCampaignsRequestVariateSettingsSendTimesItem(t *testing.T) {
	t.Run("GetDateTime", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestVariateSettingsSendTimesItem{}
		var expected time.Time
		obj.DateTime = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetDateTime(), "getter should return the property value")
	})

	t.Run("GetDateTime_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestVariateSettingsSendTimesItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetDateTime() // Should return zero value
	})

	t.Run("GetString", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestVariateSettingsSendTimesItem{}
		var expected string
		obj.String = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetString(), "getter should return the property value")
	})

	t.Run("GetString_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestVariateSettingsSendTimesItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetString() // Should return zero value
	})

}

func TestSettersCreateFeedbackCampaignsResponse(t *testing.T) {
	t.Run("SetBlockID", func(t *testing.T) {
		obj := &CreateFeedbackCampaignsResponse{}
		var fernTestValueBlockID *int
		obj.SetBlockID(fernTestValueBlockID)
		assert.Equal(t, fernTestValueBlockID, obj.BlockID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetIsComplete", func(t *testing.T) {
		obj := &CreateFeedbackCampaignsResponse{}
		var fernTestValueIsComplete *bool
		obj.SetIsComplete(fernTestValueIsComplete)
		assert.Equal(t, fernTestValueIsComplete, obj.IsComplete)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetMessage", func(t *testing.T) {
		obj := &CreateFeedbackCampaignsResponse{}
		var fernTestValueMessage string
		obj.SetMessage(fernTestValueMessage)
		assert.Equal(t, fernTestValueMessage, obj.Message)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersCreateFeedbackCampaignsResponse(t *testing.T) {
	t.Run("GetBlockID", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateFeedbackCampaignsResponse{}
		var expected *int
		obj.BlockID = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetBlockID(), "getter should return the property value")
	})

	t.Run("GetBlockID_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateFeedbackCampaignsResponse{}
		obj.BlockID = nil

		// Act & Assert
		assert.Nil(t, obj.GetBlockID(), "getter should return nil when property is nil")
	})

	t.Run("GetBlockID_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateFeedbackCampaignsResponse
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetBlockID() // Should return zero value
	})

	t.Run("GetIsComplete", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateFeedbackCampaignsResponse{}
		var expected *bool
		obj.IsComplete = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetIsComplete(), "getter should return the property value")
	})

	t.Run("GetIsComplete_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateFeedbackCampaignsResponse{}
		obj.IsComplete = nil

		// Act & Assert
		assert.Nil(t, obj.GetIsComplete(), "getter should return nil when property is nil")
	})

	t.Run("GetIsComplete_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateFeedbackCampaignsResponse
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetIsComplete() // Should return zero value
	})

	t.Run("GetMessage", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateFeedbackCampaignsResponse{}
		var expected string
		obj.Message = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetMessage(), "getter should return the property value")
	})

	t.Run("GetMessage_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateFeedbackCampaignsResponse
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetMessage() // Should return zero value
	})

}

func TestSettersMarkExplicitCreateFeedbackCampaignsResponse(t *testing.T) {
	t.Run("SetBlockID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateFeedbackCampaignsResponse{}
		var fernTestValueBlockID *int

		// Act
		obj.SetBlockID(fernTestValueBlockID)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetIsComplete_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateFeedbackCampaignsResponse{}
		var fernTestValueIsComplete *bool

		// Act
		obj.SetIsComplete(fernTestValueIsComplete)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetMessage_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateFeedbackCampaignsResponse{}
		var fernTestValueMessage string

		// Act
		obj.SetMessage(fernTestValueMessage)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersListCampaignsResponse(t *testing.T) {
	t.Run("SetLinks", func(t *testing.T) {
		obj := &ListCampaignsResponse{}
		var fernTestValueLinks []*ListCampaignsResponseLinksItem
		obj.SetLinks(fernTestValueLinks)
		assert.Equal(t, fernTestValueLinks, obj.Links)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetCampaigns", func(t *testing.T) {
		obj := &ListCampaignsResponse{}
		var fernTestValueCampaigns []*Campaigns
		obj.SetCampaigns(fernTestValueCampaigns)
		assert.Equal(t, fernTestValueCampaigns, obj.Campaigns)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetTotalItems", func(t *testing.T) {
		obj := &ListCampaignsResponse{}
		var fernTestValueTotalItems *int
		obj.SetTotalItems(fernTestValueTotalItems)
		assert.Equal(t, fernTestValueTotalItems, obj.TotalItems)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersListCampaignsResponse(t *testing.T) {
	t.Run("GetLinks", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListCampaignsResponse{}
		var expected []*ListCampaignsResponseLinksItem
		obj.Links = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetLinks(), "getter should return the property value")
	})

	t.Run("GetLinks_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListCampaignsResponse{}
		obj.Links = nil

		// Act & Assert
		assert.Nil(t, obj.GetLinks(), "getter should return nil when property is nil")
	})

	t.Run("GetLinks_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListCampaignsResponse
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetLinks() // Should return zero value
	})

	t.Run("GetCampaigns", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListCampaignsResponse{}
		var expected []*Campaigns
		obj.Campaigns = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetCampaigns(), "getter should return the property value")
	})

	t.Run("GetCampaigns_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListCampaignsResponse{}
		obj.Campaigns = nil

		// Act & Assert
		assert.Nil(t, obj.GetCampaigns(), "getter should return nil when property is nil")
	})

	t.Run("GetCampaigns_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListCampaignsResponse
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetCampaigns() // Should return zero value
	})

	t.Run("GetTotalItems", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListCampaignsResponse{}
		var expected *int
		obj.TotalItems = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetTotalItems(), "getter should return the property value")
	})

	t.Run("GetTotalItems_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListCampaignsResponse{}
		obj.TotalItems = nil

		// Act & Assert
		assert.Nil(t, obj.GetTotalItems(), "getter should return nil when property is nil")
	})

	t.Run("GetTotalItems_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListCampaignsResponse
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetTotalItems() // Should return zero value
	})

}

func TestSettersMarkExplicitListCampaignsResponse(t *testing.T) {
	t.Run("SetLinks_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListCampaignsResponse{}
		var fernTestValueLinks []*ListCampaignsResponseLinksItem

		// Act
		obj.SetLinks(fernTestValueLinks)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetCampaigns_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListCampaignsResponse{}
		var fernTestValueCampaigns []*Campaigns

		// Act
		obj.SetCampaigns(fernTestValueCampaigns)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetTotalItems_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListCampaignsResponse{}
		var fernTestValueTotalItems *int

		// Act
		obj.SetTotalItems(fernTestValueTotalItems)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersListCampaignsResponseLinksItem(t *testing.T) {
	t.Run("SetHref", func(t *testing.T) {
		obj := &ListCampaignsResponseLinksItem{}
		var fernTestValueHref *string
		obj.SetHref(fernTestValueHref)
		assert.Equal(t, fernTestValueHref, obj.Href)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetMethod", func(t *testing.T) {
		obj := &ListCampaignsResponseLinksItem{}
		var fernTestValueMethod *ListCampaignsResponseLinksItemMethod
		obj.SetMethod(fernTestValueMethod)
		assert.Equal(t, fernTestValueMethod, obj.Method)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetRel", func(t *testing.T) {
		obj := &ListCampaignsResponseLinksItem{}
		var fernTestValueRel *string
		obj.SetRel(fernTestValueRel)
		assert.Equal(t, fernTestValueRel, obj.Rel)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSchema", func(t *testing.T) {
		obj := &ListCampaignsResponseLinksItem{}
		var fernTestValueSchema *string
		obj.SetSchema(fernTestValueSchema)
		assert.Equal(t, fernTestValueSchema, obj.Schema)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetTargetSchema", func(t *testing.T) {
		obj := &ListCampaignsResponseLinksItem{}
		var fernTestValueTargetSchema *string
		obj.SetTargetSchema(fernTestValueTargetSchema)
		assert.Equal(t, fernTestValueTargetSchema, obj.TargetSchema)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersListCampaignsResponseLinksItem(t *testing.T) {
	t.Run("GetHref", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListCampaignsResponseLinksItem{}
		var expected *string
		obj.Href = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetHref(), "getter should return the property value")
	})

	t.Run("GetHref_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListCampaignsResponseLinksItem{}
		obj.Href = nil

		// Act & Assert
		assert.Nil(t, obj.GetHref(), "getter should return nil when property is nil")
	})

	t.Run("GetHref_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListCampaignsResponseLinksItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetHref() // Should return zero value
	})

	t.Run("GetMethod", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListCampaignsResponseLinksItem{}
		var expected *ListCampaignsResponseLinksItemMethod
		obj.Method = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetMethod(), "getter should return the property value")
	})

	t.Run("GetMethod_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListCampaignsResponseLinksItem{}
		obj.Method = nil

		// Act & Assert
		assert.Nil(t, obj.GetMethod(), "getter should return nil when property is nil")
	})

	t.Run("GetMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListCampaignsResponseLinksItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetMethod() // Should return zero value
	})

	t.Run("GetRel", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListCampaignsResponseLinksItem{}
		var expected *string
		obj.Rel = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetRel(), "getter should return the property value")
	})

	t.Run("GetRel_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListCampaignsResponseLinksItem{}
		obj.Rel = nil

		// Act & Assert
		assert.Nil(t, obj.GetRel(), "getter should return nil when property is nil")
	})

	t.Run("GetRel_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListCampaignsResponseLinksItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetRel() // Should return zero value
	})

	t.Run("GetSchema", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListCampaignsResponseLinksItem{}
		var expected *string
		obj.Schema = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetSchema(), "getter should return the property value")
	})

	t.Run("GetSchema_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListCampaignsResponseLinksItem{}
		obj.Schema = nil

		// Act & Assert
		assert.Nil(t, obj.GetSchema(), "getter should return nil when property is nil")
	})

	t.Run("GetSchema_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListCampaignsResponseLinksItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetSchema() // Should return zero value
	})

	t.Run("GetTargetSchema", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListCampaignsResponseLinksItem{}
		var expected *string
		obj.TargetSchema = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetTargetSchema(), "getter should return the property value")
	})

	t.Run("GetTargetSchema_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListCampaignsResponseLinksItem{}
		obj.TargetSchema = nil

		// Act & Assert
		assert.Nil(t, obj.GetTargetSchema(), "getter should return nil when property is nil")
	})

	t.Run("GetTargetSchema_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListCampaignsResponseLinksItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetTargetSchema() // Should return zero value
	})

}

func TestSettersMarkExplicitListCampaignsResponseLinksItem(t *testing.T) {
	t.Run("SetHref_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListCampaignsResponseLinksItem{}
		var fernTestValueHref *string

		// Act
		obj.SetHref(fernTestValueHref)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetMethod_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListCampaignsResponseLinksItem{}
		var fernTestValueMethod *ListCampaignsResponseLinksItemMethod

		// Act
		obj.SetMethod(fernTestValueMethod)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetRel_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListCampaignsResponseLinksItem{}
		var fernTestValueRel *string

		// Act
		obj.SetRel(fernTestValueRel)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetSchema_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListCampaignsResponseLinksItem{}
		var fernTestValueSchema *string

		// Act
		obj.SetSchema(fernTestValueSchema)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetTargetSchema_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListCampaignsResponseLinksItem{}
		var fernTestValueTargetSchema *string

		// Act
		obj.SetTargetSchema(fernTestValueTargetSchema)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersListFeedbackCampaignsResponse(t *testing.T) {
	t.Run("SetLinks", func(t *testing.T) {
		obj := &ListFeedbackCampaignsResponse{}
		var fernTestValueLinks []*ListFeedbackCampaignsResponseLinksItem
		obj.SetLinks(fernTestValueLinks)
		assert.Equal(t, fernTestValueLinks, obj.Links)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetCampaignID", func(t *testing.T) {
		obj := &ListFeedbackCampaignsResponse{}
		var fernTestValueCampaignID *string
		obj.SetCampaignID(fernTestValueCampaignID)
		assert.Equal(t, fernTestValueCampaignID, obj.CampaignID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetFeedback", func(t *testing.T) {
		obj := &ListFeedbackCampaignsResponse{}
		var fernTestValueFeedback []*ListFeedbackCampaignsResponseFeedbackItem
		obj.SetFeedback(fernTestValueFeedback)
		assert.Equal(t, fernTestValueFeedback, obj.Feedback)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetTotalItems", func(t *testing.T) {
		obj := &ListFeedbackCampaignsResponse{}
		var fernTestValueTotalItems *int
		obj.SetTotalItems(fernTestValueTotalItems)
		assert.Equal(t, fernTestValueTotalItems, obj.TotalItems)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersListFeedbackCampaignsResponse(t *testing.T) {
	t.Run("GetLinks", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponse{}
		var expected []*ListFeedbackCampaignsResponseLinksItem
		obj.Links = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetLinks(), "getter should return the property value")
	})

	t.Run("GetLinks_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponse{}
		obj.Links = nil

		// Act & Assert
		assert.Nil(t, obj.GetLinks(), "getter should return nil when property is nil")
	})

	t.Run("GetLinks_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListFeedbackCampaignsResponse
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetLinks() // Should return zero value
	})

	t.Run("GetCampaignID", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponse{}
		var expected *string
		obj.CampaignID = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetCampaignID(), "getter should return the property value")
	})

	t.Run("GetCampaignID_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponse{}
		obj.CampaignID = nil

		// Act & Assert
		assert.Nil(t, obj.GetCampaignID(), "getter should return nil when property is nil")
	})

	t.Run("GetCampaignID_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListFeedbackCampaignsResponse
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetCampaignID() // Should return zero value
	})

	t.Run("GetFeedback", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponse{}
		var expected []*ListFeedbackCampaignsResponseFeedbackItem
		obj.Feedback = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetFeedback(), "getter should return the property value")
	})

	t.Run("GetFeedback_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponse{}
		obj.Feedback = nil

		// Act & Assert
		assert.Nil(t, obj.GetFeedback(), "getter should return nil when property is nil")
	})

	t.Run("GetFeedback_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListFeedbackCampaignsResponse
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetFeedback() // Should return zero value
	})

	t.Run("GetTotalItems", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponse{}
		var expected *int
		obj.TotalItems = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetTotalItems(), "getter should return the property value")
	})

	t.Run("GetTotalItems_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponse{}
		obj.TotalItems = nil

		// Act & Assert
		assert.Nil(t, obj.GetTotalItems(), "getter should return nil when property is nil")
	})

	t.Run("GetTotalItems_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListFeedbackCampaignsResponse
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetTotalItems() // Should return zero value
	})

}

func TestSettersMarkExplicitListFeedbackCampaignsResponse(t *testing.T) {
	t.Run("SetLinks_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponse{}
		var fernTestValueLinks []*ListFeedbackCampaignsResponseLinksItem

		// Act
		obj.SetLinks(fernTestValueLinks)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetCampaignID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponse{}
		var fernTestValueCampaignID *string

		// Act
		obj.SetCampaignID(fernTestValueCampaignID)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetFeedback_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponse{}
		var fernTestValueFeedback []*ListFeedbackCampaignsResponseFeedbackItem

		// Act
		obj.SetFeedback(fernTestValueFeedback)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetTotalItems_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponse{}
		var fernTestValueTotalItems *int

		// Act
		obj.SetTotalItems(fernTestValueTotalItems)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersListFeedbackCampaignsResponseFeedbackItem(t *testing.T) {
	t.Run("SetLinks", func(t *testing.T) {
		obj := &ListFeedbackCampaignsResponseFeedbackItem{}
		var fernTestValueLinks []*ListFeedbackCampaignsResponseFeedbackItemLinksItem
		obj.SetLinks(fernTestValueLinks)
		assert.Equal(t, fernTestValueLinks, obj.Links)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetBlockID", func(t *testing.T) {
		obj := &ListFeedbackCampaignsResponseFeedbackItem{}
		var fernTestValueBlockID *int
		obj.SetBlockID(fernTestValueBlockID)
		assert.Equal(t, fernTestValueBlockID, obj.BlockID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetCampaignID", func(t *testing.T) {
		obj := &ListFeedbackCampaignsResponseFeedbackItem{}
		var fernTestValueCampaignID *string
		obj.SetCampaignID(fernTestValueCampaignID)
		assert.Equal(t, fernTestValueCampaignID, obj.CampaignID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetCreatedAt", func(t *testing.T) {
		obj := &ListFeedbackCampaignsResponseFeedbackItem{}
		var fernTestValueCreatedAt *time.Time
		obj.SetCreatedAt(fernTestValueCreatedAt)
		assert.Equal(t, fernTestValueCreatedAt, obj.CreatedAt)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetCreatedBy", func(t *testing.T) {
		obj := &ListFeedbackCampaignsResponseFeedbackItem{}
		var fernTestValueCreatedBy *string
		obj.SetCreatedBy(fernTestValueCreatedBy)
		assert.Equal(t, fernTestValueCreatedBy, obj.CreatedBy)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetFeedbackID", func(t *testing.T) {
		obj := &ListFeedbackCampaignsResponseFeedbackItem{}
		var fernTestValueFeedbackID *int
		obj.SetFeedbackID(fernTestValueFeedbackID)
		assert.Equal(t, fernTestValueFeedbackID, obj.FeedbackID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetIsComplete", func(t *testing.T) {
		obj := &ListFeedbackCampaignsResponseFeedbackItem{}
		var fernTestValueIsComplete *bool
		obj.SetIsComplete(fernTestValueIsComplete)
		assert.Equal(t, fernTestValueIsComplete, obj.IsComplete)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetMessage", func(t *testing.T) {
		obj := &ListFeedbackCampaignsResponseFeedbackItem{}
		var fernTestValueMessage string
		obj.SetMessage(fernTestValueMessage)
		assert.Equal(t, fernTestValueMessage, obj.Message)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetParentID", func(t *testing.T) {
		obj := &ListFeedbackCampaignsResponseFeedbackItem{}
		var fernTestValueParentID *int
		obj.SetParentID(fernTestValueParentID)
		assert.Equal(t, fernTestValueParentID, obj.ParentID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSource", func(t *testing.T) {
		obj := &ListFeedbackCampaignsResponseFeedbackItem{}
		var fernTestValueSource *ListFeedbackCampaignsResponseFeedbackItemSource
		obj.SetSource(fernTestValueSource)
		assert.Equal(t, fernTestValueSource, obj.Source)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetUpdatedAt", func(t *testing.T) {
		obj := &ListFeedbackCampaignsResponseFeedbackItem{}
		var fernTestValueUpdatedAt *time.Time
		obj.SetUpdatedAt(fernTestValueUpdatedAt)
		assert.Equal(t, fernTestValueUpdatedAt, obj.UpdatedAt)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersListFeedbackCampaignsResponseFeedbackItem(t *testing.T) {
	t.Run("GetLinks", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseFeedbackItem{}
		var expected []*ListFeedbackCampaignsResponseFeedbackItemLinksItem
		obj.Links = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetLinks(), "getter should return the property value")
	})

	t.Run("GetLinks_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseFeedbackItem{}
		obj.Links = nil

		// Act & Assert
		assert.Nil(t, obj.GetLinks(), "getter should return nil when property is nil")
	})

	t.Run("GetLinks_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListFeedbackCampaignsResponseFeedbackItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetLinks() // Should return zero value
	})

	t.Run("GetBlockID", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseFeedbackItem{}
		var expected *int
		obj.BlockID = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetBlockID(), "getter should return the property value")
	})

	t.Run("GetBlockID_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseFeedbackItem{}
		obj.BlockID = nil

		// Act & Assert
		assert.Nil(t, obj.GetBlockID(), "getter should return nil when property is nil")
	})

	t.Run("GetBlockID_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListFeedbackCampaignsResponseFeedbackItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetBlockID() // Should return zero value
	})

	t.Run("GetCampaignID", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseFeedbackItem{}
		var expected *string
		obj.CampaignID = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetCampaignID(), "getter should return the property value")
	})

	t.Run("GetCampaignID_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseFeedbackItem{}
		obj.CampaignID = nil

		// Act & Assert
		assert.Nil(t, obj.GetCampaignID(), "getter should return nil when property is nil")
	})

	t.Run("GetCampaignID_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListFeedbackCampaignsResponseFeedbackItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetCampaignID() // Should return zero value
	})

	t.Run("GetCreatedAt", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseFeedbackItem{}
		var expected *time.Time
		obj.CreatedAt = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetCreatedAt(), "getter should return the property value")
	})

	t.Run("GetCreatedAt_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseFeedbackItem{}
		obj.CreatedAt = nil

		// Act & Assert
		assert.Nil(t, obj.GetCreatedAt(), "getter should return nil when property is nil")
	})

	t.Run("GetCreatedAt_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListFeedbackCampaignsResponseFeedbackItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetCreatedAt() // Should return zero value
	})

	t.Run("GetCreatedBy", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseFeedbackItem{}
		var expected *string
		obj.CreatedBy = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetCreatedBy(), "getter should return the property value")
	})

	t.Run("GetCreatedBy_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseFeedbackItem{}
		obj.CreatedBy = nil

		// Act & Assert
		assert.Nil(t, obj.GetCreatedBy(), "getter should return nil when property is nil")
	})

	t.Run("GetCreatedBy_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListFeedbackCampaignsResponseFeedbackItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetCreatedBy() // Should return zero value
	})

	t.Run("GetFeedbackID", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseFeedbackItem{}
		var expected *int
		obj.FeedbackID = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetFeedbackID(), "getter should return the property value")
	})

	t.Run("GetFeedbackID_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseFeedbackItem{}
		obj.FeedbackID = nil

		// Act & Assert
		assert.Nil(t, obj.GetFeedbackID(), "getter should return nil when property is nil")
	})

	t.Run("GetFeedbackID_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListFeedbackCampaignsResponseFeedbackItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetFeedbackID() // Should return zero value
	})

	t.Run("GetIsComplete", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseFeedbackItem{}
		var expected *bool
		obj.IsComplete = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetIsComplete(), "getter should return the property value")
	})

	t.Run("GetIsComplete_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseFeedbackItem{}
		obj.IsComplete = nil

		// Act & Assert
		assert.Nil(t, obj.GetIsComplete(), "getter should return nil when property is nil")
	})

	t.Run("GetIsComplete_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListFeedbackCampaignsResponseFeedbackItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetIsComplete() // Should return zero value
	})

	t.Run("GetMessage", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseFeedbackItem{}
		var expected string
		obj.Message = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetMessage(), "getter should return the property value")
	})

	t.Run("GetMessage_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListFeedbackCampaignsResponseFeedbackItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetMessage() // Should return zero value
	})

	t.Run("GetParentID", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseFeedbackItem{}
		var expected *int
		obj.ParentID = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetParentID(), "getter should return the property value")
	})

	t.Run("GetParentID_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseFeedbackItem{}
		obj.ParentID = nil

		// Act & Assert
		assert.Nil(t, obj.GetParentID(), "getter should return nil when property is nil")
	})

	t.Run("GetParentID_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListFeedbackCampaignsResponseFeedbackItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetParentID() // Should return zero value
	})

	t.Run("GetSource", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseFeedbackItem{}
		var expected *ListFeedbackCampaignsResponseFeedbackItemSource
		obj.Source = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetSource(), "getter should return the property value")
	})

	t.Run("GetSource_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseFeedbackItem{}
		obj.Source = nil

		// Act & Assert
		assert.Nil(t, obj.GetSource(), "getter should return nil when property is nil")
	})

	t.Run("GetSource_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListFeedbackCampaignsResponseFeedbackItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetSource() // Should return zero value
	})

	t.Run("GetUpdatedAt", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseFeedbackItem{}
		var expected *time.Time
		obj.UpdatedAt = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetUpdatedAt(), "getter should return the property value")
	})

	t.Run("GetUpdatedAt_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseFeedbackItem{}
		obj.UpdatedAt = nil

		// Act & Assert
		assert.Nil(t, obj.GetUpdatedAt(), "getter should return nil when property is nil")
	})

	t.Run("GetUpdatedAt_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListFeedbackCampaignsResponseFeedbackItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetUpdatedAt() // Should return zero value
	})

}

func TestSettersMarkExplicitListFeedbackCampaignsResponseFeedbackItem(t *testing.T) {
	t.Run("SetLinks_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseFeedbackItem{}
		var fernTestValueLinks []*ListFeedbackCampaignsResponseFeedbackItemLinksItem

		// Act
		obj.SetLinks(fernTestValueLinks)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetBlockID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseFeedbackItem{}
		var fernTestValueBlockID *int

		// Act
		obj.SetBlockID(fernTestValueBlockID)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetCampaignID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseFeedbackItem{}
		var fernTestValueCampaignID *string

		// Act
		obj.SetCampaignID(fernTestValueCampaignID)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetCreatedAt_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseFeedbackItem{}
		var fernTestValueCreatedAt *time.Time

		// Act
		obj.SetCreatedAt(fernTestValueCreatedAt)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetCreatedBy_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseFeedbackItem{}
		var fernTestValueCreatedBy *string

		// Act
		obj.SetCreatedBy(fernTestValueCreatedBy)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetFeedbackID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseFeedbackItem{}
		var fernTestValueFeedbackID *int

		// Act
		obj.SetFeedbackID(fernTestValueFeedbackID)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetIsComplete_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseFeedbackItem{}
		var fernTestValueIsComplete *bool

		// Act
		obj.SetIsComplete(fernTestValueIsComplete)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetMessage_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseFeedbackItem{}
		var fernTestValueMessage string

		// Act
		obj.SetMessage(fernTestValueMessage)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetParentID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseFeedbackItem{}
		var fernTestValueParentID *int

		// Act
		obj.SetParentID(fernTestValueParentID)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetSource_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseFeedbackItem{}
		var fernTestValueSource *ListFeedbackCampaignsResponseFeedbackItemSource

		// Act
		obj.SetSource(fernTestValueSource)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetUpdatedAt_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseFeedbackItem{}
		var fernTestValueUpdatedAt *time.Time

		// Act
		obj.SetUpdatedAt(fernTestValueUpdatedAt)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersListFeedbackCampaignsResponseFeedbackItemLinksItem(t *testing.T) {
	t.Run("SetHref", func(t *testing.T) {
		obj := &ListFeedbackCampaignsResponseFeedbackItemLinksItem{}
		var fernTestValueHref *string
		obj.SetHref(fernTestValueHref)
		assert.Equal(t, fernTestValueHref, obj.Href)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetMethod", func(t *testing.T) {
		obj := &ListFeedbackCampaignsResponseFeedbackItemLinksItem{}
		var fernTestValueMethod *ListFeedbackCampaignsResponseFeedbackItemLinksItemMethod
		obj.SetMethod(fernTestValueMethod)
		assert.Equal(t, fernTestValueMethod, obj.Method)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetRel", func(t *testing.T) {
		obj := &ListFeedbackCampaignsResponseFeedbackItemLinksItem{}
		var fernTestValueRel *string
		obj.SetRel(fernTestValueRel)
		assert.Equal(t, fernTestValueRel, obj.Rel)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSchema", func(t *testing.T) {
		obj := &ListFeedbackCampaignsResponseFeedbackItemLinksItem{}
		var fernTestValueSchema *string
		obj.SetSchema(fernTestValueSchema)
		assert.Equal(t, fernTestValueSchema, obj.Schema)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetTargetSchema", func(t *testing.T) {
		obj := &ListFeedbackCampaignsResponseFeedbackItemLinksItem{}
		var fernTestValueTargetSchema *string
		obj.SetTargetSchema(fernTestValueTargetSchema)
		assert.Equal(t, fernTestValueTargetSchema, obj.TargetSchema)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersListFeedbackCampaignsResponseFeedbackItemLinksItem(t *testing.T) {
	t.Run("GetHref", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseFeedbackItemLinksItem{}
		var expected *string
		obj.Href = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetHref(), "getter should return the property value")
	})

	t.Run("GetHref_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseFeedbackItemLinksItem{}
		obj.Href = nil

		// Act & Assert
		assert.Nil(t, obj.GetHref(), "getter should return nil when property is nil")
	})

	t.Run("GetHref_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListFeedbackCampaignsResponseFeedbackItemLinksItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetHref() // Should return zero value
	})

	t.Run("GetMethod", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseFeedbackItemLinksItem{}
		var expected *ListFeedbackCampaignsResponseFeedbackItemLinksItemMethod
		obj.Method = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetMethod(), "getter should return the property value")
	})

	t.Run("GetMethod_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseFeedbackItemLinksItem{}
		obj.Method = nil

		// Act & Assert
		assert.Nil(t, obj.GetMethod(), "getter should return nil when property is nil")
	})

	t.Run("GetMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListFeedbackCampaignsResponseFeedbackItemLinksItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetMethod() // Should return zero value
	})

	t.Run("GetRel", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseFeedbackItemLinksItem{}
		var expected *string
		obj.Rel = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetRel(), "getter should return the property value")
	})

	t.Run("GetRel_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseFeedbackItemLinksItem{}
		obj.Rel = nil

		// Act & Assert
		assert.Nil(t, obj.GetRel(), "getter should return nil when property is nil")
	})

	t.Run("GetRel_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListFeedbackCampaignsResponseFeedbackItemLinksItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetRel() // Should return zero value
	})

	t.Run("GetSchema", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseFeedbackItemLinksItem{}
		var expected *string
		obj.Schema = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetSchema(), "getter should return the property value")
	})

	t.Run("GetSchema_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseFeedbackItemLinksItem{}
		obj.Schema = nil

		// Act & Assert
		assert.Nil(t, obj.GetSchema(), "getter should return nil when property is nil")
	})

	t.Run("GetSchema_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListFeedbackCampaignsResponseFeedbackItemLinksItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetSchema() // Should return zero value
	})

	t.Run("GetTargetSchema", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseFeedbackItemLinksItem{}
		var expected *string
		obj.TargetSchema = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetTargetSchema(), "getter should return the property value")
	})

	t.Run("GetTargetSchema_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseFeedbackItemLinksItem{}
		obj.TargetSchema = nil

		// Act & Assert
		assert.Nil(t, obj.GetTargetSchema(), "getter should return nil when property is nil")
	})

	t.Run("GetTargetSchema_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListFeedbackCampaignsResponseFeedbackItemLinksItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetTargetSchema() // Should return zero value
	})

}

func TestSettersMarkExplicitListFeedbackCampaignsResponseFeedbackItemLinksItem(t *testing.T) {
	t.Run("SetHref_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseFeedbackItemLinksItem{}
		var fernTestValueHref *string

		// Act
		obj.SetHref(fernTestValueHref)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetMethod_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseFeedbackItemLinksItem{}
		var fernTestValueMethod *ListFeedbackCampaignsResponseFeedbackItemLinksItemMethod

		// Act
		obj.SetMethod(fernTestValueMethod)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetRel_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseFeedbackItemLinksItem{}
		var fernTestValueRel *string

		// Act
		obj.SetRel(fernTestValueRel)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetSchema_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseFeedbackItemLinksItem{}
		var fernTestValueSchema *string

		// Act
		obj.SetSchema(fernTestValueSchema)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetTargetSchema_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseFeedbackItemLinksItem{}
		var fernTestValueTargetSchema *string

		// Act
		obj.SetTargetSchema(fernTestValueTargetSchema)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersListFeedbackCampaignsResponseLinksItem(t *testing.T) {
	t.Run("SetHref", func(t *testing.T) {
		obj := &ListFeedbackCampaignsResponseLinksItem{}
		var fernTestValueHref *string
		obj.SetHref(fernTestValueHref)
		assert.Equal(t, fernTestValueHref, obj.Href)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetMethod", func(t *testing.T) {
		obj := &ListFeedbackCampaignsResponseLinksItem{}
		var fernTestValueMethod *ListFeedbackCampaignsResponseLinksItemMethod
		obj.SetMethod(fernTestValueMethod)
		assert.Equal(t, fernTestValueMethod, obj.Method)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetRel", func(t *testing.T) {
		obj := &ListFeedbackCampaignsResponseLinksItem{}
		var fernTestValueRel *string
		obj.SetRel(fernTestValueRel)
		assert.Equal(t, fernTestValueRel, obj.Rel)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSchema", func(t *testing.T) {
		obj := &ListFeedbackCampaignsResponseLinksItem{}
		var fernTestValueSchema *string
		obj.SetSchema(fernTestValueSchema)
		assert.Equal(t, fernTestValueSchema, obj.Schema)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetTargetSchema", func(t *testing.T) {
		obj := &ListFeedbackCampaignsResponseLinksItem{}
		var fernTestValueTargetSchema *string
		obj.SetTargetSchema(fernTestValueTargetSchema)
		assert.Equal(t, fernTestValueTargetSchema, obj.TargetSchema)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersListFeedbackCampaignsResponseLinksItem(t *testing.T) {
	t.Run("GetHref", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseLinksItem{}
		var expected *string
		obj.Href = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetHref(), "getter should return the property value")
	})

	t.Run("GetHref_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseLinksItem{}
		obj.Href = nil

		// Act & Assert
		assert.Nil(t, obj.GetHref(), "getter should return nil when property is nil")
	})

	t.Run("GetHref_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListFeedbackCampaignsResponseLinksItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetHref() // Should return zero value
	})

	t.Run("GetMethod", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseLinksItem{}
		var expected *ListFeedbackCampaignsResponseLinksItemMethod
		obj.Method = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetMethod(), "getter should return the property value")
	})

	t.Run("GetMethod_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseLinksItem{}
		obj.Method = nil

		// Act & Assert
		assert.Nil(t, obj.GetMethod(), "getter should return nil when property is nil")
	})

	t.Run("GetMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListFeedbackCampaignsResponseLinksItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetMethod() // Should return zero value
	})

	t.Run("GetRel", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseLinksItem{}
		var expected *string
		obj.Rel = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetRel(), "getter should return the property value")
	})

	t.Run("GetRel_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseLinksItem{}
		obj.Rel = nil

		// Act & Assert
		assert.Nil(t, obj.GetRel(), "getter should return nil when property is nil")
	})

	t.Run("GetRel_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListFeedbackCampaignsResponseLinksItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetRel() // Should return zero value
	})

	t.Run("GetSchema", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseLinksItem{}
		var expected *string
		obj.Schema = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetSchema(), "getter should return the property value")
	})

	t.Run("GetSchema_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseLinksItem{}
		obj.Schema = nil

		// Act & Assert
		assert.Nil(t, obj.GetSchema(), "getter should return nil when property is nil")
	})

	t.Run("GetSchema_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListFeedbackCampaignsResponseLinksItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetSchema() // Should return zero value
	})

	t.Run("GetTargetSchema", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseLinksItem{}
		var expected *string
		obj.TargetSchema = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetTargetSchema(), "getter should return the property value")
	})

	t.Run("GetTargetSchema_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseLinksItem{}
		obj.TargetSchema = nil

		// Act & Assert
		assert.Nil(t, obj.GetTargetSchema(), "getter should return nil when property is nil")
	})

	t.Run("GetTargetSchema_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListFeedbackCampaignsResponseLinksItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetTargetSchema() // Should return zero value
	})

}

func TestSettersMarkExplicitListFeedbackCampaignsResponseLinksItem(t *testing.T) {
	t.Run("SetHref_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseLinksItem{}
		var fernTestValueHref *string

		// Act
		obj.SetHref(fernTestValueHref)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetMethod_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseLinksItem{}
		var fernTestValueMethod *ListFeedbackCampaignsResponseLinksItemMethod

		// Act
		obj.SetMethod(fernTestValueMethod)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetRel_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseLinksItem{}
		var fernTestValueRel *string

		// Act
		obj.SetRel(fernTestValueRel)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetSchema_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseLinksItem{}
		var fernTestValueSchema *string

		// Act
		obj.SetSchema(fernTestValueSchema)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetTargetSchema_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseLinksItem{}
		var fernTestValueTargetSchema *string

		// Act
		obj.SetTargetSchema(fernTestValueTargetSchema)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersListSendChecklistCampaignsResponse(t *testing.T) {
	t.Run("SetLinks", func(t *testing.T) {
		obj := &ListSendChecklistCampaignsResponse{}
		var fernTestValueLinks []*ListSendChecklistCampaignsResponseLinksItem
		obj.SetLinks(fernTestValueLinks)
		assert.Equal(t, fernTestValueLinks, obj.Links)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetIsReady", func(t *testing.T) {
		obj := &ListSendChecklistCampaignsResponse{}
		var fernTestValueIsReady *bool
		obj.SetIsReady(fernTestValueIsReady)
		assert.Equal(t, fernTestValueIsReady, obj.IsReady)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetItems", func(t *testing.T) {
		obj := &ListSendChecklistCampaignsResponse{}
		var fernTestValueItems []*ListSendChecklistCampaignsResponseItemsItem
		obj.SetItems(fernTestValueItems)
		assert.Equal(t, fernTestValueItems, obj.Items)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersListSendChecklistCampaignsResponse(t *testing.T) {
	t.Run("GetLinks", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListSendChecklistCampaignsResponse{}
		var expected []*ListSendChecklistCampaignsResponseLinksItem
		obj.Links = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetLinks(), "getter should return the property value")
	})

	t.Run("GetLinks_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListSendChecklistCampaignsResponse{}
		obj.Links = nil

		// Act & Assert
		assert.Nil(t, obj.GetLinks(), "getter should return nil when property is nil")
	})

	t.Run("GetLinks_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListSendChecklistCampaignsResponse
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetLinks() // Should return zero value
	})

	t.Run("GetIsReady", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListSendChecklistCampaignsResponse{}
		var expected *bool
		obj.IsReady = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetIsReady(), "getter should return the property value")
	})

	t.Run("GetIsReady_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListSendChecklistCampaignsResponse{}
		obj.IsReady = nil

		// Act & Assert
		assert.Nil(t, obj.GetIsReady(), "getter should return nil when property is nil")
	})

	t.Run("GetIsReady_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListSendChecklistCampaignsResponse
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetIsReady() // Should return zero value
	})

	t.Run("GetItems", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListSendChecklistCampaignsResponse{}
		var expected []*ListSendChecklistCampaignsResponseItemsItem
		obj.Items = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetItems(), "getter should return the property value")
	})

	t.Run("GetItems_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListSendChecklistCampaignsResponse{}
		obj.Items = nil

		// Act & Assert
		assert.Nil(t, obj.GetItems(), "getter should return nil when property is nil")
	})

	t.Run("GetItems_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListSendChecklistCampaignsResponse
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetItems() // Should return zero value
	})

}

func TestSettersMarkExplicitListSendChecklistCampaignsResponse(t *testing.T) {
	t.Run("SetLinks_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListSendChecklistCampaignsResponse{}
		var fernTestValueLinks []*ListSendChecklistCampaignsResponseLinksItem

		// Act
		obj.SetLinks(fernTestValueLinks)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetIsReady_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListSendChecklistCampaignsResponse{}
		var fernTestValueIsReady *bool

		// Act
		obj.SetIsReady(fernTestValueIsReady)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetItems_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListSendChecklistCampaignsResponse{}
		var fernTestValueItems []*ListSendChecklistCampaignsResponseItemsItem

		// Act
		obj.SetItems(fernTestValueItems)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersListSendChecklistCampaignsResponseItemsItem(t *testing.T) {
	t.Run("SetDetails", func(t *testing.T) {
		obj := &ListSendChecklistCampaignsResponseItemsItem{}
		var fernTestValueDetails *string
		obj.SetDetails(fernTestValueDetails)
		assert.Equal(t, fernTestValueDetails, obj.Details)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetHeading", func(t *testing.T) {
		obj := &ListSendChecklistCampaignsResponseItemsItem{}
		var fernTestValueHeading *string
		obj.SetHeading(fernTestValueHeading)
		assert.Equal(t, fernTestValueHeading, obj.Heading)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetID", func(t *testing.T) {
		obj := &ListSendChecklistCampaignsResponseItemsItem{}
		var fernTestValueID *int
		obj.SetID(fernTestValueID)
		assert.Equal(t, fernTestValueID, obj.ID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetType", func(t *testing.T) {
		obj := &ListSendChecklistCampaignsResponseItemsItem{}
		var fernTestValueType *ListSendChecklistCampaignsResponseItemsItemType
		obj.SetType(fernTestValueType)
		assert.Equal(t, fernTestValueType, obj.Type)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersListSendChecklistCampaignsResponseItemsItem(t *testing.T) {
	t.Run("GetDetails", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListSendChecklistCampaignsResponseItemsItem{}
		var expected *string
		obj.Details = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetDetails(), "getter should return the property value")
	})

	t.Run("GetDetails_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListSendChecklistCampaignsResponseItemsItem{}
		obj.Details = nil

		// Act & Assert
		assert.Nil(t, obj.GetDetails(), "getter should return nil when property is nil")
	})

	t.Run("GetDetails_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListSendChecklistCampaignsResponseItemsItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetDetails() // Should return zero value
	})

	t.Run("GetHeading", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListSendChecklistCampaignsResponseItemsItem{}
		var expected *string
		obj.Heading = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetHeading(), "getter should return the property value")
	})

	t.Run("GetHeading_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListSendChecklistCampaignsResponseItemsItem{}
		obj.Heading = nil

		// Act & Assert
		assert.Nil(t, obj.GetHeading(), "getter should return nil when property is nil")
	})

	t.Run("GetHeading_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListSendChecklistCampaignsResponseItemsItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetHeading() // Should return zero value
	})

	t.Run("GetID", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListSendChecklistCampaignsResponseItemsItem{}
		var expected *int
		obj.ID = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetID(), "getter should return the property value")
	})

	t.Run("GetID_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListSendChecklistCampaignsResponseItemsItem{}
		obj.ID = nil

		// Act & Assert
		assert.Nil(t, obj.GetID(), "getter should return nil when property is nil")
	})

	t.Run("GetID_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListSendChecklistCampaignsResponseItemsItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetID() // Should return zero value
	})

	t.Run("GetType", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListSendChecklistCampaignsResponseItemsItem{}
		var expected *ListSendChecklistCampaignsResponseItemsItemType
		obj.Type = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetType(), "getter should return the property value")
	})

	t.Run("GetType_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListSendChecklistCampaignsResponseItemsItem{}
		obj.Type = nil

		// Act & Assert
		assert.Nil(t, obj.GetType(), "getter should return nil when property is nil")
	})

	t.Run("GetType_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListSendChecklistCampaignsResponseItemsItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetType() // Should return zero value
	})

}

func TestSettersMarkExplicitListSendChecklistCampaignsResponseItemsItem(t *testing.T) {
	t.Run("SetDetails_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListSendChecklistCampaignsResponseItemsItem{}
		var fernTestValueDetails *string

		// Act
		obj.SetDetails(fernTestValueDetails)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetHeading_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListSendChecklistCampaignsResponseItemsItem{}
		var fernTestValueHeading *string

		// Act
		obj.SetHeading(fernTestValueHeading)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListSendChecklistCampaignsResponseItemsItem{}
		var fernTestValueID *int

		// Act
		obj.SetID(fernTestValueID)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetType_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListSendChecklistCampaignsResponseItemsItem{}
		var fernTestValueType *ListSendChecklistCampaignsResponseItemsItemType

		// Act
		obj.SetType(fernTestValueType)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersListSendChecklistCampaignsResponseLinksItem(t *testing.T) {
	t.Run("SetHref", func(t *testing.T) {
		obj := &ListSendChecklistCampaignsResponseLinksItem{}
		var fernTestValueHref *string
		obj.SetHref(fernTestValueHref)
		assert.Equal(t, fernTestValueHref, obj.Href)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetMethod", func(t *testing.T) {
		obj := &ListSendChecklistCampaignsResponseLinksItem{}
		var fernTestValueMethod *ListSendChecklistCampaignsResponseLinksItemMethod
		obj.SetMethod(fernTestValueMethod)
		assert.Equal(t, fernTestValueMethod, obj.Method)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetRel", func(t *testing.T) {
		obj := &ListSendChecklistCampaignsResponseLinksItem{}
		var fernTestValueRel *string
		obj.SetRel(fernTestValueRel)
		assert.Equal(t, fernTestValueRel, obj.Rel)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSchema", func(t *testing.T) {
		obj := &ListSendChecklistCampaignsResponseLinksItem{}
		var fernTestValueSchema *string
		obj.SetSchema(fernTestValueSchema)
		assert.Equal(t, fernTestValueSchema, obj.Schema)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetTargetSchema", func(t *testing.T) {
		obj := &ListSendChecklistCampaignsResponseLinksItem{}
		var fernTestValueTargetSchema *string
		obj.SetTargetSchema(fernTestValueTargetSchema)
		assert.Equal(t, fernTestValueTargetSchema, obj.TargetSchema)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersListSendChecklistCampaignsResponseLinksItem(t *testing.T) {
	t.Run("GetHref", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListSendChecklistCampaignsResponseLinksItem{}
		var expected *string
		obj.Href = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetHref(), "getter should return the property value")
	})

	t.Run("GetHref_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListSendChecklistCampaignsResponseLinksItem{}
		obj.Href = nil

		// Act & Assert
		assert.Nil(t, obj.GetHref(), "getter should return nil when property is nil")
	})

	t.Run("GetHref_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListSendChecklistCampaignsResponseLinksItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetHref() // Should return zero value
	})

	t.Run("GetMethod", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListSendChecklistCampaignsResponseLinksItem{}
		var expected *ListSendChecklistCampaignsResponseLinksItemMethod
		obj.Method = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetMethod(), "getter should return the property value")
	})

	t.Run("GetMethod_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListSendChecklistCampaignsResponseLinksItem{}
		obj.Method = nil

		// Act & Assert
		assert.Nil(t, obj.GetMethod(), "getter should return nil when property is nil")
	})

	t.Run("GetMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListSendChecklistCampaignsResponseLinksItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetMethod() // Should return zero value
	})

	t.Run("GetRel", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListSendChecklistCampaignsResponseLinksItem{}
		var expected *string
		obj.Rel = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetRel(), "getter should return the property value")
	})

	t.Run("GetRel_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListSendChecklistCampaignsResponseLinksItem{}
		obj.Rel = nil

		// Act & Assert
		assert.Nil(t, obj.GetRel(), "getter should return nil when property is nil")
	})

	t.Run("GetRel_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListSendChecklistCampaignsResponseLinksItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetRel() // Should return zero value
	})

	t.Run("GetSchema", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListSendChecklistCampaignsResponseLinksItem{}
		var expected *string
		obj.Schema = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetSchema(), "getter should return the property value")
	})

	t.Run("GetSchema_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListSendChecklistCampaignsResponseLinksItem{}
		obj.Schema = nil

		// Act & Assert
		assert.Nil(t, obj.GetSchema(), "getter should return nil when property is nil")
	})

	t.Run("GetSchema_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListSendChecklistCampaignsResponseLinksItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetSchema() // Should return zero value
	})

	t.Run("GetTargetSchema", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListSendChecklistCampaignsResponseLinksItem{}
		var expected *string
		obj.TargetSchema = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetTargetSchema(), "getter should return the property value")
	})

	t.Run("GetTargetSchema_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListSendChecklistCampaignsResponseLinksItem{}
		obj.TargetSchema = nil

		// Act & Assert
		assert.Nil(t, obj.GetTargetSchema(), "getter should return nil when property is nil")
	})

	t.Run("GetTargetSchema_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListSendChecklistCampaignsResponseLinksItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetTargetSchema() // Should return zero value
	})

}

func TestSettersMarkExplicitListSendChecklistCampaignsResponseLinksItem(t *testing.T) {
	t.Run("SetHref_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListSendChecklistCampaignsResponseLinksItem{}
		var fernTestValueHref *string

		// Act
		obj.SetHref(fernTestValueHref)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetMethod_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListSendChecklistCampaignsResponseLinksItem{}
		var fernTestValueMethod *ListSendChecklistCampaignsResponseLinksItemMethod

		// Act
		obj.SetMethod(fernTestValueMethod)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetRel_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListSendChecklistCampaignsResponseLinksItem{}
		var fernTestValueRel *string

		// Act
		obj.SetRel(fernTestValueRel)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetSchema_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListSendChecklistCampaignsResponseLinksItem{}
		var fernTestValueSchema *string

		// Act
		obj.SetSchema(fernTestValueSchema)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetTargetSchema_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListSendChecklistCampaignsResponseLinksItem{}
		var fernTestValueTargetSchema *string

		// Act
		obj.SetTargetSchema(fernTestValueTargetSchema)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersUpdateCampaignsRequestRecipients(t *testing.T) {
	t.Run("SetListID", func(t *testing.T) {
		obj := &UpdateCampaignsRequestRecipients{}
		var fernTestValueListID *string
		obj.SetListID(fernTestValueListID)
		assert.Equal(t, fernTestValueListID, obj.ListID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSegmentOpts", func(t *testing.T) {
		obj := &UpdateCampaignsRequestRecipients{}
		var fernTestValueSegmentOpts *UpdateCampaignsRequestRecipientsSegmentOpts
		obj.SetSegmentOpts(fernTestValueSegmentOpts)
		assert.Equal(t, fernTestValueSegmentOpts, obj.SegmentOpts)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSegments", func(t *testing.T) {
		obj := &UpdateCampaignsRequestRecipients{}
		var fernTestValueSegments *UpdateCampaignsRequestRecipientsSegments
		obj.SetSegments(fernTestValueSegments)
		assert.Equal(t, fernTestValueSegments, obj.Segments)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersUpdateCampaignsRequestRecipients(t *testing.T) {
	t.Run("GetListID", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRecipients{}
		var expected *string
		obj.ListID = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetListID(), "getter should return the property value")
	})

	t.Run("GetListID_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRecipients{}
		obj.ListID = nil

		// Act & Assert
		assert.Nil(t, obj.GetListID(), "getter should return nil when property is nil")
	})

	t.Run("GetListID_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestRecipients
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetListID() // Should return zero value
	})

	t.Run("GetSegmentOpts", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRecipients{}
		var expected *UpdateCampaignsRequestRecipientsSegmentOpts
		obj.SegmentOpts = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetSegmentOpts(), "getter should return the property value")
	})

	t.Run("GetSegmentOpts_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRecipients{}
		obj.SegmentOpts = nil

		// Act & Assert
		assert.Nil(t, obj.GetSegmentOpts(), "getter should return nil when property is nil")
	})

	t.Run("GetSegmentOpts_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestRecipients
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetSegmentOpts() // Should return zero value
	})

	t.Run("GetSegments", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRecipients{}
		var expected *UpdateCampaignsRequestRecipientsSegments
		obj.Segments = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetSegments(), "getter should return the property value")
	})

	t.Run("GetSegments_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRecipients{}
		obj.Segments = nil

		// Act & Assert
		assert.Nil(t, obj.GetSegments(), "getter should return nil when property is nil")
	})

	t.Run("GetSegments_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestRecipients
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetSegments() // Should return zero value
	})

}

func TestSettersMarkExplicitUpdateCampaignsRequestRecipients(t *testing.T) {
	t.Run("SetListID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRecipients{}
		var fernTestValueListID *string

		// Act
		obj.SetListID(fernTestValueListID)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetSegmentOpts_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRecipients{}
		var fernTestValueSegmentOpts *UpdateCampaignsRequestRecipientsSegmentOpts

		// Act
		obj.SetSegmentOpts(fernTestValueSegmentOpts)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetSegments_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRecipients{}
		var fernTestValueSegments *UpdateCampaignsRequestRecipientsSegments

		// Act
		obj.SetSegments(fernTestValueSegments)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersUpdateCampaignsRequestRecipientsSegmentOpts(t *testing.T) {
	t.Run("SetConditions", func(t *testing.T) {
		obj := &UpdateCampaignsRequestRecipientsSegmentOpts{}
		var fernTestValueConditions *SegmentType
		obj.SetConditions(fernTestValueConditions)
		assert.Equal(t, fernTestValueConditions, obj.Conditions)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetMatch", func(t *testing.T) {
		obj := &UpdateCampaignsRequestRecipientsSegmentOpts{}
		var fernTestValueMatch *UpdateCampaignsRequestRecipientsSegmentOptsMatch
		obj.SetMatch(fernTestValueMatch)
		assert.Equal(t, fernTestValueMatch, obj.Match)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetPrebuiltSegmentID", func(t *testing.T) {
		obj := &UpdateCampaignsRequestRecipientsSegmentOpts{}
		var fernTestValuePrebuiltSegmentID *string
		obj.SetPrebuiltSegmentID(fernTestValuePrebuiltSegmentID)
		assert.Equal(t, fernTestValuePrebuiltSegmentID, obj.PrebuiltSegmentID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSavedSegmentID", func(t *testing.T) {
		obj := &UpdateCampaignsRequestRecipientsSegmentOpts{}
		var fernTestValueSavedSegmentID *UpdateCampaignsRequestRecipientsSegmentOptsSavedSegmentID
		obj.SetSavedSegmentID(fernTestValueSavedSegmentID)
		assert.Equal(t, fernTestValueSavedSegmentID, obj.SavedSegmentID)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersUpdateCampaignsRequestRecipientsSegmentOpts(t *testing.T) {
	t.Run("GetConditions", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRecipientsSegmentOpts{}
		var expected *SegmentType
		obj.Conditions = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetConditions(), "getter should return the property value")
	})

	t.Run("GetConditions_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRecipientsSegmentOpts{}
		obj.Conditions = nil

		// Act & Assert
		assert.Nil(t, obj.GetConditions(), "getter should return nil when property is nil")
	})

	t.Run("GetConditions_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestRecipientsSegmentOpts
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetConditions() // Should return zero value
	})

	t.Run("GetMatch", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRecipientsSegmentOpts{}
		var expected *UpdateCampaignsRequestRecipientsSegmentOptsMatch
		obj.Match = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetMatch(), "getter should return the property value")
	})

	t.Run("GetMatch_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRecipientsSegmentOpts{}
		obj.Match = nil

		// Act & Assert
		assert.Nil(t, obj.GetMatch(), "getter should return nil when property is nil")
	})

	t.Run("GetMatch_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestRecipientsSegmentOpts
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetMatch() // Should return zero value
	})

	t.Run("GetPrebuiltSegmentID", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRecipientsSegmentOpts{}
		var expected *string
		obj.PrebuiltSegmentID = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetPrebuiltSegmentID(), "getter should return the property value")
	})

	t.Run("GetPrebuiltSegmentID_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRecipientsSegmentOpts{}
		obj.PrebuiltSegmentID = nil

		// Act & Assert
		assert.Nil(t, obj.GetPrebuiltSegmentID(), "getter should return nil when property is nil")
	})

	t.Run("GetPrebuiltSegmentID_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestRecipientsSegmentOpts
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetPrebuiltSegmentID() // Should return zero value
	})

	t.Run("GetSavedSegmentID", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRecipientsSegmentOpts{}
		var expected *UpdateCampaignsRequestRecipientsSegmentOptsSavedSegmentID
		obj.SavedSegmentID = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetSavedSegmentID(), "getter should return the property value")
	})

	t.Run("GetSavedSegmentID_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRecipientsSegmentOpts{}
		obj.SavedSegmentID = nil

		// Act & Assert
		assert.Nil(t, obj.GetSavedSegmentID(), "getter should return nil when property is nil")
	})

	t.Run("GetSavedSegmentID_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestRecipientsSegmentOpts
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetSavedSegmentID() // Should return zero value
	})

}

func TestSettersMarkExplicitUpdateCampaignsRequestRecipientsSegmentOpts(t *testing.T) {
	t.Run("SetConditions_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRecipientsSegmentOpts{}
		var fernTestValueConditions *SegmentType

		// Act
		obj.SetConditions(fernTestValueConditions)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetMatch_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRecipientsSegmentOpts{}
		var fernTestValueMatch *UpdateCampaignsRequestRecipientsSegmentOptsMatch

		// Act
		obj.SetMatch(fernTestValueMatch)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetPrebuiltSegmentID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRecipientsSegmentOpts{}
		var fernTestValuePrebuiltSegmentID *string

		// Act
		obj.SetPrebuiltSegmentID(fernTestValuePrebuiltSegmentID)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetSavedSegmentID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRecipientsSegmentOpts{}
		var fernTestValueSavedSegmentID *UpdateCampaignsRequestRecipientsSegmentOptsSavedSegmentID

		// Act
		obj.SetSavedSegmentID(fernTestValueSavedSegmentID)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestGettersUpdateCampaignsRequestRecipientsSegmentOptsSavedSegmentID(t *testing.T) {
	t.Run("GetInteger", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRecipientsSegmentOptsSavedSegmentID{}
		var expected int
		obj.Integer = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetInteger(), "getter should return the property value")
	})

	t.Run("GetInteger_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestRecipientsSegmentOptsSavedSegmentID
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetInteger() // Should return zero value
	})

	t.Run("GetString", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRecipientsSegmentOptsSavedSegmentID{}
		var expected string
		obj.String = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetString(), "getter should return the property value")
	})

	t.Run("GetString_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestRecipientsSegmentOptsSavedSegmentID
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetString() // Should return zero value
	})

}

func TestSettersUpdateCampaignsRequestRecipientsSegments(t *testing.T) {
	t.Run("SetExcluded", func(t *testing.T) {
		obj := &UpdateCampaignsRequestRecipientsSegments{}
		var fernTestValueExcluded []any
		obj.SetExcluded(fernTestValueExcluded)
		assert.Equal(t, fernTestValueExcluded, obj.Excluded)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetTargets", func(t *testing.T) {
		obj := &UpdateCampaignsRequestRecipientsSegments{}
		var fernTestValueTargets []any
		obj.SetTargets(fernTestValueTargets)
		assert.Equal(t, fernTestValueTargets, obj.Targets)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersUpdateCampaignsRequestRecipientsSegments(t *testing.T) {
	t.Run("GetExcluded", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRecipientsSegments{}
		var expected []any
		obj.Excluded = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetExcluded(), "getter should return the property value")
	})

	t.Run("GetExcluded_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRecipientsSegments{}
		obj.Excluded = nil

		// Act & Assert
		assert.Nil(t, obj.GetExcluded(), "getter should return nil when property is nil")
	})

	t.Run("GetExcluded_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestRecipientsSegments
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetExcluded() // Should return zero value
	})

	t.Run("GetTargets", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRecipientsSegments{}
		var expected []any
		obj.Targets = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetTargets(), "getter should return the property value")
	})

	t.Run("GetTargets_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRecipientsSegments{}
		obj.Targets = nil

		// Act & Assert
		assert.Nil(t, obj.GetTargets(), "getter should return nil when property is nil")
	})

	t.Run("GetTargets_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestRecipientsSegments
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetTargets() // Should return zero value
	})

}

func TestSettersMarkExplicitUpdateCampaignsRequestRecipientsSegments(t *testing.T) {
	t.Run("SetExcluded_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRecipientsSegments{}
		var fernTestValueExcluded []any

		// Act
		obj.SetExcluded(fernTestValueExcluded)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetTargets_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRecipientsSegments{}
		var fernTestValueTargets []any

		// Act
		obj.SetTargets(fernTestValueTargets)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersUpdateCampaignsRequestRssOpts(t *testing.T) {
	t.Run("SetConstrainRssImg", func(t *testing.T) {
		obj := &UpdateCampaignsRequestRssOpts{}
		var fernTestValueConstrainRssImg *bool
		obj.SetConstrainRssImg(fernTestValueConstrainRssImg)
		assert.Equal(t, fernTestValueConstrainRssImg, obj.ConstrainRssImg)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetFeedURL", func(t *testing.T) {
		obj := &UpdateCampaignsRequestRssOpts{}
		var fernTestValueFeedURL *string
		obj.SetFeedURL(fernTestValueFeedURL)
		assert.Equal(t, fernTestValueFeedURL, obj.FeedURL)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetFrequency", func(t *testing.T) {
		obj := &UpdateCampaignsRequestRssOpts{}
		var fernTestValueFrequency *UpdateCampaignsRequestRssOptsFrequency
		obj.SetFrequency(fernTestValueFrequency)
		assert.Equal(t, fernTestValueFrequency, obj.Frequency)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSchedule", func(t *testing.T) {
		obj := &UpdateCampaignsRequestRssOpts{}
		var fernTestValueSchedule *UpdateCampaignsRequestRssOptsSchedule
		obj.SetSchedule(fernTestValueSchedule)
		assert.Equal(t, fernTestValueSchedule, obj.Schedule)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersUpdateCampaignsRequestRssOpts(t *testing.T) {
	t.Run("GetConstrainRssImg", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRssOpts{}
		var expected *bool
		obj.ConstrainRssImg = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetConstrainRssImg(), "getter should return the property value")
	})

	t.Run("GetConstrainRssImg_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRssOpts{}
		obj.ConstrainRssImg = nil

		// Act & Assert
		assert.Nil(t, obj.GetConstrainRssImg(), "getter should return nil when property is nil")
	})

	t.Run("GetConstrainRssImg_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestRssOpts
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetConstrainRssImg() // Should return zero value
	})

	t.Run("GetFeedURL", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRssOpts{}
		var expected *string
		obj.FeedURL = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetFeedURL(), "getter should return the property value")
	})

	t.Run("GetFeedURL_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRssOpts{}
		obj.FeedURL = nil

		// Act & Assert
		assert.Nil(t, obj.GetFeedURL(), "getter should return nil when property is nil")
	})

	t.Run("GetFeedURL_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestRssOpts
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetFeedURL() // Should return zero value
	})

	t.Run("GetFrequency", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRssOpts{}
		var expected *UpdateCampaignsRequestRssOptsFrequency
		obj.Frequency = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetFrequency(), "getter should return the property value")
	})

	t.Run("GetFrequency_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRssOpts{}
		obj.Frequency = nil

		// Act & Assert
		assert.Nil(t, obj.GetFrequency(), "getter should return nil when property is nil")
	})

	t.Run("GetFrequency_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestRssOpts
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetFrequency() // Should return zero value
	})

	t.Run("GetSchedule", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRssOpts{}
		var expected *UpdateCampaignsRequestRssOptsSchedule
		obj.Schedule = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetSchedule(), "getter should return the property value")
	})

	t.Run("GetSchedule_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRssOpts{}
		obj.Schedule = nil

		// Act & Assert
		assert.Nil(t, obj.GetSchedule(), "getter should return nil when property is nil")
	})

	t.Run("GetSchedule_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestRssOpts
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetSchedule() // Should return zero value
	})

}

func TestSettersMarkExplicitUpdateCampaignsRequestRssOpts(t *testing.T) {
	t.Run("SetConstrainRssImg_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRssOpts{}
		var fernTestValueConstrainRssImg *bool

		// Act
		obj.SetConstrainRssImg(fernTestValueConstrainRssImg)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetFeedURL_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRssOpts{}
		var fernTestValueFeedURL *string

		// Act
		obj.SetFeedURL(fernTestValueFeedURL)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetFrequency_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRssOpts{}
		var fernTestValueFrequency *UpdateCampaignsRequestRssOptsFrequency

		// Act
		obj.SetFrequency(fernTestValueFrequency)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetSchedule_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRssOpts{}
		var fernTestValueSchedule *UpdateCampaignsRequestRssOptsSchedule

		// Act
		obj.SetSchedule(fernTestValueSchedule)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersUpdateCampaignsRequestRssOptsSchedule(t *testing.T) {
	t.Run("SetDailySend", func(t *testing.T) {
		obj := &UpdateCampaignsRequestRssOptsSchedule{}
		var fernTestValueDailySend *UpdateCampaignsRequestRssOptsScheduleDailySend
		obj.SetDailySend(fernTestValueDailySend)
		assert.Equal(t, fernTestValueDailySend, obj.DailySend)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetHour", func(t *testing.T) {
		obj := &UpdateCampaignsRequestRssOptsSchedule{}
		var fernTestValueHour *int
		obj.SetHour(fernTestValueHour)
		assert.Equal(t, fernTestValueHour, obj.Hour)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetMonthlySendDate", func(t *testing.T) {
		obj := &UpdateCampaignsRequestRssOptsSchedule{}
		var fernTestValueMonthlySendDate *float64
		obj.SetMonthlySendDate(fernTestValueMonthlySendDate)
		assert.Equal(t, fernTestValueMonthlySendDate, obj.MonthlySendDate)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetWeeklySendDay", func(t *testing.T) {
		obj := &UpdateCampaignsRequestRssOptsSchedule{}
		var fernTestValueWeeklySendDay *UpdateCampaignsRequestRssOptsScheduleWeeklySendDay
		obj.SetWeeklySendDay(fernTestValueWeeklySendDay)
		assert.Equal(t, fernTestValueWeeklySendDay, obj.WeeklySendDay)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersUpdateCampaignsRequestRssOptsSchedule(t *testing.T) {
	t.Run("GetDailySend", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRssOptsSchedule{}
		var expected *UpdateCampaignsRequestRssOptsScheduleDailySend
		obj.DailySend = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetDailySend(), "getter should return the property value")
	})

	t.Run("GetDailySend_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRssOptsSchedule{}
		obj.DailySend = nil

		// Act & Assert
		assert.Nil(t, obj.GetDailySend(), "getter should return nil when property is nil")
	})

	t.Run("GetDailySend_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestRssOptsSchedule
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetDailySend() // Should return zero value
	})

	t.Run("GetHour", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRssOptsSchedule{}
		var expected *int
		obj.Hour = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetHour(), "getter should return the property value")
	})

	t.Run("GetHour_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRssOptsSchedule{}
		obj.Hour = nil

		// Act & Assert
		assert.Nil(t, obj.GetHour(), "getter should return nil when property is nil")
	})

	t.Run("GetHour_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestRssOptsSchedule
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetHour() // Should return zero value
	})

	t.Run("GetMonthlySendDate", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRssOptsSchedule{}
		var expected *float64
		obj.MonthlySendDate = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetMonthlySendDate(), "getter should return the property value")
	})

	t.Run("GetMonthlySendDate_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRssOptsSchedule{}
		obj.MonthlySendDate = nil

		// Act & Assert
		assert.Nil(t, obj.GetMonthlySendDate(), "getter should return nil when property is nil")
	})

	t.Run("GetMonthlySendDate_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestRssOptsSchedule
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetMonthlySendDate() // Should return zero value
	})

	t.Run("GetWeeklySendDay", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRssOptsSchedule{}
		var expected *UpdateCampaignsRequestRssOptsScheduleWeeklySendDay
		obj.WeeklySendDay = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetWeeklySendDay(), "getter should return the property value")
	})

	t.Run("GetWeeklySendDay_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRssOptsSchedule{}
		obj.WeeklySendDay = nil

		// Act & Assert
		assert.Nil(t, obj.GetWeeklySendDay(), "getter should return nil when property is nil")
	})

	t.Run("GetWeeklySendDay_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestRssOptsSchedule
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetWeeklySendDay() // Should return zero value
	})

}

func TestSettersMarkExplicitUpdateCampaignsRequestRssOptsSchedule(t *testing.T) {
	t.Run("SetDailySend_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRssOptsSchedule{}
		var fernTestValueDailySend *UpdateCampaignsRequestRssOptsScheduleDailySend

		// Act
		obj.SetDailySend(fernTestValueDailySend)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetHour_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRssOptsSchedule{}
		var fernTestValueHour *int

		// Act
		obj.SetHour(fernTestValueHour)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetMonthlySendDate_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRssOptsSchedule{}
		var fernTestValueMonthlySendDate *float64

		// Act
		obj.SetMonthlySendDate(fernTestValueMonthlySendDate)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetWeeklySendDay_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRssOptsSchedule{}
		var fernTestValueWeeklySendDay *UpdateCampaignsRequestRssOptsScheduleWeeklySendDay

		// Act
		obj.SetWeeklySendDay(fernTestValueWeeklySendDay)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersUpdateCampaignsRequestRssOptsScheduleDailySend(t *testing.T) {
	t.Run("SetFriday", func(t *testing.T) {
		obj := &UpdateCampaignsRequestRssOptsScheduleDailySend{}
		var fernTestValueFriday *bool
		obj.SetFriday(fernTestValueFriday)
		assert.Equal(t, fernTestValueFriday, obj.Friday)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetMonday", func(t *testing.T) {
		obj := &UpdateCampaignsRequestRssOptsScheduleDailySend{}
		var fernTestValueMonday *bool
		obj.SetMonday(fernTestValueMonday)
		assert.Equal(t, fernTestValueMonday, obj.Monday)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSaturday", func(t *testing.T) {
		obj := &UpdateCampaignsRequestRssOptsScheduleDailySend{}
		var fernTestValueSaturday *bool
		obj.SetSaturday(fernTestValueSaturday)
		assert.Equal(t, fernTestValueSaturday, obj.Saturday)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSunday", func(t *testing.T) {
		obj := &UpdateCampaignsRequestRssOptsScheduleDailySend{}
		var fernTestValueSunday *bool
		obj.SetSunday(fernTestValueSunday)
		assert.Equal(t, fernTestValueSunday, obj.Sunday)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetThursday", func(t *testing.T) {
		obj := &UpdateCampaignsRequestRssOptsScheduleDailySend{}
		var fernTestValueThursday *bool
		obj.SetThursday(fernTestValueThursday)
		assert.Equal(t, fernTestValueThursday, obj.Thursday)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetTuesday", func(t *testing.T) {
		obj := &UpdateCampaignsRequestRssOptsScheduleDailySend{}
		var fernTestValueTuesday *bool
		obj.SetTuesday(fernTestValueTuesday)
		assert.Equal(t, fernTestValueTuesday, obj.Tuesday)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetWednesday", func(t *testing.T) {
		obj := &UpdateCampaignsRequestRssOptsScheduleDailySend{}
		var fernTestValueWednesday *bool
		obj.SetWednesday(fernTestValueWednesday)
		assert.Equal(t, fernTestValueWednesday, obj.Wednesday)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersUpdateCampaignsRequestRssOptsScheduleDailySend(t *testing.T) {
	t.Run("GetFriday", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRssOptsScheduleDailySend{}
		var expected *bool
		obj.Friday = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetFriday(), "getter should return the property value")
	})

	t.Run("GetFriday_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRssOptsScheduleDailySend{}
		obj.Friday = nil

		// Act & Assert
		assert.Nil(t, obj.GetFriday(), "getter should return nil when property is nil")
	})

	t.Run("GetFriday_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestRssOptsScheduleDailySend
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetFriday() // Should return zero value
	})

	t.Run("GetMonday", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRssOptsScheduleDailySend{}
		var expected *bool
		obj.Monday = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetMonday(), "getter should return the property value")
	})

	t.Run("GetMonday_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRssOptsScheduleDailySend{}
		obj.Monday = nil

		// Act & Assert
		assert.Nil(t, obj.GetMonday(), "getter should return nil when property is nil")
	})

	t.Run("GetMonday_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestRssOptsScheduleDailySend
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetMonday() // Should return zero value
	})

	t.Run("GetSaturday", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRssOptsScheduleDailySend{}
		var expected *bool
		obj.Saturday = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetSaturday(), "getter should return the property value")
	})

	t.Run("GetSaturday_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRssOptsScheduleDailySend{}
		obj.Saturday = nil

		// Act & Assert
		assert.Nil(t, obj.GetSaturday(), "getter should return nil when property is nil")
	})

	t.Run("GetSaturday_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestRssOptsScheduleDailySend
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetSaturday() // Should return zero value
	})

	t.Run("GetSunday", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRssOptsScheduleDailySend{}
		var expected *bool
		obj.Sunday = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetSunday(), "getter should return the property value")
	})

	t.Run("GetSunday_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRssOptsScheduleDailySend{}
		obj.Sunday = nil

		// Act & Assert
		assert.Nil(t, obj.GetSunday(), "getter should return nil when property is nil")
	})

	t.Run("GetSunday_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestRssOptsScheduleDailySend
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetSunday() // Should return zero value
	})

	t.Run("GetThursday", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRssOptsScheduleDailySend{}
		var expected *bool
		obj.Thursday = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetThursday(), "getter should return the property value")
	})

	t.Run("GetThursday_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRssOptsScheduleDailySend{}
		obj.Thursday = nil

		// Act & Assert
		assert.Nil(t, obj.GetThursday(), "getter should return nil when property is nil")
	})

	t.Run("GetThursday_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestRssOptsScheduleDailySend
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetThursday() // Should return zero value
	})

	t.Run("GetTuesday", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRssOptsScheduleDailySend{}
		var expected *bool
		obj.Tuesday = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetTuesday(), "getter should return the property value")
	})

	t.Run("GetTuesday_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRssOptsScheduleDailySend{}
		obj.Tuesday = nil

		// Act & Assert
		assert.Nil(t, obj.GetTuesday(), "getter should return nil when property is nil")
	})

	t.Run("GetTuesday_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestRssOptsScheduleDailySend
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetTuesday() // Should return zero value
	})

	t.Run("GetWednesday", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRssOptsScheduleDailySend{}
		var expected *bool
		obj.Wednesday = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetWednesday(), "getter should return the property value")
	})

	t.Run("GetWednesday_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRssOptsScheduleDailySend{}
		obj.Wednesday = nil

		// Act & Assert
		assert.Nil(t, obj.GetWednesday(), "getter should return nil when property is nil")
	})

	t.Run("GetWednesday_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestRssOptsScheduleDailySend
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetWednesday() // Should return zero value
	})

}

func TestSettersMarkExplicitUpdateCampaignsRequestRssOptsScheduleDailySend(t *testing.T) {
	t.Run("SetFriday_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRssOptsScheduleDailySend{}
		var fernTestValueFriday *bool

		// Act
		obj.SetFriday(fernTestValueFriday)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetMonday_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRssOptsScheduleDailySend{}
		var fernTestValueMonday *bool

		// Act
		obj.SetMonday(fernTestValueMonday)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetSaturday_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRssOptsScheduleDailySend{}
		var fernTestValueSaturday *bool

		// Act
		obj.SetSaturday(fernTestValueSaturday)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetSunday_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRssOptsScheduleDailySend{}
		var fernTestValueSunday *bool

		// Act
		obj.SetSunday(fernTestValueSunday)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetThursday_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRssOptsScheduleDailySend{}
		var fernTestValueThursday *bool

		// Act
		obj.SetThursday(fernTestValueThursday)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetTuesday_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRssOptsScheduleDailySend{}
		var fernTestValueTuesday *bool

		// Act
		obj.SetTuesday(fernTestValueTuesday)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetWednesday_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRssOptsScheduleDailySend{}
		var fernTestValueWednesday *bool

		// Act
		obj.SetWednesday(fernTestValueWednesday)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersUpdateCampaignsRequestSettings(t *testing.T) {
	t.Run("SetAuthenticate", func(t *testing.T) {
		obj := &UpdateCampaignsRequestSettings{}
		var fernTestValueAuthenticate *bool
		obj.SetAuthenticate(fernTestValueAuthenticate)
		assert.Equal(t, fernTestValueAuthenticate, obj.Authenticate)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetAutoFbPost", func(t *testing.T) {
		obj := &UpdateCampaignsRequestSettings{}
		var fernTestValueAutoFbPost []string
		obj.SetAutoFbPost(fernTestValueAutoFbPost)
		assert.Equal(t, fernTestValueAutoFbPost, obj.AutoFbPost)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetAutoFooter", func(t *testing.T) {
		obj := &UpdateCampaignsRequestSettings{}
		var fernTestValueAutoFooter *bool
		obj.SetAutoFooter(fernTestValueAutoFooter)
		assert.Equal(t, fernTestValueAutoFooter, obj.AutoFooter)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetAutoTweet", func(t *testing.T) {
		obj := &UpdateCampaignsRequestSettings{}
		var fernTestValueAutoTweet *bool
		obj.SetAutoTweet(fernTestValueAutoTweet)
		assert.Equal(t, fernTestValueAutoTweet, obj.AutoTweet)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetFbComments", func(t *testing.T) {
		obj := &UpdateCampaignsRequestSettings{}
		var fernTestValueFbComments *bool
		obj.SetFbComments(fernTestValueFbComments)
		assert.Equal(t, fernTestValueFbComments, obj.FbComments)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetFolderID", func(t *testing.T) {
		obj := &UpdateCampaignsRequestSettings{}
		var fernTestValueFolderID *string
		obj.SetFolderID(fernTestValueFolderID)
		assert.Equal(t, fernTestValueFolderID, obj.FolderID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetFromName", func(t *testing.T) {
		obj := &UpdateCampaignsRequestSettings{}
		var fernTestValueFromName *string
		obj.SetFromName(fernTestValueFromName)
		assert.Equal(t, fernTestValueFromName, obj.FromName)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetInlineCSS", func(t *testing.T) {
		obj := &UpdateCampaignsRequestSettings{}
		var fernTestValueInlineCSS *bool
		obj.SetInlineCSS(fernTestValueInlineCSS)
		assert.Equal(t, fernTestValueInlineCSS, obj.InlineCSS)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetPreviewText", func(t *testing.T) {
		obj := &UpdateCampaignsRequestSettings{}
		var fernTestValuePreviewText *string
		obj.SetPreviewText(fernTestValuePreviewText)
		assert.Equal(t, fernTestValuePreviewText, obj.PreviewText)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetReplyTo", func(t *testing.T) {
		obj := &UpdateCampaignsRequestSettings{}
		var fernTestValueReplyTo *string
		obj.SetReplyTo(fernTestValueReplyTo)
		assert.Equal(t, fernTestValueReplyTo, obj.ReplyTo)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSubjectLine", func(t *testing.T) {
		obj := &UpdateCampaignsRequestSettings{}
		var fernTestValueSubjectLine *string
		obj.SetSubjectLine(fernTestValueSubjectLine)
		assert.Equal(t, fernTestValueSubjectLine, obj.SubjectLine)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetTemplateID", func(t *testing.T) {
		obj := &UpdateCampaignsRequestSettings{}
		var fernTestValueTemplateID *int
		obj.SetTemplateID(fernTestValueTemplateID)
		assert.Equal(t, fernTestValueTemplateID, obj.TemplateID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetTitle", func(t *testing.T) {
		obj := &UpdateCampaignsRequestSettings{}
		var fernTestValueTitle *string
		obj.SetTitle(fernTestValueTitle)
		assert.Equal(t, fernTestValueTitle, obj.Title)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetToName", func(t *testing.T) {
		obj := &UpdateCampaignsRequestSettings{}
		var fernTestValueToName *string
		obj.SetToName(fernTestValueToName)
		assert.Equal(t, fernTestValueToName, obj.ToName)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetUseConversation", func(t *testing.T) {
		obj := &UpdateCampaignsRequestSettings{}
		var fernTestValueUseConversation *bool
		obj.SetUseConversation(fernTestValueUseConversation)
		assert.Equal(t, fernTestValueUseConversation, obj.UseConversation)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersUpdateCampaignsRequestSettings(t *testing.T) {
	t.Run("GetAuthenticate", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSettings{}
		var expected *bool
		obj.Authenticate = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetAuthenticate(), "getter should return the property value")
	})

	t.Run("GetAuthenticate_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSettings{}
		obj.Authenticate = nil

		// Act & Assert
		assert.Nil(t, obj.GetAuthenticate(), "getter should return nil when property is nil")
	})

	t.Run("GetAuthenticate_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetAuthenticate() // Should return zero value
	})

	t.Run("GetAutoFbPost", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSettings{}
		var expected []string
		obj.AutoFbPost = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetAutoFbPost(), "getter should return the property value")
	})

	t.Run("GetAutoFbPost_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSettings{}
		obj.AutoFbPost = nil

		// Act & Assert
		assert.Nil(t, obj.GetAutoFbPost(), "getter should return nil when property is nil")
	})

	t.Run("GetAutoFbPost_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetAutoFbPost() // Should return zero value
	})

	t.Run("GetAutoFooter", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSettings{}
		var expected *bool
		obj.AutoFooter = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetAutoFooter(), "getter should return the property value")
	})

	t.Run("GetAutoFooter_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSettings{}
		obj.AutoFooter = nil

		// Act & Assert
		assert.Nil(t, obj.GetAutoFooter(), "getter should return nil when property is nil")
	})

	t.Run("GetAutoFooter_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetAutoFooter() // Should return zero value
	})

	t.Run("GetAutoTweet", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSettings{}
		var expected *bool
		obj.AutoTweet = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetAutoTweet(), "getter should return the property value")
	})

	t.Run("GetAutoTweet_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSettings{}
		obj.AutoTweet = nil

		// Act & Assert
		assert.Nil(t, obj.GetAutoTweet(), "getter should return nil when property is nil")
	})

	t.Run("GetAutoTweet_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetAutoTweet() // Should return zero value
	})

	t.Run("GetFbComments", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSettings{}
		var expected *bool
		obj.FbComments = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetFbComments(), "getter should return the property value")
	})

	t.Run("GetFbComments_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSettings{}
		obj.FbComments = nil

		// Act & Assert
		assert.Nil(t, obj.GetFbComments(), "getter should return nil when property is nil")
	})

	t.Run("GetFbComments_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetFbComments() // Should return zero value
	})

	t.Run("GetFolderID", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSettings{}
		var expected *string
		obj.FolderID = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetFolderID(), "getter should return the property value")
	})

	t.Run("GetFolderID_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSettings{}
		obj.FolderID = nil

		// Act & Assert
		assert.Nil(t, obj.GetFolderID(), "getter should return nil when property is nil")
	})

	t.Run("GetFolderID_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetFolderID() // Should return zero value
	})

	t.Run("GetFromName", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSettings{}
		var expected *string
		obj.FromName = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetFromName(), "getter should return the property value")
	})

	t.Run("GetFromName_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSettings{}
		obj.FromName = nil

		// Act & Assert
		assert.Nil(t, obj.GetFromName(), "getter should return nil when property is nil")
	})

	t.Run("GetFromName_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetFromName() // Should return zero value
	})

	t.Run("GetInlineCSS", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSettings{}
		var expected *bool
		obj.InlineCSS = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetInlineCSS(), "getter should return the property value")
	})

	t.Run("GetInlineCSS_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSettings{}
		obj.InlineCSS = nil

		// Act & Assert
		assert.Nil(t, obj.GetInlineCSS(), "getter should return nil when property is nil")
	})

	t.Run("GetInlineCSS_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetInlineCSS() // Should return zero value
	})

	t.Run("GetPreviewText", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSettings{}
		var expected *string
		obj.PreviewText = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetPreviewText(), "getter should return the property value")
	})

	t.Run("GetPreviewText_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSettings{}
		obj.PreviewText = nil

		// Act & Assert
		assert.Nil(t, obj.GetPreviewText(), "getter should return nil when property is nil")
	})

	t.Run("GetPreviewText_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetPreviewText() // Should return zero value
	})

	t.Run("GetReplyTo", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSettings{}
		var expected *string
		obj.ReplyTo = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetReplyTo(), "getter should return the property value")
	})

	t.Run("GetReplyTo_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSettings{}
		obj.ReplyTo = nil

		// Act & Assert
		assert.Nil(t, obj.GetReplyTo(), "getter should return nil when property is nil")
	})

	t.Run("GetReplyTo_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetReplyTo() // Should return zero value
	})

	t.Run("GetSubjectLine", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSettings{}
		var expected *string
		obj.SubjectLine = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetSubjectLine(), "getter should return the property value")
	})

	t.Run("GetSubjectLine_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSettings{}
		obj.SubjectLine = nil

		// Act & Assert
		assert.Nil(t, obj.GetSubjectLine(), "getter should return nil when property is nil")
	})

	t.Run("GetSubjectLine_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetSubjectLine() // Should return zero value
	})

	t.Run("GetTemplateID", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSettings{}
		var expected *int
		obj.TemplateID = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetTemplateID(), "getter should return the property value")
	})

	t.Run("GetTemplateID_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSettings{}
		obj.TemplateID = nil

		// Act & Assert
		assert.Nil(t, obj.GetTemplateID(), "getter should return nil when property is nil")
	})

	t.Run("GetTemplateID_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetTemplateID() // Should return zero value
	})

	t.Run("GetTitle", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSettings{}
		var expected *string
		obj.Title = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetTitle(), "getter should return the property value")
	})

	t.Run("GetTitle_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSettings{}
		obj.Title = nil

		// Act & Assert
		assert.Nil(t, obj.GetTitle(), "getter should return nil when property is nil")
	})

	t.Run("GetTitle_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetTitle() // Should return zero value
	})

	t.Run("GetToName", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSettings{}
		var expected *string
		obj.ToName = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetToName(), "getter should return the property value")
	})

	t.Run("GetToName_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSettings{}
		obj.ToName = nil

		// Act & Assert
		assert.Nil(t, obj.GetToName(), "getter should return nil when property is nil")
	})

	t.Run("GetToName_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetToName() // Should return zero value
	})

	t.Run("GetUseConversation", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSettings{}
		var expected *bool
		obj.UseConversation = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetUseConversation(), "getter should return the property value")
	})

	t.Run("GetUseConversation_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSettings{}
		obj.UseConversation = nil

		// Act & Assert
		assert.Nil(t, obj.GetUseConversation(), "getter should return nil when property is nil")
	})

	t.Run("GetUseConversation_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetUseConversation() // Should return zero value
	})

}

func TestSettersMarkExplicitUpdateCampaignsRequestSettings(t *testing.T) {
	t.Run("SetAuthenticate_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSettings{}
		var fernTestValueAuthenticate *bool

		// Act
		obj.SetAuthenticate(fernTestValueAuthenticate)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetAutoFbPost_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSettings{}
		var fernTestValueAutoFbPost []string

		// Act
		obj.SetAutoFbPost(fernTestValueAutoFbPost)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetAutoFooter_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSettings{}
		var fernTestValueAutoFooter *bool

		// Act
		obj.SetAutoFooter(fernTestValueAutoFooter)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetAutoTweet_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSettings{}
		var fernTestValueAutoTweet *bool

		// Act
		obj.SetAutoTweet(fernTestValueAutoTweet)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetFbComments_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSettings{}
		var fernTestValueFbComments *bool

		// Act
		obj.SetFbComments(fernTestValueFbComments)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetFolderID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSettings{}
		var fernTestValueFolderID *string

		// Act
		obj.SetFolderID(fernTestValueFolderID)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetFromName_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSettings{}
		var fernTestValueFromName *string

		// Act
		obj.SetFromName(fernTestValueFromName)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetInlineCSS_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSettings{}
		var fernTestValueInlineCSS *bool

		// Act
		obj.SetInlineCSS(fernTestValueInlineCSS)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetPreviewText_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSettings{}
		var fernTestValuePreviewText *string

		// Act
		obj.SetPreviewText(fernTestValuePreviewText)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetReplyTo_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSettings{}
		var fernTestValueReplyTo *string

		// Act
		obj.SetReplyTo(fernTestValueReplyTo)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetSubjectLine_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSettings{}
		var fernTestValueSubjectLine *string

		// Act
		obj.SetSubjectLine(fernTestValueSubjectLine)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetTemplateID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSettings{}
		var fernTestValueTemplateID *int

		// Act
		obj.SetTemplateID(fernTestValueTemplateID)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetTitle_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSettings{}
		var fernTestValueTitle *string

		// Act
		obj.SetTitle(fernTestValueTitle)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetToName_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSettings{}
		var fernTestValueToName *string

		// Act
		obj.SetToName(fernTestValueToName)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetUseConversation_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSettings{}
		var fernTestValueUseConversation *bool

		// Act
		obj.SetUseConversation(fernTestValueUseConversation)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersUpdateCampaignsRequestSocialCard(t *testing.T) {
	t.Run("SetDescription", func(t *testing.T) {
		obj := &UpdateCampaignsRequestSocialCard{}
		var fernTestValueDescription *string
		obj.SetDescription(fernTestValueDescription)
		assert.Equal(t, fernTestValueDescription, obj.Description)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetImageURL", func(t *testing.T) {
		obj := &UpdateCampaignsRequestSocialCard{}
		var fernTestValueImageURL *string
		obj.SetImageURL(fernTestValueImageURL)
		assert.Equal(t, fernTestValueImageURL, obj.ImageURL)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetTitle", func(t *testing.T) {
		obj := &UpdateCampaignsRequestSocialCard{}
		var fernTestValueTitle *string
		obj.SetTitle(fernTestValueTitle)
		assert.Equal(t, fernTestValueTitle, obj.Title)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersUpdateCampaignsRequestSocialCard(t *testing.T) {
	t.Run("GetDescription", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSocialCard{}
		var expected *string
		obj.Description = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetDescription(), "getter should return the property value")
	})

	t.Run("GetDescription_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSocialCard{}
		obj.Description = nil

		// Act & Assert
		assert.Nil(t, obj.GetDescription(), "getter should return nil when property is nil")
	})

	t.Run("GetDescription_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestSocialCard
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetDescription() // Should return zero value
	})

	t.Run("GetImageURL", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSocialCard{}
		var expected *string
		obj.ImageURL = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetImageURL(), "getter should return the property value")
	})

	t.Run("GetImageURL_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSocialCard{}
		obj.ImageURL = nil

		// Act & Assert
		assert.Nil(t, obj.GetImageURL(), "getter should return nil when property is nil")
	})

	t.Run("GetImageURL_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestSocialCard
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetImageURL() // Should return zero value
	})

	t.Run("GetTitle", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSocialCard{}
		var expected *string
		obj.Title = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetTitle(), "getter should return the property value")
	})

	t.Run("GetTitle_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSocialCard{}
		obj.Title = nil

		// Act & Assert
		assert.Nil(t, obj.GetTitle(), "getter should return nil when property is nil")
	})

	t.Run("GetTitle_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestSocialCard
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetTitle() // Should return zero value
	})

}

func TestSettersMarkExplicitUpdateCampaignsRequestSocialCard(t *testing.T) {
	t.Run("SetDescription_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSocialCard{}
		var fernTestValueDescription *string

		// Act
		obj.SetDescription(fernTestValueDescription)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetImageURL_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSocialCard{}
		var fernTestValueImageURL *string

		// Act
		obj.SetImageURL(fernTestValueImageURL)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetTitle_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSocialCard{}
		var fernTestValueTitle *string

		// Act
		obj.SetTitle(fernTestValueTitle)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersUpdateCampaignsRequestVariateSettings(t *testing.T) {
	t.Run("SetFromNames", func(t *testing.T) {
		obj := &UpdateCampaignsRequestVariateSettings{}
		var fernTestValueFromNames []string
		obj.SetFromNames(fernTestValueFromNames)
		assert.Equal(t, fernTestValueFromNames, obj.FromNames)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetReplyToAddresses", func(t *testing.T) {
		obj := &UpdateCampaignsRequestVariateSettings{}
		var fernTestValueReplyToAddresses []string
		obj.SetReplyToAddresses(fernTestValueReplyToAddresses)
		assert.Equal(t, fernTestValueReplyToAddresses, obj.ReplyToAddresses)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSendTimes", func(t *testing.T) {
		obj := &UpdateCampaignsRequestVariateSettings{}
		var fernTestValueSendTimes []*UpdateCampaignsRequestVariateSettingsSendTimesItem
		obj.SetSendTimes(fernTestValueSendTimes)
		assert.Equal(t, fernTestValueSendTimes, obj.SendTimes)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSubjectLines", func(t *testing.T) {
		obj := &UpdateCampaignsRequestVariateSettings{}
		var fernTestValueSubjectLines []string
		obj.SetSubjectLines(fernTestValueSubjectLines)
		assert.Equal(t, fernTestValueSubjectLines, obj.SubjectLines)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetTestSize", func(t *testing.T) {
		obj := &UpdateCampaignsRequestVariateSettings{}
		var fernTestValueTestSize *int
		obj.SetTestSize(fernTestValueTestSize)
		assert.Equal(t, fernTestValueTestSize, obj.TestSize)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetWaitTime", func(t *testing.T) {
		obj := &UpdateCampaignsRequestVariateSettings{}
		var fernTestValueWaitTime *int
		obj.SetWaitTime(fernTestValueWaitTime)
		assert.Equal(t, fernTestValueWaitTime, obj.WaitTime)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetWinnerCriteria", func(t *testing.T) {
		obj := &UpdateCampaignsRequestVariateSettings{}
		var fernTestValueWinnerCriteria *UpdateCampaignsRequestVariateSettingsWinnerCriteria
		obj.SetWinnerCriteria(fernTestValueWinnerCriteria)
		assert.Equal(t, fernTestValueWinnerCriteria, obj.WinnerCriteria)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersUpdateCampaignsRequestVariateSettings(t *testing.T) {
	t.Run("GetFromNames", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestVariateSettings{}
		var expected []string
		obj.FromNames = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetFromNames(), "getter should return the property value")
	})

	t.Run("GetFromNames_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestVariateSettings{}
		obj.FromNames = nil

		// Act & Assert
		assert.Nil(t, obj.GetFromNames(), "getter should return nil when property is nil")
	})

	t.Run("GetFromNames_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestVariateSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetFromNames() // Should return zero value
	})

	t.Run("GetReplyToAddresses", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestVariateSettings{}
		var expected []string
		obj.ReplyToAddresses = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetReplyToAddresses(), "getter should return the property value")
	})

	t.Run("GetReplyToAddresses_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestVariateSettings{}
		obj.ReplyToAddresses = nil

		// Act & Assert
		assert.Nil(t, obj.GetReplyToAddresses(), "getter should return nil when property is nil")
	})

	t.Run("GetReplyToAddresses_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestVariateSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetReplyToAddresses() // Should return zero value
	})

	t.Run("GetSendTimes", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestVariateSettings{}
		var expected []*UpdateCampaignsRequestVariateSettingsSendTimesItem
		obj.SendTimes = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetSendTimes(), "getter should return the property value")
	})

	t.Run("GetSendTimes_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestVariateSettings{}
		obj.SendTimes = nil

		// Act & Assert
		assert.Nil(t, obj.GetSendTimes(), "getter should return nil when property is nil")
	})

	t.Run("GetSendTimes_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestVariateSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetSendTimes() // Should return zero value
	})

	t.Run("GetSubjectLines", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestVariateSettings{}
		var expected []string
		obj.SubjectLines = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetSubjectLines(), "getter should return the property value")
	})

	t.Run("GetSubjectLines_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestVariateSettings{}
		obj.SubjectLines = nil

		// Act & Assert
		assert.Nil(t, obj.GetSubjectLines(), "getter should return nil when property is nil")
	})

	t.Run("GetSubjectLines_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestVariateSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetSubjectLines() // Should return zero value
	})

	t.Run("GetTestSize", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestVariateSettings{}
		var expected *int
		obj.TestSize = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetTestSize(), "getter should return the property value")
	})

	t.Run("GetTestSize_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestVariateSettings{}
		obj.TestSize = nil

		// Act & Assert
		assert.Nil(t, obj.GetTestSize(), "getter should return nil when property is nil")
	})

	t.Run("GetTestSize_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestVariateSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetTestSize() // Should return zero value
	})

	t.Run("GetWaitTime", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestVariateSettings{}
		var expected *int
		obj.WaitTime = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetWaitTime(), "getter should return the property value")
	})

	t.Run("GetWaitTime_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestVariateSettings{}
		obj.WaitTime = nil

		// Act & Assert
		assert.Nil(t, obj.GetWaitTime(), "getter should return nil when property is nil")
	})

	t.Run("GetWaitTime_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestVariateSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetWaitTime() // Should return zero value
	})

	t.Run("GetWinnerCriteria", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestVariateSettings{}
		var expected *UpdateCampaignsRequestVariateSettingsWinnerCriteria
		obj.WinnerCriteria = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetWinnerCriteria(), "getter should return the property value")
	})

	t.Run("GetWinnerCriteria_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestVariateSettings{}
		obj.WinnerCriteria = nil

		// Act & Assert
		assert.Nil(t, obj.GetWinnerCriteria(), "getter should return nil when property is nil")
	})

	t.Run("GetWinnerCriteria_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestVariateSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetWinnerCriteria() // Should return zero value
	})

}

func TestSettersMarkExplicitUpdateCampaignsRequestVariateSettings(t *testing.T) {
	t.Run("SetFromNames_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestVariateSettings{}
		var fernTestValueFromNames []string

		// Act
		obj.SetFromNames(fernTestValueFromNames)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetReplyToAddresses_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestVariateSettings{}
		var fernTestValueReplyToAddresses []string

		// Act
		obj.SetReplyToAddresses(fernTestValueReplyToAddresses)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetSendTimes_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestVariateSettings{}
		var fernTestValueSendTimes []*UpdateCampaignsRequestVariateSettingsSendTimesItem

		// Act
		obj.SetSendTimes(fernTestValueSendTimes)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetSubjectLines_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestVariateSettings{}
		var fernTestValueSubjectLines []string

		// Act
		obj.SetSubjectLines(fernTestValueSubjectLines)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetTestSize_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestVariateSettings{}
		var fernTestValueTestSize *int

		// Act
		obj.SetTestSize(fernTestValueTestSize)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetWaitTime_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestVariateSettings{}
		var fernTestValueWaitTime *int

		// Act
		obj.SetWaitTime(fernTestValueWaitTime)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetWinnerCriteria_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestVariateSettings{}
		var fernTestValueWinnerCriteria *UpdateCampaignsRequestVariateSettingsWinnerCriteria

		// Act
		obj.SetWinnerCriteria(fernTestValueWinnerCriteria)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestGettersUpdateCampaignsRequestVariateSettingsSendTimesItem(t *testing.T) {
	t.Run("GetDateTime", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestVariateSettingsSendTimesItem{}
		var expected time.Time
		obj.DateTime = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetDateTime(), "getter should return the property value")
	})

	t.Run("GetDateTime_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestVariateSettingsSendTimesItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetDateTime() // Should return zero value
	})

	t.Run("GetString", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestVariateSettingsSendTimesItem{}
		var expected string
		obj.String = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetString(), "getter should return the property value")
	})

	t.Run("GetString_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestVariateSettingsSendTimesItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetString() // Should return zero value
	})

}

func TestSettersUpdateCampaignsRequest(t *testing.T) {
	t.Run("SetCampaignID", func(t *testing.T) {
		obj := &UpdateCampaignsRequest{}
		var fernTestValueCampaignID string
		obj.SetCampaignID(fernTestValueCampaignID)
		assert.Equal(t, fernTestValueCampaignID, obj.CampaignID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetRecipients", func(t *testing.T) {
		obj := &UpdateCampaignsRequest{}
		var fernTestValueRecipients *UpdateCampaignsRequestRecipients
		obj.SetRecipients(fernTestValueRecipients)
		assert.Equal(t, fernTestValueRecipients, obj.Recipients)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetRssOpts", func(t *testing.T) {
		obj := &UpdateCampaignsRequest{}
		var fernTestValueRssOpts *UpdateCampaignsRequestRssOpts
		obj.SetRssOpts(fernTestValueRssOpts)
		assert.Equal(t, fernTestValueRssOpts, obj.RssOpts)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSettings", func(t *testing.T) {
		obj := &UpdateCampaignsRequest{}
		var fernTestValueSettings *UpdateCampaignsRequestSettings
		obj.SetSettings(fernTestValueSettings)
		assert.Equal(t, fernTestValueSettings, obj.Settings)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSocialCard", func(t *testing.T) {
		obj := &UpdateCampaignsRequest{}
		var fernTestValueSocialCard *UpdateCampaignsRequestSocialCard
		obj.SetSocialCard(fernTestValueSocialCard)
		assert.Equal(t, fernTestValueSocialCard, obj.SocialCard)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetTracking", func(t *testing.T) {
		obj := &UpdateCampaignsRequest{}
		var fernTestValueTracking *CampaignTrackingOptions
		obj.SetTracking(fernTestValueTracking)
		assert.Equal(t, fernTestValueTracking, obj.Tracking)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetVariateSettings", func(t *testing.T) {
		obj := &UpdateCampaignsRequest{}
		var fernTestValueVariateSettings *UpdateCampaignsRequestVariateSettings
		obj.SetVariateSettings(fernTestValueVariateSettings)
		assert.Equal(t, fernTestValueVariateSettings, obj.VariateSettings)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestSettersMarkExplicitUpdateCampaignsRequest(t *testing.T) {
	t.Run("SetCampaignID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequest{}
		var fernTestValueCampaignID string

		// Act
		obj.SetCampaignID(fernTestValueCampaignID)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetRecipients_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequest{}
		var fernTestValueRecipients *UpdateCampaignsRequestRecipients

		// Act
		obj.SetRecipients(fernTestValueRecipients)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetRssOpts_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequest{}
		var fernTestValueRssOpts *UpdateCampaignsRequestRssOpts

		// Act
		obj.SetRssOpts(fernTestValueRssOpts)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetSettings_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequest{}
		var fernTestValueSettings *UpdateCampaignsRequestSettings

		// Act
		obj.SetSettings(fernTestValueSettings)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetSocialCard_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequest{}
		var fernTestValueSocialCard *UpdateCampaignsRequestSocialCard

		// Act
		obj.SetSocialCard(fernTestValueSocialCard)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetTracking_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequest{}
		var fernTestValueTracking *CampaignTrackingOptions

		// Act
		obj.SetTracking(fernTestValueTracking)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetVariateSettings_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequest{}
		var fernTestValueVariateSettings *UpdateCampaignsRequestVariateSettings

		// Act
		obj.SetVariateSettings(fernTestValueVariateSettings)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersUpdateFeedbackCampaignsRequest(t *testing.T) {
	t.Run("SetCampaignID", func(t *testing.T) {
		obj := &UpdateFeedbackCampaignsRequest{}
		var fernTestValueCampaignID string
		obj.SetCampaignID(fernTestValueCampaignID)
		assert.Equal(t, fernTestValueCampaignID, obj.CampaignID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetFeedbackID", func(t *testing.T) {
		obj := &UpdateFeedbackCampaignsRequest{}
		var fernTestValueFeedbackID string
		obj.SetFeedbackID(fernTestValueFeedbackID)
		assert.Equal(t, fernTestValueFeedbackID, obj.FeedbackID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetBlockID", func(t *testing.T) {
		obj := &UpdateFeedbackCampaignsRequest{}
		var fernTestValueBlockID *int
		obj.SetBlockID(fernTestValueBlockID)
		assert.Equal(t, fernTestValueBlockID, obj.BlockID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetIsComplete", func(t *testing.T) {
		obj := &UpdateFeedbackCampaignsRequest{}
		var fernTestValueIsComplete *bool
		obj.SetIsComplete(fernTestValueIsComplete)
		assert.Equal(t, fernTestValueIsComplete, obj.IsComplete)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetMessage", func(t *testing.T) {
		obj := &UpdateFeedbackCampaignsRequest{}
		var fernTestValueMessage *string
		obj.SetMessage(fernTestValueMessage)
		assert.Equal(t, fernTestValueMessage, obj.Message)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestSettersMarkExplicitUpdateFeedbackCampaignsRequest(t *testing.T) {
	t.Run("SetCampaignID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateFeedbackCampaignsRequest{}
		var fernTestValueCampaignID string

		// Act
		obj.SetCampaignID(fernTestValueCampaignID)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetFeedbackID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateFeedbackCampaignsRequest{}
		var fernTestValueFeedbackID string

		// Act
		obj.SetFeedbackID(fernTestValueFeedbackID)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetBlockID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateFeedbackCampaignsRequest{}
		var fernTestValueBlockID *int

		// Act
		obj.SetBlockID(fernTestValueBlockID)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetIsComplete_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateFeedbackCampaignsRequest{}
		var fernTestValueIsComplete *bool

		// Act
		obj.SetIsComplete(fernTestValueIsComplete)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

	t.Run("SetMessage_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateFeedbackCampaignsRequest{}
		var fernTestValueMessage *string

		// Act
		obj.SetMessage(fernTestValueMessage)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestSettersUpsertContentCampaignsRequest(t *testing.T) {
	t.Run("SetCampaignID", func(t *testing.T) {
		obj := &UpsertContentCampaignsRequest{}
		var fernTestValueCampaignID string
		obj.SetCampaignID(fernTestValueCampaignID)
		assert.Equal(t, fernTestValueCampaignID, obj.CampaignID)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestSettersMarkExplicitUpsertContentCampaignsRequest(t *testing.T) {
	t.Run("SetCampaignID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpsertContentCampaignsRequest{}
		var fernTestValueCampaignID string

		// Act
		obj.SetCampaignID(fernTestValueCampaignID)

		// Assert - object with explicitly set field can be marshaled/unmarshaled
		bytes, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed for test setup")

		// This test ensures JSON marshaling and unmarshaling succeed when the field has a zero/nil value
		// Detect if marshaled JSON is an object or primitive to use correct unmarshal target
		if len(bytes) > 0 && bytes[0] == '{' {
			// JSON object - unmarshal into map
			var unmarshaled map[string]interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		} else {
			// JSON primitive (string, number, boolean, null) - unmarshal into interface{}
			var unmarshaled interface{}
			err = json.Unmarshal(bytes, &unmarshaled)
			require.NoError(t, err, "unmarshaling should succeed for test verification")
		}

		// Note: This does not explicitly assert the presence of a specific JSON field
		// It verifies that setting a field via setter allows successful JSON round-trip
	})

}

func TestJSONMarshalingCampaignContent(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignContent{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled CampaignContent
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj CampaignContent
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj CampaignContent
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingCampaignContentLinksItem(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignContentLinksItem{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled CampaignContentLinksItem
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj CampaignContentLinksItem
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj CampaignContentLinksItem
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingCampaignContentVariateContentsItem(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignContentVariateContentsItem{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled CampaignContentVariateContentsItem
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj CampaignContentVariateContentsItem
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj CampaignContentVariateContentsItem
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingCampaignFeedback(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignFeedback{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled CampaignFeedback
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj CampaignFeedback
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj CampaignFeedback
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingCampaignFeedbackLinksItem(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CampaignFeedbackLinksItem{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled CampaignFeedbackLinksItem
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj CampaignFeedbackLinksItem
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj CampaignFeedbackLinksItem
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingCreateActionScheduleCampaignsRequestBatchDelivery(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateActionScheduleCampaignsRequestBatchDelivery{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled CreateActionScheduleCampaignsRequestBatchDelivery
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj CreateActionScheduleCampaignsRequestBatchDelivery
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj CreateActionScheduleCampaignsRequestBatchDelivery
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingCreateCampaignsRequestRecipients(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRecipients{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled CreateCampaignsRequestRecipients
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj CreateCampaignsRequestRecipients
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj CreateCampaignsRequestRecipients
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingCreateCampaignsRequestRecipientsSegmentOpts(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRecipientsSegmentOpts{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled CreateCampaignsRequestRecipientsSegmentOpts
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj CreateCampaignsRequestRecipientsSegmentOpts
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj CreateCampaignsRequestRecipientsSegmentOpts
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingCreateCampaignsRequestRecipientsSegments(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRecipientsSegments{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled CreateCampaignsRequestRecipientsSegments
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj CreateCampaignsRequestRecipientsSegments
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj CreateCampaignsRequestRecipientsSegments
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingCreateCampaignsRequestRssOpts(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRssOpts{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled CreateCampaignsRequestRssOpts
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj CreateCampaignsRequestRssOpts
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj CreateCampaignsRequestRssOpts
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingCreateCampaignsRequestRssOptsSchedule(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRssOptsSchedule{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled CreateCampaignsRequestRssOptsSchedule
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj CreateCampaignsRequestRssOptsSchedule
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj CreateCampaignsRequestRssOptsSchedule
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingCreateCampaignsRequestRssOptsScheduleDailySend(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestRssOptsScheduleDailySend{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled CreateCampaignsRequestRssOptsScheduleDailySend
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj CreateCampaignsRequestRssOptsScheduleDailySend
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj CreateCampaignsRequestRssOptsScheduleDailySend
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingCreateCampaignsRequestSettings(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSettings{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled CreateCampaignsRequestSettings
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj CreateCampaignsRequestSettings
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj CreateCampaignsRequestSettings
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingCreateCampaignsRequestSocialCard(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestSocialCard{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled CreateCampaignsRequestSocialCard
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj CreateCampaignsRequestSocialCard
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj CreateCampaignsRequestSocialCard
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingCreateCampaignsRequestVariateSettings(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateCampaignsRequestVariateSettings{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled CreateCampaignsRequestVariateSettings
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj CreateCampaignsRequestVariateSettings
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj CreateCampaignsRequestVariateSettings
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingCreateFeedbackCampaignsResponse(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateFeedbackCampaignsResponse{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled CreateFeedbackCampaignsResponse
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj CreateFeedbackCampaignsResponse
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj CreateFeedbackCampaignsResponse
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingListCampaignsResponse(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListCampaignsResponse{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled ListCampaignsResponse
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj ListCampaignsResponse
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj ListCampaignsResponse
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingListCampaignsResponseLinksItem(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListCampaignsResponseLinksItem{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled ListCampaignsResponseLinksItem
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj ListCampaignsResponseLinksItem
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj ListCampaignsResponseLinksItem
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingListFeedbackCampaignsResponse(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponse{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled ListFeedbackCampaignsResponse
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj ListFeedbackCampaignsResponse
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj ListFeedbackCampaignsResponse
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingListFeedbackCampaignsResponseFeedbackItem(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseFeedbackItem{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled ListFeedbackCampaignsResponseFeedbackItem
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj ListFeedbackCampaignsResponseFeedbackItem
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj ListFeedbackCampaignsResponseFeedbackItem
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingListFeedbackCampaignsResponseFeedbackItemLinksItem(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseFeedbackItemLinksItem{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled ListFeedbackCampaignsResponseFeedbackItemLinksItem
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj ListFeedbackCampaignsResponseFeedbackItemLinksItem
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj ListFeedbackCampaignsResponseFeedbackItemLinksItem
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingListFeedbackCampaignsResponseLinksItem(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListFeedbackCampaignsResponseLinksItem{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled ListFeedbackCampaignsResponseLinksItem
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj ListFeedbackCampaignsResponseLinksItem
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj ListFeedbackCampaignsResponseLinksItem
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingListSendChecklistCampaignsResponse(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListSendChecklistCampaignsResponse{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled ListSendChecklistCampaignsResponse
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj ListSendChecklistCampaignsResponse
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj ListSendChecklistCampaignsResponse
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingListSendChecklistCampaignsResponseItemsItem(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListSendChecklistCampaignsResponseItemsItem{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled ListSendChecklistCampaignsResponseItemsItem
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj ListSendChecklistCampaignsResponseItemsItem
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj ListSendChecklistCampaignsResponseItemsItem
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingListSendChecklistCampaignsResponseLinksItem(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListSendChecklistCampaignsResponseLinksItem{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled ListSendChecklistCampaignsResponseLinksItem
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj ListSendChecklistCampaignsResponseLinksItem
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj ListSendChecklistCampaignsResponseLinksItem
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingUpdateCampaignsRequestRecipients(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRecipients{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled UpdateCampaignsRequestRecipients
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj UpdateCampaignsRequestRecipients
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj UpdateCampaignsRequestRecipients
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingUpdateCampaignsRequestRecipientsSegmentOpts(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRecipientsSegmentOpts{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled UpdateCampaignsRequestRecipientsSegmentOpts
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj UpdateCampaignsRequestRecipientsSegmentOpts
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj UpdateCampaignsRequestRecipientsSegmentOpts
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingUpdateCampaignsRequestRecipientsSegments(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRecipientsSegments{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled UpdateCampaignsRequestRecipientsSegments
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj UpdateCampaignsRequestRecipientsSegments
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj UpdateCampaignsRequestRecipientsSegments
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingUpdateCampaignsRequestRssOpts(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRssOpts{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled UpdateCampaignsRequestRssOpts
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj UpdateCampaignsRequestRssOpts
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj UpdateCampaignsRequestRssOpts
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingUpdateCampaignsRequestRssOptsSchedule(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRssOptsSchedule{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled UpdateCampaignsRequestRssOptsSchedule
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj UpdateCampaignsRequestRssOptsSchedule
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj UpdateCampaignsRequestRssOptsSchedule
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingUpdateCampaignsRequestRssOptsScheduleDailySend(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestRssOptsScheduleDailySend{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled UpdateCampaignsRequestRssOptsScheduleDailySend
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj UpdateCampaignsRequestRssOptsScheduleDailySend
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj UpdateCampaignsRequestRssOptsScheduleDailySend
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingUpdateCampaignsRequestSettings(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSettings{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled UpdateCampaignsRequestSettings
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj UpdateCampaignsRequestSettings
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj UpdateCampaignsRequestSettings
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingUpdateCampaignsRequestSocialCard(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestSocialCard{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled UpdateCampaignsRequestSocialCard
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj UpdateCampaignsRequestSocialCard
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj UpdateCampaignsRequestSocialCard
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingUpdateCampaignsRequestVariateSettings(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateCampaignsRequestVariateSettings{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled UpdateCampaignsRequestVariateSettings
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj UpdateCampaignsRequestVariateSettings
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj UpdateCampaignsRequestVariateSettings
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestStringCampaignContent(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &CampaignContent{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CampaignContent
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringCampaignContentLinksItem(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &CampaignContentLinksItem{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CampaignContentLinksItem
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringCampaignContentVariateContentsItem(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &CampaignContentVariateContentsItem{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CampaignContentVariateContentsItem
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringCampaignFeedback(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &CampaignFeedback{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CampaignFeedback
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringCampaignFeedbackLinksItem(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &CampaignFeedbackLinksItem{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CampaignFeedbackLinksItem
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringCreateActionScheduleCampaignsRequestBatchDelivery(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &CreateActionScheduleCampaignsRequestBatchDelivery{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateActionScheduleCampaignsRequestBatchDelivery
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringCreateCampaignsRequestRecipients(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &CreateCampaignsRequestRecipients{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestRecipients
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringCreateCampaignsRequestRecipientsSegmentOpts(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &CreateCampaignsRequestRecipientsSegmentOpts{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestRecipientsSegmentOpts
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringCreateCampaignsRequestRecipientsSegments(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &CreateCampaignsRequestRecipientsSegments{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestRecipientsSegments
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringCreateCampaignsRequestRssOpts(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &CreateCampaignsRequestRssOpts{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestRssOpts
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringCreateCampaignsRequestRssOptsSchedule(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &CreateCampaignsRequestRssOptsSchedule{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestRssOptsSchedule
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringCreateCampaignsRequestRssOptsScheduleDailySend(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &CreateCampaignsRequestRssOptsScheduleDailySend{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestRssOptsScheduleDailySend
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringCreateCampaignsRequestSettings(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &CreateCampaignsRequestSettings{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestSettings
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringCreateCampaignsRequestSocialCard(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &CreateCampaignsRequestSocialCard{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestSocialCard
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringCreateCampaignsRequestVariateSettings(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &CreateCampaignsRequestVariateSettings{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestVariateSettings
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringCreateFeedbackCampaignsResponse(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &CreateFeedbackCampaignsResponse{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateFeedbackCampaignsResponse
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringListCampaignsResponse(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &ListCampaignsResponse{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListCampaignsResponse
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringListCampaignsResponseLinksItem(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &ListCampaignsResponseLinksItem{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListCampaignsResponseLinksItem
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringListFeedbackCampaignsResponse(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &ListFeedbackCampaignsResponse{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListFeedbackCampaignsResponse
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringListFeedbackCampaignsResponseFeedbackItem(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &ListFeedbackCampaignsResponseFeedbackItem{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListFeedbackCampaignsResponseFeedbackItem
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringListFeedbackCampaignsResponseFeedbackItemLinksItem(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &ListFeedbackCampaignsResponseFeedbackItemLinksItem{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListFeedbackCampaignsResponseFeedbackItemLinksItem
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringListFeedbackCampaignsResponseLinksItem(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &ListFeedbackCampaignsResponseLinksItem{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListFeedbackCampaignsResponseLinksItem
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringListSendChecklistCampaignsResponse(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &ListSendChecklistCampaignsResponse{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListSendChecklistCampaignsResponse
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringListSendChecklistCampaignsResponseItemsItem(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &ListSendChecklistCampaignsResponseItemsItem{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListSendChecklistCampaignsResponseItemsItem
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringListSendChecklistCampaignsResponseLinksItem(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &ListSendChecklistCampaignsResponseLinksItem{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListSendChecklistCampaignsResponseLinksItem
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringUpdateCampaignsRequestRecipients(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &UpdateCampaignsRequestRecipients{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestRecipients
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringUpdateCampaignsRequestRecipientsSegmentOpts(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &UpdateCampaignsRequestRecipientsSegmentOpts{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestRecipientsSegmentOpts
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringUpdateCampaignsRequestRecipientsSegments(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &UpdateCampaignsRequestRecipientsSegments{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestRecipientsSegments
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringUpdateCampaignsRequestRssOpts(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &UpdateCampaignsRequestRssOpts{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestRssOpts
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringUpdateCampaignsRequestRssOptsSchedule(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &UpdateCampaignsRequestRssOptsSchedule{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestRssOptsSchedule
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringUpdateCampaignsRequestRssOptsScheduleDailySend(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &UpdateCampaignsRequestRssOptsScheduleDailySend{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestRssOptsScheduleDailySend
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringUpdateCampaignsRequestSettings(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &UpdateCampaignsRequestSettings{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestSettings
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringUpdateCampaignsRequestSocialCard(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &UpdateCampaignsRequestSocialCard{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestSocialCard
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringUpdateCampaignsRequestVariateSettings(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &UpdateCampaignsRequestVariateSettings{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestVariateSettings
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestEnumCampaignContentLinksItemMethod(t *testing.T) {
	t.Run("NewFromString_GET", func(t *testing.T) {
		t.Parallel()
		val, err := NewCampaignContentLinksItemMethodFromString("GET")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CampaignContentLinksItemMethod("GET"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_POST", func(t *testing.T) {
		t.Parallel()
		val, err := NewCampaignContentLinksItemMethodFromString("POST")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CampaignContentLinksItemMethod("POST"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_PUT", func(t *testing.T) {
		t.Parallel()
		val, err := NewCampaignContentLinksItemMethodFromString("PUT")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CampaignContentLinksItemMethod("PUT"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_PATCH", func(t *testing.T) {
		t.Parallel()
		val, err := NewCampaignContentLinksItemMethodFromString("PATCH")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CampaignContentLinksItemMethod("PATCH"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_DELETE", func(t *testing.T) {
		t.Parallel()
		val, err := NewCampaignContentLinksItemMethodFromString("DELETE")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CampaignContentLinksItemMethod("DELETE"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_OPTIONS", func(t *testing.T) {
		t.Parallel()
		val, err := NewCampaignContentLinksItemMethodFromString("OPTIONS")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CampaignContentLinksItemMethod("OPTIONS"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_HEAD", func(t *testing.T) {
		t.Parallel()
		val, err := NewCampaignContentLinksItemMethodFromString("HEAD")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CampaignContentLinksItemMethod("HEAD"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewCampaignContentLinksItemMethodFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewCampaignContentLinksItemMethodFromString("GET")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestEnumCampaignFeedbackLinksItemMethod(t *testing.T) {
	t.Run("NewFromString_GET", func(t *testing.T) {
		t.Parallel()
		val, err := NewCampaignFeedbackLinksItemMethodFromString("GET")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CampaignFeedbackLinksItemMethod("GET"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_POST", func(t *testing.T) {
		t.Parallel()
		val, err := NewCampaignFeedbackLinksItemMethodFromString("POST")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CampaignFeedbackLinksItemMethod("POST"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_PUT", func(t *testing.T) {
		t.Parallel()
		val, err := NewCampaignFeedbackLinksItemMethodFromString("PUT")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CampaignFeedbackLinksItemMethod("PUT"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_PATCH", func(t *testing.T) {
		t.Parallel()
		val, err := NewCampaignFeedbackLinksItemMethodFromString("PATCH")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CampaignFeedbackLinksItemMethod("PATCH"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_DELETE", func(t *testing.T) {
		t.Parallel()
		val, err := NewCampaignFeedbackLinksItemMethodFromString("DELETE")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CampaignFeedbackLinksItemMethod("DELETE"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_OPTIONS", func(t *testing.T) {
		t.Parallel()
		val, err := NewCampaignFeedbackLinksItemMethodFromString("OPTIONS")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CampaignFeedbackLinksItemMethod("OPTIONS"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_HEAD", func(t *testing.T) {
		t.Parallel()
		val, err := NewCampaignFeedbackLinksItemMethodFromString("HEAD")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CampaignFeedbackLinksItemMethod("HEAD"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewCampaignFeedbackLinksItemMethodFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewCampaignFeedbackLinksItemMethodFromString("GET")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestEnumCampaignFeedbackSource(t *testing.T) {
	t.Run("NewFromString_api", func(t *testing.T) {
		t.Parallel()
		val, err := NewCampaignFeedbackSourceFromString("api")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CampaignFeedbackSource("api"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_email", func(t *testing.T) {
		t.Parallel()
		val, err := NewCampaignFeedbackSourceFromString("email")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CampaignFeedbackSource("email"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_sms", func(t *testing.T) {
		t.Parallel()
		val, err := NewCampaignFeedbackSourceFromString("sms")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CampaignFeedbackSource("sms"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_web", func(t *testing.T) {
		t.Parallel()
		val, err := NewCampaignFeedbackSourceFromString("web")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CampaignFeedbackSource("web"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_ios", func(t *testing.T) {
		t.Parallel()
		val, err := NewCampaignFeedbackSourceFromString("ios")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CampaignFeedbackSource("ios"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_android", func(t *testing.T) {
		t.Parallel()
		val, err := NewCampaignFeedbackSourceFromString("android")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CampaignFeedbackSource("android"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewCampaignFeedbackSourceFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewCampaignFeedbackSourceFromString("api")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestEnumCreateActionCreateResendCampaignsRequestShortcutType(t *testing.T) {
	t.Run("NewFromString_to_non_openers", func(t *testing.T) {
		t.Parallel()
		val, err := NewCreateActionCreateResendCampaignsRequestShortcutTypeFromString("to_non_openers")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CreateActionCreateResendCampaignsRequestShortcutType("to_non_openers"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_to_new_subscribers", func(t *testing.T) {
		t.Parallel()
		val, err := NewCreateActionCreateResendCampaignsRequestShortcutTypeFromString("to_new_subscribers")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CreateActionCreateResendCampaignsRequestShortcutType("to_new_subscribers"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_to_non_clickers", func(t *testing.T) {
		t.Parallel()
		val, err := NewCreateActionCreateResendCampaignsRequestShortcutTypeFromString("to_non_clickers")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CreateActionCreateResendCampaignsRequestShortcutType("to_non_clickers"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_to_non_purchasers", func(t *testing.T) {
		t.Parallel()
		val, err := NewCreateActionCreateResendCampaignsRequestShortcutTypeFromString("to_non_purchasers")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CreateActionCreateResendCampaignsRequestShortcutType("to_non_purchasers"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewCreateActionCreateResendCampaignsRequestShortcutTypeFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewCreateActionCreateResendCampaignsRequestShortcutTypeFromString("to_non_openers")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestEnumCreateActionTestCampaignsRequestSendType(t *testing.T) {
	t.Run("NewFromString_html", func(t *testing.T) {
		t.Parallel()
		val, err := NewCreateActionTestCampaignsRequestSendTypeFromString("html")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CreateActionTestCampaignsRequestSendType("html"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_plaintext", func(t *testing.T) {
		t.Parallel()
		val, err := NewCreateActionTestCampaignsRequestSendTypeFromString("plaintext")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CreateActionTestCampaignsRequestSendType("plaintext"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewCreateActionTestCampaignsRequestSendTypeFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewCreateActionTestCampaignsRequestSendTypeFromString("html")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestEnumCreateCampaignsRequestContentType(t *testing.T) {
	t.Run("NewFromString_template", func(t *testing.T) {
		t.Parallel()
		val, err := NewCreateCampaignsRequestContentTypeFromString("template")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CreateCampaignsRequestContentType("template"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_multichannel", func(t *testing.T) {
		t.Parallel()
		val, err := NewCreateCampaignsRequestContentTypeFromString("multichannel")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CreateCampaignsRequestContentType("multichannel"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewCreateCampaignsRequestContentTypeFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewCreateCampaignsRequestContentTypeFromString("template")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestEnumCreateCampaignsRequestRecipientsSegmentOptsMatch(t *testing.T) {
	t.Run("NewFromString_any", func(t *testing.T) {
		t.Parallel()
		val, err := NewCreateCampaignsRequestRecipientsSegmentOptsMatchFromString("any")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CreateCampaignsRequestRecipientsSegmentOptsMatch("any"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_all", func(t *testing.T) {
		t.Parallel()
		val, err := NewCreateCampaignsRequestRecipientsSegmentOptsMatchFromString("all")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CreateCampaignsRequestRecipientsSegmentOptsMatch("all"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewCreateCampaignsRequestRecipientsSegmentOptsMatchFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewCreateCampaignsRequestRecipientsSegmentOptsMatchFromString("any")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestEnumCreateCampaignsRequestRssOptsFrequency(t *testing.T) {
	t.Run("NewFromString_daily", func(t *testing.T) {
		t.Parallel()
		val, err := NewCreateCampaignsRequestRssOptsFrequencyFromString("daily")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CreateCampaignsRequestRssOptsFrequency("daily"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_weekly", func(t *testing.T) {
		t.Parallel()
		val, err := NewCreateCampaignsRequestRssOptsFrequencyFromString("weekly")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CreateCampaignsRequestRssOptsFrequency("weekly"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_monthly", func(t *testing.T) {
		t.Parallel()
		val, err := NewCreateCampaignsRequestRssOptsFrequencyFromString("monthly")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CreateCampaignsRequestRssOptsFrequency("monthly"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewCreateCampaignsRequestRssOptsFrequencyFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewCreateCampaignsRequestRssOptsFrequencyFromString("daily")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestEnumCreateCampaignsRequestRssOptsScheduleWeeklySendDay(t *testing.T) {
	t.Run("NewFromString_sunday", func(t *testing.T) {
		t.Parallel()
		val, err := NewCreateCampaignsRequestRssOptsScheduleWeeklySendDayFromString("sunday")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CreateCampaignsRequestRssOptsScheduleWeeklySendDay("sunday"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_monday", func(t *testing.T) {
		t.Parallel()
		val, err := NewCreateCampaignsRequestRssOptsScheduleWeeklySendDayFromString("monday")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CreateCampaignsRequestRssOptsScheduleWeeklySendDay("monday"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_tuesday", func(t *testing.T) {
		t.Parallel()
		val, err := NewCreateCampaignsRequestRssOptsScheduleWeeklySendDayFromString("tuesday")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CreateCampaignsRequestRssOptsScheduleWeeklySendDay("tuesday"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_wednesday", func(t *testing.T) {
		t.Parallel()
		val, err := NewCreateCampaignsRequestRssOptsScheduleWeeklySendDayFromString("wednesday")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CreateCampaignsRequestRssOptsScheduleWeeklySendDay("wednesday"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_thursday", func(t *testing.T) {
		t.Parallel()
		val, err := NewCreateCampaignsRequestRssOptsScheduleWeeklySendDayFromString("thursday")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CreateCampaignsRequestRssOptsScheduleWeeklySendDay("thursday"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_friday", func(t *testing.T) {
		t.Parallel()
		val, err := NewCreateCampaignsRequestRssOptsScheduleWeeklySendDayFromString("friday")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CreateCampaignsRequestRssOptsScheduleWeeklySendDay("friday"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_saturday", func(t *testing.T) {
		t.Parallel()
		val, err := NewCreateCampaignsRequestRssOptsScheduleWeeklySendDayFromString("saturday")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CreateCampaignsRequestRssOptsScheduleWeeklySendDay("saturday"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewCreateCampaignsRequestRssOptsScheduleWeeklySendDayFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewCreateCampaignsRequestRssOptsScheduleWeeklySendDayFromString("sunday")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestEnumCreateCampaignsRequestType(t *testing.T) {
	t.Run("NewFromString_regular", func(t *testing.T) {
		t.Parallel()
		val, err := NewCreateCampaignsRequestTypeFromString("regular")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CreateCampaignsRequestType("regular"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_plaintext", func(t *testing.T) {
		t.Parallel()
		val, err := NewCreateCampaignsRequestTypeFromString("plaintext")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CreateCampaignsRequestType("plaintext"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_absplit", func(t *testing.T) {
		t.Parallel()
		val, err := NewCreateCampaignsRequestTypeFromString("absplit")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CreateCampaignsRequestType("absplit"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_rss", func(t *testing.T) {
		t.Parallel()
		val, err := NewCreateCampaignsRequestTypeFromString("rss")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CreateCampaignsRequestType("rss"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_variate", func(t *testing.T) {
		t.Parallel()
		val, err := NewCreateCampaignsRequestTypeFromString("variate")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CreateCampaignsRequestType("variate"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewCreateCampaignsRequestTypeFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewCreateCampaignsRequestTypeFromString("regular")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestEnumCreateCampaignsRequestVariateSettingsWinnerCriteria(t *testing.T) {
	t.Run("NewFromString_opens", func(t *testing.T) {
		t.Parallel()
		val, err := NewCreateCampaignsRequestVariateSettingsWinnerCriteriaFromString("opens")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CreateCampaignsRequestVariateSettingsWinnerCriteria("opens"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_clicks", func(t *testing.T) {
		t.Parallel()
		val, err := NewCreateCampaignsRequestVariateSettingsWinnerCriteriaFromString("clicks")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CreateCampaignsRequestVariateSettingsWinnerCriteria("clicks"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_manual", func(t *testing.T) {
		t.Parallel()
		val, err := NewCreateCampaignsRequestVariateSettingsWinnerCriteriaFromString("manual")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CreateCampaignsRequestVariateSettingsWinnerCriteria("manual"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_total_revenue", func(t *testing.T) {
		t.Parallel()
		val, err := NewCreateCampaignsRequestVariateSettingsWinnerCriteriaFromString("total_revenue")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CreateCampaignsRequestVariateSettingsWinnerCriteria("total_revenue"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewCreateCampaignsRequestVariateSettingsWinnerCriteriaFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewCreateCampaignsRequestVariateSettingsWinnerCriteriaFromString("opens")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestEnumListCampaignsRequestSortDir(t *testing.T) {
	t.Run("NewFromString_ASC", func(t *testing.T) {
		t.Parallel()
		val, err := NewListCampaignsRequestSortDirFromString("ASC")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListCampaignsRequestSortDir("ASC"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_DESC", func(t *testing.T) {
		t.Parallel()
		val, err := NewListCampaignsRequestSortDirFromString("DESC")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListCampaignsRequestSortDir("DESC"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewListCampaignsRequestSortDirFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewListCampaignsRequestSortDirFromString("ASC")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestEnumListCampaignsRequestSortField(t *testing.T) {
	t.Run("NewFromString_create_time", func(t *testing.T) {
		t.Parallel()
		val, err := NewListCampaignsRequestSortFieldFromString("create_time")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListCampaignsRequestSortField("create_time"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_send_time", func(t *testing.T) {
		t.Parallel()
		val, err := NewListCampaignsRequestSortFieldFromString("send_time")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListCampaignsRequestSortField("send_time"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewListCampaignsRequestSortFieldFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewListCampaignsRequestSortFieldFromString("create_time")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestEnumListCampaignsRequestStatus(t *testing.T) {
	t.Run("NewFromString_save", func(t *testing.T) {
		t.Parallel()
		val, err := NewListCampaignsRequestStatusFromString("save")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListCampaignsRequestStatus("save"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_paused", func(t *testing.T) {
		t.Parallel()
		val, err := NewListCampaignsRequestStatusFromString("paused")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListCampaignsRequestStatus("paused"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_schedule", func(t *testing.T) {
		t.Parallel()
		val, err := NewListCampaignsRequestStatusFromString("schedule")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListCampaignsRequestStatus("schedule"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_sending", func(t *testing.T) {
		t.Parallel()
		val, err := NewListCampaignsRequestStatusFromString("sending")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListCampaignsRequestStatus("sending"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_sent", func(t *testing.T) {
		t.Parallel()
		val, err := NewListCampaignsRequestStatusFromString("sent")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListCampaignsRequestStatus("sent"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewListCampaignsRequestStatusFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewListCampaignsRequestStatusFromString("save")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestEnumListCampaignsRequestType(t *testing.T) {
	t.Run("NewFromString_regular", func(t *testing.T) {
		t.Parallel()
		val, err := NewListCampaignsRequestTypeFromString("regular")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListCampaignsRequestType("regular"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_plaintext", func(t *testing.T) {
		t.Parallel()
		val, err := NewListCampaignsRequestTypeFromString("plaintext")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListCampaignsRequestType("plaintext"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_absplit", func(t *testing.T) {
		t.Parallel()
		val, err := NewListCampaignsRequestTypeFromString("absplit")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListCampaignsRequestType("absplit"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_rss", func(t *testing.T) {
		t.Parallel()
		val, err := NewListCampaignsRequestTypeFromString("rss")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListCampaignsRequestType("rss"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_variate", func(t *testing.T) {
		t.Parallel()
		val, err := NewListCampaignsRequestTypeFromString("variate")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListCampaignsRequestType("variate"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewListCampaignsRequestTypeFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewListCampaignsRequestTypeFromString("regular")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestEnumListCampaignsResponseLinksItemMethod(t *testing.T) {
	t.Run("NewFromString_GET", func(t *testing.T) {
		t.Parallel()
		val, err := NewListCampaignsResponseLinksItemMethodFromString("GET")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListCampaignsResponseLinksItemMethod("GET"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_POST", func(t *testing.T) {
		t.Parallel()
		val, err := NewListCampaignsResponseLinksItemMethodFromString("POST")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListCampaignsResponseLinksItemMethod("POST"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_PUT", func(t *testing.T) {
		t.Parallel()
		val, err := NewListCampaignsResponseLinksItemMethodFromString("PUT")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListCampaignsResponseLinksItemMethod("PUT"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_PATCH", func(t *testing.T) {
		t.Parallel()
		val, err := NewListCampaignsResponseLinksItemMethodFromString("PATCH")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListCampaignsResponseLinksItemMethod("PATCH"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_DELETE", func(t *testing.T) {
		t.Parallel()
		val, err := NewListCampaignsResponseLinksItemMethodFromString("DELETE")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListCampaignsResponseLinksItemMethod("DELETE"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_OPTIONS", func(t *testing.T) {
		t.Parallel()
		val, err := NewListCampaignsResponseLinksItemMethodFromString("OPTIONS")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListCampaignsResponseLinksItemMethod("OPTIONS"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_HEAD", func(t *testing.T) {
		t.Parallel()
		val, err := NewListCampaignsResponseLinksItemMethodFromString("HEAD")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListCampaignsResponseLinksItemMethod("HEAD"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewListCampaignsResponseLinksItemMethodFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewListCampaignsResponseLinksItemMethodFromString("GET")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestEnumListFeedbackCampaignsResponseFeedbackItemLinksItemMethod(t *testing.T) {
	t.Run("NewFromString_GET", func(t *testing.T) {
		t.Parallel()
		val, err := NewListFeedbackCampaignsResponseFeedbackItemLinksItemMethodFromString("GET")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListFeedbackCampaignsResponseFeedbackItemLinksItemMethod("GET"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_POST", func(t *testing.T) {
		t.Parallel()
		val, err := NewListFeedbackCampaignsResponseFeedbackItemLinksItemMethodFromString("POST")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListFeedbackCampaignsResponseFeedbackItemLinksItemMethod("POST"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_PUT", func(t *testing.T) {
		t.Parallel()
		val, err := NewListFeedbackCampaignsResponseFeedbackItemLinksItemMethodFromString("PUT")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListFeedbackCampaignsResponseFeedbackItemLinksItemMethod("PUT"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_PATCH", func(t *testing.T) {
		t.Parallel()
		val, err := NewListFeedbackCampaignsResponseFeedbackItemLinksItemMethodFromString("PATCH")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListFeedbackCampaignsResponseFeedbackItemLinksItemMethod("PATCH"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_DELETE", func(t *testing.T) {
		t.Parallel()
		val, err := NewListFeedbackCampaignsResponseFeedbackItemLinksItemMethodFromString("DELETE")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListFeedbackCampaignsResponseFeedbackItemLinksItemMethod("DELETE"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_OPTIONS", func(t *testing.T) {
		t.Parallel()
		val, err := NewListFeedbackCampaignsResponseFeedbackItemLinksItemMethodFromString("OPTIONS")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListFeedbackCampaignsResponseFeedbackItemLinksItemMethod("OPTIONS"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_HEAD", func(t *testing.T) {
		t.Parallel()
		val, err := NewListFeedbackCampaignsResponseFeedbackItemLinksItemMethodFromString("HEAD")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListFeedbackCampaignsResponseFeedbackItemLinksItemMethod("HEAD"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewListFeedbackCampaignsResponseFeedbackItemLinksItemMethodFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewListFeedbackCampaignsResponseFeedbackItemLinksItemMethodFromString("GET")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestEnumListFeedbackCampaignsResponseFeedbackItemSource(t *testing.T) {
	t.Run("NewFromString_api", func(t *testing.T) {
		t.Parallel()
		val, err := NewListFeedbackCampaignsResponseFeedbackItemSourceFromString("api")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListFeedbackCampaignsResponseFeedbackItemSource("api"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_email", func(t *testing.T) {
		t.Parallel()
		val, err := NewListFeedbackCampaignsResponseFeedbackItemSourceFromString("email")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListFeedbackCampaignsResponseFeedbackItemSource("email"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_sms", func(t *testing.T) {
		t.Parallel()
		val, err := NewListFeedbackCampaignsResponseFeedbackItemSourceFromString("sms")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListFeedbackCampaignsResponseFeedbackItemSource("sms"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_web", func(t *testing.T) {
		t.Parallel()
		val, err := NewListFeedbackCampaignsResponseFeedbackItemSourceFromString("web")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListFeedbackCampaignsResponseFeedbackItemSource("web"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_ios", func(t *testing.T) {
		t.Parallel()
		val, err := NewListFeedbackCampaignsResponseFeedbackItemSourceFromString("ios")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListFeedbackCampaignsResponseFeedbackItemSource("ios"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_android", func(t *testing.T) {
		t.Parallel()
		val, err := NewListFeedbackCampaignsResponseFeedbackItemSourceFromString("android")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListFeedbackCampaignsResponseFeedbackItemSource("android"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewListFeedbackCampaignsResponseFeedbackItemSourceFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewListFeedbackCampaignsResponseFeedbackItemSourceFromString("api")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestEnumListFeedbackCampaignsResponseLinksItemMethod(t *testing.T) {
	t.Run("NewFromString_GET", func(t *testing.T) {
		t.Parallel()
		val, err := NewListFeedbackCampaignsResponseLinksItemMethodFromString("GET")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListFeedbackCampaignsResponseLinksItemMethod("GET"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_POST", func(t *testing.T) {
		t.Parallel()
		val, err := NewListFeedbackCampaignsResponseLinksItemMethodFromString("POST")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListFeedbackCampaignsResponseLinksItemMethod("POST"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_PUT", func(t *testing.T) {
		t.Parallel()
		val, err := NewListFeedbackCampaignsResponseLinksItemMethodFromString("PUT")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListFeedbackCampaignsResponseLinksItemMethod("PUT"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_PATCH", func(t *testing.T) {
		t.Parallel()
		val, err := NewListFeedbackCampaignsResponseLinksItemMethodFromString("PATCH")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListFeedbackCampaignsResponseLinksItemMethod("PATCH"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_DELETE", func(t *testing.T) {
		t.Parallel()
		val, err := NewListFeedbackCampaignsResponseLinksItemMethodFromString("DELETE")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListFeedbackCampaignsResponseLinksItemMethod("DELETE"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_OPTIONS", func(t *testing.T) {
		t.Parallel()
		val, err := NewListFeedbackCampaignsResponseLinksItemMethodFromString("OPTIONS")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListFeedbackCampaignsResponseLinksItemMethod("OPTIONS"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_HEAD", func(t *testing.T) {
		t.Parallel()
		val, err := NewListFeedbackCampaignsResponseLinksItemMethodFromString("HEAD")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListFeedbackCampaignsResponseLinksItemMethod("HEAD"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewListFeedbackCampaignsResponseLinksItemMethodFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewListFeedbackCampaignsResponseLinksItemMethodFromString("GET")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestEnumListSendChecklistCampaignsResponseItemsItemType(t *testing.T) {
	t.Run("NewFromString_success", func(t *testing.T) {
		t.Parallel()
		val, err := NewListSendChecklistCampaignsResponseItemsItemTypeFromString("success")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListSendChecklistCampaignsResponseItemsItemType("success"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_warning", func(t *testing.T) {
		t.Parallel()
		val, err := NewListSendChecklistCampaignsResponseItemsItemTypeFromString("warning")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListSendChecklistCampaignsResponseItemsItemType("warning"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_error", func(t *testing.T) {
		t.Parallel()
		val, err := NewListSendChecklistCampaignsResponseItemsItemTypeFromString("error")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListSendChecklistCampaignsResponseItemsItemType("error"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewListSendChecklistCampaignsResponseItemsItemTypeFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewListSendChecklistCampaignsResponseItemsItemTypeFromString("success")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestEnumListSendChecklistCampaignsResponseLinksItemMethod(t *testing.T) {
	t.Run("NewFromString_GET", func(t *testing.T) {
		t.Parallel()
		val, err := NewListSendChecklistCampaignsResponseLinksItemMethodFromString("GET")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListSendChecklistCampaignsResponseLinksItemMethod("GET"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_POST", func(t *testing.T) {
		t.Parallel()
		val, err := NewListSendChecklistCampaignsResponseLinksItemMethodFromString("POST")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListSendChecklistCampaignsResponseLinksItemMethod("POST"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_PUT", func(t *testing.T) {
		t.Parallel()
		val, err := NewListSendChecklistCampaignsResponseLinksItemMethodFromString("PUT")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListSendChecklistCampaignsResponseLinksItemMethod("PUT"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_PATCH", func(t *testing.T) {
		t.Parallel()
		val, err := NewListSendChecklistCampaignsResponseLinksItemMethodFromString("PATCH")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListSendChecklistCampaignsResponseLinksItemMethod("PATCH"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_DELETE", func(t *testing.T) {
		t.Parallel()
		val, err := NewListSendChecklistCampaignsResponseLinksItemMethodFromString("DELETE")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListSendChecklistCampaignsResponseLinksItemMethod("DELETE"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_OPTIONS", func(t *testing.T) {
		t.Parallel()
		val, err := NewListSendChecklistCampaignsResponseLinksItemMethodFromString("OPTIONS")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListSendChecklistCampaignsResponseLinksItemMethod("OPTIONS"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_HEAD", func(t *testing.T) {
		t.Parallel()
		val, err := NewListSendChecklistCampaignsResponseLinksItemMethodFromString("HEAD")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListSendChecklistCampaignsResponseLinksItemMethod("HEAD"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewListSendChecklistCampaignsResponseLinksItemMethodFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewListSendChecklistCampaignsResponseLinksItemMethodFromString("GET")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestEnumUpdateCampaignsRequestRecipientsSegmentOptsMatch(t *testing.T) {
	t.Run("NewFromString_any", func(t *testing.T) {
		t.Parallel()
		val, err := NewUpdateCampaignsRequestRecipientsSegmentOptsMatchFromString("any")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, UpdateCampaignsRequestRecipientsSegmentOptsMatch("any"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_all", func(t *testing.T) {
		t.Parallel()
		val, err := NewUpdateCampaignsRequestRecipientsSegmentOptsMatchFromString("all")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, UpdateCampaignsRequestRecipientsSegmentOptsMatch("all"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewUpdateCampaignsRequestRecipientsSegmentOptsMatchFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewUpdateCampaignsRequestRecipientsSegmentOptsMatchFromString("any")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestEnumUpdateCampaignsRequestRssOptsFrequency(t *testing.T) {
	t.Run("NewFromString_daily", func(t *testing.T) {
		t.Parallel()
		val, err := NewUpdateCampaignsRequestRssOptsFrequencyFromString("daily")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, UpdateCampaignsRequestRssOptsFrequency("daily"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_weekly", func(t *testing.T) {
		t.Parallel()
		val, err := NewUpdateCampaignsRequestRssOptsFrequencyFromString("weekly")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, UpdateCampaignsRequestRssOptsFrequency("weekly"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_monthly", func(t *testing.T) {
		t.Parallel()
		val, err := NewUpdateCampaignsRequestRssOptsFrequencyFromString("monthly")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, UpdateCampaignsRequestRssOptsFrequency("monthly"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewUpdateCampaignsRequestRssOptsFrequencyFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewUpdateCampaignsRequestRssOptsFrequencyFromString("daily")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestEnumUpdateCampaignsRequestRssOptsScheduleWeeklySendDay(t *testing.T) {
	t.Run("NewFromString_sunday", func(t *testing.T) {
		t.Parallel()
		val, err := NewUpdateCampaignsRequestRssOptsScheduleWeeklySendDayFromString("sunday")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, UpdateCampaignsRequestRssOptsScheduleWeeklySendDay("sunday"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_monday", func(t *testing.T) {
		t.Parallel()
		val, err := NewUpdateCampaignsRequestRssOptsScheduleWeeklySendDayFromString("monday")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, UpdateCampaignsRequestRssOptsScheduleWeeklySendDay("monday"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_tuesday", func(t *testing.T) {
		t.Parallel()
		val, err := NewUpdateCampaignsRequestRssOptsScheduleWeeklySendDayFromString("tuesday")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, UpdateCampaignsRequestRssOptsScheduleWeeklySendDay("tuesday"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_wednesday", func(t *testing.T) {
		t.Parallel()
		val, err := NewUpdateCampaignsRequestRssOptsScheduleWeeklySendDayFromString("wednesday")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, UpdateCampaignsRequestRssOptsScheduleWeeklySendDay("wednesday"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_thursday", func(t *testing.T) {
		t.Parallel()
		val, err := NewUpdateCampaignsRequestRssOptsScheduleWeeklySendDayFromString("thursday")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, UpdateCampaignsRequestRssOptsScheduleWeeklySendDay("thursday"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_friday", func(t *testing.T) {
		t.Parallel()
		val, err := NewUpdateCampaignsRequestRssOptsScheduleWeeklySendDayFromString("friday")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, UpdateCampaignsRequestRssOptsScheduleWeeklySendDay("friday"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_saturday", func(t *testing.T) {
		t.Parallel()
		val, err := NewUpdateCampaignsRequestRssOptsScheduleWeeklySendDayFromString("saturday")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, UpdateCampaignsRequestRssOptsScheduleWeeklySendDay("saturday"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewUpdateCampaignsRequestRssOptsScheduleWeeklySendDayFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewUpdateCampaignsRequestRssOptsScheduleWeeklySendDayFromString("sunday")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestEnumUpdateCampaignsRequestVariateSettingsWinnerCriteria(t *testing.T) {
	t.Run("NewFromString_opens", func(t *testing.T) {
		t.Parallel()
		val, err := NewUpdateCampaignsRequestVariateSettingsWinnerCriteriaFromString("opens")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, UpdateCampaignsRequestVariateSettingsWinnerCriteria("opens"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_clicks", func(t *testing.T) {
		t.Parallel()
		val, err := NewUpdateCampaignsRequestVariateSettingsWinnerCriteriaFromString("clicks")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, UpdateCampaignsRequestVariateSettingsWinnerCriteria("clicks"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_manual", func(t *testing.T) {
		t.Parallel()
		val, err := NewUpdateCampaignsRequestVariateSettingsWinnerCriteriaFromString("manual")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, UpdateCampaignsRequestVariateSettingsWinnerCriteria("manual"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_total_revenue", func(t *testing.T) {
		t.Parallel()
		val, err := NewUpdateCampaignsRequestVariateSettingsWinnerCriteriaFromString("total_revenue")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, UpdateCampaignsRequestVariateSettingsWinnerCriteria("total_revenue"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewUpdateCampaignsRequestVariateSettingsWinnerCriteriaFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewUpdateCampaignsRequestVariateSettingsWinnerCriteriaFromString("opens")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestExtraPropertiesCampaignContent(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &CampaignContent{}
		// Should not panic when calling GetExtraProperties()
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("GetExtraProperties() panicked: %v", r)
			}
		}()
		extraProps := obj.GetExtraProperties()
		// Result can be nil or an empty/non-empty map
		_ = extraProps
	})

	t.Run("GetExtraProperties_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CampaignContent
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesCampaignContentLinksItem(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &CampaignContentLinksItem{}
		// Should not panic when calling GetExtraProperties()
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("GetExtraProperties() panicked: %v", r)
			}
		}()
		extraProps := obj.GetExtraProperties()
		// Result can be nil or an empty/non-empty map
		_ = extraProps
	})

	t.Run("GetExtraProperties_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CampaignContentLinksItem
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesCampaignContentVariateContentsItem(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &CampaignContentVariateContentsItem{}
		// Should not panic when calling GetExtraProperties()
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("GetExtraProperties() panicked: %v", r)
			}
		}()
		extraProps := obj.GetExtraProperties()
		// Result can be nil or an empty/non-empty map
		_ = extraProps
	})

	t.Run("GetExtraProperties_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CampaignContentVariateContentsItem
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesCampaignFeedback(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &CampaignFeedback{}
		// Should not panic when calling GetExtraProperties()
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("GetExtraProperties() panicked: %v", r)
			}
		}()
		extraProps := obj.GetExtraProperties()
		// Result can be nil or an empty/non-empty map
		_ = extraProps
	})

	t.Run("GetExtraProperties_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CampaignFeedback
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesCampaignFeedbackLinksItem(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &CampaignFeedbackLinksItem{}
		// Should not panic when calling GetExtraProperties()
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("GetExtraProperties() panicked: %v", r)
			}
		}()
		extraProps := obj.GetExtraProperties()
		// Result can be nil or an empty/non-empty map
		_ = extraProps
	})

	t.Run("GetExtraProperties_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CampaignFeedbackLinksItem
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesCreateActionScheduleCampaignsRequestBatchDelivery(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &CreateActionScheduleCampaignsRequestBatchDelivery{}
		// Should not panic when calling GetExtraProperties()
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("GetExtraProperties() panicked: %v", r)
			}
		}()
		extraProps := obj.GetExtraProperties()
		// Result can be nil or an empty/non-empty map
		_ = extraProps
	})

	t.Run("GetExtraProperties_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateActionScheduleCampaignsRequestBatchDelivery
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesCreateCampaignsRequestRecipients(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &CreateCampaignsRequestRecipients{}
		// Should not panic when calling GetExtraProperties()
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("GetExtraProperties() panicked: %v", r)
			}
		}()
		extraProps := obj.GetExtraProperties()
		// Result can be nil or an empty/non-empty map
		_ = extraProps
	})

	t.Run("GetExtraProperties_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestRecipients
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesCreateCampaignsRequestRecipientsSegmentOpts(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &CreateCampaignsRequestRecipientsSegmentOpts{}
		// Should not panic when calling GetExtraProperties()
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("GetExtraProperties() panicked: %v", r)
			}
		}()
		extraProps := obj.GetExtraProperties()
		// Result can be nil or an empty/non-empty map
		_ = extraProps
	})

	t.Run("GetExtraProperties_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestRecipientsSegmentOpts
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesCreateCampaignsRequestRecipientsSegments(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &CreateCampaignsRequestRecipientsSegments{}
		// Should not panic when calling GetExtraProperties()
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("GetExtraProperties() panicked: %v", r)
			}
		}()
		extraProps := obj.GetExtraProperties()
		// Result can be nil or an empty/non-empty map
		_ = extraProps
	})

	t.Run("GetExtraProperties_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestRecipientsSegments
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesCreateCampaignsRequestRssOpts(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &CreateCampaignsRequestRssOpts{}
		// Should not panic when calling GetExtraProperties()
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("GetExtraProperties() panicked: %v", r)
			}
		}()
		extraProps := obj.GetExtraProperties()
		// Result can be nil or an empty/non-empty map
		_ = extraProps
	})

	t.Run("GetExtraProperties_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestRssOpts
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesCreateCampaignsRequestRssOptsSchedule(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &CreateCampaignsRequestRssOptsSchedule{}
		// Should not panic when calling GetExtraProperties()
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("GetExtraProperties() panicked: %v", r)
			}
		}()
		extraProps := obj.GetExtraProperties()
		// Result can be nil or an empty/non-empty map
		_ = extraProps
	})

	t.Run("GetExtraProperties_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestRssOptsSchedule
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesCreateCampaignsRequestRssOptsScheduleDailySend(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &CreateCampaignsRequestRssOptsScheduleDailySend{}
		// Should not panic when calling GetExtraProperties()
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("GetExtraProperties() panicked: %v", r)
			}
		}()
		extraProps := obj.GetExtraProperties()
		// Result can be nil or an empty/non-empty map
		_ = extraProps
	})

	t.Run("GetExtraProperties_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestRssOptsScheduleDailySend
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesCreateCampaignsRequestSettings(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &CreateCampaignsRequestSettings{}
		// Should not panic when calling GetExtraProperties()
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("GetExtraProperties() panicked: %v", r)
			}
		}()
		extraProps := obj.GetExtraProperties()
		// Result can be nil or an empty/non-empty map
		_ = extraProps
	})

	t.Run("GetExtraProperties_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestSettings
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesCreateCampaignsRequestSocialCard(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &CreateCampaignsRequestSocialCard{}
		// Should not panic when calling GetExtraProperties()
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("GetExtraProperties() panicked: %v", r)
			}
		}()
		extraProps := obj.GetExtraProperties()
		// Result can be nil or an empty/non-empty map
		_ = extraProps
	})

	t.Run("GetExtraProperties_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestSocialCard
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesCreateCampaignsRequestVariateSettings(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &CreateCampaignsRequestVariateSettings{}
		// Should not panic when calling GetExtraProperties()
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("GetExtraProperties() panicked: %v", r)
			}
		}()
		extraProps := obj.GetExtraProperties()
		// Result can be nil or an empty/non-empty map
		_ = extraProps
	})

	t.Run("GetExtraProperties_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateCampaignsRequestVariateSettings
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesCreateFeedbackCampaignsResponse(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &CreateFeedbackCampaignsResponse{}
		// Should not panic when calling GetExtraProperties()
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("GetExtraProperties() panicked: %v", r)
			}
		}()
		extraProps := obj.GetExtraProperties()
		// Result can be nil or an empty/non-empty map
		_ = extraProps
	})

	t.Run("GetExtraProperties_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateFeedbackCampaignsResponse
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesListCampaignsResponse(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &ListCampaignsResponse{}
		// Should not panic when calling GetExtraProperties()
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("GetExtraProperties() panicked: %v", r)
			}
		}()
		extraProps := obj.GetExtraProperties()
		// Result can be nil or an empty/non-empty map
		_ = extraProps
	})

	t.Run("GetExtraProperties_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListCampaignsResponse
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesListCampaignsResponseLinksItem(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &ListCampaignsResponseLinksItem{}
		// Should not panic when calling GetExtraProperties()
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("GetExtraProperties() panicked: %v", r)
			}
		}()
		extraProps := obj.GetExtraProperties()
		// Result can be nil or an empty/non-empty map
		_ = extraProps
	})

	t.Run("GetExtraProperties_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListCampaignsResponseLinksItem
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesListFeedbackCampaignsResponse(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &ListFeedbackCampaignsResponse{}
		// Should not panic when calling GetExtraProperties()
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("GetExtraProperties() panicked: %v", r)
			}
		}()
		extraProps := obj.GetExtraProperties()
		// Result can be nil or an empty/non-empty map
		_ = extraProps
	})

	t.Run("GetExtraProperties_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListFeedbackCampaignsResponse
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesListFeedbackCampaignsResponseFeedbackItem(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &ListFeedbackCampaignsResponseFeedbackItem{}
		// Should not panic when calling GetExtraProperties()
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("GetExtraProperties() panicked: %v", r)
			}
		}()
		extraProps := obj.GetExtraProperties()
		// Result can be nil or an empty/non-empty map
		_ = extraProps
	})

	t.Run("GetExtraProperties_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListFeedbackCampaignsResponseFeedbackItem
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesListFeedbackCampaignsResponseFeedbackItemLinksItem(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &ListFeedbackCampaignsResponseFeedbackItemLinksItem{}
		// Should not panic when calling GetExtraProperties()
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("GetExtraProperties() panicked: %v", r)
			}
		}()
		extraProps := obj.GetExtraProperties()
		// Result can be nil or an empty/non-empty map
		_ = extraProps
	})

	t.Run("GetExtraProperties_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListFeedbackCampaignsResponseFeedbackItemLinksItem
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesListFeedbackCampaignsResponseLinksItem(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &ListFeedbackCampaignsResponseLinksItem{}
		// Should not panic when calling GetExtraProperties()
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("GetExtraProperties() panicked: %v", r)
			}
		}()
		extraProps := obj.GetExtraProperties()
		// Result can be nil or an empty/non-empty map
		_ = extraProps
	})

	t.Run("GetExtraProperties_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListFeedbackCampaignsResponseLinksItem
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesListSendChecklistCampaignsResponse(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &ListSendChecklistCampaignsResponse{}
		// Should not panic when calling GetExtraProperties()
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("GetExtraProperties() panicked: %v", r)
			}
		}()
		extraProps := obj.GetExtraProperties()
		// Result can be nil or an empty/non-empty map
		_ = extraProps
	})

	t.Run("GetExtraProperties_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListSendChecklistCampaignsResponse
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesListSendChecklistCampaignsResponseItemsItem(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &ListSendChecklistCampaignsResponseItemsItem{}
		// Should not panic when calling GetExtraProperties()
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("GetExtraProperties() panicked: %v", r)
			}
		}()
		extraProps := obj.GetExtraProperties()
		// Result can be nil or an empty/non-empty map
		_ = extraProps
	})

	t.Run("GetExtraProperties_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListSendChecklistCampaignsResponseItemsItem
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesListSendChecklistCampaignsResponseLinksItem(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &ListSendChecklistCampaignsResponseLinksItem{}
		// Should not panic when calling GetExtraProperties()
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("GetExtraProperties() panicked: %v", r)
			}
		}()
		extraProps := obj.GetExtraProperties()
		// Result can be nil or an empty/non-empty map
		_ = extraProps
	})

	t.Run("GetExtraProperties_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListSendChecklistCampaignsResponseLinksItem
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesUpdateCampaignsRequestRecipients(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &UpdateCampaignsRequestRecipients{}
		// Should not panic when calling GetExtraProperties()
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("GetExtraProperties() panicked: %v", r)
			}
		}()
		extraProps := obj.GetExtraProperties()
		// Result can be nil or an empty/non-empty map
		_ = extraProps
	})

	t.Run("GetExtraProperties_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestRecipients
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesUpdateCampaignsRequestRecipientsSegmentOpts(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &UpdateCampaignsRequestRecipientsSegmentOpts{}
		// Should not panic when calling GetExtraProperties()
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("GetExtraProperties() panicked: %v", r)
			}
		}()
		extraProps := obj.GetExtraProperties()
		// Result can be nil or an empty/non-empty map
		_ = extraProps
	})

	t.Run("GetExtraProperties_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestRecipientsSegmentOpts
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesUpdateCampaignsRequestRecipientsSegments(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &UpdateCampaignsRequestRecipientsSegments{}
		// Should not panic when calling GetExtraProperties()
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("GetExtraProperties() panicked: %v", r)
			}
		}()
		extraProps := obj.GetExtraProperties()
		// Result can be nil or an empty/non-empty map
		_ = extraProps
	})

	t.Run("GetExtraProperties_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestRecipientsSegments
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesUpdateCampaignsRequestRssOpts(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &UpdateCampaignsRequestRssOpts{}
		// Should not panic when calling GetExtraProperties()
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("GetExtraProperties() panicked: %v", r)
			}
		}()
		extraProps := obj.GetExtraProperties()
		// Result can be nil or an empty/non-empty map
		_ = extraProps
	})

	t.Run("GetExtraProperties_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestRssOpts
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesUpdateCampaignsRequestRssOptsSchedule(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &UpdateCampaignsRequestRssOptsSchedule{}
		// Should not panic when calling GetExtraProperties()
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("GetExtraProperties() panicked: %v", r)
			}
		}()
		extraProps := obj.GetExtraProperties()
		// Result can be nil or an empty/non-empty map
		_ = extraProps
	})

	t.Run("GetExtraProperties_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestRssOptsSchedule
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesUpdateCampaignsRequestRssOptsScheduleDailySend(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &UpdateCampaignsRequestRssOptsScheduleDailySend{}
		// Should not panic when calling GetExtraProperties()
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("GetExtraProperties() panicked: %v", r)
			}
		}()
		extraProps := obj.GetExtraProperties()
		// Result can be nil or an empty/non-empty map
		_ = extraProps
	})

	t.Run("GetExtraProperties_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestRssOptsScheduleDailySend
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesUpdateCampaignsRequestSettings(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &UpdateCampaignsRequestSettings{}
		// Should not panic when calling GetExtraProperties()
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("GetExtraProperties() panicked: %v", r)
			}
		}()
		extraProps := obj.GetExtraProperties()
		// Result can be nil or an empty/non-empty map
		_ = extraProps
	})

	t.Run("GetExtraProperties_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestSettings
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesUpdateCampaignsRequestSocialCard(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &UpdateCampaignsRequestSocialCard{}
		// Should not panic when calling GetExtraProperties()
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("GetExtraProperties() panicked: %v", r)
			}
		}()
		extraProps := obj.GetExtraProperties()
		// Result can be nil or an empty/non-empty map
		_ = extraProps
	})

	t.Run("GetExtraProperties_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestSocialCard
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesUpdateCampaignsRequestVariateSettings(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &UpdateCampaignsRequestVariateSettings{}
		// Should not panic when calling GetExtraProperties()
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("GetExtraProperties() panicked: %v", r)
			}
		}()
		extraProps := obj.GetExtraProperties()
		// Result can be nil or an empty/non-empty map
		_ = extraProps
	})

	t.Run("GetExtraProperties_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateCampaignsRequestVariateSettings
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}
