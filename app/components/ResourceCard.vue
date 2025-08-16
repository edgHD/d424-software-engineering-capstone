<template>
  <div class="card h-100 shadow-sm neo-glow">
    <div class="card-body d-flex flex-column">
      <div class="d-flex justify-content-between align-items-start mb-2">
        <h5 class="card-title mb-0 neo-text-glow">
          <i class="bi bi-file-earmark-text-fill me-2" style="color: var(--neo-cyan);"></i>
          {{ resource.title }}
        </h5>
        <span class="badge neo-glow" :class="getBadgeClass(resource.type)" style="text-transform: uppercase; letter-spacing: 1px;">
          <i :class="getTypeIcon(resource.type)" class="me-1"></i>
          {{ resource.type }}
        </span>
      </div>
      
      <h6 class="card-subtitle mb-2 text-muted">
        <i class="bi bi-person-fill me-1"></i>{{ resource.author }}
      </h6>
      
      <p class="card-text flex-grow-1 text-truncate-description">{{ resource.description }}</p>
      
      <div class="mb-2" v-if="resource.tags && resource.tags.length">
        <span 
          v-for="tag in resource.tags" 
          :key="tag" 
          class="badge bg-secondary me-1 mb-1 neo-glow"
          style="text-transform: uppercase; letter-spacing: 0.5px;"
        >
          <i class="bi bi-tag-fill me-1"></i>{{ tag }}
        </span>
      </div>
      
      <div class="mt-auto">
        <small class="text-muted d-block mb-2">
          <i class="bi bi-cloud-upload me-1"></i>
          Uploaded by <span style="color: var(--neo-cyan);">{{ resource.uploader }}</span> 
          on <span style="color: var(--neo-green);">{{ formatDate(resource.createdAt) }}</span>
        </small>
        
        <div class="d-flex gap-2">
          <a 
            :href="resource.url" 
            target="_blank" 
            rel="noopener noreferrer"
            class="btn btn-primary btn-sm neo-glow"
          >
            <i class="bi bi-rocket-takeoff-fill me-1"></i> ACCESS
          </a>
          
          <NuxtLink 
            :to="`/resources/${resource.id}`" 
            class="btn btn-outline-primary btn-sm"
          >
            <i class="bi bi-info-circle-fill me-1"></i> INFO
          </NuxtLink>
          
          <template v-if="canEdit">
            <NuxtLink 
              :to="`/edit/${resource.id}`"
              class="btn btn-outline-warning btn-sm"
            >
              <i class="bi bi-gear-fill me-1"></i> EDIT
            </NuxtLink>
          </template>
          
          <template v-if="canDelete">
            <button 
              @click="$emit('delete', resource.id)" 
              class="btn btn-outline-danger btn-sm"
            >
              <i class="bi bi-trash-fill me-1"></i> DELETE
            </button>
          </template>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { useAuthStore } from '~/stores/auth'

const props = defineProps({
  resource: {
    type: Object,
    required: true
  }
})

const emit = defineEmits(['delete'])

const authStore = useAuthStore()

const canEdit = computed(() => {
  return authStore.isAuthenticated && 
         (authStore.user?.username === props.resource.uploader || authStore.isAdmin)
})

const canDelete = computed(() => {
  return authStore.isAuthenticated && 
         (authStore.user?.username === props.resource.uploader || authStore.isAdmin)
})

const getBadgeClass = (type) => {
  return type === 'EPUB' ? 'bg-success' : 'bg-info'
}

const getTypeIcon = (type) => {
  return type === 'EPUB' ? 'bi-book-fill' : 'bi-file-earmark-pdf-fill'
}

const formatDate = (dateString) => {
  return new Date(dateString).toLocaleDateString()
}
</script>

<style scoped>
.text-truncate-description {
  display: -webkit-box;
  -webkit-line-clamp: 3;
  -webkit-box-orient: vertical;
  line-clamp: 3;
  overflow: hidden;
  line-height: 1.4;
  max-height: 4.2em; /* 3 lines * 1.4 line-height */
}
</style>
