// Scroll-in animations for the public pages.
// v-reveal adds "in-view" to an element each time it scrolls into view, and takes it off
// once the element has left the screen completely, so the animation plays again on the way back.
// Pass a function (v-reveal="fn") to run something at that moment too.
// Nothing is hidden or animated when the visitor's device asks for reduced motion,
// or before JavaScript loads (the "motion-ready" class gates all of it).
export default defineNuxtPlugin((nuxtApp) => {
  let observer: IntersectionObserver | null = null
  const callbacks = new WeakMap<Element, (() => void) | undefined>()
  let enabled = false

  if (import.meta.client) {
    enabled = !window.matchMedia('(prefers-reduced-motion: reduce)').matches
    if (enabled) {
      document.documentElement.classList.add('motion-ready')
      observer = new IntersectionObserver(
        (entries) => {
          for (const entry of entries) {
            const el = entry.target
            if (!entry.isIntersecting) {
              el.classList.remove('in-view')
              continue
            }
            if (entry.intersectionRatio < 0.15 || el.classList.contains('in-view')) continue
            el.classList.add('in-view')
            callbacks.get(el)?.()
          }
        },
        { threshold: [0, 0.15], rootMargin: '0px 0px -5% 0px' },
      )
    }
  }

  nuxtApp.vueApp.directive('reveal', {
    getSSRProps: () => ({}),
    mounted(el: Element, binding) {
      const fn = typeof binding.value === 'function' ? binding.value : undefined
      if (!enabled || !observer) {
        el.classList.add('in-view')
        fn?.()
        return
      }
      callbacks.set(el, fn)
      observer.observe(el)
    },
    unmounted(el: Element) {
      observer?.unobserve(el)
    },
  })
})
