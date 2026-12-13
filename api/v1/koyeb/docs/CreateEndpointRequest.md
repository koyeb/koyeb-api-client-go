# CreateEndpointRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Model** | Pointer to **string** |  | [optional] 
**Flavor** | Pointer to **string** |  | [optional] 
**Replicas** | Pointer to **int64** |  | [optional] 
**Env** | Pointer to [**[]EndpointEnv**](EndpointEnv.md) |  | [optional] 

## Methods

### NewCreateEndpointRequest

`func NewCreateEndpointRequest() *CreateEndpointRequest`

NewCreateEndpointRequest instantiates a new CreateEndpointRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewCreateEndpointRequestWithDefaults

`func NewCreateEndpointRequestWithDefaults() *CreateEndpointRequest`

NewCreateEndpointRequestWithDefaults instantiates a new CreateEndpointRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetModel

`func (o *CreateEndpointRequest) GetModel() string`

GetModel returns the Model field if non-nil, zero value otherwise.

### GetModelOk

`func (o *CreateEndpointRequest) GetModelOk() (*string, bool)`

GetModelOk returns a tuple with the Model field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModel

`func (o *CreateEndpointRequest) SetModel(v string)`

SetModel sets Model field to given value.

### HasModel

`func (o *CreateEndpointRequest) HasModel() bool`

HasModel returns a boolean if a field has been set.

### GetFlavor

`func (o *CreateEndpointRequest) GetFlavor() string`

GetFlavor returns the Flavor field if non-nil, zero value otherwise.

### GetFlavorOk

`func (o *CreateEndpointRequest) GetFlavorOk() (*string, bool)`

GetFlavorOk returns a tuple with the Flavor field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFlavor

`func (o *CreateEndpointRequest) SetFlavor(v string)`

SetFlavor sets Flavor field to given value.

### HasFlavor

`func (o *CreateEndpointRequest) HasFlavor() bool`

HasFlavor returns a boolean if a field has been set.

### GetReplicas

`func (o *CreateEndpointRequest) GetReplicas() int64`

GetReplicas returns the Replicas field if non-nil, zero value otherwise.

### GetReplicasOk

`func (o *CreateEndpointRequest) GetReplicasOk() (*int64, bool)`

GetReplicasOk returns a tuple with the Replicas field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReplicas

`func (o *CreateEndpointRequest) SetReplicas(v int64)`

SetReplicas sets Replicas field to given value.

### HasReplicas

`func (o *CreateEndpointRequest) HasReplicas() bool`

HasReplicas returns a boolean if a field has been set.

### GetEnv

`func (o *CreateEndpointRequest) GetEnv() []EndpointEnv`

GetEnv returns the Env field if non-nil, zero value otherwise.

### GetEnvOk

`func (o *CreateEndpointRequest) GetEnvOk() (*[]EndpointEnv, bool)`

GetEnvOk returns a tuple with the Env field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnv

`func (o *CreateEndpointRequest) SetEnv(v []EndpointEnv)`

SetEnv sets Env field to given value.

### HasEnv

`func (o *CreateEndpointRequest) HasEnv() bool`

HasEnv returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


