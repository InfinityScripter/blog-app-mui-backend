---
name: backend-review
description: Review a change of this backend before the pull request or on request. Use for "review", "check my diff", "is it safe to merge".
---

# Review

Read the whole diff and the code around it. Report only what you can prove with a file, a line and a scenario.

1. **Contract.** Compare the spec before and after. Removed or renamed keys, other statuses, `null` against absent, a new
   required request field: who breaks - the site, the news bot, teacher.dog?
2. **Access.** `x-middlewares` of each new or moved operation. Does a user see or change what belongs to another user?
   May the news bot call it?
3. **Data.** Is every write that belongs together in one transaction? Is the migration safe on production data and for the
   previous version of the service? Is there an index for a new filter?
4. **Errors.** A swallowed error, a 500 instead of a 404, internal text in an answer, personal data in a log.
5. **Concurrency.** Shared maps without a lock, goroutines without an owner, a double click that creates two rows.
6. **Simplicity.** Code that the standard library or a neighbour already has, an abstraction with one user.
7. **Deploy.** Does the service start without a new variable? Does the previous version work after the new migration?
   May the log of a failed deploy be public?
8. **Tests.** Break the changed line in your head: which test fails? If none, that is a finding.

Run `make check` and `make test-testsuite` yourself. Order findings by harm, write a suggestion for each.
