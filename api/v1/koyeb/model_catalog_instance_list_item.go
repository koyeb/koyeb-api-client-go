/*
Koyeb Rest API

Welcome to the Koyeb API documentation.  The Koyeb API allows you to interact with the Koyeb platform in a simple, programmatic way using conventional HTTP requests. The API has predictable resource-oriented URLs, allowing you to request, retrieve and execute actions on resources efficiently.  The API returns JSON-encoded responses and uses standard HTTP response codes, and verbs.  All of the functionality available in the Koyeb Control Panel is also available via the API, allowing you to automate repetitive and complex actions as required.  All production API requests are made to:  - https://app.koyeb.com/<version>  All data is sent and received as JSON.  ## Constructing Requests  Requests are made of three components:  - Base URL: `https://app.koyeb.com` - API Version: `v1` - Resource path: `apps`  To construct a proper request, you need to format the URL as follows:  `https://app.koyeb.com/{version}/{resource}`  Example: `https://app.koyeb.com/v1/apps`  The following code is an example request to retrieve the list of Apps.  ``` $ curl -H 'Authorization: Bearer 1111-1111-1111-1111-1111' https://app.koyeb.com/v1/apps {   \"apps\": [     {       \"id\": \"e267e09d-a2ef-4672-95c7-bf88d787a274\",       \"name\": \"demo\",       \"organization_id\": \"c402bcad-d06d-4fd6-8af2-08b790c0e249\",       \"updated_at\": \"2021-04-26T08:28:59.221274Z\",       \"created_at\": \"2021-04-26T08:28:59.221274Z\",       \"domains\": [         {           \"name\": \"demo-koyeb.koyeb.app\",           \"deployment_group\": \"prod\"         }       ]     },     {       \"id\": \"e38caea5-5acb-4fec-aa65-81749546b470\",       \"name\": \"www\",       \"organization_id\": \"c402bcad-d06d-4fd6-8af2-08b790c0e249\",       \"updated_at\": \"2021-05-04T08:56:40.557792Z\",       \"created_at\": \"2021-05-04T08:56:40.557792Z\",       \"domains\": [         {           \"name\": \"www-koyeb.koyeb.app\",           \"deployment_group\": \"prod\"         }       ]     }   ],   \"limit\": 20,   \"offset\": 0,   \"count\": 2 } ```  # Authentication  The Koyeb API uses API keys to authenticate requests. You can view and manage your API keys in the Koyeb Control Panel.  Your API keys carry many privileges. Take care to keep them secure! Do not share your secret API keys in publicly accessible areas such as GitHub, Slack, client-side code, and so forth.  To make an authenticated request, include a bearer-type Authorization header containing your API key, prefixed with `Bearer `:  ``` Authorization: Bearer <your-api-key> ```  All API requests must be made over HTTPS. Calls made over plain HTTP will fail. API requests without authentication will also fail.  # Errors  We use conventional HTTP response codes to indicate the success or failure of an API request.  In general, codes in the 2xx range indicate success, codes in the 4xx range indicate an error that resulted from the provided information (e.g., a required parameter is missing, resource not found), and codes in the 5xx range indicate an error with our servers.  ## HTTP Status Code Summary  - `200 OK` - Everything worked as expected. - `400 Bad Request` - Often missing a required parameter. - `401 Unauthorized` - No valid API key provided. - `402 Request Failed` - Parameters were valid, but the request failed. - `403 Forbidden` - Insufficient privileges to access the requested resource. - `404 Not Found` - The requested item doesn't exist. - `50x` Server errors - Something went wrong on the API domain's end.  Input and output data must be valid JSON with the appropriate Content-Type header set.  ## Attributes  - code:    - `invalid_argument`: Occur when your request has invalid parameters.   - `unknown_resource`: Occur when the resource doesn't exist.   - `authentication_error`: Arise when there is a problem with authentication.   - `rate_limit_error`: Too many requests hit the API too quickly.   - `authorization_required`: You don't have sufficient right to access the resource.   - `api_error`: API errors use in case of a problem with api domain's servers (extremely uncommon).  - message:    - A human-readable error giving more details about the error  - status:    - The HTTP code returned by the server.  - fields (Optional):    - An array of parameters with a human-readable message giving more details about the error.  ## Errors responses example  Response 400 (application/json)  ``` {   \"status\": 400,   \"code\": \"invalid_argument\",   \"message\": \"Invalid argument\",   \"fields\": [     {       \"field\": \"definition.docker.image\",       \"description\": \"cannot be blank\"     }   ] } ```  Response 401 (application/json)  ``` {   \"status\": 401,   \"code\": \"authentication_error\",   \"message\": \"Request unauthenticated with bearer\" } ```  Response 403 (application/json)  ``` {   \"status\": 403,   \"code\": \"authentication_required\",   \"message\": \"You don't have the requested permission to access to resource.\" } ```   Response 404 (application/json)  ``` {   \"status\": 404,   \"code\": \"unknown_resource\",   \"message\": \"App not found\" } ```  # Pagination  All top-level API resources receive a paginated response. For instance, list Apps, list Services, and others share a standard structure, taking two parameters: limit and offset.  **Paginated request**  Requests against paginated endpoints accept two query string arguments:  * *limit*, a positive integer lower or equal to 100 to select the number of items to display. * *offset*, an integer to indicate the position to start at.  Paginated endpoints usually also accept filters to search and sort results. These filters are documented along with each endpoint documentation. 

API version: 1.0.0
*/

