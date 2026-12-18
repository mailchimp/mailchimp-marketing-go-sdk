// Integration tests for github.com/mailchimp/mailchimp-marketing-go-sdk.
//
// These tests resolve the SDK as a module dependency (see run.sh) and make
// real requests to https://api.mailchimp.com. The steps run in order because
// later steps use IDs from earlier ones, and the test cleans up the member
// and contact it creates.
package integration

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	mailchimp "github.com/mailchimp/mailchimp-marketing-go-sdk"
	"github.com/mailchimp/mailchimp-marketing-go-sdk/client"
	"github.com/mailchimp/mailchimp-marketing-go-sdk/option"
)

var (
	token     string
	baseEmail string
	runID     string
)

func TestMain(m *testing.M) {
	token = os.Getenv("MAILCHIMP_MARKETING_INTEGRATION_TEST_TOKEN")
	baseEmail = os.Getenv("MAILCHIMP_MARKETING_INTEGRATION_TEST_EMAIL")
	if token == "" || baseEmail == "" {
		fmt.Fprintln(os.Stderr, "MAILCHIMP_MARKETING_INTEGRATION_TEST_TOKEN and MAILCHIMP_MARKETING_INTEGRATION_TEST_EMAIL must be set")
		os.Exit(1)
	}

	// Tag each run's addresses so parallel or repeated runs never collide.
	if id := os.Getenv("GITHUB_RUN_ID"); id != "" {
		attempt := os.Getenv("GITHUB_RUN_ATTEMPT")
		if attempt == "" {
			attempt = "1"
		}
		runID = id + "-" + attempt
	} else {
		runID = strconv.FormatInt(time.Now().UnixMilli(), 10)
	}

	os.Exit(m.Run())
}

func taggedEmail(tag string) string {
	local, domain, _ := strings.Cut(baseEmail, "@")
	return strings.ToLower(fmt.Sprintf("%s+go-%s-%s@%s", local, tag, runID, domain))
}

func subscriberHash(email string) string {
	sum := md5.Sum([]byte(strings.ToLower(email)))
	return hex.EncodeToString(sum[:])
}

