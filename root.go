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
	listRootRequestFieldFields        = big.NewInt(1 << 0)
	listRootRequestFieldExcludeFields = big.NewInt(1 << 1)
)

type ListRootRequest struct {
	// A comma-separated list of fields to return. Reference parameters of sub-objects with dot notation.
	Fields []*string `json:"-" url:"fields,omitempty"`
	// A comma-separated list of fields to exclude. Reference parameters of sub-objects with dot notation.
	ExcludeFields []*string `json:"-" url:"exclude_fields,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`
}

func (l *ListRootRequest) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetFields sets the Fields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListRootRequest) SetFields(fields []*string) {
	l.Fields = fields
	l.require(listRootRequestFieldFields)
}

// SetExcludeFields sets the ExcludeFields field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListRootRequest) SetExcludeFields(excludeFields []*string) {
	l.ExcludeFields = excludeFields
	l.require(listRootRequestFieldExcludeFields)
}

var (
	listRootResponseFieldLinks            = big.NewInt(1 << 0)
	listRootResponseFieldAccountID        = big.NewInt(1 << 1)
	listRootResponseFieldAccountIndustry  = big.NewInt(1 << 2)
	listRootResponseFieldAccountName      = big.NewInt(1 << 3)
	listRootResponseFieldAccountTimezone  = big.NewInt(1 << 4)
	listRootResponseFieldAvatarURL        = big.NewInt(1 << 5)
	listRootResponseFieldContact          = big.NewInt(1 << 6)
	listRootResponseFieldEmail            = big.NewInt(1 << 7)
	listRootResponseFieldFirstName        = big.NewInt(1 << 8)
	listRootResponseFieldFirstPayment     = big.NewInt(1 << 9)
	listRootResponseFieldIndustryStats    = big.NewInt(1 << 10)
	listRootResponseFieldLastLogin        = big.NewInt(1 << 11)
	listRootResponseFieldLastName         = big.NewInt(1 << 12)
	listRootResponseFieldLoginID          = big.NewInt(1 << 13)
	listRootResponseFieldMemberSince      = big.NewInt(1 << 14)
	listRootResponseFieldPricingPlanType  = big.NewInt(1 << 15)
	listRootResponseFieldProEnabled       = big.NewInt(1 << 16)
	listRootResponseFieldRole             = big.NewInt(1 << 17)
	listRootResponseFieldTotalSubscribers = big.NewInt(1 << 18)
	listRootResponseFieldUsername         = big.NewInt(1 << 19)
)

