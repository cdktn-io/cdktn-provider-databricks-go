// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabrickslakewatchdatasource


type DataDatabricksLakewatchDatasourceScheduleFileArrival struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/lakewatch_datasource#min_time_between_triggers | DataDatabricksLakewatchDatasource#min_time_between_triggers}.
	MinTimeBetweenTriggers *string `field:"required" json:"minTimeBetweenTriggers" yaml:"minTimeBetweenTriggers"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/lakewatch_datasource#wait_after_last_change | DataDatabricksLakewatchDatasource#wait_after_last_change}.
	WaitAfterLastChange *string `field:"optional" json:"waitAfterLastChange" yaml:"waitAfterLastChange"`
}

