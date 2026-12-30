// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabricksagentkitmanagedmemoryentries

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type DataDatabricksAgentKitManagedMemoryEntriesConfig struct {
	// Experimental.
	Connection interface{} `field:"optional" json:"connection" yaml:"connection"`
	// Experimental.
	Count interface{} `field:"optional" json:"count" yaml:"count"`
	// Experimental.
	DependsOn *[]cdktn.ITerraformDependable `field:"optional" json:"dependsOn" yaml:"dependsOn"`
	// Experimental.
	ForEach cdktn.ITerraformIterator `field:"optional" json:"forEach" yaml:"forEach"`
	// Experimental.
	Lifecycle *cdktn.TerraformResourceLifecycle `field:"optional" json:"lifecycle" yaml:"lifecycle"`
	// Experimental.
	Provider cdktn.TerraformProvider `field:"optional" json:"provider" yaml:"provider"`
	// Experimental.
	Provisioners *[]interface{} `field:"optional" json:"provisioners" yaml:"provisioners"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/agent_kit_managed_memory_entries#actor_id | DataDatabricksAgentKitManagedMemoryEntries#actor_id}.
	ActorId *string `field:"required" json:"actorId" yaml:"actorId"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/agent_kit_managed_memory_entries#parent | DataDatabricksAgentKitManagedMemoryEntries#parent}.
	Parent *string `field:"required" json:"parent" yaml:"parent"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/agent_kit_managed_memory_entries#page_size | DataDatabricksAgentKitManagedMemoryEntries#page_size}.
	PageSize *float64 `field:"optional" json:"pageSize" yaml:"pageSize"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/agent_kit_managed_memory_entries#path_prefix | DataDatabricksAgentKitManagedMemoryEntries#path_prefix}.
	PathPrefix *string `field:"optional" json:"pathPrefix" yaml:"pathPrefix"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/agent_kit_managed_memory_entries#provider_config | DataDatabricksAgentKitManagedMemoryEntries#provider_config}.
	ProviderConfig *DataDatabricksAgentKitManagedMemoryEntriesProviderConfig `field:"optional" json:"providerConfig" yaml:"providerConfig"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/agent_kit_managed_memory_entries#session_id | DataDatabricksAgentKitManagedMemoryEntries#session_id}.
	SessionId *string `field:"optional" json:"sessionId" yaml:"sessionId"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/agent_kit_managed_memory_entries#view | DataDatabricksAgentKitManagedMemoryEntries#view}.
	View *string `field:"optional" json:"view" yaml:"view"`
}