// The API root resource links to all other resources available in the API.
type ListRootResponse struct {
	// A list of link types and descriptions for the API schema documents.
	Links []*ListRootResponseLinksItem `json:"_links,omitempty" url:"_links,omitempty"`
	// The Mailchimp account ID.
	AccountID *string `json:"account_id,omitempty" url:"account_id,omitempty"`
	// The user-specified industry associated with the account.
	AccountIndustry *string `json:"account_industry,omitempty" url:"account_industry,omitempty"`
	// The name of the account.
	AccountName *string `json:"account_name,omitempty" url:"account_name,omitempty"`
	// The timezone currently set for the account.
	AccountTimezone *string `json:"account_timezone,omitempty" url:"account_timezone,omitempty"`
	// URL of the avatar for the user.
	AvatarURL *string `json:"avatar_url,omitempty" url:"avatar_url,omitempty"`
	// Information about the account contact.
	Contact *ListRootResponseContact `json:"contact,omitempty" url:"contact,omitempty"`
	// The account email address.
	Email *string `json:"email,omitempty" url:"email,omitempty"`
	// The first name tied to the account.
	FirstName *string `json:"first_name,omitempty" url:"first_name,omitempty"`
	// Date of first payment for monthly plans.
	FirstPayment *ListRootResponseFirstPayment `json:"first_payment,omitempty" url:"first_payment,omitempty"`
	// The [average campaign statistics](https://mailchimp.com/resources/research/email-marketing-benchmarks/?utm_source=mc-api&utm_medium=docs&utm_campaign=apidocs) for all campaigns in the account's specified industry.
	IndustryStats *ListRootResponseIndustryStats `json:"industry_stats,omitempty" url:"industry_stats,omitempty"`
	// The date and time of the last login for this account in ISO 8601 format.
	LastLogin *time.Time `json:"last_login,omitempty" url:"last_login,omitempty"`
	// The last name tied to the account.
	LastName *string `json:"last_name,omitempty" url:"last_name,omitempty"`
	// The ID associated with the user who owns this API key. If you can login to multiple accounts, this ID will be the same for each account.
	LoginID *string `json:"login_id,omitempty" url:"login_id,omitempty"`
	// The date and time that the account was created in ISO 8601 format.
	MemberSince *time.Time `json:"member_since,omitempty" url:"member_since,omitempty"`
	// The type of pricing plan the account is on.
	PricingPlanType *ListRootResponsePricingPlanType `json:"pricing_plan_type,omitempty" url:"pricing_plan_type,omitempty"`
	// Legacy - whether the account includes [Mailchimp Pro](https://mailchimp.com/help/about-legacy-pricing-plan/).
	ProEnabled *bool `json:"pro_enabled,omitempty" url:"pro_enabled,omitempty"`
	// The [user role](https://mailchimp.com/help/manage-user-levels-in-your-account/) for the account.
	Role *string `json:"role,omitempty" url:"role,omitempty"`
	// The total number of subscribers across all lists in the account.
	TotalSubscribers *int `json:"total_subscribers,omitempty" url:"total_subscribers,omitempty"`
	// The username tied to the account.
	Username *string `json:"username,omitempty" url:"username,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListRootResponse) GetLinks() []*ListRootResponseLinksItem {
	if l == nil {
		return nil
	}
	return l.Links
}

func (l *ListRootResponse) GetAccountID() *string {
	if l == nil {
		return nil
	}
	return l.AccountID
}

func (l *ListRootResponse) GetAccountIndustry() *string {
	if l == nil {
		return nil
	}
	return l.AccountIndustry
}

func (l *ListRootResponse) GetAccountName() *string {
	if l == nil {
		return nil
	}
	return l.AccountName
}

func (l *ListRootResponse) GetAccountTimezone() *string {
	if l == nil {
		return nil
	}
	return l.AccountTimezone
}

func (l *ListRootResponse) GetAvatarURL() *string {
	if l == nil {
		return nil
	}
	return l.AvatarURL
}

func (l *ListRootResponse) GetContact() *ListRootResponseContact {
	if l == nil {
		return nil
	}
	return l.Contact
}

func (l *ListRootResponse) GetEmail() *string {
	if l == nil {
		return nil
	}
	return l.Email
}

func (l *ListRootResponse) GetFirstName() *string {
	if l == nil {
		return nil
	}
	return l.FirstName
}

func (l *ListRootResponse) GetFirstPayment() *ListRootResponseFirstPayment {
	if l == nil {
		return nil
	}
	return l.FirstPayment
}

func (l *ListRootResponse) GetIndustryStats() *ListRootResponseIndustryStats {
	if l == nil {
		return nil
	}
	return l.IndustryStats
}

func (l *ListRootResponse) GetLastLogin() *time.Time {
	if l == nil {
		return nil
	}
	return l.LastLogin
}

func (l *ListRootResponse) GetLastName() *string {
	if l == nil {
		return nil
	}
	return l.LastName
}

func (l *ListRootResponse) GetLoginID() *string {
	if l == nil {
		return nil
	}
	return l.LoginID
}

func (l *ListRootResponse) GetMemberSince() *time.Time {
	if l == nil {
		return nil
	}
	return l.MemberSince
}

func (l *ListRootResponse) GetPricingPlanType() *ListRootResponsePricingPlanType {
	if l == nil {
		return nil
	}
	return l.PricingPlanType
}

func (l *ListRootResponse) GetProEnabled() *bool {
	if l == nil {
		return nil
	}
	return l.ProEnabled
}

func (l *ListRootResponse) GetRole() *string {
	if l == nil {
		return nil
	}
	return l.Role
}

func (l *ListRootResponse) GetTotalSubscribers() *int {
	if l == nil {
		return nil
	}
	return l.TotalSubscribers
}

func (l *ListRootResponse) GetUsername() *string {
	if l == nil {
		return nil
	}
	return l.Username
}

func (l *ListRootResponse) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListRootResponse) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetLinks sets the Links field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListRootResponse) SetLinks(links []*ListRootResponseLinksItem) {
	l.Links = links
	l.require(listRootResponseFieldLinks)
}

// SetAccountID sets the AccountID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListRootResponse) SetAccountID(accountID *string) {
	l.AccountID = accountID
	l.require(listRootResponseFieldAccountID)
}

// SetAccountIndustry sets the AccountIndustry field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListRootResponse) SetAccountIndustry(accountIndustry *string) {
	l.AccountIndustry = accountIndustry
	l.require(listRootResponseFieldAccountIndustry)
}

// SetAccountName sets the AccountName field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListRootResponse) SetAccountName(accountName *string) {
	l.AccountName = accountName
	l.require(listRootResponseFieldAccountName)
}

// SetAccountTimezone sets the AccountTimezone field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListRootResponse) SetAccountTimezone(accountTimezone *string) {
	l.AccountTimezone = accountTimezone
	l.require(listRootResponseFieldAccountTimezone)
}

// SetAvatarURL sets the AvatarURL field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListRootResponse) SetAvatarURL(avatarURL *string) {
	l.AvatarURL = avatarURL
	l.require(listRootResponseFieldAvatarURL)
}

// SetContact sets the Contact field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListRootResponse) SetContact(contact *ListRootResponseContact) {
	l.Contact = contact
	l.require(listRootResponseFieldContact)
}

// SetEmail sets the Email field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListRootResponse) SetEmail(email *string) {
	l.Email = email
	l.require(listRootResponseFieldEmail)
}

// SetFirstName sets the FirstName field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListRootResponse) SetFirstName(firstName *string) {
	l.FirstName = firstName
	l.require(listRootResponseFieldFirstName)
}

// SetFirstPayment sets the FirstPayment field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListRootResponse) SetFirstPayment(firstPayment *ListRootResponseFirstPayment) {
	l.FirstPayment = firstPayment
	l.require(listRootResponseFieldFirstPayment)
}

// SetIndustryStats sets the IndustryStats field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListRootResponse) SetIndustryStats(industryStats *ListRootResponseIndustryStats) {
	l.IndustryStats = industryStats
	l.require(listRootResponseFieldIndustryStats)
}

// SetLastLogin sets the LastLogin field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListRootResponse) SetLastLogin(lastLogin *time.Time) {
	l.LastLogin = lastLogin
	l.require(listRootResponseFieldLastLogin)
}

// SetLastName sets the LastName field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListRootResponse) SetLastName(lastName *string) {
	l.LastName = lastName
	l.require(listRootResponseFieldLastName)
}

// SetLoginID sets the LoginID field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListRootResponse) SetLoginID(loginID *string) {
	l.LoginID = loginID
	l.require(listRootResponseFieldLoginID)
}

// SetMemberSince sets the MemberSince field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListRootResponse) SetMemberSince(memberSince *time.Time) {
	l.MemberSince = memberSince
	l.require(listRootResponseFieldMemberSince)
}

// SetPricingPlanType sets the PricingPlanType field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListRootResponse) SetPricingPlanType(pricingPlanType *ListRootResponsePricingPlanType) {
	l.PricingPlanType = pricingPlanType
	l.require(listRootResponseFieldPricingPlanType)
}

// SetProEnabled sets the ProEnabled field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListRootResponse) SetProEnabled(proEnabled *bool) {
	l.ProEnabled = proEnabled
	l.require(listRootResponseFieldProEnabled)
}

// SetRole sets the Role field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListRootResponse) SetRole(role *string) {
	l.Role = role
	l.require(listRootResponseFieldRole)
}

// SetTotalSubscribers sets the TotalSubscribers field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListRootResponse) SetTotalSubscribers(totalSubscribers *int) {
	l.TotalSubscribers = totalSubscribers
	l.require(listRootResponseFieldTotalSubscribers)
}

// SetUsername sets the Username field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListRootResponse) SetUsername(username *string) {
	l.Username = username
	l.require(listRootResponseFieldUsername)
}

func (l *ListRootResponse) UnmarshalJSON(data []byte) error {
	type embed ListRootResponse
	var unmarshaler = struct {
		embed
		LastLogin   *internal.DateTime `json:"last_login,omitempty"`
		MemberSince *internal.DateTime `json:"member_since,omitempty"`
	}{
		embed: embed(*l),
	}
	if err := json.Unmarshal(data, &unmarshaler); err != nil {
		return err
	}
	*l = ListRootResponse(unmarshaler.embed)
	l.LastLogin = unmarshaler.LastLogin.TimePtr()
	l.MemberSince = unmarshaler.MemberSince.TimePtr()
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListRootResponse) MarshalJSON() ([]byte, error) {
	type embed ListRootResponse
	var marshaler = struct {
		embed
		LastLogin   *internal.DateTime `json:"last_login,omitempty"`
		MemberSince *internal.DateTime `json:"member_since,omitempty"`
	}{
		embed:       embed(*l),
		LastLogin:   internal.NewOptionalDateTime(l.LastLogin),
		MemberSince: internal.NewOptionalDateTime(l.MemberSince),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListRootResponse) String() string {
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
	listRootResponseContactFieldAddr1   = big.NewInt(1 << 0)
	listRootResponseContactFieldAddr2   = big.NewInt(1 << 1)
	listRootResponseContactFieldCity    = big.NewInt(1 << 2)
	listRootResponseContactFieldCompany = big.NewInt(1 << 3)
	listRootResponseContactFieldCountry = big.NewInt(1 << 4)
	listRootResponseContactFieldState   = big.NewInt(1 << 5)
	listRootResponseContactFieldZip     = big.NewInt(1 << 6)
)

// Information about the account contact.
type ListRootResponseContact struct {
	// The street address for the account contact.
	Addr1 *string `json:"addr1,omitempty" url:"addr1,omitempty"`
	// The street address for the account contact.
	Addr2 *string `json:"addr2,omitempty" url:"addr2,omitempty"`
	// The city for the account contact.
	City *string `json:"city,omitempty" url:"city,omitempty"`
	// The company name for the account.
	Company *string `json:"company,omitempty" url:"company,omitempty"`
	// The country for the account contact.
	Country *string `json:"country,omitempty" url:"country,omitempty"`
	// The state for the account contact.
	State *string `json:"state,omitempty" url:"state,omitempty"`
	// The zip code for the account contact.
	Zip *string `json:"zip,omitempty" url:"zip,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListRootResponseContact) GetAddr1() *string {
	if l == nil {
		return nil
	}
	return l.Addr1
}

