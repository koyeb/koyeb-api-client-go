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

// Quotas struct for Quotas
type Quotas struct {
	Apps *string `json:"apps,omitempty"`
	Services *string `json:"services,omitempty"`
	Domains *string `json:"domains,omitempty"`
	ServiceProvisioningConcurrency *string `json:"service_provisioning_concurrency,omitempty"`
	MemoryMb *string `json:"memory_mb,omitempty"`
	InstanceTypes []string `json:"instance_types,omitempty"`
	Regions []string `json:"regions,omitempty"`
	MaxOrganizationMembers *string `json:"max_organization_members,omitempty"`
	MaxInstancesByType *map[string]string `json:"max_instances_by_type,omitempty"`
	PersistentVolumesByRegion *map[string]PersistentVolumeQuotas `json:"persistent_volumes_by_region,omitempty"`
	CustomDomains *string `json:"custom_domains,omitempty"`
	DomainsLoadBalancer *DomainLoadBalancerQuotas `json:"domains_load_balancer,omitempty"`
	MetricsRetention *int32 `json:"metrics_retention,omitempty"`
	LogsRetention *int32 `json:"logs_retention,omitempty"`
	AccessReservedSubdomains []string `json:"access_reserved_subdomains,omitempty"`
	ProxyPorts *int64 `json:"proxy_ports,omitempty"`
	ScaleToZero *ScaleToZeroQuotas `json:"scale_to_zero,omitempty"`
	Archives *string `json:"archives,omitempty"`
	ArchiveMaxSizeMb *string `json:"archive_max_size_mb,omitempty"`
	Lifecycle *LifecycleQuotas `json:"lifecycle,omitempty"`
	MaxProjects *string `json:"max_projects,omitempty"`
	InstanceSnapshots *InstanceSnapshotQuotas `json:"instance_snapshots,omitempty"`
	// When true, persistent volumes are disabled for the organization regardless of persistent_volumes_by_region. kaccount's ComputeQuotas omits persistent_volumes_by_region when this is set, so the flag must travel explicitly — otherwise consumers cannot distinguish \"disabled\" from \"no custom quotas\".
	PersistentVolumesDisabled *bool `json:"persistent_volumes_disabled,omitempty"`
	// Max instances of one service per region: caps scalings min and max and manual scaling. Zero means unset: consumers fall back to the plan default.
	MaxInstancesPerService *int64 `json:"max_instances_per_service,omitempty"`
}

// NewQuotas instantiates a new Quotas object
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed
func NewQuotas() *Quotas {
	this := Quotas{}
	return &this
}

// NewQuotasWithDefaults instantiates a new Quotas object
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set
func NewQuotasWithDefaults() *Quotas {
	this := Quotas{}
	return &this
}

// GetApps returns the Apps field value if set, zero value otherwise.
func (o *Quotas) GetApps() string {
	if o == nil || isNil(o.Apps) {
		var ret string
		return ret
	}
	return *o.Apps
}

// GetAppsOk returns a tuple with the Apps field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Quotas) GetAppsOk() (*string, bool) {
	if o == nil || isNil(o.Apps) {
    return nil, false
	}
	return o.Apps, true
}

// HasApps returns a boolean if a field has been set.
func (o *Quotas) HasApps() bool {
	if o != nil && !isNil(o.Apps) {
		return true
	}

	return false
}

// SetApps gets a reference to the given string and assigns it to the Apps field.
func (o *Quotas) SetApps(v string) {
	o.Apps = &v
}

// GetServices returns the Services field value if set, zero value otherwise.
func (o *Quotas) GetServices() string {
	if o == nil || isNil(o.Services) {
		var ret string
		return ret
	}
	return *o.Services
}

// GetServicesOk returns a tuple with the Services field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Quotas) GetServicesOk() (*string, bool) {
	if o == nil || isNil(o.Services) {
    return nil, false
	}
	return o.Services, true
}

// HasServices returns a boolean if a field has been set.
func (o *Quotas) HasServices() bool {
	if o != nil && !isNil(o.Services) {
		return true
	}

	return false
}

// SetServices gets a reference to the given string and assigns it to the Services field.
func (o *Quotas) SetServices(v string) {
	o.Services = &v
}

// GetDomains returns the Domains field value if set, zero value otherwise.
func (o *Quotas) GetDomains() string {
	if o == nil || isNil(o.Domains) {
		var ret string
		return ret
	}
	return *o.Domains
}

