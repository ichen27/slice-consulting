# Reproducible retrieval evaluation

This harness measures whether EKB retrieves labeled evidence sessions in its first five results. It does **not** measure whether an AI answers correctly, and it is not the official end-to-end evaluation for these benchmarks. An 85% answer-accuracy claim cannot be supported by these results.

The baseline uses the same Go BM25 index as production search. BM25 is fixed at k1=1.2 and b=0.75, with k=5 frozen before scoring. No learned embeddings, model calls, paid APIs, or outcome-based tuning are used. Python is standard-library-only.

## Scope fixed before scoring

- **LongMemEval-S cleaned:** all 500 questions considered; the 30 abstention questions are excluded from retrieval as upstream requires. The remaining questions are evaluated when their evidence IDs resolve. Each timestamped session is a candidate document.
- **LoCoMo:** all ten histories and 1,986 questions considered. Categories 1 (multi-hop), 2 (temporal), and 4 (single-hop) are eligible. Category 3 is open-domain and category 5 is adversarial/abstention, so both are excluded from this retrieval adaptation. Missing or unresolved exact evidence dialogue IDs are reported separately. Each session is a candidate, built from speaker/text and session date. Image content, annotations, summaries, and observations are not indexed.
- **ConvoMem subset:** official `user_evidence/1_evidence/batched_049.json`, 462 premixed cases at 50, 70, 100, 150, 200, and 300 conversations. Exactly one question per source case is selected using `int(SHA256("slice-convomem-v1:{case_index}"), 16) % len(evidenceItems)`. This deterministic choice was fixed before results were observed. It covers only user-stated single-evidence facts, not all six evidence categories or the complete 75,336-question benchmark. The same source question can recur at different context sizes. Each conversation is a candidate document.

ConvoMem batches contain multiple questions. Its case-level `containsEvidence` flags are **not** per-question gold labels: every conversation can be marked because each supports a different question. The adapter resolves only the selected question’s own evidence conversation IDs, with exact message matching as a fallback when IDs are absent.

## Metrics and leakage controls

For each query, `recall_any@5` is 1 when at least one gold session appears in the first five results; `recall_all@5` is 1 only when all gold sessions appear. Mean evidence recall is the fraction of gold sessions retrieved, averaged over questions. These are distinct metrics. A descriptive macro average gives each of the three dataset scopes equal weight; it is not an official combined score and combines full eligible LongMemEval/LoCoMo coverage with a ConvoMem subset.

The adapters explicitly allowlist dialogue text, speaker/role, and timestamps. Gold answers, `has_answer`, `answer_session_ids`, evidence annotations, generated summaries, model names, and `containsEvidence` never enter indexed text. Candidate IDs are remapped to neutral positional IDs. Gold labels remain in the scorer only. The ranker receives JSONL with `id`, `query`, `documents`, and `k`; predictions are checked for unknown/duplicate IDs and mismatched request IDs. Per-query outputs contain IDs and metrics, not questions or dialogue content.

A query returning fewer than five results is scored as returned. Cases with more than five required evidence sessions remain included: all-evidence recall may be impossible at this budget. LoCoMo sessions vary in length and the datasets differ in number of candidates, so even session-level retrieval metrics do not imply identical difficulty.

## Run

From the repository root:

```sh
go build -o bin/ekb-bench ./cmd/ekb-bench
python3 -m unittest discover -s benchmarks -v
python3 benchmarks/harness.py --download --output benchmarks/results/NEW_RUN
```

Datasets default to ignored `.benchmark-data/` in the checkout. Override with `--data-dir` to reuse an existing cache; the measured run used `/Volumes/SamsungSSD1/datasets/enterprise-kb-benchmarks` on the Mac mini. The checked-in `benchmarks/datasets.json` pins exact source revisions and SHA-256 checksums; existing or downloaded files must match before use. Raw datasets remain outside Git. `--max-cases 3` is available for smoke checks, clearly labeled and excluded from macro averages. Results directories must be new to prevent accidental overwrite.

Each result directory contains `run.json` (time, binary hash, code commit, dirty state, dataset manifest), `summary.json` (denominators, exclusions, category/context counts, metrics), and per-dataset `*.predictions.jsonl` for recomputation. Report scope alongside every number. Do not claim improvement without evaluating the previous system with the same corpus and protocol.

## Official protocols and licenses

