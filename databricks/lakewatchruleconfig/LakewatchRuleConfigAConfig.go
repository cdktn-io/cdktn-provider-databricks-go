// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package lakewatchruleconfig

import (
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type LakewatchRuleConfigAConfig struct {
	// Experimental.
	Connection interface{} `field:"optional" json:"connection" yaml:"connection"`
	// Experimental.
	Count interface{} `field:"optional" json:"count" yaml:"count"`
	// Experimental.
	DependsOn *[]cdktn.ITerraformDependable `field:"optional" json:"dependsOn" yaml:"dependsOn"`
	// Experimental.
	ForEach cdktn.ITerraformIterator `field:"optional" json:"forEach" yaml:"forEach"`
	// Experimental.
	Lifecycle *cdktn.TerraformResourceLifecycle `field:"optional" json:"lifecycle" yaml:"lifecycle"`
	// Experimental.
	Provider cdktn.TerraformProvider `field:"optional" json:"provider" yaml:"provider"`
	// Experimental.
	Provisioners *[]interface{} `field:"optional" json:"provisioners" yaml:"provisioners"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/lakewatch_rule_config#parent | LakewatchRuleConfigA#parent}.
	Parent *string `field:"required" json:"parent" yaml:"parent"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/lakewatch_rule_config#default_folder | LakewatchRuleConfigA#default_folder}.
	DefaultFolder *string `field:"optional" json:"defaultFolder" yaml:"defaultFolder"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/lakewatch_rule_config#default_schedule | LakewatchRuleConfigA#default_schedule}.
	DefaultSchedule *LakewatchRuleConfigDefaultSchedule `field:"optional" json:"defaultSchedule" yaml:"defaultSchedule"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/lakewatch_rule_config#default_signal_collation_window | LakewatchRuleConfigA#default_signal_collation_window}.
	DefaultSignalCollationWindow *string `field:"optional" json:"defaultSignalCollationWindow" yaml:"defaultSignalCollationWindow"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/lakewatch_rule_config#detection_categories | LakewatchRuleConfigA#detection_categories}.
	DetectionCategories *[]*string `field:"optional" json:"detectionCategories" yaml:"detectionCategories"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/lakewatch_rule_config#provider_config | LakewatchRuleConfigA#provider_config}.
	ProviderConfig *LakewatchRuleConfigProviderConfig `field:"optional" json:"providerConfig" yaml:"providerConfig"`
}

