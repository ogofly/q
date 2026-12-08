import { test, expect } from '@playwright/test'

const png = Buffer.from(
  'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==',
  'base64',
)

test('登录、新建事项、追加带图片的记录', async ({ page }) => {
  await page.goto('/login')
  await page.getByPlaceholder('请输入账号').fill('liumin')
  await page.getByPlaceholder('请输入密码').fill('q-demo-2026')
  await page.getByRole('button', { name: '登录' }).click()
  await expect(page.getByRole('heading', { name: '工作台' })).toBeVisible()

  await page.getByRole('button', { name: '直接记录' }).click()
  await page.getByPlaceholder('可稍后补充').fill('E2E 测试事项')
  await page.locator('select').first().selectOption('case')
  await page.getByRole('button', { name: '保存', exact: true }).click()
  await expect(page.getByRole('heading', { name: 'E2E 测试事项' })).toBeVisible()

  await page.getByRole('button', { name: '记录', exact: true }).click()
  await page.getByRole('button', { name: '收货', exact: true }).click()
  await page.getByPlaceholder('名称', { exact: true }).fill('外观')
  await page.getByPlaceholder('内容', { exact: true }).fill('正常')
  await page.locator('input[type=file]').first().setInputFiles({ name: 'p.png', mimeType: 'image/png', buffer: png })
  await page.getByRole('button', { name: '保存', exact: true }).click()

  await expect(page.getByRole('heading', { name: 'E2E 测试事项' })).toBeVisible()
  await expect(page.getByText('外观', { exact: true })).toBeVisible()
  await expect(page.getByText('正常', { exact: true })).toBeVisible()
  await expect(page.locator('article img')).toHaveCount(1)
})

test('未登录访问被重定向到登录页', async ({ page }) => {
  await page.goto('/objects')
  await expect(page).toHaveURL(/\/login/)
})
