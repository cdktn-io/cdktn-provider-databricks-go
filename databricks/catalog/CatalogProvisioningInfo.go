// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package catalog


type CatalogProvisioningInfo struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/catalog#state | Catalog#state}.
	State *string `field:"optional" json:"state" yaml:"state"`
}

