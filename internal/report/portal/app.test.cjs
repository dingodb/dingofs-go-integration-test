// Run with Node's test runner and Playwright Chromium. No HTTP server or cluster is needed.
// node --test internal/report/portal/app.test.cjs
const { test, before, after } = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const { chromium } = require(process.env.PLAYWRIGHT_MODULE || 'playwright');
const read = (file) => fs.readFileSync(path.join(__dirname, file), 'utf8');
let browser;
before(async () => {
  browser = await chromium.launch();
});
after(async () => {
  await browser?.close();
});

const tasks = [
  ['read', 'disk', 'smoke', 'PASS'],
  ['read', 'disk', 'integration', 'FAIL'],
  ['read', 'remote', 'integration', 'PASS'],
  ['quota', 'full', 'management', 'BLOCKED'],
  ['flush', 'close', 'diagnostic', 'OBSERVED'],
].map(([ID, Profile, Suite, Status], i) => ({
  ID,
  Profile,
  Suite,
  Status,
  Number: i + 1,
  Source: Suite,
  First: Status,
  Last: Status,
  Started: Status !== 'BLOCKED',
  Group: 'g' + i,
  Name: ID === 'quota' ? '<img src=x onerror=alert(1)>' : ID,
}));
const quality = {
  cases: 3,
  total: 4,
  assertions: 3,
  observations: 1,
  executed_cases: 2,
  executed: 3,
  planned_items: 5,
  extra_items: 1,
  executions: 4,
  first_executions: 4,
  auto_retries: 0,
  manual_retests: 0,
  known_failures: 1,
  new_failures: 0,
  unresolved: 1,
  statuses: { PASS: 1, FAIL: 1, BLOCKED: 1, OBSERVED: 1 },
  first_statuses: { PASS: 1, FAIL: 1, BLOCKED: 1, OBSERVED: 1 },
  latest_statuses: { PASS: 1, FAIL: 1, BLOCKED: 1, OBSERVED: 1 },
  assertion_statuses: { PASS: 1, FAIL: 1, BLOCKED: 1 },
  items: [
    {
      scenario_id: 'f',
      case: 'read',
      profile: 'disk',
      indices: [0, 1],
      verdict: 'FAIL',
      first: 'FAIL',
      last: 'FAIL',
      known_issue: 'known-failure',
      executed: true,
      executions: 2,
    },
    {
      scenario_id: 'p',
      case: 'read',
      profile: 'remote',
      indices: [2],
      verdict: 'PASS',
      first: 'PASS',
      last: 'PASS',
      executed: true,
      executions: 1,
    },
    {
      scenario_id: 'b',
      case: 'quota',
      profile: 'full',
      indices: [3],
      verdict: 'BLOCKED',
      first: 'BLOCKED',
      last: 'BLOCKED',
      executed: false,
      executions: 0,
    },
    {
      scenario_id: 'o',
      case: 'flush',
      profile: 'close',
      indices: [4],
      verdict: 'OBSERVED',
      first: 'OBSERVED',
      last: 'OBSERVED',
      observation: true,
      executed: true,
      executions: 1,
    },
  ],
};
function single(summary = quality, verdict = 'FAIL') {
  return { Runs: [{ S: { run_id: 'r', verdict, scenario_summary: summary }, Tasks: tasks }] };
}
async function render(t, data, width = 1366) {
  const page = await browser.newPage({ viewport: { width, height: 850 } });
  const errors = [];
  page.setDefaultTimeout(3500);
  page.on('pageerror', (err) => errors.push(err.message));
  page.on('console', (msg) => {
    if (msg.type() === 'error') errors.push(msg.text());
  });
  t.after(async () => {
    await page.close();
    assert.deepEqual(errors, []);
  });
  await page.setContent(
    '<meta charset="utf-8"><div id="portal"></div><div id="original"></div><template id="portal-style"><style>' +
      read('style.css') +
      '</style></template><script id="portal-data" type="application/json">' +
      JSON.stringify(data).replaceAll('<', '\\u003c') +
      '</script>',
  );
  await page.addScriptTag({ content: read('app.js') });
  return page;
}

test('history stays hidden while streaming and remains usable if the portal fails', async (t) => {
  const page = await browser.newPage();
  t.after(() => page.close());
  // Pause before the embedded report data and portal script arrive.
  const prefix = read('../history.html.tmpl').split('<header>')[0]
    .replace('{{if .ExecutionIndex}}', '').replace('{{end}}', '');
  await page.evaluate((html) => {
    document.open();
    document.write(html + '回归历史</main>');
  }, prefix);
  assert.equal(await page.title(), 'DingoFS · 报告中心');
  assert.ok(await page.locator('#portal-status').isVisible());
  for (const selector of ['#original', '#execution-list']) {
    assert.equal(await page.locator(selector).count(), 1);
    assert.equal(await page.locator(selector).isVisible(), false);
  }
  await page.evaluate(() => document.close());
  await page.locator('#original').waitFor({ state: 'visible' });
  assert.ok(await page.locator('#execution-list').isVisible());
  assert.equal(await page.locator('#portal-status').isVisible(), false);
});

test('the four overview fields label a client-only build explicitly and use Beijing time', async (t) => {
  const view = structuredClone(single());
  const run = view.Runs[0];
  run.Environment = 'cluster40';
  run.Runner = 'binary-digest';
  Object.assign(run.S, {
    run_type: 'integration',
    run_name: 'cluster40-integration-20261214',
    run_id: 'abcdef1234567890',
    revision: 'runner-build',
    versions: [
      { component: 'client', version: 'main-1c98d6ee1 [local]', source: '启动程序 --version' },
      { component: 'client', version: 'main-1c98d6ee1', source: '客户端指标' },
      { component: 'mds', version: 'mds-v2', source: 'CI 声明' },
    ],
    started_at: '2026-12-14T12:32:32Z',
    finished_at: '2026-12-14T15:57:32Z',
  });
  const page = await render(t, view);
  const header = page.locator('.overview-header');
  assert.match(await header.locator('h1').innerText(), /集成测试/);
  assert.match(await header.locator('.badge').innerText(), /未通过/);
  assert.doesNotMatch(await header.innerText(), /abcdef12|cluster40-integration|binary-digest|runner-build|mds-v2|\[local\]|含补测/);
  const fields = page.locator('.report-meta .meta-field');
  assert.equal(await fields.count(), 4);
  const values = await fields.allInnerTexts();
  assert.match(values[0], /测试环境\s*cluster40/);
  assert.equal(await fields.nth(1).locator('dt').innerText(), '集群版本');
  assert.match(await fields.nth(1).locator('dd .cluster-version summary').innerText(), /main-1c98d6ee1\s*（客户端）/);
  assert.match(values[2], /开始时间.*2026-12-14 20:32:32/s);
  assert.match(values[3], /执行耗时\s*3h 25m/);
  assert.equal(new Set(await fields.evaluateAll((els) => els.map((el) => el.offsetTop))).size, 1);
  assert.equal(await page.locator('.history-notice, .legacy-note').count(), 0);
  await page.locator('.nav[href^="#cases"]').click();
  await page.locator('.subtabs a[href^="#suites"]').click();
  await page.locator('.execution-info summary').click();
  const details = await page.locator('.execution-info').innerText();
  for (const value of [run.S.run_id, run.S.run_name, run.Runner, '2026-12-14 23:57:32']) assert.ok(details.includes(value));
});

test('cluster version distinguishes runtime measurements from declarations and past preparation', async (t) => {
  const release = { component: 'cluster', version: 'main-12345', source: 'CI 声明' };
  const client = { component: 'client', version: 'main-12345', source: '客户端指标' };
  const cache = { component: 'cache', version: 'main-12345 [local]', source: '缓存成员指标' };
  const mds = { component: 'mds', target: 'node1:26900', version: 'main-12345', source: 'MDS 指标' };
  const unrelated = [
    { component: 'mds', version: 'old-mds', source: '准备前探测' },
    { component: 'client', version: 'planned-client', source: 'CI 声明' },
    { component: 'storage', version: 'independent-build', source: '准备后探测' },
  ];
  for (const [evidence, expected] of [
    [[], '未采集'],
    [[client, cache], 'main-12345（部分核实）'],
    [[client, mds, cache], 'main-12345（部分核实）'],
    [[release, client, mds, cache], 'main-12345'],
    [[release, client, mds, { ...cache, version: 'main-12345 [ci/cd]' }], 'main-12345'],
    [[release, client, mds, { ...mds, version: '' }], 'main-12345（部分核实）'],
    [[{ ...release, version: 'main-1c98d6ee1' }, { ...client, version: 'main-1c98d6ee1' },
      { ...mds, version: 'main-1c98d6e' }], 'main-1c98d6ee1（部分核实）'],
    [[{ ...client, version: 'dev-1c98d6ee1' }, { ...mds, version: 'main-1c98d6e' }], '混合版本'],
    [[{ ...client, version: 'main-1c98d6ee1' }, { ...mds, version: 'main-1c98d6e-dirty' }], '混合版本'],
    [[release], '未采集'],
    [[client, mds, { ...cache, version: 'cache-v2' }], '混合版本'],
  ]) {
    const view = single();
    Object.assign(view.Runs[0].S, { revision: 'runner-build', versions: [...unrelated, ...evidence] });
    const page = await render(t, view);
    const toggle = page.locator('.report-meta .cluster-version summary');
    assert.equal((await toggle.innerText()).replace(/\s/g, ''), expected);
    assert.equal(await page.locator('.overview-header .badge').innerText(), '未通过');
  }
});

