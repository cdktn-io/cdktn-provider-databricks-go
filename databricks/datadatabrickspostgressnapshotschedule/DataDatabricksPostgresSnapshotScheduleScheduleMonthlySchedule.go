// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabrickspostgressnapshotschedule


type DataDatabricksPostgresSnapshotScheduleScheduleMonthlySchedule struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/postgres_snapshot_schedule#day | DataDatabricksPostgresSnapshotSchedule#day}.
	Day *float64 `field:"required" json:"day" yaml:"day"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/postgres_snapshot_schedule#hour | DataDatabricksPostgresSnapshotSchedule#hour}.
	Hour *float64 `field:"optional" json:"hour" yaml:"hour"`
}

