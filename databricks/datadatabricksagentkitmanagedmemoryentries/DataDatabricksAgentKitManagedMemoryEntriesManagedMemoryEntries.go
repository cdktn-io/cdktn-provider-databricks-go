// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabricksagentkitmanagedmemoryentries


type DataDatabricksAgentKitManagedMemoryEntriesManagedMemoryEntries struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/agent_kit_managed_memory_entries#name | DataDatabricksAgentKitManagedMemoryEntries#name}.
	Name *string `field:"required" json:"name" yaml:"name"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/agent_kit_managed_memory_entries#provider_config | DataDatabricksAgentKitManagedMemoryEntries#provider_config}.
	ProviderConfig *DataDatabricksAgentKitManagedMemoryEntriesManagedMemoryEntriesProviderConfig `field:"optional" json:"providerConfig" yaml:"providerConfig"`
}

