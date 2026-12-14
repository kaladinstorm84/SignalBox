const { test: base } = require('@playwright/test');
const { spawn, spawnSync } = require('node:child_process');
const fs = require('node:fs/promises');
const net = require('node:net');
const os = require('node:os');
const path = require('node:path');

const root = path.resolve(__dirname, '../..');

async function unusedPort() {
  const server = net.createServer();
  await new Promise((resolve, reject) => {
    server.once('error', reject);
    server.listen(0, '127.0.0.1', resolve);
  });
  const port = server.address().port;
  await new Promise((resolve, reject) => server.close(error => error ? reject(error) : resolve()));
  return port;
}

async function waitForServer(child, url, projectName, output, spawnError) {
  const deadline = Date.now() + 30_000;
  while (Date.now() < deadline) {
    if (spawnError()) throw new Error(`Failed to start SignalBox: ${spawnError().message}`);
    if (child.exitCode !== null || child.signalCode !== null) {
      throw new Error(`SignalBox exited before becoming ready:\n${output()}`);
    }
    try {
      const response = await fetch(`${url}/api/meta`);
      if (response.ok && (await response.json()).project === projectName) return;
    } catch (error) {
      if (error.cause?.code !== 'ECONNREFUSED') throw error;
    }
    await new Promise(resolve => setTimeout(resolve, 200));
  }
  throw new Error(`SignalBox did not become ready:\n${output()}`);
}

const test = base.extend({
  signalbox: [async ({}, use) => {
    const project = await fs.mkdtemp(path.join(os.tmpdir(), 'signalbox-ui-'));
    let child;
    try {
      await fs.cp(path.join(__dirname, 'fixtures'), project, { recursive: true });
      const projectName = path.basename(project);
      const config = path.join(project, 'signalbox.yaml');
      await fs.writeFile(config, (await fs.readFile(config, 'utf8')).replace('Playwright UI tests', projectName));
      const executable = path.join(project, process.platform === 'win32' ? 'signalbox.exe' : 'signalbox');
      const build = spawnSync('go', ['build', '-o', executable, './cmd/signalbox'], {
        cwd: root, encoding: 'utf8',
      });
      if (build.error || build.status !== 0) {
        throw new Error(`Failed to build SignalBox: ${build.error || build.stderr}`);
      }

      const url = `http://127.0.0.1:${await unusedPort()}`;
      let output = '';
      let startError;
      child = spawn(executable, ['serve', '-addr', new URL(url).host], {
        cwd: project, stdio: ['ignore', 'pipe', 'pipe'],
      });
      child.stdout.on('data', data => { output += data; });
      child.stderr.on('data', data => { output += data; });
      child.on('error', error => { startError = error; });
      await waitForServer(child, url, projectName, () => output, () => startError);
      await use(url);
    } finally {
      if (child && child.pid && child.exitCode === null && child.signalCode === null) {
        const exited = new Promise(resolve => child.once('exit', resolve));
        child.kill();
        await exited;
      }
      await fs.rm(project, { recursive: true, force: true, maxRetries: 10, retryDelay: 200 });
    }
  }, { scope: 'worker', timeout: 120_000 }],
});

module.exports = { test, expect: base.expect };