// GetDomainsOk returns a tuple with the Domains field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Quotas) GetDomainsOk() (*string, bool) {
	if o == nil || isNil(o.Domains) {
    return nil, false
	}
	return o.Domains, true
}

// HasDomains returns a boolean if a field has been set.
func (o *Quotas) HasDomains() bool {
	if o != nil && !isNil(o.Domains) {
		return true
	}

	return false
}

// SetDomains gets a reference to the given string and assigns it to the Domains field.
func (o *Quotas) SetDomains(v string) {
	o.Domains = &v
}

// GetServiceProvisioningConcurrency returns the ServiceProvisioningConcurrency field value if set, zero value otherwise.
func (o *Quotas) GetServiceProvisioningConcurrency() string {
	if o == nil || isNil(o.ServiceProvisioningConcurrency) {
		var ret string
		return ret
	}
	return *o.ServiceProvisioningConcurrency
}

// GetServiceProvisioningConcurrencyOk returns a tuple with the ServiceProvisioningConcurrency field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Quotas) GetServiceProvisioningConcurrencyOk() (*string, bool) {
	if o == nil || isNil(o.ServiceProvisioningConcurrency) {
    return nil, false
	}
	return o.ServiceProvisioningConcurrency, true
}

// HasServiceProvisioningConcurrency returns a boolean if a field has been set.
func (o *Quotas) HasServiceProvisioningConcurrency() bool {
	if o != nil && !isNil(o.ServiceProvisioningConcurrency) {
		return true
	}

	return false
}

// SetServiceProvisioningConcurrency gets a reference to the given string and assigns it to the ServiceProvisioningConcurrency field.
func (o *Quotas) SetServiceProvisioningConcurrency(v string) {
	o.ServiceProvisioningConcurrency = &v
}

// GetMemoryMb returns the MemoryMb field value if set, zero value otherwise.
func (o *Quotas) GetMemoryMb() string {
	if o == nil || isNil(o.MemoryMb) {
		var ret string
		return ret
	}
	return *o.MemoryMb
}

// GetMemoryMbOk returns a tuple with the MemoryMb field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Quotas) GetMemoryMbOk() (*string, bool) {
	if o == nil || isNil(o.MemoryMb) {
    return nil, false
	}
	return o.MemoryMb, true
}

// HasMemoryMb returns a boolean if a field has been set.
func (o *Quotas) HasMemoryMb() bool {
	if o != nil && !isNil(o.MemoryMb) {
		return true
	}

	return false
}

// SetMemoryMb gets a reference to the given string and assigns it to the MemoryMb field.
func (o *Quotas) SetMemoryMb(v string) {
	o.MemoryMb = &v
}

// GetInstanceTypes returns the InstanceTypes field value if set, zero value otherwise.
func (o *Quotas) GetInstanceTypes() []string {
	if o == nil || isNil(o.InstanceTypes) {
		var ret []string
		return ret
	}
	return o.InstanceTypes
}

// GetInstanceTypesOk returns a tuple with the InstanceTypes field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Quotas) GetInstanceTypesOk() ([]string, bool) {
	if o == nil || isNil(o.InstanceTypes) {
    return nil, false
	}
	return o.InstanceTypes, true
}

// HasInstanceTypes returns a boolean if a field has been set.
func (o *Quotas) HasInstanceTypes() bool {
	if o != nil && !isNil(o.InstanceTypes) {
		return true
	}

	return false
}

// SetInstanceTypes gets a reference to the given []string and assigns it to the InstanceTypes field.
func (o *Quotas) SetInstanceTypes(v []string) {
	o.InstanceTypes = v
}

// GetRegions returns the Regions field value if set, zero value otherwise.
func (o *Quotas) GetRegions() []string {
	if o == nil || isNil(o.Regions) {
		var ret []string
		return ret
	}
	return o.Regions
}

// GetRegionsOk returns a tuple with the Regions field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Quotas) GetRegionsOk() ([]string, bool) {
	if o == nil || isNil(o.Regions) {
    return nil, false
	}
	return o.Regions, true
}

// HasRegions returns a boolean if a field has been set.
func (o *Quotas) HasRegions() bool {
	if o != nil && !isNil(o.Regions) {
		return true
	}

	return false
}

