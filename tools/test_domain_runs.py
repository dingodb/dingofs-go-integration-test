from pathlib import Path
from tempfile import TemporaryDirectory
import unittest
from unittest.mock import patch

import domain_runs as runs


class DomainRuns(unittest.TestCase):
    cells = [{'单元': 'MD01-L1', '优先级': 'P0'}, {'单元': 'MD01-L6', '优先级': 'P1'}]
    links = [{'Case': name, '关联单元': refs, '独立入口': special}
             for name, refs, special in [('tool', 'MD01-L1 MD01-L6', ''),
                                         ('ref', '~MD01-L1 MD01-L6', ''),
                                         ('fault', 'MD01-L1', 'fault.yaml')]]

    def test_only_direct_p0_and_no_specials(self):
        self.assertEqual(runs.selected_cases(self.cells, self.links, 'p0'), {'tool'})
        self.assertEqual(runs.selected_cases(self.cells, self.links, 'full'), {'tool', 'ref'})

    def batch(self, root, suite, *ids):
        return dict(config=str(root / 'configs/suites/app.yaml'), suite=suite, route='main',
                    tasks=[dict(case='tool', scenario_id=sid) for sid in ids])

    def test_preserve_sparse_combinations(self):
        root = Path('/repo')
        batches = [self.batch(root, 'small', 'a'), self.batch(root, 'large', 'a', 'b'),
                   self.batch(root, 'isolated', 'c')]
        self.assertEqual(runs.selections(root, batches, {'tool'}),
                         {('app.yaml', 'large'): ['tool'], ('app.yaml', 'isolated'): ['tool']})
        with self.assertRaisesRegex(ValueError, 'overlapping'):
            runs.selections(root, batches + [self.batch(root, 'other', 'b', 'd')], {'tool'})
        with self.assertRaisesRegex(ValueError, 'dedicated'):
            runs.selections(root, [dict(batches[0], route='worker')], {'tool'})

    def test_profile_filtered_batches_keep_only_declared_pairs(self):
        batches = [dict(self.batch(Path('/repo'), 'io', 'a'), profile='single'),
                   dict(self.batch(Path('/repo'), 'io', 'b'), profile='dual',
                        tasks=[dict(case='peer', scenario_id='b')])]
        result = runs.manifest({('app.yaml', 'io'): ['tool', 'peer']}, batches)
        self.assertIn('environment_profile: single\n    cases:\n      - tool', result)
        self.assertIn('environment_profile: dual\n    cases:\n      - peer', result)
        self.assertEqual(result.count('      - '), 2)

    def test_reject_wrong_equal_count_repetition_and_weaker_isolation(self):
        source = dict(case='tool', profile='p', isolation={'group_access': 'resource'})
        item = dict(scenario_id='s', CaseID='tool', environment_profile='p',
                    isolation={'group_access': 'exclusive'}, Applicability='PENDING_PROBE')
        def check(items):
            runs.verify(dict(batches=[dict(exit_code=0, plan=dict(Items=items))],
                             target_coverage=dict(gaps=0)), {'s': source})
        check([item])
        for bad in ([], [item, item], [dict(item, scenario_id='other')],
                    [dict(item, environment_profile='other')], [dict(item, Applicability='SKIP')],
                    [dict(item, isolation={'group_access': 'shared'})]):
            with self.assertRaises(ValueError):
                check(bad)

    def test_invalid_draft_preserves_both_existing_runs(self):
        with TemporaryDirectory() as directory:
            root = Path(directory)
            folder = root / 'configs/runs/test'
            folder.mkdir(parents=True)
            path = folder / 'p0.yaml'
            original = runs.manifest({})
            path.write_text(original)
            batch = self.batch(root, 'tools', 's')
            with patch('domain_runs.subprocess.check_output', side_effect=ValueError('plan failed')):
                with self.assertRaisesRegex(ValueError, 'plan failed'):
                    runs.check_runs(root, 'runner', 'env', 'test', self.cells, self.links,
                                    [batch], {'s': batch['tasks'][0]}, True)
            self.assertEqual(path.read_text(), original)
            self.assertEqual(list(folder.iterdir()), [path])
