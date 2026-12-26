// Single place for marketplace service labels. Change wording here only.
export type ServiceLevel = 'standard' | 'same_day' | 'instant'
export type ServiceFilterValue = 'standard' | 'same_day' | 'express' | 'instant'

export const SERVICE_LABELS: Record<ServiceFilterValue, string> = {
  standard: 'Standard',
  same_day: 'Same-day',
  instant: 'Instant',
  express: 'Express',
}

// Express groups fast service levels. Change this map to move a level in or out.
export const EXPRESS_LEVELS: ServiceLevel[] = ['instant', 'same_day']

export function serviceLevelLabel(level: ServiceLevel | string): string {
  switch (level) {
    case 'instant':
      return SERVICE_LABELS.instant
    case 'same_day':
      return SERVICE_LABELS.same_day
    default:
      return SERVICE_LABELS.standard
  }
}

export function optionMatchesServiceFilter(level: ServiceLevel, filter: string): boolean {
  if (!filter) return true
  if (filter === 'express') return EXPRESS_LEVELS.includes(level)
  return level === filter
}

export function providerServiceBadges(levels: ServiceLevel[]): string[] {
  const badges: string[] = []
  const set = new Set(levels)
  if (set.has('standard')) badges.push(SERVICE_LABELS.standard)
  if (set.has('same_day') || set.has('instant')) badges.push(SERVICE_LABELS.express)
  if (set.has('same_day')) badges.push(SERVICE_LABELS.same_day)
  return badges
}

export const HANDOVER_LABELS = {
  rider_pickup: 'Pickup',
  hub_dropoff: 'Drop-off',
} as const

export const DELIVERY_LABELS = {
  doorstep: 'Doorstep',
  collection_point: 'Collection point',
} as const
