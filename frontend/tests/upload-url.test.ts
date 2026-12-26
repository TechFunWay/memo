import assert from 'node:assert/strict'
import { describe, it } from 'node:test'
import {
  toRuntimeUploadHtml,
  toRuntimeUploadUrl,
  toStoredUploadHtml,
} from '../src/utils/upload.ts'

const GATEWAY_BASE = '/app/techfunway-memo/'

describe('memo 图片地址归一化', () => {
  it('飞牛网关入口把规范 /uploads 地址补上应用前缀', () => {
    assert.equal(
      toRuntimeUploadUrl('/uploads/images/20261217/a.jpg', GATEWAY_BASE),
      '/app/techfunway-memo/uploads/images/20261217/a.jpg',
    )
  })

  it('直连入口和外部地址保持原样', () => {
    assert.equal(toRuntimeUploadUrl('/uploads/images/a.jpg', '/'), '/uploads/images/a.jpg')
    assert.equal(toRuntimeUploadUrl('https://example.com/a.jpg', GATEWAY_BASE), 'https://example.com/a.jpg')
    assert.equal(toRuntimeUploadUrl('', GATEWAY_BASE), '')
  })

  it('渲染时补前缀，保存时剥离前缀，双引号单引号都兼容', () => {
    const stored = '<p>正文</p><img src="/uploads/images/a.jpg"><img src=\'/uploads/images/b.png\'>'
    const runtime = toRuntimeUploadHtml(stored, GATEWAY_BASE)
    assert.match(runtime, /src="\/app\/techfunway-memo\/uploads\/images\/a\.jpg"/)
    assert.match(runtime, /src='\/app\/techfunway-memo\/uploads\/images\/b\.png'/)
    assert.equal(toStoredUploadHtml(runtime, GATEWAY_BASE), stored)
  })

  it('规范地址即使在网关下多次保存也不会重复叠加前缀', () => {
    const html = '<img src="/app/techfunway-memo/uploads/images/a.jpg">'
    assert.equal(toStoredUploadHtml(html, GATEWAY_BASE), '<img src="/uploads/images/a.jpg">')
    assert.equal(toStoredUploadHtml('<img src="/uploads/images/a.jpg">', GATEWAY_BASE), '<img src="/uploads/images/a.jpg">')
  })

  it('直连模式下模板内容原样返回', () => {
    const html = '<img src="/uploads/images/a.jpg">'
    assert.equal(toRuntimeUploadHtml(html, '/'), html)
    assert.equal(toStoredUploadHtml(html, '/'), html)
  })
})