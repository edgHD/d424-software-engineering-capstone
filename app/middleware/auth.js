import { useAuthStore } from '~/stores/auth'

// Authentication middleware for protected routes
export default defineNuxtRouteMiddleware((to, from) => {
  const authStore = useAuthStore()
  
  // Initialize authentication state from localStorage on client
  if (process.client) {
    authStore.initializeAuth()
  }
  
  // Redirect unauthenticated users to login
  if (!authStore.isAuthenticated) {
    return navigateTo('/login')
  }
})
