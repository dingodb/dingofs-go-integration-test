from collections import Counter
from pathlib import Path
from tempfile import TemporaryDirectory
import unittest
from unittest.mock import patch

import check_dev_modules as catalog
import check_scenario_design as design


class CatalogChecks(unittest.TestCase):
    def test_suite_topics_keep_controls_and_disambiguate_fault(self):
        labels = ["recovery/recovery#fault", "cache/integration#fault"]
        suites = [dict(config="configs/suites/" + key.split("#")[0] + ".yaml",
                       suite="fault", tasks=1, environment="env.yaml",
                       observations=0, unsupported=0) for key in labels]
        suites[0].update(topic="recovery", goal="同步后中断")
        suites[1].update(topic="cache", goal="成员中断")
        matches = [dict(s, case="data.overwrite", profile="shared", runs=None) for s in suites]

        def generate():
            return catalog.suite_topics(suites, matches,
                                        [{"Case": "data.overwrite", "名称": "覆盖写"}],
                                        [{"Case": "data.overwrite", "用例定义": "case.yaml"}])

        topics, subsets = generate()
        self.assertEqual(subsets, [])
        self.assertEqual(topics[0]["suites"][0]["config"], suites[1]["config"])
        self.assertEqual(topics[0]["suites"][0]["rows"][0][0], "data.overwrite")
        del suites[0]["topic"]
        self.assertEqual(generate()[1][0]["key"], labels[0])
        suites.append(suites[0])
        with self.assertRaisesRegex(ValueError, "重复"):
            generate()

    def test_runtime_route_identity(self):
        a = ("case", "local", "v1-local")
        b = ("case", "layered", "v1-layered")
        catalog.compare_routes("example", [a, b], [b, a])
        for observed in ([a, a], [b], [a, ("case", "layered", "changed")]):
            with self.subTest(observed=observed), self.assertRaisesRegex(ValueError, "路由不一致"):
                catalog.compare_routes("example", [a, b], observed)

    def test_reference_and_current_inventory(self):
        modules, rules, aliases = catalog.load_maps(None)
        self.assertEqual(len(aliases), 5)
        cases = catalog.rows(catalog.DESIGN / "case-modules.csv")
        self.assertEqual(len(modules), 15)
        self.assertEqual(len({r["Case"] for r in cases}), 298)
        self.assertEqual(Counter(r["功能域"] for r in cases),
                         {"文件系统接口与元数据": 103, "数据读写与一致性": 112, "缓存系统": 69,
                          "文件系统管理": 10, "应用兼容": 4})
        self.assertEqual(Counter(r["模块标识"] for r in cases if r["来源"] == "新增"),
                         {"client-cache":13, "cache-capacity":1, "distributed-cache":13, "cache-member": 2, "namespace": 35, "attr": 9, "io": 38, "mount": 1, "recovery": 3, "consistency": 29, "meta-cache": 17, "tools": 1})
        self.assertEqual([sum(int(r[k]) for r in cases) for k in ("必测场景", "观察场景", "受阻场景")],
                         [443, 8, 7])
        self.assertIn("meta-cache", next(r["联动模块"].split() for r in rules
                                         if "src/mds/filesystem/renamer.cc" in r["路径"].split()))

    def test_duplicate_keys_and_unknown_rules(self):
        with TemporaryDirectory() as d:
            path = Path(d) / "modules.yaml"
            path.write_text("version: 1\ndomains: {data: {}, data: {}}")
            with self.assertRaisesRegex(ValueError, "重复 YAML"):
                catalog.ownership(path, [])
        with self.assertRaisesRegex(ValueError, "缺少抽样策略"):
            catalog.ownership(catalog.ROOT / "configs/modules.yaml", [])

    def test_serial_append_and_unsupported_cross_host_append(self):
        groups, owners = design.register()
        unsupported = next(r for r in groups if r["设计编号"] == "D21")
        self.assertEqual(unsupported["实现状态"], "产品不支持")
        self.assertFalse(unsupported["现有Case"].strip())
        self.assertIsNone(design.DISPOSITIONS[unsupported["实现状态"]])
        self.assertEqual(owners["data.alias_append_after_cut"]["设计编号"], "D02")

    def test_profile_conflict(self):
        with TemporaryDirectory() as d:
            top = Path(d) / "profiles/topologies"
            top.mkdir(parents=True)
            for i in (1, 2):
                (top / f"{i}.yaml").write_text(f"environment_profiles: { { 'same': {'count': i} } }")
            with self.assertRaisesRegex(ValueError, "同名 Profile"):
                catalog.check_topologies(Path(d))

    def test_case_profiles_and_duplicate_membership(self):
        modules = [{"模块标识": "io", "功能域": "数据读写与一致性", "测试模块": "基础与边界读写",
                    "归属设计组": "F01", "基线用例数": "1", "新增用例": ""}]
        definitions = [{"id": "fs.smoke", "name": "读写"}]
        rows = [{"Case": "fs.smoke", "设计编号": "F01", "Profile": p, "计划分类": "required"}
                for p in ("local", "remote")]
        result = catalog.case_catalog(modules, definitions, rows)
        self.assertEqual(len(result), 1)
        self.assertEqual(result[0]["必测场景"], 2)
        rows[1]["设计编号"] = "D01"
        with self.assertRaisesRegex(ValueError, "不同设计组"):
            catalog.case_catalog(modules, definitions, rows)

    def test_invalid_ownership(self):
        for groups in ("", "F01 F01"):
            with self.subTest(groups=groups), patch.object(catalog, "ownership", return_value=(
                [{"模块标识": "io", "归属设计组": groups}], {})), patch.object(
                    catalog, "rows", side_effect=[[], [{"设计编号": "F01"}]]):
                with self.assertRaisesRegex(ValueError, "设计组归属"):
                    catalog.load_maps(None)

    def test_bad_source_rule(self):
        for path, target in (("src/a/", "missing"), ("../a/", "posix"),
                             ("src/a/ src/a/", "posix"), ("", "posix")):
            with self.subTest(path=path), patch.object(catalog, "ownership", return_value=(
                [{"模块标识": "posix", "归属设计组": "F01"}], {})), patch.object(catalog, "rows", side_effect=[
                [], [{"设计编号": "F01"}],
                [{"路径": path, "联动模块": target}]]):
                with self.assertRaises(ValueError):
                    catalog.load_maps(None)

    def test_distinguish_borrowed_and_owned(self):
        base = dict(mode="managed", clients=[{"role": "reader"}, {"role": "writer"}])
        for fields, kind in [({}, "无远端"), (dict(borrowed_groups=["shared"]), "借用共享组"),
                             (dict(isolated_pools=["test"], cache_members=["a"]), "独立成员")]:
            self.assertEqual(catalog.resource({"g": {**base, **fields}}, "g"), (kind, 2))

    def test_ambiguous_or_incomplete_bindings_cannot_prove_candidate_use(self):
        base = dict(mode="managed", clients=[{}])
        for invalid in [dict(mode="attached"), dict(clients=[]), dict(isolated_pools=["test"]),
                        dict(cache_members=["a"]), dict(borrowed_groups=["shared"],
                        isolated_pools=["test"], cache_members=["a"])]:
            with self.subTest(binding=invalid), self.assertRaises(ValueError):
                catalog.resource({"g": {**base, **invalid}}, "g")
        with self.assertRaises(ValueError):
            catalog.resource({}, "missing")
        with self.assertRaisesRegex(ValueError, "重复资源绑定"):
            catalog.group_bindings(dict(resource_preview=dict(bindings=[dict(groups=["g"])] * 2)))


if __name__ == "__main__":
    unittest.main()
