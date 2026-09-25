# Ranked retrieval design

Synthetic reference · Search architecture

## Goal

Return relevant source passages for a developer question without requiring an external model or embedding service.

## Ranking

Lexical retrieval compares query terms against document terms. BM25 balances term frequency, rarity across the corpus, and document length. This makes a focused rollback runbook a better match for a deployment rollback query than a long document that mentions deployment once.

## Evaluate with evidence

Use a fixed corpus, explicit relevant-document labels, and held-out queries. Report ranking quality separately from execution latency. A small synthetic benchmark demonstrates reproducibility; it does not establish performance on an enterprise corpus.

## Result contract

Return the source path, a readable snippet, a line reference, and a ranking score. The score is useful for ordering this query; it is not a probability that an answer is correct.
