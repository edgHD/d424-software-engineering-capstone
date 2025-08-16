<template>
    <div class="container py-4">
        <div v-if="resourceStore.isLoading" class="text-center py-5">
            <div class="spinner-border text-primary" role="status">
                <span class="visually-hidden">Loading...</span>
            </div>
        </div>

        <div v-else-if="!resourceStore.currentResource" class="text-center py-5">
            <h3 class="text-muted">Resource not found</h3>
            <NuxtLink to="/" class="btn btn-primary">Back to Home</NuxtLink>
        </div>

        <div v-else>
            <div class="row justify-content-center">
                <div class="col-md-8">
                    <div class="card">
                        <div class="card-header">
                            <h5 class="mb-0">Resource Details</h5>
                        </div>
                        <div class="card-body">
                            <div class="row">
                                <div class="col-md-8">
                                    <div class="d-flex justify-content-between align-items-start mb-3">
                                        <div>
                                            <h2 class="card-title">{{ resource.title }}</h2>
                                            <h5 class="card-subtitle text-muted">{{ resource.author }}</h5>
                                        </div>
                                        <span class="badge fs-6" :class="getBadgeClass(resource.type)">
                                            {{ resource.type }}
                                        </span>
                                    </div>

                                    <p class="card-text">{{ resource.description }}</p>

                                    <div class="mb-3" v-if="resource.tags && resource.tags.length">
                                        <strong>Tags: </strong>
                                        <span v-for="tag in resource.tags" :key="tag" class="badge bg-secondary me-1">
                                            {{ tag }}
                                        </span>
                                    </div>

                                    <div class="row text-muted mb-4">
                                        <div class="col-md-6">
                                            <small><strong>Publication Date:</strong> {{
                                                formatDate(resource.publicationDate) }}</small>
                                        </div>
                                        <div class="col-md-6">
                                            <small><strong>Uploaded by:</strong> {{ resource.uploader }}</small>
                                        </div>
                                        <div class="col-md-6">
                                            <small><strong>Upload Date:</strong> {{ formatDate(resource.createdAt)
                                            }}</small>
                                        </div>
                                        <div class="col-md-6" v-if="hasBeenUpdated(resource)">
                                            <small><strong>Last Updated:</strong> {{ formatDate(resource.updatedAt)
                                            }}</small>
                                        </div>
                                    </div>
                                </div>
                                <div class="col-md-4">
                                    <div class="card">
                                        <div class="card-header text-center"><i class="bi bi-lightning-fill me-2"></i>Actions</div>
                                        <div class="card-body d-flex flex-column gap-2">
                                            <a :href="resource.url" target="_blank" rel="noopener noreferrer"
                                                class="btn btn-primary w-100 mb-2">
                                                <i class="bi bi-rocket-takeoff-fill me-2"></i> ACCESS
                                            </a>
                                            <template v-if="canEdit">
                                                <NuxtLink :to="`/edit/${resource.id}`" class="btn btn-outline-warning">
                                                    <i class="bi bi-gear me-2"></i> EDIT
                                                </NuxtLink>
                                            </template>

                                            <template v-if="canDelete">
                                                <button @click="handleDelete" class="btn btn-outline-danger">
                                                    <i class="bi bi-trash"></i> DELETE
                                                </button>
                                            </template>
                                        </div>
                                    </div>
                                </div>
                            </div>
                        </div>
                    </div>
                </div>
            </div>
        </div>
    </div>
</template>

<script setup>
import { useAuthStore } from '~/stores/auth'
import { useResourceStore } from '~/stores/resource'

const route = useRoute()
const authStore = useAuthStore()
const resourceStore = useResourceStore()

const resource = computed(() => resourceStore.currentResource)

const canEdit = computed(() => {
    return authStore.isAuthenticated &&
        (authStore.user?.username === resource.value?.uploader || authStore.isAdmin)
})

const canDelete = computed(() => {
    return authStore.isAuthenticated &&
        (authStore.user?.username === resource.value?.uploader || authStore.isAdmin)
})

const getBadgeClass = (type) => {
    return type === 'EPUB' ? 'bg-success' : 'bg-info'
}

const formatDate = (dateString) => {
    if (!dateString) return 'N/A'
    try {
      const dateOnly = dateString.split('T')[0]
      if (dateOnly.match(/^\d{4}-\d{2}-\d{2}$/)) {
        const [year, month, day] = dateOnly.split('-')
        return new Date(parseInt(year), parseInt(month) - 1, parseInt(day)).toLocaleDateString()
      }
        return new Date(dateString).toLocaleDateString()
    } catch {
        return 'N/A'
    }
}

// Check if resource has been modified after initial upload
const hasBeenUpdated = (resource) => {
    if (!resource || !resource.updatedAt || !resource.createdAt) return false

    const createdTime = new Date(resource.createdAt).getTime()
    const updatedTime = new Date(resource.updatedAt).getTime()

    // Compare timestamps with buffer for microsecond differences
    return Math.abs(updatedTime - createdTime) > 1000
}

// Resource deletion handler with confirmation
const handleDelete = async () => {
    if (confirm('Are you sure you want to delete this resource?')) {
        const result = await resourceStore.deleteResource(resource.value.id)
        if (result.success) {
            await navigateTo('/')
        } else {
            alert(result.message)
        }
    }
}

// Component initialization and data fetching
onMounted(async () => {
    await authStore.initializeAuth()
    await resourceStore.fetchResource(route.params.id)

    console.log('Resource data structure:', resourceStore.currentResource)
    if (resourceStore.currentResource) {
        console.log('Created time:', resourceStore.currentResource.createdAt)
        console.log('Updated time:', resourceStore.currentResource.updatedAt)
        console.log('Has been updated?', hasBeenUpdated(resourceStore.currentResource))
    }
})

useHead({
    title: computed(() => resource.value ? `${resource.value.title} - NeoLibreRead` : 'Resource - NeoLibreRead')
})
</script>
