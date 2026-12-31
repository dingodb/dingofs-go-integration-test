import json
from pathlib import Path
import re
import tempfile
import unittest
from unittest.mock import patch

import review_test_matrix as review


class MatrixReviewTests(unittest.TestCase):
    def setUp(self):
        self.cells = [dict(zip(review.CELLS, ['A', 'op', 'L1', 'P0', '已覆盖', 'expected', 'negative']))]
        self.expected = {('op', 'L1'): 'P0'}
        self.links = [dict(zip(review.BINDINGS, ['case', 'tools/review_test_matrix.py:validate', 'A', '', '']))]

    def test_incomplete_or_duplicate_or_changed_priority(self):
        for cells in ([], self.cells * 2, [dict(self.cells[0], 优先级='P1')]):
            with self.assertRaises(ValueError):
                review.validate(cells, self.links, self.expected)

    def test_only_direct_links_support_coverage(self):
        review.validate(self.cells, self.links, self.expected)
        self.links[0]['关联单元'] = '~A'
        with self.assertRaises(ValueError):
            review.validate(self.cells, self.links, self.expected)
        self.cells[0]['实现状态'] = '缺失'
        review.validate(self.cells, self.links, self.expected)
        self.links[0]['关联单元'] = 'unknown'
        with self.assertRaises(ValueError):
            review.validate(self.cells, self.links, self.expected)

    def test_global_case_can_be_independent_in_a_domain(self):
        self.links[0]['独立入口'] = 'tools/review_test_matrix.py'
        catalog = [{'Case': 'case', '模块': 'example'}]
        coverage = [{'Case': 'case', 'scenario_id': 'fault-only'}]
        with patch.object(review, 'read', side_effect=[catalog, coverage]):
            rows = review.mapping(self.links, {}, {}, {}, ['example'])
        self.assertEqual(len(rows), 1)
        self.assertEqual(rows[0][3], '独立专项')
        self.assertFalse(rows[0][14])
        self.links[0]['独立入口'] = ''
        with patch.object(review, 'read', side_effect=[catalog, coverage]):
            with self.assertRaisesRegex(ValueError, 'missing planned scenario'):
                review.mapping(self.links, {}, {}, {}, ['example'])

    def test_evidence_must_match_definition_contract_and_profile(self):
        task = dict(case='case', profile='profile', contract_sha256='new', definition_sha256='definition')
        row = dict(环境='env', Case='case', Profile='profile', 契约SHA256='new', 定义SHA256='definition')
        self.assertTrue(review.matches(row, task, 'env'))
        for field in row:
            self.assertFalse(review.matches(dict(row, **{field: 'old'}), task, 'env'))

    def test_keep_failed_run_and_never_mask_one_source(self):
        a = dict(完成时间UTC='2026-12-28T03:00:00Z', RunID='1', 结果='FAIL', 环境='test')
        b = dict(a, 结果='PASS')
        self.assertEqual(review.latest([a, b])[1], 'FAIL')
        c = dict(b, 完成时间UTC='2026-12-28T03:00:01Z', RunID='2')
        self.assertEqual(review.latest([c, a]), ['test', 'PASS', '2', '1'])
        self.assertEqual(review.latest([])[1], '无匹配记录')

    def test_new_domain_initializes_six_levels_and_cannot_overwrite(self):
        with tempfile.TemporaryDirectory() as folder, patch.object(review, 'DESIGN', Path(folder)):
            header = ['测试域', '目标场景'] + [f'L{i} level' for i in range(1, 7)]
            (Path(folder) / 'dfs-test-matrix.csv').write_bytes(review.encode(header, [['d', 'op'] + ['P0'] * 6]))
            with patch('sys.argv', ['review', '--prefix', 'sample', '--init', 'd']):
                review.main()
                rows = review.read(Path(folder) / 'sample/sample-coverage-matrix.csv', review.CELLS)
                self.assertEqual(len(rows), 6)
                self.assertTrue(all(r['实现状态'] == '待审' for r in rows))
                with self.assertRaises(FileExistsError):
                    review.main()

    def test_dry_run_must_select_exact_scenario(self):
        row = dict(full='是', 最近匹配结果='FAIL', Case='case', Profile='profile', 场景ID='s',
                   套件来源='a.yaml#suite', RunID='run')
        values = [row.get(k, '') for k in review.MAP]
        result = {'Items': [{'Applicability': 'PENDING_PROBE', 'scenario_id': 'other'}]}
        with patch('subprocess.check_output', return_value=json.dumps(result)) as command:
            with self.assertRaises(ValueError):
                list(review.retests([values], 'runner', 'environment', True))
            self.assertEqual(command.call_args.args[0][1:3], ['plan', '--dry-run'])


