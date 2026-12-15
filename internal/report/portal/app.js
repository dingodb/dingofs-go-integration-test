// Standalone, offline report explorer. Keep dynamic values in text nodes.
(() => {
  'use strict';
  const data = JSON.parse(document.getElementById('portal-data').textContent);
  const historyData = data.History;
  const runs = data.Runs || [],
    reviews = data.Reviews || [];
  const isActive = (v) => v.Native && (!v.End || v.End.startsWith('0001-'));
  reviews.sort(
    (a, b) =>
      Number(a.Native) - Number(b.Native) ||
      Number(isActive(a)) - Number(isActive(b)) ||
      (a.End || '').localeCompare(b.End || '') ||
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
  const problem = (s) => !['PASS', 'OBSERVED', 'SKIP', 'SKIPPED'].includes(s);
  const rank = (s) =>
    ['FAIL', 'ERROR', 'TIMEOUT', 'INCONCLUSIVE', 'BLOCKED', 'CANCELLED', 'OBSERVED', 'SKIP', 'PASS'].indexOf(s);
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
  const pct = (n, d) => (d ? ((100 * n) / d).toFixed(1) + '%' : '—');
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
  const choices = [
    ...reviews
      .slice()
      .reverse()
      .map((v) => [reviewKey(v), (v.Native ? '全量回归 · ' : '全量复核 · ') + v.Name]),
    ...runs.map((r) => [scopeKey(r), label(r)]),
  ];
  let state, selected, review, run, activeRuns, tasks, suites, groups, stats;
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
  function taskURL(t, page = 'suites', suite = t.Suite) {
    return url(page, { suite: page === 'suites' ? suite : '', task: t.key });
  }
  function scope() {
    review = reviews.find((v) => reviewKey(v) === selected);
    run = historyData ? runs.find((r) => scopeKey(r) === selected) : runs[0];
    const records = review ? review.Tasks : run?.Tasks || [];
    tasks = records.map((record, i) => {
      const r = review ? runMap.get(record.Run) : run;
      const raw = review ? r?.Tasks?.[record.Number - 1] : record;
      const t = {
        ...raw,
        ...record,
        r,
        rawStatus: raw?.Status,
        Suite: raw?.Suite || record.Suite || record.Source || '未分组',
        Group: raw?.Group || record.Group,
        Known: review ? unique([record.Known, ...(raw?.Known || [])]) : raw?.Known,
      };
      t.key = review ? JSON.stringify([t.Batch, t.Source, t.Group, t.ID, t.Profile]) : r.S.run_id + '/' + t.Number;
      t.profiles = unique([t.Profile, ...(t.Sources || []).map((v) => v.environment_profile)]);
      t.suites = unique([t.Suite, ...(t.Sources || []).map((v) => v.suite)]);
      t.search = [
        t.ID,
        t.Name,
        t.Group,
        t.Session,
        t.Instance,
        t.Source,
        t.profiles,
        t.suites,
        t.Status,
        t.Detail,
        t.Issue?.reason,
        t.Known,
        ...(t.Steps || []).map((s) => [s.ID, s.Description, s.Actor, s.Operation, s.Detail]),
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
    stats = counts(tasks);
  }
  const pages = {
    overview: '测试总览',
    suites: '测试套件',
    cases: '用例结果',
    coverage: '覆盖矩阵',
    failures: '失败分析',
    environment: '运行环境',
    cache: '缓存路径',
    lifecycle: '客户端生命周期',
    timeline: '执行时间轴',
    trends: '历史趋势',
    history: '执行记录',
    raw: historyData ? '历史明细' : '完整证据',
  };
  function frame() {
    const sidebar = el('aside', 'rail', link(url('overview'), 'brand', icon('brand'), 'DingoFS'));
    for (const k of Object.keys(pages)) {
      if (!historyData && ['history', 'trends'].includes(k)) continue;
      const section = { overview: '测试报告', environment: '专项分析', trends: '运行历史' }[k];
      if (section) sidebar.append(div('section', section));
      sidebar.append(
        link(
          url(k),
          'nav' + (state.page === k ? ' active' : ''),
          icon(k),
          pages[k],
          k === 'failures' && tasks.some((t) => t.Status === 'FAIL')
            ? span('count', tasks.filter((t) => t.Status === 'FAIL').length)
            : null,
        ),
      );
    }
    sidebar.append(
      div(
        'railfoot',
        icon('brand'),
        span('', 'DingoFS Test Runner', el('small', '', historyData ? '历史报告中心' : '单次运行报告')),
      ),
    );
    const copy = button([icon('link'), '复制链接'], async () => {
      try {
        await navigator.clipboard.writeText(location.href);
        copy.textContent = '已复制';
        setTimeout(() => copy.replaceChildren(icon('link'), '复制链接'), 1700);
      } catch {
        window.prompt('复制当前页面地址', location.href);
      }
    });
    const top = div(
      'top',
      div('crumb', muted('报告中心'), span('sep', '/'), pages[state.page] || '页面不存在'),
      historyData && choices.length
        ? select('切换复核清单或执行记录', choices, selected, (v) => navigate('overview', { scope: v }))
        : null,
      copy,
    );
    const content = el('main', 'content');
    root.replaceChildren(style.cloneNode(true), sidebar, div('workspace', top, content));
    return content;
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
      entries.map(([k, v, n, ic]) =>
        div('metric', div('line', muted(k), icon(ic)), el('strong', '', v), el('small', '', n)),
      ),
    );
  }
  function bar(rows, max = rows.length) {
    return div(
      'track',
      counts(rows).map(([s, n]) => {
        const chunk = span('');
        chunk.style.width = (n / max) * 100 + '%';
        chunk.style.background = color(s);
        chunk.title = statusText(s) + ' ' + n;
        return chunk;
      }),
    );
  }
  function callout(...children) {
    return div('callout', icon('failures'), div('', ...children));
  }
  const more = (page, title) => link(url(page), 'more', title, icon('arrow'));
  const note = (text) => el('p', 'note', text);
  const choiceTitle = () =>
    review ? (review.Native ? '全量回归' : '全量回归复核') : run?.S.suite_name || '单次执行';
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
  function overview() {
    const total = tasks.length,
      passed = tasks.filter((t) => good(t.Status)).length;
    const distinct = unique(tasks.map((t) => t.ID)).length;
    const fail = tasks.filter((t) => t.Status === 'FAIL'),
      blocked = tasks.filter((t) => t.Status === 'BLOCKED').length;
    const uncertain = tasks.filter((t) => t.Status === 'INCONCLUSIVE').length;
    const environments = unique([review?.Environment, ...activeRuns.map((r) => r.Environment)]);
    const range = review ? review.Name : label(run);
    const notice = review?.Native
      ? [
          isActive(review)
            ? '仍在执行，当前结果不能作为验收结论。'
            : '退出码 ' + review.Code + ' · 结束于 ' + date(review.End),
          review.Unverified ? '清理未核实 ' + review.Unverified + ' 次' : '',
          review.Problem,
        ]
          .filter(Boolean)
          .join(' · ')
      : '';
    const ring = div('ring', div('', el('strong', '', pct(passed, total)), muted('任务通过占比')));
    let offset = 0;
    if (total)
      ring.style.background =
        'conic-gradient(' +
        stats
          .map(([s, n]) => {
            const from = offset;
            offset += (n * 100) / total;
            return color(s) + ' ' + from + '% ' + offset + '%';
          })
          .join(',') +
        ')';
    const legend = div(
      'legend',
      stats.map(([s, n]) =>
        link(
          url('cases', { status: s }),
          'legendrow',
          dot(s),
          statusText(s),
          el('b', '', n),
          muted(pct(n, total)),
        ),
      ),
    );
    const distribution = panel('任务结果分布', div('distribution', ring, legend), muted('共 ' + total + ' 项'));
    const max = Math.max(1, ...Array.from(suites.values(), (a) => a.length));
    const bySuite = panel(
      '套件执行情况',
      div(
        'suitelanes',
        [...suites]
          .slice(0, 6)
          .map(([s, rows]) =>
            link(url('suites', { suite: s }), 'lane', span('', s), bar(rows, max), el('b', '', rows.length)),
          ),
        !suites.size ? empty('没有已选套件') : null,
      ),
      more('suites', '查看全部'),
    );
    const issues = tasks.filter((t) => problem(t.Status)).sort((a, b) => rank(a.Status) - rank(b.Status));
    return [
      title(
        choiceTitle(),
        [environments.join(' / '), range].filter(Boolean).join('  ·  '),
        review ? span('context', '多轮复核 · ' + activeRuns.length + ' 份来源报告') : badge(run.S.verdict, true),
      ),
      notice
        ? review.Code || isActive(review) || review.Unverified
          ? callout(notice)
          : note(notice)
        : review
          ? note('按复核清单统计最终任务。原始运行和补测分别保留，未将多轮结果合并为一次整套验收。')
          : runWarnings(run),
      cards([
        ['测试任务', total, distinct + ' 个独立用例', 'cases'],
        ['执行通过', passed, pct(passed, total) + ' 的任务已通过', 'check'],
        ['验证失败', fail.length, unique(fail.map((t) => t.ID)).length + ' 个独立用例失败', 'failures'],
        [
          '需进一步核查',
          issues.length - fail.length,
          blocked + ' 项受阻 · ' + uncertain + ' 项证据不足',
          'search',
        ],
      ]),
      div('charts', distribution, bySuite),
      panel(
        '优先排查',
        table(
          ['状态', '用例', '套件', '环境组合', ''],
          issues
            .slice(0, 6)
            .map((t) => [
              badge(t.Status),
              link(taskURL(t), 'caseid', t.ID),
              t.Suite,
              mono(t.Profile),
              evidence(t),
            ]),
          '当前任务没有待排查结果，请同时核对运行级异常与覆盖缺口。',
        ),
        more('failures', '全部异常'),
      ),
    ];
  }
  function runWarnings(r) {
    const s = r.S;
    const messages = [...(s.infrastructure_errors || []), ...(s.strict_coverage_gaps || [])];
    if (s.verdict === 'UNFINISHED') messages.unshift('运行尚未定稿，初始选择不能作为验收结果。');
    if (s.selection_scope && !['suite', 'run-file'].includes(s.selection_scope))
      messages.unshift('仅评估本次选择，不能作为整套验收结论。');
    else if (s.suite_complete === false) messages.unshift('整套验收未完成。');
    return messages.length ? callout(messages.map((x) => div('', x))) : null;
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
        span('', step.Description || step.Operation || step.ID),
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
  function detail(t) {
    if (!t) return empty('没有匹配任务');
    const i = t.Issue;
    const attempts = t.Attempts && t.Attempts !== t.Status ? t.Attempts : null;
    const g = t.r?.Groups?.find((g) => g.ID === t.Group);
    return div(
      'detail',
      div('line', badge(t.Status, true), evidence(t)),
      el('h2', '', t.Name || t.ID),
      t.Name ? mono(t.ID) : null,
      i?.reason || t.Detail
        ? callout(
            div('', [i?.step, i?.check].filter(Boolean).join(' / ')),
            div('', i?.reason || t.Detail),
            pairs([
              ['预期', i?.expected],
              ['实际', i?.actual],
            ]),
          )
        : null,
      t.Known?.length ? note('已知问题匹配 · ' + t.Known.join(' · ')) : null,
      pairs([
        ['套件', t.suites.join(' / ')],
        ['环境组合', t.profiles.join(' / ')],
        ['来源', t.Source],
        ['复核轨迹', attempts],
        ['最近尝试', t.Last && t.Last !== t.Status ? t.Last : ''],
        ['原始结果', t.rawStatus && t.rawStatus !== t.Status ? t.rawStatus : ''],
        ['客户端', t.Mode],
        ['一致性契约', t.Contract],
        ['上次结果', t.Previous?.status],
        ['执行耗时', t.r ? duration(t.Millis) : '未执行'],
        ['重挂', t.Remount],
      ]),
      t.Cache?.length
        ? el(
            'details',
            '',
            el('summary', '', '缓存证据 · ' + t.Cache.length),
            t.Cache.map((n) => note(n)),
          )
        : null,
      t.r
        ? el(
            'details',
            '',
            el('summary', '', '会话与来源'),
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
      t.Steps?.length
        ? div('steps', heading('执行步骤 · ' + t.Steps.length), t.Steps.map(stepRow))
        : note(
            t.r
              ? '未记录步骤，请核对原始报告。'
              : t.Status === 'BLOCKED'
                ? '预检或调度受阻。'
                : '无可关联的子报告，未推断执行步骤。',
          ),
      t.Checks?.length
        ? el('details', '', el('summary', '', '检查项 · ' + t.Checks.length), assertions(t.Checks))
        : null,
      historyFor(t),
    );
  }
  // A merged task may have two different suite/profile pairs. Never cross them.
  function profilesFor(t, suite) {
    if (!suite) return t.profiles;
    return unique([
      t.Suite === suite ? t.Profile : '',
      ...(t.Sources || []).filter((v) => v.suite === suite).map((v) => v.environment_profile),
    ]);
  }
  function explorer(failures = false) {
    const tree = state.page === 'suites',
      suite = tree ? state.suite : '';
    const source = failures ? tasks.filter((t) => problem(t.Status)) : suite ? suites.get(suite) || [] : tasks;
    const rows = [...source].sort((a, b) => rank(a.Status) - rank(b.Status));
    const profiles = unique(rows.flatMap((t) => profilesFor(t, suite))).sort();
    let filter = state.q || '',
      profile = state.profile || '',
      status = state.status || '';
    const list = div('list'),
      detailPane = div('detailpane'),
      amount = muted();
    const layout = div('explorer' + (tree ? ' tree' : ''), list, detailPane);
    if (tree) {
      const item = (s, rows) =>
        link(
          url('suites', { suite: s }),
          'branch' + (s === suite ? ' chosen' : ''),
          icon('suites'),
          span('', s || '全部套件'),
          span('num', rows.length),
        );
      const branches = [item('', tasks)];
      for (const [s, raw] of suites) {
        branches.push(item(s, raw));
        if (s === suite)
          for (const p of unique(raw.flatMap((t) => profilesFor(t, s)))) {
            branches.push(
              link(url('suites', { suite: s, profile: p }), 'leaf' + (p === profile ? ' chosen' : ''), p),
            );
          }
      }
      layout.prepend(div('treepane', div('minihead', '套件 / 环境组合'), branches));
    }
    const options = () => ({ suite, profile, status, q: filter });
    const save = (t) => window.history.replaceState(null, '', url(state.page, { ...options(), task: t?.key }));
    function paint(initial = false) {
      const filtered = rows.filter(
        (t) =>
          (!profile || profilesFor(t, suite).includes(profile)) &&
          (!status || t.Status === status) &&
          t.search.includes(filter.toLowerCase()),
      );
      const current = initial && state.task ? filtered.find((t) => t.key === state.task) : filtered[0];
      amount.textContent = filtered.length + ' / ' + rows.length + ' 项';
      list.replaceChildren(div('minihead', '测试任务', amount));
      let active;
      for (const t of filtered) {
        const a = link(
          url(state.page, { ...options(), task: t.key }),
          'task' + (current === t ? ' chosen' : ''),
          div('line', badge(t.Status), muted(duration(t.Millis))),
          div('caseid', t.ID),
          div('sub', t.Name),
          mono(t.Profile),
        );
        if (t === current) active = a;
        list.append(a);
      }
      if (!filtered.length) list.append(empty('无匹配任务'));
      detailPane.replaceChildren(
        !current && initial && state.task
          ? empty('未找到链接中的任务，请清除筛选或检查运行记录。')
          : detail(current),
      );
      detailPane.scrollTop = 0;
      if (active) list.scrollTop = Math.max(0, active.offsetTop - list.offsetTop - list.clientHeight / 3);
      if (!initial) save(current);
      if (initial && state.task && current && window.innerWidth < 850)
        requestAnimationFrame(() => detailPane.scrollIntoView());
    }
    const q = search('用例、步骤、会话或错误', (v) => {
      filter = v;
      paint();
    });
    q.querySelector('input').value = filter;
    const filters = div(
      'filters',
      q,
      select(
        '任务状态',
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
      link(url(state.page, { suite }), 'btn', '清除筛选'),
    );
    requestAnimationFrame(() => {
      paint(true);
      const pane = layout.querySelector('.treepane');
      const current = pane?.querySelector('.leaf.chosen') || pane?.querySelector('.branch.chosen');
      if (current) pane.scrollTop = Math.max(0, current.offsetTop - 75);
    });
    const issues = failures
      ? activeRuns.filter((r) => r.S.infrastructure_errors?.length || r.S.strict_coverage_gaps?.length)
      : [];
    return [
      title(
        pages[state.page],
        failures
          ? '包含验证失败、受阻、证据不足和执行异常。观察与跳过单列在用例结果中。'
          : tree
            ? '同一任务可以来自多个套件，全部范围按实际任务计数。'
            : '保留每个环境组合的独立结果。',
      ),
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
            counts(source).map(([s, n]) =>
              link(url('failures', { status: s }), 'btn', dot(s), statusText(s) + ' ' + n),
            ),
          )
        : null,
      filters,
      layout,
    ];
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
          mono(k),
          mono(x.case_id),
          x.required ? '必测排除' : '静态排除',
          x.reason,
        ]),
      ),
    );
    const gaps = activeRuns.flatMap((r) =>
      (r.S.strict_coverage_gaps || []).map((g) => [mono(short(r.S.run_id)), g]),
    );
    return [
      title('覆盖矩阵', '单元格显示通过数 / 已列任务数。横线表示没有记录。点击数字查看任务。'),
      panel('环境组合 × 套件', table(['环境组合', ...header], rows), muted(byProfile.size + ' 种组合'), 'matrix'),
      note('多来源任务可能出现在多列。排除与缺口按来源运行统计，不加入任务分母。'),
      panel('必测缺口 · ' + gaps.length, table(['运行', '缺口'], gaps, '未记录严格覆盖缺口')),
      panel('静态排除 · ' + exclusions.length, table(['运行', '批次', '用例', '类型', '原因'], exclusions)),
    ];
  }
  function environment() {
    return [
      title('运行环境', '展开查看版本、实际角色绑定和来源。'),
      activeRuns.map((r) => {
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
            ['版本', s.revision],
            ['分支', s.branch],
            ['种子', r.Seed],
            ['严格覆盖', s.strict_coverage ? '已开启' : '未开启'],
          ]),
          table(
            ['组件', '角色', '版本', '来源'],
            (s.versions || []).map((v) => [v.Component, v.Target, v.Version, v.Source]),
            '未采集版本',
          ),
          table(
            ['批次', '角色绑定'],
            (r.Groups || []).map((g) => [
              mono(g.ID),
              Object.entries(g.Hosts || {}).map(([k, v]) => div('', k + ' · ' + v)),
            ]),
          ),
          link(
            historyData ? url('overview', { scope: scopeKey(r) }) : url('raw'),
            'more',
            '运行详情',
            icon('arrow'),
          ),
        );
        item.open = activeRuns.length === 1;
        return item;
      }),
    ];
  }
  function cache() {
    const cached = tasks.filter((t) => t.Cache?.length);
    return [
      title('缓存路径', '按实测记录展示命中、回源、写回及成员状态。配置名称不能证明路径命中。'),
      panel(
        '已采集证据 · ' + cached.length + ' 项',
        table(
          ['结果', '用例', '环境组合', '采样与观测'],
          cached.map((t) => [
            badge(t.Status),
            link(taskURL(t), 'caseid', t.ID),
            mono(t.Profile),
            t.Cache.map((v) => div('fact', v)),
          ]),
          '所选任务未记录缓存路径证据',
        ),
      ),
    ];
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
        ['重挂证据', remount.length, '有前后挂载身份的任务', 'cases'],
      ]),
      remount.length
        ? panel(
            '重挂对照',
            table(
              ['用例', '挂载身份变化'],
              remount.map((t) => [link(taskURL(t), 'caseid', t.ID), t.Remount]),
            ),
          )
        : null,
      panel(
        '批次记录',
        table(
          ['运行', '批次 / 会话', '状态', '就绪 / 回收', '准备', '关闭'],
          groups.map((g) => [
            link(url('overview', { scope: scopeKey(g.r) }), 'caseid', short(g.r.S.run_id)),
            div('', mono(g.ID), note(g.Session)),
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
              div('', t.ID, el('small', '', t.Profile)),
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
        '按运行分别绘制首个至最后一个已计时步骤的跨度（北京时间）。未采集步骤时间的任务有 ' +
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
        [
          '近 7 天整套通过',
          pct(h.last_7_days.passed, h.last_7_days.runs),
          h.last_7_days.runs + ' 次运行',
          'check',
        ],
        [
          '近 30 天整套通过',
          pct(h.last_30_days.passed, h.last_30_days.runs),
          h.last_30_days.runs + ' 次运行',
          'trends',
        ],
        ['验证失败', h.last_30_days.failed, '近 30 天整套运行', 'failures'],
        ['波动待查', failed.filter((f) => f.pass_fail_transitions >= 2).length, '可比任务至少切换两次', 'cases'],
      ]),
      panel(
        '近 30 天执行次数',
        div('scroll', div('days', days)),
        div('key', dot('PASS'), '通过', dot('FAIL'), '失败', dot('BLOCKED'), '其他'),
      ),
      panel(
        '可比任务失败频次',
        table(
          ['环境 / 套件', '任务', '失败 / 样本', '状态切换', '最近失败'],
          failed.map((f) => [
            f.environment + ' / ' + f.suite,
            mono(f.task),
            f.failures + ' / ' + f.samples,
            f.pass_fail_transitions,
            link(url('failures', { scope: 'run:' + f.last_failure }), 'caseid', short(f.last_failure)),
          ]),
        ),
      ),
      panel(
        '与上次可比运行的变化',
        table(
          ['运行', '可比任务', '新增', '持续', '恢复'],
          (h.runs || [])
            .filter((r) => r.compared_tasks)
            .map((r) => [
              link(url('overview', { scope: 'run:' + r.run_id }), 'caseid', r.run_name || r.run_id),
              r.compared_tasks,
              (r.new_failures || []).length,
              (r.persistent_failures || []).length,
              (r.recovered || []).length,
            ]),
        ),
      ),
    ];
  }
  function records() {
    const all = historyData.runs || [],
      list = div(''),
      amount = muted();
    let query = '',
      verdict = '',
      kind = '';
    const update = () => {
      const rows = all.filter(
        (r) =>
          (!verdict || r.verdict === verdict) &&
          (!kind || r.run_type === kind) &&
          [
            r.run_id,
            r.environment,
            r.run_name,
            r.suite,
            r.revision,
            r.problems,
            r.execution_id,
            date(r.started_at),
          ]
            .join(' ')
            .toLowerCase()
            .includes(query),
      );
      amount.textContent = rows.length + ' / ' + all.length;
      list.replaceChildren(
        table(
          ['结论', '执行名称 / 运行 ID', '环境', '通过 / 任务', '开始时间 · 北京', ''],
          rows.map((r) => [
            badge(r.verdict, true),
            div(
              '',
              link(url('overview', { scope: 'run:' + r.run_id }), 'caseid', r.run_name || r.suite || r.run_id),
              note(short(r.run_id) + ' · ' + r.scope + (r.parent_run ? ' · 复测' : '')),
            ),
            r.environment || '—',
            r.passed + ' / ' + r.tasks,
            date(r.started_at),
            link(r.url, 'more', '原始报告', icon('arrow')),
          ]),
        ),
      );
    };
    update();
    return [
      title('执行记录', '按运行 ID 去重。原始结果、局部自测和补测独立保留。', more('raw', '归档及明细')),
      reviews.length
        ? panel(
            '全量复核',
            div(
              '',
              reviews.map((v) =>
                link(
                  url('overview', { scope: reviewKey(v) }),
                  'historyline',
                  v.Name,
                  muted(v.Tasks.length + ' 项'),
                  icon('arrow'),
                ),
              ),
            ),
          )
        : null,
      div(
        'filters',
        search('执行名称、版本、环境、日期、异常任务', (v) => {
          query = v;
          update();
        }),
        select(
          '运行类型',
          [['', '全部类型'], ...unique(all.map((r) => r.run_type)).map((k) => [k, k])],
          '',
          (v) => {
            kind = v;
            update();
          },
        ),
        select(
          '运行结论',
          [['', '全部结论'], ...unique(all.map((r) => r.verdict)).map((k) => [k, k])],
          '',
          (v) => {
            verdict = v;
            update();
          },
        ),
      ),
      panel('原始运行', list, amount),
    ];
  }
  function show() {
    document.body.classList.add('interactive');
    state = readRoute();
    selected = state.scope || choices[0]?.[0] || '';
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
      ...(historyData ? { history: records, trends } : {}),
    };
    if (review && !activeRuns.length && ['environment', 'lifecycle'].includes(state.page)) {
      main.append(empty('未记录可关联的子报告。'));
      return;
    }
    if (!Object.hasOwn(views, state.page)) {
      main.append(empty('找不到此页面'));
      return;
    }
    main.append(...views[state.page]().flat(Infinity).filter(Boolean));
  }
  function render() {
    try {
      show();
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
