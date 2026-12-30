// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabrickslakewatchcontentlibraryrules


type DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateOutput struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/lakewatch_content_library_rules#context | DataDatabricksLakewatchContentLibraryRules#context}.
	Context *map[string]*string `field:"optional" json:"context" yaml:"context"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/lakewatch_content_library_rules#default_context | DataDatabricksLakewatchContentLibraryRules#default_context}.
	DefaultContext interface{} `field:"optional" json:"defaultContext" yaml:"defaultContext"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/lakewatch_content_library_rules#event_time_column | DataDatabricksLakewatchContentLibraryRules#event_time_column}.
	EventTimeColumn *string `field:"optional" json:"eventTimeColumn" yaml:"eventTimeColumn"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/lakewatch_content_library_rules#summary | DataDatabricksLakewatchContentLibraryRules#summary}.
	Summary *string `field:"optional" json:"summary" yaml:"summary"`
}