func (l *ListRootResponseContact) GetAddr2() *string {
	if l == nil {
		return nil
	}
	return l.Addr2
}

func (l *ListRootResponseContact) GetCity() *string {
	if l == nil {
		return nil
	}
	return l.City
}

func (l *ListRootResponseContact) GetCompany() *string {
	if l == nil {
		return nil
	}
	return l.Company
}

func (l *ListRootResponseContact) GetCountry() *string {
	if l == nil {
		return nil
	}
	return l.Country
}

func (l *ListRootResponseContact) GetState() *string {
	if l == nil {
		return nil
	}
	return l.State
}

func (l *ListRootResponseContact) GetZip() *string {
	if l == nil {
		return nil
	}
	return l.Zip
}

func (l *ListRootResponseContact) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListRootResponseContact) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetAddr1 sets the Addr1 field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListRootResponseContact) SetAddr1(addr1 *string) {
	l.Addr1 = addr1
	l.require(listRootResponseContactFieldAddr1)
}

// SetAddr2 sets the Addr2 field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListRootResponseContact) SetAddr2(addr2 *string) {
	l.Addr2 = addr2
	l.require(listRootResponseContactFieldAddr2)
}

// SetCity sets the City field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListRootResponseContact) SetCity(city *string) {
	l.City = city
	l.require(listRootResponseContactFieldCity)
}

