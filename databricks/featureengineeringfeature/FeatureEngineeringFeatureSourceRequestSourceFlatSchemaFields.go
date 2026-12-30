// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package featureengineeringfeature


type FeatureEngineeringFeatureSourceRequestSourceFlatSchemaFields struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/feature_engineering_feature#data_type | FeatureEngineeringFeature#data_type}.
	DataType *string `field:"required" json:"dataType" yaml:"dataType"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/feature_engineering_feature#name | FeatureEngineeringFeature#name}.
	Name *string `field:"required" json:"name" yaml:"name"`
}

