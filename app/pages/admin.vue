<template>
  <div class="container py-4">
    <div class="row">
      <div class="col-12">
        <h2 class="mb-4 neo-text-glow">
          <i class="bi bi-shield-lock-fill me-3"></i>
          ADMIN CONTROL PANEL
        </h2>
      </div>
    </div>
    
    <!-- Users Management -->
    <div class="row">
      <div class="col-12">
        <div class="card neo-glow">
          <div class="card-header">
            <h5 class="mb-0 neo-text-glow">
              <i class="bi bi-people-fill me-2"></i>
              USER MANAGEMENT
            </h5>
          </div>
          <div class="card-body">
            <div v-if="usersLoading" class="text-center py-4">
              <div class="spinner-border text-primary" role="status">
                <span class="visually-hidden">Loading...</span>
              </div>
            </div>
            
            <div v-else-if="users.length === 0" class="text-center py-4">
              <i class="bi bi-people display-1 text-muted"></i>
              <h5 class="text-muted mt-3">NO USERS DETECTED</h5>
            </div>
            
            <div v-else class="table-responsive">
              <table class="table table-dark table-hover">
                <thead>
                  <tr>
                    <th style="color: var(--neo-cyan); text-transform: uppercase; letter-spacing: 1px;">
                      <i class="bi bi-person-badge me-1"></i>USERNAME
                    </th>
                    <th style="color: var(--neo-cyan); text-transform: uppercase; letter-spacing: 1px;">
                      <i class="bi bi-envelope me-1"></i>EMAIL
                    </th>
                    <th style="color: var(--neo-cyan); text-transform: uppercase; letter-spacing: 1px;">
                      <i class="bi bi-shield me-1"></i>ROLE
                    </th>
                    <th style="color: var(--neo-cyan); text-transform: uppercase; letter-spacing: 1px;">
                      <i class="bi bi-database me-1"></i>RESOURCES
                    </th>
                    <th style="color: var(--neo-cyan); text-transform: uppercase; letter-spacing: 1px;">
                      <i class="bi bi-calendar me-1"></i>JOINED
                    </th>
                    <th style="color: var(--neo-cyan); text-transform: uppercase; letter-spacing: 1px;">
                      <i class="bi bi-gear me-1"></i>ACTIONS
                    </th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="user in users" :key="user.id">
                    <td>
                      <strong style="color: var(--neo-text-primary);">{{ user.username }}</strong>
                      <span v-if="user.username === authStore.user?.username" class="badge bg-primary ms-2 neo-glow">
                        <i class="bi bi-star-fill me-1"></i>YOU
                      </span>
                    </td>
                    <td>{{ user.email }}</td>
                    <td>
                      <select 
                        v-model="user.role" 
                        class="form-select form-select-sm"
                        @change="updateUserRole(user.id, user.role)"
                        :disabled="user.username === authStore.user?.username"
                        style="text-transform: uppercase; letter-spacing: 1px;"
                      >
                        <option value="user">USER</option>
                        <option value="admin">ADMIN</option>
                      </select>
                    </td>
                    <td>
                      <span class="badge bg-secondary neo-glow" style="font-size: 0.9em;">
                        <i class="bi bi-file-earmark me-1"></i>{{ user.resourcesCount || 0 }}
                      </span>
                    </td>
                    <td style="color: var(--neo-green);">{{ formatDate(user.createdAt) }}</td>
                    <td>
                      <div class="d-flex gap-1">
                        <button 
                          @click="editUser(user)" 
                          class="btn btn-sm btn-outline-primary neo-glow"
                          title="Edit User"
                        >
                          <i class="bi bi-gear-fill"></i>
                        </button>
                        <button 
                          @click="viewUserResources(user.username)" 
                          class="btn btn-sm btn-outline-info neo-glow"
                          title="View Resources"
                        >
                          <i class="bi bi-database-fill"></i>
                        </button>
                        <button 
                          v-if="user.username !== authStore.user?.username"
                          @click="resetUserPassword(user.id, user.username)" 
                          class="btn btn-sm btn-outline-warning neo-glow"
                          title="Reset Password"
                        >
                          <i class="bi bi-key-fill"></i>
                        </button>
                        <button 
                          v-if="user.username !== authStore.user?.username"
                          @click="deleteUser(user.id, user.username)" 
                          class="btn btn-sm btn-outline-danger neo-glow"
                          title="Delete User & Resources"
                        >
                          <i class="bi bi-trash3-fill"></i>
                        </button>
                      </div>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>
      </div>
    </div>
    
    <!-- User Resources Modal -->
    <div 
      class="modal fade" 
      :class="{ show: showResourcesModal }" 
      :style="{ display: showResourcesModal ? 'block' : 'none' }"
      tabindex="-1"
    >
      <div class="modal-dialog modal-lg">
        <div class="modal-content">
          <div class="modal-header">
            <h5 class="modal-title neo-text-glow">
              <i class="bi bi-database-fill me-2"></i>
              RESOURCES BY {{ selectedUser?.username }}
            </h5>
            <button 
              type="button" 
              class="btn-close" 
              @click="showResourcesModal = false"
            ></button>
          </div>
          <div class="modal-body">
            <div v-if="userResourcesLoading" class="text-center py-4">
              <div class="spinner-border text-primary" role="status">
                <span class="visually-hidden">Loading...</span>
              </div>
            </div>
            
            <div v-else-if="userResources.length === 0" class="text-center py-4">
              <i class="bi bi-file-earmark display-1 text-muted"></i>
              <h5 class="text-muted mt-3">NO RESOURCES DETECTED</h5>
            </div>
            
            <div v-else class="table-responsive">
              <table class="table table-dark table-sm">
                <thead>
                  <tr>
                    <th style="color: var(--neo-cyan); text-transform: uppercase; letter-spacing: 1px;">
                      <i class="bi bi-file-text me-1"></i>TITLE
                    </th>
                    <th style="color: var(--neo-cyan); text-transform: uppercase; letter-spacing: 1px;">
                      <i class="bi bi-file-earmark me-1"></i>TYPE
                    </th>
                    <th style="color: var(--neo-cyan); text-transform: uppercase; letter-spacing: 1px;">
                      <i class="bi bi-calendar-upload me-1"></i>UPLOADED
                    </th>
                    <th style="color: var(--neo-cyan); text-transform: uppercase; letter-spacing: 1px;">
                      <i class="bi bi-gear me-1"></i>ACTIONS
                    </th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="resource in userResources" :key="resource.id">
                    <td style="color: var(--neo-text-primary); font-weight: 600;">{{ resource.title }}</td>
                    <td>
                      <span class="badge neo-glow" :class="resource.type === 'EPUB' ? 'bg-success' : 'bg-info'">
                        <i :class="resource.type === 'EPUB' ? 'bi-book-fill' : 'bi-file-earmark-pdf-fill'" class="me-1"></i>
                        {{ resource.type }}
                      </span>
                    </td>
                    <td style="color: var(--neo-green);">{{ formatDate(resource.createdAt) }}</td>
                    <td>
                      <div class="d-flex gap-1">
                        <NuxtLink 
                          :to="`/resources/${resource.id}`" 
                          class="btn btn-sm btn-outline-primary neo-glow"
                          @click="showResourcesModal = false"
                        >
                          <i class="bi bi-eye-fill me-1"></i>VIEW
                        </NuxtLink>
                        <button 
                          @click="deleteResourceFromModal(resource.id)" 
                          class="btn btn-sm btn-outline-danger neo-glow"
                        >
                          <i class="bi bi-trash3-fill me-1"></i>DELETE
                        </button>
                      </div>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
          <div class="modal-footer">
            <button 
              type="button" 
              class="btn btn-secondary neo-glow" 
              @click="showResourcesModal = false"
            >
              <i class="bi bi-x-circle me-1"></i>CLOSE
            </button>
          </div>
        </div>
      </div>
    </div>
    <div 
      v-if="showResourcesModal" 
      class="modal-backdrop fade show"
      @click="showResourcesModal = false"
    ></div>

    <!-- Edit User Modal -->
    <div 
      class="modal fade" 
      :class="{ show: showEditModal }" 
      :style="{ display: showEditModal ? 'block' : 'none' }"
      tabindex="-1"
    >
      <div class="modal-dialog">
        <div class="modal-content">
          <div class="modal-header">
            <h5 class="modal-title neo-text-glow">
              <i class="bi bi-person-gear me-2"></i>
              EDIT USER PROFILE
            </h5>
            <button 
              type="button" 
              class="btn-close" 
              @click="showEditModal = false"
            ></button>
          </div>
          <div class="modal-body">
            <form @submit.prevent="updateUser">
              <div class="mb-3">
                <label for="editUsername" class="form-label">
                  <i class="bi bi-person-badge me-1"></i>USERNAME *
                </label>
                <input 
                  id="editUsername"
                  v-model="editForm.username"
                  type="text" 
                  class="form-control"
                  placeholder="Enter username"
                  required
                  :disabled="editForm.originalUsername === authStore.user?.username"
                >
                <div class="form-text">
                  <span v-if="editForm.originalUsername === authStore.user?.username" class="text-warning">
                    <i class="bi bi-exclamation-triangle me-1"></i> SYSTEM PROTECTION: Cannot modify own username
                  </span>
                </div>
              </div>
              
              <div class="mb-3">
                <label for="editEmail" class="form-label">
                  <i class="bi bi-envelope-at me-1"></i>EMAIL *
                </label>
                <input 
                  id="editEmail"
                  v-model="editForm.email"
                  type="email" 
                  class="form-control"
                  placeholder="Enter email address"
                  required
                >
              </div>

              <div class="mb-3">
                <label for="editRole" class="form-label">
                  <i class="bi bi-shield-check me-1"></i>ROLE
                </label>
                <select 
                  id="editRole"
                  v-model="editForm.role" 
                  class="form-select"
                  :disabled="editForm.originalUsername === authStore.user?.username"
                  style="text-transform: uppercase; letter-spacing: 1px;"
                >
                  <option value="user">USER</option>
                  <option value="admin">ADMIN</option>
                </select>
                <div class="form-text">
                  <span v-if="editForm.originalUsername === authStore.user?.username" class="text-warning">
                    <i class="bi bi-exclamation-triangle me-1"></i> SYSTEM PROTECTION: Cannot modify own role
                  </span>
                </div>
              </div>
            </form>
          </div>
          <div class="modal-footer">
            <button 
              type="button" 
              class="btn btn-secondary neo-glow" 
              @click="showEditModal = false"
            >
              <i class="bi bi-x-circle me-1"></i>CANCEL
            </button>
            <button 
              type="button" 
              class="btn btn-primary neo-glow"
              @click="updateUser"
              :disabled="!isEditFormValid"
            >
              <i class="bi bi-check-circle me-1"></i>SAVE CHANGES
            </button>
          </div>
        </div>
      </div>
    </div>
    <div 
      v-if="showEditModal" 
      class="modal-backdrop fade show"
      @click="showEditModal = false"
    ></div>

    <!-- Password Reset Modal -->
    <div 
      class="modal fade" 
      :class="{ show: showPasswordModal }" 
      :style="{ display: showPasswordModal ? 'block' : 'none' }"
      tabindex="-1"
    >
      <div class="modal-dialog">
        <div class="modal-content">
          <div class="modal-header">
            <h5 class="modal-title neo-text-glow">
              <i class="bi bi-key-fill text-warning me-2"></i>
              PASSWORD RESET SUCCESSFUL
            </h5>
            <button 
              type="button" 
              class="btn-close" 
              @click="showPasswordModal = false"
            ></button>
          </div>
          <div class="modal-body">
            <div class="alert alert-success neo-glow" role="alert">
              <i class="bi bi-check-circle-fill me-2"></i>
              Password has been reset for user: {{ passwordResetData.username }}
            </div>
            
            <div class="alert alert-warning neo-glow" role="alert">
              <i class="bi bi-shield-exclamation me-2"></i>
              <strong>IMPORTANT:</strong> Share this password securely with the user. They will be required to change it on first login.
            </div>
            
            <div class="mb-3">
              <label class="form-label fw-bold text-uppercase letter-spacing-1">
                <i class="bi bi-shield-lock me-1"></i>TEMPORARY PASSWORD:
              </label>
              <div class="input-group">
                <input 
                  type="text" 
                  class="form-control font-monospace neo-glow"
                  :value="passwordResetData.temporaryPassword"
                  readonly
                  style="background: linear-gradient(135deg, var(--neo-darker) 0%, var(--neo-grey) 100%); 
                         color: var(--neo-cyan); 
                         font-size: 1.1em; 
                         letter-spacing: 2px; 
                         text-align: center;
                         font-weight: bold;
                         border: 1px solid var(--neo-cyan);"
                >
                <button 
                  class="btn btn-outline-primary neo-glow" 
                  type="button"
                  @click="copyPassword"
                  title="Copy to clipboard"
                >
                  <i class="bi bi-clipboard-fill me-1"></i>
                  COPY
                </button>
              </div>
              <small class="form-text text-muted">
                <i class="bi bi-info-circle me-1"></i>
                Click the copy button to copy the password to your clipboard.
              </small>
            </div>
            
            <div class="p-3 rounded neo-glow" style="background: linear-gradient(135deg, var(--neo-darker) 0%, var(--neo-grey) 100%); border: 1px solid var(--neo-light-grey);">
              <h6 class="mb-2 neo-text-glow">
                <i class="bi bi-list-check me-2"></i>
                NEXT STEPS:
              </h6>
              <ul class="mb-0 small" style="color: var(--neo-text-secondary);">
                <li><i class="bi bi-arrow-right me-1"></i>Share this temporary password with the user through a secure channel</li>
                <li><i class="bi bi-arrow-right me-1"></i>The user should log in with their username and this temporary password</li>
                <li><i class="bi bi-arrow-right me-1"></i>They will be prompted to set a new password on first login</li>
                <li><i class="bi bi-arrow-right me-1"></i>This temporary password will expire after first use</li>
              </ul>
            </div>
          </div>
          <div class="modal-footer">
            <button 
              type="button" 
              class="btn btn-outline-primary neo-glow" 
              @click="copyPassword"
            >
              <i class="bi bi-clipboard-fill me-1"></i>COPY PASSWORD
            </button>
            <button 
              type="button" 
              class="btn btn-primary neo-glow" 
              @click="showPasswordModal = false"
            >
              <i class="bi bi-check-circle-fill me-1"></i>DONE
            </button>
          </div>
        </div>
      </div>
    </div>
    <div 
      v-if="showPasswordModal" 
      class="modal-backdrop fade show"
      @click="showPasswordModal = false"
    ></div>
  </div>
