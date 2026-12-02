// Scroll-in animations for the public pages.
// v-reveal adds "in-view" to an element the first time it scrolls into view.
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
            if (!entry.isIntersecting) continue
            entry.target.classList.add('in-view')
            callbacks.get(entry.target)?.()
            observer?.unobserve(entry.target)
          }
        },
        { threshold: 0.25, rootMargin: '0px 0px -8% 0px' },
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