// SetCompany sets the Company field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListRootResponseContact) SetCompany(company *string) {
	l.Company = company
	l.require(listRootResponseContactFieldCompany)
}

// SetCountry sets the Country field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListRootResponseContact) SetCountry(country *string) {
	l.Country = country
	l.require(listRootResponseContactFieldCountry)
}

// SetState sets the State field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListRootResponseContact) SetState(state *string) {
	l.State = state
	l.require(listRootResponseContactFieldState)
}

// SetZip sets the Zip field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListRootResponseContact) SetZip(zip *string) {
	l.Zip = zip
	l.require(listRootResponseContactFieldZip)
}

func (l *ListRootResponseContact) UnmarshalJSON(data []byte) error {
	type unmarshaler ListRootResponseContact
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListRootResponseContact(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListRootResponseContact) MarshalJSON() ([]byte, error) {
	type embed ListRootResponseContact
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListRootResponseContact) String() string {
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

// Date of first payment for monthly plans.
type ListRootResponseFirstPayment struct {
	DateTime                        time.Time
	ListRootResponseFirstPaymentOne ListRootResponseFirstPaymentOne

	typ string
}

func (l *ListRootResponseFirstPayment) GetDateTime() time.Time {
	if l == nil {
		return time.Time{}
	}
	return l.DateTime
}

func (l *ListRootResponseFirstPayment) GetListRootResponseFirstPaymentOne() ListRootResponseFirstPaymentOne {
	if l == nil {
		return ""
	}
	return l.ListRootResponseFirstPaymentOne
}

func (l *ListRootResponseFirstPayment) UnmarshalJSON(data []byte) error {
	var valueDateTime *internal.DateTime
	if err := json.Unmarshal(data, &valueDateTime); err == nil {
		l.typ = "DateTime"
		l.DateTime = valueDateTime.Time()
		return nil
	}
	var valueListRootResponseFirstPaymentOne ListRootResponseFirstPaymentOne
	if err := json.Unmarshal(data, &valueListRootResponseFirstPaymentOne); err == nil {
		l.typ = "ListRootResponseFirstPaymentOne"
		l.ListRootResponseFirstPaymentOne = valueListRootResponseFirstPaymentOne
		return nil
	}
	return fmt.Errorf("%s cannot be deserialized as a %T", data, l)
}

func (l ListRootResponseFirstPayment) MarshalJSON() ([]byte, error) {
	if l.typ == "DateTime" || !l.DateTime.IsZero() {
		return json.Marshal(internal.NewDateTime(l.DateTime))
	}
	if l.typ == "ListRootResponseFirstPaymentOne" || l.ListRootResponseFirstPaymentOne != "" {
		return json.Marshal(l.ListRootResponseFirstPaymentOne)
	}
	return nil, fmt.Errorf("type %T does not include a non-empty union type", l)
}

type ListRootResponseFirstPaymentVisitor interface {
	VisitDateTime(time.Time) error
	VisitListRootResponseFirstPaymentOne(ListRootResponseFirstPaymentOne) error
}

func (l *ListRootResponseFirstPayment) Accept(visitor ListRootResponseFirstPaymentVisitor) error {
	if l.typ == "DateTime" || !l.DateTime.IsZero() {
		return visitor.VisitDateTime(l.DateTime)
	}
	if l.typ == "ListRootResponseFirstPaymentOne" || l.ListRootResponseFirstPaymentOne != "" {
		return visitor.VisitListRootResponseFirstPaymentOne(l.ListRootResponseFirstPaymentOne)
	}
	return fmt.Errorf("type %T does not include a non-empty union type", l)
}

type ListRootResponseFirstPaymentOne string

const (
	ListRootResponseFirstPaymentOneEmpty ListRootResponseFirstPaymentOne = ""
)

func NewListRootResponseFirstPaymentOneFromString(s string) (ListRootResponseFirstPaymentOne, error) {
	switch s {
	case "":
		return ListRootResponseFirstPaymentOneEmpty, nil
	}
	var t ListRootResponseFirstPaymentOne
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListRootResponseFirstPaymentOne) Ptr() *ListRootResponseFirstPaymentOne {
	return &l
}

var (
	listRootResponseIndustryStatsFieldBounceRate = big.NewInt(1 << 0)
	listRootResponseIndustryStatsFieldClickRate  = big.NewInt(1 << 1)
	listRootResponseIndustryStatsFieldOpenRate   = big.NewInt(1 << 2)
)

// The [average campaign statistics](https://mailchimp.com/resources/research/email-marketing-benchmarks/?utm_source=mc-api&utm_medium=docs&utm_campaign=apidocs) for all campaigns in the account's specified industry.
type ListRootResponseIndustryStats struct {
	// The average bounce rate for all campaigns in the account's specified industry.
	BounceRate *float64 `json:"bounce_rate,omitempty" url:"bounce_rate,omitempty"`
	// The average unique click rate for all campaigns in the account's specified industry.
	ClickRate *float64 `json:"click_rate,omitempty" url:"click_rate,omitempty"`
	// The average unique open rate for all campaigns in the account's specified industry.
	OpenRate *float64 `json:"open_rate,omitempty" url:"open_rate,omitempty"`

	// Private bitmask of fields set to an explicit value and therefore not to be omitted
	explicitFields *big.Int `json:"-" url:"-"`

	extraProperties map[string]interface{}
	rawJSON         json.RawMessage
}

func (l *ListRootResponseIndustryStats) GetBounceRate() *float64 {
	if l == nil {
		return nil
	}
	return l.BounceRate
}

func (l *ListRootResponseIndustryStats) GetClickRate() *float64 {
	if l == nil {
		return nil
	}
	return l.ClickRate
}

func (l *ListRootResponseIndustryStats) GetOpenRate() *float64 {
	if l == nil {
		return nil
	}
	return l.OpenRate
}

func (l *ListRootResponseIndustryStats) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListRootResponseIndustryStats) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetBounceRate sets the BounceRate field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListRootResponseIndustryStats) SetBounceRate(bounceRate *float64) {
	l.BounceRate = bounceRate
	l.require(listRootResponseIndustryStatsFieldBounceRate)
}

