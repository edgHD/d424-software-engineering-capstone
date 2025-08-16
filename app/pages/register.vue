<template>
  <div class="container py-4">
    <div class="row justify-content-center">
      <div class="col-md-6">
        <div class="card neo-glow">
          <div class="card-header text-center">
            <h2 class="card-title mb-0 neo-text-glow">
              <i class="bi bi-person-plus-fill me-2"></i>
              REGISTER
            </h2>
          </div>
          <div class="card-body">
            
            <div v-if="error" class="alert alert-danger" role="alert">
              <i class="bi bi-exclamation-triangle-fill me-2"></i>
              {{ error }}
            </div>
            
            <div v-if="success" class="alert alert-success" role="alert">
              <i class="bi bi-check-circle-fill me-2"></i>
              {{ success }}
            </div>
            
            <form @submit.prevent="handleRegister">
              <div class="mb-3">
                <label for="username" class="form-label">
                  <i class="bi bi-person-fill me-1"></i>USERNAME
                </label>
                <input 
                  v-model="form.username"
                  type="text" 
                  class="form-control" 
                  id="username"
                  placeholder="Choose your username"
                  required
                  minlength="3"
                  maxlength="50"
                >
                <div class="form-text">
                  <i class="bi bi-info-circle me-1"></i>
                  3-50 characters, letters, numbers, and underscores only
                </div>
              </div>
              
              <div class="mb-3">
                <label for="email" class="form-label">
                  <i class="bi bi-envelope-fill me-1"></i>EMAIL
                </label>
                <input 
                  v-model="form.email"
                  type="email" 
                  class="form-control" 
                  id="email"
                  placeholder="Enter your email address"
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
                  placeholder="Create a strong password"
                  required
                  minlength="6"
                >
                <div class="form-text">
                  <i class="bi bi-info-circle me-1"></i>
                  At least 6 characters
                </div>
              </div>
              
              <div class="mb-3">
                <label for="confirmPassword" class="form-label">
                  <i class="bi bi-shield-check me-1"></i>CONFIRM PASSWORD
                </label>
                <input 
                  v-model="form.confirmPassword"
                  type="password" 
                  class="form-control" 
                  id="confirmPassword"
                  placeholder="Confirm your password"
                  required
                >
              </div>
              
              <div class="d-grid">
                <button 
                  type="submit" 
                  class="btn btn-primary neo-glow"
                  :disabled="authStore.isLoading || !isFormValid"
                >
                  <span v-if="authStore.isLoading" class="spinner-border spinner-border-sm me-2"></span>
                  <i class="bi bi-rocket-takeoff-fill me-2" v-if="!authStore.isLoading"></i>
                  REGISTER NOW
                </button>
              </div>
            </form>
            
            <div class="text-center mt-3">
              <p class="text-muted">
                Already have an account? 
                <NuxtLink to="/login" class="text-decoration-none" style="color: var(--neo-cyan);">
                  <i class="bi bi-box-arrow-in-right me-1"></i>
                  Login Here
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
  email: '',
  password: '',
  confirmPassword: ''
})

const error = ref('')
const success = ref('')

const isFormValid = computed(() => {
  return form.value.username.length >= 3 &&
         form.value.email.includes('@') &&
         form.value.password.length >= 6 &&
         form.value.password === form.value.confirmPassword
})

const handleRegister = async () => {
  error.value = ''
  success.value = ''
  
  if (form.value.password !== form.value.confirmPassword) {
    error.value = 'Passwords do not match'
    return
  }
  
  const { confirmPassword, ...userData } = form.value
  const result = await authStore.register(userData)
  
  if (result.success) {
    success.value = 'Registration successful! You can now login.'
    form.value = {
      username: '',
      email: '',
      password: '',
      confirmPassword: ''
    }
    
    // Auto-redirect to login page after successful registration
    setTimeout(() => {
      navigateTo('/login')
    }, 2000)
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
  title: 'Register - NeoLibreRead'
})
</script>