// Code generated by OpenAPI Generator (https://openapi-generator.tech); DO NOT EDIT.

package koyeb

import (
	"encoding/json"
)

// CatalogInstanceListItem struct for CatalogInstanceListItem
type CatalogInstanceListItem struct {
	Id *string `json:"id,omitempty"`
	Description *string `json:"description,omitempty"`
	// The number of cpus. Deprecated. Use vcpu_shares instead.
	Vcpu *int64 `json:"vcpu,omitempty"`
	Memory *string `json:"memory,omitempty"`
	Disk *string `json:"disk,omitempty"`
	PricePerSecond *string `json:"price_per_second,omitempty"`
	PriceHourly *string `json:"price_hourly,omitempty"`
	PriceMonthly *string `json:"price_monthly,omitempty"`
	Regions []string `json:"regions,omitempty"`
	Status *string `json:"status,omitempty"`
	RequirePlan []string `json:"require_plan,omitempty"`
	// The number of vcpu shares reserved for the instance.
	VcpuShares *float32 `json:"vcpu_shares,omitempty"`
	DisplayName *string `json:"display_name,omitempty"`
	Aliases []string `json:"aliases,omitempty"`
	Type *string `json:"type,omitempty"`
	Gpu *CatalogGPUDetails `json:"gpu,omitempty"`
	ServiceTypes []string `json:"service_types,omitempty"`
	VolumesEnabled *bool `json:"volumes_enabled,omitempty"`
	LightSleepEnabled *bool `json:"light_sleep_enabled,omitempty"`
	// The container runtimes allowed for this instance type, in preference order. Only populated when the runtime-choice feature is enabled, and only for instance types that narrow the region defaults.
	ContainerRuntimes []string `json:"container_runtimes,omitempty"`
}

// NewCatalogInstanceListItem instantiates a new CatalogInstanceListItem object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewCatalogInstanceListItem() *CatalogInstanceListItem {
	this := CatalogInstanceListItem{}
	return &this
}

// NewCatalogInstanceListItemWithDefaults instantiates a new CatalogInstanceListItem object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewCatalogInstanceListItemWithDefaults() *CatalogInstanceListItem {
	this := CatalogInstanceListItem{}
	return &this
}

// GetId returns the Id field value if set, zero value otherwise.
func (o *CatalogInstanceListItem) GetId() string {
	if o == nil || isNil(o.Id) {
		var ret string
		return ret
	}
	return *o.Id
}

// GetIdOk returns a tuple with the Id field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CatalogInstanceListItem) GetIdOk() (*string, bool) {
	if o == nil || isNil(o.Id) {
    return nil, false
	}
	return o.Id, true
}

// HasId returns a boolean if a field has been set.
func (o *CatalogInstanceListItem) HasId() bool {
	if o != nil && !isNil(o.Id) {
		return true
	}

	return false
}

