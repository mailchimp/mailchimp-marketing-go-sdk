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

func TestSettersCreateAutomationsRequest(t *testing.T) {
	t.Run("SetRecipients", func(t *testing.T) {
		obj := &CreateAutomationsRequest{}
		var fernTestValueRecipients *CreateAutomationsRequestRecipients
		obj.SetRecipients(fernTestValueRecipients)
		assert.Equal(t, fernTestValueRecipients, obj.Recipients)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSettings", func(t *testing.T) {
		obj := &CreateAutomationsRequest{}
		var fernTestValueSettings *CreateAutomationsRequestSettings
		obj.SetSettings(fernTestValueSettings)
		assert.Equal(t, fernTestValueSettings, obj.Settings)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetTriggerSettings", func(t *testing.T) {
		obj := &CreateAutomationsRequest{}
		var fernTestValueTriggerSettings *CreateAutomationsRequestTriggerSettings
		obj.SetTriggerSettings(fernTestValueTriggerSettings)
		assert.Equal(t, fernTestValueTriggerSettings, obj.TriggerSettings)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestSettersMarkExplicitCreateAutomationsRequest(t *testing.T) {
	t.Run("SetRecipients_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateAutomationsRequest{}
		var fernTestValueRecipients *CreateAutomationsRequestRecipients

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

	t.Run("SetSettings_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateAutomationsRequest{}
		var fernTestValueSettings *CreateAutomationsRequestSettings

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

	t.Run("SetTriggerSettings_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateAutomationsRequest{}
		var fernTestValueTriggerSettings *CreateAutomationsRequestTriggerSettings

		// Act
		obj.SetTriggerSettings(fernTestValueTriggerSettings)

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

func TestSettersCreateActionArchiveAutomationsRequest(t *testing.T) {
	t.Run("SetWorkflowID", func(t *testing.T) {
		obj := &CreateActionArchiveAutomationsRequest{}
		var fernTestValueWorkflowID string
		obj.SetWorkflowID(fernTestValueWorkflowID)
		assert.Equal(t, fernTestValueWorkflowID, obj.WorkflowID)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestSettersMarkExplicitCreateActionArchiveAutomationsRequest(t *testing.T) {
	t.Run("SetWorkflowID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateActionArchiveAutomationsRequest{}
		var fernTestValueWorkflowID string

		// Act
		obj.SetWorkflowID(fernTestValueWorkflowID)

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

func TestSettersCreateActionPauseAllEmailAutomationsRequest(t *testing.T) {
	t.Run("SetWorkflowID", func(t *testing.T) {
		obj := &CreateActionPauseAllEmailAutomationsRequest{}
		var fernTestValueWorkflowID string
		obj.SetWorkflowID(fernTestValueWorkflowID)
		assert.Equal(t, fernTestValueWorkflowID, obj.WorkflowID)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestSettersMarkExplicitCreateActionPauseAllEmailAutomationsRequest(t *testing.T) {
	t.Run("SetWorkflowID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateActionPauseAllEmailAutomationsRequest{}
		var fernTestValueWorkflowID string

		// Act
		obj.SetWorkflowID(fernTestValueWorkflowID)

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

func TestSettersCreateActionStartAllEmailAutomationsRequest(t *testing.T) {
	t.Run("SetWorkflowID", func(t *testing.T) {
		obj := &CreateActionStartAllEmailAutomationsRequest{}
		var fernTestValueWorkflowID string
		obj.SetWorkflowID(fernTestValueWorkflowID)
		assert.Equal(t, fernTestValueWorkflowID, obj.WorkflowID)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestSettersMarkExplicitCreateActionStartAllEmailAutomationsRequest(t *testing.T) {
	t.Run("SetWorkflowID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateActionStartAllEmailAutomationsRequest{}
		var fernTestValueWorkflowID string

		// Act
		obj.SetWorkflowID(fernTestValueWorkflowID)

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

func TestSettersCreateEmailActionPauseAutomationsRequest(t *testing.T) {
	t.Run("SetWorkflowID", func(t *testing.T) {
		obj := &CreateEmailActionPauseAutomationsRequest{}
		var fernTestValueWorkflowID string
		obj.SetWorkflowID(fernTestValueWorkflowID)
		assert.Equal(t, fernTestValueWorkflowID, obj.WorkflowID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetWorkflowEmailID", func(t *testing.T) {
		obj := &CreateEmailActionPauseAutomationsRequest{}
		var fernTestValueWorkflowEmailID string
		obj.SetWorkflowEmailID(fernTestValueWorkflowEmailID)
		assert.Equal(t, fernTestValueWorkflowEmailID, obj.WorkflowEmailID)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestSettersMarkExplicitCreateEmailActionPauseAutomationsRequest(t *testing.T) {
	t.Run("SetWorkflowID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateEmailActionPauseAutomationsRequest{}
		var fernTestValueWorkflowID string

		// Act
		obj.SetWorkflowID(fernTestValueWorkflowID)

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

	t.Run("SetWorkflowEmailID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateEmailActionPauseAutomationsRequest{}
		var fernTestValueWorkflowEmailID string

		// Act
		obj.SetWorkflowEmailID(fernTestValueWorkflowEmailID)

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

func TestSettersCreateEmailActionStartAutomationsRequest(t *testing.T) {
	t.Run("SetWorkflowID", func(t *testing.T) {
		obj := &CreateEmailActionStartAutomationsRequest{}
		var fernTestValueWorkflowID string
		obj.SetWorkflowID(fernTestValueWorkflowID)
		assert.Equal(t, fernTestValueWorkflowID, obj.WorkflowID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetWorkflowEmailID", func(t *testing.T) {
		obj := &CreateEmailActionStartAutomationsRequest{}
		var fernTestValueWorkflowEmailID string
		obj.SetWorkflowEmailID(fernTestValueWorkflowEmailID)
		assert.Equal(t, fernTestValueWorkflowEmailID, obj.WorkflowEmailID)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestSettersMarkExplicitCreateEmailActionStartAutomationsRequest(t *testing.T) {
	t.Run("SetWorkflowID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateEmailActionStartAutomationsRequest{}
		var fernTestValueWorkflowID string

		// Act
		obj.SetWorkflowID(fernTestValueWorkflowID)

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

	t.Run("SetWorkflowEmailID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateEmailActionStartAutomationsRequest{}
		var fernTestValueWorkflowEmailID string

		// Act
		obj.SetWorkflowEmailID(fernTestValueWorkflowEmailID)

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

func TestSettersCreateEmailQueueAutomationsRequest(t *testing.T) {
	t.Run("SetWorkflowID", func(t *testing.T) {
		obj := &CreateEmailQueueAutomationsRequest{}
		var fernTestValueWorkflowID string
		obj.SetWorkflowID(fernTestValueWorkflowID)
		assert.Equal(t, fernTestValueWorkflowID, obj.WorkflowID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetWorkflowEmailID", func(t *testing.T) {
		obj := &CreateEmailQueueAutomationsRequest{}
		var fernTestValueWorkflowEmailID string
		obj.SetWorkflowEmailID(fernTestValueWorkflowEmailID)
		assert.Equal(t, fernTestValueWorkflowEmailID, obj.WorkflowEmailID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetEmailAddress", func(t *testing.T) {
		obj := &CreateEmailQueueAutomationsRequest{}
		var fernTestValueEmailAddress string
		obj.SetEmailAddress(fernTestValueEmailAddress)
		assert.Equal(t, fernTestValueEmailAddress, obj.EmailAddress)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestSettersMarkExplicitCreateEmailQueueAutomationsRequest(t *testing.T) {
	t.Run("SetWorkflowID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateEmailQueueAutomationsRequest{}
		var fernTestValueWorkflowID string

		// Act
		obj.SetWorkflowID(fernTestValueWorkflowID)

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

	t.Run("SetWorkflowEmailID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateEmailQueueAutomationsRequest{}
		var fernTestValueWorkflowEmailID string

		// Act
		obj.SetWorkflowEmailID(fernTestValueWorkflowEmailID)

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

	t.Run("SetEmailAddress_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateEmailQueueAutomationsRequest{}
		var fernTestValueEmailAddress string

		// Act
		obj.SetEmailAddress(fernTestValueEmailAddress)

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

func TestSettersCreateRemovedSubscriberAutomationsRequest(t *testing.T) {
	t.Run("SetWorkflowID", func(t *testing.T) {
		obj := &CreateRemovedSubscriberAutomationsRequest{}
		var fernTestValueWorkflowID string
		obj.SetWorkflowID(fernTestValueWorkflowID)
		assert.Equal(t, fernTestValueWorkflowID, obj.WorkflowID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetEmailAddress", func(t *testing.T) {
		obj := &CreateRemovedSubscriberAutomationsRequest{}
		var fernTestValueEmailAddress string
		obj.SetEmailAddress(fernTestValueEmailAddress)
		assert.Equal(t, fernTestValueEmailAddress, obj.EmailAddress)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestSettersMarkExplicitCreateRemovedSubscriberAutomationsRequest(t *testing.T) {
	t.Run("SetWorkflowID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateRemovedSubscriberAutomationsRequest{}
		var fernTestValueWorkflowID string

		// Act
		obj.SetWorkflowID(fernTestValueWorkflowID)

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

	t.Run("SetEmailAddress_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateRemovedSubscriberAutomationsRequest{}
		var fernTestValueEmailAddress string

		// Act
		obj.SetEmailAddress(fernTestValueEmailAddress)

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

func TestSettersDeleteEmailAutomationsRequest(t *testing.T) {
	t.Run("SetWorkflowID", func(t *testing.T) {
		obj := &DeleteEmailAutomationsRequest{}
		var fernTestValueWorkflowID string
		obj.SetWorkflowID(fernTestValueWorkflowID)
		assert.Equal(t, fernTestValueWorkflowID, obj.WorkflowID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetWorkflowEmailID", func(t *testing.T) {
		obj := &DeleteEmailAutomationsRequest{}
		var fernTestValueWorkflowEmailID string
		obj.SetWorkflowEmailID(fernTestValueWorkflowEmailID)
		assert.Equal(t, fernTestValueWorkflowEmailID, obj.WorkflowEmailID)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestSettersMarkExplicitDeleteEmailAutomationsRequest(t *testing.T) {
	t.Run("SetWorkflowID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &DeleteEmailAutomationsRequest{}
		var fernTestValueWorkflowID string

		// Act
		obj.SetWorkflowID(fernTestValueWorkflowID)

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

	t.Run("SetWorkflowEmailID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &DeleteEmailAutomationsRequest{}
		var fernTestValueWorkflowEmailID string

		// Act
		obj.SetWorkflowEmailID(fernTestValueWorkflowEmailID)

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

func TestSettersGetAutomationsRequest(t *testing.T) {
	t.Run("SetWorkflowID", func(t *testing.T) {
		obj := &GetAutomationsRequest{}
		var fernTestValueWorkflowID string
		obj.SetWorkflowID(fernTestValueWorkflowID)
		assert.Equal(t, fernTestValueWorkflowID, obj.WorkflowID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetFields", func(t *testing.T) {
		obj := &GetAutomationsRequest{}
		var fernTestValueFields []*string
		obj.SetFields(fernTestValueFields)
		assert.Equal(t, fernTestValueFields, obj.Fields)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetExcludeFields", func(t *testing.T) {
		obj := &GetAutomationsRequest{}
		var fernTestValueExcludeFields []*string
		obj.SetExcludeFields(fernTestValueExcludeFields)
		assert.Equal(t, fernTestValueExcludeFields, obj.ExcludeFields)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestSettersMarkExplicitGetAutomationsRequest(t *testing.T) {
	t.Run("SetWorkflowID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &GetAutomationsRequest{}
		var fernTestValueWorkflowID string

		// Act
		obj.SetWorkflowID(fernTestValueWorkflowID)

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
		obj := &GetAutomationsRequest{}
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
		obj := &GetAutomationsRequest{}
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

func TestSettersGetEmailAutomationsRequest(t *testing.T) {
	t.Run("SetWorkflowID", func(t *testing.T) {
		obj := &GetEmailAutomationsRequest{}
		var fernTestValueWorkflowID string
		obj.SetWorkflowID(fernTestValueWorkflowID)
		assert.Equal(t, fernTestValueWorkflowID, obj.WorkflowID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetWorkflowEmailID", func(t *testing.T) {
		obj := &GetEmailAutomationsRequest{}
		var fernTestValueWorkflowEmailID string
		obj.SetWorkflowEmailID(fernTestValueWorkflowEmailID)
		assert.Equal(t, fernTestValueWorkflowEmailID, obj.WorkflowEmailID)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestSettersMarkExplicitGetEmailAutomationsRequest(t *testing.T) {
	t.Run("SetWorkflowID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &GetEmailAutomationsRequest{}
		var fernTestValueWorkflowID string

		// Act
		obj.SetWorkflowID(fernTestValueWorkflowID)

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

	t.Run("SetWorkflowEmailID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &GetEmailAutomationsRequest{}
		var fernTestValueWorkflowEmailID string

		// Act
		obj.SetWorkflowEmailID(fernTestValueWorkflowEmailID)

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

func TestSettersGetEmailQueueAutomationsRequest(t *testing.T) {
	t.Run("SetWorkflowID", func(t *testing.T) {
		obj := &GetEmailQueueAutomationsRequest{}
		var fernTestValueWorkflowID string
		obj.SetWorkflowID(fernTestValueWorkflowID)
		assert.Equal(t, fernTestValueWorkflowID, obj.WorkflowID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetWorkflowEmailID", func(t *testing.T) {
		obj := &GetEmailQueueAutomationsRequest{}
		var fernTestValueWorkflowEmailID string
		obj.SetWorkflowEmailID(fernTestValueWorkflowEmailID)
		assert.Equal(t, fernTestValueWorkflowEmailID, obj.WorkflowEmailID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSubscriberHash", func(t *testing.T) {
		obj := &GetEmailQueueAutomationsRequest{}
		var fernTestValueSubscriberHash string
		obj.SetSubscriberHash(fernTestValueSubscriberHash)
		assert.Equal(t, fernTestValueSubscriberHash, obj.SubscriberHash)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestSettersMarkExplicitGetEmailQueueAutomationsRequest(t *testing.T) {
	t.Run("SetWorkflowID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &GetEmailQueueAutomationsRequest{}
		var fernTestValueWorkflowID string

		// Act
		obj.SetWorkflowID(fernTestValueWorkflowID)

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

	t.Run("SetWorkflowEmailID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &GetEmailQueueAutomationsRequest{}
		var fernTestValueWorkflowEmailID string

		// Act
		obj.SetWorkflowEmailID(fernTestValueWorkflowEmailID)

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

	t.Run("SetSubscriberHash_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &GetEmailQueueAutomationsRequest{}
		var fernTestValueSubscriberHash string

		// Act
		obj.SetSubscriberHash(fernTestValueSubscriberHash)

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

func TestSettersGetRemovedSubscriberAutomationsRequest(t *testing.T) {
	t.Run("SetWorkflowID", func(t *testing.T) {
		obj := &GetRemovedSubscriberAutomationsRequest{}
		var fernTestValueWorkflowID string
		obj.SetWorkflowID(fernTestValueWorkflowID)
		assert.Equal(t, fernTestValueWorkflowID, obj.WorkflowID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSubscriberHash", func(t *testing.T) {
		obj := &GetRemovedSubscriberAutomationsRequest{}
		var fernTestValueSubscriberHash string
		obj.SetSubscriberHash(fernTestValueSubscriberHash)
		assert.Equal(t, fernTestValueSubscriberHash, obj.SubscriberHash)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestSettersMarkExplicitGetRemovedSubscriberAutomationsRequest(t *testing.T) {
	t.Run("SetWorkflowID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &GetRemovedSubscriberAutomationsRequest{}
		var fernTestValueWorkflowID string

		// Act
		obj.SetWorkflowID(fernTestValueWorkflowID)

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

	t.Run("SetSubscriberHash_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &GetRemovedSubscriberAutomationsRequest{}
		var fernTestValueSubscriberHash string

		// Act
		obj.SetSubscriberHash(fernTestValueSubscriberHash)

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

func TestSettersListAutomationsRequest(t *testing.T) {
	t.Run("SetCount", func(t *testing.T) {
		obj := &ListAutomationsRequest{}
		var fernTestValueCount *int
		obj.SetCount(fernTestValueCount)
		assert.Equal(t, fernTestValueCount, obj.Count)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetOffset", func(t *testing.T) {
		obj := &ListAutomationsRequest{}
		var fernTestValueOffset *int
		obj.SetOffset(fernTestValueOffset)
		assert.Equal(t, fernTestValueOffset, obj.Offset)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetFields", func(t *testing.T) {
		obj := &ListAutomationsRequest{}
		var fernTestValueFields []*string
		obj.SetFields(fernTestValueFields)
		assert.Equal(t, fernTestValueFields, obj.Fields)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetExcludeFields", func(t *testing.T) {
		obj := &ListAutomationsRequest{}
		var fernTestValueExcludeFields []*string
		obj.SetExcludeFields(fernTestValueExcludeFields)
		assert.Equal(t, fernTestValueExcludeFields, obj.ExcludeFields)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetBeforeCreateTime", func(t *testing.T) {
		obj := &ListAutomationsRequest{}
		var fernTestValueBeforeCreateTime *time.Time
		obj.SetBeforeCreateTime(fernTestValueBeforeCreateTime)
		assert.Equal(t, fernTestValueBeforeCreateTime, obj.BeforeCreateTime)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSinceCreateTime", func(t *testing.T) {
		obj := &ListAutomationsRequest{}
		var fernTestValueSinceCreateTime *time.Time
		obj.SetSinceCreateTime(fernTestValueSinceCreateTime)
		assert.Equal(t, fernTestValueSinceCreateTime, obj.SinceCreateTime)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetBeforeStartTime", func(t *testing.T) {
		obj := &ListAutomationsRequest{}
		var fernTestValueBeforeStartTime *time.Time
		obj.SetBeforeStartTime(fernTestValueBeforeStartTime)
		assert.Equal(t, fernTestValueBeforeStartTime, obj.BeforeStartTime)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSinceStartTime", func(t *testing.T) {
		obj := &ListAutomationsRequest{}
		var fernTestValueSinceStartTime *time.Time
		obj.SetSinceStartTime(fernTestValueSinceStartTime)
		assert.Equal(t, fernTestValueSinceStartTime, obj.SinceStartTime)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetStatus", func(t *testing.T) {
		obj := &ListAutomationsRequest{}
		var fernTestValueStatus *ListAutomationsRequestStatus
		obj.SetStatus(fernTestValueStatus)
		assert.Equal(t, fernTestValueStatus, obj.Status)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestSettersMarkExplicitListAutomationsRequest(t *testing.T) {
	t.Run("SetCount_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListAutomationsRequest{}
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
		obj := &ListAutomationsRequest{}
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

	t.Run("SetFields_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListAutomationsRequest{}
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
		obj := &ListAutomationsRequest{}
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

	t.Run("SetBeforeCreateTime_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListAutomationsRequest{}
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
		obj := &ListAutomationsRequest{}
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

	t.Run("SetBeforeStartTime_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListAutomationsRequest{}
		var fernTestValueBeforeStartTime *time.Time

		// Act
		obj.SetBeforeStartTime(fernTestValueBeforeStartTime)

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

	t.Run("SetSinceStartTime_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListAutomationsRequest{}
		var fernTestValueSinceStartTime *time.Time

		// Act
		obj.SetSinceStartTime(fernTestValueSinceStartTime)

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
		obj := &ListAutomationsRequest{}
		var fernTestValueStatus *ListAutomationsRequestStatus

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

}

func TestSettersListEmailQueueAutomationsRequest(t *testing.T) {
	t.Run("SetWorkflowID", func(t *testing.T) {
		obj := &ListEmailQueueAutomationsRequest{}
		var fernTestValueWorkflowID string
		obj.SetWorkflowID(fernTestValueWorkflowID)
		assert.Equal(t, fernTestValueWorkflowID, obj.WorkflowID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetWorkflowEmailID", func(t *testing.T) {
		obj := &ListEmailQueueAutomationsRequest{}
		var fernTestValueWorkflowEmailID string
		obj.SetWorkflowEmailID(fernTestValueWorkflowEmailID)
		assert.Equal(t, fernTestValueWorkflowEmailID, obj.WorkflowEmailID)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestSettersMarkExplicitListEmailQueueAutomationsRequest(t *testing.T) {
	t.Run("SetWorkflowID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsRequest{}
		var fernTestValueWorkflowID string

		// Act
		obj.SetWorkflowID(fernTestValueWorkflowID)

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

	t.Run("SetWorkflowEmailID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsRequest{}
		var fernTestValueWorkflowEmailID string

		// Act
		obj.SetWorkflowEmailID(fernTestValueWorkflowEmailID)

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

func TestSettersListEmailsAutomationsRequest(t *testing.T) {
	t.Run("SetWorkflowID", func(t *testing.T) {
		obj := &ListEmailsAutomationsRequest{}
		var fernTestValueWorkflowID string
		obj.SetWorkflowID(fernTestValueWorkflowID)
		assert.Equal(t, fernTestValueWorkflowID, obj.WorkflowID)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestSettersMarkExplicitListEmailsAutomationsRequest(t *testing.T) {
	t.Run("SetWorkflowID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailsAutomationsRequest{}
		var fernTestValueWorkflowID string

		// Act
		obj.SetWorkflowID(fernTestValueWorkflowID)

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

func TestSettersListRemovedSubscribersAutomationsRequest(t *testing.T) {
	t.Run("SetWorkflowID", func(t *testing.T) {
		obj := &ListRemovedSubscribersAutomationsRequest{}
		var fernTestValueWorkflowID string
		obj.SetWorkflowID(fernTestValueWorkflowID)
		assert.Equal(t, fernTestValueWorkflowID, obj.WorkflowID)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestSettersMarkExplicitListRemovedSubscribersAutomationsRequest(t *testing.T) {
	t.Run("SetWorkflowID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListRemovedSubscribersAutomationsRequest{}
		var fernTestValueWorkflowID string

		// Act
		obj.SetWorkflowID(fernTestValueWorkflowID)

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

func TestSettersAutomationWorkflow(t *testing.T) {
	t.Run("SetLinks", func(t *testing.T) {
		obj := &AutomationWorkflow{}
		var fernTestValueLinks []*AutomationWorkflowLinksItem
		obj.SetLinks(fernTestValueLinks)
		assert.Equal(t, fernTestValueLinks, obj.Links)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetCreateTime", func(t *testing.T) {
		obj := &AutomationWorkflow{}
		var fernTestValueCreateTime *time.Time
		obj.SetCreateTime(fernTestValueCreateTime)
		assert.Equal(t, fernTestValueCreateTime, obj.CreateTime)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetEmailsSent", func(t *testing.T) {
		obj := &AutomationWorkflow{}
		var fernTestValueEmailsSent *int
		obj.SetEmailsSent(fernTestValueEmailsSent)
		assert.Equal(t, fernTestValueEmailsSent, obj.EmailsSent)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetID", func(t *testing.T) {
		obj := &AutomationWorkflow{}
		var fernTestValueID *string
		obj.SetID(fernTestValueID)
		assert.Equal(t, fernTestValueID, obj.ID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetRecipients", func(t *testing.T) {
		obj := &AutomationWorkflow{}
		var fernTestValueRecipients *AutomationWorkflowRecipients
		obj.SetRecipients(fernTestValueRecipients)
		assert.Equal(t, fernTestValueRecipients, obj.Recipients)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetReportSummary", func(t *testing.T) {
		obj := &AutomationWorkflow{}
		var fernTestValueReportSummary *AutomationWorkflowReportSummary
		obj.SetReportSummary(fernTestValueReportSummary)
		assert.Equal(t, fernTestValueReportSummary, obj.ReportSummary)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSettings", func(t *testing.T) {
		obj := &AutomationWorkflow{}
		var fernTestValueSettings *AutomationWorkflowSettings
		obj.SetSettings(fernTestValueSettings)
		assert.Equal(t, fernTestValueSettings, obj.Settings)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetStartTime", func(t *testing.T) {
		obj := &AutomationWorkflow{}
		var fernTestValueStartTime *time.Time
		obj.SetStartTime(fernTestValueStartTime)
		assert.Equal(t, fernTestValueStartTime, obj.StartTime)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetStatus", func(t *testing.T) {
		obj := &AutomationWorkflow{}
		var fernTestValueStatus *AutomationWorkflowStatus
		obj.SetStatus(fernTestValueStatus)
		assert.Equal(t, fernTestValueStatus, obj.Status)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetTracking", func(t *testing.T) {
		obj := &AutomationWorkflow{}
		var fernTestValueTracking *AutomationWorkflowTracking
		obj.SetTracking(fernTestValueTracking)
		assert.Equal(t, fernTestValueTracking, obj.Tracking)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetTriggerSettings", func(t *testing.T) {
		obj := &AutomationWorkflow{}
		var fernTestValueTriggerSettings *AutomationWorkflowTriggerSettings
		obj.SetTriggerSettings(fernTestValueTriggerSettings)
		assert.Equal(t, fernTestValueTriggerSettings, obj.TriggerSettings)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersAutomationWorkflow(t *testing.T) {
	t.Run("GetLinks", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflow{}
		var expected []*AutomationWorkflowLinksItem
		obj.Links = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetLinks(), "getter should return the property value")
	})

	t.Run("GetLinks_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflow{}
		obj.Links = nil

		// Act & Assert
		assert.Nil(t, obj.GetLinks(), "getter should return nil when property is nil")
	})

	t.Run("GetLinks_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflow
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetLinks() // Should return zero value
	})

	t.Run("GetCreateTime", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflow{}
		var expected *time.Time
		obj.CreateTime = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetCreateTime(), "getter should return the property value")
	})

	t.Run("GetCreateTime_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflow{}
		obj.CreateTime = nil

		// Act & Assert
		assert.Nil(t, obj.GetCreateTime(), "getter should return nil when property is nil")
	})

	t.Run("GetCreateTime_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflow
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetCreateTime() // Should return zero value
	})

	t.Run("GetEmailsSent", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflow{}
		var expected *int
		obj.EmailsSent = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetEmailsSent(), "getter should return the property value")
	})

	t.Run("GetEmailsSent_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflow{}
		obj.EmailsSent = nil

		// Act & Assert
		assert.Nil(t, obj.GetEmailsSent(), "getter should return nil when property is nil")
	})

	t.Run("GetEmailsSent_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflow
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetEmailsSent() // Should return zero value
	})

	t.Run("GetID", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflow{}
		var expected *string
		obj.ID = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetID(), "getter should return the property value")
	})

	t.Run("GetID_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflow{}
		obj.ID = nil

		// Act & Assert
		assert.Nil(t, obj.GetID(), "getter should return nil when property is nil")
	})

	t.Run("GetID_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflow
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetID() // Should return zero value
	})

	t.Run("GetRecipients", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflow{}
		var expected *AutomationWorkflowRecipients
		obj.Recipients = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetRecipients(), "getter should return the property value")
	})

	t.Run("GetRecipients_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflow{}
		obj.Recipients = nil

		// Act & Assert
		assert.Nil(t, obj.GetRecipients(), "getter should return nil when property is nil")
	})

	t.Run("GetRecipients_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflow
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetRecipients() // Should return zero value
	})

	t.Run("GetReportSummary", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflow{}
		var expected *AutomationWorkflowReportSummary
		obj.ReportSummary = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetReportSummary(), "getter should return the property value")
	})

	t.Run("GetReportSummary_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflow{}
		obj.ReportSummary = nil

		// Act & Assert
		assert.Nil(t, obj.GetReportSummary(), "getter should return nil when property is nil")
	})

	t.Run("GetReportSummary_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflow
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetReportSummary() // Should return zero value
	})

	t.Run("GetSettings", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflow{}
		var expected *AutomationWorkflowSettings
		obj.Settings = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetSettings(), "getter should return the property value")
	})

	t.Run("GetSettings_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflow{}
		obj.Settings = nil

		// Act & Assert
		assert.Nil(t, obj.GetSettings(), "getter should return nil when property is nil")
	})

	t.Run("GetSettings_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflow
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetSettings() // Should return zero value
	})

	t.Run("GetStartTime", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflow{}
		var expected *time.Time
		obj.StartTime = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetStartTime(), "getter should return the property value")
	})

	t.Run("GetStartTime_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflow{}
		obj.StartTime = nil

		// Act & Assert
		assert.Nil(t, obj.GetStartTime(), "getter should return nil when property is nil")
	})

	t.Run("GetStartTime_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflow
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetStartTime() // Should return zero value
	})

	t.Run("GetStatus", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflow{}
		var expected *AutomationWorkflowStatus
		obj.Status = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetStatus(), "getter should return the property value")
	})

	t.Run("GetStatus_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflow{}
		obj.Status = nil

		// Act & Assert
		assert.Nil(t, obj.GetStatus(), "getter should return nil when property is nil")
	})

	t.Run("GetStatus_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflow
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetStatus() // Should return zero value
	})

	t.Run("GetTracking", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflow{}
		var expected *AutomationWorkflowTracking
		obj.Tracking = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetTracking(), "getter should return the property value")
	})

	t.Run("GetTracking_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflow{}
		obj.Tracking = nil

		// Act & Assert
		assert.Nil(t, obj.GetTracking(), "getter should return nil when property is nil")
	})

	t.Run("GetTracking_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflow
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetTracking() // Should return zero value
	})

	t.Run("GetTriggerSettings", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflow{}
		var expected *AutomationWorkflowTriggerSettings
		obj.TriggerSettings = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetTriggerSettings(), "getter should return the property value")
	})

	t.Run("GetTriggerSettings_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflow{}
		obj.TriggerSettings = nil

		// Act & Assert
		assert.Nil(t, obj.GetTriggerSettings(), "getter should return nil when property is nil")
	})

	t.Run("GetTriggerSettings_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflow
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetTriggerSettings() // Should return zero value
	})

}

func TestSettersMarkExplicitAutomationWorkflow(t *testing.T) {
	t.Run("SetLinks_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflow{}
		var fernTestValueLinks []*AutomationWorkflowLinksItem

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

	t.Run("SetCreateTime_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflow{}
		var fernTestValueCreateTime *time.Time

		// Act
		obj.SetCreateTime(fernTestValueCreateTime)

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

	t.Run("SetEmailsSent_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflow{}
		var fernTestValueEmailsSent *int

		// Act
		obj.SetEmailsSent(fernTestValueEmailsSent)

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
		obj := &AutomationWorkflow{}
		var fernTestValueID *string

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

	t.Run("SetRecipients_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflow{}
		var fernTestValueRecipients *AutomationWorkflowRecipients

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

	t.Run("SetReportSummary_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflow{}
		var fernTestValueReportSummary *AutomationWorkflowReportSummary

		// Act
		obj.SetReportSummary(fernTestValueReportSummary)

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
		obj := &AutomationWorkflow{}
		var fernTestValueSettings *AutomationWorkflowSettings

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

	t.Run("SetStartTime_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflow{}
		var fernTestValueStartTime *time.Time

		// Act
		obj.SetStartTime(fernTestValueStartTime)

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
		obj := &AutomationWorkflow{}
		var fernTestValueStatus *AutomationWorkflowStatus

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

	t.Run("SetTracking_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflow{}
		var fernTestValueTracking *AutomationWorkflowTracking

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

	t.Run("SetTriggerSettings_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflow{}
		var fernTestValueTriggerSettings *AutomationWorkflowTriggerSettings

		// Act
		obj.SetTriggerSettings(fernTestValueTriggerSettings)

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

func TestSettersAutomationWorkflowEmail(t *testing.T) {
	t.Run("SetLinks", func(t *testing.T) {
		obj := &AutomationWorkflowEmail{}
		var fernTestValueLinks []*AutomationWorkflowEmailLinksItem
		obj.SetLinks(fernTestValueLinks)
		assert.Equal(t, fernTestValueLinks, obj.Links)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetArchiveURL", func(t *testing.T) {
		obj := &AutomationWorkflowEmail{}
		var fernTestValueArchiveURL *string
		obj.SetArchiveURL(fernTestValueArchiveURL)
		assert.Equal(t, fernTestValueArchiveURL, obj.ArchiveURL)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetContentType", func(t *testing.T) {
		obj := &AutomationWorkflowEmail{}
		var fernTestValueContentType *string
		obj.SetContentType(fernTestValueContentType)
		assert.Equal(t, fernTestValueContentType, obj.ContentType)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetCreateTime", func(t *testing.T) {
		obj := &AutomationWorkflowEmail{}
		var fernTestValueCreateTime *time.Time
		obj.SetCreateTime(fernTestValueCreateTime)
		assert.Equal(t, fernTestValueCreateTime, obj.CreateTime)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetDelay", func(t *testing.T) {
		obj := &AutomationWorkflowEmail{}
		var fernTestValueDelay *AutomationWorkflowEmailDelay
		obj.SetDelay(fernTestValueDelay)
		assert.Equal(t, fernTestValueDelay, obj.Delay)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetEmailsSent", func(t *testing.T) {
		obj := &AutomationWorkflowEmail{}
		var fernTestValueEmailsSent *int
		obj.SetEmailsSent(fernTestValueEmailsSent)
		assert.Equal(t, fernTestValueEmailsSent, obj.EmailsSent)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetHasLogoMergeTag", func(t *testing.T) {
		obj := &AutomationWorkflowEmail{}
		var fernTestValueHasLogoMergeTag *bool
		obj.SetHasLogoMergeTag(fernTestValueHasLogoMergeTag)
		assert.Equal(t, fernTestValueHasLogoMergeTag, obj.HasLogoMergeTag)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetID", func(t *testing.T) {
		obj := &AutomationWorkflowEmail{}
		var fernTestValueID *string
		obj.SetID(fernTestValueID)
		assert.Equal(t, fernTestValueID, obj.ID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetNeedsBlockRefresh", func(t *testing.T) {
		obj := &AutomationWorkflowEmail{}
		var fernTestValueNeedsBlockRefresh *bool
		obj.SetNeedsBlockRefresh(fernTestValueNeedsBlockRefresh)
		assert.Equal(t, fernTestValueNeedsBlockRefresh, obj.NeedsBlockRefresh)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetPosition", func(t *testing.T) {
		obj := &AutomationWorkflowEmail{}
		var fernTestValuePosition *int
		obj.SetPosition(fernTestValuePosition)
		assert.Equal(t, fernTestValuePosition, obj.Position)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetRecipients", func(t *testing.T) {
		obj := &AutomationWorkflowEmail{}
		var fernTestValueRecipients *AutomationWorkflowEmailRecipients
		obj.SetRecipients(fernTestValueRecipients)
		assert.Equal(t, fernTestValueRecipients, obj.Recipients)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetReportSummary", func(t *testing.T) {
		obj := &AutomationWorkflowEmail{}
		var fernTestValueReportSummary *AutomationWorkflowEmailReportSummary
		obj.SetReportSummary(fernTestValueReportSummary)
		assert.Equal(t, fernTestValueReportSummary, obj.ReportSummary)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSendTime", func(t *testing.T) {
		obj := &AutomationWorkflowEmail{}
		var fernTestValueSendTime *time.Time
		obj.SetSendTime(fernTestValueSendTime)
		assert.Equal(t, fernTestValueSendTime, obj.SendTime)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSettings", func(t *testing.T) {
		obj := &AutomationWorkflowEmail{}
		var fernTestValueSettings *AutomationWorkflowEmailSettings
		obj.SetSettings(fernTestValueSettings)
		assert.Equal(t, fernTestValueSettings, obj.Settings)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSocialCard", func(t *testing.T) {
		obj := &AutomationWorkflowEmail{}
		var fernTestValueSocialCard *AutomationWorkflowEmailSocialCard
		obj.SetSocialCard(fernTestValueSocialCard)
		assert.Equal(t, fernTestValueSocialCard, obj.SocialCard)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetStartTime", func(t *testing.T) {
		obj := &AutomationWorkflowEmail{}
		var fernTestValueStartTime *time.Time
		obj.SetStartTime(fernTestValueStartTime)
		assert.Equal(t, fernTestValueStartTime, obj.StartTime)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetStatus", func(t *testing.T) {
		obj := &AutomationWorkflowEmail{}
		var fernTestValueStatus *AutomationWorkflowEmailStatus
		obj.SetStatus(fernTestValueStatus)
		assert.Equal(t, fernTestValueStatus, obj.Status)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetTracking", func(t *testing.T) {
		obj := &AutomationWorkflowEmail{}
		var fernTestValueTracking *AutomationWorkflowEmailTracking
		obj.SetTracking(fernTestValueTracking)
		assert.Equal(t, fernTestValueTracking, obj.Tracking)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetTriggerSettings", func(t *testing.T) {
		obj := &AutomationWorkflowEmail{}
		var fernTestValueTriggerSettings *AutomationWorkflowEmailTriggerSettings
		obj.SetTriggerSettings(fernTestValueTriggerSettings)
		assert.Equal(t, fernTestValueTriggerSettings, obj.TriggerSettings)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetWebID", func(t *testing.T) {
		obj := &AutomationWorkflowEmail{}
		var fernTestValueWebID *int
		obj.SetWebID(fernTestValueWebID)
		assert.Equal(t, fernTestValueWebID, obj.WebID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetWorkflowID", func(t *testing.T) {
		obj := &AutomationWorkflowEmail{}
		var fernTestValueWorkflowID *string
		obj.SetWorkflowID(fernTestValueWorkflowID)
		assert.Equal(t, fernTestValueWorkflowID, obj.WorkflowID)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersAutomationWorkflowEmail(t *testing.T) {
	t.Run("GetLinks", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		var expected []*AutomationWorkflowEmailLinksItem
		obj.Links = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetLinks(), "getter should return the property value")
	})

	t.Run("GetLinks_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		obj.Links = nil

		// Act & Assert
		assert.Nil(t, obj.GetLinks(), "getter should return nil when property is nil")
	})

	t.Run("GetLinks_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmail
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetLinks() // Should return zero value
	})

	t.Run("GetArchiveURL", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		var expected *string
		obj.ArchiveURL = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetArchiveURL(), "getter should return the property value")
	})

	t.Run("GetArchiveURL_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		obj.ArchiveURL = nil

		// Act & Assert
		assert.Nil(t, obj.GetArchiveURL(), "getter should return nil when property is nil")
	})

	t.Run("GetArchiveURL_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmail
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetArchiveURL() // Should return zero value
	})

	t.Run("GetContentType", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		var expected *string
		obj.ContentType = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetContentType(), "getter should return the property value")
	})

	t.Run("GetContentType_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		obj.ContentType = nil

		// Act & Assert
		assert.Nil(t, obj.GetContentType(), "getter should return nil when property is nil")
	})

	t.Run("GetContentType_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmail
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetContentType() // Should return zero value
	})

	t.Run("GetCreateTime", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		var expected *time.Time
		obj.CreateTime = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetCreateTime(), "getter should return the property value")
	})

	t.Run("GetCreateTime_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		obj.CreateTime = nil

		// Act & Assert
		assert.Nil(t, obj.GetCreateTime(), "getter should return nil when property is nil")
	})

	t.Run("GetCreateTime_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmail
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetCreateTime() // Should return zero value
	})

	t.Run("GetDelay", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		var expected *AutomationWorkflowEmailDelay
		obj.Delay = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetDelay(), "getter should return the property value")
	})

	t.Run("GetDelay_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		obj.Delay = nil

		// Act & Assert
		assert.Nil(t, obj.GetDelay(), "getter should return nil when property is nil")
	})

	t.Run("GetDelay_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmail
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetDelay() // Should return zero value
	})

	t.Run("GetEmailsSent", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		var expected *int
		obj.EmailsSent = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetEmailsSent(), "getter should return the property value")
	})

	t.Run("GetEmailsSent_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		obj.EmailsSent = nil

		// Act & Assert
		assert.Nil(t, obj.GetEmailsSent(), "getter should return nil when property is nil")
	})

	t.Run("GetEmailsSent_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmail
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetEmailsSent() // Should return zero value
	})

	t.Run("GetHasLogoMergeTag", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		var expected *bool
		obj.HasLogoMergeTag = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetHasLogoMergeTag(), "getter should return the property value")
	})

	t.Run("GetHasLogoMergeTag_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		obj.HasLogoMergeTag = nil

		// Act & Assert
		assert.Nil(t, obj.GetHasLogoMergeTag(), "getter should return nil when property is nil")
	})

	t.Run("GetHasLogoMergeTag_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmail
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetHasLogoMergeTag() // Should return zero value
	})

	t.Run("GetID", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		var expected *string
		obj.ID = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetID(), "getter should return the property value")
	})

	t.Run("GetID_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		obj.ID = nil

		// Act & Assert
		assert.Nil(t, obj.GetID(), "getter should return nil when property is nil")
	})

	t.Run("GetID_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmail
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetID() // Should return zero value
	})

	t.Run("GetNeedsBlockRefresh", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		var expected *bool
		obj.NeedsBlockRefresh = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetNeedsBlockRefresh(), "getter should return the property value")
	})

	t.Run("GetNeedsBlockRefresh_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		obj.NeedsBlockRefresh = nil

		// Act & Assert
		assert.Nil(t, obj.GetNeedsBlockRefresh(), "getter should return nil when property is nil")
	})

	t.Run("GetNeedsBlockRefresh_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmail
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetNeedsBlockRefresh() // Should return zero value
	})

	t.Run("GetPosition", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		var expected *int
		obj.Position = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetPosition(), "getter should return the property value")
	})

	t.Run("GetPosition_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		obj.Position = nil

		// Act & Assert
		assert.Nil(t, obj.GetPosition(), "getter should return nil when property is nil")
	})

	t.Run("GetPosition_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmail
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetPosition() // Should return zero value
	})

	t.Run("GetRecipients", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		var expected *AutomationWorkflowEmailRecipients
		obj.Recipients = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetRecipients(), "getter should return the property value")
	})

	t.Run("GetRecipients_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		obj.Recipients = nil

		// Act & Assert
		assert.Nil(t, obj.GetRecipients(), "getter should return nil when property is nil")
	})

	t.Run("GetRecipients_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmail
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetRecipients() // Should return zero value
	})

	t.Run("GetReportSummary", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		var expected *AutomationWorkflowEmailReportSummary
		obj.ReportSummary = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetReportSummary(), "getter should return the property value")
	})

	t.Run("GetReportSummary_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		obj.ReportSummary = nil

		// Act & Assert
		assert.Nil(t, obj.GetReportSummary(), "getter should return nil when property is nil")
	})

	t.Run("GetReportSummary_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmail
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetReportSummary() // Should return zero value
	})

	t.Run("GetSendTime", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		var expected *time.Time
		obj.SendTime = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetSendTime(), "getter should return the property value")
	})

	t.Run("GetSendTime_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		obj.SendTime = nil

		// Act & Assert
		assert.Nil(t, obj.GetSendTime(), "getter should return nil when property is nil")
	})

	t.Run("GetSendTime_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmail
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetSendTime() // Should return zero value
	})

	t.Run("GetSettings", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		var expected *AutomationWorkflowEmailSettings
		obj.Settings = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetSettings(), "getter should return the property value")
	})

	t.Run("GetSettings_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		obj.Settings = nil

		// Act & Assert
		assert.Nil(t, obj.GetSettings(), "getter should return nil when property is nil")
	})

	t.Run("GetSettings_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmail
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetSettings() // Should return zero value
	})

	t.Run("GetSocialCard", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		var expected *AutomationWorkflowEmailSocialCard
		obj.SocialCard = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetSocialCard(), "getter should return the property value")
	})

	t.Run("GetSocialCard_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		obj.SocialCard = nil

		// Act & Assert
		assert.Nil(t, obj.GetSocialCard(), "getter should return nil when property is nil")
	})

	t.Run("GetSocialCard_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmail
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetSocialCard() // Should return zero value
	})

	t.Run("GetStartTime", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		var expected *time.Time
		obj.StartTime = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetStartTime(), "getter should return the property value")
	})

	t.Run("GetStartTime_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		obj.StartTime = nil

		// Act & Assert
		assert.Nil(t, obj.GetStartTime(), "getter should return nil when property is nil")
	})

	t.Run("GetStartTime_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmail
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetStartTime() // Should return zero value
	})

	t.Run("GetStatus", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		var expected *AutomationWorkflowEmailStatus
		obj.Status = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetStatus(), "getter should return the property value")
	})

	t.Run("GetStatus_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		obj.Status = nil

		// Act & Assert
		assert.Nil(t, obj.GetStatus(), "getter should return nil when property is nil")
	})

	t.Run("GetStatus_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmail
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetStatus() // Should return zero value
	})

	t.Run("GetTracking", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		var expected *AutomationWorkflowEmailTracking
		obj.Tracking = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetTracking(), "getter should return the property value")
	})

	t.Run("GetTracking_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		obj.Tracking = nil

		// Act & Assert
		assert.Nil(t, obj.GetTracking(), "getter should return nil when property is nil")
	})

	t.Run("GetTracking_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmail
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetTracking() // Should return zero value
	})

	t.Run("GetTriggerSettings", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		var expected *AutomationWorkflowEmailTriggerSettings
		obj.TriggerSettings = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetTriggerSettings(), "getter should return the property value")
	})

	t.Run("GetTriggerSettings_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		obj.TriggerSettings = nil

		// Act & Assert
		assert.Nil(t, obj.GetTriggerSettings(), "getter should return nil when property is nil")
	})

	t.Run("GetTriggerSettings_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmail
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetTriggerSettings() // Should return zero value
	})

	t.Run("GetWebID", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		var expected *int
		obj.WebID = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetWebID(), "getter should return the property value")
	})

	t.Run("GetWebID_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		obj.WebID = nil

		// Act & Assert
		assert.Nil(t, obj.GetWebID(), "getter should return nil when property is nil")
	})

	t.Run("GetWebID_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmail
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetWebID() // Should return zero value
	})

	t.Run("GetWorkflowID", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		var expected *string
		obj.WorkflowID = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetWorkflowID(), "getter should return the property value")
	})

	t.Run("GetWorkflowID_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		obj.WorkflowID = nil

		// Act & Assert
		assert.Nil(t, obj.GetWorkflowID(), "getter should return nil when property is nil")
	})

	t.Run("GetWorkflowID_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmail
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetWorkflowID() // Should return zero value
	})

}

func TestSettersMarkExplicitAutomationWorkflowEmail(t *testing.T) {
	t.Run("SetLinks_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		var fernTestValueLinks []*AutomationWorkflowEmailLinksItem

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

	t.Run("SetArchiveURL_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		var fernTestValueArchiveURL *string

		// Act
		obj.SetArchiveURL(fernTestValueArchiveURL)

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

	t.Run("SetContentType_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		var fernTestValueContentType *string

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

	t.Run("SetCreateTime_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		var fernTestValueCreateTime *time.Time

		// Act
		obj.SetCreateTime(fernTestValueCreateTime)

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

	t.Run("SetDelay_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		var fernTestValueDelay *AutomationWorkflowEmailDelay

		// Act
		obj.SetDelay(fernTestValueDelay)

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

	t.Run("SetEmailsSent_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		var fernTestValueEmailsSent *int

		// Act
		obj.SetEmailsSent(fernTestValueEmailsSent)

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

	t.Run("SetHasLogoMergeTag_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		var fernTestValueHasLogoMergeTag *bool

		// Act
		obj.SetHasLogoMergeTag(fernTestValueHasLogoMergeTag)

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
		obj := &AutomationWorkflowEmail{}
		var fernTestValueID *string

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

	t.Run("SetNeedsBlockRefresh_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		var fernTestValueNeedsBlockRefresh *bool

		// Act
		obj.SetNeedsBlockRefresh(fernTestValueNeedsBlockRefresh)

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

	t.Run("SetPosition_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		var fernTestValuePosition *int

		// Act
		obj.SetPosition(fernTestValuePosition)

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
		obj := &AutomationWorkflowEmail{}
		var fernTestValueRecipients *AutomationWorkflowEmailRecipients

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

	t.Run("SetReportSummary_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		var fernTestValueReportSummary *AutomationWorkflowEmailReportSummary

		// Act
		obj.SetReportSummary(fernTestValueReportSummary)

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

	t.Run("SetSendTime_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		var fernTestValueSendTime *time.Time

		// Act
		obj.SetSendTime(fernTestValueSendTime)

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
		obj := &AutomationWorkflowEmail{}
		var fernTestValueSettings *AutomationWorkflowEmailSettings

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
		obj := &AutomationWorkflowEmail{}
		var fernTestValueSocialCard *AutomationWorkflowEmailSocialCard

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

	t.Run("SetStartTime_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		var fernTestValueStartTime *time.Time

		// Act
		obj.SetStartTime(fernTestValueStartTime)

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
		obj := &AutomationWorkflowEmail{}
		var fernTestValueStatus *AutomationWorkflowEmailStatus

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

	t.Run("SetTracking_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		var fernTestValueTracking *AutomationWorkflowEmailTracking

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

	t.Run("SetTriggerSettings_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		var fernTestValueTriggerSettings *AutomationWorkflowEmailTriggerSettings

		// Act
		obj.SetTriggerSettings(fernTestValueTriggerSettings)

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

	t.Run("SetWebID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		var fernTestValueWebID *int

		// Act
		obj.SetWebID(fernTestValueWebID)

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

	t.Run("SetWorkflowID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}
		var fernTestValueWorkflowID *string

		// Act
		obj.SetWorkflowID(fernTestValueWorkflowID)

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

func TestSettersAutomationWorkflowEmailDelay(t *testing.T) {
	t.Run("SetAction", func(t *testing.T) {
		obj := &AutomationWorkflowEmailDelay{}
		var fernTestValueAction *AutomationWorkflowEmailDelayAction
		obj.SetAction(fernTestValueAction)
		assert.Equal(t, fernTestValueAction, obj.Action)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetActionDescription", func(t *testing.T) {
		obj := &AutomationWorkflowEmailDelay{}
		var fernTestValueActionDescription *string
		obj.SetActionDescription(fernTestValueActionDescription)
		assert.Equal(t, fernTestValueActionDescription, obj.ActionDescription)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetAmount", func(t *testing.T) {
		obj := &AutomationWorkflowEmailDelay{}
		var fernTestValueAmount *int
		obj.SetAmount(fernTestValueAmount)
		assert.Equal(t, fernTestValueAmount, obj.Amount)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetDirection", func(t *testing.T) {
		obj := &AutomationWorkflowEmailDelay{}
		var fernTestValueDirection *AutomationWorkflowEmailDelayDirection
		obj.SetDirection(fernTestValueDirection)
		assert.Equal(t, fernTestValueDirection, obj.Direction)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetFullDescription", func(t *testing.T) {
		obj := &AutomationWorkflowEmailDelay{}
		var fernTestValueFullDescription *string
		obj.SetFullDescription(fernTestValueFullDescription)
		assert.Equal(t, fernTestValueFullDescription, obj.FullDescription)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetType", func(t *testing.T) {
		obj := &AutomationWorkflowEmailDelay{}
		var fernTestValueType *AutomationWorkflowEmailDelayType
		obj.SetType(fernTestValueType)
		assert.Equal(t, fernTestValueType, obj.Type)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersAutomationWorkflowEmailDelay(t *testing.T) {
	t.Run("GetAction", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailDelay{}
		var expected *AutomationWorkflowEmailDelayAction
		obj.Action = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetAction(), "getter should return the property value")
	})

	t.Run("GetAction_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailDelay{}
		obj.Action = nil

		// Act & Assert
		assert.Nil(t, obj.GetAction(), "getter should return nil when property is nil")
	})

	t.Run("GetAction_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailDelay
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetAction() // Should return zero value
	})

	t.Run("GetActionDescription", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailDelay{}
		var expected *string
		obj.ActionDescription = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetActionDescription(), "getter should return the property value")
	})

	t.Run("GetActionDescription_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailDelay{}
		obj.ActionDescription = nil

		// Act & Assert
		assert.Nil(t, obj.GetActionDescription(), "getter should return nil when property is nil")
	})

	t.Run("GetActionDescription_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailDelay
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetActionDescription() // Should return zero value
	})

	t.Run("GetAmount", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailDelay{}
		var expected *int
		obj.Amount = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetAmount(), "getter should return the property value")
	})

	t.Run("GetAmount_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailDelay{}
		obj.Amount = nil

		// Act & Assert
		assert.Nil(t, obj.GetAmount(), "getter should return nil when property is nil")
	})

	t.Run("GetAmount_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailDelay
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetAmount() // Should return zero value
	})

	t.Run("GetDirection", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailDelay{}
		var expected *AutomationWorkflowEmailDelayDirection
		obj.Direction = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetDirection(), "getter should return the property value")
	})

	t.Run("GetDirection_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailDelay{}
		obj.Direction = nil

		// Act & Assert
		assert.Nil(t, obj.GetDirection(), "getter should return nil when property is nil")
	})

	t.Run("GetDirection_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailDelay
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetDirection() // Should return zero value
	})

	t.Run("GetFullDescription", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailDelay{}
		var expected *string
		obj.FullDescription = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetFullDescription(), "getter should return the property value")
	})

	t.Run("GetFullDescription_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailDelay{}
		obj.FullDescription = nil

		// Act & Assert
		assert.Nil(t, obj.GetFullDescription(), "getter should return nil when property is nil")
	})

	t.Run("GetFullDescription_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailDelay
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetFullDescription() // Should return zero value
	})

	t.Run("GetType", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailDelay{}
		var expected *AutomationWorkflowEmailDelayType
		obj.Type = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetType(), "getter should return the property value")
	})

	t.Run("GetType_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailDelay{}
		obj.Type = nil

		// Act & Assert
		assert.Nil(t, obj.GetType(), "getter should return nil when property is nil")
	})

	t.Run("GetType_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailDelay
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetType() // Should return zero value
	})

}

