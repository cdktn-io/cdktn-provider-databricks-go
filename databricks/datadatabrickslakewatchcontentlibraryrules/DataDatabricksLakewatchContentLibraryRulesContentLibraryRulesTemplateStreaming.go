// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabrickslakewatchcontentlibraryrules


type DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateStreaming struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/lakewatch_content_library_rules#predicate | DataDatabricksLakewatchContentLibraryRules#predicate}.
	Predicate *DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateStreamingPredicate `field:"required" json:"predicate" yaml:"predicate"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/lakewatch_content_library_rules#source | DataDatabricksLakewatchContentLibraryRules#source}.
	Source *DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateStreamingSource `field:"required" json:"source" yaml:"source"`
}

