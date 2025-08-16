import { defineStore } from 'pinia'
import { useAuthStore } from './auth'

// Resource management store for digital library content
export const useResourceStore = defineStore('resource', {
  state: () => ({
    resources: [],
    currentResource: null,
    isLoading: false,
    pagination: {
      page: 1,
      limit: 12,
      total: 0,
      totalPages: 0
    },
    filters: {}
  }),

  actions: {
    // Fetch paginated resources with filtering support
    async fetchResources(page = 1, filters = {}) {
      this.isLoading = true
      try {
        const config = useRuntimeConfig()
        const query = new URLSearchParams({
          page: page.toString(),
          limit: this.pagination.limit.toString(),
          ...filters
        })

        const { data } = await $fetch(`${config.public.apiBase}/resources?${query}`)
        
        // Backend response structure: data.resources and data.pagination
        this.resources = data.resources || []
        this.pagination = {
          ...this.pagination,
          page: data.pagination?.page || 1,
          total: data.pagination?.total || 0,
          totalPages: data.pagination?.totalPages || 1
        }
        this.filters = filters

        return { success: true }
      } catch (error) {
        console.error('Fetch resources error:', error)
        return { 
          success: false, 
          message: error.data?.message || 'Failed to fetch resources' 
        }
      } finally {
        this.isLoading = false
      }
    },

    // Fetch individual resource by ID
    async fetchResource(id) {
      this.isLoading = true
      try {
        const config = useRuntimeConfig()
        const { data } = await $fetch(`${config.public.apiBase}/resources/${id}`)
        
        this.currentResource = data
        return { success: true }
      } catch (error) {
        console.error('Fetch resource error:', error)
        return { 
          success: false, 
          message: error.data?.message || 'Failed to fetch resource' 
        }
      } finally {
        this.isLoading = false
      }
    },

    // Create new resource with authentication
    async createResource(resourceData) {
      this.isLoading = true
      try {
        const authStore = useAuthStore()
        const config = useRuntimeConfig()
        
        const { data } = await $fetch(`${config.public.apiBase}/resources`, {
          method: 'POST',
          headers: {
            Authorization: `Bearer ${authStore.token}`
          },
          body: resourceData
        })

        return { success: true, data }
      } catch (error) {
        console.error('Create resource error:', error)
        return { 
          success: false, 
          message: error.data?.message || 'Failed to create resource' 
        }
      } finally {
        this.isLoading = false
      }
    },

    // Update existing resource with authentication
    async updateResource(id, resourceData) {
      this.isLoading = true
      try {
        const authStore = useAuthStore()
        const config = useRuntimeConfig()
        
        const { data } = await $fetch(`${config.public.apiBase}/resources/${id}`, {
          method: 'PUT',
          headers: {
            Authorization: `Bearer ${authStore.token}`
          },
          body: resourceData
        })

        this.currentResource = data
        return { success: true, data }
      } catch (error) {
        console.error('Update resource error:', error)
        return { 
          success: false, 
          message: error.data?.message || 'Failed to update resource' 
        }
      } finally {
        this.isLoading = false
      }
    },

    // Delete resource with local state cleanup
    async deleteResource(id) {
      try {
        const authStore = useAuthStore()
        const config = useRuntimeConfig()
        
        await $fetch(`${config.public.apiBase}/resources/${id}`, {
          method: 'DELETE',
          headers: {
            Authorization: `Bearer ${authStore.token}`
          }
        })

        // Update local state by removing deleted resource
        this.resources = this.resources.filter(r => r.id !== id)
        
        return { success: true }
      } catch (error) {
        console.error('Delete resource error:', error)
        return { 
          success: false, 
          message: error.data?.message || 'Failed to delete resource' 
        }
      }
    },

    // Fetch resources by specific user
    async fetchUserResources(username) {
      this.isLoading = true
      try {
        const config = useRuntimeConfig()
        const { data } = await $fetch(`${config.public.apiBase}/resources/user/${username}`)
        
        this.resources = data || []
        return { success: true }
      } catch (error) {
        console.error('Fetch user resources error:', error)
        return { 
          success: false, 
          message: error.data?.message || 'Failed to fetch user resources' 
        }
      } finally {
        this.isLoading = false
      }
    }
  }
})
