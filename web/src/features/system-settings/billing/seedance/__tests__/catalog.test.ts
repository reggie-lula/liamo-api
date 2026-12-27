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
import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'

import { describe, expect, it, vi } from 'vitest'

import {
  type Campaign,
  type Config,
  beijingInput,
  beijingMillis,
  campaignStatus,
  estimatedSize,
  defaultResolution,
  resolutionRows,
  restore,
  schema,
} from '../lib/catalog'

vi.mock('@/lib/api', () => ({ api: {} }))
const rule: Campaign = {
  name: 'Partner',
  enabled: true,
  models: ['doubao-seedance-2-6-flash-test'],
  audience: 'user',
  user_ids: [1, 2, 6],
  groups: [],
  resolutions: ['480p'],
  input: 'video',
  priority: 10,
  multiplier: 0.5,
  start: '2026-12-25T14:00',
  end: '2027-07-01T00:00',
}
const config: Config = {
  models: [
    {
      id: rule.models[0],
      enabled: true,
      legacy: false,
      auto: true,
      edit: true,
      extend: true,
      min_seconds: 4,
      max_seconds: 30,
      max_videos: 5,
      estimate_factor: 1,
      prices: {
        '480p': { normal: 31, video: 19 },
        '720p': { normal: 28, video: 17 },
      },
    },
  ],
  campaigns: [rule],
}
describe('Seedance JSON import', () => {
  it('loads the migration file into an empty draft and preserves the entire export', () => {
    const file = readFileSync(
      resolve(process.cwd(), '../configs/seedance.json'),
      'utf8'
    )
    const source = JSON.parse(file)
    const empty = schema.parse({ models: [], campaigns: [] })
    const draft = restore(empty, schema.parse(source))
    expect(draft.models).toHaveLength(7)
    expect(draft.campaigns).toHaveLength(5)
    const exported = JSON.stringify(draft, null, 2)
    expect(JSON.parse(exported)).toEqual(source)
    expect(empty).toEqual({ models: [], campaigns: [] })
  })

  it('rejects invalid alias ratios and conflicting legacy capabilities', () => {
    const invalid = structuredClone(config)
    invalid.models[0].prices['720p'].alias_ratios = { normal: 1, video: -1 }
    expect(schema.safeParse(invalid).success).toBe(false)
    expect(
      schema.safeParse({
        models: [{ ...config.models[0], legacy: true }],
        campaigns: [],
      }).success
    ).toBe(false)
  })
})

describe('Seedance campaigns', () => {
  it('uses the Beijing interval even in another browser time zone', () => {
    const start = Date.UTC(2026, 11, 25, 6)
    const end = Date.UTC(2027, 5, 30, 16)
    expect(beijingInput(start)).toBe(rule.start)
    expect(beijingMillis(rule.end)).toBe(end)
    expect(campaignStatus(rule, start - 1)).toBe('scheduled')
    expect(campaignStatus(rule, start)).toBe('active')
    expect(campaignStatus(rule, end - 1)).toBe('active')
    expect(campaignStatus(rule, end)).toBe('expired')
    expect(campaignStatus({ ...rule, enabled: false }, start)).toBe('paused')
  })
  it('rejects empty or conflicting targeting and invalid discounts', () => {
    expect(schema.safeParse(config).success).toBe(true)
    for (const change of [
      { user_ids: [] },
      { audience: 'all' },
      { multiplier: 0 },
      { multiplier: 1.01 },
      { end: rule.start },
      { models: [] },
    ]) {
      expect(
        schema.safeParse({ ...config, campaigns: [{ ...rule, ...change }] })
          .success
      ).toBe(false)
    }
  })
  it('restores the original prices and disables later models without mutating either version', () => {
    const updated = {
      ...config.models[0],
      prices: { '720p': { normal: 100, video: 60 } },
    }
    const extra = { ...updated, id: 'doubao-seedance-3-0-test' }
    const current = { models: [updated, extra], campaigns: [] }
    const result = restore(current, config)
    expect(result.models[0].prices['480p']).toEqual({ normal: 31, video: 19 })
    expect(result.models[1]).toEqual({
      ...extra,
      enabled: false,
      removed: true,
    })
    expect(extra.enabled).toBe(true)
    expect(result.campaigns).toEqual([rule])
    expect(config.models).toHaveLength(1)
  })
})

describe('Seedance price rows', () => {
  it('supports new resolutions and a default other than 720p', () => {
    const m = {
      ...config.models[0],
      default_resolution: '8k',
      prices: {
        '8k': { normal: 33, video: 18 },
        '1440p': { normal: 25, video: 12 },
      },
    }
    const next = { models: [m], campaigns: [{ ...rule, resolutions: ['8k'] }] }
    expect(schema.safeParse(next).success).toBe(true)
    expect(defaultResolution(m)).toBe('8k')
    expect(estimatedSize('8k')).toEqual({ width: 7680, height: 4320 })
    expect(estimatedSize('480p')).toEqual({ width: 854, height: 480 })
    expect(resolutionRows(m)).toEqual(['1440p', '8k'])
    expect(resolutionRows(config.models[0], m)).toEqual([
      '480p',
      '720p',
      '1440p',
      '8k',
    ])
  })
  it('rejects unknown, unpriced, unbounded or missing defaults', () => {
    const m = config.models[0]
    for (const edit of [
      { removed: true },
      { prices: {} },
      { default_resolution: '8k' },
      ...['8K', '17k', '8641p', '0p', 'oops'].map((r) => ({
        prices: { ...m.prices, [r]: { normal: 2, video: 1 } },
      })),
    ]) {
      expect(
        schema.safeParse({ models: [{ ...m, ...edit }], campaigns: [] }).success
      ).toBe(false)
    }
  })
})
