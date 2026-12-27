"""手动复核历史评测脚本的统计结果，仅由开发者在本地运行。"""
import json
import unittest
from memory_benchmark import BANK, compare, summarize


def example(limit):
    # 只保留离线对照实验的排名，题目和状态从版本化题库读取。干净检出时
    # 无需本机 docs/testing/evidence 中的完整报告，也不需要调用模型。
    missed = {"F01-02", "F02-02", "F03-02", "I02-01", "I03-01"}
    cases = []
    for case in json.loads(BANK.read_bytes()):
        states = [dict(turn=n, expected=step["state"], passed=True)
                  for n, step in enumerate(case["steps"], 1) if step.get("state")]
        results = []
        for n, probe in enumerate(case["probes"], 1):
            name = f"{case['id']}-{n:02d}"
            ranks = list(range(1, len(probe.get("need", [])) + 1))
            if len(ranks) == 2 and name not in {"M02-01", "U01-02", "U02-02"}:
                ranks.reverse()
            ranks = [r if r <= limit and name not in missed else 0 for r in ranks]
            results.append(dict(id=name, probe=probe, ranks=ranks, top=[{}] * max(ranks, default=0),
                                status="fail" if 0 in ranks else "pass"))
        cases.append(dict(id=case["id"], group=case["group"], states=states, results=results))
    return dict(protocol="partner-zh-v1", mode="mock", retrieval="keyword", cases=cases,
                dataset_sha256="e72a7fe5eb8819db77f823cea2f602f1cc3512f997eeb3575e478f407a98d281",
                policy={"max_recalled": limit},
                totals=dict(planned=84, completed=84, state_count=54, state_passed=54,
                            positive=63, negative=24, errors=0, violations=0,
                            all_hits=46 if limit == 1 else 58, failed=17 if limit == 1 else 5))


class MemoryBenchmarkTest(unittest.TestCase):
    def test_published_example_reproduces(self):
        now, new = summarize(example(5))
        before, old = summarize(example(1))
        self.assertEqual(now["failed_queries"], ["F01-02", "F02-02", "F03-02", "I02-01", "I03-01"])
        self.assertEqual((before["all_at_5"], now["all_at_5"]), (46/63, 58/63))
        paired = compare(old, new)
        self.assertEqual(paired["improved"], [
            "M01-01", "M01-02", "M02-01", "M02-02", "M03-01", "M03-02",
            "U01-02", "U02-02", "U03-02", "T01-01", "T02-01", "T03-01",
        ])
        self.assertEqual(paired["families"], 11)
        self.assertEqual(paired["regressed"], [])
        lower, upper = paired["family_sensitivity_95"]
        self.assertEqual(lower, 0)
        self.assertAlmostEqual(upper, 8/17)
        self.assertAlmostEqual(paired["delta_all_at_5"], 12/63)

    def test_incomplete_or_mismatched_inputs_rejected(self):
        for change in (
            lambda d: d["cases"].pop(),
            lambda d: d["totals"].update(errors=1),
            lambda d: d["totals"].update(all_hits=63),
            lambda d: d.update(dataset_sha256="modified"),
            lambda d: d["cases"][0]["results"][0]["probe"].update(text="changed"),
            lambda d: d["cases"][0]["results"][0].update(ranks=[-1]),
        ):
            report = example(5)
            change(report)
            with self.assertRaises(ValueError):
                summarize(report)

    def test_paired_direction_and_small_sample(self):
        old = {"a": ("A", 1), "b": ("B", 1)}
        new = {"a": ("A", 0), "b": ("B", 1)}
        result = compare(old, new)
        self.assertEqual(result["regressed"], ["a"])
        self.assertEqual(result["delta_all_at_5"], -0.5)
        self.assertNotIn("family_sensitivity_95", result)
        with self.assertRaises(ValueError):
            compare(old, {"a": ("A", 1)})
        with self.assertRaises(ValueError):
            compare(old, dict(new, a=("B", 1)))


if __name__ == "__main__":
    unittest.main()
