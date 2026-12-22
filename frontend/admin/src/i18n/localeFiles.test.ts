import { describe, expect, it } from 'vitest'
import { readFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { messages } from './index'

const localeDir = join(dirname(fileURLToPath(import.meta.url)), 'locales')

const collectEntries = (value: unknown, prefix = '', out: Array<{ key: string; text: string }> = []) => {
  if (typeof value === 'string') {
    out.push({ key: prefix, text: value })
    return out
  }
  if (Array.isArray(value)) {
    value.forEach((item, index) => collectEntries(item, `${prefix}[${index}]`, out))
    return out
  }
  if (value && typeof value === 'object') {
    for (const [key, child] of Object.entries(value)) {
      collectEntries(child, prefix ? `${prefix}.${key}` : key, out)
    }
  }
  return out
}

const readLocale = (name: string) =>
  collectEntries(JSON.parse(readFileSync(join(localeDir, name), 'utf-8')))

const placeholders = (text: string) =>
  [...text.matchAll(/\{(?!'@'\})[^{}]+\}/g)].map((match) => match[0]).sort()

describe('admin locale files', () => {
  const sourceEntries = collectEntries((messages as Record<string, unknown>)['en-US'])
  const source = new Map(sourceEntries.map((entry) => [entry.key, entry.text]))

  it('新增语言包与英文基准键集合一致', () => {
    const baseKeys = sourceEntries.map((entry) => entry.key)
    for (const file of ['ja-JP.json', 'fr-FR.json', 'ru-RU.json', 'vi-VN.json']) {
      const keys = readLocale(file).map((entry) => entry.key)
      expect(keys, file).toEqual(baseKeys)
    }
  })

  it('新增语言包没有空值且占位符一致', () => {
    for (const file of ['ja-JP.json', 'fr-FR.json', 'ru-RU.json', 'vi-VN.json']) {
      for (const entry of readLocale(file)) {
        expect(entry.text.trim(), `${file} ${entry.key}`).not.toBe('')
        expect(placeholders(entry.text), `${file} ${entry.key}`).toEqual(
          placeholders(source.get(entry.key) || ''),
        )
      }
    }
  })
})
