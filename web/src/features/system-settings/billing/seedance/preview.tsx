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
import { useMutation } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Input } from '@/components/ui/input'

import {
  type Config,
  type Quote,
  request,
  resolutionRows,
  defaultResolution,
} from './lib/catalog'
import { SeedanceSelect } from './seedance-select'

export function Preview({
  config,
  selected,
  select,
}: {
  config: Config
  selected: number
  select: (index: number) => void
}) {
  const { t } = useTranslation()
  const model = config.models[selected]
  const [params, setParams] = useState({
    user: 0,
    group: '',
    resolution: defaultResolution(model),
    at: '',
    tokens: 1000000,
    video: false,
  })
  const { data, error, mutate, isPending, reset } = useMutation({
    mutationFn: () =>
      request<Quote>('POST', { config, model: model.id, ...params }),
  })
  function change(values: Partial<typeof params>) {
    reset()
    setParams({ ...params, ...values })
  }
  return (
    <div className='space-y-5'>
      <div className='grid gap-4 sm:grid-cols-2'>
        <div className='grid min-w-0 gap-2'>
          {t('Model')}
          <SeedanceSelect
            className='w-full'
            label={t('Model')}
            value={selected}
            onChange={(index) => {
              select(index)
              change({ resolution: defaultResolution(config.models[index]) })
            }}
            items={config.models.flatMap((m, i) =>
              m.removed ? [] : [{ value: i, label: m.id }]
            )}
          />
        </div>
        <div className='grid min-w-0 gap-2'>
          {t('Resolution')}
          <SeedanceSelect
            className='w-full'
            label={t('Resolution')}
            value={params.resolution}
            onChange={(resolution) => change({ resolution })}
            items={resolutionRows(model).map((r) => ({ value: r, label: r }))}
          />
        </div>
        <label className='grid gap-2'>
          {t('User ID')}
          <Input
            type='number'
            min={1}
            value={params.user || ''}
            onChange={(e) => change({ user: Number(e.target.value) })}
          />
        </label>
        <label className='grid gap-2'>
          {t('Group')}
          <Input
            value={params.group}
            onChange={(e) => change({ group: e.target.value })}
          />
        </label>
        <label className='grid gap-2'>
          {t('Tokens')}
          <Input
            type='number'
            value={params.tokens || ''}
            min={1}
            max={1e9}
            onChange={(e) => change({ tokens: Number(e.target.value) })}
          />
        </label>
        <label className='grid gap-2'>
          {t('Beijing time')}
          <Input
            type='datetime-local'
            value={params.at}
            onChange={(e) => change({ at: e.target.value })}
          />
        </label>
      </div>
      <label className='flex items-center gap-2'>
        <Checkbox
          checked={params.video}
          onCheckedChange={(v) => change({ video: v })}
        />
        {t('Video input')}
      </label>
      <Button type='button' disabled={isPending} onClick={() => mutate()}>
        {t('Preview draft price')}
      </Button>
      {error && (
        <p role='alert' className='text-destructive'>
          {error.message}
        </p>
      )}
      {data && (
        <div
          className='bg-muted/50 space-y-2 rounded-xl border p-4 tabular-nums'
          aria-live='polite'
        >
          <div className='text-xl font-semibold'>
            ¥ {data.amount}{' '}
            <span className='text-muted-foreground text-sm'>
              {t('Quota')} {data.quota}
            </span>
          </div>
          <p>
            ¥ {data.quote.base} × {data.quote.multiplier} = ¥{' '}
            {Number(data.quote.price.toFixed(10))} / 1M tokens ·{' '}
            {t('Group ratio')} × {data.group_ratio}
          </p>
          <p>
            {data.quote.tier} · {data.quote.campaign || t('No discount')}
          </p>
        </div>
      )}
    </div>
  )
}
