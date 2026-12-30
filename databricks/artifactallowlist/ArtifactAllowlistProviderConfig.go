// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package artifactallowlist


type ArtifactAllowlistProviderConfig struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/artifact_allowlist#workspace_id | ArtifactAllowlist#workspace_id}.
	WorkspaceId *string `field:"optional" json:"workspaceId" yaml:"workspaceId"`
}

