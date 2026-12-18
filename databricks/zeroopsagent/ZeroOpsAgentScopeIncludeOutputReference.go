// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package zeroopsagent

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-databricks-go/databricks/v19/jsii"

	"github.com/cdktn-io/cdktn-provider-databricks-go/databricks/v19/zeroopsagent/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type ZeroOpsAgentScopeIncludeOutputReference interface {
	cdktn.ComplexObject
	AllAccessible() ZeroOpsAgentScopeIncludeAllAccessibleOutputReference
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
	Owner() ZeroOpsAgentScopeIncludeOwnerOutputReference
	OwnerInput() interface{}
	RunAs() ZeroOpsAgentScopeIncludeRunAsOutputReference
	RunAsInput() interface{}
	Schema() *string
	SetSchema(val *string)
	SchemaInput() *string
	Tag() ZeroOpsAgentScopeIncludeTagOutputReference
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
	PutAllAccessible(value *ZeroOpsAgentScopeIncludeAllAccessible)
	PutOwner(value *ZeroOpsAgentScopeIncludeOwner)
	PutRunAs(value *ZeroOpsAgentScopeIncludeRunAs)
	PutTag(value *ZeroOpsAgentScopeIncludeTag)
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

// The jsii proxy struct for ZeroOpsAgentScopeIncludeOutputReference
type jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference) AllAccessible() ZeroOpsAgentScopeIncludeAllAccessibleOutputReference {
	var returns ZeroOpsAgentScopeIncludeAllAccessibleOutputReference
	_jsii_.Get(
		j,
		"allAccessible",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference) AllAccessibleInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"allAccessibleInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference) InternalValue() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference) JobId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"jobId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference) JobIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"jobIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference) Owner() ZeroOpsAgentScopeIncludeOwnerOutputReference {
	var returns ZeroOpsAgentScopeIncludeOwnerOutputReference
	_jsii_.Get(
		j,
		"owner",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference) OwnerInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"ownerInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference) RunAs() ZeroOpsAgentScopeIncludeRunAsOutputReference {
	var returns ZeroOpsAgentScopeIncludeRunAsOutputReference
	_jsii_.Get(
		j,
		"runAs",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference) RunAsInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"runAsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference) Schema() *string {
	var returns *string
	_jsii_.Get(
		j,
		"schema",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference) SchemaInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"schemaInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference) Tag() ZeroOpsAgentScopeIncludeTagOutputReference {
	var returns ZeroOpsAgentScopeIncludeTagOutputReference
	_jsii_.Get(
		j,
		"tag",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference) TagInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"tagInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewZeroOpsAgentScopeIncludeOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string, complexObjectIndex *float64, complexObjectIsFromSet *bool) ZeroOpsAgentScopeIncludeOutputReference {
	_init_.Initialize()

	if err := validateNewZeroOpsAgentScopeIncludeOutputReferenceParameters(terraformResource, terraformAttribute, complexObjectIndex, complexObjectIsFromSet); err != nil {
		panic(err)
	}
	j := jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-databricks.zeroOpsAgent.ZeroOpsAgentScopeIncludeOutputReference",
		[]interface{}{terraformResource, terraformAttribute, complexObjectIndex, complexObjectIsFromSet},
		&j,
	)

	return &j
}

func NewZeroOpsAgentScopeIncludeOutputReference_Override(z ZeroOpsAgentScopeIncludeOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string, complexObjectIndex *float64, complexObjectIsFromSet *bool) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-databricks.zeroOpsAgent.ZeroOpsAgentScopeIncludeOutputReference",
		[]interface{}{terraformResource, terraformAttribute, complexObjectIndex, complexObjectIsFromSet},
		z,
	)
}

func (j *jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference)SetInternalValue(val interface{}) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference)SetJobId(val *string) {
	if err := j.validateSetJobIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"jobId",
		val,
	)
}

func (j *jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference)SetSchema(val *string) {
	if err := j.validateSetSchemaParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"schema",
		val,
	)
}

func (j *jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (z *jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		z,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (z *jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
	if err := z.validateGetAnyMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		z,
		"getAnyMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (z *jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := z.validateGetBooleanAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		z,
		"getBooleanAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (z *jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
	if err := z.validateGetBooleanMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*bool

	_jsii_.Invoke(
		z,
		"getBooleanMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (z *jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
	if err := z.validateGetListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*string

	_jsii_.Invoke(
		z,
		"getListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (z *jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
	if err := z.validateGetNumberAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *float64

	_jsii_.Invoke(
		z,
		"getNumberAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (z *jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
	if err := z.validateGetNumberListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*float64

	_jsii_.Invoke(
		z,
		"getNumberListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (z *jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
	if err := z.validateGetNumberMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*float64

	_jsii_.Invoke(
		z,
		"getNumberMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (z *jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference) GetStringAttribute(terraformAttribute *string) *string {
	if err := z.validateGetStringAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		z,
		"getStringAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (z *jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
	if err := z.validateGetStringMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*string

	_jsii_.Invoke(
		z,
		"getStringMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (z *jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		z,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (z *jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := z.validateInterpolationForAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		z,
		"interpolationForAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (z *jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference) PutAllAccessible(value *ZeroOpsAgentScopeIncludeAllAccessible) {
	if err := z.validatePutAllAccessibleParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		z,
		"putAllAccessible",
		[]interface{}{value},
	)
}

func (z *jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference) PutOwner(value *ZeroOpsAgentScopeIncludeOwner) {
	if err := z.validatePutOwnerParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		z,
		"putOwner",
		[]interface{}{value},
	)
}

func (z *jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference) PutRunAs(value *ZeroOpsAgentScopeIncludeRunAs) {
	if err := z.validatePutRunAsParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		z,
		"putRunAs",
		[]interface{}{value},
	)
}

func (z *jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference) PutTag(value *ZeroOpsAgentScopeIncludeTag) {
	if err := z.validatePutTagParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		z,
		"putTag",
		[]interface{}{value},
	)
}

func (z *jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference) ResetAllAccessible() {
	_jsii_.InvokeVoid(
		z,
		"resetAllAccessible",
		nil, // no parameters
	)
}

func (z *jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference) ResetJobId() {
	_jsii_.InvokeVoid(
		z,
		"resetJobId",
		nil, // no parameters
	)
}

func (z *jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference) ResetOwner() {
	_jsii_.InvokeVoid(
		z,
		"resetOwner",
		nil, // no parameters
	)
}

func (z *jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference) ResetRunAs() {
	_jsii_.InvokeVoid(
		z,
		"resetRunAs",
		nil, // no parameters
	)
}

func (z *jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference) ResetSchema() {
	_jsii_.InvokeVoid(
		z,
		"resetSchema",
		nil, // no parameters
	)
}

func (z *jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference) ResetTag() {
	_jsii_.InvokeVoid(
		z,
		"resetTag",
		nil, // no parameters
	)
}

func (z *jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
	if err := z.validateResolveParameters(context); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		z,
		"resolve",
		[]interface{}{context},
		&returns,
	)

	return returns
}

func (z *jsiiProxy_ZeroOpsAgentScopeIncludeOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		z,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

