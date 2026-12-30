// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabricksfeatureengineeringfeatures


type DataDatabricksFeatureEngineeringFeaturesFeaturesFunctionAggregationFunctionTimeWindowSliding struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/feature_engineering_features#slide_duration | DataDatabricksFeatureEngineeringFeatures#slide_duration}.
	SlideDuration *string `field:"required" json:"slideDuration" yaml:"slideDuration"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/feature_engineering_features#delay | DataDatabricksFeatureEngineeringFeatures#delay}.
	Delay *string `field:"optional" json:"delay" yaml:"delay"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/feature_engineering_features#offset | DataDatabricksFeatureEngineeringFeatures#offset}.
	Offset *string `field:"optional" json:"offset" yaml:"offset"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/feature_engineering_features#window_duration | DataDatabricksFeatureEngineeringFeatures#window_duration}.
	WindowDuration *string `field:"optional" json:"windowDuration" yaml:"windowDuration"`
}

