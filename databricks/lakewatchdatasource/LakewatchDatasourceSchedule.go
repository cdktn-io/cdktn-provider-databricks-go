// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package lakewatchdatasource


type LakewatchDatasourceSchedule struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/lakewatch_datasource#at_least_every | LakewatchDatasource#at_least_every}.
	AtLeastEvery *string `field:"optional" json:"atLeastEvery" yaml:"atLeastEvery"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/lakewatch_datasource#compute_group | LakewatchDatasource#compute_group}.
	ComputeGroup *string `field:"optional" json:"computeGroup" yaml:"computeGroup"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/lakewatch_datasource#continuous | LakewatchDatasource#continuous}.
	Continuous interface{} `field:"optional" json:"continuous" yaml:"continuous"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/lakewatch_datasource#cron_expression | LakewatchDatasource#cron_expression}.
	CronExpression *string `field:"optional" json:"cronExpression" yaml:"cronExpression"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/lakewatch_datasource#enabled | LakewatchDatasource#enabled}.
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/lakewatch_datasource#file_arrival | LakewatchDatasource#file_arrival}.
	FileArrival *LakewatchDatasourceScheduleFileArrival `field:"optional" json:"fileArrival" yaml:"fileArrival"`
}

