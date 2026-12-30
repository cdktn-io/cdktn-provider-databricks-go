// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package featureengineeringfeature


type FeatureEngineeringFeatureTimeWindow struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/feature_engineering_feature#continuous | FeatureEngineeringFeature#continuous}.
	Continuous *FeatureEngineeringFeatureTimeWindowContinuous `field:"optional" json:"continuous" yaml:"continuous"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/feature_engineering_feature#rolling | FeatureEngineeringFeature#rolling}.
	Rolling *FeatureEngineeringFeatureTimeWindowRolling `field:"optional" json:"rolling" yaml:"rolling"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/feature_engineering_feature#sawtooth | FeatureEngineeringFeature#sawtooth}.
	Sawtooth *FeatureEngineeringFeatureTimeWindowSawtooth `field:"optional" json:"sawtooth" yaml:"sawtooth"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/feature_engineering_feature#sliding | FeatureEngineeringFeature#sliding}.
	Sliding *FeatureEngineeringFeatureTimeWindowSliding `field:"optional" json:"sliding" yaml:"sliding"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/feature_engineering_feature#start_time | FeatureEngineeringFeature#start_time}.
	StartTime *string `field:"optional" json:"startTime" yaml:"startTime"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/feature_engineering_feature#tumbling | FeatureEngineeringFeature#tumbling}.
	Tumbling *FeatureEngineeringFeatureTimeWindowTumbling `field:"optional" json:"tumbling" yaml:"tumbling"`
}

