
# PublicShelf


## Properties

Name | Type
------------ | -------------
`$schema` | string
`analyticsEnabled` | boolean
`description` | string
`faviconUrl` | string
`footerCustomText` | string
`footerEnabled` | boolean
`icon` | string
`id` | string
`logoUrl` | string
`noIndex` | boolean
`path` | string
`socialInFooter` | boolean
`socialInHeader` | boolean
`socialLinks` | { [key: string]: string; }
`theme` | { [key: string]: string; }
`title` | string

## Example

```typescript
import type { PublicShelf } from ''

// TODO: Update the object below with actual values
const example = {
  "$schema": null,
  "analyticsEnabled": null,
  "description": null,
  "faviconUrl": null,
  "footerCustomText": null,
  "footerEnabled": null,
  "icon": null,
  "id": null,
  "logoUrl": null,
  "noIndex": null,
  "path": null,
  "socialInFooter": null,
  "socialInHeader": null,
  "socialLinks": null,
  "theme": null,
  "title": null,
} satisfies PublicShelf

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as PublicShelf
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


