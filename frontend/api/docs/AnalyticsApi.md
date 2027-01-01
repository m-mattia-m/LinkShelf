# AnalyticsApi

All URIs are relative to *http://localhost*

| Method | HTTP request | Description |
|------------- | ------------- | -------------|
| [**getAnalyticsReport**](AnalyticsApi.md#getanalyticsreport) | **GET** /v1/analytics | Get analytics |
| [**postAnalyticsEvent**](AnalyticsApi.md#postanalyticsevent) | **POST** /v1/analytics/events | Record a visit or link click |



## getAnalyticsReport

> AnalyticsReport getAnalyticsReport(days, shelfId)

Get analytics

Visits and link clicks of one shelf or of all of your own. Responds 404 while there is no dashboard.

### Example

```ts
import {
  Configuration,
  AnalyticsApi,
} from '';
import type { GetAnalyticsReportRequest } from '';

async function example() {
  console.log("🚀 Testing  SDK...");
  const config = new Configuration({ 
    // Configure HTTP bearer authorization: bearer
    accessToken: "YOUR BEARER TOKEN",
  });
  const api = new AnalyticsApi(config);

  const body = {
    // number (optional)
    days: 789,
    // string | Only this shelf. Without it, all of your own shelves. (optional)
    shelfId: shelfId_example,
  } satisfies GetAnalyticsReportRequest;

  try {
    const data = await api.getAnalyticsReport(body);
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
| **days** | `number` |  | [Optional] [Defaults to `30`] |
| **shelfId** | `string` | Only this shelf. Without it, all of your own shelves. | [Optional] [Defaults to `undefined`] |

### Return type

[**AnalyticsReport**](AnalyticsReport.md)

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


## postAnalyticsEvent

> postAnalyticsEvent(analyticsEventBody)

Record a visit or link click

Called by the public shelf page while analytics are enabled. Requires no authentication. Always answers 204, also for events which are not counted.

### Example

```ts
import {
  Configuration,
  AnalyticsApi,
} from '';
import type { PostAnalyticsEventRequest } from '';

async function example() {
  console.log("🚀 Testing  SDK...");
  const api = new AnalyticsApi();

  const body = {
    // AnalyticsEventBody
    analyticsEventBody: ...,
  } satisfies PostAnalyticsEventRequest;

  try {
    const data = await api.postAnalyticsEvent(body);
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
| **analyticsEventBody** | [AnalyticsEventBody](AnalyticsEventBody.md) |  | |

### Return type

`void` (Empty response body)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: `application/json`
- **Accept**: `application/problem+json`


### HTTP response details
| Status code | Description | Response headers |
|-------------|-------------|------------------|
| **204** | No Content |  -  |
| **0** | Error |  -  |

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)