func TestSettersMarkExplicitAutomationWorkflowEmailDelay(t *testing.T) {
	t.Run("SetAction_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailDelay{}
		var fernTestValueAction *AutomationWorkflowEmailDelayAction

		// Act
		obj.SetAction(fernTestValueAction)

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

	t.Run("SetActionDescription_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailDelay{}
		var fernTestValueActionDescription *string

		// Act
		obj.SetActionDescription(fernTestValueActionDescription)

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

	t.Run("SetAmount_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailDelay{}
		var fernTestValueAmount *int

		// Act
		obj.SetAmount(fernTestValueAmount)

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

	t.Run("SetDirection_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailDelay{}
		var fernTestValueDirection *AutomationWorkflowEmailDelayDirection

		// Act
		obj.SetDirection(fernTestValueDirection)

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

	t.Run("SetFullDescription_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailDelay{}
		var fernTestValueFullDescription *string

		// Act
		obj.SetFullDescription(fernTestValueFullDescription)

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
		obj := &AutomationWorkflowEmailDelay{}
		var fernTestValueType *AutomationWorkflowEmailDelayType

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

func TestSettersAutomationWorkflowEmailLinksItem(t *testing.T) {
	t.Run("SetHref", func(t *testing.T) {
		obj := &AutomationWorkflowEmailLinksItem{}
		var fernTestValueHref *string
		obj.SetHref(fernTestValueHref)
		assert.Equal(t, fernTestValueHref, obj.Href)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetMethod", func(t *testing.T) {
		obj := &AutomationWorkflowEmailLinksItem{}
		var fernTestValueMethod *AutomationWorkflowEmailLinksItemMethod
		obj.SetMethod(fernTestValueMethod)
		assert.Equal(t, fernTestValueMethod, obj.Method)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetRel", func(t *testing.T) {
		obj := &AutomationWorkflowEmailLinksItem{}
		var fernTestValueRel *string
		obj.SetRel(fernTestValueRel)
		assert.Equal(t, fernTestValueRel, obj.Rel)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSchema", func(t *testing.T) {
		obj := &AutomationWorkflowEmailLinksItem{}
		var fernTestValueSchema *string
		obj.SetSchema(fernTestValueSchema)
		assert.Equal(t, fernTestValueSchema, obj.Schema)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetTargetSchema", func(t *testing.T) {
		obj := &AutomationWorkflowEmailLinksItem{}
		var fernTestValueTargetSchema *string
		obj.SetTargetSchema(fernTestValueTargetSchema)
		assert.Equal(t, fernTestValueTargetSchema, obj.TargetSchema)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersAutomationWorkflowEmailLinksItem(t *testing.T) {
	t.Run("GetHref", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailLinksItem{}
		var expected *string
		obj.Href = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetHref(), "getter should return the property value")
	})

	t.Run("GetHref_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailLinksItem{}
		obj.Href = nil

		// Act & Assert
		assert.Nil(t, obj.GetHref(), "getter should return nil when property is nil")
	})

	t.Run("GetHref_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailLinksItem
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
		obj := &AutomationWorkflowEmailLinksItem{}
		var expected *AutomationWorkflowEmailLinksItemMethod
		obj.Method = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetMethod(), "getter should return the property value")
	})

	t.Run("GetMethod_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailLinksItem{}
		obj.Method = nil

		// Act & Assert
		assert.Nil(t, obj.GetMethod(), "getter should return nil when property is nil")
	})

	t.Run("GetMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailLinksItem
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
		obj := &AutomationWorkflowEmailLinksItem{}
		var expected *string
		obj.Rel = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetRel(), "getter should return the property value")
	})

	t.Run("GetRel_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailLinksItem{}
		obj.Rel = nil

		// Act & Assert
		assert.Nil(t, obj.GetRel(), "getter should return nil when property is nil")
	})

	t.Run("GetRel_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailLinksItem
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
		obj := &AutomationWorkflowEmailLinksItem{}
		var expected *string
		obj.Schema = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetSchema(), "getter should return the property value")
	})

	t.Run("GetSchema_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailLinksItem{}
		obj.Schema = nil

		// Act & Assert
		assert.Nil(t, obj.GetSchema(), "getter should return nil when property is nil")
	})

	t.Run("GetSchema_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailLinksItem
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
		obj := &AutomationWorkflowEmailLinksItem{}
		var expected *string
		obj.TargetSchema = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetTargetSchema(), "getter should return the property value")
	})

	t.Run("GetTargetSchema_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailLinksItem{}
		obj.TargetSchema = nil

		// Act & Assert
		assert.Nil(t, obj.GetTargetSchema(), "getter should return nil when property is nil")
	})

	t.Run("GetTargetSchema_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailLinksItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetTargetSchema() // Should return zero value
	})

}

func TestSettersMarkExplicitAutomationWorkflowEmailLinksItem(t *testing.T) {
	t.Run("SetHref_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailLinksItem{}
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
		obj := &AutomationWorkflowEmailLinksItem{}
		var fernTestValueMethod *AutomationWorkflowEmailLinksItemMethod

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
		obj := &AutomationWorkflowEmailLinksItem{}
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
		obj := &AutomationWorkflowEmailLinksItem{}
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
		obj := &AutomationWorkflowEmailLinksItem{}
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

func TestSettersAutomationWorkflowEmailRecipients(t *testing.T) {
	t.Run("SetListID", func(t *testing.T) {
		obj := &AutomationWorkflowEmailRecipients{}
		var fernTestValueListID *string
		obj.SetListID(fernTestValueListID)
		assert.Equal(t, fernTestValueListID, obj.ListID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetListIsActive", func(t *testing.T) {
		obj := &AutomationWorkflowEmailRecipients{}
		var fernTestValueListIsActive *bool
		obj.SetListIsActive(fernTestValueListIsActive)
		assert.Equal(t, fernTestValueListIsActive, obj.ListIsActive)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetListName", func(t *testing.T) {
		obj := &AutomationWorkflowEmailRecipients{}
		var fernTestValueListName *string
		obj.SetListName(fernTestValueListName)
		assert.Equal(t, fernTestValueListName, obj.ListName)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetRecipientCount", func(t *testing.T) {
		obj := &AutomationWorkflowEmailRecipients{}
		var fernTestValueRecipientCount *int
		obj.SetRecipientCount(fernTestValueRecipientCount)
		assert.Equal(t, fernTestValueRecipientCount, obj.RecipientCount)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSegmentOpts", func(t *testing.T) {
		obj := &AutomationWorkflowEmailRecipients{}
		var fernTestValueSegmentOpts *AutomationWorkflowEmailRecipientsSegmentOpts
		obj.SetSegmentOpts(fernTestValueSegmentOpts)
		assert.Equal(t, fernTestValueSegmentOpts, obj.SegmentOpts)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSegmentText", func(t *testing.T) {
		obj := &AutomationWorkflowEmailRecipients{}
		var fernTestValueSegmentText *string
		obj.SetSegmentText(fernTestValueSegmentText)
		assert.Equal(t, fernTestValueSegmentText, obj.SegmentText)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersAutomationWorkflowEmailRecipients(t *testing.T) {
	t.Run("GetListID", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailRecipients{}
		var expected *string
		obj.ListID = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetListID(), "getter should return the property value")
	})

	t.Run("GetListID_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailRecipients{}
		obj.ListID = nil

		// Act & Assert
		assert.Nil(t, obj.GetListID(), "getter should return nil when property is nil")
	})

	t.Run("GetListID_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailRecipients
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetListID() // Should return zero value
	})

	t.Run("GetListIsActive", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailRecipients{}
		var expected *bool
		obj.ListIsActive = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetListIsActive(), "getter should return the property value")
	})

	t.Run("GetListIsActive_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailRecipients{}
		obj.ListIsActive = nil

		// Act & Assert
		assert.Nil(t, obj.GetListIsActive(), "getter should return nil when property is nil")
	})

	t.Run("GetListIsActive_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailRecipients
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetListIsActive() // Should return zero value
	})

	t.Run("GetListName", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailRecipients{}
		var expected *string
		obj.ListName = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetListName(), "getter should return the property value")
	})

	t.Run("GetListName_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailRecipients{}
		obj.ListName = nil

		// Act & Assert
		assert.Nil(t, obj.GetListName(), "getter should return nil when property is nil")
	})

	t.Run("GetListName_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailRecipients
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetListName() // Should return zero value
	})

	t.Run("GetRecipientCount", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailRecipients{}
		var expected *int
		obj.RecipientCount = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetRecipientCount(), "getter should return the property value")
	})

	t.Run("GetRecipientCount_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailRecipients{}
		obj.RecipientCount = nil

		// Act & Assert
		assert.Nil(t, obj.GetRecipientCount(), "getter should return nil when property is nil")
	})

	t.Run("GetRecipientCount_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailRecipients
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetRecipientCount() // Should return zero value
	})

	t.Run("GetSegmentOpts", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailRecipients{}
		var expected *AutomationWorkflowEmailRecipientsSegmentOpts
		obj.SegmentOpts = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetSegmentOpts(), "getter should return the property value")
	})

	t.Run("GetSegmentOpts_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailRecipients{}
		obj.SegmentOpts = nil

		// Act & Assert
		assert.Nil(t, obj.GetSegmentOpts(), "getter should return nil when property is nil")
	})

	t.Run("GetSegmentOpts_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailRecipients
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetSegmentOpts() // Should return zero value
	})

	t.Run("GetSegmentText", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailRecipients{}
		var expected *string
		obj.SegmentText = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetSegmentText(), "getter should return the property value")
	})

	t.Run("GetSegmentText_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailRecipients{}
		obj.SegmentText = nil

		// Act & Assert
		assert.Nil(t, obj.GetSegmentText(), "getter should return nil when property is nil")
	})

	t.Run("GetSegmentText_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailRecipients
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetSegmentText() // Should return zero value
	})

}

func TestSettersMarkExplicitAutomationWorkflowEmailRecipients(t *testing.T) {
	t.Run("SetListID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailRecipients{}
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

	t.Run("SetListIsActive_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailRecipients{}
		var fernTestValueListIsActive *bool

		// Act
		obj.SetListIsActive(fernTestValueListIsActive)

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

	t.Run("SetListName_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailRecipients{}
		var fernTestValueListName *string

		// Act
		obj.SetListName(fernTestValueListName)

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

	t.Run("SetRecipientCount_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailRecipients{}
		var fernTestValueRecipientCount *int

		// Act
		obj.SetRecipientCount(fernTestValueRecipientCount)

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
		obj := &AutomationWorkflowEmailRecipients{}
		var fernTestValueSegmentOpts *AutomationWorkflowEmailRecipientsSegmentOpts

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

	t.Run("SetSegmentText_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailRecipients{}
		var fernTestValueSegmentText *string

		// Act
		obj.SetSegmentText(fernTestValueSegmentText)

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

func TestSettersAutomationWorkflowEmailRecipientsSegmentOpts(t *testing.T) {
	t.Run("SetConditions", func(t *testing.T) {
		obj := &AutomationWorkflowEmailRecipientsSegmentOpts{}
		var fernTestValueConditions *SegmentType
		obj.SetConditions(fernTestValueConditions)
		assert.Equal(t, fernTestValueConditions, obj.Conditions)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetMatch", func(t *testing.T) {
		obj := &AutomationWorkflowEmailRecipientsSegmentOpts{}
		var fernTestValueMatch *AutomationWorkflowEmailRecipientsSegmentOptsMatch
		obj.SetMatch(fernTestValueMatch)
		assert.Equal(t, fernTestValueMatch, obj.Match)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetPrebuiltSegmentID", func(t *testing.T) {
		obj := &AutomationWorkflowEmailRecipientsSegmentOpts{}
		var fernTestValuePrebuiltSegmentID *string
		obj.SetPrebuiltSegmentID(fernTestValuePrebuiltSegmentID)
		assert.Equal(t, fernTestValuePrebuiltSegmentID, obj.PrebuiltSegmentID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSavedSegmentID", func(t *testing.T) {
		obj := &AutomationWorkflowEmailRecipientsSegmentOpts{}
		var fernTestValueSavedSegmentID *AutomationWorkflowEmailRecipientsSegmentOptsSavedSegmentID
		obj.SetSavedSegmentID(fernTestValueSavedSegmentID)
		assert.Equal(t, fernTestValueSavedSegmentID, obj.SavedSegmentID)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersAutomationWorkflowEmailRecipientsSegmentOpts(t *testing.T) {
	t.Run("GetConditions", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailRecipientsSegmentOpts{}
		var expected *SegmentType
		obj.Conditions = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetConditions(), "getter should return the property value")
	})

	t.Run("GetConditions_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailRecipientsSegmentOpts{}
		obj.Conditions = nil

		// Act & Assert
		assert.Nil(t, obj.GetConditions(), "getter should return nil when property is nil")
	})

	t.Run("GetConditions_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailRecipientsSegmentOpts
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
		obj := &AutomationWorkflowEmailRecipientsSegmentOpts{}
		var expected *AutomationWorkflowEmailRecipientsSegmentOptsMatch
		obj.Match = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetMatch(), "getter should return the property value")
	})

	t.Run("GetMatch_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailRecipientsSegmentOpts{}
		obj.Match = nil

		// Act & Assert
		assert.Nil(t, obj.GetMatch(), "getter should return nil when property is nil")
	})

	t.Run("GetMatch_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailRecipientsSegmentOpts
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
		obj := &AutomationWorkflowEmailRecipientsSegmentOpts{}
		var expected *string
		obj.PrebuiltSegmentID = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetPrebuiltSegmentID(), "getter should return the property value")
	})

	t.Run("GetPrebuiltSegmentID_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailRecipientsSegmentOpts{}
		obj.PrebuiltSegmentID = nil

		// Act & Assert
		assert.Nil(t, obj.GetPrebuiltSegmentID(), "getter should return nil when property is nil")
	})

	t.Run("GetPrebuiltSegmentID_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailRecipientsSegmentOpts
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
		obj := &AutomationWorkflowEmailRecipientsSegmentOpts{}
		var expected *AutomationWorkflowEmailRecipientsSegmentOptsSavedSegmentID
		obj.SavedSegmentID = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetSavedSegmentID(), "getter should return the property value")
	})

	t.Run("GetSavedSegmentID_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailRecipientsSegmentOpts{}
		obj.SavedSegmentID = nil

		// Act & Assert
		assert.Nil(t, obj.GetSavedSegmentID(), "getter should return nil when property is nil")
	})

	t.Run("GetSavedSegmentID_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailRecipientsSegmentOpts
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetSavedSegmentID() // Should return zero value
	})

}

func TestSettersMarkExplicitAutomationWorkflowEmailRecipientsSegmentOpts(t *testing.T) {
	t.Run("SetConditions_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailRecipientsSegmentOpts{}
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
		obj := &AutomationWorkflowEmailRecipientsSegmentOpts{}
		var fernTestValueMatch *AutomationWorkflowEmailRecipientsSegmentOptsMatch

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
		obj := &AutomationWorkflowEmailRecipientsSegmentOpts{}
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
		obj := &AutomationWorkflowEmailRecipientsSegmentOpts{}
		var fernTestValueSavedSegmentID *AutomationWorkflowEmailRecipientsSegmentOptsSavedSegmentID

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

func TestGettersAutomationWorkflowEmailRecipientsSegmentOptsSavedSegmentID(t *testing.T) {
	t.Run("GetInteger", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailRecipientsSegmentOptsSavedSegmentID{}
		var expected int
		obj.Integer = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetInteger(), "getter should return the property value")
	})

	t.Run("GetInteger_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailRecipientsSegmentOptsSavedSegmentID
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
		obj := &AutomationWorkflowEmailRecipientsSegmentOptsSavedSegmentID{}
		var expected string
		obj.String = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetString(), "getter should return the property value")
	})

	t.Run("GetString_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailRecipientsSegmentOptsSavedSegmentID
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetString() // Should return zero value
	})

}

func TestSettersAutomationWorkflowEmailReportSummary(t *testing.T) {
	t.Run("SetClickRate", func(t *testing.T) {
		obj := &AutomationWorkflowEmailReportSummary{}
		var fernTestValueClickRate *float64
		obj.SetClickRate(fernTestValueClickRate)
		assert.Equal(t, fernTestValueClickRate, obj.ClickRate)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetClicks", func(t *testing.T) {
		obj := &AutomationWorkflowEmailReportSummary{}
		var fernTestValueClicks *int
		obj.SetClicks(fernTestValueClicks)
		assert.Equal(t, fernTestValueClicks, obj.Clicks)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetOpenRate", func(t *testing.T) {
		obj := &AutomationWorkflowEmailReportSummary{}
		var fernTestValueOpenRate *float64
		obj.SetOpenRate(fernTestValueOpenRate)
		assert.Equal(t, fernTestValueOpenRate, obj.OpenRate)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetOpens", func(t *testing.T) {
		obj := &AutomationWorkflowEmailReportSummary{}
		var fernTestValueOpens *int
		obj.SetOpens(fernTestValueOpens)
		assert.Equal(t, fernTestValueOpens, obj.Opens)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSubscriberClicks", func(t *testing.T) {
		obj := &AutomationWorkflowEmailReportSummary{}
		var fernTestValueSubscriberClicks *int
		obj.SetSubscriberClicks(fernTestValueSubscriberClicks)
		assert.Equal(t, fernTestValueSubscriberClicks, obj.SubscriberClicks)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetUniqueOpens", func(t *testing.T) {
		obj := &AutomationWorkflowEmailReportSummary{}
		var fernTestValueUniqueOpens *int
		obj.SetUniqueOpens(fernTestValueUniqueOpens)
		assert.Equal(t, fernTestValueUniqueOpens, obj.UniqueOpens)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersAutomationWorkflowEmailReportSummary(t *testing.T) {
	t.Run("GetClickRate", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailReportSummary{}
		var expected *float64
		obj.ClickRate = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetClickRate(), "getter should return the property value")
	})

	t.Run("GetClickRate_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailReportSummary{}
		obj.ClickRate = nil

		// Act & Assert
		assert.Nil(t, obj.GetClickRate(), "getter should return nil when property is nil")
	})

	t.Run("GetClickRate_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailReportSummary
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetClickRate() // Should return zero value
	})

	t.Run("GetClicks", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailReportSummary{}
		var expected *int
		obj.Clicks = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetClicks(), "getter should return the property value")
	})

	t.Run("GetClicks_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailReportSummary{}
		obj.Clicks = nil

		// Act & Assert
		assert.Nil(t, obj.GetClicks(), "getter should return nil when property is nil")
	})

	t.Run("GetClicks_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailReportSummary
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetClicks() // Should return zero value
	})

	t.Run("GetOpenRate", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailReportSummary{}
		var expected *float64
		obj.OpenRate = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetOpenRate(), "getter should return the property value")
	})

	t.Run("GetOpenRate_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailReportSummary{}
		obj.OpenRate = nil

		// Act & Assert
		assert.Nil(t, obj.GetOpenRate(), "getter should return nil when property is nil")
	})

	t.Run("GetOpenRate_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailReportSummary
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetOpenRate() // Should return zero value
	})

	t.Run("GetOpens", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailReportSummary{}
		var expected *int
		obj.Opens = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetOpens(), "getter should return the property value")
	})

	t.Run("GetOpens_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailReportSummary{}
		obj.Opens = nil

		// Act & Assert
		assert.Nil(t, obj.GetOpens(), "getter should return nil when property is nil")
	})

	t.Run("GetOpens_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailReportSummary
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetOpens() // Should return zero value
	})

	t.Run("GetSubscriberClicks", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailReportSummary{}
		var expected *int
		obj.SubscriberClicks = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetSubscriberClicks(), "getter should return the property value")
	})

	t.Run("GetSubscriberClicks_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailReportSummary{}
		obj.SubscriberClicks = nil

		// Act & Assert
		assert.Nil(t, obj.GetSubscriberClicks(), "getter should return nil when property is nil")
	})

	t.Run("GetSubscriberClicks_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailReportSummary
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetSubscriberClicks() // Should return zero value
	})

	t.Run("GetUniqueOpens", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailReportSummary{}
		var expected *int
		obj.UniqueOpens = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetUniqueOpens(), "getter should return the property value")
	})

	t.Run("GetUniqueOpens_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailReportSummary{}
		obj.UniqueOpens = nil

		// Act & Assert
		assert.Nil(t, obj.GetUniqueOpens(), "getter should return nil when property is nil")
	})

	t.Run("GetUniqueOpens_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailReportSummary
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetUniqueOpens() // Should return zero value
	})

}

