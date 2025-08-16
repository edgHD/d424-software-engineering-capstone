<template>
  <div class="container py-4">
    <div class="row">
      <div class="col-12">
        <div class="card">
          <div class="card-body">
            <h2 class="card-title mb-4">Generate Reports</h2>
            
            <div v-if="error" class="alert alert-danger" role="alert">
              {{ error }}
            </div>
            
            <div v-if="success" class="alert alert-success" role="alert">
              {{ success }}
            </div>
            
            <form @submit.prevent="generateReport">
              <div class="row">
                <div class="col-md-4 mb-3">
                  <label for="title" class="form-label">Report Title *</label>
                  <input 
                    v-model="reportForm.title"
                    type="text" 
                    class="form-control" 
                    id="title"
                    required
                    placeholder="Monthly Resources Report"
                  >
                </div>
                
                <div class="col-md-4 mb-3">
                  <label for="dateFrom" class="form-label">From Date (Optional)</label>
                  <input 
                    v-model="reportForm.dateFrom"
                    type="date" 
                    class="form-control" 
                    id="dateFrom"
                    placeholder="Leave empty for oldest resource"
                  >
                  <div class="form-text">Leave empty to include all resources from the beginning</div>
                </div>
                
                <div class="col-md-4 mb-3">
                  <label for="dateTo" class="form-label">To Date (Optional)</label>
                  <input 
                    v-model="reportForm.dateTo"
                    type="date" 
                    class="form-control" 
                    id="dateTo"
                    placeholder="Leave empty for today"
                  >
                  <div class="form-text">Leave empty to include up to today</div>
                </div>
              </div>
              
              <div class="row">
                <div class="col-md-6 mb-3">
                  <label for="format" class="form-label">Format *</label>
                  <select 
                    v-model="reportForm.format" 
                    class="form-select" 
                    id="format"
                    required
                  >
                    <option value="">Select Format</option>
                    <option value="CSV">CSV</option>
                    <option value="JSON">JSON</option>
                  </select>
                </div>
                
                <div class="col-md-6 mb-3" v-if="authStore.isAdmin">
                  <label for="scope" class="form-label">Report Scope</label>
                  <select 
                    v-model="reportForm.scope" 
                    class="form-select" 
                    id="scope"
                  >
                    <option value="user">My Resources Only</option>
                    <option value="all">All Resources (Admin)</option>
                  </select>
                </div>
              </div>
              
              <div class="d-flex gap-2">
                <button 
                  type="submit" 
                  class="btn btn-primary"
                  :disabled="!isFormValid || isLoading"
                >
                  <span v-if="isLoading" class="spinner-border spinner-border-sm me-2" role="status" aria-hidden="true"></span>
                  <i class="bi bi-download"></i> Generate Report
                </button>
              </div>
            </form>
          </div>
        </div>
      </div>
    </div>
    
    <!-- Generated Reports History Section -->
    <div class="row mt-4">
      <div class="col-12">
        <div class="card">
          <div class="card-header">
            <h5 class="mb-0">Generated Reports</h5>
          </div>
          <div class="card-body">
            <div v-if="reportsLoading" class="text-center py-4">
              <div class="spinner-border text-primary" role="status">
                <span class="visually-hidden">Loading...</span>
              </div>
            </div>
            
            <div v-else-if="reports.length === 0" class="text-center py-4">
              <i class="bi bi-file-earmark-text display-1 text-muted"></i>
              <h5 class="text-muted mt-3">No reports available</h5>
              <p class="text-muted">No reports have been generated yet. Use the form above to create your first report.</p>
            </div>
            
            <div v-else class="table-responsive">
              <table class="table table-dark table-hover">
                <thead>
                  <tr>
                    <th style="color: var(--neo-cyan); text-transform: uppercase; letter-spacing: 1px;">
                      <i class="bi bi-file-earmark-text me-1"></i>TITLE
                    </th>
                    <th style="color: var(--neo-cyan); text-transform: uppercase; letter-spacing: 1px;">
                      <i class="bi bi-calendar-check me-1"></i>GENERATED AT
                    </th>
                    <th style="color: var(--neo-cyan); text-transform: uppercase; letter-spacing: 1px;">
                      <i class="bi bi-calendar-range me-1"></i>DATE RANGE
                    </th>
                    <th style="color: var(--neo-cyan); text-transform: uppercase; letter-spacing: 1px;">
                      <i class="bi bi-file-type me-1"></i>FORMAT
                    </th>
                    <th style="color: var(--neo-cyan); text-transform: uppercase; letter-spacing: 1px;">
                      <i class="bi bi-database me-1"></i>RESOURCES COUNT
                    </th>
                    <th style="color: var(--neo-cyan); text-transform: uppercase; letter-spacing: 1px;">
                      <i class="bi bi-gear me-1"></i>ACTIONS
                    </th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="report in reports" :key="report.id">
                    <td>
                      <strong style="color: var(--neo-text-primary);">{{ report.title }}</strong>
                    </td>
                    <td style="color: var(--neo-green);">{{ formatDateTime(report.generatedAt) }}</td>
                    <td>{{ formatDateRange(report.dateFrom, report.dateTo) }}</td>
                    <td>
                      <span class="badge neo-glow" :class="report.format === 'CSV' ? 'bg-success' : 'bg-info'">
                        <i class="bi bi-file-earmark me-1"></i>{{ report.format }}
                      </span>
                    </td>
                    <td>
                      <span class="badge bg-secondary neo-glow" style="font-size: 0.9em;">
                        <i class="bi bi-file-earmark me-1"></i>{{ report.resourceIds?.length || 0 }}
                      </span>
                    </td>
                    <td>
                      <div class="d-flex gap-1">
                        <button 
                          @click="downloadReport(report)" 
                          class="btn btn-sm btn-outline-primary neo-glow"
                          title="Download Report"
                        >
                          <i class="bi bi-download"></i>
                        </button>
                        <button 
                          @click="deleteReport(report.id)" 
                          class="btn btn-sm btn-outline-danger neo-glow"
                          title="Delete Report"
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
  </div>