// SetId gets a reference to the given string and assigns it to the Id field.
func (o *CatalogInstanceListItem) SetId(v string) {
	o.Id = &v
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *CatalogInstanceListItem) GetDescription() string {
	if o == nil || isNil(o.Description) {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CatalogInstanceListItem) GetDescriptionOk() (*string, bool) {
	if o == nil || isNil(o.Description) {
    return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *CatalogInstanceListItem) HasDescription() bool {
	if o != nil && !isNil(o.Description) {
		return true
	}

	return false
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *CatalogInstanceListItem) SetDescription(v string) {
	o.Description = &v
}

// GetVcpu returns the Vcpu field value if set, zero value otherwise.
func (o *CatalogInstanceListItem) GetVcpu() int64 {
	if o == nil || isNil(o.Vcpu) {
		var ret int64
		return ret
	}
	return *o.Vcpu
}

// GetVcpuOk returns a tuple with the Vcpu field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CatalogInstanceListItem) GetVcpuOk() (*int64, bool) {
	if o == nil || isNil(o.Vcpu) {
    return nil, false
	}
	return o.Vcpu, true
}

// HasVcpu returns a boolean if a field has been set.
func (o *CatalogInstanceListItem) HasVcpu() bool {
	if o != nil && !isNil(o.Vcpu) {
		return true
	}

	return false
}

// SetVcpu gets a reference to the given int64 and assigns it to the Vcpu field.
func (o *CatalogInstanceListItem) SetVcpu(v int64) {
	o.Vcpu = &v
}

// GetMemory returns the Memory field value if set, zero value otherwise.
func (o *CatalogInstanceListItem) GetMemory() string {
	if o == nil || isNil(o.Memory) {
		var ret string
		return ret
	}
	return *o.Memory
}

// GetMemoryOk returns a tuple with the Memory field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CatalogInstanceListItem) GetMemoryOk() (*string, bool) {
	if o == nil || isNil(o.Memory) {
    return nil, false
	}
	return o.Memory, true
}

// HasMemory returns a boolean if a field has been set.
func (o *CatalogInstanceListItem) HasMemory() bool {
	if o != nil && !isNil(o.Memory) {
		return true
	}

	return false
}

// SetMemory gets a reference to the given string and assigns it to the Memory field.
func (o *CatalogInstanceListItem) SetMemory(v string) {
	o.Memory = &v
}

// GetDisk returns the Disk field value if set, zero value otherwise.
func (o *CatalogInstanceListItem) GetDisk() string {
	if o == nil || isNil(o.Disk) {
		var ret string
		return ret
	}
	return *o.Disk
}

// GetDiskOk returns a tuple with the Disk field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CatalogInstanceListItem) GetDiskOk() (*string, bool) {
	if o == nil || isNil(o.Disk) {
    return nil, false
	}
	return o.Disk, true
}

// HasDisk returns a boolean if a field has been set.
func (o *CatalogInstanceListItem) HasDisk() bool {
	if o != nil && !isNil(o.Disk) {
		return true
	}

	return false
}

// SetDisk gets a reference to the given string and assigns it to the Disk field.
func (o *CatalogInstanceListItem) SetDisk(v string) {
	o.Disk = &v
}

// GetPricePerSecond returns the PricePerSecond field value if set, zero value otherwise.
func (o *CatalogInstanceListItem) GetPricePerSecond() string {
	if o == nil || isNil(o.PricePerSecond) {
		var ret string
		return ret
	}
	return *o.PricePerSecond
}

// GetPricePerSecondOk returns a tuple with the PricePerSecond field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CatalogInstanceListItem) GetPricePerSecondOk() (*string, bool) {
	if o == nil || isNil(o.PricePerSecond) {
    return nil, false
	}
	return o.PricePerSecond, true
}

// HasPricePerSecond returns a boolean if a field has been set.
func (o *CatalogInstanceListItem) HasPricePerSecond() bool {
	if o != nil && !isNil(o.PricePerSecond) {
		return true
	}

	return false
}