func TestSettersMarkExplicitAutomationWorkflowEmailReportSummary(t *testing.T) {
	t.Run("SetClickRate_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailReportSummary{}
		var fernTestValueClickRate *float64

		// Act
		obj.SetClickRate(fernTestValueClickRate)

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

	t.Run("SetClicks_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailReportSummary{}
		var fernTestValueClicks *int

		// Act
		obj.SetClicks(fernTestValueClicks)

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

	t.Run("SetOpenRate_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailReportSummary{}
		var fernTestValueOpenRate *float64

		// Act
		obj.SetOpenRate(fernTestValueOpenRate)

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

	t.Run("SetOpens_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailReportSummary{}
		var fernTestValueOpens *int

		// Act
		obj.SetOpens(fernTestValueOpens)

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

	t.Run("SetSubscriberClicks_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailReportSummary{}
		var fernTestValueSubscriberClicks *int

		// Act
		obj.SetSubscriberClicks(fernTestValueSubscriberClicks)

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

	t.Run("SetUniqueOpens_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailReportSummary{}
		var fernTestValueUniqueOpens *int

		// Act
		obj.SetUniqueOpens(fernTestValueUniqueOpens)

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

func TestSettersAutomationWorkflowEmailSettings(t *testing.T) {
	t.Run("SetAuthenticate", func(t *testing.T) {
		obj := &AutomationWorkflowEmailSettings{}
		var fernTestValueAuthenticate *bool
		obj.SetAuthenticate(fernTestValueAuthenticate)
		assert.Equal(t, fernTestValueAuthenticate, obj.Authenticate)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetAutoFbPost", func(t *testing.T) {
		obj := &AutomationWorkflowEmailSettings{}
		var fernTestValueAutoFbPost []string
		obj.SetAutoFbPost(fernTestValueAutoFbPost)
		assert.Equal(t, fernTestValueAutoFbPost, obj.AutoFbPost)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetAutoFooter", func(t *testing.T) {
		obj := &AutomationWorkflowEmailSettings{}
		var fernTestValueAutoFooter *bool
		obj.SetAutoFooter(fernTestValueAutoFooter)
		assert.Equal(t, fernTestValueAutoFooter, obj.AutoFooter)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetAutoTweet", func(t *testing.T) {
		obj := &AutomationWorkflowEmailSettings{}
		var fernTestValueAutoTweet *bool
		obj.SetAutoTweet(fernTestValueAutoTweet)
		assert.Equal(t, fernTestValueAutoTweet, obj.AutoTweet)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetDragAndDrop", func(t *testing.T) {
		obj := &AutomationWorkflowEmailSettings{}
		var fernTestValueDragAndDrop *bool
		obj.SetDragAndDrop(fernTestValueDragAndDrop)
		assert.Equal(t, fernTestValueDragAndDrop, obj.DragAndDrop)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetFbComments", func(t *testing.T) {
		obj := &AutomationWorkflowEmailSettings{}
		var fernTestValueFbComments *bool
		obj.SetFbComments(fernTestValueFbComments)
		assert.Equal(t, fernTestValueFbComments, obj.FbComments)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetFromName", func(t *testing.T) {
		obj := &AutomationWorkflowEmailSettings{}
		var fernTestValueFromName *string
		obj.SetFromName(fernTestValueFromName)
		assert.Equal(t, fernTestValueFromName, obj.FromName)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetInlineCSS", func(t *testing.T) {
		obj := &AutomationWorkflowEmailSettings{}
		var fernTestValueInlineCSS *bool
		obj.SetInlineCSS(fernTestValueInlineCSS)
		assert.Equal(t, fernTestValueInlineCSS, obj.InlineCSS)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetPreviewText", func(t *testing.T) {
		obj := &AutomationWorkflowEmailSettings{}
		var fernTestValuePreviewText *string
		obj.SetPreviewText(fernTestValuePreviewText)
		assert.Equal(t, fernTestValuePreviewText, obj.PreviewText)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetReplyTo", func(t *testing.T) {
		obj := &AutomationWorkflowEmailSettings{}
		var fernTestValueReplyTo *string
		obj.SetReplyTo(fernTestValueReplyTo)
		assert.Equal(t, fernTestValueReplyTo, obj.ReplyTo)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSubjectLine", func(t *testing.T) {
		obj := &AutomationWorkflowEmailSettings{}
		var fernTestValueSubjectLine *string
		obj.SetSubjectLine(fernTestValueSubjectLine)
		assert.Equal(t, fernTestValueSubjectLine, obj.SubjectLine)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetTemplateID", func(t *testing.T) {
		obj := &AutomationWorkflowEmailSettings{}
		var fernTestValueTemplateID *int
		obj.SetTemplateID(fernTestValueTemplateID)
		assert.Equal(t, fernTestValueTemplateID, obj.TemplateID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetTitle", func(t *testing.T) {
		obj := &AutomationWorkflowEmailSettings{}
		var fernTestValueTitle *string
		obj.SetTitle(fernTestValueTitle)
		assert.Equal(t, fernTestValueTitle, obj.Title)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersAutomationWorkflowEmailSettings(t *testing.T) {
	t.Run("GetAuthenticate", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailSettings{}
		var expected *bool
		obj.Authenticate = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetAuthenticate(), "getter should return the property value")
	})

	t.Run("GetAuthenticate_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailSettings{}
		obj.Authenticate = nil

		// Act & Assert
		assert.Nil(t, obj.GetAuthenticate(), "getter should return nil when property is nil")
	})

	t.Run("GetAuthenticate_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailSettings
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
		obj := &AutomationWorkflowEmailSettings{}
		var expected []string
		obj.AutoFbPost = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetAutoFbPost(), "getter should return the property value")
	})

	t.Run("GetAutoFbPost_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailSettings{}
		obj.AutoFbPost = nil

		// Act & Assert
		assert.Nil(t, obj.GetAutoFbPost(), "getter should return nil when property is nil")
	})

	t.Run("GetAutoFbPost_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailSettings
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
		obj := &AutomationWorkflowEmailSettings{}
		var expected *bool
		obj.AutoFooter = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetAutoFooter(), "getter should return the property value")
	})

	t.Run("GetAutoFooter_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailSettings{}
		obj.AutoFooter = nil

		// Act & Assert
		assert.Nil(t, obj.GetAutoFooter(), "getter should return nil when property is nil")
	})

	t.Run("GetAutoFooter_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailSettings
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
		obj := &AutomationWorkflowEmailSettings{}
		var expected *bool
		obj.AutoTweet = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetAutoTweet(), "getter should return the property value")
	})

	t.Run("GetAutoTweet_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailSettings{}
		obj.AutoTweet = nil

		// Act & Assert
		assert.Nil(t, obj.GetAutoTweet(), "getter should return nil when property is nil")
	})

	t.Run("GetAutoTweet_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetAutoTweet() // Should return zero value
	})

	t.Run("GetDragAndDrop", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailSettings{}
		var expected *bool
		obj.DragAndDrop = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetDragAndDrop(), "getter should return the property value")
	})

	t.Run("GetDragAndDrop_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailSettings{}
		obj.DragAndDrop = nil

		// Act & Assert
		assert.Nil(t, obj.GetDragAndDrop(), "getter should return nil when property is nil")
	})

	t.Run("GetDragAndDrop_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetDragAndDrop() // Should return zero value
	})

	t.Run("GetFbComments", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailSettings{}
		var expected *bool
		obj.FbComments = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetFbComments(), "getter should return the property value")
	})

	t.Run("GetFbComments_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailSettings{}
		obj.FbComments = nil

		// Act & Assert
		assert.Nil(t, obj.GetFbComments(), "getter should return nil when property is nil")
	})

	t.Run("GetFbComments_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetFbComments() // Should return zero value
	})

	t.Run("GetFromName", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailSettings{}
		var expected *string
		obj.FromName = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetFromName(), "getter should return the property value")
	})

	t.Run("GetFromName_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailSettings{}
		obj.FromName = nil

		// Act & Assert
		assert.Nil(t, obj.GetFromName(), "getter should return nil when property is nil")
	})

	t.Run("GetFromName_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailSettings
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
		obj := &AutomationWorkflowEmailSettings{}
		var expected *bool
		obj.InlineCSS = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetInlineCSS(), "getter should return the property value")
	})

	t.Run("GetInlineCSS_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailSettings{}
		obj.InlineCSS = nil

		// Act & Assert
		assert.Nil(t, obj.GetInlineCSS(), "getter should return nil when property is nil")
	})

	t.Run("GetInlineCSS_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailSettings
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
		obj := &AutomationWorkflowEmailSettings{}
		var expected *string
		obj.PreviewText = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetPreviewText(), "getter should return the property value")
	})

	t.Run("GetPreviewText_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailSettings{}
		obj.PreviewText = nil

		// Act & Assert
		assert.Nil(t, obj.GetPreviewText(), "getter should return nil when property is nil")
	})

	t.Run("GetPreviewText_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailSettings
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
		obj := &AutomationWorkflowEmailSettings{}
		var expected *string
		obj.ReplyTo = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetReplyTo(), "getter should return the property value")
	})

	t.Run("GetReplyTo_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailSettings{}
		obj.ReplyTo = nil

		// Act & Assert
		assert.Nil(t, obj.GetReplyTo(), "getter should return nil when property is nil")
	})

	t.Run("GetReplyTo_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailSettings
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
		obj := &AutomationWorkflowEmailSettings{}
		var expected *string
		obj.SubjectLine = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetSubjectLine(), "getter should return the property value")
	})

	t.Run("GetSubjectLine_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailSettings{}
		obj.SubjectLine = nil

		// Act & Assert
		assert.Nil(t, obj.GetSubjectLine(), "getter should return nil when property is nil")
	})

	t.Run("GetSubjectLine_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailSettings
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
		obj := &AutomationWorkflowEmailSettings{}
		var expected *int
		obj.TemplateID = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetTemplateID(), "getter should return the property value")
	})

	t.Run("GetTemplateID_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailSettings{}
		obj.TemplateID = nil

		// Act & Assert
		assert.Nil(t, obj.GetTemplateID(), "getter should return nil when property is nil")
	})

	t.Run("GetTemplateID_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailSettings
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
		obj := &AutomationWorkflowEmailSettings{}
		var expected *string
		obj.Title = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetTitle(), "getter should return the property value")
	})

	t.Run("GetTitle_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailSettings{}
		obj.Title = nil

		// Act & Assert
		assert.Nil(t, obj.GetTitle(), "getter should return nil when property is nil")
	})

	t.Run("GetTitle_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetTitle() // Should return zero value
	})

}

func TestSettersMarkExplicitAutomationWorkflowEmailSettings(t *testing.T) {
	t.Run("SetAuthenticate_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailSettings{}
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
		obj := &AutomationWorkflowEmailSettings{}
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
		obj := &AutomationWorkflowEmailSettings{}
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
		obj := &AutomationWorkflowEmailSettings{}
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

	t.Run("SetDragAndDrop_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailSettings{}
		var fernTestValueDragAndDrop *bool

		// Act
		obj.SetDragAndDrop(fernTestValueDragAndDrop)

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
		obj := &AutomationWorkflowEmailSettings{}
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

	t.Run("SetFromName_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailSettings{}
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
		obj := &AutomationWorkflowEmailSettings{}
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
		obj := &AutomationWorkflowEmailSettings{}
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
		obj := &AutomationWorkflowEmailSettings{}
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
		obj := &AutomationWorkflowEmailSettings{}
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
		obj := &AutomationWorkflowEmailSettings{}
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
		obj := &AutomationWorkflowEmailSettings{}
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

func TestSettersAutomationWorkflowEmailSocialCard(t *testing.T) {
	t.Run("SetDescription", func(t *testing.T) {
		obj := &AutomationWorkflowEmailSocialCard{}
		var fernTestValueDescription *string
		obj.SetDescription(fernTestValueDescription)
		assert.Equal(t, fernTestValueDescription, obj.Description)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetImageURL", func(t *testing.T) {
		obj := &AutomationWorkflowEmailSocialCard{}
		var fernTestValueImageURL *string
		obj.SetImageURL(fernTestValueImageURL)
		assert.Equal(t, fernTestValueImageURL, obj.ImageURL)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetTitle", func(t *testing.T) {
		obj := &AutomationWorkflowEmailSocialCard{}
		var fernTestValueTitle *string
		obj.SetTitle(fernTestValueTitle)
		assert.Equal(t, fernTestValueTitle, obj.Title)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersAutomationWorkflowEmailSocialCard(t *testing.T) {
	t.Run("GetDescription", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailSocialCard{}
		var expected *string
		obj.Description = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetDescription(), "getter should return the property value")
	})

	t.Run("GetDescription_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailSocialCard{}
		obj.Description = nil

		// Act & Assert
		assert.Nil(t, obj.GetDescription(), "getter should return nil when property is nil")
	})

	t.Run("GetDescription_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailSocialCard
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
		obj := &AutomationWorkflowEmailSocialCard{}
		var expected *string
		obj.ImageURL = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetImageURL(), "getter should return the property value")
	})

	t.Run("GetImageURL_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailSocialCard{}
		obj.ImageURL = nil

		// Act & Assert
		assert.Nil(t, obj.GetImageURL(), "getter should return nil when property is nil")
	})

	t.Run("GetImageURL_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailSocialCard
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
		obj := &AutomationWorkflowEmailSocialCard{}
		var expected *string
		obj.Title = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetTitle(), "getter should return the property value")
	})

	t.Run("GetTitle_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailSocialCard{}
		obj.Title = nil

		// Act & Assert
		assert.Nil(t, obj.GetTitle(), "getter should return nil when property is nil")
	})

	t.Run("GetTitle_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailSocialCard
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetTitle() // Should return zero value
	})

}

func TestSettersMarkExplicitAutomationWorkflowEmailSocialCard(t *testing.T) {
	t.Run("SetDescription_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailSocialCard{}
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
		obj := &AutomationWorkflowEmailSocialCard{}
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
		obj := &AutomationWorkflowEmailSocialCard{}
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

func TestSettersAutomationWorkflowEmailTracking(t *testing.T) {
	t.Run("SetCapsule", func(t *testing.T) {
		obj := &AutomationWorkflowEmailTracking{}
		var fernTestValueCapsule *AutomationWorkflowEmailTrackingCapsule
		obj.SetCapsule(fernTestValueCapsule)
		assert.Equal(t, fernTestValueCapsule, obj.Capsule)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetClicktale", func(t *testing.T) {
		obj := &AutomationWorkflowEmailTracking{}
		var fernTestValueClicktale *string
		obj.SetClicktale(fernTestValueClicktale)
		assert.Equal(t, fernTestValueClicktale, obj.Clicktale)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetEcomm360", func(t *testing.T) {
		obj := &AutomationWorkflowEmailTracking{}
		var fernTestValueEcomm360 *bool
		obj.SetEcomm360(fernTestValueEcomm360)
		assert.Equal(t, fernTestValueEcomm360, obj.Ecomm360)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetGoalTracking", func(t *testing.T) {
		obj := &AutomationWorkflowEmailTracking{}
		var fernTestValueGoalTracking *bool
		obj.SetGoalTracking(fernTestValueGoalTracking)
		assert.Equal(t, fernTestValueGoalTracking, obj.GoalTracking)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetGoogleAnalytics", func(t *testing.T) {
		obj := &AutomationWorkflowEmailTracking{}
		var fernTestValueGoogleAnalytics *string
		obj.SetGoogleAnalytics(fernTestValueGoogleAnalytics)
		assert.Equal(t, fernTestValueGoogleAnalytics, obj.GoogleAnalytics)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetHTMLClicks", func(t *testing.T) {
		obj := &AutomationWorkflowEmailTracking{}
		var fernTestValueHTMLClicks *bool
		obj.SetHTMLClicks(fernTestValueHTMLClicks)
		assert.Equal(t, fernTestValueHTMLClicks, obj.HTMLClicks)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetOpens", func(t *testing.T) {
		obj := &AutomationWorkflowEmailTracking{}
		var fernTestValueOpens *bool
		obj.SetOpens(fernTestValueOpens)
		assert.Equal(t, fernTestValueOpens, obj.Opens)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSalesforce", func(t *testing.T) {
		obj := &AutomationWorkflowEmailTracking{}
		var fernTestValueSalesforce *AutomationWorkflowEmailTrackingSalesforce
		obj.SetSalesforce(fernTestValueSalesforce)
		assert.Equal(t, fernTestValueSalesforce, obj.Salesforce)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetTextClicks", func(t *testing.T) {
		obj := &AutomationWorkflowEmailTracking{}
		var fernTestValueTextClicks *bool
		obj.SetTextClicks(fernTestValueTextClicks)
		assert.Equal(t, fernTestValueTextClicks, obj.TextClicks)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersAutomationWorkflowEmailTracking(t *testing.T) {
	t.Run("GetCapsule", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTracking{}
		var expected *AutomationWorkflowEmailTrackingCapsule
		obj.Capsule = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetCapsule(), "getter should return the property value")
	})

	t.Run("GetCapsule_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTracking{}
		obj.Capsule = nil

		// Act & Assert
		assert.Nil(t, obj.GetCapsule(), "getter should return nil when property is nil")
	})

	t.Run("GetCapsule_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailTracking
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetCapsule() // Should return zero value
	})

	t.Run("GetClicktale", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTracking{}
		var expected *string
		obj.Clicktale = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetClicktale(), "getter should return the property value")
	})

	t.Run("GetClicktale_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTracking{}
		obj.Clicktale = nil

		// Act & Assert
		assert.Nil(t, obj.GetClicktale(), "getter should return nil when property is nil")
	})

	t.Run("GetClicktale_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailTracking
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetClicktale() // Should return zero value
	})

	t.Run("GetEcomm360", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTracking{}
		var expected *bool
		obj.Ecomm360 = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetEcomm360(), "getter should return the property value")
	})

	t.Run("GetEcomm360_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTracking{}
		obj.Ecomm360 = nil

		// Act & Assert
		assert.Nil(t, obj.GetEcomm360(), "getter should return nil when property is nil")
	})

	t.Run("GetEcomm360_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailTracking
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetEcomm360() // Should return zero value
	})

	t.Run("GetGoalTracking", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTracking{}
		var expected *bool
		obj.GoalTracking = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetGoalTracking(), "getter should return the property value")
	})

	t.Run("GetGoalTracking_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTracking{}
		obj.GoalTracking = nil

		// Act & Assert
		assert.Nil(t, obj.GetGoalTracking(), "getter should return nil when property is nil")
	})

	t.Run("GetGoalTracking_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailTracking
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetGoalTracking() // Should return zero value
	})

	t.Run("GetGoogleAnalytics", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTracking{}
		var expected *string
		obj.GoogleAnalytics = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetGoogleAnalytics(), "getter should return the property value")
	})

	t.Run("GetGoogleAnalytics_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTracking{}
		obj.GoogleAnalytics = nil

		// Act & Assert
		assert.Nil(t, obj.GetGoogleAnalytics(), "getter should return nil when property is nil")
	})

	t.Run("GetGoogleAnalytics_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailTracking
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetGoogleAnalytics() // Should return zero value
	})

	t.Run("GetHTMLClicks", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTracking{}
		var expected *bool
		obj.HTMLClicks = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetHTMLClicks(), "getter should return the property value")
	})

	t.Run("GetHTMLClicks_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTracking{}
		obj.HTMLClicks = nil

		// Act & Assert
		assert.Nil(t, obj.GetHTMLClicks(), "getter should return nil when property is nil")
	})

	t.Run("GetHTMLClicks_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailTracking
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetHTMLClicks() // Should return zero value
	})

	t.Run("GetOpens", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTracking{}
		var expected *bool
		obj.Opens = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetOpens(), "getter should return the property value")
	})

	t.Run("GetOpens_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTracking{}
		obj.Opens = nil

		// Act & Assert
		assert.Nil(t, obj.GetOpens(), "getter should return nil when property is nil")
	})

	t.Run("GetOpens_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailTracking
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetOpens() // Should return zero value
	})

	t.Run("GetSalesforce", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTracking{}
		var expected *AutomationWorkflowEmailTrackingSalesforce
		obj.Salesforce = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetSalesforce(), "getter should return the property value")
	})

	t.Run("GetSalesforce_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTracking{}
		obj.Salesforce = nil

		// Act & Assert
		assert.Nil(t, obj.GetSalesforce(), "getter should return nil when property is nil")
	})

	t.Run("GetSalesforce_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailTracking
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetSalesforce() // Should return zero value
	})

	t.Run("GetTextClicks", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTracking{}
		var expected *bool
		obj.TextClicks = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetTextClicks(), "getter should return the property value")
	})

	t.Run("GetTextClicks_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTracking{}
		obj.TextClicks = nil

		// Act & Assert
		assert.Nil(t, obj.GetTextClicks(), "getter should return nil when property is nil")
	})

	t.Run("GetTextClicks_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailTracking
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetTextClicks() // Should return zero value
	})

}

func TestSettersMarkExplicitAutomationWorkflowEmailTracking(t *testing.T) {
	t.Run("SetCapsule_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTracking{}
		var fernTestValueCapsule *AutomationWorkflowEmailTrackingCapsule

		// Act
		obj.SetCapsule(fernTestValueCapsule)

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

	t.Run("SetClicktale_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTracking{}
		var fernTestValueClicktale *string

		// Act
		obj.SetClicktale(fernTestValueClicktale)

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

	t.Run("SetEcomm360_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTracking{}
		var fernTestValueEcomm360 *bool

		// Act
		obj.SetEcomm360(fernTestValueEcomm360)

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

	t.Run("SetGoalTracking_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTracking{}
		var fernTestValueGoalTracking *bool

		// Act
		obj.SetGoalTracking(fernTestValueGoalTracking)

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

	t.Run("SetGoogleAnalytics_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTracking{}
		var fernTestValueGoogleAnalytics *string

		// Act
		obj.SetGoogleAnalytics(fernTestValueGoogleAnalytics)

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

	t.Run("SetHTMLClicks_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTracking{}
		var fernTestValueHTMLClicks *bool

		// Act
		obj.SetHTMLClicks(fernTestValueHTMLClicks)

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

	t.Run("SetOpens_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTracking{}
		var fernTestValueOpens *bool

		// Act
		obj.SetOpens(fernTestValueOpens)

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

	t.Run("SetSalesforce_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTracking{}
		var fernTestValueSalesforce *AutomationWorkflowEmailTrackingSalesforce

		// Act
		obj.SetSalesforce(fernTestValueSalesforce)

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

	t.Run("SetTextClicks_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTracking{}
		var fernTestValueTextClicks *bool

		// Act
		obj.SetTextClicks(fernTestValueTextClicks)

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

func TestSettersAutomationWorkflowEmailTrackingCapsule(t *testing.T) {
	t.Run("SetNotes", func(t *testing.T) {
		obj := &AutomationWorkflowEmailTrackingCapsule{}
		var fernTestValueNotes *bool
		obj.SetNotes(fernTestValueNotes)
		assert.Equal(t, fernTestValueNotes, obj.Notes)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersAutomationWorkflowEmailTrackingCapsule(t *testing.T) {
	t.Run("GetNotes", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTrackingCapsule{}
		var expected *bool
		obj.Notes = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetNotes(), "getter should return the property value")
	})

	t.Run("GetNotes_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTrackingCapsule{}
		obj.Notes = nil

		// Act & Assert
		assert.Nil(t, obj.GetNotes(), "getter should return nil when property is nil")
	})

	t.Run("GetNotes_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailTrackingCapsule
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetNotes() // Should return zero value
	})

}

func TestSettersMarkExplicitAutomationWorkflowEmailTrackingCapsule(t *testing.T) {
	t.Run("SetNotes_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTrackingCapsule{}
		var fernTestValueNotes *bool

		// Act
		obj.SetNotes(fernTestValueNotes)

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

func TestSettersAutomationWorkflowEmailTrackingSalesforce(t *testing.T) {
	t.Run("SetCampaign", func(t *testing.T) {
		obj := &AutomationWorkflowEmailTrackingSalesforce{}
		var fernTestValueCampaign *bool
		obj.SetCampaign(fernTestValueCampaign)
		assert.Equal(t, fernTestValueCampaign, obj.Campaign)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetNotes", func(t *testing.T) {
		obj := &AutomationWorkflowEmailTrackingSalesforce{}
		var fernTestValueNotes *bool
		obj.SetNotes(fernTestValueNotes)
		assert.Equal(t, fernTestValueNotes, obj.Notes)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersAutomationWorkflowEmailTrackingSalesforce(t *testing.T) {
	t.Run("GetCampaign", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTrackingSalesforce{}
		var expected *bool
		obj.Campaign = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetCampaign(), "getter should return the property value")
	})

	t.Run("GetCampaign_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTrackingSalesforce{}
		obj.Campaign = nil

		// Act & Assert
		assert.Nil(t, obj.GetCampaign(), "getter should return nil when property is nil")
	})

	t.Run("GetCampaign_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailTrackingSalesforce
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetCampaign() // Should return zero value
	})

	t.Run("GetNotes", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTrackingSalesforce{}
		var expected *bool
		obj.Notes = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetNotes(), "getter should return the property value")
	})

	t.Run("GetNotes_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTrackingSalesforce{}
		obj.Notes = nil

		// Act & Assert
		assert.Nil(t, obj.GetNotes(), "getter should return nil when property is nil")
	})

	t.Run("GetNotes_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailTrackingSalesforce
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetNotes() // Should return zero value
	})

}

func TestSettersMarkExplicitAutomationWorkflowEmailTrackingSalesforce(t *testing.T) {
	t.Run("SetCampaign_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTrackingSalesforce{}
		var fernTestValueCampaign *bool

		// Act
		obj.SetCampaign(fernTestValueCampaign)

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

	t.Run("SetNotes_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTrackingSalesforce{}
		var fernTestValueNotes *bool

		// Act
		obj.SetNotes(fernTestValueNotes)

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

func TestSettersAutomationWorkflowEmailTriggerSettings(t *testing.T) {
	t.Run("SetRuntime", func(t *testing.T) {
		obj := &AutomationWorkflowEmailTriggerSettings{}
		var fernTestValueRuntime *AutomationWorkflowEmailTriggerSettingsRuntime
		obj.SetRuntime(fernTestValueRuntime)
		assert.Equal(t, fernTestValueRuntime, obj.Runtime)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetWorkflowEmailsCount", func(t *testing.T) {
		obj := &AutomationWorkflowEmailTriggerSettings{}
		var fernTestValueWorkflowEmailsCount *int
		obj.SetWorkflowEmailsCount(fernTestValueWorkflowEmailsCount)
		assert.Equal(t, fernTestValueWorkflowEmailsCount, obj.WorkflowEmailsCount)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetWorkflowTitle", func(t *testing.T) {
		obj := &AutomationWorkflowEmailTriggerSettings{}
		var fernTestValueWorkflowTitle *string
		obj.SetWorkflowTitle(fernTestValueWorkflowTitle)
		assert.Equal(t, fernTestValueWorkflowTitle, obj.WorkflowTitle)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetWorkflowType", func(t *testing.T) {
		obj := &AutomationWorkflowEmailTriggerSettings{}
		var fernTestValueWorkflowType AutomationWorkflowEmailTriggerSettingsWorkflowType
		obj.SetWorkflowType(fernTestValueWorkflowType)
		assert.Equal(t, fernTestValueWorkflowType, obj.WorkflowType)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersAutomationWorkflowEmailTriggerSettings(t *testing.T) {
	t.Run("GetRuntime", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTriggerSettings{}
		var expected *AutomationWorkflowEmailTriggerSettingsRuntime
		obj.Runtime = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetRuntime(), "getter should return the property value")
	})

	t.Run("GetRuntime_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTriggerSettings{}
		obj.Runtime = nil

		// Act & Assert
		assert.Nil(t, obj.GetRuntime(), "getter should return nil when property is nil")
	})

	t.Run("GetRuntime_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailTriggerSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetRuntime() // Should return zero value
	})

	t.Run("GetWorkflowEmailsCount", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTriggerSettings{}
		var expected *int
		obj.WorkflowEmailsCount = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetWorkflowEmailsCount(), "getter should return the property value")
	})

	t.Run("GetWorkflowEmailsCount_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTriggerSettings{}
		obj.WorkflowEmailsCount = nil

		// Act & Assert
		assert.Nil(t, obj.GetWorkflowEmailsCount(), "getter should return nil when property is nil")
	})

	t.Run("GetWorkflowEmailsCount_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailTriggerSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetWorkflowEmailsCount() // Should return zero value
	})

	t.Run("GetWorkflowTitle", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTriggerSettings{}
		var expected *string
		obj.WorkflowTitle = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetWorkflowTitle(), "getter should return the property value")
	})

	t.Run("GetWorkflowTitle_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTriggerSettings{}
		obj.WorkflowTitle = nil

		// Act & Assert
		assert.Nil(t, obj.GetWorkflowTitle(), "getter should return nil when property is nil")
	})

	t.Run("GetWorkflowTitle_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailTriggerSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetWorkflowTitle() // Should return zero value
	})

	t.Run("GetWorkflowType", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTriggerSettings{}
		var expected AutomationWorkflowEmailTriggerSettingsWorkflowType
		obj.WorkflowType = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetWorkflowType(), "getter should return the property value")
	})

	t.Run("GetWorkflowType_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailTriggerSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetWorkflowType() // Should return zero value
	})

}

func TestSettersMarkExplicitAutomationWorkflowEmailTriggerSettings(t *testing.T) {
	t.Run("SetRuntime_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTriggerSettings{}
		var fernTestValueRuntime *AutomationWorkflowEmailTriggerSettingsRuntime

		// Act
		obj.SetRuntime(fernTestValueRuntime)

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

	t.Run("SetWorkflowEmailsCount_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTriggerSettings{}
		var fernTestValueWorkflowEmailsCount *int

		// Act
		obj.SetWorkflowEmailsCount(fernTestValueWorkflowEmailsCount)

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

	t.Run("SetWorkflowTitle_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTriggerSettings{}
		var fernTestValueWorkflowTitle *string

		// Act
		obj.SetWorkflowTitle(fernTestValueWorkflowTitle)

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

	t.Run("SetWorkflowType_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTriggerSettings{}
		var fernTestValueWorkflowType AutomationWorkflowEmailTriggerSettingsWorkflowType

		// Act
		obj.SetWorkflowType(fernTestValueWorkflowType)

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

func TestSettersAutomationWorkflowEmailTriggerSettingsRuntime(t *testing.T) {
	t.Run("SetDays", func(t *testing.T) {
		obj := &AutomationWorkflowEmailTriggerSettingsRuntime{}
		var fernTestValueDays []AutomationWorkflowEmailTriggerSettingsRuntimeDaysItem
		obj.SetDays(fernTestValueDays)
		assert.Equal(t, fernTestValueDays, obj.Days)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetHours", func(t *testing.T) {
		obj := &AutomationWorkflowEmailTriggerSettingsRuntime{}
		var fernTestValueHours *AutomationWorkflowEmailTriggerSettingsRuntimeHours
		obj.SetHours(fernTestValueHours)
		assert.Equal(t, fernTestValueHours, obj.Hours)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersAutomationWorkflowEmailTriggerSettingsRuntime(t *testing.T) {
	t.Run("GetDays", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTriggerSettingsRuntime{}
		var expected []AutomationWorkflowEmailTriggerSettingsRuntimeDaysItem
		obj.Days = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetDays(), "getter should return the property value")
	})

	t.Run("GetDays_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTriggerSettingsRuntime{}
		obj.Days = nil

		// Act & Assert
		assert.Nil(t, obj.GetDays(), "getter should return nil when property is nil")
	})

	t.Run("GetDays_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailTriggerSettingsRuntime
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetDays() // Should return zero value
	})

	t.Run("GetHours", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTriggerSettingsRuntime{}
		var expected *AutomationWorkflowEmailTriggerSettingsRuntimeHours
		obj.Hours = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetHours(), "getter should return the property value")
	})

	t.Run("GetHours_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTriggerSettingsRuntime{}
		obj.Hours = nil

		// Act & Assert
		assert.Nil(t, obj.GetHours(), "getter should return nil when property is nil")
	})

	t.Run("GetHours_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailTriggerSettingsRuntime
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetHours() // Should return zero value
	})

}

func TestSettersMarkExplicitAutomationWorkflowEmailTriggerSettingsRuntime(t *testing.T) {
	t.Run("SetDays_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTriggerSettingsRuntime{}
		var fernTestValueDays []AutomationWorkflowEmailTriggerSettingsRuntimeDaysItem

		// Act
		obj.SetDays(fernTestValueDays)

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

	t.Run("SetHours_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTriggerSettingsRuntime{}
		var fernTestValueHours *AutomationWorkflowEmailTriggerSettingsRuntimeHours

		// Act
		obj.SetHours(fernTestValueHours)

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

func TestSettersAutomationWorkflowEmailTriggerSettingsRuntimeHours(t *testing.T) {
	t.Run("SetType", func(t *testing.T) {
		obj := &AutomationWorkflowEmailTriggerSettingsRuntimeHours{}
		var fernTestValueType AutomationWorkflowEmailTriggerSettingsRuntimeHoursType
		obj.SetType(fernTestValueType)
		assert.Equal(t, fernTestValueType, obj.Type)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersAutomationWorkflowEmailTriggerSettingsRuntimeHours(t *testing.T) {
	t.Run("GetType", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTriggerSettingsRuntimeHours{}
		var expected AutomationWorkflowEmailTriggerSettingsRuntimeHoursType
		obj.Type = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetType(), "getter should return the property value")
	})

	t.Run("GetType_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailTriggerSettingsRuntimeHours
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetType() // Should return zero value
	})

}

func TestSettersMarkExplicitAutomationWorkflowEmailTriggerSettingsRuntimeHours(t *testing.T) {
	t.Run("SetType_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTriggerSettingsRuntimeHours{}
		var fernTestValueType AutomationWorkflowEmailTriggerSettingsRuntimeHoursType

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

func TestSettersAutomationWorkflowLinksItem(t *testing.T) {
	t.Run("SetHref", func(t *testing.T) {
		obj := &AutomationWorkflowLinksItem{}
		var fernTestValueHref *string
		obj.SetHref(fernTestValueHref)
		assert.Equal(t, fernTestValueHref, obj.Href)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetMethod", func(t *testing.T) {
		obj := &AutomationWorkflowLinksItem{}
		var fernTestValueMethod *AutomationWorkflowLinksItemMethod
		obj.SetMethod(fernTestValueMethod)
		assert.Equal(t, fernTestValueMethod, obj.Method)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetRel", func(t *testing.T) {
		obj := &AutomationWorkflowLinksItem{}
		var fernTestValueRel *string
		obj.SetRel(fernTestValueRel)
		assert.Equal(t, fernTestValueRel, obj.Rel)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSchema", func(t *testing.T) {
		obj := &AutomationWorkflowLinksItem{}
		var fernTestValueSchema *string
		obj.SetSchema(fernTestValueSchema)
		assert.Equal(t, fernTestValueSchema, obj.Schema)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetTargetSchema", func(t *testing.T) {
		obj := &AutomationWorkflowLinksItem{}
		var fernTestValueTargetSchema *string
		obj.SetTargetSchema(fernTestValueTargetSchema)
		assert.Equal(t, fernTestValueTargetSchema, obj.TargetSchema)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersAutomationWorkflowLinksItem(t *testing.T) {
	t.Run("GetHref", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowLinksItem{}
		var expected *string
		obj.Href = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetHref(), "getter should return the property value")
	})

	t.Run("GetHref_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowLinksItem{}
		obj.Href = nil

		// Act & Assert
		assert.Nil(t, obj.GetHref(), "getter should return nil when property is nil")
	})

	t.Run("GetHref_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowLinksItem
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
		obj := &AutomationWorkflowLinksItem{}
		var expected *AutomationWorkflowLinksItemMethod
		obj.Method = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetMethod(), "getter should return the property value")
	})

	t.Run("GetMethod_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowLinksItem{}
		obj.Method = nil

		// Act & Assert
		assert.Nil(t, obj.GetMethod(), "getter should return nil when property is nil")
	})

	t.Run("GetMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowLinksItem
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
		obj := &AutomationWorkflowLinksItem{}
		var expected *string
		obj.Rel = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetRel(), "getter should return the property value")
	})

	t.Run("GetRel_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowLinksItem{}
		obj.Rel = nil

		// Act & Assert
		assert.Nil(t, obj.GetRel(), "getter should return nil when property is nil")
	})

	t.Run("GetRel_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowLinksItem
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
		obj := &AutomationWorkflowLinksItem{}
		var expected *string
		obj.Schema = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetSchema(), "getter should return the property value")
	})

	t.Run("GetSchema_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowLinksItem{}
		obj.Schema = nil

		// Act & Assert
		assert.Nil(t, obj.GetSchema(), "getter should return nil when property is nil")
	})

	t.Run("GetSchema_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowLinksItem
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
		obj := &AutomationWorkflowLinksItem{}
		var expected *string
		obj.TargetSchema = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetTargetSchema(), "getter should return the property value")
	})

	t.Run("GetTargetSchema_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowLinksItem{}
		obj.TargetSchema = nil

		// Act & Assert
		assert.Nil(t, obj.GetTargetSchema(), "getter should return nil when property is nil")
	})

	t.Run("GetTargetSchema_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowLinksItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetTargetSchema() // Should return zero value
	})

}

