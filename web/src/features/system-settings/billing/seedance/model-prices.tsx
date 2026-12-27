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
import { useState } from 'react'
import { useFormContext } from 'react-hook-form'
import { useTranslation } from 'react-i18next'

import { ConfirmDialog } from '@/components/confirm-dialog'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Input } from '@/components/ui/input'
import { Switch } from '@/components/ui/switch'

import type { Campaign, Config, Model } from './lib/catalog'
import { PriceRows } from './price-rows'
import { PricingDialog } from './pricing-dialog'
import { SeedanceSelect } from './seedance-select'

export function ModelPrices({
  models,
  selected,
  select,
  published,
  campaigns,
}: {
  models: Model[]
  selected: number
  select: (i: number) => void
  published: Model[]
  campaigns: Campaign[]
}) {
  const { t } = useTranslation()
  const { setValue, register } = useFormContext<Config>()
  const [dialog, setDialog] = useState<
    'new' | 'copy' | 'row' | 'remove' | null
  >(null)
  const m = models[selected]
  const base = `models.${selected}` as const
  const dirty = { shouldDirty: true }
  const removed = models.filter((x) => x.removed)
  const existing = published.find((x) => x.id === m?.id)
  const linked = campaigns.some((c) => c.models.includes(m?.id))
  function remove() {
    // Keep published IDs for stale channel mappings and in-flight tasks.
    const next =
      existing || linked
        ? models.map((x) =>
            x.id === m.id ? { ...x, removed: true, enabled: false } : x
          )
        : models.filter((x) => x.id !== m.id)
    setValue('models', next, dirty)
    select(next.findIndex((x) => !x.removed))
    setDialog(null)
  }
  return (
    <div className='space-y-5'>
      <div className='flex flex-wrap items-center gap-2'>
        {m && (
          <SeedanceSelect
            className='min-w-0 flex-1 basis-64'
            label={t('Model')}
            value={selected}
            onChange={select}
            items={models.flatMap((x, i) =>
              x.removed
                ? []
                : [
                    {
                      value: i,
                      label: x.enabled ? x.id : `${x.id} · ${t('Disabled')}`,
                    },
                  ]
            )}
          />
        )}
        <Button
          type='button'
          variant='outline'
          onClick={() => setDialog('new')}
        >
          {t('Add model')}
        </Button>
        {m && (
          <>
            <Button
              type='button'
              variant='outline'
              onClick={() => setDialog('copy')}
            >
              {t('Copy as new model')}
            </Button>
            <Button
              type='button'
              variant='outline'
              className='text-destructive'
              onClick={() => setDialog('remove')}
            >
              {t('Remove model')}
            </Button>
          </>
        )}
      </div>
      {!m && removed.length === 0 && (
        <p className='text-muted-foreground text-sm'>
          {t('No models configured. Use Add model to get started.')}
        </p>
      )}
      {removed.length > 0 && (
        <details className='rounded-lg border p-3'>
          <summary className='cursor-pointer text-sm'>
            {t('Removed')} · {removed.length}
          </summary>
          {removed.map((x) => (
            <div
              className='mt-2 flex flex-wrap items-center justify-between gap-2'
              key={x.id}
            >
              <span className='break-all'>{x.id}</span>
              <Button
                type='button'
                variant='outline'
                size='sm'
                onClick={() => {
                  const i = models.findIndex((y) => y.id === x.id)
                  const restored = { ...x, enabled: false }
                  delete restored.removed
                  setValue(`models.${i}`, restored, dirty)
                  select(i)
                }}
              >
                {t('Restore disabled')}
              </Button>
            </div>
          ))}
        </details>
      )}
      {dialog && dialog !== 'remove' && (
        <PricingDialog
          mode={dialog}
          current={m}
          models={models}
          onClose={() => setDialog(null)}
          onAdd={(next) => {
            if (dialog === 'row') setValue(`${base}.prices`, next.prices, dirty)
            else {
              setValue('models', [...models, next], dirty)
              select(models.length)
            }
            setDialog(null)
          }}
        />
      )}
      {m && (
        <div key={m.id} className='space-y-5'>
          <ConfirmDialog
            open={dialog === 'remove'}
            onOpenChange={(open) => {
              if (!open) setDialog(null)
            }}
            title={t('Remove model')}
            destructive
            desc={
              <span className='grid gap-2'>
                <strong className='break-all'>{m.id}</strong>
                {existing || linked
                  ? t(
                      'Saving stops new requests. You can restore the model later. Existing tasks keep their prices.'
                    )
                  : t('Remove this draft model?')}
              </span>
            }
            confirmText={t('Remove')}
            handleConfirm={remove}
          />
          <div className='flex flex-wrap items-center gap-4'>
            <label className='flex items-center gap-2'>
              <Switch
                checked={m.enabled}
                onCheckedChange={(v) => setValue(`${base}.enabled`, v, dirty)}
              />
              {m.enabled ? t('Enabled') : t('Disabled')}
            </label>
            {!m.legacy &&
              (['auto', 'edit', 'extend'] as const).map((key) => (
                <label key={key} className='flex items-center gap-2'>
                  <Checkbox
                    checked={m[key]}
                    disabled={key === 'auto' && m.edit}
                    onCheckedChange={(v) => {
                      setValue(`${base}.${key}`, v, dirty)
                      if (key === 'edit' && v) {
                        setValue(`${base}.auto`, true, dirty)
                      }
                    }}
                  />
                  {
                    {
                      auto: t('Auto duration'),
                      edit: t('Video editing'),
                      extend: t('Video extension'),
                    }[key]
                  }
                </label>
              ))}
          </div>
          <div className='grid gap-3 sm:grid-cols-2 xl:grid-cols-4'>
            {!m.legacy &&
              (['min_seconds', 'max_seconds', 'max_videos'] as const).map(
                (key, i) => (
                  <label key={key} className='grid gap-2'>
                    {
                      [
                        t('Min seconds'),
                        t('Max seconds'),
                        t('Reference video limit'),
                      ][i]
                    }
                    <Input
                      type='number'
                      min={1}
                      max={i === 2 ? 10 : 30}
                      {...register(`${base}.${key}`, { valueAsNumber: true })}
                    />
                  </label>
                )
              )}
            <label className='grid gap-2'>
              {t('Estimate multiplier')}
              <Input
                type='number'
                min={0.01}
                max={100}
                step='any'
                {...register(`${base}.estimate_factor`, {
                  valueAsNumber: true,
                })}
              />
            </label>
          </div>
          <PriceRows
            model={m}
            index={selected}
            campaigns={campaigns}
            onAdd={() => setDialog('row')}
          />
          <p className='text-muted-foreground'>
            {t(
              'Prices lock at submission. Final charges use actual tokens. Seedance 1.x keeps standard pricing.'
            )}
          </p>
        </div>
      )}
    </div>
  )
}
