// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabricksclusterpluginframework


type DataDatabricksClusterPluginframeworkClusterInfoSpecWorkerNodeTypeFlexibility struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/cluster_pluginframework#alternate_node_type_ids | DataDatabricksClusterPluginframework#alternate_node_type_ids}.
	AlternateNodeTypeIds *[]*string `field:"optional" json:"alternateNodeTypeIds" yaml:"alternateNodeTypeIds"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/cluster_pluginframework#aws_context_id | DataDatabricksClusterPluginframework#aws_context_id}.
	AwsContextId *string `field:"optional" json:"awsContextId" yaml:"awsContextId"`
}