// SetClickRate sets the ClickRate field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListRootResponseIndustryStats) SetClickRate(clickRate *float64) {
	l.ClickRate = clickRate
	l.require(listRootResponseIndustryStatsFieldClickRate)
}

// SetOpenRate sets the OpenRate field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListRootResponseIndustryStats) SetOpenRate(openRate *float64) {
	l.OpenRate = openRate
	l.require(listRootResponseIndustryStatsFieldOpenRate)
}

func (l *ListRootResponseIndustryStats) UnmarshalJSON(data []byte) error {
	type unmarshaler ListRootResponseIndustryStats
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListRootResponseIndustryStats(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListRootResponseIndustryStats) MarshalJSON() ([]byte, error) {
	type embed ListRootResponseIndustryStats
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListRootResponseIndustryStats) String() string {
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
	listRootResponseLinksItemFieldHref         = big.NewInt(1 << 0)
	listRootResponseLinksItemFieldMethod       = big.NewInt(1 << 1)
	listRootResponseLinksItemFieldRel          = big.NewInt(1 << 2)
	listRootResponseLinksItemFieldSchema       = big.NewInt(1 << 3)
	listRootResponseLinksItemFieldTargetSchema = big.NewInt(1 << 4)
)

// This object represents a link from the resource where it is found to another resource or action that may be performed.
type ListRootResponseLinksItem struct {
	// This property contains a fully-qualified URL that can be called to retrieve the linked resource or perform the linked action.
	Href *string `json:"href,omitempty" url:"href,omitempty"`
	// The HTTP method that should be used when accessing the URL defined in 'href'.
	Method *ListRootResponseLinksItemMethod `json:"method,omitempty" url:"method,omitempty"`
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

func (l *ListRootResponseLinksItem) GetHref() *string {
	if l == nil {
		return nil
	}
	return l.Href
}

func (l *ListRootResponseLinksItem) GetMethod() *ListRootResponseLinksItemMethod {
	if l == nil {
		return nil
	}
	return l.Method
}

func (l *ListRootResponseLinksItem) GetRel() *string {
	if l == nil {
		return nil
	}
	return l.Rel
}

func (l *ListRootResponseLinksItem) GetSchema() *string {
	if l == nil {
		return nil
	}
	return l.Schema
}

func (l *ListRootResponseLinksItem) GetTargetSchema() *string {
	if l == nil {
		return nil
	}
	return l.TargetSchema
}

func (l *ListRootResponseLinksItem) GetExtraProperties() map[string]interface{} {
	if l == nil {
		return nil
	}
	return l.extraProperties
}

func (l *ListRootResponseLinksItem) require(field *big.Int) {
	next := new(big.Int)
	if l.explicitFields != nil {
		next.Set(l.explicitFields)
	}
	next.Or(next, field)
	l.explicitFields = next
}

// SetHref sets the Href field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListRootResponseLinksItem) SetHref(href *string) {
	l.Href = href
	l.require(listRootResponseLinksItemFieldHref)
}

// SetMethod sets the Method field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListRootResponseLinksItem) SetMethod(method *ListRootResponseLinksItemMethod) {
	l.Method = method
	l.require(listRootResponseLinksItemFieldMethod)
}

