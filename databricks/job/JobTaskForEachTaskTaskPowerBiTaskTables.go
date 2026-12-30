// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package job


type JobTaskForEachTaskTaskPowerBiTaskTables struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/job#catalog | Job#catalog}.
	Catalog *string `field:"optional" json:"catalog" yaml:"catalog"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/job#detect_data_changes_column | Job#detect_data_changes_column}.
	DetectDataChangesColumn *string `field:"optional" json:"detectDataChangesColumn" yaml:"detectDataChangesColumn"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/job#incremental_refresh_datetime_column | Job#incremental_refresh_datetime_column}.
	IncrementalRefreshDatetimeColumn *string `field:"optional" json:"incrementalRefreshDatetimeColumn" yaml:"incrementalRefreshDatetimeColumn"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/job#name | Job#name}.
	Name *string `field:"optional" json:"name" yaml:"name"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/job#schema | Job#schema}.
	Schema *string `field:"optional" json:"schema" yaml:"schema"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/job#storage_mode | Job#storage_mode}.
	StorageMode *string `field:"optional" json:"storageMode" yaml:"storageMode"`
}

