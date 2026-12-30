// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabrickslakewatchrule


type DataDatabricksLakewatchRuleStreaming struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/lakewatch_rule#predicate | DataDatabricksLakewatchRule#predicate}.
	Predicate *DataDatabricksLakewatchRuleStreamingPredicate `field:"required" json:"predicate" yaml:"predicate"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/lakewatch_rule#source | DataDatabricksLakewatchRule#source}.
	Source *DataDatabricksLakewatchRuleStreamingSource `field:"required" json:"source" yaml:"source"`
}

