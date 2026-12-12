# Recovery resume overflow-tier adoption

`cmd/goobers` owns the `recovery-resume` command entry point (`prepareClaimedRecovery`)
and the instance-layout orchestration (`importRecoveryObjects` and
`readRecoveryEntryWithTier`) that binds `instance.Layout`, `instance.Config`,
`worktree.Manager`, and `internal/recovery`. Extending `prepareClaimedRecovery`
to load overflow-tier records and iterate all `layout.WorkcopiesDirs()` roots
adds 10 command-layer wiring lines so `recovery-resume` handles bundle-less
overflow records consistently with `recovery restore` and `recovery show`.

Reusable snapshot parsing, repository identity checks (`sameRecoveryRepository`
using `--git-common-dir` for linked worktrees), and object import remain in
`internal/recovery`. No new CLI flags, subcommands, or storage formats are
introduced.
