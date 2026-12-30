// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabricksfeatureengineeringfeature


type DataDatabricksFeatureEngineeringFeatureFunctionAggregationFunctionTimeWindowSawtooth struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/feature_engineering_feature#delay | DataDatabricksFeatureEngineeringFeature#delay}.
	Delay *string `field:"optional" json:"delay" yaml:"delay"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/feature_engineering_feature#step_duration | DataDatabricksFeatureEngineeringFeature#step_duration}.
	StepDuration *string `field:"optional" json:"stepDuration" yaml:"stepDuration"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/feature_engineering_feature#step_policy | DataDatabricksFeatureEngineeringFeature#step_policy}.
	StepPolicy *string `field:"optional" json:"stepPolicy" yaml:"stepPolicy"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/feature_engineering_feature#window_duration | DataDatabricksFeatureEngineeringFeature#window_duration}.
	WindowDuration *string `field:"optional" json:"windowDuration" yaml:"windowDuration"`
}

