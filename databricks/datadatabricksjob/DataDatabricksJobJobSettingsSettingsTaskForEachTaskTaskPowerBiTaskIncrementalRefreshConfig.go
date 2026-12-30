// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabricksjob


type DataDatabricksJobJobSettingsSettingsTaskForEachTaskTaskPowerBiTaskIncrementalRefreshConfig struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/job#archive_window_granularity | DataDatabricksJob#archive_window_granularity}.
	ArchiveWindowGranularity *string `field:"optional" json:"archiveWindowGranularity" yaml:"archiveWindowGranularity"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/job#archive_window_periods | DataDatabricksJob#archive_window_periods}.
	ArchiveWindowPeriods *float64 `field:"optional" json:"archiveWindowPeriods" yaml:"archiveWindowPeriods"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/job#detect_data_changes | DataDatabricksJob#detect_data_changes}.
	DetectDataChanges interface{} `field:"optional" json:"detectDataChanges" yaml:"detectDataChanges"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/job#mode | DataDatabricksJob#mode}.
	Mode *string `field:"optional" json:"mode" yaml:"mode"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/job#only_refresh_complete_periods | DataDatabricksJob#only_refresh_complete_periods}.
	OnlyRefreshCompletePeriods interface{} `field:"optional" json:"onlyRefreshCompletePeriods" yaml:"onlyRefreshCompletePeriods"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/job#refresh_window_granularity | DataDatabricksJob#refresh_window_granularity}.
	RefreshWindowGranularity *string `field:"optional" json:"refreshWindowGranularity" yaml:"refreshWindowGranularity"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/job#refresh_window_periods | DataDatabricksJob#refresh_window_periods}.
	RefreshWindowPeriods *float64 `field:"optional" json:"refreshWindowPeriods" yaml:"refreshWindowPeriods"`
}

