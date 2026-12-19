# Task matching tests

## Setup

- [[fbdc5abacd0a]]
- [[c0db8b8745d9]]
- [[f513bf8e93ce]]
- [[e59572c68b9f]]
- [[67f4bcd31544]]
- [[a96b9e063d47]]
- [[44b14bdb6e0b]]
- [[4684c4c7240d]]
- [[b9ad0aa57652]]
- [[55461dcb3b35]]
- [[e500ac19c967]]
- [[4287086d5075]]
- [[61e384e333fd]]
- [[cb2d120a8684]]
- [[f23d50fd702b]]
- [[cb3d3fe816d2]]
- [[d84422c6f135]]
- [[0753f81543cf]]
- [[51380a7e7f1c]]
- [[18b0e6aa8f72]]
- [[2c2276508337]]
- [[503f9dd2cc6a]]
- [[bf5c3cb6b5ba]]
- [[6ad8c41ecccd]]

## Scenarios

### S4c: The status join and the pairings matching carries

- [[fe1fc0b778c9]]
- [[545fe178edfa]]
- The one scenario that crosses both components. Parse that artifact with TaskReader, join the entries it returns onto the fixture pairings by task id, as PlanCommand does, and hand the enriched pairings to NodeMatcher with the fixture diff. — [[fe1fc0b778c9]]
- Assert the matched entry for `SCHK_HASH` carries `open`, and the pairing for `HASR_HASH` (not in the diff) reaches no list. — [[fe1fc0b778c9]], [[545fe178edfa]]
- Modify `HASR_HASH` in the diff and assert its matched entry carries `in_progress` verbatim, per the status as spelled. — [[65d168881d3f]]
- Assert the matched entry for `HTST_HASH` (spex-003) carries no status — not `closed`, not an error, simply unset — and that matching still pairs it, per an unlisted pairing's missing status. — [[545fe178edfa]], [[fe1fc0b778c9]]
