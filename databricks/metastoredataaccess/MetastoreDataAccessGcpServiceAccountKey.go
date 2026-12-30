// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package metastoredataaccess


type MetastoreDataAccessGcpServiceAccountKey struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/metastore_data_access#email | MetastoreDataAccess#email}.
	Email *string `field:"required" json:"email" yaml:"email"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/metastore_data_access#private_key | MetastoreDataAccess#private_key}.
	PrivateKey *string `field:"required" json:"privateKey" yaml:"privateKey"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/metastore_data_access#private_key_id | MetastoreDataAccess#private_key_id}.
	PrivateKeyId *string `field:"required" json:"privateKeyId" yaml:"privateKeyId"`
}