</template>

<script setup>
import { useAuthStore } from '~/stores/auth'

definePageMeta({
  middleware: 'auth'
})

const authStore = useAuthStore()

const reportForm = ref({
  title: '',
  dateFrom: '',
  dateTo: '',
  format: '',
  scope: 'user'
})

const reports = ref([])
const isLoading = ref(false)
const reportsLoading = ref(false)
const error = ref('')
const success = ref('')

// Form validation logic
const isFormValid = computed(() => {
  const hasTitle = reportForm.value.title.trim()
  const hasFormat = reportForm.value.format
  
  // Validate date range if both dates are provided
  if (reportForm.value.dateFrom && reportForm.value.dateTo) {
    const isValidRange = new Date(reportForm.value.dateFrom) <= new Date(reportForm.value.dateTo)
    return hasTitle && hasFormat && isValidRange
  }
  
  // Basic validation for title and format
  return hasTitle && hasFormat
})

// Report generation handler
const generateReport = async () => {
  error.value = ''
  success.value = ''
  isLoading.value = true
  
  try {
    const config = useRuntimeConfig()
    
    console.log('Auth store state:', {
      isAuthenticated: authStore.isAuthenticated,
      user: authStore.user,
      tokenExists: !!authStore.token,
      tokenLength: authStore.token?.length
    })
    
    if (!authStore.isAuthenticated || !authStore.token) {
      throw new Error('Not authenticated - please log in again')
    }
    
    // Build request payload with optional date filters
    const payload = {
      title: reportForm.value.title.trim(),
      format: reportForm.value.format,
      scope: reportForm.value.scope
    }
    
    // Include date range if specified
    if (reportForm.value.dateFrom) {
      payload.dateFrom = reportForm.value.dateFrom
    }
    if (reportForm.value.dateTo) {
      payload.dateTo = reportForm.value.dateTo
    }
    
    console.log('Sending report request:', payload)
    console.log('API URL:', `${config.public.apiBase}/reports`)
    console.log('Authorization header:', `Bearer ${authStore.token.substring(0, 20)}...`)
    
    const response = await $fetch(`${config.public.apiBase}/reports`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Authorization: `Bearer ${authStore.token}`
      },
      body: payload
    })
    
    console.log('Report response:', response)
    success.value = 'Report generated successfully!'
    
    // Clear form after successful generation
    reportForm.value = {
      title: '',
      dateFrom: '',
      dateTo: '',
      format: '',
      scope: 'user'
    }
    
    await fetchReports()
    
    // Automatically download the generated report
    if (response.data?.id) {
      setTimeout(async () => {
        try {
          const downloadResponse = await fetch(`${config.public.apiBase}/reports/${response.data.id}/download`, {
            method: 'GET',
            headers: {
              'Authorization': `Bearer ${authStore.token}`
            }
          })
          
          if (downloadResponse.ok) {
            const blob = await downloadResponse.blob()
            const url = window.URL.createObjectURL(blob)
            const link = document.createElement('a')
            link.href = url
            link.download = `${response.data.title.replace(/[^a-zA-Z0-9]/g, '_')}.${response.data.format.toLowerCase()}`
            document.body.appendChild(link)
            link.click()
            document.body.removeChild(link)
            window.URL.revokeObjectURL(url)
          }
        } catch (downloadErr) {
          console.error('Auto-download failed:', downloadErr)
        }
      }, 1000) // Processing delay for backend completion
    }
    
  } catch (err) {
    console.error('Generate report error:', err)
    console.error('Error details:', {
      status: err.status,
      statusCode: err.statusCode,
      statusText: err.statusText,
      data: err.data,
      message: err.message
    })
    
    if (err.status === 401 || err.statusCode === 401) {
      error.value = 'Authentication failed. Please log in again.'
      await navigateTo('/login')
    } else {
      error.value = err.data?.message || err.message || 'Failed to generate report'
    }
  } finally {
    isLoading.value = false
  }
}

