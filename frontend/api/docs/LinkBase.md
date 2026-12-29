
# LinkBase


## Properties

Name | Type
------------ | -------------
`$schema` | string
`color` | string
`content` | string
`icon` | string
`link` | string
`sectionId` | string
`spacer` | [Spacer](Spacer.md)
`title` | string
`type` | string

## Example

```typescript
import type { LinkBase } from ''

// TODO: Update the object below with actual values
const example = {
  "$schema": null,
  "color": null,
  "content": null,
  "icon": null,
  "link": null,
  "sectionId": null,
  "spacer": null,
  "title": null,
  "type": null,
} satisfies LinkBase

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as LinkBase
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