func TestSettersMarkExplicitAutomationWorkflowLinksItem(t *testing.T) {
	t.Run("SetHref_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowLinksItem{}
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
		obj := &AutomationWorkflowLinksItem{}
		var fernTestValueMethod *AutomationWorkflowLinksItemMethod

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
		obj := &AutomationWorkflowLinksItem{}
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
		obj := &AutomationWorkflowLinksItem{}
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
		obj := &AutomationWorkflowLinksItem{}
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

func TestSettersAutomationWorkflowRecipients(t *testing.T) {
	t.Run("SetListID", func(t *testing.T) {
		obj := &AutomationWorkflowRecipients{}
		var fernTestValueListID *string
		obj.SetListID(fernTestValueListID)
		assert.Equal(t, fernTestValueListID, obj.ListID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetListIsActive", func(t *testing.T) {
		obj := &AutomationWorkflowRecipients{}
		var fernTestValueListIsActive *bool
		obj.SetListIsActive(fernTestValueListIsActive)
		assert.Equal(t, fernTestValueListIsActive, obj.ListIsActive)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetListName", func(t *testing.T) {
		obj := &AutomationWorkflowRecipients{}
		var fernTestValueListName *string
		obj.SetListName(fernTestValueListName)
		assert.Equal(t, fernTestValueListName, obj.ListName)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSegmentOpts", func(t *testing.T) {
		obj := &AutomationWorkflowRecipients{}
		var fernTestValueSegmentOpts *SegmentType
		obj.SetSegmentOpts(fernTestValueSegmentOpts)
		assert.Equal(t, fernTestValueSegmentOpts, obj.SegmentOpts)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetStoreID", func(t *testing.T) {
		obj := &AutomationWorkflowRecipients{}
		var fernTestValueStoreID *string
		obj.SetStoreID(fernTestValueStoreID)
		assert.Equal(t, fernTestValueStoreID, obj.StoreID)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersAutomationWorkflowRecipients(t *testing.T) {
	t.Run("GetListID", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowRecipients{}
		var expected *string
		obj.ListID = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetListID(), "getter should return the property value")
	})

	t.Run("GetListID_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowRecipients{}
		obj.ListID = nil

		// Act & Assert
		assert.Nil(t, obj.GetListID(), "getter should return nil when property is nil")
	})

	t.Run("GetListID_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowRecipients
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetListID() // Should return zero value
	})

	t.Run("GetListIsActive", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowRecipients{}
		var expected *bool
		obj.ListIsActive = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetListIsActive(), "getter should return the property value")
	})

	t.Run("GetListIsActive_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowRecipients{}
		obj.ListIsActive = nil

		// Act & Assert
		assert.Nil(t, obj.GetListIsActive(), "getter should return nil when property is nil")
	})

	t.Run("GetListIsActive_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowRecipients
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetListIsActive() // Should return zero value
	})

	t.Run("GetListName", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowRecipients{}
		var expected *string
		obj.ListName = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetListName(), "getter should return the property value")
	})

	t.Run("GetListName_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowRecipients{}
		obj.ListName = nil

		// Act & Assert
		assert.Nil(t, obj.GetListName(), "getter should return nil when property is nil")
	})

	t.Run("GetListName_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowRecipients
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetListName() // Should return zero value
	})

	t.Run("GetSegmentOpts", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowRecipients{}
		var expected *SegmentType
		obj.SegmentOpts = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetSegmentOpts(), "getter should return the property value")
	})

	t.Run("GetSegmentOpts_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowRecipients{}
		obj.SegmentOpts = nil

		// Act & Assert
		assert.Nil(t, obj.GetSegmentOpts(), "getter should return nil when property is nil")
	})

	t.Run("GetSegmentOpts_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowRecipients
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetSegmentOpts() // Should return zero value
	})

	t.Run("GetStoreID", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowRecipients{}
		var expected *string
		obj.StoreID = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetStoreID(), "getter should return the property value")
	})

	t.Run("GetStoreID_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowRecipients{}
		obj.StoreID = nil

		// Act & Assert
		assert.Nil(t, obj.GetStoreID(), "getter should return nil when property is nil")
	})

	t.Run("GetStoreID_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowRecipients
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetStoreID() // Should return zero value
	})

}

func TestSettersMarkExplicitAutomationWorkflowRecipients(t *testing.T) {
	t.Run("SetListID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowRecipients{}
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

	t.Run("SetListIsActive_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowRecipients{}
		var fernTestValueListIsActive *bool

		// Act
		obj.SetListIsActive(fernTestValueListIsActive)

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

	t.Run("SetListName_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowRecipients{}
		var fernTestValueListName *string

		// Act
		obj.SetListName(fernTestValueListName)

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
		obj := &AutomationWorkflowRecipients{}
		var fernTestValueSegmentOpts *SegmentType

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

	t.Run("SetStoreID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowRecipients{}
		var fernTestValueStoreID *string

		// Act
		obj.SetStoreID(fernTestValueStoreID)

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

func TestSettersAutomationWorkflowReportSummary(t *testing.T) {
	t.Run("SetClickRate", func(t *testing.T) {
		obj := &AutomationWorkflowReportSummary{}
		var fernTestValueClickRate *float64
		obj.SetClickRate(fernTestValueClickRate)
		assert.Equal(t, fernTestValueClickRate, obj.ClickRate)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetClicks", func(t *testing.T) {
		obj := &AutomationWorkflowReportSummary{}
		var fernTestValueClicks *int
		obj.SetClicks(fernTestValueClicks)
		assert.Equal(t, fernTestValueClicks, obj.Clicks)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetOpenRate", func(t *testing.T) {
		obj := &AutomationWorkflowReportSummary{}
		var fernTestValueOpenRate *float64
		obj.SetOpenRate(fernTestValueOpenRate)
		assert.Equal(t, fernTestValueOpenRate, obj.OpenRate)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetOpens", func(t *testing.T) {
		obj := &AutomationWorkflowReportSummary{}
		var fernTestValueOpens *int
		obj.SetOpens(fernTestValueOpens)
		assert.Equal(t, fernTestValueOpens, obj.Opens)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSubscriberClicks", func(t *testing.T) {
		obj := &AutomationWorkflowReportSummary{}
		var fernTestValueSubscriberClicks *int
		obj.SetSubscriberClicks(fernTestValueSubscriberClicks)
		assert.Equal(t, fernTestValueSubscriberClicks, obj.SubscriberClicks)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetUniqueOpens", func(t *testing.T) {
		obj := &AutomationWorkflowReportSummary{}
		var fernTestValueUniqueOpens *int
		obj.SetUniqueOpens(fernTestValueUniqueOpens)
		assert.Equal(t, fernTestValueUniqueOpens, obj.UniqueOpens)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersAutomationWorkflowReportSummary(t *testing.T) {
	t.Run("GetClickRate", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowReportSummary{}
		var expected *float64
		obj.ClickRate = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetClickRate(), "getter should return the property value")
	})

	t.Run("GetClickRate_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowReportSummary{}
		obj.ClickRate = nil

		// Act & Assert
		assert.Nil(t, obj.GetClickRate(), "getter should return nil when property is nil")
	})

	t.Run("GetClickRate_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowReportSummary
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetClickRate() // Should return zero value
	})

	t.Run("GetClicks", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowReportSummary{}
		var expected *int
		obj.Clicks = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetClicks(), "getter should return the property value")
	})

	t.Run("GetClicks_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowReportSummary{}
		obj.Clicks = nil

		// Act & Assert
		assert.Nil(t, obj.GetClicks(), "getter should return nil when property is nil")
	})

	t.Run("GetClicks_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowReportSummary
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetClicks() // Should return zero value
	})

	t.Run("GetOpenRate", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowReportSummary{}
		var expected *float64
		obj.OpenRate = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetOpenRate(), "getter should return the property value")
	})

	t.Run("GetOpenRate_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowReportSummary{}
		obj.OpenRate = nil

		// Act & Assert
		assert.Nil(t, obj.GetOpenRate(), "getter should return nil when property is nil")
	})

	t.Run("GetOpenRate_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowReportSummary
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetOpenRate() // Should return zero value
	})

	t.Run("GetOpens", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowReportSummary{}
		var expected *int
		obj.Opens = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetOpens(), "getter should return the property value")
	})

	t.Run("GetOpens_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowReportSummary{}
		obj.Opens = nil

		// Act & Assert
		assert.Nil(t, obj.GetOpens(), "getter should return nil when property is nil")
	})

	t.Run("GetOpens_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowReportSummary
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetOpens() // Should return zero value
	})

	t.Run("GetSubscriberClicks", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowReportSummary{}
		var expected *int
		obj.SubscriberClicks = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetSubscriberClicks(), "getter should return the property value")
	})

	t.Run("GetSubscriberClicks_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowReportSummary{}
		obj.SubscriberClicks = nil

		// Act & Assert
		assert.Nil(t, obj.GetSubscriberClicks(), "getter should return nil when property is nil")
	})

	t.Run("GetSubscriberClicks_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowReportSummary
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetSubscriberClicks() // Should return zero value
	})

	t.Run("GetUniqueOpens", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowReportSummary{}
		var expected *int
		obj.UniqueOpens = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetUniqueOpens(), "getter should return the property value")
	})

	t.Run("GetUniqueOpens_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowReportSummary{}
		obj.UniqueOpens = nil

		// Act & Assert
		assert.Nil(t, obj.GetUniqueOpens(), "getter should return nil when property is nil")
	})

	t.Run("GetUniqueOpens_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowReportSummary
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetUniqueOpens() // Should return zero value
	})

}

func TestSettersMarkExplicitAutomationWorkflowReportSummary(t *testing.T) {
	t.Run("SetClickRate_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowReportSummary{}
		var fernTestValueClickRate *float64

		// Act
		obj.SetClickRate(fernTestValueClickRate)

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

	t.Run("SetClicks_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowReportSummary{}
		var fernTestValueClicks *int

		// Act
		obj.SetClicks(fernTestValueClicks)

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

	t.Run("SetOpenRate_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowReportSummary{}
		var fernTestValueOpenRate *float64

		// Act
		obj.SetOpenRate(fernTestValueOpenRate)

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

	t.Run("SetOpens_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowReportSummary{}
		var fernTestValueOpens *int

		// Act
		obj.SetOpens(fernTestValueOpens)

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

	t.Run("SetSubscriberClicks_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowReportSummary{}
		var fernTestValueSubscriberClicks *int

		// Act
		obj.SetSubscriberClicks(fernTestValueSubscriberClicks)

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

	t.Run("SetUniqueOpens_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowReportSummary{}
		var fernTestValueUniqueOpens *int

		// Act
		obj.SetUniqueOpens(fernTestValueUniqueOpens)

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

func TestSettersAutomationWorkflowSettings(t *testing.T) {
	t.Run("SetAuthenticate", func(t *testing.T) {
		obj := &AutomationWorkflowSettings{}
		var fernTestValueAuthenticate *bool
		obj.SetAuthenticate(fernTestValueAuthenticate)
		assert.Equal(t, fernTestValueAuthenticate, obj.Authenticate)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetAutoFooter", func(t *testing.T) {
		obj := &AutomationWorkflowSettings{}
		var fernTestValueAutoFooter *bool
		obj.SetAutoFooter(fernTestValueAutoFooter)
		assert.Equal(t, fernTestValueAutoFooter, obj.AutoFooter)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetFromName", func(t *testing.T) {
		obj := &AutomationWorkflowSettings{}
		var fernTestValueFromName *string
		obj.SetFromName(fernTestValueFromName)
		assert.Equal(t, fernTestValueFromName, obj.FromName)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetInlineCSS", func(t *testing.T) {
		obj := &AutomationWorkflowSettings{}
		var fernTestValueInlineCSS *bool
		obj.SetInlineCSS(fernTestValueInlineCSS)
		assert.Equal(t, fernTestValueInlineCSS, obj.InlineCSS)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetReplyTo", func(t *testing.T) {
		obj := &AutomationWorkflowSettings{}
		var fernTestValueReplyTo *string
		obj.SetReplyTo(fernTestValueReplyTo)
		assert.Equal(t, fernTestValueReplyTo, obj.ReplyTo)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetTitle", func(t *testing.T) {
		obj := &AutomationWorkflowSettings{}
		var fernTestValueTitle *string
		obj.SetTitle(fernTestValueTitle)
		assert.Equal(t, fernTestValueTitle, obj.Title)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetToName", func(t *testing.T) {
		obj := &AutomationWorkflowSettings{}
		var fernTestValueToName *string
		obj.SetToName(fernTestValueToName)
		assert.Equal(t, fernTestValueToName, obj.ToName)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetUseConversation", func(t *testing.T) {
		obj := &AutomationWorkflowSettings{}
		var fernTestValueUseConversation *bool
		obj.SetUseConversation(fernTestValueUseConversation)
		assert.Equal(t, fernTestValueUseConversation, obj.UseConversation)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersAutomationWorkflowSettings(t *testing.T) {
	t.Run("GetAuthenticate", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowSettings{}
		var expected *bool
		obj.Authenticate = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetAuthenticate(), "getter should return the property value")
	})

	t.Run("GetAuthenticate_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowSettings{}
		obj.Authenticate = nil

		// Act & Assert
		assert.Nil(t, obj.GetAuthenticate(), "getter should return nil when property is nil")
	})

	t.Run("GetAuthenticate_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetAuthenticate() // Should return zero value
	})

	t.Run("GetAutoFooter", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowSettings{}
		var expected *bool
		obj.AutoFooter = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetAutoFooter(), "getter should return the property value")
	})

	t.Run("GetAutoFooter_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowSettings{}
		obj.AutoFooter = nil

		// Act & Assert
		assert.Nil(t, obj.GetAutoFooter(), "getter should return nil when property is nil")
	})

	t.Run("GetAutoFooter_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetAutoFooter() // Should return zero value
	})

	t.Run("GetFromName", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowSettings{}
		var expected *string
		obj.FromName = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetFromName(), "getter should return the property value")
	})

	t.Run("GetFromName_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowSettings{}
		obj.FromName = nil

		// Act & Assert
		assert.Nil(t, obj.GetFromName(), "getter should return nil when property is nil")
	})

	t.Run("GetFromName_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowSettings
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
		obj := &AutomationWorkflowSettings{}
		var expected *bool
		obj.InlineCSS = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetInlineCSS(), "getter should return the property value")
	})

	t.Run("GetInlineCSS_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowSettings{}
		obj.InlineCSS = nil

		// Act & Assert
		assert.Nil(t, obj.GetInlineCSS(), "getter should return nil when property is nil")
	})

	t.Run("GetInlineCSS_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetInlineCSS() // Should return zero value
	})

	t.Run("GetReplyTo", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowSettings{}
		var expected *string
		obj.ReplyTo = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetReplyTo(), "getter should return the property value")
	})

	t.Run("GetReplyTo_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowSettings{}
		obj.ReplyTo = nil

		// Act & Assert
		assert.Nil(t, obj.GetReplyTo(), "getter should return nil when property is nil")
	})

	t.Run("GetReplyTo_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetReplyTo() // Should return zero value
	})

	t.Run("GetTitle", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowSettings{}
		var expected *string
		obj.Title = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetTitle(), "getter should return the property value")
	})

	t.Run("GetTitle_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowSettings{}
		obj.Title = nil

		// Act & Assert
		assert.Nil(t, obj.GetTitle(), "getter should return nil when property is nil")
	})

	t.Run("GetTitle_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowSettings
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
		obj := &AutomationWorkflowSettings{}
		var expected *string
		obj.ToName = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetToName(), "getter should return the property value")
	})

	t.Run("GetToName_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowSettings{}
		obj.ToName = nil

		// Act & Assert
		assert.Nil(t, obj.GetToName(), "getter should return nil when property is nil")
	})

	t.Run("GetToName_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowSettings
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
		obj := &AutomationWorkflowSettings{}
		var expected *bool
		obj.UseConversation = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetUseConversation(), "getter should return the property value")
	})

	t.Run("GetUseConversation_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowSettings{}
		obj.UseConversation = nil

		// Act & Assert
		assert.Nil(t, obj.GetUseConversation(), "getter should return nil when property is nil")
	})

	t.Run("GetUseConversation_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetUseConversation() // Should return zero value
	})

}

func TestSettersMarkExplicitAutomationWorkflowSettings(t *testing.T) {
	t.Run("SetAuthenticate_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowSettings{}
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

	t.Run("SetAutoFooter_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowSettings{}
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

	t.Run("SetFromName_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowSettings{}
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
		obj := &AutomationWorkflowSettings{}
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

	t.Run("SetReplyTo_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowSettings{}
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

	t.Run("SetTitle_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowSettings{}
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
		obj := &AutomationWorkflowSettings{}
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
		obj := &AutomationWorkflowSettings{}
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

func TestSettersAutomationWorkflowTracking(t *testing.T) {
	t.Run("SetCapsule", func(t *testing.T) {
		obj := &AutomationWorkflowTracking{}
		var fernTestValueCapsule *AutomationWorkflowTrackingCapsule
		obj.SetCapsule(fernTestValueCapsule)
		assert.Equal(t, fernTestValueCapsule, obj.Capsule)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetClicktale", func(t *testing.T) {
		obj := &AutomationWorkflowTracking{}
		var fernTestValueClicktale *string
		obj.SetClicktale(fernTestValueClicktale)
		assert.Equal(t, fernTestValueClicktale, obj.Clicktale)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetEcomm360", func(t *testing.T) {
		obj := &AutomationWorkflowTracking{}
		var fernTestValueEcomm360 *bool
		obj.SetEcomm360(fernTestValueEcomm360)
		assert.Equal(t, fernTestValueEcomm360, obj.Ecomm360)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetGoalTracking", func(t *testing.T) {
		obj := &AutomationWorkflowTracking{}
		var fernTestValueGoalTracking *bool
		obj.SetGoalTracking(fernTestValueGoalTracking)
		assert.Equal(t, fernTestValueGoalTracking, obj.GoalTracking)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetGoogleAnalytics", func(t *testing.T) {
		obj := &AutomationWorkflowTracking{}
		var fernTestValueGoogleAnalytics *string
		obj.SetGoogleAnalytics(fernTestValueGoogleAnalytics)
		assert.Equal(t, fernTestValueGoogleAnalytics, obj.GoogleAnalytics)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetHTMLClicks", func(t *testing.T) {
		obj := &AutomationWorkflowTracking{}
		var fernTestValueHTMLClicks *bool
		obj.SetHTMLClicks(fernTestValueHTMLClicks)
		assert.Equal(t, fernTestValueHTMLClicks, obj.HTMLClicks)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetOpens", func(t *testing.T) {
		obj := &AutomationWorkflowTracking{}
		var fernTestValueOpens *bool
		obj.SetOpens(fernTestValueOpens)
		assert.Equal(t, fernTestValueOpens, obj.Opens)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSalesforce", func(t *testing.T) {
		obj := &AutomationWorkflowTracking{}
		var fernTestValueSalesforce *AutomationWorkflowTrackingSalesforce
		obj.SetSalesforce(fernTestValueSalesforce)
		assert.Equal(t, fernTestValueSalesforce, obj.Salesforce)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetTextClicks", func(t *testing.T) {
		obj := &AutomationWorkflowTracking{}
		var fernTestValueTextClicks *bool
		obj.SetTextClicks(fernTestValueTextClicks)
		assert.Equal(t, fernTestValueTextClicks, obj.TextClicks)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersAutomationWorkflowTracking(t *testing.T) {
	t.Run("GetCapsule", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTracking{}
		var expected *AutomationWorkflowTrackingCapsule
		obj.Capsule = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetCapsule(), "getter should return the property value")
	})

	t.Run("GetCapsule_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTracking{}
		obj.Capsule = nil

		// Act & Assert
		assert.Nil(t, obj.GetCapsule(), "getter should return nil when property is nil")
	})

	t.Run("GetCapsule_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowTracking
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetCapsule() // Should return zero value
	})

	t.Run("GetClicktale", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTracking{}
		var expected *string
		obj.Clicktale = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetClicktale(), "getter should return the property value")
	})

	t.Run("GetClicktale_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTracking{}
		obj.Clicktale = nil

		// Act & Assert
		assert.Nil(t, obj.GetClicktale(), "getter should return nil when property is nil")
	})

	t.Run("GetClicktale_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowTracking
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetClicktale() // Should return zero value
	})

	t.Run("GetEcomm360", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTracking{}
		var expected *bool
		obj.Ecomm360 = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetEcomm360(), "getter should return the property value")
	})

	t.Run("GetEcomm360_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTracking{}
		obj.Ecomm360 = nil

		// Act & Assert
		assert.Nil(t, obj.GetEcomm360(), "getter should return nil when property is nil")
	})

	t.Run("GetEcomm360_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowTracking
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetEcomm360() // Should return zero value
	})

	t.Run("GetGoalTracking", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTracking{}
		var expected *bool
		obj.GoalTracking = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetGoalTracking(), "getter should return the property value")
	})

	t.Run("GetGoalTracking_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTracking{}
		obj.GoalTracking = nil

		// Act & Assert
		assert.Nil(t, obj.GetGoalTracking(), "getter should return nil when property is nil")
	})

	t.Run("GetGoalTracking_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowTracking
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetGoalTracking() // Should return zero value
	})

	t.Run("GetGoogleAnalytics", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTracking{}
		var expected *string
		obj.GoogleAnalytics = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetGoogleAnalytics(), "getter should return the property value")
	})

	t.Run("GetGoogleAnalytics_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTracking{}
		obj.GoogleAnalytics = nil

		// Act & Assert
		assert.Nil(t, obj.GetGoogleAnalytics(), "getter should return nil when property is nil")
	})

	t.Run("GetGoogleAnalytics_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowTracking
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetGoogleAnalytics() // Should return zero value
	})

	t.Run("GetHTMLClicks", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTracking{}
		var expected *bool
		obj.HTMLClicks = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetHTMLClicks(), "getter should return the property value")
	})

	t.Run("GetHTMLClicks_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTracking{}
		obj.HTMLClicks = nil

		// Act & Assert
		assert.Nil(t, obj.GetHTMLClicks(), "getter should return nil when property is nil")
	})

	t.Run("GetHTMLClicks_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowTracking
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetHTMLClicks() // Should return zero value
	})

	t.Run("GetOpens", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTracking{}
		var expected *bool
		obj.Opens = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetOpens(), "getter should return the property value")
	})

	t.Run("GetOpens_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTracking{}
		obj.Opens = nil

		// Act & Assert
		assert.Nil(t, obj.GetOpens(), "getter should return nil when property is nil")
	})

	t.Run("GetOpens_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowTracking
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetOpens() // Should return zero value
	})

	t.Run("GetSalesforce", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTracking{}
		var expected *AutomationWorkflowTrackingSalesforce
		obj.Salesforce = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetSalesforce(), "getter should return the property value")
	})

	t.Run("GetSalesforce_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTracking{}
		obj.Salesforce = nil

		// Act & Assert
		assert.Nil(t, obj.GetSalesforce(), "getter should return nil when property is nil")
	})

	t.Run("GetSalesforce_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowTracking
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetSalesforce() // Should return zero value
	})

	t.Run("GetTextClicks", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTracking{}
		var expected *bool
		obj.TextClicks = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetTextClicks(), "getter should return the property value")
	})

	t.Run("GetTextClicks_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTracking{}
		obj.TextClicks = nil

		// Act & Assert
		assert.Nil(t, obj.GetTextClicks(), "getter should return nil when property is nil")
	})

	t.Run("GetTextClicks_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowTracking
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetTextClicks() // Should return zero value
	})

}

func TestSettersMarkExplicitAutomationWorkflowTracking(t *testing.T) {
	t.Run("SetCapsule_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTracking{}
		var fernTestValueCapsule *AutomationWorkflowTrackingCapsule

		// Act
		obj.SetCapsule(fernTestValueCapsule)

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

	t.Run("SetClicktale_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTracking{}
		var fernTestValueClicktale *string

		// Act
		obj.SetClicktale(fernTestValueClicktale)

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

	t.Run("SetEcomm360_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTracking{}
		var fernTestValueEcomm360 *bool

		// Act
		obj.SetEcomm360(fernTestValueEcomm360)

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

	t.Run("SetGoalTracking_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTracking{}
		var fernTestValueGoalTracking *bool

		// Act
		obj.SetGoalTracking(fernTestValueGoalTracking)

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

	t.Run("SetGoogleAnalytics_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTracking{}
		var fernTestValueGoogleAnalytics *string

		// Act
		obj.SetGoogleAnalytics(fernTestValueGoogleAnalytics)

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

	t.Run("SetHTMLClicks_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTracking{}
		var fernTestValueHTMLClicks *bool

		// Act
		obj.SetHTMLClicks(fernTestValueHTMLClicks)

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

	t.Run("SetOpens_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTracking{}
		var fernTestValueOpens *bool

		// Act
		obj.SetOpens(fernTestValueOpens)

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

	t.Run("SetSalesforce_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTracking{}
		var fernTestValueSalesforce *AutomationWorkflowTrackingSalesforce

		// Act
		obj.SetSalesforce(fernTestValueSalesforce)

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

	t.Run("SetTextClicks_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTracking{}
		var fernTestValueTextClicks *bool

		// Act
		obj.SetTextClicks(fernTestValueTextClicks)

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

func TestSettersAutomationWorkflowTrackingCapsule(t *testing.T) {
	t.Run("SetNotes", func(t *testing.T) {
		obj := &AutomationWorkflowTrackingCapsule{}
		var fernTestValueNotes *bool
		obj.SetNotes(fernTestValueNotes)
		assert.Equal(t, fernTestValueNotes, obj.Notes)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersAutomationWorkflowTrackingCapsule(t *testing.T) {
	t.Run("GetNotes", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTrackingCapsule{}
		var expected *bool
		obj.Notes = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetNotes(), "getter should return the property value")
	})

	t.Run("GetNotes_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTrackingCapsule{}
		obj.Notes = nil

		// Act & Assert
		assert.Nil(t, obj.GetNotes(), "getter should return nil when property is nil")
	})

	t.Run("GetNotes_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowTrackingCapsule
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetNotes() // Should return zero value
	})

}

func TestSettersMarkExplicitAutomationWorkflowTrackingCapsule(t *testing.T) {
	t.Run("SetNotes_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTrackingCapsule{}
		var fernTestValueNotes *bool

		// Act
		obj.SetNotes(fernTestValueNotes)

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

func TestSettersAutomationWorkflowTrackingSalesforce(t *testing.T) {
	t.Run("SetCampaign", func(t *testing.T) {
		obj := &AutomationWorkflowTrackingSalesforce{}
		var fernTestValueCampaign *bool
		obj.SetCampaign(fernTestValueCampaign)
		assert.Equal(t, fernTestValueCampaign, obj.Campaign)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetNotes", func(t *testing.T) {
		obj := &AutomationWorkflowTrackingSalesforce{}
		var fernTestValueNotes *bool
		obj.SetNotes(fernTestValueNotes)
		assert.Equal(t, fernTestValueNotes, obj.Notes)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersAutomationWorkflowTrackingSalesforce(t *testing.T) {
	t.Run("GetCampaign", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTrackingSalesforce{}
		var expected *bool
		obj.Campaign = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetCampaign(), "getter should return the property value")
	})

	t.Run("GetCampaign_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTrackingSalesforce{}
		obj.Campaign = nil

		// Act & Assert
		assert.Nil(t, obj.GetCampaign(), "getter should return nil when property is nil")
	})

	t.Run("GetCampaign_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowTrackingSalesforce
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetCampaign() // Should return zero value
	})

	t.Run("GetNotes", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTrackingSalesforce{}
		var expected *bool
		obj.Notes = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetNotes(), "getter should return the property value")
	})

	t.Run("GetNotes_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTrackingSalesforce{}
		obj.Notes = nil

		// Act & Assert
		assert.Nil(t, obj.GetNotes(), "getter should return nil when property is nil")
	})

	t.Run("GetNotes_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowTrackingSalesforce
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetNotes() // Should return zero value
	})

}

func TestSettersMarkExplicitAutomationWorkflowTrackingSalesforce(t *testing.T) {
	t.Run("SetCampaign_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTrackingSalesforce{}
		var fernTestValueCampaign *bool

		// Act
		obj.SetCampaign(fernTestValueCampaign)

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

	t.Run("SetNotes_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTrackingSalesforce{}
		var fernTestValueNotes *bool

		// Act
		obj.SetNotes(fernTestValueNotes)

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

func TestSettersAutomationWorkflowTriggerSettings(t *testing.T) {
	t.Run("SetRuntime", func(t *testing.T) {
		obj := &AutomationWorkflowTriggerSettings{}
		var fernTestValueRuntime *AutomationWorkflowTriggerSettingsRuntime
		obj.SetRuntime(fernTestValueRuntime)
		assert.Equal(t, fernTestValueRuntime, obj.Runtime)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetWorkflowEmailsCount", func(t *testing.T) {
		obj := &AutomationWorkflowTriggerSettings{}
		var fernTestValueWorkflowEmailsCount *int
		obj.SetWorkflowEmailsCount(fernTestValueWorkflowEmailsCount)
		assert.Equal(t, fernTestValueWorkflowEmailsCount, obj.WorkflowEmailsCount)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetWorkflowTitle", func(t *testing.T) {
		obj := &AutomationWorkflowTriggerSettings{}
		var fernTestValueWorkflowTitle *string
		obj.SetWorkflowTitle(fernTestValueWorkflowTitle)
		assert.Equal(t, fernTestValueWorkflowTitle, obj.WorkflowTitle)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetWorkflowType", func(t *testing.T) {
		obj := &AutomationWorkflowTriggerSettings{}
		var fernTestValueWorkflowType AutomationWorkflowTriggerSettingsWorkflowType
		obj.SetWorkflowType(fernTestValueWorkflowType)
		assert.Equal(t, fernTestValueWorkflowType, obj.WorkflowType)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersAutomationWorkflowTriggerSettings(t *testing.T) {
	t.Run("GetRuntime", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTriggerSettings{}
		var expected *AutomationWorkflowTriggerSettingsRuntime
		obj.Runtime = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetRuntime(), "getter should return the property value")
	})

	t.Run("GetRuntime_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTriggerSettings{}
		obj.Runtime = nil

		// Act & Assert
		assert.Nil(t, obj.GetRuntime(), "getter should return nil when property is nil")
	})

	t.Run("GetRuntime_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowTriggerSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetRuntime() // Should return zero value
	})

	t.Run("GetWorkflowEmailsCount", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTriggerSettings{}
		var expected *int
		obj.WorkflowEmailsCount = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetWorkflowEmailsCount(), "getter should return the property value")
	})

	t.Run("GetWorkflowEmailsCount_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTriggerSettings{}
		obj.WorkflowEmailsCount = nil

		// Act & Assert
		assert.Nil(t, obj.GetWorkflowEmailsCount(), "getter should return nil when property is nil")
	})

	t.Run("GetWorkflowEmailsCount_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowTriggerSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetWorkflowEmailsCount() // Should return zero value
	})

	t.Run("GetWorkflowTitle", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTriggerSettings{}
		var expected *string
		obj.WorkflowTitle = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetWorkflowTitle(), "getter should return the property value")
	})

	t.Run("GetWorkflowTitle_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTriggerSettings{}
		obj.WorkflowTitle = nil

		// Act & Assert
		assert.Nil(t, obj.GetWorkflowTitle(), "getter should return nil when property is nil")
	})

	t.Run("GetWorkflowTitle_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowTriggerSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetWorkflowTitle() // Should return zero value
	})

	t.Run("GetWorkflowType", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTriggerSettings{}
		var expected AutomationWorkflowTriggerSettingsWorkflowType
		obj.WorkflowType = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetWorkflowType(), "getter should return the property value")
	})

	t.Run("GetWorkflowType_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowTriggerSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetWorkflowType() // Should return zero value
	})

}

func TestSettersMarkExplicitAutomationWorkflowTriggerSettings(t *testing.T) {
	t.Run("SetRuntime_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTriggerSettings{}
		var fernTestValueRuntime *AutomationWorkflowTriggerSettingsRuntime

		// Act
		obj.SetRuntime(fernTestValueRuntime)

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

	t.Run("SetWorkflowEmailsCount_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTriggerSettings{}
		var fernTestValueWorkflowEmailsCount *int

		// Act
		obj.SetWorkflowEmailsCount(fernTestValueWorkflowEmailsCount)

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

	t.Run("SetWorkflowTitle_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTriggerSettings{}
		var fernTestValueWorkflowTitle *string

		// Act
		obj.SetWorkflowTitle(fernTestValueWorkflowTitle)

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

	t.Run("SetWorkflowType_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTriggerSettings{}
		var fernTestValueWorkflowType AutomationWorkflowTriggerSettingsWorkflowType

		// Act
		obj.SetWorkflowType(fernTestValueWorkflowType)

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

func TestSettersAutomationWorkflowTriggerSettingsRuntime(t *testing.T) {
	t.Run("SetDays", func(t *testing.T) {
		obj := &AutomationWorkflowTriggerSettingsRuntime{}
		var fernTestValueDays []AutomationWorkflowTriggerSettingsRuntimeDaysItem
		obj.SetDays(fernTestValueDays)
		assert.Equal(t, fernTestValueDays, obj.Days)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetHours", func(t *testing.T) {
		obj := &AutomationWorkflowTriggerSettingsRuntime{}
		var fernTestValueHours *AutomationWorkflowTriggerSettingsRuntimeHours
		obj.SetHours(fernTestValueHours)
		assert.Equal(t, fernTestValueHours, obj.Hours)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersAutomationWorkflowTriggerSettingsRuntime(t *testing.T) {
	t.Run("GetDays", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTriggerSettingsRuntime{}
		var expected []AutomationWorkflowTriggerSettingsRuntimeDaysItem
		obj.Days = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetDays(), "getter should return the property value")
	})

	t.Run("GetDays_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTriggerSettingsRuntime{}
		obj.Days = nil

		// Act & Assert
		assert.Nil(t, obj.GetDays(), "getter should return nil when property is nil")
	})

	t.Run("GetDays_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowTriggerSettingsRuntime
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetDays() // Should return zero value
	})

	t.Run("GetHours", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTriggerSettingsRuntime{}
		var expected *AutomationWorkflowTriggerSettingsRuntimeHours
		obj.Hours = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetHours(), "getter should return the property value")
	})

	t.Run("GetHours_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTriggerSettingsRuntime{}
		obj.Hours = nil

		// Act & Assert
		assert.Nil(t, obj.GetHours(), "getter should return nil when property is nil")
	})

	t.Run("GetHours_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowTriggerSettingsRuntime
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetHours() // Should return zero value
	})

}

