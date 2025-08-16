<template>
  <div class="row mb-4">
    <div class="col-md-12">
      <div class="card neo-glow">
        <div class="card-header">
          <h5 class="card-title mb-0 neo-text-glow">
            <i class="bi bi-search me-2"></i>
            SEARCH & FILTER
          </h5>
        </div>
        <div class="card-body">
          
          <form @submit.prevent="handleSearch">
            <div class="row">
              <div class="col-md-4 mb-3">
                <label for="searchTitle" class="form-label">
                  <i class="bi bi-file-text me-1"></i>TITLE
                </label>
                <input 
                  v-model="filters.title"
                  type="text" 
                  class="form-control" 
                  id="searchTitle"
                  placeholder="Search by title..."
                >
              </div>
              
              <div class="col-md-3 mb-3">
                <label for="searchType" class="form-label">
                  <i class="bi bi-filter-circle me-1"></i>TYPE
                </label>
                <select v-model="filters.type" class="form-select" id="searchType">
                  <option value="">ALL TYPES</option>
                  <option value="EPUB">EPUB</option>
                  <option value="PDF">PDF</option>
                </select>
              </div>
              
              <div class="col-md-3 mb-3">
                <label for="searchUploader" class="form-label">
                  <i class="bi bi-person-circle me-1"></i>UPLOADER
                </label>
                <input 
                  v-model="filters.uploader"
                  type="text" 
                  class="form-control" 
                  id="searchUploader"
                  placeholder="Username..."
                >
              </div>
              
              <div class="col-md-2 mb-3">
                <label class="form-label">&nbsp;</label>
                <div class="d-grid">
                  <button type="submit" class="btn btn-primary neo-glow">
                    <i class="bi bi-search me-1"></i>
                    SEARCH
                  </button>
                </div>
              </div>
            </div>
            
            <div class="row">
              <div class="col-md-4 mb-3">
                <label for="searchTags" class="form-label">
                  <i class="bi bi-tags me-1"></i>TAGS
                </label>
                <input 
                  v-model="filters.tags"
                  type="text" 
                  class="form-control" 
                  id="searchTags"
                  placeholder="Search by tags..."
                >
              </div>
              
              <div class="col-md-3 mb-3">
                <label for="dateFrom" class="form-label">
                  <i class="bi bi-calendar-range me-1"></i>FROM DATE
                </label>
                <input 
                  v-model="filters.dateFrom"
                  type="date" 
                  class="form-control" 
                  id="dateFrom"
                >
              </div>
              
              <div class="col-md-3 mb-3">
                <label for="dateTo" class="form-label">
                  <i class="bi bi-calendar-check me-1"></i>TO DATE
                </label>
                <input 
                  v-model="filters.dateTo"
                  type="date" 
                  class="form-control" 
                  id="dateTo"
                >
              </div>
              
              <div class="col-md-2 mb-3">
                <label class="form-label">&nbsp;</label>
                <div class="d-grid">
                  <button 
                    type="button" 
                    @click="clearFilters" 
                    class="btn btn-outline-primary"
                  >
                    <i class="bi bi-arrow-clockwise me-1"></i>
                    CLEAR FILTERS
                  </button>
                </div>
              </div>
            </div>
          </form>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
const emit = defineEmits(['search'])

const filters = ref({
  title: '',
  type: '',
  uploader: '',
  tags: '',
  dateFrom: '',
  dateTo: ''
})

const handleSearch = () => {
  emit('search', { ...filters.value })
}

const clearFilters = () => {
  filters.value = {
    title: '',
    type: '',
    uploader: '',
    tags: '',
    dateFrom: '',
    dateTo: ''
  }
  emit('search', {})
}
</script>
