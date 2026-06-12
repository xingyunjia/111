const pw = require('./node_modules/playwright-core');
(async () => {
  const browser = await pw.chromium.launch({ headless: true });
  const page = await browser.newPage({ viewport: { width: 1440, height: 900 } });
  const logs = [];
  page.on('console', m => logs.push(m.text()));
  page.on('pageerror', e => logs.push('PAGE ERROR: ' + e.message));

  await page.goto('http://localhost:5173', { waitUntil: 'networkidle', timeout: 15000 });
  await page.waitForTimeout(1500);

  // try close auth modal
  const closeBtn = page.locator('.close-btn');
  if (await closeBtn.isVisible({ timeout: 2000 }).catch(() => false)) {
    await closeBtn.click();
    await page.waitForTimeout(300);
    console.log('AUTH MODAL CLOSED');
  } else {
    // fallback: look for any close-like element
    const all = page.locator('button, [role=button], a');
    const count = await all.count();
    for (let i = 0; i < count; i++) {
      const txt = await all.nth(i).textContent().catch(() => '');
      if (txt.includes('✕') || txt.includes('close') || txt.includes('×')) {
        await all.nth(i).click();
        console.log('CLICKED fallback close: ', txt);
        break;
      }
    }
    console.log('No close btn found');
  }

  await page.waitForTimeout(500);

  // click start btn
  const startBtns = page.locator('text="开始创作"');
  if (await startBtns.isVisible({ timeout: 2000 }).catch(() => false)) {
    await startBtns.click();
    await page.waitForTimeout(2000);
    console.log('CLICKED 开始创作');
  } else {
    console.log('START BTN NOT FOUND');
  }

  console.log('CURRENT URL: ' + page.url());
  await page.screenshot({ path: 'C:/Users/zhang/Desktop/guoyang-ai/interact_test.png' });
  await browser.close();

  const errors = logs.filter(l => l.includes('ERROR'));
  if (errors.length > 0) {
    console.log('CONSOLE ERRORS:');
    errors.forEach(e => console.log('  ' + e.substring(0, 200)));
  }
  console.log('DONE');
})();