func TestSettersMarkExplicitAutomationWorkflowTriggerSettingsRuntime(t *testing.T) {
	t.Run("SetDays_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTriggerSettingsRuntime{}
		var fernTestValueDays []AutomationWorkflowTriggerSettingsRuntimeDaysItem

		// Act
		obj.SetDays(fernTestValueDays)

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

	t.Run("SetHours_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTriggerSettingsRuntime{}
		var fernTestValueHours *AutomationWorkflowTriggerSettingsRuntimeHours

		// Act
		obj.SetHours(fernTestValueHours)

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

func TestSettersAutomationWorkflowTriggerSettingsRuntimeHours(t *testing.T) {
	t.Run("SetType", func(t *testing.T) {
		obj := &AutomationWorkflowTriggerSettingsRuntimeHours{}
		var fernTestValueType AutomationWorkflowTriggerSettingsRuntimeHoursType
		obj.SetType(fernTestValueType)
		assert.Equal(t, fernTestValueType, obj.Type)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersAutomationWorkflowTriggerSettingsRuntimeHours(t *testing.T) {
	t.Run("GetType", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTriggerSettingsRuntimeHours{}
		var expected AutomationWorkflowTriggerSettingsRuntimeHoursType
		obj.Type = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetType(), "getter should return the property value")
	})

	t.Run("GetType_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowTriggerSettingsRuntimeHours
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetType() // Should return zero value
	})

}

func TestSettersMarkExplicitAutomationWorkflowTriggerSettingsRuntimeHours(t *testing.T) {
	t.Run("SetType_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTriggerSettingsRuntimeHours{}
		var fernTestValueType AutomationWorkflowTriggerSettingsRuntimeHoursType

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

func TestSettersSubscriberInAutomationQueue(t *testing.T) {
	t.Run("SetLinks", func(t *testing.T) {
		obj := &SubscriberInAutomationQueue{}
		var fernTestValueLinks [][]*SubscriberInAutomationQueueLinksItemItem
		obj.SetLinks(fernTestValueLinks)
		assert.Equal(t, fernTestValueLinks, obj.Links)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetEmailAddress", func(t *testing.T) {
		obj := &SubscriberInAutomationQueue{}
		var fernTestValueEmailAddress *string
		obj.SetEmailAddress(fernTestValueEmailAddress)
		assert.Equal(t, fernTestValueEmailAddress, obj.EmailAddress)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetEmailID", func(t *testing.T) {
		obj := &SubscriberInAutomationQueue{}
		var fernTestValueEmailID *string
		obj.SetEmailID(fernTestValueEmailID)
		assert.Equal(t, fernTestValueEmailID, obj.EmailID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetID", func(t *testing.T) {
		obj := &SubscriberInAutomationQueue{}
		var fernTestValueID *string
		obj.SetID(fernTestValueID)
		assert.Equal(t, fernTestValueID, obj.ID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetListID", func(t *testing.T) {
		obj := &SubscriberInAutomationQueue{}
		var fernTestValueListID *string
		obj.SetListID(fernTestValueListID)
		assert.Equal(t, fernTestValueListID, obj.ListID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetListIsActive", func(t *testing.T) {
		obj := &SubscriberInAutomationQueue{}
		var fernTestValueListIsActive *bool
		obj.SetListIsActive(fernTestValueListIsActive)
		assert.Equal(t, fernTestValueListIsActive, obj.ListIsActive)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetNextSend", func(t *testing.T) {
		obj := &SubscriberInAutomationQueue{}
		var fernTestValueNextSend *time.Time
		obj.SetNextSend(fernTestValueNextSend)
		assert.Equal(t, fernTestValueNextSend, obj.NextSend)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetWorkflowID", func(t *testing.T) {
		obj := &SubscriberInAutomationQueue{}
		var fernTestValueWorkflowID *string
		obj.SetWorkflowID(fernTestValueWorkflowID)
		assert.Equal(t, fernTestValueWorkflowID, obj.WorkflowID)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersSubscriberInAutomationQueue(t *testing.T) {
	t.Run("GetLinks", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberInAutomationQueue{}
		var expected [][]*SubscriberInAutomationQueueLinksItemItem
		obj.Links = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetLinks(), "getter should return the property value")
	})

	t.Run("GetLinks_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberInAutomationQueue{}
		obj.Links = nil

		// Act & Assert
		assert.Nil(t, obj.GetLinks(), "getter should return nil when property is nil")
	})

	t.Run("GetLinks_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *SubscriberInAutomationQueue
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetLinks() // Should return zero value
	})

	t.Run("GetEmailAddress", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberInAutomationQueue{}
		var expected *string
		obj.EmailAddress = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetEmailAddress(), "getter should return the property value")
	})

	t.Run("GetEmailAddress_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberInAutomationQueue{}
		obj.EmailAddress = nil

		// Act & Assert
		assert.Nil(t, obj.GetEmailAddress(), "getter should return nil when property is nil")
	})

	t.Run("GetEmailAddress_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *SubscriberInAutomationQueue
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetEmailAddress() // Should return zero value
	})

	t.Run("GetEmailID", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberInAutomationQueue{}
		var expected *string
		obj.EmailID = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetEmailID(), "getter should return the property value")
	})

	t.Run("GetEmailID_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberInAutomationQueue{}
		obj.EmailID = nil

		// Act & Assert
		assert.Nil(t, obj.GetEmailID(), "getter should return nil when property is nil")
	})

	t.Run("GetEmailID_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *SubscriberInAutomationQueue
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetEmailID() // Should return zero value
	})

	t.Run("GetID", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberInAutomationQueue{}
		var expected *string
		obj.ID = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetID(), "getter should return the property value")
	})

	t.Run("GetID_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberInAutomationQueue{}
		obj.ID = nil

		// Act & Assert
		assert.Nil(t, obj.GetID(), "getter should return nil when property is nil")
	})

	t.Run("GetID_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *SubscriberInAutomationQueue
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetID() // Should return zero value
	})

	t.Run("GetListID", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberInAutomationQueue{}
		var expected *string
		obj.ListID = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetListID(), "getter should return the property value")
	})

	t.Run("GetListID_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberInAutomationQueue{}
		obj.ListID = nil

		// Act & Assert
		assert.Nil(t, obj.GetListID(), "getter should return nil when property is nil")
	})

	t.Run("GetListID_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *SubscriberInAutomationQueue
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetListID() // Should return zero value
	})

	t.Run("GetListIsActive", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberInAutomationQueue{}
		var expected *bool
		obj.ListIsActive = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetListIsActive(), "getter should return the property value")
	})

	t.Run("GetListIsActive_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberInAutomationQueue{}
		obj.ListIsActive = nil

		// Act & Assert
		assert.Nil(t, obj.GetListIsActive(), "getter should return nil when property is nil")
	})

	t.Run("GetListIsActive_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *SubscriberInAutomationQueue
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetListIsActive() // Should return zero value
	})

	t.Run("GetNextSend", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberInAutomationQueue{}
		var expected *time.Time
		obj.NextSend = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetNextSend(), "getter should return the property value")
	})

	t.Run("GetNextSend_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberInAutomationQueue{}
		obj.NextSend = nil

		// Act & Assert
		assert.Nil(t, obj.GetNextSend(), "getter should return nil when property is nil")
	})

	t.Run("GetNextSend_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *SubscriberInAutomationQueue
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetNextSend() // Should return zero value
	})

	t.Run("GetWorkflowID", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberInAutomationQueue{}
		var expected *string
		obj.WorkflowID = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetWorkflowID(), "getter should return the property value")
	})

	t.Run("GetWorkflowID_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberInAutomationQueue{}
		obj.WorkflowID = nil

		// Act & Assert
		assert.Nil(t, obj.GetWorkflowID(), "getter should return nil when property is nil")
	})

	t.Run("GetWorkflowID_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *SubscriberInAutomationQueue
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetWorkflowID() // Should return zero value
	})

}

func TestSettersMarkExplicitSubscriberInAutomationQueue(t *testing.T) {
	t.Run("SetLinks_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberInAutomationQueue{}
		var fernTestValueLinks [][]*SubscriberInAutomationQueueLinksItemItem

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

	t.Run("SetEmailAddress_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberInAutomationQueue{}
		var fernTestValueEmailAddress *string

		// Act
		obj.SetEmailAddress(fernTestValueEmailAddress)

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

	t.Run("SetEmailID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberInAutomationQueue{}
		var fernTestValueEmailID *string

		// Act
		obj.SetEmailID(fernTestValueEmailID)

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
		obj := &SubscriberInAutomationQueue{}
		var fernTestValueID *string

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

	t.Run("SetListID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberInAutomationQueue{}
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

	t.Run("SetListIsActive_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberInAutomationQueue{}
		var fernTestValueListIsActive *bool

		// Act
		obj.SetListIsActive(fernTestValueListIsActive)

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

	t.Run("SetNextSend_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberInAutomationQueue{}
		var fernTestValueNextSend *time.Time

		// Act
		obj.SetNextSend(fernTestValueNextSend)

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

	t.Run("SetWorkflowID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberInAutomationQueue{}
		var fernTestValueWorkflowID *string

		// Act
		obj.SetWorkflowID(fernTestValueWorkflowID)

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

func TestSettersSubscriberInAutomationQueueLinksItemItem(t *testing.T) {
	t.Run("SetHref", func(t *testing.T) {
		obj := &SubscriberInAutomationQueueLinksItemItem{}
		var fernTestValueHref *string
		obj.SetHref(fernTestValueHref)
		assert.Equal(t, fernTestValueHref, obj.Href)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetMethod", func(t *testing.T) {
		obj := &SubscriberInAutomationQueueLinksItemItem{}
		var fernTestValueMethod *SubscriberInAutomationQueueLinksItemItemMethod
		obj.SetMethod(fernTestValueMethod)
		assert.Equal(t, fernTestValueMethod, obj.Method)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetRel", func(t *testing.T) {
		obj := &SubscriberInAutomationQueueLinksItemItem{}
		var fernTestValueRel *string
		obj.SetRel(fernTestValueRel)
		assert.Equal(t, fernTestValueRel, obj.Rel)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSchema", func(t *testing.T) {
		obj := &SubscriberInAutomationQueueLinksItemItem{}
		var fernTestValueSchema *string
		obj.SetSchema(fernTestValueSchema)
		assert.Equal(t, fernTestValueSchema, obj.Schema)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetTargetSchema", func(t *testing.T) {
		obj := &SubscriberInAutomationQueueLinksItemItem{}
		var fernTestValueTargetSchema *string
		obj.SetTargetSchema(fernTestValueTargetSchema)
		assert.Equal(t, fernTestValueTargetSchema, obj.TargetSchema)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersSubscriberInAutomationQueueLinksItemItem(t *testing.T) {
	t.Run("GetHref", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberInAutomationQueueLinksItemItem{}
		var expected *string
		obj.Href = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetHref(), "getter should return the property value")
	})

	t.Run("GetHref_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberInAutomationQueueLinksItemItem{}
		obj.Href = nil

		// Act & Assert
		assert.Nil(t, obj.GetHref(), "getter should return nil when property is nil")
	})

	t.Run("GetHref_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *SubscriberInAutomationQueueLinksItemItem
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
		obj := &SubscriberInAutomationQueueLinksItemItem{}
		var expected *SubscriberInAutomationQueueLinksItemItemMethod
		obj.Method = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetMethod(), "getter should return the property value")
	})

	t.Run("GetMethod_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberInAutomationQueueLinksItemItem{}
		obj.Method = nil

		// Act & Assert
		assert.Nil(t, obj.GetMethod(), "getter should return nil when property is nil")
	})

	t.Run("GetMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *SubscriberInAutomationQueueLinksItemItem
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
		obj := &SubscriberInAutomationQueueLinksItemItem{}
		var expected *string
		obj.Rel = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetRel(), "getter should return the property value")
	})

	t.Run("GetRel_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberInAutomationQueueLinksItemItem{}
		obj.Rel = nil

		// Act & Assert
		assert.Nil(t, obj.GetRel(), "getter should return nil when property is nil")
	})

	t.Run("GetRel_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *SubscriberInAutomationQueueLinksItemItem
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
		obj := &SubscriberInAutomationQueueLinksItemItem{}
		var expected *string
		obj.Schema = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetSchema(), "getter should return the property value")
	})

	t.Run("GetSchema_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberInAutomationQueueLinksItemItem{}
		obj.Schema = nil

		// Act & Assert
		assert.Nil(t, obj.GetSchema(), "getter should return nil when property is nil")
	})

	t.Run("GetSchema_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *SubscriberInAutomationQueueLinksItemItem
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
		obj := &SubscriberInAutomationQueueLinksItemItem{}
		var expected *string
		obj.TargetSchema = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetTargetSchema(), "getter should return the property value")
	})

	t.Run("GetTargetSchema_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberInAutomationQueueLinksItemItem{}
		obj.TargetSchema = nil

		// Act & Assert
		assert.Nil(t, obj.GetTargetSchema(), "getter should return nil when property is nil")
	})

	t.Run("GetTargetSchema_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *SubscriberInAutomationQueueLinksItemItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetTargetSchema() // Should return zero value
	})

}

func TestSettersMarkExplicitSubscriberInAutomationQueueLinksItemItem(t *testing.T) {
	t.Run("SetHref_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberInAutomationQueueLinksItemItem{}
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
		obj := &SubscriberInAutomationQueueLinksItemItem{}
		var fernTestValueMethod *SubscriberInAutomationQueueLinksItemItemMethod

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
		obj := &SubscriberInAutomationQueueLinksItemItem{}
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
		obj := &SubscriberInAutomationQueueLinksItemItem{}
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
		obj := &SubscriberInAutomationQueueLinksItemItem{}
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

func TestSettersSubscriberRemovedFromAutomationWorkflow(t *testing.T) {
	t.Run("SetLinks", func(t *testing.T) {
		obj := &SubscriberRemovedFromAutomationWorkflow{}
		var fernTestValueLinks [][]*SubscriberRemovedFromAutomationWorkflowLinksItemItem
		obj.SetLinks(fernTestValueLinks)
		assert.Equal(t, fernTestValueLinks, obj.Links)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetEmailAddress", func(t *testing.T) {
		obj := &SubscriberRemovedFromAutomationWorkflow{}
		var fernTestValueEmailAddress *string
		obj.SetEmailAddress(fernTestValueEmailAddress)
		assert.Equal(t, fernTestValueEmailAddress, obj.EmailAddress)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetID", func(t *testing.T) {
		obj := &SubscriberRemovedFromAutomationWorkflow{}
		var fernTestValueID *string
		obj.SetID(fernTestValueID)
		assert.Equal(t, fernTestValueID, obj.ID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetListID", func(t *testing.T) {
		obj := &SubscriberRemovedFromAutomationWorkflow{}
		var fernTestValueListID *string
		obj.SetListID(fernTestValueListID)
		assert.Equal(t, fernTestValueListID, obj.ListID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetWorkflowID", func(t *testing.T) {
		obj := &SubscriberRemovedFromAutomationWorkflow{}
		var fernTestValueWorkflowID *string
		obj.SetWorkflowID(fernTestValueWorkflowID)
		assert.Equal(t, fernTestValueWorkflowID, obj.WorkflowID)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersSubscriberRemovedFromAutomationWorkflow(t *testing.T) {
	t.Run("GetLinks", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberRemovedFromAutomationWorkflow{}
		var expected [][]*SubscriberRemovedFromAutomationWorkflowLinksItemItem
		obj.Links = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetLinks(), "getter should return the property value")
	})

	t.Run("GetLinks_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberRemovedFromAutomationWorkflow{}
		obj.Links = nil

		// Act & Assert
		assert.Nil(t, obj.GetLinks(), "getter should return nil when property is nil")
	})

	t.Run("GetLinks_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *SubscriberRemovedFromAutomationWorkflow
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetLinks() // Should return zero value
	})

	t.Run("GetEmailAddress", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberRemovedFromAutomationWorkflow{}
		var expected *string
		obj.EmailAddress = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetEmailAddress(), "getter should return the property value")
	})

	t.Run("GetEmailAddress_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberRemovedFromAutomationWorkflow{}
		obj.EmailAddress = nil

		// Act & Assert
		assert.Nil(t, obj.GetEmailAddress(), "getter should return nil when property is nil")
	})

	t.Run("GetEmailAddress_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *SubscriberRemovedFromAutomationWorkflow
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetEmailAddress() // Should return zero value
	})

	t.Run("GetID", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberRemovedFromAutomationWorkflow{}
		var expected *string
		obj.ID = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetID(), "getter should return the property value")
	})

	t.Run("GetID_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberRemovedFromAutomationWorkflow{}
		obj.ID = nil

		// Act & Assert
		assert.Nil(t, obj.GetID(), "getter should return nil when property is nil")
	})

	t.Run("GetID_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *SubscriberRemovedFromAutomationWorkflow
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetID() // Should return zero value
	})

	t.Run("GetListID", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberRemovedFromAutomationWorkflow{}
		var expected *string
		obj.ListID = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetListID(), "getter should return the property value")
	})

	t.Run("GetListID_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberRemovedFromAutomationWorkflow{}
		obj.ListID = nil

		// Act & Assert
		assert.Nil(t, obj.GetListID(), "getter should return nil when property is nil")
	})

	t.Run("GetListID_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *SubscriberRemovedFromAutomationWorkflow
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetListID() // Should return zero value
	})

	t.Run("GetWorkflowID", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberRemovedFromAutomationWorkflow{}
		var expected *string
		obj.WorkflowID = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetWorkflowID(), "getter should return the property value")
	})

	t.Run("GetWorkflowID_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberRemovedFromAutomationWorkflow{}
		obj.WorkflowID = nil

		// Act & Assert
		assert.Nil(t, obj.GetWorkflowID(), "getter should return nil when property is nil")
	})

	t.Run("GetWorkflowID_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *SubscriberRemovedFromAutomationWorkflow
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetWorkflowID() // Should return zero value
	})

}

func TestSettersMarkExplicitSubscriberRemovedFromAutomationWorkflow(t *testing.T) {
	t.Run("SetLinks_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberRemovedFromAutomationWorkflow{}
		var fernTestValueLinks [][]*SubscriberRemovedFromAutomationWorkflowLinksItemItem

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

	t.Run("SetEmailAddress_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberRemovedFromAutomationWorkflow{}
		var fernTestValueEmailAddress *string

		// Act
		obj.SetEmailAddress(fernTestValueEmailAddress)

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
		obj := &SubscriberRemovedFromAutomationWorkflow{}
		var fernTestValueID *string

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

	t.Run("SetListID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberRemovedFromAutomationWorkflow{}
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

	t.Run("SetWorkflowID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberRemovedFromAutomationWorkflow{}
		var fernTestValueWorkflowID *string

		// Act
		obj.SetWorkflowID(fernTestValueWorkflowID)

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

func TestSettersSubscriberRemovedFromAutomationWorkflowLinksItemItem(t *testing.T) {
	t.Run("SetHref", func(t *testing.T) {
		obj := &SubscriberRemovedFromAutomationWorkflowLinksItemItem{}
		var fernTestValueHref *string
		obj.SetHref(fernTestValueHref)
		assert.Equal(t, fernTestValueHref, obj.Href)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetMethod", func(t *testing.T) {
		obj := &SubscriberRemovedFromAutomationWorkflowLinksItemItem{}
		var fernTestValueMethod *SubscriberRemovedFromAutomationWorkflowLinksItemItemMethod
		obj.SetMethod(fernTestValueMethod)
		assert.Equal(t, fernTestValueMethod, obj.Method)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetRel", func(t *testing.T) {
		obj := &SubscriberRemovedFromAutomationWorkflowLinksItemItem{}
		var fernTestValueRel *string
		obj.SetRel(fernTestValueRel)
		assert.Equal(t, fernTestValueRel, obj.Rel)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSchema", func(t *testing.T) {
		obj := &SubscriberRemovedFromAutomationWorkflowLinksItemItem{}
		var fernTestValueSchema *string
		obj.SetSchema(fernTestValueSchema)
		assert.Equal(t, fernTestValueSchema, obj.Schema)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetTargetSchema", func(t *testing.T) {
		obj := &SubscriberRemovedFromAutomationWorkflowLinksItemItem{}
		var fernTestValueTargetSchema *string
		obj.SetTargetSchema(fernTestValueTargetSchema)
		assert.Equal(t, fernTestValueTargetSchema, obj.TargetSchema)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersSubscriberRemovedFromAutomationWorkflowLinksItemItem(t *testing.T) {
	t.Run("GetHref", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberRemovedFromAutomationWorkflowLinksItemItem{}
		var expected *string
		obj.Href = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetHref(), "getter should return the property value")
	})

	t.Run("GetHref_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberRemovedFromAutomationWorkflowLinksItemItem{}
		obj.Href = nil

		// Act & Assert
		assert.Nil(t, obj.GetHref(), "getter should return nil when property is nil")
	})

	t.Run("GetHref_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *SubscriberRemovedFromAutomationWorkflowLinksItemItem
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
		obj := &SubscriberRemovedFromAutomationWorkflowLinksItemItem{}
		var expected *SubscriberRemovedFromAutomationWorkflowLinksItemItemMethod
		obj.Method = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetMethod(), "getter should return the property value")
	})

	t.Run("GetMethod_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberRemovedFromAutomationWorkflowLinksItemItem{}
		obj.Method = nil

		// Act & Assert
		assert.Nil(t, obj.GetMethod(), "getter should return nil when property is nil")
	})

	t.Run("GetMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *SubscriberRemovedFromAutomationWorkflowLinksItemItem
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
		obj := &SubscriberRemovedFromAutomationWorkflowLinksItemItem{}
		var expected *string
		obj.Rel = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetRel(), "getter should return the property value")
	})

	t.Run("GetRel_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberRemovedFromAutomationWorkflowLinksItemItem{}
		obj.Rel = nil

		// Act & Assert
		assert.Nil(t, obj.GetRel(), "getter should return nil when property is nil")
	})

	t.Run("GetRel_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *SubscriberRemovedFromAutomationWorkflowLinksItemItem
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
		obj := &SubscriberRemovedFromAutomationWorkflowLinksItemItem{}
		var expected *string
		obj.Schema = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetSchema(), "getter should return the property value")
	})

	t.Run("GetSchema_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberRemovedFromAutomationWorkflowLinksItemItem{}
		obj.Schema = nil

		// Act & Assert
		assert.Nil(t, obj.GetSchema(), "getter should return nil when property is nil")
	})

	t.Run("GetSchema_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *SubscriberRemovedFromAutomationWorkflowLinksItemItem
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
		obj := &SubscriberRemovedFromAutomationWorkflowLinksItemItem{}
		var expected *string
		obj.TargetSchema = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetTargetSchema(), "getter should return the property value")
	})

	t.Run("GetTargetSchema_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberRemovedFromAutomationWorkflowLinksItemItem{}
		obj.TargetSchema = nil

		// Act & Assert
		assert.Nil(t, obj.GetTargetSchema(), "getter should return nil when property is nil")
	})

	t.Run("GetTargetSchema_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *SubscriberRemovedFromAutomationWorkflowLinksItemItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetTargetSchema() // Should return zero value
	})

}

func TestSettersMarkExplicitSubscriberRemovedFromAutomationWorkflowLinksItemItem(t *testing.T) {
	t.Run("SetHref_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberRemovedFromAutomationWorkflowLinksItemItem{}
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
		obj := &SubscriberRemovedFromAutomationWorkflowLinksItemItem{}
		var fernTestValueMethod *SubscriberRemovedFromAutomationWorkflowLinksItemItemMethod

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
		obj := &SubscriberRemovedFromAutomationWorkflowLinksItemItem{}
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
		obj := &SubscriberRemovedFromAutomationWorkflowLinksItemItem{}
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
		obj := &SubscriberRemovedFromAutomationWorkflowLinksItemItem{}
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

func TestSettersCreateAutomationsRequestRecipients(t *testing.T) {
	t.Run("SetListID", func(t *testing.T) {
		obj := &CreateAutomationsRequestRecipients{}
		var fernTestValueListID *string
		obj.SetListID(fernTestValueListID)
		assert.Equal(t, fernTestValueListID, obj.ListID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetStoreID", func(t *testing.T) {
		obj := &CreateAutomationsRequestRecipients{}
		var fernTestValueStoreID *string
		obj.SetStoreID(fernTestValueStoreID)
		assert.Equal(t, fernTestValueStoreID, obj.StoreID)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersCreateAutomationsRequestRecipients(t *testing.T) {
	t.Run("GetListID", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateAutomationsRequestRecipients{}
		var expected *string
		obj.ListID = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetListID(), "getter should return the property value")
	})

	t.Run("GetListID_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateAutomationsRequestRecipients{}
		obj.ListID = nil

		// Act & Assert
		assert.Nil(t, obj.GetListID(), "getter should return nil when property is nil")
	})

	t.Run("GetListID_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateAutomationsRequestRecipients
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetListID() // Should return zero value
	})

	t.Run("GetStoreID", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateAutomationsRequestRecipients{}
		var expected *string
		obj.StoreID = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetStoreID(), "getter should return the property value")
	})

	t.Run("GetStoreID_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateAutomationsRequestRecipients{}
		obj.StoreID = nil

		// Act & Assert
		assert.Nil(t, obj.GetStoreID(), "getter should return nil when property is nil")
	})

	t.Run("GetStoreID_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateAutomationsRequestRecipients
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetStoreID() // Should return zero value
	})

}

func TestSettersMarkExplicitCreateAutomationsRequestRecipients(t *testing.T) {
	t.Run("SetListID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateAutomationsRequestRecipients{}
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

	t.Run("SetStoreID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateAutomationsRequestRecipients{}
		var fernTestValueStoreID *string

		// Act
		obj.SetStoreID(fernTestValueStoreID)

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

func TestSettersCreateAutomationsRequestSettings(t *testing.T) {
	t.Run("SetFromName", func(t *testing.T) {
		obj := &CreateAutomationsRequestSettings{}
		var fernTestValueFromName *string
		obj.SetFromName(fernTestValueFromName)
		assert.Equal(t, fernTestValueFromName, obj.FromName)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetReplyTo", func(t *testing.T) {
		obj := &CreateAutomationsRequestSettings{}
		var fernTestValueReplyTo *string
		obj.SetReplyTo(fernTestValueReplyTo)
		assert.Equal(t, fernTestValueReplyTo, obj.ReplyTo)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersCreateAutomationsRequestSettings(t *testing.T) {
	t.Run("GetFromName", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateAutomationsRequestSettings{}
		var expected *string
		obj.FromName = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetFromName(), "getter should return the property value")
	})

	t.Run("GetFromName_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateAutomationsRequestSettings{}
		obj.FromName = nil

		// Act & Assert
		assert.Nil(t, obj.GetFromName(), "getter should return nil when property is nil")
	})

	t.Run("GetFromName_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateAutomationsRequestSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetFromName() // Should return zero value
	})

	t.Run("GetReplyTo", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateAutomationsRequestSettings{}
		var expected *string
		obj.ReplyTo = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetReplyTo(), "getter should return the property value")
	})

	t.Run("GetReplyTo_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateAutomationsRequestSettings{}
		obj.ReplyTo = nil

		// Act & Assert
		assert.Nil(t, obj.GetReplyTo(), "getter should return nil when property is nil")
	})

	t.Run("GetReplyTo_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateAutomationsRequestSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetReplyTo() // Should return zero value
	})

}

func TestSettersMarkExplicitCreateAutomationsRequestSettings(t *testing.T) {
	t.Run("SetFromName_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateAutomationsRequestSettings{}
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

	t.Run("SetReplyTo_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateAutomationsRequestSettings{}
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

}

func TestSettersCreateAutomationsRequestTriggerSettings(t *testing.T) {
	t.Run("SetWorkflowType", func(t *testing.T) {
		obj := &CreateAutomationsRequestTriggerSettings{}
		var fernTestValueWorkflowType CreateAutomationsRequestTriggerSettingsWorkflowType
		obj.SetWorkflowType(fernTestValueWorkflowType)
		assert.Equal(t, fernTestValueWorkflowType, obj.WorkflowType)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersCreateAutomationsRequestTriggerSettings(t *testing.T) {
	t.Run("GetWorkflowType", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateAutomationsRequestTriggerSettings{}
		var expected CreateAutomationsRequestTriggerSettingsWorkflowType
		obj.WorkflowType = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetWorkflowType(), "getter should return the property value")
	})

	t.Run("GetWorkflowType_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateAutomationsRequestTriggerSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetWorkflowType() // Should return zero value
	})

}

func TestSettersMarkExplicitCreateAutomationsRequestTriggerSettings(t *testing.T) {
	t.Run("SetWorkflowType_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateAutomationsRequestTriggerSettings{}
		var fernTestValueWorkflowType CreateAutomationsRequestTriggerSettingsWorkflowType

		// Act
		obj.SetWorkflowType(fernTestValueWorkflowType)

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

func TestSettersListAutomationsResponse(t *testing.T) {
	t.Run("SetLinks", func(t *testing.T) {
		obj := &ListAutomationsResponse{}
		var fernTestValueLinks []*ListAutomationsResponseLinksItem
		obj.SetLinks(fernTestValueLinks)
		assert.Equal(t, fernTestValueLinks, obj.Links)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetAutomations", func(t *testing.T) {
		obj := &ListAutomationsResponse{}
		var fernTestValueAutomations []*AutomationWorkflow
		obj.SetAutomations(fernTestValueAutomations)
		assert.Equal(t, fernTestValueAutomations, obj.Automations)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetTotalItems", func(t *testing.T) {
		obj := &ListAutomationsResponse{}
		var fernTestValueTotalItems *int
		obj.SetTotalItems(fernTestValueTotalItems)
		assert.Equal(t, fernTestValueTotalItems, obj.TotalItems)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersListAutomationsResponse(t *testing.T) {
	t.Run("GetLinks", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListAutomationsResponse{}
		var expected []*ListAutomationsResponseLinksItem
		obj.Links = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetLinks(), "getter should return the property value")
	})

	t.Run("GetLinks_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListAutomationsResponse{}
		obj.Links = nil

		// Act & Assert
		assert.Nil(t, obj.GetLinks(), "getter should return nil when property is nil")
	})

	t.Run("GetLinks_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListAutomationsResponse
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetLinks() // Should return zero value
	})

	t.Run("GetAutomations", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListAutomationsResponse{}
		var expected []*AutomationWorkflow
		obj.Automations = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetAutomations(), "getter should return the property value")
	})

	t.Run("GetAutomations_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListAutomationsResponse{}
		obj.Automations = nil

		// Act & Assert
		assert.Nil(t, obj.GetAutomations(), "getter should return nil when property is nil")
	})

	t.Run("GetAutomations_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListAutomationsResponse
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetAutomations() // Should return zero value
	})

	t.Run("GetTotalItems", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListAutomationsResponse{}
		var expected *int
		obj.TotalItems = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetTotalItems(), "getter should return the property value")
	})

	t.Run("GetTotalItems_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListAutomationsResponse{}
		obj.TotalItems = nil

		// Act & Assert
		assert.Nil(t, obj.GetTotalItems(), "getter should return nil when property is nil")
	})

	t.Run("GetTotalItems_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListAutomationsResponse
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetTotalItems() // Should return zero value
	})

}

func TestSettersMarkExplicitListAutomationsResponse(t *testing.T) {
	t.Run("SetLinks_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListAutomationsResponse{}
		var fernTestValueLinks []*ListAutomationsResponseLinksItem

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

	t.Run("SetAutomations_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListAutomationsResponse{}
		var fernTestValueAutomations []*AutomationWorkflow

		// Act
		obj.SetAutomations(fernTestValueAutomations)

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
		obj := &ListAutomationsResponse{}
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

func TestSettersListAutomationsResponseLinksItem(t *testing.T) {
	t.Run("SetHref", func(t *testing.T) {
		obj := &ListAutomationsResponseLinksItem{}
		var fernTestValueHref *string
		obj.SetHref(fernTestValueHref)
		assert.Equal(t, fernTestValueHref, obj.Href)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetMethod", func(t *testing.T) {
		obj := &ListAutomationsResponseLinksItem{}
		var fernTestValueMethod *ListAutomationsResponseLinksItemMethod
		obj.SetMethod(fernTestValueMethod)
		assert.Equal(t, fernTestValueMethod, obj.Method)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetRel", func(t *testing.T) {
		obj := &ListAutomationsResponseLinksItem{}
		var fernTestValueRel *string
		obj.SetRel(fernTestValueRel)
		assert.Equal(t, fernTestValueRel, obj.Rel)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSchema", func(t *testing.T) {
		obj := &ListAutomationsResponseLinksItem{}
		var fernTestValueSchema *string
		obj.SetSchema(fernTestValueSchema)
		assert.Equal(t, fernTestValueSchema, obj.Schema)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetTargetSchema", func(t *testing.T) {
		obj := &ListAutomationsResponseLinksItem{}
		var fernTestValueTargetSchema *string
		obj.SetTargetSchema(fernTestValueTargetSchema)
		assert.Equal(t, fernTestValueTargetSchema, obj.TargetSchema)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersListAutomationsResponseLinksItem(t *testing.T) {
	t.Run("GetHref", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListAutomationsResponseLinksItem{}
		var expected *string
		obj.Href = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetHref(), "getter should return the property value")
	})

	t.Run("GetHref_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListAutomationsResponseLinksItem{}
		obj.Href = nil

		// Act & Assert
		assert.Nil(t, obj.GetHref(), "getter should return nil when property is nil")
	})

	t.Run("GetHref_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListAutomationsResponseLinksItem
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
		obj := &ListAutomationsResponseLinksItem{}
		var expected *ListAutomationsResponseLinksItemMethod
		obj.Method = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetMethod(), "getter should return the property value")
	})

	t.Run("GetMethod_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListAutomationsResponseLinksItem{}
		obj.Method = nil

		// Act & Assert
		assert.Nil(t, obj.GetMethod(), "getter should return nil when property is nil")
	})

	t.Run("GetMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListAutomationsResponseLinksItem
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
		obj := &ListAutomationsResponseLinksItem{}
		var expected *string
		obj.Rel = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetRel(), "getter should return the property value")
	})

	t.Run("GetRel_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListAutomationsResponseLinksItem{}
		obj.Rel = nil

		// Act & Assert
		assert.Nil(t, obj.GetRel(), "getter should return nil when property is nil")
	})

	t.Run("GetRel_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListAutomationsResponseLinksItem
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
		obj := &ListAutomationsResponseLinksItem{}
		var expected *string
		obj.Schema = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetSchema(), "getter should return the property value")
	})

	t.Run("GetSchema_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListAutomationsResponseLinksItem{}
		obj.Schema = nil

		// Act & Assert
		assert.Nil(t, obj.GetSchema(), "getter should return nil when property is nil")
	})

	t.Run("GetSchema_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListAutomationsResponseLinksItem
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
		obj := &ListAutomationsResponseLinksItem{}
		var expected *string
		obj.TargetSchema = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetTargetSchema(), "getter should return the property value")
	})

	t.Run("GetTargetSchema_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListAutomationsResponseLinksItem{}
		obj.TargetSchema = nil

		// Act & Assert
		assert.Nil(t, obj.GetTargetSchema(), "getter should return nil when property is nil")
	})

	t.Run("GetTargetSchema_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListAutomationsResponseLinksItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetTargetSchema() // Should return zero value
	})

}