// SetRegions gets a reference to the given []string and assigns it to the Regions field.
func (o *Quotas) SetRegions(v []string) {
	o.Regions = v
}

// GetMaxOrganizationMembers returns the MaxOrganizationMembers field value if set, zero value otherwise.
func (o *Quotas) GetMaxOrganizationMembers() string {
	if o == nil || isNil(o.MaxOrganizationMembers) {
		var ret string
		return ret
	}
	return *o.MaxOrganizationMembers
}

// GetMaxOrganizationMembersOk returns a tuple with the MaxOrganizationMembers field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Quotas) GetMaxOrganizationMembersOk() (*string, bool) {
	if o == nil || isNil(o.MaxOrganizationMembers) {
    return nil, false
	}
	return o.MaxOrganizationMembers, true
}

// HasMaxOrganizationMembers returns a boolean if a field has been set.
func (o *Quotas) HasMaxOrganizationMembers() bool {
	if o != nil && !isNil(o.MaxOrganizationMembers) {
		return true
	}

	return false
}

// SetMaxOrganizationMembers gets a reference to the given string and assigns it to the MaxOrganizationMembers field.
func (o *Quotas) SetMaxOrganizationMembers(v string) {
	o.MaxOrganizationMembers = &v
}

// GetMaxInstancesByType returns the MaxInstancesByType field value if set, zero value otherwise.
func (o *Quotas) GetMaxInstancesByType() map[string]string {
	if o == nil || isNil(o.MaxInstancesByType) {
		var ret map[string]string
		return ret
	}
	return *o.MaxInstancesByType
}

// GetMaxInstancesByTypeOk returns a tuple with the MaxInstancesByType field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Quotas) GetMaxInstancesByTypeOk() (*map[string]string, bool) {
	if o == nil || isNil(o.MaxInstancesByType) {
    return nil, false
	}
	return o.MaxInstancesByType, true
}

// HasMaxInstancesByType returns a boolean if a field has been set.
func (o *Quotas) HasMaxInstancesByType() bool {
	if o != nil && !isNil(o.MaxInstancesByType) {
		return true
	}

	return false
}

// SetMaxInstancesByType gets a reference to the given map[string]string and assigns it to the MaxInstancesByType field.
func (o *Quotas) SetMaxInstancesByType(v map[string]string) {
	o.MaxInstancesByType = &v
}

// GetPersistentVolumesByRegion returns the PersistentVolumesByRegion field value if set, zero value otherwise.
func (o *Quotas) GetPersistentVolumesByRegion() map[string]PersistentVolumeQuotas {
	if o == nil || isNil(o.PersistentVolumesByRegion) {
		var ret map[string]PersistentVolumeQuotas
		return ret
	}
	return *o.PersistentVolumesByRegion
}

// GetPersistentVolumesByRegionOk returns a tuple with the PersistentVolumesByRegion field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Quotas) GetPersistentVolumesByRegionOk() (*map[string]PersistentVolumeQuotas, bool) {
	if o == nil || isNil(o.PersistentVolumesByRegion) {
    return nil, false
	}
	return o.PersistentVolumesByRegion, true
}

// HasPersistentVolumesByRegion returns a boolean if a field has been set.
func (o *Quotas) HasPersistentVolumesByRegion() bool {
	if o != nil && !isNil(o.PersistentVolumesByRegion) {
		return true
	}

	return false
}

// SetPersistentVolumesByRegion gets a reference to the given map[string]PersistentVolumeQuotas and assigns it to the PersistentVolumesByRegion field.
func (o *Quotas) SetPersistentVolumesByRegion(v map[string]PersistentVolumeQuotas) {
	o.PersistentVolumesByRegion = &v
}

// GetCustomDomains returns the CustomDomains field value if set, zero value otherwise.
func (o *Quotas) GetCustomDomains() string {
	if o == nil || isNil(o.CustomDomains) {
		var ret string
		return ret
	}
	return *o.CustomDomains
}

// GetCustomDomainsOk returns a tuple with the CustomDomains field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Quotas) GetCustomDomainsOk() (*string, bool) {
	if o == nil || isNil(o.CustomDomains) {
    return nil, false
	}
	return o.CustomDomains, true
}

// HasCustomDomains returns a boolean if a field has been set.
func (o *Quotas) HasCustomDomains() bool {
	if o != nil && !isNil(o.CustomDomains) {
		return true
	}

	return false
}

