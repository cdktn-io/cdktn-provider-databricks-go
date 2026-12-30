// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabricksschema


type DataDatabricksSchemaSchemaInfoSecretStorage struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/schema#connection_name | DataDatabricksSchema#connection_name}.
	ConnectionName *string `field:"optional" json:"connectionName" yaml:"connectionName"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/schema#storage_type | DataDatabricksSchema#storage_type}.
	StorageType *string `field:"optional" json:"storageType" yaml:"storageType"`
}

