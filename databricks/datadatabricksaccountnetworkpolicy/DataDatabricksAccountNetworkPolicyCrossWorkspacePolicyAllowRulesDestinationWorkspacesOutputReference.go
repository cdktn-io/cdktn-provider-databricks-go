// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabricksaccountnetworkpolicy

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-databricks-go/databricks/v19/jsii"

	"github.com/cdktn-io/cdktn-provider-databricks-go/databricks/v19/datadatabricksaccountnetworkpolicy/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference interface {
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
	SelectedWorkspaces() DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesSelectedWorkspacesOutputReference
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
	PutSelectedWorkspaces(value *DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesSelectedWorkspaces)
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

// The jsii proxy struct for DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference
type jsiiProxy_DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) AllWorkspaces() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"allWorkspaces",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) AllWorkspacesInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"allWorkspacesInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) AttachedWorkspaces() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"attachedWorkspaces",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) AttachedWorkspacesInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"attachedWorkspacesInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) InternalValue() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) SelectedWorkspaces() DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesSelectedWorkspacesOutputReference {
	var returns DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesSelectedWorkspacesOutputReference
	_jsii_.Get(
		j,
		"selectedWorkspaces",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) SelectedWorkspacesInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"selectedWorkspacesInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewDataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference {
	_init_.Initialize()

	if err := validateNewDataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-databricks.dataDatabricksAccountNetworkPolicy.DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewDataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference_Override(d DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-databricks.dataDatabricksAccountNetworkPolicy.DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		d,
	)
}

func (j *jsiiProxy_DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference)SetAllWorkspaces(val interface{}) {
	if err := j.validateSetAllWorkspacesParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"allWorkspaces",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference)SetAttachedWorkspaces(val interface{}) {
	if err := j.validateSetAttachedWorkspacesParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"attachedWorkspaces",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference)SetInternalValue(val interface{}) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (d *jsiiProxy_DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		d,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
	if err := d.validateGetAnyMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		d,
		"getAnyMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := d.validateGetBooleanAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		d,
		"getBooleanAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
	if err := d.validateGetBooleanMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*bool

	_jsii_.Invoke(
		d,
		"getBooleanMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
	if err := d.validateGetListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*string

	_jsii_.Invoke(
		d,
		"getListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
	if err := d.validateGetNumberAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *float64

	_jsii_.Invoke(
		d,
		"getNumberAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
	if err := d.validateGetNumberListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*float64

	_jsii_.Invoke(
		d,
		"getNumberListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
	if err := d.validateGetNumberMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*float64

	_jsii_.Invoke(
		d,
		"getNumberMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) GetStringAttribute(terraformAttribute *string) *string {
	if err := d.validateGetStringAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		d,
		"getStringAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
	if err := d.validateGetStringMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*string

	_jsii_.Invoke(
		d,
		"getStringMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		d,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := d.validateInterpolationForAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		d,
		"interpolationForAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) PutSelectedWorkspaces(value *DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesSelectedWorkspaces) {
	if err := d.validatePutSelectedWorkspacesParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putSelectedWorkspaces",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) ResetAllWorkspaces() {
	_jsii_.InvokeVoid(
		d,
		"resetAllWorkspaces",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) ResetAttachedWorkspaces() {
	_jsii_.InvokeVoid(
		d,
		"resetAttachedWorkspaces",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) ResetSelectedWorkspaces() {
	_jsii_.InvokeVoid(
		d,
		"resetSelectedWorkspaces",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
	if err := d.validateResolveParameters(context); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		d,
		"resolve",
		[]interface{}{context},
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksAccountNetworkPolicyCrossWorkspacePolicyAllowRulesDestinationWorkspacesOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		d,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

