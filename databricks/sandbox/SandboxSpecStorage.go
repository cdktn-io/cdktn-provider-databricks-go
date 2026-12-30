// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package sandbox


type SandboxSpecStorage struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/sandbox#persistence_enabled | Sandbox#persistence_enabled}.
	PersistenceEnabled interface{} `field:"optional" json:"persistenceEnabled" yaml:"persistenceEnabled"`
}

