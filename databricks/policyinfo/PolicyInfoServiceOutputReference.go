// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package policyinfo

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-databricks-go/databricks/v19/jsii"

	"github.com/cdktn-io/cdktn-provider-databricks-go/databricks/v19/policyinfo/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type PolicyInfoServiceOutputReference interface {
	cdktn.ComplexObject
	Builtin() PolicyInfoServiceBuiltinOutputReference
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
	ConversationWindow() PolicyInfoServiceConversationWindowOutputReference
	ConversationWindowInput() interface{}
	// The creation stack of this resolvable which will be appended to errors thrown during resolution.
	//
	// If this returns an empty array the stack will not be attached.
	// Experimental.
	CreationStack() *[]*string
	Custom() PolicyInfoServiceCustomOutputReference
	CustomInput() interface{}
	External() PolicyInfoServiceExternalOutputReference
	ExternalInput() interface{}
	// Experimental.
	Fqn() *string
	InternalValue() interface{}
	SetInternalValue(val interface{})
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
	PutBuiltin(value *PolicyInfoServiceBuiltin)
	PutConversationWindow(value *PolicyInfoServiceConversationWindow)
	PutCustom(value *PolicyInfoServiceCustom)
	PutExternal(value *PolicyInfoServiceExternal)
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

// The jsii proxy struct for PolicyInfoServiceOutputReference
type jsiiProxy_PolicyInfoServiceOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_PolicyInfoServiceOutputReference) Builtin() PolicyInfoServiceBuiltinOutputReference {
	var returns PolicyInfoServiceBuiltinOutputReference
	_jsii_.Get(
		j,
		"builtin",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PolicyInfoServiceOutputReference) BuiltinInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"builtinInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PolicyInfoServiceOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PolicyInfoServiceOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PolicyInfoServiceOutputReference) ConversationWindow() PolicyInfoServiceConversationWindowOutputReference {
	var returns PolicyInfoServiceConversationWindowOutputReference
	_jsii_.Get(
		j,
		"conversationWindow",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PolicyInfoServiceOutputReference) ConversationWindowInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"conversationWindowInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PolicyInfoServiceOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PolicyInfoServiceOutputReference) Custom() PolicyInfoServiceCustomOutputReference {
	var returns PolicyInfoServiceCustomOutputReference
	_jsii_.Get(
		j,
		"custom",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PolicyInfoServiceOutputReference) CustomInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"customInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PolicyInfoServiceOutputReference) External() PolicyInfoServiceExternalOutputReference {
	var returns PolicyInfoServiceExternalOutputReference
	_jsii_.Get(
		j,
		"external",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PolicyInfoServiceOutputReference) ExternalInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"externalInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PolicyInfoServiceOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PolicyInfoServiceOutputReference) InternalValue() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PolicyInfoServiceOutputReference) Mode() *string {
	var returns *string
	_jsii_.Get(
		j,
		"mode",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PolicyInfoServiceOutputReference) ModeInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"modeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PolicyInfoServiceOutputReference) Phases() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"phases",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PolicyInfoServiceOutputReference) PhasesInput() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"phasesInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PolicyInfoServiceOutputReference) Rank() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"rank",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PolicyInfoServiceOutputReference) RankInput() *float64 {
	var returns *float64
	_jsii_.Get(
		j,
		"rankInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PolicyInfoServiceOutputReference) StreamMode() *string {
	var returns *string
	_jsii_.Get(
		j,
		"streamMode",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PolicyInfoServiceOutputReference) StreamModeInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"streamModeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PolicyInfoServiceOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_PolicyInfoServiceOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewPolicyInfoServiceOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) PolicyInfoServiceOutputReference {
	_init_.Initialize()

	if err := validateNewPolicyInfoServiceOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_PolicyInfoServiceOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-databricks.policyInfo.PolicyInfoServiceOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewPolicyInfoServiceOutputReference_Override(p PolicyInfoServiceOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-databricks.policyInfo.PolicyInfoServiceOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		p,
	)
}

func (j *jsiiProxy_PolicyInfoServiceOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_PolicyInfoServiceOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_PolicyInfoServiceOutputReference)SetInternalValue(val interface{}) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_PolicyInfoServiceOutputReference)SetMode(val *string) {
	if err := j.validateSetModeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"mode",
		val,
	)
}

func (j *jsiiProxy_PolicyInfoServiceOutputReference)SetPhases(val *[]*string) {
	if err := j.validateSetPhasesParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"phases",
		val,
	)
}

func (j *jsiiProxy_PolicyInfoServiceOutputReference)SetRank(val *float64) {
	if err := j.validateSetRankParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"rank",
		val,
	)
}