class MetadataSnapshotTests(unittest.TestCase):
    def test_summary_and_plan_match_the_reviewed_cells(self):
        folder = review.DESIGN / 'metadata'
        cells = review.read(folder / 'metadata-coverage-matrix.csv', review.CELLS)
        links = review.read(folder / 'metadata-bindings.csv', review.BINDINGS)
        review.validate(cells, links, review.targets('元数据与命名空间'))
        self.assertEqual(len(cells), 84)
        summary = (folder / 'metadata-gap-analysis.md').read_text()
        for operation in {r['操作'] for r in cells}:
            levels = sorted((r for r in cells if r['操作'] == operation), key=lambda r: r['层级'])
            labels = [r['优先级'] + '·' + r['实现状态'][0] for r in levels]
            self.assertIn('| ' + ' | '.join([operation] + labels) + ' |', summary)
        missing = [r['单元'] for r in cells if r['优先级'] == 'P0' and r['实现状态'] != '已覆盖']
        plan = (folder / 'metadata-p0-plan.md').read_text()
        self.assertCountEqual(missing, re.findall(r'MD\d\d-L[1-6]', plan))

    def test_io_inventory_reuses_basic_p0_cases(self):
        folder = review.DESIGN / 'io'
        links = review.read(folder / 'io-bindings.csv', review.BINDINGS)
        ordinary = {b['Case'] for b in links if not b['独立入口']}
        for row in review.read(review.DESIGN / 'basic-io.csv'):
            if row['优先级'] == 'P0':
                self.assertTrue(ordinary.intersection(row['Go参照'].split()), row['编号'])
        for row in review.read(folder / 'io-case-mapping.csv', review.MAP):
            if row['模块'] == '独立专项':
                self.assertNotIn(row['Case'], ordinary)
                self.assertFalse(row['场景ID'])

    def test_io_boundary_checks_have_separate_entry_points(self):
        folder = review.DESIGN / 'io'
        cells = review.read(folder / 'io-coverage-matrix.csv', review.CELLS)
        links = review.read(folder / 'io-bindings.csv', review.BINDINGS)
        review.validate(cells, links, review.targets('文件数据与 I/O'))
        independent = {r['Case']: r for r in links if r['独立入口']}
        for case, units in {
            'TestIOWriteResults': ['io-05-L1', 'io-05-L2'],
            'TestIOAppendBoundaries': ['io-03-L1', 'io-03-L2'],
            'TestIOShortWriteVisibility': ['io-05-L3'],
            'TestPublicationPartialWriteErrors': ['io-05-L2'],
        }.items():
            binding = independent[case]
            self.assertCountEqual(binding['关联单元'].split(), units)
            entry = (review.ROOT / binding['独立入口']).read_text()
            self.assertIn('func ' + case + '(t *testing.T)', entry)

    def test_retest_ids_include_failures_and_gaps_only(self):
        folder = review.DESIGN / 'metadata'
        rows = review.read(folder / 'metadata-case-mapping.csv', review.MAP)
        scheduled = review.read(folder / 'metadata-retest.csv')
        needed = [r['场景ID'] for r in rows if r['full'] == '是' and r['最近匹配结果'] != 'PASS']
        self.assertCountEqual(needed, [r['场景ID'] for r in scheduled])
        self.assertTrue(all(r['Runner 离线预演参数'].startswith('plan --dry-run ') for r in scheduled))


if __name__ == '__main__':
    unittest.main()
