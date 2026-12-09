// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package lakewatchrule


type LakewatchRuleStreamingSource struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.147.1/docs/resources/lakewatch_rule#table LakewatchRule#table}.
	Table *string `field:"required" json:"table" yaml:"table"`
}