// SetPricePerSecond gets a reference to the given string and assigns it to the PricePerSecond field.
func (o *CatalogInstanceListItem) SetPricePerSecond(v string) {
	o.PricePerSecond = &v
}

// GetPriceHourly returns the PriceHourly field value if set, zero value otherwise.
func (o *CatalogInstanceListItem) GetPriceHourly() string {
	if o == nil || isNil(o.PriceHourly) {
		var ret string
		return ret
	}
	return *o.PriceHourly
}

// GetPriceHourlyOk returns a tuple with the PriceHourly field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CatalogInstanceListItem) GetPriceHourlyOk() (*string, bool) {
	if o == nil || isNil(o.PriceHourly) {
    return nil, false
	}
	return o.PriceHourly, true
}

// HasPriceHourly returns a boolean if a field has been set.
func (o *CatalogInstanceListItem) HasPriceHourly() bool {
	if o != nil && !isNil(o.PriceHourly) {
		return true
	}

	return false
}

// SetPriceHourly gets a reference to the given string and assigns it to the PriceHourly field.
func (o *CatalogInstanceListItem) SetPriceHourly(v string) {
	o.PriceHourly = &v
}

// GetPriceMonthly returns the PriceMonthly field value if set, zero value otherwise.
func (o *CatalogInstanceListItem) GetPriceMonthly() string {
	if o == nil || isNil(o.PriceMonthly) {
		var ret string
		return ret
	}
	return *o.PriceMonthly
}

// GetPriceMonthlyOk returns a tuple with the PriceMonthly field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CatalogInstanceListItem) GetPriceMonthlyOk() (*string, bool) {
	if o == nil || isNil(o.PriceMonthly) {
    return nil, false
	}
	return o.PriceMonthly, true
}

// HasPriceMonthly returns a boolean if a field has been set.
func (o *CatalogInstanceListItem) HasPriceMonthly() bool {
	if o != nil && !isNil(o.PriceMonthly) {
		return true
	}

	return false
}

// SetPriceMonthly gets a reference to the given string and assigns it to the PriceMonthly field.
func (o *CatalogInstanceListItem) SetPriceMonthly(v string) {
	o.PriceMonthly = &v
}

// GetRegions returns the Regions field value if set, zero value otherwise.
func (o *CatalogInstanceListItem) GetRegions() []string {
	if o == nil || isNil(o.Regions) {
		var ret []string
		return ret
	}
	return o.Regions
}

// GetRegionsOk returns a tuple with the Regions field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CatalogInstanceListItem) GetRegionsOk() ([]string, bool) {
	if o == nil || isNil(o.Regions) {
    return nil, false
	}
	return o.Regions, true
}

// HasRegions returns a boolean if a field has been set.
func (o *CatalogInstanceListItem) HasRegions() bool {
	if o != nil && !isNil(o.Regions) {
		return true
	}

	return false
}

// SetRegions gets a reference to the given []string and assigns it to the Regions field.
func (o *CatalogInstanceListItem) SetRegions(v []string) {
	o.Regions = v
}

// GetStatus returns the Status field value if set, zero value otherwise.
func (o *CatalogInstanceListItem) GetStatus() string {
	if o == nil || isNil(o.Status) {
		var ret string
		return ret
	}
	return *o.Status
}

// GetStatusOk returns a tuple with the Status field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CatalogInstanceListItem) GetStatusOk() (*string, bool) {
	if o == nil || isNil(o.Status) {
    return nil, false
	}
	return o.Status, true
}

// HasStatus returns a boolean if a field has been set.
func (o *CatalogInstanceListItem) HasStatus() bool {
	if o != nil && !isNil(o.Status) {
		return true
	}

	return false
}

// SetStatus gets a reference to the given string and assigns it to the Status field.
func (o *CatalogInstanceListItem) SetStatus(v string) {
	o.Status = &v
}

// GetRequirePlan returns the RequirePlan field value if set, zero value otherwise.
func (o *CatalogInstanceListItem) GetRequirePlan() []string {
	if o == nil || isNil(o.RequirePlan) {
		var ret []string
		return ret
	}
	return o.RequirePlan
}

