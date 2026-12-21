import unittest

from verify_cache_schedule import check_samples


class CacheSamples(unittest.TestCase):
    def test_only_owned_quiet_growth_is_accepted(self):
        member = dict(GroupName="g", SessionID="s", MemberID="m", Endpoint="a", StartToken="p")
        samples = [dict(member, CapturedAt=f"2026-12-18T01:02:0{i}Z", Bytes={"0": size})
                   for i, size in enumerate((4, 4, 8))]
        check_samples(samples, member)
        for field in member:
            with self.subTest(field=field), self.assertRaises(ValueError):
                check_samples([*samples[:2], dict(samples[2], **{field: "other"})], member)
        for data in (samples[:2], [samples[0], samples[0], samples[2]],
                     [samples[0], dict(samples[1], Bytes={"0": 5}), samples[2]],
                     [*samples[:2], dict(samples[2], Bytes={"1": 8})],
                     [*samples[:2], dict(samples[2], Bytes={"0": 4})],
                     [*samples[:2], dict(samples[2], Bytes={"0": 3})]):
            with self.subTest(samples=data), self.assertRaises(ValueError):
                check_samples(data, member)
