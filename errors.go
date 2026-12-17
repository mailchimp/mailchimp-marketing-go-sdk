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
	core "github.com/mailchimp/mailchimp-marketing-go-sdk/core"
)

// The request body was too large. Please split the batch into multiple requests of smaller size.
type ContentTooLargeError struct {
	*core.APIError
	Body *ContentTooLargeErrorBody
}

func (c *ContentTooLargeError) UnmarshalJSON(data []byte) error {
	var body *ContentTooLargeErrorBody
	if err := json.Unmarshal(data, &body); err != nil {
		return err
	}
	c.StatusCode = 413
	c.Body = body
	return nil
}

func (c *ContentTooLargeError) MarshalJSON() ([]byte, error) {
	return json.Marshal(c.Body)
}

func (c *ContentTooLargeError) Unwrap() error {
	return c.APIError
}

func (c *ContentTooLargeError) GetBody() *ContentTooLargeErrorBody {
	if c == nil {
		return nil
	}
	return c.Body
}