func TestSettersMarkExplicitListAutomationsResponseLinksItem(t *testing.T) {
	t.Run("SetHref_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListAutomationsResponseLinksItem{}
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
		obj := &ListAutomationsResponseLinksItem{}
		var fernTestValueMethod *ListAutomationsResponseLinksItemMethod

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
		obj := &ListAutomationsResponseLinksItem{}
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
		obj := &ListAutomationsResponseLinksItem{}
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
		obj := &ListAutomationsResponseLinksItem{}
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

func TestSettersListEmailQueueAutomationsResponse(t *testing.T) {
	t.Run("SetLinks", func(t *testing.T) {
		obj := &ListEmailQueueAutomationsResponse{}
		var fernTestValueLinks [][]*ListEmailQueueAutomationsResponseLinksItemItem
		obj.SetLinks(fernTestValueLinks)
		assert.Equal(t, fernTestValueLinks, obj.Links)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetEmailID", func(t *testing.T) {
		obj := &ListEmailQueueAutomationsResponse{}
		var fernTestValueEmailID *string
		obj.SetEmailID(fernTestValueEmailID)
		assert.Equal(t, fernTestValueEmailID, obj.EmailID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetQueue", func(t *testing.T) {
		obj := &ListEmailQueueAutomationsResponse{}
		var fernTestValueQueue []*ListEmailQueueAutomationsResponseQueueItem
		obj.SetQueue(fernTestValueQueue)
		assert.Equal(t, fernTestValueQueue, obj.Queue)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetTotalItems", func(t *testing.T) {
		obj := &ListEmailQueueAutomationsResponse{}
		var fernTestValueTotalItems *int
		obj.SetTotalItems(fernTestValueTotalItems)
		assert.Equal(t, fernTestValueTotalItems, obj.TotalItems)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetWorkflowID", func(t *testing.T) {
		obj := &ListEmailQueueAutomationsResponse{}
		var fernTestValueWorkflowID *string
		obj.SetWorkflowID(fernTestValueWorkflowID)
		assert.Equal(t, fernTestValueWorkflowID, obj.WorkflowID)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersListEmailQueueAutomationsResponse(t *testing.T) {
	t.Run("GetLinks", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponse{}
		var expected [][]*ListEmailQueueAutomationsResponseLinksItemItem
		obj.Links = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetLinks(), "getter should return the property value")
	})

	t.Run("GetLinks_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponse{}
		obj.Links = nil

		// Act & Assert
		assert.Nil(t, obj.GetLinks(), "getter should return nil when property is nil")
	})

	t.Run("GetLinks_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListEmailQueueAutomationsResponse
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetLinks() // Should return zero value
	})

	t.Run("GetEmailID", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponse{}
		var expected *string
		obj.EmailID = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetEmailID(), "getter should return the property value")
	})

	t.Run("GetEmailID_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponse{}
		obj.EmailID = nil

		// Act & Assert
		assert.Nil(t, obj.GetEmailID(), "getter should return nil when property is nil")
	})

	t.Run("GetEmailID_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListEmailQueueAutomationsResponse
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetEmailID() // Should return zero value
	})

	t.Run("GetQueue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponse{}
		var expected []*ListEmailQueueAutomationsResponseQueueItem
		obj.Queue = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetQueue(), "getter should return the property value")
	})

	t.Run("GetQueue_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponse{}
		obj.Queue = nil

		// Act & Assert
		assert.Nil(t, obj.GetQueue(), "getter should return nil when property is nil")
	})

	t.Run("GetQueue_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListEmailQueueAutomationsResponse
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetQueue() // Should return zero value
	})

	t.Run("GetTotalItems", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponse{}
		var expected *int
		obj.TotalItems = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetTotalItems(), "getter should return the property value")
	})

	t.Run("GetTotalItems_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponse{}
		obj.TotalItems = nil

		// Act & Assert
		assert.Nil(t, obj.GetTotalItems(), "getter should return nil when property is nil")
	})

	t.Run("GetTotalItems_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListEmailQueueAutomationsResponse
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetTotalItems() // Should return zero value
	})

	t.Run("GetWorkflowID", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponse{}
		var expected *string
		obj.WorkflowID = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetWorkflowID(), "getter should return the property value")
	})

	t.Run("GetWorkflowID_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponse{}
		obj.WorkflowID = nil

		// Act & Assert
		assert.Nil(t, obj.GetWorkflowID(), "getter should return nil when property is nil")
	})

	t.Run("GetWorkflowID_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListEmailQueueAutomationsResponse
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetWorkflowID() // Should return zero value
	})

}

func TestSettersMarkExplicitListEmailQueueAutomationsResponse(t *testing.T) {
	t.Run("SetLinks_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponse{}
		var fernTestValueLinks [][]*ListEmailQueueAutomationsResponseLinksItemItem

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

	t.Run("SetEmailID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponse{}
		var fernTestValueEmailID *string

		// Act
		obj.SetEmailID(fernTestValueEmailID)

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

	t.Run("SetQueue_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponse{}
		var fernTestValueQueue []*ListEmailQueueAutomationsResponseQueueItem

		// Act
		obj.SetQueue(fernTestValueQueue)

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
		obj := &ListEmailQueueAutomationsResponse{}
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

	t.Run("SetWorkflowID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponse{}
		var fernTestValueWorkflowID *string

		// Act
		obj.SetWorkflowID(fernTestValueWorkflowID)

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

func TestSettersListEmailQueueAutomationsResponseLinksItemItem(t *testing.T) {
	t.Run("SetHref", func(t *testing.T) {
		obj := &ListEmailQueueAutomationsResponseLinksItemItem{}
		var fernTestValueHref *string
		obj.SetHref(fernTestValueHref)
		assert.Equal(t, fernTestValueHref, obj.Href)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetMethod", func(t *testing.T) {
		obj := &ListEmailQueueAutomationsResponseLinksItemItem{}
		var fernTestValueMethod *ListEmailQueueAutomationsResponseLinksItemItemMethod
		obj.SetMethod(fernTestValueMethod)
		assert.Equal(t, fernTestValueMethod, obj.Method)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetRel", func(t *testing.T) {
		obj := &ListEmailQueueAutomationsResponseLinksItemItem{}
		var fernTestValueRel *string
		obj.SetRel(fernTestValueRel)
		assert.Equal(t, fernTestValueRel, obj.Rel)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSchema", func(t *testing.T) {
		obj := &ListEmailQueueAutomationsResponseLinksItemItem{}
		var fernTestValueSchema *string
		obj.SetSchema(fernTestValueSchema)
		assert.Equal(t, fernTestValueSchema, obj.Schema)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetTargetSchema", func(t *testing.T) {
		obj := &ListEmailQueueAutomationsResponseLinksItemItem{}
		var fernTestValueTargetSchema *string
		obj.SetTargetSchema(fernTestValueTargetSchema)
		assert.Equal(t, fernTestValueTargetSchema, obj.TargetSchema)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersListEmailQueueAutomationsResponseLinksItemItem(t *testing.T) {
	t.Run("GetHref", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponseLinksItemItem{}
		var expected *string
		obj.Href = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetHref(), "getter should return the property value")
	})

	t.Run("GetHref_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponseLinksItemItem{}
		obj.Href = nil

		// Act & Assert
		assert.Nil(t, obj.GetHref(), "getter should return nil when property is nil")
	})

	t.Run("GetHref_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListEmailQueueAutomationsResponseLinksItemItem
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
		obj := &ListEmailQueueAutomationsResponseLinksItemItem{}
		var expected *ListEmailQueueAutomationsResponseLinksItemItemMethod
		obj.Method = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetMethod(), "getter should return the property value")
	})

	t.Run("GetMethod_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponseLinksItemItem{}
		obj.Method = nil

		// Act & Assert
		assert.Nil(t, obj.GetMethod(), "getter should return nil when property is nil")
	})

	t.Run("GetMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListEmailQueueAutomationsResponseLinksItemItem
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
		obj := &ListEmailQueueAutomationsResponseLinksItemItem{}
		var expected *string
		obj.Rel = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetRel(), "getter should return the property value")
	})

	t.Run("GetRel_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponseLinksItemItem{}
		obj.Rel = nil

		// Act & Assert
		assert.Nil(t, obj.GetRel(), "getter should return nil when property is nil")
	})

	t.Run("GetRel_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListEmailQueueAutomationsResponseLinksItemItem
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
		obj := &ListEmailQueueAutomationsResponseLinksItemItem{}
		var expected *string
		obj.Schema = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetSchema(), "getter should return the property value")
	})

	t.Run("GetSchema_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponseLinksItemItem{}
		obj.Schema = nil

		// Act & Assert
		assert.Nil(t, obj.GetSchema(), "getter should return nil when property is nil")
	})

	t.Run("GetSchema_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListEmailQueueAutomationsResponseLinksItemItem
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
		obj := &ListEmailQueueAutomationsResponseLinksItemItem{}
		var expected *string
		obj.TargetSchema = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetTargetSchema(), "getter should return the property value")
	})

	t.Run("GetTargetSchema_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponseLinksItemItem{}
		obj.TargetSchema = nil

		// Act & Assert
		assert.Nil(t, obj.GetTargetSchema(), "getter should return nil when property is nil")
	})

	t.Run("GetTargetSchema_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListEmailQueueAutomationsResponseLinksItemItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetTargetSchema() // Should return zero value
	})

}

func TestSettersMarkExplicitListEmailQueueAutomationsResponseLinksItemItem(t *testing.T) {
	t.Run("SetHref_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponseLinksItemItem{}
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
		obj := &ListEmailQueueAutomationsResponseLinksItemItem{}
		var fernTestValueMethod *ListEmailQueueAutomationsResponseLinksItemItemMethod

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
		obj := &ListEmailQueueAutomationsResponseLinksItemItem{}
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
		obj := &ListEmailQueueAutomationsResponseLinksItemItem{}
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
		obj := &ListEmailQueueAutomationsResponseLinksItemItem{}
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

func TestSettersListEmailQueueAutomationsResponseQueueItem(t *testing.T) {
	t.Run("SetLinks", func(t *testing.T) {
		obj := &ListEmailQueueAutomationsResponseQueueItem{}
		var fernTestValueLinks [][]*ListEmailQueueAutomationsResponseQueueItemLinksItemItem
		obj.SetLinks(fernTestValueLinks)
		assert.Equal(t, fernTestValueLinks, obj.Links)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetEmailAddress", func(t *testing.T) {
		obj := &ListEmailQueueAutomationsResponseQueueItem{}
		var fernTestValueEmailAddress string
		obj.SetEmailAddress(fernTestValueEmailAddress)
		assert.Equal(t, fernTestValueEmailAddress, obj.EmailAddress)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetEmailID", func(t *testing.T) {
		obj := &ListEmailQueueAutomationsResponseQueueItem{}
		var fernTestValueEmailID *string
		obj.SetEmailID(fernTestValueEmailID)
		assert.Equal(t, fernTestValueEmailID, obj.EmailID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetID", func(t *testing.T) {
		obj := &ListEmailQueueAutomationsResponseQueueItem{}
		var fernTestValueID *string
		obj.SetID(fernTestValueID)
		assert.Equal(t, fernTestValueID, obj.ID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetListID", func(t *testing.T) {
		obj := &ListEmailQueueAutomationsResponseQueueItem{}
		var fernTestValueListID *string
		obj.SetListID(fernTestValueListID)
		assert.Equal(t, fernTestValueListID, obj.ListID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetNextSend", func(t *testing.T) {
		obj := &ListEmailQueueAutomationsResponseQueueItem{}
		var fernTestValueNextSend *time.Time
		obj.SetNextSend(fernTestValueNextSend)
		assert.Equal(t, fernTestValueNextSend, obj.NextSend)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetWorkflowID", func(t *testing.T) {
		obj := &ListEmailQueueAutomationsResponseQueueItem{}
		var fernTestValueWorkflowID *string
		obj.SetWorkflowID(fernTestValueWorkflowID)
		assert.Equal(t, fernTestValueWorkflowID, obj.WorkflowID)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersListEmailQueueAutomationsResponseQueueItem(t *testing.T) {
	t.Run("GetLinks", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponseQueueItem{}
		var expected [][]*ListEmailQueueAutomationsResponseQueueItemLinksItemItem
		obj.Links = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetLinks(), "getter should return the property value")
	})

	t.Run("GetLinks_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponseQueueItem{}
		obj.Links = nil

		// Act & Assert
		assert.Nil(t, obj.GetLinks(), "getter should return nil when property is nil")
	})

	t.Run("GetLinks_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListEmailQueueAutomationsResponseQueueItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetLinks() // Should return zero value
	})

	t.Run("GetEmailAddress", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponseQueueItem{}
		var expected string
		obj.EmailAddress = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetEmailAddress(), "getter should return the property value")
	})

	t.Run("GetEmailAddress_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListEmailQueueAutomationsResponseQueueItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetEmailAddress() // Should return zero value
	})

	t.Run("GetEmailID", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponseQueueItem{}
		var expected *string
		obj.EmailID = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetEmailID(), "getter should return the property value")
	})

	t.Run("GetEmailID_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponseQueueItem{}
		obj.EmailID = nil

		// Act & Assert
		assert.Nil(t, obj.GetEmailID(), "getter should return nil when property is nil")
	})

	t.Run("GetEmailID_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListEmailQueueAutomationsResponseQueueItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetEmailID() // Should return zero value
	})

	t.Run("GetID", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponseQueueItem{}
		var expected *string
		obj.ID = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetID(), "getter should return the property value")
	})

	t.Run("GetID_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponseQueueItem{}
		obj.ID = nil

		// Act & Assert
		assert.Nil(t, obj.GetID(), "getter should return nil when property is nil")
	})

	t.Run("GetID_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListEmailQueueAutomationsResponseQueueItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetID() // Should return zero value
	})

	t.Run("GetListID", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponseQueueItem{}
		var expected *string
		obj.ListID = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetListID(), "getter should return the property value")
	})

	t.Run("GetListID_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponseQueueItem{}
		obj.ListID = nil

		// Act & Assert
		assert.Nil(t, obj.GetListID(), "getter should return nil when property is nil")
	})

	t.Run("GetListID_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListEmailQueueAutomationsResponseQueueItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetListID() // Should return zero value
	})

	t.Run("GetNextSend", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponseQueueItem{}
		var expected *time.Time
		obj.NextSend = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetNextSend(), "getter should return the property value")
	})

	t.Run("GetNextSend_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponseQueueItem{}
		obj.NextSend = nil

		// Act & Assert
		assert.Nil(t, obj.GetNextSend(), "getter should return nil when property is nil")
	})

	t.Run("GetNextSend_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListEmailQueueAutomationsResponseQueueItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetNextSend() // Should return zero value
	})

	t.Run("GetWorkflowID", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponseQueueItem{}
		var expected *string
		obj.WorkflowID = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetWorkflowID(), "getter should return the property value")
	})

	t.Run("GetWorkflowID_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponseQueueItem{}
		obj.WorkflowID = nil

		// Act & Assert
		assert.Nil(t, obj.GetWorkflowID(), "getter should return nil when property is nil")
	})

	t.Run("GetWorkflowID_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListEmailQueueAutomationsResponseQueueItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetWorkflowID() // Should return zero value
	})

}

func TestSettersMarkExplicitListEmailQueueAutomationsResponseQueueItem(t *testing.T) {
	t.Run("SetLinks_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponseQueueItem{}
		var fernTestValueLinks [][]*ListEmailQueueAutomationsResponseQueueItemLinksItemItem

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

	t.Run("SetEmailAddress_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponseQueueItem{}
		var fernTestValueEmailAddress string

		// Act
		obj.SetEmailAddress(fernTestValueEmailAddress)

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

	t.Run("SetEmailID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponseQueueItem{}
		var fernTestValueEmailID *string

		// Act
		obj.SetEmailID(fernTestValueEmailID)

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
		obj := &ListEmailQueueAutomationsResponseQueueItem{}
		var fernTestValueID *string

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

	t.Run("SetListID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponseQueueItem{}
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

	t.Run("SetNextSend_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponseQueueItem{}
		var fernTestValueNextSend *time.Time

		// Act
		obj.SetNextSend(fernTestValueNextSend)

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

	t.Run("SetWorkflowID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponseQueueItem{}
		var fernTestValueWorkflowID *string

		// Act
		obj.SetWorkflowID(fernTestValueWorkflowID)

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

func TestSettersListEmailQueueAutomationsResponseQueueItemLinksItemItem(t *testing.T) {
	t.Run("SetHref", func(t *testing.T) {
		obj := &ListEmailQueueAutomationsResponseQueueItemLinksItemItem{}
		var fernTestValueHref *string
		obj.SetHref(fernTestValueHref)
		assert.Equal(t, fernTestValueHref, obj.Href)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetMethod", func(t *testing.T) {
		obj := &ListEmailQueueAutomationsResponseQueueItemLinksItemItem{}
		var fernTestValueMethod *ListEmailQueueAutomationsResponseQueueItemLinksItemItemMethod
		obj.SetMethod(fernTestValueMethod)
		assert.Equal(t, fernTestValueMethod, obj.Method)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetRel", func(t *testing.T) {
		obj := &ListEmailQueueAutomationsResponseQueueItemLinksItemItem{}
		var fernTestValueRel *string
		obj.SetRel(fernTestValueRel)
		assert.Equal(t, fernTestValueRel, obj.Rel)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSchema", func(t *testing.T) {
		obj := &ListEmailQueueAutomationsResponseQueueItemLinksItemItem{}
		var fernTestValueSchema *string
		obj.SetSchema(fernTestValueSchema)
		assert.Equal(t, fernTestValueSchema, obj.Schema)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetTargetSchema", func(t *testing.T) {
		obj := &ListEmailQueueAutomationsResponseQueueItemLinksItemItem{}
		var fernTestValueTargetSchema *string
		obj.SetTargetSchema(fernTestValueTargetSchema)
		assert.Equal(t, fernTestValueTargetSchema, obj.TargetSchema)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersListEmailQueueAutomationsResponseQueueItemLinksItemItem(t *testing.T) {
	t.Run("GetHref", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponseQueueItemLinksItemItem{}
		var expected *string
		obj.Href = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetHref(), "getter should return the property value")
	})

	t.Run("GetHref_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponseQueueItemLinksItemItem{}
		obj.Href = nil

		// Act & Assert
		assert.Nil(t, obj.GetHref(), "getter should return nil when property is nil")
	})

	t.Run("GetHref_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListEmailQueueAutomationsResponseQueueItemLinksItemItem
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
		obj := &ListEmailQueueAutomationsResponseQueueItemLinksItemItem{}
		var expected *ListEmailQueueAutomationsResponseQueueItemLinksItemItemMethod
		obj.Method = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetMethod(), "getter should return the property value")
	})

	t.Run("GetMethod_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponseQueueItemLinksItemItem{}
		obj.Method = nil

		// Act & Assert
		assert.Nil(t, obj.GetMethod(), "getter should return nil when property is nil")
	})

	t.Run("GetMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListEmailQueueAutomationsResponseQueueItemLinksItemItem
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
		obj := &ListEmailQueueAutomationsResponseQueueItemLinksItemItem{}
		var expected *string
		obj.Rel = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetRel(), "getter should return the property value")
	})

	t.Run("GetRel_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponseQueueItemLinksItemItem{}
		obj.Rel = nil

		// Act & Assert
		assert.Nil(t, obj.GetRel(), "getter should return nil when property is nil")
	})

	t.Run("GetRel_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListEmailQueueAutomationsResponseQueueItemLinksItemItem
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
		obj := &ListEmailQueueAutomationsResponseQueueItemLinksItemItem{}
		var expected *string
		obj.Schema = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetSchema(), "getter should return the property value")
	})

	t.Run("GetSchema_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponseQueueItemLinksItemItem{}
		obj.Schema = nil

		// Act & Assert
		assert.Nil(t, obj.GetSchema(), "getter should return nil when property is nil")
	})

	t.Run("GetSchema_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListEmailQueueAutomationsResponseQueueItemLinksItemItem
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
		obj := &ListEmailQueueAutomationsResponseQueueItemLinksItemItem{}
		var expected *string
		obj.TargetSchema = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetTargetSchema(), "getter should return the property value")
	})

	t.Run("GetTargetSchema_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponseQueueItemLinksItemItem{}
		obj.TargetSchema = nil

		// Act & Assert
		assert.Nil(t, obj.GetTargetSchema(), "getter should return nil when property is nil")
	})

	t.Run("GetTargetSchema_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListEmailQueueAutomationsResponseQueueItemLinksItemItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetTargetSchema() // Should return zero value
	})

}

func TestSettersMarkExplicitListEmailQueueAutomationsResponseQueueItemLinksItemItem(t *testing.T) {
	t.Run("SetHref_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponseQueueItemLinksItemItem{}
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
		obj := &ListEmailQueueAutomationsResponseQueueItemLinksItemItem{}
		var fernTestValueMethod *ListEmailQueueAutomationsResponseQueueItemLinksItemItemMethod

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
		obj := &ListEmailQueueAutomationsResponseQueueItemLinksItemItem{}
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
		obj := &ListEmailQueueAutomationsResponseQueueItemLinksItemItem{}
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
		obj := &ListEmailQueueAutomationsResponseQueueItemLinksItemItem{}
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

func TestSettersListEmailsAutomationsResponse(t *testing.T) {
	t.Run("SetLinks", func(t *testing.T) {
		obj := &ListEmailsAutomationsResponse{}
		var fernTestValueLinks [][]*ListEmailsAutomationsResponseLinksItemItem
		obj.SetLinks(fernTestValueLinks)
		assert.Equal(t, fernTestValueLinks, obj.Links)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetEmails", func(t *testing.T) {
		obj := &ListEmailsAutomationsResponse{}
		var fernTestValueEmails []*AutomationWorkflowEmail
		obj.SetEmails(fernTestValueEmails)
		assert.Equal(t, fernTestValueEmails, obj.Emails)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetTotalItems", func(t *testing.T) {
		obj := &ListEmailsAutomationsResponse{}
		var fernTestValueTotalItems *int
		obj.SetTotalItems(fernTestValueTotalItems)
		assert.Equal(t, fernTestValueTotalItems, obj.TotalItems)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersListEmailsAutomationsResponse(t *testing.T) {
	t.Run("GetLinks", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailsAutomationsResponse{}
		var expected [][]*ListEmailsAutomationsResponseLinksItemItem
		obj.Links = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetLinks(), "getter should return the property value")
	})

	t.Run("GetLinks_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailsAutomationsResponse{}
		obj.Links = nil

		// Act & Assert
		assert.Nil(t, obj.GetLinks(), "getter should return nil when property is nil")
	})

	t.Run("GetLinks_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListEmailsAutomationsResponse
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetLinks() // Should return zero value
	})

	t.Run("GetEmails", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailsAutomationsResponse{}
		var expected []*AutomationWorkflowEmail
		obj.Emails = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetEmails(), "getter should return the property value")
	})

	t.Run("GetEmails_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailsAutomationsResponse{}
		obj.Emails = nil

		// Act & Assert
		assert.Nil(t, obj.GetEmails(), "getter should return nil when property is nil")
	})

	t.Run("GetEmails_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListEmailsAutomationsResponse
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetEmails() // Should return zero value
	})

	t.Run("GetTotalItems", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailsAutomationsResponse{}
		var expected *int
		obj.TotalItems = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetTotalItems(), "getter should return the property value")
	})

	t.Run("GetTotalItems_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailsAutomationsResponse{}
		obj.TotalItems = nil

		// Act & Assert
		assert.Nil(t, obj.GetTotalItems(), "getter should return nil when property is nil")
	})

	t.Run("GetTotalItems_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListEmailsAutomationsResponse
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetTotalItems() // Should return zero value
	})

}

func TestSettersMarkExplicitListEmailsAutomationsResponse(t *testing.T) {
	t.Run("SetLinks_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailsAutomationsResponse{}
		var fernTestValueLinks [][]*ListEmailsAutomationsResponseLinksItemItem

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

	t.Run("SetEmails_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailsAutomationsResponse{}
		var fernTestValueEmails []*AutomationWorkflowEmail

		// Act
		obj.SetEmails(fernTestValueEmails)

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
		obj := &ListEmailsAutomationsResponse{}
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

func TestSettersListEmailsAutomationsResponseLinksItemItem(t *testing.T) {
	t.Run("SetHref", func(t *testing.T) {
		obj := &ListEmailsAutomationsResponseLinksItemItem{}
		var fernTestValueHref *string
		obj.SetHref(fernTestValueHref)
		assert.Equal(t, fernTestValueHref, obj.Href)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetMethod", func(t *testing.T) {
		obj := &ListEmailsAutomationsResponseLinksItemItem{}
		var fernTestValueMethod *ListEmailsAutomationsResponseLinksItemItemMethod
		obj.SetMethod(fernTestValueMethod)
		assert.Equal(t, fernTestValueMethod, obj.Method)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetRel", func(t *testing.T) {
		obj := &ListEmailsAutomationsResponseLinksItemItem{}
		var fernTestValueRel *string
		obj.SetRel(fernTestValueRel)
		assert.Equal(t, fernTestValueRel, obj.Rel)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSchema", func(t *testing.T) {
		obj := &ListEmailsAutomationsResponseLinksItemItem{}
		var fernTestValueSchema *string
		obj.SetSchema(fernTestValueSchema)
		assert.Equal(t, fernTestValueSchema, obj.Schema)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetTargetSchema", func(t *testing.T) {
		obj := &ListEmailsAutomationsResponseLinksItemItem{}
		var fernTestValueTargetSchema *string
		obj.SetTargetSchema(fernTestValueTargetSchema)
		assert.Equal(t, fernTestValueTargetSchema, obj.TargetSchema)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersListEmailsAutomationsResponseLinksItemItem(t *testing.T) {
	t.Run("GetHref", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailsAutomationsResponseLinksItemItem{}
		var expected *string
		obj.Href = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetHref(), "getter should return the property value")
	})

	t.Run("GetHref_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailsAutomationsResponseLinksItemItem{}
		obj.Href = nil

		// Act & Assert
		assert.Nil(t, obj.GetHref(), "getter should return nil when property is nil")
	})

	t.Run("GetHref_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListEmailsAutomationsResponseLinksItemItem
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
		obj := &ListEmailsAutomationsResponseLinksItemItem{}
		var expected *ListEmailsAutomationsResponseLinksItemItemMethod
		obj.Method = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetMethod(), "getter should return the property value")
	})

	t.Run("GetMethod_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailsAutomationsResponseLinksItemItem{}
		obj.Method = nil

		// Act & Assert
		assert.Nil(t, obj.GetMethod(), "getter should return nil when property is nil")
	})

	t.Run("GetMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListEmailsAutomationsResponseLinksItemItem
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
		obj := &ListEmailsAutomationsResponseLinksItemItem{}
		var expected *string
		obj.Rel = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetRel(), "getter should return the property value")
	})

	t.Run("GetRel_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailsAutomationsResponseLinksItemItem{}
		obj.Rel = nil

		// Act & Assert
		assert.Nil(t, obj.GetRel(), "getter should return nil when property is nil")
	})

	t.Run("GetRel_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListEmailsAutomationsResponseLinksItemItem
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
		obj := &ListEmailsAutomationsResponseLinksItemItem{}
		var expected *string
		obj.Schema = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetSchema(), "getter should return the property value")
	})

	t.Run("GetSchema_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailsAutomationsResponseLinksItemItem{}
		obj.Schema = nil

		// Act & Assert
		assert.Nil(t, obj.GetSchema(), "getter should return nil when property is nil")
	})

	t.Run("GetSchema_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListEmailsAutomationsResponseLinksItemItem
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
		obj := &ListEmailsAutomationsResponseLinksItemItem{}
		var expected *string
		obj.TargetSchema = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetTargetSchema(), "getter should return the property value")
	})

	t.Run("GetTargetSchema_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailsAutomationsResponseLinksItemItem{}
		obj.TargetSchema = nil

		// Act & Assert
		assert.Nil(t, obj.GetTargetSchema(), "getter should return nil when property is nil")
	})

	t.Run("GetTargetSchema_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListEmailsAutomationsResponseLinksItemItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetTargetSchema() // Should return zero value
	})

}

func TestSettersMarkExplicitListEmailsAutomationsResponseLinksItemItem(t *testing.T) {
	t.Run("SetHref_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailsAutomationsResponseLinksItemItem{}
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
		obj := &ListEmailsAutomationsResponseLinksItemItem{}
		var fernTestValueMethod *ListEmailsAutomationsResponseLinksItemItemMethod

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
		obj := &ListEmailsAutomationsResponseLinksItemItem{}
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
		obj := &ListEmailsAutomationsResponseLinksItemItem{}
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
		obj := &ListEmailsAutomationsResponseLinksItemItem{}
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

func TestSettersListRemovedSubscribersAutomationsResponse(t *testing.T) {
	t.Run("SetLinks", func(t *testing.T) {
		obj := &ListRemovedSubscribersAutomationsResponse{}
		var fernTestValueLinks [][]*ListRemovedSubscribersAutomationsResponseLinksItemItem
		obj.SetLinks(fernTestValueLinks)
		assert.Equal(t, fernTestValueLinks, obj.Links)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSubscribers", func(t *testing.T) {
		obj := &ListRemovedSubscribersAutomationsResponse{}
		var fernTestValueSubscribers []*SubscriberRemovedFromAutomationWorkflow
		obj.SetSubscribers(fernTestValueSubscribers)
		assert.Equal(t, fernTestValueSubscribers, obj.Subscribers)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetTotalItems", func(t *testing.T) {
		obj := &ListRemovedSubscribersAutomationsResponse{}
		var fernTestValueTotalItems *int
		obj.SetTotalItems(fernTestValueTotalItems)
		assert.Equal(t, fernTestValueTotalItems, obj.TotalItems)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetWorkflowID", func(t *testing.T) {
		obj := &ListRemovedSubscribersAutomationsResponse{}
		var fernTestValueWorkflowID *string
		obj.SetWorkflowID(fernTestValueWorkflowID)
		assert.Equal(t, fernTestValueWorkflowID, obj.WorkflowID)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersListRemovedSubscribersAutomationsResponse(t *testing.T) {
	t.Run("GetLinks", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListRemovedSubscribersAutomationsResponse{}
		var expected [][]*ListRemovedSubscribersAutomationsResponseLinksItemItem
		obj.Links = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetLinks(), "getter should return the property value")
	})

	t.Run("GetLinks_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListRemovedSubscribersAutomationsResponse{}
		obj.Links = nil

		// Act & Assert
		assert.Nil(t, obj.GetLinks(), "getter should return nil when property is nil")
	})

	t.Run("GetLinks_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListRemovedSubscribersAutomationsResponse
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetLinks() // Should return zero value
	})

	t.Run("GetSubscribers", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListRemovedSubscribersAutomationsResponse{}
		var expected []*SubscriberRemovedFromAutomationWorkflow
		obj.Subscribers = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetSubscribers(), "getter should return the property value")
	})

	t.Run("GetSubscribers_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListRemovedSubscribersAutomationsResponse{}
		obj.Subscribers = nil

		// Act & Assert
		assert.Nil(t, obj.GetSubscribers(), "getter should return nil when property is nil")
	})

	t.Run("GetSubscribers_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListRemovedSubscribersAutomationsResponse
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetSubscribers() // Should return zero value
	})

	t.Run("GetTotalItems", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListRemovedSubscribersAutomationsResponse{}
		var expected *int
		obj.TotalItems = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetTotalItems(), "getter should return the property value")
	})

	t.Run("GetTotalItems_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListRemovedSubscribersAutomationsResponse{}
		obj.TotalItems = nil

		// Act & Assert
		assert.Nil(t, obj.GetTotalItems(), "getter should return nil when property is nil")
	})

	t.Run("GetTotalItems_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListRemovedSubscribersAutomationsResponse
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetTotalItems() // Should return zero value
	})

	t.Run("GetWorkflowID", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListRemovedSubscribersAutomationsResponse{}
		var expected *string
		obj.WorkflowID = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetWorkflowID(), "getter should return the property value")
	})

	t.Run("GetWorkflowID_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListRemovedSubscribersAutomationsResponse{}
		obj.WorkflowID = nil

		// Act & Assert
		assert.Nil(t, obj.GetWorkflowID(), "getter should return nil when property is nil")
	})

	t.Run("GetWorkflowID_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListRemovedSubscribersAutomationsResponse
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetWorkflowID() // Should return zero value
	})

}

func TestSettersMarkExplicitListRemovedSubscribersAutomationsResponse(t *testing.T) {
	t.Run("SetLinks_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListRemovedSubscribersAutomationsResponse{}
		var fernTestValueLinks [][]*ListRemovedSubscribersAutomationsResponseLinksItemItem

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

	t.Run("SetSubscribers_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListRemovedSubscribersAutomationsResponse{}
		var fernTestValueSubscribers []*SubscriberRemovedFromAutomationWorkflow

		// Act
		obj.SetSubscribers(fernTestValueSubscribers)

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
		obj := &ListRemovedSubscribersAutomationsResponse{}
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

	t.Run("SetWorkflowID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListRemovedSubscribersAutomationsResponse{}
		var fernTestValueWorkflowID *string

		// Act
		obj.SetWorkflowID(fernTestValueWorkflowID)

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

func TestSettersListRemovedSubscribersAutomationsResponseLinksItemItem(t *testing.T) {
	t.Run("SetHref", func(t *testing.T) {
		obj := &ListRemovedSubscribersAutomationsResponseLinksItemItem{}
		var fernTestValueHref *string
		obj.SetHref(fernTestValueHref)
		assert.Equal(t, fernTestValueHref, obj.Href)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetMethod", func(t *testing.T) {
		obj := &ListRemovedSubscribersAutomationsResponseLinksItemItem{}
		var fernTestValueMethod *ListRemovedSubscribersAutomationsResponseLinksItemItemMethod
		obj.SetMethod(fernTestValueMethod)
		assert.Equal(t, fernTestValueMethod, obj.Method)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetRel", func(t *testing.T) {
		obj := &ListRemovedSubscribersAutomationsResponseLinksItemItem{}
		var fernTestValueRel *string
		obj.SetRel(fernTestValueRel)
		assert.Equal(t, fernTestValueRel, obj.Rel)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSchema", func(t *testing.T) {
		obj := &ListRemovedSubscribersAutomationsResponseLinksItemItem{}
		var fernTestValueSchema *string
		obj.SetSchema(fernTestValueSchema)
		assert.Equal(t, fernTestValueSchema, obj.Schema)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetTargetSchema", func(t *testing.T) {
		obj := &ListRemovedSubscribersAutomationsResponseLinksItemItem{}
		var fernTestValueTargetSchema *string
		obj.SetTargetSchema(fernTestValueTargetSchema)
		assert.Equal(t, fernTestValueTargetSchema, obj.TargetSchema)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersListRemovedSubscribersAutomationsResponseLinksItemItem(t *testing.T) {
	t.Run("GetHref", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListRemovedSubscribersAutomationsResponseLinksItemItem{}
		var expected *string
		obj.Href = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetHref(), "getter should return the property value")
	})

	t.Run("GetHref_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListRemovedSubscribersAutomationsResponseLinksItemItem{}
		obj.Href = nil

		// Act & Assert
		assert.Nil(t, obj.GetHref(), "getter should return nil when property is nil")
	})

	t.Run("GetHref_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListRemovedSubscribersAutomationsResponseLinksItemItem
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
		obj := &ListRemovedSubscribersAutomationsResponseLinksItemItem{}
		var expected *ListRemovedSubscribersAutomationsResponseLinksItemItemMethod
		obj.Method = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetMethod(), "getter should return the property value")
	})

	t.Run("GetMethod_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListRemovedSubscribersAutomationsResponseLinksItemItem{}
		obj.Method = nil

		// Act & Assert
		assert.Nil(t, obj.GetMethod(), "getter should return nil when property is nil")
	})

	t.Run("GetMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListRemovedSubscribersAutomationsResponseLinksItemItem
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
		obj := &ListRemovedSubscribersAutomationsResponseLinksItemItem{}
		var expected *string
		obj.Rel = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetRel(), "getter should return the property value")
	})

	t.Run("GetRel_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListRemovedSubscribersAutomationsResponseLinksItemItem{}
		obj.Rel = nil

		// Act & Assert
		assert.Nil(t, obj.GetRel(), "getter should return nil when property is nil")
	})

	t.Run("GetRel_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListRemovedSubscribersAutomationsResponseLinksItemItem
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
		obj := &ListRemovedSubscribersAutomationsResponseLinksItemItem{}
		var expected *string
		obj.Schema = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetSchema(), "getter should return the property value")
	})

	t.Run("GetSchema_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListRemovedSubscribersAutomationsResponseLinksItemItem{}
		obj.Schema = nil

		// Act & Assert
		assert.Nil(t, obj.GetSchema(), "getter should return nil when property is nil")
	})

	t.Run("GetSchema_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListRemovedSubscribersAutomationsResponseLinksItemItem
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
		obj := &ListRemovedSubscribersAutomationsResponseLinksItemItem{}
		var expected *string
		obj.TargetSchema = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetTargetSchema(), "getter should return the property value")
	})

	t.Run("GetTargetSchema_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListRemovedSubscribersAutomationsResponseLinksItemItem{}
		obj.TargetSchema = nil

		// Act & Assert
		assert.Nil(t, obj.GetTargetSchema(), "getter should return nil when property is nil")
	})

	t.Run("GetTargetSchema_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListRemovedSubscribersAutomationsResponseLinksItemItem
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetTargetSchema() // Should return zero value
	})

}

