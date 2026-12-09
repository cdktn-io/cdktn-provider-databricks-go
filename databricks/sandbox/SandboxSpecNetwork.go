// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package sandbox


type SandboxSpecNetwork struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.147.1/docs/resources/sandbox#internet_access Sandbox#internet_access}.
	InternetAccess interface{} `field:"optional" json:"internetAccess" yaml:"internetAccess"`
}

