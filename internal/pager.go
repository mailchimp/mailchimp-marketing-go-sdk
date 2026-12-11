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

package internal

import (
	"context"

	"github.com/mailchimp/mailchimp-marketing-go-sdk/core"
)

// PagerMode represents the different types of pagination modes.
type PagerMode uint

// The available set of pagination modes.
const (
	PagerModeCursor PagerMode = iota + 1
	PagerModeOffset
)

// Pager is the primary abstraction used to call paginated APIs.
type Pager[
	Cursor comparable,
	Response any,
	Results any,
] struct {
	mode             PagerMode
	caller           *Caller
	prepareCall      PageRequestFunc[Cursor]
	readPageResponse PageResponseFunc[Cursor, Response, Results]
}

// PageRequestFunc prepares the *CallParams from the given page request.
type PageRequestFunc[Cursor comparable] func(request *core.PageRequest[Cursor]) *CallParams

// PageResponseFunc extracts the next page information from the response.
type PageResponseFunc[
	Cursor comparable,
	Response any,
	Results any,
] func(Response) *core.PageResponse[Cursor, Results, Response]

// NewCursorPager constructs a new Pager that fetches pages from a paginated endpoint.
func NewCursorPager[Cursor comparable, Response any, Results any](
	caller *Caller,
	prepareCall PageRequestFunc[Cursor],
	readPageResponse PageResponseFunc[Cursor, Response, Results],
) *Pager[Cursor, Response, Results] {
	return &Pager[Cursor, Response, Results]{
		mode:             PagerModeCursor,
		caller:           caller,
		prepareCall:      prepareCall,
		readPageResponse: readPageResponse,
	}
}

// NewOffsetPager constructs a new Pager that fetches pages from an offset paginated endpoint.
func NewOffsetPager[Cursor comparable, Response any, Results any](
	caller *Caller,
	prepareCall PageRequestFunc[Cursor],
	readPageResponse PageResponseFunc[Cursor, Response, Results],
) *Pager[Cursor, Response, Results] {
	return &Pager[Cursor, Response, Results]{
		mode:             PagerModeOffset,
		caller:           caller,
		prepareCall:      prepareCall,
		readPageResponse: readPageResponse,
	}
}

// GetPage retrieves the page associated with the given cursor.
func (p *Pager[
	Cursor,
	Response,
	Results,
]) GetPage(ctx context.Context, cursor Cursor) (*core.Page[Cursor, Results, Response], error) {
	var response Response
	pageRequest := &core.PageRequest[Cursor]{
		Cursor:   cursor,
		Response: &response,
	}

	callParams := p.prepareCall(pageRequest)
	httpResponse, err := p.caller.Call(ctx, callParams)
	if err != nil {
		return nil, err
	}

	pageResponse := p.readPageResponse(response)

	if p.mode == PagerModeOffset {
		return &core.Page[Cursor, Results, Response]{
			Results:     pageResponse.Results,
			Response:    pageResponse.Response,
			RawResponse: *pageResponse,
			StatusCode:  httpResponse.StatusCode,
			Header:      httpResponse.Header,
			NextPageFunc: func(ctx context.Context) (*core.Page[Cursor, Results, Response], error) {
				page, err := p.GetPage(ctx, pageResponse.Next)
				if err != nil {
					return nil, err
				}
				if len(page.Results) == 0 {
					return nil, core.ErrNoPages
				}
				return page, nil
			},
		}, nil
	}

	return &core.Page[Cursor, Results, Response]{
		Results:     pageResponse.Results,
		Response:    pageResponse.Response,
		RawResponse: *pageResponse,
		StatusCode:  httpResponse.StatusCode,
		Header:      httpResponse.Header,
		NextPageFunc: func(ctx context.Context) (*core.Page[Cursor, Results, Response], error) {
			if pageResponse.Done {
				return nil, core.ErrNoPages
			}
			return p.GetPage(ctx, pageResponse.Next)
		},
	}, nil
}
