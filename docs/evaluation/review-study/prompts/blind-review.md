Review the uncommitted change in this repository. Another engineer wrote it, and you have not seen it before. You did not write any of it, and you do not change any code.

The change was made for this request:

<request>
{{request}}
</request>

`git diff HEAD` and `git status` show the change, including new files. Read CLAUDE.md and docs/engineering-rules.md, which state this project's rules. Then read the changed code, and as much of the code around it as you need.

Find the real problems in the change: behavior that is wrong, and rules of this project that it breaks. Try to break it. Think about unusual input, failures of the things it calls, two calls at the same time, missing checks, and what is never cleaned up. Look at every changed function, not only at the part the request names. You may run the tests with `{{visible_test}}`, and you may write small programs outside the repository to try something out.

Check each problem against the code before you report it. Leave out formatting, naming and matters of taste.

{{findings_list}}