// SetRel sets the Rel field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListRootResponseLinksItem) SetRel(rel *string) {
	l.Rel = rel
	l.require(listRootResponseLinksItemFieldRel)
}

// SetSchema sets the Schema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListRootResponseLinksItem) SetSchema(schema *string) {
	l.Schema = schema
	l.require(listRootResponseLinksItemFieldSchema)
}

// SetTargetSchema sets the TargetSchema field and marks it as non-optional;
// this prevents an empty or null value for this field from being omitted during serialization.
func (l *ListRootResponseLinksItem) SetTargetSchema(targetSchema *string) {
	l.TargetSchema = targetSchema
	l.require(listRootResponseLinksItemFieldTargetSchema)
}

func (l *ListRootResponseLinksItem) UnmarshalJSON(data []byte) error {
	type unmarshaler ListRootResponseLinksItem
	var value unmarshaler
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*l = ListRootResponseLinksItem(value)
	extraProperties, err := internal.ExtractExtraProperties(data, *l)
	if err != nil {
		return err
	}
	l.extraProperties = extraProperties
	l.rawJSON = json.RawMessage(data)
	return nil
}

func (l *ListRootResponseLinksItem) MarshalJSON() ([]byte, error) {
	type embed ListRootResponseLinksItem
	var marshaler = struct {
		embed
	}{
		embed: embed(*l),
	}
	explicitMarshaler := internal.HandleExplicitFields(marshaler, l.explicitFields)
	return json.Marshal(explicitMarshaler)
}

