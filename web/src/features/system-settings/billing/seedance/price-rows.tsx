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
import { Input } from '@/components/ui/input'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'

import {
  type Campaign,
  type Config,
  type Model,
  defaultResolution,
  estimatedSize,
  resolutionRows,
} from './lib/catalog'

export function PriceRows({
  model,
  index,
  campaigns,
  onAdd,
}: {
  model: Model
  index: number
  campaigns: Campaign[]
  onAdd: () => void
}) {
  const { t } = useTranslation()
  const { register, setValue } = useFormContext<Config>()
  const [removing, setRemoving] = useState('')
  const rows = resolutionRows(model)
  const current = defaultResolution(model)
  const next = removing === current ? rows.find((r) => r !== removing) : current
  const path = `models.${index}` as const
  const linked = campaigns.filter(
    (c) =>
      c.enabled &&
      c.models.includes(model.id) &&
      c.resolutions.includes(removing)
  )
  const dirty = { shouldDirty: true }
  function remove() {
    if (!next || linked.length || !removing) return
    const prices = { ...model.prices }
    delete prices[removing]
    if (next !== current) setValue(`${path}.default_resolution`, next, dirty)
    setValue(`${path}.prices`, prices, dirty)
    setRemoving('')
  }
  return (
    <div className='space-y-2'>
      <div className='flex flex-wrap items-center justify-between gap-2'>
        <p className='font-medium'>{t('Pricing')} · ¥ / 1M tokens</p>
        <Button type='button' variant='outline' size='sm' onClick={onAdd}>
          {t('Add resolution')}
        </Button>
      </div>
      <div className='rounded-xl border'>
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>{t('Resolution')}</TableHead>
              <TableHead>{t('No video input')}</TableHead>
              <TableHead>{t('Video input')}</TableHead>
              <TableHead className='text-end'>{t('Actions')}</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {rows.map((r) => {
              const size = estimatedSize(r)
              return (
                <TableRow key={r}>
                  <TableCell>
                    <div className='font-medium'>{r}</div>
                    {size && (
                      <div className='text-muted-foreground text-xs tabular-nums'>
                        {size.width} × {size.height}
                      </div>
                    )}
                  </TableCell>
                  {(['normal', 'video'] as const).map((key) => (
                    <TableCell key={key}>
                      <Input
                        aria-label={`${r} ${key === 'normal' ? t('No video input') : t('Video input')}`}
                        className='min-w-20 tabular-nums'
                        type='number'
                        step='any'
                        min={0.000001}
                        max={1e6}
                        {...register(`${path}.prices.${r}.${key}`, {
                          valueAsNumber: true,
                        })}
                      />
                    </TableCell>
                  ))}
                  <TableCell>
                    <div className='flex flex-wrap items-center justify-end gap-1'>
                      {current === r ? (
                        <span className='text-muted-foreground px-2 text-xs'>
                          {t('Default')}
                        </span>
                      ) : (
                        <Button
                          type='button'
                          size='sm'
                          variant='ghost'
                          aria-label={`${t('Set as default')} ${r}`}
                          onClick={() =>
                            setValue(`${path}.default_resolution`, r, dirty)
                          }
                        >
                          {t('Set as default')}
                        </Button>
                      )}
                      <Button
                        type='button'
                        variant='ghost'
                        size='sm'
                        className='text-destructive'
                        disabled={rows.length === 1}
                        aria-label={`${t('Delete')} ${r}`}
                        onClick={() => setRemoving(r)}
                      >
                        {t('Delete')}
                      </Button>
                    </div>
                  </TableCell>
                </TableRow>
              )
            })}
          </TableBody>
        </Table>
      </div>
      {rows.length === 1 && (
        <p className='text-muted-foreground text-xs'>
          {t('Keep at least one priced resolution.')}
        </p>
      )}
      <ConfirmDialog
        open={!!removing}
        onOpenChange={(open) => {
          if (!open) setRemoving('')
        }}
        destructive
        title={`${t('Delete')} ${removing}`}
        desc={
          <span className='grid gap-2'>
            <strong className='break-all'>{model.id}</strong>
            {linked.length > 0 ? (
              <span>
                {t(
                  'Pause these campaigns or change their resolution filters first.'
                )}{' '}
                {linked.map((c) => c.name).join(' · ')}
              </span>
            ) : (
              <>
                {t(
                  'After saving, new requests for this resolution will be rejected.'
                )}
                {removing === current && (
                  <span>
                    {t('Default')} · {current} → {next}
                  </span>
                )}
              </>
            )}
          </span>
        }
        disabled={linked.length > 0}
        confirmText={t('Delete')}
        handleConfirm={remove}
      />
    </div>
  )
}
