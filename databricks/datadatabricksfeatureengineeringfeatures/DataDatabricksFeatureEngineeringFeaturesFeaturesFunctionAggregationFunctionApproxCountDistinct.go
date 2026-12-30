// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabricksfeatureengineeringfeatures


type DataDatabricksFeatureEngineeringFeaturesFeaturesFunctionAggregationFunctionApproxCountDistinct struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/feature_engineering_features#input | DataDatabricksFeatureEngineeringFeatures#input}.
	Input *string `field:"required" json:"input" yaml:"input"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/feature_engineering_features#relative_error | DataDatabricksFeatureEngineeringFeatures#relative_error}.
	RelativeError *float64 `field:"optional" json:"relativeError" yaml:"relativeError"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/feature_engineering_features#relative_sd | DataDatabricksFeatureEngineeringFeatures#relative_sd}.
	RelativeSd *float64 `field:"optional" json:"relativeSd" yaml:"relativeSd"`
}

