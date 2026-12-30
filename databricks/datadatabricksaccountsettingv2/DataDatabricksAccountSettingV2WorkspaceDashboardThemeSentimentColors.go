// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabricksaccountsettingv2


type DataDatabricksAccountSettingV2WorkspaceDashboardThemeSentimentColors struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/account_setting_v2#negative | DataDatabricksAccountSettingV2#negative}.
	Negative *DataDatabricksAccountSettingV2WorkspaceDashboardThemeSentimentColorsNegative `field:"optional" json:"negative" yaml:"negative"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/account_setting_v2#neutral | DataDatabricksAccountSettingV2#neutral}.
	Neutral *DataDatabricksAccountSettingV2WorkspaceDashboardThemeSentimentColorsNeutral `field:"optional" json:"neutral" yaml:"neutral"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/account_setting_v2#positive | DataDatabricksAccountSettingV2#positive}.
	Positive *DataDatabricksAccountSettingV2WorkspaceDashboardThemeSentimentColorsPositive `field:"optional" json:"positive" yaml:"positive"`
}

