// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package featureengineeringfeature


type FeatureEngineeringFeatureSourceIcebergTableSourceDatePartition struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/feature_engineering_feature#column | FeatureEngineeringFeature#column}.
	Column *string `field:"required" json:"column" yaml:"column"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/feature_engineering_feature#spark_datetime_format | FeatureEngineeringFeature#spark_datetime_format}.
	SparkDatetimeFormat *string `field:"optional" json:"sparkDatetimeFormat" yaml:"sparkDatetimeFormat"`
}

