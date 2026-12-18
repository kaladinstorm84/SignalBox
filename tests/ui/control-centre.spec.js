const { test, expect } = require('./server');

test('dashboard navigation and reporting filters remain usable', async ({ page, signalbox }) => {
  await page.goto(`${signalbox}/#/dashboard`);
  const report = page.getByRole('tab', { name: 'Outcomes & performance' });
  const live = page.getByRole('tab', { name: 'Live activity & retained history' });
  await expect(report).toHaveAttribute('aria-selected', 'true');
  for (const label of ['Elapsed', 'Human wait', 'Agent calls']) {
    await expect(page.getByRole('heading', { name: `${label} · median` })).toBeVisible();
  }
  await page.getByLabel('Reporting window').selectOption('30d');
  await page.getByLabel('Pipeline', { exact: true }).selectOption('control-centre');
  await live.click();
  await expect(live).toHaveAttribute('aria-selected', 'true');
  await expect(page.getByRole('heading', { name: 'Agents in use' })).toBeVisible();
  await expect(page.getByLabel('Reporting window')).toBeHidden();
  await report.click();
  await expect(page.getByLabel('Reporting window')).toHaveValue('30d');
  await expect(page.getByLabel('Pipeline', { exact: true })).toHaveValue('control-centre');

  const nav = page.getByRole('navigation');
  for (const [link, heading] of [
    ['Executions', 'Executions'],
    ['New Run', 'New run'],
    ['Pipelines', 'Pipelines'],
    ['Settings', 'Settings'],
  ]) {
    await nav.getByRole('link', { name: link, exact: true }).click();
    await expect(page.getByRole('heading', { name: heading, exact: true })).toBeVisible();
    await expect(nav.getByRole('link', { name: link, exact: true })).toHaveClass(/active/);
  }
});

test('Watchers and Triggers link to each other and explain their configuration', async ({ page, signalbox }) => {
  await page.goto(`${signalbox}/#/watchers`);
  const main = page.getByRole('main');
  await expect(main).toContainText('signalbox.yaml');
  await expect(main).toContainText('No watchers configured.');
  await main.getByRole('link', { name: 'Triggers' }).click();
  await expect(main).toContainText('triggers.yaml');
  await expect(main).toContainText('No triggers configured.');
  await main.getByRole('link', { name: 'Watchers' }).click();

  // Exercise the error card without enabling any real polling in the project.
  await page.route('**/api/triggers', route => route.fulfill({ json: { triggers: [{
    id: 'monitor', type: 'api_poll', pipeline: 'control-centre', enabled: true,
    method: 'GET', url: 'http://localhost:8080/api/executions', poll_interval: 15,
    status: 'error', last_error: 'Connection refused',
  }] } }));
  await main.getByRole('link', { name: 'Triggers' }).click();
  await expect(main.getByText('Connection refused', { exact: true })).toBeVisible();
  await expect(main.getByText(/^Type:/)).toHaveCount(1);
  await expect(main).toContainText('http://localhost:8080/api/executions');
  await expect(main).toContainText('Poll interval: 15s');
});

