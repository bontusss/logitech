<script setup lang="ts">
const props = withDefaults(defineProps<{ size?: number | string }>(), { size: 20 })

const uid = useId()
const maskId = `bl-reveal-${uid.replace(/[^a-zA-Z0-9_-]/g, '')}`
</script>

<template>
  <svg
    xmlns="http://www.w3.org/2000/svg"
    viewBox="91 91 330 330"
    :width="props.size"
    :height="props.size"
    role="img"
    aria-label="Loading"
    class="shrink-0"
  >
    <mask :id="maskId" maskUnits="userSpaceOnUse" x="91" y="91" width="330" height="330">
      <path
        class="bl-loader-draw"
        d="M255 170L232 277H287C308 277 322 290 322 309C322 349 282 388 228 388C166 388 121 344 121 283C121 202 196 124 283 124C346 124 391 169 391 230C391 252 386 272 375 293L372 300"
        pathLength="1"
        fill="none"
        stroke="#fff"
        stroke-width="44"
      />
    </mask>
    <path
      d="M358.5 293H391.5C402 270 407 250 407 228C407 158 357 108 287 108C198 108 104.5 198 104.5 287C104.5 355 155 404 224 404C288 404 338 355 338 305C338 280 318 261 290 261H251L268 181H236L213 293H283C297 293 306 302 306 314C306 342 275 372.5 231 372.5C177 372.5 137 333 137 279C137 207 204 140 280 140C336 140 375 180 375 233C375 255 369 274 358.5 293Z"
      fill="#FFB21A"
      opacity=".18"
    />
    <g class="bl-loader-logo">
      <path
        d="M358.5 293H391.5C402 270 407 250 407 228C407 158 357 108 287 108C198 108 104.5 198 104.5 287C104.5 355 155 404 224 404C288 404 338 355 338 305C338 280 318 261 290 261H251L268 181H236L213 293H283C297 293 306 302 306 314C306 342 275 372.5 231 372.5C177 372.5 137 333 137 279C137 207 204 140 280 140C336 140 375 180 375 233C375 255 369 274 358.5 293Z"
        fill="#FFB21A"
        :mask="`url(#${maskId})`"
      />
    </g>
  </svg>
</template>

<style scoped>
.bl-loader-draw {
  stroke-dasharray: 1 1;
  stroke-dashoffset: 1;
  animation: bl-loader-draw 1.8s cubic-bezier(0.6, 0, 0.3, 1) infinite;
}
.bl-loader-logo {
  transform-origin: 257px 256px;
}
@keyframes bl-loader-draw {
  0% { stroke-dashoffset: 1; }
  45%, 55% { stroke-dashoffset: 0; }
  100% { stroke-dashoffset: -1; }
}
@media (prefers-reduced-motion: reduce) {
  .bl-loader-draw {
    animation: none;
    stroke-dashoffset: 0;
  }
  .bl-loader-logo {
    animation: bl-loader-pulse 2s ease-in-out infinite;
  }
}
@keyframes bl-loader-pulse {
  50% { opacity: 0.4; }
}
</style>
