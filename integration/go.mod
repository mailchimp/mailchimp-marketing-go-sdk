module github.com/mailchimp/mailchimp-marketing-go-sdk/integration

go 1.21

require github.com/mailchimp/mailchimp-marketing-go-sdk v1.0.4

require github.com/google/uuid v1.6.0 // indirect

// Build against this checkout of the SDK instead of the published tag.
replace github.com/mailchimp/mailchimp-marketing-go-sdk => ../
