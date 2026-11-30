import type { CompanyBranding } from '~/types/auth'

export interface StoredFile {
  id: string
  kind: string
  url?: string
  original_name: string
  content_type: string
  size_bytes: number
  visibility: 'public' | 'private'
  status: string
  created_at: string
}

interface PresignResponse {
  file: StoredFile
  upload_url: string
  headers?: Record<string, string>
  expires_in: number
  complete_url: string
}

export interface CompleteResponse {
  file: StoredFile
  branding?: CompanyBranding
  photo_urls?: string[]
}

const BRANDING_KINDS = new Set(['logo', 'favicon', 'banner'])

// Browser-side limits mirror the API rules so users get an immediate message.
export const UPLOAD_LIMITS: Record<string, { maxBytes: number; accept: string; label: string }> = {
  logo: { maxBytes: 5 << 20, accept: 'image/png,image/jpeg,image/webp', label: 'PNG, JPG or WebP up to 5 MB' },
  favicon: { maxBytes: 1 << 20, accept: 'image/png,image/x-icon,image/webp,image/jpeg', label: 'PNG, ICO, JPG or WebP up to 1 MB' },
  banner: { maxBytes: 8 << 20, accept: 'image/png,image/jpeg,image/webp', label: 'PNG, JPG or WebP up to 8 MB' },
  company_photo: { maxBytes: 8 << 20, accept: 'image/png,image/jpeg,image/webp', label: 'PNG, JPG or WebP up to 8 MB' },
  package_photo: { maxBytes: 10 << 20, accept: 'image/png,image/jpeg,image/webp', label: 'PNG, JPG or WebP up to 10 MB' },
}

export function useUploads() {
  const { api, baseURL } = useApi()

  async function uploadCompanyFile(file: File, kind: string): Promise<CompleteResponse> {
    const path = BRANDING_KINDS.has(kind) ? '/companies/me/uploads/branding' : '/companies/me/uploads'
    const presigned = await api<PresignResponse>(path, {
      method: 'POST',
      body: {
        kind,
        filename: file.name,
        content_type: file.type,
        size_bytes: file.size,
      },
    })
    await putObject(presigned.upload_url, file, presigned.headers)
    return await api<CompleteResponse>(presigned.complete_url, { method: 'POST', body: {} })
  }

  async function uploadBookingPhoto(slug: string, file: File): Promise<StoredFile> {
    const path = `/public/book/${encodeURIComponent(slug)}/uploads`
    const presigned = await $fetch<PresignResponse>(path, {
      baseURL,
      method: 'POST',
      body: {
        filename: file.name,
        content_type: file.type,
        size_bytes: file.size,
      },
    })
    await putObject(presigned.upload_url, file, presigned.headers)
    await $fetch(presigned.complete_url, { baseURL, method: 'POST', body: {} })
    return presigned.file
  }

  return { uploadCompanyFile, uploadBookingPhoto }
}

async function putObject(url: string, file: File, headers?: Record<string, string>) {
  const response = await fetch(url, { method: 'PUT', headers, body: file })
  if (!response.ok) {
    throw new Error(`The file could not be uploaded (${response.status}).`)
  }
}