test('a missing remote cache measurement or a conflicting release cannot verify the whole cluster', async (t) => {
  for (const remote of [true, false]) {
    const view = single();
    view.Runs[0].UsesRemoteCache = remote;
    view.Runs[0].S.versions = [
      { component: 'cluster', version: remote ? 'release-A' : 'release-B', source: 'CI 声明' },
      { component: 'client', version: 'release-A', source: '客户端指标' },
      { component: 'mds', version: 'release-A', source: 'MDS 指标' },
    ];
    const page = await render(t, view);
    assert.equal(await page.locator('.cluster-version summary').innerText(), 'release-A（部分核实）');
  }
});

test('component details identify missing MDS evidence and fit a phone screen', async (t) => {
  const view = single();
  view.Runs[0].S.versions = [
    { component: 'client', version: 'main-12345', source: '客户端指标' },
    { component: 'cache', version: 'main-12345 [local]', source: '缓存成员指标' },
    { component: 'mds', target: 'node1:26900', version: '', source: 'MDS 指标未采集' },
  ];
  const page = await render(t, view, 320);
  const versions = page.locator('.report-meta .cluster-version');
  const summary = versions.locator('summary');
  assert.match(await summary.innerText(), /部分核实/);
  await summary.click();
  const details = await versions.innerText();
  for (const label of ['统一发布', 'MDS', '客户端', '缓存', '未采集']) assert.ok(details.includes(label), label);
  const box = await versions.locator('.explanation-body').boundingBox();
  assert.ok(box.x >= 0 && box.x + box.width <= 320);
  await summary.press('Escape');
  assert.equal(await versions.getAttribute('open'), null);
});

test('blocked shortcuts distinguish whole cases, unstarted combinations and blocked results after launch', async (t) => {
  const view = structuredClone(single());
  const run = view.Runs[0];
  const q = run.S.scenario_summary;
  // Read is partially blocked, quota never starts and flush blocks after starting.
  for (const [idx, started] of [[1, false], [3, true]]) {
    const item = q.items[idx];
    Object.assign(run.Tasks[item.indices[0]], { Status: 'BLOCKED', First: 'BLOCKED', Last: 'BLOCKED', Started: started });
    Object.assign(item, { verdict: 'BLOCKED', first: 'BLOCKED', last: 'BLOCKED', executed: started, executions: +started });
  }
  run.Tasks.push({ ...run.Tasks[3], Profile: 'empty', Number: 6 });
  q.items.push({ ...q.items[2], scenario_id: 'empty', profile: 'empty', indices: [5] });
  q.statuses = q.first_statuses = q.latest_statuses = { FAIL: 1, BLOCKED: 4 };
  Object.assign(q, {
    total: 5, planned_items: 6, executed: 2, executions: 3, first_executions: 3,
    assertions: 4, unresolved: 3, assertion_statuses: { FAIL: 1, BLOCKED: 3 },
  });
  view.History = { runs: [{ run_id: 'r', scope: 'suite', finished_at: '2026-12-15' }] };
  run.URL = 'runs/r/report.html';
  const page = await render(t, view);
  const caseLink = page.locator('.scenario-metrics .blocked-link');
  const sceneLink = page.locator('.execution-info .blocked-link');
  assert.equal(await page.locator('.scenario-metrics a a').count(), 0);
  assert.match(await caseLink.innerText(), /受阻\s*1/);
  assert.match(await page.locator('.scenario-metrics .diagnostic-link').innerText(), /仅观察\s*1/);
  assert.equal(await page.locator('.legendrow').filter({ hasText: '仅观察' }).count(), 0);
  for (const [link, expected] of [[caseLink, 2], [sceneLink, 3]]) {
    if (link === sceneLink) {
      await page.locator('.nav[href^="#cases"]').click();
      await page.locator('.subtabs a[href^="#suites"]').click();
      await page.locator('.execution-info summary').click();
      assert.match(await page.locator('.execution-info').innerText(), /已执行场景\s*2/);
      assert.match(await sceneLink.innerText(), /受阻\s*3/);
    }
    await link.click();
    const rows = page.locator('.functional .list .task');
    await rows.first().waitFor();
    assert.equal(await page.locator('.top select').inputValue(), 'run:r');
    assert.equal(await rows.count(), expected);
    const labels = await rows.evaluateAll((els) => els.map((el) => el.title));
    assert.equal(labels.filter((s) => s.includes('quota')).length, 2);
    assert.ok(labels.every((s) => !s.includes('flush')));
    await page.locator('.brand').click();
  }
  await page.locator('.legendrow').filter({ hasText: '受阻' }).click();
  await page.locator('.list .task').first().waitFor();
  assert.equal(await page.locator('.list .task').count(), 4);
});

test('overview counts scenarios, keeping source and execution details out of the summary', async (t) => {
  const page = await render(t, single());
  const find = (s) => page.locator('#portal ' + s);
  assert.deepEqual(await find('.scenario-metrics strong').allTextContents(), ['3', '4', '33.33%']);
  const cards = find('.scenario-metrics .metric');
  assert.match(await cards.first().innerText(), /已执行\s*2/);
  assert.match(await cards.nth(1).locator('.assertion-link').innerText(), /功能验证\s*3/);
  assert.match(await cards.nth(1).locator('.diagnostic-link').innerText(), /仅观察\s*1/);
  assert.doesNotMatch(await cards.nth(1).innerText(), /已执行|受阻/);
  assert.match(await cards.last().innerText(), /通过\s*1\s*\/\s*验证场景\s*3/);
  assert.equal(await find('.distribution .diagnostic-link').count(), 0);
  assert.doesNotMatch(await find('main').innerText(), /场景失败率|首次与最新|计划执行项|自动重试|手动复测|来源报告/);
  assert.equal(await find('.execution-info').count(), 0);
  assert.equal(await find('.legendrow').count(), 4);
  await find('.scenario-metrics .metric').nth(1).click();
  await find('.scene-summary').waitFor();
  assert.equal(await find('.list .task').count(), 4);
  assert.equal(await find('.task .attempt-count').count(), 1);
  assert.match(await find('.attempts summary').innerText(), /执行 2 次.*失败 1 次/);
  await find('.attempts summary').click();
  assert.equal(await find('.attempts tbody tr').count(), 2);
  assert.doesNotMatch(await find('.attempts').innerText(), /自动重试|手动复测/);
  assert.match(await find('.scene-summary').innerText(), /已知问题/);
  assert.match(await find('.source-note').innerText(), /integration/);
  await find('.scene-sources summary').click();
  assert.equal(await find('.scene-sources tbody tr').count(), 2);
  await find('.scene-sources tbody a').first().click();
  await find('.source-note').filter({ hasText: 'smoke' }).waitFor();
  assert.equal(await find('.scene-summary .badge').first().innerText(), '失败');
  await find('input[type=search]').fill('quota');
  assert.equal(await find('.list .task').count(), 1);
  assert.equal(await find('.attempts').count(), 0);
  assert.equal(await find('img').count(), 0);
  await find('.subtabs a[href^="#suites"]').click();
  await find('.execution-info').waitFor();
  assert.equal(await find('.execution-info').getAttribute('open'), null);
  await find('.execution-info summary').click();
  assert.match(await find('.execution-info').innerText(), /计划执行项/);
  assert.match(await find('.scene-execution').innerText(), /已执行场景\s*3\s*\/\s*4/);
  assert.match(await find('.scene-execution').innerText(), /功能验证\s*2.*仅观察\s*1/s);
  assert.match(await find('.execution-info').innerText(), /实际执行次数\s*4/);
});

test('observation links include errors and the pass rate includes blocked checks', async (t) => {
  const view = structuredClone(single());
  const run = view.Runs[0];
  const q = run.S.scenario_summary;
  run.Tasks.push({ ...run.Tasks[4], Profile: 'disk', Number: 6, Status: 'ERROR', First: 'ERROR', Last: 'ERROR' });
  q.items.push({
    ...q.items[3], scenario_id: 'error', profile: 'disk', indices: [5], verdict: 'ERROR', first: 'ERROR', last: 'ERROR',
  });
  q.statuses = q.first_statuses = q.latest_statuses = { ...q.statuses, ERROR: 1 };
  Object.assign(q, { total: 5, observations: 2, executed: 4, planned_items: 6, executions: 5, first_executions: 5 });
  const page = await render(t, view);
  const card = page.locator('.scenario-metrics .metric').nth(1);
  const rows = page.locator('.list .task');
  assert.deepEqual(await page.locator('.scenario-metrics strong').allTextContents(), ['3', '5', '33.33%']);
  assert.match(await card.locator('.diagnostic-link').innerText(), /仅观察\s*2/);
  await card.locator('.diagnostic-link').click();
  await rows.first().waitFor();
  assert.deepEqual((await rows.locator('.badge').allTextContents()).sort(), ['仅观察', '错误'].sort());
  await page.locator('.brand').click();
  await card.locator('.assertion-link').click();
  await rows.first().waitFor();
  assert.deepEqual((await rows.locator('.badge').allTextContents()).sort(), ['通过', '失败', '受阻'].sort());
  await page.locator('.brand').click();
  await page.locator('.legendrow').filter({ hasText: '仅观察' }).click();
  await rows.first().waitFor();
  assert.equal(await rows.count(), 1);
  assert.equal(await rows.locator('.badge').innerText(), '仅观察');
});

test('an assertion-only run has no empty observation shortcut', async (t) => {
  const view = structuredClone(single());
  const run = view.Runs[0];
  const q = run.S.scenario_summary;
  run.Tasks.pop();
  q.items.pop();
  q.statuses = q.first_statuses = q.latest_statuses = q.assertion_statuses;
  Object.assign(q, {
    total: 3, cases: 2, observations: 0, executed_cases: 1, executed: 2,
    planned_items: 4, executions: 3, first_executions: 3,
  });
  const page = await render(t, view, 390);
  assert.match(await page.locator('.scenario-metrics .assertion-link').innerText(), /功能验证\s*3/);
  assert.equal(await page.locator('.diagnostic-link').count(), 0);
  assert.doesNotMatch(await page.locator('.scenario-metrics').innerText(), /仅观察/);
});

