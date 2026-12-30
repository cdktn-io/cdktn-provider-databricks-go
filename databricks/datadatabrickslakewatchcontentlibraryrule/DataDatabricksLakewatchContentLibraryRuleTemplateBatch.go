// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabrickslakewatchcontentlibraryrule


type DataDatabricksLakewatchContentLibraryRuleTemplateBatch struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/lakewatch_content_library_rule#custom | DataDatabricksLakewatchContentLibraryRule#custom}.
	Custom *DataDatabricksLakewatchContentLibraryRuleTemplateBatchCustom `field:"optional" json:"custom" yaml:"custom"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/lakewatch_content_library_rule#sql | DataDatabricksLakewatchContentLibraryRule#sql}.
	Sql *DataDatabricksLakewatchContentLibraryRuleTemplateBatchSql `field:"optional" json:"sql" yaml:"sql"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/lakewatch_content_library_rule#warehouse_id | DataDatabricksLakewatchContentLibraryRule#warehouse_id}.
	WarehouseId *string `field:"optional" json:"warehouseId" yaml:"warehouseId"`
}

