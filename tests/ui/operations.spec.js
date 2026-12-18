const { test, expect } = require('./server');

test('a desktop alert opens the budget gate, then the worker resumes exactly once', async ({ page, request, signalbox }) => {
  const created = await request.put(`${signalbox}/api/pipeline-files/budget-ui.yaml`, {
    data: { version: '', content: `name: budget-ui
entry: draft
budget: {max_calls: 1, on_exceeded: approval}
notifications:
  - {event: budget_exceeded, channel: desktop}
agents:
  - {id: draft, runtime: mock, handoff: [publish]}
  - {id: publish, runtime: mock}
` },
  });
  expect(created.ok(), await created.text()).toBeTruthy();
  await page.addInitScript(() => {
    window.alerts = [];
    window.Notification = class {
      static permission = 'default';
      static async requestPermission() { return this.permission = 'granted'; }
      constructor(title, options) {
        this.title = title;
        this.options = options;
        window.alerts.push(this);
        queueMicrotask(() => this.onshow());
      }
      close() {}
    };
  });
  await page.goto(`${signalbox}/#/dashboard`);
  await page.getByRole('button', { name: 'Enable desktop alerts' }).click();
  const launch = await request.post(`${signalbox}/api/executions`, {
    data: { pipeline: 'budget-ui', input: 'private test payload' },
  });
  expect(launch.ok(), await launch.text()).toBeTruthy();
  const { id } = await launch.json();
  try {
    await expect.poll(() => page.evaluate(() => window.alerts.length)).toBe(1);
    const message = await page.evaluate(() => window.alerts[0].options.body);
    expect(message).toContain(id);
    expect(message).not.toContain('private test payload');
    await page.evaluate(() => window.alerts[0].onclick());
    await expect(page).toHaveURL(`${signalbox}/#/exec/${id}`);
    await expect(page.getByRole('heading', { name: 'Execution budget' })).toBeVisible();
    await expect(page.getByRole('progressbar', { name: 'Runtime calls' })).toHaveAttribute('max', '1');
    await expect(page.getByText('delivered', { exact: true })).toBeVisible();
    await page.getByRole('button', { name: 'Increase budget' }).click();
    await expect(page.getByRole('progressbar', { name: 'Runtime calls' })).toHaveAttribute('value', '2');
    await expect(page.getByRole('heading', { name: 'Results' })).toBeVisible();
    const e = await (await request.get(`${signalbox}/api/executions/${id}`)).json();
    expect(e.status).toBe('completed');
    expect(e.usage.calls).toBe(2);
    expect(e.usage.estimated_cost_usd).toBeNull();
    expect(e.deliveries).toHaveLength(1);
    await page.getByRole('link', { name: 'Dashboard', exact: true }).click();
    await page.getByLabel('Pipeline', { exact: true }).selectOption('budget-ui');
    await expect(page.getByRole('heading', { name: 'Runtime usage & estimated cost' })).toBeVisible();
    await page.getByText('Runtimes and models', { exact: true }).click();
    await expect(page.getByRole('row', { name: /mock 2 Unknown Unknown/ })).toBeVisible();
  } finally {
    const state = await (await request.get(`${signalbox}/api/executions/${id}`)).json();
    if (state.status === 'waiting_approval') await request.post(`${signalbox}/api/executions/${id}/cancel`);
  }
});