[LongMemEval authors repository](https://github.com/xiaowu0162/LongMemEval) documents 500-question end-to-end QA and its GPT-4o judge (`evaluate_qa.py`), plus separate retrieval metrics excluding 30 abstentions. [Cleaned dataset](https://huggingface.co/datasets/xiaowu0162/longmemeval-cleaned) is MIT-licensed. An official QA run requires generated hypotheses and the specified judge; local-model substitution must be disclosed.

[LoCoMo authors repository](https://github.com/snap-research/locomo) ships answer generation and [answer scoring](https://github.com/snap-research/locomo/blob/3eb6f2c585f5e1699204e3c3bdf7adc5c28cb376/task_eval/evaluation.py): token F1 for categories 2/3/4, subanswer F1 for category 1, and an abstention phrase check for category 5. Its [dataset license](https://github.com/snap-research/locomo/blob/3eb6f2c585f5e1699204e3c3bdf7adc5c28cb376/LICENSE.txt) is CC-BY-NC-4.0. Answer generation can use a local model, but this retrieval harness does not generate or score answers.

[ConvoMem authors repository](https://github.com/SalesforceAIResearch/ConvoMem) provides a Scala evaluation framework and [official data](https://huggingface.co/datasets/Salesforce/ConvoMem) including premixed cases. Its data is CC-BY-NC-4.0; the code repository license does not replace the dataset license. Full answer evaluation includes evidence-type-specific correctness judgments and multiple context sizes. This harness is an explicitly adapted retrieval-only subset.

No original benchmark score, third-party system score, or arithmetic average of other systems is evidence for EKB performance.

## Measured baseline: 2026-09-25 UTC

The first complete run used frozen protocol commit `2763845` and the production BM25 ranker. All selected eligible cases completed. Results are in [`benchmarks/results/2026-09-25-bm25-v1`](../benchmarks/results/2026-09-25-bm25-v1/summary.json).

| Dataset scope | Queries | Any evidence @5 | All evidence @5 |
| --- | ---: | ---: | ---: |
| LongMemEval-S eligible retrieval questions | 470 | 456 / 470 = 97.02% | 390 / 470 = 82.98% |
| LoCoMo eligible categories with resolvable evidence | 1,438 | 1,296 / 1,438 = 90.13% | 1,137 / 1,438 = 79.07% |
| ConvoMem user-facts subset, 50–300 conversations | 462 | 436 / 462 = 94.37% | 436 / 462 = 94.37% |
| Descriptive unweighted macro average | 3 dataset scopes | 93.84% | 85.47% |

The narrow supported claim is **85.47% mean all-evidence session recall@5 across these three specified dataset scopes**, including a ConvoMem subset. It is not 85% answer accuracy. No answers were generated or judged, no prior-system comparison was run, and no improvement claim follows from this baseline.

LongMemEval had 30 abstention exclusions. LoCoMo had 96 open-domain, 446 adversarial/abstention, and 6 unresolved-evidence exclusions. All 462 selected ConvoMem cases were eligible. LongMemEval candidate counts ranged from 38 to 62; LoCoMo from 19 to 32. Three LongMemEval and nine LoCoMo questions required more than five evidence sessions and remained in the denominator. Duplicate LongMemEval distractor IDs were retained as distinct positional candidates; no gold session ID was duplicated.

The repository was dirty with concurrent unrelated application work during the run; `run.json` discloses that state. The evaluation harness and production ranker had already been committed, and the exact evaluated binary SHA-256 is recorded. The persisted prediction files independently recompute both hit counts and macro averages. The dataset files remain outside Git.

### Independent leakage and denominator audit

A separate source reconstruction checked **all 2,370 scored queries** against the pinned raw files. Every indexed document matched only the allowed raw utterance/date fields, every gold session set matched the source evidence mapping, and the reconstructed query sets exactly matched the persisted prediction sets. No gold answer, label, evidence ID, or selected-question text was appended to a candidate document. Candidate selection includes the complete source history; gold information is used only for scoring.

Five samples selected with SHA-256 of `slice-audit-v1:{question_id}` were reranked from separately reconstructed source requests and exactly matched the saved results: LongMemEval `af8d2e46`, `21d02d0d`; LoCoMo `conv-47:41`, `conv-42:184`; ConvoMem `user-1-batch049:187:27`. The audit records neutral gold/ranked IDs, score arrays, request hashes, and full evidence-count histograms in [`independent-audit.json`](../benchmarks/results/2026-09-25-bm25-v1/independent-audit.json).

All multi-evidence session sets remain in the denominator. Multiple labeled dialogue turns within the same session intentionally map to one gold session because the retrieval unit is a session; no distinct gold session is dropped. The 12 duplicated distractor occurrences in eligible LongMemEval rows remain present. The 13th duplicate occurrence is in an excluded abstention row.

The six LoCoMo exclusions are exact unresolved source dialogue IDs, listed in the audit. They include malformed IDs such as a semicolon-joined pair, an extra colon, and a zero-padded turn. The v1 adapter does not silently repair these annotations. This exclusion rule was applied before the full run and is part of the reported scope.