func (j *jsiiProxy_PolicyInfoServiceOutputReference)SetStreamMode(val *string) {
	if err := j.validateSetStreamModeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"streamMode",
		val,
	)
}

func (j *jsiiProxy_PolicyInfoServiceOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_PolicyInfoServiceOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (p *jsiiProxy_PolicyInfoServiceOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		p,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (p *jsiiProxy_PolicyInfoServiceOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
	if err := p.validateGetAnyMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		p,
		"getAnyMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (p *jsiiProxy_PolicyInfoServiceOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := p.validateGetBooleanAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		p,
		"getBooleanAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (p *jsiiProxy_PolicyInfoServiceOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
	if err := p.validateGetBooleanMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*bool

	_jsii_.Invoke(
		p,
		"getBooleanMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (p *jsiiProxy_PolicyInfoServiceOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
	if err := p.validateGetListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*string

	_jsii_.Invoke(
		p,
		"getListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (p *jsiiProxy_PolicyInfoServiceOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
	if err := p.validateGetNumberAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *float64

	_jsii_.Invoke(
		p,
		"getNumberAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (p *jsiiProxy_PolicyInfoServiceOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
	if err := p.validateGetNumberListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*float64

	_jsii_.Invoke(
		p,
		"getNumberListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (p *jsiiProxy_PolicyInfoServiceOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
	if err := p.validateGetNumberMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*float64

	_jsii_.Invoke(
		p,
		"getNumberMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (p *jsiiProxy_PolicyInfoServiceOutputReference) GetStringAttribute(terraformAttribute *string) *string {
	if err := p.validateGetStringAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		p,
		"getStringAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (p *jsiiProxy_PolicyInfoServiceOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
	if err := p.validateGetStringMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*string

	_jsii_.Invoke(
		p,
		"getStringMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (p *jsiiProxy_PolicyInfoServiceOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		p,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (p *jsiiProxy_PolicyInfoServiceOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := p.validateInterpolationForAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		p,
		"interpolationForAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (p *jsiiProxy_PolicyInfoServiceOutputReference) PutBuiltin(value *PolicyInfoServiceBuiltin) {
	if err := p.validatePutBuiltinParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		p,
		"putBuiltin",
		[]interface{}{value},
	)
}

func (p *jsiiProxy_PolicyInfoServiceOutputReference) PutConversationWindow(value *PolicyInfoServiceConversationWindow) {
	if err := p.validatePutConversationWindowParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		p,
		"putConversationWindow",
		[]interface{}{value},
	)
}

func (p *jsiiProxy_PolicyInfoServiceOutputReference) PutCustom(value *PolicyInfoServiceCustom) {
	if err := p.validatePutCustomParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		p,
		"putCustom",
		[]interface{}{value},
	)
}

func (p *jsiiProxy_PolicyInfoServiceOutputReference) PutExternal(value *PolicyInfoServiceExternal) {
	if err := p.validatePutExternalParameters(value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		p,
		"putExternal",
		[]interface{}{value},
	)
}

func (p *jsiiProxy_PolicyInfoServiceOutputReference) ResetBuiltin() {
	_jsii_.InvokeVoid(
		p,
		"resetBuiltin",
		nil, // no parameters
	)
}

func (p *jsiiProxy_PolicyInfoServiceOutputReference) ResetConversationWindow() {
	_jsii_.InvokeVoid(
		p,
		"resetConversationWindow",
		nil, // no parameters
	)
}

func (p *jsiiProxy_PolicyInfoServiceOutputReference) ResetCustom() {
	_jsii_.InvokeVoid(
		p,
		"resetCustom",
		nil, // no parameters
	)
}

func (p *jsiiProxy_PolicyInfoServiceOutputReference) ResetExternal() {
	_jsii_.InvokeVoid(
		p,
		"resetExternal",
		nil, // no parameters
	)
}

func (p *jsiiProxy_PolicyInfoServiceOutputReference) ResetPhases() {
	_jsii_.InvokeVoid(
		p,
		"resetPhases",
		nil, // no parameters
	)
}

func (p *jsiiProxy_PolicyInfoServiceOutputReference) ResetRank() {
	_jsii_.InvokeVoid(
		p,
		"resetRank",
		nil, // no parameters
	)
}

func (p *jsiiProxy_PolicyInfoServiceOutputReference) ResetStreamMode() {
	_jsii_.InvokeVoid(
		p,
		"resetStreamMode",
		nil, // no parameters
	)
}

func (p *jsiiProxy_PolicyInfoServiceOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
	if err := p.validateResolveParameters(context); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		p,
		"resolve",
		[]interface{}{context},
		&returns,
	)

	return returns
}

func (p *jsiiProxy_PolicyInfoServiceOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		p,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

