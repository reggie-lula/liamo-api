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
import { useEffect, useState } from 'react'
import { useFieldArray, useFormContext } from 'react-hook-form'
import { useTranslation } from 'react-i18next'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Input } from '@/components/ui/input'
import { Switch } from '@/components/ui/switch'

import {
  beijingInput,
  beijingMillis,
  campaignStatus,
  type Campaign,
  type Config,
  resolutionRows,
} from './lib/catalog'
import { SeedanceSelect } from './seedance-select'

function Status({ rule, now }: { rule: Campaign; now: number }) {
  const { t } = useTranslation()
  const state = campaignStatus(rule, now)
  const until = beijingMillis(state === 'scheduled' ? rule.start : rule.end)
  const seconds = Math.ceil((until - now) / 1000)
  const clock = [
    Math.floor(seconds / 3600) % 24,
    Math.floor(seconds / 60) % 60,
    seconds % 60,
  ]
    .map((x) => String(x).padStart(2, '0'))
    .join(':')
  return (
    <span className='flex flex-wrap items-center gap-2'>
      <Badge variant={state === 'active' ? 'default' : 'secondary'}>
        {
          {
            active: t('Active'),
            expired: t('Expired'),
            scheduled: t('Scheduled'),
            paused: t('Paused'),
          }[state]
        }
      </Badge>
      {seconds > 0 && rule.enabled && (
        <span className='text-muted-foreground text-xs tabular-nums'>
          {seconds >= 86400 && `${Math.floor(seconds / 86400)} ${t('days')} `}
          {clock}
        </span>
      )}
    </span>
  )
}
export function Campaigns({
  config,
  model,
}: {
  config: Config
  model?: string
}) {
  const { t } = useTranslation()
  const { setValue, register, control } = useFormContext<Config>()
  const { fields, append, remove } = useFieldArray({
    control,
    name: 'campaigns',
  })
  const [index, setIndex] = useState(0)
  const [now, setNow] = useState(() => Date.now())
  useEffect(() => {
    const timer = setInterval(() => setNow(Date.now()), 1000)
    return () => clearInterval(timer)
  }, [])
  const rules = config.campaigns
  const rule = rules[index]
  const base = `campaigns.${index}` as const
  const dirty = { shouldDirty: true }
  const matching = config.models.filter((m) => rule?.models.includes(m.id))
  const choices = resolutionRows(...matching).filter((r) =>
    matching.every((m) => m.prices[r])
  )
  const filters = [...new Set([...choices, ...(rule?.resolutions ?? [])])]
  function add() {
    if (!model) return
    const next: Campaign = {
      name: '',
      models: [model],
      enabled: true,
      priority: 0,
      input: 'any',
      audience: 'user',
      user_ids: [],
      groups: [],
      resolutions: [],
      start: beijingInput(now),
      end: beijingInput(now + 86400000),
      multiplier: 0.8,
    }
    append(next, { shouldFocus: false })
    setIndex(rules.length)
  }
  return (
    <div className='space-y-4'>
      <div className='flex flex-wrap items-center justify-between gap-2'>
        <p className='text-muted-foreground'>
          {t(
            'User > account group > everyone. Higher priority wins, then first listed. Discounts never stack.'
          )}
        </p>
        <Button type='button' variant='outline' onClick={add} disabled={!model}>
          {t('New campaign')}
        </Button>
      </div>
      <div className='grid gap-4 xl:grid-cols-[minmax(14rem,1fr)_2fr]'>
        <div className='grid max-h-80 content-start gap-2 overflow-auto xl:max-h-[38rem]'>
          {rules.map((r, i) => (
            <button
              type='button'
              aria-pressed={i === index}
              key={fields[i].id}
              onClick={() => setIndex(i)}
              className='hover:bg-muted aria-pressed:border-primary aria-pressed:bg-muted/60 grid gap-1.5 rounded-xl border p-3 text-start'
            >
              <span className='flex justify-between gap-2 font-medium'>
                <span className='break-all'>{r.name || t('New campaign')}</span>
                <span>×{r.multiplier}</span>
              </span>
              <Status rule={r} now={now} />
            </button>
          ))}
        </div>
        {rule && (
          <div
            key={fields[index].id}
            className='min-w-0 space-y-4 rounded-xl border p-4'
          >
            <div className='flex items-center gap-3'>
              <Input
                aria-label={t('Name')}
                placeholder={t('Name')}
                {...register(`${base}.name`)}
              />
              <Switch
                aria-label={t('Enabled')}
                checked={rule.enabled}
                onCheckedChange={(v) => setValue(`${base}.enabled`, v, dirty)}
              />
              <Button
                variant='ghost'
                type='button'
                onClick={() => {
                  setIndex(0)
                  remove(index)
                }}
              >
                {t('Remove')}
              </Button>
            </div>
            <div className='grid gap-3 sm:grid-cols-2'>
              <label className='grid gap-2'>
                {t('Price multiplier (0.8 = 20% off)')}
                <Input
                  type='number'
                  step='any'
                  min={0.000001}
                  max={1}
                  {...register(`${base}.multiplier`, { valueAsNumber: true })}
                />
              </label>
              <label className='grid gap-2'>
                {t('Priority')}
                <Input
                  type='number'
                  min={0}
                  max={9999}
                  {...register(`${base}.priority`, { valueAsNumber: true })}
                />
              </label>
              <div className='grid min-w-0 gap-2'>
                {t('Audience')}
                <SeedanceSelect<Campaign['audience']>
                  className='w-full'
                  label={t('Audience')}
                  value={rule.audience}
                  onChange={(audience) => {
                    setValue(`${base}.audience`, audience, dirty)
                    setValue(`${base}.user_ids`, [], dirty)
                    setValue(`${base}.groups`, [], dirty)
                  }}
                  items={[
                    { value: 'user', label: t('User ID') },
                    { value: 'group', label: t('Group') },
                    { value: 'all', label: t('Everyone') },
                  ]}
                />
              </div>
              {rule.audience !== 'all' && (
                <label key={rule.audience} className='grid gap-2'>
                  {rule.audience === 'user' ? t('User ID') : t('Group')} ·{' '}
                  {t('Comma separated')}
                  <Input
                    defaultValue={(rule.audience === 'user'
                      ? rule.user_ids
                      : rule.groups
                    ).join(', ')}
                    onChange={(e) => {
                      const list = e.target.value
                        .split(/[,，\s]+/)
                        .filter(Boolean)
                      if (rule.audience === 'user') {
                        setValue(
                          `${base}.user_ids`,
                          list.map((id) =>
                            /^[1-9]\d*$/.test(id) ? Number(id) : Number.NaN
                          ),
                          dirty
                        )
                      } else setValue(`${base}.groups`, list, dirty)
                    }}
                  />
                </label>
              )}
            </div>
            <fieldset>
              <legend className='mb-2'>{t('Models')}</legend>
              <div className='grid max-h-40 gap-2 overflow-auto p-1'>
                {config.models
                  .filter((m) => !m.removed || rule.models.includes(m.id))
                  .map(({ id, removed }) => (
                    <label
                      key={id}
                      className='flex items-center gap-2 break-all'
                    >
                      <Checkbox
                        checked={rule.models.includes(id)}
                        onCheckedChange={(v) =>
                          setValue(
                            `${base}.models`,
                            v
                              ? [...rule.models, id]
                              : rule.models.filter((x) => x !== id),
                            dirty
                          )
                        }
                      />
                      {id} {removed && t('Removed')}
                    </label>
                  ))}
              </div>
            </fieldset>
            <div className='flex flex-wrap items-center gap-3'>
              <SeedanceSelect<Campaign['input']>
                label={t('Video input')}
                value={rule.input}
                onChange={(input) => setValue(`${base}.input`, input, dirty)}
                items={[
                  { value: 'any', label: t('All') },
                  { value: 'none', label: t('No video input') },
                  { value: 'video', label: t('Video input') },
                ]}
              />
              {filters.map((r) => (
                <label className='flex items-center gap-1.5' key={r}>
                  <Checkbox
                    checked={rule.resolutions.includes(r)}
                    onCheckedChange={(v) =>
                      setValue(
                        `${base}.resolutions`,
                        v
                          ? [...rule.resolutions, r]
                          : rule.resolutions.filter((x) => x !== r),
                        dirty
                      )
                    }
                  />
                  {r} {!choices.includes(r) && t('Removed')}
                </label>
              ))}
            </div>
            <p className='text-muted-foreground text-xs'>
              {t(
                'Leave resolutions empty for all tiers. Times use Beijing time and exclude the end minute.'
              )}
            </p>
            <div className='grid gap-3 sm:grid-cols-2'>
              {(['start', 'end'] as const).map((k) => (
                <label key={k} className='grid min-w-0 gap-2'>
                  {k === 'start' ? t('Start time') : t('End time')}
                  <Input type='datetime-local' {...register(`${base}.${k}`)} />
                </label>
              ))}
            </div>
          </div>
        )}
      </div>
    </div>
  )
}
