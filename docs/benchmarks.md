# Reproducible retrieval evaluation

This harness measures whether Slice retrieves labeled evidence sessions in its first five results. It does **not** measure whether an AI answers correctly, and it is not the official end-to-end evaluation for these benchmarks. An 85% answer-accuracy claim cannot be supported by these results.

The baseline uses the same Go BM25 index as production search. BM25 is fixed at k1=1.2 and b=0.75, with k=5 frozen before scoring. No learned embeddings, model calls, paid APIs, or outcome-based tuning are used. Python is standard-library-only.

## Scope fixed before scoring

- **LongMemEval-S cleaned:** all 500 questions considered; the 30 abstention questions are excluded from retrieval as upstream requires. The remaining questions are evaluated when their evidence IDs resolve. Each timestamped session is a candidate document.
- **LoCoMo:** all ten histories and 1,986 questions considered. Categories 1 (multi-hop), 2 (temporal), and 4 (single-hop) are eligible. Category 3 is open-domain and category 5 is adversarial/abstention, so both are excluded from this retrieval adaptation. Missing or unresolved exact evidence dialogue IDs are reported separately. Each session is a candidate, built from speaker/text and session date. Image content, annotations, summaries, and observations are not indexed.
- **ConvoMem subset:** official `user_evidence/1_evidence/batched_049.json`, 462 premixed cases at 50, 70, 100, 150, 200, and 300 conversations. Exactly one question per source case is selected using `int(SHA256("slice-convomem-v1:{case_index}"), 16) % len(evidenceItems)`. This deterministic choice was fixed before results were observed. It covers only user-stated single-evidence facts, not all six evidence categories or the complete 75,336-question benchmark. The same source question can recur at different context sizes. Each conversation is a candidate document.

ConvoMem batches contain multiple questions. Its case-level `containsEvidence` flags are **not** per-question gold labels: every conversation can be marked because each supports a different question. The adapter resolves only the selected question own evidence conversation IDs, with exact message matching as a fallback when IDs are absent.

## Metrics and leakage controls

For each query, `recall_any@5` is 1 when at least one gold session appears in the first five results; `recall_all@5` is 1 only when all gold sessions appear. Mean evidence recall is the fraction of gold sessions retrieved, averaged over questions. These are distinct metrics. A descriptive macro average gives each of the three dataset scopes equal weight; it is not an official combined score and combines full eligible LongMemEval/LoCoMo coverage with a ConvoMem subset.

The adapters explicitly allowlist dialogue text, speaker/role, and timestamps. Gold answers, `has_answer`, `answer_session_ids`, evidence annotations, generated summaries, model names, and `containsEvidence` never enter indexed text. Candidate IDs are remapped to neutral positional IDs. Gold labels remain in the scorer only. The ranker receives JSONL with `id`, `query`, `documents`, and `k`; predictions are checked for unknown/duplicate IDs and mismatched request IDs. Per-query outputs contain IDs and metrics, not questions or dialogue content.

A query returning fewer than five results is scored as returned. Cases with more than five required evidence sessions remain included: all-evidence recall may be impossible at this budget. LoCoMo sessions vary in length and the datasets differ in number of candidates, so even session-level retrieval metrics do not imply identical difficulty.

## Run

From the repository root on the Mac mini:

```sh
go build -o bin/ekb-bench ./cmd/ekb-bench
python3 -m unittest discover -s benchmarks -v
python3 benchmarks/harness.py --download --output benchmarks/results/NEW_RUN
```

Datasets default to `/Volumes/SamsungSSD1/datasets/enterprise-kb-benchmarks`. Override with `--data-dir`. The checked-in `benchmarks/datasets.json` pins exact source revisions and SHA-256 checksums; existing or downloaded files must match before use. Raw datasets remain outside Git. `--max-cases 3` is available for smoke checks, clearly labeled and excluded from macro averages. Results directories must be new to prevent accidental overwrite.

Each result directory contains `run.json` (time, binary hash, code commit, dirty state, dataset manifest), `summary.json` (denominators, exclusions, category/context counts, metrics), and per-dataset `*.predictions.jsonl` for recomputation. Report scope alongside every number. Do not claim improvement without evaluating the previous system with the same corpus and protocol.

## Official protocols and licenses

[LongMemEval authors repository](https://github.com/xiaowu0162/LongMemEval) documents 500-question end-to-end QA and its GPT-4o judge (`evaluate_qa.py`), plus separate retrieval metrics excluding 30 abstentions. [Cleaned dataset](https://huggingface.co/datasets/xiaowu0162/longmemeval-cleaned) is MIT-licensed. An official QA run requires generated hypotheses and the specified judge; local-model substitution must be disclosed.

[LoCoMo authors repository](https://github.com/snap-research/locomo) ships answer generation and [answer scoring](https://github.com/snap-research/locomo/blob/3eb6f2c585f5e1699204e3c3bdf7adc5c28cb376/task_eval/evaluation.py): token F1 for categories 2/3/4, subanswer F1 for category 1, and an abstention phrase check for category 5. Its [dataset license](https://github.com/snap-research/locomo/blob/3eb6f2c585f5e1699204e3c3bdf7adc5c28cb376/LICENSE.txt) is CC-BY-NC-4.0. Answer generation can use a local model, but this retrieval harness does not generate or score answers.

[ConvoMem authors repository](https://github.com/SalesforceAIResearch/ConvoMem) provides a Scala evaluation framework and [official data](https://huggingface.co/datasets/Salesforce/ConvoMem) including premixed cases. Its data is CC-BY-NC-4.0; the code repository license does not replace the dataset license. Full answer evaluation includes evidence-type-specific correctness judgments and multiple context sizes. This harness is an explicitly adapted retrieval-only subset.

No original benchmark score, third-party system score, or arithmetic average of other systems is evidence for Slice performance.
