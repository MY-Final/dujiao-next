import test from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync, readdirSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const localeDir = join(dirname(fileURLToPath(import.meta.url)), '../src/i18n/locales')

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

test('所有语言包与中文基准键集合一致', () => {
  const baseKeys = new Set(readLocale('zh-CN.json').map((entry) => entry.key))
  for (const file of readdirSync(localeDir).filter((name) => name.endsWith('.json'))) {
    const keys = new Set(readLocale(file).map((entry) => entry.key))
    assert.equal(keys.size, baseKeys.size, file)
    assert.deepEqual(keys, baseKeys, file)
  }
})

test('新增语言包保留占位符与关键标识', () => {
  const source = new Map(readLocale('en-US.json').map((entry) => [entry.key, entry.text]))
  for (const file of ['ja-JP.json', 'fr-FR.json', 'ru-RU.json', 'vi-VN.json']) {
    for (const entry of readLocale(file)) {
      assert.ok(entry.text.trim() !== '', `${file} ${entry.key} cannot be empty`)
      assert.deepEqual(
        placeholders(entry.text),
        placeholders(source.get(entry.key) || ''),
        `${file} ${entry.key} placeholders`,
      )
    }
  }
})
