<template>
  <div class="flex flex-col h-screen">
    <NavBar />
    <div class="flex-1">
      <router-view />
    </div>
  </div>
</template>

<script setup>
import NavBar from '../components/kits/NavBar.vue'
</script>

<style scoped>
</style>