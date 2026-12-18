// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package accountnetworkpolicy

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-databricks-go/databricks/v19/jsii"

	"github.com/cdktn-io/cdktn-provider-databricks-go/databricks/v19/accountnetworkpolicy/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference interface {
	cdktn.ComplexObject
	AllWorkspaces() interface{}
	SetAllWorkspaces(val interface{})
	AllWorkspacesInput() interface{}
	AttachedWorkspaces() interface{}
	SetAttachedWorkspaces(val interface{})
	AttachedWorkspacesInput() interface{}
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
	// Experimental.
	Fqn() *string
	InternalValue() interface{}
	SetInternalValue(val interface{})
	SelectedWorkspaces() AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesSelectedWorkspacesOutputReference
	SelectedWorkspacesInput() interface{}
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
	PutSelectedWorkspaces(value *AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesSelectedWorkspaces)
	ResetAllWorkspaces()
	ResetAttachedWorkspaces()
	ResetSelectedWorkspaces()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference
type jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) AllWorkspaces() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"allWorkspaces",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) AllWorkspacesInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"allWorkspacesInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) AttachedWorkspaces() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"attachedWorkspaces",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) AttachedWorkspacesInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"attachedWorkspacesInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) InternalValue() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) SelectedWorkspaces() AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesSelectedWorkspacesOutputReference {
	var returns AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesSelectedWorkspacesOutputReference
	_jsii_.Get(
		j,
		"selectedWorkspaces",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) SelectedWorkspacesInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"selectedWorkspacesInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference {
	_init_.Initialize()

	if err := validateNewAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-databricks.accountNetworkPolicy.AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference_Override(a AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-databricks.accountNetworkPolicy.AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		a,
	)
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference)SetAllWorkspaces(val interface{}) {
	if err := j.validateSetAllWorkspacesParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"allWorkspaces",
		val,
	)
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference)SetAttachedWorkspaces(val interface{}) {
	if err := j.validateSetAttachedWorkspacesParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"attachedWorkspaces",
		val,
	)
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference)SetInternalValue(val interface{}) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		a,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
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

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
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

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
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

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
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

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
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

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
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

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) GetStringAttribute(terraformAttribute *string) *string {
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

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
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

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		a,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) PutSelectedWorkspaces(value *AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesSelectedWorkspaces) {
	if err := a.validatePutSelectedWorkspacesParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		a,
		"putSelectedWorkspaces",
		[]interface{}{value},
	)
}

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) ResetAllWorkspaces() {
	_jsii_.InvokeVoid(
		a,
		"resetAllWorkspaces",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) ResetAttachedWorkspaces() {
	_jsii_.InvokeVoid(
		a,
		"resetAttachedWorkspaces",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) ResetSelectedWorkspaces() {
	_jsii_.InvokeVoid(
		a,
		"resetSelectedWorkspaces",
		nil, // no parameters
	)
}

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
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

func (a *jsiiProxy_AccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		a,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