</template>

<script setup>
import { useAuthStore } from '~/stores/auth'

definePageMeta({
  middleware: 'auth'
})

const authStore = useAuthStore()

const users = ref([])
const userResources = ref([])
const selectedUser = ref(null)
const usersLoading = ref(false)
const userResourcesLoading = ref(false)
const showResourcesModal = ref(false)
const showEditModal = ref(false)
const showPasswordModal = ref(false)

const editForm = ref({
  id: '',
  username: '',
  email: '',
  role: '',
  originalUsername: ''
})

const passwordResetData = ref({
  username: '',
  temporaryPassword: ''
})

const isEditFormValid = computed(() => {
  return editForm.value.username.trim() && 
         editForm.value.email.trim() && 
         editForm.value.email.includes('@')
})

const fetchUsers = async () => {
  usersLoading.value = true
  try {
    const config = useRuntimeConfig()
    const { data } = await $fetch(`${config.public.apiBase}/admin/users`, {
      headers: {
        Authorization: `Bearer ${authStore.token}`
      }
    })
    
    users.value = data || []
  } catch (err) {
    console.error('Fetch users error:', err)
    alert('Failed to fetch users')
  } finally {
    usersLoading.value = false
  }
}

const updateUserRole = async (userId, newRole) => {
  try {
    const config = useRuntimeConfig()
    await $fetch(`${config.public.apiBase}/admin/users/${userId}/role`, {
      method: 'PUT',
      headers: {
        Authorization: `Bearer ${authStore.token}`
      },
      body: { role: newRole }
    })
    
    // Sync role change with local state
    const user = users.value.find(u => u.id === userId)
    if (user) {
      user.role = newRole
    }
  } catch (err) {
    console.error('Update user role error:', err)
    alert('Failed to update user role')
    // Refresh users list on error
    await fetchUsers()
  }
}

