<template>
  <div id="app">
    <NuxtLayout />
  </div>
</template>

<script setup>
// Import Bootstrap JS for interactive components
if (process.client) {
  import('bootstrap/dist/js/bootstrap.bundle.min.js')
}
</script>

<style>
body {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
}

#app {
  display: flex;
  flex-direction: column;
  min-height: 100vh;
}

main {
  flex: 1;
}
</style>