test('a second source without a start does not count as a retry', async (t) => {
  const view = structuredClone(single());
  const run = view.Runs[0];
  Object.assign(run.Tasks[0], { Started: false, Status: 'BLOCKED', First: 'BLOCKED', Last: 'BLOCKED' });
  Object.assign(run.S.scenario_summary, { executions: 3, first_executions: 3 });
  run.S.scenario_summary.items[0].executions = 1;
  const page = await render(t, view);
  await page.locator('.nav[href^="#cases"]').click();
  await page.locator('.scene-sources').waitFor();
  assert.equal(await page.locator('.scene-sources tbody tr').count(), 2);
  assert.equal(await page.locator('.task .attempt-count, .attempts').count(), 0);
  assert.doesNotMatch(await page.locator('.detailpane').innerText(), /执行 \d+ 次|失败 \d+ 次/);
});

test('native attempts use chronological starts and keep a failure after a passing retest', async (t) => {
  const view = structuredClone(single());
  const entry = view.Runs[0];
  entry.URL = 'runs/r/report.html';
  const summary = structuredClone(quality);
  const plan = structuredClone(entry.Tasks);
  Object.assign(summary, { executions: 6, auto_retries: 1, manual_retests: 1 });
  Object.assign(summary.items[0], { executions: 4, last: 'PASS' });
  summary.latest_statuses = { PASS: 2, BLOCKED: 1, OBSERVED: 1 };
  plan[0].Starts = [{ Order: 2, Kind: 'initial', Status: 'PASS' }];
  Object.assign(plan[1], {
    Last: 'PASS',
    Run: 'r',
    Starts: [
      { Order: 1, Kind: 'initial', Status: 'FAIL', Run: 'r', Number: 2 },
      { Order: 3, Kind: 'retry', Status: 'FAIL' },
      { Order: 4, Kind: 'resume', Status: 'PASS' },
    ],
  });
  view.History = { runs: [{ run_id: 'r', regression_child: true }] };
  view.Reviews = [{ Name: 'plan', Native: true, End: '2026-12-15', Code: 1, Tasks: plan, Scenarios: summary }];
  const page = await render(t, view);
  assert.doesNotMatch(await page.locator('main').innerText(), /来源报告|自动重试|手动复测|执行 4 次/);
  assert.match(await page.locator('.history-notice summary').innerText(), /含补测/);
  await page.locator('.nav[href^="#cases"]').click();
  const fold = page.locator('.attempts');
  await fold.waitFor();
  assert.match(await fold.locator('summary').innerText(), /执行 4 次.*失败 2 次/);
  assert.equal(await page.locator('.scene-summary .badge').first().innerText(), '失败');
  await fold.locator('summary').click();
  const rows = fold.locator('tbody tr');
  assert.equal(await rows.count(), 4);
  assert.deepEqual(await rows.locator('.badge').allTextContents(), ['失败', '通过', '失败', '通过']);
  assert.match(await rows.nth(2).innerText(), /自动重试/);
  assert.match(await rows.nth(3).innerText(), /手动复测/);
  const evidence = rows.locator('a');
  assert.equal(await evidence.count(), 1);
  await evidence.click();
  await page.waitForURL(/#cases\?scope=run%3Ar&task=r%2F2/);
  assert.equal(await page.locator('.detail .task-actions .badge').innerText(), 'FAIL');
});

test('the attempt count requires a complete record from every source, including verified non-starts', async (t) => {
  for (const [starts, expected, visible] of [[[], 2, true], [null, 2, false], [[], 3, false]]) {
    const plan = structuredClone(tasks);
    const summary = structuredClone(quality);
    Object.assign(plan[0], { Status: 'BLOCKED', First: 'BLOCKED', Last: 'BLOCKED', Started: false, Starts: starts });
    plan[1].First = 'ERROR';
    plan[1].Starts = [
      { Order: 1, Kind: 'initial', Status: 'ERROR' },
      { Order: 2, Kind: 'retry', Status: 'FAIL' },
    ];
    Object.assign(summary.items[0], { first: 'ERROR', executions: expected });
    const page = await render(t, {
      History: { runs: [] },
      Reviews: [{ Name: 'plan', Native: true, End: '2026-12-15', Code: 1, Tasks: plan, Scenarios: summary }],
    });
    await page.locator('.nav[href^="#cases"]').click();
    await page.locator('.scene-summary').waitFor();
    assert.equal(await page.locator('.attempts').count(), Number(visible));
    assert.equal(await page.locator('.task .attempt-count').count(), Number(visible));
    if (visible) assert.match(await page.locator('.attempts summary').innerText(), /执行 2 次.*失败 1 次/);
  }
});

test('review details distinguish cleanup, diagnostics, blocking and legacy estimates', async (t) => {
  const page = await render(
    t,
    {
      History: { runs: [] },
      Reviews: [
        {
          Name: 'test',
          Native: true,
          Code: 2,
          End: '2026-12-15',
          Unverified: 1,
          Tasks: tasks,
          Scenarios: { ...quality, legacy: true },
        },
      ],
    },
    390,
  );
  assert.match(await page.locator('#portal main').innerText(), /清理未核实 1 次/);
  const note = page.locator('.scenario-metrics .legacy-note');
  const toggle = note.locator('summary');
  assert.match(await toggle.getAttribute('aria-label'), /按配置名估算/);
  await toggle.press('Enter');
  assert.match(await note.innerText(), /按配置名估算/);
  await toggle.press('Escape');
  assert.equal(await note.getAttribute('open'), null);
  assert.doesNotMatch(await page.locator('.overview-header').innerText(), /来源报告|补测|复核|按配置名估算/);
  assert.equal(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), true);
  await page.locator('.scenario-metrics .diagnostic-link').click();
  await page.locator('.list .task').waitFor();
  assert.match(await page.locator('.list .task').innerText(), /flush/);
  await page.locator('.brand').evaluate((x) => x.click());
  await page.locator('.legendrow').filter({ hasText: '受阻' }).click();
  await page.locator('.list .task').waitFor();
  assert.match(await page.locator('.list .task').getAttribute('title'), /quota/);
  assert.match(await page.locator('.list .task').innerText(), /受阻/);
});
test('diagnostic-only and unfinished reports do not claim a pass rate', async (t) => {
  const page = await render(t, single({
    ...quality, assertions: 0, observations: quality.total, assertion_statuses: {},
    items: quality.items.map((item) => ({ ...item, observation: true })),
  }));
  assert.deepEqual((await page.locator('.scenario-metrics strong').allTextContents()).slice(2), ['—']);
  assert.equal(await page.locator('.scenario-metrics .assertion-link').count(), 0);
  assert.match(await page.locator('.scenario-metrics .diagnostic-link').innerText(), /仅观察\s*4/);
  assert.match(await page.locator('.scenario-metrics .metric').last().innerText(), /无验证场景/);
  const draft = await render(t, single(quality, 'UNFINISHED'));
  assert.deepEqual((await draft.locator('.scenario-metrics strong').allTextContents()).slice(2), ['—']);
  assert.match(await draft.locator('.report-meta').innerText(), /已运行\s*待确认/);
});

test('an unfinished plan measures only the interval supported by its finished children', async (t) => {
  const view = structuredClone(single());
  view.History = { runs: [{ run_id: 'r', regression_child: true }] };
  view.Runs[0].S.finished_at = '2026-12-14T12:54:02Z';
  view.Reviews = [{
    Name: 'plan', Native: true, Start: '2026-12-14T12:32:32Z',
    Tasks: tasks.map((task) => ({ ...task, Run: 'r' })), Scenarios: quality,
  }];
  const page = await render(t, view);
  assert.match(await page.locator('.report-meta').innerText(), /已运行\s*至少 21m 30s/);
});

test('a single historical result does not imply a retest, a start time or a preflight block', async (t) => {
  const summary = structuredClone(quality);
  Object.assign(summary, { legacy: true, executed: 4, executed_cases: 3, executions: 0 });
  Object.assign(summary.items[2], { executed: true });
  const reviewed = tasks.map((task) => ({ ...task, Started: true, Attempts: task.Status }));
  const page = await render(t, {
    History: { runs: [] },
    Reviews: [{
      Name: 'cluster40-full-20261214-191601',
      Tasks: reviewed,
      Scenarios: summary,
      Start: '0001-01-01T00:00:00Z',
      End: '0001-01-01T00:00:00Z',
    }],
  });
  assert.doesNotMatch(await page.locator('.overview-header').innerText(), /含补测|0001|19:16:01|20261214|NaN/);
  assert.match(await page.locator('.history-notice summary').innerText(), /历史汇总/);
  assert.equal(await page.locator('.scenario-metrics .blocked-link').count(), 0);
  assert.equal(await page.locator('.legendrow').filter({ hasText: '受阻' }).count(), 1);
});

