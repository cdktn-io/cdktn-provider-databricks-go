// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package aisearchendpoint


type AiSearchEndpointWarnings struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/ai_search_endpoint#index_names | AiSearchEndpoint#index_names}.
	IndexNames *[]*string `field:"optional" json:"indexNames" yaml:"indexNames"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/ai_search_endpoint#message | AiSearchEndpoint#message}.
	Message *string `field:"optional" json:"message" yaml:"message"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/ai_search_endpoint#status_code | AiSearchEndpoint#status_code}.
	StatusCode *string `field:"optional" json:"statusCode" yaml:"statusCode"`
}

