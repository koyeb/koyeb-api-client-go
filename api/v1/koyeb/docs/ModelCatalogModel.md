# ModelCatalogModel

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] 
**Slug** | Pointer to **string** |  | [optional] 
**DisplayName** | Pointer to **string** |  | [optional] 
**Capabilities** | Pointer to **[]string** |  | [optional] 
**Flavors** | Pointer to [**[]ModelCatalogFlavor**](ModelCatalogFlavor.md) |  | [optional] 

## Methods

### NewModelCatalogModel

`func NewModelCatalogModel() *ModelCatalogModel`

NewModelCatalogModel instantiates a new ModelCatalogModel object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewModelCatalogModelWithDefaults

`func NewModelCatalogModelWithDefaults() *ModelCatalogModel`

NewModelCatalogModelWithDefaults instantiates a new ModelCatalogModel object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *ModelCatalogModel) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *ModelCatalogModel) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *ModelCatalogModel) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *ModelCatalogModel) HasId() bool`

HasId returns a boolean if a field has been set.

### GetSlug

`func (o *ModelCatalogModel) GetSlug() string`

GetSlug returns the Slug field if non-nil, zero value otherwise.

### GetSlugOk

`func (o *ModelCatalogModel) GetSlugOk() (*string, bool)`

GetSlugOk returns a tuple with the Slug field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSlug

`func (o *ModelCatalogModel) SetSlug(v string)`

SetSlug sets Slug field to given value.

### HasSlug

`func (o *ModelCatalogModel) HasSlug() bool`

HasSlug returns a boolean if a field has been set.

### GetDisplayName

`func (o *ModelCatalogModel) GetDisplayName() string`

GetDisplayName returns the DisplayName field if non-nil, zero value otherwise.

### GetDisplayNameOk

`func (o *ModelCatalogModel) GetDisplayNameOk() (*string, bool)`

GetDisplayNameOk returns a tuple with the DisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplayName

`func (o *ModelCatalogModel) SetDisplayName(v string)`

SetDisplayName sets DisplayName field to given value.

### HasDisplayName

`func (o *ModelCatalogModel) HasDisplayName() bool`

HasDisplayName returns a boolean if a field has been set.

### GetCapabilities

`func (o *ModelCatalogModel) GetCapabilities() []string`

GetCapabilities returns the Capabilities field if non-nil, zero value otherwise.

### GetCapabilitiesOk

`func (o *ModelCatalogModel) GetCapabilitiesOk() (*[]string, bool)`

GetCapabilitiesOk returns a tuple with the Capabilities field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCapabilities

`func (o *ModelCatalogModel) SetCapabilities(v []string)`

SetCapabilities sets Capabilities field to given value.

### HasCapabilities

`func (o *ModelCatalogModel) HasCapabilities() bool`

HasCapabilities returns a boolean if a field has been set.

### GetFlavors

`func (o *ModelCatalogModel) GetFlavors() []ModelCatalogFlavor`

GetFlavors returns the Flavors field if non-nil, zero value otherwise.

### GetFlavorsOk

`func (o *ModelCatalogModel) GetFlavorsOk() (*[]ModelCatalogFlavor, bool)`

GetFlavorsOk returns a tuple with the Flavors field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFlavors

`func (o *ModelCatalogModel) SetFlavors(v []ModelCatalogFlavor)`

SetFlavors sets Flavors field to given value.

### HasFlavors

`func (o *ModelCatalogModel) HasFlavors() bool`

HasFlavors returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


