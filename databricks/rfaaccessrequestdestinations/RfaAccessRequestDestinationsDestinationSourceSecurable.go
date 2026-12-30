// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package rfaaccessrequestdestinations


type RfaAccessRequestDestinationsDestinationSourceSecurable struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/rfa_access_request_destinations#full_name | RfaAccessRequestDestinations#full_name}.
	FullName *string `field:"optional" json:"fullName" yaml:"fullName"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/rfa_access_request_destinations#provider_share | RfaAccessRequestDestinations#provider_share}.
	ProviderShare *string `field:"optional" json:"providerShare" yaml:"providerShare"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/rfa_access_request_destinations#type | RfaAccessRequestDestinations#type}.
	Type *string `field:"optional" json:"type" yaml:"type"`
}

