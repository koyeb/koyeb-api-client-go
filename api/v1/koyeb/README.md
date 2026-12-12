# Go API client for koyeb

Welcome to the Koyeb API documentation.

The Koyeb API allows you to interact with the Koyeb platform in a simple, programmatic way using conventional HTTP requests.
The API has predictable resource-oriented URLs, allowing you to request, retrieve and execute actions on resources efficiently.

The API returns JSON-encoded responses and uses standard HTTP response codes, and verbs.

All of the functionality available in the Koyeb Control Panel is also available via the API, allowing you to automate repetitive and complex actions as required.

All production API requests are made to:

- https://app.koyeb.com/<version>

All data is sent and received as JSON.

## Constructing Requests

Requests are made of three components:

- Base URL: `https://app.koyeb.com`
- API Version: `v1`
- Resource path: `apps`

To construct a proper request, you need to format the URL as follows:

`https://app.koyeb.com/{version}/{resource}`

Example: `https://app.koyeb.com/v1/apps`

The following code is an example request to retrieve the list of Apps.

```
$ curl -H 'Authorization: Bearer 1111-1111-1111-1111-1111' https://app.koyeb.com/v1/apps
{
  \"apps\": [
    {
      \"id\": \"e267e09d-a2ef-4672-95c7-bf88d787a274\",
      \"name\": \"demo\",
      \"organization_id\": \"c402bcad-d06d-4fd6-8af2-08b790c0e249\",
      \"updated_at\": \"2021-04-26T08:28:59.221274Z\",
      \"created_at\": \"2021-04-26T08:28:59.221274Z\",
      \"domains\": [
        {
          \"name\": \"demo-koyeb.koyeb.app\",
          \"deployment_group\": \"prod\"
        }
      ]
    },
    {
      \"id\": \"e38caea5-5acb-4fec-aa65-81749546b470\",
      \"name\": \"www\",
      \"organization_id\": \"c402bcad-d06d-4fd6-8af2-08b790c0e249\",
      \"updated_at\": \"2021-05-04T08:56:40.557792Z\",
      \"created_at\": \"2021-05-04T08:56:40.557792Z\",
      \"domains\": [
        {
          \"name\": \"www-koyeb.koyeb.app\",
          \"deployment_group\": \"prod\"
        }
      ]
    }
  ],
  \"limit\": 20,
  \"offset\": 0,
  \"count\": 2
}
```

# Authentication

The Koyeb API uses API keys to authenticate requests. You can view and manage your API keys in the Koyeb Control Panel.

Your API keys carry many privileges. Take care to keep them secure! Do not share your secret API keys in publicly accessible areas such as GitHub, Slack, client-side code, and so forth.

To make an authenticated request, include a bearer-type Authorization header containing your API key, prefixed with `Bearer `:

```
Authorization: Bearer <your-api-key>
```

All API requests must be made over HTTPS. Calls made over plain HTTP will fail. API requests without authentication will also fail.

# Errors

We use conventional HTTP response codes to indicate the success or failure of an API request.

In general, codes in the 2xx range indicate success, codes in the 4xx range indicate an error that resulted from the provided information (e.g., a required parameter is missing, resource not found), and codes in the 5xx range indicate an error with our servers.

## HTTP Status Code Summary

- `200 OK` - Everything worked as expected.
- `400 Bad Request` - Often missing a required parameter.
- `401 Unauthorized` - No valid API key provided.
- `402 Request Failed` - Parameters were valid, but the request failed.
- `403 Forbidden` - Insufficient privileges to access the requested resource.
- `404 Not Found` - The requested item doesn't exist.
- `50x` Server errors - Something went wrong on the API domain's end.

Input and output data must be valid JSON with the appropriate Content-Type header set.

## Attributes

- code:

  - `invalid_argument`: Occur when your request has invalid parameters.
  - `unknown_resource`: Occur when the resource doesn't exist.
  - `authentication_error`: Arise when there is a problem with authentication.
  - `rate_limit_error`: Too many requests hit the API too quickly.
  - `authorization_required`: You don't have sufficient right to access the resource.
  - `api_error`: API errors use in case of a problem with api domain's servers (extremely uncommon).

- message:

  - A human-readable error giving more details about the error

- status:

  - The HTTP code returned by the server.

- fields (Optional):

  - An array of parameters with a human-readable message giving more details about the error.

## Errors responses example

Response 400 (application/json)

```
{
  \"status\": 400,
  \"code\": \"invalid_argument\",
  \"message\": \"Invalid argument\",
  \"fields\": [
    {
      \"field\": \"definition.docker.image\",
      \"description\": \"cannot be blank\"
    }
  ]
}
```

Response 401 (application/json)

```
{
  \"status\": 401,
  \"code\": \"authentication_error\",
  \"message\": \"Request unauthenticated with bearer\"
}
```

Response 403 (application/json)

```
{
  \"status\": 403,
  \"code\": \"authentication_required\",
  \"message\": \"You don't have the requested permission to access to resource.\"
}
```


Response 404 (application/json)

```
{
  \"status\": 404,
  \"code\": \"unknown_resource\",
  \"message\": \"App not found\"
}
```

# Pagination

All top-level API resources receive a paginated response. For instance, list Apps, list Services, and others share a standard structure, taking two parameters: limit and offset.

**Paginated request**

Requests against paginated endpoints accept two query string arguments:

* *limit*, a positive integer lower or equal to 100 to select the number of items to display.
* *offset*, an integer to indicate the position to start at.

Paginated endpoints usually also accept filters to search and sort results.
These filters are documented along with each endpoint documentation.


