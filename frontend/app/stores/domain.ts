import type { Domain } from '~~/api'

export const useDomainStore = defineStore('domainStore', {
  state: () => ({
    domains: [] as Domain[],
    loaded: false
  }),

  actions: {
    async fetch(): Promise<void> {
      const api = useApi()
      this.domains = (await api.domain.listDomains()) ?? []
      this.loaded = true
    },

    async create(name: string): Promise<Domain> {
      const api = useApi()
      const created = await api.domain.postCreateDomain({ domainBase: { name } })
      await this.fetch()
      return created
    },

    async remove(domainId: string): Promise<void> {
      const api = useApi()
      await api.domain.deleteDomain({ domainId })
      await this.fetch()
    }
  }
})
