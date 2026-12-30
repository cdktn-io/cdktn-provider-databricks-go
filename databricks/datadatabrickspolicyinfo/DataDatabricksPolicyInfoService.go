// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabrickspolicyinfo


type DataDatabricksPolicyInfoService struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/policy_info#mode | DataDatabricksPolicyInfo#mode}.
	Mode *string `field:"required" json:"mode" yaml:"mode"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/policy_info#builtin | DataDatabricksPolicyInfo#builtin}.
	Builtin *DataDatabricksPolicyInfoServiceBuiltin `field:"optional" json:"builtin" yaml:"builtin"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/policy_info#conversation_window | DataDatabricksPolicyInfo#conversation_window}.
	ConversationWindow *DataDatabricksPolicyInfoServiceConversationWindow `field:"optional" json:"conversationWindow" yaml:"conversationWindow"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/policy_info#custom | DataDatabricksPolicyInfo#custom}.
	Custom *DataDatabricksPolicyInfoServiceCustom `field:"optional" json:"custom" yaml:"custom"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/policy_info#external | DataDatabricksPolicyInfo#external}.
	External *DataDatabricksPolicyInfoServiceExternal `field:"optional" json:"external" yaml:"external"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/policy_info#phases | DataDatabricksPolicyInfo#phases}.
	Phases *[]*string `field:"optional" json:"phases" yaml:"phases"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/policy_info#rank | DataDatabricksPolicyInfo#rank}.
	Rank *float64 `field:"optional" json:"rank" yaml:"rank"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/policy_info#stream_mode | DataDatabricksPolicyInfo#stream_mode}.
	StreamMode *string `field:"optional" json:"streamMode" yaml:"streamMode"`
}

