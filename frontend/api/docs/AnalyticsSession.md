
# AnalyticsSession


## Properties

Name | Type
------------ | -------------
`clicks` | [Array&lt;AnalyticsSessionClick&gt;](AnalyticsSessionClick.md)
`country` | string
`id` | string
`referrer` | string
`shelfId` | string
`startedAt` | number

## Example

```typescript
import type { AnalyticsSession } from ''

// TODO: Update the object below with actual values
const example = {
  "clicks": null,
  "country": null,
  "id": null,
  "referrer": null,
  "shelfId": null,
  "startedAt": null,
} satisfies AnalyticsSession

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as AnalyticsSession
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


