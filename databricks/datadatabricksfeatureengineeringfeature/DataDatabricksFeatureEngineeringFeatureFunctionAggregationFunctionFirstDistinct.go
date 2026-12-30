// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabricksfeatureengineeringfeature


type DataDatabricksFeatureEngineeringFeatureFunctionAggregationFunctionFirstDistinct struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/feature_engineering_feature#input | DataDatabricksFeatureEngineeringFeature#input}.
	Input *string `field:"required" json:"input" yaml:"input"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/feature_engineering_feature#n | DataDatabricksFeatureEngineeringFeature#n}.
	N *float64 `field:"required" json:"n" yaml:"n"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/feature_engineering_feature#ignore_nulls | DataDatabricksFeatureEngineeringFeature#ignore_nulls}.
	IgnoreNulls interface{} `field:"optional" json:"ignoreNulls" yaml:"ignoreNulls"`
}

