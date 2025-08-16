
<template>
  <div>
    <!-- Navigation Header -->
    <nav class="navbar navbar-expand-lg navbar-dark bg-primary">
      <div class="container">
        <NuxtLink to="/" class="navbar-brand neo-text-glow">
          <i class="bi bi-circuit-board me-2"></i>
          <strong>NeoLibreRead</strong>
        </NuxtLink>
        <button 
          class="navbar-toggler" 
          type="button" 
          data-bs-toggle="collapse" 
          data-bs-target="#navbarNav"
        >
          <span class="navbar-toggler-icon"></span>
        </button>
        <div class="collapse navbar-collapse" id="navbarNav">
          <ul class="navbar-nav me-auto">
            <li class="nav-item">
              <NuxtLink to="/" class="nav-link">
                <i class="bi bi-house-fill me-1"></i>Home
              </NuxtLink>
            </li>
            <li class="nav-item" v-if="authStore.isAuthenticated">
              <NuxtLink to="/upload" class="nav-link">
                <i class="bi bi-cloud-upload-fill me-1"></i>Upload Resource
              </NuxtLink>
            </li>
            <li class="nav-item" v-if="authStore.isAuthenticated">
              <NuxtLink to="/reports" class="nav-link">
                <i class="bi bi-graph-up me-1"></i>Reports
              </NuxtLink>
            </li>
            <li class="nav-item" v-if="authStore.isAdmin">
              <NuxtLink to="/admin" class="nav-link">
                <i class="bi bi-gear-fill me-1"></i>Admin
              </NuxtLink>
            </li>
          </ul>
          <ul class="navbar-nav">
            <li class="nav-item" v-if="!authStore.isAuthenticated">
              <NuxtLink to="/login" class="nav-link">
                <i class="bi bi-box-arrow-in-right me-1"></i>Login
              </NuxtLink>
            </li>
            <li class="nav-item" v-if="!authStore.isAuthenticated">
              <NuxtLink to="/register" class="nav-link">
                <i class="bi bi-person-plus-fill me-1"></i>Register
              </NuxtLink>
            </li>
            <li class="nav-item dropdown" v-if="authStore.isAuthenticated">
              <a 
                class="nav-link dropdown-toggle" 
                href="#" 
                id="navbarDropdown" 
                role="button" 
                data-bs-toggle="dropdown"
              >
                <i class="bi bi-person-circle me-1"></i>{{ authStore.user?.username }}
              </a>
              <ul class="dropdown-menu">
                <li><NuxtLink to="/profile" class="dropdown-item">
                  <i class="bi bi-person-gear me-2"></i>Profile
                </NuxtLink></li>
                <li><hr class="dropdown-divider"></li>
                <li><a class="dropdown-item" href="#" @click="logout">
                  <i class="bi bi-box-arrow-right me-2"></i>Logout
                </a></li>
              </ul>
            </li>
          </ul>
        </div>
      </div>
    </nav>

    <!-- Main Content Area -->
    <main class="container-fluid px-0">
      <NuxtPage />
    </main>

    <!-- Application Footer -->
    <footer class="bg-dark text-light py-4 mt-5">
      <div class="container">
        <div class="row">
          <div class="col-md-6">
            <h5 class="neo-text-glow">
              <i class="bi bi-cpu-fill me-2" style="color: var(--neo-cyan);"></i>
              NeoLibreRead
            </h5>
            <small class="text-muted">
              <i class="bi bi-mortarboard-fill me-1"></i>
              Software Engineering Capstone Project - D424
            </small>
          </div>
          <div class="col-md-6 text-md-end">
            <p class="mb-0">
              <i class="bi bi-code-slash me-1" style="color: var(--neo-green);"></i>
              &copy; 2025 Edgar Dolz
            </p>
          </div>
        </div>
      </div>
    </footer>
  </div>
</template>

<script setup>
// Authentication store for user state management
import { useAuthStore } from '~/stores/auth'

const authStore = useAuthStore()

// User logout handler
const logout = async () => {
  await authStore.logout()
  await navigateTo('/')
}
</script>

<style scoped>
main {
  flex: 1;
  min-height: 80vh;
}
</style>
