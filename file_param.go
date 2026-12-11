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

package api

import (
	"io"
)

// FileParam is a file type suitable for multipart/form-data uploads.
type FileParam struct {
	io.Reader
	filename    string
	contentType string
}

// FileParamOption adapts the behavior of the FileParam. No options are
// implemented yet, but this interface allows for future extensibility.
type FileParamOption interface {
	apply()
}

// NewFileParam returns a *FileParam type suitable for multipart/form-data uploads. All file
// upload endpoints accept a simple io.Reader, which is usually created by opening a file
// via os.Open.
//
// However, some endpoints require additional metadata about the file such as a specific
// Content-Type or custom filename. FileParam makes it easier to create the correct type
// signature for these endpoints.
func NewFileParam(
	reader io.Reader,
	filename string,
	contentType string,
	opts ...FileParamOption,
) *FileParam {
	return &FileParam{
		Reader:      reader,
		filename:    filename,
		contentType: contentType,
	}
}

func (f *FileParam) Name() string        { return f.filename }
func (f *FileParam) ContentType() string { return f.contentType }
