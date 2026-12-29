
# Domain


## Properties

Name | Type
------------ | -------------
`$schema` | string
`id` | string
`name` | string
`status` | [DomainStatus](DomainStatus.md)
`userId` | string

## Example

```typescript
import type { Domain } from ''

// TODO: Update the object below with actual values
const example = {
  "$schema": null,
  "id": null,
  "name": null,
  "status": null,
  "userId": null,
} satisfies Domain

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as Domain
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


