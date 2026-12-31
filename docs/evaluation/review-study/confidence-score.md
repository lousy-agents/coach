# Confidence score for the review study's design decisions

Status: fixed before the first design decision of the study. The commit that adds this file is that proof.
Neither the formula nor the threshold changes to make a decision pass. A correction to either is listed in the decision log, and every earlier decision is rescored under both versions.

The score says how well a decision is supported by things that can be counted. It is not a probability that the decision is right.

## What is counted

List these before scoring a decision, in `decisions.json`:

| Input | What it is |
| --- | --- |
| `premises` | Every factual statement the decision depends on. Each is `verified: true` only with an `evidence` pointer that another person can follow: a command and its result, a file and section, or a URL that was read |
| `sources_for`, `sources_against` | Independent sources that recommend, or warn against, the chosen option for this kind of question. Two pages of one publisher on one point count once. The directive and the approved design each count as one source |
| `requirements` | Every constraint or definition in the directive that the decision touches, each marked `met` or not |
| `alternatives` | At least two other options that were considered, each with `criteria_total` and `criteria_chosen_at_least_equal`: on how many of the same listed criteria the chosen option does at least as well |

## The formula

| Component | Formula | Weight |
| --- | --- | --- |
| P, premises | verified premises ÷ all premises | 0.35 |
| S, sources | max(0, for − against) ÷ max(3, for + against) | 0.20 |
| R, requirements | requirements met ÷ requirements touched | 0.25 |
| A, alternatives | the smallest value over the alternatives of (criteria at least equal ÷ criteria total) | 0.20 |

`score = 0.35 P + 0.20 S + 0.25 R + 0.20 A`, from 0 to 1.

## The threshold

A decision is **supported** when the score is at least **0.75**, P is at least 0.60 and R is 1. Otherwise it is **low confidence**.

- R must be 1 because a decision that breaks a requirement is not the study's to take.
- P has its own floor because sources cannot make up for unchecked facts.

## What happens below the threshold

1. Gather, once, the evidence that would raise the score most, and rescore. Both scores stay in the log.
2. If it is still below, take the option that is cheapest to reverse, and log the decision as low confidence with what would settle it.

## What is scored

Decisions that shape the study: what is compared, what counts as a problem, how findings are matched, the primary metrics, the unit, the sample size, the analysis and the verdict rule. File names, formats and other routine choices are not scored.

## Known weakness

The person scoring also writes the lists, so a list can be drawn up to flatter an option. Three things limit that: every entry is public in `decisions.json`, `check-scores.sh` recomputes the scores from the lists, and the design reviewers are asked to look for missing premises, sources and alternatives.
