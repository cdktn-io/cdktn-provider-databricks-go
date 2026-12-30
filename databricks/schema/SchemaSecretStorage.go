// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package schema


type SchemaSecretStorage struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/schema#storage_type | Schema#storage_type}.
	StorageType *string `field:"required" json:"storageType" yaml:"storageType"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/schema#connection_name | Schema#connection_name}.
	ConnectionName *string `field:"optional" json:"connectionName" yaml:"connectionName"`
}

