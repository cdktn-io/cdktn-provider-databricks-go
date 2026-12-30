// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabrickslakewatchrules


type DataDatabricksLakewatchRulesRulesStreaming struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/lakewatch_rules#predicate | DataDatabricksLakewatchRules#predicate}.
	Predicate *DataDatabricksLakewatchRulesRulesStreamingPredicate `field:"required" json:"predicate" yaml:"predicate"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/lakewatch_rules#source | DataDatabricksLakewatchRules#source}.
	Source *DataDatabricksLakewatchRulesRulesStreamingSource `field:"required" json:"source" yaml:"source"`
}

