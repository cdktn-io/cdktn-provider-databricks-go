// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package accountnetworkpolicy

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-databricks-go/databricks/v19/jsii"

	"github.com/cdktn-io/cdktn-provider-databricks-go/databricks/v19/accountnetworkpolicy/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference interface {
	cdktn.ComplexObject
	Authentication() AccountNetworkPolicyCrossWorkspacePolicyAllowRulesAuthenticationOutputReference
	AuthenticationInput() interface{}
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
	DestinationScope() AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeOutputReference
	DestinationScopeInput() interface{}
	DestinationWorkspaces() AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference
	DestinationWorkspacesInput() interface{}
	// Experimental.
	Fqn() *string
	InternalValue() interface{}
	SetInternalValue(val interface{})
	Label() *string
	SetLabel(val *string)
	LabelInput() *string
	SourceWorkspaces() AccountNetworkPolicyCrossWorkspacePolicyAllowRulesSourceWorkspacesOutputReference
	SourceWorkspacesInput() interface{}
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
	PutAuthentication(value *AccountNetworkPolicyCrossWorkspacePolicyAllowRulesAuthentication)
	PutDestinationScope(value *AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScope)
	PutDestinationWorkspaces(value *AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspaces)
	PutSourceWorkspaces(value *AccountNetworkPolicyCrossWorkspacePolicyAllowRulesSourceWorkspaces)
	ResetAuthentication()
	ResetDestinationScope()
	ResetDestinationWorkspaces()
	ResetLabel()
	ResetSourceWorkspaces()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference
type jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference) Authentication() AccountNetworkPolicyCrossWorkspacePolicyAllowRulesAuthenticationOutputReference {
	var returns AccountNetworkPolicyCrossWorkspacePolicyAllowRulesAuthenticationOutputReference
	_jsii_.Get(
		j,
		"authentication",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference) AuthenticationInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"authenticationInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference) DestinationScope() AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeOutputReference {
	var returns AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScopeOutputReference
	_jsii_.Get(
		j,
		"destinationScope",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference) DestinationScopeInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"destinationScopeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference) DestinationWorkspaces() AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference {
	var returns AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference
	_jsii_.Get(
		j,
		"destinationWorkspaces",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference) DestinationWorkspacesInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"destinationWorkspacesInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference) InternalValue() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference) Label() *string {
	var returns *string
	_jsii_.Get(
		j,
		"label",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference) LabelInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"labelInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference) SourceWorkspaces() AccountNetworkPolicyCrossWorkspacePolicyAllowRulesSourceWorkspacesOutputReference {
	var returns AccountNetworkPolicyCrossWorkspacePolicyAllowRulesSourceWorkspacesOutputReference
	_jsii_.Get(
		j,
		"sourceWorkspaces",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference) SourceWorkspacesInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"sourceWorkspacesInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewAccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string, complexObjectIndex *float64, complexObjectIsFromSet *bool) AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference {
	_init_.Initialize()

	if err := validateNewAccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReferenceParameters(terraformResource, terraformAttribute, complexObjectIndex, complexObjectIsFromSet); err != nil {
		panic(err)
	}
	j := jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-databricks.accountNetworkPolicy.AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference",
		[]interface{}{terraformResource, terraformAttribute, complexObjectIndex, complexObjectIsFromSet},
		&j,
	)

	return &j
}

func NewAccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference_Override(a AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string, complexObjectIndex *float64, complexObjectIsFromSet *bool) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-databricks.accountNetworkPolicy.AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference",
		[]interface{}{terraformResource, terraformAttribute, complexObjectIndex, complexObjectIsFromSet},
		a,
	)
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference)SetInternalValue(val interface{}) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference)SetLabel(val *string) {
	if err := j.validateSetLabelParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"label",
		val,
	)
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		a,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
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

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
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

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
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

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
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

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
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

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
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

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference) GetStringAttribute(terraformAttribute *string) *string {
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

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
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

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		a,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference) PutAuthentication(value *AccountNetworkPolicyCrossWorkspacePolicyAllowRulesAuthentication) {
	if err := a.validatePutAuthenticationParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"putAuthentication",
		[]interface{}{value},
	)
}

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference) PutDestinationScope(value *AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationScope) {
	if err := a.validatePutDestinationScopeParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"putDestinationScope",
		[]interface{}{value},
	)
}

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference) PutDestinationWorkspaces(value *AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspaces) {
	if err := a.validatePutDestinationWorkspacesParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"putDestinationWorkspaces",
		[]interface{}{value},
	)
}

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference) PutSourceWorkspaces(value *AccountNetworkPolicyCrossWorkspacePolicyAllowRulesSourceWorkspaces) {
	if err := a.validatePutSourceWorkspacesParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"putSourceWorkspaces",
		[]interface{}{value},
	)
}

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference) ResetAuthentication() {
	_jsii_.InvokeVoid(
		a,
		"resetAuthentication",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference) ResetDestinationScope() {
	_jsii_.InvokeVoid(
		a,
		"resetDestinationScope",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference) ResetDestinationWorkspaces() {
	_jsii_.InvokeVoid(
		a,
		"resetDestinationWorkspaces",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference) ResetLabel() {
	_jsii_.InvokeVoid(
		a,
		"resetLabel",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference) ResetSourceWorkspaces() {
	_jsii_.InvokeVoid(
		a,
		"resetSourceWorkspaces",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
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

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		a,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

