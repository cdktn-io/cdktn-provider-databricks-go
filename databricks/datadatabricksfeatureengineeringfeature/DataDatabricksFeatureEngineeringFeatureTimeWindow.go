// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabricksfeatureengineeringfeature


type DataDatabricksFeatureEngineeringFeatureTimeWindow struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/feature_engineering_feature#continuous | DataDatabricksFeatureEngineeringFeature#continuous}.
	Continuous *DataDatabricksFeatureEngineeringFeatureTimeWindowContinuous `field:"optional" json:"continuous" yaml:"continuous"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/feature_engineering_feature#rolling | DataDatabricksFeatureEngineeringFeature#rolling}.
	Rolling *DataDatabricksFeatureEngineeringFeatureTimeWindowRolling `field:"optional" json:"rolling" yaml:"rolling"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/feature_engineering_feature#sawtooth | DataDatabricksFeatureEngineeringFeature#sawtooth}.
	Sawtooth *DataDatabricksFeatureEngineeringFeatureTimeWindowSawtooth `field:"optional" json:"sawtooth" yaml:"sawtooth"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/feature_engineering_feature#sliding | DataDatabricksFeatureEngineeringFeature#sliding}.
	Sliding *DataDatabricksFeatureEngineeringFeatureTimeWindowSliding `field:"optional" json:"sliding" yaml:"sliding"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/feature_engineering_feature#start_time | DataDatabricksFeatureEngineeringFeature#start_time}.
	StartTime *string `field:"optional" json:"startTime" yaml:"startTime"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/feature_engineering_feature#tumbling | DataDatabricksFeatureEngineeringFeature#tumbling}.
	Tumbling *DataDatabricksFeatureEngineeringFeatureTimeWindowTumbling `field:"optional" json:"tumbling" yaml:"tumbling"`
}