// GetRequirePlanOk returns a tuple with the RequirePlan field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CatalogInstanceListItem) GetRequirePlanOk() ([]string, bool) {
	if o == nil || isNil(o.RequirePlan) {
    return nil, false
	}
	return o.RequirePlan, true
}

// HasRequirePlan returns a boolean if a field has been set.
func (o *CatalogInstanceListItem) HasRequirePlan() bool {
	if o != nil && !isNil(o.RequirePlan) {
		return true
	}

	return false
}

// SetRequirePlan gets a reference to the given []string and assigns it to the RequirePlan field.
func (o *CatalogInstanceListItem) SetRequirePlan(v []string) {
	o.RequirePlan = v
}

// GetVcpuShares returns the VcpuShares field value if set, zero value otherwise.
func (o *CatalogInstanceListItem) GetVcpuShares() float32 {
	if o == nil || isNil(o.VcpuShares) {
		var ret float32
		return ret
	}
	return *o.VcpuShares
}

// GetVcpuSharesOk returns a tuple with the VcpuShares field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CatalogInstanceListItem) GetVcpuSharesOk() (*float32, bool) {
	if o == nil || isNil(o.VcpuShares) {
    return nil, false
	}
	return o.VcpuShares, true
}

// HasVcpuShares returns a boolean if a field has been set.
func (o *CatalogInstanceListItem) HasVcpuShares() bool {
	if o != nil && !isNil(o.VcpuShares) {
		return true
	}

	return false
}

// SetVcpuShares gets a reference to the given float32 and assigns it to the VcpuShares field.
func (o *CatalogInstanceListItem) SetVcpuShares(v float32) {
	o.VcpuShares = &v
}

// GetDisplayName returns the DisplayName field value if set, zero value otherwise.
func (o *CatalogInstanceListItem) GetDisplayName() string {
	if o == nil || isNil(o.DisplayName) {
		var ret string
		return ret
	}
	return *o.DisplayName
}

// GetDisplayNameOk returns a tuple with the DisplayName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CatalogInstanceListItem) GetDisplayNameOk() (*string, bool) {
	if o == nil || isNil(o.DisplayName) {
    return nil, false
	}
	return o.DisplayName, true
}

// HasDisplayName returns a boolean if a field has been set.
func (o *CatalogInstanceListItem) HasDisplayName() bool {
	if o != nil && !isNil(o.DisplayName) {
		return true
	}

	return false
}

// SetDisplayName gets a reference to the given string and assigns it to the DisplayName field.
func (o *CatalogInstanceListItem) SetDisplayName(v string) {
	o.DisplayName = &v
}

// GetAliases returns the Aliases field value if set, zero value otherwise.
func (o *CatalogInstanceListItem) GetAliases() []string {
	if o == nil || isNil(o.Aliases) {
		var ret []string
		return ret
	}
	return o.Aliases
}

// GetAliasesOk returns a tuple with the Aliases field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CatalogInstanceListItem) GetAliasesOk() ([]string, bool) {
	if o == nil || isNil(o.Aliases) {
    return nil, false
	}
	return o.Aliases, true
}

// HasAliases returns a boolean if a field has been set.
func (o *CatalogInstanceListItem) HasAliases() bool {
	if o != nil && !isNil(o.Aliases) {
		return true
	}

	return false
}

// SetAliases gets a reference to the given []string and assigns it to the Aliases field.
func (o *CatalogInstanceListItem) SetAliases(v []string) {
	o.Aliases = v
}

// GetType returns the Type field value if set, zero value otherwise.
func (o *CatalogInstanceListItem) GetType() string {
	if o == nil || isNil(o.Type) {
		var ret string
		return ret
	}
	return *o.Type
}

// GetTypeOk returns a tuple with the Type field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CatalogInstanceListItem) GetTypeOk() (*string, bool) {
	if o == nil || isNil(o.Type) {
    return nil, false
	}
	return o.Type, true
}

// HasType returns a boolean if a field has been set.
func (o *CatalogInstanceListItem) HasType() bool {
	if o != nil && !isNil(o.Type) {
		return true
	}

	return false
}

