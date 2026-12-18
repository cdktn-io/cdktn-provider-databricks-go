// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

//go:build no_runtime_type_checking

package zeroopsagent

// Building without runtime type checking enabled, so all the below just return nil

func (z *jsiiProxy_ZeroOpsAgentScopeIncludeList) validateAllWithMapKeyParameters(mapKeyAttributeName *string) error {
	return nil
}

func (z *jsiiProxy_ZeroOpsAgentScopeIncludeList) validateGetParameters(index *float64) error {
	return nil
}

func (z *jsiiProxy_ZeroOpsAgentScopeIncludeList) validateResolveParameters(context cdktn.IResolveContext) error {
	return nil
}

func (j *jsiiProxy_ZeroOpsAgentScopeIncludeList) validateSetInternalValueParameters(val interface{}) error {
	return nil
}

func (j *jsiiProxy_ZeroOpsAgentScopeIncludeList) validateSetTerraformAttributeParameters(val *string) error {
	return nil
}

func (j *jsiiProxy_ZeroOpsAgentScopeIncludeList) validateSetTerraformResourceParameters(val cdktn.IInterpolatingParent) error {
	return nil
}

func (j *jsiiProxy_ZeroOpsAgentScopeIncludeList) validateSetWrapsSetParameters(val *bool) error {
	return nil
}

func validateNewZeroOpsAgentScopeIncludeListParameters(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string, wrapsSet *bool) error {
	return nil
}

