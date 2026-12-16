import json
import unittest
from pathlib import Path

from memory_benchmark import compare, summarize

EVIDENCE = Path(__file__).resolve().parents[1] / "docs/testing/evidence/memory-benchmark-20261214"


def read(name):
    return json.loads((EVIDENCE / name).read_bytes())


class MemoryBenchmarkTest(unittest.TestCase):
    def test_published_example_reproduces(self):
        now, new = summarize(read("memory-benchmark.json"))
        before, old = summarize(read("memory-benchmark.top1.json"))
        ref = read("memory-comparison.json")
        self.assertEqual(now, ref["current"])
        self.assertEqual(before, ref["baseline"])
        self.assertEqual(compare(old, new), ref["paired"])
        self.assertEqual(len(ref["paired"]["improved"]), 12)
        self.assertEqual(ref["paired"]["families"], 11)
        self.assertAlmostEqual(ref["paired"]["delta_all_at_5"], 12/63)

    def test_incomplete_or_mismatched_inputs_rejected(self):
        for change in (
            lambda d: d["cases"].pop(),
            lambda d: d["totals"].update(errors=1),
            lambda d: d["totals"].update(all_hits=63),
            lambda d: d.update(dataset_sha256="modified"),
            lambda d: d["cases"][0]["results"][0]["probe"].update(text="changed"),
            lambda d: d["cases"][0]["results"][0].update(ranks=[-1]),
        ):
            report = read("memory-benchmark.json")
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