test('pipeline diagram and live approval use readable signal aspects', async ({ page, request, signalbox }) => {
  let executionId;
  try {
    await page.goto(`${signalbox}/#/pipelines`);
    await page.getByRole('searchbox', { name: 'Find a pipeline' }).fill('control-centre');
    await page.getByRole('main').getByRole('link', { name: /control-centre/ }).click();
    const diagram = page.locator('.diagram-card');
    await expect(diagram.getByRole('img', { name: 'control-centre pipeline diagram' })).toBeVisible();
    await expect(diagram.locator('[data-node-id]')).toHaveCount(4);
    await expect(diagram.locator('.reject-route')).toHaveCount(1);
    const contrast = await diagram.evaluate(el => {
      const rgb = value => value.match(/\d+/g).slice(0, 3).map(Number);
      const luminance = colour => {
        const [r, g, b] = colour.map(value => {
          value /= 255;
          return value <= 0.04045 ? value / 12.92 : ((value + 0.055) / 1.055) ** 2.4;
        });
        return 0.2126 * r + 0.7152 * g + 0.0722 * b;
      };
      const bg = luminance(rgb(getComputedStyle(el).backgroundColor));
      const text = luminance(rgb(getComputedStyle(el.querySelector('.label')).fill));
      return (Math.max(bg, text) + 0.05) / (Math.min(bg, text) + 0.05);
    });
    expect(contrast).toBeGreaterThanOrEqual(4.5);
    await expect(diagram.locator('.reject-route')).toHaveCSS('stroke-dasharray', '6px, 4px');

    await page.getByRole('button', { name: 'Run', exact: true }).click();
    await expect(page.locator('#pl')).toHaveValue('control-centre');
    await page.getByLabel('Input', { exact: true }).fill('Test the control centre');
    const launched = page.waitForResponse(response =>
      response.url().endsWith('/api/executions') && response.request().method() === 'POST');
    await page.getByRole('button', { name: 'Start execution' }).click();
    const response = await launched;
    expect(response.ok()).toBeTruthy();
    executionId = (await response.json()).id;
    await expect(page).toHaveURL(new RegExp(`#/exec/${executionId}$`));

    const executionDiagram = page.locator('.execution-diagram');
    const reviewLamp = executionDiagram.locator('[data-node-id="review"] .run-lamp');
    const startLamp = executionDiagram.locator('[data-node-id="start"] .run-lamp');
    await expect(reviewLamp).toHaveClass(/waiting_approval/);
    await expect(page.locator('main > .topline .pill')).toHaveText('waiting approval');
    const waitingRun = page.locator('.runcard.waiting');
    await expect(waitingRun.locator('.run-summary .nodeid')).toHaveText('review');
    await expect(waitingRun.locator('.run-summary .type')).toHaveText('approval');
    await expect(waitingRun.locator('.run-summary .pill')).toHaveText('waiting approval');
    await expect(waitingRun.locator('details[data-key$=":input"] pre')).toBeVisible();
    let refreshCount = 0;
    await page.route(`${signalbox}/api/executions/${executionId}`, async route => {
      const response = await route.fetch();
      const execution = await response.json();
      execution.ui_test_refresh = ++refreshCount;
      await route.fulfill({ response, json: execution });
    });
    const refreshedExecution = page.waitForResponse(response =>
      response.url() === `${signalbox}/api/executions/${executionId}`);
    await waitingRun.locator('.run-summary').click();
    await expect(waitingRun).toHaveJSProperty('open', false);
    await expect(waitingRun.locator('details[data-key$=":input"] pre')).toBeHidden();
    await refreshedExecution;
    await expect(waitingRun).toHaveJSProperty('open', false);
    await expect(waitingRun.locator('.run-summary .pill')).toHaveText('waiting approval');
    await waitingRun.locator('.run-summary').click();
    await expect(waitingRun.locator('details[data-key$=":input"] pre')).toBeVisible();
    const detail = await request.get(`${signalbox}/api/executions/${executionId}`);
    expect((await detail.json()).status).toBe('waiting_approval');
    await expect(startLamp).toHaveClass(/completed/);
    const waitingColour = await reviewLamp.evaluate(el => getComputedStyle(el).fill);
    const completedColour = await startLamp.evaluate(el => getComputedStyle(el).fill);
    expect(waitingColour).not.toBe(completedColour);
    await page.getByRole('button', { name: 'Approve', exact: true }).click();
    await expect(page.locator('.topline > div > .pill.completed')).toBeVisible();
    await expect(executionDiagram.locator('[data-node-id="review"] .run-lamp')).toHaveClass(/completed/);
    await expect(page.locator('.runcard.waiting')).toHaveCount(0);
  } finally {
    if (executionId) {
      const endpoint = `${signalbox}/api/executions/${encodeURIComponent(executionId)}`;
      const current = await request.get(endpoint);
      expect(current.ok()).toBeTruthy();
      if (!['completed', 'failed', 'rejected', 'canceled', 'interrupted'].includes((await current.json()).status)) {
        const canceled = await request.post(`${endpoint}/cancel`);
        expect(canceled.ok()).toBeTruthy();
        await expect.poll(async () => (await (await request.get(endpoint)).json()).status)
          .toMatch(/^(completed|failed|rejected|canceled|interrupted)$/);
      }
    }
  }
});

test('a narrow desktop window keeps navigation usable and diagrams independently scrollable', async ({ page, signalbox }) => {
  await page.setViewportSize({ width: 480, height: 760 });
  await page.emulateMedia({ reducedMotion: 'reduce' });
  await page.goto(`${signalbox}/#/pipelines/view/control-centre`);
  const diagram = page.locator('.diagram-card');
  await expect(diagram.getByRole('img', { name: 'control-centre pipeline diagram' })).toBeVisible();
  const dimensions = await diagram.evaluate(el => ({
    pageWidth: document.documentElement.scrollWidth,
    viewportWidth: innerWidth,
    diagramWidth: el.clientWidth,
    contentWidth: el.scrollWidth,
  }));
  expect(dimensions.pageWidth).toBeLessThanOrEqual(dimensions.viewportWidth);
  expect(dimensions.contentWidth).toBeGreaterThan(dimensions.diagramWidth);
  await diagram.evaluate(el => { el.scrollLeft = el.scrollWidth; });
  expect(await diagram.evaluate(el => el.scrollLeft)).toBeGreaterThan(0);
  await page.getByRole('navigation').getByRole('link', { name: 'Dashboard' }).click();
  await expect(page.getByRole('heading', { name: 'Dashboard', exact: true })).toBeVisible();
});

test('pipeline view shows each node prompt in a collapsed panel', async ({ page, signalbox }) => {
  await page.goto(`${signalbox}/#/pipelines/view/control-centre`);
  const main = page.getByRole('main');
  await expect(main.locator('.node-prompt')).toHaveCount(3);
  await expect(main.getByRole('group', { name: 'Prompt for review' })).toHaveCount(0);
  const start = main.getByRole('group', { name: 'Prompt for start' });
  await expect(start.locator('pre')).toBeHidden();
  await start.getByText('prompt', { exact: true }).click();
  await expect(start.locator('pre')).toHaveText('Process the input.');

  await page.route('**/api/pipelines', route => route.fulfill({ json: [{
    name: 'staged', entry: 'lead', nodes: [
      { id: 'lead', type: 'orchestrator', runtime: 'mock', prompt: 'Wrap up.', stages: [
        { id: 'gather', agents: ['worker'], prompt: 'Merge findings.' }, { id: 'polish', agents: ['editor'] }] },
      { id: 'worker', type: 'standard', runtime: 'mock' },
      { id: 'editor', type: 'standard', runtime: 'mock' },
    ],
  }] }));
  await page.goto(`${signalbox}/#/pipelines/view/staged`);
  await expect(main.locator('.node-prompt')).toHaveCount(1);
  const lead = main.getByRole('group', { name: 'Prompt for lead' });
  await lead.getByText('prompts (2)', { exact: true }).click();
  await expect(lead.locator('.node-prompt-label')).toHaveText(['stage gather', 'final synthesis']);
  await expect(lead.locator('pre')).toHaveText(['Merge findings.', 'Wrap up.']);
});
