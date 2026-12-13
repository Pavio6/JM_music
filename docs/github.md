# GitHub handoff

Repository: [Pavio6/JM_music](https://github.com/Pavio6/JM_music). The integration target is `refactor/go-react`. `main` contains the M0–M2 development preview from [PR #29](https://github.com/Pavio6/JM_music/pull/29), not a production cutover. The exception recorded in #28 does not authorize subsequent merges. The legacy branch `legacy/java-vue` and tag `legacy-java-vue` point to `e57d125`.

## Review queue

Review the M3–M5 stack in order: #48 → #50 → #52 → #54 → #56 → #58 → #60 → #62 → #64 → #66 → #68 → #70 → #72 → #74 → the responsive regression change for #75. See the [coverage record](milestones.md). Each branch is based on the one above it, so its diff covers just one issue. After its parent lands, retarget the child to `refactor/go-react`, check the diff and rerun CI. Never merge a child into an unmerged feature branch. Preserve parent commits when merging or restack the descendants before proceeding.

## Historical M0–M2 integration (PRs #21–#27)

| Issue | Branch | Review focus |
|---|---|---|
| [#17](https://github.com/Pavio6/JM_music/issues/17) | `ci/17-issue-and-build-checks` | Issue linkage, least privilege, dependency review and CI routing |
| [#14](https://github.com/Pavio6/JM_music/issues/14) | `docs/14-legacy-migration-baseline` | Legacy inventory, migration gates and six UI previews |
| [#15](https://github.com/Pavio6/JM_music/issues/15) | `ref/15-local-music-workspace` | Replacement workspace, migration, storage and contract generation |
| [#16](https://github.com/Pavio6/JM_music/issues/16) | `feat/16-isolated-site-sessions` | Role-specific sessions, shared login and expiry |
| [#18](https://github.com/Pavio6/JM_music/issues/18) | `feat/18-private-media-publication` | Publishing, ownership, server-side authorization, grants and queue writes |
| [#19](https://github.com/Pavio6/JM_music/issues/19) | `feat/19-studio-track-publishing` | Studio, file selection, preview and release |
| [#20](https://github.com/Pavio6/JM_music/issues/20) | `feat/20-listener-playback-queue` | Playback continuity, queue restore and cross-app Chromium verification |

## Controls and verification

- Each PR must have exactly one `Issue: #N` line, an open issue, one type, one priority, one status and at least one area. Verify the association again after label changes. Retest the merged commit before closing the issue. Keep legacy Dependabot updates separate from the rebuild.
- Solo mode ([plan §13.7](../GO_REACT_REBUILD_PLAN.md)): require explicit maintainer risk acceptance for the named PR or stack. Record `Self-review only`, reviewed SHA, fixes, regression evidence, remaining risks and rollback. Include authorization boundaries and failure cases for sensitive changes. Restore non-author approval when a qualified reviewer is available. Never claim self-approval or bypass rulesets.
- Check `ci-gate`, applicable CodeQL, dependency scans and regression results on the current base. Keep intermediate stack commits off `main`; merge only the complete, verified tree including all corrective PRs via a separate release issue and PR. Stop on unexpected changes, failed checks or unresolved blockers.
- Templates, scheduled jobs and Dependabot configuration depend on the default branch. Do not switch the default branch just to activate them. GitHub repository settings are independent of YAML files. Check the live rules before merging.
- Leave production secrets and deployment disabled for this local milestone. Preserve the final SHA, evidence, review decision and follow-up in the corresponding issue. Draft PRs and screenshots are not a release approval.
