// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabrickspolicyinfo


type DataDatabricksPolicyInfoServiceExternal struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/policy_info#connection_name | DataDatabricksPolicyInfo#connection_name}.
	ConnectionName *string `field:"required" json:"connectionName" yaml:"connectionName"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/policy_info#path | DataDatabricksPolicyInfo#path}.
	Path *string `field:"optional" json:"path" yaml:"path"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/policy_info#policy_config | DataDatabricksPolicyInfo#policy_config}.
	PolicyConfig *string `field:"optional" json:"policyConfig" yaml:"policyConfig"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/policy_info#timeout | DataDatabricksPolicyInfo#timeout}.
	Timeout *string `field:"optional" json:"timeout" yaml:"timeout"`
}

