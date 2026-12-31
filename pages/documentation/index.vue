<template>
  <div class="w-full flex flex-col items-center">
    <documentation-hero />
    <div class="n-container px-6 md:px-12">
      <divider />
    </div>
    <endpoint />
    <div class="n-container px-6 md:px-12">
      <divider />
    </div>
    <required-parameters />
    <div class="n-container px-6 md:px-12">
      <divider />
    </div>
    <optional-parameters />
    <div class="n-container px-6 md:px-12 mb-10">
      <divider />
    </div>
  </div>
</template>
<style>
pre {
  white-space: pre-wrap !important; /* Since CSS 2.1 */
  white-space: -moz-pre-wrap !important; /* Mozilla, since 1999 */
  white-space: -pre-wrap !important; /* Opera 4-6 */
  white-space: -o-pre-wrap !important; /* Opera 7 */
  word-wrap: break-word !important; /* Internet Explorer 5.5+ */
}
</style>
<script setup>
import DocumentationHero from "~/components/DocumentationHero.vue";
import Divider from "~/components/Divider.vue";
import Endpoint from "~/components/Endpoint.vue";
import RequiredParameters from "~/components/RequiredParameters.vue";
import OptionalParameters from "~/components/OptionalParameters.vue";

usePageMeta({
  title: "natricon | api documentation",
  description:
    "learn how to integrate natricon into nano services.",
  image: "https://natricon.com/images/previews/preview-documentation.png",
  url: "https://natricon.com/documentation"
});
</script>
