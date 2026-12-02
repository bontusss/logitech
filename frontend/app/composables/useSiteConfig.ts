/**
 * Public destinations configured at runtime:
 * NUXT_PUBLIC_DEMO_URL and NUXT_PUBLIC_WHATSAPP_URL.
 */
export function useSiteConfig() {
  const config = useRuntimeConfig()

  const demoUrl = computed(() => (config.public.demoUrl as string) || '/book-demo')
  const whatsappUrl = computed(() => (config.public.whatsappUrl as string) || '')

  const whatsappHref = computed(() => whatsappUrl.value)

  const socialLinks = computed(() =>
    [
      { label: 'WhatsApp channel', href: config.public.socialWhatsappChannel },
      { label: 'Instagram', href: config.public.socialInstagram },
      { label: 'TikTok', href: config.public.socialTiktok },
      { label: 'Facebook', href: config.public.socialFacebook },
      { label: 'X', href: config.public.socialX },
      { label: 'LinkedIn', href: config.public.socialLinkedin },
    ].map((link) => ({ label: link.label, href: (link.href as string) || '' })),
  )

  return { demoUrl, whatsappUrl, whatsappHref, socialLinks }
}