// SetCustomDomains gets a reference to the given string and assigns it to the CustomDomains field.
func (o *Quotas) SetCustomDomains(v string) {
	o.CustomDomains = &v
}

// GetDomainsLoadBalancer returns the DomainsLoadBalancer field value if set, zero value otherwise.
func (o *Quotas) GetDomainsLoadBalancer() DomainLoadBalancerQuotas {
	if o == nil || isNil(o.DomainsLoadBalancer) {
		var ret DomainLoadBalancerQuotas
		return ret
	}
	return *o.DomainsLoadBalancer
}

// GetDomainsLoadBalancerOk returns a tuple with the DomainsLoadBalancer field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Quotas) GetDomainsLoadBalancerOk() (*DomainLoadBalancerQuotas, bool) {
	if o == nil || isNil(o.DomainsLoadBalancer) {
    return nil, false
	}
	return o.DomainsLoadBalancer, true
}

// HasDomainsLoadBalancer returns a boolean if a field has been set.
func (o *Quotas) HasDomainsLoadBalancer() bool {
	if o != nil && !isNil(o.DomainsLoadBalancer) {
		return true
	}

	return false
}

// SetDomainsLoadBalancer gets a reference to the given DomainLoadBalancerQuotas and assigns it to the DomainsLoadBalancer field.
func (o *Quotas) SetDomainsLoadBalancer(v DomainLoadBalancerQuotas) {
	o.DomainsLoadBalancer = &v
}

// GetMetricsRetention returns the MetricsRetention field value if set, zero value otherwise.
func (o *Quotas) GetMetricsRetention() int32 {
	if o == nil || isNil(o.MetricsRetention) {
		var ret int32
		return ret
	}
	return *o.MetricsRetention
}

// GetMetricsRetentionOk returns a tuple with the MetricsRetention field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Quotas) GetMetricsRetentionOk() (*int32, bool) {
	if o == nil || isNil(o.MetricsRetention) {
    return nil, false
	}
	return o.MetricsRetention, true
}

// HasMetricsRetention returns a boolean if a field has been set.
func (o *Quotas) HasMetricsRetention() bool {
	if o != nil && !isNil(o.MetricsRetention) {
		return true
	}

	return false
}

// SetMetricsRetention gets a reference to the given int32 and assigns it to the MetricsRetention field.
func (o *Quotas) SetMetricsRetention(v int32) {
	o.MetricsRetention = &v
}

// GetLogsRetention returns the LogsRetention field value if set, zero value otherwise.
func (o *Quotas) GetLogsRetention() int32 {
	if o == nil || isNil(o.LogsRetention) {
		var ret int32
		return ret
	}
	return *o.LogsRetention
}

// GetLogsRetentionOk returns a tuple with the LogsRetention field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Quotas) GetLogsRetentionOk() (*int32, bool) {
	if o == nil || isNil(o.LogsRetention) {
    return nil, false
	}
	return o.LogsRetention, true
}

// HasLogsRetention returns a boolean if a field has been set.
func (o *Quotas) HasLogsRetention() bool {
	if o != nil && !isNil(o.LogsRetention) {
		return true
	}

	return false
}

// SetLogsRetention gets a reference to the given int32 and assigns it to the LogsRetention field.
func (o *Quotas) SetLogsRetention(v int32) {
	o.LogsRetention = &v
}

// GetAccessReservedSubdomains returns the AccessReservedSubdomains field value if set, zero value otherwise.
func (o *Quotas) GetAccessReservedSubdomains() []string {
	if o == nil || isNil(o.AccessReservedSubdomains) {
		var ret []string
		return ret
	}
	return o.AccessReservedSubdomains
}

// GetAccessReservedSubdomainsOk returns a tuple with the AccessReservedSubdomains field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Quotas) GetAccessReservedSubdomainsOk() ([]string, bool) {
	if o == nil || isNil(o.AccessReservedSubdomains) {
    return nil, false
	}
	return o.AccessReservedSubdomains, true
}

// HasAccessReservedSubdomains returns a boolean if a field has been set.
func (o *Quotas) HasAccessReservedSubdomains() bool {
	if o != nil && !isNil(o.AccessReservedSubdomains) {
		return true
	}

	return false
}

// SetAccessReservedSubdomains gets a reference to the given []string and assigns it to the AccessReservedSubdomains field.
func (o *Quotas) SetAccessReservedSubdomains(v []string) {
	o.AccessReservedSubdomains = v
}

