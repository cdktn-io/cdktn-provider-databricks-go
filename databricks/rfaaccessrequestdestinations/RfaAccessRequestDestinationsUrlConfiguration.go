// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package rfaaccessrequestdestinations


type RfaAccessRequestDestinationsUrlConfiguration struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/rfa_access_request_destinations#dynamic_url | RfaAccessRequestDestinations#dynamic_url}.
	DynamicUrl *string `field:"optional" json:"dynamicUrl" yaml:"dynamicUrl"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/rfa_access_request_destinations#redirect_url | RfaAccessRequestDestinations#redirect_url}.
	RedirectUrl *string `field:"optional" json:"redirectUrl" yaml:"redirectUrl"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/rfa_access_request_destinations#syntax_version | RfaAccessRequestDestinations#syntax_version}.
	SyntaxVersion *float64 `field:"optional" json:"syntaxVersion" yaml:"syntaxVersion"`
}

