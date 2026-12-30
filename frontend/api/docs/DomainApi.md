# DomainApi

All URIs are relative to *http://localhost*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**deleteDomain**](DomainApi.md#deletedomain) | **DELETE** /v1/domains/{domainId} | Delete domain |
| [**getServedDomain**](DomainApi.md#getserveddomain) | **GET** /v1/domains/by-name/{domain} | Look up a served domain |
| [**listDomains**](DomainApi.md#listdomains) | **GET** /v1/domains | List domains |
| [**postCreateDomain**](DomainApi.md#postcreatedomain) | **POST** /v1/domains | Add domain |



## deleteDomain

> deleteDomain(domainId)

Delete domain

Delete a domain no shelf is served on. Only its owner or an admin may delete it.

### Example

```ts
import {
  Configuration,
  DomainApi,
} from '';
import type { DeleteDomainRequest } from '';

async function example() {
  console.log("🚀 Testing  SDK...");
  const config = new Configuration({ 
    // Configure HTTP bearer authorization: bearer
    accessToken: "YOUR BEARER TOKEN",
  });
  const api = new DomainApi(config);

  const body = {
    // string
    domainId: domainId_example,
  } satisfies DeleteDomainRequest;

  try {
    const data = await api.deleteDomain(body);
    console.log(data);
  } catch (error) {
    console.error(error);
  }
}

// Run the test
example().catch(console.error);
```

### Parameters


| Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **domainId** | `string` |  | [Defaults to `undefined`] |

### Return type

`void` (Empty response body)

### Authorization

[bearer](../README.md#bearer)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/problem+json`


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **204** | No Content |  -  |
| **0** | Error |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


## getServedDomain

> ServedDomain getServedDomain(domain)

Look up a served domain

Answers 200 when this instance serves the domain for an account, 404 otherwise. The frontend uses it to tell a shelf domain from the instance itself. Requires no authentication.

### Example

```ts
import {
  Configuration,
  DomainApi,
} from '';
import type { GetServedDomainRequest } from '';

async function example() {
  console.log("🚀 Testing  SDK...");
  const api = new DomainApi();

  const body = {
    // string
    domain: domain_example,
  } satisfies GetServedDomainRequest;

  try {
    const data = await api.getServedDomain(body);
    console.log(data);
  } catch (error) {
    console.error(error);
  }
}

// Run the test
example().catch(console.error);
```

### Parameters


| Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **domain** | `string` |  | [Defaults to `undefined`] |

### Return type

[**ServedDomain**](ServedDomain.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`, `application/problem+json`


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |
| **0** | Error |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


## listDomains

> Array&lt;Domain&gt; listDomains()

List domains

List domains - the caller\&#39;s own, or every domain for an admin.

### Example

```ts
import {
  Configuration,
  DomainApi,
} from '';
import type { ListDomainsRequest } from '';

async function example() {
  console.log("🚀 Testing  SDK...");
  const config = new Configuration({ 
    // Configure HTTP bearer authorization: bearer
    accessToken: "YOUR BEARER TOKEN",
  });
  const api = new DomainApi(config);

  try {
    const data = await api.listDomains();
    console.log(data);
  } catch (error) {
    console.error(error);
  }
}

// Run the test
example().catch(console.error);
```

### Parameters

This endpoint does not need any parameter.

### Return type

[**Array&lt;Domain&gt;**](Domain.md)

### Authorization

[bearer](../README.md#bearer)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: `application/json`, `application/problem+json`


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **200** | OK |  -  |
| **0** | Error |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


## postCreateDomain

> Domain postCreateDomain(domainBase)

Add domain

Add a domain to the caller\&#39;s account.

### Example

```ts
import {
  Configuration,
  DomainApi,
} from '';
import type { PostCreateDomainRequest } from '';

async function example() {
  console.log("🚀 Testing  SDK...");
  const config = new Configuration({ 
    // Configure HTTP bearer authorization: bearer
    accessToken: "YOUR BEARER TOKEN",
  });
  const api = new DomainApi(config);

  const body = {
    // DomainBase
    domainBase: ...,
  } satisfies PostCreateDomainRequest;

  try {
    const data = await api.postCreateDomain(body);
    console.log(data);
  } catch (error) {
    console.error(error);
  }
}

// Run the test
example().catch(console.error);
```

### Parameters


| Name | Type | Description  | Notes |
|------------- | ------------- | ------------- | -------------|
| **domainBase** | [DomainBase](DomainBase.md) |  | |

### Return type

[**Domain**](Domain.md)

### Authorization

[bearer](../README.md#bearer)

### HTTP request headers

- **Content-Type**: `application/json`
- **Accept**: `application/json`, `application/problem+json`


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **201** | Created |  -  |
| **0** | Error |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)

