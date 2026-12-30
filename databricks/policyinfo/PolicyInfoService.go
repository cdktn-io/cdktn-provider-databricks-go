// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package policyinfo


type PolicyInfoService struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/policy_info#mode | PolicyInfo#mode}.
	Mode *string `field:"required" json:"mode" yaml:"mode"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/policy_info#builtin | PolicyInfo#builtin}.
	Builtin *PolicyInfoServiceBuiltin `field:"optional" json:"builtin" yaml:"builtin"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/policy_info#conversation_window | PolicyInfo#conversation_window}.
	ConversationWindow *PolicyInfoServiceConversationWindow `field:"optional" json:"conversationWindow" yaml:"conversationWindow"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/policy_info#custom | PolicyInfo#custom}.
	Custom *PolicyInfoServiceCustom `field:"optional" json:"custom" yaml:"custom"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/policy_info#external | PolicyInfo#external}.
	External *PolicyInfoServiceExternal `field:"optional" json:"external" yaml:"external"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/policy_info#phases | PolicyInfo#phases}.
	Phases *[]*string `field:"optional" json:"phases" yaml:"phases"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/policy_info#rank | PolicyInfo#rank}.
	Rank *float64 `field:"optional" json:"rank" yaml:"rank"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/resources/policy_info#stream_mode | PolicyInfo#stream_mode}.
	StreamMode *string `field:"optional" json:"streamMode" yaml:"streamMode"`
}

