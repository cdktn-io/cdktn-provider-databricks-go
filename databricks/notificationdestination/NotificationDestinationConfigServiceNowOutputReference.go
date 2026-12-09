// Copyright IBM Corp. 2021, 2026
// SPDX-License-Identifier: MPL-2.0

package notificationdestination

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
	_init_ "github.com/cdktn-io/cdktn-provider-databricks-go/databricks/v19/jsii"

	"github.com/cdktn-io/cdktn-provider-databricks-go/databricks/v19/notificationdestination/internal"
	"github.com/open-constructs/cdk-terrain-go/cdktn"
)

type NotificationDestinationConfigServiceNowOutputReference interface {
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
	// Experimental.
	Fqn() *string
	InternalValue() *NotificationDestinationConfigServiceNow
	SetInternalValue(val *NotificationDestinationConfigServiceNow)
	OauthClientId() *string
	SetOauthClientId(val *string)
	OauthClientIdInput() *string
	OauthClientIdSet() interface{}
	SetOauthClientIdSet(val interface{})
	OauthClientIdSetInput() interface{}
	OauthClientSecret() *string
	SetOauthClientSecret(val *string)
	OauthClientSecretInput() *string
	OauthClientSecretSet() interface{}
	SetOauthClientSecretSet(val interface{})
	OauthClientSecretSetInput() interface{}
	OauthTokenUrl() *string
	SetOauthTokenUrl(val *string)
	OauthTokenUrlInput() *string
	OauthTokenUrlSet() interface{}
	SetOauthTokenUrlSet(val interface{})
	OauthTokenUrlSetInput() interface{}
	TableScope() *string
	SetTableScope(val *string)
	TableScopeInput() *string
	// Experimental.
	TerraformAttribute() *string
	// Experimental.
	SetTerraformAttribute(val *string)
	// Experimental.
	TerraformResource() cdktn.IInterpolatingParent
	// Experimental.
	SetTerraformResource(val cdktn.IInterpolatingParent)
	Url() *string
	SetUrl(val *string)
	UrlInput() *string
	UrlSet() interface{}
	SetUrlSet(val interface{})
	UrlSetInput() interface{}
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
	ResetOauthClientId()
	ResetOauthClientIdSet()
	ResetOauthClientSecret()
	ResetOauthClientSecretSet()
	ResetOauthTokenUrl()
	ResetOauthTokenUrlSet()
	ResetTableScope()
	ResetUrl()
	ResetUrlSet()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(context cdktn.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for NotificationDestinationConfigServiceNowOutputReference
type jsiiProxy_NotificationDestinationConfigServiceNowOutputReference struct {
	internal.Type__cdktnComplexObject
}

func (j *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference) InternalValue() *NotificationDestinationConfigServiceNow {
	var returns *NotificationDestinationConfigServiceNow
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference) OauthClientId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"oauthClientId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference) OauthClientIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"oauthClientIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference) OauthClientIdSet() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"oauthClientIdSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference) OauthClientIdSetInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"oauthClientIdSetInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference) OauthClientSecret() *string {
	var returns *string
	_jsii_.Get(
		j,
		"oauthClientSecret",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference) OauthClientSecretInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"oauthClientSecretInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference) OauthClientSecretSet() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"oauthClientSecretSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference) OauthClientSecretSetInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"oauthClientSecretSetInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference) OauthTokenUrl() *string {
	var returns *string
	_jsii_.Get(
		j,
		"oauthTokenUrl",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference) OauthTokenUrlInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"oauthTokenUrlInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference) OauthTokenUrlSet() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"oauthTokenUrlSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference) OauthTokenUrlSetInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"oauthTokenUrlSetInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference) TableScope() *string {
	var returns *string
	_jsii_.Get(
		j,
		"tableScope",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference) TableScopeInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"tableScopeInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference) TerraformResource() cdktn.IInterpolatingParent {
	var returns cdktn.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference) Url() *string {
	var returns *string
	_jsii_.Get(
		j,
		"url",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference) UrlInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"urlInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference) UrlSet() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"urlSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference) UrlSetInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"urlSetInput",
		&returns,
	)
	return returns
}


func NewNotificationDestinationConfigServiceNowOutputReference(terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) NotificationDestinationConfigServiceNowOutputReference {
	_init_.Initialize()

	if err := validateNewNotificationDestinationConfigServiceNowOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_NotificationDestinationConfigServiceNowOutputReference{}

	_jsii_.Create(
		"@cdktn/provider-databricks.notificationDestination.NotificationDestinationConfigServiceNowOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewNotificationDestinationConfigServiceNowOutputReference_Override(n NotificationDestinationConfigServiceNowOutputReference, terraformResource cdktn.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"@cdktn/provider-databricks.notificationDestination.NotificationDestinationConfigServiceNowOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		n,
	)
}

