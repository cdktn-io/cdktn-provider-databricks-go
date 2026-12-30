// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package alert


type AlertConditionOperandColumn struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/alert#name | Alert#name}.
	Name *string `field:"required" json:"name" yaml:"name"`
}

