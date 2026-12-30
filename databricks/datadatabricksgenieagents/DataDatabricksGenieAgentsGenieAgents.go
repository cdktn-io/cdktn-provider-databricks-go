// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabricksgenieagents


type DataDatabricksGenieAgentsGenieAgents struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/genie_agents#name | DataDatabricksGenieAgents#name}.
	Name *string `field:"required" json:"name" yaml:"name"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/genie_agents#provider_config | DataDatabricksGenieAgents#provider_config}.
	ProviderConfig *DataDatabricksGenieAgentsGenieAgentsProviderConfig `field:"optional" json:"providerConfig" yaml:"providerConfig"`
}

