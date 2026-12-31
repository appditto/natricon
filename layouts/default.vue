<template>
  <div>
    <navbar />
    <slot />
    <n-footer />
  </div>
</template>
<script>
import Navbar from "~/components/Navbar.vue";
import NFooter from "~/components/NFooter.vue";
export default {
  components: {
    Navbar,
    NFooter
  }
};
</script>
<style>
html {
  font-family: "arboria", sans-serif;
}
pre,
code,
.space-mono {
  font-family: "Space Mono", monospace !important;
}
</style>