func TestMailchimpMarketingAPI(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	c := client.NewMailchimpClient(option.WithToken(token))

	memberEmail := taggedEmail("member")
	contactEmail := taggedEmail("contact")
	t.Logf("Member: %s", memberEmail)
	t.Logf("Contact: %s", contactEmail)

	// An audience's ID is the same as its list's ID.
	var (
		listID           string
		contactID        string
		memberCreated    bool
		memberDeleted    bool
		contactForgotten bool
	)

	// If a step fails partway through, still remove what this run created.
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), time.Minute)
		defer cleanupCancel()
		if contactID != "" && !contactForgotten {
			err := c.Audiences.PostAudiencesContactsActionsForget(cleanupCtx, &mailchimp.PostAudiencesContactsActionsForgetRequest{
				AudienceID: listID,
				ContactID:  contactID,
			})
			if err != nil {
				t.Logf("Cleanup: forgetting the contact failed: %v", err)
			}
		}
		if memberCreated && !memberDeleted {
			err := c.Lists.CreateMemberActionDeletePermanent(cleanupCtx, &mailchimp.CreateMemberActionDeletePermanentListsRequest{
				ListID:         listID,
				SubscriberHash: subscriberHash(memberEmail),
			})
			if err != nil {
				t.Logf("Cleanup: deleting the member failed: %v", err)
			}
		}
	})

	steps := []struct {
		name string
		run  func(t *testing.T)
	}{
		{"GET /3.0/ping", func(t *testing.T) {
			response, err := c.Ping.List(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if response.HealthStatus == nil || *response.HealthStatus == "" {
				t.Fatal("ping returned no health_status")
			}
		}},

		{"GET /3.0/lists, creating a list if there are none", func(t *testing.T) {
			page, err := c.Lists.List(ctx, &mailchimp.ListListsRequest{Count: mailchimp.Int(1)})
			if err != nil {
				t.Fatal(err)
			}
			if len(page.Results) > 0 && page.Results[0].ID != nil && *page.Results[0].ID != "" {
				listID = *page.Results[0].ID
				return
			}

			local, domain, _ := strings.Cut(baseEmail, "@")
			created, err := c.Lists.Create(ctx, &mailchimp.CreateListsRequest{
				Name: "SDK integration tests",
				Contact: &mailchimp.CreateListsRequestContact{
					Company:  "Mailchimp",
					Address1: "405 N Angier Ave NE",
					City:     "Atlanta",
					State:    mailchimp.String("GA"),
					Zip:      mailchimp.String("30308"),
					Country:  "US",
				},
				PermissionReminder: "You are receiving this because this address is used for SDK integration tests.",
				CampaignDefaults: &mailchimp.CreateListsRequestCampaignDefaults{
					FromName:  "Mailchimp SDK integration tests",
					FromEmail: local + "@" + domain,
					Subject:   "SDK integration tests",
					Language:  "en",
				},
				EmailTypeOption: false,
			})
			if err != nil {
				t.Fatal(err)
			}
			if created.ID == nil || *created.ID == "" {
				t.Fatal("creating a list returned no id")
			}
			listID = *created.ID
		}},

		{"GET /3.0/lists/{list_id}", func(t *testing.T) {
			list, err := c.Lists.Get(ctx, &mailchimp.GetListsRequest{ListID: listID})
			if err != nil {
				t.Fatal(err)
			}
			if deref(list.ID) != listID {
				t.Errorf("id = %q, want %q", deref(list.ID), listID)
			}
		}},

		{"POST /3.0/lists/{list_id}/members", func(t *testing.T) {
			member, err := c.Lists.CreateMember(ctx, &mailchimp.CreateMemberListsRequest{
				ListID:       listID,
				EmailAddress: memberEmail,
				Status:       mailchimp.CreateMemberListsRequestStatusSubscribed,
			})
			if err != nil {
				t.Fatal(err)
			}
			memberCreated = true
			if member.EmailAddress == nil || strings.ToLower(*member.EmailAddress) != memberEmail {
				t.Errorf("email_address = %v, want %s", deref(member.EmailAddress), memberEmail)
			}
			if member.Status == nil || *member.Status != mailchimp.ListMembersStatusSubscribed {
				t.Errorf("status = %v, want subscribed", member.Status)
			}
		}},

		{"POST /3.0/audiences/{audience_id}/contacts", func(t *testing.T) {
			confirmed := mailchimp.CreateAudienceContactRequestEmailChannelMarketingConsentStatusConfirmed
			contact, err := c.Audiences.CreateAudienceContact(ctx, &mailchimp.CreateAudienceContactRequest{
				AudienceID: listID,
				EmailChannel: &mailchimp.CreateAudienceContactRequestEmailChannel{
					Email: mailchimp.String(contactEmail),
					MarketingConsent: &mailchimp.CreateAudienceContactRequestEmailChannelMarketingConsent{
						Status: &confirmed,
					},
				},
			})
			if err != nil {
				t.Fatal(err)
			}
			if contact.ID == nil || *contact.ID == "" {
				t.Fatal("creating a contact returned no id")
			}
			contactID = *contact.ID
		}},

		{"GET /3.0/audiences/{audience_id}/contacts/{contact_id} has source API - Generic", func(t *testing.T) {
			contact, err := c.Audiences.GetAudienceContact(ctx, &mailchimp.GetAudienceContactRequest{
				AudienceID: listID,
				ContactID:  contactID,
			})
			if err != nil {
				t.Fatal(err)
			}
			if deref(contact.ID) != contactID {
				t.Errorf("id = %q, want %q", deref(contact.ID), contactID)
			}
			if contact.Source == nil || deref(contact.Source.Name) != "API - Generic" {
				var name string
				if contact.Source != nil {
					name = deref(contact.Source.Name)
				}
				t.Errorf("source.name = %q, want %q", name, "API - Generic")
			}
		}},

		{"PATCH /3.0/audiences/{audience_id}/contacts/{contact_id} sets FNAME", func(t *testing.T) {
			contact, err := c.Audiences.PatchAudienceContact(ctx, &mailchimp.PatchAudienceContactRequest{
				AudienceID: listID,
				ContactID:  contactID,
				MergeFields: map[string]*mailchimp.PatchAudienceContactRequestMergeFieldsValue{
					"FNAME": {String: "Freddie"},
				},
			})
			if err != nil {
				t.Fatal(err)
			}
			fname := contact.MergeFields["FNAME"]
			if fname == nil || fname.GetString() != "Freddie" {
				var got string
				if fname != nil {
					got = fname.GetString()
				}
				t.Errorf("merge_fields.FNAME = %q, want %q", got, "Freddie")
			}
		}},

		{"POST /3.0/audiences/{audience_id}/contacts/{contact_id}/actions/forget", func(t *testing.T) {
			err := c.Audiences.PostAudiencesContactsActionsForget(ctx, &mailchimp.PostAudiencesContactsActionsForgetRequest{
				AudienceID: listID,
				ContactID:  contactID,
			})
			if err != nil {
				t.Fatal(err)
			}
			contactForgotten = true
		}},

		{"POST /3.0/lists/{list_id}/members/{subscriber_hash}/actions/delete-permanent", func(t *testing.T) {
			err := c.Lists.CreateMemberActionDeletePermanent(ctx, &mailchimp.CreateMemberActionDeletePermanentListsRequest{
				ListID:         listID,
				SubscriberHash: subscriberHash(memberEmail),
			})
			if err != nil {
				t.Fatal(err)
			}
			memberDeleted = true
		}},

		{"GET /3.0/batches", func(t *testing.T) {
			page, err := c.Batches.List(ctx, &mailchimp.ListBatchesRequest{Count: mailchimp.Int(1)})
			if err != nil {
				t.Fatal(err)
			}
			if page.Response == nil {
				t.Fatal("listing batches returned no response body")
			}
		}},

		{"GET /3.0/ecommerce/stores", func(t *testing.T) {
			page, err := c.Ecommerce.ListStores(ctx, &mailchimp.ListStoresEcommerceRequest{Count: mailchimp.Int(1)})
			if err != nil {
				t.Fatal(err)
			}
			if page.Response == nil {
				t.Fatal("listing stores returned no response body")
			}
		}},
	}

	// Later steps depend on earlier ones, so stop at the first failure.
	for _, step := range steps {
		if !t.Run(step.name, step.run) {
			return
		}
	}
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