// SetType gets a reference to the given string and assigns it to the Type field.
func (o *CatalogInstanceListItem) SetType(v string) {
	o.Type = &v
}

// GetGpu returns the Gpu field value if set, zero value otherwise.
func (o *CatalogInstanceListItem) GetGpu() CatalogGPUDetails {
	if o == nil || isNil(o.Gpu) {
		var ret CatalogGPUDetails
		return ret
	}
	return *o.Gpu
}

// GetGpuOk returns a tuple with the Gpu field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CatalogInstanceListItem) GetGpuOk() (*CatalogGPUDetails, bool) {
	if o == nil || isNil(o.Gpu) {
    return nil, false
	}
	return o.Gpu, true
}

// HasGpu returns a boolean if a field has been set.
func (o *CatalogInstanceListItem) HasGpu() bool {
	if o != nil && !isNil(o.Gpu) {
		return true
	}

	return false
}

// SetGpu gets a reference to the given CatalogGPUDetails and assigns it to the Gpu field.
func (o *CatalogInstanceListItem) SetGpu(v CatalogGPUDetails) {
	o.Gpu = &v
}

// GetServiceTypes returns the ServiceTypes field value if set, zero value otherwise.
func (o *CatalogInstanceListItem) GetServiceTypes() []string {
	if o == nil || isNil(o.ServiceTypes) {
		var ret []string
		return ret
	}
	return o.ServiceTypes
}

// GetServiceTypesOk returns a tuple with the ServiceTypes field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CatalogInstanceListItem) GetServiceTypesOk() ([]string, bool) {
	if o == nil || isNil(o.ServiceTypes) {
    return nil, false
	}
	return o.ServiceTypes, true
}

// HasServiceTypes returns a boolean if a field has been set.
func (o *CatalogInstanceListItem) HasServiceTypes() bool {
	if o != nil && !isNil(o.ServiceTypes) {
		return true
	}

	return false
}

// SetServiceTypes gets a reference to the given []string and assigns it to the ServiceTypes field.
func (o *CatalogInstanceListItem) SetServiceTypes(v []string) {
	o.ServiceTypes = v
}

// GetVolumesEnabled returns the VolumesEnabled field value if set, zero value otherwise.
func (o *CatalogInstanceListItem) GetVolumesEnabled() bool {
	if o == nil || isNil(o.VolumesEnabled) {
		var ret bool
		return ret
	}
	return *o.VolumesEnabled
}

// GetVolumesEnabledOk returns a tuple with the VolumesEnabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CatalogInstanceListItem) GetVolumesEnabledOk() (*bool, bool) {
	if o == nil || isNil(o.VolumesEnabled) {
    return nil, false
	}
	return o.VolumesEnabled, true
}

// HasVolumesEnabled returns a boolean if a field has been set.
func (o *CatalogInstanceListItem) HasVolumesEnabled() bool {
	if o != nil && !isNil(o.VolumesEnabled) {
		return true
	}

	return false
}

// SetVolumesEnabled gets a reference to the given bool and assigns it to the VolumesEnabled field.
func (o *CatalogInstanceListItem) SetVolumesEnabled(v bool) {
	o.VolumesEnabled = &v
}

// GetLightSleepEnabled returns the LightSleepEnabled field value if set, zero value otherwise.
func (o *CatalogInstanceListItem) GetLightSleepEnabled() bool {
	if o == nil || isNil(o.LightSleepEnabled) {
		var ret bool
		return ret
	}
	return *o.LightSleepEnabled
}

// GetLightSleepEnabledOk returns a tuple with the LightSleepEnabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CatalogInstanceListItem) GetLightSleepEnabledOk() (*bool, bool) {
	if o == nil || isNil(o.LightSleepEnabled) {
    return nil, false
	}
	return o.LightSleepEnabled, true
}

// HasLightSleepEnabled returns a boolean if a field has been set.
func (o *CatalogInstanceListItem) HasLightSleepEnabled() bool {
	if o != nil && !isNil(o.LightSleepEnabled) {
		return true
	}

	return false
}

// SetLightSleepEnabled gets a reference to the given bool and assigns it to the LightSleepEnabled field.
func (o *CatalogInstanceListItem) SetLightSleepEnabled(v bool) {
	o.LightSleepEnabled = &v
}

