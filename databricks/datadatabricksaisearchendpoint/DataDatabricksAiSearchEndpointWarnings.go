// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabricksaisearchendpoint


type DataDatabricksAiSearchEndpointWarnings struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/ai_search_endpoint#index_names | DataDatabricksAiSearchEndpoint#index_names}.
	IndexNames *[]*string `field:"optional" json:"indexNames" yaml:"indexNames"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/ai_search_endpoint#message | DataDatabricksAiSearchEndpoint#message}.
	Message *string `field:"optional" json:"message" yaml:"message"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/ai_search_endpoint#status_code | DataDatabricksAiSearchEndpoint#status_code}.
	StatusCode *string `field:"optional" json:"statusCode" yaml:"statusCode"`
}

