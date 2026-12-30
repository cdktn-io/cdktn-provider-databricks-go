// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package featureengineeringfeature


type FeatureEngineeringFeatureFunctionLookupEntities struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/feature_engineering_feature#entity | FeatureEngineeringFeature#entity}.
	Entity *string `field:"required" json:"entity" yaml:"entity"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/feature_engineering_feature#input | FeatureEngineeringFeature#input}.
	Input *FeatureEngineeringFeatureFunctionLookupEntitiesInput `field:"required" json:"input" yaml:"input"`
}

