// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabrickslakewatchcontentlibraryrules


type DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateBatch struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/lakewatch_content_library_rules#custom | DataDatabricksLakewatchContentLibraryRules#custom}.
	Custom *DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateBatchCustom `field:"optional" json:"custom" yaml:"custom"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/lakewatch_content_library_rules#sql | DataDatabricksLakewatchContentLibraryRules#sql}.
	Sql *DataDatabricksLakewatchContentLibraryRulesContentLibraryRulesTemplateBatchSql `field:"optional" json:"sql" yaml:"sql"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/lakewatch_content_library_rules#warehouse_id | DataDatabricksLakewatchContentLibraryRules#warehouse_id}.
	WarehouseId *string `field:"optional" json:"warehouseId" yaml:"warehouseId"`
}

