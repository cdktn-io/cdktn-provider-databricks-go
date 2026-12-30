// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package featureengineeringfeature


type FeatureEngineeringFeatureFunctionLookup struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/feature_engineering_feature#entities | FeatureEngineeringFeature#entities}.
	Entities interface{} `field:"required" json:"entities" yaml:"entities"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/feature_engineering_feature#feature | FeatureEngineeringFeature#feature}.
	Feature *FeatureEngineeringFeatureFunctionLookupFeature `field:"required" json:"feature" yaml:"feature"`
}