// GetContainerRuntimes returns the ContainerRuntimes field value if set, zero value otherwise.
func (o *CatalogInstanceListItem) GetContainerRuntimes() []string {
	if o == nil || isNil(o.ContainerRuntimes) {
		var ret []string
		return ret
	}
	return o.ContainerRuntimes
}

// GetContainerRuntimesOk returns a tuple with the ContainerRuntimes field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CatalogInstanceListItem) GetContainerRuntimesOk() ([]string, bool) {
	if o == nil || isNil(o.ContainerRuntimes) {
    return nil, false
	}
	return o.ContainerRuntimes, true
}

// HasContainerRuntimes returns a boolean if a field has been set.
func (o *CatalogInstanceListItem) HasContainerRuntimes() bool {
	if o != nil && !isNil(o.ContainerRuntimes) {
		return true
	}

	return false
}

// SetContainerRuntimes gets a reference to the given []string and assigns it to the ContainerRuntimes field.
func (o *CatalogInstanceListItem) SetContainerRuntimes(v []string) {
	o.ContainerRuntimes = v
}

func (o CatalogInstanceListItem) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Id) {
		toSerialize["id"] = o.Id
	}
	if !isNil(o.Description) {
		toSerialize["description"] = o.Description
	}
	if !isNil(o.Vcpu) {
		toSerialize["vcpu"] = o.Vcpu
	}
	if !isNil(o.Memory) {
		toSerialize["memory"] = o.Memory
	}
	if !isNil(o.Disk) {
		toSerialize["disk"] = o.Disk
	}
	if !isNil(o.PricePerSecond) {
		toSerialize["price_per_second"] = o.PricePerSecond
	}
	if !isNil(o.PriceHourly) {
		toSerialize["price_hourly"] = o.PriceHourly
	}
	if !isNil(o.PriceMonthly) {
		toSerialize["price_monthly"] = o.PriceMonthly
	}
	if !isNil(o.Regions) {
		toSerialize["regions"] = o.Regions
	}
	if !isNil(o.Status) {
		toSerialize["status"] = o.Status
	}
	if !isNil(o.RequirePlan) {
		toSerialize["require_plan"] = o.RequirePlan
	}
	if !isNil(o.VcpuShares) {
		toSerialize["vcpu_shares"] = o.VcpuShares
	}
	if !isNil(o.DisplayName) {
		toSerialize["display_name"] = o.DisplayName
	}
	if !isNil(o.Aliases) {
		toSerialize["aliases"] = o.Aliases
	}
	if !isNil(o.Type) {
		toSerialize["type"] = o.Type
	}
	if !isNil(o.Gpu) {
		toSerialize["gpu"] = o.Gpu
	}
	if !isNil(o.ServiceTypes) {
		toSerialize["service_types"] = o.ServiceTypes
	}
	if !isNil(o.VolumesEnabled) {
		toSerialize["volumes_enabled"] = o.VolumesEnabled
	}
	if !isNil(o.LightSleepEnabled) {
		toSerialize["light_sleep_enabled"] = o.LightSleepEnabled
	}
	if !isNil(o.ContainerRuntimes) {
		toSerialize["container_runtimes"] = o.ContainerRuntimes
	}
	return json.Marshal(toSerialize)
}

type NullableCatalogInstanceListItem struct {
	value *CatalogInstanceListItem
	isSet bool
}

func (v NullableCatalogInstanceListItem) Get() *CatalogInstanceListItem {
	return v.value
}

func (v *NullableCatalogInstanceListItem) Set(val *CatalogInstanceListItem) {
	v.value = val
	v.isSet = true
}

func (v NullableCatalogInstanceListItem) IsSet() bool {
	return v.isSet
}

func (v *NullableCatalogInstanceListItem) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableCatalogInstanceListItem(val *CatalogInstanceListItem) *NullableCatalogInstanceListItem {
	return &NullableCatalogInstanceListItem{value: val, isSet: true}
}

func (v NullableCatalogInstanceListItem) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableCatalogInstanceListItem) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}


