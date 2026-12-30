
# AnalyticsReport


## Properties

Name | Type
------------ | -------------
`$schema` | string
`clicks` | number
`clicksUnavailable` | boolean
`countries` | [Array&lt;AnalyticsCount&gt;](AnalyticsCount.md)
`days` | [Array&lt;AnalyticsDay&gt;](AnalyticsDay.md)
`from` | string
`links` | [Array&lt;AnalyticsLinkTotal&gt;](AnalyticsLinkTotal.md)
`referrers` | [Array&lt;AnalyticsCount&gt;](AnalyticsCount.md)
`sessions` | [Array&lt;AnalyticsSession&gt;](AnalyticsSession.md)
`shelves` | [Array&lt;AnalyticsShelf&gt;](AnalyticsShelf.md)
`source` | string
`to` | string
`views` | number
`visitors` | number

## Example

```typescript
import type { AnalyticsReport } from ''

// TODO: Update the object below with actual values
const example = {
  "$schema": null,
  "clicks": null,
  "clicksUnavailable": null,
  "countries": null,
  "days": null,
  "from": null,
  "links": null,
  "referrers": null,
  "sessions": null,
  "shelves": null,
  "source": null,
  "to": null,
  "views": null,
  "visitors": null,
} satisfies AnalyticsReport

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as AnalyticsReport
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


