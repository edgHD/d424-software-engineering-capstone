<template>
  <div class="container py-4">
    <div class="row">
      <div class="col-md-4">
        <div class="card">
          <div class="card-body text-center">
            <div class="mb-3">
              <i class="bi bi-person-circle display-1 text-primary"></i>
            </div>
            <h4>{{ authStore.user?.username }}</h4>
            <p class="text-muted">{{ authStore.user?.email }}</p>
            <span class="badge bg-primary">{{ authStore.user?.role }}</span>
            
            <div class="mt-4 d-flex gap-2 flex-column">
              <button 
                @click="showChangePasswordModal = true" 
                class="btn btn-outline-primary btn-sm"
              >
                <i class="bi bi-key"></i> Change Password
              </button>
              <button 
                @click="showDeleteModal = true" 
                class="btn btn-outline-danger btn-sm"
              >
                <i class="bi bi-trash"></i> Delete Account
              </button>
            </div>
          </div>
        </div>
      </div>
      
      <div class="col-md-8">
        <div class="card">
          <div class="card-header">
            <h5 class="mb-0">My Resources ({{ resources.length }})</h5>
          </div>
          <div class="card-body">
            <div v-if="resourceStore.isLoading" class="text-center py-4">
              <div class="spinner-border text-primary" role="status">
                <span class="visually-hidden">Loading...</span>
              </div>
            </div>
            
            <div v-else-if="resources.length === 0" class="text-center py-4">
              <i class="bi bi-file-earmark display-1 text-muted"></i>
              <h5 class="text-muted mt-3">No resources uploaded yet</h5>
              <NuxtLink to="/upload" class="btn btn-primary">Upload First Resource</NuxtLink>
            </div>
            
            <div v-else class="row">
              <div 
                v-for="resource in resources" 
                :key="resource.id"
                class="col-lg-6 mb-3"
              >
                <ResourceCard 
                  :resource="resource" 
                  @delete="handleDelete"
                />
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
    
    <!-- Change Password Modal -->
    <div 
      class="modal fade" 
      :class="{ show: showChangePasswordModal }" 
      :style="{ display: showChangePasswordModal ? 'block' : 'none' }"
      tabindex="-1"
    >
      <div class="modal-dialog">
        <div class="modal-content">
          <div class="modal-header">
            <h5 class="modal-title">
              <i class="bi bi-key"></i> Change Password
            </h5>
            <button 
              type="button" 
              class="btn-close" 
              @click="showChangePasswordModal = false"
            ></button>
          </div>
          <div class="modal-body">
            <form @submit.prevent="handleChangePassword">
              <div class="mb-3">
                <label for="currentPassword" class="form-label">Current Password *</label>
                <input 
                  id="currentPassword"
                  v-model="changePasswordForm.currentPassword"
                  type="password" 
                  class="form-control"
                  required
                  placeholder="Enter your current password"
                >
              </div>
              
              <div class="mb-3">
                <label for="newPassword" class="form-label">New Password *</label>
                <input 
                  id="newPassword"
                  v-model="changePasswordForm.newPassword"
                  type="password" 
                  class="form-control"
                  required
                  minlength="6"
                  placeholder="Enter new password (min 6 characters)"
                >
                <div class="form-text">
                  Password must be at least 6 characters long
                </div>
              </div>

              <div class="mb-3">
                <label for="confirmPassword" class="form-label">Confirm New Password *</label>
                <input 
                  id="confirmPassword"
                  v-model="changePasswordForm.confirmPassword"
                  type="password" 
                  class="form-control"
                  required
                  placeholder="Confirm your new password"
                  :class="{ 
                    'is-invalid': changePasswordForm.confirmPassword && 
                                  changePasswordForm.newPassword !== changePasswordForm.confirmPassword 
                  }"
                >
                <div 
                  v-if="changePasswordForm.confirmPassword && changePasswordForm.newPassword !== changePasswordForm.confirmPassword"
                  class="invalid-feedback"
                >
                  Passwords do not match
                </div>
              </div>
            </form>
          </div>
          <div class="modal-footer">
            <button 
              type="button" 
              class="btn btn-secondary" 
              @click="showChangePasswordModal = false"
            >
              Cancel
            </button>
            <button 
              type="button" 
              class="btn btn-primary"
              @click="handleChangePassword"
              :disabled="!isChangePasswordValid"
            >
              <i class="bi bi-check"></i> Change Password
            </button>
          </div>
        </div>
      </div>
    </div>
    <div 
      v-if="showChangePasswordModal" 
      class="modal-backdrop fade show"
      @click="showChangePasswordModal = false"
    ></div>
    
    <!-- Delete Account Modal -->
    <div 
      class="modal fade" 
      :class="{ show: showDeleteModal }" 
      :style="{ display: showDeleteModal ? 'block' : 'none' }"
      tabindex="-1"
    >
      <div class="modal-dialog">
        <div class="modal-content">
          <div class="modal-header">
            <h5 class="modal-title">Delete Account</h5>
            <button 
              type="button" 
              class="btn-close" 
              @click="showDeleteModal = false"
            ></button>
          </div>
          <div class="modal-body">
            <div class="alert alert-warning">
              <strong>Warning!</strong> This action cannot be undone.
            </div>
            <p>Are you sure you want to delete your account? This will:</p>
            <ul>
              <li>Permanently delete your account</li>
              <li>Delete all your uploaded resources</li>
              <li>Remove all associated data</li>
            </ul>
            <p>Type your username to confirm: <strong>{{ authStore.user?.username }}</strong></p>
            <input 
              v-model="deleteConfirmation"
              type="text" 
              class="form-control" 
              placeholder="Enter your username"
            >
          </div>
          <div class="modal-footer">
            <button 
              type="button" 
              class="btn btn-secondary" 
              @click="showDeleteModal = false"
            >
              Cancel
            </button>
            <button 
              type="button" 
              class="btn btn-danger"
              :disabled="deleteConfirmation !== authStore.user?.username"
              @click="handleDeleteAccount"
            >
              Delete Account
            </button>
          </div>
        </div>
      </div>
    </div>
    <div 
      v-if="showDeleteModal" 
      class="modal-backdrop fade show"
      @click="showDeleteModal = false"
    ></div>
  </div>
