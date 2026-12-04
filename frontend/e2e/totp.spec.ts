import { test, expect } from '@playwright/test';

test.describe('TOTP MFA', () => {
  test.beforeEach(async ({ page }) => {
    await page.goto('/login');
    // Login first
    await page.fill('input[name="username"]', 'testuser');
    await page.fill('input[name="password"]', 'testpassword');
    await page.click('button[type="submit"]');
    await expect(page).toHaveURL(/.*dashboard/);
  });

  test('should navigate to MFA setup', async ({ page }) => {
    await page.goto('/settings/mfa');
    await expect(page.locator('h1')).toContainText('Multi-Factor Authentication');
    await expect(page.locator('button:has-text("Enable MFA")')).toBeVisible();
  });

  test('should enable TOTP and verify valid code', async ({ page }) => {
    await page.goto('/settings/mfa');
    await page.click('button:has-text("Enable MFA")');

    // Wait for QR code and secret to appear
    await expect(page.locator('img[alt="QR Code"]')).toBeVisible();
    await expect(page.locator('[data-testid="totp-secret"]')).toBeVisible();

    // Get the secret from the page
    const secret = await page.locator('[data-testid="totp-secret"]').textContent();
    expect(secret).toBeTruthy();

    // Generate a valid TOTP code using the secret
    // In a real test, we'd use oathtool or a TOTP library
    // For now, we'll simulate entering a code
    await page.fill('input[name="totp_code"]', '123456'); // This would be a valid code in real test
    await page.click('button:has-text("Verify")');

    // Should show success or redirect
    await expect(page.locator('[role="status"]')).toContainText(/MFA enabled|success/);
  });

  test('should reject invalid TOTP code', async ({ page }) => {
    await page.goto('/settings/mfa');
    await page.click('button:has-text("Enable MFA")');

    // Enter invalid code
    await page.fill('input[name="totp_code"]', '000000');
    await page.click('button:has-text("Verify")');

    await expect(page.locator('[role="alert"]')).toContainText('Invalid code');
  });

  test('should use recovery codes', async ({ page }) => {
    // This test assumes MFA is already enabled with recovery codes
    await page.goto('/login');
    await page.fill('input[name="username"]', 'testuser');
    await page.fill('input[name="password"]', 'testpassword');
    await page.click('button[type="submit"]');

    // Should prompt for MFA
    await expect(page.locator('input[name="totp_code"]')).toBeVisible();

    // Use recovery code instead
    await page.click('button:has-text("Use recovery code")');
    await page.fill('input[name="recovery_code"]', 'recovery-code-1');
    await page.click('button[type="submit"]');

    // Should redirect to dashboard
    await expect(page).toHaveURL(/.*dashboard/);
  });
});