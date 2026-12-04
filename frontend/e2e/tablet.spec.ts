import { test, expect } from '@playwright/test';

test.describe('Tablet Layout (640-1023px)', () => {
  test.beforeEach(async ({ page }) => {
    await page.goto('/dashboard');
    // Set viewport to tablet size
    await page.setViewportSize({ width: 768, height: 1024 });
  });

  test('should show 64px sidebar rail on tablet', async ({ page }) => {
    const sidebar = page.locator('[data-testid="sidebar-rail"]');
    await expect(sidebar).toBeVisible();

    // Check rail width is 64px
    const width = await sidebar.evaluate(el => el.getBoundingClientRect().width);
    expect(width).toBe(64);
  });

  test('should expand sidebar on hover/click', async ({ page }) => {
    const sidebar = page.locator('[data-testid="sidebar-rail"]');
    const sidebarContent = page.locator('[data-testid="sidebar-content"]');

    // Initially content should be hidden
    await expect(sidebarContent).toBeHidden();

    // Hover over rail
    await sidebar.hover();

    // Content should be visible
    await expect(sidebarContent).toBeVisible();

    // Check expanded width
    const width = await sidebar.evaluate(el => el.getBoundingClientRect().width);
    expect(width).toBeGreaterThan(64);
  });

  test('should collapse sidebar when clicking outside', async ({ page }) => {
    const sidebar = page.locator('[data-testid="sidebar-rail"]');
    const sidebarContent = page.locator('[data-testid="sidebar-content"]');

    // Expand sidebar
    await sidebar.hover();
    await expect(sidebarContent).toBeVisible();

    // Click on main content area
    await page.locator('main').click({ position: { x: 100, y: 100 } });

    // Sidebar should collapse
    await expect(sidebarContent).toBeHidden();
  });

  test('should show navigation items in expanded sidebar', async ({ page }) => {
    const sidebar = page.locator('[data-testid="sidebar-rail"]');
    const sidebarContent = page.locator('[data-testid="sidebar-content"]');

    await sidebar.hover();
    await expect(sidebarContent).toBeVisible();

    // Check for navigation items
    await expect(page.locator('nav[aria-label="Main navigation"]')).toBeVisible();
    await expect(page.locator('a[href="/dashboard"]')).toBeVisible();
    await expect(page.locator('a[href="/settings"]')).toBeVisible();
  });

  test('should adapt content layout for tablet', async ({ page }) => {
    // Check that main content area adjusts
    const mainContent = page.locator('main');
    await expect(mainContent).toBeVisible();

    // Check for responsive grid layout
    const grid = page.locator('[data-testid="dashboard-grid"]');
    await expect(grid).toBeVisible();

    // On tablet, grid should be 2 columns
    const gridCols = await grid.evaluate(el =>
      window.getComputedStyle(el).gridTemplateColumns
    );
    expect(gridCols).toContain('repeat(2,');
  });

  test('should show mobile-style navigation on smaller tablet', async ({ page }) => {
    // Test at 640px (minimum tablet)
    await page.setViewportSize({ width: 640, height: 1024 });

    const sidebar = page.locator('[data-testid="sidebar-rail"]');
    await expect(sidebar).toBeVisible();

    // Rail should still be 64px
    const width = await sidebar.evaluate(el => el.getBoundingClientRect().width);
    expect(width).toBe(64);
  });
});