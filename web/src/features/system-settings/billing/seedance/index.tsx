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
import { zodResolver } from '@hookform/resolvers/zod'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { FormProvider, useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { ConfirmDialog } from '@/components/confirm-dialog'
import { Button } from '@/components/ui/button'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'

import { Campaigns } from './campaigns'
import {
  type Catalog,
  type Config,
  endpoint,
  request,
  resolutionRows,
  defaultResolution,
  restore,
  schema,
} from './lib/catalog'
import { ModelPrices } from './model-prices'
import { Preview } from './preview'
import { SeedanceSelect } from './seedance-select'

export function SeedanceSettings() {
  const { t } = useTranslation()
  const { data, error } = useQuery({
    queryKey: [endpoint],
    queryFn: () => request<Catalog>('GET'),
    refetchOnWindowFocus: false,
    refetchOnReconnect: false,
    gcTime: 0,
  })
  if (error) return <p role='alert'>{error.message}</p>
  if (!data) return <p>{t('Loading...')}</p>
  return <Editor key={data.revision} catalog={data} />
}
function Editor({ catalog }: { catalog: Catalog }) {
  const { t } = useTranslation()
  const cache = useQueryClient()
  const form = useForm<Config>({
    resolver: zodResolver(schema),
    defaultValues: catalog.config,
  })
  const config = form.watch()
  const [selection, select] = useState(config.models.length - 1)
  const count = config.models.filter((m) => !m.removed).length
  const selected =
    config.models[selection] && !config.models[selection].removed
      ? selection
      : config.models.findIndex((m) => !m.removed)
  const [draft, confirm] = useState<Config>()
  const [generation, refresh] = useState(0)
  const save = useMutation({
    mutationFn: (values: Config) =>
      request<Catalog>('PUT', { revision: catalog.revision, config: values }),
    onSuccess: (data) => {
      cache.setQueryData([endpoint], data)
      toast.success(t('Saved successfully'))
    },
    onError: (err) => {
      confirm(undefined)
      toast.error(err.message)
    },
  })
  function load(next: Config) {
    select(0)
    form.reset(next, { keepDefaultValues: true })
    refresh(generation + 1)
  }
  function exportDraft() {
    const url = URL.createObjectURL(
      new Blob([JSON.stringify(config, null, 2)], { type: 'application/json' })
    )
    const link = document.createElement('a')
    link.href = url
    link.download = `seedance-v${catalog.revision}.json`
    link.click()
    URL.revokeObjectURL(url)
  }
  async function importDraft(file: File) {
    try {
      if (file.size > 128 * 1024) throw new Error()
      const next = schema.parse(JSON.parse(await file.text()))
      load(restore(catalog.config, next))
    } catch {
      toast.error(t('Invalid configuration'))
    }
  }
  const dirty = form.formState.isDirty
  const modelsChanged = config.models.filter(
    (m) =>
      JSON.stringify(m) !==
      JSON.stringify(catalog.config.models.find((old) => old.id === m.id))
  )
  const offersChanged =
    JSON.stringify(config.campaigns) !==
    JSON.stringify(catalog.config.campaigns)
  return (
    <FormProvider {...form}>
      <form
        noValidate
        className='min-w-0 space-y-5 text-sm'
        onSubmit={form.handleSubmit(
          (values) => confirm(values),
          () => {
            const result = schema.safeParse(form.getValues())
            const field = result.error?.issues[0]?.path.join('.')
            toast.error(`${t('Invalid configuration')} · ${field}`)
          }
        )}
      >
        <Tabs key={generation} defaultValue='models' className='gap-5'>
          <div className='flex flex-wrap items-center justify-between gap-3'>
            <TabsList
              className='max-w-full'
              aria-label={t('Seedance management')}
            >
              <TabsTrigger value='models'>
                {t('Models')} · {count}
              </TabsTrigger>
              <TabsTrigger value='campaigns'>
                {t('Campaigns')} · {config.campaigns.length}
              </TabsTrigger>
              <TabsTrigger value='preview' disabled={!count}>
                {t('Preview')}
              </TabsTrigger>
            </TabsList>
            <div className='flex flex-wrap items-center gap-2'>
              <span className='text-muted-foreground text-xs tabular-nums'>
                {t('Version')} {catalog.revision}
              </span>
              {dirty && (
                <Button
                  type='button'
                  variant='ghost'
                  onClick={() => load(catalog.config)}
                >
                  {t('Reset')}
                </Button>
              )}
              <Button type='submit' disabled={!dirty || save.isPending}>
                {t('Save changes')}
              </Button>
            </div>
          </div>
          <TabsContent value='models'>
            <ModelPrices
              models={config.models}
              selected={selected}
              select={select}
              published={catalog.config.models}
              campaigns={config.campaigns}
            />
          </TabsContent>
          <TabsContent value='campaigns'>
            <Campaigns config={config} model={config.models[selected]?.id} />
          </TabsContent>
          <TabsContent value='preview'>
            {selected >= 0 && (
              <Preview config={config} selected={selected} select={select} />
            )}
          </TabsContent>
        </Tabs>
        <div className='flex flex-wrap items-center gap-2 border-t pt-4'>
          {catalog.history.length > 0 && (
            <SeedanceSelect<number>
              label={t('Restore as draft')}
              value={null}
              items={catalog.history.map((v, i) => ({
                value: i,
                label: `v${v.revision} · ${v.updated_at ? new Date(v.updated_at * 1000).toLocaleString() : t('Default')}`,
              }))}
              onChange={(i) =>
                load(restore(catalog.config, catalog.history[i].config))
              }
            />
          )}
          <Button variant='outline' type='button' onClick={exportDraft}>
            {t('Export JSON')}
          </Button>
          <label className='hover:bg-muted cursor-pointer rounded-lg border px-3 py-1.5 text-xs font-medium focus-within:ring-2'>
            {t('Import JSON')}
            <input
              className='sr-only'
              type='file'
              accept='.json'
              onChange={(e) => {
                const file = e.target.files?.[0]
                if (file) void importDraft(file)
                e.target.value = ''
              }}
            />
          </label>
        </div>
      </form>
      <ConfirmDialog
        open={!!draft}
        onOpenChange={(open) => {
          if (!open && !save.isPending) confirm(undefined)
        }}
        title={t('Publish Seedance changes?')}
        desc={
          <span className='grid gap-2'>
            {t(
              'New requests will use these rules immediately. Existing tasks keep their submitted prices.'
            )}
            <span className='grid max-h-64 gap-2 overflow-auto'>
              {modelsChanged.map((m) => {
                const old = catalog.config.models.find((x) => x.id === m.id)
                return (
                  <span key={m.id} className='grid gap-1 break-all'>
                    <strong>
                      {m.id} · {m.removed && t('Removed')}
                      {!m.removed && (m.enabled ? t('Enabled') : t('Disabled'))}
                    </strong>
                    {!m.removed &&
                      (!old ||
                        defaultResolution(old) !== defaultResolution(m)) && (
                        <span>
                          {t('Default')} · {defaultResolution(m)}
                        </span>
                      )}
                    {resolutionRows(old, m).map((r) => {
                      const before = old?.prices[r]
                      const after = m.prices[r]
                      if (
                        before?.normal === after?.normal &&
                        before?.video === after?.video
                      ) {
                        return null
                      }
                      return (
                        <span key={r} className='tabular-nums'>
                          {r} · {t('No video input')} {before?.normal ?? '—'} →{' '}
                          {after?.normal ?? '—'} · {t('Video input')}{' '}
                          {before?.video ?? '—'} → {after?.video ?? '—'}
                        </span>
                      )
                    })}
                  </span>
                )
              })}
              {offersChanged && (
                <span className='grid gap-1'>
                  <strong>
                    {t('Campaigns')} · {catalog.config.campaigns.length} →{' '}
                    {config.campaigns.length}
                  </strong>
                  {config.campaigns
                    .filter(
                      (c) =>
                        !catalog.config.campaigns.some(
                          (prev) => JSON.stringify(prev) === JSON.stringify(c)
                        )
                    )
                    .map((c) => (
                      <span key={JSON.stringify(c)} className='break-words'>
                        {c.name} ·{' '}
                        {c.enabled ? `×${c.multiplier}` : t('Paused')} ·{' '}
                        {
                          {
                            all: t('Everyone'),
                            group: c.groups.join(', '),
                            user: `ID ${c.user_ids.join(', ')}`,
                          }[c.audience]
                        }{' '}
                        · {c.end.replace('T', ' ')}
                      </span>
                    ))}
                </span>
              )}
            </span>
          </span>
        }
        isLoading={save.isPending}
        confirmText={t('Save changes')}
        handleConfirm={() => {
          if (draft) save.mutate(draft)
        }}
      />
    </FormProvider>
  )
}