const editUser = (user) => {
  editForm.value = {
    id: user.id,
    username: user.username,
    email: user.email,
    role: user.role,
    originalUsername: user.username
  }
  showEditModal.value = true
}

const updateUser = async () => {
  try {
    const config = useRuntimeConfig()
    await $fetch(`${config.public.apiBase}/admin/users/${editForm.value.id}`, {
      method: 'PUT',
      headers: {
        Authorization: `Bearer ${authStore.token}`
      },
      body: {
        username: editForm.value.username,
        email: editForm.value.email,
        role: editForm.value.role
      }
    })
    
    // Sync updated user data with local state
    const userIndex = users.value.findIndex(u => u.id === editForm.value.id)
    if (userIndex !== -1) {
      users.value[userIndex] = {
        ...users.value[userIndex],
        username: editForm.value.username,
        email: editForm.value.email,
        role: editForm.value.role
      }
    }
    
    showEditModal.value = false
    alert('User updated successfully')
  } catch (err) {
    console.error('Update user error:', err)
    if (err.status === 409) {
      alert('Username or email already exists')
    } else {
      alert('Failed to update user')
    }
  }
}

const resetUserPassword = async (userId, username) => {
  if (confirm(`Are you sure you want to reset the password for user "${username}"? A new temporary password will be generated.`)) {
    try {
      const config = useRuntimeConfig()
      const response = await $fetch(`${config.public.apiBase}/admin/users/${userId}/reset-password`, {
        method: 'POST',
        headers: {
          Authorization: `Bearer ${authStore.token}`
        }
      })
      
      if (response.data?.temporaryPassword) {
        passwordResetData.value = {
          username: username,
          temporaryPassword: response.data.temporaryPassword
        }
        showPasswordModal.value = true
      } else {
        alert('Password reset successfully. The user will receive reset instructions via email.')
      }
    } catch (err) {
      console.error('Reset password error:', err)
      alert('Failed to reset password')
    }
  }
}