// GetProxyPorts returns the ProxyPorts field value if set, zero value otherwise.
func (o *Quotas) GetProxyPorts() int64 {
	if o == nil || isNil(o.ProxyPorts) {
		var ret int64
		return ret
	}
	return *o.ProxyPorts
}

// GetProxyPortsOk returns a tuple with the ProxyPorts field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Quotas) GetProxyPortsOk() (*int64, bool) {
	if o == nil || isNil(o.ProxyPorts) {
    return nil, false
	}
	return o.ProxyPorts, true
}

// HasProxyPorts returns a boolean if a field has been set.
func (o *Quotas) HasProxyPorts() bool {
	if o != nil && !isNil(o.ProxyPorts) {
		return true
	}

	return false
}

// SetProxyPorts gets a reference to the given int64 and assigns it to the ProxyPorts field.
func (o *Quotas) SetProxyPorts(v int64) {
	o.ProxyPorts = &v
}

// GetScaleToZero returns the ScaleToZero field value if set, zero value otherwise.
func (o *Quotas) GetScaleToZero() ScaleToZeroQuotas {
	if o == nil || isNil(o.ScaleToZero) {
		var ret ScaleToZeroQuotas
		return ret
	}
	return *o.ScaleToZero
}

// GetScaleToZeroOk returns a tuple with the ScaleToZero field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Quotas) GetScaleToZeroOk() (*ScaleToZeroQuotas, bool) {
	if o == nil || isNil(o.ScaleToZero) {
    return nil, false
	}
	return o.ScaleToZero, true
}

// HasScaleToZero returns a boolean if a field has been set.
func (o *Quotas) HasScaleToZero() bool {
	if o != nil && !isNil(o.ScaleToZero) {
		return true
	}

	return false
}

// SetScaleToZero gets a reference to the given ScaleToZeroQuotas and assigns it to the ScaleToZero field.
func (o *Quotas) SetScaleToZero(v ScaleToZeroQuotas) {
	o.ScaleToZero = &v
}

// GetArchives returns the Archives field value if set, zero value otherwise.
func (o *Quotas) GetArchives() string {
	if o == nil || isNil(o.Archives) {
		var ret string
		return ret
	}
	return *o.Archives
}

// GetArchivesOk returns a tuple with the Archives field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Quotas) GetArchivesOk() (*string, bool) {
	if o == nil || isNil(o.Archives) {
    return nil, false
	}
	return o.Archives, true
}

// HasArchives returns a boolean if a field has been set.
func (o *Quotas) HasArchives() bool {
	if o != nil && !isNil(o.Archives) {
		return true
	}

	return false
}

// SetArchives gets a reference to the given string and assigns it to the Archives field.
func (o *Quotas) SetArchives(v string) {
	o.Archives = &v
}

// GetArchiveMaxSizeMb returns the ArchiveMaxSizeMb field value if set, zero value otherwise.
func (o *Quotas) GetArchiveMaxSizeMb() string {
	if o == nil || isNil(o.ArchiveMaxSizeMb) {
		var ret string
		return ret
	}
	return *o.ArchiveMaxSizeMb
}

// GetArchiveMaxSizeMbOk returns a tuple with the ArchiveMaxSizeMb field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Quotas) GetArchiveMaxSizeMbOk() (*string, bool) {
	if o == nil || isNil(o.ArchiveMaxSizeMb) {
    return nil, false
	}
	return o.ArchiveMaxSizeMb, true
}

// HasArchiveMaxSizeMb returns a boolean if a field has been set.
func (o *Quotas) HasArchiveMaxSizeMb() bool {
	if o != nil && !isNil(o.ArchiveMaxSizeMb) {
		return true
	}

	return false
}

// SetArchiveMaxSizeMb gets a reference to the given string and assigns it to the ArchiveMaxSizeMb field.
func (o *Quotas) SetArchiveMaxSizeMb(v string) {
	o.ArchiveMaxSizeMb = &v
}

// GetLifecycle returns the Lifecycle field value if set, zero value otherwise.
func (o *Quotas) GetLifecycle() LifecycleQuotas {
	if o == nil || isNil(o.Lifecycle) {
		var ret LifecycleQuotas
		return ret
	}
	return *o.Lifecycle
}

