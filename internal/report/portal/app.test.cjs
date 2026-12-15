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
  Last: i === 1 ? 'PASS' : Status,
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
  executions: 5,
  first_executions: 4,
  auto_retries: 0,
  manual_retests: 1,
  known_failures: 1,
  new_failures: 0,
  unresolved: 1,
  statuses: { PASS: 1, FAIL: 1, BLOCKED: 1, OBSERVED: 1 },
  first_statuses: { PASS: 1, FAIL: 1, BLOCKED: 1, OBSERVED: 1 },
  latest_statuses: { PASS: 2, BLOCKED: 1, OBSERVED: 1 },
  assertion_statuses: { PASS: 1, FAIL: 1, BLOCKED: 1 },
  items: [
    {
      scenario_id: 'f',
      case: 'read',
      profile: 'disk',
      indices: [0, 1],
      verdict: 'FAIL',
      first: 'FAIL',
      last: 'PASS',
      known_issue: 'known-failure',
      executions: 3,
    },
    {
      scenario_id: 'p',
      case: 'read',
      profile: 'remote',
      indices: [2],
      verdict: 'PASS',
      first: 'PASS',
      last: 'PASS',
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
test('scenario rates, evidence selection, source links and case filters', async (t) => {
  const page = await render(t, single());
  const find = (s) => page.locator('#portal ' + s);
  assert.deepEqual(await find('.scenario-metrics strong').allTextContents(), ['3', '4', '33.33%', '33.33%']);
  assert.equal(await find('.execution-info').getAttribute('open'), null);
  await find('.execution-info summary').click();
  assert.match(await find('.execution-info').innerText(), /手动复测/);
  await find('.scenario-metrics .metric').nth(1).click();
  await find('.scene-summary').waitFor();
  assert.equal(await find('.list .task').count(), 4);
  assert.match(await find('.scene-meta').innerText(), /执行 3 次/);
  assert.match(await find('.scene-summary').innerText(), /已知问题/);
  assert.match(await find('.source-note').innerText(), /integration/);
  await find('.scene-sources summary').click();
  assert.equal(await find('.scene-sources tbody tr').count(), 2);
  await find('.scene-sources tbody a').first().click();
  await find('.source-note').filter({ hasText: 'smoke' }).waitFor();
  assert.equal(await find('.scene-summary .badge').first().innerText(), '失败');
  await find('input[type=search]').fill('quota');
  assert.equal(await find('.list .task').count(), 1);
  assert.equal(await find('img').count(), 0);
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
  assert.match(await page.locator('#portal main').innerText(), /按配置名估算场景/);
  assert.equal(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), true);
  await page.locator('.scenario-links a').filter({ hasText: '诊断场景' }).click();
  await page.locator('.list .task').waitFor();
  assert.match(await page.locator('.list .task').innerText(), /flush/);
  await page.locator('.brand').evaluate((x) => x.click());
  await page.locator('.scenario-links a').filter({ hasText: '未获判定' }).click();
  await page.locator('.list .task').waitFor();
  assert.match(await page.locator('.list .task').getAttribute('title'), /quota/);
  assert.match(await page.locator('.list .task').innerText(), /受阻/);
});
test('diagnostic-only and unfinished reports do not claim a pass rate', async (t) => {
  const page = await render(t, single({ ...quality, assertions: 0, assertion_statuses: {} }));
  assert.deepEqual((await page.locator('.scenario-metrics strong').allTextContents()).slice(2), ['—', '—']);
  const draft = await render(t, single(quality, 'UNFINISHED'));
  assert.deepEqual((await draft.locator('.scenario-metrics strong').allTextContents()).slice(2), ['—', '—']);
});

test('mobile overview wraps long review links without widening the document', async (t) => {
  const view = single();
  view.History = { runs: [{ run_id: 'r', scope: 'suite', finished_at: '2026-12-15' }] };
  const name = 'full-regression-' + 'a'.repeat(64);
  view.Reviews = [{ Name: name, Tasks: tasks, Scenarios: { ...quality, legacy: true } }];
  const page = await render(t, view, 390);
  await page.setViewportSize({ width: 390, height: 844 });
  const link = page.locator('.comparison .more').filter({ hasText: name });
  await link.waitFor();
  assert.equal(await page.evaluate(() => document.documentElement.scrollWidth), 390);
  assert.ok(
    await link.evaluate((el) => el.getBoundingClientRect().right <= el.parentElement.getBoundingClientRect().right),
  );
  await link.click();
  await page.locator('main').filter({ hasText: '按配置名估算场景' }).waitFor();
  assert.equal(await page.locator('.top select').inputValue(), 'review:' + name);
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

test('historical unmatched failures remain distinct from diagnostic errors', async (t) => {
  const view = structuredClone(quality);
  view.legacy = true;
  view.known_failures = 0;
  view.new_failures = 1;
  delete view.items[0].known_issue;
  view.items[3].verdict = 'ERROR';
  view.statuses = { PASS: 1, FAIL: 1, BLOCKED: 1, ERROR: 1 };
  const page = await render(t, single(view));
  const links = page.locator('.scenario-links a');
  assert.match(await page.locator('#portal main').innerText(), /未记录的已知问题无法追溯/);
  assert.match(await links.first().innerText(), /^未匹配\s*1$/);
  await links.filter({ hasText: '诊断异常' }).click();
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
