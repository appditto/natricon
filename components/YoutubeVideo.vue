<template>
  <div class="y-video" @click="activated = true">
    <div class="y-video__inner">
      <iframe
        v-if="activated"
        class="y-video__media"
        :src="`https://www.youtube.com/embed/${videoId}?autoplay=1`"
        :title="title"
        allow="accelerometer; autoplay; encrypted-media; gyroscope; picture-in-picture"
        allowfullscreen
      ></iframe>
      <template v-else>
        <picture>
          <source
            :srcset="`https://i.ytimg.com/vi_webp/${videoId}/hqdefault.webp`"
            type="image/webp"
          />
          <img
            class="y-video__media y-video__media--type--img"
            :src="`https://i.ytimg.com/vi/${videoId}/hqdefault.jpg`"
            :alt="title"
          />
        </picture>
        <button type="button" class="y-video__button" aria-label="Play video">
          <svg viewBox="0 0 68 48" width="100%" height="100%">
            <path
              class="y-video__button-shape"
              d="M66.5 7.7c-.8-2.9-2.5-5.4-5.4-6.2C55.8.1 34 0 34 0S12.2.1 6.9 1.6c-3 .7-4.6 3.2-5.4 6.1a89.6 89.6 0 0 0 0 32.5c.8 3 2.5 5.5 5.4 6.3C12.2 47.9 34 48 34 48s21.8-.1 27.1-1.6c3-.7 4.6-3.2 5.4-6.1C68 35 68 24 68 24s0-11-1.5-16.3z"
            />
            <path class="y-video__button-icon" d="M45 24L27 14v20" />
          </svg>
        </button>
      </template>
    </div>
  </div>
</template>
<script>
export default {
  props: {
    videoId: { type: String, required: true },
    title: { type: String, required: true }
  },
  data() {
    return { activated: false };
  }
};
</script>
<style scoped>
.y-video {
  background-color: #000;
  cursor: pointer;
}
.y-video__inner {
  position: relative;
  padding-bottom: 56.25%;
}
.y-video__media {
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  border-width: 0;
}
.y-video__media--type--img {
  object-fit: cover;
}
.y-video__button {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  padding: 0;
  border-width: 0;
  background-color: transparent;
  width: 68px;
  height: 48px;
  cursor: pointer;
}
.y-video__button-shape {
  fill: #212121;
  fill-opacity: 0.8;
}
.y-video__button-icon {
  fill: #fff;
}
.y-video__button:focus {
  outline: 0;
}
.y-video:hover .y-video__button-shape,
.y-video__button:focus .y-video__button-shape {
  fill: red;
  fill-opacity: 1;
}
</style>
