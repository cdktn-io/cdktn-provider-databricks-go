// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabrickslakewatchcontentlibraryrule


type DataDatabricksLakewatchContentLibraryRuleTemplateStreaming struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/lakewatch_content_library_rule#predicate | DataDatabricksLakewatchContentLibraryRule#predicate}.
	Predicate *DataDatabricksLakewatchContentLibraryRuleTemplateStreamingPredicate `field:"required" json:"predicate" yaml:"predicate"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/lakewatch_content_library_rule#source | DataDatabricksLakewatchContentLibraryRule#source}.
	Source *DataDatabricksLakewatchContentLibraryRuleTemplateStreamingSource `field:"required" json:"source" yaml:"source"`
}