test('mobile legacy review identifies supplemental runs without inventing attempt counts', async (t) => {
  const view = single();
  view.History = { runs: [{ run_id: 'r', scope: 'suite', finished_at: '2026-12-15' }] };
  const name = 'full-regression-' + 'a'.repeat(64);
  const reviewed = structuredClone(tasks);
  reviewed[1].Attempts = 'BLOCKED > FAIL';
  view.Reviews = [{
    Name: name,
    Tasks: reviewed,
    Scenarios: { ...quality, legacy: true },
    Start: '2026-12-14T12:32:32Z',
    End: '2026-12-14T19:22:50Z',
  }];
  const page = await render(t, view, 390);
  await page.setViewportSize({ width: 390, height: 844 });
  assert.equal(await page.locator('.history-notice').count(), 0);
  await page.locator('.top select').selectOption('review:' + name);
  const notice = page.locator('.history-notice');
  await notice.waitFor();
  assert.equal(await page.locator('.top select').inputValue(), 'review:' + name);
  assert.equal(await page.evaluate(() => document.documentElement.scrollWidth), 390);
  const header = page.locator('.overview-header');
  assert.match(await header.locator('h1').innerText(), /全量回归测试/);
  assert.doesNotMatch(await header.innerText(), /份来源报告|单轮验收|按配置名估算|full-regression/);
  assert.match(await notice.locator('summary').innerText(), /含补测/);
  const fields = await page.locator('.report-meta .meta-field').allInnerTexts();
  assert.match(fields[2], /首次执行时间.*2026-12-14 20:32:32/s);
  assert.match(fields[3], /执行跨度\s*6h 50m/);
  await notice.locator('summary').click();
  assert.match(await notice.innerText(), /单轮验收/);
  assert.equal(await page.evaluate(() => document.documentElement.scrollWidth), 390);
  await page.setViewportSize({ width: 320, height: 740 });
  const tooltip = await notice.locator('.explanation-body').boundingBox();
  assert.ok(tooltip.x >= 0 && tooltip.x + tooltip.width <= 320);
  await notice.locator('summary').click();
  await page.locator('.nav[href^="#cases"]').click();
  await page.locator('.scene-summary').waitFor();
  assert.equal(await page.locator('.task .attempt-count, .attempts').count(), 0);
  assert.match(await page.locator('.detailpane').innerText(), /复核轨迹.*BLOCKED.*FAIL/);
});

