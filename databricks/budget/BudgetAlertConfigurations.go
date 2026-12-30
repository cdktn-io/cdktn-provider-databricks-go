// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package budget


type BudgetAlertConfigurations struct {
	// action_configurations block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/budget#action_configurations | Budget#action_configurations}
	ActionConfigurations interface{} `field:"optional" json:"actionConfigurations" yaml:"actionConfigurations"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/budget#alert_configuration_id | Budget#alert_configuration_id}.
	AlertConfigurationId *string `field:"optional" json:"alertConfigurationId" yaml:"alertConfigurationId"`
	// principal_overrides block.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/budget#principal_overrides | Budget#principal_overrides}
	PrincipalOverrides interface{} `field:"optional" json:"principalOverrides" yaml:"principalOverrides"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/budget#quantity_threshold | Budget#quantity_threshold}.
	QuantityThreshold *string `field:"optional" json:"quantityThreshold" yaml:"quantityThreshold"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/budget#quantity_type | Budget#quantity_type}.
	QuantityType *string `field:"optional" json:"quantityType" yaml:"quantityType"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/budget#scope_type | Budget#scope_type}.
	ScopeType *string `field:"optional" json:"scopeType" yaml:"scopeType"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/budget#time_period | Budget#time_period}.
	TimePeriod *string `field:"optional" json:"timePeriod" yaml:"timePeriod"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/budget#trigger_type | Budget#trigger_type}.
	TriggerType *string `field:"optional" json:"triggerType" yaml:"triggerType"`
}

