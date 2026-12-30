// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package sandbox


type SandboxSpecIdentity struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/sandbox#api_scopes | Sandbox#api_scopes}.
	ApiScopes *[]*string `field:"optional" json:"apiScopes" yaml:"apiScopes"`
}

