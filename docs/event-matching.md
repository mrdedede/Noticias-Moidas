# Event matching spec

Status: draft, pre-implementation.

Goal: group news articles by the real-world event they describe. Each event is one row. Each article links to its event through `article_events`.

## Scope and definitions

- **Same event:** two articles report the same specific occurrence (for example, one Copom rate decision on one date).
- **Different:** follow-ups, analysis, and opinion pieces about an event count as different events.
- Labellers must apply these definitions the same way. Any change to them requires relabelling affected pairs.

## Pipeline (deterministic, no LLM)

1. Identify each article by its canonical URL for now. A feed GUID replaces it later, once the fetcher parses GUIDs. Skip articles already stored. If an article's content hash changes, update the article row and keep its event unless the article is re-scored.
2. Store all dates in UTC. If an article has no publish date, use the fetch time and set `date_source = fetch`. Exclude `date_source = fetch` articles from replay tests.
3. Sort the batch by `published`, then by `link`.
4. For each article, load candidate events whose `last_seen` falls within the window of the article's publish date.
5. Score the article against each candidate. Attach it to the best candidate at or above the threshold. Otherwise create a new event.
6. Write the event (if new), the article, and the `article_events` row in one transaction.

A late-arriving article (older than the batch, or older than an event's `first_seen`) must still match correctly. This needs a test.

## Concurrency

SQLite is the database (`sqlc.yaml`: `engine: "sqlite"`). Postgres advisory locks are not available.

- Run the assignment step in a single writer goroutine, or wrap it in `BEGIN IMMEDIATE`.
- A cron run must not overlap a previous run.

## Event representation

- An event's features come from its **best single member** within the window. Do not use the union of members (the denominator grows with every article) or only the first article (it locks in one outlet's wording).
- Drift cap: compare only against the event's first K members or members from the last N days. K and N are tuned parameters.
- The event title is the first article's title. It is a temporary label that carries one outlet's framing. Replace it with a neutral title later.

## Scoring

Score is explicit, not plain Jaccard:

```
score = trigram_jaccard(non-weak trigrams)
      + anchor_bonus * (number of shared strong anchors)
      - veto if a number conflict exists
```

- **Trigram Jaccard** uses character trigrams from the normalised title plus first paragraph. Trigrams that are weak under the cutoff (see below) are excluded.
- **Strong anchors:** rare numbers and names. A shared alias pair counts as an anchor. Examples: "Copom" = "BC" for monetary decisions.
- **Number normalisation:** "R$ 2 bilhões" = "2 mil milhões" = 2 × 10⁹.
- **Number conflict (veto):** a conflict exists only when neither article contains the other's strong numbers of the same unit. Example: "de 14,75% para 15%" matches an article that says "15%", so it is not a conflict. An article that says "14,75%" against one that says "15%" is a conflict. A conflict vetoes the match regardless of the other score.
- Weak anchors (numbers or tokens above the document-frequency cutoff) give no bonus and no conflict.

Normalisation: lowercase, strip accents, drop stopwords. Tests must cover "econômico" = "económico" = "economico".

## Document-frequency cutoff

- A token or trigram is **weak** if it appears in more than N% of the articles in a frozen reference window (30 days).
- The reference window has a version number. Recompute it on a schedule and store the new version.
- **Cold start:** the cutoff is off until the window has a minimum number of articles. Until then, every token is neutral. Record the cutoff version on every decision, so pre-cutoff and post-cutoff decisions can be told apart.

## Labelled set

- Pairs are sampled from fixed sources with fixed quotas:
  - **Embedding neighbours** (bge-m3, run offline from the start). Use embeddings only to find candidates, never to decide labels.
  - **Hard positives:** same day, a shared strong anchor, low trigram overlap.
  - **Random pairs** from the same window.
  - **Same-topic pairs** found by a simple rule.
- Every pair stores its label, its source, and its **sampling rate**. The sampling rate is needed to reweight to real traffic.
- Size: compute the total from the expected predicted-"same" rate. For ±3 points of precision at 95% confidence, the test split needs about 200 predicted-positive pairs. That can mean 1,000+ labelled pairs in total.
- Split into a tuning set and a frozen test set. The test set is checked only at milestones. Looking at it after every change turns it into a tuning set.
- Write the sampling spec and freeze it before labelling starts.

## Evaluation

- **Pair level:** precision on predicted-"same" pairs sampled from real traffic (targets around 95%), and recall reported per source. Precision is conditional on predictions, so estimate it on a random sample of predicted-"same" pairs, not on the balanced sample.
- **Group level (replay):** run a held-out week through the full pipeline. Measure precision and recall over every pair the resulting groups imply.
- The replay can only measure pairs that have labels. Report how many implied pairs are labelled. A high score on a small labelled slice does not show that the groups are good.
- Threshold tuning is a script over the tuning split. It picks the threshold that meets the precision target.

## Versioning and traceability

Each `article_events` row stores:
- `score`
- `matcher_version`
- `cutoff_version`

Each stored label keeps its sampling rate and source. Embeddings store the model digest. A model upgrade re-embeds into a new column and is compared on the labelled set before the switch.

## Later steps (only if measured failures justify them)

1. Embeddings in the matcher (bge-m3 via Ollama, called from Go over HTTP with `net/http`). Add a hybrid score that combines embeddings with the anchor rules.
2. An LLM for the uncertain middle band between two thresholds. Store each verdict keyed by pair, model version and prompt version. The stored verdict is the answer of record.

## Dropped

- Stemming: merges wrong words.
- TF-IDF: replaced by the document-frequency cutoff.
- MinHash / LSH: the candidate set is too small to need it.

## Open items

- Check how `database/schema.sql` is applied to existing databases, then add `events`, `article_events`, and the new columns (`date_source`, `content_hash`, `matcher_version`, `cutoff_version`, `score`).
- Decide the drift cap K or N, the window length, and the cutoff percentage N. These come from tuning, not from this spec.
- Confirm the labelled-set size from the expected predicted-"same" rate.