func TestSettersMarkExplicitListRemovedSubscribersAutomationsResponseLinksItemItem(t *testing.T) {
	t.Run("SetHref_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListRemovedSubscribersAutomationsResponseLinksItemItem{}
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
		obj := &ListRemovedSubscribersAutomationsResponseLinksItemItem{}
		var fernTestValueMethod *ListRemovedSubscribersAutomationsResponseLinksItemItemMethod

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
		obj := &ListRemovedSubscribersAutomationsResponseLinksItemItem{}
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
		obj := &ListRemovedSubscribersAutomationsResponseLinksItemItem{}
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
		obj := &ListRemovedSubscribersAutomationsResponseLinksItemItem{}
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

func TestSettersUpdateEmailAutomationsRequestDelay(t *testing.T) {
	t.Run("SetAction", func(t *testing.T) {
		obj := &UpdateEmailAutomationsRequestDelay{}
		var fernTestValueAction UpdateEmailAutomationsRequestDelayAction
		obj.SetAction(fernTestValueAction)
		assert.Equal(t, fernTestValueAction, obj.Action)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetAmount", func(t *testing.T) {
		obj := &UpdateEmailAutomationsRequestDelay{}
		var fernTestValueAmount *int
		obj.SetAmount(fernTestValueAmount)
		assert.Equal(t, fernTestValueAmount, obj.Amount)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetDirection", func(t *testing.T) {
		obj := &UpdateEmailAutomationsRequestDelay{}
		var fernTestValueDirection *UpdateEmailAutomationsRequestDelayDirection
		obj.SetDirection(fernTestValueDirection)
		assert.Equal(t, fernTestValueDirection, obj.Direction)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetType", func(t *testing.T) {
		obj := &UpdateEmailAutomationsRequestDelay{}
		var fernTestValueType *UpdateEmailAutomationsRequestDelayType
		obj.SetType(fernTestValueType)
		assert.Equal(t, fernTestValueType, obj.Type)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersUpdateEmailAutomationsRequestDelay(t *testing.T) {
	t.Run("GetAction", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateEmailAutomationsRequestDelay{}
		var expected UpdateEmailAutomationsRequestDelayAction
		obj.Action = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetAction(), "getter should return the property value")
	})

	t.Run("GetAction_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateEmailAutomationsRequestDelay
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetAction() // Should return zero value
	})

	t.Run("GetAmount", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateEmailAutomationsRequestDelay{}
		var expected *int
		obj.Amount = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetAmount(), "getter should return the property value")
	})

	t.Run("GetAmount_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateEmailAutomationsRequestDelay{}
		obj.Amount = nil

		// Act & Assert
		assert.Nil(t, obj.GetAmount(), "getter should return nil when property is nil")
	})

	t.Run("GetAmount_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateEmailAutomationsRequestDelay
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetAmount() // Should return zero value
	})

	t.Run("GetDirection", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateEmailAutomationsRequestDelay{}
		var expected *UpdateEmailAutomationsRequestDelayDirection
		obj.Direction = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetDirection(), "getter should return the property value")
	})

	t.Run("GetDirection_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateEmailAutomationsRequestDelay{}
		obj.Direction = nil

		// Act & Assert
		assert.Nil(t, obj.GetDirection(), "getter should return nil when property is nil")
	})

	t.Run("GetDirection_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateEmailAutomationsRequestDelay
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetDirection() // Should return zero value
	})

	t.Run("GetType", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateEmailAutomationsRequestDelay{}
		var expected *UpdateEmailAutomationsRequestDelayType
		obj.Type = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetType(), "getter should return the property value")
	})

	t.Run("GetType_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateEmailAutomationsRequestDelay{}
		obj.Type = nil

		// Act & Assert
		assert.Nil(t, obj.GetType(), "getter should return nil when property is nil")
	})

	t.Run("GetType_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateEmailAutomationsRequestDelay
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetType() // Should return zero value
	})

}

func TestSettersMarkExplicitUpdateEmailAutomationsRequestDelay(t *testing.T) {
	t.Run("SetAction_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateEmailAutomationsRequestDelay{}
		var fernTestValueAction UpdateEmailAutomationsRequestDelayAction

		// Act
		obj.SetAction(fernTestValueAction)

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

	t.Run("SetAmount_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateEmailAutomationsRequestDelay{}
		var fernTestValueAmount *int

		// Act
		obj.SetAmount(fernTestValueAmount)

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

	t.Run("SetDirection_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateEmailAutomationsRequestDelay{}
		var fernTestValueDirection *UpdateEmailAutomationsRequestDelayDirection

		// Act
		obj.SetDirection(fernTestValueDirection)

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
		obj := &UpdateEmailAutomationsRequestDelay{}
		var fernTestValueType *UpdateEmailAutomationsRequestDelayType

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

func TestSettersUpdateEmailAutomationsRequestSettings(t *testing.T) {
	t.Run("SetFromName", func(t *testing.T) {
		obj := &UpdateEmailAutomationsRequestSettings{}
		var fernTestValueFromName *string
		obj.SetFromName(fernTestValueFromName)
		assert.Equal(t, fernTestValueFromName, obj.FromName)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetPreviewText", func(t *testing.T) {
		obj := &UpdateEmailAutomationsRequestSettings{}
		var fernTestValuePreviewText *string
		obj.SetPreviewText(fernTestValuePreviewText)
		assert.Equal(t, fernTestValuePreviewText, obj.PreviewText)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetReplyTo", func(t *testing.T) {
		obj := &UpdateEmailAutomationsRequestSettings{}
		var fernTestValueReplyTo *string
		obj.SetReplyTo(fernTestValueReplyTo)
		assert.Equal(t, fernTestValueReplyTo, obj.ReplyTo)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSubjectLine", func(t *testing.T) {
		obj := &UpdateEmailAutomationsRequestSettings{}
		var fernTestValueSubjectLine *string
		obj.SetSubjectLine(fernTestValueSubjectLine)
		assert.Equal(t, fernTestValueSubjectLine, obj.SubjectLine)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetTitle", func(t *testing.T) {
		obj := &UpdateEmailAutomationsRequestSettings{}
		var fernTestValueTitle *string
		obj.SetTitle(fernTestValueTitle)
		assert.Equal(t, fernTestValueTitle, obj.Title)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestGettersUpdateEmailAutomationsRequestSettings(t *testing.T) {
	t.Run("GetFromName", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateEmailAutomationsRequestSettings{}
		var expected *string
		obj.FromName = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetFromName(), "getter should return the property value")
	})

	t.Run("GetFromName_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateEmailAutomationsRequestSettings{}
		obj.FromName = nil

		// Act & Assert
		assert.Nil(t, obj.GetFromName(), "getter should return nil when property is nil")
	})

	t.Run("GetFromName_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateEmailAutomationsRequestSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetFromName() // Should return zero value
	})

	t.Run("GetPreviewText", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateEmailAutomationsRequestSettings{}
		var expected *string
		obj.PreviewText = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetPreviewText(), "getter should return the property value")
	})

	t.Run("GetPreviewText_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateEmailAutomationsRequestSettings{}
		obj.PreviewText = nil

		// Act & Assert
		assert.Nil(t, obj.GetPreviewText(), "getter should return nil when property is nil")
	})

	t.Run("GetPreviewText_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateEmailAutomationsRequestSettings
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
		obj := &UpdateEmailAutomationsRequestSettings{}
		var expected *string
		obj.ReplyTo = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetReplyTo(), "getter should return the property value")
	})

	t.Run("GetReplyTo_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateEmailAutomationsRequestSettings{}
		obj.ReplyTo = nil

		// Act & Assert
		assert.Nil(t, obj.GetReplyTo(), "getter should return nil when property is nil")
	})

	t.Run("GetReplyTo_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateEmailAutomationsRequestSettings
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
		obj := &UpdateEmailAutomationsRequestSettings{}
		var expected *string
		obj.SubjectLine = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetSubjectLine(), "getter should return the property value")
	})

	t.Run("GetSubjectLine_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateEmailAutomationsRequestSettings{}
		obj.SubjectLine = nil

		// Act & Assert
		assert.Nil(t, obj.GetSubjectLine(), "getter should return nil when property is nil")
	})

	t.Run("GetSubjectLine_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateEmailAutomationsRequestSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetSubjectLine() // Should return zero value
	})

	t.Run("GetTitle", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateEmailAutomationsRequestSettings{}
		var expected *string
		obj.Title = expected

		// Act & Assert
		assert.Equal(t, expected, obj.GetTitle(), "getter should return the property value")
	})

	t.Run("GetTitle_NilValue", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateEmailAutomationsRequestSettings{}
		obj.Title = nil

		// Act & Assert
		assert.Nil(t, obj.GetTitle(), "getter should return nil when property is nil")
	})

	t.Run("GetTitle_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateEmailAutomationsRequestSettings
		// Should not panic - getters should handle nil receiver gracefully
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Getter panicked on nil receiver: %v", r)
			}
		}()
		_ = obj.GetTitle() // Should return zero value
	})

}

