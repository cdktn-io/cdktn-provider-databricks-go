// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package featureengineeringfeature


type FeatureEngineeringFeatureFunctionSecondaryKeys struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/feature_engineering_feature#feature | FeatureEngineeringFeature#feature}.
	Feature *FeatureEngineeringFeatureFunctionSecondaryKeysFeature `field:"required" json:"feature" yaml:"feature"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/feature_engineering_feature#key | FeatureEngineeringFeature#key}.
	Key *string `field:"required" json:"key" yaml:"key"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/feature_engineering_feature#max_keys | FeatureEngineeringFeature#max_keys}.
	MaxKeys *float64 `field:"required" json:"maxKeys" yaml:"maxKeys"`
}