</template>

<script setup>
import { useAuthStore } from '~/stores/auth'
import { useResourceStore } from '~/stores/resource'

definePageMeta({
  middleware: 'auth'
})

const authStore = useAuthStore()
const resourceStore = useResourceStore()

const resources = ref([])
const showDeleteModal = ref(false)
const showChangePasswordModal = ref(false)
const deleteConfirmation = ref('')

const changePasswordForm = ref({
  currentPassword: '',
  newPassword: '',
  confirmPassword: ''
})

const isChangePasswordValid = computed(() => {
  return changePasswordForm.value.currentPassword.trim() &&
         changePasswordForm.value.newPassword.trim().length >= 6 &&
         changePasswordForm.value.newPassword === changePasswordForm.value.confirmPassword
})

const fetchUserResources = async () => {
  if (authStore.user?.username) {
    const result = await resourceStore.fetchUserResources(authStore.user.username)
    if (result.success) {
      resources.value = resourceStore.resources
    }
  }
}

const handleDelete = async (resourceId) => {
  if (confirm('Are you sure you want to delete this resource?')) {
    const result = await resourceStore.deleteResource(resourceId)
    if (result.success) {
      await fetchUserResources()
    } else {
      alert(result.message)
    }
  }
}

const handleDeleteAccount = async () => {
  const result = await authStore.deleteAccount()
  if (result.success) {
    alert('Account deleted successfully')
    await navigateTo('/')
  } else {
    alert(result.message)
  }
  showDeleteModal.value = false
  deleteConfirmation.value = ''
}

const handleChangePassword = async () => {
  try {
    const config = useRuntimeConfig()
    await $fetch(`${config.public.apiBase}/users/me/password`, {
      method: 'PUT',
      headers: {
        Authorization: `Bearer ${authStore.token}`
      },
      body: {
        currentPassword: changePasswordForm.value.currentPassword,
        newPassword: changePasswordForm.value.newPassword
      }
    })
    
    alert('Password changed successfully')
    showChangePasswordModal.value = false
    changePasswordForm.value = {
      currentPassword: '',
      newPassword: '',
      confirmPassword: ''
    }
  } catch (err) {
    console.error('Change password error:', err)
    if (err.status === 401) {
      alert('Current password is incorrect')
    } else {
      alert('Failed to change password')
    }
  }
}

onMounted(async () => {
  await authStore.initializeAuth()
  if (!authStore.isAuthenticated) {
    await navigateTo('/login')
    return
  }
  await fetchUserResources()
})

useHead({
  title: 'Profile - NeoLibreRead'
})
</script>