// Password copy functionality with clipboard API
const copyPassword = async () => {
  try {
    const passwordToCopy = passwordResetData.value.temporaryPassword.trim()
    await navigator.clipboard.writeText(passwordToCopy)
    alert('Password copied to clipboard!')
  } catch (err) {
    console.error('Failed to copy password:', err)
    // Fallback method for older browsers
    const textArea = document.createElement('textarea')
    textArea.value = passwordResetData.value.temporaryPassword.trim()
    textArea.style.position = 'fixed'
    textArea.style.left = '-999999px'
    textArea.style.top = '-999999px'
    document.body.appendChild(textArea)
    textArea.focus()
    textArea.select()
    document.execCommand('copy')
    document.body.removeChild(textArea)
    alert('Password copied to clipboard!')
  }
}

// User deletion with resource count confirmation
const deleteUser = async (userId, username) => {
  const user = users.value.find(u => u.id === userId)
  const resourceCount = user?.resourcesCount || 0
  
  let confirmMessage = `Are you sure you want to delete user "${username}"?`
  if (resourceCount > 0) {
    confirmMessage += `\n\nThis will also permanently delete ${resourceCount} resource(s) uploaded by this user.`
  }
  confirmMessage += '\n\nThis action cannot be undone.'
  
  if (confirm(confirmMessage)) {
    try {
      const config = useRuntimeConfig()
      await $fetch(`${config.public.apiBase}/admin/users/${userId}`, {
        method: 'DELETE',
        headers: {
          Authorization: `Bearer ${authStore.token}`
        }
      })
      
      // Update local users list after deletion
      users.value = users.value.filter(u => u.id !== userId)
      
      if (resourceCount > 0) {
        alert(`User "${username}" and ${resourceCount} resource(s) deleted successfully`)
      } else {
        alert(`User "${username}" deleted successfully`)
      }
    } catch (err) {
      console.error('Delete user error:', err)
      alert('Failed to delete user')
    }
  }
}

