// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabrickslakewatchcontentlibraryrule


type DataDatabricksLakewatchContentLibraryRuleTemplateBatchCustom struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/lakewatch_content_library_rule#notebook | DataDatabricksLakewatchContentLibraryRule#notebook}.
	Notebook *string `field:"required" json:"notebook" yaml:"notebook"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/lakewatch_content_library_rule#options | DataDatabricksLakewatchContentLibraryRule#options}.
	Options *map[string]*string `field:"optional" json:"options" yaml:"options"`
}