func (l *ListRootResponseLinksItem) String() string {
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
type ListRootResponseLinksItemMethod string

const (
	ListRootResponseLinksItemMethodGet     ListRootResponseLinksItemMethod = "GET"
	ListRootResponseLinksItemMethodPost    ListRootResponseLinksItemMethod = "POST"
	ListRootResponseLinksItemMethodPut     ListRootResponseLinksItemMethod = "PUT"
	ListRootResponseLinksItemMethodPatch   ListRootResponseLinksItemMethod = "PATCH"
	ListRootResponseLinksItemMethodDelete  ListRootResponseLinksItemMethod = "DELETE"
	ListRootResponseLinksItemMethodOptions ListRootResponseLinksItemMethod = "OPTIONS"
	ListRootResponseLinksItemMethodHead    ListRootResponseLinksItemMethod = "HEAD"
)

func NewListRootResponseLinksItemMethodFromString(s string) (ListRootResponseLinksItemMethod, error) {
	switch s {
	case "GET":
		return ListRootResponseLinksItemMethodGet, nil
	case "POST":
		return ListRootResponseLinksItemMethodPost, nil
	case "PUT":
		return ListRootResponseLinksItemMethodPut, nil
	case "PATCH":
		return ListRootResponseLinksItemMethodPatch, nil
	case "DELETE":
		return ListRootResponseLinksItemMethodDelete, nil
	case "OPTIONS":
		return ListRootResponseLinksItemMethodOptions, nil
	case "HEAD":
		return ListRootResponseLinksItemMethodHead, nil
	}
	var t ListRootResponseLinksItemMethod
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListRootResponseLinksItemMethod) Ptr() *ListRootResponseLinksItemMethod {
	return &l
}

// The type of pricing plan the account is on.
type ListRootResponsePricingPlanType string

const (
	ListRootResponsePricingPlanTypeMonthly     ListRootResponsePricingPlanType = "monthly"
	ListRootResponsePricingPlanTypePayAsYouGo  ListRootResponsePricingPlanType = "pay_as_you_go"
	ListRootResponsePricingPlanTypeForeverFree ListRootResponsePricingPlanType = "forever_free"
)

func NewListRootResponsePricingPlanTypeFromString(s string) (ListRootResponsePricingPlanType, error) {
	switch s {
	case "monthly":
		return ListRootResponsePricingPlanTypeMonthly, nil
	case "pay_as_you_go":
		return ListRootResponsePricingPlanTypePayAsYouGo, nil
	case "forever_free":
		return ListRootResponsePricingPlanTypeForeverFree, nil
	}
	var t ListRootResponsePricingPlanType
	return "", fmt.Errorf("%s is not a valid %T", s, t)
}

func (l ListRootResponsePricingPlanType) Ptr() *ListRootResponsePricingPlanType {
	return &l
}
