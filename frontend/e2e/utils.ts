import { Page, Locator, expect } from '@playwright/test';

export async function login(page: Page, username: string, password: string) {
  await page.goto('/login');
  await page.fill('input[name="username"]', username);
  await page.fill('input[name="password"]', password);
  await page.click('button[type="submit"]');
  await expect(page).toHaveURL(/.*dashboard/);
}

export async function enableMFA(page: Page) {
  await page.goto('/settings/mfa');
  await page.click('button:has-text("Enable MFA")');

  // Get the secret
  const secret = await page.locator('[data-testid="totp-secret"]').textContent();
  if (!secret) throw new Error('No TOTP secret found');

  // Generate TOTP code (in real test, use oathtool or TOTP library)
  // For now, return the secret so tests can generate codes
  return secret;
}

export async function generateTOTPCode(secret: string): string {
  // In a real test, use oathtool or a TOTP library
  // This is a placeholder
  return '123456';
}

export async function waitForToast(page: Page, message: string) {
  const toast = page.locator('[role="status"], [role="alert"]').filter({ hasText: message });
  await expect(toast).toBeVisible();
}

export async function waitForNetworkIdle(page: Page) {
  await page.waitForLoadState('networkidle');
}

export async function takeScreenshot(page: Page, name: string) {
  return await page.screenshot({ path: `test-results/${name}.png`, fullPage: true });
}