// GetLifecycleOk returns a tuple with the Lifecycle field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Quotas) GetLifecycleOk() (*LifecycleQuotas, bool) {
	if o == nil || isNil(o.Lifecycle) {
    return nil, false
	}
	return o.Lifecycle, true
}

// HasLifecycle returns a boolean if a field has been set.
func (o *Quotas) HasLifecycle() bool {
	if o != nil && !isNil(o.Lifecycle) {
		return true
	}

	return false
}

// SetLifecycle gets a reference to the given LifecycleQuotas and assigns it to the Lifecycle field.
func (o *Quotas) SetLifecycle(v LifecycleQuotas) {
	o.Lifecycle = &v
}

// GetMaxProjects returns the MaxProjects field value if set, zero value otherwise.
func (o *Quotas) GetMaxProjects() string {
	if o == nil || isNil(o.MaxProjects) {
		var ret string
		return ret
	}
	return *o.MaxProjects
}

// GetMaxProjectsOk returns a tuple with the MaxProjects field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Quotas) GetMaxProjectsOk() (*string, bool) {
	if o == nil || isNil(o.MaxProjects) {
    return nil, false
	}
	return o.MaxProjects, true
}

// HasMaxProjects returns a boolean if a field has been set.
func (o *Quotas) HasMaxProjects() bool {
	if o != nil && !isNil(o.MaxProjects) {
		return true
	}

	return false
}

// SetMaxProjects gets a reference to the given string and assigns it to the MaxProjects field.
func (o *Quotas) SetMaxProjects(v string) {
	o.MaxProjects = &v
}

// GetInstanceSnapshots returns the InstanceSnapshots field value if set, zero value otherwise.
func (o *Quotas) GetInstanceSnapshots() InstanceSnapshotQuotas {
	if o == nil || isNil(o.InstanceSnapshots) {
		var ret InstanceSnapshotQuotas
		return ret
	}
	return *o.InstanceSnapshots
}

// GetInstanceSnapshotsOk returns a tuple with the InstanceSnapshots field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Quotas) GetInstanceSnapshotsOk() (*InstanceSnapshotQuotas, bool) {
	if o == nil || isNil(o.InstanceSnapshots) {
    return nil, false
	}
	return o.InstanceSnapshots, true
}

// HasInstanceSnapshots returns a boolean if a field has been set.
func (o *Quotas) HasInstanceSnapshots() bool {
	if o != nil && !isNil(o.InstanceSnapshots) {
		return true
	}

	return false
}

// SetInstanceSnapshots gets a reference to the given InstanceSnapshotQuotas and assigns it to the InstanceSnapshots field.
func (o *Quotas) SetInstanceSnapshots(v InstanceSnapshotQuotas) {
	o.InstanceSnapshots = &v
}

// GetPersistentVolumesDisabled returns the PersistentVolumesDisabled field value if set, zero value otherwise.
func (o *Quotas) GetPersistentVolumesDisabled() bool {
	if o == nil || isNil(o.PersistentVolumesDisabled) {
		var ret bool
		return ret
	}
	return *o.PersistentVolumesDisabled
}

// GetPersistentVolumesDisabledOk returns a tuple with the PersistentVolumesDisabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Quotas) GetPersistentVolumesDisabledOk() (*bool, bool) {
	if o == nil || isNil(o.PersistentVolumesDisabled) {
    return nil, false
	}
	return o.PersistentVolumesDisabled, true
}

// HasPersistentVolumesDisabled returns a boolean if a field has been set.
func (o *Quotas) HasPersistentVolumesDisabled() bool {
	if o != nil && !isNil(o.PersistentVolumesDisabled) {
		return true
	}

	return false
}

// SetPersistentVolumesDisabled gets a reference to the given bool and assigns it to the PersistentVolumesDisabled field.
func (o *Quotas) SetPersistentVolumesDisabled(v bool) {
	o.PersistentVolumesDisabled = &v
}

// GetMaxInstancesPerService returns the MaxInstancesPerService field value if set, zero value otherwise.
func (o *Quotas) GetMaxInstancesPerService() int64 {
	if o == nil || isNil(o.MaxInstancesPerService) {
		var ret int64
		return ret
	}
	return *o.MaxInstancesPerService
}

// GetMaxInstancesPerServiceOk returns a tuple with the MaxInstancesPerService field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *Quotas) GetMaxInstancesPerServiceOk() (*int64, bool) {
	if o == nil || isNil(o.MaxInstancesPerService) {
    return nil, false
	}
	return o.MaxInstancesPerService, true
}

