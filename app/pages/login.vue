<template>
  <div class="container py-4">
    <div class="row justify-content-center">
      <div class="col-md-6">
        <div class="card neo-glow">
          <div class="card-header text-center">
            <h2 class="card-title mb-0 neo-text-glow">
              <i class="bi bi-person-lock me-2"></i>
              LOGIN
            </h2>
          </div>
          <div class="card-body">
            
            <div v-if="error" class="alert alert-danger" role="alert">
              <i class="bi bi-exclamation-triangle-fill me-2"></i>
              {{ error }}
            </div>
            
            <form @submit.prevent="handleLogin">
              <div class="mb-3">
                <label for="username" class="form-label">
                  <i class="bi bi-person-fill me-1"></i>USERNAME
                </label>
                <input 
                  v-model="form.username"
                  type="text" 
                  class="form-control" 
                  id="username"
                  placeholder="Enter your username"
                  required
                >
              </div>
              
              <div class="mb-3">
                <label for="password" class="form-label">
                  <i class="bi bi-shield-lock-fill me-1"></i>PASSWORD
                </label>
                <input 
                  v-model="form.password"
                  type="password" 
                  class="form-control" 
                  id="password"
                  placeholder="Enter your password"
                  required
                >
              </div>
              
              <div class="d-grid">
                <button 
                  type="submit" 
                  class="btn btn-primary neo-glow"
                  :disabled="authStore.isLoading"
                >
                  <span v-if="authStore.isLoading" class="spinner-border spinner-border-sm me-2"></span>
                  <i class="bi bi-box-arrow-in-right me-2" v-if="!authStore.isLoading"></i>
                  LOG IN NOW
                </button>
              </div>
            </form>
            
            <div class="text-center mt-3">
              <p class="text-muted">
                Don't have an account? 
                <NuxtLink to="/register" class="text-decoration-none" style="color: var(--neo-cyan);">
                  <i class="bi bi-person-plus-fill me-1"></i>
                  Register Here
                </NuxtLink>
              </p>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { useAuthStore } from '~/stores/auth'

const authStore = useAuthStore()

const form = ref({
  username: '',
  password: ''
})

const error = ref('')

const handleLogin = async () => {
  error.value = ''
  
  const result = await authStore.login(form.value)
  
  if (result.success) {
    await navigateTo('/')
  } else {
    error.value = result.message
  }
}

// Initialize authentication and redirect if already logged in
onMounted(async () => {
  await authStore.initializeAuth()
  if (authStore.isAuthenticated) {
    await navigateTo('/')
  }
})

useHead({
  title: 'Login - NeoLibreRead'
})
</script>
