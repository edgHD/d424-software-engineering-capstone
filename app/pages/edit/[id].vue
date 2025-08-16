<template>
  <div class="container py-4">
    <div class="row justify-content-center">
      <div class="col-md-8">
        <div class="card">
          <div class="card-body">
            <h2 class="card-title mb-4">Edit Resource</h2>
            
            <div v-if="error" class="alert alert-danger" role="alert">
              {{ error }}
            </div>
            
            <div v-if="success" class="alert alert-success" role="alert">
              {{ success }}
            </div>
            
            <div v-if="resourceStore.isLoading && !resourceStore.currentResource" class="text-center py-4">
              <div class="spinner-border text-primary" role="status">
                <span class="visually-hidden">Loading...</span>
              </div>
            </div>
            
            <form v-else-if="resourceStore.currentResource" @submit.prevent="handleUpdate">
              <div class="row">
                <div class="col-md-6 mb-3">
                  <label for="title" class="form-label">Title *</label>
                  <input 
                    v-model="form.title"
                    type="text" 
                    class="form-control" 
                    id="title"
                    required
                    maxlength="200"
                  >
                </div>
                
                <div class="col-md-6 mb-3">
                  <label for="author" class="form-label">Author *</label>
                  <input 
                    v-model="form.author"
                    type="text" 
                    class="form-control" 
                    id="author"
                    required
                    maxlength="100"
                  >
                </div>
              </div>
              
              <div class="row">
                <div class="col-md-6 mb-3">
                  <label for="type" class="form-label">Type *</label>
                  <select 
                    v-model="form.type" 
                    class="form-select" 
                    id="type"
                    required
                  >
                    <option value="">Select Type</option>
                    <option value="EPUB">EPUB</option>
                    <option value="PDF">PDF</option>
                  </select>
                </div>
                
                <div class="col-md-6 mb-3">
                  <label for="publicationDate" class="form-label">Publication Date *</label>
                  <input 
                    v-model="form.publicationDate"
                    type="date" 
                    class="form-control" 
                    id="publicationDate"
                    required
                  >
                </div>
              </div>
              
              <div class="mb-3">
                <label for="url" class="form-label">Resource URL *</label>
                <input 
                  v-model="form.url"
                  type="url" 
                  class="form-control" 
                  id="url"
                  required
                  placeholder="https://example.com/resource.epub"
                >
                <div class="form-text">Direct link to the EPUB or PDF file</div>
              </div>
              
              <div class="mb-3">
                <label for="description" class="form-label">Description *</label>
                <textarea 
                  v-model="form.description"
                  class="form-control" 
                  id="description"
                  rows="4"
                  required
                  maxlength="1000"
                ></textarea>
                <div class="form-text">{{ form.description.length }}/1000 characters</div>
              </div>
              
              <div class="mb-3">
                <label for="tags" class="form-label">Tags (Optional)</label>
                <input 
                  v-model="tagsInput"
                  type="text" 
                  class="form-control" 
                  id="tags"
                  placeholder="Enter tags separated by commas (max 5)"
                  @input="updateTags"
                >
                <div class="form-text">{{ form.tags.length }}/5 tags</div>
                <div class="mt-2">
                  <span 
                    v-for="(tag, index) in form.tags" 
                    :key="index"
                    class="badge bg-secondary me-1"
                  >
                    {{ tag }}
                    <button 
                      type="button" 
                      class="btn-close btn-close-white ms-1" 
                      @click="removeTag(index)"
                      style="font-size: 0.7em;"
                    ></button>
                  </span>
                </div>
              </div>
              
              <div class="d-flex gap-2">
                <button 
                  type="submit" 
                  class="btn btn-primary"
                  :disabled="resourceStore.isLoading || !isFormValid"
                >
                  <span v-if="resourceStore.isLoading" class="spinner-border spinner-border-sm me-2"></span>
                  Update Resource
                </button>
                
                <NuxtLink 
                  :to="`/resources/${route.params.id}`" 
                  class="btn btn-outline-secondary"
                >
                  Cancel
                </NuxtLink>
              </div>
            </form>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { useAuthStore } from '~/stores/auth'
import { useResourceStore } from '~/stores/resource'

definePageMeta({
  middleware: 'auth'
})

const route = useRoute()
const authStore = useAuthStore()
const resourceStore = useResourceStore()

const form = ref({
  title: '',
  author: '',
  type: '',
  publicationDate: '',
  url: '',
  description: '',
  tags: []
})

const tagsInput = ref('')
const error = ref('')
const success = ref('')

const isFormValid = computed(() => {
  return form.value.title.trim() &&
         form.value.author.trim() &&
         form.value.type &&
         form.value.publicationDate &&
         form.value.url.trim() &&
         form.value.description.trim() &&
         isValidUrl(form.value.url)
})

const isValidUrl = (url) => {
  try {
    new URL(url)
    return true
  } catch {
    return false
  }
}

const updateTags = () => {
  const tags = tagsInput.value
    .split(',')
    .map(tag => tag.trim())
    .filter(tag => tag.length > 0)
    .slice(0, 5)
  
  form.value.tags = tags
}

const removeTag = (index) => {
  form.value.tags.splice(index, 1)
  tagsInput.value = form.value.tags.join(', ')
}

const populateForm = () => {
  const resource = resourceStore.currentResource
  if (resource) {
    form.value = {
      title: resource.title,
      author: resource.author,
      type: resource.type,
      publicationDate: resource.publicationDate?.split('T')[0] || '',
      url: resource.url,
      description: resource.description,
      tags: resource.tags || []
    }
    tagsInput.value = resource.tags?.join(', ') || ''
  }
}

const handleUpdate = async () => {
  error.value = ''
  success.value = ''
  
  const result = await resourceStore.updateResource(route.params.id, form.value)
  
  if (result.success) {
    success.value = 'Resource updated successfully!'
    
    setTimeout(() => {
      navigateTo(`/resources/${route.params.id}`)
    }, 2000)
  } else {
    error.value = result.message
  }
}

onMounted(async () => {
  if (!process.client) return
  
  await authStore.initializeAuth()
  if (!authStore.isAuthenticated) {
    await navigateTo('/login')
    return
  }
  
  await resourceStore.fetchResource(route.params.id)
  
  const resource = resourceStore.currentResource
  
  if (!resource) {
    await navigateTo('/404')
    return
  }
  
  // Authorization check: only resource owner or admin can edit
  const canEdit = authStore.user?.username === resource.uploader || authStore.isAdmin
  
  if (!canEdit) {
    await navigateTo(`/resources/${route.params.id}`)
    return
  }
  
  populateForm()
})

useHead({
  title: 'Edit Resource - NeoLibreRead'
})
</script>
