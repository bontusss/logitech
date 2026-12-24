import tailwindcss from '@tailwindcss/vite'

// Public origin used for absolute social-share URLs.
const SITE_URL = process.env.NUXT_PUBLIC_SITE_URL ?? 'https://bolapp.ng'

export default defineNuxtConfig({
  compatibilityDate: '2025-07-15',
  devtools: { enabled: false },
  css: ['~/assets/css/fonts.css', '~/assets/css/main.css', '~/assets/css/motion.css'],
  vite: {
    plugins: [tailwindcss()],
  },
  app: {
    head: {
      script: [
        {
          innerHTML:
            "try{const d=localStorage.getItem('bol-theme');const dark=d==='dark'||(d!=='light'&&matchMedia('(prefers-color-scheme: dark)').matches);if(dark)document.documentElement.classList.add('dark');const m=document.querySelector('meta[name=theme-color]');if(m)m.setAttribute('content',dark?'#16171a':'#f1efea')}catch{}",
        },
      ],
      htmlAttrs: { lang: 'en' },
      title: 'BOL',
      meta: [
        { name: 'viewport', content: 'width=device-width, initial-scale=1' },
        { name: 'color-scheme', content: 'light dark' },
        { name: 'theme-color', content: '#f1efea', id: 'theme-color' },
        { name: 'mobile-web-app-capable', content: 'yes' },
        { name: 'apple-mobile-web-app-capable', content: 'yes' },
        { name: 'apple-mobile-web-app-status-bar-style', content: 'default' },
        { name: 'apple-mobile-web-app-title', content: 'BOL' },
        {
          name: 'description',
          content:
            'See what each logistics company charges, pick one, and track your goods till they reach.',
        },
        { property: 'og:type', content: 'website' },
        { property: 'og:site_name', content: 'BOL' },
        { property: 'og:url', content: `${SITE_URL}/` },
        { property: 'og:title', content: 'Find the right logistics company for your goods.' },
        {
          property: 'og:description',
          content: 'See what each logistics company charges, pick one, and track your goods till they reach.',
        },
        // The picture shown when a link to the site is shared (WhatsApp, Facebook, X, LinkedIn)
        { property: 'og:image', content: `${SITE_URL}/og-image.png` },
        { property: 'og:image:width', content: '1200' },
        { property: 'og:image:height', content: '630' },
        { property: 'og:image:alt', content: 'BOL: find the right logistics company for your goods.' },
        { name: 'twitter:card', content: 'summary_large_image' },
        { name: 'twitter:image', content: `${SITE_URL}/og-image.png` },
      ],
      link: [
        // The display face carries every public heading, so load it first.
        {
          rel: 'preload',
          href: '/fonts/jost/jost-latin.woff2',
          as: 'font',
          type: 'font/woff2',
          crossorigin: 'anonymous',
        },
        { rel: 'icon', href: '/favicon.ico', sizes: 'any' },
        { rel: 'icon', type: 'image/png', sizes: '32x32', href: '/favicon-32x32.png' },
        { rel: 'apple-touch-icon', sizes: '180x180', href: '/apple-touch-icon.png' },
        { rel: 'manifest', href: '/site.webmanifest' },
      ],
    },
  },
  runtimeConfig: {
    public: {
      // Booking page or contact form for logistics businesses.
      demoUrl: process.env.NUXT_PUBLIC_DEMO_URL ?? '/book-demo',
      // Full click-to-chat URL (https://wa.me/<number>) once a number is confirmed.
      whatsappUrl: process.env.NUXT_PUBLIC_WHATSAPP_URL ?? 'https://wa.me/2348061977760',
      // Social pages for the footer. Leave empty until each page exists;
      // the footer shows an empty one as a plain label instead of a link.
      socialWhatsappChannel:
        process.env.NUXT_PUBLIC_SOCIAL_WHATSAPP_CHANNEL ?? 'https://whatsapp.com/channel/0029Vb9PAylAzNbsZGvxgS01',
      socialInstagram: process.env.NUXT_PUBLIC_SOCIAL_INSTAGRAM ?? '',
      socialTiktok: process.env.NUXT_PUBLIC_SOCIAL_TIKTOK ?? '',
      socialFacebook: process.env.NUXT_PUBLIC_SOCIAL_FACEBOOK ?? '',
      socialX: process.env.NUXT_PUBLIC_SOCIAL_X ?? '',
      socialLinkedin: process.env.NUXT_PUBLIC_SOCIAL_LINKEDIN ?? '',
      // Gin API base. Use /api/v1 when the app and API share an origin.
      apiBase: process.env.NUXT_PUBLIC_API_BASE ?? '/api/v1',
      // Base domain used to resolve company branding from the left-most host label.
      appDomain: process.env.NUXT_PUBLIC_APP_DOMAIN ?? 'localhost',
      // Cloudflare Turnstile site key (public); verification is enforced by the API.
      turnstileSiteKey:
        process.env.NUXT_PUBLIC_TURNSTILE_SITE_KEY ?? '0x4AAAAAAGYCL3DXxHq0brw6',
    },
  },
  // Dev-only: forward relative /api/v1 calls to the local Go API. This keeps
  // the app working when Nuxt dev runs without NUXT_PUBLIC_API_BASE (for
  // example plain `npm run dev` in frontend/), which otherwise sends API calls
  // to the Nuxt dev server and returns its 404 page.
  nitro: {
    devProxy: {
      '/api/v1': {
        target: process.env.NUXT_DEV_API_PROXY ?? 'http://localhost:8080/api/v1',
        changeOrigin: true,
      },
    },
  },
  routeRules: {
    '/sign-in': { redirect: '/login' },
  },
})