## Overview
This API client was generated by the [OpenAPI Generator](https://openapi-generator.tech) project.  By using the [OpenAPI-spec](https://www.openapis.org/) from a remote server, you can easily generate an API client.

- API version: 1.0.0
- Package version: 1.0.0
- Build package: org.openapitools.codegen.languages.GoClientCodegen

## Installation

Install the following dependencies:

```shell
go get github.com/stretchr/testify/assert
go get golang.org/x/oauth2
go get golang.org/x/net/context
```

Put the package under your project folder and add the following in import:

```golang
import koyeb "github.com/koyeb/koyeb-api-client-go/koyeb"
```

To use a proxy, set the environment variable `HTTP_PROXY`:

```golang
os.Setenv("HTTP_PROXY", "http://proxy_name:proxy_port")
```

## Configuration of Server URL

Default configuration comes with `Servers` field that contains server objects as defined in the OpenAPI specification.

### Select Server Configuration

For using other server than the one defined on index 0 set context value `sw.ContextServerIndex` of type `int`.

```golang
ctx := context.WithValue(context.Background(), koyeb.ContextServerIndex, 1)
```

### Templated Server URL

Templated server URL is formatted using default variables from configuration or from context value `sw.ContextServerVariables` of type `map[string]string`.

```golang
ctx := context.WithValue(context.Background(), koyeb.ContextServerVariables, map[string]string{
	"basePath": "v2",
})
```

Note, enum values are always validated and all unused variables are silently ignored.

### URLs Configuration per Operation

Each operation can use different server URL defined using `OperationServers` map in the `Configuration`.
An operation is uniquely identified by `"{classname}Service.{nickname}"` string.
Similar rules for overriding default operation server index and variables applies by using `sw.ContextOperationServerIndices` and `sw.ContextOperationServerVariables` context maps.

```golang
ctx := context.WithValue(context.Background(), koyeb.ContextOperationServerIndices, map[string]int{
	"{classname}Service.{nickname}": 2,
})
ctx = context.WithValue(context.Background(), koyeb.ContextOperationServerVariables, map[string]map[string]string{
	"{classname}Service.{nickname}": {
		"port": "8443",
	},
})
```

## Documentation for API Endpoints

All URIs are relative to *https://app.koyeb.com*

Class | Method | HTTP request | Description
------------ | ------------- | ------------- | -------------
*ActivityApi* | [**GetAccountActivities**](docs/ActivityApi.md#getaccountactivities) | **Get** /v1/account/activities | 
*ActivityApi* | [**ListActivities**](docs/ActivityApi.md#listactivities) | **Get** /v1/activities | List Activities
*ActivityApi* | [**ListNotifications**](docs/ActivityApi.md#listnotifications) | **Get** /v1/notifications | List Notifications
*AppsApi* | [**CreateApp**](docs/AppsApi.md#createapp) | **Post** /v1/apps | Create App
*AppsApi* | [**DeleteApp**](docs/AppsApi.md#deleteapp) | **Delete** /v1/apps/{id} | Delete App
*AppsApi* | [**GetApp**](docs/AppsApi.md#getapp) | **Get** /v1/apps/{id} | Get App
*AppsApi* | [**ListAppEvents**](docs/AppsApi.md#listappevents) | **Get** /v1/app_events | List App events
*AppsApi* | [**ListApps**](docs/AppsApi.md#listapps) | **Get** /v1/apps | List App
*AppsApi* | [**PauseApp**](docs/AppsApi.md#pauseapp) | **Post** /v1/apps/{id}/pause | Pause App
*AppsApi* | [**ResumeApp**](docs/AppsApi.md#resumeapp) | **Post** /v1/apps/{id}/resume | Resume App
*AppsApi* | [**UpdateApp**](docs/AppsApi.md#updateapp) | **Put** /v1/apps/{id} | Update App
*AppsApi* | [**UpdateApp2**](docs/AppsApi.md#updateapp2) | **Patch** /v1/apps/{id} | Update App
*ArchivesApi* | [**CreateArchive**](docs/ArchivesApi.md#createarchive) | **Post** /v1/archives | Create Archive
*ArchivesApi* | [**DeleteArchive**](docs/ArchivesApi.md#deletearchive) | **Delete** /v1/archives/{id} | Delete Archive
*ArchivesApi* | [**GetArchive**](docs/ArchivesApi.md#getarchive) | **Get** /v1/archives/{id} | Get Archive
*ArchivesApi* | [**ListArchives**](docs/ArchivesApi.md#listarchives) | **Get** /v1/archives | List Archives
*BillingApi* | [**HasUnpaidInvoices**](docs/BillingApi.md#hasunpaidinvoices) | **Get** /v1/billing/has_unpaid_invoices | Experimental: Has unpaid invoices
*BillingApi* | [**Manage**](docs/BillingApi.md#manage) | **Get** /v1/billing/manage | 
*BillingApi* | [**NextInvoice**](docs/BillingApi.md#nextinvoice) | **Get** /v1/billing/next_invoice | Experimental: Fetch next invoice
*CatalogDatacentersApi* | [**ListDatacenters**](docs/CatalogDatacentersApi.md#listdatacenters) | **Get** /v1/catalog/datacenters | List datacenters
*CatalogInstanceUsageApi* | [**ListUsage**](docs/CatalogInstanceUsageApi.md#listusage) | **Get** /v1/catalog/usage | 
*CatalogInstancesApi* | [**GetCatalogInstance**](docs/CatalogInstancesApi.md#getcataloginstance) | **Get** /v1/catalog/instances/{id} | Get Instance
*CatalogInstancesApi* | [**ListCatalogInstances**](docs/CatalogInstancesApi.md#listcataloginstances) | **Get** /v1/catalog/instances | List Instances
*CatalogRegionsApi* | [**GetRegion**](docs/CatalogRegionsApi.md#getregion) | **Get** /v1/catalog/regions/{id} | Get Region
*CatalogRegionsApi* | [**ListRegions**](docs/CatalogRegionsApi.md#listregions) | **Get** /v1/catalog/regions | List Region
*ComposeApi* | [**Compose**](docs/ComposeApi.md#compose) | **Post** /v1/compose | Create resources from compose.
*CouponsApi* | [**CheckCoupon**](docs/CouponsApi.md#checkcoupon) | **Get** /v1/coupons/{code} | Check Coupon
*CouponsApi* | [**RedeemCoupon**](docs/CouponsApi.md#redeemcoupon) | **Post** /v1/coupons | Redeem Coupon
*CredentialsApi* | [**CreateCredential**](docs/CredentialsApi.md#createcredential) | **Post** /v1/credentials | Create credential
*CredentialsApi* | [**DeleteCredential**](docs/CredentialsApi.md#deletecredential) | **Delete** /v1/credentials/{id} | Delete credential
*CredentialsApi* | [**GetCredential**](docs/CredentialsApi.md#getcredential) | **Get** /v1/credentials/{id} | Get credential
*CredentialsApi* | [**ListCredentials**](docs/CredentialsApi.md#listcredentials) | **Get** /v1/credentials | List credentials
*CredentialsApi* | [**UpdateCredential**](docs/CredentialsApi.md#updatecredential) | **Put** /v1/credentials/{id} | Update credential
*CredentialsApi* | [**UpdateCredential2**](docs/CredentialsApi.md#updatecredential2) | **Patch** /v1/credentials/{id} | Update credential
*DeploymentsApi* | [**CancelDeployment**](docs/DeploymentsApi.md#canceldeployment) | **Post** /v1/deployments/{id}/cancel | Cancel Deployment
*DeploymentsApi* | [**GetDeployment**](docs/DeploymentsApi.md#getdeployment) | **Get** /v1/deployments/{id} | Get Deployment
*DeploymentsApi* | [**GetDeploymentScaling**](docs/DeploymentsApi.md#getdeploymentscaling) | **Get** /v1/deployment/{id}/scaling | Get Deployment Scaling
*DeploymentsApi* | [**ListDeploymentEvents**](docs/DeploymentsApi.md#listdeploymentevents) | **Get** /v1/deployment_events | List Deployment events
*DeploymentsApi* | [**ListDeployments**](docs/DeploymentsApi.md#listdeployments) | **Get** /v1/deployments | List Deployments
*DockerHelperApi* | [**VerifyDockerImage**](docs/DockerHelperApi.md#verifydockerimage) | **Get** /v1/docker-helper/verify | Verify Docker Image
*DomainsApi* | [**CreateDomain**](docs/DomainsApi.md#createdomain) | **Post** /v1/domains | Create Domain
*DomainsApi* | [**DeleteDomain**](docs/DomainsApi.md#deletedomain) | **Delete** /v1/domains/{id} | Delete Domain
*DomainsApi* | [**GetDomain**](docs/DomainsApi.md#getdomain) | **Get** /v1/domains/{id} | Get Domain
*DomainsApi* | [**ListDomains**](docs/DomainsApi.md#listdomains) | **Get** /v1/domains | List Domains
*DomainsApi* | [**RefreshDomainStatus**](docs/DomainsApi.md#refreshdomainstatus) | **Post** /v1/domains/{id}/refresh | Refresh Domain Status
*DomainsApi* | [**UpdateDomain**](docs/DomainsApi.md#updatedomain) | **Patch** /v1/domains/{id} | Update Domain
*EndpointsApi* | [**CreateEndpoint**](docs/EndpointsApi.md#createendpoint) | **Post** /v0/endpoints | Create an inference endpoint
*EndpointsApi* | [**DeleteEndpoint**](docs/EndpointsApi.md#deleteendpoint) | **Delete** /v0/endpoints/{id} | Delete an inference endpoint
*EndpointsApi* | [**GetEndpoint**](docs/EndpointsApi.md#getendpoint) | **Get** /v0/endpoints/{id} | Get an inference endpoint
*EndpointsApi* | [**ListEndpoints**](docs/EndpointsApi.md#listendpoints) | **Get** /v0/endpoints | List inference endpoints
*InstanceSnapshotsApi* | [**CreateInstanceSnapshot**](docs/InstanceSnapshotsApi.md#createinstancesnapshot) | **Post** /v1/instance_snapshots | 
*InstanceSnapshotsApi* | [**DeleteInstanceSnapshot**](docs/InstanceSnapshotsApi.md#deleteinstancesnapshot) | **Delete** /v1/instance_snapshots/{id} | 
*InstanceSnapshotsApi* | [**GetInstanceSnapshot**](docs/InstanceSnapshotsApi.md#getinstancesnapshot) | **Get** /v1/instance_snapshots/{id} | 
*InstanceSnapshotsApi* | [**ListInstanceSnapshotEvents**](docs/InstanceSnapshotsApi.md#listinstancesnapshotevents) | **Get** /v1/instance_snapshot_events | 
*InstanceSnapshotsApi* | [**ListInstanceSnapshots**](docs/InstanceSnapshotsApi.md#listinstancesnapshots) | **Get** /v1/instance_snapshots | 
*InstancesApi* | [**ExecCommand**](docs/InstancesApi.md#execcommand) | **Get** /v1/streams/instances/exec | Exec Command
*InstancesApi* | [**GetInstance**](docs/InstancesApi.md#getinstance) | **Get** /v1/instances/{id} | Get Instance
*InstancesApi* | [**ListInstanceEvents**](docs/InstancesApi.md#listinstanceevents) | **Get** /v1/instance_events | List Instance events
*InstancesApi* | [**ListInstances**](docs/InstancesApi.md#listinstances) | **Get** /v1/instances | List Instances
*IntercomApi* | [**GetIntercomProfile**](docs/IntercomApi.md#getintercomprofile) | **Get** /v1/intercom/profile | Get intercom profile
*InviteApi* | [**CreateInvite**](docs/InviteApi.md#createinvite) | **Post** /v1/account/invite | DEPRECATED: this has been replaced by WorkOS and will be dropped soon.
*LogsApi* | [**QueryLogs**](docs/LogsApi.md#querylogs) | **Get** /v1/streams/logs/query | Query logs
*LogsApi* | [**TailLogs**](docs/LogsApi.md#taillogs) | **Get** /v1/streams/logs/tail | Tails logs
*MetricsApi* | [**GetMetrics**](docs/MetricsApi.md#getmetrics) | **Get** /v1/streams/metrics | Get Metrics
*ModelCatalogApi* | [**GetModel**](docs/ModelCatalogApi.md#getmodel) | **Get** /v0/model_catalog/models/{id} | Get a model of the catalog (preview)
*ModelCatalogApi* | [**ListModels**](docs/ModelCatalogApi.md#listmodels) | **Get** /v0/model_catalog/models | List the models of the catalog (preview)
*OrganizationApi* | [**CreateAccessToken**](docs/OrganizationApi.md#createaccesstoken) | **Post** /v1/organizations/{id}/access_token | CreateAccessToken
*OrganizationApi* | [**CreateBudget**](docs/OrganizationApi.md#createbudget) | **Post** /v1/organizations/{organization_id}/budget | Create Budget
*OrganizationApi* | [**CreateOrganization**](docs/OrganizationApi.md#createorganization) | **Post** /v1/organizations | Create Organization
*OrganizationApi* | [**DeactivateOrganization**](docs/OrganizationApi.md#deactivateorganization) | **Post** /v1/organizations/{id}/deactivate | Deactivate an Organization
*OrganizationApi* | [**DeleteBudget**](docs/OrganizationApi.md#deletebudget) | **Delete** /v1/organizations/{organization_id}/budget | Delete Budget
*OrganizationApi* | [**DeleteOrganization**](docs/OrganizationApi.md#deleteorganization) | **Delete** /v1/organizations/{id} | Delete an Organization
*OrganizationApi* | [**GetBudget**](docs/OrganizationApi.md#getbudget) | **Get** /v1/organizations/{organization_id}/budget | Get Budget
*OrganizationApi* | [**GetGithubInstallation**](docs/OrganizationApi.md#getgithubinstallation) | **Get** /v1/github/installation | Fetch Github Installation configuration
*OrganizationApi* | [**GetOrganization**](docs/OrganizationApi.md#getorganization) | **Get** /v1/organizations/{id} | Get Organization
*OrganizationApi* | [**GithubInstallation**](docs/OrganizationApi.md#githubinstallation) | **Post** /v1/github/installation | Start Github Installation
*OrganizationApi* | [**ReactivateOrganization**](docs/OrganizationApi.md#reactivateorganization) | **Post** /v1/organizations/{id}/reactivate | Reactivate an Organization
*OrganizationApi* | [**SwitchOrganization**](docs/OrganizationApi.md#switchorganization) | **Post** /v1/organizations/{id}/switch | Switch Organization context DEPRECATED: this has been replaced by WorkOS and will be dropped soon.
*OrganizationApi* | [**UnscopeOrganizationToken**](docs/OrganizationApi.md#unscopeorganizationtoken) | **Post** /v1/unscope_organization_token | Unscope Organization Token
*OrganizationApi* | [**UpdateBudget**](docs/OrganizationApi.md#updatebudget) | **Put** /v1/organizations/{organization_id}/budget | Update Budget
*OrganizationApi* | [**UpdateOrganization**](docs/OrganizationApi.md#updateorganization) | **Put** /v1/organizations/{id} | Update Organization
*OrganizationApi* | [**UpdateOrganization2**](docs/OrganizationApi.md#updateorganization2) | **Patch** /v1/organizations/{id} | Update Organization
*OrganizationApi* | [**UpdateOrganizationDefaultProject**](docs/OrganizationApi.md#updateorganizationdefaultproject) | **Put** /v1/organizations/{id}/default_project | Update Organization&#39;s default project
*OrganizationApi* | [**UpdateOrganizationName**](docs/OrganizationApi.md#updateorganizationname) | **Put** /v1/organizations/{id}/name | Update Organization Name
*OrganizationApi* | [**UpdateOrganizationPlan**](docs/OrganizationApi.md#updateorganizationplan) | **Post** /v1/organizations/{id}/plan | Update Organization plan
*OrganizationApi* | [**UpsertSignupQualification**](docs/OrganizationApi.md#upsertsignupqualification) | **Post** /v1/organizations/{id}/signup_qualification | Upsert Organization&#39;s signup qualification
*OrganizationConfirmationsApi* | [**ConfirmOrganizationAction**](docs/OrganizationConfirmationsApi.md#confirmorganizationaction) | **Post** /v1/organization_confirmations/{id} | Confirm organization action
*OrganizationInvitationsApi* | [**CreateOrganizationInvitation**](docs/OrganizationInvitationsApi.md#createorganizationinvitation) | **Post** /v1/organization_invitations | Create Organization Invitation
*OrganizationInvitationsApi* | [**DeleteOrganizationInvitation**](docs/OrganizationInvitationsApi.md#deleteorganizationinvitation) | **Delete** /v1/organization_invitations/{id} | Delete Organization Invitation
*OrganizationInvitationsApi* | [**GetOrganizationInvitation**](docs/OrganizationInvitationsApi.md#getorganizationinvitation) | **Get** /v1/organization_invitations/{id} | Get Organization Invitation
*OrganizationInvitationsApi* | [**ListOrganizationInvitations**](docs/OrganizationInvitationsApi.md#listorganizationinvitations) | **Get** /v1/organization_invitations | List Organization Invitations
*OrganizationInvitationsApi* | [**ResendOrganizationInvitation**](docs/OrganizationInvitationsApi.md#resendorganizationinvitation) | **Post** /v1/organization_invitations/{id}/resend | Resend Organization Invitation
*OrganizationMembersApi* | [**ListOrganizationMembers**](docs/OrganizationMembersApi.md#listorganizationmembers) | **Get** /v1/organization_members | List organization members
*OrganizationMembersApi* | [**RemoveOrganizationMember**](docs/OrganizationMembersApi.md#removeorganizationmember) | **Delete** /v1/organization_members/{id} | Remove an organization member
*OrganizationQuotasApi* | [**GetQuotas**](docs/OrganizationQuotasApi.md#getquotas) | **Get** /v1/organizations/{organization_id}/quotas | 
*PaymentMethodsApi* | [**ConfirmPaymentAuthorization**](docs/PaymentMethodsApi.md#confirmpaymentauthorization) | **Post** /v1/payment_methods/{id}/confirm | Confirm payment authorization
*PaymentMethodsApi* | [**CreatePaymentAuthorization**](docs/PaymentMethodsApi.md#createpaymentauthorization) | **Post** /v1/payment_methods | Create payment authorization
*PaymentMethodsApi* | [**DeletePaymentMethod**](docs/PaymentMethodsApi.md#deletepaymentmethod) | **Delete** /v1/payment_methods/{id} | Delete payment method
*PaymentMethodsApi* | [**GetPaymentMethod**](docs/PaymentMethodsApi.md#getpaymentmethod) | **Get** /v1/payment_methods/{id} | Get payment method
*PaymentMethodsApi* | [**ListPaymentMethods**](docs/PaymentMethodsApi.md#listpaymentmethods) | **Get** /v1/payment_methods | List payment methods
*PersistentVolumesApi* | [**CreatePersistentVolume**](docs/PersistentVolumesApi.md#createpersistentvolume) | **Post** /v1/volumes | Create a PersistentVolume
*PersistentVolumesApi* | [**DeletePersistentVolume**](docs/PersistentVolumesApi.md#deletepersistentvolume) | **Delete** /v1/volumes/{id} | Delete a PersistentVolume
*PersistentVolumesApi* | [**GetPersistentVolume**](docs/PersistentVolumesApi.md#getpersistentvolume) | **Get** /v1/volumes/{id} | Get a PersistentVolume
*PersistentVolumesApi* | [**ListPersistentVolumeEvents**](docs/PersistentVolumesApi.md#listpersistentvolumeevents) | **Get** /v1/volume_events | List Persistent Volume events
*PersistentVolumesApi* | [**ListPersistentVolumes**](docs/PersistentVolumesApi.md#listpersistentvolumes) | **Get** /v1/volumes | List all PersistentVolumes
*PersistentVolumesApi* | [**UpdatePersistentVolume**](docs/PersistentVolumesApi.md#updatepersistentvolume) | **Post** /v1/volumes/{id} | Update a PersistentVolume
*PoolClaimsApi* | [**Claim**](docs/PoolClaimsApi.md#claim) | **Post** /v1/claim | Claim a sandbox from a service pool
*PoolClaimsApi* | [**GetClaim**](docs/PoolClaimsApi.md#getclaim) | **Get** /v1/claims/{claim_id} | Get a claim
*PoolClaimsApi* | [**ListClaim**](docs/PoolClaimsApi.md#listclaim) | **Get** /v1/service_pools/{pool_id}/claims | List claims of a service pool
*ProfileApi* | [**AcceptOrganizationInvitation**](docs/ProfileApi.md#acceptorganizationinvitation) | **Post** /v1/account/organization_invitations/{id}/accept | Accept Organization Invitation DEPRECATED: this has been replaced by WorkOS and will be dropped soon.
*ProfileApi* | [**ClearIdenfyVerificationResult**](docs/ProfileApi.md#clearidenfyverificationresult) | **Post** /v1/account/idenfy | ClearIdenfyVerificationResult marks the current result for idenfy as superseded
*ProfileApi* | [**DeclineOrganizationInvitation**](docs/ProfileApi.md#declineorganizationinvitation) | **Post** /v1/account/organization_invitations/{id}/decline | Decline Organization Invitation DEPRECATED: this has been replaced by WorkOS and will be dropped soon.
*ProfileApi* | [**GetCurrentOrganization**](docs/ProfileApi.md#getcurrentorganization) | **Get** /v1/account/organization | Get Current Organization
*ProfileApi* | [**GetCurrentUser**](docs/ProfileApi.md#getcurrentuser) | **Get** /v1/account/profile | Get Current User
*ProfileApi* | [**GetIdenfyToken**](docs/ProfileApi.md#getidenfytoken) | **Get** /v1/account/idenfy | Begin a session with iDenfy, emit an authToken
*ProfileApi* | [**GetOAuthOptions**](docs/ProfileApi.md#getoauthoptions) | **Get** /v1/account/oauth | Get OAuth Providers
*ProfileApi* | [**GetUserOrganizationInvitation**](docs/ProfileApi.md#getuserorganizationinvitation) | **Get** /v1/account/organization_invitations/{id} | Get User Organization Invitation DEPRECATED: this has been replaced by WorkOS and will be dropped soon.
*ProfileApi* | [**GetUserSettings**](docs/ProfileApi.md#getusersettings) | **Get** /v1/account/settings | 
*ProfileApi* | [**ListUserOrganizationInvitations**](docs/ProfileApi.md#listuserorganizationinvitations) | **Get** /v1/account/organization_invitations | List User Organization Invitations DEPRECATED: this has been replaced by WorkOS and will be dropped soon.
*ProfileApi* | [**ListUserOrganizations**](docs/ProfileApi.md#listuserorganizations) | **Get** /v1/account/organizations | List User Organizations
*ProfileApi* | [**LoginMethod**](docs/ProfileApi.md#loginmethod) | **Get** /v1/account/login_method | Get the login method for an email address DEPRECATED: this has been replaced by WorkOS and will be dropped soon.
*ProfileApi* | [**OAuthCallback**](docs/ProfileApi.md#oauthcallback) | **Post** /v1/account/oauth | Authenticate using OAuth
*ProfileApi* | [**ResendEmailValidation**](docs/ProfileApi.md#resendemailvalidation) | **Post** /v1/account/resend_validation | Resend Email Verification DEPRECATED: this has been replaced by WorkOS and will be dropped soon.
*ProfileApi* | [**ResetPassword**](docs/ProfileApi.md#resetpassword) | **Post** /v1/account/reset_password | Reset Password DEPRECATED: this has been replaced by WorkOS and will be dropped soon.
*ProfileApi* | [**Signup**](docs/ProfileApi.md#signup) | **Post** /v1/account/signup | Signup DEPRECATED: this has been replaced by WorkOS and will be dropped soon.
*ProfileApi* | [**UpdatePassword**](docs/ProfileApi.md#updatepassword) | **Post** /v1/account/update_password | Update Password DEPRECATED: this has been replaced by WorkOS and will be dropped soon.
*ProfileApi* | [**UpdateUser**](docs/ProfileApi.md#updateuser) | **Put** /v1/account/profile | Update User
*ProfileApi* | [**UpdateUser2**](docs/ProfileApi.md#updateuser2) | **Patch** /v1/account/profile | Update User
*ProfileApi* | [**UpdateUserSettings**](docs/ProfileApi.md#updateusersettings) | **Patch** /v1/account/settings | 
*ProfileApi* | [**UpdateUserV2**](docs/ProfileApi.md#updateuserv2) | **Put** /v2/account/profile | Update User V2
*ProfileApi* | [**UpdateUserV22**](docs/ProfileApi.md#updateuserv22) | **Patch** /v2/account/profile | Update User V2
*ProfileApi* | [**Validate**](docs/ProfileApi.md#validate) | **Post** /v1/account/validate/{id} | Validate DEPRECATED: this has been replaced by WorkOS and will be dropped soon.
*ProjectsApi* | [**CreateProject**](docs/ProjectsApi.md#createproject) | **Post** /v1/projects | Create project
*ProjectsApi* | [**DeleteProject**](docs/ProjectsApi.md#deleteproject) | **Delete** /v1/projects/{id} | Delete project
*ProjectsApi* | [**GetProject**](docs/ProjectsApi.md#getproject) | **Get** /v1/projects/{id} | Get project
*ProjectsApi* | [**ListProjects**](docs/ProjectsApi.md#listprojects) | **Get** /v1/projects | List projects
*ProjectsApi* | [**UpdateProject**](docs/ProjectsApi.md#updateproject) | **Put** /v1/projects/{id} | Update project
*ProjectsApi* | [**UpdateProject2**](docs/ProjectsApi.md#updateproject2) | **Patch** /v1/projects/{id} | Update project
*ProvisioningApi* | [**CreateStageAttempt**](docs/ProvisioningApi.md#createstageattempt) | **Post** /v1/provisioning/{deployment_id}/status/{stage}/{attempt} | Create an attempt for a stage
*ProvisioningApi* | [**DeclareStageProgress**](docs/ProvisioningApi.md#declarestageprogress) | **Patch** /v1/provisioning/{deployment_id}/status/{stage}/{attempt} | Declare stage progress
*ProvisioningApi* | [**DeclareStepProgress**](docs/ProvisioningApi.md#declarestepprogress) | **Patch** /v1/provisioning/{deployment_id}/status/{stage}/{attempt}/{step} | Declare step progress
*QuotasApi* | [**GetOrganizationQuotasUsage**](docs/QuotasApi.md#getorganizationquotasusage) | **Get** /v1/quotas/organizations/{organization_id}/usage | Return the organization&#39;s current quota usage alongside the plan&#39;s limits. Response is cached in Redis for 60s. Accept text/plain (or ?format&#x3D;prometheus) to receive the response rendered as Prometheus text exposition format (\&quot;koyeb_quota_&lt;x&gt;\&quot; for usage, \&quot;koyeb_quota_&lt;x&gt;_limit\&quot; for the plan limit) suitable for scraping into an external Prometheus.
*QuotasApi* | [**GetOrganizationWorkspaceQuotas**](docs/QuotasApi.md#getorganizationworkspacequotas) | **Get** /v1/quotas/organizations/{organization_id}/{workspace_id}/quotas | 
*QuotasApi* | [**ReviewOrganizationCapacity**](docs/QuotasApi.md#revieworganizationcapacity) | **Post** /v1/quotas/capacity | DEPRECATED: Review Organization Capacity
*RegionalDeploymentsApi* | [**GetRegionalDeployment**](docs/RegionalDeploymentsApi.md#getregionaldeployment) | **Get** /v1/regional_deployments/{id} | Get Regional Deployment
*RegionalDeploymentsApi* | [**ListRegionalDeploymentEvents**](docs/RegionalDeploymentsApi.md#listregionaldeploymentevents) | **Get** /v1/regional_deployment_events | List Regional Deployment events
*RegionalDeploymentsApi* | [**ListRegionalDeployments**](docs/RegionalDeploymentsApi.md#listregionaldeployments) | **Get** /v1/regional_deployments | List Regional Deployments
*RepositoriesApi* | [**ListBranches**](docs/RepositoriesApi.md#listbranches) | **Get** /v1/git/branches | List Branches
*RepositoriesApi* | [**ListRepositories**](docs/RepositoriesApi.md#listrepositories) | **Get** /v1/git/repositories | List Repositories
*RepositoriesApi* | [**ResyncOrganization**](docs/RepositoriesApi.md#resyncorganization) | **Post** /v1/git/sync/organization/{organization_id} | Resync Organization
*SearchApi* | [**Search**](docs/SearchApi.md#search) | **Get** /v1/search | Search
*SecretsApi* | [**CreateSecret**](docs/SecretsApi.md#createsecret) | **Post** /v1/secrets | Create Secret
*SecretsApi* | [**DeleteSecret**](docs/SecretsApi.md#deletesecret) | **Delete** /v1/secrets/{id} | Delete Secret
*SecretsApi* | [**GetSecret**](docs/SecretsApi.md#getsecret) | **Get** /v1/secrets/{id} | Get Secret
*SecretsApi* | [**ListSecrets**](docs/SecretsApi.md#listsecrets) | **Get** /v1/secrets | List Secrets
*SecretsApi* | [**RevealSecret**](docs/SecretsApi.md#revealsecret) | **Post** /v1/secrets/{id}/reveal | Reveal Secret
*SecretsApi* | [**UpdateSecret**](docs/SecretsApi.md#updatesecret) | **Put** /v1/secrets/{id} | Update Secret
*SecretsApi* | [**UpdateSecret2**](docs/SecretsApi.md#updatesecret2) | **Patch** /v1/secrets/{id} | Update Secret
*ServicePoolsApi* | [**CreateServicePool**](docs/ServicePoolsApi.md#createservicepool) | **Post** /v1/service_pools | Create a ServicePool
*ServicePoolsApi* | [**DeleteServicePool**](docs/ServicePoolsApi.md#deleteservicepool) | **Delete** /v1/service_pools/{id} | Delete a ServicePool
*ServicePoolsApi* | [**GetServicePool**](docs/ServicePoolsApi.md#getservicepool) | **Get** /v1/service_pools/{id} | Get a ServicePool
*ServicePoolsApi* | [**ListServicePools**](docs/ServicePoolsApi.md#listservicepools) | **Get** /v1/service_pools | List ServicePools
*ServicePoolsApi* | [**UpdateServicePool**](docs/ServicePoolsApi.md#updateservicepool) | **Put** /v1/service_pools/{id} | 
*ServiceViewsApi* | [**QueryServicesView**](docs/ServiceViewsApi.md#queryservicesview) | **Get** /v1/views/services | Query the Services view
*ServicesApi* | [**Autocomplete**](docs/ServicesApi.md#autocomplete) | **Post** /v1/services-autocomplete | Autocomplete definition
*ServicesApi* | [**CreateService**](docs/ServicesApi.md#createservice) | **Post** /v1/services | Create Service
*ServicesApi* | [**DeleteService**](docs/ServicesApi.md#deleteservice) | **Delete** /v1/services/{id} | Delete Service
*ServicesApi* | [**DeleteServiceScaling**](docs/ServicesApi.md#deleteservicescaling) | **Delete** /v1/services/{id}/scale | Delete Service Scaling
*ServicesApi* | [**GetService**](docs/ServicesApi.md#getservice) | **Get** /v1/services/{id} | Get Service
*ServicesApi* | [**GetServiceScaling**](docs/ServicesApi.md#getservicescaling) | **Get** /v1/services/{id}/scale | Get Service Scaling
*ServicesApi* | [**ListServiceEvents**](docs/ServicesApi.md#listserviceevents) | **Get** /v1/service_events | List Service events
*ServicesApi* | [**ListServices**](docs/ServicesApi.md#listservices) | **Get** /v1/services | List Services
*ServicesApi* | [**PauseService**](docs/ServicesApi.md#pauseservice) | **Post** /v1/services/{id}/pause | Pause Service
*ServicesApi* | [**ReDeploy**](docs/ServicesApi.md#redeploy) | **Post** /v1/services/{id}/redeploy | ReDeploy Service
*ServicesApi* | [**ResumeService**](docs/ServicesApi.md#resumeservice) | **Post** /v1/services/{id}/resume | Resume Service
*ServicesApi* | [**UpdateService**](docs/ServicesApi.md#updateservice) | **Put** /v1/services/{id} | Update Service
*ServicesApi* | [**UpdateService2**](docs/ServicesApi.md#updateservice2) | **Patch** /v1/services/{id} | Update Service
*ServicesApi* | [**UpdateServiceScaling**](docs/ServicesApi.md#updateservicescaling) | **Put** /v1/services/{id}/scale | Update Service Scaling
*SessionsApi* | [**Login**](docs/SessionsApi.md#login) | **Post** /v1/account/login | Login user DEPRECATED: this has been replaced by WorkOS and will be dropped soon.
*SessionsApi* | [**Logout**](docs/SessionsApi.md#logout) | **Delete** /v1/account/logout | Logout user DEPRECATED: this has been replaced by WorkOS and will be dropped soon.
*SessionsApi* | [**NewSession**](docs/SessionsApi.md#newsession) | **Post** /v1/account/session | New session
*SessionsApi* | [**RefreshToken**](docs/SessionsApi.md#refreshtoken) | **Put** /v1/account/refresh | Refresh token DEPRECATED: this has been replaced by WorkOS and will be dropped soon.
*SnapshotsApi* | [**CreateSnapshot**](docs/SnapshotsApi.md#createsnapshot) | **Post** /v1/snapshots | Create a Snapshot
*SnapshotsApi* | [**DeleteSnapshot**](docs/SnapshotsApi.md#deletesnapshot) | **Delete** /v1/snapshots/{id} | Delete a Snapshot
*SnapshotsApi* | [**GetSnapshot**](docs/SnapshotsApi.md#getsnapshot) | **Get** /v1/snapshots/{id} | Get a Snapshot
*SnapshotsApi* | [**ListSnapshots**](docs/SnapshotsApi.md#listsnapshots) | **Get** /v1/snapshots | List all Snapshots
*SnapshotsApi* | [**UpdateSnapshot**](docs/SnapshotsApi.md#updatesnapshot) | **Post** /v1/snapshots/{id} | Update a Snapshot
*SsoApi* | [**CannyAuth**](docs/SsoApi.md#cannyauth) | **Post** /v1/sso/canny | 
*SsoApi* | [**DiscourseAuth**](docs/SsoApi.md#discourseauth) | **Post** /v1/sso/discourse | 
*SubscriptionsApi* | [**GetSubscription**](docs/SubscriptionsApi.md#getsubscription) | **Get** /v1/subscriptions/{id} | Get Subscription
*SummaryApi* | [**GetOrganizationSummary**](docs/SummaryApi.md#getorganizationsummary) | **Get** /v1/organizations/{organization_id}/summary | Get organization usage summary
*UsagesApi* | [**GetOrganizationUsage**](docs/UsagesApi.md#getorganizationusage) | **Get** /v1/usages | Get organization usage
*UsagesApi* | [**GetOrganizationUsageDetails**](docs/UsagesApi.md#getorganizationusagedetails) | **Get** /v1/usages/details | Get organization usage details
*UsersApi* | [**DeleteUser**](docs/UsersApi.md#deleteuser) | **Delete** /v1/users/{id} | Delete user
*UsersApi* | [**DeleteUserV2**](docs/UsersApi.md#deleteuserv2) | **Delete** /v2/users/{id} | V2 Delete user


## Documentation For Models

 - [AcceptOrganizationInvitationReply](docs/AcceptOrganizationInvitationReply.md)
 - [Action](docs/Action.md)
 - [Activity](docs/Activity.md)
 - [ActivityList](docs/ActivityList.md)
 - [App](docs/App.md)
 - [AppEvent](docs/AppEvent.md)
 - [AppLifeCycle](docs/AppLifeCycle.md)
 - [AppListItem](docs/AppListItem.md)
 - [AppStatus](docs/AppStatus.md)
 - [AppUsage](docs/AppUsage.md)
 - [AppsSummary](docs/AppsSummary.md)
 - [Archive](docs/Archive.md)
 - [ArchiveDeploymentMetadata](docs/ArchiveDeploymentMetadata.md)
 - [ArchiveSource](docs/ArchiveSource.md)
 - [ArchiveStatus](docs/ArchiveStatus.md)
 - [AutoRelease](docs/AutoRelease.md)
 - [AutoReleaseGroup](docs/AutoReleaseGroup.md)
 - [AutocompleteReply](docs/AutocompleteReply.md)
 - [AutocompleteRequest](docs/AutocompleteRequest.md)
 - [AvailabilityLevel](docs/AvailabilityLevel.md)
 - [AzureContainerRegistryConfiguration](docs/AzureContainerRegistryConfiguration.md)
 - [BasicAuthPolicy](docs/BasicAuthPolicy.md)
 - [Budget](docs/Budget.md)
 - [BuildpackBuilder](docs/BuildpackBuilder.md)
 - [CannyAuthReply](docs/CannyAuthReply.md)
 - [CatalogGPUDetails](docs/CatalogGPUDetails.md)
 - [CatalogInstance](docs/CatalogInstance.md)
 - [CatalogInstanceListItem](docs/CatalogInstanceListItem.md)
 - [CatalogUsage](docs/CatalogUsage.md)
 - [CheckCouponReply](docs/CheckCouponReply.md)
 - [ClearIdenfyVerificationResultRequest](docs/ClearIdenfyVerificationResultRequest.md)
 - [ComposeReply](docs/ComposeReply.md)
 - [ConfigFile](docs/ConfigFile.md)
 - [ConfirmPaymentAuthorizationReply](docs/ConfirmPaymentAuthorizationReply.md)
 - [CreateAccessTokenReply](docs/CreateAccessTokenReply.md)
 - [CreateAccessTokenRequest](docs/CreateAccessTokenRequest.md)
 - [CreateAccountRequest](docs/CreateAccountRequest.md)
 - [CreateApp](docs/CreateApp.md)
 - [CreateAppReply](docs/CreateAppReply.md)
 - [CreateArchive](docs/CreateArchive.md)
 - [CreateArchiveReply](docs/CreateArchiveReply.md)
 - [CreateBudgetReply](docs/CreateBudgetReply.md)
 - [CreateCompose](docs/CreateCompose.md)
 - [CreateCredential](docs/CreateCredential.md)
 - [CreateCredentialReply](docs/CreateCredentialReply.md)
 - [CreateDomain](docs/CreateDomain.md)
 - [CreateDomainReply](docs/CreateDomainReply.md)
 - [CreateEndpointReply](docs/CreateEndpointReply.md)
 - [CreateEndpointRequest](docs/CreateEndpointRequest.md)
 - [CreateInstanceSnapshotReply](docs/CreateInstanceSnapshotReply.md)
 - [CreateInstanceSnapshotRequest](docs/CreateInstanceSnapshotRequest.md)
 - [CreateOrganizationInvitationReply](docs/CreateOrganizationInvitationReply.md)
 - [CreateOrganizationInvitationRequest](docs/CreateOrganizationInvitationRequest.md)
 - [CreateOrganizationReply](docs/CreateOrganizationReply.md)
 - [CreateOrganizationRequest](docs/CreateOrganizationRequest.md)
 - [CreatePaymentAuthorizationReply](docs/CreatePaymentAuthorizationReply.md)
 - [CreatePersistentVolumeReply](docs/CreatePersistentVolumeReply.md)
 - [CreatePersistentVolumeRequest](docs/CreatePersistentVolumeRequest.md)
 - [CreateProject](docs/CreateProject.md)
 - [CreateProjectReply](docs/CreateProjectReply.md)
 - [CreateSecret](docs/CreateSecret.md)
 - [CreateSecretReply](docs/CreateSecretReply.md)
 - [CreateService](docs/CreateService.md)
 - [CreateServicePool](docs/CreateServicePool.md)
 - [CreateServicePoolReply](docs/CreateServicePoolReply.md)
 - [CreateServiceReply](docs/CreateServiceReply.md)
 - [CreateSnapshotReply](docs/CreateSnapshotReply.md)
 - [CreateSnapshotRequest](docs/CreateSnapshotRequest.md)
 - [CreateStageAttemptRequest](docs/CreateStageAttemptRequest.md)
 - [Credential](docs/Credential.md)
 - [CredentialType](docs/CredentialType.md)
 - [DatabaseDeploymentMetadata](docs/DatabaseDeploymentMetadata.md)
 - [DatabaseRolePassword](docs/DatabaseRolePassword.md)
 - [DatabaseSource](docs/DatabaseSource.md)
 - [DatabaseUsage](docs/DatabaseUsage.md)
 - [DatabaseUsageDetails](docs/DatabaseUsageDetails.md)
 - [DatacenterListItem](docs/DatacenterListItem.md)
 - [DeactivateOrganizationReply](docs/DeactivateOrganizationReply.md)
 - [DeactivateOrganizationRequest](docs/DeactivateOrganizationRequest.md)
 - [DeclareStageProgressRequest](docs/DeclareStageProgressRequest.md)
 - [DeclareStepProgressRequest](docs/DeclareStepProgressRequest.md)
 - [DeclineOrganizationInvitationReply](docs/DeclineOrganizationInvitationReply.md)
 - [DeleteInstanceSnapshotReply](docs/DeleteInstanceSnapshotReply.md)
 - [DeleteOrganizationReply](docs/DeleteOrganizationReply.md)
 - [DeletePersistentVolumeReply](docs/DeletePersistentVolumeReply.md)
 - [DeleteSnapshotReply](docs/DeleteSnapshotReply.md)
 - [DeleteUserReply](docs/DeleteUserReply.md)
 - [Deployment](docs/Deployment.md)
 - [DeploymentDatabaseInfo](docs/DeploymentDatabaseInfo.md)
 - [DeploymentDefinition](docs/DeploymentDefinition.md)
 - [DeploymentDefinitionType](docs/DeploymentDefinitionType.md)
 - [DeploymentEnv](docs/DeploymentEnv.md)
 - [DeploymentEvent](docs/DeploymentEvent.md)
 - [DeploymentHealthCheck](docs/DeploymentHealthCheck.md)
 - [DeploymentImageVolume](docs/DeploymentImageVolume.md)
 - [DeploymentInstanceType](docs/DeploymentInstanceType.md)
 - [DeploymentListItem](docs/DeploymentListItem.md)
 - [DeploymentMesh](docs/DeploymentMesh.md)
 - [DeploymentMetadata](docs/DeploymentMetadata.md)
 - [DeploymentNeonPostgresDatabaseInfo](docs/DeploymentNeonPostgresDatabaseInfo.md)
 - [DeploymentNeonPostgresDatabaseInfoRole](docs/DeploymentNeonPostgresDatabaseInfoRole.md)
 - [DeploymentPort](docs/DeploymentPort.md)
 - [DeploymentProvisioningInfo](docs/DeploymentProvisioningInfo.md)
 - [DeploymentProvisioningInfoStage](docs/DeploymentProvisioningInfoStage.md)
 - [DeploymentProvisioningInfoStageBuildAttempt](docs/DeploymentProvisioningInfoStageBuildAttempt.md)
 - [DeploymentProvisioningInfoStageBuildAttemptBuildStep](docs/DeploymentProvisioningInfoStageBuildAttemptBuildStep.md)
 - [DeploymentProvisioningInfoStageStatus](docs/DeploymentProvisioningInfoStageStatus.md)
 - [DeploymentProxyPort](docs/DeploymentProxyPort.md)
 - [DeploymentProxyPortMetadata](docs/DeploymentProxyPortMetadata.md)
 - [DeploymentRole](docs/DeploymentRole.md)
 - [DeploymentRoute](docs/DeploymentRoute.md)
 - [DeploymentScaling](docs/DeploymentScaling.md)
 - [DeploymentScalingTarget](docs/DeploymentScalingTarget.md)
 - [DeploymentScalingTargetAverageCPU](docs/DeploymentScalingTargetAverageCPU.md)
 - [DeploymentScalingTargetAverageMem](docs/DeploymentScalingTargetAverageMem.md)
 - [DeploymentScalingTargetConcurrentRequests](docs/DeploymentScalingTargetConcurrentRequests.md)
 - [DeploymentScalingTargetRequestsPerSecond](docs/DeploymentScalingTargetRequestsPerSecond.md)
 - [DeploymentScalingTargetRequestsResponseTime](docs/DeploymentScalingTargetRequestsResponseTime.md)
 - [DeploymentScalingTargetSleepIdleDelay](docs/DeploymentScalingTargetSleepIdleDelay.md)
 - [DeploymentStatus](docs/DeploymentStatus.md)
 - [DeploymentStrategy](docs/DeploymentStrategy.md)
 - [DeploymentStrategyType](docs/DeploymentStrategyType.md)
 - [DeploymentVolume](docs/DeploymentVolume.md)
 - [DesiredDeployment](docs/DesiredDeployment.md)
 - [DesiredDeploymentGroup](docs/DesiredDeploymentGroup.md)
 - [DigitalOceanRegistryConfiguration](docs/DigitalOceanRegistryConfiguration.md)
 - [DiscourseAuthReply](docs/DiscourseAuthReply.md)
 - [DiscourseAuthRequest](docs/DiscourseAuthRequest.md)
 - [DockerBuilder](docs/DockerBuilder.md)
 - [DockerDeploymentMetadata](docs/DockerDeploymentMetadata.md)
 - [DockerHubRegistryConfiguration](docs/DockerHubRegistryConfiguration.md)
 - [DockerSource](docs/DockerSource.md)
 - [Domain](docs/Domain.md)
 - [DomainLoadBalancerKoyeb](docs/DomainLoadBalancerKoyeb.md)
 - [DomainLoadBalancerQuotas](docs/DomainLoadBalancerQuotas.md)
 - [DomainStatus](docs/DomainStatus.md)
 - [DomainType](docs/DomainType.md)
 - [DomainsSummary](docs/DomainsSummary.md)
 - [EgressPolicy](docs/EgressPolicy.md)
 - [EgressPolicyMode](docs/EgressPolicyMode.md)
 - [Endpoint](docs/Endpoint.md)
 - [EndpointEnv](docs/EndpointEnv.md)
 - [EndpointStatus](docs/EndpointStatus.md)
 - [Env](docs/Env.md)
 - [Error](docs/Error.md)
 - [ErrorField](docs/ErrorField.md)
 - [ErrorWithFields](docs/ErrorWithFields.md)
 - [ExecCommandIO](docs/ExecCommandIO.md)
 - [ExecCommandReply](docs/ExecCommandReply.md)
 - [ExecCommandRequestBody](docs/ExecCommandRequestBody.md)
 - [ExecCommandRequestIdType](docs/ExecCommandRequestIdType.md)
 - [ExecCommandRequestTerminalSize](docs/ExecCommandRequestTerminalSize.md)
 - [GCPContainerRegistryConfiguration](docs/GCPContainerRegistryConfiguration.md)
 - [GRPCHealthCheck](docs/GRPCHealthCheck.md)
 - [GetAppReply](docs/GetAppReply.md)
 - [GetArchiveReply](docs/GetArchiveReply.md)
 - [GetBudgetReply](docs/GetBudgetReply.md)
 - [GetCatalogInstanceReply](docs/GetCatalogInstanceReply.md)
 - [GetCredentialReply](docs/GetCredentialReply.md)
 - [GetDeploymentReply](docs/GetDeploymentReply.md)
 - [GetDeploymentScalingReply](docs/GetDeploymentScalingReply.md)
 - [GetDeploymentScalingReplyItem](docs/GetDeploymentScalingReplyItem.md)
 - [GetDomainReply](docs/GetDomainReply.md)
 - [GetEndpointReply](docs/GetEndpointReply.md)
 - [GetGithubInstallationReply](docs/GetGithubInstallationReply.md)
 - [GetIdenfyTokenReply](docs/GetIdenfyTokenReply.md)
 - [GetInstanceReply](docs/GetInstanceReply.md)
 - [GetInstanceSnapshotReply](docs/GetInstanceSnapshotReply.md)
 - [GetIntercomProfileReply](docs/GetIntercomProfileReply.md)
 - [GetMetricsReply](docs/GetMetricsReply.md)
 - [GetMetricsReplyMetric](docs/GetMetricsReplyMetric.md)
 - [GetModelReply](docs/GetModelReply.md)
 - [GetOAuthOptionsReply](docs/GetOAuthOptionsReply.md)
 - [GetOrganizationInvitationReply](docs/GetOrganizationInvitationReply.md)
 - [GetOrganizationQuotasUsageReply](docs/GetOrganizationQuotasUsageReply.md)
 - [GetOrganizationReply](docs/GetOrganizationReply.md)
 - [GetOrganizationSummaryReply](docs/GetOrganizationSummaryReply.md)
 - [GetOrganizationUsageDetailsReply](docs/GetOrganizationUsageDetailsReply.md)
 - [GetOrganizationUsageReply](docs/GetOrganizationUsageReply.md)
 - [GetPaymentMethodReply](docs/GetPaymentMethodReply.md)
 - [GetPersistentVolumeReply](docs/GetPersistentVolumeReply.md)
 - [GetPoolClaimReply](docs/GetPoolClaimReply.md)
 - [GetProjectReply](docs/GetProjectReply.md)
 - [GetQuotasReply](docs/GetQuotasReply.md)
 - [GetRegionReply](docs/GetRegionReply.md)
 - [GetRegionalDeploymentReply](docs/GetRegionalDeploymentReply.md)
 - [GetSecretReply](docs/GetSecretReply.md)
 - [GetServicePoolReply](docs/GetServicePoolReply.md)
 - [GetServiceReply](docs/GetServiceReply.md)
 - [GetServiceScalingReply](docs/GetServiceScalingReply.md)
 - [GetSnapshotReply](docs/GetSnapshotReply.md)
 - [GetSubscriptionReply](docs/GetSubscriptionReply.md)
 - [GetUserOrganizationInvitationReply](docs/GetUserOrganizationInvitationReply.md)
 - [GetUserSettingsReply](docs/GetUserSettingsReply.md)
 - [GitDeploymentMetadata](docs/GitDeploymentMetadata.md)
 - [GitEnvDeploymentMetadata](docs/GitEnvDeploymentMetadata.md)
 - [GitHubRegistryConfiguration](docs/GitHubRegistryConfiguration.md)
 - [GitLabRegistryConfiguration](docs/GitLabRegistryConfiguration.md)
 - [GitSource](docs/GitSource.md)
 - [GithubInstallationReply](docs/GithubInstallationReply.md)
 - [GithubInstallationRequest](docs/GithubInstallationRequest.md)
 - [GoogleProtobufAny](docs/GoogleProtobufAny.md)
 - [GoogleProtobufNullValue](docs/GoogleProtobufNullValue.md)
 - [GoogleRpcStatus](docs/GoogleRpcStatus.md)
 - [HTTPHeader](docs/HTTPHeader.md)
 - [HTTPHealthCheck](docs/HTTPHealthCheck.md)
 - [HasUnpaidInvoicesReply](docs/HasUnpaidInvoicesReply.md)
 - [Instance](docs/Instance.md)
 - [InstanceAvailability](docs/InstanceAvailability.md)
 - [InstanceEvent](docs/InstanceEvent.md)
 - [InstanceListItem](docs/InstanceListItem.md)
 - [InstanceSnapshot](docs/InstanceSnapshot.md)
 - [InstanceSnapshotEvent](docs/InstanceSnapshotEvent.md)
 - [InstanceSnapshotQuotas](docs/InstanceSnapshotQuotas.md)
 - [InstanceSnapshotStatus](docs/InstanceSnapshotStatus.md)
 - [InstanceSnapshotType](docs/InstanceSnapshotType.md)
 - [InstanceSnapshotTypeUsage](docs/InstanceSnapshotTypeUsage.md)
 - [InstanceStatus](docs/InstanceStatus.md)
 - [InstanceTypeUsage](docs/InstanceTypeUsage.md)
 - [InstanceUsage](docs/InstanceUsage.md)
 - [InstancesSummary](docs/InstancesSummary.md)
 - [InviteUserRequest](docs/InviteUserRequest.md)
 - [KgitproxyBranch](docs/KgitproxyBranch.md)
 - [KgitproxyGitHubRepository](docs/KgitproxyGitHubRepository.md)
 - [KgitproxyGithubInstallationStatus](docs/KgitproxyGithubInstallationStatus.md)
 - [KgitproxyIndexingStatus](docs/KgitproxyIndexingStatus.md)
 - [KgitproxyListBranchesReply](docs/KgitproxyListBranchesReply.md)
 - [KgitproxyListRepositoriesReply](docs/KgitproxyListRepositoriesReply.md)
 - [KgitproxyRepository](docs/KgitproxyRepository.md)
 - [KgitproxyRepositoryProvider](docs/KgitproxyRepositoryProvider.md)
 - [KmetaGetOrganizationWorkspaceQuotasReply](docs/KmetaGetOrganizationWorkspaceQuotasReply.md)
 - [KsearchApp](docs/KsearchApp.md)
 - [KsearchGlobalDeployment](docs/KsearchGlobalDeployment.md)
 - [KsearchInstance](docs/KsearchInstance.md)
 - [KsearchOrganization](docs/KsearchOrganization.md)
 - [KsearchRegionalDeployment](docs/KsearchRegionalDeployment.md)
 - [KsearchSearchReply](docs/KsearchSearchReply.md)
 - [KsearchService](docs/KsearchService.md)
 - [KsearchUser](docs/KsearchUser.md)
 - [LifecycleQuotas](docs/LifecycleQuotas.md)
 - [ListAppEventsReply](docs/ListAppEventsReply.md)
 - [ListAppsReply](docs/ListAppsReply.md)
 - [ListArchivesReply](docs/ListArchivesReply.md)
 - [ListCatalogInstancesReply](docs/ListCatalogInstancesReply.md)
 - [ListCredentialsReply](docs/ListCredentialsReply.md)
 - [ListDatacentersReply](docs/ListDatacentersReply.md)
 - [ListDeploymentEventsReply](docs/ListDeploymentEventsReply.md)
 - [ListDeploymentsReply](docs/ListDeploymentsReply.md)
 - [ListDomainsReply](docs/ListDomainsReply.md)
 - [ListEndpointsReply](docs/ListEndpointsReply.md)
 - [ListInstanceEventsReply](docs/ListInstanceEventsReply.md)
 - [ListInstanceSnapshotEventsReply](docs/ListInstanceSnapshotEventsReply.md)
 - [ListInstanceSnapshotsReply](docs/ListInstanceSnapshotsReply.md)
 - [ListInstancesReply](docs/ListInstancesReply.md)
 - [ListModelsReply](docs/ListModelsReply.md)
 - [ListOrganizationInvitationsReply](docs/ListOrganizationInvitationsReply.md)
 - [ListOrganizationMembersReply](docs/ListOrganizationMembersReply.md)
 - [ListPaymentMethodsReply](docs/ListPaymentMethodsReply.md)
 - [ListPersistentVolumeEventsReply](docs/ListPersistentVolumeEventsReply.md)
 - [ListPersistentVolumesReply](docs/ListPersistentVolumesReply.md)
 - [ListPoolClaimReply](docs/ListPoolClaimReply.md)
 - [ListProjectsReply](docs/ListProjectsReply.md)
 - [ListRegionalDeploymentEventsReply](docs/ListRegionalDeploymentEventsReply.md)
 - [ListRegionalDeploymentsReply](docs/ListRegionalDeploymentsReply.md)
 - [ListRegionsReply](docs/ListRegionsReply.md)
 - [ListSecretsReply](docs/ListSecretsReply.md)
 - [ListServiceEventsReply](docs/ListServiceEventsReply.md)
 - [ListServicePoolsReply](docs/ListServicePoolsReply.md)
 - [ListServicesReply](docs/ListServicesReply.md)
 - [ListSnapshotsReply](docs/ListSnapshotsReply.md)
 - [ListUsageReply](docs/ListUsageReply.md)
 - [ListUserOrganizationInvitationsReply](docs/ListUserOrganizationInvitationsReply.md)
 - [ListUserOrganizationsReply](docs/ListUserOrganizationsReply.md)
 - [LogEntry](docs/LogEntry.md)
 - [LoginMethodReply](docs/LoginMethodReply.md)
 - [LoginMethodReplyMethod](docs/LoginMethodReplyMethod.md)
 - [LoginReply](docs/LoginReply.md)
 - [LoginRequest](docs/LoginRequest.md)
 - [ManageReply](docs/ManageReply.md)
 - [ManualServiceScaling](docs/ManualServiceScaling.md)
 - [MembersSummary](docs/MembersSummary.md)
 - [Mesh](docs/Mesh.md)
 - [MeshScope](docs/MeshScope.md)
 - [MetricName](docs/MetricName.md)
 - [ModelCatalogFlavor](docs/ModelCatalogFlavor.md)
 - [ModelCatalogModel](docs/ModelCatalogModel.md)
 - [ModelSource](docs/ModelSource.md)
 - [NeonPostgresDatabase](docs/NeonPostgresDatabase.md)
 - [NeonPostgresDatabaseDeploymentMetadata](docs/NeonPostgresDatabaseDeploymentMetadata.md)
 - [NeonPostgresDatabaseNeonDatabase](docs/NeonPostgresDatabaseNeonDatabase.md)
 - [NeonPostgresDatabaseNeonRole](docs/NeonPostgresDatabaseNeonRole.md)
 - [NeonPostgresSummary](docs/NeonPostgresSummary.md)
 - [NetworkPolicy](docs/NetworkPolicy.md)
 - [NetworkPolicyDestination](docs/NetworkPolicyDestination.md)
 - [NextInvoiceReply](docs/NextInvoiceReply.md)
 - [NextInvoiceReplyDiscount](docs/NextInvoiceReplyDiscount.md)
 - [NextInvoiceReplyDiscountType](docs/NextInvoiceReplyDiscountType.md)
 - [NextInvoiceReplyLine](docs/NextInvoiceReplyLine.md)
 - [NextInvoiceReplyLinePeriod](docs/NextInvoiceReplyLinePeriod.md)
 - [NextInvoiceReplyLinePrice](docs/NextInvoiceReplyLinePrice.md)
 - [Notification](docs/Notification.md)
 - [NotificationList](docs/NotificationList.md)
 - [OAuthCallbackReply](docs/OAuthCallbackReply.md)
 - [OAuthCallbackRequest](docs/OAuthCallbackRequest.md)
 - [OAuthProvider](docs/OAuthProvider.md)
 - [Object](docs/Object.md)
 - [Organization](docs/Organization.md)
 - [OrganizationDeactivationReason](docs/OrganizationDeactivationReason.md)
 - [OrganizationDetailedStatus](docs/OrganizationDetailedStatus.md)
 - [OrganizationInvitation](docs/OrganizationInvitation.md)
 - [OrganizationInvitationStatus](docs/OrganizationInvitationStatus.md)
 - [OrganizationMember](docs/OrganizationMember.md)
 - [OrganizationMemberStatus](docs/OrganizationMemberStatus.md)
 - [OrganizationStatus](docs/OrganizationStatus.md)
 - [OrganizationSummary](docs/OrganizationSummary.md)
 - [PaymentMethod](docs/PaymentMethod.md)
 - [PaymentMethodStatus](docs/PaymentMethodStatus.md)
 - [PeriodUsage](docs/PeriodUsage.md)
 - [PersistentVolume](docs/PersistentVolume.md)
 - [PersistentVolumeBackingStore](docs/PersistentVolumeBackingStore.md)
 - [PersistentVolumeEvent](docs/PersistentVolumeEvent.md)
 - [PersistentVolumeQuotas](docs/PersistentVolumeQuotas.md)
 - [PersistentVolumeRegionUsage](docs/PersistentVolumeRegionUsage.md)
 - [PersistentVolumeStatus](docs/PersistentVolumeStatus.md)
 - [Plan](docs/Plan.md)
 - [PoolClaim](docs/PoolClaim.md)
 - [PoolClaimReply](docs/PoolClaimReply.md)
 - [PoolClaimRequest](docs/PoolClaimRequest.md)
 - [PoolClaimStatus](docs/PoolClaimStatus.md)
 - [Port](docs/Port.md)
 - [PrivateRegistryConfiguration](docs/PrivateRegistryConfiguration.md)
 - [Project](docs/Project.md)
 - [ProxyPortProtocol](docs/ProxyPortProtocol.md)
 - [PublicOrganization](docs/PublicOrganization.md)
 - [PublicUser](docs/PublicUser.md)
 - [QueryLogsReply](docs/QueryLogsReply.md)
 - [QueryLogsReplyPagination](docs/QueryLogsReplyPagination.md)
 - [QueryServicesViewFilters](docs/QueryServicesViewFilters.md)
 - [QueryServicesViewReply](docs/QueryServicesViewReply.md)
 - [QueryServicesViewSort](docs/QueryServicesViewSort.md)
 - [QueryServicesViewSortDirection](docs/QueryServicesViewSortDirection.md)
 - [QueryServicesViewSortField](docs/QueryServicesViewSortField.md)
 - [QuotaUsage](docs/QuotaUsage.md)
 - [Quotas](docs/Quotas.md)
 - [ReactivateOrganizationReply](docs/ReactivateOrganizationReply.md)
 - [RedeemCouponRequest](docs/RedeemCouponRequest.md)
 - [RedeployReply](docs/RedeployReply.md)
 - [RedeployRequestInfo](docs/RedeployRequestInfo.md)
 - [Region](docs/Region.md)
 - [RegionAvailability](docs/RegionAvailability.md)
 - [RegionListItem](docs/RegionListItem.md)
 - [RegionUsage](docs/RegionUsage.md)
 - [RegionalDeployment](docs/RegionalDeployment.md)
 - [RegionalDeploymentDefinition](docs/RegionalDeploymentDefinition.md)
 - [RegionalDeploymentDefinitionType](docs/RegionalDeploymentDefinitionType.md)
 - [RegionalDeploymentEvent](docs/RegionalDeploymentEvent.md)
 - [RegionalDeploymentListItem](docs/RegionalDeploymentListItem.md)
 - [RegionalDeploymentMesh](docs/RegionalDeploymentMesh.md)
 - [RegionalDeploymentMetadata](docs/RegionalDeploymentMetadata.md)
 - [RegionalDeploymentRole](docs/RegionalDeploymentRole.md)
 - [RegionalDeploymentStatus](docs/RegionalDeploymentStatus.md)
 - [RegionalDeploymentVolume](docs/RegionalDeploymentVolume.md)
 - [RemoveOrganizationMemberReply](docs/RemoveOrganizationMemberReply.md)
 - [ResendOrganizationInvitationReply](docs/ResendOrganizationInvitationReply.md)
 - [ResetPasswordRequest](docs/ResetPasswordRequest.md)
 - [RevealSecretReply](docs/RevealSecretReply.md)
 - [ReviewOrganizationCapacityReply](docs/ReviewOrganizationCapacityReply.md)
 - [ReviewOrganizationCapacityRequest](docs/ReviewOrganizationCapacityRequest.md)
 - [Route](docs/Route.md)
 - [Sample](docs/Sample.md)
 - [SandboxMetadata](docs/SandboxMetadata.md)
 - [ScaleToZeroQuotas](docs/ScaleToZeroQuotas.md)
 - [Scaling](docs/Scaling.md)
 - [Secret](docs/Secret.md)
 - [SecretType](docs/SecretType.md)
 - [SecretsSummary](docs/SecretsSummary.md)
 - [SecurityPolicies](docs/SecurityPolicies.md)
 - [Service](docs/Service.md)
 - [ServiceEvent](docs/ServiceEvent.md)
 - [ServiceLifeCycle](docs/ServiceLifeCycle.md)
 - [ServiceListItem](docs/ServiceListItem.md)
 - [ServicePool](docs/ServicePool.md)
 - [ServicePoolStatus](docs/ServicePoolStatus.md)
 - [ServiceState](docs/ServiceState.md)
 - [ServiceStatus](docs/ServiceStatus.md)
 - [ServiceSummary](docs/ServiceSummary.md)
 - [ServiceType](docs/ServiceType.md)
 - [ServiceUsage](docs/ServiceUsage.md)
 - [ServiceViewActiveDeployment](docs/ServiceViewActiveDeployment.md)
 - [ServiceViewActiveDeploymentState](docs/ServiceViewActiveDeploymentState.md)
 - [ServiceViewApp](docs/ServiceViewApp.md)
 - [ServiceViewFacet](docs/ServiceViewFacet.md)
 - [ServiceViewFacetKind](docs/ServiceViewFacetKind.md)
 - [ServiceViewFacetValue](docs/ServiceViewFacetValue.md)
 - [ServiceViewGroup](docs/ServiceViewGroup.md)
 - [ServiceViewGroupBy](docs/ServiceViewGroupBy.md)
 - [ServiceViewLatestDeployment](docs/ServiceViewLatestDeployment.md)
 - [ServiceViewLatestDeploymentState](docs/ServiceViewLatestDeploymentState.md)
 - [ServiceViewRow](docs/ServiceViewRow.md)
 - [ServiceViewSource](docs/ServiceViewSource.md)
 - [ServiceViewSourceType](docs/ServiceViewSourceType.md)
 - [Snapshot](docs/Snapshot.md)
 - [SnapshotStatus](docs/SnapshotStatus.md)
 - [SnapshotType](docs/SnapshotType.md)
 - [StreamResultOfExecCommandReply](docs/StreamResultOfExecCommandReply.md)
 - [StreamResultOfLogEntry](docs/StreamResultOfLogEntry.md)
 - [Subscription](docs/Subscription.md)
 - [SubscriptionPaymentFailure](docs/SubscriptionPaymentFailure.md)
 - [SubscriptionPaymentFailureStripeSDK](docs/SubscriptionPaymentFailureStripeSDK.md)
 - [SubscriptionStatus](docs/SubscriptionStatus.md)
 - [TCPHealthCheck](docs/TCPHealthCheck.md)
 - [Token](docs/Token.md)
 - [TriggerDeploymentMetadata](docs/TriggerDeploymentMetadata.md)
 - [TriggerDeploymentMetadataActorType](docs/TriggerDeploymentMetadataActorType.md)
 - [TriggerDeploymentMetadataTriggerType](docs/TriggerDeploymentMetadataTriggerType.md)
 - [TriggerGitDeploymentMetadata](docs/TriggerGitDeploymentMetadata.md)
 - [TriggerGitDeploymentMetadataProvider](docs/TriggerGitDeploymentMetadataProvider.md)
 - [UpdateApp](docs/UpdateApp.md)
 - [UpdateAppReply](docs/UpdateAppReply.md)
 - [UpdateBudgetReply](docs/UpdateBudgetReply.md)
 - [UpdateBudgetRequest](docs/UpdateBudgetRequest.md)
 - [UpdateCredentialReply](docs/UpdateCredentialReply.md)
 - [UpdateDomain](docs/UpdateDomain.md)
 - [UpdateDomainReply](docs/UpdateDomainReply.md)
 - [UpdateOrganizationDefaultProjectReply](docs/UpdateOrganizationDefaultProjectReply.md)
 - [UpdateOrganizationDefaultProjectRequest](docs/UpdateOrganizationDefaultProjectRequest.md)
 - [UpdateOrganizationNameReply](docs/UpdateOrganizationNameReply.md)
 - [UpdateOrganizationNameRequest](docs/UpdateOrganizationNameRequest.md)
 - [UpdateOrganizationPlanReply](docs/UpdateOrganizationPlanReply.md)
 - [UpdateOrganizationPlanRequest](docs/UpdateOrganizationPlanRequest.md)
 - [UpdateOrganizationReply](docs/UpdateOrganizationReply.md)
 - [UpdatePasswordRequest](docs/UpdatePasswordRequest.md)
 - [UpdatePersistentVolumeReply](docs/UpdatePersistentVolumeReply.md)
 - [UpdatePersistentVolumeRequest](docs/UpdatePersistentVolumeRequest.md)
 - [UpdateProjectReply](docs/UpdateProjectReply.md)
 - [UpdateSecretReply](docs/UpdateSecretReply.md)
 - [UpdateService](docs/UpdateService.md)
 - [UpdateServicePool](docs/UpdateServicePool.md)
 - [UpdateServicePoolReply](docs/UpdateServicePoolReply.md)
 - [UpdateServiceReply](docs/UpdateServiceReply.md)
 - [UpdateServiceScalingRequest](docs/UpdateServiceScalingRequest.md)
 - [UpdateSnapshotReply](docs/UpdateSnapshotReply.md)
 - [UpdateSnapshotRequest](docs/UpdateSnapshotRequest.md)
 - [UpdateUserRequestUserUpdateBody](docs/UpdateUserRequestUserUpdateBody.md)
 - [UpdateUserSettingsReply](docs/UpdateUserSettingsReply.md)
 - [UpdateUserSettingsRequest](docs/UpdateUserSettingsRequest.md)
 - [UpsertSignupQualificationReply](docs/UpsertSignupQualificationReply.md)
 - [UpsertSignupQualificationRequest](docs/UpsertSignupQualificationRequest.md)
 - [Usage](docs/Usage.md)
 - [UsageDetails](docs/UsageDetails.md)
 - [User](docs/User.md)
 - [UserFlags](docs/UserFlags.md)
 - [UserReply](docs/UserReply.md)
 - [UserRoleRole](docs/UserRoleRole.md)
 - [UserSettings](docs/UserSettings.md)
 - [VerifyDockerImageReply](docs/VerifyDockerImageReply.md)
 - [VerifyDockerImageReplyErrCode](docs/VerifyDockerImageReplyErrCode.md)


## Documentation For Authorization



### Bearer

- **Type**: API key
- **API key parameter name**: Authorization
- **Location**: HTTP header

Note, each API key must be added to a map of `map[string]APIKey` where the key is: Authorization and passed in as the auth context for each request.


## Documentation for Utility Methods

Due to the fact that model structure members are all pointers, this package contains
a number of utility functions to easily obtain pointers to values of basic types.
Each of these functions takes a value of the given basic type and returns a pointer to it:

* `PtrBool`
* `PtrInt`
* `PtrInt32`
* `PtrInt64`
* `PtrFloat`
* `PtrFloat32`
* `PtrFloat64`
* `PtrString`
* `PtrTime`

## Author



