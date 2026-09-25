"""Label-isolated, adapted session retrieval evaluation (not official QA)."""
import argparse
from collections import Counter
import datetime
import hashlib
import json
import pathlib
import re
import subprocess
import time
import urllib.request

HERE = pathlib.Path(__file__).resolve().parent


def digest(path):
    h = hashlib.sha256()
    with open(path, "rb") as f:
        for block in iter(lambda: f.read(1024 * 1024), b""):
            h.update(block)
    return h.hexdigest()


def messages(turns, role="speaker", content="text"):
    return "\n".join(str(t.get(role, "")) + ": " + str(t.get(content, "")) for t in turns)


def make_case(case_id, query, documents, gold, category, **metadata):
    return dict(id=case_id, query=query, documents=documents, gold=sorted(set(gold)), category=str(category), **metadata)


def longmem(rows):
    cases, excluded = [], Counter()
    for row in rows:
        if row["question_id"].endswith("_abs"):
            excluded["abstention"] += 1; continue
        ids, sessions, dates = row["haystack_session_ids"], row["haystack_sessions"], row["haystack_dates"]
        if len(ids) != len(sessions) or len(ids) != len(dates):
            raise ValueError("Invalid LongMemEval session alignment")
        remap = {v: f"d{i:05d}" for i, v in enumerate(ids)}
        gold = row["answer_session_ids"]
        if any(ids.count(g) > 1 for g in gold):
            raise ValueError("Ambiguous duplicated gold session ID")
        if not gold or not all(g in remap for g in gold):
            excluded["missing_or_unresolved_evidence"] += 1; continue
        docs = [{"id": f"d{i:05d}", "text": str(date) + "\n" + messages(turns, "role", "content")} for i, (date, turns) in enumerate(zip(dates, sessions))]
        cases.append(make_case(row["question_id"], row["question"], docs, [remap[g] for g in gold], row["question_type"]))
    return cases, dict(excluded)


def locomo(rows):
    cases, excluded = [], Counter()
    for row in rows:
        convo = row["conversation"]
        keys = sorted((k for k in convo if re.fullmatch(r"session_\d+", k)), key=lambda k: int(k.split("_")[1]))
        docs, turn_to_doc = [], {}
        for i, key in enumerate(keys):
            doc_id = f"d{i:05d}"
            docs.append({"id": doc_id, "text": str(convo.get(key + "_date_time", "")) + "\n" + messages(convo[key])})
            for turn in convo[key]:
                turn_to_doc[turn["dia_id"]] = doc_id
        for qi, q in enumerate(row["qa"]):
            category = q["category"]
            if category in (3, 5):
                excluded[{3: "open_domain", 5: "adversarial_abstention"}[category]] += 1; continue
            if category not in (1, 2, 4):
                raise ValueError("Unexpected LoCoMo category")
            evidence = q["evidence"]
            if not evidence:
                excluded["missing_evidence"] += 1; continue
            if not all(e in turn_to_doc for e in evidence):
                excluded["unresolved_evidence"] += 1; continue
            cases.append(make_case(str(row["sample_id"]) + ":" + str(qi), q["question"], docs, [turn_to_doc[e] for e in evidence], category))
    return cases, dict(excluded)


def convo_selection(index, n):
    return int(hashlib.sha256(f"slice-convomem-v1:{index}".encode()).hexdigest(), 16) % n


def convomem(rows):
    cases, excluded = [], Counter()
    for ci, row in enumerate(rows):
        if row["contextSize"] < 50:
            excluded["context_below_50"] += 1; continue
        items = row["evidenceItems"]
        if not items:
            excluded["no_questions"] += 1; continue
        qi = convo_selection(ci, len(items)); q = items[qi]
        candidates = row["conversations"]
        docs = [{"id": f"d{i:05d}", "text": messages(c["messages"])} for i, c in enumerate(candidates)]
        by_id = {c["id"]: i for i, c in enumerate(candidates) if c.get("id")}
        # Use per-question evidence conversations; containsEvidence is case-wide,
        # and may be true for every candidate in a batched test case.
        gold = []
        for evidence in q["conversations"]:
            i = by_id.get(evidence.get("id"))
            if i is None:
                hits = [j for j, c in enumerate(candidates) if c["messages"] == evidence["messages"]]
                if len(hits) != 1: break
                i = hits[0]
            gold.append(f"d{i:05d}")
        if not gold or len(gold) != len(q["conversations"]):
            excluded["unresolved_evidence"] += 1; continue
        cases.append(make_case(f"user-1-batch049:{ci}:{qi}", q["question"], docs, gold, "user_evidence/1_evidence", context_size=row["contextSize"], source_case_index=ci, source_question_index=qi))
    return cases, dict(excluded)


def request(case, k):
    # Explicit allowlist: gold fields, source IDs and metadata never reach ranker.
    return {"id": case["id"], "query": case["query"], "documents": case["documents"], "k": k}


def score(ranked, gold):
    found = len(set(ranked) & set(gold))
    if not gold: raise ValueError("Cannot score without evidence")
    return {"recall_any": int(found > 0), "recall_all": int(found == len(set(gold))), "evidence_recall": found / len(set(gold))}


