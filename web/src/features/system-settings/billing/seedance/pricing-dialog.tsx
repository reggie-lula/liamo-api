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
import { useTranslation } from 'react-i18next'

import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'

import { estimatedSize, type Model, modelName, rate } from './lib/catalog'

type PricingDialogProps = {
  mode: 'new' | 'copy' | 'row'
  current?: Model
  models: Model[]
  onClose: () => void
  onAdd: (next: Model) => void
}

export function PricingDialog({
  mode,
  current,
  models,
  onClose,
  onAdd,
}: PricingDialogProps) {
  const { t } = useTranslation()
  const [name, setName] = useState(mode === 'copy' ? (current?.id ?? '') : '')
  const [resolution, setResolution] = useState(mode === 'new' ? '720p' : '')
  const [normal, setNormal] = useState('')
  const [video, setVideo] = useState('')
  const size = estimatedSize(resolution)
  const duplicate =
    mode === 'row'
      ? !!current?.prices[resolution]
      : models.some((m) => m.id === name)
  const validName = mode === 'row' || modelName.safeParse(name).success
  const price = { normal: Number(normal), video: Number(video) }
  const validPrice = mode === 'copy' || (size && rate.safeParse(price).success)
  const title = {
    new: t('Add model'),
    copy: t('Copy as new model'),
    row: t('Add resolution'),
  }[mode]

  function add() {
    if (!validName || !validPrice || duplicate) return
    if (mode === 'row' && current) {
      onAdd({ ...current, prices: { ...current.prices, [resolution]: price } })
    } else if (mode === 'copy' && current) {
      onAdd({
        ...current,
        id: name,
        legacy: false,
        auto: current.legacy || current.auto,
        edit: current.legacy || current.edit,
        extend: current.legacy || current.extend,
        enabled: true,
        // Historical alias multipliers belong only to the source model.
        prices: Object.fromEntries(
          Object.entries(current.prices).map(([r, { normal, video }]) => [
            r,
            { normal, video },
          ])
        ),
      })
    } else if (mode === 'new') {
      onAdd({
        id: name,
        enabled: true,
        legacy: false,
        auto: true,
        edit: false,
        extend: false,
        min_seconds: 4,
        max_seconds: 30,
        max_videos: 5,
        estimate_factor: 1,
        default_resolution: resolution,
        prices: { [resolution]: price },
      })
    }
  }

  return (
    <Dialog
      open
      onOpenChange={(open) => {
        if (!open) onClose()
      }}
    >
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{title}</DialogTitle>
          <DialogDescription className='break-all'>
            {mode === 'row'
              ? current?.id
              : t(
                  'Use the same Ark protocol. Add the model to a channel after publishing.'
                )}
          </DialogDescription>
        </DialogHeader>
        {mode !== 'row' && (
          <label className='grid gap-2 text-sm'>
            {t('Model name')}
            <Input
              placeholder='doubao-seedance-…'
              maxLength={100}
              value={name}
              onChange={(e) => setName(e.target.value.trim())}
            />
            {name && !validName && (
              <span className='text-destructive text-xs'>
                {t('Invalid model ID. Example')} doubao-seedance-3-0-test
              </span>
            )}
          </label>
        )}
        {mode !== 'copy' && (
          <>
            <label className='grid gap-2 text-sm'>
              {t('Resolution')}
              <Input
                placeholder='1440p / 8k'
                value={resolution}
                onChange={(e) =>
                  setResolution(e.target.value.trim().toLowerCase())
                }
              />
            </label>
            <p className='text-muted-foreground text-xs'>
              {size
                ? `${t('Estimated size')} · ${size.width} × ${size.height}`
                : t('Use 100p–8640p or 1k–16k. Check upstream support first.')}
            </p>
            <fieldset className='grid gap-3 sm:grid-cols-2'>
              <legend className='mb-2 text-sm'>
                {t('Pricing')} · ¥ / 1M tokens
              </legend>
              <label className='grid gap-2 text-sm'>
                {t('No video input')}
                <Input
                  type='number'
                  min={0.000001}
                  max={1e6}
                  step='any'
                  value={normal}
                  onChange={(e) => setNormal(e.target.value)}
                />
              </label>
              <label className='grid gap-2 text-sm'>
                {t('Video input')}
                <Input
                  type='number'
                  min={0.000001}
                  max={1e6}
                  step='any'
                  value={video}
                  onChange={(e) => setVideo(e.target.value)}
                />
              </label>
            </fieldset>
          </>
        )}
        {duplicate && (
          <p role='alert' className='text-destructive text-sm'>
            {t('This entry already exists.')}
          </p>
        )}
        <DialogFooter>
          <Button type='button' variant='outline' onClick={onClose}>
            {t('Cancel')}
          </Button>
          <Button
            type='button'
            onClick={add}
            disabled={!validName || !validPrice || duplicate}
          >
            {t('Add')}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
