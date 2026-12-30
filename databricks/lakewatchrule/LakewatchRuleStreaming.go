// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package lakewatchrule


type LakewatchRuleStreaming struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/lakewatch_rule#predicate | LakewatchRule#predicate}.
	Predicate *LakewatchRuleStreamingPredicate `field:"required" json:"predicate" yaml:"predicate"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/lakewatch_rule#source | LakewatchRule#source}.
	Source *LakewatchRuleStreamingSource `field:"required" json:"source" yaml:"source"`
}

