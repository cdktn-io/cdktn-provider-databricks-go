// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabricksfeatureengineeringfeature


type DataDatabricksFeatureEngineeringFeatureFunctionSecondaryKeys struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/feature_engineering_feature#feature | DataDatabricksFeatureEngineeringFeature#feature}.
	Feature *DataDatabricksFeatureEngineeringFeatureFunctionSecondaryKeysFeature `field:"required" json:"feature" yaml:"feature"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/feature_engineering_feature#key | DataDatabricksFeatureEngineeringFeature#key}.
	Key *string `field:"required" json:"key" yaml:"key"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/feature_engineering_feature#max_keys | DataDatabricksFeatureEngineeringFeature#max_keys}.
	MaxKeys *float64 `field:"required" json:"maxKeys" yaml:"maxKeys"`
}