def validate_prediction(req, pred):
    ranked = pred.get("ranked_ids", [])
    valid = {d["id"] for d in req["documents"]}
    if pred.get("id") != req["id"] or len(ranked) != len(set(ranked)) or len(ranked) > req["k"] or not set(ranked) <= valid:
        raise ValueError("Invalid ranker response")


def load_data(directory, spec, fetch=False):
    path = directory / spec["filename"]
    if not path.exists():
        if not fetch: raise FileNotFoundError(f"{path}: run with --download")
        directory.mkdir(parents=True, exist_ok=True)
        temp = path.with_suffix(".download")
        urllib.request.urlretrieve(spec["url"], temp)
        if digest(temp) != spec["sha256"]: raise ValueError("Downloaded data hash mismatch")
        temp.replace(path)
    if digest(path) != spec["sha256"]: raise ValueError(f"Dataset hash mismatch: {path}")
    with path.open() as f: return json.load(f)


def run(args):
    manifest = json.loads((HERE / "datasets.json").read_text())
    binary = pathlib.Path(args.binary).resolve()
    output = pathlib.Path(args.output); output.mkdir(parents=True, exist_ok=False)
    run_meta = {"kind": "adapted_session_retrieval", "official_qa": False, "k": args.k, "smoke": args.max_cases is not None, "ranker_sha256": digest(binary), "started_utc": datetime.datetime.now(datetime.timezone.utc).isoformat(), "dataset_manifest": manifest, "git_commit": subprocess.check_output(["git", "rev-parse", "HEAD"], text=True).strip(), "git_dirty": bool(subprocess.check_output(["git", "status", "--porcelain"], text=True).strip())}
    (output / "run.json").write_text(json.dumps(run_meta, indent=2) + "\n")
    summary = {}
    for name in args.datasets:
        rows = load_data(pathlib.Path(args.data_dir), manifest[name], args.download)
        cases, exclusions = {"longmemeval": longmem, "locomo": locomo, "convomem": convomem}[name](rows)
        del rows
        eligible = len(cases)
        if args.max_cases is not None: cases = cases[:args.max_cases]
        counts, context_counts, totals = Counter(), Counter(), Counter()
        proc = subprocess.Popen([str(binary)], stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True, bufsize=1)
        started = time.monotonic()
        try:
            with (output / (name + ".predictions.jsonl")).open("w") as f:
                for i, case in enumerate(cases):
                    req = request(case, args.k)
                    proc.stdin.write(json.dumps(req, ensure_ascii=False) + "\n"); proc.stdin.flush()
                    line = proc.stdout.readline()
                    if not line: raise RuntimeError("Ranker exited before response")
                    pred = json.loads(line); validate_prediction(req, pred)
                    metrics = score(pred.get("ranked_ids", []), case["gold"])
                    result = {k: v for k, v in case.items() if k not in ("query", "documents")}
                    result.update(ranked_ids=pred.get("ranked_ids", []), scores=pred.get("scores", []), candidate_count=len(case["documents"]), **metrics)
                    f.write(json.dumps(result) + "\n")
                    totals.update(metrics); counts[case["category"]] += 1
                    if "context_size" in case: context_counts[case["context_size"]] += 1
                    if (i + 1) % 100 == 0: print(name, i + 1, "/", len(cases), flush=True)
        finally:
            proc.stdin.close(); proc.stdout.close()
            if proc.wait(timeout=30): raise RuntimeError("Ranker failed")
        n = len(cases)
        if n == 0: raise ValueError("No eligible evaluation cases")
        summary[name] = {"evaluated": n, "eligible": eligible, "excluded": exclusions, "categories": dict(counts), "context_sizes": dict(context_counts), "recall_any_at_5": totals["recall_any"] / n, "recall_all_at_5": totals["recall_all"] / n, "mean_evidence_recall_at_5": totals["evidence_recall"] / n, "any_hits": totals["recall_any"], "all_hits": totals["recall_all"], "seconds": round(time.monotonic() - started, 3), "scope": manifest[name]["scope"]}
        print(name, json.dumps(summary[name]), flush=True)
        (output / "summary.json").write_text(json.dumps({"datasets": summary}, indent=2) + "\n")
        del cases
    report = {"datasets": summary, "k": args.k, "official_qa": False, "smoke": args.max_cases is not None, "description": "Adapted session retrieval; ConvoMem subset; not answer accuracy or an official combined benchmark."}
    if set(summary) == set(manifest) and args.max_cases is None:
        report["descriptive_macro_recall_any_at_5"] = sum(s["recall_any_at_5"] for s in summary.values()) / 3
        report["descriptive_macro_recall_all_at_5"] = sum(s["recall_all_at_5"] for s in summary.values()) / 3
    (output / "summary.json").write_text(json.dumps(report, indent=2) + "\n")


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("--data-dir", default="/Volumes/SamsungSSD1/datasets/enterprise-kb-benchmarks")
    p.add_argument("--binary", default="bin/ekb-bench")
    p.add_argument("--datasets", nargs="+", choices=["longmemeval", "locomo", "convomem"], default=["longmemeval", "locomo", "convomem"])
    p.add_argument("--output", required=True)
    p.add_argument("--download", action="store_true")
    p.add_argument("--max-cases", type=int)
    p.add_argument("--k", type=int, choices=[5], default=5)
    args = p.parse_args()
    if args.max_cases is not None and args.max_cases <= 0: p.error("--max-cases must be positive")
    run(args)

if __name__ == "__main__": main()
