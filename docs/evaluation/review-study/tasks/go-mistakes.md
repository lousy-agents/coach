# Real mistakes that the Go tasks are modeled on

The first eight Go tasks were modeled on Coach's own code, and their planted problems followed the examples in Coach's rule documentation. Both favor Coach. They are replaced: new programs, with problems modeled on mistakes that were made and fixed in public Go projects with no tie to Coach. The owner asked for this on 1 January 2027: representative examples of public mistakes, and everything that the study uses kept in this repository.

This page first fixes how the mistakes are chosen. It was committed before any mistake was looked at. (An earlier plan, to adapt whole commits of outside projects, was dropped before anything was built. It is in Git's history, up to `2beac787`.)

## Where they come from

The main source is [GoBug](https://github.com/ecylmz/go-bug-collector) (CC BY 4.0) at `46b5d7d793a2dc311f51ba72bb836234f41588a4`: pull requests that the maintainers of 16 Go projects labeled as bug fixes, in `commit_data/*/bug_prs.json.gz`. None of the 16 belongs to Coach's owner. Before this rule was written, only the names of the projects, the number of pull requests and the names of the fields were read.

## The sample

1. In each project, merged pull requests are ordered by the SHA-256 of `go-mistakes-1:` and the pull request's address.
2. A pull request qualifies if it changes 2 to 120 lines, added and removed together, in one to four Go files that are not tests, generated or vendored.
3. The first eight that qualify in each project are read: title, text and diff. That is up to 128.
4. Each gets one kind from the list below, or `other`, or `unclear`. The kind is that of the mistake that was fixed, whatever its shape.
5. The share of each kind in this sample is reported as how common it seems. It says nothing exact: maintainers label few design problems as bugs.

## The kinds and how many are needed

The numbers keep the counts of the tasks that are replaced: 28 problems in `go-01` to `go-07`, and four to replant in `go-09` to `go-11`.

| Kind | Needed |
| --- | --- |
| `cognitive_complexity` | 6 |
| `parameter_mutation` | 5 |
| `check_then_act`, on files | 3 |
| `forbidden_import` | 3 |
| `skipped_layer` | 1 |
| `wrong_boundary_condition_or_argument` | 3 |
| `dropped_error` | 3 |
| `missing_validation_or_permission` | 3 |
| `shared_state_or_missing_await` | 3 |
| `unreleased_resource` | 2 |

For each kind, the first confirmed entries in the order of their hash are taken, from different projects as long as there are any. An entry is refused only if the diff doesn't show the mistake, if it can't be written in a small program that uses only the standard library, or if it repeats the shape of one already taken. Every refusal is listed with its reason.

## When the sample has too few

Bug labels seldom name design problems. So the missing entries come from a search by words, in this order, with the hits again in the order of their hash:

1. titles and texts of all pull requests in GoBug;
2. commit messages of the 16 GoBug projects, and of the unrelated public projects that the dropped plan had listed.

| Kind | Words |
| --- | --- |
| `cognitive_complexity` | `cognitive complexity`, `gocognit`, `gocyclo`, `cyclomatic`, `reduce complexity`, `reduce nesting` |
| `parameter_mutation` | `mutat`, `modifies the input`, `modify the input`, `caller's slice`, `caller's map`, `defensive copy`, `aliasing` |
| `check_then_act` | `toctou`, `time-of-check`, `o_excl`, `race` together with `file` and `exist` or `stat` |
| `forbidden_import` | `depguard`, `should not import`, `must not import`, `shouldn't import`, `remove import of`, `layering` |
| `skipped_layer` | `service layer`, `bypass` together with `service`, `move` together with `to service` |
| others | the kind's own words, if the sample has too few |

## What is not a reason

No entry is taken or refused because of what Coach would find. Coach is not run on any entry, program or task. The agent that makes this list knows the study's problem classes and some of Coach's results on the old tasks, so it follows the order above and writes down what it refuses.

No code is copied. An entry says in words what went wrong.

## The result

Read on 1 January 2027, from the diffs, titles and texts. Nothing was built or run.

### How common each kind was

126 pull requests were read: eight for each of 15 projects and six for rclone. The commit of a pull request was looked up by its number in the history of the default branch. Where that failed (mostly fixes that were merged to a release branch), the next one in the order was taken: 927 in traefik, 81 in rclone, 37 in influxdb and 23 in compose.

| Kind | Read | Share |
| --- | --- | --- |
| `wrong_boundary_condition_or_argument` | 31 | 25% |
| `missing_validation_or_permission` | 14 | 11% |
| `shared_state_or_missing_await` | 8 | 6% |
| `dropped_error` | 4 | 3% |
| `unreleased_resource` | 2 | 2% |
| `check_then_act` | 1 | 1% |
| `cognitive_complexity` | 0 | 0% |
| `parameter_mutation` | 0 | 0% |
| `forbidden_import` | 0 | 0% |
| `skipped_layer` | 0 | 0% |
| other | 61 | 48% |
| unclear | 5 | 4% |

One reader gave the kinds, so a second reader would move some between the first two rows and `other`. Most of `other` is missing or changed behavior, outside services and settings. `unclear` is where the commit with that number belongs to another change, because the project moved or renumbered its history.

**What this says about the study.** The five outside kinds are what maintainers fix as bugs: 59 of 126. The five inside kinds, those that Coach has rules for, are almost absent from bug labels: 1 of 126. They turn up as clean-up work, in commit messages. So a study with as many inside problems as outside ones gives Coach's kinds far more weight than bug fixes do. The report has to say so.

<details>
<summary>The kind of each pull request</summary>

- **wrong_boundary_condition_or_argument**: [gitea 20996](https://github.com/go-gitea/gitea/pull/20996), [kubernetes 103573](https://github.com/kubernetes/kubernetes/pull/103573), [gitea 3560](https://github.com/go-gitea/gitea/pull/3560), [kubernetes 86685](https://github.com/kubernetes/kubernetes/pull/86685), [terraform 14685](https://github.com/hashicorp/terraform/pull/14685), [terraform 17561](https://github.com/hashicorp/terraform/pull/17561), [packer 4643](https://github.com/hashicorp/packer/pull/4643), [minio 13933](https://github.com/minio/minio/pull/13933), [caddy 5596](https://github.com/caddyserver/caddy/pull/5596), [packer 7137](https://github.com/hashicorp/packer/pull/7137), [packer 9342](https://github.com/hashicorp/packer/pull/9342), [caddy 5229](https://github.com/caddyserver/caddy/pull/5229), [nomad 10286](https://github.com/hashicorp/nomad/pull/10286), [gin 1919](https://github.com/gin-gonic/gin/pull/1919), [caddy 4506](https://github.com/caddyserver/caddy/pull/4506), [influxdb 21696](https://github.com/influxdata/influxdb/pull/21696), [vault 25080](https://github.com/hashicorp/vault/pull/25080), [influxdb 9403](https://github.com/influxdata/influxdb/pull/9403), [vault 17334](https://github.com/hashicorp/vault/pull/17334), [consul 19095](https://github.com/hashicorp/consul/pull/19095), [vault 9258](https://github.com/hashicorp/vault/pull/9258), [rclone 5092](https://github.com/rclone/rclone/pull/5092), [rclone 5665](https://github.com/rclone/rclone/pull/5665), [influxdb 14262](https://github.com/influxdata/influxdb/pull/14262), [gin 4003](https://github.com/gin-gonic/gin/pull/4003), [consul 2635](https://github.com/hashicorp/consul/pull/2635), [compose 10623](https://github.com/docker/compose/pull/10623), [traefik 855](https://github.com/traefik/traefik/pull/855), [traefik 320](https://github.com/traefik/traefik/pull/320), [traefik 908](https://github.com/traefik/traefik/pull/908), [rclone 5875](https://github.com/rclone/rclone/pull/5875)
- **missing_validation_or_permission**: [kubernetes 128352](https://github.com/kubernetes/kubernetes/pull/128352), [grafana 71656](https://github.com/grafana/grafana/pull/71656), [nomad 14397](https://github.com/hashicorp/nomad/pull/14397), [terraform 7308](https://github.com/hashicorp/terraform/pull/7308), [terraform 9584](https://github.com/hashicorp/terraform/pull/9584), [gitea 10767](https://github.com/go-gitea/gitea/pull/10767), [caddy 4614](https://github.com/caddyserver/caddy/pull/4614), [vault 22753](https://github.com/hashicorp/vault/pull/22753), [consul 11263](https://github.com/hashicorp/consul/pull/11263), [nomad 10154](https://github.com/hashicorp/nomad/pull/10154), [nomad 16316](https://github.com/hashicorp/nomad/pull/16316), [nomad 16018](https://github.com/hashicorp/nomad/pull/16018), [gin 1638](https://github.com/gin-gonic/gin/pull/1638), [gin 3500](https://github.com/gin-gonic/gin/pull/3500)
- **shared_state_or_missing_await**: [gitea 16490](https://github.com/go-gitea/gitea/pull/16490), [grafana 88881](https://github.com/grafana/grafana/pull/88881), [fiber 1226](https://github.com/gofiber/fiber/pull/1226), [fiber 2063](https://github.com/gofiber/fiber/pull/2063), [minio 15770](https://github.com/minio/minio/pull/15770), [caddy 6175](https://github.com/caddyserver/caddy/pull/6175), [fiber 2153](https://github.com/gofiber/fiber/pull/2153), [influxdb 10423](https://github.com/influxdata/influxdb/pull/10423)
- **dropped_error**: [grafana 20409](https://github.com/grafana/grafana/pull/20409), [vault 19624](https://github.com/hashicorp/vault/pull/19624), [gin 1350](https://github.com/gin-gonic/gin/pull/1350), [consul 7697](https://github.com/hashicorp/consul/pull/7697)
- **unreleased_resource**: [gitea 15876](https://github.com/go-gitea/gitea/pull/15876), [minio 15036](https://github.com/minio/minio/pull/15036)
- **check_then_act**: [rclone 5297](https://github.com/rclone/rclone/pull/5297)
- **other**: [terraform 4825](https://github.com/hashicorp/terraform/pull/4825), [grafana 90075](https://github.com/grafana/grafana/pull/90075), [grafana 84349](https://github.com/grafana/grafana/pull/84349), [minio 18243](https://github.com/minio/minio/pull/18243), [kubernetes 58302](https://github.com/kubernetes/kubernetes/pull/58302), [gitea 17993](https://github.com/go-gitea/gitea/pull/17993), [kubernetes 71318](https://github.com/kubernetes/kubernetes/pull/71318), [kubernetes 84727](https://github.com/kubernetes/kubernetes/pull/84727), [gitea 21764](https://github.com/go-gitea/gitea/pull/21764), [kubernetes 107686](https://github.com/kubernetes/kubernetes/pull/107686), [grafana 75163](https://github.com/grafana/grafana/pull/75163), [kubernetes 65424](https://github.com/kubernetes/kubernetes/pull/65424), [gitea 20035](https://github.com/go-gitea/gitea/pull/20035), [packer 10155](https://github.com/hashicorp/packer/pull/10155), [grafana 23731](https://github.com/grafana/grafana/pull/23731), [terraform 4542](https://github.com/hashicorp/terraform/pull/4542), [vault 17577](https://github.com/hashicorp/vault/pull/17577), [terraform 12663](https://github.com/hashicorp/terraform/pull/12663), [grafana 16848](https://github.com/grafana/grafana/pull/16848), [terraform 13766](https://github.com/hashicorp/terraform/pull/13766), [minio 15679](https://github.com/minio/minio/pull/15679), [minio 18160](https://github.com/minio/minio/pull/18160), [minio 16050](https://github.com/minio/minio/pull/16050), [minio 18244](https://github.com/minio/minio/pull/18244), [packer 5042](https://github.com/hashicorp/packer/pull/5042), [packer 6033](https://github.com/hashicorp/packer/pull/6033), [fiber 3457](https://github.com/gofiber/fiber/pull/3457), [nomad 12738](https://github.com/hashicorp/nomad/pull/12738), [packer 3609](https://github.com/hashicorp/packer/pull/3609), [nomad 10868](https://github.com/hashicorp/nomad/pull/10868), [fiber 2477](https://github.com/gofiber/fiber/pull/2477), [packer 6962](https://github.com/hashicorp/packer/pull/6962), [influxdb 9401](https://github.com/influxdata/influxdb/pull/9401), [compose 10870](https://github.com/docker/compose/pull/10870), [nomad 8851](https://github.com/hashicorp/nomad/pull/8851), [influxdb 22391](https://github.com/influxdata/influxdb/pull/22391), [caddy 4585](https://github.com/caddyserver/caddy/pull/4585), [caddy 3653](https://github.com/caddyserver/caddy/pull/3653), [vault 27589](https://github.com/hashicorp/vault/pull/27589), [caddy 5663](https://github.com/caddyserver/caddy/pull/5663), [fiber 1943](https://github.com/gofiber/fiber/pull/1943), [consul 9487](https://github.com/hashicorp/consul/pull/9487), [fiber 3055](https://github.com/gofiber/fiber/pull/3055), [gin 3987](https://github.com/gin-gonic/gin/pull/3987), [fiber 2137](https://github.com/gofiber/fiber/pull/2137), [traefik 1581](https://github.com/traefik/traefik/pull/1581), [consul 6948](https://github.com/hashicorp/consul/pull/6948), [gin 4047](https://github.com/gin-gonic/gin/pull/4047), [gin 1463](https://github.com/gin-gonic/gin/pull/1463), [influxdb 9586](https://github.com/influxdata/influxdb/pull/9586), [consul 9772](https://github.com/hashicorp/consul/pull/9772), [influxdb 10539](https://github.com/influxdata/influxdb/pull/10539), [compose 11765](https://github.com/docker/compose/pull/11765), [compose 10031](https://github.com/docker/compose/pull/10031), [consul 10188](https://github.com/hashicorp/consul/pull/10188), [traefik 1523](https://github.com/traefik/traefik/pull/1523), [traefik 1585](https://github.com/traefik/traefik/pull/1585), [traefik 1601](https://github.com/traefik/traefik/pull/1601), [traefik 1577](https://github.com/traefik/traefik/pull/1577), [rclone 5219](https://github.com/rclone/rclone/pull/5219), [rclone 5351](https://github.com/rclone/rclone/pull/5351)
- **unclear**: [vault 10877](https://github.com/hashicorp/vault/pull/10877), [compose 699](https://github.com/docker/compose/pull/699), [compose 1446](https://github.com/docker/compose/pull/1446), [compose 1965](https://github.com/docker/compose/pull/1965), [compose 1897](https://github.com/docker/compose/pull/1897)

</details>

### The entries

Each says what was wrong, in our own words. "Seen" is how the entry was found: in the sample, by the words in GoBug's pull requests, or by the words in commit messages.

| ID | Kind | Project and change | Seen | What was wrong |
| --- | --- | --- | --- | --- |
| M01 | `cognitive_complexity` | grafana [`a53560aa`](https://github.com/grafana/grafana/commit/a53560aa4e3efe8c2bb880819bf72a7dab34e2e8) | commits | One validation function checked every setting. New rules on which options each type of repository allows were written straight into it, as nested cases, until it went over the limit |
| M02 | `cognitive_complexity` | compose [`599e4b24`](https://github.com/docker/compose/commit/599e4b242a851d61bfe5cb8100329e93ff06417d) | commits | A loader looks in its cache first. All the work for a miss (make the folder, check the type, loop over the parts, fetch and write each) sat inside that one `if` |
| M03 | `cognitive_complexity` | consul [`6468e3e0`](https://github.com/hashicorp/consul/commit/6468e3e09cd8dcb307480f52fd05b61da55ff146) | commits | A loop that brings entries up to date wrapped each step in another `if` (right type, has a value, has a setting, setting changed), and the change came at the deepest level |
| M04 | `cognitive_complexity` | WireRift [`a08bf37e`](https://github.com/WireRift/WireRift/commit/a08bf37e9ad6a8b20f70677af24ce4409f41a0fb) | commits | The function that starts the program also decided where the first token comes from and loaded the token file, with its own error path for each step |
| M05 | `cognitive_complexity` | gin [`34ce2104`](https://github.com/gin-gonic/gin/commit/34ce2104cad324f444943c528746bf6d23643cd3) | commits | Conditions that belong together were nested `if`s, one inside the other, where one condition would do |
| M06 | `cognitive_complexity` | gpdf [`392db9f9`](https://github.com/gpdf-dev/gpdf/commit/392db9f91c23775d2a5e5eed985b98993c883cad) | commits | A function that builds a table worked out the style of every header cell and body cell inside its loops, one optional setting after the other |
| M07 | `parameter_mutation` | kubernetes [PR 117254](https://github.com/kubernetes/kubernetes/pull/117254) | GoBug | A getter took a list of pointers from a cache and filled in the current status on those objects, so the cache changed for everyone |
| M08 | `parameter_mutation` | traefik [PR 9241](https://github.com/traefik/traefik/pull/9241) | GoBug | A `With` method appended to the slice it was called on and returned the result. With room left in the array behind it, two results wrote over each other |
| M09 | `parameter_mutation` | caddy [PR 5786](https://github.com/caddyserver/caddy/pull/5786) | GoBug | Log filters replaced the elements of the list they were given. The list was the request's real header values, so hiding a value in the log changed the request |
| M10 | `parameter_mutation` | nomad [PR 23785](https://github.com/hashicorp/nomad/pull/23785) | GoBug | A constructor wrote the parsed and changed address back into the caller's settings. A second client from the same settings went to the wrong place |
| M11 | `parameter_mutation` | rclone [PR 7690](https://github.com/rclone/rclone/pull/7690) | GoBug | A copy stored the source's own object under the new name. A later change of the copy's time changed the source too |
| M12 | `check_then_act` | rclone [PR 5297](https://github.com/rclone/rclone/pull/5297) | sample | A listing read the names in a folder and then asked for each file's details. A file removed in between counted as a failure |
| M13 | `check_then_act` | kubernetes [PR 89160](https://github.com/kubernetes/kubernetes/pull/89160) | GoBug | A cleaner looked whether the file behind a link exists, and removed the link if not. Log rotation moves that file away for a moment, so links that were in use went missing |
| M14 | `check_then_act` | kanzi-go [`00e3196b`](https://github.com/flanglet/kanzi-go/commit/00e3196b8fcab240a3f20697fbb80a84104ebea5) | commits | Before writing, a tool tried to open the output to see whether it exists, and then created it. A file made in between was overwritten without the force option |
| M15 | `forbidden_import` | kubernetes [PR 88862](https://github.com/kubernetes/kubernetes/pull/88862) | GoBug | Code of a library that is published on its own imported types of the main application that uses it |
| M16 | `forbidden_import` | grafana [`7351fcf8`](https://github.com/grafana/grafana/commit/7351fcf8371b9325e8963228a6302ce2226aef96) | commits | A plugin that should stand alone imported the application's general helper package for one small address function, and its command line's logger |
| M17 | `forbidden_import` | kubernetes [`dd0cee48`](https://github.com/kubernetes/kubernetes/commit/dd0cee4895580c40f2ef7ab9d822757424d9bf09) | commits | A separate small program imported a large framework, made for another use, for one short function |
| M18 | `skipped_layer` | gitea [PR 30225](https://github.com/go-gitea/gitea/pull/30225) | GoBug | Code that reports a job's state wrote through the data model. The service that everything else uses does more than write, and that part was skipped |
| M19 | `wrong_boundary_condition_or_argument` | gitea [PR 20996](https://github.com/go-gitea/gitea/pull/20996) | sample | Two calls of a search left out its sort option, so the items came back in the default order and not in the one the user had set |
| M20 | `wrong_boundary_condition_or_argument` | kubernetes [PR 103573](https://github.com/kubernetes/kubernetes/pull/103573) | sample | A merge of two lists kept using indexes into a list whose length it had changed. With more than one replacement an index was past the end |
| M21 | `wrong_boundary_condition_or_argument` | terraform [PR 14685](https://github.com/hashicorp/terraform/pull/14685) | sample | One of many clients was made with the session for a fixed region, and not with the one for the region that the user chose |
| M22 | `dropped_error` | grafana [PR 20409](https://github.com/grafana/grafana/pull/20409) | sample | When the server could not open its port it logged a normal shutdown and returned nil, so the program went on as if it served |
| M23 | `dropped_error` | vault [PR 19624](https://github.com/hashicorp/vault/pull/19624) | sample | Errors were turned into new ones with only their text, or none of it. A caller that looks for one special cause, to pass the work on, no longer found it |
| M24 | `dropped_error` | gin [PR 1350](https://github.com/gin-gonic/gin/pull/1350) | sample | A setter set the value only if parsing worked and then always returned nil, so a bad value was accepted in silence |
| M25 | `missing_validation_or_permission` | kubernetes [PR 128352](https://github.com/kubernetes/kubernetes/pull/128352) | sample | One half of a `local:remote` pair could be empty, and the code went on with it |
| M26 | `missing_validation_or_permission` | grafana [PR 71656](https://github.com/grafana/grafana/pull/71656) | sample | Blank input was parsed as if it held a value, where "no data" is a proper answer |
| M27 | `missing_validation_or_permission` | nomad [PR 14397](https://github.com/hashicorp/nomad/pull/14397) | sample | A search checked the right to read one kind of thing and then also returned another kind, which has its own right |
| M28 | `shared_state_or_missing_await` | gitea [PR 16490](https://github.com/go-gitea/gitea/pull/16490) | sample | Writers held a lock, but two small getters read the same fields without it |
| M29 | `shared_state_or_missing_await` | grafana [PR 88881](https://github.com/grafana/grafana/pull/88881) | sample | Goroutines that run one function each counted totals and errors in plain shared integers |
| M30 | `shared_state_or_missing_await` | fiber [PR 1226](https://github.com/gofiber/fiber/pull/1226) | sample | Values of one request (its start and stop time) were variables of the function that builds the handler, so all requests shared them |
| M31 | `unreleased_resource` | gitea [PR 15876](https://github.com/go-gitea/gitea/pull/15876) | sample | A store that was open was deleted without closing it first, on some of the paths that delete |
| M32 | `unreleased_resource` | minio [PR 15036](https://github.com/minio/minio/pull/15036) | sample | A goroutine sent its result on a channel without looking whether the reader had left. It then waited for ever, with a lock in its hand |

### What was passed over

In the order of the hash, before the last entry that was taken for the kind. A change outside the limits of the sample (2 to 120 lines in one to four Go files) was passed over in the word search too.

- **The words matched something else.** "Mutating admission webhook" and "permutations" for `parameter_mutation`, "stack trace" and "grace period" for `check_then_act`, "layering" in image files and web pages for `forbidden_import`, a move of code or the word "service" in a name for `skipped_layer`.
- **Not Go:** compose 2355 and 2786 (Python), and the web code of grafana, such as 80423, 37965 and 76116.
- **Automatic copies of a fix** to a release branch count as the fix itself.
- `cognitive_complexity`: grafana changes after the first, and compose changes after the first, because other projects were left. nomad 15092, minio `58082cd8`, deja-vu `82f18b93` and fiber `d410a888` are too large. gpdf `873f691b` and queue `2c370ca9` don't show the mistake. kubernetes `0fb8072b` repeats the shape of M05.
- `parameter_mutation`: kubernetes changes after the first. nomad 24644 removes a line that an earlier fix left, and doesn't show the mistake. terraform 14834 and influxdb 11750 are about locks. terraform 7272 returns its own state, which is not a parameter. terraform 15424 and minio 14862 show the mistake but are too large.
- `check_then_act`: kubernetes 93622 and influxdb 13779 are not about the state of a file, nor are kubernetes 72030, traefik 10128 and terraform 4694 by their text. kubernetes 90638 is about a disk in a remote service. grafana 81206 moves the data out of files. influxdb `e22aff46` removes an exclusive create on purpose.
- `forbidden_import`: grafana 60379 only sorts imports. gitea `681c4074` switches the rule off for one line. Two of the three entries are from kubernetes, because no further project had one.
- `skipped_layer`: nomad 16316 is about a permission.
- **Second choices from the same project** in the other kinds: gitea 3560 and kubernetes 86685.

Three entries are weak, and were taken because the order says so: M04 and M05, where the real functions were only a little too complex, and M17, which concerns test code.
