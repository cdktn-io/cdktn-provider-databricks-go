// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabrickspolicyinfos


type DataDatabricksPolicyInfosPoliciesService struct {
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/policy_infos#mode | DataDatabricksPolicyInfos#mode}.
	Mode *string `field:"required" json:"mode" yaml:"mode"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/policy_infos#builtin | DataDatabricksPolicyInfos#builtin}.
	Builtin *DataDatabricksPolicyInfosPoliciesServiceBuiltin `field:"optional" json:"builtin" yaml:"builtin"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/policy_infos#conversation_window | DataDatabricksPolicyInfos#conversation_window}.
	ConversationWindow *DataDatabricksPolicyInfosPoliciesServiceConversationWindow `field:"optional" json:"conversationWindow" yaml:"conversationWindow"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/policy_infos#custom | DataDatabricksPolicyInfos#custom}.
	Custom *DataDatabricksPolicyInfosPoliciesServiceCustom `field:"optional" json:"custom" yaml:"custom"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/policy_infos#external | DataDatabricksPolicyInfos#external}.
	External *DataDatabricksPolicyInfosPoliciesServiceExternal `field:"optional" json:"external" yaml:"external"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/policy_infos#phases | DataDatabricksPolicyInfos#phases}.
	Phases *[]*string `field:"optional" json:"phases" yaml:"phases"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/policy_infos#rank | DataDatabricksPolicyInfos#rank}.
	Rank *float64 `field:"optional" json:"rank" yaml:"rank"`
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/databricks/databricks/1.150.0/docs/data-sources/policy_infos#stream_mode | DataDatabricksPolicyInfos#stream_mode}.
	StreamMode *string `field:"optional" json:"streamMode" yaml:"streamMode"`
}

