// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package clusterpolicy


type ClusterPolicyLibrariesProviderConfig struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/cluster_policy#workspace_id | ClusterPolicy#workspace_id}.
	WorkspaceId *string `field:"optional" json:"workspaceId" yaml:"workspaceId"`
}

