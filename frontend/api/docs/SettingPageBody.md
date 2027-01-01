
# SettingPageBody


## Properties

Name | Type
------------ | -------------
`$schema` | string
`about` | string
`aboutShow` | boolean
`analyticsDashboard` | string
`contact` | string
`contactShow` | boolean
`dnsCname` | string
`dnsIpv4` | string
`dnsIpv6` | string
`emailVerificationEnabled` | boolean
`imprint` | string
`imprintShow` | boolean
`localAuthEnabled` | boolean
`oidcEnabled` | boolean
`passwordResetEnabled` | boolean
`privacyPolicy` | string
`privacyPolicyShow` | boolean
`redirectToDashboard` | boolean
`registrationEnabled` | boolean
`sidebarLinks` | [Array&lt;SidebarLink&gt;](SidebarLink.md)
`termsOfUse` | string
`termsOfUseShow` | boolean
`upgradeUrl` | string
`userBasedPaths` | boolean

## Example

```typescript
import type { SettingPageBody } from ''

// TODO: Update the object below with actual values
const example = {
  "$schema": null,
  "about": null,
  "aboutShow": null,
  "analyticsDashboard": null,
  "contact": null,
  "contactShow": null,
  "dnsCname": null,
  "dnsIpv4": null,
  "dnsIpv6": null,
  "emailVerificationEnabled": null,
  "imprint": null,
  "imprintShow": null,
  "localAuthEnabled": null,
  "oidcEnabled": null,
  "passwordResetEnabled": null,
  "privacyPolicy": null,
  "privacyPolicyShow": null,
  "redirectToDashboard": null,
  "registrationEnabled": null,
  "sidebarLinks": null,
  "termsOfUse": null,
  "termsOfUseShow": null,
  "upgradeUrl": null,
  "userBasedPaths": null,
} satisfies SettingPageBody

console.log(example)

// Convert the instance to a JSON string
const exampleJSON: string = JSON.stringify(example)
console.log(exampleJSON)

// Parse the JSON string back to an object
const exampleParsed = JSON.parse(exampleJSON) as SettingPageBody
console.log(exampleParsed)
```

[[Back to top]](#) [[Back to API list]](../README.md#api-endpoints) [[Back to Model list]](../README.md#models) [[Back to README]](../README.md)


