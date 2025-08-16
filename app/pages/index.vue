<template>
  <div class="container py-4">
    <!-- Hero Section -->
    <div class="row mb-5">
      <div class="col-12">
        <div class="jumbotron bg-primary text-white rounded p-5 text-center neo-glow">
          <div class="d-flex justify-content-center align-items-center mb-2">
            <i class="bi bi-cpu-fill me-3" style="font-size: 3rem"></i>
            <h1 class="display-4 mb-0 neo-text-glow">NeoLibreRead</h1>
            <i class="bi bi-lightning-charge-fill ms-3" style="font-size: 3rem"></i>
          </div>
          <p class="lead letter-spacing-2">Next-Gen Knowledge Access</p>
          <p class="mb-4">
            <span class="badge bg-dark me-2 p-2">
              <i class="bi bi-database-fill me-1"></i>EPUB
            </span>
            <span class="badge bg-dark me-2 p-2">
              <i class="bi bi-file-earmark-pdf-fill me-1"></i>PDF
            </span>
            <span class="badge bg-dark p-2">
              <i class="bi bi-cloud-arrow-down-fill me-1"></i>INSTANT ACCESS
            </span>
          </p>
          <div class="d-flex justify-content-center gap-3">
            <NuxtLink 
              v-if="!authStore.isAuthenticated" 
              to="/register" 
              class="btn btn-light btn-lg neo-glow"
            >
              <i class="bi bi-rocket-takeoff-fill me-2"></i>
              JOIN NOW
            </NuxtLink>
            <NuxtLink 
              v-if="authStore.isAuthenticated" 
              to="/upload" 
              class="btn btn-light btn-lg neo-glow"
            >
              <i class="bi bi-upload me-2"></i>
              UPLOAD RESOURCE
            </NuxtLink>
          </div>
        </div>
      </div>
    </div>

    <!-- Search & Filter -->
    <SearchFilter @search="handleSearch" />

    <!-- Results Summary -->
    <div class="row mb-3" v-if="resourceStore.resources.length > 0">
      <div class="col-12">
        <div class="d-flex justify-content-between align-items-center p-3 neo-glow" style="background: linear-gradient(135deg, var(--neo-darker) 0%, var(--neo-grey) 100%); border: 1px solid var(--neo-cyan); border-radius: 8px;">
          <h4 class="mb-0 neo-text-glow">
            <i class="bi bi-database-fill me-2"></i>
            RESOURCES ({{ resourceStore.pagination.total }})
          </h4>
          <div class="d-flex align-items-center gap-3">
            <span class="text-muted text-uppercase letter-spacing-1">
              <i class="bi bi-grid-3x3-gap-fill me-1"></i>
              PAGE {{ resourceStore.pagination.page }} OF {{ resourceStore.pagination.totalPages }}
            </span>
          </div>
        </div>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="resourceStore.isLoading" class="text-center py-5">
      <div class="spinner-border text-primary" role="status">
        <span class="visually-hidden">Loading...</span>
      </div>
    </div>

    <!-- Resources Grid -->
    <div v-else-if="resourceStore.resources.length > 0" class="row">
      <div 
        v-for="resource in resourceStore.resources" 
        :key="resource.id"
        class="col-lg-4 col-md-6 mb-4"
      >
        <ResourceCard 
          :resource="resource" 
          @delete="handleDelete"
        />
      </div>
    </div>

    <!-- No Results -->
    <div v-else class="text-center py-5">
      <div class="mb-4">
        <i class="bi bi-search display-1 text-muted"></i>
      </div>
      <h3 class="text-muted">No resources found</h3>
      <p class="text-muted">Try adjusting your search criteria or browse all resources.</p>
      <NuxtLink 
        v-if="authStore.isAuthenticated" 
        to="/upload" 
        class="btn btn-primary"
      >
        Upload First Resource
      </NuxtLink>
    </div>

    <!-- Pagination -->
    <nav v-if="resourceStore.pagination.totalPages > 1" aria-label="Resources pagination">
      <ul class="pagination justify-content-center">
        <li class="page-item" :class="{ disabled: resourceStore.pagination.page === 1 }">
          <button 
            class="page-link" 
            @click="changePage(resourceStore.pagination.page - 1)"
            :disabled="resourceStore.pagination.page === 1"
          >
            Previous
          </button>
        </li>
        
        <li 
          v-for="page in getPageNumbers()" 
          :key="page"
          class="page-item" 
          :class="{ active: page === resourceStore.pagination.page }"
        >
          <button class="page-link" @click="changePage(page)">
            {{ page }}
          </button>
        </li>
        
        <li class="page-item" :class="{ disabled: resourceStore.pagination.page === resourceStore.pagination.totalPages }">
          <button 
            class="page-link" 
            @click="changePage(resourceStore.pagination.page + 1)"
            :disabled="resourceStore.pagination.page === resourceStore.pagination.totalPages"
          >
            Next
          </button>
        </li>
      </ul>
    </nav>
  </div>
</template>

<script setup>
import { useAuthStore } from '~/stores/auth'
import { useResourceStore } from '~/stores/resource'

const authStore = useAuthStore()
const resourceStore = useResourceStore()

const currentFilters = ref({})

// Component initialization: auth and data loading
onMounted(async () => {
  // Client-side initialization to prevent SSR issues
  if (process.client) {
    await authStore.initializeAuth()
    await resourceStore.fetchResources()
  }
})

const handleSearch = async (filters) => {
  currentFilters.value = filters
  await resourceStore.fetchResources(1, filters)
}

const changePage = async (page) => {
  if (page >= 1 && page <= resourceStore.pagination.totalPages) {
    await resourceStore.fetchResources(page, currentFilters.value)
  }
}

// Resource deletion handler with page refresh
const handleDelete = async (resourceId) => {
  if (confirm('Are you sure you want to delete this resource?')) {
    const result = await resourceStore.deleteResource(resourceId)
    if (result.success) {
      // Refresh resource list after deletion
      await resourceStore.fetchResources(resourceStore.pagination.page, currentFilters.value)
    } else {
      alert(result.message)
    }
  }
}

const getPageNumbers = () => {
  const pages = []
  const total = resourceStore.pagination.totalPages
  const current = resourceStore.pagination.page
  
  // Calculate pagination window (max 5 pages visible)
  let start = Math.max(1, current - 2)
  let end = Math.min(total, start + 4)
  
  if (end - start < 4) {
    start = Math.max(1, end - 4)
  }
  
  for (let i = start; i <= end; i++) {
    pages.push(i)
  }
  
  return pages
}

// Page metadata configuration
useHead({
  title: 'Home - NeoLibreRead'
})
</script>