func TestSettersMarkExplicitUpdateEmailAutomationsRequestSettings(t *testing.T) {
	t.Run("SetFromName_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateEmailAutomationsRequestSettings{}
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

	t.Run("SetPreviewText_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateEmailAutomationsRequestSettings{}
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
		obj := &UpdateEmailAutomationsRequestSettings{}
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
		obj := &UpdateEmailAutomationsRequestSettings{}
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

	t.Run("SetTitle_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateEmailAutomationsRequestSettings{}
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

func TestSettersUpdateEmailAutomationsRequest(t *testing.T) {
	t.Run("SetWorkflowID", func(t *testing.T) {
		obj := &UpdateEmailAutomationsRequest{}
		var fernTestValueWorkflowID string
		obj.SetWorkflowID(fernTestValueWorkflowID)
		assert.Equal(t, fernTestValueWorkflowID, obj.WorkflowID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetWorkflowEmailID", func(t *testing.T) {
		obj := &UpdateEmailAutomationsRequest{}
		var fernTestValueWorkflowEmailID string
		obj.SetWorkflowEmailID(fernTestValueWorkflowEmailID)
		assert.Equal(t, fernTestValueWorkflowEmailID, obj.WorkflowEmailID)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetDelay", func(t *testing.T) {
		obj := &UpdateEmailAutomationsRequest{}
		var fernTestValueDelay *UpdateEmailAutomationsRequestDelay
		obj.SetDelay(fernTestValueDelay)
		assert.Equal(t, fernTestValueDelay, obj.Delay)
		assert.NotNil(t, obj.explicitFields)
	})

	t.Run("SetSettings", func(t *testing.T) {
		obj := &UpdateEmailAutomationsRequest{}
		var fernTestValueSettings *UpdateEmailAutomationsRequestSettings
		obj.SetSettings(fernTestValueSettings)
		assert.Equal(t, fernTestValueSettings, obj.Settings)
		assert.NotNil(t, obj.explicitFields)
	})

}

func TestSettersMarkExplicitUpdateEmailAutomationsRequest(t *testing.T) {
	t.Run("SetWorkflowID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateEmailAutomationsRequest{}
		var fernTestValueWorkflowID string

		// Act
		obj.SetWorkflowID(fernTestValueWorkflowID)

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

	t.Run("SetWorkflowEmailID_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateEmailAutomationsRequest{}
		var fernTestValueWorkflowEmailID string

		// Act
		obj.SetWorkflowEmailID(fernTestValueWorkflowEmailID)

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

	t.Run("SetDelay_MarksExplicit", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateEmailAutomationsRequest{}
		var fernTestValueDelay *UpdateEmailAutomationsRequestDelay

		// Act
		obj.SetDelay(fernTestValueDelay)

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
		obj := &UpdateEmailAutomationsRequest{}
		var fernTestValueSettings *UpdateEmailAutomationsRequestSettings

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

}

func TestJSONMarshalingAutomationWorkflow(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflow{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled AutomationWorkflow
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj AutomationWorkflow
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj AutomationWorkflow
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingAutomationWorkflowEmail(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmail{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled AutomationWorkflowEmail
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj AutomationWorkflowEmail
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj AutomationWorkflowEmail
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingAutomationWorkflowEmailDelay(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailDelay{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled AutomationWorkflowEmailDelay
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj AutomationWorkflowEmailDelay
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj AutomationWorkflowEmailDelay
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingAutomationWorkflowEmailLinksItem(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailLinksItem{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled AutomationWorkflowEmailLinksItem
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj AutomationWorkflowEmailLinksItem
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj AutomationWorkflowEmailLinksItem
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingAutomationWorkflowEmailRecipients(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailRecipients{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled AutomationWorkflowEmailRecipients
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj AutomationWorkflowEmailRecipients
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj AutomationWorkflowEmailRecipients
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingAutomationWorkflowEmailRecipientsSegmentOpts(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailRecipientsSegmentOpts{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled AutomationWorkflowEmailRecipientsSegmentOpts
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj AutomationWorkflowEmailRecipientsSegmentOpts
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj AutomationWorkflowEmailRecipientsSegmentOpts
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingAutomationWorkflowEmailReportSummary(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailReportSummary{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled AutomationWorkflowEmailReportSummary
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj AutomationWorkflowEmailReportSummary
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj AutomationWorkflowEmailReportSummary
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingAutomationWorkflowEmailSettings(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailSettings{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled AutomationWorkflowEmailSettings
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj AutomationWorkflowEmailSettings
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj AutomationWorkflowEmailSettings
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingAutomationWorkflowEmailSocialCard(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailSocialCard{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled AutomationWorkflowEmailSocialCard
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj AutomationWorkflowEmailSocialCard
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj AutomationWorkflowEmailSocialCard
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingAutomationWorkflowEmailTracking(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTracking{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled AutomationWorkflowEmailTracking
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj AutomationWorkflowEmailTracking
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj AutomationWorkflowEmailTracking
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingAutomationWorkflowEmailTrackingCapsule(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTrackingCapsule{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled AutomationWorkflowEmailTrackingCapsule
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj AutomationWorkflowEmailTrackingCapsule
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj AutomationWorkflowEmailTrackingCapsule
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingAutomationWorkflowEmailTrackingSalesforce(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTrackingSalesforce{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled AutomationWorkflowEmailTrackingSalesforce
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj AutomationWorkflowEmailTrackingSalesforce
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj AutomationWorkflowEmailTrackingSalesforce
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingAutomationWorkflowEmailTriggerSettings(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTriggerSettings{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled AutomationWorkflowEmailTriggerSettings
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj AutomationWorkflowEmailTriggerSettings
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj AutomationWorkflowEmailTriggerSettings
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingAutomationWorkflowEmailTriggerSettingsRuntime(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTriggerSettingsRuntime{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled AutomationWorkflowEmailTriggerSettingsRuntime
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj AutomationWorkflowEmailTriggerSettingsRuntime
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj AutomationWorkflowEmailTriggerSettingsRuntime
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingAutomationWorkflowEmailTriggerSettingsRuntimeHours(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowEmailTriggerSettingsRuntimeHours{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled AutomationWorkflowEmailTriggerSettingsRuntimeHours
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj AutomationWorkflowEmailTriggerSettingsRuntimeHours
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj AutomationWorkflowEmailTriggerSettingsRuntimeHours
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingAutomationWorkflowLinksItem(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowLinksItem{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled AutomationWorkflowLinksItem
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj AutomationWorkflowLinksItem
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj AutomationWorkflowLinksItem
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingAutomationWorkflowRecipients(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowRecipients{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled AutomationWorkflowRecipients
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj AutomationWorkflowRecipients
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj AutomationWorkflowRecipients
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingAutomationWorkflowReportSummary(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowReportSummary{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled AutomationWorkflowReportSummary
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj AutomationWorkflowReportSummary
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj AutomationWorkflowReportSummary
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingAutomationWorkflowSettings(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowSettings{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled AutomationWorkflowSettings
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj AutomationWorkflowSettings
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj AutomationWorkflowSettings
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingAutomationWorkflowTracking(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTracking{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled AutomationWorkflowTracking
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj AutomationWorkflowTracking
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj AutomationWorkflowTracking
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingAutomationWorkflowTrackingCapsule(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTrackingCapsule{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled AutomationWorkflowTrackingCapsule
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj AutomationWorkflowTrackingCapsule
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj AutomationWorkflowTrackingCapsule
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingAutomationWorkflowTrackingSalesforce(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTrackingSalesforce{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled AutomationWorkflowTrackingSalesforce
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj AutomationWorkflowTrackingSalesforce
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj AutomationWorkflowTrackingSalesforce
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingAutomationWorkflowTriggerSettings(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTriggerSettings{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled AutomationWorkflowTriggerSettings
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj AutomationWorkflowTriggerSettings
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj AutomationWorkflowTriggerSettings
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingAutomationWorkflowTriggerSettingsRuntime(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTriggerSettingsRuntime{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled AutomationWorkflowTriggerSettingsRuntime
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj AutomationWorkflowTriggerSettingsRuntime
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj AutomationWorkflowTriggerSettingsRuntime
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingAutomationWorkflowTriggerSettingsRuntimeHours(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &AutomationWorkflowTriggerSettingsRuntimeHours{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled AutomationWorkflowTriggerSettingsRuntimeHours
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj AutomationWorkflowTriggerSettingsRuntimeHours
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj AutomationWorkflowTriggerSettingsRuntimeHours
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingCreateAutomationsRequestRecipients(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateAutomationsRequestRecipients{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled CreateAutomationsRequestRecipients
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj CreateAutomationsRequestRecipients
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj CreateAutomationsRequestRecipients
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingCreateAutomationsRequestSettings(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateAutomationsRequestSettings{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled CreateAutomationsRequestSettings
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj CreateAutomationsRequestSettings
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj CreateAutomationsRequestSettings
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingCreateAutomationsRequestTriggerSettings(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &CreateAutomationsRequestTriggerSettings{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled CreateAutomationsRequestTriggerSettings
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj CreateAutomationsRequestTriggerSettings
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj CreateAutomationsRequestTriggerSettings
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingListAutomationsResponse(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListAutomationsResponse{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled ListAutomationsResponse
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj ListAutomationsResponse
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj ListAutomationsResponse
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingListAutomationsResponseLinksItem(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListAutomationsResponseLinksItem{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled ListAutomationsResponseLinksItem
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj ListAutomationsResponseLinksItem
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj ListAutomationsResponseLinksItem
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingListEmailQueueAutomationsResponse(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponse{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled ListEmailQueueAutomationsResponse
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj ListEmailQueueAutomationsResponse
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj ListEmailQueueAutomationsResponse
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingListEmailQueueAutomationsResponseLinksItemItem(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponseLinksItemItem{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled ListEmailQueueAutomationsResponseLinksItemItem
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj ListEmailQueueAutomationsResponseLinksItemItem
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj ListEmailQueueAutomationsResponseLinksItemItem
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingListEmailQueueAutomationsResponseQueueItem(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponseQueueItem{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled ListEmailQueueAutomationsResponseQueueItem
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj ListEmailQueueAutomationsResponseQueueItem
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj ListEmailQueueAutomationsResponseQueueItem
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingListEmailQueueAutomationsResponseQueueItemLinksItemItem(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailQueueAutomationsResponseQueueItemLinksItemItem{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled ListEmailQueueAutomationsResponseQueueItemLinksItemItem
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj ListEmailQueueAutomationsResponseQueueItemLinksItemItem
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj ListEmailQueueAutomationsResponseQueueItemLinksItemItem
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingListEmailsAutomationsResponse(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailsAutomationsResponse{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled ListEmailsAutomationsResponse
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj ListEmailsAutomationsResponse
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj ListEmailsAutomationsResponse
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingListEmailsAutomationsResponseLinksItemItem(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListEmailsAutomationsResponseLinksItemItem{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled ListEmailsAutomationsResponseLinksItemItem
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj ListEmailsAutomationsResponseLinksItemItem
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj ListEmailsAutomationsResponseLinksItemItem
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingListRemovedSubscribersAutomationsResponse(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListRemovedSubscribersAutomationsResponse{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled ListRemovedSubscribersAutomationsResponse
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj ListRemovedSubscribersAutomationsResponse
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj ListRemovedSubscribersAutomationsResponse
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingListRemovedSubscribersAutomationsResponseLinksItemItem(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &ListRemovedSubscribersAutomationsResponseLinksItemItem{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled ListRemovedSubscribersAutomationsResponseLinksItemItem
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj ListRemovedSubscribersAutomationsResponseLinksItemItem
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj ListRemovedSubscribersAutomationsResponseLinksItemItem
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingSubscriberInAutomationQueue(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberInAutomationQueue{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled SubscriberInAutomationQueue
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj SubscriberInAutomationQueue
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj SubscriberInAutomationQueue
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingSubscriberInAutomationQueueLinksItemItem(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberInAutomationQueueLinksItemItem{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled SubscriberInAutomationQueueLinksItemItem
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj SubscriberInAutomationQueueLinksItemItem
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj SubscriberInAutomationQueueLinksItemItem
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingSubscriberRemovedFromAutomationWorkflow(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberRemovedFromAutomationWorkflow{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled SubscriberRemovedFromAutomationWorkflow
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj SubscriberRemovedFromAutomationWorkflow
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj SubscriberRemovedFromAutomationWorkflow
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingSubscriberRemovedFromAutomationWorkflowLinksItemItem(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &SubscriberRemovedFromAutomationWorkflowLinksItemItem{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled SubscriberRemovedFromAutomationWorkflowLinksItemItem
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj SubscriberRemovedFromAutomationWorkflowLinksItemItem
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj SubscriberRemovedFromAutomationWorkflowLinksItemItem
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingUpdateEmailAutomationsRequestDelay(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateEmailAutomationsRequestDelay{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled UpdateEmailAutomationsRequestDelay
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj UpdateEmailAutomationsRequestDelay
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj UpdateEmailAutomationsRequestDelay
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestJSONMarshalingUpdateEmailAutomationsRequestSettings(t *testing.T) {
	t.Run("MarshalUnmarshal", func(t *testing.T) {
		t.Parallel()
		// Arrange
		obj := &UpdateEmailAutomationsRequestSettings{}

		// Act - Marshal to JSON
		data, err := json.Marshal(obj)
		require.NoError(t, err, "marshaling should succeed")
		assert.NotNil(t, data, "marshaled data should not be nil")
		assert.NotEmpty(t, data, "marshaled data should not be empty")

		// Unmarshal back and verify round-trip
		var unmarshaled UpdateEmailAutomationsRequestSettings
		err = json.Unmarshal(data, &unmarshaled)
		assert.NoError(t, err, "round-trip unmarshal should succeed")
	})

	t.Run("UnmarshalInvalidJSON", func(t *testing.T) {
		t.Parallel()
		var obj UpdateEmailAutomationsRequestSettings
		err := json.Unmarshal([]byte(`{invalid json}`), &obj)
		assert.Error(t, err, "unmarshaling invalid JSON should return an error")
	})

	t.Run("UnmarshalEmptyObject", func(t *testing.T) {
		t.Parallel()
		var obj UpdateEmailAutomationsRequestSettings
		err := json.Unmarshal([]byte(`{}`), &obj)
		assert.NoError(t, err, "unmarshaling empty object should succeed")
	})
}

func TestStringAutomationWorkflow(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &AutomationWorkflow{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflow
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringAutomationWorkflowEmail(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &AutomationWorkflowEmail{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmail
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringAutomationWorkflowEmailDelay(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &AutomationWorkflowEmailDelay{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailDelay
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringAutomationWorkflowEmailLinksItem(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &AutomationWorkflowEmailLinksItem{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailLinksItem
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringAutomationWorkflowEmailRecipients(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &AutomationWorkflowEmailRecipients{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailRecipients
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringAutomationWorkflowEmailRecipientsSegmentOpts(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &AutomationWorkflowEmailRecipientsSegmentOpts{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailRecipientsSegmentOpts
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringAutomationWorkflowEmailReportSummary(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &AutomationWorkflowEmailReportSummary{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailReportSummary
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringAutomationWorkflowEmailSettings(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &AutomationWorkflowEmailSettings{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailSettings
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringAutomationWorkflowEmailSocialCard(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &AutomationWorkflowEmailSocialCard{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailSocialCard
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringAutomationWorkflowEmailTracking(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &AutomationWorkflowEmailTracking{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailTracking
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringAutomationWorkflowEmailTrackingCapsule(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &AutomationWorkflowEmailTrackingCapsule{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailTrackingCapsule
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringAutomationWorkflowEmailTrackingSalesforce(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &AutomationWorkflowEmailTrackingSalesforce{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailTrackingSalesforce
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringAutomationWorkflowEmailTriggerSettings(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &AutomationWorkflowEmailTriggerSettings{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailTriggerSettings
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringAutomationWorkflowEmailTriggerSettingsRuntime(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &AutomationWorkflowEmailTriggerSettingsRuntime{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailTriggerSettingsRuntime
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringAutomationWorkflowEmailTriggerSettingsRuntimeHours(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &AutomationWorkflowEmailTriggerSettingsRuntimeHours{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowEmailTriggerSettingsRuntimeHours
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringAutomationWorkflowLinksItem(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &AutomationWorkflowLinksItem{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowLinksItem
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringAutomationWorkflowRecipients(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &AutomationWorkflowRecipients{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowRecipients
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringAutomationWorkflowReportSummary(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &AutomationWorkflowReportSummary{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowReportSummary
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringAutomationWorkflowSettings(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &AutomationWorkflowSettings{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowSettings
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringAutomationWorkflowTracking(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &AutomationWorkflowTracking{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowTracking
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringAutomationWorkflowTrackingCapsule(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &AutomationWorkflowTrackingCapsule{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowTrackingCapsule
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringAutomationWorkflowTrackingSalesforce(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &AutomationWorkflowTrackingSalesforce{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowTrackingSalesforce
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringAutomationWorkflowTriggerSettings(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &AutomationWorkflowTriggerSettings{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowTriggerSettings
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringAutomationWorkflowTriggerSettingsRuntime(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &AutomationWorkflowTriggerSettingsRuntime{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowTriggerSettingsRuntime
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringAutomationWorkflowTriggerSettingsRuntimeHours(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &AutomationWorkflowTriggerSettingsRuntimeHours{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *AutomationWorkflowTriggerSettingsRuntimeHours
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringCreateAutomationsRequestRecipients(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &CreateAutomationsRequestRecipients{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateAutomationsRequestRecipients
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringCreateAutomationsRequestSettings(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &CreateAutomationsRequestSettings{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateAutomationsRequestSettings
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringCreateAutomationsRequestTriggerSettings(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &CreateAutomationsRequestTriggerSettings{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *CreateAutomationsRequestTriggerSettings
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringListAutomationsResponse(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &ListAutomationsResponse{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListAutomationsResponse
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringListAutomationsResponseLinksItem(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &ListAutomationsResponseLinksItem{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListAutomationsResponseLinksItem
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringListEmailQueueAutomationsResponse(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &ListEmailQueueAutomationsResponse{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListEmailQueueAutomationsResponse
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringListEmailQueueAutomationsResponseLinksItemItem(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &ListEmailQueueAutomationsResponseLinksItemItem{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListEmailQueueAutomationsResponseLinksItemItem
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringListEmailQueueAutomationsResponseQueueItem(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &ListEmailQueueAutomationsResponseQueueItem{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListEmailQueueAutomationsResponseQueueItem
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringListEmailQueueAutomationsResponseQueueItemLinksItemItem(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &ListEmailQueueAutomationsResponseQueueItemLinksItemItem{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListEmailQueueAutomationsResponseQueueItemLinksItemItem
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringListEmailsAutomationsResponse(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &ListEmailsAutomationsResponse{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListEmailsAutomationsResponse
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringListEmailsAutomationsResponseLinksItemItem(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &ListEmailsAutomationsResponseLinksItemItem{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListEmailsAutomationsResponseLinksItemItem
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringListRemovedSubscribersAutomationsResponse(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &ListRemovedSubscribersAutomationsResponse{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListRemovedSubscribersAutomationsResponse
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringListRemovedSubscribersAutomationsResponseLinksItemItem(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &ListRemovedSubscribersAutomationsResponseLinksItemItem{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *ListRemovedSubscribersAutomationsResponseLinksItemItem
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringSubscriberInAutomationQueue(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &SubscriberInAutomationQueue{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *SubscriberInAutomationQueue
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringSubscriberInAutomationQueueLinksItemItem(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &SubscriberInAutomationQueueLinksItemItem{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *SubscriberInAutomationQueueLinksItemItem
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringSubscriberRemovedFromAutomationWorkflow(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &SubscriberRemovedFromAutomationWorkflow{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *SubscriberRemovedFromAutomationWorkflow
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringSubscriberRemovedFromAutomationWorkflowLinksItemItem(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &SubscriberRemovedFromAutomationWorkflowLinksItemItem{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *SubscriberRemovedFromAutomationWorkflowLinksItemItem
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringUpdateEmailAutomationsRequestDelay(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &UpdateEmailAutomationsRequestDelay{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateEmailAutomationsRequestDelay
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestStringUpdateEmailAutomationsRequestSettings(t *testing.T) {
	t.Run("StringMethod", func(t *testing.T) {
		t.Parallel()
		obj := &UpdateEmailAutomationsRequestSettings{}
		result := obj.String()
		assert.NotEmpty(t, result, "String() should return a non-empty representation")
	})

	t.Run("StringMethod_NilReceiver", func(t *testing.T) {
		t.Parallel()
		var obj *UpdateEmailAutomationsRequestSettings
		result := obj.String()
		assert.Equal(t, "<nil>", result, "String() should return <nil> for nil receiver")
	})
}

func TestEnumAutomationWorkflowEmailDelayAction(t *testing.T) {
	t.Run("NewFromString_previous_campaign_sent", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailDelayActionFromString("previous_campaign_sent")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailDelayAction("previous_campaign_sent"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_previous_campaign_opened", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailDelayActionFromString("previous_campaign_opened")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailDelayAction("previous_campaign_opened"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_previous_campaign_not_opened", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailDelayActionFromString("previous_campaign_not_opened")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailDelayAction("previous_campaign_not_opened"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_previous_campaign_clicked_any", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailDelayActionFromString("previous_campaign_clicked_any")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailDelayAction("previous_campaign_clicked_any"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_previous_campaign_not_clicked_any", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailDelayActionFromString("previous_campaign_not_clicked_any")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailDelayAction("previous_campaign_not_clicked_any"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_previous_campaign_specific_clicked", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailDelayActionFromString("previous_campaign_specific_clicked")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailDelayAction("previous_campaign_specific_clicked"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_ecomm_bought_any", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailDelayActionFromString("ecomm_bought_any")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailDelayAction("ecomm_bought_any"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_ecomm_bought_product", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailDelayActionFromString("ecomm_bought_product")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailDelayAction("ecomm_bought_product"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_ecomm_bought_category", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailDelayActionFromString("ecomm_bought_category")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailDelayAction("ecomm_bought_category"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_ecomm_not_bought_any", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailDelayActionFromString("ecomm_not_bought_any")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailDelayAction("ecomm_not_bought_any"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_ecomm_abandoned_cart", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailDelayActionFromString("ecomm_abandoned_cart")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailDelayAction("ecomm_abandoned_cart"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_campaign_sent", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailDelayActionFromString("campaign_sent")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailDelayAction("campaign_sent"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_opened_email", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailDelayActionFromString("opened_email")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailDelayAction("opened_email"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_not_opened_email", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailDelayActionFromString("not_opened_email")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailDelayAction("not_opened_email"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_clicked_email", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailDelayActionFromString("clicked_email")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailDelayAction("clicked_email"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_not_clicked_email", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailDelayActionFromString("not_clicked_email")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailDelayAction("not_clicked_email"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_campaign_specific_clicked", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailDelayActionFromString("campaign_specific_clicked")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailDelayAction("campaign_specific_clicked"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_manual", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailDelayActionFromString("manual")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailDelayAction("manual"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_signup", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailDelayActionFromString("signup")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailDelayAction("signup"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_merge_changed", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailDelayActionFromString("merge_changed")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailDelayAction("merge_changed"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_group_add", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailDelayActionFromString("group_add")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailDelayAction("group_add"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_group_remove", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailDelayActionFromString("group_remove")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailDelayAction("group_remove"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_mandrill_sent", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailDelayActionFromString("mandrill_sent")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailDelayAction("mandrill_sent"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_mandrill_opened", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailDelayActionFromString("mandrill_opened")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailDelayAction("mandrill_opened"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_mandrill_clicked", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailDelayActionFromString("mandrill_clicked")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailDelayAction("mandrill_clicked"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_mandrill_any", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailDelayActionFromString("mandrill_any")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailDelayAction("mandrill_any"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_api", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailDelayActionFromString("api")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailDelayAction("api"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_goal", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailDelayActionFromString("goal")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailDelayAction("goal"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_annual", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailDelayActionFromString("annual")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailDelayAction("annual"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_birthday", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailDelayActionFromString("birthday")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailDelayAction("birthday"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_date", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailDelayActionFromString("date")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailDelayAction("date"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_date_added", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailDelayActionFromString("date_added")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailDelayAction("date_added"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_tag_add", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailDelayActionFromString("tag_add")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailDelayAction("tag_add"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewAutomationWorkflowEmailDelayActionFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewAutomationWorkflowEmailDelayActionFromString("previous_campaign_sent")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestEnumAutomationWorkflowEmailDelayDirection(t *testing.T) {
	t.Run("NewFromString_before", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailDelayDirectionFromString("before")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailDelayDirection("before"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_after", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailDelayDirectionFromString("after")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailDelayDirection("after"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewAutomationWorkflowEmailDelayDirectionFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewAutomationWorkflowEmailDelayDirectionFromString("before")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestEnumAutomationWorkflowEmailDelayType(t *testing.T) {
	t.Run("NewFromString_now", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailDelayTypeFromString("now")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailDelayType("now"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_day", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailDelayTypeFromString("day")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailDelayType("day"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_hour", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailDelayTypeFromString("hour")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailDelayType("hour"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_week", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailDelayTypeFromString("week")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailDelayType("week"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewAutomationWorkflowEmailDelayTypeFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewAutomationWorkflowEmailDelayTypeFromString("now")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestEnumAutomationWorkflowEmailLinksItemMethod(t *testing.T) {
	t.Run("NewFromString_GET", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailLinksItemMethodFromString("GET")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailLinksItemMethod("GET"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_POST", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailLinksItemMethodFromString("POST")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailLinksItemMethod("POST"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_PUT", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailLinksItemMethodFromString("PUT")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailLinksItemMethod("PUT"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_PATCH", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailLinksItemMethodFromString("PATCH")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailLinksItemMethod("PATCH"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_DELETE", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailLinksItemMethodFromString("DELETE")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailLinksItemMethod("DELETE"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_OPTIONS", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailLinksItemMethodFromString("OPTIONS")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailLinksItemMethod("OPTIONS"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_HEAD", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailLinksItemMethodFromString("HEAD")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailLinksItemMethod("HEAD"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewAutomationWorkflowEmailLinksItemMethodFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewAutomationWorkflowEmailLinksItemMethodFromString("GET")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestEnumAutomationWorkflowEmailRecipientsSegmentOptsMatch(t *testing.T) {
	t.Run("NewFromString_any", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailRecipientsSegmentOptsMatchFromString("any")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailRecipientsSegmentOptsMatch("any"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_all", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailRecipientsSegmentOptsMatchFromString("all")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailRecipientsSegmentOptsMatch("all"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewAutomationWorkflowEmailRecipientsSegmentOptsMatchFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewAutomationWorkflowEmailRecipientsSegmentOptsMatchFromString("any")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestEnumAutomationWorkflowEmailStatus(t *testing.T) {
	t.Run("NewFromString_save", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailStatusFromString("save")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailStatus("save"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_paused", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailStatusFromString("paused")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailStatus("paused"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_sending", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailStatusFromString("sending")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailStatus("sending"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewAutomationWorkflowEmailStatusFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewAutomationWorkflowEmailStatusFromString("save")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestEnumAutomationWorkflowEmailTriggerSettingsRuntimeDaysItem(t *testing.T) {
	t.Run("NewFromString_sunday", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailTriggerSettingsRuntimeDaysItemFromString("sunday")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailTriggerSettingsRuntimeDaysItem("sunday"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_monday", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailTriggerSettingsRuntimeDaysItemFromString("monday")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailTriggerSettingsRuntimeDaysItem("monday"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_tuesday", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailTriggerSettingsRuntimeDaysItemFromString("tuesday")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailTriggerSettingsRuntimeDaysItem("tuesday"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_wednesday", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailTriggerSettingsRuntimeDaysItemFromString("wednesday")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailTriggerSettingsRuntimeDaysItem("wednesday"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_thursday", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailTriggerSettingsRuntimeDaysItemFromString("thursday")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailTriggerSettingsRuntimeDaysItem("thursday"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_friday", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailTriggerSettingsRuntimeDaysItemFromString("friday")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailTriggerSettingsRuntimeDaysItem("friday"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_saturday", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailTriggerSettingsRuntimeDaysItemFromString("saturday")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailTriggerSettingsRuntimeDaysItem("saturday"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewAutomationWorkflowEmailTriggerSettingsRuntimeDaysItemFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewAutomationWorkflowEmailTriggerSettingsRuntimeDaysItemFromString("sunday")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestEnumAutomationWorkflowEmailTriggerSettingsRuntimeHoursType(t *testing.T) {
	t.Run("NewFromString_send_asap", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailTriggerSettingsRuntimeHoursTypeFromString("send_asap")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailTriggerSettingsRuntimeHoursType("send_asap"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_send_between", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailTriggerSettingsRuntimeHoursTypeFromString("send_between")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailTriggerSettingsRuntimeHoursType("send_between"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_send_at", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailTriggerSettingsRuntimeHoursTypeFromString("send_at")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailTriggerSettingsRuntimeHoursType("send_at"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewAutomationWorkflowEmailTriggerSettingsRuntimeHoursTypeFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewAutomationWorkflowEmailTriggerSettingsRuntimeHoursTypeFromString("send_asap")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestEnumAutomationWorkflowEmailTriggerSettingsWorkflowType(t *testing.T) {
	t.Run("NewFromString_abandonedBrowse", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailTriggerSettingsWorkflowTypeFromString("abandonedBrowse")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailTriggerSettingsWorkflowType("abandonedBrowse"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_abandonedCart", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailTriggerSettingsWorkflowTypeFromString("abandonedCart")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailTriggerSettingsWorkflowType("abandonedCart"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_api", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailTriggerSettingsWorkflowTypeFromString("api")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailTriggerSettingsWorkflowType("api"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_bestCustomers", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailTriggerSettingsWorkflowTypeFromString("bestCustomers")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailTriggerSettingsWorkflowType("bestCustomers"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_categoryFollowup", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailTriggerSettingsWorkflowTypeFromString("categoryFollowup")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailTriggerSettingsWorkflowType("categoryFollowup"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_dateAdded", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailTriggerSettingsWorkflowTypeFromString("dateAdded")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailTriggerSettingsWorkflowType("dateAdded"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_emailFollowup", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailTriggerSettingsWorkflowTypeFromString("emailFollowup")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailTriggerSettingsWorkflowType("emailFollowup"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_emailSeries", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailTriggerSettingsWorkflowTypeFromString("emailSeries")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailTriggerSettingsWorkflowType("emailSeries"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_groupAdd", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailTriggerSettingsWorkflowTypeFromString("groupAdd")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailTriggerSettingsWorkflowType("groupAdd"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_groupRemove", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailTriggerSettingsWorkflowTypeFromString("groupRemove")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailTriggerSettingsWorkflowType("groupRemove"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_mandrill", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailTriggerSettingsWorkflowTypeFromString("mandrill")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailTriggerSettingsWorkflowType("mandrill"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_productFollowup", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailTriggerSettingsWorkflowTypeFromString("productFollowup")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailTriggerSettingsWorkflowType("productFollowup"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_purchaseFollowup", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailTriggerSettingsWorkflowTypeFromString("purchaseFollowup")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailTriggerSettingsWorkflowType("purchaseFollowup"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_recurringEvent", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailTriggerSettingsWorkflowTypeFromString("recurringEvent")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailTriggerSettingsWorkflowType("recurringEvent"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_specialEvent", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailTriggerSettingsWorkflowTypeFromString("specialEvent")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailTriggerSettingsWorkflowType("specialEvent"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_visitUrl", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailTriggerSettingsWorkflowTypeFromString("visitUrl")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailTriggerSettingsWorkflowType("visitUrl"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_welcomeSeries", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowEmailTriggerSettingsWorkflowTypeFromString("welcomeSeries")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowEmailTriggerSettingsWorkflowType("welcomeSeries"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewAutomationWorkflowEmailTriggerSettingsWorkflowTypeFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewAutomationWorkflowEmailTriggerSettingsWorkflowTypeFromString("abandonedBrowse")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestEnumAutomationWorkflowLinksItemMethod(t *testing.T) {
	t.Run("NewFromString_GET", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowLinksItemMethodFromString("GET")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowLinksItemMethod("GET"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_POST", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowLinksItemMethodFromString("POST")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowLinksItemMethod("POST"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_PUT", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowLinksItemMethodFromString("PUT")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowLinksItemMethod("PUT"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_PATCH", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowLinksItemMethodFromString("PATCH")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowLinksItemMethod("PATCH"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_DELETE", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowLinksItemMethodFromString("DELETE")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowLinksItemMethod("DELETE"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_OPTIONS", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowLinksItemMethodFromString("OPTIONS")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowLinksItemMethod("OPTIONS"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_HEAD", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowLinksItemMethodFromString("HEAD")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowLinksItemMethod("HEAD"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewAutomationWorkflowLinksItemMethodFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewAutomationWorkflowLinksItemMethodFromString("GET")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestEnumAutomationWorkflowStatus(t *testing.T) {
	t.Run("NewFromString_save", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowStatusFromString("save")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowStatus("save"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_paused", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowStatusFromString("paused")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowStatus("paused"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_sending", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowStatusFromString("sending")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowStatus("sending"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewAutomationWorkflowStatusFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewAutomationWorkflowStatusFromString("save")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestEnumAutomationWorkflowTriggerSettingsRuntimeDaysItem(t *testing.T) {
	t.Run("NewFromString_sunday", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowTriggerSettingsRuntimeDaysItemFromString("sunday")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowTriggerSettingsRuntimeDaysItem("sunday"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_monday", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowTriggerSettingsRuntimeDaysItemFromString("monday")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowTriggerSettingsRuntimeDaysItem("monday"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_tuesday", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowTriggerSettingsRuntimeDaysItemFromString("tuesday")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowTriggerSettingsRuntimeDaysItem("tuesday"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_wednesday", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowTriggerSettingsRuntimeDaysItemFromString("wednesday")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowTriggerSettingsRuntimeDaysItem("wednesday"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_thursday", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowTriggerSettingsRuntimeDaysItemFromString("thursday")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowTriggerSettingsRuntimeDaysItem("thursday"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_friday", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowTriggerSettingsRuntimeDaysItemFromString("friday")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowTriggerSettingsRuntimeDaysItem("friday"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_saturday", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowTriggerSettingsRuntimeDaysItemFromString("saturday")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowTriggerSettingsRuntimeDaysItem("saturday"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewAutomationWorkflowTriggerSettingsRuntimeDaysItemFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewAutomationWorkflowTriggerSettingsRuntimeDaysItemFromString("sunday")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestEnumAutomationWorkflowTriggerSettingsRuntimeHoursType(t *testing.T) {
	t.Run("NewFromString_send_asap", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowTriggerSettingsRuntimeHoursTypeFromString("send_asap")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowTriggerSettingsRuntimeHoursType("send_asap"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_send_between", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowTriggerSettingsRuntimeHoursTypeFromString("send_between")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowTriggerSettingsRuntimeHoursType("send_between"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_send_at", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowTriggerSettingsRuntimeHoursTypeFromString("send_at")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowTriggerSettingsRuntimeHoursType("send_at"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewAutomationWorkflowTriggerSettingsRuntimeHoursTypeFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewAutomationWorkflowTriggerSettingsRuntimeHoursTypeFromString("send_asap")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestEnumAutomationWorkflowTriggerSettingsWorkflowType(t *testing.T) {
	t.Run("NewFromString_abandonedBrowse", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowTriggerSettingsWorkflowTypeFromString("abandonedBrowse")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowTriggerSettingsWorkflowType("abandonedBrowse"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_abandonedCart", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowTriggerSettingsWorkflowTypeFromString("abandonedCart")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowTriggerSettingsWorkflowType("abandonedCart"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_api", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowTriggerSettingsWorkflowTypeFromString("api")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowTriggerSettingsWorkflowType("api"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_bestCustomers", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowTriggerSettingsWorkflowTypeFromString("bestCustomers")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowTriggerSettingsWorkflowType("bestCustomers"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_categoryFollowup", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowTriggerSettingsWorkflowTypeFromString("categoryFollowup")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowTriggerSettingsWorkflowType("categoryFollowup"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_dateAdded", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowTriggerSettingsWorkflowTypeFromString("dateAdded")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowTriggerSettingsWorkflowType("dateAdded"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_emailFollowup", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowTriggerSettingsWorkflowTypeFromString("emailFollowup")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowTriggerSettingsWorkflowType("emailFollowup"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_emailSeries", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowTriggerSettingsWorkflowTypeFromString("emailSeries")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowTriggerSettingsWorkflowType("emailSeries"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_groupAdd", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowTriggerSettingsWorkflowTypeFromString("groupAdd")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowTriggerSettingsWorkflowType("groupAdd"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_groupRemove", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowTriggerSettingsWorkflowTypeFromString("groupRemove")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowTriggerSettingsWorkflowType("groupRemove"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_mandrill", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowTriggerSettingsWorkflowTypeFromString("mandrill")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowTriggerSettingsWorkflowType("mandrill"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_productFollowup", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowTriggerSettingsWorkflowTypeFromString("productFollowup")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowTriggerSettingsWorkflowType("productFollowup"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_purchaseFollowup", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowTriggerSettingsWorkflowTypeFromString("purchaseFollowup")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowTriggerSettingsWorkflowType("purchaseFollowup"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_recurringEvent", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowTriggerSettingsWorkflowTypeFromString("recurringEvent")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowTriggerSettingsWorkflowType("recurringEvent"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_specialEvent", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowTriggerSettingsWorkflowTypeFromString("specialEvent")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowTriggerSettingsWorkflowType("specialEvent"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_visitUrl", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowTriggerSettingsWorkflowTypeFromString("visitUrl")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowTriggerSettingsWorkflowType("visitUrl"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_welcomeSeries", func(t *testing.T) {
		t.Parallel()
		val, err := NewAutomationWorkflowTriggerSettingsWorkflowTypeFromString("welcomeSeries")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, AutomationWorkflowTriggerSettingsWorkflowType("welcomeSeries"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewAutomationWorkflowTriggerSettingsWorkflowTypeFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewAutomationWorkflowTriggerSettingsWorkflowTypeFromString("abandonedBrowse")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestEnumCreateAutomationsRequestTriggerSettingsWorkflowType(t *testing.T) {
	t.Run("NewFromString_abandonedBrowse", func(t *testing.T) {
		t.Parallel()
		val, err := NewCreateAutomationsRequestTriggerSettingsWorkflowTypeFromString("abandonedBrowse")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CreateAutomationsRequestTriggerSettingsWorkflowType("abandonedBrowse"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_abandonedCart", func(t *testing.T) {
		t.Parallel()
		val, err := NewCreateAutomationsRequestTriggerSettingsWorkflowTypeFromString("abandonedCart")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CreateAutomationsRequestTriggerSettingsWorkflowType("abandonedCart"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_emailFollowup", func(t *testing.T) {
		t.Parallel()
		val, err := NewCreateAutomationsRequestTriggerSettingsWorkflowTypeFromString("emailFollowup")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CreateAutomationsRequestTriggerSettingsWorkflowType("emailFollowup"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_singleWelcome", func(t *testing.T) {
		t.Parallel()
		val, err := NewCreateAutomationsRequestTriggerSettingsWorkflowTypeFromString("singleWelcome")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, CreateAutomationsRequestTriggerSettingsWorkflowType("singleWelcome"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewCreateAutomationsRequestTriggerSettingsWorkflowTypeFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewCreateAutomationsRequestTriggerSettingsWorkflowTypeFromString("abandonedBrowse")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestEnumListAutomationsRequestStatus(t *testing.T) {
	t.Run("NewFromString_save", func(t *testing.T) {
		t.Parallel()
		val, err := NewListAutomationsRequestStatusFromString("save")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListAutomationsRequestStatus("save"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_paused", func(t *testing.T) {
		t.Parallel()
		val, err := NewListAutomationsRequestStatusFromString("paused")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListAutomationsRequestStatus("paused"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_sending", func(t *testing.T) {
		t.Parallel()
		val, err := NewListAutomationsRequestStatusFromString("sending")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListAutomationsRequestStatus("sending"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewListAutomationsRequestStatusFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewListAutomationsRequestStatusFromString("save")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestEnumListAutomationsResponseLinksItemMethod(t *testing.T) {
	t.Run("NewFromString_GET", func(t *testing.T) {
		t.Parallel()
		val, err := NewListAutomationsResponseLinksItemMethodFromString("GET")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListAutomationsResponseLinksItemMethod("GET"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_POST", func(t *testing.T) {
		t.Parallel()
		val, err := NewListAutomationsResponseLinksItemMethodFromString("POST")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListAutomationsResponseLinksItemMethod("POST"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_PUT", func(t *testing.T) {
		t.Parallel()
		val, err := NewListAutomationsResponseLinksItemMethodFromString("PUT")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListAutomationsResponseLinksItemMethod("PUT"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_PATCH", func(t *testing.T) {
		t.Parallel()
		val, err := NewListAutomationsResponseLinksItemMethodFromString("PATCH")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListAutomationsResponseLinksItemMethod("PATCH"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_DELETE", func(t *testing.T) {
		t.Parallel()
		val, err := NewListAutomationsResponseLinksItemMethodFromString("DELETE")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListAutomationsResponseLinksItemMethod("DELETE"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_OPTIONS", func(t *testing.T) {
		t.Parallel()
		val, err := NewListAutomationsResponseLinksItemMethodFromString("OPTIONS")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListAutomationsResponseLinksItemMethod("OPTIONS"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_HEAD", func(t *testing.T) {
		t.Parallel()
		val, err := NewListAutomationsResponseLinksItemMethodFromString("HEAD")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListAutomationsResponseLinksItemMethod("HEAD"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewListAutomationsResponseLinksItemMethodFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewListAutomationsResponseLinksItemMethodFromString("GET")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestEnumListEmailQueueAutomationsResponseLinksItemItemMethod(t *testing.T) {
	t.Run("NewFromString_GET", func(t *testing.T) {
		t.Parallel()
		val, err := NewListEmailQueueAutomationsResponseLinksItemItemMethodFromString("GET")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListEmailQueueAutomationsResponseLinksItemItemMethod("GET"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_POST", func(t *testing.T) {
		t.Parallel()
		val, err := NewListEmailQueueAutomationsResponseLinksItemItemMethodFromString("POST")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListEmailQueueAutomationsResponseLinksItemItemMethod("POST"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_PUT", func(t *testing.T) {
		t.Parallel()
		val, err := NewListEmailQueueAutomationsResponseLinksItemItemMethodFromString("PUT")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListEmailQueueAutomationsResponseLinksItemItemMethod("PUT"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_PATCH", func(t *testing.T) {
		t.Parallel()
		val, err := NewListEmailQueueAutomationsResponseLinksItemItemMethodFromString("PATCH")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListEmailQueueAutomationsResponseLinksItemItemMethod("PATCH"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_DELETE", func(t *testing.T) {
		t.Parallel()
		val, err := NewListEmailQueueAutomationsResponseLinksItemItemMethodFromString("DELETE")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListEmailQueueAutomationsResponseLinksItemItemMethod("DELETE"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_OPTIONS", func(t *testing.T) {
		t.Parallel()
		val, err := NewListEmailQueueAutomationsResponseLinksItemItemMethodFromString("OPTIONS")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListEmailQueueAutomationsResponseLinksItemItemMethod("OPTIONS"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_HEAD", func(t *testing.T) {
		t.Parallel()
		val, err := NewListEmailQueueAutomationsResponseLinksItemItemMethodFromString("HEAD")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListEmailQueueAutomationsResponseLinksItemItemMethod("HEAD"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewListEmailQueueAutomationsResponseLinksItemItemMethodFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewListEmailQueueAutomationsResponseLinksItemItemMethodFromString("GET")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestEnumListEmailQueueAutomationsResponseQueueItemLinksItemItemMethod(t *testing.T) {
	t.Run("NewFromString_GET", func(t *testing.T) {
		t.Parallel()
		val, err := NewListEmailQueueAutomationsResponseQueueItemLinksItemItemMethodFromString("GET")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListEmailQueueAutomationsResponseQueueItemLinksItemItemMethod("GET"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_POST", func(t *testing.T) {
		t.Parallel()
		val, err := NewListEmailQueueAutomationsResponseQueueItemLinksItemItemMethodFromString("POST")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListEmailQueueAutomationsResponseQueueItemLinksItemItemMethod("POST"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_PUT", func(t *testing.T) {
		t.Parallel()
		val, err := NewListEmailQueueAutomationsResponseQueueItemLinksItemItemMethodFromString("PUT")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListEmailQueueAutomationsResponseQueueItemLinksItemItemMethod("PUT"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_PATCH", func(t *testing.T) {
		t.Parallel()
		val, err := NewListEmailQueueAutomationsResponseQueueItemLinksItemItemMethodFromString("PATCH")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListEmailQueueAutomationsResponseQueueItemLinksItemItemMethod("PATCH"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_DELETE", func(t *testing.T) {
		t.Parallel()
		val, err := NewListEmailQueueAutomationsResponseQueueItemLinksItemItemMethodFromString("DELETE")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListEmailQueueAutomationsResponseQueueItemLinksItemItemMethod("DELETE"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_OPTIONS", func(t *testing.T) {
		t.Parallel()
		val, err := NewListEmailQueueAutomationsResponseQueueItemLinksItemItemMethodFromString("OPTIONS")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListEmailQueueAutomationsResponseQueueItemLinksItemItemMethod("OPTIONS"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_HEAD", func(t *testing.T) {
		t.Parallel()
		val, err := NewListEmailQueueAutomationsResponseQueueItemLinksItemItemMethodFromString("HEAD")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListEmailQueueAutomationsResponseQueueItemLinksItemItemMethod("HEAD"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewListEmailQueueAutomationsResponseQueueItemLinksItemItemMethodFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewListEmailQueueAutomationsResponseQueueItemLinksItemItemMethodFromString("GET")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestEnumListEmailsAutomationsResponseLinksItemItemMethod(t *testing.T) {
	t.Run("NewFromString_GET", func(t *testing.T) {
		t.Parallel()
		val, err := NewListEmailsAutomationsResponseLinksItemItemMethodFromString("GET")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListEmailsAutomationsResponseLinksItemItemMethod("GET"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_POST", func(t *testing.T) {
		t.Parallel()
		val, err := NewListEmailsAutomationsResponseLinksItemItemMethodFromString("POST")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListEmailsAutomationsResponseLinksItemItemMethod("POST"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_PUT", func(t *testing.T) {
		t.Parallel()
		val, err := NewListEmailsAutomationsResponseLinksItemItemMethodFromString("PUT")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListEmailsAutomationsResponseLinksItemItemMethod("PUT"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_PATCH", func(t *testing.T) {
		t.Parallel()
		val, err := NewListEmailsAutomationsResponseLinksItemItemMethodFromString("PATCH")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListEmailsAutomationsResponseLinksItemItemMethod("PATCH"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_DELETE", func(t *testing.T) {
		t.Parallel()
		val, err := NewListEmailsAutomationsResponseLinksItemItemMethodFromString("DELETE")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListEmailsAutomationsResponseLinksItemItemMethod("DELETE"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_OPTIONS", func(t *testing.T) {
		t.Parallel()
		val, err := NewListEmailsAutomationsResponseLinksItemItemMethodFromString("OPTIONS")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListEmailsAutomationsResponseLinksItemItemMethod("OPTIONS"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_HEAD", func(t *testing.T) {
		t.Parallel()
		val, err := NewListEmailsAutomationsResponseLinksItemItemMethodFromString("HEAD")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListEmailsAutomationsResponseLinksItemItemMethod("HEAD"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewListEmailsAutomationsResponseLinksItemItemMethodFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewListEmailsAutomationsResponseLinksItemItemMethodFromString("GET")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestEnumListRemovedSubscribersAutomationsResponseLinksItemItemMethod(t *testing.T) {
	t.Run("NewFromString_GET", func(t *testing.T) {
		t.Parallel()
		val, err := NewListRemovedSubscribersAutomationsResponseLinksItemItemMethodFromString("GET")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListRemovedSubscribersAutomationsResponseLinksItemItemMethod("GET"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_POST", func(t *testing.T) {
		t.Parallel()
		val, err := NewListRemovedSubscribersAutomationsResponseLinksItemItemMethodFromString("POST")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListRemovedSubscribersAutomationsResponseLinksItemItemMethod("POST"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_PUT", func(t *testing.T) {
		t.Parallel()
		val, err := NewListRemovedSubscribersAutomationsResponseLinksItemItemMethodFromString("PUT")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListRemovedSubscribersAutomationsResponseLinksItemItemMethod("PUT"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_PATCH", func(t *testing.T) {
		t.Parallel()
		val, err := NewListRemovedSubscribersAutomationsResponseLinksItemItemMethodFromString("PATCH")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListRemovedSubscribersAutomationsResponseLinksItemItemMethod("PATCH"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_DELETE", func(t *testing.T) {
		t.Parallel()
		val, err := NewListRemovedSubscribersAutomationsResponseLinksItemItemMethodFromString("DELETE")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListRemovedSubscribersAutomationsResponseLinksItemItemMethod("DELETE"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_OPTIONS", func(t *testing.T) {
		t.Parallel()
		val, err := NewListRemovedSubscribersAutomationsResponseLinksItemItemMethodFromString("OPTIONS")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListRemovedSubscribersAutomationsResponseLinksItemItemMethod("OPTIONS"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_HEAD", func(t *testing.T) {
		t.Parallel()
		val, err := NewListRemovedSubscribersAutomationsResponseLinksItemItemMethodFromString("HEAD")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, ListRemovedSubscribersAutomationsResponseLinksItemItemMethod("HEAD"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewListRemovedSubscribersAutomationsResponseLinksItemItemMethodFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewListRemovedSubscribersAutomationsResponseLinksItemItemMethodFromString("GET")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestEnumSubscriberInAutomationQueueLinksItemItemMethod(t *testing.T) {
	t.Run("NewFromString_GET", func(t *testing.T) {
		t.Parallel()
		val, err := NewSubscriberInAutomationQueueLinksItemItemMethodFromString("GET")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, SubscriberInAutomationQueueLinksItemItemMethod("GET"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_POST", func(t *testing.T) {
		t.Parallel()
		val, err := NewSubscriberInAutomationQueueLinksItemItemMethodFromString("POST")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, SubscriberInAutomationQueueLinksItemItemMethod("POST"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_PUT", func(t *testing.T) {
		t.Parallel()
		val, err := NewSubscriberInAutomationQueueLinksItemItemMethodFromString("PUT")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, SubscriberInAutomationQueueLinksItemItemMethod("PUT"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_PATCH", func(t *testing.T) {
		t.Parallel()
		val, err := NewSubscriberInAutomationQueueLinksItemItemMethodFromString("PATCH")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, SubscriberInAutomationQueueLinksItemItemMethod("PATCH"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_DELETE", func(t *testing.T) {
		t.Parallel()
		val, err := NewSubscriberInAutomationQueueLinksItemItemMethodFromString("DELETE")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, SubscriberInAutomationQueueLinksItemItemMethod("DELETE"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_OPTIONS", func(t *testing.T) {
		t.Parallel()
		val, err := NewSubscriberInAutomationQueueLinksItemItemMethodFromString("OPTIONS")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, SubscriberInAutomationQueueLinksItemItemMethod("OPTIONS"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_HEAD", func(t *testing.T) {
		t.Parallel()
		val, err := NewSubscriberInAutomationQueueLinksItemItemMethodFromString("HEAD")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, SubscriberInAutomationQueueLinksItemItemMethod("HEAD"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewSubscriberInAutomationQueueLinksItemItemMethodFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewSubscriberInAutomationQueueLinksItemItemMethodFromString("GET")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestEnumSubscriberRemovedFromAutomationWorkflowLinksItemItemMethod(t *testing.T) {
	t.Run("NewFromString_GET", func(t *testing.T) {
		t.Parallel()
		val, err := NewSubscriberRemovedFromAutomationWorkflowLinksItemItemMethodFromString("GET")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, SubscriberRemovedFromAutomationWorkflowLinksItemItemMethod("GET"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_POST", func(t *testing.T) {
		t.Parallel()
		val, err := NewSubscriberRemovedFromAutomationWorkflowLinksItemItemMethodFromString("POST")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, SubscriberRemovedFromAutomationWorkflowLinksItemItemMethod("POST"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_PUT", func(t *testing.T) {
		t.Parallel()
		val, err := NewSubscriberRemovedFromAutomationWorkflowLinksItemItemMethodFromString("PUT")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, SubscriberRemovedFromAutomationWorkflowLinksItemItemMethod("PUT"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_PATCH", func(t *testing.T) {
		t.Parallel()
		val, err := NewSubscriberRemovedFromAutomationWorkflowLinksItemItemMethodFromString("PATCH")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, SubscriberRemovedFromAutomationWorkflowLinksItemItemMethod("PATCH"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_DELETE", func(t *testing.T) {
		t.Parallel()
		val, err := NewSubscriberRemovedFromAutomationWorkflowLinksItemItemMethodFromString("DELETE")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, SubscriberRemovedFromAutomationWorkflowLinksItemItemMethod("DELETE"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_OPTIONS", func(t *testing.T) {
		t.Parallel()
		val, err := NewSubscriberRemovedFromAutomationWorkflowLinksItemItemMethodFromString("OPTIONS")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, SubscriberRemovedFromAutomationWorkflowLinksItemItemMethod("OPTIONS"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_HEAD", func(t *testing.T) {
		t.Parallel()
		val, err := NewSubscriberRemovedFromAutomationWorkflowLinksItemItemMethodFromString("HEAD")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, SubscriberRemovedFromAutomationWorkflowLinksItemItemMethod("HEAD"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewSubscriberRemovedFromAutomationWorkflowLinksItemItemMethodFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewSubscriberRemovedFromAutomationWorkflowLinksItemItemMethodFromString("GET")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestEnumUpdateEmailAutomationsRequestDelayAction(t *testing.T) {
	t.Run("NewFromString_signup", func(t *testing.T) {
		t.Parallel()
		val, err := NewUpdateEmailAutomationsRequestDelayActionFromString("signup")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, UpdateEmailAutomationsRequestDelayAction("signup"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_ecomm_abandoned_browse", func(t *testing.T) {
		t.Parallel()
		val, err := NewUpdateEmailAutomationsRequestDelayActionFromString("ecomm_abandoned_browse")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, UpdateEmailAutomationsRequestDelayAction("ecomm_abandoned_browse"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_ecomm_abandoned_cart", func(t *testing.T) {
		t.Parallel()
		val, err := NewUpdateEmailAutomationsRequestDelayActionFromString("ecomm_abandoned_cart")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, UpdateEmailAutomationsRequestDelayAction("ecomm_abandoned_cart"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewUpdateEmailAutomationsRequestDelayActionFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewUpdateEmailAutomationsRequestDelayActionFromString("signup")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestEnumUpdateEmailAutomationsRequestDelayDirection(t *testing.T) {
	t.Run("NewFromString_after", func(t *testing.T) {
		t.Parallel()
		val, err := NewUpdateEmailAutomationsRequestDelayDirectionFromString("after")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, UpdateEmailAutomationsRequestDelayDirection("after"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewUpdateEmailAutomationsRequestDelayDirectionFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewUpdateEmailAutomationsRequestDelayDirectionFromString("after")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestEnumUpdateEmailAutomationsRequestDelayType(t *testing.T) {
	t.Run("NewFromString_now", func(t *testing.T) {
		t.Parallel()
		val, err := NewUpdateEmailAutomationsRequestDelayTypeFromString("now")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, UpdateEmailAutomationsRequestDelayType("now"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_day", func(t *testing.T) {
		t.Parallel()
		val, err := NewUpdateEmailAutomationsRequestDelayTypeFromString("day")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, UpdateEmailAutomationsRequestDelayType("day"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_hour", func(t *testing.T) {
		t.Parallel()
		val, err := NewUpdateEmailAutomationsRequestDelayTypeFromString("hour")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, UpdateEmailAutomationsRequestDelayType("hour"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_week", func(t *testing.T) {
		t.Parallel()
		val, err := NewUpdateEmailAutomationsRequestDelayTypeFromString("week")
		assert.NoError(t, err, "valid enum value should not return error")
		assert.Equal(t, UpdateEmailAutomationsRequestDelayType("week"), val, "enum value should match expected wire value")
	})

	t.Run("NewFromString_Invalid", func(t *testing.T) {
		_, err := NewUpdateEmailAutomationsRequestDelayTypeFromString("invalid_value_that_does_not_exist")
		assert.Error(t, err)
	})

	t.Run("Ptr", func(t *testing.T) {
		val, err := NewUpdateEmailAutomationsRequestDelayTypeFromString("now")
		assert.NoError(t, err)
		ptr := val.Ptr()
		assert.NotNil(t, ptr)
		assert.Equal(t, val, *ptr)
	})
}

func TestExtraPropertiesAutomationWorkflow(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &AutomationWorkflow{}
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
		var obj *AutomationWorkflow
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesAutomationWorkflowEmail(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &AutomationWorkflowEmail{}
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
		var obj *AutomationWorkflowEmail
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesAutomationWorkflowEmailDelay(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &AutomationWorkflowEmailDelay{}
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
		var obj *AutomationWorkflowEmailDelay
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesAutomationWorkflowEmailLinksItem(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &AutomationWorkflowEmailLinksItem{}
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
		var obj *AutomationWorkflowEmailLinksItem
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesAutomationWorkflowEmailRecipients(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &AutomationWorkflowEmailRecipients{}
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
		var obj *AutomationWorkflowEmailRecipients
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesAutomationWorkflowEmailRecipientsSegmentOpts(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &AutomationWorkflowEmailRecipientsSegmentOpts{}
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
		var obj *AutomationWorkflowEmailRecipientsSegmentOpts
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesAutomationWorkflowEmailReportSummary(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &AutomationWorkflowEmailReportSummary{}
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
		var obj *AutomationWorkflowEmailReportSummary
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesAutomationWorkflowEmailSettings(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &AutomationWorkflowEmailSettings{}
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
		var obj *AutomationWorkflowEmailSettings
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesAutomationWorkflowEmailSocialCard(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &AutomationWorkflowEmailSocialCard{}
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
		var obj *AutomationWorkflowEmailSocialCard
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesAutomationWorkflowEmailTracking(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &AutomationWorkflowEmailTracking{}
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
		var obj *AutomationWorkflowEmailTracking
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesAutomationWorkflowEmailTrackingCapsule(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &AutomationWorkflowEmailTrackingCapsule{}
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
		var obj *AutomationWorkflowEmailTrackingCapsule
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesAutomationWorkflowEmailTrackingSalesforce(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &AutomationWorkflowEmailTrackingSalesforce{}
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
		var obj *AutomationWorkflowEmailTrackingSalesforce
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesAutomationWorkflowEmailTriggerSettings(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &AutomationWorkflowEmailTriggerSettings{}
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
		var obj *AutomationWorkflowEmailTriggerSettings
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesAutomationWorkflowEmailTriggerSettingsRuntime(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &AutomationWorkflowEmailTriggerSettingsRuntime{}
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
		var obj *AutomationWorkflowEmailTriggerSettingsRuntime
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesAutomationWorkflowEmailTriggerSettingsRuntimeHours(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &AutomationWorkflowEmailTriggerSettingsRuntimeHours{}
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
		var obj *AutomationWorkflowEmailTriggerSettingsRuntimeHours
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesAutomationWorkflowLinksItem(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &AutomationWorkflowLinksItem{}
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
		var obj *AutomationWorkflowLinksItem
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesAutomationWorkflowRecipients(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &AutomationWorkflowRecipients{}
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
		var obj *AutomationWorkflowRecipients
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesAutomationWorkflowReportSummary(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &AutomationWorkflowReportSummary{}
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
		var obj *AutomationWorkflowReportSummary
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesAutomationWorkflowSettings(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &AutomationWorkflowSettings{}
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
		var obj *AutomationWorkflowSettings
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesAutomationWorkflowTracking(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &AutomationWorkflowTracking{}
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
		var obj *AutomationWorkflowTracking
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesAutomationWorkflowTrackingCapsule(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &AutomationWorkflowTrackingCapsule{}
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
		var obj *AutomationWorkflowTrackingCapsule
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesAutomationWorkflowTrackingSalesforce(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &AutomationWorkflowTrackingSalesforce{}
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
		var obj *AutomationWorkflowTrackingSalesforce
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesAutomationWorkflowTriggerSettings(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &AutomationWorkflowTriggerSettings{}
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
		var obj *AutomationWorkflowTriggerSettings
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesAutomationWorkflowTriggerSettingsRuntime(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &AutomationWorkflowTriggerSettingsRuntime{}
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
		var obj *AutomationWorkflowTriggerSettingsRuntime
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesAutomationWorkflowTriggerSettingsRuntimeHours(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &AutomationWorkflowTriggerSettingsRuntimeHours{}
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
		var obj *AutomationWorkflowTriggerSettingsRuntimeHours
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesCreateAutomationsRequestRecipients(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &CreateAutomationsRequestRecipients{}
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
		var obj *CreateAutomationsRequestRecipients
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesCreateAutomationsRequestSettings(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &CreateAutomationsRequestSettings{}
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
		var obj *CreateAutomationsRequestSettings
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesCreateAutomationsRequestTriggerSettings(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &CreateAutomationsRequestTriggerSettings{}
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
		var obj *CreateAutomationsRequestTriggerSettings
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesListAutomationsResponse(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &ListAutomationsResponse{}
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
		var obj *ListAutomationsResponse
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesListAutomationsResponseLinksItem(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &ListAutomationsResponseLinksItem{}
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
		var obj *ListAutomationsResponseLinksItem
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesListEmailQueueAutomationsResponse(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &ListEmailQueueAutomationsResponse{}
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
		var obj *ListEmailQueueAutomationsResponse
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesListEmailQueueAutomationsResponseLinksItemItem(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &ListEmailQueueAutomationsResponseLinksItemItem{}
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
		var obj *ListEmailQueueAutomationsResponseLinksItemItem
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesListEmailQueueAutomationsResponseQueueItem(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &ListEmailQueueAutomationsResponseQueueItem{}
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
		var obj *ListEmailQueueAutomationsResponseQueueItem
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesListEmailQueueAutomationsResponseQueueItemLinksItemItem(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &ListEmailQueueAutomationsResponseQueueItemLinksItemItem{}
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
		var obj *ListEmailQueueAutomationsResponseQueueItemLinksItemItem
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesListEmailsAutomationsResponse(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &ListEmailsAutomationsResponse{}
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
		var obj *ListEmailsAutomationsResponse
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesListEmailsAutomationsResponseLinksItemItem(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &ListEmailsAutomationsResponseLinksItemItem{}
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
		var obj *ListEmailsAutomationsResponseLinksItemItem
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesListRemovedSubscribersAutomationsResponse(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &ListRemovedSubscribersAutomationsResponse{}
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
		var obj *ListRemovedSubscribersAutomationsResponse
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesListRemovedSubscribersAutomationsResponseLinksItemItem(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &ListRemovedSubscribersAutomationsResponseLinksItemItem{}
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
		var obj *ListRemovedSubscribersAutomationsResponseLinksItemItem
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesSubscriberInAutomationQueue(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &SubscriberInAutomationQueue{}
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
		var obj *SubscriberInAutomationQueue
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesSubscriberInAutomationQueueLinksItemItem(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &SubscriberInAutomationQueueLinksItemItem{}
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
		var obj *SubscriberInAutomationQueueLinksItemItem
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesSubscriberRemovedFromAutomationWorkflow(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &SubscriberRemovedFromAutomationWorkflow{}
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
		var obj *SubscriberRemovedFromAutomationWorkflow
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesSubscriberRemovedFromAutomationWorkflowLinksItemItem(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &SubscriberRemovedFromAutomationWorkflowLinksItemItem{}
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
		var obj *SubscriberRemovedFromAutomationWorkflowLinksItemItem
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesUpdateEmailAutomationsRequestDelay(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &UpdateEmailAutomationsRequestDelay{}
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
		var obj *UpdateEmailAutomationsRequestDelay
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}

func TestExtraPropertiesUpdateEmailAutomationsRequestSettings(t *testing.T) {
	t.Run("GetExtraProperties", func(t *testing.T) {
		t.Parallel()
		obj := &UpdateEmailAutomationsRequestSettings{}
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
		var obj *UpdateEmailAutomationsRequestSettings
		extraProps := obj.GetExtraProperties()
		assert.Nil(t, extraProps, "nil receiver should return nil without panicking")
	})
}