const viewUserResources = async (username) => {
  selectedUser.value = { username }
  userResourcesLoading.value = true
  showResourcesModal.value = true
  
  try {
    const config = useRuntimeConfig()
    const { data } = await $fetch(`${config.public.apiBase}/admin/users/${username}/resources`, {
      headers: {
        Authorization: `Bearer ${authStore.token}`
      }
    })
    
    userResources.value = data || []
  } catch (err) {
    console.error('Fetch user resources error:', err)
    alert('Failed to fetch user resources')
  } finally {
    userResourcesLoading.value = false
  }
}

const deleteResourceFromModal = async (resourceId) => {
  if (confirm('Are you sure you want to delete this resource?')) {
    try {
      const config = useRuntimeConfig()
      await $fetch(`${config.public.apiBase}/resources/${resourceId}`, {
        method: 'DELETE',
        headers: {
          Authorization: `Bearer ${authStore.token}`
        }
      })
      
      // Update local resource list and user stats
      userResources.value = userResources.value.filter(r => r.id !== resourceId)
      
      const user = users.value.find(u => u.username === selectedUser.value?.username)
      if (user && user.resourcesCount > 0) {
        user.resourcesCount--
      }
    } catch (err) {
      console.error('Delete resource error:', err)
      alert('Failed to delete resource')
    }
  }
}

const formatDate = (dateString) => {
  return new Date(dateString).toLocaleDateString()
}

onMounted(async () => {
  await authStore.initializeAuth()
  if (!authStore.isAuthenticated) {
    await navigateTo('/login')
    return
  }
  
  if (!authStore.isAdmin) {
    await navigateTo('/')
    return
  }
  
  await fetchUsers()
})

useHead({
  title: 'Admin Control Panel - NeoLibreRead'
})
</script>
