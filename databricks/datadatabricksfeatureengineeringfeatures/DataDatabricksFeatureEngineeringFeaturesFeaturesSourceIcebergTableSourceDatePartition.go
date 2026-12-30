// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabricksfeatureengineeringfeatures


type DataDatabricksFeatureEngineeringFeaturesFeaturesSourceIcebergTableSourceDatePartition struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/feature_engineering_features#column | DataDatabricksFeatureEngineeringFeatures#column}.
	Column *string `field:"required" json:"column" yaml:"column"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/feature_engineering_features#spark_datetime_format | DataDatabricksFeatureEngineeringFeatures#spark_datetime_format}.
	SparkDatetimeFormat *string `field:"optional" json:"sparkDatetimeFormat" yaml:"sparkDatetimeFormat"`
}

