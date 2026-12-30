// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package zeroopsagent


type ZeroOpsAgentAutomaticMaintenance struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/zero_ops_agent#mode | ZeroOpsAgent#mode}.
	Mode *string `field:"optional" json:"mode" yaml:"mode"`
}