// Fetch existing reports list
const fetchReports = async () => {
  reportsLoading.value = true
  try {
    const config = useRuntimeConfig()
    const { data } = await $fetch(`${config.public.apiBase}/reports`, {
      headers: {
        Authorization: `Bearer ${authStore.token}`
      }
    })

    // Filter reports to only show the ones generated by the current user
    const allReports = data || []
    reports.value = allReports.filter(report => report.generatedBy === authStore.user?.username)

  } catch (err) {
    console.error('Fetch reports error:', err)
  } finally {
    reportsLoading.value = false
  }
}

const downloadReport = async (report) => {
  try {
    const config = useRuntimeConfig()
    
    // Use fetch to get the file with authorization header
    const response = await fetch(`${config.public.apiBase}/reports/${report.id}/download`, {
      method: 'GET',
      headers: {
        'Authorization': `Bearer ${authStore.token}`
      }
    })
    
    if (!response.ok) {
      throw new Error(`HTTP error! status: ${response.status}`)
    }
    
    // Get the file as a blob
    const blob = await response.blob()
    
    // Create download link
    const url = window.URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    
    // Set filename from Content-Disposition header or use a default
    const contentDisposition = response.headers.get('Content-Disposition')
    let filename = `report_${report.id}.${report.format.toLowerCase()}`
    
    if (contentDisposition) {
      const filenameMatch = contentDisposition.match(/filename[^;=\n]*=((['"]).*?\2|[^;\n]*)/)
      if (filenameMatch && filenameMatch[1]) {
        filename = filenameMatch[1].replace(/['"]/g, '')
      }
    }
    
    link.download = filename
    
    // Trigger download
    document.body.appendChild(link)
    link.click()
    
    // Cleanup
    document.body.removeChild(link)
    window.URL.revokeObjectURL(url)
    
  } catch (err) {
    console.error('Download report error:', err)
    alert('Failed to download report: ' + err.message)
  }
}

const deleteReport = async (reportId) => {
  if (confirm('Are you sure you want to delete this report?')) {
    try {
      const config = useRuntimeConfig()
      await $fetch(`${config.public.apiBase}/reports/${reportId}`, {
        method: 'DELETE',
        headers: {
          Authorization: `Bearer ${authStore.token}`
        }
      })
      
      // Remove from local state
      reports.value = reports.value.filter(r => r.id !== reportId)
    } catch (err) {
      console.error('Delete report error:', err)
      alert('Failed to delete report')
    }
  }
}

const formatDateTime = (dateString) => {
  return new Date(dateString).toLocaleString()
}

const formatDateRange = (from, to) => {
  const fromDate = new Date(from).toLocaleDateString()
  const toDate = new Date(to).toLocaleDateString()
  return `${fromDate} - ${toDate}`
}

onMounted(async () => {
  await authStore.initializeAuth()
  if (!authStore.isAuthenticated) {
    await navigateTo('/login')
    return
  }
  
  await fetchReports()
})

useHead({
  title: 'Reports - NeoLibreRead'
})
</script>
