import { defineStore } from 'pinia'

// Authentication store for user management and JWT token handling
export const useAuthStore = defineStore('auth', {
  state: () => ({
    user: null,
    token: null,
    isLoading: false
  }),

  getters: {
    // Authentication status checks
    isAuthenticated: (state) => !!state.token,
    isAdmin: (state) => state.user?.role === 'admin',
    isUser: (state) => state.user?.role === 'user'
  },

  actions: {
    // User login with credential validation
    async login(credentials) {
      this.isLoading = true
      try {
        const config = useRuntimeConfig()
        const { data } = await $fetch(`${config.public.apiBase}/auth/login`, {
          method: 'POST',
          body: credentials
        })

        this.token = data.token
        this.user = data.user

        // Store authentication state in localStorage
        if (process.client) {
          localStorage.setItem('auth_token', data.token)
          localStorage.setItem('auth_user', JSON.stringify(data.user))
        }

        return { success: true }
      } catch (error) {
        console.error('Login error:', error)
        return { 
          success: false, 
          message: error.data?.message || 'Login failed' 
        }
      } finally {
        this.isLoading = false
      }
    },

    // User registration handling
    async register(userData) {
      this.isLoading = true
      try {
        const config = useRuntimeConfig()
        const { data } = await $fetch(`${config.public.apiBase}/auth/register`, {
          method: 'POST',
          body: userData
        })

        return { success: true, message: 'Registration successful' }
      } catch (error) {
        console.error('Registration error:', error)
        return { 
          success: false, 
          message: error.data?.message || 'Registration failed' 
        }
      } finally {
        this.isLoading = false
      }
    },

    // User logout and session cleanup
    async logout() {
      this.user = null
      this.token = null

      if (process.client) {
        localStorage.removeItem('auth_token')
        localStorage.removeItem('auth_user')
      }
    },

    // Initialize authentication state from localStorage
    async initializeAuth() {
      if (process.client) {
        const token = localStorage.getItem('auth_token')
        const user = localStorage.getItem('auth_user')

        if (token && user) {
          this.token = token
          this.user = JSON.parse(user)
        }
      }
    },

    // User account deletion with cleanup
    async deleteAccount() {
      try {
        const config = useRuntimeConfig()
        await $fetch(`${config.public.apiBase}/users/me`, {
          method: 'DELETE',
          headers: {
            Authorization: `Bearer ${this.token}`
          }
        })

        await this.logout()
        return { success: true }
      } catch (error) {
        console.error('Delete account error:', error)
        return { 
          success: false, 
          message: error.data?.message || 'Failed to delete account' 
        }
      }
    }
  }
})
