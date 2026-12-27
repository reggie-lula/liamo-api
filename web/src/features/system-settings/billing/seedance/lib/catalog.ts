/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@quantumnous.com
*/
import { z } from 'zod'

import { api } from '@/lib/api'

export const modelName = z
  .string()
  .regex(/^doubao-seedance-(?:[2-9]|[1-9][0-9]+)-[a-z0-9]+(-[a-z0-9]+)*$/)
  .max(100)

export function estimatedSize(name: string) {
  const match = /^([1-9][0-9]{0,3})(p|k)$/.exec(name)
  if (!match) return null
  const n = Number(match[1])
  if (match[2] === 'k') {
    return n <= 16 ? { width: n * 960, height: n * 540 } : null
  }
  if (n < 100 || n > 8640) return null
  return { width: Math.ceil((n * 8) / 9) * 2, height: n }
}

export function resolutionRows(...models: (Model | undefined)[]) {
  const names = models.flatMap((m) => (m ? Object.keys(m.prices) : []))
  return [...new Set(names)].sort(
    (a, b) =>
      (estimatedSize(a)?.height ?? 0) - (estimatedSize(b)?.height ?? 0) ||
      a.localeCompare(b)
  )
}

export function defaultResolution(model: { default_resolution?: string }) {
  return model.default_resolution || '720p'
}

const resolution = z.string().refine((r) => estimatedSize(r) !== null)
const pricePair = z.object({
  normal: z.number().min(0.000001).max(1e6),
  video: z.number().min(0.000001).max(1e6),
})
export const rate = pricePair.extend({ alias_ratios: pricePair.optional() })
const model = z
  .object({
    id: modelName,
    removed: z.boolean().optional(),
    default_resolution: resolution.optional(),
    enabled: z.boolean(),
    legacy: z.boolean(),
    edit: z.boolean(),
    extend: z.boolean(),
    auto: z.boolean(),
    min_seconds: z.number().int().min(1).max(30),
    max_seconds: z.number().int().min(1).max(30),
    max_videos: z.number().int().min(1).max(10),
    estimate_factor: z.number().min(0.01).max(100),
    prices: z.record(resolution, rate),
  })
  .refine(
    (m) =>
      m.min_seconds <= m.max_seconds &&
      (!m.edit || m.auto) &&
      (!m.legacy || !(m.auto || m.edit || m.extend)) &&
      !(m.removed && m.enabled) &&
      !!m.prices[defaultResolution(m)]
  )
const campaign = z
  .object({
    name: z.string().trim().min(1),
    enabled: z.boolean(),
    models: z.array(z.string()).min(1),
    audience: z.enum(['all', 'user', 'group']),
    user_ids: z.array(z.number().int().positive()),
    groups: z.array(z.string().min(1)),
    resolutions: z.array(resolution),
    input: z.enum(['any', 'video', 'none']),
    priority: z.number().int().min(0).max(9999),
    multiplier: z.number().min(0.000001).max(1),
    start: z.string(),
    end: z.string().min(1),
  })
  .refine(
    (c) =>
      c.start < c.end &&
      (c.audience === 'user') === c.user_ids.length > 0 &&
      (c.audience === 'group') === c.groups.length > 0
  )
export const schema = z.object({
  models: z
    .array(model)
    .max(100)
    .refine((ms) => new Set(ms.map((m) => m.id)).size === ms.length),
  campaigns: z.array(campaign).max(200),
})
export type Config = z.infer<typeof schema>
export type Model = Config['models'][number]
export type Campaign = Config['campaigns'][number]
export type Version = {
  revision: number
  config: Config
  updated_at: number
  updated_by: number
}
export type Catalog = Version & { history: Version[] }
export type Quote = {
  quote: {
    base: number
    multiplier: number
    price: number
    campaign: string
    tier: string
  }
  group_ratio: number
  amount: number
  quota: number
}
export const endpoint = '/api/option/seedance'
export async function request<T>(
  method: 'GET' | 'PUT' | 'POST',
  data?: unknown
) {
  const response = await api.request<{
    success: boolean
    message: string
    data: T
  }>({ method, url: method === 'POST' ? `${endpoint}/quote` : endpoint, data })
  if (!response.data.success) throw new Error(response.data.message)
  return response.data.data
}

// Keep models introduced after the selected revision registered but disabled.
// This prevents stale channel entries from falling back to general billing.
export function restore(current: Config, previous: Config): Config {
  const missing = current.models.filter(
    (m) => !previous.models.some((p) => p.id === m.id)
  )
  return {
    ...previous,
    models: [
      ...previous.models,
      ...missing.map((m) => ({ ...m, enabled: false, removed: true })),
    ],
  }
}
export function beijingMillis(value: string) {
  return Date.parse(`${value}:00+08:00`)
}
export function beijingInput(ms: number) {
  return new Date(ms + 8 * 3600000).toISOString().slice(0, 16)
}
export function campaignStatus(c: Campaign, now: number) {
  if (!c.enabled) return 'paused'
  if (now >= beijingMillis(c.end)) return 'expired'
  if (c.start && now < beijingMillis(c.start)) return 'scheduled'
  return 'active'
}
