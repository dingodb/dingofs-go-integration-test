// Standalone, offline report explorer. Keep dynamic values in text nodes.
(() => {
  'use strict';
  const data = JSON.parse(document.getElementById('portal-data').textContent);
  const historyData = data.History;
  const domains = new Map((data.Domains || []).flatMap((d) => d.Cases.map((id) => [id, d.Name])));
  const modules = new Map((data.Domains || []).flatMap((d) => Object.entries(d.Modules || {})));
  const moduleOf = (t) => t.BusinessModule || modules.get(t.ID) || '';
  const domainOf = (t) => t.BusinessDomain || domains.get(t.ID) || '未分类';
  const byCase = (rows) => group(rows, (t) => t.ID);
  const runs = data.Runs || [],
    reviews = data.Reviews || [];
  const isActive = (v) => v.Native && (!v.End || v.End.startsWith('0001-'));
  reviews.sort(
    (a, b) =>
      Number(a.Native) - Number(b.Native) ||
      Number(isActive(a)) - Number(isActive(b)) ||
      (a.Native && (a.End || '').localeCompare(b.End || '')) ||
      a.Name.localeCompare(b.Name),
  );
  const runMap = new Map(runs.map((r) => [r.S.run_id, r]));
  const original = document.getElementById('original');
  const root = document.getElementById('portal').attachShadow({ mode: 'open' });
  const style = document.getElementById('portal-style').content;
  root.append(style.cloneNode(true));
  const icons = {
    brand: 'M2 7 12 2l10 5-10 5z M2 12l10 5 10-5M2 17l10 5 10-5',
    overview: 'M3 3h7v7H3zM14 3h7v7h-7zM3 14h7v7H3zM14 14h7v7h-7z',
    suites: 'M3 20V5h7l2 3h9v12zM7 12h10M7 16h6',
    cases: 'M8 5h13M8 12h13M8 19h13M3 5h.2M3 12h.2M3 19h.2',
    coverage: 'M3 4h18v16H3zM3 10h18M3 15h18M9 4v16M15 4v16',
    failures: 'M12 3 2 20h20L12 3ZM12 9v4M12 16.5v.1',
    environment: 'M3 3h18v7H3zM3 14h18v7H3zM7 6.5h1M7 17.5h1',
    cache: 'M4 6a8 3 0 1 0 16 0a8 3 0 1 0-16 0M4 6v12a8 3 0 0 0 16 0V6M4 12a8 3 0 0 0 16 0',
    lifecycle: 'M4 11a8 8 0 0 1 14-4l2 2m0-6v6h-6M20 13a8 8 0 0 1-14 4l-2-2m0 6v-6h6',
    timeline: 'M3 4v16h18M7 6h8M12 11h9M6 16h5',
    trends: 'm3 17 6-6 4 4 8-9M15 6h6v6',
    history: 'M3 12a9 9 0 1 1 2.6 6.4M3 5v7h7M12 7v5l3 2',
    link: 'M9 15l6-6M7 11l-2 2a4.2 4.2 0 0 0 6 6l2-2M11 7l2-2a4.2 4.2 0 0 1 6 6l-2 2',
    arrow: 'M4 12h16m-6-6 6 6-6 6',
    down: 'm6 9 6 6 6-6',
    check: 'm5 12 4 4L19 6',
    info: 'M22 12a10 10 0 1 1-20 0 10 10 0 1 1 20 0M12 11v5m0-9v.2',
    raw: 'M6 2h8l5 5v15H6zM14 2v6h5M10 12h5M10 16h4',
    search: 'M10 3a7 7 0 1 0 0 14 7 7 0 1 0 0-14m5 12 6 6',
  };
  function icon(name) {
    const svg = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
    svg.setAttribute('viewBox', '0 0 24 24');
    svg.setAttribute('aria-hidden', 'true');
    const path = document.createElementNS(svg.namespaceURI, 'path');
    path.setAttribute('d', icons[name]);
    svg.append(path);
    return svg;
  }
  function el(tag, cls, ...children) {
    const node = document.createElement(tag);
    if (cls) node.className = cls;
    node.append(...children.flat(Infinity).filter((x) => x !== null && x !== undefined && x !== false));
    return node;
  }
  const div = (cls, ...kids) => el('div', cls, ...kids);
  const span = (cls, ...kids) => el('span', cls, ...kids);
  const muted = (...kids) => span('muted', ...kids);
  const mono = (v) => span('mono', v || '—');
  const heading = (text) => el('h3', '', text);
  const empty = (text) => div('empty', text);
  function link(href, cls, ...kids) {
    const a = el('a', cls, ...kids);
    a.setAttribute('href', href);
    return a;
  }
  function button(text, action, cls = 'btn') {
    const b = el('button', cls, text);
    b.type = 'button';
    b.onclick = action;
    return b;
  }
  function select(label, options, value, change) {
    const s = el(
      'select',
      '',
      options.map(([v, k]) => new Option(k, v)),
    );
    s.setAttribute('aria-label', label);
    s.value = value || '';
    s.onchange = () => change(s.value);
    return s;
  }
  function search(placeholder, change) {
    const input = el('input');
    input.type = 'search';
    input.placeholder = placeholder;
    input.setAttribute('aria-label', placeholder);
    input.oninput = () => change(input.value.trim().toLowerCase());
    return el('label', 'search', icon('search'), input);
  }
  const names = {
    PENDING: '待执行',
    RUNNING: '执行中',
    REVIEW: '多轮复核',
    PASS: '通过',
    FAIL: '失败',
    BLOCKED: '受阻',
    INCONCLUSIVE: '证据不足',
    OBSERVED: '仅观察',
    SKIP: '跳过',
    SKIPPED: '跳过',
    CANCELLED: '已取消',
    TIMEOUT: '超时',
    ERROR: '错误',
    INCOMPLETE: '未完整',
    UNFINISHED: '未定稿',
    NOT_RUN: '未执行',
  };
  const colors = {
    PASS: '#119c85',
    FAIL: '#e0525c',
    BLOCKED: '#df9321',
    INCONCLUSIVE: '#8d73d3',
    OBSERVED: '#4986d8',
    SKIP: '#98a4b7',
    CANCELLED: '#98a4b7',
    ERROR: '#be3e68',
    TIMEOUT: '#d87934',
  };
  const color = (s) => (Object.hasOwn(colors, s) ? colors[s] : '#8794a8');
  const statusText = (s) => (Object.hasOwn(names, s) ? names[s] : s || '未记录');
  const good = (s) => s === 'PASS';
  const problem = (s) => !!s && !pending(s) && !['PASS', 'OBSERVED', 'SKIP', 'SKIPPED'].includes(s);
  const priority = ['FAIL', 'ERROR', 'TIMEOUT', 'INCONCLUSIVE', 'BLOCKED', 'CANCELLED', 'OBSERVED', 'SKIP', 'PASS'];
  const rank = (s) => (priority.includes(s) ? priority.indexOf(s) : priority.indexOf('OBSERVED'));
  const byPriority = (a, b) => rank(a.Status) - rank(b.Status) || Number(!!a.Known.length) - Number(!!b.Known.length);
  function badge(s, full = false) {
    const b = span('badge', full ? s : statusText(s));
    b.title = s || '未记录';
    b.style.setProperty('--tone', color(s));
    return b;
  }
  function dot(s) {
    const d = span('dot');
    d.style.background = color(s);
    return d;
  }
  function group(rows, key) {
    const map = new Map();
    for (const r of rows) {
      const k = key(r);
      if (!map.has(k)) map.set(k, []);
      map.get(k).push(r);
    }
    return map;
  }
  function counts(rows) {
    return [...group(rows, (t) => t.Status)].map(([s, v]) => [s, v.length]).sort((a, b) => b[1] - a[1]);
  }
  const unique = (items) => Array.from(new Set(items.filter(Boolean)));
  const pct = (n, d) => (d ? ((100 * n) / d).toFixed(2) + '%' : '—');
  const date = (v) => (v ? new Date(v).toLocaleString('sv-SE', { timeZone: 'Asia/Shanghai' }) : '—');
  const short = (id) => id?.slice(0, 8) || '—';
  const duration = (ms) =>
    ms > 60000
      ? Math.floor(ms / 60000) + ' 分 ' + Math.floor((ms / 1000) % 60) + ' 秒'
      : ms >= 1000
        ? (ms / 1000).toFixed(2) + ' s'
        : ms > 0
          ? Number(ms.toFixed(2)) + ' ms'
          : '—';
  const label = (r) =>
    r.S.run_name || [r.Environment, r.S.suite_name, short(r.S.run_id)].filter(Boolean).join(' · ');
  const scopeKey = (r) => 'run:' + r.S.run_id;
  const reviewKey = (v) => (v.Native ? 'regression:' : 'review:') + v.Name;
  const reviewLabel = (v) =>
    v.Native
      ? [
          v.Release ? '发布必测' : '回归计划',
          v.PlanName,
          v.Environment,
          short(v.Name),
          isActive(v) ? '未定稿' : '',
        ]
          .filter(Boolean)
          .join(' · ')
      : '全量回归 · ' + v.Name;
  const choices = [
    ...reviews
      .slice()
      .reverse()
      .map((v) => [reviewKey(v), reviewLabel(v)]),
    ...runs.map((r) => [scopeKey(r), (r.S.verdict === 'UNFINISHED' ? '未定稿 · ' : '') + label(r)]),
  ];
  let state, selected, review, run, activeRuns, tasks, suites, groups, quality, scenarios;
  function readRoute() {
    const [parts, query] = location.hash.slice(1).split('?');
    const params = Object.fromEntries(new URLSearchParams(query));
    const [page, suite] = parts.split('/');
    let decoded = '';
    try {
      decoded = decodeURIComponent(suite || '');
    } catch {
      decoded = '无效链接';
    }
    return { page: page || 'overview', suite: decoded, ...params };
  }
  function url(page, params = {}) {
    const options = new URLSearchParams();
    const values = { scope: selected, ...params };
    for (const [k, v] of Object.entries(values)) {
      if (k !== 'suite' && v && (k !== 'scope' || historyData)) options.set(k, v);
    }
    return (
      '#' +
      page +
      (params.suite ? '/' + encodeURIComponent(params.suite) : '') +
      (options.size ? '?' + options : '')
    );
  }
  function navigate(page, params) {
    location.hash = url(page, params);
  }
  function taskURL(t, page = t.scene ? 'cases' : 'suites', suite = t.Suite) {
    return url(page, { suite: page === 'suites' ? suite : '', task: t.key });
  }
  const pages = {
    overview: '测试总览',
    suites: '执行来源',
    cases: '按功能浏览',
    coverage: '覆盖矩阵',
    failures: '异常分析',
    environment: '运行环境',
    cache: '缓存路径',
    lifecycle: '客户端生命周期',
    timeline: '执行时间轴',
    faults: '故障与恢复',
    history: '执行记录',
    trends: '趋势与版本',
    raw: historyData ? '历史明细' : '完整证据',
  };
  const navGroups = [
    ['overview', '测试总览', ['overview']],
    ['cases', '测试场景', ['cases', 'suites', 'coverage']],
    ['failures', '异常分析', ['failures']],
    ['environment', '环境与诊断', ['environment', 'cache', 'lifecycle', 'faults', 'timeline']],
    historyData ? ['history', '执行历史', ['history', 'trends', 'raw']] : ['raw', '完整证据', ['raw']],
  ];
  const historyIndex = new Map((historyData?.runs || []).map((row) => [row.run_id, row]));
  const groupName = (v) =>
    (v || '').replace(/(?:^|\b)[0-9a-f]{64}-/gi, '').replace(/\b[0-9a-f]{32,64}\b/gi, (x) => x.slice(0, 8));
  const modeName = (v) =>
    ({ managed: '动态挂载', attached: '已有挂载', 'cache-only': '缓存节点' })[v] || v || '未记录';
  const kindName = (v) =>
    ({ dev: '开发自测', smoke: '冒烟测试', integration: '集成测试', fault: '故障验证' })[v] || v || '测试';
  const pending = (s) => ['PENDING', 'UNFINISHED', 'RUNNING', 'NOT_RUN'].includes(s);
  const changes = {
    improved: '复核转通过',
    regressed: '复核通过转失败',
    new: '新增失败',
    persistent: '持续失败',
    recovered: '本轮恢复',
    known: '已知问题复现',
    unknown: '未匹配已知问题',
    diagnostic: '仅观察场景',
    assertion: '功能验证场景',
    unresolved: '断言未判定',
    repeated: '多来源场景',
    other: '需核查',
    pending: '待执行或未定稿',
    blockedCases: '全部场景受阻的用例',
    blockedScenes: '受阻且未启动的场景',
  };
  const changeFor = (t, row) => {
    const key = [t.Group, t.Profile || '', t.ID].join(' / ');
    if (row?.compared_to) {
      if (row.new_failures?.includes(key)) return 'new';
      if (row.persistent_failures?.includes(key)) return 'persistent';
      if (row.recovered?.includes(key)) return 'recovered';
    }
    // Parent retries have their own evidence, never use them to fill gaps in the history baseline.
    if (row) return '';
    const before = t.Previous?.status;
    if (before === 'FAIL' && t.Status === 'PASS') return 'recovered';
    if (before === 'FAIL' && t.Status === 'FAIL') return 'persistent';
    if (before === 'PASS' && t.Status === 'FAIL') return 'new';
    return '';
  };
  function matchFilter(t, key) {
    if (!key) return true;
    switch (key) {
      case 'blockedCases':
        return t.caseBlocked;
      case 'blockedScenes':
        return blockedBeforeStart(t);
      case 'assertion':
        return t.scene && !t.scene.observation;
      case 'diagnostic':
        return t.scene?.observation;
      case 'unresolved':
        return t.scene && !t.scene.observation && !['PASS', 'FAIL'].includes(t.Status);
      case 'repeated':
        return t.entries?.length > 1;
      case 'known':
      case 'unknown':
        return !t.scene?.observation && t.Status === 'FAIL' && Boolean(t.Known?.length) === (key === 'known');
      case 'other':
        return problem(t.Status) && t.Status !== 'FAIL';
      case 'improved':
        return t.First && !pending(t.First) && t.First !== 'PASS' && good(t.Status);
      case 'regressed':
        return t.First === 'PASS' && t.Status === 'FAIL';
      case 'pending':
        return pending(t.Status);
      case 'issues':
        return problem(t.Status);
      default:
        return t.change === key || t.entries?.some((entry) => entry.change === key);
    }
  }
  const family = (t) =>
    JSON.stringify(
      t.Status === 'FAIL' && t.Known?.length
        ? ['known', ...t.Known]
        : [t.Status, t.ID, t.Issue?.step, t.Issue?.check],
    );
  const lastRun = (historyData?.runs || []).find(
    (x) => x.finished_at && !x.parent_run && !x.regression_child && ['suite', 'run-file'].includes(x.scope),
  );
  function defaultScope() {
    // Preserve #suites/<name> links even if the latest selection has a different suite.
    if (state.page === 'suites' && state.suite) {
      const match = (t) => t.Suite === state.suite || t.Sources?.some((x) => x.suite === state.suite);
      const grouped = reviews.findLast((v) =>
        v.Tasks.some(
          (t) =>
            match(t) ||
            (t.Run && runMap.get(t.Run)?.Tasks?.[t.Number - 1] && match(runMap.get(t.Run).Tasks[t.Number - 1])),
        ),
      );
      if (grouped) return reviewKey(grouped);
      const single = runs.find((r) => r.Tasks?.some(match));
      if (single) return scopeKey(single);
    }
    const finalized = reviews.findLast((v) => v.Native && !isActive(v));
    if (finalized && (!lastRun || Date.parse(finalized.End) >= Date.parse(lastRun.finished_at)))
      return reviewKey(finalized);
    if (lastRun) return 'run:' + lastRun.run_id;
    return choices[0]?.[0] || '';
  }
  const blockedBeforeStart = (t) => t.Status === 'BLOCKED' && t.scene?.executed === false;
  function scope() {
    review = reviews.find((v) => reviewKey(v) === selected);
    run = historyData ? runs.find((r) => scopeKey(r) === selected) : runs[0];
    const current = review ? review.Tasks : run?.Tasks || [];
    tasks = current.map((record, i) => {
      const r = review ? runMap.get(record.Run) : run;
      const raw = review ? r?.Tasks?.[record.Number - 1] : record;
      const t = {
        ...raw,
        ...record,
        r,
        rawStatus: raw?.Status,
        Suite: raw?.Suite || record.Suite || record.Source || '未分组',
        Group: raw?.Group || record.Group,
        Known: review ? unique([record.Known, ...(raw?.Known || [])]) : raw?.Known || [],
      };
      t.key = review ? JSON.stringify([t.Batch, t.Source, t.Group, t.ID, t.Profile]) : r.S.run_id + '/' + t.Number;
      t.profiles = unique([t.Profile, ...(t.Sources || []).map((x) => x.environment_profile)]);
      t.suites = unique([t.Suite, ...(t.Sources || []).map((x) => x.suite)]);
      t.change = review ? '' : changeFor(t, historyIndex.get(r.S.run_id));
      t.matches = (r?.S.issue_matches || []).filter(
        (x) =>
          x.case === t.ID &&
          x.group_id === t.Group &&
          x.environment_profile === t.Profile &&
          x.status === t.Status,
      );
      t.search = [
        domainOf(t), moduleOf(t),
        t.ID,
        t.Name,
        t.Description,
        t.Group,
        t.Session,
        t.Instance,
        t.Source,
        t.profiles,
        t.suites,
        t.Status,
        t.Detail,
        t.Finding,
        t.Issue?.reason,
        t.Issue?.check,
        t.Known,
        t.matches.map((x) => x.reason),
        ...(t.Steps || []).map((s) => [s.ID, s.Description, s.Actor, s.Operation, s.Detail]),
        ...(t.Observations || []).map((o) => o.Mismatches),
      ]
        .join(' ')
        .toLowerCase();
      return t;
    });
    activeRuns = run ? [run] : unique(tasks.map((t) => t.r));
    suites = new Map();
    for (const t of tasks)
      for (const s of t.suites) {
        if (!suites.has(s)) suites.set(s, []);
        suites.get(s).push(t);
      }
    suites = new Map([...suites].sort((a, b) => b[1].length - a[1].length));
    groups = activeRuns.flatMap((r) => (r.Groups || []).map((g) => ({ ...g, r })));
    quality = review ? review.Scenarios : run?.S.scenario_summary;
    // The runner owns scenario identities and verdicts. The browser only joins
    // those rows to evidence, keeping separate entries reachable by old links.
    scenarios = (quality?.items || []).map((item) => {
      const sources = (item.indices || []).map((i) => tasks[i]).filter(Boolean);
      const chosen =
        sources.find(
          (t) =>
            t.Status === item.verdict &&
            (item.verdict !== 'FAIL' || (item.known_issue ? t.Known.includes(item.known_issue) : !t.Known.length)),
        ) ||
        sources.find((t) => t.Status === item.verdict) ||
        sources[0];
      return {
        ...chosen,
        scene: item,
        entries: sources,
        attempts: repeatedStarts(item, sources),
        key: chosen?.key || item.scenario_id,
        ID: item.case,
        Profile: item.profile,
        profiles: unique([item.profile, ...sources.flatMap((t) => t.profiles)]),
        Status: item.verdict,
        First: item.first,
        Last: item.last,
        Known: item.known_issue ? [item.known_issue] : [],
        matches: chosen?.matches || [],
        search: [item.case, item.profile, item.known_issue, ...sources.map((t) => t.search)]
          .join(' ')
          .toLowerCase(),
      };
    });
    for (const variants of byCase(scenarios).values()) {
      if (variants.every(blockedBeforeStart)) {
        for (const t of variants) t.caseBlocked = true;
      }
    }
  }
  function copyButton(label, read) {
    const b = button([icon('link'), label], async () => {
      const text = read();
      try {
        await navigator.clipboard.writeText(text);
        b.textContent = '已复制';
        setTimeout(() => b.replaceChildren(icon('link'), label), 1600);
      } catch {
        const d = el('dialog', 'copy-dialog'),
          field = el('textarea', '');
        field.readOnly = true;
        field.value = text;
        d.append(
          div(
            'line',
            heading(label),
            button('关闭', () => d.close()),
          ),
          field,
          note('已选中文本，可按 Ctrl+C 或 ⌘C 复制。'),
        );
        d.onclose = () => d.remove();
        root.append(d);
        d.showModal();
        field.select();
      }
    });
    return b;
  }
  function frame() {
    const sidebar = el('aside', 'rail', link(url('overview'), 'brand', icon('brand'), 'DingoFS'));
    const issues = (quality?.items ? scenarios : tasks).filter((t) => problem(t.Status)).length;
    const active = navGroups.find((g) => g[2].includes(state.page));
    for (const nav of navGroups) {
      const [k, name] = nav;
      const a = link(
        url(k),
        'nav' + (nav === active ? ' active' : ''),
        icon(k),
        name,
        k === 'failures' && issues ? span('count', issues) : null,
      );
      if (nav === active) a.setAttribute('aria-current', 'page');
      sidebar.append(a);
    }
    sidebar.append(
      div(
        'railfoot',
        icon('brand'),
        span('', 'DingoFS Test Runner', el('small', '', historyData ? '历史报告中心' : '单次运行报告')),
      ),
    );
    const temporary = location.pathname.startsWith('/view/');
    const copy = copyButton(temporary ? '复制临时链接' : '复制链接', () => location.href);
    if (temporary) copy.title = '含预览凭证，仅限本人使用。提交缺陷请复制问题摘要。';
    const top = div(
      'top',
      div('crumb', muted('报告中心'), span('sep', '/'), active?.[1] || '页面不存在'),
      historyData && choices.length
        ? select('切换复核清单或执行记录', choices, selected, (v) => navigate('overview', { scope: v }))
        : null,
      copy,
    );
    const main = el('main', 'content');
    if (active?.[2].length > 1)
      main.append(
        div(
          'subtabs',
          active[2].map((k) => link(url(k), k === state.page ? 'current' : '', pages[k])),
        ),
      );
    root.replaceChildren(style.cloneNode(true), sidebar, div('workspace', top, main));
    return main;
  }

  function panel(title, body, more = null, cls = '') {
    return div('panel ' + cls, div('panelhead', heading(title), more), body);
  }
  function table(cols, rows, msg = '当前范围没有记录') {
    if (!rows.length) return empty(msg);
    return div(
      'scroll',
      el(
        'table',
        '',
        el(
          'thead',
          '',
          el(
            'tr',
            '',
            cols.map((c) => el('th', '', c)),
          ),
        ),
        el(
          'tbody',
          '',
          rows.map((row) =>
            el(
              'tr',
              '',
              row.map((v) => el('td', '', v)),
            ),
          ),
        ),
      ),
    );
  }
  function cards(entries) {
    return div(
      'cards',
      entries.map(([k, v, n, ic, href, hint]) =>
        div('metric',
          div('line', div('metric-label', href ? link(href, 'muted metric-action', k) : muted(k), hint), icon(ic)),
          el('strong', '', v),
          el('small', '', n),
        ),
      ),
    );
  }
  function callout(...children) {
    return div('callout', icon('failures'), div('', ...children));
  }
  const more = (page, title) => link(url(page), 'more', title, icon('arrow'));
  const note = (...text) => el('p', 'note', ...text);

  function title(text, caption, extra) {
    return div('heading', div('', el('h1', '', text), caption ? note(caption) : null), extra);
  }
  function evidence(t) {
    if (!t.r) return muted(t.Status === 'BLOCKED' ? '预检受阻' : '无子报告');
    if (!historyData) return link(url('raw', { task: t.Number }), 'more', '完整证据', icon('arrow'));
    return link(
      t.r.URL + (t.r.URL.endsWith('.html') ? '#raw?task=' + t.Number : ''),
      'more',
      '原始报告',
      icon('arrow'),
    );
  }
  function versions(r) {
    return unique([r?.S.revision, ...(r?.S.versions || []).map((v) => v.component + ' ' + (v.version || '未采集'))]).join(' · ');
  }
  const outcomeTitle = () =>
    review ? (review.Release ? '发布必测' : review.Native ? '回归计划' : '全量回归测试') : kindName(run.S.run_type);

  // Version and timing evidence can include earlier attempts that do not
  // supply the retained verdict. Leave the diagnostic scope unchanged.
  function reportSources() {
    if (!review) return [run];
    if (review.SourceRuns?.length) return review.SourceRuns.map((id) => runMap.get(id)).filter(Boolean);
    const attempts = tasks.flatMap((t) => (t.Starts || []).map((a) => runMap.get(a.Run)));
    return unique([...activeRuns, ...attempts]);
  }
  // CI release declarations and actual runtime builds are different facts.
  // Never compare the runner revision, a pre-upgrade snapshot or a storage build.
  function clusterVersion(sources) {
    const parts = [
      ['cluster', '统一发布'], ['mds', 'MDS'], ['client', '客户端'], ['cache', '缓存'],
    ].map(([key, name]) => ({ key, name, values: new Set(), count: 0 }));
    const [release, mds, client, cache] = parts;
    let incomplete = Boolean(review && !review.Native && !review.SourceRuns?.length);
    for (const r of sources) {
      const observed = new Set();
      for (const v of r.S.versions || []) {
        if (v.source === '准备前探测') continue;
        const key = v.component === 'server' && /^mds(?:$|[-_.0-9])/i.test(v.target) ? 'mds' : v.component;
        const part = parts.find((p) => p.key === key);
        if (!part || (v.source === 'CI 声明' && part !== release)) continue;
        const build = (v.version || '').trim().replace(/\s+\[(local|ci\/cd)\]$/, '');
        if (!build || /^(?:unknown|n\/a|-+)$/i.test(build)) {
          incomplete = true;
          continue;
        }
        part.values.add(build);
        observed.add(part);
      }
      for (const part of observed) part.count++;
      if (r.VersionGap || !observed.has(mds) || !observed.has(client) || !observed.has(release) ||
          (r.UsesRemoteCache && !observed.has(cache))) incomplete = true;
    }
    const measured = unique([...mds.values, ...client.values, ...cache.values]);
    // A Git abbreviation can agree with a longer revision without proving identity.
    const longest = measured.reduce((a, b) => b.length > a.length ? b : a, '');
    const revision = /^(.+)-([0-9a-f]{7,40})$/i;
    const full = revision.exec(longest);
    const compatible = (v) => {
      if (v === longest) return true;
      const short = revision.exec(v);
      return full && short && full[1] === short[1] && full[2].startsWith(short[2]);
    };
    const mixed = !measured.every(compatible);
    const declared = release.values.size === 1 && release.values.has(longest);
    const verified = declared && !incomplete && measured.length === 1;
    let label = longest;
    let reason = '统一发布声明与已核实的组件版本一致。';
    if (!longest) {
      label = '未采集';
      reason = '没有可核实的运行版本。';
    } else if (mixed) {
      label = '混合版本';
      reason = '所选执行记录中的组件版本不一致。';
    } else if (!verified) {
      const onlyClient = !mds.count && !cache.count;
      label += onlyClient ? '（客户端）' : '（部分核实）';
      if (measured.length > 1) reason = '提交号仅前缀相符，无法确认是否为同一构建。';
      else if (!release.count) reason = '缺少统一发布声明，仅展示已采集的组件版本。';
      else if (!declared) reason = '统一发布声明与实测版本未能完全对应。';
      else reason = '部分运行或组件缺少版本记录。';
    }
    return { parts, label, reason, mixed };
  }
  function versionField(info) {
    const rows = info.parts.map((p) =>
      div('version-row', span('', p.name), span('', [...p.values].join(' · ') || '未采集')));
    const detail = div('version-info', rows, div('version-note', info.reason));
    return explanation('cluster-version' + (info.mixed ? ' mixed' : ''), info.label, detail, info.reason);
  }
  function explanation(cls, label, message, description = message) {
    const summary = el('summary', '', label, icon('info'));
    summary.title = description;
    if (!label) summary.setAttribute('aria-label', description);
    const item = el('details', 'explanation ' + cls, summary, div('explanation-body', message));
    item.onfocusout = (e) => { if (!item.contains(e.relatedTarget)) item.open = false; };
    item.onkeydown = (e) => { if (e.key === 'Escape') item.open = false; };
    return item;
  }
  function historyNotice() {
    if (!review) return null;
    if (review.Native) {
      return quality?.manual_retests
        ? explanation('history-notice', '含补测', '该计划包含手动复测。首次失败与后续结果可在场景详情中核对。')
        : null;
    }
    const repeated = tasks.some((t) => t.Attempts?.includes('>'));
    return explanation('history-notice', repeated ? '含补测' : '历史汇总',
      (repeated ? '历史汇总含补测' : '该报告来自历史汇总') + '，不能作为单轮验收结果。');
  }
  const timestamp = (v) => v && !v.startsWith('0001-') && Number.isFinite(Date.parse(v)) ? v : '';
  function reportTimes() {
    return [timestamp(review ? review.Start : run.S.started_at), timestamp(review ? review.End : run.S.finished_at)];
  }
  function elapsedTime(ms) {
    if (!(ms > 0)) return '—';
    if (ms < 60000) return duration(ms);
    const minutes = Math.floor(ms / 60000);
    const seconds = Math.floor(ms / 1000) % 60;
    return minutes >= 60
      ? Math.floor(minutes / 60) + 'h ' + (minutes % 60) + 'm'
      : minutes + 'm ' + seconds + 's';
  }
  function elapsedSoFar(start, sources) {
    const latest = sources.reduce((last, r) => {
      const finished = timestamp(r.S.finished_at);
      return finished ? Math.max(Date.parse(finished), last) : last;
    }, 0);
    const elapsed = latest - Date.parse(start);
    return elapsed > 0 ? '至少 ' + elapsedTime(elapsed) : '待确认';
  }
  function overviewHeader(result, incomplete) {
    const sources = reportSources();
    const legacy = review && !review.Native;
    const [start, end] = reportTimes();
    const field = (label, value, help) => {
      const item = div('meta-field', el('dt', '', label), el('dd', '', value || '—'));
      if (help) item.title = help;
      return item;
    };
    const environment = review?.Environment || unique(sources.map((r) => r.Environment || r.S.environment_id)).join(' / ');
    // A draft can outlive a crashed process. Do not treat the browser clock as a heartbeat.
    const elapsed = Date.parse(end) - Date.parse(start);
    return el(
      'section',
      'overview-header',
      div('heading', div('report-title', el('h1', '', outcomeTitle()), historyNotice()), result),
      el('dl', 'report-meta',
        field('测试环境', environment),
        field('集群版本', versionField(clusterVersion(sources))),
        field(legacy ? '首次执行时间' : '开始时间', date(start), '北京时间（UTC+8）'),
        field(legacy ? '执行跨度' : incomplete ? '已运行' : '执行耗时',
          incomplete ? elapsedSoFar(start, sources) : elapsedTime(elapsed),
          legacy ? '首次运行开始至最后一次结束，包含期间等待时间。' : ''),
      ),
    );
  }
  function headline(t) {
    const match = t.Status === 'FAIL' && t.matches.find((m) => m.reason);
    if (match) return match.reason;
    return t.Finding || t.Issue?.reason || t.Detail || t.Name || t.ID;
  }
  function indication(t) {
    if (t.Status === 'FAIL' && t.Known.length) return '已知问题复现 · ' + t.Known.join(' / ');
    if (t.Status === 'PASS' && t.Known.length) return '本轮未复现 · ' + t.Known.join(' / ');
    return t.Status === 'FAIL' ? changes.unknown : '';
  }
  function taskLabel(t, href = taskURL(t)) {
    return div('tasklabel', link(href, 'more', t.Name || t.ID), t.Name ? mono(t.ID) : null);
  }
  function comparePanel(row) {
    if (!row?.compared_to || !row.compared_tasks) return null;
    const prior = historyIndex.get(row.compared_to);
    return div(
      'comparison',
      link(
        url('overview', { scope: 'run:' + row.compared_to }),
        'more',
        '对比 ' + short(row.compared_to),
        icon('arrow'),
      ),
      muted(row.compared_tasks + ' / ' + row.tasks + ' 项可比'),
      [
        ['new', row.new_failures],
        ['persistent', row.persistent_failures],
        ['recovered', row.recovered],
      ].map(([key, items]) =>
        link(
          url(key === 'recovered' ? 'cases' : 'failures', { change: key }),
          'comparelink ' + key,
          changes[key] + ' ' + (items || []).length,
        ),
      ),
      prior?.finished_at && prior.started_at && row.started_at && row.finished_at
        ? muted(
            '耗时 ' +
              duration(Date.parse(prior.finished_at) - Date.parse(prior.started_at)) +
              ' → ' +
              duration(Date.parse(row.finished_at) - Date.parse(row.started_at)),
          )
        : null,
      more('trends', '查看版本与基线'),
    );
  }
  function blockedLink(count, change) {
    if (!count) return null;
    const a = link(url('cases', { status: 'BLOCKED', change }), 'blocked-link', '受阻 ' + count);
    a.title = changes[change];
    return a;
  }
  function scenarioExecution(entries) {
    if (!quality) return null;
    const started = entries.filter((t) => t.scene?.executed);
    const observed = started.filter((t) => t.scene.observation).length;
    const blocked = entries.filter(blockedBeforeStart).length;
    return div(
      'scene-execution',
      span('', '已执行场景 ' + quality.executed + ' / ' + quality.total),
      quality.observations && started.length === quality.executed
        ? muted('其中功能验证 ' + (started.length - observed) + ' 个，仅观察 ' + observed + ' 个')
        : null,
      blocked ? span('preflight-blocked', '启动前', blockedLink(blocked, 'blockedScenes')) : null,
    );
  }
  function executionPanel(entries) {
    const counts = quality && !quality.legacy && quality.executions > 0;
    const [start, end] = reportTimes();
    const sources = reportSources();
    const version = clusterVersion(sources);
    const builds = unique(sources.map((r) => r.Runner));
    return el(
      'details',
      'panel execution-info',
      el('summary', '', '执行明细', muted((quality?.planned_items ?? tasks.length) + ' 个计划执行项')),
      scenarioExecution(entries),
      pairs([
        ['任务名称', review ? review.PlanName || review.Name : run.S.run_name || run.S.run_label || run.S.suite_name],
        [review ? '执行 ID' : 'Run ID', review ? review.Name : run.S.run_id],
        ['挂载方式', run ? modeName(run.Mode) : null],
        ['开始时间', start && date(start) + ' 北京时间'],
        ['结束时间', end && date(end) + ' 北京时间'],
        ['集群版本', version.label],
        ...version.parts.map((p) => [
          p.name, p.count
            ? [...p.values].join(' · ') + (sources.length > 1 ? '（' + p.count + ' / ' + sources.length + ' 份报告）' : '')
            : '未采集',
        ]),
        ['Runner 构建', builds.length ? mono(builds.join(' · ')) : null],
      ]),
      review
        ? note(
            sources.length + ' 份来源报告',
            review.Matrix ? ' · 矩阵 ' + review.Matrix : '',
            sources.length !== activeRuns.length ? ' · 最终判定引用 ' + activeRuns.length + ' 份。' : '',
            !review.Native && !review.SourceRuns?.length ? ' · 部分执行记录无法核实，未推算时间跨度。' : '',
          )
        : null,
      quality?.extra_items
        ? note(quality.total + ' 个场景，含 ' + quality.extra_items + ' 个重复覆盖的计划执行项。')
        : null,
      counts
        ? div(
            'execution-counts',
            pairs([
              ['实际执行次数', quality.executions],
              ['首次执行', quality.first_executions],
              ['自动重试', quality.auto_retries],
              ['手动复测', quality.manual_retests],
            ]),
          )
        : null,
      review ? reviewChanges(entries) : comparePanel(historyIndex.get(run.S.run_id)),
    );
  }
  function scenarioPanel(incomplete) {
    const q = quality;
    if (!q) return [note('未提供场景统计，可查看原始执行记录。')];
    const passed = q.assertion_statuses?.PASS || 0;
    const hasRate = !incomplete && q.assertions > 0;
    const blockedCases = byCase(scenarios.filter((t) => t.caseBlocked)).size;
    const caseProgress = [span('', '已执行 ' + q.executed_cases), blockedLink(blockedCases, 'blockedCases')];
    // Classify by the planned purpose. An observation can itself be blocked or fail.
    const types = [
      q.assertions
        ? link(url('cases', { change: 'assertion' }), 'assertion-link', '功能验证 ' + q.assertions)
        : span('', '功能验证 0'),
    ];
    if (q.observations) {
      const diagnostic = link(url('cases', { change: 'diagnostic' }), 'diagnostic-link', '仅观察 ' + q.observations);
      diagnostic.title = '仅观察场景不计入通过率，包括受阻或异常的观察场景。';
      types.push(span('type-separator', '·'), diagnostic);
    }
    const estimate = q.legacy
      ? explanation('legacy-note', '', '历史数据按配置名估算场景。同一用例下，相同环境组合名称只计一次。')
      : null;
    const metrics = cards([
      ['测试用例', q.cases, caseProgress, 'cases', url('coverage')],
      ['测试场景', q.total, types, 'coverage', url('cases'), estimate],
      [
        '场景通过率',
        hasRate ? pct(passed, q.assertions) : '—',
        incomplete
          ? '尚未定稿'
          : q.assertions
            ? [span('', '通过 ' + passed + ' /'), ' ', span('', '验证场景 ' + q.assertions)]
            : '无验证场景',
        'check',
        hasRate ? url('cases', { status: 'PASS', change: 'assertion' }) : null,
      ],
    ]);
    metrics.classList.add('scenario-metrics');
    // The status strip partitions all scenarios. Only assertions enter the pass rate.
    const primary = ['PASS', 'FAIL', 'BLOCKED', 'INCONCLUSIVE'];
    const order = (status) => primary.includes(status) ? primary.indexOf(status) : primary.length + rank(status);
    const statuses = Object.entries(q.statuses || {}).filter(([, n]) => n > 0).sort(([a], [b]) => order(a) - order(b));
    const track = div('track');
    const legend = div('legend', muted('场景结果'));
    for (const [status, n] of statuses) {
      const segment = span('');
      segment.style.flex = String(n);
      segment.style.background = color(status);
      segment.title = statusText(status) + ' ' + n;
      track.append(segment);
      legend.append(link(url('cases', { status }), 'legendrow', dot(status), statusText(status), el('b', '', n)));
    }
    return [metrics, statuses.length ? div('panel distribution', track, legend) : null];
  }
  function reviewChanges(entries) {
    if (!entries.some((t) => t.First && !pending(t.First))) return null;
    const unit = quality ? '场景' : '执行项';
    return div(
      'comparison',
      muted(
        unit +
          '首次通过 ' +
          entries.filter((t) => good(t.First)).length +
          ' → 最终通过 ' +
          entries.filter((t) => good(t.Status)).length,
      ),
      ...[
        ['improved', '转为通过'],
        ['regressed', '通过转失败'],
      ].map(([key, label]) =>
        link(
          url('cases', { change: key }),
          'comparelink ' + (key === 'improved' ? 'recovered' : 'new'),
          label + ' ' + entries.filter((t) => matchFilter(t, key)).length,
        ),
      ),
    );
  }
  function issuePanel(rows, failures) {
    const label = failures ? '失败场景' : '待核查场景';
    const filter = failures ? { status: 'FAIL' } : { change: 'other' };
    return panel(
      label + ' · ' + rows.length,
      div(
        'findings',
        [...rows].sort(byPriority).slice(0, 8).map((t) => {
          const cause = headline(t);
          const name = t.Name || t.ID;
          const context = t.scene?.observation ? '诊断异常' : t.Known.join(' / ') || (failures ? changes.unknown : '');
          return link(
            taskURL(t, 'cases'),
            'finding',
            badge(t.Status),
            div('', el('strong', '', name), cause !== name ? div('clamp', groupName(cause)) : null),
            div('finding-meta', mono(t.Profile || t.Suite), context ? muted(context) : null),
            icon('arrow'),
          );
        }),
      ),
      link(url('failures', filter), 'more', '查看全部' + label, icon('arrow')),
    );
  }
  function overview() {
    const s = run?.S,
      row = historyIndex.get(s?.run_id);
    const total = tasks.length,
      passes = tasks.filter((t) => good(t.Status)).length;
    const entries = quality?.items ? scenarios : tasks;
    const failed = entries.filter((t) => t.Status === 'FAIL'),
      other = entries.filter((t) => problem(t.Status) && t.Status !== 'FAIL');
    const pendingTasks = entries.filter((t) => pending(t.Status));
    const incomplete = review ? isActive(review) : s.verdict === 'UNFINISHED';
    const release = review?.Release;
    const validated =
      review?.Native &&
      !incomplete &&
      !review.MissingExit &&
      review.Code === 0 &&
      !review.Unverified &&
      !review.Problem &&
      !pendingTasks.length &&
      !failed.length &&
      !other.length &&
      (!release || (review.Executed === total && passes === total));
    const verdict = review
      ? incomplete
        ? 'UNFINISHED'
        : review.Native
          ? validated
            ? 'PASS'
            : 'INCOMPLETE'
          : failed.length
            ? 'FAIL'
            : 'REVIEW'
      : s.verdict;
    const result = badge(verdict);
    if (verdict === 'FAIL') result.textContent = '未通过';
    else if (verdict === 'REVIEW') result.textContent = '历史汇总';
    else if (review?.Native && verdict === 'INCOMPLETE') {
      result.textContent = review.MissingExit ? '结论未核实' : '未通过';
      result.style.setProperty('--tone', color(review.MissingExit ? 'BLOCKED' : 'FAIL'));
    }
    const header = overviewHeader(result, incomplete);
    const alerts = review?.Native
      ? [
          review.Problem,
          !incomplete && review.MissingExit ? '控制器退出码缺失，无法确认通过。' : '',
          review.Unverified ? '清理未核实 ' + review.Unverified + ' 次' : '',
          !incomplete && review.Code ? '退出码 ' + review.Code : '',
        ].filter(Boolean)
      : [...(s?.infrastructure_errors || [])];
    if (s?.environment_lock_status === 'quarantined' || run?.Groups?.some((g) => g.State === 'Quarantined'))
      alerts.unshift('环境已隔离，资源清理尚未核实。');
    const items = [header];
    if (incomplete || pendingTasks.length)
      items.push(
        div(
          'info',
          (incomplete ? '尚未定稿　·　' : '存在未完成场景　·　') +
            pendingTasks.length +
            ' 个场景未取得最终结果。缺少实时心跳时，无法判断是否仍在执行。',
          historyData
            ? muted(' 索引时间 ' + date(historyData.generated_at) + ' 北京时间，刷新页面获取新结果。')
            : null,
        ),
      );
    if (release)
      items.push(
        div(
          'info',
          '必测范围外另有 ' +
            release.observations +
            ' 项仅观察、' +
            release.unsupported +
            ' 项能力缺口。此结论限于冻结的必测范围。',
          more('coverage', '查看排除明细'),
        ),
      );
    if (alerts.length)
      items.push(
        callout(
          alerts.map((v) => div('', groupName(v))),
          more('failures', '查看异常'),
        ),
      );
    items.push(...scenarioPanel(incomplete));
    if (s?.verdict === 'UNFINISHED') return items;
    if (s?.selection_scope && !['suite', 'run-file'].includes(s.selection_scope))
      items.push(note('只反映本次选择范围，不作为整套验收结论。'));
    if (row?.regression_child)
      items.push(
        div(
          'info',
          '回归计划的子批次，仅显示当前批次结果。',
          reviews.some((v) => v.Native && v.Name === row.execution_id)
            ? link(url('overview', { scope: 'regression:' + row.execution_id }), 'more', '查看计划结论')
            : null,
        ),
      );
    if (s?.parent_run)
      items.push(
        note(
          '本次为失败复测，原始执行仍保留。',
          historyData ? link(url('overview', { scope: 'run:' + s.parent_run }), 'more', '查看上次执行') : null,
        ),
      );
    if (failed.length) items.push(issuePanel(failed, true));
    else if (other.length) items.push(issuePanel(other, false));
    if (s?.strict_coverage_gaps?.length || s?.required_excluded)
      items.push(
        div(
          'gaps',
          link(
            url('coverage'),
            'more',
            '严格覆盖未满足 ' +
              (s.strict_coverage_gaps || []).length +
              ' 项 · 必测排除 ' +
              s.required_excluded +
              ' 项',
            icon('arrow'),
          ),
          muted('覆盖缺口可能与失败的执行项重叠。'),
        ),
      );
    return items;
  }

  function runWarnings(r) {
    const s = r.S;
    const messages = [...(s.infrastructure_errors || []), ...(s.strict_coverage_gaps || [])];
    if (s.verdict === 'UNFINISHED') messages.unshift('运行尚未定稿，初始选择不能作为验收结果。');
    if (s.selection_scope && !['suite', 'run-file'].includes(s.selection_scope))
      messages.unshift('仅评估本次选择，不能作为整套验收结论。');
    else if (s.suite_complete === false) messages.unshift('整套验收未完成。');
    return messages.length ? callout(messages.map((x) => div('', groupName(x)))) : null;
  }

  function pairs(entries) {
    return div(
      'pairs',
      entries.filter(([, v]) => v !== null && v !== undefined && v !== '').map(([k, v]) => [muted(k), div('', v)]),
    );
  }
  function assertions(results) {
    return table(
      ['检查项', '预期', '实际', '判定'],
      results.map((c) => [
        mono(c.key ?? c.Key),
        c.expected || '—',
        c.actual || '—',
        div(
          '',
          badge((c.passed ?? c.Passed) ? 'PASS' : 'FAIL'),
          c.detail || c.Detail ? note(c.detail || c.Detail) : null,
        ),
      ]),
    );
  }
  function stepRow(step) {
    const d = el(
      'details',
      step.Parent ? 'nested' : '',
      el(
        'summary',
        '',
        badge(step.Status),
        span('', [step.Actor, step.Description || step.Operation || step.ID].filter(Boolean).join(' · ')),
        muted(duration(step.Millis)),
      ),
      div(
        'stepdata',
        pairs([
          ['步骤', step.ID],
          ['角色', step.Actor],
          ['操作', step.Operation],
          ['路径', step.Path],
          ['开始', step.Start ? date(step.Start) : ''],
          ['说明', step.Detail],
        ]),
        step.Results?.length ? assertions(step.Results) : null,
      ),
    );
    d.open = problem(step.Status) && step.Status !== 'NOT_RUN';
    return d;
  }
  function historyFor(t) {
    if (!historyData || !t.r) return null;
    const records = [];
    for (const r of runs) {
      if (r.Environment !== t.r.Environment) continue;
      for (const v of r.Tasks || []) {
        if (v.ID !== t.ID || v.Profile !== t.Profile || v.Suite !== t.Suite) continue;
        records.push(
          link(
            url('cases', { scope: scopeKey(r), task: r.S.run_id + '/' + v.Number }),
            'historyline',
            badge(v.Status),
            date(r.S.started_at),
            mono(short(r.S.run_id)),
          ),
        );
      }
    }
    return records.length
      ? el(
          'details',
          '',
          el('summary', '', '同环境执行记录 · ' + records.length),
          note('同套件、用例与环境组合，可能有版本和参数差异。'),
          records,
        )
      : null;
  }
  function batch(t) {
    return t.r?.Groups?.find((g) => g.ID === t.Group);
  }
  function roleList(g) {
    return unique([...Object.keys(g?.Hosts || {}), ...(g?.Clients || []).map((c) => c.Role)]);
  }
  function policy(c) {
    const p = c?.Policy;
    if (!p) return c?.Profile || '未记录参数';
    const flags = [];
    if (p.CacheStore) flags.push(p.CacheStore);
    if (p.EnableCache != null) flags.push('本地缓存' + (p.EnableCache ? '开' : '关'));
    if (p.EnableStage != null) flags.push('暂存' + (p.EnableStage ? '开' : '关'));
    if (p.Writeback != null) flags.push(p.Writeback ? '写回开' : '写回关');
    if (p.CacheGroup)
      flags.push(
        '缓存组 ' +
          p.CacheGroup +
          (p.FillGroupCache == null ? '' : p.FillGroupCache ? ' · 写时填充' : ' · 未开启写时填充'),
      );
    return flags.join(' · ') || c.Profile || '未记录参数';
  }
  function topology(g, t) {
    const roles = roleList(g);
    if (!roles.length) return null;
    return div(
      'topology',
      roles.map((role) => {
        const c = g.Clients?.find((x) => x.Role === role),
          steps = t?.Steps?.filter((x) => x.Actor === role) || [];
        return div(
          'endpoint',
          el('b', '', role),
          span('', g.Hosts?.[role] || '主机未记录'),
          muted(policy(c)),
          steps.length
            ? span(
                'actor' + (steps.some((s) => problem(s.Status)) ? ' broken' : ''),
                steps.map((x) => x.Operation || x.ID).join(' → '),
              )
            : null,
        );
      }),
    );
  }
  function mountRows(t) {
    const m = t.Mount;
    if (!m) return null;
    return div(
      'mountdata',
      table(
        ['角色', '重挂前', '重挂后'],
        ['Writer', 'Reader'].map((role, j) => {
          const identity = (x) =>
            x && (x.pid || x.mount_id || x.start_token)
              ? div(
                  '',
                  '挂载 ' + (x.mount_id || '—') + ' · PID ' + (x.pid || '—'),
                  note('主机 ' + (x.host_id || '—') + ' · 启动标识 ' + (x.start_token || '—')),
                  mono(x.source),
                )
              : muted('未记录');
          return [j ? '读端' : '写端', identity(m['Before' + role]), identity(m['After' + role])];
        }),
      ),
      note(
        [
          m.Policy,
          m.Directory,
          m.StageBefore != null || m.StageAfter != null
            ? '暂存 ' + (m.StageBefore ?? '—') + ' → ' + (m.StageAfter ?? '—') + ' B'
            : '',
        ]
          .filter(Boolean)
          .join(' · '),
      ),
      note('挂载编号可能复用，请结合主机与进程启动标识、资源事件确认。'),
    );
  }
  function observed(o) {
    const facts = [...(o.Mismatches || [])];
    if (o.Total > facts.length) facts.push('另有 ' + (o.Total - facts.length) + ' 项，详见原始报告');
    if (o.Exists != null) facts.push(o.Exists ? '路径存在' : '路径不存在');
    if (o.OldExists != null) facts.push(o.OldExists ? '旧路径存在' : '旧路径不存在');
    if (o.Errno) facts.push('errno ' + o.Errno);
    return facts.join(' · ') || '无差异字段';
  }
  function observations(t) {
    if (!t.Observations?.length) return null;
    return el(
      'details',
      '',
      el('summary', '', '一致性观测 · ' + t.Observations.length),
      note('用时相对各自阶段起点。最终边界样本无法证明首次可见的精确时刻。'),
      table(
        ['阶段', '轮次', '观测用时', '关键观测'],
        t.Observations.map((o) => [mono(o.Phase), o.Attempt || '—', duration(o.Millis), observed(o)]),
      ),
    );
  }
  function primary(t) {
    const i = t.Issue || {},
      obs = t.Observations || [];
    const rule = t.matches[0];
    const key = rule?.observation_phase;
    const boundary = key
      ? obs.findLast((o) => o.Phase === key)
      : obs.findLast((o) => o.Total && o.Phase.startsWith(i.step || 'verify'));
    const where = [i.actor, i.step, i.check].filter(Boolean).join(' / ');
    const reason = t.Finding || t.Detail || i.reason || '缺少失败详情，请核对来源运行';
    const step = t.Steps?.find((s) => s.ID === i.step);
    return {
      where,
      reason,
      boundary,
      expect: i.expected || step?.Description,
      actual: boundary ? observed(boundary) : i.actual || reason,
    };
  }
  function problemCard(t) {
    if (!problem(t.Status)) return null;
    const p = primary(t);
    const goodChecks = t.Checks?.length && t.Checks.every((c) => c.Passed ?? c.passed);
    return callout(
      el('strong', '', headline(t)),
      p.where ? div('where', p.where) : null,
      p.boundary
        ? div('boundary', p.boundary.Phase + ' · ' + duration(p.boundary.Millis) + ' · ' + p.actual)
        : null,
      p.reason !== headline(t) ? div('where', p.reason) : null,
      pairs([
        ['预期', p.expect],
        ['实际', t.Issue?.actual],
      ]),
      goodChecks
        ? div(
            'explain',
            '已记录的 ' +
              t.Checks.length +
              ' 项检查均通过。最终判定还包含' +
              (p.boundary ? '边界观测。' : '执行步骤或运行异常。'),
          )
        : null,
    );
  }
  function summaryText(t) {
    const p = primary(t),
      r = t.r,
      g = batch(t),
      s = r?.S;
    const fault = isFault(t);
    const steps = (t.Steps || [])
      .filter((x) => x.Status !== 'NOT_RUN')
      .map((x) => [x.Actor, x.Operation || x.ID, statusText(x.Status)].filter(Boolean).join(' · '))
      .join(' → ');
    const text = [
      '【' + (fault ? '异常测试' : '功能测试') + '】【待定位】' + (t.Name || t.ID) + ' · ' + headline(t),
      '【版本环境】' +
        [
          r?.Environment,
          versions(r) || '版本待确认',
          modeName(t.Mode),
          t.Profile,
          t.Contract,
          roleList(g).join(' / '),
        ]
          .filter(Boolean)
          .join(' · '),
      '【影响范围】' + t.ID + ' · ' + statusText(t.Status) + ' · ' + (indication(t) || '影响范围待确认'),
      '【复现过程】' + (steps || '未记录操作，需核对预检或调度结果'),
      '【预期结果】' + (p.expect || '待确认'),
      '【实际结果】' + [p.where, p.actual, p.reason === p.actual ? '' : p.reason].filter(Boolean).join(' · '),
      '【现场证据】' +
        [s?.started_at ? date(s.started_at) + ' 北京时间' : '', s?.run_id, t.Instance, t.Issue?.step]
          .filter(Boolean)
          .join(' · '),
    ].join('\n');
    return text
      .replace(/\/view\/[^\s/?#]+/gi, '/view/[隐藏]')
      .replace(/(password|passwd|secret|token|access_key|authorization)\s*[:=]\s*\S+/gi, '$1=[隐藏]');
  }
  function planCommand(t) {
    const args = t.r?.Replay;
    if (!args?.length || !problem(t.Status)) return '';
    return './bin/dingofs-test-runner ' + args.map((v, i) => (i < 2 || i % 2 === 0 ? v : "'" + v + "'")).join(' ');
  }
  function replay(t) {
    const cmd = planCommand(t);
    if (!cmd) return null;
    return el(
      'details',
      '',
      el('summary', '', '复测计划 · 只读预览'),
      note(
        '计划范围为该来源执行的失败选择。需要原始配置和报告路径，执行前核对版本与环境。故障及特权操作仍需单独授权。',
      ),
      el('pre', 'command', cmd),
      copyButton('复制复测计划', () => cmd),
    );
  }
  function cacheTable(t) {
    if (!t.Paths?.length && !t.Cache?.length) return null;
    return div(
      'cache-data',
      t.Paths?.length
        ? table(
            ['路径', '判定', '观测增量', '说明'],
            t.Paths.map((p) => [p.Layer, badge(p.Status), p.Measurement, p.Reason]),
          )
        : null,
      (t.Cache || []).map((v) => div('fact', v)),
    );
  }
  // A reference alone cannot prove a start. Legacy CSV summaries never
  // counted starts, so only independently verified records can supply them.
  function repeatedStarts(item, sources) {
    const legacyReview = review && !review.Native;
    if ((!legacyReview && !(item.executions > 1)) || sources.length !== item.indices?.length) return null;
    if (review && sources.some((t) => !Array.isArray(t.Starts))) return null;
    const rows = review
      ? sources.flatMap((t) => t.Starts.map((a) => ({ ...a, task: t }))).sort((a, b) => a.Order - b.Order)
      : sources.filter((t) => t.Started).map((t) => ({
          Kind: run.S.attempt_kind || (run.S.parent_run ? 'resume' : 'initial'),
          Status: t.Status,
          task: t,
        }));
    if (rows.length < 2 || (!legacyReview && rows.length !== item.executions)) return null;
    if (rows.some((a) => !a.Status || pending(a.Status))) return null;
    return {
      rows,
      label: '执行 ' + rows.length + ' 次 · 失败 ' + rows.filter((a) => a.Status === 'FAIL').length + ' 次',
    };
  }
  function attemptDetails(attempts, urlFor, entryLabel) {
    if (!attempts) return null;
    const kinds = { initial: '首次执行', retry: '自动重试', resume: '手动复测' };
    return el(
      'details',
      'attempts',
      el('summary', '', attempts.label, muted('执行记录')),
      table(
        ['执行', '结果', '来源', '证据'],
        attempts.rows.map((a, i) => {
          const target = review
            ? a.Run && a.Number && runMap.has(a.Run) && url('cases', { scope: 'run:' + a.Run, task: a.Run + '/' + a.Number })
            : urlFor(a.task);
          return [
            Object.hasOwn(kinds, a.Kind) ? kinds[a.Kind] : '第 ' + (i + 1) + ' 次',
            badge(a.Status),
            entryLabel(a.task),
            target ? link(target, 'more', '查看详情', icon('arrow')) : muted('未关联'),
          ];
        }),
      ),
    );
  }
  function scenarioDetail(t, urlFor, sourceKey) {
    if (!t?.scene) return detail(t);
    const source = t.entries.find((x) => x.key === sourceKey) || t.entries.find((x) => x.key === t.key);
    if (
      source &&
      t.entries.length === 1 &&
      source.Status === t.Status &&
      t.First === t.Status &&
      t.Last === t.Status &&
      !t.attempts &&
      !t.scene.observation
    )
      return detail(source);
    const entryLabel = (x) =>
      x.origins?.map((o) => o.name + ' / ' + o.suite).join(' · ') || unique([x.Source, ...x.suites]).join(' · ');
    const fold = el(
      'details',
      'scene-sources',
      el('summary', '', '计划执行项 · ' + t.entries.length, muted('查看来源')),
      table(
        ['执行来源', '首次', '最新', '判定'],
        t.entries.map((x) => [
          link(urlFor(x), 'more', entryLabel(x), icon('arrow')),
          badge(x.First || x.Status),
          badge(x.Last || x.Status),
          badge(x.Status),
        ]),
      ),
    );
    return div(
      'scenario-detail',
      div(
        'scene-summary',
        div(
          'line',
          el('strong', '', '场景结论'),
          badge(t.Status),
          t.scene.observation ? muted('诊断场景') : null,
          !t.scene.observation && t.Status === 'FAIL'
            ? muted(t.Known.length ? '已知问题' : changes.unknown)
            : null,
        ),
        t.First !== t.Status || t.Last !== t.Status
          ? div('scene-meta', span('', '首次 ', badge(t.First)), span('', '最新 ', badge(t.Last)))
          : null,
        attemptDetails(t.attempts, urlFor, entryLabel),
        t.entries.length > 1 ? fold : null,
        source && t.entries.length > 1 ? div('source-note', muted('当前证据来源　'), entryLabel(source)) : null,
      ),
      source ? detail(source, t.attempts) : empty('该场景没有可关联的执行记录。'),
    );
  }
  function detail(t, attempts) {
    if (!t) return empty('没有匹配的记录');
    const g = batch(t),
      matched = indication(t);
    const notRun = t.Steps?.filter((s) => s.Status === 'NOT_RUN').length || 0;
    const useCache = t.Cache?.length || t.Paths?.length;
    const compare = tasks.filter((x) => x.ID === t.ID && x !== t);
    const content = div(
      'detail',
      div(
        'line task-actions',
        badge(t.Status, true),
        problem(t.Status) ? copyButton('复制问题摘要', () => summaryText(t)) : null,
        t.r?.Replay?.length && problem(t.Status) ? copyButton('复制复测计划', () => planCommand(t)) : null,
        evidence(t),
      ),
      el('h2', '', t.Name || t.ID),
      t.Name ? mono(t.ID) : null,
      problemCard(t),
      matched ? div('tagline', matched) : null,
      t.Description ? div('purpose', t.Description) : null,
      div(
        'contextrow',
        state.page === 'cases' && t.origins?.length
          ? t.origins.map((o) =>
              link(
                url('suites', { suite: o.suite, origin: o.origin, task: t.key }),
                'more',
                o.name + ' / ' + o.suite,
                icon('arrow'),
              ),
            )
          : null,
        state.page === 'suites' ? link(taskURL(t, 'cases'), 'more', '按功能查看', icon('arrow')) : null,
        [
          state.page === 'cases' && t.origins?.length ? '' : t.suites.join(' / '),
          modeName(t.Mode),
          t.Profile,
          t.Contract,
          g?.Window > 0 ? '观测窗口 ' + duration(g.Window) : '',
          t.r ? duration(t.Millis) : '未执行',
        ]
          .filter(Boolean)
          .map((v) => span('', v)),
      ),
      !attempts && t.Attempts && t.Attempts !== t.Status ? note('复核轨迹　' + t.Attempts) : null,
      t.rawStatus && t.rawStatus !== t.Status ? note('原始结果　' + statusText(t.rawStatus)) : null,
      t.Previous?.status ? note('上次结果　' + statusText(t.Previous.status)) : null,
      t.r
        ? el(
            'details',
            '',
            el(
              'summary',
              '',
              '场景与客户端拓扑 · ' + (roleList(g).length || '未记录') + (roleList(g).length ? ' 个角色' : ''),
            ),
            topology(g, t),
            pairs([
              ['环境组合', t.profiles.join(' / ')],
              ['执行来源', t.Source],
              ['组件版本', versions(t.r)],
              ['一致性契约', t.Contract],
              ['场景说明', t.Description],
            ]),
          )
        : null,
      t.Mount ? el('details', '', el('summary', '', '重挂前后对照'), mountRows(t)) : null,
      useCache ? el('details', '', el('summary', '', '缓存与对象路径证据'), cacheTable(t)) : null,
      observations(t),
      replay(t),
      t.Steps?.length
        ? div(
            'steps',
            heading('执行步骤 · ' + t.Steps.length + (notRun ? '　其中 ' + notRun + ' 步未执行' : '')),
            t.Steps.map(stepRow),
          )
        : note(
            pending(t.Status)
              ? '尚未取得步骤结果。'
              : t.r
                ? '未记录步骤，请核对原始报告。'
                : t.Status === 'BLOCKED'
                  ? '预检或调度受阻。'
                  : '无可关联的子报告，未推断执行步骤。',
          ),
      t.Checks?.length
        ? el('details', '', el('summary', '', '检查项 · ' + t.Checks.length), assertions(t.Checks))
        : null,
      t.r
        ? el(
            'details',
            '',
            el('summary', '', '会话、配置与原始日志'),
            pairs([
              ['运行', mono(t.r.S.run_id)],
              ['批次', t.Group],
              ['会话', t.Session],
              ['实例', t.Instance],
              ...Object.entries(g?.Hosts || {}),
              ...(t.Sources || []).map((x) => [x.suite || '来源', x.source?.path]),
            ]),
            (t.Files || []).map((f) =>
              link((t.r.URL ? t.r.URL.slice(0, t.r.URL.lastIndexOf('/') + 1) : './') + f, 'file', f),
            ),
          )
        : null,
      compare.length
        ? el(
            'details',
            '',
            el('summary', '', '同一用例的其他组合或批次 · ' + compare.length),
            compare.map((v) =>
              link(taskURL(v, 'cases'), 'historyline', badge(v.Status), v.Profile, muted(v.Suite)),
            ),
          )
        : null,
      historyFor(t),
    );
    return content;
  }

  // A merged task may have two different suite/profile pairs. Never cross them.
  function profilesFor(t, suite) {
    if (!suite) return t.profiles;
    return unique([
      t.Suite === suite ? t.Profile : '',
      ...(t.Sources || []).filter((v) => v.suite === suite).map((v) => v.environment_profile),
    ]);
  }
  // Keep the suite and profile from each selection together. The same task
  // can occur in several branches, but is counted only once in each branch.
  function suiteFiles() {
    const files = new Map();
    for (const t of tasks) {
      t.origins = [];
      const selections = [...(t.Sources || [])];
      if (!selections.some((x) => (x.suite || '未分组') === t.Suite && (x.environment_profile || '') === t.Profile)) {
        // Native batches record "filename/suite" even before a child starts.
        // Legacy review labels are opaque and cannot identify a config file.
        const batchFile =
          review?.Native && t.Source?.endsWith('/' + t.Suite) ? t.Source.slice(0, -t.Suite.length - 1) : '';
        selections.push({ suite: t.Suite, environment_profile: t.Profile, source: { path: t.r?.File || batchFile } });
      }
      for (const x of selections) {
        const path = (x.source?.path || '').replaceAll('\\', '/');
        const hash = x.source?.sha256 || '';
        const relative = path.replace(/^(?:.*\/)?suites\//, '');
        const key = JSON.stringify([hash ? relative : path, hash]);
        if (!files.has(key)) {
          const name = relative.split('/').pop() || '未记录配置';
          files.set(key, { name, relative, hash, suites: new Map() });
        }
        const file = files.get(key);
        const suite = x.suite || '未分组';
        if (!file.suites.has(suite)) file.suites.set(suite, new Map());
        const items = file.suites.get(suite);
        if (!items.has(t)) items.set(t, []);
        if (x.environment_profile) items.get(t).push(x.environment_profile);
      }
    }
    const result = [...files.values()];
    for (const matches of group(result, (f) => f.name).values()) {
      for (const [i, file] of matches.entries()) {
        // Keep machine paths out of links. Frozen plan order breaks ties
        // when two older records have the same basename without a digest.
        file.origin = matches.length === 1 ? file.name : file.name + '~' + (i + 1);
        if (matches.length > 1)
          file.name = file.relative.split('/').slice(-2).join('/') + ' · ' + (file.hash.slice(0, 8) || i + 1);
        for (const [suite, items] of file.suites)
          for (const [t, profiles] of items)
            t.origins.push({ name: file.name, origin: file.origin, suite, profiles: unique(profiles) });
      }
    }
    return result.sort((a, b) => a.name.localeCompare(b.name));
  }
  // Rows already carry the runner's verdict and evidence. Group only for navigation.
  function domainList(list, rows, current, urlFor) {
    function entry(t, single) {
      const notes = [
        moduleOf(t),
        t.scene?.observation && '诊断',
        t.change && changes[t.change],
        !review && t.Number && '#' + t.Number,
      ];
      const a = link(
        urlFor(t),
        'task' + (single ? ' case-row' : ' combination') + (t === current ? ' chosen' : ''),
        single ? span('case-name', t.Name || t.ID) : null,
        span('case-meta', badge(t.Status), mono(t.Profile || t.Suite), muted(notes.filter(Boolean).join(' · '))),
        t.attempts ? span('attempt-count', t.attempts.label) : null,
      );
      a.title = [t.ID, t.Profile].filter(Boolean).join(' · ');
      return a;
    }
    for (const [name, items] of group(rows, domainOf)) {
      const cases = byCase(items);
      const problems = items.filter((t) => problem(t.Status)).length;
      const section = el(
        'details',
        'domain-group',
        el(
          'summary',
          '',
          span('domain-name', name),
          muted(cases.size + ' 个用例'),
          problems ? span('issue-count', problems + (items[0].scene ? ' 个异常场景' : ' 个异常项')) : null,
        ),
      );
      section.open = items.includes(current) || !current;
      for (const variants of cases.values()) {
        const first = variants[0];
        if (variants.length === 1) {
          section.append(entry(first, true));
          continue;
        }
        const results = counts(variants).sort(([a], [b]) => rank(a) - rank(b));
        const block = el(
          'details',
          'case-group',
          el(
            'summary',
            'case-row',
            span(
              '',
              span('case-name', first.Name || first.ID),
              span('case-meta', results.map(([s, n]) => span('result-count', dot(s), n + ' ' + statusText(s)))),
            ),
          ),
          variants.map((t) => entry(t, false)),
        );
        block.open = variants.includes(current);
        section.append(block);
      }
      list.append(section);
    }
  }
  function explorer(failures = false) {
    const functional = state.page === 'cases';
    const tree = state.page === 'suites',
      suite = tree ? state.suite : '';
    const origin = tree ? state.origin || '' : '';
    const files = failures ? [] : suiteFiles();
    const branch = files.find((f) => f.origin === origin)?.suites.get(suite);
    const rowProfiles = (t) => (branch ? unique(branch.get(t)) : profilesFor(t, suite));
    const byScene = !tree && !!quality?.items;
    const dataRows = byScene ? scenarios : tasks;
    const source = failures
      ? dataRows.filter((t) => problem(t.Status))
      : suite
        ? suites.get(suite) || []
        : dataRows;
    const rows = (origin ? [...(branch?.keys() || [])] : [...source]).sort(byPriority);
    const moduleNames = functional ? unique(rows.map(moduleOf).filter(Boolean)) : [];
    const domainNames = functional ? unique(rows.map(domainOf)) : [];
    const totalCases = functional ? byCase(rows).size : 0;
    const profiles = unique(rows.flatMap(rowProfiles)).sort();
    let module = functional ? state.module || '' : '',
      domain = functional ? state.domain || '' : '',
      filter = state.q || '',
      profile = state.profile || '',
      status = state.status || '',
      change = state.change || '',
      cluster = state.family || '';
    const list = div('list'),
      detailPane = div('detailpane'),
      amount = muted();
    const layout = div('explorer' + (tree ? ' tree' : functional ? ' functional' : ''), list, detailPane);
    if (tree) {
      const item = (s, count, file) =>
        link(
          url('suites', { suite: s, origin: file?.origin }),
          'branch' + (s === suite && (!origin || file?.origin === origin) ? ' chosen' : ''),
          span('', s || '全部执行项'),
          span('num', count),
        );
      const branches = files.map((file) =>
        div(
          'suite-file',
          div('source-name', icon('suites'), file.name),
          [...file.suites].map(([s, items]) => item(s, items.size, file)),
        ),
      );
      layout.prepend(div('treepane', div('minihead', '配置文件 / 套件'), item('', tasks.length), branches));
    }
    const options = () => ({ suite, origin, domain, module, profile, status, q: filter, change, family: cluster });
    const urlFor = (t) => url(state.page, { ...options(), task: t?.key });
    function paint(initial = false) {
      const filtered = rows.filter(
        (t) =>
          (!domain || domainOf(t) === domain) &&
          (!module || moduleOf(t) === module) &&
          (!profile || rowProfiles(t).includes(profile)) &&
          (!status || t.Status === status) &&
          (!cluster || family(t) === cluster) &&
          matchFilter(t, change) &&
          t.search.includes(filter.toLowerCase()),
      );
      const current =
        initial && (state.task || state.focus)
          ? filtered.find(
              (t) =>
                t.key === (state.task || state.focus) ||
                t.entries?.some((x) => x.key === (state.task || state.focus)),
            )
          : filtered[0];
      if (functional) {
        const count = (n, total) => (n === total ? n : n + ' / ' + total);
        const unit = byScene ? ' 个场景' : ' 个执行项';
        list.replaceChildren(
          div(
            'minihead',
            count(byCase(filtered).size, totalCases) + ' 个用例',
            muted(count(filtered.length, rows.length) + unit),
          ),
        );
        domainList(list, filtered, current, urlFor);
      } else {
        amount.textContent = filtered.length + ' / ' + rows.length + ' 项';
        list.replaceChildren(div('minihead', byScene ? '测试场景' : '计划执行项', amount));
        taskList(filtered, current);
      }
      const active = list.querySelector('.task.chosen');
      if (!filtered.length) list.append(empty('无匹配记录'));
      detailPane.replaceChildren(
        !current && initial && state.task
          ? empty('未找到链接中的记录，请清除筛选或检查运行记录。')
          : scenarioDetail(current, urlFor, initial ? state.task : ''),
      );
      detailPane.scrollTop = 0;
      if (active) {
        list.scrollTop = active.offsetTop + active.offsetHeight <= list.clientHeight
          ? 0
          : active.offsetTop - list.clientHeight / 3;
      }
      // On mobile the next tap, even on the first match, must enter the detail view.
      if (!initial) window.history.replaceState(null, '', window.innerWidth <= 850 ? urlFor() : urlFor(current));
      if (initial && state.task && current && window.innerWidth <= 850) {
        const back = link(url(state.page, { ...options(), focus: current.key }), 'btn listback', '返回筛选列表');
        detailPane.prepend(back);
        layout.classList.add('focus-detail');
        requestAnimationFrame(() => detailPane.scrollIntoView({ block: 'start' }));
      } else {
        layout.classList.remove('focus-detail');
        if (initial && state.focus && active && window.innerWidth <= 850)
          requestAnimationFrame(() => active.scrollIntoView({ block: 'center' }));
      }
    }
    function taskList(filtered, current) {
      const collections = failures ? [...group(filtered, family).values()] : [filtered];
      for (const items of collections) {
        const first = items[0];
        if (failures)
          list.append(
            div(
              'family',
              first.Known?.length
                ? first.Known.join(' / ')
                : first.scene?.observation
                  ? '诊断异常'
                  : first.Status === 'FAIL'
                    ? changes.unknown
                    : statusText(first.Status),
              muted(items.length + (quality ? ' 个场景' : ' 项')),
            ),
          );
        for (const t of items) {
          const a = link(
            urlFor(t),
            'task' + (current === t ? ' chosen' : ''),
            div(
              'line',
              badge(t.Status),
              t.change ? span('delta ' + t.change, changes[t.change]) : null,
              t.scene
                ? muted(
                    t.scene.observation
                      ? '诊断'
                      : t.Status === 'FAIL'
                        ? t.Known.length
                          ? '已知问题'
                          : changes.unknown
                        : '',
                  )
                : muted(duration(t.Millis)),
            ),
            div('caseid', t.Name || t.ID),
            t.Name ? div('sub', t.ID) : null,
            t.attempts ? span('attempt-count', t.attempts.label) : null,
            tree && !origin
              ? t.origins
                  .filter((o) => (!suite || suite === o.suite) && (!profile || o.profiles.includes(profile)))
                  .map((o) => [div('muted', o.name, ' / ', o.suite), mono(o.profiles.join(' / '))])
              : mono(tree ? rowProfiles(t).join(' / ') : t.Profile),
          );
          list.append(a);
        }
      }
    }
    const q = search('场景、步骤、已知问题或检查项', (v) => {
      filter = v;
      paint();
    });
    q.querySelector('input').value = filter;
    const modes = Object.keys(changes).filter((k) => k === change || rows.some((t) => matchFilter(t, k)));
    const filters = div(
      'filters',
      q,
      domainNames.length > 1 || domain
        ? select('功能域', [['', '全部功能'], ...domainNames.map((d) => [d, d])], domain, (v) => {
            domain = v;
            module = '';
            navigate(state.page, options());
          })
        : null,
      moduleNames.length > 1 || module
        ? select('业务模块', [['', '全部模块'], ...moduleNames.filter((m) => !domain || rows.some((t) => domainOf(t) === domain && moduleOf(t) === m)).map((m) => [m, m])], module, (v) => {
            module = v;
            paint();
          })
        : null,
      select(
        byScene ? '场景状态' : '计划执行项状态',
        [['', '全部状态'], ...counts(rows).map(([s, n]) => [s, statusText(s) + ' · ' + n])],
        status,
        (v) => {
          status = v;
          paint();
        },
      ),
      select('环境组合', [['', '全部环境组合'], ...profiles.map((p) => [p, p])], profile, (v) => {
        profile = v;
        navigate(state.page, options());
      }),
      modes.length
        ? select(
            '对比与归类',
            [
              ['', '全部归类'],
              ...modes.map((k) => {
                const matches = rows.filter((t) => matchFilter(t, k));
                return [k, changes[k] + ' · ' + (k === 'blockedCases' ? byCase(matches).size : matches.length)];
              }),
            ],
            change,
            (v) => {
              change = v;
              paint();
            },
          )
        : null,
      link(url(state.page, { suite, origin }), 'btn', '清除筛选'),
    );
    requestAnimationFrame(() => {
      if (!layout.isConnected) return;
      paint(true);
      const pane = layout.querySelector('.treepane');
      const current = pane?.querySelector('.branch.chosen');
      if (current) pane.scrollTop = Math.max(0, current.offsetTop - 75);
    });
    const issues = failures
      ? activeRuns.filter((r) => r.S.infrastructure_errors?.length || r.S.strict_coverage_gaps?.length)
      : [];
    return [
      title(
        pages[state.page],
        failures
          ? '按观测现象分组。未匹配规则与新增失败分别统计，归类不代表已确认根因。'
          : tree
            ? '按配置文件和套件查看计划执行项。同一执行项有多个来源时，全部执行项只计一次。'
            : byScene
              ? '展开用例对比环境组合，选择场景查看执行证据。' + (quality.legacy ? ' 历史数据按配置名估算场景。' : '')
              : '当前报告缺少场景汇总，按原始执行项展示。',
      ),
      tree ? executionPanel(quality?.items ? scenarios : tasks) : null,
      issues.length
        ? el(
            'details',
            'panel',
            el('summary', '', '运行异常或覆盖缺口 · ' + issues.length + ' 份报告'),
            issues.map((r) => [heading(label(r)), runWarnings(r)]),
          )
        : null,
      failures
        ? div(
            'chips',
            counts(rows).map(([s, n]) =>
              link(url('failures', { status: s }), 'btn', dot(s), statusText(s) + ' ' + n),
            ),
            ['new', 'persistent', 'unknown']
              .filter((k) => rows.some((t) => matchFilter(t, k)))
              .map((k) =>
                link(
                  url('failures', { change: k }),
                  'btn',
                  changes[k] + ' ' + rows.filter((t) => matchFilter(t, k)).length,
                ),
              ),
            dataRows.some((t) => t.change === 'recovered')
              ? link(
                  url('cases', { change: 'recovered' }),
                  'btn',
                  '本轮恢复 ' + dataRows.filter((t) => t.change === 'recovered').length,
                )
              : null,
          )
        : null,
      cluster ? div('info', '正在查看一种异常现象　', link(url('failures'), 'more', '返回全部异常')) : null,
      filters,
      layout,
    ];
  }
  function scenarioCoverage() {
    const cases = byCase(quality?.items ? scenarios : tasks);
    const list = div(''),
      q = search('搜索场景或环境组合', (v) => draw(v, mode.value));
    const mode = select(
      '覆盖筛选',
      [
        ['', '全部用例'],
        ['diff', '同用例不同结果'],
        ['issue', '包含异常'],
        ['multi', '多个环境组合'],
      ],
      '',
      (v) => draw(q.querySelector('input').value, v),
    );
    function draw(text = '', kind = '') {
      const rows = [];
      for (const ts of cases.values()) {
        const statuses = counts(ts);
        if (
          (kind === 'diff' && statuses.length < 2) ||
          (kind === 'issue' && !ts.some((t) => problem(t.Status))) ||
          (kind === 'multi' && unique(ts.flatMap((t) => t.profiles)).length < 2)
        )
          continue;
        if (text && !ts.some((t) => t.search.includes(text.toLowerCase()))) continue;
        const assertions = ts.filter((t) => !t.scene?.observation);
        const preferred = [...ts].sort(byPriority)[0];
        rows.push([
          taskLabel(preferred, taskURL(preferred, 'cases')),
          assertions.length ? assertions.filter((t) => good(t.Status)).length + ' / ' + assertions.length : '—',
          div(
            'wraptags',
            ts.map((t) =>
              link(
                taskURL(t, 'cases'),
                'combo',
                dot(t.Status),
                t.Profile || t.Suite,
                ' · ' + statusText(t.Status),
              ),
            ),
          ),
        ]);
      }
      list.replaceChildren(
        table(['用例', quality ? '通过 / 断言场景' : '通过 / 计划执行项', '环境组合与判定'], rows),
      );
    }
    draw();
    return panel('按用例对照 · ' + cases.size + ' 个用例', div('', div('filters inset', q, mode), list));
  }

  function coverage() {
    const byProfile = new Map();
    for (const t of tasks)
      for (const p of t.profiles.length ? t.profiles : ['未标记']) {
        if (!byProfile.has(p)) byProfile.set(p, []);
        byProfile.get(p).push(t);
      }
    const columns = [...suites.keys()];
    const header = columns.map((s) => link(url('suites', { suite: s }), 'caseid', s));
    const rows = [...byProfile]
      .sort(([a], [b]) => a.localeCompare(b))
      .map(([p, ts]) => [
        mono(p),
        ...columns.map((s) => {
          const cell = ts.filter((t) => t.suites.includes(s) && (p === '未标记' || profilesFor(t, s).includes(p)));
          if (!cell.length) return muted('—');
          const n = cell.filter((t) => good(t.Status)).length;
          const a = link(
            url('suites', { suite: s, profile: p === '未标记' ? '' : p }),
            'cell ' + (n === cell.length ? 'pass' : cell.some((t) => t.Status === 'FAIL') ? 'fail' : 'other'),
            n + ' / ' + cell.length,
          );
          a.title = counts(cell)
            .map(([k, v]) => statusText(k) + ' ' + v)
            .join(' · ');
          return a;
        }),
      ]);
    const exclusions = activeRuns.flatMap((r) =>
      Object.entries(r.Excluded || {}).flatMap(([k, items]) =>
        items.map((x) => [
          mono(short(r.S.run_id)),
          mono(groupName(k)),
          mono(x.case_id),
          x.required ? '必测排除' : '静态排除',
          x.reason,
        ]),
      ),
    );
    const gaps = activeRuns.flatMap((r) =>
      (r.S.strict_coverage_gaps || []).map((g) => [mono(short(r.S.run_id)), groupName(g)]),
    );
    return [
      title('覆盖矩阵', '按用例对照场景判定。展开套件矩阵后，单元格显示通过的执行项数与计划执行项数。'),
      review?.Release
        ? panel(
            '冻结计划 · 必测范围外',
            table(
              ['用例', '环境组合', '分类', '依据'],
              (review.Release.excluded || []).map((x) => [
                mono(x.Case),
                mono(x.Profile),
                x.Disposition === 'observation'
                  ? '诊断观察'
                  : x.Disposition === 'unsupported'
                    ? '能力缺口'
                    : x.Disposition || '未记录',
                x.Unsupported || '—',
              ]),
              '未记录逐项排除明细',
            ),
          )
        : null,
      scenarioCoverage(),
      el(
        'details',
        'panel matrix',
        el('summary', '', '展开完整矩阵 · ' + byProfile.size + ' 种组合 × ' + columns.length + ' 个套件'),
        table(['环境组合', ...header], rows),
      ),
      note('多来源执行项可能出现在多列。静态排除与覆盖缺口按来源运行统计。'),
      panel('必测缺口 · ' + gaps.length, table(['运行', '缺口'], gaps, '未记录严格覆盖缺口')),
      panel('静态排除 · ' + exclusions.length, table(['运行', '批次', '用例', '类型', '原因'], exclusions)),
    ];
  }
  function environment() {
    const sources = reportSources();
    return [
      title('运行环境', '展开查看版本、实际角色绑定和来源。'),
      sources.map((r) => {
        const s = r.S;
        const item = el(
          'details',
          'panel',
          el('summary', '', badge(s.verdict, true), span('', label(r)), muted(r.Environment)),
          pairs([
            ['运行', mono(s.run_id)],
            ['选择文件', r.File],
            ['执行范围', s.selection_scope],
            ['环境锁', s.environment_lock_status],
            ['CI 修订号', s.revision],
            ['Runner SHA-256', r.Runner ? mono(r.Runner) : null],
            ['分支', s.branch],
            ['种子', r.Seed],
            ['严格覆盖', s.strict_coverage ? '已开启' : '未开启'],
          ]),
          table(
            ['组件', '目标', '版本', '来源'],
            (s.versions || []).map((v) => [v.component, groupName(v.target), v.version || '未采集', v.source]),
            '未采集版本',
          ),
          table(
            ['批次', '角色绑定'],
            (r.Groups || []).map((g) => [mono(groupName(g.ID)), topology(g) || muted('未记录角色绑定')]),
          ),
          link(
            historyData ? url('overview', { scope: scopeKey(r) }) : url('raw'),
            'more',
            '运行详情',
            icon('arrow'),
          ),
        );
        item.open = sources.length === 1;
        return item;
      }),
    ];
  }
  function cache() {
    const cached = tasks.filter((t) => t.Paths?.length || t.Cache?.length);
    const rows = div('');
    const kind = select(
      '缓存证据类型',
      [['', '全部路径'], ...unique(cached.flatMap((t) => (t.Paths || []).map((p) => p.Layer))).map((s) => [s, s])],
      '',
      paint,
    );
    function paint() {
      const visible = cached.filter((t) => !kind.value || t.Paths?.some((p) => p.Layer === kind.value));
      rows.replaceChildren(
        table(
          ['计划执行项', '场景与组合', '客户端配置', '实际观测'],
          visible.map((t) => {
            const g = batch(t);
            return [
              badge(t.Status),
              div('', taskLabel(t), mono(t.Profile)),
              (g?.Clients || []).length
                ? g.Clients.map((c) => div('fact', c.Role + ' · ' + policy(c)))
                : muted('未记录配置'),
              div(
                'measures',
                (t.Paths || []).map((v) =>
                  div(
                    'measurement',
                    div('line', el('b', '', v.Layer), badge(v.Status)),
                    div('', v.Measurement),
                    note(v.Reason),
                  ),
                ),
                (t.Cache || []).map((v) => div('fact', v)),
              ),
            ];
          }),
          '当前范围没有匹配的实测记录',
        ),
      );
    }
    paint();
    return [
      title('缓存路径', '配置来自生效参数，判定来自实测计数与记录。没有样本时不能推断命中、回源或旁路。'),
      panel('已采集证据 · ' + cached.length + ' / ' + tasks.length + ' 项', rows, kind, 'cachegrid'),
    ];
  }
  const isFault = (t) =>
    t.suites.includes('fault') ||
    /crash|outage|restart_recovery|sigterm_restart|sigkill_restart/.test(t.ID) ||
    t.Steps?.some((s) => s.ID === 'fault');
  function faults() {
    const rows = tasks.filter(isFault);
    const stepType = (s) => {
      if (/cleanup|clean-|remove|teardown/.test(s.ID)) return '清理';
      if (/^(after-signal|offline|restarted-online)$/.test(s.ID)) return '成员状态';
      if (/read|verify|validate|check|observe/.test(s.ID)) return '业务验证';
      if (/write|publish|sync/.test(s.ID)) return '业务写入';
      if (/crash-restart/.test(s.ID)) return '故障与重启';
      if (/recover|restart|restore|remount/.test(s.ID)) return '恢复操作';
      if (/fault|crash|kill|offline/.test(s.ID)) return '故障操作';
      return '准备与执行';
    };
    return [
      title(
        '故障与恢复',
        '按角色核对故障、读写、恢复和清理。步骤计时包含等待，不代表业务不可用时长；没有连续探测时中断时长未知。',
      ),
      rows.length
        ? rows.map((t, i) => {
            const g = batch(t);
            const block = el(
              'details',
              'panel faultcase',
              el('summary', '', badge(t.Status), t.Name || t.ID, muted(t.Profile || t.Suite)),
              div(
                'inset',
                taskLabel(t),
                topology(g, t),
                note(
                  '业务中断时长　未知　·　批次状态 ' +
                    (g?.State || '未记录') +
                    '　·　环境锁 ' +
                    (t.r?.S.environment_lock_status || '未记录'),
                ),
              ),
              table(
                ['阶段', '操作 / 观测', '角色', '开始 · 北京', '耗时', '结果'],
                (t.Steps || []).map((s) => [
                  stepType(s),
                  div('', s.Description || s.Operation || s.ID, note(s.Detail)),
                  s.Actor || '—',
                  s.Start ? date(s.Start) : '—',
                  duration(s.Millis),
                  badge(s.Status),
                ]),
                '没有采集到步骤证据',
              ),
              t.Mount ? mountRows(t) : null,
              observations(t),
              div('inset', evidence(t)),
            );
            block.open = i === 0;
            return block;
          })
        : empty('当前范围没有故障测试'),
    ];
  }
  function sceneRatio(r) {
    const summary = r?.S.scenario_summary;
    if (!summary) return muted('未统计');
    if (r.S.verdict === 'UNFINISHED') return '未定稿 · 计划 ' + summary.assertions;
    return summary.assertions ? (summary.assertion_statuses?.PASS || 0) + ' / ' + summary.assertions : '—';
  }
  function baselinePanel() {
    const curr = historyIndex.get(run?.S.run_id);
    const rows = (historyData.runs || []).filter((r) => r.compared_to);
    if (!rows.length) return note('没有符合条件的上次整套执行，无法判定新增或持续失败。');
    const body = div('');
    function draw(id) {
      const row = historyIndex.get(id),
        prior = historyIndex.get(row.compared_to);
      const v = runMap.get(row.run_id),
        p = runMap.get(prior?.run_id);
      if (!v || !p) {
        body.replaceChildren(empty('基线不在当前索引'));
        return;
      }
      const prev = new Map((p.Tasks || []).map((t) => [JSON.stringify([t.Group, t.Profile, t.ID]), t]));
      const changed = (v.Tasks || []).filter((t) => changeFor(t, row));
      const jump = (r, t) =>
        link(
          url('cases', { scope: scopeKey(r), task: r.S.run_id + '/' + t.Number }),
          'more',
          badge(t.Status),
          icon('arrow'),
        );
      body.replaceChildren(
        table(
          ['对照', '执行', '版本 · 采集值', '耗时', '通过 / 断言场景'],
          [
            [prior, p],
            [row, v],
          ].map(([x, r], k) => [
            k ? '本次' : '基线',
            link(url('overview', { scope: scopeKey(r) }), 'more', short(x.run_id) + ' · ' + date(x.started_at)),
            versions(r) || '未采集',
            x.started_at && x.finished_at ? duration(Date.parse(x.finished_at) - Date.parse(x.started_at)) : '—',
            sceneRatio(r),
          ]),
        ),
        div(
          'inset',
          note(
            row.compared_tasks +
              ' 项可比 · 新增 ' +
              (row.new_failures || []).length +
              ' · 持续 ' +
              (row.persistent_failures || []).length +
              ' · 恢复 ' +
              (row.recovered || []).length,
          ),
        ),
        table(
          ['场景', '环境组合', '变化', '基线', '本次'],
          changed.map((t) => {
            const old = prev.get(JSON.stringify([t.Group, t.Profile, t.ID]));
            return [
              t.Name || t.ID,
              mono(t.Profile),
              changes[changeFor(t, row)],
              old ? jump(p, old) : '—',
              jump(v, t),
            ];
          }),
          '可比计划执行项中没有新增、持续或恢复的验证失败',
        ),
      );
    }
    const selectedRow = curr?.compared_to ? curr : rows[0];
    const sel = select(
      '选择可比执行',
      rows.map((r) => [r.run_id, r.run_name || r.run_id]),
      selectedRow.run_id,
      draw,
    );
    draw(sel.value);
    return panel(
      '可比执行 · 版本与耗时',
      div(
        '',
        div(
          'inset',
          note(
            '基线要求环境、套件、范围、分支、选择摘要、种子、严格覆盖选项和用例契约一致。仅比较两次都有 PASS 或 FAIL 结果的计划执行项。首次执行、未定稿、回归子批次和局部复测不建立整套对照。',
          ),
        ),
        body,
      ),
      sel,
    );
  }

  function lifecycle() {
    const measured = groups.filter((g) => g.Lifecycle);
    const sum = (key) => (measured.length ? measured.reduce((n, g) => n + g.Lifecycle[key], 0) : '—');
    const remount = tasks.filter((t) => t.Remount);
    return [
      title(
        '客户端生命周期',
        '按来源报告的完整批次统计，未采集的计数显示为横线。挂载回收数量需要与清理结果一起核对。',
      ),
      cards([
        ['就绪挂载', sum('ready_mounts'), measured.length + ' 批有计数', 'environment'],
        ['回收挂载', sum('released_mounts'), '来源运行的累计值', 'check'],
        ['重启周期', groups.reduce((n, g) => n + g.Restarts, 0), '按批次记录', 'lifecycle'],
        ['重挂证据', remount.length, '有挂载前后记录的执行项', 'cases'],
      ]),
      remount.length
        ? panel(
            '重挂对照',
            table(
              ['用例 / 组合', '重挂证据 · 进程与挂载身份'],
              remount.map((t) => [
                div('', taskLabel(t), mono(t.Profile)),
                el('details', '', el('summary', '', t.Remount), mountRows(t)),
              ]),
            ),
          )
        : null,
      panel(
        '批次记录',
        table(
          ['运行', '批次 / 会话', '状态', '就绪 / 回收', '准备', '关闭'],
          groups.map((g) => [
            link(url('overview', { scope: scopeKey(g.r) }), 'caseid', short(g.r.S.run_id)),
            div('', mono(groupName(g.ID)), note(short(g.Session))),
            [g.State, (g.Errors || []).map(note)],
            g.Lifecycle ? g.Lifecycle.ready_mounts + ' / ' + g.Lifecycle.released_mounts : '—',
            duration(g.Prepare),
            duration(g.Close),
          ]),
        ),
      ),
    ];
  }
  function timeline() {
    const observed = tasks
      .map((t) => {
        const steps = (t.Steps || []).filter((v) => v.Start > 0);
        if (!steps.length) return null;
        const start = Math.min(...steps.map((s) => s.Start)),
          end = Math.max(...steps.map((s) => s.Start + s.Millis));
        return { t, start, end };
      })
      .filter(Boolean)
      .sort((a, b) => a.start - b.start);
    const byRun = group(observed, (x) => x.t.r.S.run_id);
    const plots = [...byRun].map(([id, events]) => {
      const first = events[0].start,
        last = Math.max(...events.map((x) => x.end)),
        width = Math.max(1, last - first);
      return panel(
        date(first) + ' · ' + short(id),
        div(
          'plot',
          events.map(({ t, start, end }) => {
            const mark = span('mark');
            mark.style.left = ((start - first) * 100) / width + '%';
            mark.style.width = ((end - start) * 100) / width + '%';
            mark.style.background = color(t.Status);
            const a = link(
              taskURL(t),
              'strip',
              div('', t.Name || t.ID, el('small', '', t.Profile)),
              div('ruler', mark),
              muted(duration(end - start)),
            );
            a.title = date(start) + ' → ' + date(end);
            return a;
          }),
        ),
        muted('跨度 ' + duration(last - first)),
      );
    });
    return [
      title(
        '执行时间轴',
        '每行显示一个计划执行项从首个到最后一个计时步骤的跨度（北京时间）。未采集步骤时间的执行项有 ' +
          (tasks.length - observed.length) +
          ' 项。',
      ),
      plots.length ? plots : empty('没有可用的步骤时间戳'),
    ];
  }

  function trends() {
    const h = historyData;
    const max = Math.max(1, ...h.by_day.map((d) => d.runs));
    const days = h.by_day.map((d, i) => {
      const bar = div('daybar');
      for (const [k, s] of [
        ['passed', 'PASS'],
        ['failed', 'FAIL'],
        ['other', 'BLOCKED'],
      ]) {
        const piece = div('');
        piece.style.height = (d[k] * 100) / max + '%';
        piece.style.background = color(s);
        bar.append(piece);
      }
      const col = div(
        'day',
        muted(d.runs || ''),
        bar,
        el('small', '', i % 5 === 0 || i === 29 ? d.day.slice(5) : ''),
      );
      col.title = d.day + ' · 通过 ' + d.passed + ' · 失败 ' + d.failed + ' · 其他 ' + d.other;
      return col;
    });
    const failed = h.failures || [];
    return [
      title('历史趋势', '按 UTC 自然日统计完整选择的原始运行。局部调试、失败复测和复核汇总不计入。'),
      cards([
        ['近 7 天整套通过', h.last_7_days.passed + ' 次', h.last_7_days.runs + ' 次运行', 'check'],
        ['近 30 天整套通过', h.last_30_days.passed + ' 次', h.last_30_days.runs + ' 次运行', 'trends'],
        ['验证失败', h.last_30_days.failed, '近 30 天整套运行', 'failures'],
        [
          '波动待查',
          failed.filter((f) => f.pass_fail_transitions >= 2).length,
          '可比计划执行项至少切换两次',
          'cases',
        ],
      ]),
      baselinePanel(),
      panel(
        '近 30 天执行次数 · UTC',
        div('scroll', div('days', days)),
        div('key', dot('PASS'), '通过', dot('FAIL'), '失败', dot('BLOCKED'), '其他'),
      ),
      panel(
        '可比计划执行项失败频次',
        table(
          ['环境 / 套件', '计划执行项', '失败 / 样本', '状态切换', '最近失败'],
          failed.map((f) => [
            f.environment + ' / ' + f.suite,
            mono(groupName(f.task)),
            f.failures + ' / ' + f.samples + (f.samples === 1 ? ' · 单样本' : ''),
            f.pass_fail_transitions,
            link(url('failures', { scope: 'run:' + f.last_failure }), 'caseid', short(f.last_failure)),
          ]),
        ),
      ),
    ];
  }

  function records() {
    const all = [...(historyData.runs || [])].sort(
        (a, b) => Date.parse(b.started_at || b.finished_at || 0) - Date.parse(a.started_at || a.finished_at || 0),
      ),
      list = div(''),
      amount = muted();
    const searchText = new Map(
      all.map((r) => {
        const entry = runMap.get(r.run_id);
        return [
          r.run_id,
          [
            r.run_id,
            r.environment,
            r.run_name,
            r.run_label,
            r.suite,
            r.revision,
            r.branch,
            r.problem_tasks,
            versions(entry),
            (entry?.S.issue_matches || []).map((x) => x.issue),
            r.execution_id,
            date(r.started_at),
          ]
            .join(' ')
            .toLowerCase(),
        ];
      }),
    );
    let query = (state.q || '').toLowerCase(),
      verdict = state.verdict || '',
      kind = state.kind || '';
    const pageSize = 50;
    function hit(r) {
      if (!query) return null;
      const match = runMap
        .get(r.run_id)
        ?.Tasks?.find(
          (t) => t.Issue && [t.ID, t.Issue.step, t.Issue.check, t.Known].join(' ').toLowerCase().includes(query),
        );
      if (!match) return null;
      return link(
        url('cases', { scope: 'run:' + r.run_id, task: r.run_id + '/' + match.Number }),
        'more',
        match.Issue.check || match.Issue.step || match.ID,
        icon('arrow'),
      );
    }
    const update = (page = 1) => {
      const rows = all.filter(
        (r) =>
          (!verdict || r.verdict === verdict) &&
          (!kind || r.run_type === kind) &&
          searchText.get(r.run_id).includes(query),
      );
      const last = Math.ceil(rows.length / pageSize) || 1;
      page = Math.min(last, Math.max(1, parseInt(page, 10) || 1));
      amount.textContent = rows.length + ' / ' + all.length;
      window.history.replaceState(null, '', url('history', { q: query, verdict, kind, p: page > 1 ? page : '' }));
      list.replaceChildren(
        table(
          ['结论', '执行名称 / 运行 ID', '环境', '通过 / 断言场景', '开始时间 · 北京', ''],
          rows
            .slice((page - 1) * pageSize, page * pageSize)
            .map((r) => [
              badge(r.verdict, true),
              div(
                '',
                link(url('overview', { scope: 'run:' + r.run_id }), 'caseid', r.run_name || r.suite || r.run_id),
                note(
                  short(r.run_id) +
                    ' · ' +
                    r.scope +
                    (r.regression_child ? ' · 回归子批次' : r.parent_run ? ' · 复测' : ''),
                ),
                hit(r),
              ),
              r.environment || '—',
              sceneRatio(runMap.get(r.run_id)),
              date(r.started_at),
              link(r.url, 'more', '原始报告', icon('arrow')),
            ]),
        ),
      );
      if (last > 1) {
        const move = (n) => {
          update(n);
          list.scrollIntoView({ block: 'start' });
        };
        list.append(
          div(
            'line inset',
            page > 1 ? button('上一页', () => move(page - 1)) : null,
            muted('第 ' + page + ' / ' + last + ' 页'),
            page < last ? button('下一页', () => move(page + 1)) : null,
          ),
        );
      }
    };
    const field = search('名称、版本、环境、检查项或已知问题', (v) => {
      query = v;
      update();
    });
    field.querySelector('input').value = query;
    update(state.p);
    return [
      title('执行记录', '按运行 ID 去重。原始结果、局部自测和补测独立保留。', more('raw', '归档及明细')),
      reviews.length
        ? panel(
            '回归计划与多轮复核',
            div(
              '',
              reviews.map((v) =>
                link(
                  url('overview', { scope: reviewKey(v) }),
                  'historyline',
                  reviewLabel(v),
                  muted(v.Scenarios ? v.Scenarios.total + ' 个场景' : v.Tasks.length + ' 个计划执行项'),
                  icon('arrow'),
                ),
              ),
            ),
          )
        : null,
      div(
        'filters',
        field,
        select(
          '运行类型',
          [['', '全部类型'], ...unique(all.map((r) => r.run_type)).map((k) => [k, k])],
          kind,
          (v) => {
            kind = v;
            update();
          },
        ),
        select(
          '运行结论',
          [['', '全部结论'], ...unique(all.map((r) => r.verdict)).map((k) => [k, k])],
          verdict,
          (v) => {
            verdict = v;
            update();
          },
        ),
      ),
      panel('原始运行', list, amount),
    ];
  }
  let generation = 0;
  const pendingLoads = new Map();
  async function hydrate(r) {
    const target = r.DetailURL;
    if (!target) return;
    if (!/^portal\/[0-9a-f]{64}\.json$/.test(target)) throw Error('invalid report packet');
    if (!pendingLoads.has(target)) {
      pendingLoads.set(
        target,
        fetch(target, { credentials: 'omit', redirect: 'error' })
          .then(async (res) => {
            if (!res.ok) throw Error('报告索引已更新');
            const full = await res.json();
            if (full?.S?.run_id !== r.S.run_id) throw Error('报告内容已变化');
            Object.assign(r, full);
            delete r.DetailURL;
          })
          .finally(() => pendingLoads.delete(target)),
      );
    }
    await pendingLoads.get(target);
  }
  async function show() {
    const request = ++generation;
    document.body.classList.add('interactive');
    state = readRoute();
    selected = state.scope || defaultScope();
    scope();
    const main = frame();
    original.hidden = true;
    window.scrollTo(0, 0);
    if (historyData?.warnings?.length) main.append(callout(historyData.warnings.map((v) => div('', v))));
    if (state.page === 'raw') {
      main.parentNode.classList.add('raw');
      main.append(link(url('overview'), 'btn', '返回总览'));
      original.hidden = false;
      const target = document.getElementById('evidence-' + state.task);
      if (target) {
        target.open = true;
        requestAnimationFrame(() => target.scrollIntoView());
      }
      return;
    }
    const active = root.querySelector('.nav.active');
    if (active && window.innerWidth <= 1000) active.parentNode.scrollLeft = Math.max(0, active.offsetLeft - 100);
    if (!run && !review && !['history', 'trends'].includes(state.page)) {
      main.append(
        empty(selected ? '该执行不在当前索引中，可能已归档。' : '尚未生成执行报告。'),
        link(url(historyData ? 'history' : 'overview'), 'btn', '返回报告中心'),
      );
      return;
    }
    const views = {
      overview,
      suites: explorer,
      cases: explorer,
      failures: () => explorer(true),
      coverage,
      environment,
      cache,
      lifecycle,
      timeline,
      faults,
      ...(historyData ? { history: records, trends } : {}),
    };
    const scopeRuns = state.page === 'environment' ? reportSources() : activeRuns;
    if (review && !scopeRuns.length && ['environment', 'lifecycle'].includes(state.page)) {
      main.append(empty('未记录可关联的子报告。'));
      return;
    }
    if (!Object.hasOwn(views, state.page)) {
      main.append(empty('找不到此页面'));
      return;
    }
    if (!['overview', 'history', 'trends'].includes(state.page)) {
      const needed = scopeRuns.filter((r) => r.DetailURL);
      if (needed.length) {
        const message = div('info', '正在加载所选运行的证据…');
        main.append(message);
        try {
          await Promise.all(needed.map(hydrate));
        } catch {
          if (request === generation)
            message.replaceChildren(
              '证据暂时不可用或索引已更新。',
              button('刷新报告', () => location.reload()),
            );
          return;
        }
        if (request !== generation) return;
        message.remove();
        scope();
      }
    }
    main.append(...views[state.page]().flat(Infinity).filter(Boolean));
  }
  async function render() {
    try {
      await show();
    } catch (e) {
      document.body.classList.remove('interactive');
      original.hidden = false;
      root.replaceChildren();
      console.error('无法加载交互报告', e);
    }
  }
  window.addEventListener('hashchange', render);
  render();
})();
