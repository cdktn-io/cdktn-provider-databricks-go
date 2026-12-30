// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package featureengineeringfeature


type FeatureEngineeringFeatureFunctionAggregationFunctionFirst struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/feature_engineering_feature#input | FeatureEngineeringFeature#input}.
	Input *string `field:"required" json:"input" yaml:"input"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/feature_engineering_feature#ignore_nulls | FeatureEngineeringFeature#ignore_nulls}.
	IgnoreNulls interface{} `field:"optional" json:"ignoreNulls" yaml:"ignoreNulls"`
}

