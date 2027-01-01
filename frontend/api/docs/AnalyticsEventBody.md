
# AnalyticsEventBody


## Properties

Name | Type
------------ | -------------
`$schema` | string
`linkId` | string
`referrer` | string
`shelfId` | string

## Example

```typescript
import type { AnalyticsEventBody } from ''

// TODO: Update the object below with actual values
const example = {
  "$schema": null,
  "linkId": null,
  "referrer": null,
  "shelfId": null,
} satisfies AnalyticsEventBody

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as AnalyticsEventBody
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


