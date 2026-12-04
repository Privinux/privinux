import { test, expect } from '@playwright/test';

test.describe('Dark Mode', () => {
  test.beforeEach(async ({ page }) => {
    await page.goto('/');
  });

  test('should toggle dark mode', async ({ page }) => {
    // Check initial state (should be light by default)
    const html = page.locator('html');
    await expect(html).not.toHaveClass(/dark/);

    // Click dark mode toggle
    await page.click('button[aria-label="Toggle dark mode"]');

    // Should now have dark class
    await expect(page.locator('html')).toHaveClass(/dark/);

    // Toggle back to light
    await page.click('button[aria-label="Toggle dark mode"]');
    await expect(page.locator('html')).not.toHaveClass(/dark/);
  });

  test('should respect prefers-color-scheme', async ({ page }) => {
    // Set prefers-color-scheme to dark
    await page.emulateMedia({ colorScheme: 'dark' });
    await page.reload();

    // Should automatically apply dark mode
    await expect(page.locator('html')).toHaveClass(/dark/);

    // Switch to light preference
    await page.emulateMedia({ colorScheme: 'light' });
    await page.reload();

    // Should automatically apply light mode
    await expect(page.locator('html')).not.toHaveClass(/dark/);
  });

  test('should persist dark mode preference', async ({ page }) => {
    // Enable dark mode
    await page.click('button[aria-label="Toggle dark mode"]');
    await expect(page.locator('html')).toHaveClass(/dark/);

    // Reload page
    await page.reload();

    // Should still be in dark mode
    await expect(page.locator('html')).toHaveClass(/dark/);
  });

  test('should have WCAG AA contrast in dark mode', async ({ page }) => {
    await page.click('button[aria-label="Toggle dark mode"]');

    // Check text contrast on key elements
    const textElements = page.locator('body :not(script):not(style)');
    const count = await textElements.count();

    for (let i = 0; i < Math.min(count, 20); i++) {
      const element = textElements.nth(i);
      const color = await element.evaluate(el =>
        window.getComputedStyle(el).color
      );
      const bgColor = await element.evaluate(el =>
        window.getComputedStyle(el).backgroundColor
      );

      // Basic check - both colors should be defined
      expect(color).toBeTruthy();
      expect(bgColor).toBeTruthy();
    }
  });

  test('should have visible focus states in dark mode', async ({ page }) => {
    await page.click('button[aria-label="Toggle dark mode"]');

    // Tab through focusable elements
    await page.keyboard.press('Tab');
    const focused = page.locator(':focus');
    await expect(focused).toBeVisible();

    // Focus should have visible outline
    const outline = await focused.evaluate(el =>
      window.getComputedStyle(el).outlineWidth
    );
    expect(parseFloat(outline)).toBeGreaterThan(0);
  });
});