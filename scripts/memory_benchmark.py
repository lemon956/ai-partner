"""Summarize complete Partner zh-v1 keyword runs and compare matched questions."""
import argparse
import hashlib
import json
import random
from pathlib import Path
from statistics import quantiles

BANK = Path(__file__).resolve().parents[1] / "backend/internal/companion/memory_benchmark_zh_v1.json"
SEED = 20261214
DRAWS = 10000


# 汇总逐题结果并保留分组统计，避免只凭单个案例判断检索策略的效果。
def summarize(report):
    bank = BANK.read_bytes()
    if (report["protocol"] != "partner-zh-v1" or report["dataset_sha256"] != hashlib.sha256(bank).hexdigest()
            or report["mode"] != "mock" or report["retrieval"] != "keyword"):
        raise ValueError("需要当前版本的完整离线评测报告")
    cases = json.loads(bank)
    totals = report["totals"]
    if (len(report["cases"]) != len(cases) or totals["errors"]
            or totals["planned"] != totals["completed"]):
        raise ValueError("场景不完整或执行中断")
    pairs, failures, violations, state_fails = {}, [], [], []
    count = negative = states = visible = relevant = 0
    latencies = []
    for ref, case in zip(cases, report["cases"]):
        if (case.get("error") or ref["id"] != case["id"] or ref["group"] != case["group"]
                or len(ref["probes"]) != len(case["results"])):
            raise ValueError("场景缺失或不匹配")
        expected = [(i, s["state"]) for i, s in enumerate(ref["steps"], 1) if s.get("state")]
        if [(s["turn"], s["expected"]) for s in case["states"]] != expected:
            raise ValueError("状态标注不匹配")
        for state in case["states"]:
            states += 1
            if not state["passed"]:
                state_fails.append([case["id"], state["turn"]])
        for i, (q, row) in enumerate(zip(ref["probes"], case["results"]), 1):
            count += 1
            name = f"{case['id']}-{i:02d}"
            ranks = row.get("ranks", [])
            if (row["id"] != name or row["probe"] != q or len(ranks) != len(q.get("need", []))
                    or any(type(r) is not int or not 0 <= r <= len(row["top"]) for r in ranks)):
                raise ValueError(f"{name} 题目或证据排名不匹配")
            if row.get("trace"):
                latencies.append(row["trace"]["duration_ms"])
            if ranks:
                for position, hit in enumerate(row["top"][:5], 1):
                    if hit.get("content") and hit["decision"] not in ("ignore", "ask"):
                        visible += 1
                        relevant += int(position in ranks)
                pairs[name] = (case["group"], int(all(1 <= rank <= 5 for rank in ranks)))
            if q.get("avoid"):
                negative += 1
            if row.get("leaks"):
                violations.append(name)
            if row["status"] == "fail":
                failures.append(name)
    hits = sum(value for _, value in pairs.values())
    metrics = dict(completed=count, state_count=states, state_passed=states-len(state_fails),
                   positive=len(pairs), all_hits=hits, failed=len(failures), negative=negative,
                   violations=len(violations))
    if "visible_at_5" in totals:
        metrics.update(visible_at_5=visible, relevant_at_5=relevant)
    if any(totals[k] != v for k, v in metrics.items()):
        raise ValueError("报告汇总与逐题结果不一致")
    if "visible_at_5" in totals:
        metrics["evidence_precision_at_5"] = relevant / visible if visible else None
    if len(latencies) == count:
        metrics["retrieval_p95_ms"] = sorted(latencies)[(95 * count + 99) // 100 - 1]
    return dict(metrics, all_at_5=hits/len(pairs), failed_queries=failures, state_failures=state_fails,
                forbidden_exposures=violations, policy=report["policy"]), pairs


# 对齐基线与候选方案中的相同题目，比较哪些问题获得改善或出现退步。
def compare(before, after):
    """Resample whole scenario families, keeping each matched pair together."""
    if not before or before.keys() != after.keys():
        raise ValueError("必须使用相同的非空题集")
    groups, wins, losses = {}, [], []
    for key, (family, value) in before.items():
        new_family, new = after[key]
        if family != new_family:
            raise ValueError("题目所属类别不一致")
        delta = new - value
        if delta > 0:
            wins.append(key)
        if delta < 0:
            losses.append(key)
        groups.setdefault(family, []).append(delta)
    summary = dict(improved=wins, regressed=losses, unchanged=len(before)-len(wins)-len(losses),
                   delta_all_at_5=(len(wins)-len(losses))/len(before), families=len(groups))
    if len(groups) >= 5:
        blocks = [(sum(v), len(v)) for _, v in sorted(groups.items())]
        rng = random.Random(SEED)
        samples = []
        for _ in range(DRAWS):
            diffs, counts = zip(*rng.choices(blocks, k=len(blocks)))
            samples.append(sum(diffs)/sum(counts))
        cuts = quantiles(samples, n=40, method="inclusive")
        summary.update(seed=SEED, draws=DRAWS, family_sensitivity_95=[cuts[0], cuts[-1]])
    return summary


def main():
    arg = argparse.ArgumentParser(description=__doc__)
    arg.add_argument("report", type=Path)
    arg.add_argument("--baseline", type=Path)
    arg.add_argument("--output", type=Path)
    opts = arg.parse_args()
    try:
        data = json.loads(opts.report.read_bytes())
        current, new = summarize(data)
        out = dict(protocol=data["protocol"], dataset_sha256=data["dataset_sha256"], current=current)
        if opts.baseline:
            baseline = json.loads(opts.baseline.read_bytes())
            if baseline["clock"] != data["clock"]:
                raise ValueError("模拟时间起点不一致")
            out["baseline"], old = summarize(baseline)
            out["paired"] = compare(old, new)
        result = json.dumps(out, indent=2, ensure_ascii=False, allow_nan=False)
        if opts.output:
            opts.output.write_text(result+"\n", encoding="utf-8")
        print(result)
    except (OSError, KeyError, ValueError, TypeError) as exc:
        arg.error(str(exc))


if __name__ == "__main__":
    main()
