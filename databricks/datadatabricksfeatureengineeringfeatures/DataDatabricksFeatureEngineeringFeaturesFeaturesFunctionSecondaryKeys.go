// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabricksfeatureengineeringfeatures


type DataDatabricksFeatureEngineeringFeaturesFeaturesFunctionSecondaryKeys struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/feature_engineering_features#feature | DataDatabricksFeatureEngineeringFeatures#feature}.
	Feature *DataDatabricksFeatureEngineeringFeaturesFeaturesFunctionSecondaryKeysFeature `field:"required" json:"feature" yaml:"feature"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/feature_engineering_features#key | DataDatabricksFeatureEngineeringFeatures#key}.
	Key *string `field:"required" json:"key" yaml:"key"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/feature_engineering_features#max_keys | DataDatabricksFeatureEngineeringFeatures#max_keys}.
	MaxKeys *float64 `field:"required" json:"maxKeys" yaml:"maxKeys"`
}