// HasMaxInstancesPerService returns a boolean if a field has been set.
func (o *Quotas) HasMaxInstancesPerService() bool {
	if o != nil && !isNil(o.MaxInstancesPerService) {
		return true
	}

	return false
}

// SetMaxInstancesPerService gets a reference to the given int64 and assigns it to the MaxInstancesPerService field.
func (o *Quotas) SetMaxInstancesPerService(v int64) {
	o.MaxInstancesPerService = &v
}

func (o Quotas) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if !isNil(o.Apps) {
		toSerialize["apps"] = o.Apps
	}
	if !isNil(o.Services) {
		toSerialize["services"] = o.Services
	}
	if !isNil(o.Domains) {
		toSerialize["domains"] = o.Domains
	}
	if !isNil(o.ServiceProvisioningConcurrency) {
		toSerialize["service_provisioning_concurrency"] = o.ServiceProvisioningConcurrency
	}
	if !isNil(o.MemoryMb) {
		toSerialize["memory_mb"] = o.MemoryMb
	}
	if !isNil(o.InstanceTypes) {
		toSerialize["instance_types"] = o.InstanceTypes
	}
	if !isNil(o.Regions) {
		toSerialize["regions"] = o.Regions
	}
	if !isNil(o.MaxOrganizationMembers) {
		toSerialize["max_organization_members"] = o.MaxOrganizationMembers
	}
	if !isNil(o.MaxInstancesByType) {
		toSerialize["max_instances_by_type"] = o.MaxInstancesByType
	}
	if !isNil(o.PersistentVolumesByRegion) {
		toSerialize["persistent_volumes_by_region"] = o.PersistentVolumesByRegion
	}
	if !isNil(o.CustomDomains) {
		toSerialize["custom_domains"] = o.CustomDomains
	}
	if !isNil(o.DomainsLoadBalancer) {
		toSerialize["domains_load_balancer"] = o.DomainsLoadBalancer
	}
	if !isNil(o.MetricsRetention) {
		toSerialize["metrics_retention"] = o.MetricsRetention
	}
	if !isNil(o.LogsRetention) {
		toSerialize["logs_retention"] = o.LogsRetention
	}
	if !isNil(o.AccessReservedSubdomains) {
		toSerialize["access_reserved_subdomains"] = o.AccessReservedSubdomains
	}
	if !isNil(o.ProxyPorts) {
		toSerialize["proxy_ports"] = o.ProxyPorts
	}
	if !isNil(o.ScaleToZero) {
		toSerialize["scale_to_zero"] = o.ScaleToZero
	}
	if !isNil(o.Archives) {
		toSerialize["archives"] = o.Archives
	}
	if !isNil(o.ArchiveMaxSizeMb) {
		toSerialize["archive_max_size_mb"] = o.ArchiveMaxSizeMb
	}
	if !isNil(o.Lifecycle) {
		toSerialize["lifecycle"] = o.Lifecycle
	}
	if !isNil(o.MaxProjects) {
		toSerialize["max_projects"] = o.MaxProjects
	}
	if !isNil(o.InstanceSnapshots) {
		toSerialize["instance_snapshots"] = o.InstanceSnapshots
	}
	if !isNil(o.PersistentVolumesDisabled) {
		toSerialize["persistent_volumes_disabled"] = o.PersistentVolumesDisabled
	}
	if !isNil(o.MaxInstancesPerService) {
		toSerialize["max_instances_per_service"] = o.MaxInstancesPerService
	}
	return json.Marshal(toSerialize)
}

type NullableQuotas struct {
	value *Quotas
	isSet bool
}

func (v NullableQuotas) Get() *Quotas {
	return v.value
}

func (v *NullableQuotas) Set(val *Quotas) {
	v.value = val
	v.isSet = true
}

func (v NullableQuotas) IsSet() bool {
	return v.isSet
}

func (v *NullableQuotas) Unset() {
	v.value = nil
	v.isSet = false
}

func NewNullableQuotas(val *Quotas) *NullableQuotas {
	return &NullableQuotas{value: val, isSet: true}
}

func (v NullableQuotas) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.value)
}

func (v *NullableQuotas) UnmarshalJSON(src []byte) error {
	v.isSet = true
	return json.Unmarshal(src, &v.value)
}


