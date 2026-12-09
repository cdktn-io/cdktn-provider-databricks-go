// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package datadatabrickspolicyinfos

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-databricks-go/databricks/v19/jsii"

	"github.com/cdktn-io/cdktn-provider-databricks-go/databricks/v19/datadatabrickspolicyinfos/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type DataDatabricksPolicyInfosPoliciesServiceOutputReference interface {
	cdktn.ComplexObject
	Builtin() DataDatabricksPolicyInfosPoliciesServiceBuiltinOutputReference
	BuiltinInput() interface{}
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
	ConversationWindow() DataDatabricksPolicyInfosPoliciesServiceConversationWindowOutputReference
	ConversationWindowInput() interface{}
	// The creation stack of this resolvable which will be appended to errors thrown during resolution.
	//
	// If this returns an empty array the stack will not be attached.
	// Experimental.
	CreationStack() *[]*string
	Custom() DataDatabricksPolicyInfosPoliciesServiceCustomOutputReference
	CustomInput() interface{}
	External() DataDatabricksPolicyInfosPoliciesServiceExternalOutputReference
	ExternalInput() interface{}
	// Experimental.
	Fqn() *string
	InternalValue() *DataDatabricksPolicyInfosPoliciesService
	SetInternalValue(val *DataDatabricksPolicyInfosPoliciesService)
	Mode() *string
	SetMode(val *string)
	ModeInput() *string
	Phases() *[]*string
	SetPhases(val *[]*string)
	PhasesInput() *[]*string
	Rank() *float64
	SetRank(val *float64)
	RankInput() *float64
	StreamMode() *string
	SetStreamMode(val *string)
	StreamModeInput() *string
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
	PutBuiltin(value *DataDatabricksPolicyInfosPoliciesServiceBuiltin)
	PutConversationWindow(value *DataDatabricksPolicyInfosPoliciesServiceConversationWindow)
	PutCustom(value *DataDatabricksPolicyInfosPoliciesServiceCustom)
	PutExternal(value *DataDatabricksPolicyInfosPoliciesServiceExternal)
	ResetBuiltin()
	ResetConversationWindow()
	ResetCustom()
	ResetExternal()
	ResetPhases()
	ResetRank()
	ResetStreamMode()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for DataDatabricksPolicyInfosPoliciesServiceOutputReference
type jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference) Builtin() DataDatabricksPolicyInfosPoliciesServiceBuiltinOutputReference {
	var returns DataDatabricksPolicyInfosPoliciesServiceBuiltinOutputReference
	_jsii_.Get(
		j,
		"builtin",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference) BuiltinInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"builtinInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference) ConversationWindow() DataDatabricksPolicyInfosPoliciesServiceConversationWindowOutputReference {
	var returns DataDatabricksPolicyInfosPoliciesServiceConversationWindowOutputReference
	_jsii_.Get(
		j,
		"conversationWindow",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference) ConversationWindowInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"conversationWindowInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference) Custom() DataDatabricksPolicyInfosPoliciesServiceCustomOutputReference {
	var returns DataDatabricksPolicyInfosPoliciesServiceCustomOutputReference
	_jsii_.Get(
		j,
		"custom",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference) CustomInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"customInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference) External() DataDatabricksPolicyInfosPoliciesServiceExternalOutputReference {
	var returns DataDatabricksPolicyInfosPoliciesServiceExternalOutputReference
	_jsii_.Get(
		j,
		"external",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference) ExternalInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"externalInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference) InternalValue() *DataDatabricksPolicyInfosPoliciesService {
	var returns *DataDatabricksPolicyInfosPoliciesService
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference) Mode() *string {
	var returns *string
	_jsii_.Get(
		j,
		"mode",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference) ModeInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"modeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference) Phases() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"phases",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference) PhasesInput() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"phasesInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference) Rank() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"rank",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference) RankInput() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"rankInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference) StreamMode() *string {
	var returns *string
	_jsii_.Get(
		j,
		"streamMode",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference) StreamModeInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"streamModeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewDataDatabricksPolicyInfosPoliciesServiceOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) DataDatabricksPolicyInfosPoliciesServiceOutputReference {
	_init_.Initialize()

	if err := validateNewDataDatabricksPolicyInfosPoliciesServiceOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-databricks.dataDatabricksPolicyInfos.DataDatabricksPolicyInfosPoliciesServiceOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewDataDatabricksPolicyInfosPoliciesServiceOutputReference_Override(d DataDatabricksPolicyInfosPoliciesServiceOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-databricks.dataDatabricksPolicyInfos.DataDatabricksPolicyInfosPoliciesServiceOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		d,
	)
}

func (j *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference)SetInternalValue(val *DataDatabricksPolicyInfosPoliciesService) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference)SetMode(val *string) {
	if err := j.validateSetModeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"mode",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference)SetPhases(val *[]*string) {
	if err := j.validateSetPhasesParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"phases",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference)SetRank(val *float64) {
	if err := j.validateSetRankParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"rank",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference)SetStreamMode(val *string) {
	if err := j.validateSetStreamModeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"streamMode",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (d *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		d,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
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

func (d *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (d *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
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

func (d *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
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

func (d *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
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

func (d *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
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

func (d *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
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

func (d *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference) GetStringAttribute(terraformAttribute *string) *string {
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

func (d *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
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

func (d *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		d,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (d *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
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

func (d *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference) PutBuiltin(value *DataDatabricksPolicyInfosPoliciesServiceBuiltin) {
	if err := d.validatePutBuiltinParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putBuiltin",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference) PutConversationWindow(value *DataDatabricksPolicyInfosPoliciesServiceConversationWindow) {
	if err := d.validatePutConversationWindowParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putConversationWindow",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference) PutCustom(value *DataDatabricksPolicyInfosPoliciesServiceCustom) {
	if err := d.validatePutCustomParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putCustom",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference) PutExternal(value *DataDatabricksPolicyInfosPoliciesServiceExternal) {
	if err := d.validatePutExternalParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		d,
		"putExternal",
		[]interface{}{value},
	)
}

func (d *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference) ResetBuiltin() {
	_jsii_.InvokeVoid(
		d,
		"resetBuiltin",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference) ResetConversationWindow() {
	_jsii_.InvokeVoid(
		d,
		"resetConversationWindow",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference) ResetCustom() {
	_jsii_.InvokeVoid(
		d,
		"resetCustom",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference) ResetExternal() {
	_jsii_.InvokeVoid(
		d,
		"resetExternal",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference) ResetPhases() {
	_jsii_.InvokeVoid(
		d,
		"resetPhases",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference) ResetRank() {
	_jsii_.InvokeVoid(
		d,
		"resetRank",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference) ResetStreamMode() {
	_jsii_.InvokeVoid(
		d,
		"resetStreamMode",
		nil, // no parameters
	)
}

func (d *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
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

func (d *jsiiProxy_DataDatabricksPolicyInfosPoliciesServiceOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		d,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