test('verified historical starts link to evidence without guessing why a scenario ran again', async (t) => {
  const view = structuredClone(single());
  const reviewed = structuredClone(tasks);
  const summary = structuredClone(quality);
  Object.assign(summary, { legacy: true, executions: 0 });
  Object.assign(summary.items[0], { indices: [1], executions: 0 });
  Object.assign(reviewed[1], {
    Attempts: 'FAIL > FAIL',
    Run: 'r',
    Starts: [
      { Order: 1, Kind: '', Status: 'FAIL', Run: 'r', Number: 2 },
      { Order: 2, Kind: '', Status: 'FAIL', Run: 's', Number: 2 },
    ],
  });
  view.Runs[0].URL = 'runs/r/report.html';
  view.Runs.push({ ...structuredClone(view.Runs[0]), URL: 'runs/s/report.html', S: { ...view.Runs[0].S, run_id: 's' } });
  view.History = { runs: [{ run_id: 'r' }, { run_id: 's' }] };
  view.Runs[0].S.versions = [{ component: 'client', version: 'build-1', source: '客户端指标' }];
  view.Runs[1].S.versions = [{ component: 'client', version: 'build-2', source: '客户端指标' }];
  view.Reviews = [{ Name: 'archive', Tasks: reviewed, Scenarios: summary, SourceRuns: ['r', 's'] }];
  const page = await render(t, view);
  await page.locator('.top select').selectOption('review:archive');
  await page.locator('.history-notice').waitFor();
  const versions = page.locator('.report-meta .cluster-version');
  assert.match(await versions.locator('summary').innerText(), /混合版本/);
  await versions.locator('summary').click();
  assert.match(await versions.innerText(), /build-1.*build-2/s);
  await versions.locator('summary').click();
  await page.locator('.finding').click();
  const fold = page.locator('.attempts');
  await fold.locator('summary').click();
  assert.match(await fold.innerText(), /执行 2 次.*失败 2 次/);
  assert.doesNotMatch(await page.locator('.detailpane').innerText(), /自动重试|手动复测|复核轨迹/);
  assert.deepEqual(await fold.locator('tbody td:first-child').allTextContents(), ['第 1 次', '第 2 次']);
  assert.equal(await fold.locator('a').count(), 2);
  await fold.locator('a').last().click();
  await page.waitForURL(/#cases\?scope=run%3As&task=s%2F2/);
});

test('the coverage matrix groups cases and retains suite evidence for merged scenarios', async (t) => {
  const view = structuredClone(single());
  view.Runs[0].S.scenario_summary.items.reverse();
  const page = await render(t, view);
  await page.locator('.scenario-metrics .metric').first().click();
  await page.locator('h1').filter({ hasText: '覆盖矩阵' }).waitFor();
  const byCase = page.locator('.panel').first();
  assert.equal(await byCase.locator('tbody tr').count(), 3);
  assert.equal(await byCase.locator('.combo').count(), 4);
  assert.match(await byCase.innerText(), /1 \/ 2/);
  assert.doesNotMatch(await byCase.innerText(), /0 \/ 0/);
  await byCase.locator('.tasklabel a').filter({ hasText: /^read$/ }).click();
  await page.locator('.scene-summary').waitFor();
  assert.match(await page.locator('.list .task.chosen').innerText(), /disk/);
  assert.equal(await page.locator('.detail .task-actions .badge').innerText(), 'FAIL');
  await page.locator('.subtabs a[href^="#suites"]').click();
  await page.locator('.explorer.tree .list .task').first().waitFor();
  assert.equal(await page.locator('.list .task').count(), 5);
});

test('scenario navigation groups by function and opens the failed combination before an earlier pass', async (t) => {
  const view = structuredClone(single());
  view.Domains = [
    { Name: '缓存读写', Cases: ['read', 'quota'] },
    { Name: '文件系统管理', Cases: ['absent'] },
  ];
  view.Runs[0].S.scenario_summary.items.reverse();
  const page = await render(t, view);
  await page.locator('.nav').filter({ hasText: '测试场景' }).click();
  await page.locator('.list .task.chosen').waitFor();
  assert.match(page.url(), /#cases/);
  assert.deepEqual((await page.locator('.list .domain-name').allTextContents()).sort(), ['缓存读写', '未分类'].sort());
  const combinations = page.locator('.list .case-group a.task');
  assert.equal(await combinations.count(), 2);
  assert.match(await combinations.first().innerText(), /disk/);
  assert.equal(await page.locator('.detail .task-actions .badge').innerText(), 'FAIL');
  await page.setViewportSize({ width: 390, height: 844 });
  await page.locator('select[aria-label="功能域"]').selectOption('缓存读写');
  await combinations.first().click();
  await page.locator('.listback').click();
  await combinations.first().waitFor();
  await combinations.filter({ hasText: 'remote' }).click();
  await page.locator('.detail .task-actions .badge').filter({ hasText: 'PASS' }).waitFor();
  await page.locator('.listback').click();
  await page.locator('.list .task.chosen').filter({ hasText: 'remote' }).waitFor();
  assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
  assert.equal(await page.locator('.list .domain-name').count(), 1);
  assert.equal(await page.locator('select[aria-label="功能域"]').inputValue(), '缓存读写');
  await page.locator('.list a.case-row.task').click();
  await page.locator('.detail .task-actions .badge').filter({ hasText: 'BLOCKED' }).waitFor();
  assert.equal(await page.locator('img').count(), 0);
});

test('same-named suites retain source-specific profiles and support old suite and coverage links', async (t) => {
  const view = structuredClone(single());
  view.History = { runs: [{ run_id: 'r', scope: 'suite', finished_at: '2026-12-15' }] };
  view.Runs[0].URL = 'runs/r/report.html';
  const source = (file, profile) => ({
    suite: 'integration',
    environment_profile: profile,
    source: { path: 'configs/suites/managed/' + file + '.yaml' },
  });
  view.Runs[0].Tasks[1].Sources = [source('cache', 'disk'), source('consistency', 'shared')];
  view.Runs[0].Tasks[2].Sources = [source('consistency', 'remote')];
  const page = await render(t, view);
  await page.evaluate(() => {
    location.hash = '#suites/integration?scope=run%3Ar';
  });
  const rows = page.locator('.list .task');
  await rows.first().waitFor();
  assert.equal(await rows.count(), 2);
  const files = page.locator('.treepane .suite-file');
  const profiles = page.locator('select[aria-label="环境组合"]');
  for (const [file, expected] of [
    ['cache.yaml', ['disk']],
    ['consistency.yaml', ['remote', 'shared']],
  ]) {
    await files.filter({ hasText: file }).locator('.branch').filter({ hasText: 'integration' }).click();
    await files.filter({ hasText: file }).locator('.branch.chosen').waitFor();
    await page.locator('.list .task[href*="origin="]').first().waitFor();
    assert.equal(await rows.count(), expected.length);
    assert.deepEqual(
      await profiles.evaluate((el) => [...el.options].map((o) => o.value).filter(Boolean).sort()),
      expected,
    );
  }
  await profiles.selectOption('shared');
  const alias = page.locator('.list .task[href*="profile=shared"]');
  await alias.waitFor();
  assert.equal(await rows.count(), 1);
  await alias.click();
  await page.waitForURL(/task=/);
  const query = new URLSearchParams(page.url().split('?')[1]);
  assert.ok(query.get('origin'));
  assert.equal(query.get('profile'), 'shared');
  assert.equal(query.get('task'), 'r/2');
  await page.locator('.contextrow a[href^="#cases"]').click();
  await page.locator('.functional .task.chosen').waitFor();
  assert.equal(await page.locator('.detail .task-actions .badge').innerText(), 'FAIL');
  await page.locator('.contextrow a').filter({ hasText: 'cache.yaml / integration' }).click();
  await files.filter({ hasText: 'cache.yaml' }).locator('.branch.chosen').waitFor();
  await page.locator('.tree .task.chosen').waitFor();
  assert.equal(await rows.count(), 1);
  assert.equal(new URLSearchParams(page.url().split('?')[1]).get('task'), 'r/2');
  await page.evaluate(() => {
    location.hash = '#coverage?scope=run%3Ar';
  });
  await page.locator('.combo').first().waitFor();
  assert.equal(await page.locator('.combo').count(), 4);
  assert.equal(await page.locator('.top select').inputValue(), 'run:r');
});

test('failed combinations are individually reachable and remain distinct from diagnostic errors', async (t) => {
  const view = structuredClone(single());
  const entry = view.Runs[0];
  const q = entry.S.scenario_summary;
  Object.assign(q, {
    legacy: true,
    known_failures: 0,
    new_failures: 2,
    statuses: { FAIL: 2, BLOCKED: 1, ERROR: 1 },
    assertion_statuses: { FAIL: 2, BLOCKED: 1 },
  });
  delete q.items[0].known_issue;
  for (const [index, status] of [[1, 'FAIL'], [3, 'ERROR']]) {
    Object.assign(q.items[index], { first: status, last: status, verdict: status });
    Object.assign(entry.Tasks[q.items[index].indices[0]], { First: status, Last: status, Status: status });
  }
  const page = await render(t, view);
  const failures = page.locator('.finding').filter({ hasText: 'read' });
  assert.equal(await failures.count(), 2);
  assert.match(await failures.first().innerText(), /未匹配/);
  assert.doesNotMatch(await failures.first().innerText(), /新增失败/);
  await failures.filter({ hasText: 'remote' }).click();
  await page.locator('.task.chosen').filter({ hasText: 'remote' }).waitFor();
  await page.locator('.brand').click();
  await page.locator('.legendrow').filter({ hasText: '错误' }).click();
  await page.locator('.list .task').waitFor();
  assert.match(await page.locator('.scene-summary').innerText(), /诊断场景/);
  assert.match(await page.locator('.list .task').innerText(), /flush/);
});

test('a retained boundary failure carries the actor, final observation and a shareable summary', async (t) => {
  const view = structuredClone(single());
  const entry = view.Runs[0];
  entry.Replay = ['plan', '--dry-run', '--failed-from', 'run/report.json', '--run-file', 'plan.yaml'];
  entry.S.issue_matches = [
    {
      case: 'read',
      group_id: 'g1',
      environment_profile: 'disk',
      status: 'FAIL',
      issue: 'known-failure',
      observation_phase: 'rename/old',
      reason: '旧路径仍存在',
    },
  ];
  Object.assign(entry.Tasks[1], {
    Known: ['known-failure'],
    Issue: { actor: 'reader', step: 'observe', reason: 'mismatch /view/secret-sample/' },
    Observations: [
      { Phase: 'rename/old', Millis: 100, Exists: false },
      { Phase: 'rename/old', Millis: 10000, Exists: true },
    ],
    Checks: [{ Passed: true }],
    Steps: [{ ID: 'observe', Actor: 'reader', Status: 'FAIL', Description: '旧路径应不可访问' }],
  });
  const page = await render(t, view);
  await page.locator('.finding').first().click();
  const message = page.locator('.detail .callout');
  await message.waitFor();
  assert.match(await message.innerText(), /reader \/ observe/);
  assert.match(await message.innerText(), /10\.00 s.*路径存在/);
  assert.match(await message.innerText(), /1 项检查均通过/);
  const copy = async (title) => {
    await page.locator('.task-actions button').filter({ hasText: title }).click();
    const text = await page.locator('.copy-dialog textarea').inputValue();
    await page.locator('.copy-dialog button').click();
    return text;
  };
  const summary = await copy('复制问题摘要');
  assert.match(summary, /reader \/ observe/);
  assert.doesNotMatch(summary, /secret-sample/);
  assert.match(await copy('复制复测计划'), /plan --dry-run --failed-from 'run\/report.json'/);
});

test('history finds problem checks, version and issue IDs and keeps unfinished attempts out of failures', async (t) => {
  const view = structuredClone(single());
  const entry = view.Runs[0];
  entry.URL = 'runs/r/report.html';
  entry.S.versions = [{ component: 'client', version: 'release-5', target: 'reader', source: 'measurement' }];
  entry.S.issue_matches = [{ issue: 'CASE-882' }];
  entry.Tasks[1].Issue = { step: 'unpack', check: 'archive-manifest', actor: 'client2' };
  const draft = {
    S: { run_id: 'pending', verdict: 'UNFINISHED' },
    Tasks: [{ ...tasks[0], Status: 'UNFINISHED' }],
  };
  view.Runs.unshift(draft);
  view.History = {
    runs: [
      { run_id: 'pending', verdict: 'UNFINISHED' },
      {
        run_id: 'r',
        scope: 'suite',
        verdict: 'FAIL',
        finished_at: '2026-12-01',
        problem_tasks: ['FAIL · unpack · archive-manifest'],
      },
    ],
  };
  const page = await render(t, view);
  assert.equal(await page.locator('.top select').inputValue(), 'run:r');
  await page.locator('.nav[href*="history"]').click();
  const input = page.locator('input[type=search]');
  for (const query of ['RELEASE-5', 'case-882', 'archive-manifest']) {
    await input.fill(query);
    assert.equal(await page.locator('main a.caseid').count(), 1);
  }
  await page.locator('main a.more').filter({ hasText: 'archive-manifest' }).click();
  await page.locator('.detail .callout').waitFor();
  assert.match(await page.locator('.detail .callout').innerText(), /client2 \/ unpack \/ archive-manifest/);
  await page.locator('.top select').selectOption('run:pending');
  await page.locator('.info').filter({ hasText: '尚未定稿' }).waitFor();
  await page.locator('.nav[href*="failures"]').click();
  await page.locator('.list').waitFor();
  assert.equal(await page.locator('.list .task').count(), 0);
});

test('module filter joins new task ownership with the embedded catalog for older task rows', async (t) => {
  const view = structuredClone(single());
  view.Domains = [
    { Name: '缓存系统', Cases: ['read'], Modules: { read: 'distributed-cache' } },
    { Name: '文件系统管理', Cases: ['quota'], Modules: { quota: 'quota-stat' } },
  ];
  for (const task of view.Runs[0].Tasks.filter((r) => r.ID === 'read')) {
    task.BusinessDomain = '缓存系统';
    task.BusinessModule = 'client-cache';
  }
  const page = await render(t, view);
  await page.locator('.nav').filter({ hasText: '测试场景' }).click();
  const select = page.locator('select[aria-label="业务模块"]');
  await select.selectOption('client-cache');
  assert.equal(await page.locator('.list .task').count(), 2);
  assert.deepEqual(await page.locator('.list .domain-name').allTextContents(), ['缓存系统']);
  await select.selectOption('quota-stat');
  assert.equal(await page.locator('.list .task').count(), 1);
  assert.deepEqual(await page.locator('.list .domain-name').allTextContents(), ['文件系统管理']);
});

test('case shows its client generations, actual cache and redacted snapshot', async (t) => {
  const view = structuredClone(single());
  const run = view.Runs[0];
  run.Instances = [
    { Role: 'unrelated', Host: 'other' },
    { Role: 'client2', Host: 'test@node41', PID: 306051, Generation: 2, ReusedCache: true,
      Config: '/new/client.conf', Cache: '/old/cache', Log: '/new/log', Console: '/new/log/console.log',
      Mount: '/new/mount', Flags: { cache_dir: '/old/cache', private_option: '[REDACTED]' },
      Sources: { cache_dir: 'runtime' } },
  ];
  for (const task of run.Tasks) task.ClientIndexes = [1];
  const page = await render(t, view);
  await page.locator('.nav[href^="#cases"]').click();
  const section = page.locator('.client-instances').first();
  await section.locator('summary').first().click();
  assert.match(await section.innerText(), /复用缓存/);
  assert.doesNotMatch(await section.innerText(), /unrelated/);
  assert.equal(await section.locator('.client-path button').count(), 5);
  assert.match(await section.innerText(), /\/old\/cache/);
  await section.locator('summary').last().click();
  assert.match(await section.locator('table').innerText(), /运行时/);
  assert.match(await section.locator('table').innerText(), /\[REDACTED\]/);
});

test('completed queue matrix opens before older runs with separate item and scenario totals', async (t) => {
  const page = await render(t, {
    History: {runs: [{scope:'suite',run_id:'r',finished_at:'2026-12-18T20:00:00Z'}]},
    Runs: single().Runs,
    Reviews: [{Full:true, Native:false, Name:'matrix', PlanName:'integrated', Environment:'cluster40',
      Start:'2026-12-19T00:11:07Z',End:'2026-12-19T02:35:42Z', MatrixVerdict:'ERROR', Executed:4,
      Tasks:tasks, Scenarios:quality}],
  });
  assert.match(await page.locator('.overview-header').innerText(), /integrated.*未通过/s);
  assert.match(await page.locator('.distribution').first().innerText(), /计划执行项 5 · 已执行 4/);
  assert.match(await page.locator('.scenario-metrics').innerText(), /测试场景\s*4/);
});

function fullRound() {
  const r = structuredClone(single().Runs[0]);
  r.RulesChecked = false;
  r.Tasks[1].Steps = [{ID: 'check', Description: '校验内容', Status: 'FAIL', Millis: 30}];
  r.Tasks[1].Issue = {step: 'check', expected: 'current', actual: 'old'};
  const items = tasks.map((v, i) => ({
    ...v, Batch: i + 1, Run: i === 3 ? '' : 'r', Execution: i === 3 ? 'not-started' : 'started',
    Disposition: i === 3 ? 'unsupported' : i === 4 ? 'observation' : 'required',
  }));
  items[1].Followups = [{Run: 'followup', Number: 1, Status: 'PASS', At: '2026-12-19T03:00:00Z'}];
  return {History: {runs: []}, Reviews: [{
    Full: true, Name: 'matrix', Matrix: '12345678', PlanName: 'full',
    Start: '2026-12-19T00:11:07Z', End: '2026-12-19T02:35:42Z',
    RecoveredAt: '2026-12-19T02:02:38Z', Resources: 'QUARANTINED',
    MatrixVerdict: 'ERROR', TestVerdict: 'FAIL', Executed: 4,
    Gate: {Verified: true, Archived: true, Required: 3, Passed: 2, Failed: 1, Inconclusive: 0, Other: 0, Observations: 1, Unsupported: 1},
    MatrixRuns: [{ID:'r', Snapshot:r}], Tasks:items, Scenarios:quality,
  }]};
}

test('historical matrix links required gaps to original steps and keeps later results separate', async (t) => {
  const page = await render(t, fullRound());
  const summary = await page.locator('.release-check').innerText();
  assert.match(summary, /发布必测项通过 2 \/ 3/);
  assert.match(summary, /历史冻结清单.*未执行正式发布验收/);
  assert.match(summary, /曾隔离.*10:02:38/);
  await page.getByText('1 项未达标').click();
  await page.locator('.detail .steps').waitFor();
  assert.equal(await page.locator('.list .task').count(), 1);
  const detail = await page.locator('.detail').innerText();
  assert.match(detail, /专项转通过.*全量原判.*失败/s);
  assert.match(detail, /已执行/);
  assert.match(detail, /校验内容/);
  assert.match(detail, /缺少已知问题核对记录/);
  assert.doesNotMatch(detail, /未匹配已知问题/);
});

test('matrix keeps summary and launch evidence if a detail packet is unavailable', async (t) => {
  const data = fullRound();
  const r = data.Reviews[0].MatrixRuns[0].Snapshot;
  r.DetailURL = 'portal/' + 'a'.repeat(64) + '.json';
  delete r.Tasks[1].Steps;
  const page = await render(t, data);
  await page.evaluate(() => { window.fetch = async () => ({ok:false}); });
  await page.getByText('1 项未达标').click();
  await page.getByText('步骤详情加载失败').waitFor();
  assert.match(await page.locator('.detail').innerText(), /已执行/);
  assert.equal(await page.locator('.list .task').count(), 1);
});

test('matrix quality uses unique scenes and drills into the matching configuration', async (t) => {
  const data = fullRound();
  const page = await render(t, data, 390);
  const tables = page.locator('.quality-table');
  assert.equal(await tables.count(), 2);
  assert.match(await tables.last().innerText(), /33.33%/);
  assert.equal(await page.locator('.matrix-metrics .metric').count(), 4);
  assert.equal(await page.evaluate(() => document.documentElement.scrollWidth), 390);
  await tables.last().locator('.FAIL').click();
  await page.locator('.functional').waitFor();
  const params = new URLSearchParams(page.url().split('?')[1]);
  assert.equal(params.get('cacheMode'), '其他配置');
  assert.equal(params.get('status'), 'FAIL');
  await page.evaluate(() => { location.hash = 'coverage'; });
  await page.locator('.config-matrix').waitFor();
  assert.equal(await page.locator('.config-matrix tbody tr').count(), 3);
  assert.equal(await page.locator('.matrix-variant').count(), 4);
});

test('priority and structured evidence keep the long original reason available', async (t) => {
  const data = fullRound();
  const issue = data.Reviews[0].MatrixRuns[0].Snapshot.Tasks[1].Issue;
  issue.reason = 'input/output error (errno=5) ' + 'example '.repeat(60);
  const page = await render(t, data);
  assert.match(await page.locator('.risk-item').innerText(), /P0.*I\/O/s);
  await page.locator('.risk-item').click();
  const raw = page.locator('.raw-reason');
  await raw.waitFor();
  assert.equal(await raw.evaluate(e => e.open), false);
  assert.match(await page.locator('.detail .callout').innerText(), /current.*old/s);
  await raw.locator('summary').click();
  assert.match(await raw.innerText(), /errno=5/);
});

test('team trends ignore stale verdict filters and retain time and environment filters', async (t) => {
  const page = await browser.newPage();
  t.after(() => page.close());
  page.setDefaultTimeout(4500);
  const entries = ['FAIL','PASS','PASS','ERROR'].map((Verdict,i) => ({
    ID:String(i), Started:i === 3 ? '2026-12-17' : '2026-12-19', Targets:[i === 2 ? 'B' : 'A'], Verdict,
  }));
  await page.route('http://report.test/view/**', route => {
    if (route.request().url().endsWith('catalog.json')) return route.fulfill({json:entries});
    return route.fulfill({contentType:'text/html', body:
      '<meta charset="utf-8"><div id="portal"></div><div id="original"></div><template id="portal-style"></template>' +
      '<script id="portal-data" type="application/json">{"History":{"runs":[]}}</script>'});
  });
  await page.goto('http://report.test/view/#trends?verdict=PASS&env=A&from=2026-12-19');
  await page.addScriptTag({content:read('app.js')});
  await page.locator('.panelhead').first().waitFor();
  assert.match(await page.locator('.panelhead').first().innerText(), /2 次.*50.00%/);
  assert.doesNotMatch(page.url(), /verdict/);
});

function datedMatrix(name, day, results) {
  const v = fullRound().Reviews[0];
  v.Name = v.PlanName = name;
  v.Environment = 'cluster40';
  v.Start = new Date(Date.UTC(2026, 11, day)).toISOString();
  v.End = new Date(Date.UTC(2026, 11, day, 1)).toISOString();
  v.Tasks = results.map(([ID, Status, extra], i) => ({
    Batch: i + 1, Source: 'client.yaml', Suite: 'io', Profile: 'disk', Group: 'g' + i,
    ScenarioID: ID + '-scenario', ID, Status, Execution: 'started', Disposition: 'required',
    Detail: Status === 'FAIL' ? name + ' check failed' : '', ...extra,
  }));
  v.MatrixRuns = [];
  delete v.Scenarios;
  return v;
}

test('round comparison chooses the latest completed peer and links both retained results', async (t) => {
  const old = datedMatrix('old', 14, [['write','FAIL']]);
  const prev = datedMatrix('prev', 15, [['write','PASS'],['read','FAIL'],['link','FAIL']]);
  const current = datedMatrix('current', 18, [
    ['link','FAIL',{Followups:[{Status:'PASS'}]}],['write','FAIL'],['read','PASS'],
  ]);
  const foreign = {...datedMatrix('other',17,[['write','FAIL']]), Environment:'cluster41'};
  const overlap = {...datedMatrix('overlap',16,[['write','FAIL']]), End:'2026-12-18T00:30:00Z'};
  const page = await render(t, {History:{runs:[]}, Reviews:[current,old,foreign,prev,overlap]});
  const strip = page.locator('.round-summary');
  assert.match(await strip.innerText(),/prev.*3 \/ 3 项可比/s);
  for (const text of ['新增失败 1','本轮恢复 1','持续失败 1']) assert.ok((await strip.innerText()).includes(text));
  await strip.getByText('新增失败 1').click();
  await page.locator('.round-table').waitFor();
  assert.equal(await page.locator('.round-task strong').innerText(),'write');
  assert.equal(await page.getByLabel('选择对比基线').locator('option').count(),2);
  await page.locator('.round-tabs .persistent').click();
  await page.locator('.round-task strong').getByText('link',{exact:true}).waitFor();
  const cells = page.locator('.round-side');
  assert.match(await cells.first().textContent(), /prev check failed/);
  assert.match(await cells.last().textContent(), /current check failed/);
  await page.getByLabel('选择对比基线').selectOption('old');
  await page.locator('.round-tabs .persistent').getByText('持续失败 1').waitFor();
  await page.locator('.round-task strong').getByText('write',{exact:true}).waitFor();
  await page.locator('.round-side').first().getByText('详情').click();
  await page.locator('.task.chosen').waitFor();
  assert.equal(await page.locator('.top select').inputValue(),'review:old');
  assert.match(await page.locator('.task.chosen').innerText(), /write/);
  await page.locator('.nav[data-page=overview]').click();
  assert.match(await page.locator('.round-summary').innerText(),/没有同环境/);
});

test('round comparison keeps evidence gaps and selection changes out of recovery counts', async (t) => {
  const prev = datedMatrix('prev',15,[
    ['x','FAIL'],['y','FAIL'],['z','FAIL'],['a','FAIL'],['b','INCONCLUSIVE'],['cfg','FAIL'],['dup','FAIL'],
    ['same','PASS'],['same','FAIL',{Profile:'remote'}],
  ]);
  const current = datedMatrix('current',16,[
    ['x','INCONCLUSIVE'],['y','BLOCKED',{Execution:'not-started'}],['z','PASS',{Execution:'unknown'}],
    ['b','PASS'],['cfg','PASS',{ScenarioID:'different'}],['dup','PASS'],['dup','FAIL'],
    ['same','FAIL',{Profile:'remote'}],['same','FAIL'],['obs','OBSERVED',{Disposition:'observation'}],
    ['skip','BLOCKED',{Disposition:'unsupported'}],
  ]);
  current.Matrix = 'changed';
  const page = await render(t, {History:{runs:[]}, Reviews:[prev,current]},390);
  const strip = page.locator('.round-summary');
  assert.match(await strip.innerText(),/2 \/ 9 项可比/);
  await strip.getByText('历史结果对比').click();
  const tabs = page.locator('.round-tabs');
  for (const text of ['新增失败 1','本轮恢复 0','持续失败 1','无法判定 6','本轮新增范围 1','本轮移出范围 2'])
    await tabs.getByText(text,{exact:true}).waitFor();
  assert.match(await page.locator('.round-context').innerText(),/矩阵不同/);
  assert.ok((await page.locator('.round-context').boundingBox()).height < 320);
  assert.ok(await page.locator('.round-results .scroll').evaluate(e => e.scrollWidth <= e.clientWidth));
  await tabs.locator('.uncertain').click();
  await tabs.locator('.uncertain[aria-current=page]').waitFor();
  const search = page.getByPlaceholder('搜索用例、配置、场景或原因');
  await search.fill('dup');
  assert.equal(await page.locator('.round-task').count(),2);
  assert.equal(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth),true);
});

test('native comparisons require the same plan and positive start evidence', async (t) => {
  const native = (name,day,status) => {
    const v = datedMatrix(name,day,[['read',status,{Execution:'',Starts:[{Status:status}]}],
      ['no-start',status,{Execution:'',Starts:[]}]]);
    return {...v, Full:false, Native:true, PlanName:'io.yaml', Code:1};
  };
  const data = {History:{runs:[]},Reviews:[native('prev',15,'FAIL'),
    {...native('subset',16,'PASS'),PlanName:'other.yaml'}, native('current',17,'PASS')]};
  const page = await render(t,data);
  assert.match(await page.locator('.round-summary').innerText(), /prev.*1 \/ 2 项可比.*本轮恢复 1/s);
});

test('a changed contract is not a recovery and compare defaults to the latest full round', async (t) => {
  const prev = datedMatrix('prev', 12, [['read','FAIL',{Contract:'a'}]]);
  const curr = datedMatrix('latest', 13, [['read','PASS',{Contract:'b'}]]);
  const page = await render(t,{History:{runs:[]}, Reviews:[prev,curr]});
  await page.evaluate(() => {location.hash = '#compare';});
  await page.locator('.round-tabs .recovered').getByText('本轮恢复 0').waitFor();
  await page.locator('.round-tabs .uncertain').click();
  await page.locator('.round-tabs .uncertain[aria-current=page]').waitFor();
  await page.getByText('用例定义或验收契约已改变').waitFor();
  assert.equal(await page.locator('.top select').inputValue(),'review:latest');
});

test('manual comparison retains both sides, category and search across details and reload', async (t) => {
  const reviews = ['old','prev','current'].map((name,i) => datedMatrix(name,14+i,[
    ['write',i === 1 ? 'PASS' : 'FAIL'],['read','FAIL'],
  ]));
  const newer = {...single().Runs[0], Environment:'test'};
  const history = {runs:[{run_id:'r', finished_at:'2026-12-21T20:00:00Z', verdict:'FAIL'}]};
  const page = await browser.newPage({viewport:{width:390,height:844}});
  page.setDefaultTimeout(4300);
  t.after(() => page.close());
  await page.route('http://report.test/view/**', route => {
    if (route.request().url().endsWith('latest.json'))
      return route.fulfill({json:{Kind:'devtest', ID:'abc', Targets:['test'], Verdict:'PASS', Passed:2, Total:2}});
    return route.fulfill({contentType:'text/html', body:
      '<meta charset="utf-8"><div id="portal"></div><div id="original"></div><template id="portal-style"><style>' +
      read('style.css') + '</style></template><script id="portal-data" type="application/json">' +
      JSON.stringify({History:history,Reviews:reviews,Runs:[newer]}).replaceAll('<','\\u003c') +
      '</script><script>' + read('app.js') + '</script>'});
  });
  await page.goto('http://report.test/view/');
  assert.equal(await page.locator('.top select').inputValue(),'review:current');
  await page.locator('.report-shortcuts a[href="/view/executions/abc"]').waitFor();
  assert.equal(await page.evaluate(() => document.documentElement.scrollWidth),390);
  await page.locator('.round-summary .persistent').click();
  await page.getByLabel('选择对比基线').selectOption('old');
  await page.locator('.round-tabs .persistent').getByText('持续失败 2').waitFor();
  await page.locator('.round-table input').fill('Write');
  const check = async () => {
    await page.locator('.round-tabs .persistent[aria-current=page]').waitFor();
    assert.equal(await page.locator('.round-task strong').innerText(),'write');
    assert.equal(await page.locator('.round-table input').inputValue(),'Write');
    assert.equal(await page.getByLabel('选择对比基线').inputValue(),'old');
  };
  await check();
  for (const side of [1,0]) {
    await page.locator('.round-side').nth(side).getByText('详情').click();
    await page.locator('.detail .task-actions').waitFor();
    await page.reload();
    assert.match(await page.locator('.round-origin').innerText(), /old.*current/);
    assert.equal(await page.locator('.detail .task-actions .delta').count(), side);
    if (side) assert.equal(await page.locator('.detail .task-actions .delta').innerText(),'持续失败');
    if (side) await page.goBack();
    else await page.getByText('返回历史对比').click();
    await check();
  }
  await page.getByLabel('选择对比基线').selectOption('prev');
  await page.locator('.round-tabs .new').click();
  assert.equal(await page.locator('.round-task strong').innerText(),'write');
  await page.goto('http://report.test/view/#compare?scope=review%3Acurrent&base=bad');
  await page.getByText('使用默认基线').click();
  await page.locator('.round-table').waitFor();
  assert.equal(await page.getByLabel('选择对比基线').inputValue(),'prev');
});

test('full history separates retained verdicts and later evidence, and breaks streaks on gaps', async (t) => {
  const reviews = ['first','second','third','last'].map((name,i) => datedMatrix(name,14+i,[
    ['rename',i === 3 ? 'PASS' : 'FAIL'],
    ['watermark',[1,2].includes(i) ? 'PASS' : 'FAIL'],
    ['write','FAIL',{Execution:i === 1 ? 'unknown' : 'started'}],
    ['flush','FAIL',{Contract:i === 2 ? 'obsolete' : 'current'}],
  ]));
  const sample = {S:{run_id:'later', started_at:'2026-12-21T00:00:00Z', finished_at:'2026-12-21T00:05:00Z',
      verdict:'FAIL', selection_scope:'suite-filter'}, Environment:'cluster40', File:'configs/client.yaml',
    Tasks:[{...reviews[0].Tasks[0], Started:true, Number:1}], URL:'./later/report.html'};
  const invalid = [
    {Environment:'cluster41'}, {File:'other.yaml'}, {Tasks:[{...sample.Tasks[0],Started:false}]},
    {Tasks:[{...sample.Tasks[0],Profile:'cache'}]}, {Tasks:[...sample.Tasks,...sample.Tasks]},
    {S:{...sample.S,started_at:'2026-12-17T00:04:00Z'}}, {S:{...sample.S,selection_scope:'suite'}},
    {S:{...sample.S,verdict:'UNFINISHED'}},
  ].map((extra,i) => ({...sample,...extra,S:{...sample.S,...extra.S,run_id:'other'+i}}));
  const page = await render(t,{History:{runs:[]}, Reviews:reviews, Runs:[sample,...invalid]});
  await page.locator('.round-summary .more').first().click();
  await page.locator('.round-tabs .later').waitFor();
  const row = name => page.locator('.round-task').filter({hasText:name});
  assert.match(await row('watermark').innerText(),/历史通过后再失败/);
  assert.match(await row('write').innerText(),/连续失败 2 轮.*失败 3 \/ 3/s);
  await page.locator('.round-tabs .uncertain').click();
  await page.locator('.round-tabs .uncertain[aria-current=page]').waitFor();
  assert.match(await row('flush').textContent(),/定义或契约不同/);
  assert.doesNotMatch(await row('flush').textContent(),/连续失败 [2-9]/);
  await page.locator('.round-tabs .later').click();
  await page.locator('.round-tabs .later[aria-current=page]').waitFor();
  assert.equal(await page.locator('.round-task strong').innerText(),'rename');
  assert.match(await page.locator('.round-results .delta').innerText(),/本轮恢复/);
  await page.locator('.history-trail summary').click();
  assert.match(await page.locator('.history-trail').innerText(),/失败 3 \/ 4.*首次失败.*first.*选测候选.*未核实/s);
  assert.equal(await page.locator('.later-result').count(),1);
  assert.equal(await page.locator('.later-result a').getAttribute('href'),'./later/report.html#raw?task=1');
  await page.locator('.round-side').last().getByText('详情').click();
  await page.locator('.detail .history-label').waitFor();
  assert.match(await page.locator('.detail .history-label').innerText(),/同场景再失败/);
  assert.match(await page.locator('.detail .task-actions').innerText(),/本轮恢复/);
});

test('team navigation fixes the round and baseline, aliases share a single environment ID', async t => {
  const page = await browser.newPage();
  t.after(() => page.close());
  page.setDefaultTimeout(4500);
  const reviews = [datedMatrix('older',14,[['write','FAIL']]),datedMatrix('latest',15,[['write','PASS']])];
  const data = {Reviews:reviews, Runs:single().Runs, History:{runs:[{run_id:'r',scope:'suite',finished_at:'2026-12-21T00:00:00Z'}]}};
  await page.route('http://report.test/view/**', route => {
    const path = route.request().url();
    const entry = {ID:'latest',Targets:['stor'],TargetIDs:['cluster40'],Name:'全量回归',Kind:'full-matrix',Verdict:'FAIL',Started:'2026-12-19'};
    if (path.endsWith('catalog.json')) return route.fulfill({json:[entry]});
    if (path.endsWith('latest.json')) return route.fulfill({json:{...entry,Aliases:{cluster40:'stor'}}});
    return route.fulfill({contentType:'text/html',body:'<meta charset="utf-8"><div id="portal"></div><div id="original"></div><template id="portal-style"></template>' +
      '<script id="portal-data" type="application/json">'+JSON.stringify(data)+'</script><script>'+read('app.js')+'</script>'});
  });
  for (const name of ['stor','cluster40']) {
    await page.goto('http://report.test/view/#executions?q=全量回归&env='+name);
    await page.locator('.catalog-task').waitFor();
    assert.equal(await page.getByLabel('全部环境').inputValue(),'cluster40');
    assert.match(await page.locator('.content tbody').innerText(),/cluster40（stor）/);
    await page.getByText('查看历史趋势').click();
    await page.locator('.panelhead').filter({hasText:'每日执行 · 1 次'}).waitFor();
    await page.locator('.nav[data-page=overview]').click();
    assert.equal(await page.locator('.top select').inputValue(),'review:latest');
  }
  for (const hash of ['','#compare']) {
    await page.goto('http://report.test/view/'+hash);
    await page.locator(hash ? '.round-table' : '.report-shortcuts').waitFor();
    await page.getByText('复制固定链接').click();
    const link = await page.locator('dialog textarea').inputValue();
    assert.match(link,/scope=review%3Alatest/);
    assert.match(link,/base=older/);
    await page.locator('dialog button').click();
  }
  await page.goto('http://report.test/view/#executions?scope=run%3Ar');
  await page.locator('.catalog-task').first().waitFor();
  await page.locator('.nav[data-page=overview]').click();
  assert.equal(await page.locator('.top select').inputValue(),'run:r');
});

test('lifecycle isolates the mismatched group and displays each original error once', async t => {
  const data = fullRound();
  data.Reviews[0].MatrixRuns[0].Snapshot.Groups = [
    {ID:'ok', State:'Closed', Lifecycle:{ready_mounts:3,released_mounts:3}},
    {ID:'retry', State:'Quarantined', Lifecycle:{ready_mounts:2,released_mounts:1},Errors:['unmount pid=52202','verify failed']},
  ];
  const page = await render(t,data);
  await page.locator('.release-check a[href^="#lifecycle"]').click();
  const panel = page.locator('.lifecycle-gaps');
  assert.match(await panel.innerText(),/需核查的批次 1.*差额 1.*锁已恢复.*独立核验/s);
  await panel.getByText('定位批次').click();
  assert.deepEqual(await page.locator('tr:focus td:nth-child(3) .note').allTextContents(),['unmount pid=52202','verify failed']);
});

test('review ledger links only matching evidence, requires closure and reopens on a later failure', async t => {
  const state = (Ticket,Result,Retest,Resolution) => ({Tracking:{Ticket,Result,Retest,Task:Retest?1:0,Owner:'Client',Acceptance:'核实原分支',Resolution}});
  const signed = {Run:'pass',Task:1,Reviewer:'reviewer',Date:'2024-12-20',Fix:'issue-17',Coverage:'读回一致'};
  const v = datedMatrix('report',12,[
    ['closed','FAIL',state('A01','PASS','pass',signed)],
    ['fail','PASS',state('A02','PASS','first',{...signed,Run:'first'})],
    ['insufficient','PASS',state('A03','INCONCLUSIVE','gap')],
    ['race','FAIL',state('A04','PASS','race')],
    ['pending','FAIL',state('A05','未复测')],
    ['missing','FAIL',state('A06','FAIL','wrong')],
  ]);
  v.Start='2024-12-12T01:00:00Z';v.End='2024-12-12T01:01:00Z';v.ReviewedAt='2024-12-20';
  v.Tasks[4].Tracking.Acceptance='核对 A01 的历史结果';
  const later = (run_id,status,i,day=14,Proof) => ({
    S:{run_id,verdict:status,selection_scope:'suite-case',started_at:'2024-12-'+day+'T01:00:00Z',finished_at:'2024-12-'+day+'T01:01:00Z'},
    Environment:'cluster40',File:'client.yaml',Tasks:[{...v.Tasks[i],Number:1,Started:true,Status:status,Proof}],
    URL:'./runs/'+run_id+'/report.html',
  });
  const data={History:{runs:[]},Reviews:[v],Runs:[
    later('pass','PASS',0),later('first','PASS',1),later('later','FAIL',1,21),later('gap','INCONCLUSIVE',2),
    later('race','PASS',3,14,{Race:{Rename:0,Unlink:8,Both:0,Other:0}}),
  ]};
  const page=await render(t,data,390);
  const strip=page.locator('.follow-summary');
  assert.match(await strip.innerText(),/专项台账 · 6 项/);
  await strip.getByText('专项台账 · 6 项').click();
  await page.locator('.follow-table tr').first().waitFor();
  for (const text of ['后续失败 1','复测通过待核实 1','后续无结论 1','尚未复测 1','已确认关闭 1','未找到匹配记录 1'])
    assert.ok((await page.locator('.round-tabs').innerText()).includes(text),text);
  assert.match(await page.locator('tbody tr').filter({hasText:'A02'}).innerText(),/原关闭记录.*需复核/);
  await page.locator('.follow-panel input').fill('a01');
  assert.equal(await page.locator('.follow-case').count(),1);
  assert.match(await page.locator('.follow-case').innerText(),/A01/);
  await page.locator('.follow-panel input').fill('');
  await page.locator('[data-filter=gap]').click();
  await page.locator('[data-filter=gap][aria-current=page]').waitFor();
  assert.match(await page.locator('.follow-status').innerText(),/删除获胜 8.*未覆盖/s);
  assert.ok(await page.evaluate(()=>document.documentElement.scrollWidth<=390));
  await page.locator('.follow-panel input').fill('A04');
  await page.locator('.follow-case a').first().click();
  await page.getByText('返回异常闭环').click();
  assert.equal(await page.locator('.follow-panel input').inputValue(),'A04');
});

test('semantic evidence separates timing, object errors and exact inode strings', async t=>{
  const data = fullRound(), raw = data.Reviews[0].MatrixRuns[0].Snapshot.Tasks[1];
  data.Reviews[0].Tasks[1].ID=raw.ID='data.writeback_restart_recovery';
  raw.Observations=[{Phase:'watch',StartMillis:10000,Millis:64360,Errno:5,Diagnosis:{phase:'watch · 第 0 轮 · 64s'}}];
  raw.Proof={Blocks:[{ID:'11_1_32',Put:2,Missing:4}],Stages:[{Phase:'old-writer-stopped',Pending:4,Uploaded:5}]};
  const page=await render(t,data);
  await page.getByText('1 项未达标').click();
  const facts=await page.locator('.semantic-proof').innerText();
  assert.match(facts,/10.000 秒.*64.360 秒.*54.360 秒/);
  assert.match(facts,/待上传 4 块.*11_1_32.*NoSuchKey 4/s);
  assert.doesNotMatch(await page.locator('.detail').innerText(),/第 0 轮/);
  data.Reviews[0].Tasks[1].ID=raw.ID='meta.rename_unlink_race';
  raw.Proof={Race:{Rename:0,Unlink:7,Both:1,Other:0}};
  raw.Finding='src-7 inode=1134567890123456789 rename errno=0 unlink errno=0\nclient1 dst-7 listed=true stat_errno=0 inode=1134567890123456789 read_errno=0 bytes=4096 matches_source=true';
  const race=await render(t,data);
  await race.getByText('1 项未达标').click();
  await race.locator('.semantic-proof summary').click();
  assert.match(await race.locator('.semantic-proof').innerText(),/双成功 1.*dst-7.*1134567890123456789/s);
});

test('permission failures distinguish caller identities from inode ownership', async t=>{
  const data=fullRound(), raw=data.Reviews[0].MatrixRuns[0].Snapshot.Tasks[1];
  data.Reviews[0].Tasks[1].ID=raw.ID='metadata.denied_mutations';
  raw.Issue={step:'identity',check:'identity'};
  raw.Proof={Owners:[{Inode:'1128996151587189952',Client1:'1003:1003',Client2:'1004:1004'}]};
  const page=await render(t,data);
  await page.getByText('1 项未达标').click();
  assert.match(await page.locator('.semantic-proof').innerText(),/进程实际 UID:GID 未记录.*1128996151587189952.*1003:1003.*1004:1004/s);
});

test('execution filters keep case and profile on the same task across trends', async t => {
  const page = await browser.newPage();
  t.after(() => page.close());
  page.setDefaultTimeout(4500);
  const entries = [
    {Type:'devtest', Scope:'case', Pairs:[['read','disk'],['write','remote']]},
    {Type:'integration', Scope:'suite', Pairs:[['read','remote']]},
  ].map((e,i)=>({...e, ID:String(i), Name:'job'+i, Started:'2026-12-19', Targets:['A'], Verdict:'PASS'}));
  await page.route('http://report.test/view/**', route => {
    if (route.request().url().endsWith('catalog.json')) return route.fulfill({json:entries});
    return route.fulfill({contentType:'text/html',body:
      '<meta charset="utf-8"><div id="portal"></div><div id="original"></div><template id="portal-style"></template>' +
      '<script id="portal-data" type="application/json">{"History":{"runs":[]}}</script>'});
  });
  await page.goto('http://report.test/view/#executions?caseID=read&profile=remote');
  await page.addScriptTag({content:read('app.js')});
  await page.locator('.catalog-task').first().waitFor();
  assert.deepEqual(await page.locator('.catalog-task').count(),1);
  assert.match(await page.locator('.catalog-task').innerText(),/job1/);
  await page.locator('select').filter({hasText:'全部类型'}).selectOption('devtest');
  assert.equal(await page.locator('.catalog-task').count(),0);
  await page.locator('select').filter({hasText:'全部 Profile'}).selectOption('disk');
  await page.locator('select').filter({hasText:'全部范围'}).selectOption('case');
  assert.match(await page.locator('.catalog-task').innerText(),/job0/);
  assert.match(page.url(),/execScope=case/);
  await page.getByText('查看历史趋势',{exact:true}).click();
  await page.locator('.panelhead').filter({hasText:'每日执行'}).first().waitFor();
  assert.match(await page.locator('.panelhead').first().innerText(),/1 次/);
});
