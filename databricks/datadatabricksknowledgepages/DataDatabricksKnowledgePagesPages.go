// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabricksknowledgepages


type DataDatabricksKnowledgePagesPages struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/knowledge_pages#name | DataDatabricksKnowledgePages#name}.
	Name *string `field:"required" json:"name" yaml:"name"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/knowledge_pages#provider_config | DataDatabricksKnowledgePages#provider_config}.
	ProviderConfig *DataDatabricksKnowledgePagesPagesProviderConfig `field:"optional" json:"providerConfig" yaml:"providerConfig"`
}

