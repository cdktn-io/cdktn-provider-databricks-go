// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabricksdatabasedatabasecatalogs


type DataDatabricksDatabaseDatabaseCatalogsDatabaseCatalogs struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/database_database_catalogs#name | DataDatabricksDatabaseDatabaseCatalogs#name}.
	Name *string `field:"required" json:"name" yaml:"name"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/database_database_catalogs#provider_config | DataDatabricksDatabaseDatabaseCatalogs#provider_config}.
	ProviderConfig *DataDatabricksDatabaseDatabaseCatalogsDatabaseCatalogsProviderConfig `field:"optional" json:"providerConfig" yaml:"providerConfig"`
}

