// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabricksaisearchendpoints


type DataDatabricksAiSearchEndpointsEndpointsWarnings struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/ai_search_endpoints#index_names | DataDatabricksAiSearchEndpoints#index_names}.
	IndexNames *[]*string `field:"optional" json:"indexNames" yaml:"indexNames"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/ai_search_endpoints#message | DataDatabricksAiSearchEndpoints#message}.
	Message *string `field:"optional" json:"message" yaml:"message"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/ai_search_endpoints#status_code | DataDatabricksAiSearchEndpoints#status_code}.
	StatusCode *string `field:"optional" json:"statusCode" yaml:"statusCode"`
}

