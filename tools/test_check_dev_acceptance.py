import unittest

from check_dev_acceptance import CASE, CHECKS, ROLES, audit_matrix


class AcceptanceChecks(unittest.TestCase):
    def setUp(self):
        self.digests = {"client": "a" * 64, "cache": "b" * 64}
        self.runs = []
        for i, selected in enumerate([(), ("client",), ("cache",), ("client", "cache")]):
            uid = f"{i:032x}"
            root = "/tmp/dingofs-test/1000/" + uid
            checks, launches = [], []
            for role, actor in ROLES.items():
                sha = self.digests[role] if role in selected else "c" * 64
                binary = (root + "/" + role + "-builds" if role in selected else "/bin") + "/" + role
                flags = {"log_v": "2" if role == "client" else "3"} if i == 3 else {}
                checks.append(dict(Component=role, Host="node", Binary=binary, Expected=sha,
                                   Actual=sha, Requested=flags))
                proof = dict(PID=1, Token="token", Binary=binary, Executable=binary, ActualSHA256=sha,
                             ExpectedSHA256=sha, observed_flags=flags.copy() or {"log_v": "0"})
                launches.append(dict(Component=role, Host="node", Role=actor, Proof=proof, Generated=flags))
            case = dict(ID=CASE, Status="PASS", Scenario="scenario", Launches=launches,
                        Assertions=[dict(Key=key, Passed=True) for key in CHECKS])
            batch = dict(Clean=True, LockStatus="ready", LockEnvironment="lab", Cases=[case])
            request = {"state": "COMPLETE", "required": [{"case": CASE, "status": "PASS", "scenario": "scenario"}]}
            self.runs.append(dict(State="PASS", ID=uid, ExitCode=0, VerifiedCachePaths=1, Root=root,
                                  Workspaces=[dict(State="已清理")], Checks=checks, Request=request,
                                  Batches=[batch]))

    def test_valid(self):
        self.assertEqual(len(audit_matrix(self.runs, self.digests)), 4)

    def test_wrong_local_build(self):
        with self.assertRaisesRegex(ValueError, "分发"):
            audit_matrix(self.runs, dict(self.digests, cache="d" * 64))

    def test_missing_cache_path(self):
        self.runs[2]["Batches"][0]["Cases"][0]["Assertions"].pop()
        with self.assertRaisesRegex(ValueError, "断言"):
            audit_matrix(self.runs, self.digests)

    def test_generated_value_is_not_observation(self):
        self.runs[3]["Batches"][0]["Cases"][0]["Launches"][1]["Proof"]["observed_flags"]["log_v"] = "0"
        with self.assertRaisesRegex(ValueError, "日志级别"):
            audit_matrix(self.runs, self.digests)

    def test_reused_report(self):
        self.runs[2] = self.runs[1]
        with self.assertRaisesRegex(ValueError, "独立运行"):
            audit_matrix(self.runs, self.digests)

    def test_unconfirmed_cleanup(self):
        self.runs[1]["Batches"][0]["Clean"] = False
        with self.assertRaisesRegex(ValueError, "回收"):
            audit_matrix(self.runs, self.digests)
