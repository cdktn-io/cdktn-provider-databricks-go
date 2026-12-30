// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package query


type QueryParameterDateRangeValueDateRangeValue struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/query#end | Query#end}.
	End *string `field:"required" json:"end" yaml:"end"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/query#start | Query#start}.
	Start *string `field:"required" json:"start" yaml:"start"`
}