func (j *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference)SetInternalValue(val *NotificationDestinationConfigServiceNow) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference)SetOauthClientId(val *string) {
	if err := j.validateSetOauthClientIdParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"oauthClientId",
		val,
	)
}

func (j *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference)SetOauthClientIdSet(val interface{}) {
	if err := j.validateSetOauthClientIdSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"oauthClientIdSet",
		val,
	)
}

func (j *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference)SetOauthClientSecret(val *string) {
	if err := j.validateSetOauthClientSecretParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"oauthClientSecret",
		val,
	)
}

func (j *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference)SetOauthClientSecretSet(val interface{}) {
	if err := j.validateSetOauthClientSecretSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"oauthClientSecretSet",
		val,
	)
}

func (j *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference)SetOauthTokenUrl(val *string) {
	if err := j.validateSetOauthTokenUrlParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"oauthTokenUrl",
		val,
	)
}

func (j *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference)SetOauthTokenUrlSet(val interface{}) {
	if err := j.validateSetOauthTokenUrlSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"oauthTokenUrlSet",
		val,
	)
}

func (j *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference)SetTableScope(val *string) {
	if err := j.validateSetTableScopeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"tableScope",
		val,
	)
}

func (j *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference)SetTerraformResource(val cdktn.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (j *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference)SetUrl(val *string) {
	if err := j.validateSetUrlParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"url",
		val,
	)
}

func (j *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference)SetUrlSet(val interface{}) {
	if err := j.validateSetUrlSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"urlSet",
		val,
	)
}

func (n *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		n,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (n *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
	if err := n.validateGetAnyMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		n,
		"getAnyMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (n *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := n.validateGetBooleanAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		n,
		"getBooleanAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (n *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
	if err := n.validateGetBooleanMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*bool

	_jsii_.Invoke(
		n,
		"getBooleanMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (n *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
	if err := n.validateGetListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*string

	_jsii_.Invoke(
		n,
		"getListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (n *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
	if err := n.validateGetNumberAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *float64

	_jsii_.Invoke(
		n,
		"getNumberAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (n *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
	if err := n.validateGetNumberListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*float64

	_jsii_.Invoke(
		n,
		"getNumberListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (n *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
	if err := n.validateGetNumberMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*float64

	_jsii_.Invoke(
		n,
		"getNumberMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (n *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference) GetStringAttribute(terraformAttribute *string) *string {
	if err := n.validateGetStringAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		n,
		"getStringAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (n *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
	if err := n.validateGetStringMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*string

	_jsii_.Invoke(
		n,
		"getStringMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (n *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference) InterpolationAsList() cdktn.IResolvable {
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		n,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (n *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference) InterpolationForAttribute(terraformAttribute *string) cdktn.IResolvable {
	if err := n.validateInterpolationForAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktn.IResolvable

	_jsii_.Invoke(
		n,
		"interpolationForAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (n *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference) ResetOauthClientId() {
	_jsii_.InvokeVoid(
		n,
		"resetOauthClientId",
		nil, // no parameters
	)
}

func (n *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference) ResetOauthClientIdSet() {
	_jsii_.InvokeVoid(
		n,
		"resetOauthClientIdSet",
		nil, // no parameters
	)
}

func (n *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference) ResetOauthClientSecret() {
	_jsii_.InvokeVoid(
		n,
		"resetOauthClientSecret",
		nil, // no parameters
	)
}

func (n *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference) ResetOauthClientSecretSet() {
	_jsii_.InvokeVoid(
		n,
		"resetOauthClientSecretSet",
		nil, // no parameters
	)
}

func (n *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference) ResetOauthTokenUrl() {
	_jsii_.InvokeVoid(
		n,
		"resetOauthTokenUrl",
		nil, // no parameters
	)
}

func (n *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference) ResetOauthTokenUrlSet() {
	_jsii_.InvokeVoid(
		n,
		"resetOauthTokenUrlSet",
		nil, // no parameters
	)
}

func (n *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference) ResetTableScope() {
	_jsii_.InvokeVoid(
		n,
		"resetTableScope",
		nil, // no parameters
	)
}

func (n *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference) ResetUrl() {
	_jsii_.InvokeVoid(
		n,
		"resetUrl",
		nil, // no parameters
	)
}

func (n *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference) ResetUrlSet() {
	_jsii_.InvokeVoid(
		n,
		"resetUrlSet",
		nil, // no parameters
	)
}

func (n *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference) Resolve(context cdktn.IResolveContext) interface{} {
	if err := n.validateResolveParameters(context); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		n,
		"resolve",
		[]interface{}{context},
		&returns,
	)

	return returns
}

func (n *jsiiProxy_NotificationDestinationConfigServiceNowOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		n,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

