// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package accountnetworkpolicy

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-databricks-go/databricks/v19/jsii"

	"github.com/cdktn-io/cdktn-provider-databricks-go/databricks/v19/accountnetworkpolicy/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeWorkspaceApiOutputReference interface {
	cdktn.ComplexObject
	// the index of the complex object in a list.
	// Experimental.
	ComplexObjectIndex() interface{}
	// Experimental.
	SetComplexObjectIndex(val interface{})
	// set to true if this item is from inside a set and needs tolist() for accessing it set to "0" for single list items.
	// Experimental.
	ComplexObjectIsFromSet() *bool
	// Experimental.
	SetComplexObjectIsFromSet(val *bool)
	// The creation stack of this resolvable which will be appended to errors thrown during resolution.
	//
	// If this returns an empty array the stack will not be attached.
	// Experimental.
	CreationStack() *[]*string
	ExcludedScopes() *[]*string
	SetExcludedScopes(val *[]*string)
	ExcludedScopesInput() *[]*string
	// Experimental.
	Fqn() *string
	InternalValue() interface{}
	SetInternalValue(val interface{})
	ScopeQualifier() *string
	SetScopeQualifier(val *string)
	ScopeQualifierInput() *string
	Scopes() *[]*string
	SetScopes(val *[]*string)
	ScopesInput() *[]*string
	// Experimental.
	TerraformAttribute() *string
	// Experimental.
	SetTerraformAttribute(val *string)
	// Experimental.
	TerraformResource() cdktn.IInterpolatingParent
	// Experimental.
	SetTerraformResource(val cdktn.IInterpolatingParent)
	// Experimental.
	ComputeFqn() *string
	// Experimental.
	GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{}
	// Experimental.
	GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable
	// Experimental.
	GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool
	// Experimental.
	GetListAttribute(terraformAttribute *string) *[]*string
	// Experimental.
	GetNumberAttribute(terraformAttribute *string) *float64
	// Experimental.
	GetNumberListAttribute(terraformAttribute *string) *[]*float64
	// Experimental.
	GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64
	// Experimental.
	GetStringAttribute(terraformAttribute *string) *string
	// Experimental.
	GetStringMapAttribute(terraformAttribute *string) *map[string]*string
	// Experimental.
	InterpolationAsList() cdktn.IResolvable
	// Experimental.
	InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable
	ResetExcludedScopes()
	ResetScopeQualifier()
	ResetScopes()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeWorkspaceApiOutputReference
type jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeWorkspaceApiOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeWorkspaceApiOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeWorkspaceApiOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeWorkspaceApiOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeWorkspaceApiOutputReference) ExcludedScopes() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"excludedScopes",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeWorkspaceApiOutputReference) ExcludedScopesInput() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"excludedScopesInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeWorkspaceApiOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeWorkspaceApiOutputReference) InternalValue() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeWorkspaceApiOutputReference) ScopeQualifier() *string {
	var returns *string
	_jsii_.Get(
		j,
		"scopeQualifier",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeWorkspaceApiOutputReference) ScopeQualifierInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"scopeQualifierInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeWorkspaceApiOutputReference) Scopes() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"scopes",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeWorkspaceApiOutputReference) ScopesInput() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"scopesInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeWorkspaceApiOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeWorkspaceApiOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeWorkspaceApiOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeWorkspaceApiOutputReference {
	_init_.Initialize()

	if err := validateNewAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeWorkspaceApiOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeWorkspaceApiOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-databricks.accountNetworkPolicy.AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeWorkspaceApiOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeWorkspaceApiOutputReference_Override(a AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeWorkspaceApiOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-databricks.accountNetworkPolicy.AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeWorkspaceApiOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		a,
	)
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeWorkspaceApiOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeWorkspaceApiOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeWorkspaceApiOutputReference)SetExcludedScopes(val *[]*string) {
	if err := j.validateSetExcludedScopesParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"excludedScopes",
		val,
	)
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeWorkspaceApiOutputReference)SetInternalValue(val interface{}) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeWorkspaceApiOutputReference)SetScopeQualifier(val *string) {
	if err := j.validateSetScopeQualifierParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"scopeQualifier",
		val,
	)
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeWorkspaceApiOutputReference)SetScopes(val *[]*string) {
	if err := j.validateSetScopesParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"scopes",
		val,
	)
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeWorkspaceApiOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeWorkspaceApiOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeWorkspaceApiOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		a,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeWorkspaceApiOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
	if err := a.validateGetAnyMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		a,
		"getAnyMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeWorkspaceApiOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := a.validateGetBooleanAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		a,
		"getBooleanAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeWorkspaceApiOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
	if err := a.validateGetBooleanMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*bool

	_jsii_.Invoke(
		a,
		"getBooleanMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeWorkspaceApiOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
	if err := a.validateGetListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*string

	_jsii_.Invoke(
		a,
		"getListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeWorkspaceApiOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
	if err := a.validateGetNumberAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *float64

	_jsii_.Invoke(
		a,
		"getNumberAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeWorkspaceApiOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
	if err := a.validateGetNumberListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*float64

	_jsii_.Invoke(
		a,
		"getNumberListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeWorkspaceApiOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
	if err := a.validateGetNumberMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*float64

	_jsii_.Invoke(
		a,
		"getNumberMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeWorkspaceApiOutputReference) GetStringAttribute(terraformAttribute *string) *string {
	if err := a.validateGetStringAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		a,
		"getStringAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeWorkspaceApiOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
	if err := a.validateGetStringMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*string

	_jsii_.Invoke(
		a,
		"getStringMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeWorkspaceApiOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		a,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeWorkspaceApiOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := a.validateInterpolationForAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		a,
		"interpolationForAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeWorkspaceApiOutputReference) ResetExcludedScopes() {
	_jsii_.InvokeVoid(
		a,
		"resetExcludedScopes",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeWorkspaceApiOutputReference) ResetScopeQualifier() {
	_jsii_.InvokeVoid(
		a,
		"resetScopeQualifier",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeWorkspaceApiOutputReference) ResetScopes() {
	_jsii_.InvokeVoid(
		a,
		"resetScopes",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeWorkspaceApiOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
	if err := a.validateResolveParameters(context); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		a,
		"resolve",
		[]interface{}{context},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeWorkspaceApiOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		a,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

