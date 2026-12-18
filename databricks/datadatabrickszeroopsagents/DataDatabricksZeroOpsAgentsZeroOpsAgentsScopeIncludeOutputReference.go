// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabrickszeroopsagents

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-databricks-go/databricks/v19/jsii"

	"github.com/cdktn-io/cdktn-provider-databricks-go/databricks/v19/datadatabrickszeroopsagents/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference interface {
	cdktn.ComplexObject
	AllAccessible() DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeAllAccessibleOutputReference
	AllAccessibleInput() interface{}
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
	JobId() *string
	SetJobId(val *string)
	JobIdInput() *string
	Owner() DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOwnerOutputReference
	OwnerInput() interface{}
	RunAs() DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeRunAsOutputReference
	RunAsInput() interface{}
	Schema() *string
	SetSchema(val *string)
	SchemaInput() *string
	Tag() DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeTagOutputReference
	TagInput() interface{}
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
	PutAllAccessible(value *DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeAllAccessible)
	PutOwner(value *DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOwner)
	PutRunAs(value *DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeRunAs)
	PutTag(value *DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeTag)
	ResetAllAccessible()
	ResetJobId()
	ResetOwner()
	ResetRunAs()
	ResetSchema()
	ResetTag()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference
type jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference) AllAccessible() DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeAllAccessibleOutputReference {
	var returns DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeAllAccessibleOutputReference
	_jsii_.Get(
		j,
		"allAccessible",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference) AllAccessibleInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"allAccessibleInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference) InternalValue() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference) JobId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"jobId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference) JobIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"jobIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference) Owner() DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOwnerOutputReference {
	var returns DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOwnerOutputReference
	_jsii_.Get(
		j,
		"owner",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference) OwnerInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"ownerInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference) RunAs() DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeRunAsOutputReference {
	var returns DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeRunAsOutputReference
	_jsii_.Get(
		j,
		"runAs",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference) RunAsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"runAsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference) Schema() *string {
	var returns *string
	_jsii_.Get(
		j,
		"schema",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference) SchemaInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"schemaInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference) Tag() DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeTagOutputReference {
	var returns DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeTagOutputReference
	_jsii_.Get(
		j,
		"tag",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference) TagInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"tagInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewDataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string, complexObjectIndex *float64, complexObjectIsFromSet *bool) DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference {
	_init_.Initialize()

	if err := validateNewDataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReferenceParameters(terraformResource, terraformAttribute, complexObjectIndex, complexObjectIsFromSet); err != nil {
		panic(err)
	}
	j := jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-databricks.dataDatabricksZeroOpsAgents.DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference",
		[]interface{}{terraformResource, terraformAttribute, complexObjectIndex, complexObjectIsFromSet},
		&j,
	)

	return &j
}

func NewDataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference_Override(d DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string, complexObjectIndex *float64, complexObjectIsFromSet *bool) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-databricks.dataDatabricksZeroOpsAgents.DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference",
		[]interface{}{terraformResource, terraformAttribute, complexObjectIndex, complexObjectIsFromSet},
		d,
	)
}

func (j *jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference)SetInternalValue(val interface{}) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference)SetJobId(val *string) {
	if err := j.validateSetJobIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"jobId",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference)SetSchema(val *string) {
	if err := j.validateSetSchemaParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"schema",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (d *jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		d,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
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

func (d *jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (d *jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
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

func (d *jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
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

func (d *jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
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

func (d *jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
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

func (d *jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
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

func (d *jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference) GetStringAttribute(terraformAttribute *string) *string {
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

func (d *jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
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

func (d *jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		d,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (d *jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference) PutAllAccessible(value *DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeAllAccessible) {
	if err := d.validatePutAllAccessibleParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putAllAccessible",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference) PutOwner(value *DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOwner) {
	if err := d.validatePutOwnerParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putOwner",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference) PutRunAs(value *DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeRunAs) {
	if err := d.validatePutRunAsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putRunAs",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference) PutTag(value *DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeTag) {
	if err := d.validatePutTagParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putTag",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference) ResetAllAccessible() {
	_jsii_.InvokeVoid(
		d,
		"resetAllAccessible",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference) ResetJobId() {
	_jsii_.InvokeVoid(
		d,
		"resetJobId",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference) ResetOwner() {
	_jsii_.InvokeVoid(
		d,
		"resetOwner",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference) ResetRunAs() {
	_jsii_.InvokeVoid(
		d,
		"resetRunAs",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference) ResetSchema() {
	_jsii_.InvokeVoid(
		d,
		"resetSchema",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference) ResetTag() {
	_jsii_.InvokeVoid(
		d,
		"resetTag",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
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

func (d *jsiiProxy_DataDatabricksZeroOpsAgentsZeroOpsAgentsScopeIncludeOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		d,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

