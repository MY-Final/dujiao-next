import test from 'node:test'
import assert from 'node:assert/strict'
import { isNavPathActive, resolvePostType } from '../src/utils/navActive.ts'

test('博客与公告详情高亮按文章类型归属', () => {
  assert.equal(isNavPathActive('/blog/hello', 'blog-detail', 'blog', '/blog'), true)
  assert.equal(isNavPathActive('/blog/hello', 'blog-detail', 'blog', '/notice'), false)
  assert.equal(isNavPathActive('/blog/notice-1', 'blog-detail', 'notice', '/notice'), true)
  assert.equal(isNavPathActive('/blog/notice-1', 'blog-detail', 'notice', '/blog'), false)
  assert.equal(isNavPathActive('/blog/notice-1', 'blog-detail', null, '/blog'), false)
  assert.equal(isNavPathActive('/blog/notice-1', 'blog-detail', null, '/notice'), false)
})

test('列表页与普通页保持原有路径匹配', () => {
  assert.equal(isNavPathActive('/blog', 'blog', null, '/blog'), true)
  assert.equal(isNavPathActive('/notice', 'notice', null, '/notice'), true)
  assert.equal(isNavPathActive('/blog', 'blog', 'notice', '/notice'), false)
  assert.equal(isNavPathActive('/notice', 'notice', 'notice', '/blog'), false)
  assert.equal(isNavPathActive('/', 'home', null, '/'), true)
  assert.equal(isNavPathActive('/products/a', 'product-detail', null, '/'), false)
  assert.equal(isNavPathActive('/products/a', 'product-detail', null, '/products'), true)
})

test('文章类型只接受 blog 与 notice', () => {
  assert.equal(resolvePostType('notice'), 'notice')
  assert.equal(resolvePostType('blog'), 'blog')
  assert.equal(resolvePostType('page'), null)
  assert.equal(resolvePostType(undefined), null)
})
